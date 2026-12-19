package main

import (
	_ "embed"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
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

	initialVolume       = 0.58 // 58%
	maxParallaxUV       = 0.011
	resetDefaultDur     = 3 * time.Minute
	proPreviewDur       = 3 * time.Minute
	focusStatsFlushStep = 30 * time.Second
)

type playerApp struct {
	win *mygo.Window
	c   *ui.Context

	// Embedded GPU textures.
	gardenBmp *ui.Bitmap

	// Shader uniform slots (zero allocations per frame).
	shaderVals   *shader.Values
	uCardRect    shader.Uniform
	uRadius      shader.Uniform
	uParallax    shader.Uniform
	uWaveGain    shader.Uniform
	uGlow        shader.Uniform
	uThemeTint   shader.Uniform
	uObsidianCol shader.Uniform
	uRimTint     shader.Uniform
	shaderOnCPU  bool

	// Elements & frame loop.
	root       ui.Element
	cardEl     ui.Element
	dotsEl     ui.Element
	progEl     ui.Element
	volEl      ui.Element
	densEl     ui.Element
	warmEl     ui.Element
	pulseEl    ui.Element
	bedLvlEl   ui.Element
	bedToneEl  ui.Element
	localBedEl ui.Element
	loop       *ui.FrameLoop

	// 2D wave simulation & damped background parallax.
	wave              *waveField
	parX, parY        float32
	parTX, parYTarget float32
	hasPtr            bool
	lastPtrU          float32
	lastPtrV          float32
	lastPtrTime       time.Time

	// Audio-reactive visuals (9-dot indicator + beat raindrop onset detector).
	bands             [9]float32
	glow              float32
	prevBass          float32
	prevChime         float32
	bassAvg           float32
	chimeAvg          float32
	lastBassDrop      time.Time
	lastChimeDrop     time.Time
	lastRainVisual    time.Time
	lastBreathRipple  time.Time
	dropSeq           uint64
	rng               *rand.Rand
	breathElapsedSec  float64
	breathPhaseSignal *ui.Signal[string]
	breathSecSignal   *ui.Signal[string]

	// Direction B product & UI state signals.
	locale            *ui.Signal[string]
	activeTheme       *ui.Signal[themeID]
	coreMode          *ui.Signal[coreMode]
	activeScene       *ui.Signal[int]
	prevNonResetScene int
	rightSub          *ui.Signal[rightSubView]
	resetActive       *ui.Signal[bool]
	zenMode           *ui.Signal[bool]
	showLicense       *ui.Signal[bool]
	timerPickerOpen   *ui.Signal[bool]

	// 3D Sculpt & Dual-Layer Ambient Bed signals + Saved Presets.
	sculptDensity  *ui.Signal[float64]
	sculptWarmth   *ui.Signal[float64]
	sculptPulse    *ui.Signal[float64]
	bedKind        *ui.Signal[bedKind]
	bedLevel       *ui.Signal[float64]
	bedTone        *ui.Signal[float64]
	bed2Kind       *ui.Signal[bedKind]
	bed2Level      *ui.Signal[float64]
	lastBedKind    bedKind
	lastBedLevel   float64
	albumBedMix    map[string]albumBedPref
	albumMixPinned *ui.Signal[bool]
	presets        []soundscapePreset
	presetsRev     *ui.Signal[int]

	// Focus Timer, Reset Countdown & Local Stats.
	timerMin        *ui.Signal[int] // 0 = endless flow, 25/45/60/90 = countdown
	timerRemaining  *ui.Signal[time.Duration]
	flowElapsed     *ui.Signal[time.Duration]
	resetRemaining  *ui.Signal[time.Duration]
	rhythmID        *ui.Signal[string]
	dailyFocusSec   map[string]int
	totalSessions   int
	statsRev        *ui.Signal[int]
	focusAccumSec   float64
	focusSaveAccum  float64

	// Transparent licensing & 3-min non-blocking Pro contextual preview.
	licenseTierSig   *ui.Signal[licenseTier]
	trialDaysLeft    *ui.Signal[int]
	trialStartedUnix int64
	licenseKey       string
	licenseInput     *ui.Signal[string]
	licenseStatusMsg *ui.Signal[string]
	previewFeature   *ui.Signal[string]
	previewRemaining *ui.Signal[time.Duration]
	previewReturnSc  int
	previewReturnBed bedKind

	// Local Library state signals (100% pure local + built-in Garden Hours).
	tracks            []track
	tracksRev         *ui.Signal[int]
	activeAlbum       *ui.Signal[string]
	enteredFromAlbums *ui.Signal[bool]
	loadingMsg        *ui.Signal[string]
	currentIdx        *ui.Signal[int]
	playing           *ui.Signal[bool]
	position          *ui.Signal[time.Duration]
	duration          *ui.Signal[time.Duration]
	volume            *ui.Signal[float64]
	muted             *ui.Signal[bool]
	lastVolume        float64
	draggingProg      bool
	draggingVol       bool
	draggingSlider    string
	hoverProg         bool
	hoverVol          bool
	dropHover         *ui.Signal[bool]
	libraryPath       string
	statePath         string
	libraryFolders    []string
	covers            *coverCache

	// Audio Engine v2 unified three-track mixer bus.
	audioMu    sync.Mutex
	synth      *endlessSoundscape
	bedSynth   *ambientBedSynth
	mixerBus   *mixerBusDecoder
	audioMeter *meteringDecoder
	audioPly   *audio.Player
	audioTrack int
	audioGen   uint64
	releaseNP  func()

	// System Menu Bar / Tray.
	tray *swellTray

	// Disable real OS audio / tray side effects during headless tests/renders.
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
	stPath := ""
	if !headless {
		cleanupLegacyITunesCache()
		libPath = defaultLibraryPath()
		stPath = defaultStatePath()
	}

	st := loadAppState(stPath)
	tier, trialDays := st.effectiveTier(time.Now())

	synth := newEndlessSoundscape(st.ActiveScene, st.Density, st.Warmth, st.Pulse)
	bedSynth := newAmbientBedSynth(st.BedKind, st.BedLevel, st.BedTone)
	bedSynth.ConfigureSecondary(st.Bed2Kind, st.Bed2Level)
	mixerBus := newMixerBusDecoder(synth, bedSynth, st.CoreMode)

	initTimerRem := time.Duration(st.TimerMin) * time.Minute
	if initTimerRem <= 0 {
		initTimerRem = 45 * time.Minute
	}

	a := &playerApp{
		gardenBmp:         garden,
		shaderVals:        glassShader.NewValues(),
		uCardRect:         glassShader.Uniform("CardRect"),
		uRadius:           glassShader.Uniform("Radius"),
		uParallax:         glassShader.Uniform("Parallax"),
		uWaveGain:         glassShader.Uniform("WaveGain"),
		uGlow:             glassShader.Uniform("Glow"),
		uThemeTint:        glassShader.Uniform("ThemeTint"),
		uObsidianCol:      glassShader.Uniform("ObsidianCol"),
		uRimTint:          glassShader.Uniform("RimTint"),
		wave:              newWaveField(),
		rng:               rand.New(rand.NewPCG(0x57e11, 0x2026)),
		breathPhaseSignal: ui.NewSignal("Inhale"),
		breathSecSignal:   ui.NewSignal("4s · 4-4-6"),

		locale:            ui.NewSignal(st.Locale),
		activeTheme:       ui.NewSignal(st.Theme),
		coreMode:          ui.NewSignal(st.CoreMode),
		activeScene:       ui.NewSignal(st.ActiveScene),
		prevNonResetScene: st.ActiveScene,
		rightSub:          ui.NewSignal(subViewMain),
		resetActive:       ui.NewSignal(false),
		zenMode:           ui.NewSignal(false),
		showLicense:       ui.NewSignal(false),
		timerPickerOpen:   ui.NewSignal(false),

		sculptDensity:  ui.NewSignal(st.Density),
		sculptWarmth:   ui.NewSignal(st.Warmth),
		sculptPulse:    ui.NewSignal(st.Pulse),
		bedKind:        ui.NewSignal(st.BedKind),
		bedLevel:       ui.NewSignal(st.BedLevel),
		bedTone:        ui.NewSignal(st.BedTone),
		bed2Kind:       ui.NewSignal(st.Bed2Kind),
		bed2Level:      ui.NewSignal(st.Bed2Level),
		lastBedKind:    bedRain,
		lastBedLevel:   max(st.BedLevel, 0.22),
		albumBedMix:    st.AlbumBedMix,
		albumMixPinned: ui.NewSignal(false),
		presets:        append([]soundscapePreset(nil), st.Presets...),
		presetsRev:     ui.NewSignal(0),

		timerMin:       ui.NewSignal(st.TimerMin),
		timerRemaining: ui.NewSignal(initTimerRem),
		flowElapsed:    ui.NewSignal(time.Duration(0)),
		resetRemaining: ui.NewSignal(resetDefaultDur),
		rhythmID:       ui.NewSignal(st.Rhythm),
		dailyFocusSec:  st.DailyFocusSec,
		totalSessions:  st.TotalSessions,
		statsRev:       ui.NewSignal(0),

		licenseTierSig:   ui.NewSignal(tier),
		trialDaysLeft:    ui.NewSignal(trialDays),
		trialStartedUnix: st.TrialStartedUnix,
		licenseKey:       st.LicenseKey,
		licenseInput:     ui.NewSignal(""),
		licenseStatusMsg: ui.NewSignal(""),
		previewFeature:   ui.NewSignal(""),
		previewRemaining: ui.NewSignal(time.Duration(0)),
		previewReturnSc:  1,
		previewReturnBed: bedRain,

		tracks:            initialTracks,
		tracksRev:         ui.NewSignal(0),
		activeAlbum:       ui.NewSignal(builtinAlbumKey),
		enteredFromAlbums: ui.NewSignal(false),
		loadingMsg:        ui.NewSignal(""),
		currentIdx:        ui.NewSignal(0),
		playing:           ui.NewSignal(false),
		position:          ui.NewSignal(time.Duration(0)),
		duration:          ui.NewSignal(initialTracks[0].duration),
		volume:            ui.NewSignal(initialVolume),
		muted:             ui.NewSignal(false),
		lastVolume:        initialVolume,
		dropHover:         ui.NewSignal(false),
		libraryPath:       libPath,
		statePath:         stPath,
		covers:            newCoverCache(),

		synth:      synth,
		bedSynth:   bedSynth,
		mixerBus:   mixerBus,
		audioTrack: -1,
		headless:   headless,
	}
	if st.BedKind != bedOff {
		a.lastBedKind = st.BedKind
	}
	if libPath != "" {
		a.loadLibrary()
	}
	a.syncAlbumPinFlag()
	return a
}

