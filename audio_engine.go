package main

import (
	"errors"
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

// track describes a built-in Garden Hours piece or an imported local lossless audio file.
type track struct {
	id            string
	title         string
	artist        string
	albumArtist   string
	album         string
	albumKey      string
	year          string
	trackNo       int
	discNo        int
	quality       string
	duration      time.Duration
	path          string // non-empty for imported local audio files
	preset        int    // index into soundscapes when builtin
	builtin       bool
	replayGainDB  float64
	hasReplayGain bool
	modTimeUnix   int64
	size          int64
	cover         *ui.Bitmap
	coverRaw      []byte
}

func (t track) subtitle() string {
	if t.album == "" {
		return t.artist
	}
	if t.artist == "" {
		return t.album
	}
	return t.artist + " · " + t.album
}

// soundscapeSpec defines one of Swell's five Direction B procedural soundscapes.
type soundscapeSpec struct {
	id            string
	nameEN        string
	nameZH        string
	descEN        string
	descZH        string
	subEN         string
	subZH         string
	pro           bool
	isReset       bool
	bpm           float64
	drone         [3]float64
	scale         []float64
	bassRoot      []float64
	seed          uint64
	baseDensity   float64
	baseWarmth    float64
	basePulse     float64
	melodicGain   float64 // lower for Deep Work / Calm Reading to prevent melodic distraction
	droneGain     float64
	defaultTimer  int // minutes (0 = endless)
	reverbWet     float64
	reverbFB      float64
	reverbDamp    float64
	minCutoffHz   float64
	maxCutoffHz   float64
	readingNotch  float64 // psychoacoustic 1.2-3.5 kHz subvocalization band carve (0..1)
	subPulseScale float64
	bowlBias      float64
}

var soundscapes = []soundscapeSpec{
	{
		id:            "focus",
		nameEN:        "Focus",
		nameZH:        "日常专注",
		descEN:        "Warm felt & steady flow",
		descZH:        "温润毛毡钢琴与稳定心流",
		subEN:         "Procedural DSP · Endless · 48 kHz",
		subZH:         "程序化声景 · 无限演进 · 48 kHz",
		pro:           false,
		bpm:           74,
		drone:         [3]float64{146.83, 220.00, 293.66}, // D major9 / Dorian sunlit stillness
		scale:         []float64{293.66, 329.63, 369.99, 440.00, 493.88, 587.33, 659.25, 739.99},
		bassRoot:      []float64{73.42, 98.00, 110.00, 82.41},
		seed:          0x51a9c3,
		baseDensity:   0.50,
		baseWarmth:    0.62,
		basePulse:     0.52,
		melodicGain:   1.12,
		droneGain:     0.042,
		reverbWet:     0.27,
		reverbFB:      0.880,
		reverbDamp:    0.36,
		minCutoffHz:   1450,
		maxCutoffHz:   6400,
		readingNotch:  0.10,
		subPulseScale: 0.85,
		bowlBias:      0.24,
	},
	{
		id:            "deep_work",
		nameEN:        "Deep Work",
		nameZH:        "深度攻坚",
		descEN:        "Minimal dark harmonic bed",
		descZH:        "克制暗调和声，零旋律干扰",
		subEN:         "Procedural DSP · Endless · 48 kHz",
		subZH:         "程序化声景 · 无限演进 · 48 kHz",
		pro:           false,
		bpm:           66,
		drone:         [3]float64{110.00, 164.81, 220.00}, // Deep grounded A fifth/ninth
		scale:         []float64{220.00, 246.94, 293.66, 329.63, 392.00, 440.00},
		bassRoot:      []float64{55.00, 73.42, 82.41, 65.41},
		seed:          0x9e3779,
		baseDensity:   0.38,
		baseWarmth:    0.72,
		basePulse:     0.45,
		melodicGain:   0.58,
		droneGain:     0.056,
		reverbWet:     0.24,
		reverbFB:      0.865,
		reverbDamp:    0.48,
		minCutoffHz:   900,
		maxCutoffHz:   3200,
		readingNotch:  0.35,
		subPulseScale: 0.62,
		bowlBias:      0.22,
	},
	{
		id:            "light_flow",
		nameEN:        "Light Flow",
		nameZH:        "轻度心流",
		descEN:        "Open pentatonic drift",
		descZH:        "开阔五声漂移，灵感发散",
		subEN:         "Procedural DSP · Endless · 48 kHz",
		subZH:         "程序化声景 · 无限演进 · 48 kHz",
		pro:           true,
		bpm:           70,
		drone:         [3]float64{130.81, 196.00, 261.63}, // C/F open fifths
		scale:         []float64{261.63, 293.66, 329.63, 392.00, 440.00, 523.25, 587.33, 659.25, 783.99},
		bassRoot:      []float64{87.31, 65.41, 73.42, 98.00},
		seed:          0x243f6a,
		baseDensity:   0.58,
		baseWarmth:    0.48,
		basePulse:     0.48,
		melodicGain:   1.32,
		droneGain:     0.038,
		reverbWet:     0.30,
		reverbFB:      0.892,
		reverbDamp:    0.30,
		minCutoffHz:   2400,
		maxCutoffHz:   8600,
		readingNotch:  0.0,
		subPulseScale: 0.68,
		bowlBias:      0.40,
	},
	{
		id:            "calm_reading",
		nameEN:        "Calm Reading",
		nameZH:        "静谧阅读",
		descEN:        "Low-density soft mask",
		descZH:        "极低事件密度，护航默读",
		subEN:         "Procedural DSP · Endless · 48 kHz",
		subZH:         "程序化声景 · 无限演进 · 48 kHz",
		pro:           true,
		bpm:           58,
		drone:         [3]float64{116.54, 174.61, 233.08}, // Eb warm hushed fifth
		scale:         []float64{233.08, 261.63, 293.66, 349.23, 392.00, 466.16},
		bassRoot:      []float64{77.78, 92.50, 116.54, 87.31},
		seed:          0x85ebca,
		baseDensity:   0.24,
		baseWarmth:    0.82,
		basePulse:     0.28,
		melodicGain:   0.44,
		droneGain:     0.054,
		reverbWet:     0.25,
		reverbFB:      0.860,
		reverbDamp:    0.58,
		minCutoffHz:   580,
		maxCutoffHz:   1480,
		readingNotch:  0.88,
		subPulseScale: 0.42,
		bowlBias:      0.14,
	},
	{
		id:            "reset",
		nameEN:        "Reset · Breathe",
		nameZH:        "呼吸重置",
		descEN:        "3 min guided wave pause",
		descZH:        "3 分钟物理波纹呼吸微恢复",
		subEN:         "4-4-6 tidal breath guide",
		subZH:         "4-4-6 潮汐呼吸引导",
		pro:           false,
		isReset:       true,
		bpm:           60,
		drone:         [3]float64{130.81, 196.00, 293.66}, // Suspended C9 tidal chord
		scale:         []float64{261.63, 293.66, 392.00, 440.00, 523.25},
		bassRoot:      []float64{65.41, 87.31, 98.00, 65.41},
		seed:          0x7f4a7c,
		baseDensity:   0.22,
		baseWarmth:    0.76,
		basePulse:     0.65,
		melodicGain:   0.38,
		droneGain:     0.062,
		defaultTimer:  3,
		reverbWet:     0.31,
		reverbFB:      0.902,
		reverbDamp:    0.40,
		minCutoffHz:   420,
		maxCutoffHz:   3200,
		readingNotch:  0.12,
		subPulseScale: 0.45,
		bowlBias:      0.85,
	},
}

// bedKind identifies an ambient noise or procedural environmental texture layer.
type bedKind string

const (
	bedOff    bedKind = "off"
	bedPink   bedKind = "pink"
	bedBrown  bedKind = "brown"
	bedRain   bedKind = "rain"
	bedWind   bedKind = "wind"
	bedStream bedKind = "stream"
	bedEmber  bedKind = "ember"
)

var allBedKinds = []bedKind{bedOff, bedPink, bedBrown, bedRain, bedWind, bedStream, bedEmber}

func bedIsPro(k bedKind) bool {
	return k == bedBrown || k == bedWind || k == bedStream || k == bedEmber
}

// meterFrame captures a latency-aligned 9-band spectrum snapshot and peak energy.
type meterFrame struct {
	frame int64
	bands [9]float32
	bass  float32
	chime float32
	rms   float32
}

// meteringDecoder wraps any audio.Decoder (Audio Engine v2 mixer bus or standalone
// decoder) and computes a compact 256-point radix-2 FFT every ~21 ms into a ring buffer.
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
		snap.bands[b] = clamp01(float32(math.Log1p(avg*7.5) / math.Log1p(7.5)))
	}
	snap.bass = 0.55*snap.bands[0] + 0.30*snap.bands[1] + 0.15*snap.bands[2]
	snap.chime = 0.25*snap.bands[4] + 0.35*snap.bands[5] + 0.25*snap.bands[6] + 0.15*snap.bands[7]

	m.mu.Lock()
	m.ring[m.head] = snap
	m.head = (m.head + 1) % len(m.ring)
	m.mu.Unlock()
}

