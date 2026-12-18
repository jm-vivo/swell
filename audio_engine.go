package main

import (
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/aiff"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
	_ "github.com/egoist/mygo/audio/vorbis"
	"github.com/egoist/mygo/ui"
)

const synthRate = 48000

// track describes a built-in generative Zen piece, an imported local audio file,
// or an online iTunes 30-second official preview track.
type track struct {
	id               string
	remoteID         int64
	collectionID     int64
	title            string
	artist           string
	albumArtist      string
	album            string
	albumKey         string
	year             string
	trackNo          int
	discNo           int
	quality          string
	duration         time.Duration
	path             string // non-empty for imported local audio files
	previewURL       string // non-empty for official iTunes 30s AAC preview streams
	previewCachePath string // cached local .m4a path for previewURL once fetched
	artworkURL       string // remote artwork URL when cover is fetched lazily
	preset           int    // index into zenPresets when builtin
	builtin          bool
	modTimeUnix      int64
	size             int64
	cover            *ui.Bitmap
	coverRaw         []byte
}

func (t track) isRemote() bool { return t.previewURL != "" && t.path == "" }

func (t track) subtitle() string {
	if t.album == "" {
		return t.artist
	}
	if t.artist == "" {
		return t.album
	}
	return t.artist + " · " + t.album
}

// meterFrame captures a latency-aligned 9-band spectrum snapshot and peak energy.
type meterFrame struct {
	frame int64
	bands [9]float32
	bass  float32
	chime float32
	rms   float32
}

// meteringDecoder wraps any audio.Decoder (built-in synth or decoded MP3/FLAC/WAV/M4A)
// and computes a compact 256-point FFT every hop (~21 ms at 48 kHz) into a ring buffer
// keyed by source frame index, keeping the 9-dot pulse and raindrop ripples aligned
// with player.Position().
type meteringDecoder struct {
	src        audio.Decoder
	sampleRate int
	channels   int
	hop        int
	frame      int64

	window [256]float32
	acc    []float32

	mu   sync.Mutex
	ring [96]meterFrame
	head int
}

func newMeteringDecoder(src audio.Decoder) *meteringDecoder {
	sr := max(src.SampleRate(), 8000)
	ch := max(src.Channels(), 1)
	hop := max(256, sr/48)
	m := &meteringDecoder{
		src:        src,
		sampleRate: sr,
		channels:   ch,
		hop:        hop,
		acc:        make([]float32, 0, hop*2),
	}
	for i := range m.window {
		m.window[i] = float32(0.5 * (1 - math.Cos(2*math.Pi*float64(i)/float64(len(m.window)-1))))
	}
	return m
}

func (m *meteringDecoder) SampleRate() int { return m.src.SampleRate() }
func (m *meteringDecoder) Channels() int   { return m.src.Channels() }
func (m *meteringDecoder) Len() int64      { return m.src.Len() }

func (m *meteringDecoder) SetPosition(frame int64) error {
	if err := m.src.SetPosition(frame); err != nil {
		return err
	}
	m.frame = frame
	m.acc = m.acc[:0]
	return nil
}

func (m *meteringDecoder) Read(buf []float32) (int, error) {
	n, err := m.src.Read(buf)
	frames := n / m.channels
	for i := range frames {
		var mono float32
		if m.channels == 1 {
			mono = buf[i]
		} else {
			mono = 0.5 * (buf[i*m.channels] + buf[i*m.channels+1])
		}
		m.acc = append(m.acc, mono)
		if len(m.acc) >= m.hop {
			m.analyze(m.frame + int64(i) - int64(len(m.acc)/2))
			m.acc = m.acc[:0]
		}
	}
	m.frame += int64(frames)
	return n, err
}

