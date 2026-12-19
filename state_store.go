package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CoreMode distinguishes Swell's dual-core scenes: endless procedural soundscapes
// vs local lossless music layered over a continuous ambient bed.
type coreMode string

const (
	modeSoundscape coreMode = "soundscape"
	modeLibrary    coreMode = "library"
)

type rightSubView string

const (
	subViewMain   rightSubView = "main"
	subViewSculpt rightSubView = "sculpt"
	subViewAlbums rightSubView = "albums"
	subViewStats  rightSubView = "stats"
)

type themeID string

const (
	themeKaresansui   themeID = "karesansui"
	themeMossRain     themeID = "moss_rain"
	themeNordicFrost  themeID = "nordic_frost"
	themeObsidianDusk themeID = "obsidian_dusk"
)

type themeSpec struct {
	id          themeID
	nameEN      string
	nameZH      string
	pro         bool
	tintRGB     [3]float32 // garden grade color multiplier
	sunLift     float32    // warm upper-left sun intensity
	obsidianRGB [3]float32 // left obsidian feather base RGB
	rimRGB      [3]float32 // directional rim highlight tint
}

var themeSpecs = []themeSpec{
	{
		id:          themeKaresansui,
		nameEN:      "Golden Karesansui",
		nameZH:      "黄金枯山水",
		pro:         false,
		tintRGB:     [3]float32{0.95, 0.97, 1.01},
		sunLift:     1.0,
		obsidianRGB: [3]float32{0.027, 0.027, 0.029},
		rimRGB:      [3]float32{1.0, 0.97, 0.92},
	},
	{
		id:          themeMossRain,
		nameEN:      "Kyoto Moss Rain",
		nameZH:      "京都雨夜青苔",
		pro:         true,
		tintRGB:     [3]float32{0.62, 0.80, 0.72},
		sunLift:     0.38,
		obsidianRGB: [3]float32{0.024, 0.036, 0.031},
		rimRGB:      [3]float32{0.89, 0.95, 0.92},
	},
	{
		id:          themeNordicFrost,
		nameEN:      "Nordic Frost",
		nameZH:      "北欧雾凇玻璃",
		pro:         true,
		tintRGB:     [3]float32{0.76, 0.86, 0.98},
		sunLift:     0.45,
		obsidianRGB: [3]float32{0.031, 0.039, 0.055},
		rimRGB:      [3]float32{0.92, 0.96, 1.0},
	},
	{
		id:          themeObsidianDusk,
		nameEN:      "Obsidian Dusk",
		nameZH:      "暮色黑曜竹林",
		pro:         true,
		tintRGB:     [3]float32{0.58, 0.56, 0.54},
		sunLift:     0.28,
		obsidianRGB: [3]float32{0.020, 0.020, 0.024},
		rimRGB:      [3]float32{0.91, 0.89, 0.86},
	},
}

func themeByID(id themeID) themeSpec {
	for _, ts := range themeSpecs {
		if ts.id == id {
			return ts
		}
	}
	return themeSpecs[0]
}

type breathRhythm struct {
	id        string
	inhaleSec float64
	holdSec   float64
	exhaleSec float64
	pauseSec  float64
}

var breathRhythms = []breathRhythm{
	{id: "4-4-6", inhaleSec: 4, holdSec: 4, exhaleSec: 6, pauseSec: 0},
	{id: "4-7-8", inhaleSec: 4, holdSec: 7, exhaleSec: 8, pauseSec: 0},
	{id: "4-4-4-4", inhaleSec: 4, holdSec: 4, exhaleSec: 4, pauseSec: 4},
}

func rhythmByID(id string) breathRhythm {
	for _, r := range breathRhythms {
		if r.id == id {
			return r
		}
	}
	return breathRhythms[0]
}

type albumBedPref struct {
	Bed    bedKind `json:"bed"`
	Level  float64 `json:"level"`
	Tone   float64 `json:"tone"`
	Bed2   bedKind `json:"bed2,omitempty"`
	Level2 float64 `json:"level2,omitempty"`
}

