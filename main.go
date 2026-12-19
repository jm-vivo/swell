package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var (
	//go:embed glass.kage
	glassSource string

	//go:embed assets/garden.jpg
	gardenJPG []byte
	//go:embed assets/cover_stone.jpg
	coverStoneJPG []byte
	//go:embed assets/cover_moss.jpg
	coverMossJPG []byte
	//go:embed assets/cover_koi.jpg
	coverKoiJPG []byte

	glassShader = shader.MustCompile(glassSource)
)

const (
	defaultWinW = 1280
	defaultWinH = 800
	minWinW     = 760
	minWinH     = 600

	initialTrackPos = 48 * time.Second // 0:48 / -3:04 (20.7% of 3:52)
	initialVolume   = 0.58             // 58%
	maxParallaxUV   = 0.011            // +-1.1% (~14 px at 1280x800)
)

type playerApp struct {
	win *mygo.Window
	c   *ui.Context

	// Embedded GPU textures.
	gardenBmp *ui.Bitmap

	// Shader uniform slots (zero allocations per frame).
	shaderVals  *shader.Values
	uCardRect   shader.Uniform
	uRadius     shader.Uniform
	uParallax   shader.Uniform
	uWaveGain   shader.Uniform
	uGlow       shader.Uniform
	shaderOnCPU bool

	// Elements & frame loop.
	root   ui.Element
	cardEl ui.Element
	dotsEl ui.Element
	progEl ui.Element
	volEl  ui.Element
	loop   *ui.FrameLoop

	// 2D wave simulation & damped background parallax.
	wave              *waveField
	parX, parY        float32
	parTX, parYTarget float32
	hasPtr            bool
	lastPtrU          float32
	lastPtrV          float32
	lastPtrTime       time.Time

	// Audio-reactive visuals (9-dot indicator + beat raindrop onset detector).
	bands         [9]float32
	glow          float32
	prevBass      float32
	prevChime     float32
	bassAvg       float32
	chimeAvg      float32
	lastBassDrop  time.Time
	lastChimeDrop time.Time
	dropSeq       uint64
	rng           *rand.Rand

	// Library & playback state signals.
	tracks         []track
	remoteAlbums   []remoteAlbum
	tracksRev      *ui.Signal[int]
	activeAlbum    *ui.Signal[string]
	savedAlbumKey  string
	showAlbums        *ui.Signal[bool]
	enteredFromAlbums *ui.Signal[bool]
	albumFilter       *ui.Signal[string] // "" = all albums, else an iTunes catalog name
	loadingMsg     *ui.Signal[string]
	currentIdx     *ui.Signal[int]
	playing        *ui.Signal[bool]
	position       *ui.Signal[time.Duration]
	duration       *ui.Signal[time.Duration]
	volume         *ui.Signal[float64]
	muted          *ui.Signal[bool]
	lastVolume     float64
	draggingProg   bool
	draggingVol    bool
	hoverProg      bool
	hoverVol       bool
	dropHover      *ui.Signal[bool]
	libraryPath    string
	libraryFolders []string
	covers         *coverCache
	itunes         *itunesClient
	playSeq        uint64
	catalogStarted bool

	// Active audio stream (nil until user plays or seeks a live audio session).
	audioMu       sync.Mutex
	audioPlayer   *audio.Player
	audioMeter    *meteringDecoder
	audioFile     *os.File
	audioTrackIdx int
	audioGen      uint64
	releaseNP     func()

	// Disable real OS audio output during headless tests/renders.
	headless    bool
	forceShader bool
	freezeTick  bool
}

func mustBitmap(data []byte) *ui.Bitmap {
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return b
}

func newPlayerApp(headless bool) *playerApp {
	garden := mustBitmap(gardenJPG)
	stone := mustBitmap(coverStoneJPG)
	moss := mustBitmap(coverMossJPG)
	koi := mustBitmap(coverKoiJPG)

	initialTracks := []track{
		{
			id:          "zen-raked-light",
			title:       "Raked Light",
			artist:      "Kiln & Moss",
			albumArtist: "Kiln & Moss",
			album:       "Garden Hours",
			albumKey:    builtinAlbumKey,
			trackNo:     1,
			discNo:      1,
			quality:     "Hi-res · 24-bit / 96 kHz",
			duration:    3*time.Minute + 52*time.Second,
			preset:      0,
			builtin:     true,
			cover:       stone,
			coverRaw:    coverStoneJPG,
		},
		{
			id:          "zen-stone-then-water",
			title:       "Stone, Then Water",
			artist:      "Kiln & Moss",
			albumArtist: "Kiln & Moss",
			album:       "Garden Hours",
			albumKey:    builtinAlbumKey,
			trackNo:     2,
			discNo:      1,
			quality:     "Hi-res · 24-bit / 96 kHz",
			duration:    4*time.Minute + 6*time.Second,
			preset:      1,
			builtin:     true,
			cover:       stone,
			coverRaw:    coverStoneJPG,
		},
		{
			id:          "zen-moss-hours",
			title:       "Moss Hours",
			artist:      "Kiln & Moss",
			albumArtist: "Kiln & Moss",
			album:       "Garden Hours",
			albumKey:    builtinAlbumKey,
			trackNo:     3,
			discNo:      1,
			quality:     "Hi-res · 24-bit / 96 kHz",
			duration:    3*time.Minute + 18*time.Second,
			preset:      2,
			builtin:     true,
			cover:       moss,
			coverRaw:    coverMossJPG,
		},
		{
			id:          "zen-late-koi",
			title:       "Late Koi",
			artist:      "Kiln & Moss",
			albumArtist: "Kiln & Moss",
			album:       "Garden Hours",
			albumKey:    builtinAlbumKey,
			trackNo:     4,
			discNo:      1,
			quality:     "Hi-res · 24-bit / 96 kHz",
			duration:    2*time.Minute + 47*time.Second,
			preset:      3,
			builtin:     true,
			cover:       koi,
			coverRaw:    coverKoiJPG,
		},
	}

	libPath := ""
	cacheDir := ""
	if !headless {
		libPath = defaultLibraryPath()
		cacheDir = defaultITunesCacheDir()
	}

	a := &playerApp{
		gardenBmp:     garden,
		shaderVals:    glassShader.NewValues(),
		uCardRect:     glassShader.Uniform("CardRect"),
		uRadius:       glassShader.Uniform("Radius"),
		uParallax:     glassShader.Uniform("Parallax"),
		uWaveGain:     glassShader.Uniform("WaveGain"),
		uGlow:         glassShader.Uniform("Glow"),
		wave:          newWaveField(),
		rng:           rand.New(rand.NewPCG(0x57e11, 0x2026)),
		tracks:        initialTracks,
		tracksRev:     ui.NewSignal(0),
		activeAlbum:       ui.NewSignal(builtinAlbumKey),
		showAlbums:        ui.NewSignal(false),
		enteredFromAlbums: ui.NewSignal(false),
		albumFilter:       ui.NewSignal(""),
		loadingMsg:    ui.NewSignal(""),
		currentIdx:    ui.NewSignal(0),
		playing:       ui.NewSignal(false),
		position:      ui.NewSignal(initialTrackPos),
		duration:      ui.NewSignal(initialTracks[0].duration),
		volume:        ui.NewSignal(initialVolume),
		muted:         ui.NewSignal(false),
		lastVolume:    initialVolume,
		dropHover:     ui.NewSignal(false),
		libraryPath:   libPath,
		covers:        newCoverCache(),
		itunes:        newITunesClient(itunesBaseURL, cacheDir),
		audioTrackIdx: -1,
		headless:      headless,
	}
	if libPath != "" {
		a.loadLibrary()
	}
	return a
}