func (m *meteringDecoder) analyze(atFrame int64) {
	var sumSq float64
	for _, v := range m.acc {
		sumSq += float64(v * v)
	}
	rms := float32(math.Sqrt(sumSq / float64(len(m.acc))))

	// Decimate down to 256 samples spanning the hop so low frequencies have sharp resolution.
	const N = 256
	var x [N]complex128
	step := float64(len(m.acc)) / N
	for i := range N {
		idx := min(int(float64(i)*step), len(m.acc)-1)
		x[i] = complex(float64(m.acc[idx]*m.window[i]), 0)
	}
	fftRadix2(x[:])

	effRate := float64(m.sampleRate) / step
	binHz := effRate / N
	edges := [10]float64{38, 85, 160, 290, 500, 860, 1450, 2400, 4000, min(7200, effRate*0.48)}

	var snap meterFrame
	snap.frame = atFrame
	snap.rms = clamp01(rms * 3.8)
	for b := range 9 {
		lo := max(1, int(edges[b]/binHz))
		hi := min(N/2-1, max(lo, int(edges[b+1]/binHz)))
		var energy float64
		for k := lo; k <= hi; k++ {
			energy += cmplx.Abs(x[k])
		}
		avg := energy / float64(hi-lo+1) / 14.0
		// Mild logarithmic compression keeps quiet ambient notes expressive.
		snap.bands[b] = clamp01(float32(math.Log1p(avg*7.5) / math.Log1p(7.5)))
	}
	snap.bass = 0.55*snap.bands[0] + 0.30*snap.bands[1] + 0.15*snap.bands[2]
	snap.chime = 0.25*snap.bands[4] + 0.35*snap.bands[5] + 0.25*snap.bands[6] + 0.15*snap.bands[7]

	m.mu.Lock()
	m.ring[m.head] = snap
	m.head = (m.head + 1) % len(m.ring)
	m.mu.Unlock()
}

// At returns the spectrum snapshot closest to playback position pos.
func (m *meteringDecoder) At(pos time.Duration) meterFrame {
	target := int64(pos.Seconds() * float64(m.sampleRate))
	m.mu.Lock()
	defer m.mu.Unlock()
	best := m.ring[(m.head+len(m.ring)-1)%len(m.ring)]
	bestDist := int64(math.MaxInt64)
	for _, s := range m.ring {
		if s.frame == 0 && s.rms == 0 {
			continue
		}
		d := s.frame - target
		if d < 0 {
			d = -d
		}
		if d < bestDist {
			bestDist = d
			best = s
		}
	}
	// If the nearest cached snapshot is stale (>0.6s away, e.g. right after seek), return silence.
	if bestDist > int64(m.sampleRate)*3/5 {
		return meterFrame{}
	}
	return best
}

func fftRadix2(a []complex128) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size >> 1
		ang := -2 * math.Pi / float64(size)
		wStep := complex(math.Cos(ang), math.Sin(ang))
		for i := 0; i < n; i += size {
			w := complex(1, 0)
			for j := range half {
				u := a[i+j]
				v := a[i+j+half] * w
				a[i+j] = u + v
				a[i+j+half] = u - v
				w *= wStep
			}
		}
	}
}

// zenPreset defines a tranquil, seekable, deterministic ambient piece built
// from warm felt-piano/bowl plucks, a soft breathing sub-fifth drone, and subtle
// low resonant pulses that drive gentle raindrop ripples across the glass.
type zenPreset struct {
	bpm      float64
	drone    [3]float64
	scale    []float64
	bassRoot []float64
	seed     uint64
	warmth   float64
}

var zenPresets = []zenPreset{
	{ // Raked Light — D major9 / Dorian sunlit stillness
		bpm:      74,
		drone:    [3]float64{146.83, 220.00, 293.66},
		scale:    []float64{293.66, 329.63, 369.99, 440.00, 493.88, 587.33, 659.25, 739.99, 880.00},
		bassRoot: []float64{73.42, 98.00, 110.00, 82.41},
		seed:     0x51a9c3,
		warmth:   0.85,
	},
	{ // Stone, Then Water — F major pentatonic deep serenity
		bpm:      66,
		drone:    [3]float64{130.81, 174.61, 261.63},
		scale:    []float64{261.63, 293.66, 349.23, 392.00, 440.00, 523.25, 587.33, 698.46, 783.99},
		bassRoot: []float64{87.31, 65.41, 73.42, 98.00},
		seed:     0x9e3779,
		warmth:   0.92,
	},
	{ // Moss Hours — A minor9 dappled raindrop kalimba
		bpm:      70,
		drone:    [3]float64{110.00, 164.81, 220.00},
		scale:    []float64{220.00, 261.63, 293.66, 329.63, 392.00, 440.00, 493.88, 523.25, 659.25},
		bassRoot: []float64{110.00, 87.31, 65.41, 98.00},
		seed:     0x243f6a,
		warmth:   0.78,
	},
	{ // Late Koi — Eb major9 twilight glass harp
		bpm:      62,
		drone:    [3]float64{116.54, 155.56, 233.08},
		scale:    []float64{233.08, 293.66, 311.13, 349.23, 392.00, 466.16, 587.33, 622.25, 698.46},
		bassRoot: []float64{77.78, 92.50, 116.54, 87.31},
		seed:     0x85ebca,
		warmth:   0.88,
	},
}