func (a *playerApp) persistState() {
	if a.statePath == "" {
		return
	}
	sc := a.activeScene.Peek()
	if sc >= 4 {
		sc = a.prevNonResetScene
	}
	st := storedAppState{
		Version:          appStateVersion,
		Locale:           a.locale.Peek(),
		Theme:            a.activeTheme.Peek(),
		CoreMode:         a.coreMode.Peek(),
		ActiveScene:      sc,
		Density:          a.sculptDensity.Peek(),
		Warmth:           a.sculptWarmth.Peek(),
		Pulse:            a.sculptPulse.Peek(),
		BedKind:          a.bedKind.Peek(),
		BedLevel:         a.bedLevel.Peek(),
		BedTone:          a.bedTone.Peek(),
		Bed2Kind:         a.bed2Kind.Peek(),
		Bed2Level:        a.bed2Level.Peek(),
		Presets:          append([]soundscapePreset(nil), a.presets...),
		TimerMin:         a.timerMin.Peek(),
		Rhythm:           a.rhythmID.Peek(),
		AlbumBedMix:      a.albumBedMix,
		DailyFocusSec:    a.dailyFocusSec,
		TotalSessions:    a.totalSessions,
		TrialStartedUnix: a.trialStartedUnix,
		LicenseKey:       a.licenseKey,
	}
	_ = saveAppState(a.statePath, st)
}

func (a *playerApp) hasProAccess(tracked bool) bool {
	if tracked {
		return a.licenseTierSig.Get() != tierFree
	}
	return a.licenseTierSig.Peek() != tierFree
}

func (a *playerApp) startSevenDayTrial() {
	if a.licenseTierSig.Peek() == tierAnnual || a.licenseTierSig.Peek() == tierLifetime {
		return
	}
	a.trialStartedUnix = time.Now().Unix()
	a.licenseTierSig.Set(tierTrial)
	a.trialDaysLeft.Set(7)
	a.previewFeature.Set("")
	a.previewRemaining.Set(0)
	if a.isZH(false) {
		a.licenseStatusMsg.Set("已开启 7 天免绑卡 Pro 体验，到期自动平滑回免费版")
	} else {
		a.licenseStatusMsg.Set("7-day Pro trial active — no card required, auto-downgrades to Free")
	}
	a.persistState()
	a.syncTray()
}