func (a *playerApp) trackList(tracked bool) []track {
	if tracked {
		a.tracksRev.Get()
	}
	return a.tracks
}

func (a *playerApp) albums(tracked bool) []albumSummary {
	return buildAlbumSummaries(a.trackList(tracked), a.remoteAlbums)
}

func (a *playerApp) currentTrack(tracked bool) track {
	list := a.trackList(tracked)
	var idx int
	if tracked {
		idx = a.currentIdx.Get()
	} else {
		idx = a.currentIdx.Peek()
	}
	if len(list) == 0 {
		return track{}
	}
	if idx < 0 || idx >= len(list) {
		idx = 0
	}
	return list[idx]
}

// albumTrackIndices returns indices of tracks belonging to albumKey in album order.
func (a *playerApp) albumTrackIndices(albumKey string, tracked bool) []int {
	list := a.trackList(tracked)
	out := make([]int, 0, len(list))
	for i, tr := range list {
		if albumKey == "" || tr.albumKey == albumKey {
			out = append(out, i)
		}
	}
	return out
}

// queueIndices returns upcoming tracks within the active album (or all tracks of the
// selected album when the currently playing track belongs to another album).
func (a *playerApp) queueIndices(tracked bool) []int {
	var albumKey string
	var curIdx int
	if tracked {
		albumKey = a.activeAlbum.Get()
		curIdx = a.currentIdx.Get()
	} else {
		albumKey = a.activeAlbum.Peek()
		curIdx = a.currentIdx.Peek()
	}
	inAlbum := a.albumTrackIndices(albumKey, tracked)
	if len(inAlbum) == 0 {
		inAlbum = a.albumTrackIndices("", tracked)
	}
	pos := slices.Index(inAlbum, curIdx)
	if pos < 0 {
		return inAlbum
	}
	if len(inAlbum) <= 1 {
		return nil
	}
	out := make([]int, 0, len(inAlbum)-1)
	for off := 1; off < len(inAlbum); off++ {
		out = append(out, inAlbum[(pos+off)%len(inAlbum)])
	}
	return out
}

func (a *playerApp) loadLibrary() {
	lib, err := loadStoredLibrary(a.libraryPath)
	if err != nil {
		return
	}
	a.savedAlbumKey = lib.ActiveAlbum
	a.libraryFolders = append([]string(nil), lib.Folders...)
	if len(lib.Tracks) == 0 {
		return
	}
	loaded := make([]track, 0, len(lib.Tracks))
	for _, st := range lib.Tracks {
		if st.Path == "" {
			continue
		}
		if _, statErr := os.Stat(st.Path); statErr != nil {
			continue
		}
		loaded = append(loaded, st.toTrack())
	}
	if len(loaded) == 0 {
		return
	}

	next := append(append([]track(nil), a.tracks...), loaded...)
	sortTracksInPlace(next)
	a.tracks = next
	a.tracksRev.Update(func(n int) int { return n + 1 })

	targetAlbum := lib.ActiveAlbum
	inAlbum := a.albumTrackIndices(targetAlbum, false)
	if len(inAlbum) == 0 && !strings.HasPrefix(targetAlbum, "itunes::") {
		for _, alb := range buildAlbumSummaries(a.tracks, a.remoteAlbums) {
			if !alb.builtin && !alb.remote {
				targetAlbum = alb.key
				inAlbum = a.albumTrackIndices(targetAlbum, false)
				break
			}
		}
	}
	if len(inAlbum) > 0 {
		a.activeAlbum.Set(targetAlbum)
		first := inAlbum[0]
		a.currentIdx.Set(first)
		a.duration.Set(a.tracks[first].duration)
		if !a.tracks[first].builtin {
			a.position.Set(0)
		}
	}
}

func (a *playerApp) saveLibrary() {
	if a.libraryPath == "" {
		return
	}
	stored := storedLibrary{
		Version:     libraryVersion,
		ActiveAlbum: a.activeAlbum.Peek(),
		Folders:     append([]string(nil), a.libraryFolders...),
	}
	for _, tr := range a.tracks {
		if tr.builtin || tr.path == "" {
			continue
		}
		stored.Tracks = append(stored.Tracks, toStoredTrack(tr))
	}
	_ = saveStoredLibrary(a.libraryPath, stored)
}

// hydrateStartupLibrary loads artwork for restored local albums, rescans
// remembered folders, and fetches the subscribed artists' official iTunes catalogs.
func (a *playerApp) hydrateStartupLibrary() {
	if a.headless {
		return
	}
	if !a.catalogStarted {
		a.catalogStarted = true
		go a.fetchITunesCatalogs()
	}

	type coverJob struct {
		albumKey string
		path     string
	}
	seen := map[string]bool{}
	var jobs []coverJob
	for _, tr := range a.tracks {
		if tr.builtin || tr.cover != nil || tr.path == "" || seen[tr.albumKey] {
			continue
		}
		seen[tr.albumKey] = true
		jobs = append(jobs, coverJob{albumKey: tr.albumKey, path: tr.path})
	}
	folders := append([]string(nil), a.libraryFolders...)
	if len(jobs) == 0 && len(folders) == 0 {
		return
	}

	go func() {
		cache := newCoverCache()
		type resolvedCover struct {
			albumKey string
			bmp      *ui.Bitmap
			raw      []byte
		}
		var resolved []resolvedCover
		for _, j := range jobs {
			tags := readAudioTags(j.path, true)
			var bmp *ui.Bitmap
			var raw []byte
			if len(tags.cover) > 0 {
				raw = tags.cover
				bmp = cache.decode(raw)
			} else {
				bmp, raw = cache.folderCover(filepath.Dir(j.path))
			}
			if bmp != nil {
				resolved = append(resolved, resolvedCover{albumKey: j.albumKey, bmp: bmp, raw: raw})
			}
		}
		if len(resolved) > 0 && a.c != nil {
			a.c.Post(func() {
				byAlbum := make(map[string]resolvedCover, len(resolved))
				for _, rc := range resolved {
					byAlbum[rc.albumKey] = rc
				}
				changed := false
				for i := range a.tracks {
					if a.tracks[i].cover == nil {
						if rc, ok := byAlbum[a.tracks[i].albumKey]; ok {
							a.tracks[i].cover = rc.bmp
							a.tracks[i].coverRaw = rc.raw
							changed = true
						}
					}
				}
				if changed {
					a.tracksRev.Update(func(n int) int { return n + 1 })
				}
			})
		}
		if len(folders) > 0 && a.c != nil {
			a.c.Post(func() { a.importPaths(folders, false, true) })
		}
	}()
}

