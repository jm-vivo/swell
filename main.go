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

	glassShaderOnce sync.Once
	glassShaderInst *shader.Shader
)

func getGlassShader() *shader.Shader {
	glassShaderOnce.Do(func() {
		glassShaderInst = shader.MustCompile(glassSource)
	})
	return glassShaderInst
}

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
	timerMin            *ui.Signal[int] // 0 = endless flow, 25/45/60/90 = countdown
	timerRemaining      *ui.Signal[time.Duration]
	flowElapsed         *ui.Signal[time.Duration]
	resetRemaining      *ui.Signal[time.Duration]
	timerRemExact       time.Duration
	flowElapsedExact    time.Duration
	resetRemExact       time.Duration
	previewRemExact     time.Duration
	lastClockAt         time.Time
	bgClockStop         chan struct{}
	licenseWatchStop    chan struct{}
	rhythmID            *ui.Signal[string]
	dailyFocusSec       map[string]int
	sceneFocusSec       map[string]int
	sceneFocusAccum     map[string]float64
	totalSessions       int
	statsRev            *ui.Signal[int]
	focusAccumSec       float64
	focusSaveAccum      float64
	traySyncCount       int
	lastSyncedTrayTitle string

	// Cold-launch URL / file events arriving before UI context mounts (strict FIFO order).
	pendingMu        sync.Mutex
	pendingLaunches  []pendingLaunchEvent
	drainingLaunches bool

	// Transparent licensing & 3-min non-blocking Pro contextual preview.
	licenseTierSig       *ui.Signal[licenseTier]
	selectedPlan         *ui.Signal[licenseTier]
	trialDaysLeft        *ui.Signal[int]
	trialEligible        *ui.Signal[bool]
	trialStartedUnix     int64
	licenseKey           string
	licenseInput         *ui.Signal[string]
	licenseStatusMsg     *ui.Signal[string]
	licenseCheckAccum    float64
	previewFeature       *ui.Signal[string]
	previewRemaining     *ui.Signal[time.Duration]
	committed            committedProfile
	nowFn                func() time.Time
	openURLFn            func(string) error
	checkoutWebRoot      string
	disableLocalCheckout bool
	checkoutSrv          checkoutServer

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
	audioMu      sync.Mutex
	synth        *endlessSoundscape
	bedSynth     *ambientBedSynth
	mixerBus     *mixerBusDecoder
	audioMeter   *meteringDecoder
	audioPly     *audio.Player
	audioTrackID string
	audioGen     uint64

	// System Menu Bar / Tray.
	tray *swellTray

	// Disable real OS audio / tray side effects during headless tests/renders.
	headless           bool
	asyncImportInTests bool
	forceShader        bool
	freezeTick         bool
}

type launchEventKind int

const (
	launchEventURL launchEventKind = iota
	launchEventFile
)

type pendingLaunchEvent struct {
	kind  launchEventKind
	value string
}