// soundscapePreset captures a shareable, exportable (.swellpreset) sound recipe.
type soundscapePreset struct {
	Version  int     `json:"version"`
	Name     string  `json:"name"`
	SceneID  string  `json:"sceneId"`
	Density  float64 `json:"density"`
	Warmth   float64 `json:"warmth"`
	Pulse    float64 `json:"pulse"`
	BedKind  bedKind `json:"bedKind"`
	BedLevel float64 `json:"bedLevel"`
	BedTone  float64 `json:"bedTone"`
	Bed2Kind bedKind `json:"bed2Kind,omitempty"`
	Bed2Lvl  float64 `json:"bed2Level,omitempty"`
	Theme    themeID `json:"theme,omitempty"`
}

func savePresetFile(path string, p soundscapePreset) error {
	p.Version = 1
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func loadPresetFile(path string) (soundscapePreset, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return soundscapePreset{}, err
	}
	return parsePresetJSON(raw, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
}

func parsePresetJSON(raw []byte, fallbackName string) (soundscapePreset, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return soundscapePreset{}, errors.New("preset must be a JSON object")
	}
	var rawObj struct {
		Version  *int     `json:"version"`
		Name     *string  `json:"name"`
		SceneID  *string  `json:"sceneId"`
		Density  *float64 `json:"density"`
		Warmth   *float64 `json:"warmth"`
		Pulse    *float64 `json:"pulse"`
		BedKind  *string  `json:"bedKind"`
		BedLevel *float64 `json:"bedLevel"`
		BedTone  *float64 `json:"bedTone"`
		Bed2Kind *string  `json:"bed2Kind"`
		Bed2Lvl  *float64 `json:"bed2Level"`
		Theme    *string  `json:"theme"`
	}
	if err := json.Unmarshal(trimmed, &rawObj); err != nil {
		return soundscapePreset{}, err
	}
	if rawObj.Version == nil || *rawObj.Version != 1 {
		v := 0
		if rawObj.Version != nil {
			v = *rawObj.Version
		}
		return soundscapePreset{}, fmt.Errorf("unsupported or missing preset version %d (expected 1)", v)
	}
	if rawObj.SceneID == nil {
		return soundscapePreset{}, errors.New("missing required sceneId")
	}
	idx := sceneIndexByID(*rawObj.SceneID)
	if idx < 0 || idx >= 4 {
		return soundscapePreset{}, fmt.Errorf("invalid sceneId %q", *rawObj.SceneID)
	}
	checkUnit := func(name string, ptr *float64, required bool, fallback float64) (float64, error) {
		if ptr == nil {
			if required {
				return 0, fmt.Errorf("missing required numeric field %q", name)
			}
			return fallback, nil
		}
		v := *ptr
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("field %q must be finite", name)
		}
		if v < 0 || v > 1 {
			return 0, fmt.Errorf("field %q out of [0, 1] range: %v", name, v)
		}
		return v, nil
	}

	density, err := checkUnit("density", rawObj.Density, true, 0)
	if err != nil {
		return soundscapePreset{}, err
	}
	warmth, err := checkUnit("warmth", rawObj.Warmth, true, 0)
	if err != nil {
		return soundscapePreset{}, err
	}
	pulse, err := checkUnit("pulse", rawObj.Pulse, true, 0)
	if err != nil {
		return soundscapePreset{}, err
	}

	bed1 := bedOff
	if rawObj.BedKind != nil && strings.TrimSpace(*rawObj.BedKind) != "" {
		k, ok := parseBedKind(*rawObj.BedKind)
		if !ok {
			return soundscapePreset{}, fmt.Errorf("invalid bedKind %q", *rawObj.BedKind)
		}
		bed1 = k
	}
	bedLevel, err := checkUnit("bedLevel", rawObj.BedLevel, bed1 != bedOff, 0)
	if err != nil {
		return soundscapePreset{}, err
	}
	bedTone, err := checkUnit("bedTone", rawObj.BedTone, bed1 != bedOff, 0.5)
	if err != nil {
		return soundscapePreset{}, err
	}
	if bed1 == bedOff {
		bedLevel = 0
	}

	bed2 := bedOff
	if rawObj.Bed2Kind != nil && strings.TrimSpace(*rawObj.Bed2Kind) != "" {
		k, ok := parseBedKind(*rawObj.Bed2Kind)
		if !ok {
			return soundscapePreset{}, fmt.Errorf("invalid bed2Kind %q", *rawObj.Bed2Kind)
		}
		bed2 = k
	}
	bed2Lvl, err := checkUnit("bed2Level", rawObj.Bed2Lvl, bed2 != bedOff, 0)
	if err != nil {
		return soundscapePreset{}, err
	}
	if bed2 == bedOff {
		bed2Lvl = 0
	}

	var theme themeID
	if rawObj.Theme != nil && strings.TrimSpace(*rawObj.Theme) != "" {
		normTheme := themeID(strings.ToLower(strings.TrimSpace(*rawObj.Theme)))
		if themeByID(normTheme).id != normTheme {
			return soundscapePreset{}, fmt.Errorf("invalid theme %q", *rawObj.Theme)
		}
		theme = normTheme
	}

	name := fallbackName
	if rawObj.Name != nil && strings.TrimSpace(*rawObj.Name) != "" {
		name = strings.TrimSpace(*rawObj.Name)
	}

	return soundscapePreset{
		Version:  1,
		Name:     name,
		SceneID:  soundscapes[idx].id,
		Density:  density,
		Warmth:   warmth,
		Pulse:    pulse,
		BedKind:  bed1,
		BedLevel: bedLevel,
		BedTone:  bedTone,
		Bed2Kind: bed2,
		Bed2Lvl:  bed2Lvl,
		Theme:    theme,
	}, nil
}