func (a *playerApp) fetchITunesCatalogs() {
	if a.itunes == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var savedCID int64
	if strings.HasPrefix(a.savedAlbumKey, "itunes::") {
		if cid, err := strconv.ParseInt(strings.TrimPrefix(a.savedAlbumKey, "itunes::"), 10, 64); err == nil && cid > 0 {
			savedCID = cid
		}
	}

	// Fetch every subscribed artist (周杰倫, Beyond, …). One artist failing (offline,
	// rate limited) never blocks the others.
	var albums []remoteAlbum
	var batchIDs []int64
	byCollection := map[int64][]track{}
	for ci, cat := range artistCatalogs {
		als, err := a.itunes.fetchCatalogAlbums(ctx, cat, ci)
		if err != nil || len(als) == 0 {
			continue
		}
		albums = append(albums, als...)
		// Preload featured albums plus the saved remote album when it belongs here.
		ids := append([]int64(nil), cat.featured...)
		if savedCID > 0 && !slices.Contains(ids, savedCID) && slices.ContainsFunc(als, func(r remoteAlbum) bool { return r.collectionID == savedCID }) {
			ids = append(ids, savedCID)
		}
		batchIDs = append(batchIDs, ids...)
		if trs, err := a.itunes.fetchAlbumsTracks(ctx, ids); err == nil {
			maps.Copy(byCollection, trs)
		}
	}
	if len(albums) == 0 {
		return
	}

	applyCatalog := func() {
		curID := a.currentTrack(false).id
		hasLocal := false
		for _, tr := range a.tracks {
			if !tr.builtin && !tr.isRemote() {
				hasLocal = true
				break
			}
		}

		// Merge remote album list & loaded tracks.
		for i := range albums {
			if trs := byCollection[albums[i].collectionID]; len(trs) > 0 {
				albums[i].loaded = true
				albums[i].trackCount = len(trs)
			}
		}
		a.remoteAlbums = albums

		existingID := make(map[string]bool, len(a.tracks))
		for _, tr := range a.tracks {
			existingID[tr.id] = true
		}
		for _, trs := range byCollection {
			for _, tr := range trs {
				if !existingID[tr.id] {
					a.tracks = append(a.tracks, tr)
					existingID[tr.id] = true
				}
			}
		}
		sortTracksInPlace(a.tracks)
		a.tracksRev.Update(func(n int) int { return n + 1 })

		// Re-anchor currentIdx after sorting.
		for i, tr := range a.tracks {
			if tr.id == curID {
				a.currentIdx.Set(i)
				break
			}
		}

		// If the user has no imported local albums and hasn't started playing yet,
		// present the saved remote album or default to 《范特西》 (paused, ready to play).
		if !hasLocal && !a.playing.Peek() {
			preferred := a.savedAlbumKey
			if preferred == "" || preferred == builtinAlbumKey || len(a.albumTrackIndices(preferred, false)) == 0 {
				preferred = makeRemoteAlbumKey(featuredJayChouAlbums[0]) // 范特西
				if len(a.albumTrackIndices(preferred, false)) == 0 && len(batchIDs) > 0 {
					for _, cid := range batchIDs {
						if len(byCollection[cid]) > 0 {
							preferred = makeRemoteAlbumKey(cid)
							break
						}
					}
				}
			}
			if idxs := a.albumTrackIndices(preferred, false); len(idxs) > 0 {
				a.activeAlbum.Set(preferred)
				a.currentIdx.Set(idxs[0])
				a.duration.Set(a.tracks[idxs[0]].duration)
				a.position.Set(0)
				if a.progEl.Valid() {
					a.progEl.Repaint()
				}
			}
		}
	}

	if a.headless || a.c == nil {
		applyCatalog()
	} else {
		a.c.Post(applyCatalog)
	}

	// Lazily fetch & disk-cache album covers with bounded concurrency (4 workers).
	type coverReq struct {
		cid int64
		url string
	}
	ch := make(chan coverReq, len(albums))
	// Prioritize featured albums first so visible covers appear almost instantaneously.
	for _, al := range albums {
		if slices.Contains(batchIDs, al.collectionID) {
			ch <- coverReq{cid: al.collectionID, url: al.artworkURL}
		}
	}
	for _, al := range albums {
		if !slices.Contains(batchIDs, al.collectionID) {
			ch <- coverReq{cid: al.collectionID, url: al.artworkURL}
		}
	}
	close(ch)

	var wg sync.WaitGroup
	var headlessMu sync.Mutex // headless updates run on worker goroutines; serialize them
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range ch {
				cctx, ccancel := context.WithTimeout(context.Background(), 12*time.Second)
				bmp, raw, err := a.itunes.fetchCover(cctx, item.cid, item.url)
				ccancel()
				if err != nil || bmp == nil {
					continue
				}
				cid := item.cid
				update := func() {
					changed := false
					for i := range a.remoteAlbums {
						if a.remoteAlbums[i].collectionID == cid && a.remoteAlbums[i].cover == nil {
							a.remoteAlbums[i].cover = bmp
							a.remoteAlbums[i].coverRaw = raw
							changed = true
						}
					}
					for i := range a.tracks {
						if a.tracks[i].collectionID == cid && a.tracks[i].cover == nil {
							a.tracks[i].cover = bmp
							a.tracks[i].coverRaw = raw
							changed = true
						}
					}
					if changed {
						a.tracksRev.Update(func(n int) int { return n + 1 })
					}
				}
				if a.headless || a.c == nil {
					headlessMu.Lock()
					update()
					headlessMu.Unlock()
				} else {
					a.c.Post(update)
				}
			}
		}()
	}
	wg.Wait()
}

func (a *playerApp) effectiveVolume() float64 {
	if a.muted.Peek() {
		return 0
	}
	return a.volume.Peek()
}

func (a *playerApp) wake() {
	if a.loop != nil && !a.loop.Running() {
		a.loop.Start()
	}
}