func (a *playerApp) activateLicenseKey(rawKey string) error {
	payload, err := verifyLicenseKey(rawKey, time.Now())
	if err != nil {
		if a.isZH(false) {
			a.licenseStatusMsg.Set("密钥校验失败，请检查 SWELL-V1-... 激活码")
		} else {
			a.licenseStatusMsg.Set("Invalid license key — check your SWELL-V1-... code")
		}
		return err
	}
	a.licenseKey = strings.TrimSpace(rawKey)
	a.licenseTierSig.Set(payload.Tier)
	a.trialDaysLeft.Set(0)
	a.previewFeature.Set("")
	a.previewRemaining.Set(0)
	if a.isZH(false) {
		a.licenseStatusMsg.Set("离线授权已激活 · 感谢支持 Swell")
	} else {
		a.licenseStatusMsg.Set("Offline license verified — thank you for supporting Swell")
	}
	a.persistState()
	a.syncTray()
	return nil
}

func (a *playerApp) triggerProPreview(label string) {
	if a.hasProAccess(false) {
		return
	}
	if a.previewFeature.Peek() == "" {
		sc := a.activeScene.Peek()
		if sc >= 0 && sc < len(soundscapes) && !soundscapes[sc].pro && !soundscapes[sc].isReset {
			a.previewReturnSc = sc
		}
		if !bedIsPro(a.bedKind.Peek()) {
			a.previewReturnBed = a.bedKind.Peek()
		}
	}
	a.previewFeature.Set(label)
	a.previewRemaining.Set(proPreviewDur)
}

func (a *playerApp) endProPreview() {
	a.previewFeature.Set("")
	a.previewRemaining.Set(0)
	if a.hasProAccess(false) {
		return
	}
	if sc := a.activeScene.Peek(); sc >= 0 && sc < len(soundscapes) && soundscapes[sc].pro {
		a.selectSoundscape(a.previewReturnSc, false)
	}
	if bedIsPro(a.bedKind.Peek()) {
		a.setBedKind(a.previewReturnBed)
	}
	if themeByID(a.activeTheme.Peek()).pro {
		a.activeTheme.Set(themeKaresansui)
	}
}

func (a *playerApp) toggleLocale() {
	if a.locale.Peek() == "zh" {
		a.locale.Set("en")
	} else {
		a.locale.Set("zh")
	}
	a.persistState()
	a.syncTray()
}

func (a *playerApp) setTheme(id themeID) {
	ts := themeByID(id)
	a.activeTheme.Set(ts.id)
	if ts.pro && !a.hasProAccess(false) {
		a.triggerProPreview(themeDisplayName(ts, a.isZH(false)))
	}
	a.persistState()
	if a.root.Valid() {
		a.root.Repaint()
	}
}

// ---------- Dual-Core Mode, Soundscapes, Sculpt & Ambient Bed ----------

func (a *playerApp) setCoreMode(mode coreMode) {
	if a.resetActive.Peek() {
		a.exitResetMode(false)
	}
	if a.coreMode.Peek() == mode {
		if mode == modeLibrary && a.rightSub.Peek() == subViewSculpt {
			a.rightSub.Set(subViewMain)
		}
		return
	}
	a.coreMode.Set(mode)
	a.timerPickerOpen.Set(false)
	a.rightSub.Set(subViewMain)
	a.mixerBus.SetMode(mode)

	if mode == modeLibrary {
		a.applyAlbumBedMixIfPinned()
		a.syncLocalTrackToMixer(a.currentIdx.Peek(), a.position.Peek())
	}
	if !a.reduceMotion() {
		a.wave.Drop(0.58, 0.56, 7.6, -0.44)
	}
	a.persistState()
	a.syncNowPlaying()
	a.syncTray()
	a.wake()
}

func (a *playerApp) selectSoundscape(idx int, autoplay bool) {
	if idx < 0 || idx >= len(soundscapes) {
		return
	}
	sc := soundscapes[idx]
	if sc.isReset {
		a.enterResetMode()
		return
	}
	if a.resetActive.Peek() {
		a.exitResetMode(false)
	}
	if a.coreMode.Peek() != modeSoundscape {
		a.coreMode.Set(modeSoundscape)
		a.mixerBus.SetMode(modeSoundscape)
	}
	if sc.pro && !a.hasProAccess(false) {
		a.triggerProPreview(sceneDisplayName(sc, a.isZH(false)))
	} else if !sc.pro && !bedIsPro(a.bedKind.Peek()) && !themeByID(a.activeTheme.Peek()).pro {
		a.previewFeature.Set("")
		a.previewRemaining.Set(0)
	}

	a.activeScene.Set(idx)
	a.prevNonResetScene = idx
	a.sculptDensity.Set(sc.baseDensity)
	a.sculptWarmth.Set(sc.baseWarmth)
	a.sculptPulse.Set(sc.basePulse)
	a.synth.SetScene(idx)
	a.synth.SetSculpt(sc.baseDensity, sc.baseWarmth, sc.basePulse)

	if !a.reduceMotion() {
		a.wave.Drop(0.62, 0.58, 8.0, -0.50)
	}
	a.persistState()
	if autoplay && !a.playing.Peek() {
		a.play()
	} else {
		a.syncNowPlaying()
		a.syncTray()
		a.wake()
	}
}

func (a *playerApp) cycleSoundscape(delta int) {
	cur := a.activeScene.Peek()
	if cur >= 4 {
		cur = a.prevNonResetScene
	}
	next := (cur + delta + 4) % 4
	a.selectSoundscape(next, a.playing.Peek())
}

func (a *playerApp) setSculpt(density, warmth, pulse float64) {
	density = clampF64(density, 0, 1)
	warmth = clampF64(warmth, 0, 1)
	pulse = clampF64(pulse, 0, 1)
	a.sculptDensity.Set(density)
	a.sculptWarmth.Set(warmth)
	a.sculptPulse.Set(pulse)
	a.synth.SetSculpt(density, warmth, pulse)
	if !a.hasProAccess(false) {
		a.triggerProPreview(a.tr(false).secSculpt)
	}
	if !a.reduceMotion() {
		a.wave.Drop(0.60, 0.62, 5.2, -0.24)
		a.wake()
	}
	a.repaintSculptSliders()
	a.persistState()
}

func (a *playerApp) resetSculptDefaults() {
	idx := a.activeScene.Peek()
	if idx < 0 || idx >= len(soundscapes) {
		idx = 1
	}
	sc := soundscapes[idx]
	a.sculptDensity.Set(sc.baseDensity)
	a.sculptWarmth.Set(sc.baseWarmth)
	a.sculptPulse.Set(sc.basePulse)
	a.synth.SetSculpt(sc.baseDensity, sc.baseWarmth, sc.basePulse)
	a.repaintSculptSliders()
	a.persistState()
}