type licenseTier string

const (
	tierFree     licenseTier = "free"
	tierTrial    licenseTier = "trial"
	tierAnnual   licenseTier = "pro_annual"
	tierLifetime licenseTier = "pro_lifetime"
)

// licensePayload is the signed JSON body inside an offline Ed25519 Swell key:
// SWELL-V1-<base64url(json)>.<base64url(ed25519_sig)>
type licensePayload struct {
	Tier        licenseTier `json:"tier"`
	Email       string      `json:"email,omitempty"`
	IssuedUnix  int64       `json:"iat"`
	ExpiresUnix int64       `json:"exp,omitempty"` // 0 = lifetime v1
	MaxDevices  int         `json:"dev,omitempty"`
}

// licenseVerifyPubKeyB64 is the production Ed25519 verification public key
// (standard base64, 32-byte raw key) for offline SWELL-V1-... license keys.
// Release/CI builds may override this at link time for staging or key rotation:
//
//	go build -ldflags "-X main.licenseVerifyPubKeyB64=<base64-pubkey>" .
var licenseVerifyPubKeyB64 = "pCRFQ6iAsDobijzfEbNHGz7wRezMeQjXKd529w7iQQ8="

// licenseVerifyPubKey holds the decoded Ed25519 verification key initialized
// from licenseVerifyPubKeyB64. Tests may override via verifyLicenseKeyWithPub.
var licenseVerifyPubKey ed25519.PublicKey

func init() {
	licenseVerifyPubKey = mustDecodePubKey(licenseVerifyPubKeyB64)
}

func mustDecodePubKey(b64 string) ed25519.PublicKey {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil
	}
	return ed25519.PublicKey(raw)
}

func signLicenseKey(priv ed25519.PrivateKey, p licensePayload) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(priv, raw)
	return "SWELL-V1-" +
		base64.RawURLEncoding.EncodeToString(raw) + "." +
		base64.RawURLEncoding.EncodeToString(sig), nil
}

func verifyLicenseKey(key string, now time.Time) (licensePayload, error) {
	return verifyLicenseKeyWithPub(key, licenseVerifyPubKey, now)
}

func verifyLicenseKeyWithPub(key string, pub ed25519.PublicKey, now time.Time) (licensePayload, error) {
	key = strings.TrimSpace(key)
	if !strings.HasPrefix(key, "SWELL-V1-") {
		return licensePayload{}, errors.New("invalid license prefix")
	}
	body := strings.TrimPrefix(key, "SWELL-V1-")
	pEnc, sEnc, ok := strings.Cut(body, ".")
	if !ok || pEnc == "" || sEnc == "" {
		return licensePayload{}, errors.New("malformed license key")
	}
	raw, err := base64.RawURLEncoding.DecodeString(pEnc)
	if err != nil {
		return licensePayload{}, errors.New("invalid license payload")
	}
	sig, err := base64.RawURLEncoding.DecodeString(sEnc)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return licensePayload{}, errors.New("invalid license signature")
	}
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, raw, sig) {
		return licensePayload{}, errors.New("license signature verification failed")
	}
	var payload licensePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return licensePayload{}, errors.New("corrupt license payload")
	}
	if payload.Tier != tierAnnual && payload.Tier != tierLifetime {
		return licensePayload{}, errors.New("unsupported license tier")
	}
	if payload.ExpiresUnix > 0 && now.Unix() > payload.ExpiresUnix {
		return licensePayload{}, errors.New("license expired")
	}
	return payload, nil
}