func (a *playerApp) closeAudioLocked() {
	if a.releaseNP != nil {
		a.releaseNP()
		a.releaseNP = nil
	}
	if a.audioPlayer != nil {
		a.audioPlayer.Close()
		a.audioPlayer = nil
	}
	if a.audioFile != nil {
		_ = a.audioFile.Close()
		a.audioFile = nil
	}
	a.audioMeter = nil
	a.audioTrackIdx = -1
}

func (a *playerApp) close() {
	a.audioMu.Lock()
	a.closeAudioLocked()
	a.audioMu.Unlock()
}

func (a *playerApp) ensureAudioLocked(idx int, startAt time.Duration) error {
	if a.headless {
		a.audioTrackIdx = idx
		return nil
	}
	list := a.tracks
	if idx < 0 || idx >= len(list) {
		return fmt.Errorf("track index %d out of range", idx)
	}
	if a.audioPlayer != nil && a.audioTrackIdx == idx {
		return nil
	}
	a.closeAudioLocked()
	tr := list[idx]

	var dec audio.Decoder
	var f *os.File
	switch {
	case tr.builtin:
		dec = newZenSynth(tr.preset, tr.duration)
	case tr.path != "":
		var err error
		f, err = os.Open(tr.path)
		if err != nil {
			return err
		}
		d, _, err := audio.NewDecoder(f)
		if err != nil {
			_ = f.Close()
			return err
		}
		dec = d
	case tr.previewCachePath != "":
		var err error
		f, err = os.Open(tr.previewCachePath)
		if err != nil {
			return err
		}
		d, _, err := audio.NewDecoder(f)
		if err != nil {
			_ = f.Close()
			return err
		}
		dec = d
		if sr := d.SampleRate(); sr > 0 && d.Len() > 0 {
			exact := time.Duration(float64(d.Len()) / float64(sr) * float64(time.Second))
			if exact > time.Second {
				a.tracks[idx].duration = exact
				tr.duration = exact
			}
		}
	default:
		return fmt.Errorf("track %q has no audio source", tr.title)
	}

	meter := newMeteringDecoder(dec)
	p := audio.NewPlayer(meter)
	p.SetPrimary(true).SetVolume(a.effectiveVolume())
	if startAt > 0 && startAt < tr.duration {
		p.Seek(startAt)
	}

	a.audioGen++
	gen := a.audioGen
	p.OnEnd(func() {
		a.audioMu.Lock()
		stale := a.audioGen != gen
		a.audioMu.Unlock()
		if stale || a.c == nil {
			return
		}
		a.c.Post(func() { a.nextTrack(true) })
	})

	a.audioPlayer = p
	a.audioMeter = meter
	a.audioFile = f
	a.audioTrackIdx = idx

	if a.win != nil {
		a.releaseNP = mygo.NowPlaying.Control(p)
		mygo.NowPlaying.Set(mygo.NowPlayingInfo{
			Title:    tr.title,
			Artist:   tr.artist,
			Album:    tr.album,
			Artwork:  tr.coverRaw,
			Duration: tr.duration,
			Position: startAt,
			State:    mygo.PlaybackPaused,
			Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaNext | mygo.MediaPrevious | mygo.MediaSeek,
		})
	}
	return nil
}

func (a *playerApp) togglePlay() {
	if a.playing.Peek() {
		a.pause()
	} else {
		a.play()
	}
}

func (a *playerApp) play() {
	idx := a.currentIdx.Peek()
	if idx < 0 || idx >= len(a.tracks) {
		return
	}
	tr := a.tracks[idx]
	pos := a.position.Peek()
	dur := a.duration.Peek()
	if pos >= dur-200*time.Millisecond {
		pos = 0
		a.position.Set(0)
	}

	// Remote iTunes preview: reuse disk cache synchronously when present, else fetch async.
	if !a.headless && tr.isRemote() && tr.previewCachePath == "" {
		if a.itunes != nil && a.itunes.cacheDir != "" {
			cached := filepath.Join(a.itunes.cacheDir, "previews", fmt.Sprintf("%d.m4a", tr.remoteID))
			if info, err := os.Stat(cached); err == nil && info.Size() > 1024 {
				a.tracks[idx].previewCachePath = cached
				tr.previewCachePath = cached
			}
		}
	}
	if !a.headless && tr.isRemote() && tr.previewCachePath == "" {
		a.playSeq++
		seq := a.playSeq
		trackID := tr.id
		remoteID := tr.remoteID
		previewURL := tr.previewURL
		a.loadingMsg.Set("Buffering…")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			cachedPath, err := a.itunes.fetchPreviewAudio(ctx, remoteID, previewURL)
			cancel()
			if a.c == nil {
				return
			}
			a.c.Post(func() {
				if a.playSeq != seq {
					return
				}
				a.loadingMsg.Set("")
				if err != nil {
					a.c.Toast("Preview unavailable: " + err.Error())
					return
				}
				for i := range a.tracks {
					if a.tracks[i].id == trackID {
						a.tracks[i].previewCachePath = cachedPath
						if i == a.currentIdx.Peek() {
							a.startCurrentPlayback(i, pos)
						}
						break
					}
				}
			})
		}()
		return
	}

	a.startCurrentPlayback(idx, pos)
}

func (a *playerApp) startCurrentPlayback(idx int, pos time.Duration) {
	a.audioMu.Lock()
	err := a.ensureAudioLocked(idx, pos)
	var actualDur time.Duration
	if err == nil && a.audioPlayer != nil {
		actualDur = a.tracks[idx].duration
		a.audioPlayer.SetVolume(a.effectiveVolume())
		a.audioPlayer.Play()
		if a.win != nil {
			mygo.NowPlaying.Sync()
		}
	}
	a.audioMu.Unlock()

	if err != nil {
		if a.c != nil {
			a.c.Toast("Could not play track: " + err.Error())
		}
		return
	}
	if actualDur > 0 && actualDur != a.duration.Peek() {
		a.duration.Set(actualDur)
	}
	a.playing.Set(true)
	// A gentle opening raindrop lands on the glass when playback resumes.
	if !a.reduceMotion() {
		a.wave.Drop(0.20, 0.40, 7.6, -0.46)
		a.wave.Drop(0.66, 0.72, 6.4, -0.34)
	}
	a.prefetchNextPreview(idx)
	a.wake()
}

func (a *playerApp) prefetchNextPreview(curIdx int) {
	if a.headless || a.itunes == nil || curIdx < 0 || curIdx >= len(a.tracks) {
		return
	}
	cur := a.tracks[curIdx]
	if !cur.isRemote() {
		return
	}
	indices := a.albumTrackIndices(cur.albumKey, false)
	if len(indices) <= 1 {
		return
	}
	pos := slices.Index(indices, curIdx)
	nextTr := a.tracks[indices[(max(pos, 0)+1)%len(indices)]]
	if !nextTr.isRemote() || nextTr.previewCachePath != "" {
		return
	}
	go func(rid int64, url string) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = a.itunes.fetchPreviewAudio(ctx, rid, url)
	}(nextTr.remoteID, nextTr.previewURL)
}