func (a *playerApp) setBedKind(k bedKind) {
	if bedIsPro(k) && !a.hasProAccess(false) {
		a.triggerProPreview(bedDisplayName(k, a.isZH(false)))
	}
	a.bedKind.Set(k)
	if k != bedOff {
		a.lastBedKind = k
		if a.bedLevel.Peek() <= 0.01 {
			lvl := a.lastBedLevel
			if lvl <= 0.01 {
				lvl = 0.22
			}
			a.bedLevel.Set(lvl)
		}
	}
	a.bedSynth.Configure(k, a.bedLevel.Peek(), a.bedTone.Peek())
	a.updatePinnedAlbumBedIfNeeded()
	a.repaintSculptSliders()
	a.persistState()
	a.syncTray()
	if !a.reduceMotion() {
		a.wave.Drop(0.68, 0.68, 5.6, -0.28)
		a.wake()
	}
}

func (a *playerApp) setBedLevel(v float64) {
	v = clampF64(v, 0, 1)
	a.bedLevel.Set(v)
	if v > 0.01 {
		a.lastBedLevel = v
		if a.bedKind.Peek() == bedOff {
			k := a.lastBedKind
			if k == bedOff {
				k = bedRain
			}
			a.bedKind.Set(k)
		}
	}
	a.bedSynth.Configure(a.bedKind.Peek(), v, a.bedTone.Peek())
	a.updatePinnedAlbumBedIfNeeded()
	a.repaintSculptSliders()
	a.persistState()
	a.syncTray()
}

func (a *playerApp) setBedTone(v float64) {
	v = clampF64(v, 0, 1)
	a.bedTone.Set(v)
	a.bedSynth.Configure(a.bedKind.Peek(), a.bedLevel.Peek(), v)
	a.updatePinnedAlbumBedIfNeeded()
	a.repaintSculptSliders()
	a.persistState()
}

func (a *playerApp) setBed2Kind(k bedKind) {
	if k != bedOff && !a.hasProAccess(false) {
		a.triggerProPreview(bedDisplayName(k, a.isZH(false)))
	}
	a.bed2Kind.Set(k)
	lvl := a.bed2Level.Peek()
	if k != bedOff && lvl <= 0.01 {
		lvl = 0.14
		a.bed2Level.Set(lvl)
	}
	a.bedSynth.ConfigureSecondary(k, lvl)
	a.updatePinnedAlbumBedIfNeeded()
	a.persistState()
}

func (a *playerApp) setBed2Level(v float64) {
	v = clampF64(v, 0, 1)
	a.bed2Level.Set(v)
	a.bedSynth.ConfigureSecondary(a.bed2Kind.Peek(), v)
	a.updatePinnedAlbumBedIfNeeded()
	a.persistState()
}

func (a *playerApp) cycleSecondaryBed() {
	order := []bedKind{bedOff, bedEmber, bedWind, bedStream, bedBrown, bedPink, bedRain}
	cur := a.bed2Kind.Peek()
	primary := a.bedKind.Peek()
	idx := slices.Index(order, cur)
	if idx < 0 {
		idx = 0
	}
	for step := 1; step <= len(order); step++ {
		cand := order[(idx+step)%len(order)]
		if cand == bedOff || cand != primary {
			a.setBed2Kind(cand)
			return
		}
	}
}

func (a *playerApp) currentPresetSnapshot(name string) soundscapePreset {
	idx := a.activeScene.Peek()
	if idx < 0 || idx >= 4 {
		idx = a.prevNonResetScene
	}
	sc := soundscapes[idx]
	if name == "" {
		zh := a.isZH(false)
		name = sceneDisplayName(sc, zh)
		if b := a.bedKind.Peek(); b != bedOff {
			name += " · " + bedDisplayName(b, zh)
		}
	}
	return soundscapePreset{
		Version:  1,
		Name:     name,
		SceneID:  sc.id,
		Density:  a.sculptDensity.Peek(),
		Warmth:   a.sculptWarmth.Peek(),
		Pulse:    a.sculptPulse.Peek(),
		BedKind:  a.bedKind.Peek(),
		BedLevel: a.bedLevel.Peek(),
		BedTone:  a.bedTone.Peek(),
		Bed2Kind: a.bed2Kind.Peek(),
		Bed2Lvl:  a.bed2Level.Peek(),
		Theme:    a.activeTheme.Peek(),
	}
}

func (a *playerApp) saveCurrentPreset(name string) {
	p := a.currentPresetSnapshot(name)
	// Replace if same name exists, else append (keep up to 6 concise slots).
	updated := false
	for i := range a.presets {
		if a.presets[i].Name == p.Name {
			a.presets[i] = p
			updated = true
			break
		}
	}
	if !updated {
		if len(a.presets) >= 6 {
			a.presets = append(a.presets[1:], p)
		} else {
			a.presets = append(a.presets, p)
		}
	}
	a.presetsRev.Update(func(n int) int { return n + 1 })
	a.persistState()
	if a.c != nil {
		if a.isZH(false) {
			a.c.Toast("已保存声景配方：" + p.Name)
		} else {
			a.c.Toast("Saved recipe: " + p.Name)
		}
	}
}

func (a *playerApp) applyPreset(p soundscapePreset) {
	if idx := sceneIndexByID(p.SceneID); idx >= 0 && idx < 4 {
		a.selectSoundscape(idx, a.playing.Peek())
	}
	a.setSculpt(p.Density, p.Warmth, p.Pulse)
	if p.BedKind != "" {
		a.setBedKind(p.BedKind)
		a.setBedLevel(p.BedLevel)
		a.setBedTone(p.BedTone)
	}
	if p.Bed2Kind != "" {
		a.setBed2Kind(p.Bed2Kind)
		a.setBed2Level(p.Bed2Lvl)
	} else {
		a.setBed2Kind(bedOff)
	}
	if p.Theme != "" {
		a.setTheme(p.Theme)
	}
}

func (a *playerApp) exportPresetDialog() {
	if a.win == nil {
		return
	}
	snap := a.currentPresetSnapshot("")
	go func() {
		defPath := snap.SceneID + ".swellpreset"
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			defPath = filepath.Join(home, "Desktop", defPath)
		}
		dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.win,
			Title:       "Export Swell Soundscape Preset",
			DefaultPath: defPath,
			Filters: []mygo.FileFilter{{
				Name:       "Swell Preset",
				Extensions: []string{"swellpreset"},
			}},
		})
		if err != nil || dst == "" {
			return
		}
		if err := savePresetFile(dst, snap); err != nil {
			if a.c != nil {
				a.c.Post(func() { a.c.Toast("Export failed: " + err.Error()) })
			}
			return
		}
		if a.c != nil {
			a.c.Post(func() { a.c.Toast("Exported " + filepath.Base(dst)) })
		}
	}()
}

func (a *playerApp) importPresetFile(path string) bool {
	if strings.ToLower(filepath.Ext(path)) != ".swellpreset" {
		return false
	}
	p, err := loadPresetFile(path)
	if err != nil {
		return false
	}
	a.applyPreset(p)
	a.saveCurrentPreset(p.Name)
	return true
}