type storedAppState struct {
	Version          int                     `json:"version"`
	Locale           string                  `json:"locale,omitempty"`
	Theme            themeID                 `json:"theme,omitempty"`
	CoreMode         coreMode                `json:"coreMode,omitempty"`
	ActiveScene      int                     `json:"activeScene"`
	Density          float64                 `json:"density"`
	Warmth           float64                 `json:"warmth"`
	Pulse            float64                 `json:"pulse"`
	BedKind          bedKind                 `json:"bedKind,omitempty"`
	BedLevel         float64                 `json:"bedLevel"`
	BedTone          float64                 `json:"bedTone"`
	Bed2Kind         bedKind                 `json:"bed2Kind,omitempty"`
	Bed2Level        float64                 `json:"bed2Level,omitempty"`
	Presets          []soundscapePreset      `json:"presets,omitempty"`
	TimerMin         int                     `json:"timerMin"`
	Rhythm           string                  `json:"rhythm,omitempty"`
	AlbumBedMix      map[string]albumBedPref `json:"albumBedMix,omitempty"`
	DailyFocusSec    map[string]int          `json:"dailyFocusSec,omitempty"`
	SceneFocusSec    map[string]int          `json:"sceneFocusSec,omitempty"`
	TotalSessions    int                     `json:"totalSessions,omitempty"`
	TrialStartedUnix int64                   `json:"trialStartedUnix,omitempty"`
	LicenseKey       string                  `json:"licenseKey,omitempty"`
}

const appStateVersion = 1

func defaultAppState() storedAppState {
	return storedAppState{
		Version:       appStateVersion,
		Locale:        "en",
		Theme:         themeKaresansui,
		CoreMode:      modeSoundscape,
		ActiveScene:   1, // Deep Work ready at launch
		Density:       0.38,
		Warmth:        0.72,
		Pulse:         0.45,
		BedKind:       bedRain,
		BedLevel:      0.22,
		BedTone:       0.65,
		Bed2Kind:      bedOff,
		Bed2Level:     0.14,
		Presets:       nil,
		TimerMin:      45,
		Rhythm:        "4-4-6",
		AlbumBedMix:   map[string]albumBedPref{},
		DailyFocusSec: map[string]int{},
		SceneFocusSec: map[string]int{},
	}
}

func defaultStatePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "Swell", "state.json")
}

func loadAppState(path string) storedAppState {
	st := defaultAppState()
	if path == "" {
		return st
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	var loaded storedAppState
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return st
	}
	if loaded.Locale == "zh" || loaded.Locale == "en" {
		st.Locale = loaded.Locale
	}
	if loaded.Theme != "" {
		st.Theme = themeByID(loaded.Theme).id
	}
	if loaded.CoreMode == modeSoundscape || loaded.CoreMode == modeLibrary {
		st.CoreMode = loaded.CoreMode
	}
	if loaded.ActiveScene >= 0 && loaded.ActiveScene < 4 {
		st.ActiveScene = loaded.ActiveScene
	}
	st.Density = clampF64(loaded.Density, 0, 1)
	st.Warmth = clampF64(loaded.Warmth, 0, 1)
	st.Pulse = clampF64(loaded.Pulse, 0, 1)
	if loaded.BedKind != "" {
		st.BedKind = loaded.BedKind
	}
	st.BedLevel = clampF64(loaded.BedLevel, 0, 1)
	st.BedTone = clampF64(loaded.BedTone, 0, 1)
	if loaded.Bed2Kind != "" {
		st.Bed2Kind = loaded.Bed2Kind
	}
	st.Bed2Level = clampF64(loaded.Bed2Level, 0, 1)
	if len(loaded.Presets) > 0 {
		st.Presets = loaded.Presets
	}
	if loaded.TimerMin == 0 || loaded.TimerMin == 25 || loaded.TimerMin == 45 || loaded.TimerMin == 60 || loaded.TimerMin == 90 {
		st.TimerMin = loaded.TimerMin
	}
	if loaded.Rhythm != "" {
		st.Rhythm = rhythmByID(loaded.Rhythm).id
	}
	if loaded.AlbumBedMix != nil {
		st.AlbumBedMix = loaded.AlbumBedMix
	}
	if loaded.DailyFocusSec != nil {
		st.DailyFocusSec = loaded.DailyFocusSec
	}
	if loaded.SceneFocusSec != nil {
		st.SceneFocusSec = loaded.SceneFocusSec
	}
	st.TotalSessions = max(0, loaded.TotalSessions)
	st.TrialStartedUnix = loaded.TrialStartedUnix
	st.LicenseKey = loaded.LicenseKey
	if !st.hasProAccess(time.Now()) {
		st.sanitizeForFreeTier()
	}
	return st
}