func (a *playerApp) pause() {
	a.playSeq++
	a.loadingMsg.Set("")
	a.audioMu.Lock()
	if a.audioPlayer != nil {
		a.position.Set(a.audioPlayer.Position())
		a.audioPlayer.Pause()
		if a.win != nil {
			mygo.NowPlaying.Sync()
		}
	}
	a.audioMu.Unlock()
	a.playing.Set(false)
	a.dotsEl.Repaint()
}

func (a *playerApp) selectTrack(idx int, autoplay bool) {
	list := a.tracks
	if idx < 0 || idx >= len(list) {
		return
	}
	a.playSeq++
	a.loadingMsg.Set("")
	tr := list[idx]
	a.audioMu.Lock()
	a.closeAudioLocked()
	a.audioMu.Unlock()

	a.currentIdx.Set(idx)
	if tr.albumKey != "" && tr.albumKey != a.activeAlbum.Peek() {
		a.activeAlbum.Set(tr.albumKey)
		a.saveLibrary()
	}
	a.duration.Set(tr.duration)
	a.position.Set(0)
	a.bassAvg, a.chimeAvg, a.prevBass, a.prevChime = 0, 0, 0, 0
	if !a.reduceMotion() {
		a.wave.Drop(0.62, 0.56, 8.2, -0.54)
	}
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
	if autoplay {
		a.play()
	} else {
		a.playing.Set(false)
		a.wake()
	}
}

func (a *playerApp) toggleAlbums() {
	if a.showAlbums.Peek() {
		a.showAlbums.Set(false)
		return
	}
	a.backToAlbums()
}

func (a *playerApp) backToAlbums() {
	a.showAlbums.Set(true)
	a.enteredFromAlbums.Set(false)
}

func (a *playerApp) canGoBackToAlbums(tracked bool) bool {
	if tracked {
		if a.enteredFromAlbums.Get() {
			return true
		}
		return len(a.albums(true)) > 1
	}
	if a.enteredFromAlbums.Peek() {
		return true
	}
	return len(a.albums(false)) > 1
}

func (a *playerApp) selectAlbum(key string) {
	indices := a.albumTrackIndices(key, false)
	if len(indices) == 0 {
		// Lazy-load tracks for an iTunes studio album on first click.
		for i := range a.remoteAlbums {
			if a.remoteAlbums[i].key == key {
				a.loadRemoteAlbumAndPlay(a.remoteAlbums[i].collectionID)
				return
			}
		}
		return
	}
	a.activeAlbum.Set(key)
	a.showAlbums.Set(false)
	a.enteredFromAlbums.Set(true)
	a.saveLibrary()

	cur := a.currentTrack(false)
	if cur.albumKey != key {
		a.selectTrack(indices[0], true)
	} else if !a.reduceMotion() {
		a.wave.Drop(0.60, 0.52, 7.0, -0.42)
		a.wake()
	}
}

func (a *playerApp) loadRemoteAlbumAndPlay(collectionID int64) {
	if a.itunes == nil || collectionID == 0 {
		return
	}
	a.loadingMsg.Set("Loading album…")
	key := makeRemoteAlbumKey(collectionID)

	finish := func(byCol map[int64][]track, err error) {
		a.loadingMsg.Set("")
		if err != nil {
			if a.c != nil {
				a.c.Toast("Could not load album: " + err.Error())
			}
			return
		}
		trs := byCol[collectionID]
		if len(trs) == 0 {
			if a.c != nil {
				a.c.Toast("No preview tracks available for this album")
			}
			return
		}

		// Attach already-cached cover bitmap if available.
		var coverBmp *ui.Bitmap
		var coverRaw []byte
		for i := range a.remoteAlbums {
			if a.remoteAlbums[i].collectionID == collectionID {
				a.remoteAlbums[i].loaded = true
				a.remoteAlbums[i].trackCount = len(trs)
				coverBmp = a.remoteAlbums[i].cover
				coverRaw = a.remoteAlbums[i].coverRaw
				break
			}
		}
		curID := a.currentTrack(false).id
		existing := make(map[string]bool, len(a.tracks))
		for _, t := range a.tracks {
			existing[t.id] = true
		}
		for _, tr := range trs {
			if existing[tr.id] {
				continue
			}
			tr.cover = coverBmp
			tr.coverRaw = coverRaw
			a.tracks = append(a.tracks, tr)
			existing[tr.id] = true
		}
		sortTracksInPlace(a.tracks)
		a.tracksRev.Update(func(n int) int { return n + 1 })
		for i, t := range a.tracks {
			if t.id == curID {
				a.currentIdx.Set(i)
				break
			}
		}
		if idxs := a.albumTrackIndices(key, false); len(idxs) > 0 {
			a.activeAlbum.Set(key)
			a.showAlbums.Set(false)
			a.enteredFromAlbums.Set(true)
			a.saveLibrary()
			a.selectTrack(idxs[0], true)
		}
	}

	if a.headless || a.c == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		byCol, err := a.itunes.fetchAlbumsTracks(ctx, []int64{collectionID})
		cancel()
		finish(byCol, err)
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		byCol, err := a.itunes.fetchAlbumsTracks(ctx, []int64{collectionID})
		cancel()
		if a.c != nil {
			a.c.Post(func() { finish(byCol, err) })
		}
	}()
}

func (a *playerApp) removeAlbum(key string) {
	if key == "" || key == builtinAlbumKey {
		return
	}
	cur := a.currentTrack(false)
	curID := cur.id
	removingCurrent := cur.albumKey == key

	kept := make([]track, 0, len(a.tracks))
	for _, tr := range a.tracks {
		if tr.albumKey != key {
			kept = append(kept, tr)
		}
	}
	if len(kept) == len(a.tracks) {
		return
	}

	// Prune remembered folders that no longer hold any remaining local track.
	keptFolders := make([]string, 0, len(a.libraryFolders))
	for _, dir := range a.libraryFolders {
		prefix := dir + string(os.PathSeparator)
		hasRemaining := false
		for _, tr := range kept {
			if tr.path != "" && (strings.HasPrefix(tr.path, prefix) || filepath.Dir(tr.path) == dir) {
				hasRemaining = true
				break
			}
		}
		if hasRemaining {
			keptFolders = append(keptFolders, dir)
		}
	}
	a.libraryFolders = keptFolders
	a.tracks = kept
	a.tracksRev.Update(func(n int) int { return n + 1 })

	if removingCurrent {
		a.audioMu.Lock()
		a.closeAudioLocked()
		a.audioMu.Unlock()
		a.playing.Set(false)
		// Fall back to first remaining loaded album (Garden Hours is always loaded).
		for _, nextAlb := range buildAlbumSummaries(a.tracks, a.remoteAlbums) {
			if nextAlb.firstIdx >= 0 {
				a.activeAlbum.Set(nextAlb.key)
				a.currentIdx.Set(nextAlb.firstIdx)
				a.duration.Set(a.tracks[nextAlb.firstIdx].duration)
				if nextAlb.builtin {
					a.position.Set(initialTrackPos)
				} else {
					a.position.Set(0)
				}
				break
			}
		}
	} else {
		// Re-locate current track index after slice compaction.
		for i, tr := range a.tracks {
			if tr.id == curID {
				a.currentIdx.Set(i)
				break
			}
		}
		if a.activeAlbum.Peek() == key {
			a.activeAlbum.Set(a.currentTrack(false).albumKey)
		}
	}
	a.saveLibrary()
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
}