type synthNote struct {
	startSec float64
	freq     float64
	amp      float64
	decay    float64
	pan      float64
	isBowl   bool
}

type zenSynth struct {
	preset     zenPreset
	totalFrame int64
	frame      int64
}

func newZenSynth(presetIdx int, dur time.Duration) *zenSynth {
	if presetIdx < 0 || presetIdx >= len(zenPresets) {
		presetIdx = 0
	}
	return &zenSynth{
		preset:     zenPresets[presetIdx],
		totalFrame: int64(dur.Seconds() * synthRate),
	}
}

func (z *zenSynth) SampleRate() int { return synthRate }
func (z *zenSynth) Channels() int   { return 2 }
func (z *zenSynth) Len() int64      { return z.totalFrame }
func (z *zenSynth) SetPosition(f int64) error {
	if f < 0 {
		f = 0
	}
	if f > z.totalFrame {
		f = z.totalFrame
	}
	z.frame = f
	return nil
}

func hashStep(seed uint64, step int64) uint64 {
	x := seed ^ uint64(step+1)*0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func (z *zenSynth) Read(buf []float32) (int, error) {
	frames := len(buf) / 2
	if z.frame >= z.totalFrame {
		return 0, io.EOF
	}
	if int64(frames) > z.totalFrame-z.frame {
		frames = int(z.totalFrame - z.frame)
	}

	p := z.preset
	beatSec := 60.0 / p.bpm
	subSec := beatSec * 0.5 // eighth-note grid
	t0 := float64(z.frame) / synthRate
	t1 := float64(z.frame+int64(frames)) / synthRate
	totalSec := float64(z.totalFrame) / synthRate

	// Collect all deterministic notes whose tails overlap [t0, t1].
	firstStep := max(int64(0), int64(math.Floor((t0-4.6)/subSec)))
	lastStep := int64(math.Ceil(t1 / subSec))
	notes := make([]synthNote, 0, 20)
	for st := firstStep; st <= lastStep; st++ {
		h := hashStep(p.seed, st)
		start := float64(st) * subSec
		// Soft resonant sub-pulse on downbeats / every 2 or 4 beats.
		if st%4 == 0 && (st%8 == 0 || (h&3) != 0) {
			bar := (st / 8) % int64(len(p.bassRoot))
			notes = append(notes, synthNote{
				startSec: start,
				freq:     p.bassRoot[bar],
				amp:      0.16,
				decay:    2.6,
				pan:      0.0,
				isBowl:   false,
			})
		}
		// Sparse felt-piano melody & singing-bowl harmonics.
		density := uint64(3) // 3/8 chance on off-steps, higher on quarter beats
		if st%2 == 0 {
			density = 5
		}
		if (h % 8) < density {
			deg := int((h >> 8) % uint64(len(p.scale)))
			pan := (float64((h>>16)&0xff)/127.5 - 1.0) * 0.62
			bowl := ((h >> 24) & 3) == 0
			amp := 0.085 + 0.055*float64((h>>28)&0xf)/15.0
			decay := 2.9 + 1.4*float64((h>>32)&0xf)/15.0
			notes = append(notes, synthNote{
				startSec: start,
				freq:     p.scale[deg],
				amp:      amp,
				decay:    decay,
				pan:      pan,
				isBowl:   bowl,
			})
		}
	}

	const twoPi = 2 * math.Pi
	for i := range frames {
		t := t0 + float64(i)/synthRate
		// Gentle fade-in and fade-out at track boundaries.
		masterEnv := 1.0
		if t < 1.2 {
			masterEnv = t / 1.2
		} else if rem := totalSec - t; rem < 2.4 {
			masterEnv = max(0, rem/2.4)
		}

		// Warm breathing pad drone (slow LFO).
		lfo := 0.72 + 0.28*math.Sin(twoPi*0.09*t)
		droneL := (math.Sin(twoPi*p.drone[0]*t) +
			0.55*math.Sin(twoPi*p.drone[1]*t*1.0012+0.4) +
			0.28*math.Sin(twoPi*p.drone[2]*t*0.9988+1.1)) * 0.042 * lfo
		droneR := (math.Sin(twoPi*p.drone[0]*t+0.15) +
			0.55*math.Sin(twoPi*p.drone[1]*t*0.9989+0.9) +
			0.28*math.Sin(twoPi*p.drone[2]*t*1.0011+1.7)) * 0.042 * lfo

		l, r := droneL, droneR
		for _, nt := range notes {
			age := t - nt.startSec
			if age < 0 || age > 4.8 {
				continue
			}
			attack := min(age/0.024, 1.0)
			if nt.isBowl {
				attack = min(age/0.065, 1.0)
			}
			env := attack * math.Exp(-age/nt.decay) * nt.amp
			if env < 0.00015 {
				continue
			}
			ph := twoPi * nt.freq * age
			var sig float64
			if nt.freq < 130 {
				// Soft rounded sub-bass with tiny warm second harmonic.
				sig = math.Sin(ph) + 0.22*math.Sin(2*ph)*math.Exp(-age*2.2)
			} else if nt.isBowl {
				// Tibetan singing-bowl shimmer (slight beating overtone).
				sig = math.Sin(ph) + 0.30*math.Sin(ph*2.002+0.3)*math.Exp(-age*0.9) +
					0.12*math.Sin(ph*2.997)*math.Exp(-age*1.8)
			} else {
				// Muted felt piano hammer: warm fundamental + gentle decaying 2nd/3rd.
				sig = math.Sin(ph) + 0.34*math.Sin(2*ph)*math.Exp(-age*2.4)*p.warmth +
					0.09*math.Sin(3*ph)*math.Exp(-age*4.8)
			}
			gL := math.Sqrt(0.5 * (1 - nt.pan))
			gR := math.Sqrt(0.5 * (1 + nt.pan))
			l += sig * env * gL
			r += sig * env * gR
		}

		// Soft-clip limiter for silky headroom.
		buf[i*2] = float32(math.Tanh(l*1.35) * 0.72 * masterEnv)
		buf[i*2+1] = float32(math.Tanh(r*1.35) * 0.72 * masterEnv)
	}
	z.frame += int64(frames)
	if z.frame >= z.totalFrame {
		return frames * 2, io.EOF
	}
	return frames * 2, nil
}

// supportedAudioExts lists every container/codec registered via mygo/audio imports above.
var supportedAudioExts = map[string]bool{
	".wav": true, ".wave": true,
	".mp3": true, ".flac": true,
	".m4a": true, ".mp4": true, ".aac": true,
	".ogg": true, ".oga": true,
	".aiff": true, ".aif": true,
}

func isAudioFile(path string) bool {
	return supportedAudioExts[strings.ToLower(filepath.Ext(path))]
}

func inspectLocalTrack(path string) (track, error) {
	return inspectLocalTrackWithCache(path, nil)
}

func inspectLocalTrackWithCache(path string, covers *coverCache) (track, error) {
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	info, err := os.Stat(path)
	if err != nil {
		return track{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return track{}, err
	}
	defer f.Close()

	dec, format, err := audio.NewDecoder(f)
	if err != nil {
		return track{}, err
	}
	sr := max(dec.SampleRate(), 44100)
	dur := time.Duration(float64(max(dec.Len(), 0)) / float64(sr) * float64(time.Second))
	if dur <= 0 {
		dur = 3 * time.Minute
	}

	tags := readAudioTags(path, true)

	// Smart filename & folder hierarchy fallback (e.g. "周杰伦/2001 - 范特西/01. 爱在西元前.flac").
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	clean := strings.ReplaceAll(base, "_", " ")
	fnDisc, fnTrack, stripped := stripLeadingTrackNo(clean)
	fnTitle, fnArtist := stripped, ""
	if a, b, ok := strings.Cut(stripped, " - "); ok && strings.TrimSpace(a) != "" && strings.TrimSpace(b) != "" {
		fnArtist = strings.TrimSpace(a)
		fnTitle = strings.TrimSpace(b)
	}

	dir := filepath.Dir(path)
	parentName := filepath.Base(dir)
	grandName := filepath.Base(filepath.Dir(dir))
	folderAlbum, folderYear := stripFolderYear(parentName)
	if isGenericFolderName(folderAlbum) {
		folderAlbum = "Local Library"
	}

	title := tags.title
	if title == "" {
		title = fnTitle
	}
	artist := tags.artist
	if artist == "" {
		artist = tags.albumArtist
	}
	if artist == "" && fnArtist != "" {
		artist = fnArtist
	}
	if artist == "" && !isGenericFolderName(grandName) {
		artist = grandName
	}
	if artist == "" {
		artist = "Local Library"
	}
	albumArtist := tags.albumArtist
	if albumArtist == "" {
		albumArtist = artist
	}
	album := tags.album
	if album == "" {
		album = folderAlbum
	}
	year := tags.year
	if year == "" {
		year = folderYear
	}
	trackNo := tags.trackNo
	if trackNo == 0 {
		trackNo = fnTrack
	}
	discNo := tags.discNo
	if discNo == 0 {
		discNo = fnDisc
	}

	// Resolve artwork: embedded cover first, then folder cover image (cover.jpg/folder.jpg/etc.).
	var coverBmp *ui.Bitmap
	var coverRaw []byte
	if len(tags.cover) > 0 {
		coverRaw = tags.cover
		if covers != nil {
			coverBmp = covers.decode(coverRaw)
		} else {
			coverBmp, _ = ui.DecodeBitmapScaled(coverRaw, coverThumbMaxPx)
		}
	} else if covers != nil {
		coverBmp, coverRaw = covers.folderCover(dir)
	} else if raw, _ := findFolderCover(dir); len(raw) > 0 {
		coverRaw = raw
		coverBmp, _ = ui.DecodeBitmapScaled(raw, coverThumbMaxPx)
	}

	codec := strings.ToUpper(format)
	if codec == "" {
		codec = strings.ToUpper(strings.TrimPrefix(filepath.Ext(path), "."))
	}
	rateStr := fmt.Sprintf("%.1f kHz", float64(sr)/1000)
	if sr%1000 == 0 {
		rateStr = fmt.Sprintf("%d kHz", sr/1000)
	}
	lossless := codec == "FLAC" || codec == "WAV" || codec == "AIFF" || (codec == "MP4" && sr >= 48000)
	var quality string
	switch {
	case lossless && tags.bitDepth >= 24 && sr >= 48000:
		quality = fmt.Sprintf("Hi-res · %d-bit / %s", tags.bitDepth, rateStr)
	case lossless && tags.bitDepth > 0:
		quality = fmt.Sprintf("Lossless · %d-bit / %s", tags.bitDepth, rateStr)
	case lossless:
		quality = fmt.Sprintf("Lossless · %s · %s", codec, rateStr)
	default:
		quality = fmt.Sprintf("%s · %s", codec, rateStr)
	}

	return track{
		id:          "file:" + path,
		title:       title,
		artist:      artist,
		albumArtist: albumArtist,
		album:       album,
		albumKey:    makeAlbumKey(albumArtist, album, false),
		year:        year,
		trackNo:     trackNo,
		discNo:      discNo,
		quality:     quality,
		duration:    dur,
		path:        path,
		modTimeUnix: info.ModTime().Unix(),
		size:        info.Size(),
		cover:       coverBmp,
		coverRaw:    coverRaw,
	}, nil
}

func formatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds() + 0.001)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