// committedProfile holds the user's persisted preferences separately from
// temporary 3-minute Free Pro preview selections.
type committedProfile struct {
	scene     int
	density   float64
	warmth    float64
	pulse     float64
	bedKind   bedKind
	bedLevel  float64
	bedTone   float64
	bed2Kind  bedKind
	bed2Level float64
	theme     themeID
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
	if st.DailyFocusSec == nil {
		st.DailyFocusSec = map[string]int{}
	}
	if st.SceneFocusSec == nil {
		st.SceneFocusSec = map[string]int{}
	}
	if st.AlbumBedMix == nil {
		st.AlbumBedMix = map[string]albumBedPref{}
	}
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

		timerMin:         ui.NewSignal(st.TimerMin),
		timerRemaining:   ui.NewSignal(initTimerRem),
		flowElapsed:      ui.NewSignal(time.Duration(0)),
		resetRemaining:   ui.NewSignal(resetDefaultDur),
		timerRemExact:    initTimerRem,
		flowElapsedExact: 0,
		resetRemExact:    resetDefaultDur,
		previewRemExact:  0,
		rhythmID:         ui.NewSignal(st.Rhythm),
		dailyFocusSec:    st.DailyFocusSec,
		sceneFocusSec:    st.SceneFocusSec,
		sceneFocusAccum:  map[string]float64{},
		totalSessions:    st.TotalSessions,
		statsRev:         ui.NewSignal(0),

		licenseTierSig:   ui.NewSignal(tier),
		selectedPlan:     ui.NewSignal(initialSelectedPlan(tier)),
		trialDaysLeft:    ui.NewSignal(trialDays),
		trialEligible:    ui.NewSignal(tier == tierFree && st.TrialStartedUnix == 0),
		trialStartedUnix: st.TrialStartedUnix,
		licenseKey:       st.LicenseKey,
		licenseInput:     ui.NewSignal(""),
		licenseStatusMsg: ui.NewSignal(""),
		previewFeature:   ui.NewSignal(""),
		previewRemaining: ui.NewSignal(time.Duration(0)),
		committed: committedProfile{
			scene:     st.ActiveScene,
			density:   st.Density,
			warmth:    st.Warmth,
			pulse:     st.Pulse,
			bedKind:   st.BedKind,
			bedLevel:  st.BedLevel,
			bedTone:   st.BedTone,
			bed2Kind:  st.Bed2Kind,
			bed2Level: st.Bed2Level,
			theme:     st.Theme,
		},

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

		synth:    synth,
		bedSynth: bedSynth,
		mixerBus: mixerBus,
		headless: headless,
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

func (a *playerApp) now() time.Time {
	if a.nowFn != nil {
		return a.nowFn()
	}
	return time.Now()
}

func (a *playerApp) currentStoredLicenseState() storedAppState {
	return storedAppState{
		TrialStartedUnix: a.trialStartedUnix,
		LicenseKey:       a.licenseKey,
	}
}

func (a *playerApp) isProFeatureActive() bool {
	sc := a.activeScene.Peek()
	if sc >= 4 {
		sc = a.prevNonResetScene
	}
	if sc >= 0 && sc < 4 {
		spec := soundscapes[sc]
		if spec.pro {
			return true
		}
		if math.Abs(a.sculptDensity.Peek()-spec.baseDensity) > 1e-4 ||
			math.Abs(a.sculptWarmth.Peek()-spec.baseWarmth) > 1e-4 ||
			math.Abs(a.sculptPulse.Peek()-spec.basePulse) > 1e-4 {
			return true
		}
	}
	if bedIsPro(a.bedKind.Peek()) || a.bed2Kind.Peek() != bedOff {
		return true
	}
	if themeByID(a.activeTheme.Peek()).pro {
		return true
	}
	return false
}

// syncCommittedFromCurrent updates the persisted baseline profile. For Pro users,
// every live setting commits; for Free users, only Free-eligible settings commit
// so temporary Pro preview states can never leak across restarts.
func (a *playerApp) syncCommittedFromCurrent(pro bool) {
	sc := a.activeScene.Peek()
	if sc < 0 || sc >= 4 {
		sc = a.prevNonResetScene
	}
	if sc < 0 || sc >= 4 {
		sc = 1
	}
	if pro {
		a.committed = committedProfile{
			scene:     sc,
			density:   a.sculptDensity.Peek(),
			warmth:    a.sculptWarmth.Peek(),
			pulse:     a.sculptPulse.Peek(),
			bedKind:   a.bedKind.Peek(),
			bedLevel:  a.bedLevel.Peek(),
			bedTone:   a.bedTone.Peek(),
			bed2Kind:  a.bed2Kind.Peek(),
			bed2Level: a.bed2Level.Peek(),
			theme:     a.activeTheme.Peek(),
		}
		return
	}
	if !soundscapes[sc].pro {
		spec := soundscapes[sc]
		a.committed.scene = sc
		a.committed.density = spec.baseDensity
		a.committed.warmth = spec.baseWarmth
		a.committed.pulse = spec.basePulse
	}
	if !bedIsPro(a.bedKind.Peek()) {
		a.committed.bedKind = a.bedKind.Peek()
		a.committed.bedLevel = a.bedLevel.Peek()
		a.committed.bedTone = a.bedTone.Peek()
	}
	a.committed.bed2Kind = bedOff
	a.committed.bed2Level = 0
	if !themeByID(a.activeTheme.Peek()).pro {
		a.committed.theme = a.activeTheme.Peek()
	}
}

func (a *playerApp) persistState() {
	if a.statePath == "" {
		return
	}
	pro := a.licenseTierSig.Peek() != tierFree
	a.syncCommittedFromCurrent(pro)
	prof := a.committed
	albumMix := make(map[string]albumBedPref, len(a.albumBedMix))
	for k, pref := range a.albumBedMix {
		if pro {
			albumMix[k] = pref
		} else {
			albumMix[k] = sanitizeAlbumBedForFree(pref)
		}
	}
	st := storedAppState{
		Version:          appStateVersion,
		Locale:           a.locale.Peek(),
		Theme:            prof.theme,
		CoreMode:         a.coreMode.Peek(),
		ActiveScene:      prof.scene,
		Density:          prof.density,
		Warmth:           prof.warmth,
		Pulse:            prof.pulse,
		BedKind:          prof.bedKind,
		BedLevel:         prof.bedLevel,
		BedTone:          prof.bedTone,
		Bed2Kind:         prof.bed2Kind,
		Bed2Level:        prof.bed2Level,
		Presets:          append([]soundscapePreset(nil), a.presets...),
		TimerMin:         a.timerMin.Peek(),
		Rhythm:           a.rhythmID.Peek(),
		AlbumBedMix:      albumMix,
		DailyFocusSec:    a.dailyFocusSec,
		SceneFocusSec:    a.sceneFocusSec,
		TotalSessions:    a.totalSessions,
		TrialStartedUnix: a.trialStartedUnix,
		LicenseKey:       a.licenseKey,
	}
	if !pro {
		st.sanitizeForFreeTier()
	}
	_ = saveAppState(a.statePath, st)
}

func (a *playerApp) refreshLicenseState(now time.Time) bool {
	if now.IsZero() {
		now = a.now()
	}
	prevTier := a.licenseTierSig.Peek()
	prevDays := a.trialDaysLeft.Peek()
	tier, days := a.currentStoredLicenseState().effectiveTier(now)
	eligible := tier == tierFree && a.trialStartedUnix == 0

	changed := tier != prevTier || days != prevDays || a.trialEligible.Peek() != eligible
	if tier != prevTier {
		a.licenseTierSig.Set(tier)
	}
	if days != prevDays {
		a.trialDaysLeft.Set(days)
	}
	if a.trialEligible.Peek() != eligible {
		a.trialEligible.Set(eligible)
	}

	if prevTier != tierFree && tier == tierFree {
		a.enforceFreeEntitlements()
		if a.isZH(false) {
			a.licenseStatusMsg.Set("Pro 授权或体验已到期，已平滑切换回免费版")
		} else {
			a.licenseStatusMsg.Set("Pro license or trial expired — smoothly returned to Free")
		}
		a.persistState()
		a.syncTray()
	} else if changed {
		a.syncTray()
	}
	return tier != tierFree
}

func (a *playerApp) hasProAccess(tracked bool) bool {
	if tracked {
		return a.licenseTierSig.Get() != tierFree
	}
	return a.refreshLicenseState(a.now())
}

func (a *playerApp) clearProPreviewState() {
	a.previewFeature.Set("")
	a.previewRemExact = 0
	a.previewRemaining.Set(0)
}

func (a *playerApp) startSevenDayTrial() {
	a.refreshLicenseState(a.now())
	curTier := a.licenseTierSig.Peek()
	if curTier == tierAnnual || curTier == tierLifetime || curTier == tierTrial {
		return
	}
	if a.trialStartedUnix > 0 {
		a.trialEligible.Set(false)
		if a.isZH(false) {
			a.licenseStatusMsg.Set("7 天体验已使用过，可继续免费使用或激活 Pro 密钥")
		} else {
			a.licenseStatusMsg.Set("Your 7-day trial has already been used — continue on Free or activate a Pro key")
		}
		return
	}
	a.trialStartedUnix = a.now().Unix()
	a.licenseTierSig.Set(tierTrial)
	a.trialDaysLeft.Set(7)
	a.trialEligible.Set(false)
	a.clearProPreviewState()
	a.syncCommittedFromCurrent(true)
	if a.isZH(false) {
		a.licenseStatusMsg.Set("已开启 7 天免绑卡 Pro 体验，到期自动平滑回免费版")
	} else {
		a.licenseStatusMsg.Set("7-day Pro trial active — no card required, auto-downgrades to Free")
	}
	a.persistState()
	a.syncTray()
}

func (a *playerApp) activateLicenseKey(rawKey string) error {
	payload, err := verifyLicenseKey(rawKey, a.now())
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
	if payload.Tier == tierAnnual || payload.Tier == tierLifetime {
		a.selectedPlan.Set(payload.Tier)
	}
	a.trialDaysLeft.Set(0)
	a.trialEligible.Set(false)
	a.clearProPreviewState()
	a.syncCommittedFromCurrent(true)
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
	if a.previewFeature.Peek() == "" || a.previewRemExact <= 0 {
		a.previewRemExact = proPreviewDur
		a.previewRemaining.Set(proPreviewDur)
	}
	a.previewFeature.Set(label)
}

func (a *playerApp) enforceFreeEntitlements() {
	a.clearProPreviewState()

	if a.committed.scene < 0 || a.committed.scene >= 4 || soundscapes[a.committed.scene].pro {
		a.committed.scene = 1 // Deep Work (Free)
	}
	base := soundscapes[a.committed.scene]
	a.committed.density = base.baseDensity
	a.committed.warmth = base.baseWarmth
	a.committed.pulse = base.basePulse
	if bedIsPro(a.committed.bedKind) {
		a.committed.bedKind = bedRain
	}
	a.committed.bed2Kind = bedOff
	a.committed.bed2Level = 0
	if themeByID(a.committed.theme).pro {
		a.committed.theme = themeKaresansui
	}

	a.prevNonResetScene = a.committed.scene
	if !a.resetActive.Peek() {
		curSc := a.activeScene.Peek()
		if curSc < 0 || curSc >= 4 || soundscapes[curSc].pro {
			a.activeScene.Set(a.committed.scene)
			a.synth.SetScene(a.committed.scene)
		}
	}

	// Always restore Sculpt sliders to the active Free soundscape's base recipe.
	activeSc := a.activeScene.Peek()
	if activeSc < 0 || activeSc >= 4 {
		activeSc = a.committed.scene
	}
	spec := soundscapes[activeSc]
	a.sculptDensity.Set(spec.baseDensity)
	a.sculptWarmth.Set(spec.baseWarmth)
	a.sculptPulse.Set(spec.basePulse)
	a.synth.SetSculpt(spec.baseDensity, spec.baseWarmth, spec.basePulse)

	if bedIsPro(a.bedKind.Peek()) {
		a.bedKind.Set(a.committed.bedKind)
		a.bedLevel.Set(a.committed.bedLevel)
		a.bedTone.Set(a.committed.bedTone)
		a.bedSynth.Configure(a.committed.bedKind, a.committed.bedLevel, a.committed.bedTone)
	}
	if bedIsPro(a.lastBedKind) {
		a.lastBedKind = bedRain
	}
	if a.bed2Kind.Peek() != bedOff || a.bed2Level.Peek() != 0 {
		a.bed2Kind.Set(bedOff)
		a.bed2Level.Set(0)
		a.bedSynth.ConfigureSecondary(bedOff, 0)
	}
	if themeByID(a.activeTheme.Peek()).pro {
		a.activeTheme.Set(a.committed.theme)
	}
	for k, pref := range a.albumBedMix {
		a.albumBedMix[k] = sanitizeAlbumBedForFree(pref)
	}

	a.repaintSculptSliders()
	a.syncNowPlaying()
	a.syncTray()
	if a.root.Valid() {
		a.root.Repaint()
	}
}

func (a *playerApp) endProPreview() {
	if a.hasProAccess(false) {
		a.clearProPreviewState()
		return
	}
	a.enforceFreeEntitlements()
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
	} else if !a.hasProAccess(false) && !a.isProFeatureActive() {
		a.clearProPreviewState()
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
		if err := a.syncLocalTrackToMixer(a.currentIdx.Peek(), a.position.Peek()); err != nil && a.playing.Peek() {
			a.handleLocalLoadError(a.currentTrack(false), err)
		}
	} else {
		a.audioMu.Lock()
		a.audioGen++
		a.audioMu.Unlock()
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
	a.activeScene.Set(idx)
	a.prevNonResetScene = idx
	a.sculptDensity.Set(sc.baseDensity)
	a.sculptWarmth.Set(sc.baseWarmth)
	a.sculptPulse.Set(sc.basePulse)
	a.synth.SetScene(idx)
	a.synth.SetSculpt(sc.baseDensity, sc.baseWarmth, sc.basePulse)

	if sc.pro && !a.hasProAccess(false) {
		a.triggerProPreview(sceneDisplayName(sc, a.isZH(false)))
	} else if !a.hasProAccess(false) && !a.isProFeatureActive() {
		a.clearProPreviewState()
	}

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
		idx := a.activeScene.Peek()
		custom := false
		if idx >= 0 && idx < 4 {
			sc := soundscapes[idx]
			custom = math.Abs(density-sc.baseDensity) > 1e-4 ||
				math.Abs(warmth-sc.baseWarmth) > 1e-4 ||
				math.Abs(pulse-sc.basePulse) > 1e-4
		}
		if custom {
			a.triggerProPreview(a.tr(false).secSculpt)
		} else if !a.isProFeatureActive() {
			a.clearProPreviewState()
		}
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
	if !a.hasProAccess(false) && !a.isProFeatureActive() {
		a.clearProPreviewState()
	}
	a.repaintSculptSliders()
	a.persistState()
}

func (a *playerApp) setBedKind(k bedKind) {
	pro := a.hasProAccess(false)
	a.bedKind.Set(k)
	if k != bedOff {
		if !bedIsPro(k) || pro {
			a.lastBedKind = k
		}
		if a.bedLevel.Peek() <= 0.01 {
			lvl := a.lastBedLevel
			if lvl <= 0.01 {
				lvl = 0.22
			}
			a.bedLevel.Set(lvl)
		}
	}
	a.bedSynth.Configure(k, a.bedLevel.Peek(), a.bedTone.Peek())
	if bedIsPro(k) && !pro {
		a.triggerProPreview(bedDisplayName(k, a.isZH(false)))
	} else if !pro && !a.isProFeatureActive() {
		a.clearProPreviewState()
	}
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
	pro := a.hasProAccess(false)
	a.bedLevel.Set(v)
	if v > 0.01 {
		a.lastBedLevel = v
		if a.bedKind.Peek() == bedOff {
			k := a.lastBedKind
			if k == bedOff || (bedIsPro(k) && !pro) {
				k = bedRain
			}
			a.bedKind.Set(k)
		}
	}
	curBed := a.bedKind.Peek()
	if bedIsPro(curBed) && !pro {
		a.triggerProPreview(bedDisplayName(curBed, a.isZH(false)))
	}
	a.bedSynth.Configure(curBed, v, a.bedTone.Peek())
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
	a.bed2Kind.Set(k)
	lvl := a.bed2Level.Peek()
	if k == bedOff {
		lvl = 0
		a.bed2Level.Set(0)
	} else if lvl <= 0.01 {
		lvl = 0.14
		a.bed2Level.Set(lvl)
	}
	a.bedSynth.ConfigureSecondary(k, lvl)
	if k != bedOff && !a.hasProAccess(false) {
		a.triggerProPreview(bedDisplayName(k, a.isZH(false)))
	} else if !a.hasProAccess(false) && !a.isProFeatureActive() {
		a.clearProPreviewState()
	}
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
	bed1 := a.bedKind.Peek()
	bed1Lvl := a.bedLevel.Peek()
	if bed1 == bedOff {
		bed1Lvl = 0
	}
	bed2 := a.bed2Kind.Peek()
	bed2Lvl := a.bed2Level.Peek()
	if bed2 == bedOff {
		bed2Lvl = 0
	}
	return soundscapePreset{
		Version:  1,
		Name:     name,
		SceneID:  sc.id,
		Density:  a.sculptDensity.Peek(),
		Warmth:   a.sculptWarmth.Peek(),
		Pulse:    a.sculptPulse.Peek(),
		BedKind:  bed1,
		BedLevel: bed1Lvl,
		BedTone:  a.bedTone.Peek(),
		Bed2Kind: bed2,
		Bed2Lvl:  bed2Lvl,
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
	a.setBedTone(p.BedTone)
	if p.BedKind == "" || p.BedKind == bedOff {
		a.setBedKind(bedOff)
	} else {
		a.setBedKind(p.BedKind)
		a.setBedLevel(p.BedLevel)
	}
	if p.Bed2Kind == "" || p.Bed2Kind == bedOff {
		a.setBed2Kind(bedOff)
	} else {
		a.setBed2Kind(p.Bed2Kind)
		a.setBed2Level(p.Bed2Lvl)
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
	pro := a.hasProAccess(false)
	if a.bedKind.Peek() == bedOff || a.bedLevel.Peek() <= 0.01 {
		k := a.lastBedKind
		if k == bedOff || (bedIsPro(k) && !pro) {
			k = bedRain
		}
		lvl := a.lastBedLevel
		if lvl <= 0.01 {
			lvl = 0.22
		}
		a.bedKind.Set(k)
		a.bedLevel.Set(lvl)
		a.bedSynth.Configure(k, lvl, a.bedTone.Peek())
		if bedIsPro(k) && !pro {
			a.triggerProPreview(bedDisplayName(k, a.isZH(false)))
		}
	} else {
		cur := a.bedKind.Peek()
		if !bedIsPro(cur) || pro {
			a.lastBedKind = cur
		}
		a.lastBedLevel = a.bedLevel.Peek()
		a.bedKind.Set(bedOff)
		a.bedSynth.Configure(bedOff, 0, a.bedTone.Peek())
		if !pro && !a.isProFeatureActive() {
			a.clearProPreviewState()
		}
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
		bed2 := a.bed2Kind.Peek()
		lvl2 := a.bed2Level.Peek()
		if bed2 == bedOff {
			lvl2 = 0
		}
		a.albumBedMix[key] = albumBedPref{
			Bed:    a.bedKind.Peek(),
			Level:  a.bedLevel.Peek(),
			Tone:   a.bedTone.Peek(),
			Bed2:   bed2,
			Level2: lvl2,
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
	bed1 := pref.Bed
	if bed1 == "" {
		bed1 = bedOff
	}
	bed2 := pref.Bed2
	if bed2 == "" {
		bed2 = bedOff
	}
	lvl1 := clampF64(pref.Level, 0, 1)
	tone1 := clampF64(pref.Tone, 0, 1)
	lvl2 := clampF64(pref.Level2, 0, 1)
	if bed2 == bedOff {
		lvl2 = 0
	}
	a.bedKind.Set(bed1)
	a.bedLevel.Set(lvl1)
	a.bedTone.Set(tone1)
	a.bedSynth.Configure(bed1, lvl1, tone1)
	a.bed2Kind.Set(bed2)
	a.bed2Level.Set(lvl2)
	a.bedSynth.ConfigureSecondary(bed2, lvl2)
	if !a.hasProAccess(false) {
		if bedIsPro(bed1) {
			a.triggerProPreview(bedDisplayName(bed1, a.isZH(false)))
		}
		if bed2 != bedOff {
			a.triggerProPreview(bedDisplayName(bed2, a.isZH(false)))
		}
	}
	a.repaintSculptSliders()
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
		dur := time.Duration(mins) * time.Minute
		a.timerRemExact = dur
		a.timerRemaining.Set(dur)
	} else {
		a.flowElapsedExact = 0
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
	a.resetRemExact = resetDefaultDur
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
	// Never silently restore a Pro soundscape after Reset without either active
	// Pro access or a live remaining Pro preview countdown.
	if soundscapes[restore].pro && !a.hasProAccess(false) {
		if a.previewFeature.Peek() == "" || a.previewRemExact <= 0 {
			restore = a.committed.scene
			if restore < 0 || restore >= 4 || soundscapes[restore].pro {
				restore = 1
			}
			a.prevNonResetScene = restore
			spec := soundscapes[restore]
			a.sculptDensity.Set(spec.baseDensity)
			a.sculptWarmth.Set(spec.baseWarmth)
			a.sculptPulse.Set(spec.basePulse)
			a.synth.SetSculpt(spec.baseDensity, spec.baseWarmth, spec.basePulse)
		}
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
	today := a.now().Format("2006-01-02")
	return a.dailyFocusSec[today]
}

func (a *playerApp) favoriteScene(tracked bool) soundscapeSpec {
	if tracked {
		a.statsRev.Get()
	}
	bestIdx := -1
	bestSec := 0
	for i := range 4 {
		if sec := a.sceneFocusSec[soundscapes[i].id]; sec > bestSec {
			bestSec = sec
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		return soundscapes[bestIdx]
	}
	scIdx := a.activeScene.Peek()
	if scIdx < 0 || scIdx >= 4 {
		scIdx = a.prevNonResetScene
	}
	if scIdx < 0 || scIdx >= 4 {
		scIdx = 1
	}
	return soundscapes[scIdx]
}

func (a *playerApp) weekFocusSeconds(tracked bool) (total int, days [7]int, labels [7]string) {
	if tracked {
		a.statsRev.Get()
	}
	now := a.now()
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
	a.audioGen++
	a.audioTrackID = ""
	if a.audioPly != nil {
		a.audioPly.Close()
		a.audioPly = nil
	}
	if a.mixerBus != nil {
		a.mixerBus.Close()
	}
	a.audioMeter = nil
}

func (a *playerApp) startBgClock() {
	if a.headless || a.c == nil || a.bgClockStop != nil {
		return
	}
	stop := make(chan struct{})
	a.bgClockStop = stop
	go func() {
		tk := time.NewTicker(time.Second)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-tk.C:
				if a.c == nil {
					return
				}
				a.c.Post(func() {
					if !a.playing.Peek() || a.freezeTick {
						return
					}
					if a.lastClockAt.IsZero() {
						a.lastClockAt = now
						return
					}
					elapsed := now.Sub(a.lastClockAt)
					if elapsed < 900*time.Millisecond {
						return
					}
					a.lastClockAt = now
					a.advanceActiveClocks(elapsed, now)
				})
			}
		}
	}()
}

func (a *playerApp) stopBgClock() {
	if a.bgClockStop != nil {
		close(a.bgClockStop)
		a.bgClockStop = nil
	}
	a.lastClockAt = time.Time{}
}

// startLicenseWatchdog periodically checks license/trial expiry even while
// playback is paused so an open paused app downgrades cleanly with 0% GPU load.
// Must be invoked once a.c (UI context) is initialized inside view().
func (a *playerApp) startLicenseWatchdog() {
	if a.headless || a.c == nil || a.licenseWatchStop != nil {
		return
	}
	a.startLicenseWatchdogLoop(30*time.Second, a.c.Post)
}

func (a *playerApp) startLicenseWatchdogLoop(interval time.Duration, post func(func())) {
	if interval <= 0 || post == nil || a.licenseWatchStop != nil {
		return
	}
	stop := make(chan struct{})
	a.licenseWatchStop = stop
	go func() {
		tk := time.NewTicker(interval)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				post(func() {
					a.refreshLicenseState(a.now())
				})
			}
		}
	}()
}

func (a *playerApp) stopLicenseWatchdog() {
	if a.licenseWatchStop != nil {
		close(a.licenseWatchStop)
		a.licenseWatchStop = nil
	}
}

func (a *playerApp) close() {
	a.stopBgClock()
	a.stopLicenseWatchdog()
	a.closeCheckoutServer()
	a.persistState()
	a.saveLibrary()
	if a.tray != nil {
		a.tray.close()
	}
	if !a.headless && a.win != nil {
		mygo.NowPlaying.Clear()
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
}

func (a *playerApp) handleLocalLoadError(tr track, err error) {
	a.audioMu.Lock()
	a.audioGen++
	a.audioTrackID = ""
	if a.audioPly != nil {
		a.audioPly.Pause()
	}
	a.audioMu.Unlock()
	if a.mixerBus != nil {
		a.mixerBus.SetLocalTrack(nil, nil)
	}
	a.stopBgClock()
	a.playing.Set(false)
	var msg string
	if a.isZH(false) {
		msg = fmt.Sprintf("无法播放「%s」：文件不存在或无法解码", tr.title)
	} else {
		msg = fmt.Sprintf("Cannot play %q: file missing or unreadable", tr.title)
	}
	a.loadingMsg.Set(msg)
	if a.c != nil {
		a.c.Toast(msg)
	}
	a.syncNowPlaying()
	a.syncTray()
	if a.dotsEl.Valid() {
		a.dotsEl.Repaint()
	}
	if err != nil {
		log.Printf("swell: local track load error (%s): %v", tr.path, err)
	}
}

func (a *playerApp) handleLocalTrackEnd(gen uint64, trackID string, epoch uint64, readErr error) {
	if a.coreMode.Peek() != modeLibrary || !a.playing.Peek() {
		return
	}
	cur := a.currentTrack(false)
	if cur.id != trackID {
		return
	}
	a.audioMu.Lock()
	stale := a.audioGen != gen || a.audioTrackID != trackID
	a.audioMu.Unlock()
	if stale {
		return
	}
	curEpoch, atEOF, curReadErr := a.mixerBus.LocalEOFState()
	if curEpoch != epoch || !atEOF {
		return
	}
	if readErr != nil || curReadErr != nil {
		err := readErr
		if err == nil {
			err = curReadErr
		}
		a.handleLocalLoadError(cur, err)
		return
	}
	a.nextTrack(true)
}

func (a *playerApp) syncLocalTrackToMixer(idx int, startAt time.Duration) error {
	if idx < 0 || idx >= len(a.tracks) {
		a.audioMu.Lock()
		a.audioGen++
		a.audioTrackID = ""
		a.audioMu.Unlock()
		if a.mixerBus != nil {
			a.mixerBus.SetLocalTrack(nil, nil)
		}
		return fmt.Errorf("invalid track index %d", idx)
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
			a.audioMu.Lock()
			a.audioGen++
			a.audioTrackID = ""
			a.audioMu.Unlock()
			a.mixerBus.SetLocalTrack(nil, nil)
			return err
		}
		d, _, err := audio.NewDecoder(f)
		if err != nil {
			_ = f.Close()
			a.audioMu.Lock()
			a.audioGen++
			a.audioTrackID = ""
			a.audioMu.Unlock()
			a.mixerBus.SetLocalTrack(nil, nil)
			return err
		}
		dec = d
	} else {
		a.audioMu.Lock()
		a.audioGen++
		a.audioTrackID = ""
		a.audioMu.Unlock()
		a.mixerBus.SetLocalTrack(nil, nil)
		return fmt.Errorf("track %q has no source", tr.title)
	}
	rt := newResampledTrack(dec, f, tr.replayGainDB, tr.hasReplayGain)
	if startAt > 0 && startAt < tr.duration {
		if err := rt.seek(startAt); err != nil {
			a.position.Set(0)
			log.Printf("swell: initial seek failed (%s): %v", tr.path, err)
		}
	}

	a.audioMu.Lock()
	a.audioGen++
	gen := a.audioGen
	trackID := tr.id
	a.audioTrackID = trackID
	a.audioMu.Unlock()

	a.loadingMsg.Set("")
	a.mixerBus.SetLocalTrack(rt, func(epoch uint64, readErr error) {
		a.audioMu.Lock()
		stale := a.audioGen != gen || a.audioTrackID != trackID
		a.audioMu.Unlock()
		if stale || a.c == nil {
			return
		}
		a.c.Post(func() {
			a.handleLocalTrackEnd(gen, trackID, epoch, readErr)
		})
	})
	return nil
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
			Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaStop | mygo.MediaNext | mygo.MediaPrevious,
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
		Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaStop | mygo.MediaNext | mygo.MediaPrevious | mygo.MediaSeek,
	})
}

func (a *playerApp) handleMediaCommand(cmd mygo.MediaCommand, pos time.Duration) {
	switch cmd {
	case mygo.MediaPlay:
		a.play()
	case mygo.MediaPause:
		a.pause()
	case mygo.MediaStop:
		a.pause()
		if a.coreMode.Peek() == modeLibrary {
			_ = a.seekTo(0)
		}
		if !a.headless && a.win != nil {
			mygo.NowPlaying.SetPlayback(mygo.PlaybackStopped, a.position.Peek())
		}
	case mygo.MediaNext:
		a.nextAction(true)
	case mygo.MediaPrevious:
		a.prevAction(true)
	case mygo.MediaSeek:
		if a.coreMode.Peek() == modeLibrary {
			_ = a.seekTo(pos)
		}
	}
}

func trayCountdownMinutes(rem time.Duration) int {
	if rem <= 0 {
		return 1
	}
	return max(1, int((rem+time.Minute-time.Second)/time.Minute))
}

func (a *playerApp) trayTitleForState() string {
	if !a.playing.Peek() {
		return ""
	}
	if a.resetActive.Peek() {
		return formatClock(a.resetRemaining.Peek())
	}
	if a.coreMode.Peek() == modeSoundscape && a.timerMin.Peek() > 0 {
		return fmt.Sprintf("%dm", trayCountdownMinutes(a.timerRemaining.Peek()))
	}
	return ""
}

func (a *playerApp) attachUIContext(c *ui.Context) {
	a.pendingMu.Lock()
	a.c = c
	startDrain := c != nil && len(a.pendingLaunches) > 0 && !a.drainingLaunches
	if startDrain {
		a.drainingLaunches = true
	}
	a.pendingMu.Unlock()

	if startDrain {
		c.Post(a.drainNextLaunch)
	}
}

func (a *playerApp) enqueueLaunchEvent(ev pendingLaunchEvent) {
	a.pendingMu.Lock()
	a.pendingLaunches = append(a.pendingLaunches, ev)
	c := a.c
	startDrain := c != nil && !a.drainingLaunches
	if startDrain {
		a.drainingLaunches = true
	}
	a.pendingMu.Unlock()
	if startDrain {
		c.Post(a.drainNextLaunch)
	}
}

func isPresetFilePath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".swellpreset")
}