func (a *playerApp) nextTrack(autoplay bool) {
	cur := a.currentTrack(false)
	indices := a.albumTrackIndices(cur.albumKey, false)
	if len(indices) == 0 {
		return
	}
	pos := slices.Index(indices, a.currentIdx.Peek())
	nextIdx := indices[(max(pos, 0)+1)%len(indices)]
	a.selectTrack(nextIdx, autoplay)
}

func (a *playerApp) prevTrack(autoplay bool) {
	if a.position.Peek() > 4*time.Second {
		a.seekTo(0)
		if !a.reduceMotion() {
			a.wave.Drop(0.11, 0.40, 3.8, -0.45)
		}
		a.wake()
		return
	}
	cur := a.currentTrack(false)
	indices := a.albumTrackIndices(cur.albumKey, false)
	if len(indices) == 0 {
		return
	}
	pos := slices.Index(indices, a.currentIdx.Peek())
	prevIdx := indices[(max(pos, 0)+len(indices)-1)%len(indices)]
	a.selectTrack(prevIdx, autoplay)
}

func (a *playerApp) seekTo(d time.Duration) {
	dur := a.duration.Peek()
	if d < 0 {
		d = 0
	}
	if d > dur {
		d = dur
	}
	a.position.Set(d)
	a.audioMu.Lock()
	if a.audioPlayer != nil {
		a.audioPlayer.Seek(d)
		if a.win != nil {
			mygo.NowPlaying.Sync()
		}
	}
	a.audioMu.Unlock()
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
}

func (a *playerApp) setVolume(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	a.volume.Set(v)
	if v > 0.001 {
		a.lastVolume = v
		if a.muted.Peek() {
			a.muted.Set(false)
		}
	}
	a.audioMu.Lock()
	if a.audioPlayer != nil {
		a.audioPlayer.SetVolume(a.effectiveVolume())
	}
	a.audioMu.Unlock()
	if a.volEl.Valid() {
		a.volEl.Repaint()
	}
}

func (a *playerApp) toggleMute() {
	if a.muted.Peek() || a.volume.Peek() <= 0.001 {
		a.muted.Set(false)
		if a.volume.Peek() <= 0.001 {
			restore := a.lastVolume
			if restore <= 0.01 {
				restore = initialVolume
			}
			a.volume.Set(restore)
		}
	} else {
		a.lastVolume = a.volume.Peek()
		a.muted.Set(true)
	}
	a.audioMu.Lock()
	if a.audioPlayer != nil {
		a.audioPlayer.SetVolume(a.effectiveVolume())
	}
	a.audioMu.Unlock()
	if a.volEl.Valid() {
		a.volEl.Repaint()
	}
}

func (a *playerApp) openFilesDialog() {
	if a.win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       "Add audio files to Swell",
			ButtonLabel: "Add",
			Multiple:    true,
			Filters: []mygo.FileFilter{{
				Name:       "Audio Files",
				Extensions: []string{"mp3", "flac", "wav", "m4a", "aac", "ogg", "aiff"},
				MIMETypes:  []string{"audio/*"},
			}},
		})
		if err != nil || len(paths) == 0 || a.c == nil {
			return
		}
		a.c.Post(func() { a.importPaths(paths, true, false) })
	}()
}

func (a *playerApp) openFolderDialog() {
	if a.win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       "Import music or album folder",
			ButtonLabel: "Import Folder",
			Directory:   true,
			Multiple:    true,
		})
		if err != nil || len(paths) == 0 || a.c == nil {
			return
		}
		a.c.Post(func() { a.importPaths(paths, true, false) })
	}()
}

func (a *playerApp) rescanFolders() {
	if len(a.libraryFolders) == 0 {
		a.openFolderDialog()
		return
	}
	a.importPaths(append([]string(nil), a.libraryFolders...), false, false)
}

func (a *playerApp) importFiles(paths []string, playFirst bool) {
	a.importPaths(paths, playFirst, false)
}