func (a *playerApp) toggleBedQuick() {
	if a.bedKind.Peek() == bedOff || a.bedLevel.Peek() <= 0.01 {
		k := a.lastBedKind
		if k == bedOff {
			k = bedRain
		}
		lvl := a.lastBedLevel
		if lvl <= 0.01 {
			lvl = 0.22
		}
		a.bedKind.Set(k)
		a.bedLevel.Set(lvl)
		a.bedSynth.Configure(k, lvl, a.bedTone.Peek())
	} else {
		a.lastBedKind = a.bedKind.Peek()
		a.lastBedLevel = a.bedLevel.Peek()
		a.bedKind.Set(bedOff)
		a.bedSynth.Configure(bedOff, 0, a.bedTone.Peek())
	}
	a.updatePinnedAlbumBedIfNeeded()
	a.repaintSculptSliders()
	a.persistState()
	a.syncTray()
}

func (a *playerApp) toggleAlbumMixPin() {
	key := a.activeAlbum.Peek()
	if key == "" {
		return
	}
	if a.albumMixPinned.Peek() {
		delete(a.albumBedMix, key)
		a.albumMixPinned.Set(false)
	} else {
		a.albumBedMix[key] = albumBedPref{
			Bed:   a.bedKind.Peek(),
			Level: a.bedLevel.Peek(),
			Tone:  a.bedTone.Peek(),
		}
		a.albumMixPinned.Set(true)
	}
	a.persistState()
}

func (a *playerApp) syncAlbumPinFlag() {
	_, ok := a.albumBedMix[a.activeAlbum.Peek()]
	a.albumMixPinned.Set(ok)
}

func (a *playerApp) applyAlbumBedMixIfPinned() {
	pref, ok := a.albumBedMix[a.activeAlbum.Peek()]
	a.albumMixPinned.Set(ok)
	if !ok {
		return
	}
	a.bedKind.Set(pref.Bed)
	a.bedLevel.Set(pref.Level)
	a.bedTone.Set(pref.Tone)
	a.bedSynth.Configure(pref.Bed, pref.Level, pref.Tone)
	if pref.Bed2 != "" {
		a.bed2Kind.Set(pref.Bed2)
		a.bed2Level.Set(pref.Level2)
		a.bedSynth.ConfigureSecondary(pref.Bed2, pref.Level2)
	}
}

func (a *playerApp) updatePinnedAlbumBedIfNeeded() {
	if a.coreMode.Peek() != modeLibrary || !a.albumMixPinned.Peek() {
		return
	}
	key := a.activeAlbum.Peek()
	if key == "" {
		return
	}
	a.albumBedMix[key] = albumBedPref{
		Bed:    a.bedKind.Peek(),
		Level:  a.bedLevel.Peek(),
		Tone:   a.bedTone.Peek(),
		Bed2:   a.bed2Kind.Peek(),
		Level2: a.bed2Level.Peek(),
	}
}

func (a *playerApp) repaintSculptSliders() {
	for _, el := range []ui.Element{a.densEl, a.warmEl, a.pulseEl, a.bedLvlEl, a.bedToneEl, a.localBedEl} {
		if el.Valid() {
			el.Repaint()
		}
	}
}

// ---------- Focus Timer, Reset / Breathe Mode & Local Stats ----------

func (a *playerApp) setFocusTimer(mins int) {
	a.timerMin.Set(mins)
	a.timerPickerOpen.Set(false)
	if mins > 0 {
		a.timerRemaining.Set(time.Duration(mins) * time.Minute)
	} else {
		a.flowElapsed.Set(0)
	}
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
	a.persistState()
	a.syncTray()
}

func (a *playerApp) enterResetMode() {
	if cur := a.activeScene.Peek(); cur >= 0 && cur < 4 {
		a.prevNonResetScene = cur
	}
	a.zenMode.Set(false)
	a.showLicense.Set(false)
	a.timerPickerOpen.Set(false)
	a.coreMode.Set(modeSoundscape)
	a.mixerBus.SetMode(modeSoundscape)
	a.activeScene.Set(4)
	a.synth.SetScene(4)
	a.resetRemaining.Set(resetDefaultDur)
	a.breathElapsedSec = 0
	a.resetActive.Set(true)
	a.updateBreathReadout(0)
	if !a.playing.Peek() {
		a.play()
	} else {
		a.syncNowPlaying()
		a.syncTray()
		a.wake()
	}
	if !a.reduceMotion() {
		a.wave.BreathePulse(0.56, 0.50, 12, 10, -0.36)
	}
}

func (a *playerApp) exitResetMode(chime bool) {
	if !a.resetActive.Peek() {
		return
	}
	a.resetActive.Set(false)
	if chime {
		a.synth.TriggerChime()
	}
	restore := a.prevNonResetScene
	if restore < 0 || restore >= 4 {
		restore = 1
	}
	a.activeScene.Set(restore)
	a.synth.SetScene(restore)
	a.syncNowPlaying()
	a.syncTray()
	if a.root.Valid() {
		a.root.Repaint()
	}
}

func (a *playerApp) setBreathRhythm(id string) {
	a.rhythmID.Set(rhythmByID(id).id)
	a.breathElapsedSec = 0
	a.updateBreathReadout(0)
	a.persistState()
}

func (a *playerApp) updateBreathReadout(cycleSec float64) (env float64, expanding bool) {
	r := rhythmByID(a.rhythmID.Peek())
	total := r.inhaleSec + r.holdSec + r.exhaleSec + r.pauseSec
	if total <= 0 {
		total = 14
	}
	t := math.Mod(cycleSec, total)
	st := a.tr(false)

	var phase string
	var rem int
	switch {
	case t < r.inhaleSec:
		phase = st.lblInhale
		rem = int(math.Ceil(r.inhaleSec - t))
		frac := t / r.inhaleSec
		env = 0.5 - 0.5*math.Cos(math.Pi*frac)
		expanding = true
	case t < r.inhaleSec+r.holdSec:
		phase = st.lblHold
		rem = int(math.Ceil(r.inhaleSec + r.holdSec - t))
		env = 1.0
	case t < r.inhaleSec+r.holdSec+r.exhaleSec:
		phase = st.lblExhale
		rem = int(math.Ceil(r.inhaleSec + r.holdSec + r.exhaleSec - t))
		frac := (t - r.inhaleSec - r.holdSec) / r.exhaleSec
		env = 0.5 + 0.5*math.Cos(math.Pi*frac)
	default:
		phase = st.lblPause
		rem = int(math.Ceil(total - t))
		env = 0.0
	}
	if a.breathPhaseSignal.Peek() != phase {
		a.breathPhaseSignal.Set(phase)
	}
	secTxt := fmt.Sprintf("%ds · %s", max(1, rem), r.id)
	if a.breathSecSignal.Peek() != secTxt {
		a.breathSecSignal.Set(secTxt)
	}
	return env, expanding
}