func (a *playerApp) drainNextLaunch() {
	for {
		a.pendingMu.Lock()
		if len(a.pendingLaunches) == 0 {
			a.drainingLaunches = false
			a.pendingMu.Unlock()
			return
		}
		ev := a.pendingLaunches[0]
		if ev.kind == launchEventURL {
			a.pendingLaunches = a.pendingLaunches[1:]
			a.pendingMu.Unlock()
			a.handleDeepLink(ev.value)
			continue
		}
		if isPresetFilePath(ev.value) {
			a.pendingLaunches = a.pendingLaunches[1:]
			a.pendingMu.Unlock()
			a.importPresetFile(ev.value)
			continue
		}
		// Coalesce ONLY contiguous non-preset audio file/folder events so presets
		// and URLs always run strictly in arrival order relative to async audio scans.
		var batch []string
		for len(a.pendingLaunches) > 0 &&
			a.pendingLaunches[0].kind == launchEventFile &&
			!isPresetFilePath(a.pendingLaunches[0].value) {
			batch = append(batch, a.pendingLaunches[0].value)
			a.pendingLaunches = a.pendingLaunches[1:]
		}
		a.pendingMu.Unlock()

		// If audio scanning runs asynchronously, yield until it finishes applying on the UI thread.
		if a.importPathsWithDone(batch, true, false, a.drainNextLaunch) {
			return
		}
	}
}