func (a *playerApp) importPaths(paths []string, playFirst bool, silent bool) {
	if len(paths) == 0 {
		return
	}
	// Snapshot existing local tracks by path so scanning never touches UI state off-thread.
	existingByPath := make(map[string]track, len(a.tracks))
	for _, tr := range a.tracks {
		if tr.path != "" {
			existingByPath[tr.path] = tr
		}
	}

	scan := func() ([]track, []string, string) {
		files, dirs := collectAudioFiles(paths)
		covers := newCoverCache()
		added := make([]track, 0, len(files))
		firstExistingPath := ""
		for _, p := range files {
			if prev, ok := existingByPath[p]; ok {
				if firstExistingPath == "" {
					firstExistingPath = p
				}
				if st, err := os.Stat(p); err == nil && st.Size() == prev.size && st.ModTime().Unix() == prev.modTimeUnix {
					continue
				}
			}
			tr, err := inspectLocalTrackWithCache(p, covers)
			if err != nil {
				continue
			}
			added = append(added, tr)
		}
		return added, dirs, firstExistingPath
	}

	apply := func(added []track, dirs []string, firstExistingPath string) {
		a.loadingMsg.Set("")
		if len(dirs) > 0 {
			a.libraryFolders = mergeFolderList(a.libraryFolders, dirs)
		}
		if len(added) == 0 {
			if firstExistingPath != "" && playFirst {
				for i, tr := range a.tracks {
					if tr.path == firstExistingPath {
						a.showAlbums.Set(false)
						a.selectTrack(i, true)
						return
					}
				}
			}
			if !silent && a.c != nil {
				if firstExistingPath != "" {
					a.c.Toast("Library is already up to date")
				} else {
					a.c.Toast("No supported audio files found")
				}
			}
			if len(dirs) > 0 {
				a.saveLibrary()
			}
			return
		}

		curID := a.currentTrack(false).id
		byPath := make(map[string]track, len(added))
		albumSet := map[string]bool{}
		for _, tr := range added {
			byPath[tr.path] = tr
			albumSet[tr.albumKey] = true
		}

		merged := make([]track, 0, len(a.tracks)+len(added))
		for _, tr := range a.tracks {
			if tr.path != "" {
				if upd, ok := byPath[tr.path]; ok {
					merged = append(merged, upd)
					delete(byPath, tr.path)
					continue
				}
			}
			merged = append(merged, tr)
		}
		for _, tr := range added {
			if _, stillNew := byPath[tr.path]; stillNew {
				merged = append(merged, tr)
				delete(byPath, tr.path)
			}
		}

		sortTracksInPlace(merged)
		a.tracks = merged
		a.tracksRev.Update(func(n int) int { return n + 1 })

		// Re-anchor currentIdx to the same track after sorting.
		for i, tr := range a.tracks {
			if tr.id == curID {
				a.currentIdx.Set(i)
				break
			}
		}

		// Locate first track of the first newly added album in sorted order.
		firstNewIdx := -1
		for i, tr := range a.tracks {
			if albumSet[tr.albumKey] {
				firstNewIdx = i
				break
			}
		}
		if playFirst && firstNewIdx >= 0 {
			a.activeAlbum.Set(a.tracks[firstNewIdx].albumKey)
			a.showAlbums.Set(false)
			a.selectTrack(firstNewIdx, true)
		}
		a.saveLibrary()

		if !silent && a.c != nil {
			nAlb := len(albumSet)
			albWord := "album"
			if nAlb != 1 {
				albWord = "albums"
			}
			trWord := "track"
			if len(added) != 1 {
				trWord = "tracks"
			}
			a.c.Toast(fmt.Sprintf("Added %d %s · %d %s", nAlb, albWord, len(added), trWord))
		}
	}

	if a.headless || a.c == nil {
		added, dirs, existing := scan()
		apply(added, dirs, existing)
		return
	}

	a.loadingMsg.Set("Scanning…")
	go func() {
		added, dirs, existing := scan()
		if a.c != nil {
			a.c.Post(func() { apply(added, dirs, existing) })
		}
	}()
}

func (a *playerApp) reduceMotion() bool {
	return a.c != nil && a.c.Preferences().ReduceMotion
}

func (a *playerApp) spawnBeatRipple(strong bool) {
	a.dropSeq++
	// Golden-ratio quasi-random placement spreads raindrops naturally across the
	// whole glass (favoring the open lower-right pane while letting rings glide
	// across the left obsidian seam too).
	u := float32(math.Mod(float64(a.dropSeq)*0.61803398875+0.27+a.rng.Float64()*0.14, 0.84)) + 0.08
	v := float32(math.Mod(float64(a.dropSeq)*0.38196601125+0.36+a.rng.Float64()*0.18, 0.80)) + 0.12
	if strong {
		a.wave.Drop(u, v, 8.5+a.rng.Float32()*2.5, -(0.52 + a.rng.Float32()*0.20))
	} else {
		a.wave.Drop(u, v, 5.2+a.rng.Float32()*1.8, -(0.24 + a.rng.Float32()*0.12))
	}
}

func (a *playerApp) onPointerMove(x, y float32) {
	if a.reduceMotion() {
		return
	}
	rb := a.root.Bounds()
	if rb.W > 1 && rb.H > 1 {
		nx := (x/rb.W)*2 - 1
		ny := (y/rb.H)*2 - 1
		a.parTX = -nx * maxParallaxUV
		a.parYTarget = -ny * maxParallaxUV
	}

	cb := a.cardEl.Bounds()
	if cb.W > 1 && cb.H > 1 {
		u := (x + rb.X - cb.X) / cb.W
		v := (y + rb.Y - cb.Y) / cb.H
		if u >= 0 && u <= 1 && v >= 0 && v <= 1 {
			now := time.Now()
			if a.hasPtr {
				du := u - a.lastPtrU
				dv := v - a.lastPtrV
				dist := float32(math.Hypot(float64(du), float64(dv)))
				if dist > 0.0015 {
					dt := float32(max(now.Sub(a.lastPtrTime).Seconds(), 0.008))
					speed := min(dist/dt, 2.8)
					strength := -(0.12 + speed*0.20)
					if strength < -0.62 {
						strength = -0.62
					}
					radius := 5.8 + min(speed*1.8, 3.8)
					a.wave.Stroke(a.lastPtrU, a.lastPtrV, u, v, radius, strength)
				}
			} else {
				a.wave.Drop(u, v, 6.2, -0.20)
			}
			a.hasPtr = true
			a.lastPtrU, a.lastPtrV = u, v
			a.lastPtrTime = now
		} else {
			a.hasPtr = false
		}
	}
	a.wake()
}

func (a *playerApp) onWindowHover(in bool) {
	if !in {
		a.hasPtr = false
		a.parTX = 0
		a.parYTarget = 0
		a.wake()
	}
}

func (a *playerApp) onCardPress(ev ui.PointerEvent) {
	if ev.Kind != ui.PointerPress || ev.Button != 0 || a.reduceMotion() {
		return
	}
	cb := a.cardEl.Bounds()
	if cb.W <= 1 || cb.H <= 1 {
		return
	}
	u := clamp01((ev.Window.X - cb.X) / cb.W)
	v := clamp01((ev.Window.Y - cb.Y) / cb.H)
	a.wave.Drop(u, v, 8.8, -0.66)
	a.wake()
}