func (a *playerApp) todayFocusSeconds(tracked bool) int {
	if tracked {
		a.statsRev.Get()
	}
	today := time.Now().Format("2006-01-02")
	return a.dailyFocusSec[today]
}

func (a *playerApp) weekFocusSeconds(tracked bool) (total int, days [7]int, labels [7]string) {
	if tracked {
		a.statsRev.Get()
	}
	now := time.Now()
	zh := a.isZH(tracked)
	enNames := [7]string{"S", "M", "T", "W", "T", "F", "S"}
	zhNames := [7]string{"日", "一", "二", "三", "四", "五", "六"}
	for i := range 7 {
		d := now.AddDate(0, 0, -(6 - i))
		sec := a.dailyFocusSec[d.Format("2006-01-02")]
		days[i] = sec
		total += sec
		wd := int(d.Weekday())
		if zh {
			labels[i] = zhNames[wd]
		} else {
			labels[i] = enNames[wd]
		}
	}
	return total, days, labels
}

// ---------- Local Library Management ----------

func (a *playerApp) trackList(tracked bool) []track {
	if tracked {
		a.tracksRev.Get()
	}
	return a.tracks
}

func (a *playerApp) albums(tracked bool) []albumSummary {
	return buildAlbumSummaries(a.trackList(tracked))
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
	if len(inAlbum) == 0 {
		for _, alb := range buildAlbumSummaries(a.tracks) {
			if !alb.builtin {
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
		a.position.Set(0)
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

func (a *playerApp) hydrateStartupLibrary() {
	if a.headless {
		return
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

// ---------- Unified Audio Engine v2 Playback Lifecycle ----------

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
	if a.audioPly != nil {
		a.audioPly.Close()
		a.audioPly = nil
	}
	if a.mixerBus != nil {
		a.mixerBus.Close()
	}
	a.audioMeter = nil
	a.audioTrack = -1
}

func (a *playerApp) close() {
	a.persistState()
	a.saveLibrary()
	if a.tray != nil {
		a.tray.close()
	}
	a.audioMu.Lock()
	a.closeAudioLocked()
	a.audioMu.Unlock()
}

func (a *playerApp) ensureEngineLocked() {
	if a.headless || a.audioPly != nil {
		return
	}
	meter := newMeteringDecoder(a.mixerBus)
	p := audio.NewPlayer(meter)
	p.SetPrimary(true).SetVolume(a.effectiveVolume())
	a.audioMeter = meter
	a.audioPly = p
	if a.win != nil {
		a.releaseNP = mygo.NowPlaying.Control(p)
	}
}

func (a *playerApp) syncLocalTrackToMixer(idx int, startAt time.Duration) {
	if a.headless || idx < 0 || idx >= len(a.tracks) {
		a.audioTrack = idx
		return
	}
	tr := a.tracks[idx]
	var dec audio.Decoder
	var f *os.File
	if tr.builtin {
		dec = newZenSynth(tr.preset, tr.duration)
	} else if tr.path != "" {
		var err error
		f, err = os.Open(tr.path)
		if err != nil {
			return
		}
		d, _, err := audio.NewDecoder(f)
		if err != nil {
			_ = f.Close()
			return
		}
		dec = d
	} else {
		return
	}
	rt := newResampledTrack(dec, f, tr.replayGainDB, tr.hasReplayGain)
	if startAt > 0 && startAt < tr.duration {
		rt.seek(startAt)
	}

	a.audioMu.Lock()
	a.audioGen++
	gen := a.audioGen
	a.audioTrack = idx
	a.audioMu.Unlock()

	a.mixerBus.SetLocalTrack(rt, func() {
		a.audioMu.Lock()
		stale := a.audioGen != gen
		a.audioMu.Unlock()
		if stale || a.c == nil {
			return
		}
		a.c.Post(func() {
			if a.coreMode.Peek() == modeLibrary {
				a.nextTrack(true)
			}
		})
	})
}

func (a *playerApp) syncNowPlaying() {
	if a.headless || a.win == nil {
		return
	}
	state := mygo.PlaybackPaused
	if a.playing.Peek() {
		state = mygo.PlaybackPlaying
	}
	if a.coreMode.Peek() == modeSoundscape {
		sc := soundscapes[a.activeScene.Peek()]
		mygo.NowPlaying.Set(mygo.NowPlayingInfo{
			Title:    sceneDisplayName(sc, a.isZH(false)),
			Artist:   "Swell",
			Album:    sceneDisplaySub(sc, a.isZH(false)),
			Artwork:  coverStoneJPG,
			State:    state,
			Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaNext | mygo.MediaPrevious,
		})
		return
	}
	tr := a.currentTrack(false)
	mygo.NowPlaying.Set(mygo.NowPlayingInfo{
		Title:    tr.title,
		Artist:   tr.artist,
		Album:    tr.album,
		Artwork:  tr.coverRaw,
		Duration: tr.duration,
		Position: a.position.Peek(),
		State:    state,
		Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaNext | mygo.MediaPrevious | mygo.MediaSeek,
	})
}

func (a *playerApp) syncTray() {
	if a.tray != nil {
		a.tray.sync()
	}
}

func (a *playerApp) togglePlay() {
	if a.playing.Peek() {
		a.pause()
	} else {
		a.play()
	}
}

func (a *playerApp) play() {
	if a.coreMode.Peek() == modeLibrary {
		idx := a.currentIdx.Peek()
		pos := a.position.Peek()
		dur := a.duration.Peek()
		if dur > 0 && pos >= dur-200*time.Millisecond {
			pos = 0
			a.position.Set(0)
		}
		a.audioMu.Lock()
		needLoad := a.audioTrack != idx
		a.audioMu.Unlock()
		if needLoad {
			a.syncLocalTrackToMixer(idx, pos)
		}
	}

	a.audioMu.Lock()
	a.ensureEngineLocked()
	if a.audioPly != nil {
		a.audioPly.SetVolume(a.effectiveVolume())
		a.audioPly.Play()
	}
	a.audioMu.Unlock()

	a.playing.Set(true)
	a.syncNowPlaying()
	a.syncTray()
	if !a.reduceMotion() {
		a.wave.Drop(0.20, 0.74, 7.6, -0.46)
		a.wave.Drop(0.66, 0.72, 6.4, -0.34)
	}
	a.wake()
}

func (a *playerApp) pause() {
	a.audioMu.Lock()
	if a.audioPly != nil {
		a.audioPly.Pause()
	}
	a.audioMu.Unlock()
	a.playing.Set(false)
	a.syncNowPlaying()
	a.syncTray()
	if a.dotsEl.Valid() {
		a.dotsEl.Repaint()
	}
}

func (a *playerApp) selectTrack(idx int, autoplay bool) {
	list := a.tracks
	if idx < 0 || idx >= len(list) {
		return
	}
	tr := list[idx]
	a.currentIdx.Set(idx)
	if tr.albumKey != "" && tr.albumKey != a.activeAlbum.Peek() {
		a.activeAlbum.Set(tr.albumKey)
		a.applyAlbumBedMixIfPinned()
		a.saveLibrary()
	}
	a.duration.Set(tr.duration)
	a.position.Set(0)
	a.bassAvg, a.chimeAvg, a.prevBass, a.prevChime = 0, 0, 0, 0
	a.syncLocalTrackToMixer(idx, 0)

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
		a.syncNowPlaying()
		a.syncTray()
		a.wake()
	}
}

func (a *playerApp) toggleAlbumsView() {
	if a.coreMode.Peek() != modeLibrary {
		a.setCoreMode(modeLibrary)
		a.rightSub.Set(subViewAlbums)
		return
	}
	if a.rightSub.Peek() == subViewAlbums {
		a.rightSub.Set(subViewMain)
	} else {
		a.rightSub.Set(subViewAlbums)
		a.enteredFromAlbums.Set(false)
	}
}

func (a *playerApp) selectAlbum(key string) {
	indices := a.albumTrackIndices(key, false)
	if len(indices) == 0 {
		return
	}
	a.coreMode.Set(modeLibrary)
	a.mixerBus.SetMode(modeLibrary)
	a.activeAlbum.Set(key)
	a.applyAlbumBedMixIfPinned()
	a.rightSub.Set(subViewMain)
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
	delete(a.albumBedMix, key)
	a.tracksRev.Update(func(n int) int { return n + 1 })

	if removingCurrent {
		a.mixerBus.SetLocalTrack(nil, nil)
		for _, nextAlb := range buildAlbumSummaries(a.tracks) {
			if nextAlb.firstIdx >= 0 {
				a.activeAlbum.Set(nextAlb.key)
				a.currentIdx.Set(nextAlb.firstIdx)
				a.duration.Set(a.tracks[nextAlb.firstIdx].duration)
				a.position.Set(0)
				break
			}
		}
	} else {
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
	a.syncAlbumPinFlag()
	a.saveLibrary()
	a.persistState()
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
}

func (a *playerApp) nextAction(autoplay bool) {
	if a.coreMode.Peek() == modeSoundscape {
		a.cycleSoundscape(+1)
		return
	}
	a.nextTrack(autoplay)
}

func (a *playerApp) prevAction(autoplay bool) {
	if a.coreMode.Peek() == modeSoundscape {
		a.cycleSoundscape(-1)
		return
	}
	a.prevTrack(autoplay)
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
	if a.coreMode.Peek() != modeLibrary {
		return
	}
	dur := a.duration.Peek()
	if d < 0 {
		d = 0
	}
	if d > dur {
		d = dur
	}
	a.position.Set(d)
	a.mixerBus.SeekLocal(d)
	if a.win != nil {
		mygo.NowPlaying.Sync()
	}
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
}

func (a *playerApp) setVolume(v float64) {
	v = clampF64(v, 0, 1)
	a.volume.Set(v)
	if v > 0.001 {
		a.lastVolume = v
		if a.muted.Peek() {
			a.muted.Set(false)
		}
	}
	a.audioMu.Lock()
	if a.audioPly != nil {
		a.audioPly.SetVolume(a.effectiveVolume())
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
	if a.audioPly != nil {
		a.audioPly.SetVolume(a.effectiveVolume())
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

func (a *playerApp) importPaths(paths []string, playFirst bool, silent bool) {
	if len(paths) == 0 {
		return
	}
	var audioPaths []string
	for _, p := range paths {
		if a.importPresetFile(p) {
			continue
		}
		audioPaths = append(audioPaths, p)
	}
	if len(audioPaths) == 0 {
		return
	}
	paths = audioPaths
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
						a.setCoreMode(modeLibrary)
						a.rightSub.Set(subViewMain)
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

		for i, tr := range a.tracks {
			if tr.id == curID {
				a.currentIdx.Set(i)
				break
			}
		}

		firstNewIdx := -1
		for i, tr := range a.tracks {
			if albumSet[tr.albumKey] {
				firstNewIdx = i
				break
			}
		}
		if playFirst && firstNewIdx >= 0 {
			a.coreMode.Set(modeLibrary)
			a.mixerBus.SetMode(modeLibrary)
			a.activeAlbum.Set(a.tracks[firstNewIdx].albumKey)
			a.applyAlbumBedMixIfPinned()
			a.rightSub.Set(subViewMain)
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

// ---------- Wave Interaction, Frame Loop & Shader Render ----------

func (a *playerApp) reduceMotion() bool {
	return a.c != nil && a.c.Preferences().ReduceMotion
}

func (a *playerApp) spawnBeatRipple(strong bool) {
	a.dropSeq++
	u := float32(math.Mod(float64(a.dropSeq)*0.61803398875+0.27+a.rng.Float64()*0.14, 0.84)) + 0.08
	v := float32(math.Mod(float64(a.dropSeq)*0.38196601125+0.52+a.rng.Float64()*0.18, 0.72)) + 0.20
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
	isPlaying := a.playing.Peek()
	inReset := a.resetActive.Peek()

	var targetBands [9]float32
	var targetGlow float32

	if isPlaying {
		// 1. Update timers & pure-local daily focus stats.
		if inReset {
			a.breathElapsedSec += dt
			env, expanding := a.updateBreathReadout(a.breathElapsedSec)
			a.synth.SetBreathEnvelope(env)
			if !reduce && expanding && f.Now.Sub(a.lastBreathRipple) > 780*time.Millisecond {
				a.wave.BreathePulse(0.56, 0.50, 10+float32(env)*18, 9.5, -0.24)
				a.lastBreathRipple = f.Now
			}
			rem := a.resetRemaining.Peek() - f.Delta
			if rem <= 0 {
				a.exitResetMode(true)
			} else if rem/time.Second != a.resetRemaining.Peek()/time.Second {
				a.resetRemaining.Set(rem)
			}
		} else {
			// Accumulate pure-local focus time while playing.
			a.focusAccumSec += dt
			a.focusSaveAccum += dt
			if a.focusAccumSec >= 1.0 {
				add := int(a.focusAccumSec)
				a.focusAccumSec -= float64(add)
				today := time.Now().Format("2006-01-02")
				a.dailyFocusSec[today] += add
				if a.dailyFocusSec[today]%60 < add {
					a.statsRev.Update(func(n int) int { return n + 1 })
					a.syncTray()
				}
			}
			if a.focusSaveAccum >= focusStatsFlushStep.Seconds() {
				a.focusSaveAccum = 0
				a.persistState()
			}

			// Mode-specific clock progression.
			if a.coreMode.Peek() == modeSoundscape {
				mins := a.timerMin.Peek()
				if mins > 0 {
					rem := a.timerRemaining.Peek() - f.Delta
					if rem <= 0 {
						a.synth.TriggerChime()
						a.totalSessions++
						a.statsRev.Update(func(n int) int { return n + 1 })
						a.timerRemaining.Set(time.Duration(mins) * time.Minute)
						a.persistState()
						a.syncTray()
					} else if rem/time.Second != a.timerRemaining.Peek()/time.Second {
						a.timerRemaining.Set(rem)
						if a.progEl.Valid() {
							a.progEl.Repaint()
						}
					}
				} else {
					el := a.flowElapsed.Peek() + f.Delta
					if el/time.Second != a.flowElapsed.Peek()/time.Second {
						a.flowElapsed.Set(el)
					}
				}
			} else {
				var pos time.Duration
				a.audioMu.Lock()
				if a.audioPly != nil {
					pos = a.mixerBus.LocalPosition()
				} else {
					pos = a.position.Peek() + f.Delta
				}
				a.audioMu.Unlock()
				dur := a.duration.Peek()
				if dur > 0 && pos > dur {
					pos = dur
				}
				if !a.draggingProg && (pos/time.Second != a.position.Peek()/time.Second || (pos-a.position.Peek()).Abs() >= 80*time.Millisecond) {
					a.position.Set(pos)
					if a.progEl.Valid() {
						a.progEl.Repaint()
					}
				}
			}
		}

		// Contextual 3-min non-blocking Pro preview countdown.
		if a.previewFeature.Peek() != "" {
			rem := a.previewRemaining.Peek() - f.Delta
			if rem <= 0 {
				a.endProPreview()
			} else if rem/time.Second != a.previewRemaining.Peek()/time.Second {
				a.previewRemaining.Set(rem)
			}
		}

		// 2. Real-time FFT metering from Audio Engine v2 master bus.
		var snap meterFrame
		a.audioMu.Lock()
		if a.audioMeter != nil {
			snap = a.audioMeter.Latest()
		} else {
			sec := float64(f.Now.UnixNano()) * 1e-9
			for i := range 9 {
				targetBands[i] = float32(0.28 + 0.56*math.Abs(math.Sin(sec*(1.8+float64(i)*0.47)+float64(i)*0.9)))
			}
			snap.bands = targetBands
			snap.rms = 0.44
		}
		a.audioMu.Unlock()

		targetBands = snap.bands
		targetGlow = snap.rms

		// Spectral-flux onset raindrops (suppressed in Reset mode so breath rings stay pure).
		if !reduce && !inReset && snap.rms > 0.015 {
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

		// Gentle ambient rain visual micro-droplets (25-35% amplitude of musical drops).
		if !reduce && !inReset && a.bedKind.Peek() == bedRain && a.bedLevel.Peek() > 0.05 && f.Now.Sub(a.lastRainVisual) > 650*time.Millisecond {
			u := 0.12 + a.rng.Float32()*0.78
			v := 0.64 + a.rng.Float32()*0.26
			a.wave.Drop(u, v, 3.6+a.rng.Float32()*1.4, -0.14*float32(a.bedLevel.Peek()+0.35))
			a.lastRainVisual = f.Now
		}
	}

	// Smooth 9-dot bar levels.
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

	// Smoothly damp L0 background parallax.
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

	// Advance fixed-timestep 2D wave solver.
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

	// 0% idle GPU contract: stop display frame loop once calm and paused.
	return !a.shaderOnCPU && (isPlaying || a.wave.Active() || parMoving || dotsMoving)
}

func (a *playerApp) drawStage(p *ui.Painter, r ui.Rect) {
	cb := a.cardEl.Bounds()
	card := ui.Rect{X: cb.X - r.X, Y: cb.Y - r.Y, W: cb.W, H: cb.H}
	if card.W <= 1 || card.H <= 1 {
		cw := min(r.W*0.563, r.H*0.817*1.101)
		ch := cw / 1.101
		card = ui.Rect{X: (r.W - cw) * 0.5, Y: (r.H - ch) * 0.5, W: cw, H: ch}
	}
	radius := float32(math.Round(float64(clamp01((card.W-480)/360)*10 + 26)))
	if card.W >= 700 && card.W <= 740 {
		radius = 32
	}

	wasCPU := a.shaderOnCPU
	if a.shaderOnCPU = !p.Accelerated() && !a.forceShader; a.shaderOnCPU {
		p.Image(a.gardenBmp, r, ui.Cover)
		p.Shadow(card, radius, 0, 22, 54, 0, rgba(0, 0, 0, 0.45))
		p.Clip(card, radius, func() {
			p.Fill(card, rgba(255, 255, 255, 0.14), 0)
			obsAlpha := float32(0.96)
			if a.resetActive.Peek() {
				obsAlpha = 0.42
			}
			p.Fill(ui.Rect{X: card.X, Y: card.Y, W: card.W * 0.39, H: card.H}, rgba(7, 7, 7, obsAlpha), 0)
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
	ts := themeByID(a.activeTheme.Peek())
	obsAlpha := float32(1.0)
	if a.resetActive.Peek() {
		obsAlpha = 0.38
	}

	a.shaderVals.
		Vec4(a.uCardRect, card.X, card.Y, card.W, card.H).
		Float(a.uRadius, radius).
		Vec2(a.uParallax, a.parX, a.parY).
		Float(a.uWaveGain, waveGain).
		Float(a.uGlow, a.glow).
		Vec4(a.uThemeTint, ts.tintRGB[0], ts.tintRGB[1], ts.tintRGB[2], ts.sunLift).
		Vec4(a.uObsidianCol, ts.obsidianRGB[0], ts.obsidianRGB[1], ts.obsidianRGB[2], obsAlpha).
		Vec4(a.uRimTint, ts.rimRGB[0], ts.rimRGB[1], ts.rimRGB[2], 1.0)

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
		case mygo.MediaPlay:
			app.c.Post(app.play)
		case mygo.MediaPause:
			app.c.Post(app.pause)
		case mygo.MediaNext:
			app.c.Post(func() { app.nextAction(true) })
		case mygo.MediaPrevious:
			app.c.Post(func() { app.prevAction(true) })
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
		app.tray = initTrayAndShortcuts(app)
		initAutomation(app)
		win.OnClosed(func() {
			app.close()
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