// Latest returns the most recently analyzed spectrum snapshot (ideal for endless streams).
func (m *meteringDecoder) Latest() meterFrame {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ring[(m.head+len(m.ring)-1)%len(m.ring)]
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
	if bestDist > int64(m.sampleRate)*3/5 {
		return m.ring[(m.head+len(m.ring)-1)%len(m.ring)]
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

// ---------- Shared Zero-Allocation DSP Primitives ----------

// fastTanh is a C1-smooth rational soft-clipper strictly bounded in [-1, 1],
// matching tanh(x) closely for |x| < 3 with zero transcendental overhead.
func fastTanh(x float64) float64 {
	if x <= -3.0 {
		return -1.0
	}
	if x >= 3.0 {
		return 1.0
	}
	x2 := x * x
	return x * (27.0 + x2) / (27.0 + 9.0*x2)
}

// fastTanApprox approximates tan(x) to <0.05% error for x in [0, 0.55] (fc <= 8400 Hz @ 48 kHz).
func fastTanApprox(x float64) float64 {
	x2 := x * x
	return x * (15.0 - x2) / (15.0 - 6.0*x2)
}

// svfCoeffs holds precomputed Cytomic TPT state-variable filter coefficients.
type svfCoeffs struct {
	a1, a2, a3 float64
}

func makeSVFCoeffs(fc, k float64) svfCoeffs {
	x := math.Pi * fc / synthRate
	if x > 0.54 {
		x = 0.54
	}
	g := fastTanApprox(x)
	a1 := 1.0 / (1.0 + g*(g+k))
	a2 := g * a1
	a3 := g * a2
	return svfCoeffs{a1: a1, a2: a2, a3: a3}
}

// svfState is a Cytomic TPT linear trapezoidal State-Variable Filter:
// unconditionally stable, zipper-free under sweep modulation, zero heap allocation.
type svfState struct {
	ic1eq float64
	ic2eq float64
}

func (s *svfState) process(in float64, c svfCoeffs, k float64) (lp, bp, hp float64) {
	v3 := in - s.ic2eq
	v1 := c.a1*s.ic1eq + c.a2*v3
	v2 := s.ic2eq + c.a2*s.ic1eq + c.a3*v3
	s.ic1eq = 2.0*v1 - s.ic1eq
	s.ic2eq = 2.0*v2 - s.ic2eq
	return v2, v1, in - k*v1 - v2
}

// Precomputed psychoacoustic reading-band (1.2-3.5 kHz) SVF coefficients @ 48 kHz (fc=2150 Hz, Q=0.72).
var (
	readNotchK      = 1.0 / 0.72
	readNotchCoeffs = makeSVFCoeffs(2150.0, readNotchK)

	rainCurtainCoeffs = makeSVFCoeffs(2350.0, 1.41421356)
	rainPatterCoeffs  = makeSVFCoeffs(1420.0, 0.85)
	streamLowCoeffs   = makeSVFCoeffs(460.0, 0.95)
	streamHiCoeffs    = makeSVFCoeffs(1580.0, 0.88)
	emberGlowCoeffs   = makeSVFCoeffs(230.0, 1.35)
	emberPopCoeffs    = makeSVFCoeffs(2150.0, 0.74)
)

// ---------- Warm Studio / Wooden Hall Stereo Reverb (4-Comb + 2-Allpass, Zero Alloc) ----------

const (
	// Mutually prime comb delay lengths (~25.5 ms .. 38.8 ms @ 48 kHz) with stereo spread.
	rvCombL0 = 1223
	rvCombL1 = 1409
	rvCombL2 = 1607
	rvCombL3 = 1831

	rvCombR0 = 1249
	rvCombR1 = 1433
	rvCombR2 = 1637
	rvCombR3 = 1861

	// Unity-gain Schroeder allpass diffuser delay lengths (~5.0 ms .. 13.1 ms @ 48 kHz).
	rvApL0 = 241
	rvApL1 = 607
	rvApR0 = 263
	rvApR1 = 631
)

type warmWoodReverb struct {
	cL0 [rvCombL0]float32
	cL1 [rvCombL1]float32
	cL2 [rvCombL2]float32
	cL3 [rvCombL3]float32
	iL0 int
	iL1 int
	iL2 int
	iL3 int
	fL0 float32
	fL1 float32
	fL2 float32
	fL3 float32

	cR0 [rvCombR0]float32
	cR1 [rvCombR1]float32
	cR2 [rvCombR2]float32
	cR3 [rvCombR3]float32
	iR0 int
	iR1 int
	iR2 int
	iR3 int
	fR0 float32
	fR1 float32
	fR2 float32
	fR3 float32

	aL0  [rvApL0]float32
	aL1  [rvApL1]float32
	aiL0 int
	aiL1 int

	aR0  [rvApR0]float32
	aR1  [rvApR1]float32
	aiR0 int
	aiR1 int

	// 1-pole high-pass input filter (~145 Hz) keeps sub-bass clean and tight.
	hpL    float32
	hpR    float32
	denorm float32
}

func (rv *warmWoodReverb) process(inL, inR float64, fb, damp float32) (float64, float64) {
	const (
		hpAlpha = float32(0.0188) // ~145 Hz @ 48 kHz
		apG     = float32(0.5)
	)
	if rv.denorm == 0 {
		rv.denorm = 1e-18
	}
	rv.denorm = -rv.denorm

	xL := float32(inL)
	xR := float32(inR)
	rv.hpL += hpAlpha * (xL - rv.hpL)
	rv.hpR += hpAlpha * (xR - rv.hpR)
	hiL := xL - rv.hpL
	hiR := xR - rv.hpR

	// Gentle wooden room stereo cross-feed, scaled by 0.21 for unity parallel comb RMS at RT60 ~1.6-2.2s.
	feedL := (0.74*hiL+0.26*hiR)*0.21 + rv.denorm
	feedR := (0.74*hiR+0.26*hiL)*0.21 - rv.denorm
	damp1 := float32(1.0) - damp

	// Left 4 low-pass-damped parallel comb filters.
	oL0 := rv.cL0[rv.iL0]
	rv.fL0 = oL0*damp1 + rv.fL0*damp
	rv.cL0[rv.iL0] = feedL + rv.fL0*fb
	rv.iL0++
	if rv.iL0 >= rvCombL0 {
		rv.iL0 = 0
	}

	oL1 := rv.cL1[rv.iL1]
	rv.fL1 = oL1*damp1 + rv.fL1*damp
	rv.cL1[rv.iL1] = feedL + rv.fL1*fb
	rv.iL1++
	if rv.iL1 >= rvCombL1 {
		rv.iL1 = 0
	}

	oL2 := rv.cL2[rv.iL2]
	rv.fL2 = oL2*damp1 + rv.fL2*damp
	rv.cL2[rv.iL2] = feedL + rv.fL2*fb
	rv.iL2++
	if rv.iL2 >= rvCombL2 {
		rv.iL2 = 0
	}

	oL3 := rv.cL3[rv.iL3]
	rv.fL3 = oL3*damp1 + rv.fL3*damp
	rv.cL3[rv.iL3] = feedL + rv.fL3*fb
	rv.iL3++
	if rv.iL3 >= rvCombL3 {
		rv.iL3 = 0
	}

	sumL := oL0 + oL1 + oL2 + oL3

	// Right 4 low-pass-damped parallel comb filters.
	oR0 := rv.cR0[rv.iR0]
	rv.fR0 = oR0*damp1 + rv.fR0*damp
	rv.cR0[rv.iR0] = feedR + rv.fR0*fb
	rv.iR0++
	if rv.iR0 >= rvCombR0 {
		rv.iR0 = 0
	}

	oR1 := rv.cR1[rv.iR1]
	rv.fR1 = oR1*damp1 + rv.fR1*damp
	rv.cR1[rv.iR1] = feedR + rv.fR1*fb
	rv.iR1++
	if rv.iR1 >= rvCombR1 {
		rv.iR1 = 0
	}

	oR2 := rv.cR2[rv.iR2]
	rv.fR2 = oR2*damp1 + rv.fR2*damp
	rv.cR2[rv.iR2] = feedR + rv.fR2*fb
	rv.iR2++
	if rv.iR2 >= rvCombR2 {
		rv.iR2 = 0
	}

	oR3 := rv.cR3[rv.iR3]
	rv.fR3 = oR3*damp1 + rv.fR3*damp
	rv.cR3[rv.iR3] = feedR + rv.fR3*fb
	rv.iR3++
	if rv.iR3 >= rvCombR3 {
		rv.iR3 = 0
	}

	sumR := oR0 + oR1 + oR2 + oR3

	// Left 2-stage unity-magnitude Schroeder allpass diffusers.
	bL0 := rv.aL0[rv.aiL0]
	wL0 := sumL + apG*bL0
	rv.aL0[rv.aiL0] = wL0
	rv.aiL0++
	if rv.aiL0 >= rvApL0 {
		rv.aiL0 = 0
	}
	yL0 := bL0 - apG*wL0

	bL1 := rv.aL1[rv.aiL1]
	wL1 := yL0 + apG*bL1
	rv.aL1[rv.aiL1] = wL1
	rv.aiL1++
	if rv.aiL1 >= rvApL1 {
		rv.aiL1 = 0
	}
	outL := bL1 - apG*wL1

	// Right 2-stage unity-magnitude Schroeder allpass diffusers.
	bR0 := rv.aR0[rv.aiR0]
	wR0 := sumR + apG*bR0
	rv.aR0[rv.aiR0] = wR0
	rv.aiR0++
	if rv.aiR0 >= rvApR0 {
		rv.aiR0 = 0
	}
	yR0 := bR0 - apG*wR0

	bR1 := rv.aR1[rv.aiR1]
	wR1 := yR0 + apG*bR1
	rv.aR1[rv.aiR1] = wR1
	rv.aiR1++
	if rv.aiR1 >= rvApR1 {
		rv.aiR1 = 0
	}
	outR := bR1 - apG*wR1

	return float64(outL), float64(outR)
}

// ---------- Audio Engine v2: Track A (Endless Procedural Soundscape) ----------

type liveVoice struct {
	active bool
	kind   uint8 // 0=felt piano, 1=singing bowl, 2=sub-bass pulse
	age    float64
	maxAge float64
	attInv float64

	// Unit-circle complex phasor oscillators (zero math.Sin/Exp calls in audio loop).
	r1, i1 float64
	c1, s1 float64
	r2, i2 float64 // felt unison string OR bowl mode 2 (2.756f)
	c2, s2 float64
	r3, i3 float64 // bowl mode 3 (5.404f)
	c3, s3 float64
	rb, ib float64 // slow quadrature shimmer beat for singing bowl
	cb, sb float64

	// Separated exponential decay envelopes (1 multiply per sample).
	env1, dec1 float64
	env2, dec2 float64
	env3, dec3 float64
	env4, dec4 float64 // felt hammer / mallet onset transient

	// 2-pole wool-felt hammer / suede mallet noise filter state.
	feltLP1     float64
	feltLP2     float64
	feltGain    float64
	feltLPAlpha float64

	amp      float64
	h2Gain   float64
	h3Gain   float64
	h4Gain   float64
	panL     float64
	panR     float64
	pan2L    float64
	pan2R    float64
	normTick uint16
}

type soundscapeParams struct {
	sceneIdx  int
	td        float64
	tw        float64
	tp        float64
	tb        float64
	fireChime bool
}

type endlessSoundscape struct {
	mu           sync.Mutex
	sceneIdx     int
	targetDens   float64
	targetWarm   float64
	targetPulse  float64
	breathFactor float64 // 0..1 breath envelope driven in Reset mode
	pendingChime bool

	// Audio-thread smoothed & continuous state (zero heap allocations inside render).
	activeScene  int
	curDens      float64
	curWarm      float64
	curPulse     float64
	curBreath    float64
	curDroneFreq [3]float64
	curDroneGain float64
	curBPM       float64
	curMinCut    float64
	curMaxCut    float64
	curReadNotch float64
	curRevWet    float64
	curRevFB     float64
	curRevDamp   float64
	curIsReset   float64
	startFade    float64

	// Smooth phase-preserving crossfade bank for previous scene's drone pad.
	prevDroneFreq [3]float64
	prevDronePh   [3]float64
	prevDronePhR  [3]float64
	prevDroneGain float64
	prevFade      float64
	curFade       float64

	dronePh    [3]float64
	dronePhR   [3]float64
	lfoPh      float64
	mesoPh     float64 // ~6 minute texture breath
	macroPh    float64 // ~58 minute overtone arc
	driftPh1   float64 // ~23.7s subtle analog detune drift
	driftPh2   float64 // ~37.3s stereo width/phase breath
	ctrlTick   uint8
	meso       float64
	macro      float64
	lfo        float64
	lfoPulse   float64
	drift1     float64
	drift2     float64
	lpAlpha    float64
	stepAccum  float64
	stepCount  int64
	markovDeg  int
	rngState   uint64
	lpL, lpR   float64
	lp2L, lp2R float64

	readNotchL  svfState
	readNotchR  svfState
	reverb      warmWoodReverb
	voices      [24]liveVoice
	chimeVoices [4]liveVoice
}

func newEndlessSoundscape(sceneIdx int, density, warmth, pulse float64) *endlessSoundscape {
	if sceneIdx < 0 || sceneIdx >= len(soundscapes) {
		sceneIdx = 1
	}
	sc := soundscapes[sceneIdx]
	d := clampF64(density, 0, 1)
	w := clampF64(warmth, 0, 1)
	p := clampF64(pulse, 0, 1)
	isReset := 0.0
	if sc.isReset {
		isReset = 1.0
	}
	return &endlessSoundscape{
		sceneIdx:     sceneIdx,
		activeScene:  sceneIdx,
		targetDens:   d,
		targetWarm:   w,
		targetPulse:  p,
		curDens:      d,
		curWarm:      w,
		curPulse:     p,
		breathFactor: 0.5,
		curBreath:    0.5,
		curDroneFreq: sc.drone,
		curDroneGain: sc.droneGain,
		curBPM:       sc.bpm,
		curMinCut:    sc.minCutoffHz,
		curMaxCut:    sc.maxCutoffHz,
		curReadNotch: sc.readingNotch,
		curRevWet:    sc.reverbWet,
		curRevFB:     sc.reverbFB,
		curRevDamp:   sc.reverbDamp,
		curIsReset:   isReset,
		curFade:      1.0,
		stepAccum:    0.26, // bring in the first gentle note shortly after play starts
		rngState:     sc.seed ^ 0x9e3779b97f4a7c15,
		reverb:       warmWoodReverb{denorm: 1e-18},
	}
}

func (e *endlessSoundscape) SetScene(idx int) {
	if idx < 0 || idx >= len(soundscapes) {
		return
	}
	e.mu.Lock()
	e.sceneIdx = idx
	e.mu.Unlock()
}

func (e *endlessSoundscape) SetSculpt(density, warmth, pulse float64) {
	e.mu.Lock()
	e.targetDens = clampF64(density, 0, 1)
	e.targetWarm = clampF64(warmth, 0, 1)
	e.targetPulse = clampF64(pulse, 0, 1)
	e.mu.Unlock()
}

func (e *endlessSoundscape) SetBreathEnvelope(v float64) {
	e.mu.Lock()
	e.breathFactor = clampF64(v, 0, 1)
	e.mu.Unlock()
}

func (e *endlessSoundscape) TriggerChime() {
	e.mu.Lock()
	e.pendingChime = true
	e.mu.Unlock()
}

func (e *endlessSoundscape) snapshotParams() soundscapeParams {
	e.mu.Lock()
	p := soundscapeParams{
		sceneIdx:  e.sceneIdx,
		td:        e.targetDens,
		tw:        e.targetWarm,
		tp:        e.targetPulse,
		tb:        e.breathFactor,
		fireChime: e.pendingChime,
	}
	if p.fireChime {
		e.pendingChime = false
	}
	e.mu.Unlock()
	return p
}

func (e *endlessSoundscape) nextRand() uint64 {
	x := e.rngState
	if x == 0 {
		x = 0x57e11c0de
	}
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	e.rngState = x
	return x
}

func (e *endlessSoundscape) buildVoice(freq, amp, decay, pan float64, kind uint8) liveVoice {
	const dt = 1.0 / synthRate
	const twoPi = 2 * math.Pi

	panL := math.Sqrt(0.5 * (1.0 - pan))
	panR := math.Sqrt(0.5 * (1.0 + pan))
	s1, c1 := math.Sincos(twoPi * freq * dt)
	warmth := e.curWarm
	quietRead := e.curReadNotch > 0.5

	v := liveVoice{
		active: true,
		kind:   kind,
		r1:     1.0,
		i1:     0.0,
		c1:     c1,
		s1:     s1,
		env1:   1.0,
		env2:   1.0,
		env3:   1.0,
		env4:   1.0,
		amp:    amp,
		panL:   panL,
		panR:   panR,
		pan2L:  0.80*panL + 0.20*panR,
		pan2R:  0.20*panL + 0.80*panR,
	}

	switch kind {
	case 2: // Warm sub-bass pulse
		v.attInv = 1.0 / 0.042
		v.maxAge = min(5.4, decay*3.6)
		v.dec1 = math.Exp(-dt / decay)
		v.dec2 = math.Exp(-dt / 0.45)
		v.h2Gain = 0.16 * (1.0 - 0.35*warmth)

	case 1: // Tibetan bronze singing bowl (non-integer flexural shell partials 1.0, 2.756, 5.404)
		v.attInv = 1.0 / 0.082
		v.maxAge = min(6.2, decay*3.8)
		f2 := freq * 2.756
		f3 := freq * 5.404
		s2, c2 := math.Sincos(twoPi * f2 * dt)
		s3, c3 := math.Sincos(twoPi * f3 * dt)
		// Subtle random phase offset on partials avoids mechanical phase-locking.
		p2 := float64(e.nextRand()&0xff) * (twoPi / 256.0)
		p3 := float64(e.nextRand()&0xff) * (twoPi / 256.0)
		i2, r2 := math.Sincos(p2)
		i3, r3 := math.Sincos(p3)
		v.r2, v.i2, v.c2, v.s2 = r2, i2, c2, s2
		v.r3, v.i3, v.c3, v.s3 = r3, i3, c3, s3

		// Hand-hammered bowl wall asymmetry creates slow quadrature stereo amplitude beating.
		beatHz := 0.72 + 0.68*float64(e.nextRand()&0xff)/255.0
		sb, cb := math.Sincos(twoPi * beatHz * dt)
		v.rb, v.ib, v.cb, v.sb = 1.0, 0.0, cb, sb

		v.dec1 = math.Exp(-dt / (decay * 1.12))
		v.dec2 = math.Exp(-dt / (decay * 0.66))
		v.dec3 = math.Exp(-dt / (decay * 0.28))
		v.dec4 = math.Exp(-dt / 0.012) // soft suede mallet touch
		v.feltLPAlpha = 1.0 - math.Exp(-twoPi*340.0*dt)
		v.feltGain = 0.042 * amp

		// Gentle frequency-dependent roll-off keeps high partials silky and airy, never harsh.
		v.h2Gain = (0.23 + 0.07*(1.0-warmth)) * clampF64(1.0-(f2-1700.0)/4200.0, 0.10, 1.0)
		v.h3Gain = (0.068 + 0.042*(1.0-warmth)) * clampF64(1.0-(f3-2100.0)/3400.0, 0.0, 1.0)
		if quietRead {
			v.h2Gain *= 0.48
			v.h3Gain = 0
		}

	default: // Warm muted felt piano (soft wool hammer transient + separated partial decays + unison stereo beat)
		v.attInv = 1.0 / 0.018
		v.maxAge = min(5.6, decay*3.6)

		// Gently detuned second unison string for organic upright felt-piano warmth & stereo width.
		beatHz := 0.42 + 0.36*float64(e.nextRand()&0xff)/255.0
		s2, c2 := math.Sincos(twoPi * (freq + beatHz) * dt)
		p2 := float64(e.nextRand()&0xff) * (twoPi / 256.0)
		i2, r2 := math.Sincos(p2)
		v.r2, v.i2, v.c2, v.s2 = r2, i2, c2, s2

		v.dec1 = math.Exp(-dt / decay)
		v.dec2 = math.Exp(-dt / (decay * 0.44))
		v.dec3 = math.Exp(-dt / (decay * 0.21))
		v.dec4 = math.Exp(-dt / 0.015) // ~15 ms wool-felt hammer thump transient

		feltCut := 520.0 + 380.0*(1.0-warmth)
		v.feltLPAlpha = 1.0 - math.Exp(-twoPi*feltCut*dt)
		v.feltGain = (0.095 + 0.055*(1.0-warmth)) * amp

		hiSoft := clampF64(1.0-(freq-320.0)/1100.0, 0.25, 1.0)
		v.h2Gain = (0.19 + 0.20*(1.0-warmth)) * hiSoft
		v.h3Gain = (0.065 + 0.075*(1.0-warmth)) * hiSoft * hiSoft
		v.h4Gain = 0.028 * (1.0 - warmth) * hiSoft * hiSoft
		if quietRead {
			v.h2Gain *= 0.62
			v.h3Gain *= 0.30
			v.h4Gain = 0
			v.feltGain *= 0.55
		}
	}
	return v
}

func (e *endlessSoundscape) spawnVoice(freq, amp, decay, pan float64, kind uint8) {
	slot := -1
	oldestAge := -1.0
	for i := range e.voices {
		if !e.voices[i].active {
			slot = i
			break
		}
		if e.voices[i].age > oldestAge {
			oldestAge = e.voices[i].age
			slot = i
		}
	}
	e.voices[slot] = e.buildVoice(freq, amp, decay, pan, kind)
}

func (e *endlessSoundscape) triggerStep(sc soundscapeSpec, meso, macro float64) {
	st := e.stepCount
	e.stepCount++

	// Euclidean-style warm sub-bass pulse on downbeats modulated by Pulse & scene scale.
	if st%4 == 0 && e.curPulse > 0.06 {
		beatTrigger := (st%8 == 0) || ((e.nextRand() & 3) != 0)
		if beatTrigger {
			bar := int((st / 8) % int64(len(sc.bassRoot)))
			pulseScale := sc.subPulseScale
			if pulseScale <= 0 {
				pulseScale = 0.75
			}
			amp := (0.055 + 0.13*e.curPulse) * pulseScale * (0.85 + 0.15*meso)
			e.spawnVoice(sc.bassRoot[bar], amp, 2.4+0.65*e.curWarm, 0.0, 2)
		}
	}

	// Reset/Breathe mode stays hushed: only occasional crystalline bowl chime on measure starts.
	if sc.isReset {
		if st%16 == 0 && len(sc.scale) > 0 {
			deg := int(e.nextRand() % uint64(len(sc.scale)))
			e.spawnVoice(sc.scale[deg], 0.065, 4.4, 0.0, 1)
		}
		return
	}

	// Micro + Meso density gate: keeps events organic across hours without repetition fatigue.
	effDens := clampF64(e.curDens*(0.75+0.25*meso), 0.04, 0.96)
	if sc.readingNotch > 0.5 {
		// Calm Reading keeps event density deliberately hushed to protect inner-voice reading.
		effDens *= 0.68
	}
	prob := effDens * 0.56
	if st%2 == 0 {
		prob = effDens * 0.78
	}
	r := float64(e.nextRand()&0xffff) / 65536.0
	if r >= prob || len(sc.scale) == 0 {
		return
	}

	// Controlled Markov transition: prefers stepwise intervals (-2..+2) over erratic jumps.
	deltaChoices := [7]int{-2, -1, -1, 0, 1, 1, 2}
	stepDelta := deltaChoices[int(e.nextRand()%uint64(len(deltaChoices)))]
	if (e.nextRand() & 7) == 0 {
		stepDelta *= 2
	}
	deg := e.markovDeg + stepDelta
	if deg < 0 {
		deg = -deg % len(sc.scale)
	}
	if deg >= len(sc.scale) {
		deg = len(sc.scale) - 1 - (deg % len(sc.scale))
	}
	// Calm Reading gently biases toward the warmer lower half of its scale.
	if sc.readingNotch > 0.5 && deg > len(sc.scale)/2 && (e.nextRand()&1) == 0 {
		deg -= 2
		if deg < 0 {
			deg = 0
		}
	}
	e.markovDeg = deg

	// Macro arc smoothly shifts timbre probability between warm felt piano and singing bowl.
	bowlProb := clampF64(sc.bowlBias+0.22*(macro-0.5), 0.08, 0.65)
	kind := uint8(0)
	if float64(e.nextRand()&0xff)/255.0 < bowlProb {
		kind = 1
	}

	stereoWidth := 0.42 + 0.26*meso
	if sc.id == "light_flow" {
		stereoWidth = 0.54 + 0.24*meso
	}
	pan := (float64(e.nextRand()&0xff)/127.5 - 1.0) * stereoWidth
	amp := (0.055 + 0.055*float64((e.nextRand()>>8)&0xf)/15.0) * sc.melodicGain
	decay := 2.6 + 1.6*float64((e.nextRand()>>12)&0xf)/15.0
	e.spawnVoice(sc.scale[deg], amp, decay, pan, kind)
}

func (e *endlessSoundscape) renderVoice(v *liveVoice, melL, melR, subL, subR *float64) {
	if !v.active {
		return
	}
	const dt = 1.0 / synthRate
	v.age += dt
	if v.age > v.maxAge {
		v.active = false
		return
	}

	v.env1 *= v.dec1
	if v.env1*v.amp < 0.00010 && v.age > 0.14 {
		v.active = false
		return
	}

	// Smoothstep attack envelope (C1 smooth at 0 and 1, zero onset click).
	att := v.age * v.attInv
	if att > 1.0 {
		att = 1.0
	}
	att = att * att * (3.0 - 2.0*att)

	// Rotate fundamental phasor (r1, i1).
	nr1 := v.r1*v.c1 - v.i1*v.s1
	ni1 := v.r1*v.s1 + v.i1*v.c1
	v.r1, v.i1 = nr1, ni1

	// Periodic quadratic Newton renormalization every 256 samples keeps unit radius exact.
	v.normTick++
	if (v.normTick & 0xff) == 0 {
		g1 := 1.5 - 0.5*(v.r1*v.r1+v.i1*v.i1)
		v.r1 *= g1
		v.i1 *= g1
		if v.kind != 2 {
			g2 := 1.5 - 0.5*(v.r2*v.r2+v.i2*v.i2)
			v.r2 *= g2
			v.i2 *= g2
		}
		if v.kind == 1 {
			g3 := 1.5 - 0.5*(v.r3*v.r3+v.i3*v.i3)
			v.r3 *= g3
			v.i3 *= g3
			gb := 1.5 - 0.5*(v.rb*v.rb+v.ib*v.ib)
			v.rb *= gb
			v.ib *= gb
		}
	}

	scale := att * v.amp
	switch v.kind {
	case 2: // Warm sub-bass pulse (kept dry/tight outside reverb)
		v.env2 *= v.dec2
		s2 := 2.0 * ni1 * nr1
		sig := (ni1*v.env1 + v.h2Gain*s2*v.env2) * scale
		*subL += sig * v.panL
		*subR += sig * v.panR

	case 1: // Tibetan bronze singing bowl (1.0, 2.756, 5.404 + quadrature stereo beat)
		nr2 := v.r2*v.c2 - v.i2*v.s2
		ni2 := v.r2*v.s2 + v.i2*v.c2
		v.r2, v.i2 = nr2, ni2

		nr3 := v.r3*v.c3 - v.i3*v.s3
		ni3 := v.r3*v.s3 + v.i3*v.c3
		v.r3, v.i3 = nr3, ni3

		nrb := v.rb*v.cb - v.ib*v.sb
		nib := v.rb*v.sb + v.ib*v.cb
		v.rb, v.ib = nrb, nib

		v.env2 *= v.dec2
		v.env3 *= v.dec3
		v.env4 *= v.dec4

		beatL := 0.86 + 0.14*nib
		beatR := 0.86 + 0.14*nrb
		ovBeatL := 0.78 + 0.22*nrb
		ovBeatR := 0.78 - 0.22*nib

		baseSig := ni1 * v.env1
		ovSig := v.h2Gain*ni2*v.env2 + v.h3Gain*ni3*v.env3

		var mallet float64
		if v.env4 > 0.002 {
			wn := xorshiftUnit(&e.rngState)
			v.feltLP1 += v.feltLPAlpha * (wn - v.feltLP1)
			v.feltLP2 += v.feltLPAlpha * (v.feltLP1 - v.feltLP2)
			fAtt := min(v.age*240.0, 1.0)
			mallet = v.feltLP2 * v.env4 * fAtt * v.feltGain
		}
		*melL += ((baseSig*beatL+ovSig*ovBeatL)*scale + mallet) * v.panL
		*melR += ((baseSig*beatR+ovSig*ovBeatR)*scale + mallet) * v.panR

	default: // Warm muted felt piano (wool hammer onset + separated partial decays + unison beat)
		nr2 := v.r2*v.c2 - v.i2*v.s2
		ni2 := v.r2*v.s2 + v.i2*v.c2
		v.r2, v.i2 = nr2, ni2

		s2 := 2.0 * ni1 * nr1
		c2 := nr1*nr1 - ni1*ni1
		s3 := ni1 * (2.0*c2 + 1.0)
		s4 := 2.0 * s2 * c2

		v.env2 *= v.dec2
		v.env3 *= v.dec3
		v.env4 *= v.dec4

		mainSig := (0.72*ni1*v.env1 + v.h2Gain*s2*v.env2 + v.h3Gain*s3*v.env3 + v.h4Gain*s4*v.env3) * scale
		uniSig := (0.28 * ni2 * v.env1) * scale

		var feltSig float64
		if v.env4 > 0.002 {
			wn := xorshiftUnit(&e.rngState)
			v.feltLP1 += v.feltLPAlpha * (wn - v.feltLP1)
			v.feltLP2 += v.feltLPAlpha * (v.feltLP1 - v.feltLP2)
			fAtt := min(v.age*320.0, 1.0)
			feltSig = v.feltLP2 * v.env4 * fAtt * v.feltGain
		}
		*melL += (mainSig+feltSig)*v.panL + uniSig*v.pan2L
		*melR += (mainSig+feltSig)*v.panR + uniSig*v.pan2R
	}
}

func (e *endlessSoundscape) fireChimeVoices() {
	freqs := [4]float64{293.66, 440.00, 587.33, 880.00}
	pans := [4]float64{-0.25, 0.25, -0.1, 0.1}
	for i := range 4 {
		e.chimeVoices[i] = e.buildVoice(freqs[i], 0.105/float64(1+i/2), 3.6+float64(i)*0.4, pans[i], 1)
	}
}

func (e *endlessSoundscape) renderFrame() (float64, float64) {
	p := e.snapshotParams()
	if p.fireChime {
		e.fireChimeVoices()
		p.fireChime = false
	}
	return e.renderSampleWithParams(p)
}

func (e *endlessSoundscape) renderBlockStereo(buf []float32) {
	frames := len(buf) / 2
	const chunk = 64
	for base := 0; base < frames; base += chunk {
		p := e.snapshotParams()
		if p.fireChime {
			e.fireChimeVoices()
			p.fireChime = false
		}
		end := min(base+chunk, frames)
		for i := base; i < end; i++ {
			l, r := e.renderSampleWithParams(p)
			buf[i*2] = float32(fastTanh(l*1.28) * 0.78)
			buf[i*2+1] = float32(fastTanh(r*1.28) * 0.78)
		}
	}
}

func (e *endlessSoundscape) renderSampleWithParams(p soundscapeParams) (float64, float64) {
	sc := soundscapes[p.sceneIdx]
	const dt = 1.0 / synthRate
	const twoPi = 2 * math.Pi

	// Smooth click-free Scene Crossfade / Glide on scene switches.
	if e.activeScene != p.sceneIdx {
		e.activeScene = p.sceneIdx
		if e.prevFade <= 0.02 {
			// Launch exact phase-preserving crossfade from the outgoing drone bank.
			e.prevDroneFreq = e.curDroneFreq
			e.prevDronePh = e.dronePh
			e.prevDronePhR = e.dronePhR
			e.prevDroneGain = e.curDroneGain * e.curFade
			e.prevFade = 1.0
			e.curFade = 0.0
			e.curDroneFreq = sc.drone
			e.curDroneGain = sc.droneGain
			e.dronePh = [3]float64{0, 0, 0}
			e.dronePhR = [3]float64{0, 0, 0}
		}
		// If already mid-crossfade (rapid switching), curDroneFreq/Gain smoothly glide below.
	}

	// 1-pole zipper-free smoothing (~38-60 ms).
	const smooth = 0.00055
	const sceneSmooth = 0.00038
	e.curDens += (p.td - e.curDens) * smooth
	e.curWarm += (p.tw - e.curWarm) * smooth
	e.curPulse += (p.tp - e.curPulse) * smooth
	e.curBreath += (p.tb - e.curBreath) * 0.00035

	e.curDroneFreq[0] += (sc.drone[0] - e.curDroneFreq[0]) * sceneSmooth
	e.curDroneFreq[1] += (sc.drone[1] - e.curDroneFreq[1]) * sceneSmooth
	e.curDroneFreq[2] += (sc.drone[2] - e.curDroneFreq[2]) * sceneSmooth
	e.curDroneGain += (sc.droneGain - e.curDroneGain) * sceneSmooth
	e.curBPM += (sc.bpm - e.curBPM) * sceneSmooth
	e.curMinCut += (sc.minCutoffHz - e.curMinCut) * sceneSmooth
	e.curMaxCut += (sc.maxCutoffHz - e.curMaxCut) * sceneSmooth
	e.curReadNotch += (sc.readingNotch - e.curReadNotch) * sceneSmooth
	e.curRevWet += (sc.reverbWet - e.curRevWet) * sceneSmooth
	e.curRevFB += (sc.reverbFB - e.curRevFB) * sceneSmooth
	e.curRevDamp += (sc.reverbDamp - e.curRevDamp) * sceneSmooth

	targetReset := 0.0
	if sc.isReset {
		targetReset = 1.0
	}
	e.curIsReset += (targetReset - e.curIsReset) * sceneSmooth

	if e.startFade < 1.0 {
		e.startFade += dt / 0.018 // ~18 ms silky startup ramp
		if e.startFade > 1.0 {
			e.startFade = 1.0
		}
	}

	const xfadeStep = dt / 0.85 // 850 ms crossfade
	if e.prevFade > 0 {
		e.prevFade -= xfadeStep
		if e.prevFade < 0 {
			e.prevFade = 0
		}
	}
	if e.curFade < 1.0 {
		e.curFade += xfadeStep
		if e.curFade > 1.0 {
			e.curFade = 1.0
		}
	}

	// Three-layer macro-evolution & organic drift clocks.
	e.lfoPh += twoPi * 0.085 * dt
	if e.lfoPh > twoPi {
		e.lfoPh -= twoPi
	}
	e.mesoPh += twoPi * (1.0 / 360.0) * dt // 6-minute tidal swell
	if e.mesoPh > twoPi {
		e.mesoPh -= twoPi
	}
	e.macroPh += twoPi * (1.0 / 3480.0) * dt // 58-minute harmonic color arc
	if e.macroPh > twoPi {
		e.macroPh -= twoPi
	}
	e.driftPh1 += twoPi * (1.0 / 23.7) * dt // slow warm analog detune drift
	if e.driftPh1 > twoPi {
		e.driftPh1 -= twoPi
	}
	e.driftPh2 += twoPi * (1.0 / 37.3) * dt // slow stereo width & phase drift
	if e.driftPh2 > twoPi {
		e.driftPh2 -= twoPi
	}

	// Control-rate refresh every 16 samples (~3000 Hz): updates slow LFO sines & LPF coefficient.
	if e.ctrlTick == 0 {
		e.meso = 0.5 + 0.5*math.Sin(e.mesoPh)
		e.macro = 0.5 + 0.5*math.Sin(e.macroPh)
		e.lfo = math.Sin(e.lfoPh)
		e.lfoPulse = math.Sin(e.lfoPh * 2.3)
		e.drift1 = math.Sin(e.driftPh1)
		e.drift2 = math.Sin(e.driftPh2)

		normalCut := e.curMaxCut - (e.curMaxCut-e.curMinCut)*e.curWarm
		resetCut := 420.0 + 2450.0*e.curBreath
		cutoffHz := normalCut*(1.0-e.curIsReset) + resetCut*e.curIsReset
		e.lpAlpha = 1.0 - math.Exp(-twoPi*cutoffHz*dt)
		e.ctrlTick = 16
	}
	e.ctrlTick--

	// Step sequencer clock (eighth-note grid).
	subSec := (60.0 / e.curBPM) * 0.5
	e.stepAccum += dt
	if e.stepAccum >= subSec {
		e.stepAccum -= subSec
		e.triggerStep(sc, e.meso, e.macro)
	}

	// Continuous breathing drone pad (smoothly blends normal vs Reset breath modulation).
	normalBreath := (0.74 + 0.26*e.lfo) * (1.0 - 0.16*e.curPulse*(0.5-0.5*e.lfoPulse))
	resetBreath := 0.42 + 0.68*e.curBreath
	droneBreath := normalBreath*(1.0-e.curIsReset) + resetBreath*e.curIsReset

	dShift := 0.0011 * e.drift1
	wShift := 0.00045 * e.drift2
	detuneL := [3]float64{1.0 - wShift, 1.0012 + dShift, 0.9988 - dShift}
	detuneR := [3]float64{1.0 + wShift, 0.9989 - dShift, 1.0011 + dShift}
	weights := [3]float64{1.0, 0.52 + 0.10*e.macro, 0.24 + 0.08*(1.0-e.macro)}
	phaseSpread := 0.16 + 0.14*e.drift2
	warm2 := 0.075 * (1.0 - 0.50*e.curWarm) * (1.0 - 0.78*e.curReadNotch)
	airBloom := 0.16 * e.curIsReset * e.curBreath * e.curBreath

	sCur := e.curFade * e.curFade * (3.0 - 2.0*e.curFade)
	var droneL, droneR float64
	for k := range 3 {
		incL := twoPi * e.curDroneFreq[k] * detuneL[k] * dt
		incR := twoPi * e.curDroneFreq[k] * detuneR[k] * dt
		e.dronePh[k] += incL
		if e.dronePh[k] > twoPi {
			e.dronePh[k] -= twoPi
		}
		e.dronePhR[k] += incR
		if e.dronePhR[k] > twoPi {
			e.dronePhR[k] -= twoPi
		}
		sL := math.Sin(e.dronePh[k])
		sR := math.Sin(e.dronePhR[k] + phaseSpread*float64(k+1))
		droneL += sL * weights[k]
		droneR += sR * weights[k]
		if k == 0 && warm2 > 0.002 {
			// Gentle analog 2nd-harmonic warmth on the root pad tone.
			droneL += math.Sin(2.0*e.dronePh[0]) * warm2
			droneR += math.Sin(2.0*e.dronePhR[0]+0.22) * warm2
		}
		if k == 2 && airBloom > 0.002 {
			// In Reset mode, upper harmonic air blooms gently on inhale and folds away on exhale.
			droneL += math.Sin(2.0*e.dronePh[2]) * airBloom
			droneR += math.Sin(2.0*e.dronePhR[2]+0.35) * airBloom
		}
	}
	droneL *= e.curDroneGain * droneBreath * sCur
	droneR *= e.curDroneGain * droneBreath * sCur

	// Outgoing drone bank fades smoothly to zero during Scene Crossfade (zero click).
	if e.prevFade > 0 {
		sPrev := e.prevFade * e.prevFade * (3.0 - 2.0*e.prevFade)
		var pL, pR float64
		for k := range 3 {
			e.prevDronePh[k] += twoPi * e.prevDroneFreq[k] * detuneL[k] * dt
			if e.prevDronePh[k] > twoPi {
				e.prevDronePh[k] -= twoPi
			}
			e.prevDronePhR[k] += twoPi * e.prevDroneFreq[k] * detuneR[k] * dt
			if e.prevDronePhR[k] > twoPi {
				e.prevDronePhR[k] -= twoPi
			}
			pL += math.Sin(e.prevDronePh[k]) * weights[k]
			pR += math.Sin(e.prevDronePhR[k]+phaseSpread*float64(k+1)) * weights[k]
		}
		droneL += pL * e.prevDroneGain * droneBreath * sPrev
		droneR += pR * e.prevDroneGain * droneBreath * sPrev
	}

	var melL, melR, subL, subR float64
	for i := range e.voices {
		e.renderVoice(&e.voices[i], &melL, &melR, &subL, &subR)
	}
	for i := range e.chimeVoices {
		e.renderVoice(&e.chimeVoices[i], &melL, &melR, &subL, &subR)
	}

	// Send felt piano, singing bowls, and upper drone warmth into the Wooden Hall stereo reverb;
	// keep sub-bass pulse tight and clean on the dry bus.
	rvDamp := float32(clampF64(e.curRevDamp+0.10*(e.curWarm-0.5), 0.26, 0.64))
	rvFB := float32(clampF64(e.curRevFB, 0.78, 0.91))
	wetL, wetR := e.reverb.process(melL+droneL*0.55, melR+droneR*0.55, rvFB, rvDamp)

	wet := clampF64(e.curRevWet, 0.22, 0.32)
	dryScale := 1.0 - 0.30*wet
	l := (droneL+melL+subL)*dryScale + wetL*wet
	r := (droneR+melR+subR)*dryScale + wetR*wet

	// Psychoacoustic inner-voice band carve (1.2-3.5 kHz) for Calm Reading & subtle warmth on Deep Work.
	if e.curReadNotch > 0.005 {
		_, bpL, _ := e.readNotchL.process(l, readNotchCoeffs, readNotchK)
		_, bpR, _ := e.readNotchR.process(r, readNotchCoeffs, readNotchK)
		notchScale := e.curReadNotch * readNotchK
		l -= notchScale * bpL
		r -= notchScale * bpR
	}

	// Two-stage stereo warmth low-pass filter (velvety high-frequency veil).
	alpha := e.lpAlpha
	e.lpL += alpha * (l - e.lpL)
	e.lpR += alpha * (r - e.lpR)
	e.lp2L += alpha * (e.lpL - e.lp2L)
	e.lp2R += alpha * (e.lpR - e.lp2R)
	return e.lp2L * e.startFade, e.lp2R * e.startFade
}

// ---------- Audio Engine v2: Track B (Seamless Procedural Ambient Bed) ----------

type ambientBedLayer struct {
	kind       bedKind
	activeKind bedKind
	curLevel   float64
	rngL       uint64
	rngR       uint64

	// Paul Kellet 7-pole pink noise filter state (L/R).
	b0L, b1L, b2L, b3L, b4L, b5L, b6L float64
	b0R, b1R, b2R, b3R, b4R, b5R, b6R float64

	// Leaky brown integrator & gentle sub-22 Hz DC blockers (L/R).
	brownL, brownR float64
	dcL, dcR       float64

	// Dual SVF filters per channel for Wind, Rain, Stream, and Ember sculpting.
	svf1L, svf1R svfState
	svf2L, svf2R svfState

	// Four mutually coprime slow phase accumulators (independent L/R breathing).
	modPhL1, modPhL2 float64
	modPhR1, modPhR2 float64

	// Control-rate cached SVF coefficients & slow sweep envelopes (updated every 16 samples).
	ctrlTick               uint8
	c1L, c1R, c2L, c2R     svfCoeffs
	swL1, swR1, swL2, swR2 float64

	// Rain midground smooth droplet impulses + delicate glass-pane micro-droplets.
	dropEnvL, dropEnvR   float64
	dropAttL, dropAttR   float64
	glassEnvL, glassEnvR float64
	glassPhL, glassPhR   float64
	glassIncL, glassIncR float64

	// Stream multi-band organic turbulence envelopes & pebble-brook bubble resonators.
	turbL1, turbL2 float64
	turbR1, turbR2 float64
	bubEnvL        float64
	bubEnvR        float64
	bubPhL, bubPhR float64
	bubIncL        float64
	bubIncR        float64

	// Ember hearth flame flicker & multi-scale charcoal crackle envelopes.
	flickerL, flickerR   float64
	crackleAL, crackleAR float64
	crackleBL, crackleBR float64
}

func newAmbientBedLayer(k bedKind, level float64, seedL, seedR uint64) ambientBedLayer {
	return ambientBedLayer{
		kind:     k,
		curLevel: clampF64(level, 0, 1),
		rngL:     seedL,
		rngR:     seedR,
		// Staggered initial phases ensure wide stereo decorrelation from frame 0.
		modPhL1: 0.3,
		modPhL2: 2.1,
		modPhR1: 3.8,
		modPhR2: 5.2,
	}
}

func (l *ambientBedLayer) renderWith(kind bedKind, targetLevel float64) (float64, float64) {
	l.kind = kind
	tgtLvl := targetLevel
	if kind == bedOff {
		tgtLvl = 0
	}
	l.curLevel += (tgtLvl - l.curLevel) * 0.0006
	if l.curLevel < 0.0002 {
		return 0, 0
	}

	if l.activeKind != kind {
		l.activeKind = kind
		l.ctrlTick = 0
		l.dropEnvL, l.dropEnvR = 0, 0
		l.dropAttL, l.dropAttR = 0, 0
		l.glassEnvL, l.glassEnvR = 0, 0
		l.bubEnvL, l.bubEnvR = 0, 0
		l.crackleAL, l.crackleAR = 0, 0
		l.crackleBL, l.crackleBR = 0, 0
	}

	wL := xorshiftUnit(&l.rngL)
	wR := xorshiftUnit(&l.rngR)
	rBitsL := l.rngL
	rBitsR := l.rngR

	l.b0L = 0.99886*l.b0L + wL*0.0555179
	l.b1L = 0.99332*l.b1L + wL*0.0750759
	l.b2L = 0.96900*l.b2L + wL*0.1538520
	l.b3L = 0.86650*l.b3L + wL*0.3104856
	l.b4L = 0.55000*l.b4L + wL*0.5329522
	l.b5L = -0.7616*l.b5L - wL*0.0168980
	pinkL := (l.b0L + l.b1L + l.b2L + l.b3L + l.b4L + l.b5L + l.b6L + wL*0.5362) * 0.045
	l.b6L = wL * 0.115926

	l.b0R = 0.99886*l.b0R + wR*0.0555179
	l.b1R = 0.99332*l.b1R + wR*0.0750759
	l.b2R = 0.96900*l.b2R + wR*0.1538520
	l.b3R = 0.86650*l.b3R + wR*0.3104856
	l.b4R = 0.55000*l.b4R + wR*0.5329522
	l.b5R = -0.7616*l.b5R - wR*0.0168980
	pinkR := (l.b0R + l.b1R + l.b2R + l.b3R + l.b4R + l.b5R + l.b6R + wR*0.5362) * 0.045
	l.b6R = wR * 0.115926

	l.brownL = (l.brownL + 0.022*wL) * 0.9965
	l.brownR = (l.brownR + 0.022*wR) * 0.9965
	// Gentle ~21 Hz DC blocker prevents sub-sonic rumble from eating headroom.
	l.dcL += 0.0028 * (l.brownL - l.dcL)
	l.dcR += 0.0028 * (l.brownR - l.dcR)
	brownCleanL := l.brownL - l.dcL
	brownCleanR := l.brownR - l.dcR

	const dt = 1.0 / synthRate
	const twoPi = 2 * math.Pi

	// Advance 4 coprime slow clocks (periods 11.3s, 19.7s for L; 13.1s, 23.3s for R).
	l.modPhL1 += twoPi * (1.0 / 11.3) * dt
	if l.modPhL1 > twoPi {
		l.modPhL1 -= twoPi
	}
	l.modPhL2 += twoPi * (1.0 / 19.7) * dt
	if l.modPhL2 > twoPi {
		l.modPhL2 -= twoPi
	}
	l.modPhR1 += twoPi * (1.0 / 13.1) * dt
	if l.modPhR1 > twoPi {
		l.modPhR1 -= twoPi
	}
	l.modPhR2 += twoPi * (1.0 / 23.3) * dt
	if l.modPhR2 > twoPi {
		l.modPhR2 -= twoPi
	}

	if l.ctrlTick == 0 {
		l.swL1 = 0.5 + 0.5*math.Sin(l.modPhL1)
		l.swL2 = 0.5 + 0.5*math.Sin(l.modPhL2)
		l.swR1 = 0.5 + 0.5*math.Sin(l.modPhR1)
		l.swR2 = 0.5 + 0.5*math.Sin(l.modPhR2)
		if kind == bedWind {
			// Independent L/R dual-band coprime SVF bandpass sweeps (warm pine boughs + airy canopy).
			fc1L := 260.0 + 580.0*l.swL1 + 120.0*l.swL2
			fc1R := 260.0 + 580.0*l.swR1 + 120.0*l.swR2
			fc2L := 720.0 + 960.0*l.swL2
			fc2R := 720.0 + 960.0*l.swR2
			l.c1L = makeSVFCoeffs(fc1L, 0.42)
			l.c1R = makeSVFCoeffs(fc1R, 0.42)
			l.c2L = makeSVFCoeffs(fc2L, 0.54)
			l.c2R = makeSVFCoeffs(fc2R, 0.54)
		}
		l.ctrlTick = 16
	}
	l.ctrlTick--

	var outL, outR float64
	switch kind {
	case bedPink:
		outL, outR = pinkL*1.02, pinkR*1.02

	case bedBrown:
		outL = brownCleanL*0.72 + pinkL*0.14
		outR = brownCleanR*0.72 + pinkR*0.14

	case bedRain:
		// Layer 1: Distant velvety pink+brown rain curtain gently breathing with slow weather drift.
		curtainL, _, _ := l.svf1L.process(pinkL, rainCurtainCoeffs, 1.41421356)
		curtainR, _, _ := l.svf1R.process(pinkR, rainCurtainCoeffs, 1.41421356)
		curtainL = curtainL*(0.88+0.15*l.swL1) + brownCleanL*0.17
		curtainR = curtainR*(0.88+0.15*l.swR1) + brownCleanR*0.17

		// Layer 2: Midground smooth foliage/slate droplet patter (bandpass-filtered pink impulses, zero harsh hiss).
		if (rBitsL & 0x1fff) == 0 {
			l.dropEnvL = 0.24 + 0.30*float64((rBitsL>>16)&0xff)/255.0
		}
		if (rBitsR & 0x1fff) == 0 {
			l.dropEnvR = 0.24 + 0.30*float64((rBitsR>>16)&0xff)/255.0
		}
		l.dropEnvL *= 0.9968
		l.dropEnvR *= 0.9968
		l.dropAttL += (l.dropEnvL - l.dropAttL) * 0.035
		l.dropAttR += (l.dropEnvR - l.dropAttR) * 0.035
		_, patL, _ := l.svf2L.process(pinkL*l.dropAttL, rainPatterCoeffs, 0.85)
		_, patR, _ := l.svf2R.process(pinkR*l.dropAttR, rainPatterCoeffs, 0.85)

		// Layer 3: Delicate glass-pane resonant micro-droplets with subtle Minnaert upward chirp.
		if (rBitsL & 0xffff) == 0 {
			l.glassEnvL = 0.038 + 0.026*float64((rBitsL>>24)&0xff)/255.0
			l.glassPhL = 0
			l.glassIncL = twoPi * (1550.0 + 1350.0*float64((rBitsL>>16)&0xff)/255.0) * dt
		}
		if (rBitsR & 0xffff) == 0 {
			l.glassEnvR = 0.038 + 0.026*float64((rBitsR>>24)&0xff)/255.0
			l.glassPhR = 0
			l.glassIncR = twoPi * (1550.0 + 1350.0*float64((rBitsR>>16)&0xff)/255.0) * dt
		}
		var glassL, glassR float64
		if l.glassEnvL > 0.0005 {
			l.glassPhL += l.glassIncL
			l.glassIncL = min(l.glassIncL*1.00018, twoPi*4200.0*dt)
			glassL = math.Sin(l.glassPhL) * l.glassEnvL
			l.glassEnvL *= 0.9984
		}
		if l.glassEnvR > 0.0005 {
			l.glassPhR += l.glassIncR
			l.glassIncR = min(l.glassIncR*1.00018, twoPi*4200.0*dt)
			glassR = math.Sin(l.glassPhR) * l.glassEnvR
			l.glassEnvR *= 0.9984
		}

		outL = curtainL*0.92 + patL*0.60 + glassL
		outR = curtainR*0.92 + patR*0.60 + glassR

	case bedWind:
		// Dual coprime slow-swept SVF bandpasses per ear: independent stereo pine-wind gusts.
		_, bp1L, _ := l.svf1L.process(pinkL, l.c1L, 0.42)
		_, bp1R, _ := l.svf1R.process(pinkR, l.c1R, 0.42)
		_, bp2L, _ := l.svf2L.process(pinkL, l.c2L, 0.54)
		_, bp2R, _ := l.svf2R.process(pinkR, l.c2R, 0.54)

		gustL := 0.48 + 0.54*(0.65*l.swL1+0.35*l.swL2)
		gustR := 0.48 + 0.54*(0.65*l.swR1+0.35*l.swR2)
		outL = bp1L*1.32*gustL + bp2L*0.50*(0.38+0.62*l.swL2) + brownCleanL*0.34*(0.55+0.45*l.swL1)
		outR = bp1R*1.32*gustR + bp2R*0.50*(0.38+0.62*l.swR2) + brownCleanR*0.34*(0.55+0.45*l.swR1)

	case bedStream:
		// Multi-band organic water turbulence (independent L/R low-passed stochastic swells) + stone murmur.
		uL2 := float64(int32((rBitsL>>16)&0xffff)-32768) / 32768.0
		uR2 := float64(int32((rBitsR>>16)&0xffff)-32768) / 32768.0
		l.turbL1 += 0.00038 * (wL*3.4 - l.turbL1)
		l.turbL2 += 0.00095 * (uL2*3.0 - l.turbL2)
		l.turbR1 += 0.00038 * (wR*3.4 - l.turbR1)
		l.turbR2 += 0.00095 * (uR2*3.0 - l.turbR2)
		mod1L := clampF64(0.86+l.turbL1*2.4+0.14*(l.swL1-0.5), 0.45, 1.38)
		mod2L := clampF64(0.82+l.turbL2*2.8, 0.38, 1.42)
		mod1R := clampF64(0.86+l.turbR1*2.4+0.14*(l.swR1-0.5), 0.45, 1.38)
		mod2R := clampF64(0.82+l.turbR2*2.8, 0.38, 1.42)

		lp1L, bp1L, _ := l.svf1L.process(pinkL, streamLowCoeffs, 0.95)
		lp1R, bp1R, _ := l.svf1R.process(pinkR, streamLowCoeffs, 0.95)
		_, bp2L, _ := l.svf2L.process(pinkL, streamHiCoeffs, 0.88)
		_, bp2R, _ := l.svf2R.process(pinkR, streamHiCoeffs, 0.88)

		// Delicate pebble-brook resonant bubble murmurs.
		if (rBitsL & 0x7fff) == 0 {
			l.bubEnvL = 0.028 + 0.022*float64((rBitsL>>24)&0xff)/255.0
			l.bubPhL = 0
			l.bubIncL = twoPi * (620.0 + 820.0*float64((rBitsL>>16)&0xff)/255.0) * dt
		}
		if (rBitsR & 0x7fff) == 0 {
			l.bubEnvR = 0.028 + 0.022*float64((rBitsR>>24)&0xff)/255.0
			l.bubPhR = 0
			l.bubIncR = twoPi * (620.0 + 820.0*float64((rBitsR>>16)&0xff)/255.0) * dt
		}
		var bubL, bubR float64
		if l.bubEnvL > 0.0005 {
			l.bubPhL += l.bubIncL
			l.bubIncL = min(l.bubIncL*1.00022, twoPi*2600.0*dt)
			bubL = math.Sin(l.bubPhL) * l.bubEnvL
			l.bubEnvL *= 0.9991
		}
		if l.bubEnvR > 0.0005 {
			l.bubPhR += l.bubIncR
			l.bubIncR = min(l.bubIncR*1.00022, twoPi*2600.0*dt)
			bubR = math.Sin(l.bubPhR) * l.bubEnvR
			l.bubEnvR *= 0.9991
		}

		outL = lp1L*0.74 + brownCleanL*0.26 + bp1L*0.70*mod1L + bp2L*0.44*mod2L + bubL
		outR = lp1R*0.74 + brownCleanR*0.26 + bp1R*0.70*mod1R + bp2R*0.44*mod2R + bubR

	case bedEmber:
		// Warm low-passed hearth glow with irregular stochastic flame flicker.
		l.flickerL += 0.00045 * (wL*3.2 - l.flickerL)
		l.flickerR += 0.00045 * (wR*3.2 - l.flickerR)
		flameL := clampF64(0.92+l.flickerL*1.8+0.10*(l.swL1-0.5), 0.68, 1.24)
		flameR := clampF64(0.92+l.flickerR*1.8+0.10*(l.swR1-0.5), 0.68, 1.24)

		glowL, _, _ := l.svf1L.process(brownCleanL*0.80+pinkL*0.24, emberGlowCoeffs, 1.35)
		glowR, _, _ := l.svf1R.process(brownCleanR*0.80+pinkR*0.24, emberGlowCoeffs, 1.35)

		// Multi-scale short charcoal crackles shaped through warm mid-high bandpass + soft limiter.
		if (rBitsL & 0x7fff) == 0 {
			l.crackleAL = 0.36 + 0.34*float64((rBitsL>>16)&0xff)/255.0
		}
		if (rBitsR & 0x7fff) == 0 {
			l.crackleAR = 0.36 + 0.34*float64((rBitsR>>16)&0xff)/255.0
		}
		if (rBitsL & 0x3fff) == 17 {
			l.crackleBL = 0.16 + 0.22*float64((rBitsL>>24)&0xff)/255.0
		}
		if (rBitsR & 0x3fff) == 17 {
			l.crackleBR = 0.16 + 0.22*float64((rBitsR>>24)&0xff)/255.0
		}
		l.crackleAL *= 0.9945
		l.crackleAR *= 0.9945
		l.crackleBL *= 0.9880
		l.crackleBR *= 0.9880

		rawPopL := wL * (l.crackleAL*0.68 + l.crackleBL*0.36)
		rawPopR := wR * (l.crackleAR*0.68 + l.crackleBR*0.36)
		_, bpPopL, _ := l.svf2L.process(rawPopL, emberPopCoeffs, 0.74)
		_, bpPopR, _ := l.svf2R.process(rawPopR, emberPopCoeffs, 0.74)
		popL := fastTanh(bpPopL*1.35) * 0.26
		popR := fastTanh(bpPopR*1.35) * 0.26

		outL = (glowL*0.66+brownCleanL*0.28)*flameL + pinkL*0.09 + popL
		outR = (glowR*0.66+brownCleanR*0.28)*flameR + pinkR*0.09 + popR
	}

	gain := l.curLevel * 0.95
	return outL * gain, outR * gain
}

type bedParams struct {
	primKind   bedKind
	primTarget float64
	secKind    bedKind
	secTarget  float64
	targetTone float64
}

// ambientBedSynth mixes up to two simultaneous procedural environmental texture
// layers (e.g. Rain + Ember or Wind + Stream) through a shared warm low-pass shaper.
type ambientBedSynth struct {
	mu         sync.Mutex
	primKind   bedKind
	primTarget float64
	secKind    bedKind
	secTarget  float64
	targetTone float64

	// Audio-thread-owned DSP state (zero lock contention / zero heap allocations).
	primary   ambientBedLayer
	secondary ambientBedLayer
	curTone   float64
	lpL, lpR  float64
	lpAlpha   float64
	ctrlTick  uint8
}

func newAmbientBedSynth(k bedKind, level, tone float64) *ambientBedSynth {
	lvl := clampF64(level, 0, 1)
	tn := clampF64(tone, 0, 1)
	cut := 6400.0 - 5200.0*tn
	return &ambientBedSynth{
		primKind:   k,
		primTarget: lvl,
		secKind:    bedOff,
		secTarget:  0,
		targetTone: tn,
		primary:    newAmbientBedLayer(k, lvl, 0x57e11b3d1234567, 0x9e3779b97f4a7c15),
		secondary:  newAmbientBedLayer(bedOff, 0, 0x243f6a8885a308d3, 0x13198a2e03707344),
		curTone:    tn,
		lpAlpha:    1.0 - math.Exp(-2*math.Pi*cut/synthRate),
	}
}

func (b *ambientBedSynth) Configure(k bedKind, level, tone float64) {
	b.mu.Lock()
	b.primKind = k
	b.primTarget = clampF64(level, 0, 1)
	b.targetTone = clampF64(tone, 0, 1)
	b.mu.Unlock()
}

func (b *ambientBedSynth) ConfigureSecondary(k bedKind, level float64) {
	b.mu.Lock()
	b.secKind = k
	b.secTarget = clampF64(level, 0, 1)
	b.mu.Unlock()
}

func (b *ambientBedSynth) snapshotParams() bedParams {
	b.mu.Lock()
	p := bedParams{
		primKind:   b.primKind,
		primTarget: b.primTarget,
		secKind:    b.secKind,
		secTarget:  b.secTarget,
		targetTone: b.targetTone,
	}
	b.mu.Unlock()
	return p
}

func xorshiftUnit(state *uint64) float64 {
	x := *state
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*state = x
	// Map top 24 bits to [-1, 1].
	return float64(int32(x>>40)-(1<<23)) / float64(1<<23)
}

func (b *ambientBedSynth) renderFrame() (float64, float64) {
	return b.renderSampleWithParams(b.snapshotParams())
}

func (b *ambientBedSynth) renderBlockStereo(buf []float32) {
	frames := len(buf) / 2
	const chunk = 64
	for base := 0; base < frames; base += chunk {
		p := b.snapshotParams()
		end := min(base+chunk, frames)
		for i := base; i < end; i++ {
			l, r := b.renderSampleWithParams(p)
			buf[i*2] = float32(l)
			buf[i*2+1] = float32(r)
		}
	}
}

func (b *ambientBedSynth) renderSampleWithParams(p bedParams) (float64, float64) {
	l1, r1 := b.primary.renderWith(p.primKind, p.primTarget)
	l2, r2 := b.secondary.renderWith(p.secKind, p.secTarget)

	l := l1 + l2
	r := r1 + r2
	if l == 0 && r == 0 {
		return 0, 0
	}

	b.curTone += (p.targetTone - b.curTone) * 0.0006
	if b.ctrlTick == 0 {
		cut := 6400.0 - 5200.0*b.curTone
		b.lpAlpha = 1.0 - math.Exp(-2*math.Pi*cut/synthRate)
		b.ctrlTick = 16
	}
	b.ctrlTick--

	b.lpL += b.lpAlpha * (l - b.lpL)
	b.lpR += b.lpAlpha * (r - b.lpR)
	// Gentle dual-layer ceiling prevents clipping when two beds run simultaneously.
	return fastTanh(b.lpL*1.12) * 0.86, fastTanh(b.lpR*1.12) * 0.86
}

// ---------- Audio Engine v2: Three-Track Master Mixer Bus ----------

// resampledTrack wraps a local file's audio.Decoder (44.1/48/96 kHz, mono/stereo)
// and streams stereo 48 kHz samples using a phase-continuous linear resampler,
// 2nd-order Butterworth anti-aliasing pre-filter when downsampling (srcRate > 48 kHz),
// ReplayGain normalization, and sub-sample-accurate position tracking.
type resampledTrack struct {
	src       audio.Decoder
	file      *os.File
	srcRate   int
	srcCh     int
	gain      float64
	rawBuf    []float32
	ringL     []float64
	ringR     []float64
	ringLen   int
	srcPos    float64
	baseFrame int64
	srcEOF    bool
	eof       bool
	readErr   error
	fadeIn    float64

	// Anti-aliasing 2nd-order Butterworth low-pass (active when srcRate > synthRate).
	useAA      bool
	aaB0, aaB1 float64
	aaB2       float64
	aaA1, aaA2 float64
	aaX1L      float64
	aaX2L      float64
	aaY1L      float64
	aaY2L      float64
	aaX1R      float64
	aaX2R      float64
	aaY1R      float64
	aaY2R      float64
}

const resampleChunkFrames = 2048

func newResampledTrack(dec audio.Decoder, f *os.File, replayGainDB float64, hasRG bool) *resampledTrack {
	g := 1.0
	if hasRG && !math.IsNaN(replayGainDB) && !math.IsInf(replayGainDB, 0) {
		g = clampF64(math.Pow(10, replayGainDB/20.0), 0.25, 2.0)
	}
	sr := max(dec.SampleRate(), 8000)
	ch := max(dec.Channels(), 1)
	rt := &resampledTrack{
		src:     dec,
		file:    f,
		srcRate: sr,
		srcCh:   ch,
		gain:    g,
		rawBuf:  make([]float32, resampleChunkFrames*ch),
		ringL:   make([]float64, resampleChunkFrames+1),
		ringR:   make([]float64, resampleChunkFrames+1),
	}
	if sr > synthRate {
		// 2nd-order Butterworth low-pass at ~20.5 kHz to suppress aliasing above 24 kHz Nyquist.
		fc := min(20500.0, 0.43*float64(synthRate))
		k := math.Tan(math.Pi * fc / float64(sr))
		norm := 1.0 / (1.0 + math.Sqrt2*k + k*k)
		rt.useAA = true
		rt.aaB0 = k * k * norm
		rt.aaB1 = 2.0 * rt.aaB0
		rt.aaB2 = rt.aaB0
		rt.aaA1 = 2.0 * (k*k - 1.0) * norm
		rt.aaA2 = (1.0 - math.Sqrt2*k + k*k) * norm
	}
	return rt
}

func (rt *resampledTrack) resetAA() {
	rt.aaX1L, rt.aaX2L, rt.aaY1L, rt.aaY2L = 0, 0, 0, 0
	rt.aaX1R, rt.aaX2R, rt.aaY1R, rt.aaY2R = 0, 0, 0, 0
}

func (rt *resampledTrack) filterAA(l, r float64) (float64, float64) {
	if math.IsNaN(l) || math.IsInf(l, 0) {
		l = 0
	}
	if math.IsNaN(r) || math.IsInf(r, 0) {
		r = 0
	}
	if !rt.useAA {
		return l, r
	}
	yL := rt.aaB0*l + rt.aaB1*rt.aaX1L + rt.aaB2*rt.aaX2L - rt.aaA1*rt.aaY1L - rt.aaA2*rt.aaY2L
	rt.aaX2L, rt.aaX1L = rt.aaX1L, l
	rt.aaY2L, rt.aaY1L = rt.aaY1L, yL

	yR := rt.aaB0*r + rt.aaB1*rt.aaX1R + rt.aaB2*rt.aaX2R - rt.aaA1*rt.aaY1R - rt.aaA2*rt.aaY2R
	rt.aaX2R, rt.aaX1R = rt.aaX1R, r
	rt.aaY2R, rt.aaY1R = rt.aaY1R, yR
	return yL, yR
}

func (rt *resampledTrack) close() {
	if rt.file != nil {
		_ = rt.file.Close()
		rt.file = nil
	}
}

func (rt *resampledTrack) seek(d time.Duration) error {
	target := int64(d.Seconds() * float64(rt.srcRate))
	if target < 0 {
		target = 0
	}
	if ln := rt.src.Len(); ln > 0 && target > ln {
		target = ln
	}
	if err := rt.src.SetPosition(target); err != nil {
		return err
	}
	rt.ringLen = 0
	rt.srcPos = 0
	rt.baseFrame = target
	rt.srcEOF = false
	rt.eof = false
	rt.readErr = nil
	rt.fadeIn = 0
	rt.resetAA()
	return nil
}

func (rt *resampledTrack) position() time.Duration {
	if rt.srcRate <= 0 {
		return 0
	}
	exactFrame := float64(rt.baseFrame) + rt.srcPos
	if exactFrame < 0 {
		exactFrame = 0
	}
	return time.Duration(exactFrame / float64(rt.srcRate) * float64(time.Second))
}

func (rt *resampledTrack) fillSrc() bool {
	if rt.srcEOF {
		return false
	}
	keep := 0
	if rt.ringLen > 0 {
		// Preserve the final sample as overlap frame 0 so fractional phase and linear
		// interpolation remain 100% continuous across source buffer refills.
		rt.ringL[0] = rt.ringL[rt.ringLen-1]
		rt.ringR[0] = rt.ringR[rt.ringLen-1]
		shift := rt.ringLen - 1
		rt.srcPos -= float64(shift)
		rt.baseFrame += int64(shift)
		keep = 1
	}

	n, err := rt.src.Read(rt.rawBuf)
	frames := n / rt.srcCh
	for i := range frames {
		var l0, r0 float64
		if rt.srcCh == 1 {
			l0 = float64(rt.rawBuf[i])
			r0 = l0
		} else {
			base := i * rt.srcCh
			l0 = float64(rt.rawBuf[base])
			r0 = float64(rt.rawBuf[base+1])
		}
		l0, r0 = rt.filterAA(l0, r0)
		rt.ringL[keep+i] = l0
		rt.ringR[keep+i] = r0
	}
	rt.ringLen = keep + frames
	if err != nil {
		if errors.Is(err, io.EOF) {
			rt.srcEOF = true
		} else {
			// Mid-playback decode/I/O failure: surface error distinctly instead of
			// faking normal EOF so playback pauses instead of retrying in a loop.
			rt.readErr = err
			rt.srcEOF = true
			if frames == 0 {
				rt.eof = true
			}
		}
	}
	return frames > 0
}

func (rt *resampledTrack) readFrame() (float64, float64, bool, error) {
	if rt.eof {
		return 0, 0, false, rt.readErr
	}
	if rt.ringLen == 0 {
		if !rt.fillSrc() {
			rt.eof = true
			return 0, 0, false, rt.readErr
		}
	}
	for int(rt.srcPos)+1 >= rt.ringLen && !rt.srcEOF {
		if !rt.fillSrc() {
			break
		}
	}

	idx := int(rt.srcPos)
	if idx < 0 {
		idx = 0
	}
	if idx >= rt.ringLen {
		rt.eof = true
		return 0, 0, false, rt.readErr
	}

	var l0, r0 float64
	if idx+1 < rt.ringLen {
		frac := rt.srcPos - float64(idx)
		l0 = rt.ringL[idx] + (rt.ringL[idx+1]-rt.ringL[idx])*frac
		r0 = rt.ringR[idx] + (rt.ringR[idx+1]-rt.ringR[idx])*frac
	} else {
		l0 = rt.ringL[idx]
		r0 = rt.ringR[idx]
	}

	rt.srcPos += float64(rt.srcRate) / float64(synthRate)
	if rt.srcEOF && int(rt.srcPos) >= rt.ringLen {
		rt.eof = true
	}

	if rt.fadeIn < 1.0 {
		rt.fadeIn = min(1.0, rt.fadeIn+1.0/1600.0) // ~33ms click-free fade in
	}
	return l0 * rt.gain * rt.fadeIn, r0 * rt.gain * rt.fadeIn, true, nil
}

// mixerBusDecoder is Swell Audio Engine v2's unified three-track stereo 48 kHz
// master decoder feeding meteringDecoder and mygo/audio.Player.
type mixerBusDecoder struct {
	soundscape *endlessSoundscape
	bed        *ambientBedSynth

	mu           sync.Mutex
	mode         coreMode
	local        *resampledTrack
	onLocalEnd   func(epoch uint64, readErr error)
	soundGain    float64
	localGain    float64
	localEndedCB bool
	localEpoch   uint64
}

//go:noinline
func dispatchLocalEnd(cb func(uint64, error), epoch uint64, readErr error) {
	go cb(epoch, readErr)
}

func newMixerBusDecoder(sc *endlessSoundscape, bed *ambientBedSynth, mode coreMode) *mixerBusDecoder {
	sg, lg := 1.0, 0.0
	if mode == modeLibrary {
		sg, lg = 0.0, 1.0
	}
	return &mixerBusDecoder{
		soundscape: sc,
		bed:        bed,
		mode:       mode,
		soundGain:  sg,
		localGain:  lg,
	}
}

func (m *mixerBusDecoder) SampleRate() int         { return synthRate }
func (m *mixerBusDecoder) Channels() int           { return 2 }
func (m *mixerBusDecoder) Len() int64              { return -1 } // Endless stream
func (m *mixerBusDecoder) SetPosition(int64) error { return nil }

func (m *mixerBusDecoder) SetMode(mode coreMode) {
	m.mu.Lock()
	m.mode = mode
	m.mu.Unlock()
}

func (m *mixerBusDecoder) SetLocalTrack(rt *resampledTrack, onEnd func(epoch uint64, readErr error)) uint64 {
	m.mu.Lock()
	old := m.local
	m.localEpoch++
	epoch := m.localEpoch
	m.local = rt
	m.onLocalEnd = onEnd
	m.localEndedCB = false
	m.mu.Unlock()
	if old != nil {
		old.close()
	}
	return epoch
}

func (m *mixerBusDecoder) SeekLocal(d time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.local == nil {
		return nil
	}
	if err := m.local.seek(d); err != nil {
		return err
	}
	m.localEpoch++
	m.localEndedCB = false
	return nil
}

func (m *mixerBusDecoder) LocalEOFState() (epoch uint64, atEOF bool, readErr error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.local == nil {
		return m.localEpoch, false, nil
	}
	return m.localEpoch, m.local.eof, m.local.readErr
}

func (m *mixerBusDecoder) LocalPosition() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.local == nil {
		return 0
	}
	return m.local.position()
}

func (m *mixerBusDecoder) Close() {
	m.mu.Lock()
	old := m.local
	m.localEpoch++
	m.local = nil
	m.onLocalEnd = nil
	m.localEndedCB = false
	m.mu.Unlock()
	if old != nil {
		old.close()
	}
}

func (m *mixerBusDecoder) Read(buf []float32) (int, error) {
	frames := len(buf) / 2
	var fireEnd func(uint64, error)
	var fireEpoch uint64
	var fireErr error

	m.mu.Lock()
	mode := m.mode
	local := m.local
	tgtSound, tgtLocal := 1.0, 0.0
	if mode == modeLibrary {
		tgtSound, tgtLocal = 0.0, 1.0
	}

	const chunk = 64
	for base := 0; base < frames; base += chunk {
		scParams := m.soundscape.snapshotParams()
		if scParams.fireChime {
			m.soundscape.fireChimeVoices()
			scParams.fireChime = false
		}
		bParams := m.bed.snapshotParams()

		end := min(base+chunk, frames)
		for i := base; i < end; i++ {
			// Smooth ~0.35s crossfade between Soundscape Mode and Local Library Mode.
			m.soundGain += (tgtSound - m.soundGain) * 0.00018
			m.localGain += (tgtLocal - m.localGain) * 0.00018

			var sumL, sumR float64

			// Track A: Endless Procedural Soundscape
			if m.soundGain > 0.0005 {
				sl, sr := m.soundscape.renderSampleWithParams(scParams)
				sumL += sl * m.soundGain
				sumR += sr * m.soundGain
			}

			// Track B: Continuous Ambient Bed (never interrupted by local track gaps!)
			bl, br := m.bed.renderSampleWithParams(bParams)
			sumL += bl
			sumR += br

			// Track C: Local Lossless Track (Mode 2)
			if local != nil && m.localGain > 0.0005 {
				ll, lr, ok, readErr := local.readFrame()
				if ok {
					sumL += ll * m.localGain
					sumR += lr * m.localGain
				} else if !m.localEndedCB && m.onLocalEnd != nil {
					m.localEndedCB = true
					fireEnd = m.onLocalEnd
					fireEpoch = m.localEpoch
					fireErr = readErr
				}
			}

			if math.IsNaN(sumL) || math.IsInf(sumL, 0) {
				sumL = 0
			}
			if math.IsNaN(sumR) || math.IsInf(sumR, 0) {
				sumR = 0
			}
			// Master soft-clip limiter for silky headroom across all 3 tracks (strictly <= 0.78).
			buf[i*2] = float32(fastTanh(sumL*1.28) * 0.78)
			buf[i*2+1] = float32(fastTanh(sumR*1.28) * 0.78)
		}
	}
	m.mu.Unlock()

	if fireEnd != nil {
		dispatchLocalEnd(fireEnd, fireEpoch, fireErr)
	}
	return frames * 2, nil
}

// newZenSynth constructs a finite-duration decoder for built-in Garden Hours library pieces.
type finiteSoundscape struct {
	inner      *endlessSoundscape
	totalFrame int64
	frame      int64
}

func newZenSynth(presetIdx int, dur time.Duration) audio.Decoder {
	if presetIdx < 0 || presetIdx >= len(soundscapes) {
		presetIdx = 0
	}
	sc := soundscapes[presetIdx]
	return &finiteSoundscape{
		inner:      newEndlessSoundscape(presetIdx, sc.baseDensity, sc.baseWarmth, sc.basePulse),
		totalFrame: int64(dur.Seconds() * synthRate),
	}
}

func (f *finiteSoundscape) SampleRate() int { return synthRate }
func (f *finiteSoundscape) Channels() int   { return 2 }
func (f *finiteSoundscape) Len() int64      { return f.totalFrame }
func (f *finiteSoundscape) SetPosition(frame int64) error {
	if frame < 0 {
		frame = 0
	}
	if frame > f.totalFrame {
		frame = f.totalFrame
	}
	f.frame = frame
	return nil
}

func (f *finiteSoundscape) Read(buf []float32) (int, error) {
	if f.frame >= f.totalFrame {
		return 0, io.EOF
	}
	frames := len(buf) / 2
	if int64(frames) > f.totalFrame-f.frame {
		frames = int(f.totalFrame - f.frame)
	}
	f.inner.renderBlockStereo(buf[:frames*2])
	f.frame += int64(frames)
	if f.frame >= f.totalFrame {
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
	if tags.hasReplayGain {
		quality += " · ReplayGain"
	}

	return track{
		id:            "file:" + path,
		title:         title,
		artist:        artist,
		albumArtist:   albumArtist,
		album:         album,
		albumKey:      makeAlbumKey(albumArtist, album, false),
		year:          year,
		trackNo:       trackNo,
		discNo:        discNo,
		quality:       quality,
		duration:      dur,
		path:          path,
		replayGainDB:  tags.replayGainDB,
		hasReplayGain: tags.hasReplayGain,
		modTimeUnix:   info.ModTime().Unix(),
		size:          info.Size(),
		cover:         coverBmp,
		coverRaw:      coverRaw,
	}, nil
}

func formatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds() + 0.001)
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, (sec%3600)/60, sec%60)
	}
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