func (a *playerApp) tick(f ui.Frame) bool {
	if a.freezeTick {
		return false
	}
	dt := min(f.Delta.Seconds(), 0.08)
	if dt < 0 {
		dt = 0
	}
	reduce := a.reduceMotion()

	// 1. Sync playback clock & real-time FFT metering.
	isPlaying := a.playing.Peek()
	var targetBands [9]float32
	var targetGlow float32
	if isPlaying {
		var pos time.Duration
		var snap meterFrame
		a.audioMu.Lock()
		if a.audioPlayer != nil {
			pos = a.audioPlayer.Position()
			if a.audioMeter != nil {
				snap = a.audioMeter.At(pos)
			}
		} else {
			// Headless simulation fallback for tests/renders.
			pos = a.position.Peek() + f.Delta
			sec := pos.Seconds()
			for i := range 9 {
				targetBands[i] = float32(0.28 + 0.58*math.Abs(math.Sin(sec*(1.8+float64(i)*0.47)+float64(i)*0.9)))
			}
			snap.bands = targetBands
			snap.rms = 0.45
		}
		a.audioMu.Unlock()

		dur := a.duration.Peek()
		if pos > dur {
			pos = dur
		}
		if !a.draggingProg && (pos/time.Second != a.position.Peek()/time.Second || (pos-a.position.Peek()).Abs() >= 80*time.Millisecond) {
			a.position.Set(pos)
			if a.progEl.Valid() {
				a.progEl.Repaint()
			}
		}
		targetBands = snap.bands
		targetGlow = snap.rms

		// Adaptive spectral-flux onset detector -> bass hits drop wide ripples,
		// chimes/plucks drop fine delicate droplets.
		if !reduce && snap.rms > 0.015 {
			a.bassAvg = a.bassAvg*0.88 + snap.bass*0.12
			a.chimeAvg = a.chimeAvg*0.86 + snap.chime*0.14
			bassFlux := snap.bass - a.prevBass
			chimeFlux := snap.chime - a.prevChime
			if bassFlux > 0.075 && snap.bass > a.bassAvg*1.12 && f.Now.Sub(a.lastBassDrop) > 340*time.Millisecond {
				a.spawnBeatRipple(true)
				a.lastBassDrop = f.Now
			} else if chimeFlux > 0.065 && snap.chime > a.chimeAvg*1.10 && f.Now.Sub(a.lastChimeDrop) > 220*time.Millisecond {
				a.spawnBeatRipple(false)
				a.lastChimeDrop = f.Now
			}
			a.prevBass = snap.bass
			a.prevChime = snap.chime
		}
	}

	// Smooth 9-dot bar levels (snappy attack, silky decay).
	dotsMoving := false
	for i := range 9 {
		cur := a.bands[i]
		tgt := targetBands[i]
		rate := float32(1 - math.Exp(-dt*9.0))
		if tgt > cur {
			rate = float32(1 - math.Exp(-dt*22.0))
		}
		nxt := cur + (tgt-cur)*rate
		if nxt < 0.004 && tgt == 0 {
			nxt = 0
		}
		if math.Abs(float64(nxt-cur)) > 0.001 {
			dotsMoving = true
		}
		a.bands[i] = nxt
	}
	a.glow += (targetGlow - a.glow) * float32(1-math.Exp(-dt*6.0))
	if a.glow < 0.002 && targetGlow == 0 {
		a.glow = 0
	}
	if dotsMoving && a.dotsEl.Valid() {
		a.dotsEl.Repaint()
	}

	// 2. Smoothly damp L0 background parallax.
	parMoving := false
	if reduce {
		a.parX, a.parY = 0, 0
	} else {
		k := float32(1 - math.Exp(-dt*7.5))
		dx := a.parTX - a.parX
		dy := a.parYTarget - a.parY
		if math.Abs(float64(dx)) > 0.00004 || math.Abs(float64(dy)) > 0.00004 {
			a.parX += dx * k
			a.parY += dy * k
			parMoving = true
		} else {
			a.parX, a.parY = a.parTX, a.parYTarget
		}
	}

	// 3. Advance fixed-timestep 2D wave solver.
	waveChanged := false
	if !reduce {
		waveChanged = a.wave.Advance(dt)
		if waveChanged {
			a.wave.Upload()
		}
	} else if a.wave.Active() {
		a.wave.Reset()
		a.wave.Upload()
		waveChanged = true
	}

	if (waveChanged || parMoving || a.glow > 0.002) && a.root.Valid() {
		a.root.Repaint()
	}

	// Stop requesting display frames once completely idle and paused (0% idle GPU).
	return !a.shaderOnCPU && (isPlaying || a.wave.Active() || parMoving || dotsMoving)
}

func (a *playerApp) drawStage(p *ui.Painter, r ui.Rect) {
	cb := a.cardEl.Bounds()
	card := ui.Rect{X: cb.X - r.X, Y: cb.Y - r.Y, W: cb.W, H: cb.H}
	if card.W <= 1 || card.H <= 1 {
		// Safe fallback before first layout pass completes.
		cw := min(r.W*0.563, r.H*0.817*1.101)
		ch := cw / 1.101
		card = ui.Rect{X: (r.W - cw) * 0.5, Y: (r.H - ch) * 0.5, W: cw, H: ch}
	}
	radius := float32(math.Round(float64(clamp01((card.W-480)/360)*10 + 26)))
	if card.W >= 700 && card.W <= 740 {
		radius = 32
	}

	// On software/test renderers, paint a clean lightweight fallback so ui.Tester stays instant.
	wasCPU := a.shaderOnCPU
	if a.shaderOnCPU = !p.Accelerated() && !a.forceShader; a.shaderOnCPU {
		p.Image(a.gardenBmp, r, ui.Cover)
		p.Shadow(card, radius, 0, 22, 54, 0, rgba(0, 0, 0, 0.45))
		p.Clip(card, radius, func() {
			p.Fill(card, rgba(255, 255, 255, 0.14), 0)
			p.Fill(ui.Rect{X: card.X, Y: card.Y, W: card.W * 0.39, H: card.H}, rgba(7, 7, 7, 0.96), 0)
		})
		p.Border(card, rgba(255, 255, 255, 0.42), 1.2, radius)
		return
	}
	if wasCPU {
		a.wake()
	}

	a.wave.Upload()
	waveGain := float32(1.0)
	if a.reduceMotion() {
		waveGain = 0.0
	}
	a.shaderVals.
		Vec4(a.uCardRect, card.X, card.Y, card.W, card.H).
		Float(a.uRadius, radius).
		Vec2(a.uParallax, a.parX, a.parY).
		Float(a.uWaveGain, waveGain).
		Float(a.uGlow, a.glow)

	glassShader.Draw(p, r, shader.Options{
		Values: a.shaderVals,
		Images: [4]*ui.Bitmap{a.gardenBmp, a.wave.bmp},
	})
}

func main() {
	if maybeRunSnap() {
		return
	}

	app := newPlayerApp(false)

	mygo.NowPlaying.OnCommand(func(cmd mygo.MediaCommand, _ time.Duration) {
		if app.c == nil {
			return
		}
		switch cmd {
		case mygo.MediaNext:
			app.c.Post(func() { app.nextTrack(true) })
		case mygo.MediaPrevious:
			app.c.Post(func() { app.prevTrack(true) })
		}
	})

	mygo.App.OnOpenFile(func(path string) {
		if app.c == nil {
			return
		}
		app.c.Post(func() { app.importPaths([]string{path}, true, false) })
	})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Swell",
			Width:           defaultWinW,
			Height:          defaultWinH,
			MinWidth:        minWinW,
			MinHeight:       minWinH,
			BackgroundColor: "#2d2f31",
			TitleBarStyle:   mygo.TitleBarHiddenInset,
			TitleBarHeight:  44,
			StateKey:        "swell-main",
			Content:         ui.View(app.view),
		})
		app.win = win
		win.OnClosed(func() {
			app.close()
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