func (a *playerApp) enqueueOpenURL(raw string) {
	if strings.TrimSpace(raw) == "" {
		return
	}
	a.enqueueLaunchEvent(pendingLaunchEvent{kind: launchEventURL, value: raw})
}

func (a *playerApp) enqueueOpenFile(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	a.enqueueLaunchEvent(pendingLaunchEvent{kind: launchEventFile, value: path})
}

func (a *playerApp) enqueueOpenFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	a.pendingMu.Lock()
	added := false
	for _, p := range paths {
		if strings.TrimSpace(p) != "" {
			a.pendingLaunches = append(a.pendingLaunches, pendingLaunchEvent{kind: launchEventFile, value: p})
			added = true
		}
	}
	c := a.c
	startDrain := added && c != nil && !a.drainingLaunches
	if startDrain {
		a.drainingLaunches = true
	}
	a.pendingMu.Unlock()
	if startDrain {
		c.Post(a.drainNextLaunch)
	}
}

func (a *playerApp) syncTray() {
	a.traySyncCount++
	a.lastSyncedTrayTitle = a.trayTitleForState()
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
	a.refreshLicenseState(a.now())
	if a.coreMode.Peek() == modeLibrary {
		idx := a.currentIdx.Peek()
		tr := a.currentTrack(false)
		pos := a.position.Peek()
		dur := a.duration.Peek()
		_, atEOF, readErr := a.mixerBus.LocalEOFState()
		needReload := readErr != nil
		if (dur > 0 && pos >= dur-200*time.Millisecond) || atEOF {
			pos = 0
			if atEOF && !needReload {
				if err := a.mixerBus.SeekLocal(0); err != nil {
					needReload = true
				} else {
					a.position.Set(0)
				}
			} else {
				a.position.Set(0)
			}
		}
		a.audioMu.Lock()
		needLoad := needReload || a.audioTrackID == "" || a.audioTrackID != tr.id
		a.audioMu.Unlock()
		if needLoad {
			if err := a.syncLocalTrackToMixer(idx, pos); err != nil {
				a.handleLocalLoadError(tr, err)
				return
			}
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
	a.lastClockAt = a.now()
	a.startBgClock()
	a.syncNowPlaying()
	a.syncTray()
	if !a.reduceMotion() {
		a.wave.Drop(0.20, 0.74, 7.6, -0.46)
		a.wave.Drop(0.66, 0.72, 6.4, -0.34)
	}
	a.wake()
}

func (a *playerApp) pause() {
	a.stopBgClock()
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
	if err := a.syncLocalTrackToMixer(idx, 0); err != nil {
		a.handleLocalLoadError(tr, err)
		return
	}

	if !a.reduceMotion() {
		a.wave.Drop(0.62, 0.56, 8.2, -0.54)
	}
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
	if autoplay {
		a.play()
	} else {
		a.pause()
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
	if a.resetActive.Peek() {
		a.exitResetMode(false)
	}
	a.timerPickerOpen.Set(false)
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
		wasPlaying := a.playing.Peek()
		inLibrary := a.coreMode.Peek() == modeLibrary
		a.audioMu.Lock()
		a.audioGen++
		a.audioTrackID = ""
		a.audioMu.Unlock()
		a.mixerBus.SetLocalTrack(nil, nil)

		nextIdx := -1
		for _, nextAlb := range buildAlbumSummaries(a.tracks) {
			if nextAlb.firstIdx >= 0 {
				a.activeAlbum.Set(nextAlb.key)
				a.currentIdx.Set(nextAlb.firstIdx)
				a.duration.Set(a.tracks[nextAlb.firstIdx].duration)
				a.position.Set(0)
				nextIdx = nextAlb.firstIdx
				break
			}
		}
		a.applyAlbumBedMixIfPinned()
		if inLibrary && wasPlaying {
			if nextIdx >= 0 {
				if err := a.syncLocalTrackToMixer(nextIdx, 0); err != nil {
					a.handleLocalLoadError(a.tracks[nextIdx], err)
				} else {
					a.syncNowPlaying()
					a.syncTray()
				}
			} else {
				a.pause()
			}
		} else {
			a.syncNowPlaying()
			a.syncTray()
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

func (a *playerApp) seekTo(d time.Duration) bool {
	if a.coreMode.Peek() != modeLibrary {
		return false
	}
	dur := a.duration.Peek()
	if d < 0 {
		d = 0
	}
	if d > dur {
		d = dur
	}
	if err := a.mixerBus.SeekLocal(d); err != nil {
		log.Printf("swell: seek failed: %v", err)
		actual := a.mixerBus.LocalPosition()
		if actual < 0 {
			actual = a.position.Peek()
		}
		if dur > 0 && actual > dur {
			actual = dur
		}
		a.position.Set(actual)
		if !a.headless && a.win != nil {
			st := mygo.PlaybackPaused
			if a.playing.Peek() {
				st = mygo.PlaybackPlaying
			}
			mygo.NowPlaying.SetPlayback(st, actual)
		}
		if a.progEl.Valid() {
			a.progEl.Repaint()
		}
		return false
	}
	a.position.Set(d)
	if !a.headless && a.win != nil {
		st := mygo.PlaybackPaused
		if a.playing.Peek() {
			st = mygo.PlaybackPlaying
		}
		mygo.NowPlaying.SetPlayback(st, d)
	}
	if a.progEl.Valid() {
		a.progEl.Repaint()
	}
	return true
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
	_ = a.importPathsWithDone(paths, playFirst, silent, nil)
}

// importPathsWithDone executes an arbitrary ordered slice of audio paths and
// .swellpreset files strictly in arrival order, coalescing only contiguous
// audio paths and waiting for async scans before continuing to subsequent segments.
func (a *playerApp) importPathsWithDone(paths []string, playFirst bool, silent bool, onDone func()) bool {
	if len(paths) == 0 {
		return false
	}
	for i := 0; i < len(paths); {
		if isPresetFilePath(paths[i]) {
			a.importPresetFile(paths[i])
			i++
			continue
		}
		start := i
		for i < len(paths) && !isPresetFilePath(paths[i]) {
			i++
		}
		batch := append([]string(nil), paths[start:i]...)
		rest := append([]string(nil), paths[i:]...)
		next := onDone
		if len(rest) > 0 {
			next = func() {
				if !a.importPathsWithDone(rest, playFirst, silent, onDone) && onDone != nil {
					onDone()
				}
			}
		}
		if a.importAudioBatch(batch, playFirst, silent, next) {
			return true
		}
	}
	return false
}

func (a *playerApp) importAudioBatch(paths []string, playFirst bool, silent bool, onDone func()) bool {
	if len(paths) == 0 {
		return false
	}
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

		addedPaths := make(map[string]bool, len(added))
		for _, tr := range added {
			if tr.path != "" {
				addedPaths[tr.path] = true
			}
		}

		firstNewIdx := -1
		for i, tr := range a.tracks {
			if tr.path != "" && addedPaths[tr.path] {
				firstNewIdx = i
				break
			}
		}
		if playFirst && firstNewIdx >= 0 {
			if a.resetActive.Peek() {
				a.exitResetMode(false)
			}
			a.timerPickerOpen.Set(false)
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

	if (a.headless && !a.asyncImportInTests) || a.c == nil {
		added, dirs, existing := scan()
		apply(added, dirs, existing)
		return false
	}

	c := a.c
	a.loadingMsg.Set("Scanning…")
	go func() {
		added, dirs, existing := scan()
		c.Post(func() {
			apply(added, dirs, existing)
			if onDone != nil {
				onDone()
			}
		})
	}()
	return true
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

func (a *playerApp) advancePreviewClock(delta time.Duration) {
	if delta <= 0 || a.previewFeature.Peek() == "" {
		return
	}
	prevSec := int64(a.previewRemExact / time.Second)
	a.previewRemExact -= delta
	if a.previewRemExact <= 0 {
		a.endProPreview()
	} else if int64(a.previewRemExact/time.Second) != prevSec {
		a.previewRemaining.Set(a.previewRemExact)
	}
}

// advanceActiveClocks advances all exact playback timers, pure-local focus stats,
// and periodic runtime license expiration checks without sub-second frame truncation.
func (a *playerApp) advanceActiveClocks(frameDelta time.Duration, now time.Time) {
	if frameDelta <= 0 {
		return
	}
	if now.IsZero() {
		now = a.now()
	}

	// Periodically re-check license/trial expiry while the app stays open.
	a.licenseCheckAccum += frameDelta.Seconds()
	if a.licenseCheckAccum >= 10.0 {
		a.licenseCheckAccum = 0
		a.refreshLicenseState(now)
	}

	if a.resetActive.Peek() {
		// Split delta cleanly at the Reset completion boundary so any overflow
		// time carries over seamlessly into focus timing & stats without loss.
		step := frameDelta
		var overflow time.Duration
		if a.resetRemExact <= frameDelta {
			step = max(a.resetRemExact, 0)
			overflow = frameDelta - step
		}
		a.breathElapsedSec += step.Seconds()
		env, expanding := a.updateBreathReadout(a.breathElapsedSec)
		a.synth.SetBreathEnvelope(env)
		if !a.reduceMotion() && expanding && now.Sub(a.lastBreathRipple) > 780*time.Millisecond {
			a.wave.BreathePulse(0.56, 0.50, 10+float32(env)*18, 9.5, -0.24)
			a.lastBreathRipple = now
		}
		prevSec := int64(a.resetRemExact / time.Second)
		a.resetRemExact -= step
		a.advancePreviewClock(step)
		if a.resetRemExact <= 0 {
			a.resetRemExact = 0
			a.resetRemaining.Set(0)
			a.exitResetMode(true)
			if overflow > 0 && a.playing.Peek() && !a.resetActive.Peek() {
				a.advanceActiveClocks(overflow, now)
			}
			return
		}
		if int64(a.resetRemExact/time.Second) != prevSec {
			a.resetRemaining.Set(a.resetRemExact)
			a.syncTray()
		}
		return
	}

	wallDt := frameDelta.Seconds()
	needTraySync := false

	// Accumulate pure-local daily focus time and independent per-soundscape listening time.
	a.focusAccumSec += wallDt
	a.focusSaveAccum += wallDt
	if a.focusAccumSec >= 1.0 {
		add := int(a.focusAccumSec)
		a.focusAccumSec -= float64(add)
		today := now.Format("2006-01-02")
		a.dailyFocusSec[today] += add
		if a.dailyFocusSec[today]%60 < add {
			a.statsRev.Update(func(n int) int { return n + 1 })
			needTraySync = true
		}
	}
	if a.coreMode.Peek() == modeSoundscape {
		if sc := a.activeScene.Peek(); sc >= 0 && sc < 4 {
			id := soundscapes[sc].id
			a.sceneFocusAccum[id] += wallDt
			if a.sceneFocusAccum[id] >= 1.0 {
				addSc := int(a.sceneFocusAccum[id])
				a.sceneFocusAccum[id] -= float64(addSc)
				a.sceneFocusSec[id] += addSc
			}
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
			sessionDur := time.Duration(mins) * time.Minute
			prevSec := int64(a.timerRemExact / time.Second)
			prevTrayMin := trayCountdownMinutes(a.timerRemExact)
			a.timerRemExact -= frameDelta
			if a.timerRemExact <= 0 {
				for a.timerRemExact <= 0 {
					a.synth.TriggerChime()
					a.totalSessions++
					a.timerRemExact += sessionDur
				}
				a.statsRev.Update(func(n int) int { return n + 1 })
				a.timerRemaining.Set(a.timerRemExact)
				a.persistState()
				needTraySync = true
				if a.progEl.Valid() {
					a.progEl.Repaint()
				}
			} else if int64(a.timerRemExact/time.Second) != prevSec {
				a.timerRemaining.Set(a.timerRemExact)
				if trayCountdownMinutes(a.timerRemExact) != prevTrayMin {
					needTraySync = true
				}
				if a.progEl.Valid() {
					a.progEl.Repaint()
				}
			}
		} else {
			prevSec := int64(a.flowElapsedExact / time.Second)
			a.flowElapsedExact += frameDelta
			if int64(a.flowElapsedExact/time.Second) != prevSec {
				a.flowElapsed.Set(a.flowElapsedExact)
			}
		}
	} else {
		var pos time.Duration
		a.audioMu.Lock()
		if a.audioPly != nil {
			pos = a.mixerBus.LocalPosition()
		} else {
			pos = a.position.Peek() + frameDelta
		}
		a.audioMu.Unlock()
		dur := a.duration.Peek()
		if dur > 0 && pos > dur {
			pos = dur
		}
		if !a.draggingProg && pos != a.position.Peek() {
			prev := a.position.Peek()
			if a.audioPly == nil || pos/time.Second != prev/time.Second || (pos-prev).Abs() >= 80*time.Millisecond {
				a.position.Set(pos)
				if a.progEl.Valid() {
					a.progEl.Repaint()
				}
			}
		}
	}

	// Contextual 3-min non-blocking Pro preview countdown.
	syncsBeforePreview := a.traySyncCount
	a.advancePreviewClock(frameDelta)

	// Sync Menu Bar ONCE after all timer, stat, and entitlement updates have settled.
	if needTraySync && a.traySyncCount == syncsBeforePreview {
		a.syncTray()
	}
}

func (a *playerApp) tick(f ui.Frame) bool {
	if a.freezeTick {
		return false
	}
	frameDelta := f.Delta
	if frameDelta < 0 {
		frameDelta = 0
	}
	dt := min(frameDelta.Seconds(), 0.08)
	reduce := a.reduceMotion()
	isPlaying := a.playing.Peek()
	inReset := a.resetActive.Peek()

	var targetBands [9]float32
	var targetGlow float32

	clockNow := f.Now
	if clockNow.IsZero() {
		clockNow = a.now()
	}

	if isPlaying {
		// 1. Advance exact timers & pure-local focus stats (deduplicated against background ticker).
		clockDelta := frameDelta
		if !a.headless {
			if !a.lastClockAt.IsZero() {
				clockDelta = clockNow.Sub(a.lastClockAt)
				if clockDelta < 0 {
					clockDelta = 0
				}
			}
			a.lastClockAt = clockNow
		}
		a.advanceActiveClocks(clockDelta, clockNow)
		inReset = a.resetActive.Peek()
	} else if frameDelta > 0 {
		// Even while paused, periodically re-check license/trial expiry.
		a.licenseCheckAccum += frameDelta.Seconds()
		if a.licenseCheckAccum >= 10.0 {
			a.licenseCheckAccum = 0
			a.refreshLicenseState(clockNow)
		}
	}

	if isPlaying {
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

func (a *playerApp) ensureShaderSlots() *shader.Shader {
	gs := getGlassShader()
	if a.shaderVals == nil {
		a.shaderVals = gs.NewValues()
		a.uCardRect = gs.Uniform("CardRect")
		a.uRadius = gs.Uniform("Radius")
		a.uParallax = gs.Uniform("Parallax")
		a.uWaveGain = gs.Uniform("WaveGain")
		a.uGlow = gs.Uniform("Glow")
		a.uThemeTint = gs.Uniform("ThemeTint")
		a.uObsidianCol = gs.Uniform("ObsidianCol")
		a.uRimTint = gs.Uniform("RimTint")
	}
	return gs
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

	gs := a.ensureShaderSlots()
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

	gs.Draw(p, r, shader.Options{
		Values: a.shaderVals,
		Images: [4]*ui.Bitmap{a.gardenBmp, a.wave.bmp},
	})
}

func main() {
	if maybeRunSnap() {
		return
	}

	// Precompile the liquid-glass Metal shader eagerly on real app launch.
	_ = getGlassShader()
	app := newPlayerApp(false)

	mygo.NowPlaying.OnCommand(func(cmd mygo.MediaCommand, pos time.Duration) {
		if app.c == nil {
			return
		}
		app.c.Post(func() { app.handleMediaCommand(cmd, pos) })
	})

	// Register URL & file open listeners BEFORE App.Run() so cold-launch
	// swell:// Shortcuts and double-clicked audio/preset files are never missed.
	mygo.App.OnOpenURL(app.enqueueOpenURL)
	mygo.App.OnOpenFile(app.enqueueOpenFile)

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