// sanitizeForFreeTier enforces Free entitlements on persisted preferences so
// temporary Pro preview selections or expired licenses can never stick across restarts.
func (st *storedAppState) sanitizeForFreeTier() {
	if st.ActiveScene < 0 || st.ActiveScene >= 4 || soundscapes[st.ActiveScene].pro {
		st.ActiveScene = 1 // Deep Work (Free)
	}
	sc := soundscapes[st.ActiveScene]
	st.Density = sc.baseDensity
	st.Warmth = sc.baseWarmth
	st.Pulse = sc.basePulse
	if bedIsPro(st.BedKind) {
		st.BedKind = bedRain
	}
	st.Bed2Kind = bedOff
	st.Bed2Level = 0
	if themeByID(st.Theme).pro {
		st.Theme = themeKaresansui
	}
	if len(st.AlbumBedMix) > 0 {
		clean := make(map[string]albumBedPref, len(st.AlbumBedMix))
		for k, pref := range st.AlbumBedMix {
			clean[k] = sanitizeAlbumBedForFree(pref)
		}
		st.AlbumBedMix = clean
	}
}

func sanitizeAlbumBedForFree(pref albumBedPref) albumBedPref {
	bed1 := pref.Bed
	if bed1 == "" {
		bed1 = bedOff
	}
	if bedIsPro(bed1) {
		bed1 = bedRain
	}
	return albumBedPref{
		Bed:    bed1,
		Level:  clampF64(pref.Level, 0, 1),
		Tone:   clampF64(pref.Tone, 0, 1),
		Bed2:   bedOff,
		Level2: 0,
	}
}

func saveAppState(path string, st storedAppState) error {
	if path == "" {
		return nil
	}
	st.Version = appStateVersion
	// Retain only the last 30 days of local focus statistics to stay compact.
	if len(st.DailyFocusSec) > 30 {
		cutoff := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
		for day := range st.DailyFocusSec {
			if day < cutoff {
				delete(st.DailyFocusSec, day)
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (st storedAppState) effectiveTier(now time.Time) (tier licenseTier, trialDaysLeft int) {
	if st.LicenseKey != "" {
		if payload, err := verifyLicenseKey(st.LicenseKey, now); err == nil {
			return payload.Tier, 0
		}
	}
	if st.TrialStartedUnix > 0 {
		elapsed := now.Sub(time.Unix(st.TrialStartedUnix, 0))
		const trialDur = 7 * 24 * time.Hour
		if elapsed >= 0 && elapsed < trialDur {
			rem := int((trialDur-elapsed+24*time.Hour-time.Second)/(24*time.Hour))
			return tierTrial, max(1, rem)
		}
	}
	return tierFree, 0
}

func (st storedAppState) hasProAccess(now time.Time) bool {
	tier, _ := st.effectiveTier(now)
	return tier != tierFree
}

func formatFocusDuration(sec int, zh bool) string {
	if sec < 60 {
		if zh {
			return fmt.Sprintf("%d 分钟", max(0, sec)/60)
		}
		return "0m"
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

func clampF64(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
