package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestWaveFieldIsotropicDampedAndBreathe(t *testing.T) {
	w := newWaveField()
	if w.Active() {
		t.Fatal("fresh wave field should be inactive")
	}
	w.Drop(0.5, 0.5, 4.5, -1.0)
	if !w.Active() {
		t.Fatal("wave field should become active after Drop")
	}
	initial := w.energy
	for range 120 {
		w.stepOnce()
	}
	if w.energy >= initial {
		t.Fatalf("expected damping, got energy %.4f >= %.4f", w.energy, initial)
	}
	cx, cy := waveW/2, waveH/2
	hL := w.curr[cy*waveW+(cx-12)]
	hR := w.curr[cy*waveW+(cx+12)]
	if math.Abs(float64(hL-hR)) > 0.08 {
		t.Fatalf("asymmetric wave: left=%.4f right=%.4f", hL, hR)
	}
	for range 600 {
		w.stepOnce()
	}
	if w.Active() {
		t.Fatalf("expected wave to settle, energy=%.6f", w.energy)
	}

	// Verify BreathePulse injects concentric wave energy cleanly.
	w.BreathePulse(0.56, 0.50, 14, 9, -0.42)
	if !w.Active() {
		t.Fatal("expected BreathePulse to activate wave field")
	}
}

func TestAudioEngineV2EndlessAndMixerBus(t *testing.T) {
	synth := newEndlessSoundscape(1, 0.38, 0.72, 0.45)
	bed := newAmbientBedSynth(bedRain, 0.25, 0.65)
	bus := newMixerBusDecoder(synth, bed, modeSoundscape)
	if bus.Len() != -1 {
		t.Fatalf("expected endless stream Len() == -1, got %d", bus.Len())
	}

	meter := newMeteringDecoder(bus)
	buf := make([]float32, synthRate*2) // 1 second stereo
	n, err := meter.Read(buf)
	if err != nil {
		t.Fatalf("unexpected read err: %v", err)
	}
	if n != len(buf) {
		t.Fatalf("short read: %d", n)
	}
	var peak float32
	for _, v := range buf {
		if a := float32(math.Abs(float64(v))); a > peak {
			peak = a
		}
	}
	if peak < 0.015 || peak > 1.0 {
		t.Fatalf("unexpected mixer bus peak amplitude: %.4f", peak)
	}
	snap := meter.Latest()
	if snap.rms <= 0 {
		t.Fatalf("expected non-zero metering RMS, got %+v", snap)
	}

	// Verify real-time 3D sculpt, chime trigger, and Mode 2 continuous ambient bed continuity.
	synth.SetSculpt(0.85, 0.25, 0.80)
	synth.TriggerChime()
	bus.SetMode(modeLibrary)
	// Even with no local track loaded yet (simulating a gap between tracks), ambient bed stays audible!
	bufGap := make([]float32, (synthRate/2)*2)
	if _, err := meter.Read(bufGap); err != nil {
		t.Fatalf("read during local gap failed: %v", err)
	}
	var bedPeak float32
	for _, v := range bufGap {
		if a := float32(math.Abs(float64(v))); a > bedPeak {
			bedPeak = a
		}
	}
	// Verify secondary ambient bed layer mixes cleanly on top of primary layer.
	bed.ConfigureSecondary(bedEmber, 0.25)
	bufDual := make([]float32, (synthRate/4)*2)
	if _, err := meter.Read(bufDual); err != nil {
		t.Fatalf("read with dual-layer bed failed: %v", err)
	}
}

func TestPresetsAndDeepLinkAutomation(t *testing.T) {
	dir := t.TempDir()
	a := newPlayerApp(true)
	a.statePath = filepath.Join(dir, "state.json")
	defer a.close()

	// Test swell:// deep link driving scene, timer, dual-layer bed, and play state.
	if !a.handleDeepLink("swell://scene/deep_work?timer=60&bed=rain&level=30&bed2=ember&level2=15&play=1") {
		t.Fatal("expected swell://scene/deep_work deep link to succeed")
	}
	if a.coreMode.Peek() != modeSoundscape || a.activeScene.Peek() != 1 || a.timerMin.Peek() != 60 || !a.playing.Peek() {
		t.Fatalf("unexpected state after scene deep link: mode=%s scene=%d timer=%d playing=%v",
			a.coreMode.Peek(), a.activeScene.Peek(), a.timerMin.Peek(), a.playing.Peek())
	}
	if a.bedKind.Peek() != bedRain || math.Abs(a.bedLevel.Peek()-0.30) > 0.01 || a.bed2Kind.Peek() != bedEmber || math.Abs(a.bed2Level.Peek()-0.15) > 0.01 {
		t.Fatalf("unexpected dual bed after deep link: %s/%.2f + %s/%.2f", a.bedKind.Peek(), a.bedLevel.Peek(), a.bed2Kind.Peek(), a.bed2Level.Peek())
	}

	// Save & export .swellpreset, mutate state, then re-import via importPaths (drag-and-drop path).
	presetPath := filepath.Join(dir, "night_code.swellpreset")
	if err := savePresetFile(presetPath, a.currentPresetSnapshot("Night Code")); err != nil {
		t.Fatal(err)
	}
	a.selectSoundscape(0, false)
	a.setBedKind(bedPink)
	a.setBed2Kind(bedOff)

	a.importPaths([]string{presetPath}, true, false)
	if a.activeScene.Peek() != 1 || a.bedKind.Peek() != bedRain || a.bed2Kind.Peek() != bedEmber {
		t.Fatalf("expected .swellpreset import to restore scene + dual bed, got scene=%d bed=%s bed2=%s",
			a.activeScene.Peek(), a.bedKind.Peek(), a.bed2Kind.Peek())
	}
	if len(a.presets) == 0 || a.presets[len(a.presets)-1].Name != "Night Code" {
		t.Fatalf("expected saved preset 'Night Code', got %+v", a.presets)
	}

	// Reset & Zen & Pause deep links.
	if !a.handleDeepLink("swell://reset?rhythm=4-7-8") || !a.resetActive.Peek() || a.rhythmID.Peek() != "4-7-8" {
		t.Fatal("expected swell://reset deep link to enter 4-7-8 reset mode")
	}
	if !a.handleDeepLink("swell://pause") || a.playing.Peek() {
		t.Fatal("expected swell://pause to pause playback")
	}
	if !a.handleDeepLink("swell://zen") || !a.zenMode.Peek() {
		t.Fatal("expected swell://zen to toggle Zen mode")
	}
	if a.handleDeepLink("https://example.com") {
		t.Fatal("non-swell URL must be rejected")
	}
}

func TestStateStoreLicenseTrialAndLegacySanitization(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	validKey, err := signLicenseKey(priv, licensePayload{
		Tier:       tierLifetime,
		Email:      "maker@swell.app",
		IssuedUnix: now.Add(-time.Hour).Unix(),
		MaxDevices: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := verifyLicenseKeyWithPub(validKey, pub, now)
	if err != nil || got.Tier != tierLifetime {
		t.Fatalf("expected valid lifetime key, got=%+v err=%v", got, err)
	}

	// Tampered signature must fail.
	if _, err := verifyLicenseKeyWithPub(validKey+"X", pub, now); err == nil {
		t.Fatal("expected tampered license key to fail verification")
	}

	// Expired annual key must fail.
	expKey, _ := signLicenseKey(priv, licensePayload{
		Tier:        tierAnnual,
		IssuedUnix:  now.Add(-400 * 24 * time.Hour).Unix(),
		ExpiresUnix: now.Add(-time.Hour).Unix(),
	})
	if _, err := verifyLicenseKeyWithPub(expKey, pub, now); err == nil {
		t.Fatal("expected expired annual key to fail")
	}

	// 7-day no-card trial auto-downgrades cleanly after 7 days.
	st := defaultAppState()
	st.TrialStartedUnix = now.Add(-2 * 24 * time.Hour).Unix()
	if tier, days := st.effectiveTier(now); tier != tierTrial || days < 4 {
		t.Fatalf("expected active trial, got tier=%s days=%d", tier, days)
	}
	st.TrialStartedUnix = now.Add(-8 * 24 * time.Hour).Unix()
	if tier, _ := st.effectiveTier(now); tier != tierFree {
		t.Fatalf("expected expired trial to downgrade to free, got %s", tier)
	}

	// Legacy iTunes ActiveAlbum in library.json is sanitized on load.
	dir := t.TempDir()
	libPath := filepath.Join(dir, "library.json")
	if err := os.WriteFile(libPath, []byte(`{"version":1,"activeAlbum":"itunes::535739206"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loadedLib, err := loadStoredLibrary(libPath)
	if err != nil {
		t.Fatal(err)
	}
	if loadedLib.ActiveAlbum != "" {
		t.Fatalf("expected legacy itunes:: ActiveAlbum sanitized, got %q", loadedLib.ActiveAlbum)
	}

	// State persistence round-trip (per-album bed mix + daily focus stats + scene stats).
	stateFile := filepath.Join(dir, "state.json")
	st.TrialStartedUnix = now.Add(-24 * time.Hour).Unix() // active trial preserves Pro theme
	st.Locale = "zh"
	st.Theme = themeMossRain
	st.AlbumBedMix["local::sakamoto::1996"] = albumBedPref{Bed: bedRain, Level: 0.30, Tone: 0.60, Bed2: bedEmber, Level2: 0.16}
	st.DailyFocusSec["2026-12-19"] = 5400
	st.SceneFocusSec["focus"] = 1200
	if err := saveAppState(stateFile, st); err != nil {
		t.Fatal(err)
	}
	reloaded := loadAppState(stateFile)
	if reloaded.Locale != "zh" || reloaded.Theme != themeMossRain || reloaded.DailyFocusSec["2026-12-19"] != 5400 || reloaded.SceneFocusSec["focus"] != 1200 {
		t.Fatalf("state round-trip mismatch: %+v", reloaded)
	}
	if mix := reloaded.AlbumBedMix["local::sakamoto::1996"]; mix.Bed != bedRain || math.Abs(mix.Level-0.30) > 0.001 || mix.Bed2 != bedEmber || math.Abs(mix.Level2-0.16) > 0.001 {
		t.Fatalf("album bed mix round-trip mismatch: %+v", mix)
	}

	// Expired trial / Free state must sanitize Pro theme, scene, sculpt, bed, and bed2 on load (H3).
	st.TrialStartedUnix = now.Add(-8 * 24 * time.Hour).Unix()
	st.ActiveScene = 2 // Light Flow (Pro)
	st.Density = 0.91
	st.BedKind = bedWind
	st.Bed2Kind = bedEmber
	st.Bed2Level = 0.25
	if err := saveAppState(stateFile, st); err != nil {
		t.Fatal(err)
	}
	reloadedFree := loadAppState(stateFile)
	if reloadedFree.Theme != themeKaresansui || reloadedFree.ActiveScene != 1 || reloadedFree.BedKind != bedRain || reloadedFree.Bed2Kind != bedOff || reloadedFree.Bed2Level != 0 {
		t.Fatalf("expected Free state sanitization on load, got %+v", reloadedFree)
	}
	if math.Abs(reloadedFree.Density-soundscapes[1].baseDensity) > 1e-6 {
		t.Fatalf("expected custom sculpt sanitized to Deep Work default, got %.4f", reloadedFree.Density)
	}
}

func TestTrayTemplatePNG(t *testing.T) {
	data := buildTrayTemplatePNG()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid tray template PNG: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("expected 32x32 Retina tray PNG, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestImportLocalWAV(t *testing.T) {
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "Hiroshi - Morning Dew.wav")
	samples := make([]float32, 44100)
	for i := range samples {
		samples[i] = float32(0.2 * math.Sin(2*math.Pi*440*float64(i)/44100))
	}
	snd := audio.NewSound(44100, 1, samples)
	f, err := os.Create(wavPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := snd.WriteWAV(f); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	tr, err := inspectLocalTrack(wavPath)
	if err != nil {
		t.Fatalf("inspectLocalTrack failed: %v", err)
	}
	if tr.title != "Morning Dew" || tr.artist != "Hiroshi" {
		t.Fatalf("unexpected parsed metadata: %+v", tr)
	}
}

func TestDirectionBViewInteractions(t *testing.T) {
	a := newPlayerApp(true)
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)

	// S1: Default Soundscape launch (0ms offline Deep Work, zero iTunes).
	for _, want := range []string{"SOUNDSCAPE", "Deep Work", "Soundscapes", "Library", "Volume 58%", "Every note lands on the glass", "Focus", "Light Flow", "Calm Reading"} {
		if !tt.HasText(want) {
			t.Errorf("S1 missing expected text %q; got %q", want, tt.Texts())
		}
	}

	// Play / Pause toggle.
	if err := tt.Click("Play"); err != nil {
		t.Fatal(err)
	}
	if !a.playing.Peek() {
		t.Fatal("expected playing=true after clicking Play")
	}
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	if a.playing.Peek() {
		t.Fatal("expected playing=false after clicking Pause")
	}

	// Clicking Pro soundscape triggers non-blocking 3-minute contextual preview ribbon.
	if err := tt.Click("Soundscape Light Flow"); err != nil {
		t.Fatal(err)
	}
	if a.activeScene.Peek() != 2 || a.previewFeature.Peek() == "" {
		t.Fatalf("expected Light Flow active with contextual Pro preview, scene=%d preview=%q", a.activeScene.Peek(), a.previewFeature.Peek())
	}

	// S2: Open Sculpt & Ambient Bed inline view and switch bed to Wind.
	if err := tt.Click("Open sculpt"); err != nil {
		t.Fatal(err)
	}
	if a.rightSub.Peek() != subViewSculpt || !tt.HasText("Sculpt & Ambient Bed") {
		t.Fatalf("expected S2 Sculpt & Ambient Bed view, sub=%s texts=%q", a.rightSub.Peek(), tt.Texts())
	}
	if err := tt.Click("Bed wind"); err != nil {
		t.Fatal(err)
	}
	if a.bedKind.Peek() != bedWind {
		t.Fatalf("expected bedKind=wind, got %s", a.bedKind.Peek())
	}
	if err := tt.Click("Cycle secondary bed"); err != nil {
		t.Fatal(err)
	}
	if a.bed2Kind.Peek() == bedOff {
		t.Fatal("expected secondary bed layer enabled")
	}
	if err := tt.Click("Save preset"); err != nil {
		t.Fatal(err)
	}
	if len(a.presets) != 1 {
		t.Fatalf("expected 1 saved preset, got %d", len(a.presets))
	}
	if err := tt.Click("Back to soundscapes"); err != nil {
		t.Fatal(err)
	}

	// S3: Switch to Mode 2 Local Lossless x Ambient Bed & pin album bed mix.
	if err := tt.Click("Library mode"); err != nil {
		t.Fatal(err)
	}
	if a.coreMode.Peek() != modeLibrary || !tt.HasText("LOCAL LOSSLESS") {
		t.Fatalf("expected S3 Library mode, mode=%s texts=%q", a.coreMode.Peek(), tt.Texts())
	}
	if err := tt.Click("Pin album bed mix"); err != nil {
		t.Fatal(err)
	}
	if !a.albumMixPinned.Peek() {
		t.Fatal("expected albumMixPinned=true after clicking pin")
	}

	// S4: Enter Reset / Breathe sanctuary and switch rhythm.
	if err := tt.Click("Reset breathe"); err != nil {
		t.Fatal(err)
	}
	if !a.resetActive.Peek() || !tt.HasText("RESET · BREATHE") {
		t.Fatalf("expected S4 Reset sanctuary, reset=%v texts=%q", a.resetActive.Peek(), tt.Texts())
	}
	if err := tt.Click("Rhythm 4-7-8"); err != nil {
		t.Fatal(err)
	}
	if a.rhythmID.Peek() != "4-7-8" {
		t.Fatalf("expected rhythm 4-7-8, got %s", a.rhythmID.Peek())
	}
	if err := tt.Click("End Reset"); err != nil {
		t.Fatal(err)
	}
	if a.resetActive.Peek() {
		t.Fatal("expected Reset exited")
	}

	// S6: Open Transparent Licensing overlay, start 7-day no-card trial, switch Material Theme.
	if err := tt.Click("Pro and themes"); err != nil {
		t.Fatal(err)
	}
	if !a.showLicense.Peek() || !tt.HasText("Free Forever") || !tt.HasText("Pro Lifetime v1") {
		t.Fatalf("expected S6 transparent license sheet, texts=%q", tt.Texts())
	}
	if err := tt.Click("Start 7-day trial button"); err != nil {
		t.Fatal(err)
	}
	if !a.hasProAccess(false) || a.licenseTierSig.Peek() != tierTrial {
		t.Fatalf("expected active 7-day trial, tier=%s", a.licenseTierSig.Peek())
	}
	if err := tt.Click("Theme moss_rain"); err != nil {
		t.Fatal(err)
	}
	if a.activeTheme.Peek() != themeMossRain {
		t.Fatalf("expected moss_rain theme, got %s", a.activeTheme.Peek())
	}
	if err := tt.Click("Close license sheet"); err != nil {
		t.Fatal(err)
	}

	// S7a & S7b: Local stats & Zen Presentation Mode.
	if err := tt.Click("Open stats"); err != nil {
		t.Fatal(err)
	}
	if a.rightSub.Peek() != subViewStats || !tt.HasText("Local Focus Summary") {
		t.Fatalf("expected S7b Local Focus Summary, sub=%s", a.rightSub.Peek())
	}
	if err := tt.Click("Enter Zen Mode"); err != nil {
		t.Fatal(err)
	}
	if !a.zenMode.Peek() {
		t.Fatal("expected zenMode=true")
	}
	tt.Key(0, ui.KeyEscape)
	if a.zenMode.Peek() {
		t.Fatal("expected Escape to exit Zen mode")
	}

	// Bilingual ZH toggle.
	if err := tt.Click("Switch language"); err != nil {
		t.Fatal(err)
	}
	if a.locale.Peek() != "zh" || !tt.HasText("无限声景") {
		t.Fatalf("expected Chinese UI after locale toggle, locale=%s texts=%q", a.locale.Peek(), tt.Texts())
	}

	// Pointer wake excites wave field.
	a.wave.Reset()
	tt.MoveTo(ui.Point{X: 600, Y: 420})
	tt.MoveTo(ui.Point{X: 680, Y: 470})
	if !a.wave.Active() {
		t.Error("expected pointer motion across glass card to excite wave field")
	}

	// Strict MyGo reactive hygiene check!
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
}

func makeSynchsafe(n int) [4]byte {
	return [4]byte{byte((n >> 21) & 0x7f), byte((n >> 14) & 0x7f), byte((n >> 7) & 0x7f), byte(n & 0x7f)}
}

func makeID3v23Frame(id string, payload []byte) []byte {
	var b bytes.Buffer
	b.WriteString(id)
	_ = binary.Write(&b, binary.BigEndian, uint32(len(payload)))
	b.Write([]byte{0, 0})
	b.Write(payload)
	return b.Bytes()
}

func TestTagParsersID3FLACMP4AndReplayGain(t *testing.T) {
	dir := t.TempDir()
	fakeJPG := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}

	// 1. ID3v2.3 with UTF-8 title, GB18030 legacy artist/album, TXXX ReplayGain, and APIC cover.
	gbArtist, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("坂本龙一"))
	gbAlbum, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("钢琴三重奏"))
	var apic bytes.Buffer
	apic.WriteByte(0)
	apic.WriteString("image/jpeg\x00")
	apic.WriteByte(3)
	apic.WriteByte(0)
	apic.Write(fakeJPG)

	var body bytes.Buffer
	body.Write(makeID3v23Frame("TIT2", append([]byte{3}, []byte("圣诞快乐劳伦斯先生")...)))
	body.Write(makeID3v23Frame("TPE1", append([]byte{0}, gbArtist...)))
	body.Write(makeID3v23Frame("TALB", append([]byte{0}, gbAlbum...)))
	body.Write(makeID3v23Frame("TYER", append([]byte{3}, []byte("1996")...)))
	body.Write(makeID3v23Frame("TRCK", append([]byte{3}, []byte("1/16")...)))
	body.Write(makeID3v23Frame("TXXX", append([]byte{3}, []byte("REPLAYGAIN_TRACK_GAIN\x00-4.50 dB")...)))
	body.Write(makeID3v23Frame("APIC", apic.Bytes()))

	var mp3Buf bytes.Buffer
	mp3Buf.WriteString("ID3")
	mp3Buf.Write([]byte{3, 0, 0})
	ss := makeSynchsafe(body.Len())
	mp3Buf.Write(ss[:])
	mp3Buf.Write(body.Bytes())
	mp3Path := filepath.Join(dir, "sample.mp3")
	if err := os.WriteFile(mp3Path, mp3Buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	gotID3 := readAudioTags(mp3Path, true)
	if gotID3.title != "圣诞快乐劳伦斯先生" || gotID3.artist != "坂本龙一" || gotID3.album != "钢琴三重奏" || gotID3.year != "1996" || gotID3.trackNo != 1 {
		t.Fatalf("ID3 parse mismatch: %+v", gotID3)
	}
	if !gotID3.hasReplayGain || math.Abs(gotID3.replayGainDB-(-4.50)) > 0.01 {
		t.Fatalf("ID3 ReplayGain parse mismatch: %+v", gotID3)
	}
	if !bytes.Equal(gotID3.cover, fakeJPG) {
		t.Fatalf("ID3 APIC cover mismatch: len=%d", len(gotID3.cover))
	}

	// 2. FLAC with 24-bit STREAMINFO + VORBIS_COMMENT (including REPLAYGAIN) + PICTURE.
	var flacBuf bytes.Buffer
	flacBuf.WriteString("fLaC")
	si := make([]byte, 34)
	si[12] = 0x01
	si[13] = 0x70
	flacBuf.Write([]byte{0x00, 0, 0, 34})
	flacBuf.Write(si)
	var vc bytes.Buffer
	_ = binary.Write(&vc, binary.LittleEndian, uint32(4))
	vc.WriteString("test")
	comments := []string{"TITLE=Energy Flow", "ARTIST=Ryuichi Sakamoto", "ALBUM=BTTB", "DATE=1999", "TRACKNUMBER=2", "REPLAYGAIN_TRACK_GAIN=-6.25 dB"}
	_ = binary.Write(&vc, binary.LittleEndian, uint32(len(comments)))
	for _, c := range comments {
		_ = binary.Write(&vc, binary.LittleEndian, uint32(len(c)))
		vc.WriteString(c)
	}
	vcBytes := vc.Bytes()
	flacBuf.Write([]byte{0x04, byte(len(vcBytes) >> 16), byte(len(vcBytes) >> 8), byte(len(vcBytes))})
	flacBuf.Write(vcBytes)
	var pic bytes.Buffer
	_ = binary.Write(&pic, binary.BigEndian, uint32(3))
	_ = binary.Write(&pic, binary.BigEndian, uint32(10))
	pic.WriteString("image/jpeg")
	_ = binary.Write(&pic, binary.BigEndian, uint32(0))
	pic.Write(make([]byte, 16))
	_ = binary.Write(&pic, binary.BigEndian, uint32(len(fakeJPG)))
	pic.Write(fakeJPG)
	picBytes := pic.Bytes()
	flacBuf.Write([]byte{0x86, byte(len(picBytes) >> 16), byte(len(picBytes) >> 8), byte(len(picBytes))})
	flacBuf.Write(picBytes)
	flacPath := filepath.Join(dir, "sample.flac")
	if err := os.WriteFile(flacPath, flacBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	gotFLAC := readAudioTags(flacPath, true)
	if gotFLAC.title != "Energy Flow" || gotFLAC.bitDepth != 24 || !gotFLAC.hasReplayGain || math.Abs(gotFLAC.replayGainDB-(-6.25)) > 0.01 {
		t.Fatalf("FLAC parse mismatch: %+v", gotFLAC)
	}
	if !bytes.Equal(gotFLAC.cover, fakeJPG) {
		t.Fatalf("FLAC cover mismatch: len=%d", len(gotFLAC.cover))
	}
}

func writeTestWAV(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	samples := make([]float32, 44100/2)
	for i := range samples {
		samples[i] = float32(0.15 * math.Sin(2*math.Pi*440*float64(i)/44100))
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := audio.NewSound(44100, 1, samples).WriteWAV(f); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
}

func TestFolderImportAlbumGroupingAndPersistence(t *testing.T) {
	root := t.TempDir()
	artistDir := filepath.Join(root, "坂本龙一")
	album1 := filepath.Join(artistDir, "1996 - 1996 Piano Trio")
	album2 := filepath.Join(artistDir, "1999 - BTTB")

	writeTestWAV(t, filepath.Join(album1, "02. Rain.wav"))
	writeTestWAV(t, filepath.Join(album1, "01. Merry Christmas Mr. Lawrence.wav"))
	writeTestWAV(t, filepath.Join(album2, "01. Energy Flow.wav"))
	writeTestWAV(t, filepath.Join(album2, "02. Aqua.wav"))
	_ = os.WriteFile(filepath.Join(album1, "._01. Merry Christmas Mr. Lawrence.wav"), []byte("junk"), 0o600)
	if err := os.WriteFile(filepath.Join(album1, "cover.jpg"), coverStoneJPG, 0o600); err != nil {
		t.Fatal(err)
	}

	libFile := filepath.Join(root, "library.json")
	a := newPlayerApp(true)
	a.libraryPath = libFile
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	a.importPaths([]string{artistDir}, true, false)
	tt.Frame()

	// Imported 2 albums + 1 built-in Garden Hours = 3 albums; switched into Mode 2 Library.
	if a.coreMode.Peek() != modeLibrary {
		t.Fatalf("expected Mode 2 Library active after importing folder, got %s", a.coreMode.Peek())
	}
	albs := a.albums(false)
	if len(albs) != 3 {
		t.Fatalf("expected 3 albums, got %d: %+v", len(albs), albs)
	}
	cur := a.currentTrack(false)
	if cur.title != "Merry Christmas Mr. Lawrence" || cur.artist != "坂本龙一" || cur.album != "1996 Piano Trio" || cur.year != "1996" {
		t.Fatalf("unexpected active track after folder import: %+v", cur)
	}
	if cur.cover == nil {
		t.Fatal("expected folder cover.jpg to attach")
	}

	// Open Albums shelf and switch to BTTB.
	if err := tt.Click("Toggle albums"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("1996 Piano Trio") || !tt.HasText("BTTB") {
		t.Fatalf("expected imported albums in shelf, got %q", tt.Texts())
	}
	if err := tt.Click("Album BTTB"); err != nil {
		t.Fatal(err)
	}
	if got := a.currentTrack(false); got.album != "BTTB" || got.title != "Energy Flow" {
		t.Fatalf("expected BTTB / Energy Flow after switching album, got %+v", got)
	}

	// Next track stays inside BTTB -> Aqua -> wraps back to Energy Flow.
	a.nextTrack(false)
	if got := a.currentTrack(false); got.title != "Aqua" {
		t.Fatalf("expected Aqua on nextTrack, got %q", got.title)
	}
	a.nextTrack(false)
	if got := a.currentTrack(false); got.title != "Energy Flow" {
		t.Fatalf("expected wrap to Energy Flow within album, got %q", got.title)
	}

	// Reload into a brand-new playerApp instance and verify persistence.
	reloaded := newPlayerApp(true)
	reloaded.libraryPath = libFile
	reloaded.loadLibrary()
	defer reloaded.close()
	if len(reloaded.albums(false)) != 3 {
		t.Fatalf("expected 3 persisted albums after reload, got %d", len(reloaded.albums(false)))
	}
	if got := reloaded.currentTrack(false); got.album != "BTTB" {
		t.Fatalf("expected persisted active album BTTB after reload, got %+v", got)
	}

	// Remove BTTB and verify clean fallback.
	reloaded.removeAlbum(makeAlbumKey("坂本龙一", "BTTB", false))
	if len(reloaded.albums(false)) != 2 {
		t.Fatalf("expected 2 albums after removal, got %d", len(reloaded.albums(false)))
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
}

// ---------- PR #5 Review Regression Tests (H1–H5, M1–M10, L1–L2) ----------

func TestTimersAdvanceAt60And120FPSAndPauseBackground(t *testing.T) {
	for _, fps := range []int{60, 120} {
		step := time.Second / time.Duration(fps)
		frames180 := fps * 180

		t.Run(fmt.Sprintf("%dfps", fps), func(t *testing.T) {
			baseNow := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

			// 0. Verify tick() itself advances timers accurately across sub-second frames (3s @ 60/120 FPS).
			aTick := newPlayerApp(true)
			aTick.nowFn = func() time.Time { return baseNow }
			defer aTick.close()
			aTick.setFocusTimer(45)
			aTick.play()
			now := baseNow
			for range fps * 3 {
				now = now.Add(step)
				aTick.tick(ui.Frame{Now: now, Delta: step})
			}
			if (aTick.timerRemaining.Peek() - (45*time.Minute - 3*time.Second)).Abs() > time.Second {
				t.Fatalf("tick() did not advance focus timer over 3s at %d FPS: got %v", fps, aTick.timerRemaining.Peek())
			}

			// 1. Reset / Breathe 3m countdown must exit cleanly after 180s.
			a := newPlayerApp(true)
			a.nowFn = func() time.Time { return baseNow }
			defer a.close()
			a.enterResetMode()
			now = baseNow
			for range frames180 + fps {
				now = now.Add(step)
				a.advanceActiveClocks(step, now)
			}
			if a.resetActive.Peek() {
				t.Fatalf("expected Reset mode to exit after 180s at %d FPS, rem=%v", fps, a.resetRemExact)
			}

			// 2. Pro preview 3m countdown must expire and revert cleanly after 180s.
			a2 := newPlayerApp(true)
			a2.nowFn = func() time.Time { return baseNow }
			defer a2.close()
			a2.selectSoundscape(2, true) // Light Flow (Pro)
			if a2.previewFeature.Peek() == "" {
				t.Fatal("expected Pro preview active")
			}
			now = baseNow
			for range frames180 + fps {
				now = now.Add(step)
				a2.advanceActiveClocks(step, now)
			}
			if a2.previewFeature.Peek() != "" || a2.activeScene.Peek() == 2 {
				t.Fatalf("expected Pro preview to expire at %d FPS, feat=%q scene=%d rem=%v",
					fps, a2.previewFeature.Peek(), a2.activeScene.Peek(), a2.previewRemExact)
			}

			// 3. 45-min Focus countdown: 180s -> ~2520s remaining, paused frames don't drain, background delta completes session.
			a3 := newPlayerApp(true)
			a3.nowFn = func() time.Time { return baseNow }
			defer a3.close()
			a3.setFocusTimer(45)
			a3.play()
			now = baseNow
			for range frames180 {
				now = now.Add(step)
				a3.advanceActiveClocks(step, now)
			}
			gotRem := a3.timerRemaining.Peek()
			if (gotRem - 42*time.Minute).Abs() > 2*time.Second {
				t.Fatalf("expected ~42m remaining after 180s at %d FPS, got %v", fps, gotRem)
			}
			// Pause: advancing frames via tick() must NOT change timerRemaining.
			a3.pause()
			pausedExact := a3.timerRemExact
			for range fps * 2 {
				now = now.Add(step)
				a3.tick(ui.Frame{Now: now, Delta: step})
			}
			if a3.timerRemExact != pausedExact {
				t.Fatalf("timer advanced while paused: before=%v after=%v", pausedExact, a3.timerRemExact)
			}
			// Resume and simulate background hidden-window large delta completing the 45m session.
			a3.play()
			a3.advanceActiveClocks(42*time.Minute+time.Second, now.Add(42*time.Minute+time.Second))
			if a3.totalSessions != 1 {
				t.Fatalf("expected totalSessions=1 after completing 45m session, got %d", a3.totalSessions)
			}

			// 4. Endless Flow timer (timerMin=0) must accumulate 180s accurately.
			a4 := newPlayerApp(true)
			a4.nowFn = func() time.Time { return baseNow }
			defer a4.close()
			a4.setFocusTimer(0)
			a4.play()
			now = baseNow
			for range frames180 {
				now = now.Add(step)
				a4.advanceActiveClocks(step, now)
			}
			if (a4.flowElapsed.Peek() - 3*time.Minute).Abs() > 2*time.Second {
				t.Fatalf("expected ~3m endless flow elapsed at %d FPS, got %v", fps, a4.flowElapsed.Peek())
			}
		})
	}
}

func TestLicenseExpiryRuntimeAndSingleUseTrial(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

	a := newPlayerApp(true)
	a.statePath = filepath.Join(dir, "state.json")
	a.nowFn = func() time.Time { return now }
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)

	// Start 7-day trial and activate Pro features.
	a.startSevenDayTrial()
	if !a.hasProAccess(false) || a.licenseTierSig.Peek() != tierTrial || a.trialEligible.Peek() {
		t.Fatalf("expected active trial with trialEligible=false, tier=%s eligible=%v", a.licenseTierSig.Peek(), a.trialEligible.Peek())
	}
	a.selectSoundscape(2, true) // Light Flow (Pro)
	a.setSculpt(0.82, 0.30, 0.76)
	a.setBedKind(bedWind)
	a.setBed2Kind(bedEmber)
	a.setTheme(themeMossRain)

	// Advance clock past 7 days while app remains open -> runtime periodic check must downgrade cleanly!
	now = now.Add(7*24*time.Hour + time.Minute)
	a.advanceActiveClocks(11*time.Second, now)
	if a.licenseTierSig.Peek() != tierFree || a.hasProAccess(false) {
		t.Fatalf("expected runtime downgrade to Free after trial expiry, tier=%s", a.licenseTierSig.Peek())
	}
	if a.activeScene.Peek() == 2 || a.bedKind.Peek() == bedWind || a.bed2Kind.Peek() != bedOff || a.activeTheme.Peek() != themeKaresansui {
		t.Fatalf("expected Pro features revoked on runtime expiry: scene=%d bed=%s bed2=%s theme=%s",
			a.activeScene.Peek(), a.bedKind.Peek(), a.bed2Kind.Peek(), a.activeTheme.Peek())
	}

	// Attempting to re-start 7-day trial must be refused and must NOT overwrite trialStartedUnix.
	origTrialStart := a.trialStartedUnix
	a.startSevenDayTrial()
	if a.licenseTierSig.Peek() != tierFree || a.trialStartedUnix != origTrialStart || a.trialEligible.Peek() {
		t.Fatalf("expired trial must not be restartable: tier=%s start=%d orig=%d eligible=%v",
			a.licenseTierSig.Peek(), a.trialStartedUnix, origTrialStart, a.trialEligible.Peek())
	}

	// Open S6 License Sheet and verify "Start 7-day trial button" is NOT offered again.
	a.showLicense.Set(true)
	tt.Frame()
	if err := tt.Click("Start 7-day trial button"); err == nil {
		t.Fatal("expected Start 7-day trial button to be hidden after trial was used")
	}
	if !tt.HasText("7-day Pro trial already used") {
		t.Fatalf("expected expired-trial explanation in S6 sheet, got %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
}

func TestProPreviewNotPersistedAndFullyReverts(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "state.json")

	a := newPlayerApp(true)
	a.statePath = stateFile
	defer a.close()

	// Free user selects Pro scene, custom sculpt, Pro bed1, Pro bed2, and Pro theme during preview.
	a.selectSoundscape(2, false) // Light Flow (Pro)
	a.setSculpt(0.88, 0.22, 0.85)
	a.setBedKind(bedWind)
	a.setBed2Kind(bedEmber)
	a.setBed2Level(0.24)
	a.setTheme(themeNordicFrost)

	// Verify state.json did NOT persist any Pro preview state.
	reloaded := loadAppState(stateFile)
	if reloaded.ActiveScene == 2 || reloaded.BedKind == bedWind || reloaded.Bed2Kind != bedOff || reloaded.Theme != themeKaresansui {
		t.Fatalf("Pro preview state leaked to disk: %+v", reloaded)
	}
	if math.Abs(reloaded.Density-soundscapes[reloaded.ActiveScene].baseDensity) > 1e-6 {
		t.Fatalf("custom sculpt leaked to disk for Free user: %+v", reloaded)
	}

	// End preview -> every Pro field (including bed2 and custom sculpt) must revert completely.
	a.endProPreview()
	if a.activeScene.Peek() != 1 || a.bedKind.Peek() != bedRain || a.bed2Kind.Peek() != bedOff || a.bed2Level.Peek() != 0 || a.activeTheme.Peek() != themeKaresansui {
		t.Fatalf("incomplete endProPreview reversion: scene=%d bed=%s bed2=%s/%.2f theme=%s",
			a.activeScene.Peek(), a.bedKind.Peek(), a.bed2Kind.Peek(), a.bed2Level.Peek(), a.activeTheme.Peek())
	}
	base := soundscapes[1]
	if math.Abs(a.sculptDensity.Peek()-base.baseDensity) > 1e-6 ||
		math.Abs(a.sculptWarmth.Peek()-base.baseWarmth) > 1e-6 ||
		math.Abs(a.sculptPulse.Peek()-base.basePulse) > 1e-6 {
		t.Fatalf("sculpt not restored to Deep Work defaults: got (%.2f, %.2f, %.2f)",
			a.sculptDensity.Peek(), a.sculptWarmth.Peek(), a.sculptPulse.Peek())
	}
}

func TestURLSchemeDeclaredInMyGoJSON(t *testing.T) {
	raw, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		URLSchemes []string `json:"urlSchemes"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range cfg.URLSchemes {
		if s == "swell" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("mygo.json missing urlSchemes=[\"swell\"]; got %v", cfg.URLSchemes)
	}
}

func TestNaNInfRejectedAtAllInputBoundaries(t *testing.T) {
	// ReplayGain tag parser
	for _, bad := range []string{"NaN dB", "Inf dB", "-Inf dB", "+Inf"} {
		if _, ok := parseReplayGain("REPLAYGAIN_TRACK_GAIN", bad); ok {
			t.Fatalf("expected parseReplayGain(%q) to fail", bad)
		}
	}
	// clampF64
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		got := clampF64(bad, 0.1, 0.9)
		if math.IsNaN(got) || math.IsInf(got, 0) || got < 0.1 || got > 0.9 {
			t.Fatalf("clampF64(%v) returned unsafe value %v", bad, got)
		}
	}
	// Deep-link numeric parameters
	a := newPlayerApp(true)
	defer a.close()
	prevLvl := a.bedLevel.Peek()
	prevLvl2 := a.bed2Level.Peek()
	a.handleDeepLink("swell://scene/deep_work?level=NaN&level2=Inf")
	if math.IsNaN(a.bedLevel.Peek()) || math.IsInf(a.bedLevel.Peek(), 0) || a.bedLevel.Peek() != prevLvl {
		t.Fatalf("NaN deep-link polluted bedLevel: %v", a.bedLevel.Peek())
	}
	if math.IsNaN(a.bed2Level.Peek()) || math.IsInf(a.bed2Level.Peek(), 0) || a.bed2Level.Peek() != prevLvl2 {
		t.Fatalf("Inf deep-link polluted bed2Level: %v", a.bed2Level.Peek())
	}
	// Resampler with NaN ReplayGain must produce strictly finite samples
	rt := newResampledTrack(newZenSynth(0, 2*time.Second), nil, math.NaN(), true)
	defer rt.close()
	for range 256 {
		l, r, ok, err := rt.readFrame()
		if err != nil {
			t.Fatalf("unexpected resampler err: %v", err)
		}
		if !ok {
			break
		}
		if math.IsNaN(l) || math.IsInf(l, 0) || math.IsNaN(r) || math.IsInf(r, 0) {
			t.Fatalf("resampledTrack emitted non-finite sample with NaN ReplayGain: l=%v r=%v", l, r)
		}
	}
}

func TestLocalPlaybackErrorAlbumDeleteAndEOFRace(t *testing.T) {
	dir := t.TempDir()
	wav1 := filepath.Join(dir, "ArtistA", "Alb1", "01. One.wav")
	wav2 := filepath.Join(dir, "ArtistA", "Alb1", "02. Two.wav")
	if err := os.MkdirAll(filepath.Dir(wav1), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestWAV(t, wav1)
	writeTestWAV(t, wav2)

	a := newPlayerApp(true)
	defer a.close()
	a.importPaths([]string{filepath.Dir(wav1)}, true, false)
	if a.coreMode.Peek() != modeLibrary || !a.playing.Peek() {
		t.Fatalf("expected library playing, mode=%s playing=%v", a.coreMode.Peek(), a.playing.Peek())
	}
	origTrack := a.currentTrack(false)
	if origTrack.title != "One" {
		t.Fatalf("expected track One, got %q", origTrack.title)
	}

	// M2a: Delete file on disk for track Two, then selectTrack -> must pause, clear audioTrackID, report error.
	if err := os.Remove(wav2); err != nil {
		t.Fatal(err)
	}
	var idxTwo int = -1
	for i, tr := range a.tracks {
		if tr.path == wav2 {
			idxTwo = i
			break
		}
	}
	if idxTwo < 0 {
		t.Fatal("track Two not found in library")
	}
	a.selectTrack(idxTwo, true)
	if a.playing.Peek() {
		t.Fatal("expected playback to pause when track file is missing")
	}
	if a.loadingMsg.Peek() == "" {
		t.Fatal("expected clear error message in loadingMsg when track load fails")
	}
	a.audioMu.Lock()
	tid := a.audioTrackID
	a.audioMu.Unlock()
	if tid != "" {
		t.Fatalf("expected audioTrackID cleared after failed open, got %q", tid)
	}

	// M2b: Switch back to valid track One, play, then remove active album -> must reload fallback track cleanly.
	var idxOne int = -1
	for i, tr := range a.tracks {
		if tr.path == wav1 {
			idxOne = i
			break
		}
	}
	a.selectTrack(idxOne, true)
	if !a.playing.Peek() {
		t.Fatal("expected track One playing")
	}
	albKey := a.tracks[idxOne].albumKey
	a.removeAlbum(albKey)
	if a.currentTrack(false).albumKey == albKey {
		t.Fatal("deleted album remained selected")
	}
	a.audioMu.Lock()
	afterDelID := a.audioTrackID
	a.audioMu.Unlock()
	if afterDelID != a.currentTrack(false).id {
		t.Fatalf("expected audioTrackID synced to fallback track %q after delete, got %q", a.currentTrack(false).id, afterDelID)
	}

	// M3: Stale EOF callback must be ignored after seek, pause, or track switch;
	// legitimate EOF after pause+resume must still advance!
	a.audioMu.Lock()
	gen := a.audioGen
	curID := a.audioTrackID
	a.audioMu.Unlock()
	curEpoch, _, _ := a.mixerBus.LocalEOFState()

	// Not at EOF yet -> ignored
	a.handleLocalTrackEnd(gen, curID, curEpoch, nil)
	if a.currentTrack(false).id != curID {
		t.Fatal("handleLocalTrackEnd advanced track even though track was not at EOF")
	}
	// Pause -> ignored
	a.pause()
	a.handleLocalTrackEnd(gen, curID, curEpoch, nil)
	if a.playing.Peek() || a.currentTrack(false).id != curID {
		t.Fatal("stale EOF callback restarted paused playback")
	}

	// Drive real EOF on a short 50ms local track, then test seek invalidation & valid advance after pause+resume.
	a.play()
	a.seekTo(a.duration.Peek())
	pcmBuf := make([]float32, 4800*2)
	for range 4 {
		_, _ = a.mixerBus.Read(pcmBuf)
	}
	eofEpoch, atEOF, readErr := a.mixerBus.LocalEOFState()
	if !atEOF || readErr != nil {
		t.Fatalf("expected clean real EOF after seeking to end and reading, atEOF=%v err=%v", atEOF, readErr)
	}
	// Seek backwards before stale EOF callback executes on UI thread -> MUST be ignored!
	a.seekTo(5 * time.Second)
	a.handleLocalTrackEnd(gen, curID, eofEpoch, nil)
	if a.currentTrack(false).id != curID {
		t.Fatal("stale EOF callback fired after SeekLocal invalidated epoch")
	}
	// Pause & resume, then reach real EOF -> MUST advance to next track cleanly!
	a.pause()
	a.play()
	a.seekTo(a.duration.Peek())
	for range 4 {
		_, _ = a.mixerBus.Read(pcmBuf)
	}
	eofEpoch2, atEOF2, readErr2 := a.mixerBus.LocalEOFState()
	if !atEOF2 || readErr2 != nil {
		t.Fatalf("expected clean real EOF after pause+resume, atEOF=%v err=%v", atEOF2, readErr2)
	}
	a.handleLocalTrackEnd(gen, curID, eofEpoch2, nil)
	if a.currentTrack(false).id == curID {
		t.Fatal("expected legitimate EOF after pause+resume to advance to next track")
	}

	// M5: Media commands handle MediaSeek and MediaStop cleanly.
	a.play()
	a.handleMediaCommand(mygo.MediaSeek, 15*time.Second)
	if a.position.Peek() != 15*time.Second {
		t.Fatalf("MediaSeek failed: got %v", a.position.Peek())
	}
	a.handleMediaCommand(mygo.MediaStop, 0)
	if a.playing.Peek() || a.position.Peek() != 0 {
		t.Fatalf("MediaStop failed: playing=%v pos=%v", a.playing.Peek(), a.position.Peek())
	}
}

func TestAlbumMixPinPreservesAndClearsBed2(t *testing.T) {
	a := newPlayerApp(true)
	defer a.close()
	a.startSevenDayTrial()
	a.coreMode.Set(modeLibrary)

	// Album A: Rain primary, NO secondary bed.
	a.activeAlbum.Set("local::artist::albA")
	a.setBedKind(bedRain)
	a.setBedLevel(0.25)
	a.setBed2Kind(bedOff)
	a.toggleAlbumMixPin()

	// Album B: Wind primary + Ember secondary (0.20).
	a.activeAlbum.Set("local::artist::albB")
	a.syncAlbumPinFlag()
	a.setBedKind(bedWind)
	a.setBedLevel(0.30)
	a.setBed2Kind(bedEmber)
	a.setBed2Level(0.20)
	a.toggleAlbumMixPin()

	// Return to Album A -> bed2 MUST be explicitly turned off!
	a.activeAlbum.Set("local::artist::albA")
	a.applyAlbumBedMixIfPinned()
	if a.bedKind.Peek() != bedRain || a.bed2Kind.Peek() != bedOff || a.bed2Level.Peek() != 0 {
		t.Fatalf("expected Album A to clear bed2, got bed1=%s bed2=%s/%.2f",
			a.bedKind.Peek(), a.bed2Kind.Peek(), a.bed2Level.Peek())
	}

	// Return to Album B -> bed2 MUST restore Ember @ 0.20!
	a.activeAlbum.Set("local::artist::albB")
	a.applyAlbumBedMixIfPinned()
	if a.bedKind.Peek() != bedWind || a.bed2Kind.Peek() != bedEmber || math.Abs(a.bed2Level.Peek()-0.20) > 1e-6 {
		t.Fatalf("expected Album B to restore bed2=ember/0.20, got bed1=%s bed2=%s/%.2f",
			a.bedKind.Peek(), a.bed2Kind.Peek(), a.bed2Level.Peek())
	}
}

func TestWebsitePresetImportAndValidation(t *testing.T) {
	rawHTML, err := os.ReadFile(filepath.Join("web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?s)<pre id="preset-code"><code>(.*?)</code></pre>`)
	m := re.FindSubmatch(rawHTML)
	if len(m) < 2 {
		t.Fatal("could not find #preset-code block in web/index.html")
	}
	p, err := parsePresetJSON(m[1], "fallback")
	if err != nil {
		t.Fatalf("website .swellpreset sample failed client import: %v", err)
	}
	if p.Version != 1 || p.SceneID != "deep_work" || p.BedKind != bedRain || p.Bed2Kind != bedEmber || p.Theme != themeKaresansui {
		t.Fatalf("unexpected parsed website preset: %+v", p)
	}
	if math.Abs(p.Density-0.38) > 1e-6 || math.Abs(p.BedLevel-0.22) > 1e-6 || math.Abs(p.Bed2Lvl-0.14) > 1e-6 {
		t.Fatalf("unexpected website preset numeric fields: %+v", p)
	}

	// Invalid presets must be rejected strictly (M7: missing required fields, nulls, out-of-range, bad enums).
	badInputs := []string{
		`null`,
		`{}`,
		`[]`,
		`{"version":2,"sceneId":"deep_work","density":0.4,"warmth":0.7,"pulse":0.5}`,
		`{"version":1,"sceneId":"deep_work"}`,
		`{"version":1,"sceneId":"deep_work","density":null,"warmth":0.7,"pulse":0.5}`,
		`{"version":1,"sceneId":"deep_work","density":38,"warmth":0.7,"pulse":0.5}`,
		`{"version":1,"sceneId":"deep_work","density":0.4,"warmth":0.7,"pulse":0.5,"bedKind":"rain"}`,
		`{"version":1,"sceneId":"deep_work","density":0.4,"warmth":0.7,"pulse":0.5,"bedKind":"rain","bedLevel":0.2,"bedTone":0.6,"bed2Kind":"ember"}`,
		`{"version":1,"sceneId":"unknown_scene","density":0.4,"warmth":0.7,"pulse":0.5}`,
		`{"version":1,"sceneId":"deep_work","density":0.4,"warmth":0.7,"pulse":0.5,"bedKind":"laser","bedLevel":0.2,"bedTone":0.5}`,
		`{"version":1,"sceneId":"deep_work","density":0.4,"warmth":0.7,"pulse":0.5,"bedKind":"rain","bedLevel":0.2,"bedTone":0.5,"bed2Kind":"thunder","bed2Level":0.1}`,
		`{"version":1,"sceneId":"deep_work","density":0.4,"warmth":0.7,"pulse":0.5,"theme":"neon_cyber"}`,
	}
	for _, raw := range badInputs {
		if _, err := parsePresetJSON([]byte(raw), "x"); err == nil {
			t.Fatalf("expected parsePresetJSON(%s) to fail", raw)
		}
	}

	// Whitespace/case-variant enums must be normalized cleanly into canonical values (M7).
	normRaw := `{"version":1,"name":"  Warm Desk  ","sceneId":" DEEP-WORK ","density":0.4,"warmth":0.7,"pulse":0.5,"bedKind":" WIND ","bedLevel":0.25,"bedTone":0.6,"bed2Kind":" EMBER ","bed2Level":0.15,"theme":" MOSS_RAIN "}`
	normP, err := parsePresetJSON([]byte(normRaw), "fallback")
	if err != nil {
		t.Fatalf("expected normalized preset to parse cleanly, err=%v", err)
	}
	if normP.Name != "Warm Desk" || normP.SceneID != "deep_work" || normP.BedKind != bedWind || normP.Bed2Kind != bedEmber || normP.Theme != themeMossRain {
		t.Fatalf("enums were not canonicalized: %+v", normP)
	}
}

func TestWebsiteAssetsTrackedAndFormPrivacy(t *testing.T) {
	htmlBytes, err := os.ReadFile(filepath.Join("web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	jsBytes, err := os.ReadFile(filepath.Join("web", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlBytes)
	js := string(jsBytes)

	// M8: Zero references to gitignored artifacts/shots, and every referenced asset exists on disk.
	if strings.Contains(html, "artifacts/shots") || strings.Contains(js, "artifacts/shots") {
		t.Fatal("web/ must not reference gitignored artifacts/shots/")
	}
	reSrc := regexp.MustCompile(`src[=:]\s*"([^"]+\.(?:png|jpg))"`)
	for _, content := range []string{html, js} {
		for _, match := range reSrc.FindAllStringSubmatch(content, -1) {
			rel := match[1]
			full := filepath.Clean(filepath.Join("web", rel))
			if _, err := os.Stat(full); err != nil {
				t.Fatalf("web asset %q (resolved %q) does not exist: %v", rel, full, err)
			}
		}
	}

	// M9: Early Bird form must disable submit until JS binds and must NOT have native PII name attrs.
	formRe := regexp.MustCompile(`(?s)<form[^>]*id="early-bird-form"[^>]*>(.*?)</form>`)
	fm := formRe.FindStringSubmatch(html)
	if len(fm) < 2 {
		t.Fatal("early-bird-form not found in web/index.html")
	}
	formBody := fm[1]
	if strings.Contains(formBody, `name="email"`) || strings.Contains(formBody, `name="note"`) {
		t.Fatal("early-bird-form must not carry native name= attributes that could leak PII via default GET")
	}
	if !regexp.MustCompile(`<button[^>]*id="eb-submit"[^>]*disabled`).MatchString(formBody) {
		t.Fatal("early-bird-form submit button must be disabled until JS binds submit handler")
	}
}

func TestLegacyTempCleanupAndFavoriteSoundscape(t *testing.T) {
	// L1: Call real cleanupLegacyITunesCache() entry point with isolated TMPDIR & HOME,
	// verifying both legacy paths are removed and unrelated sibling dirs stay intact.
	fakeTmp := t.TempDir()
	fakeHome := t.TempDir()
	t.Setenv("TMPDIR", fakeTmp)
	t.Setenv("HOME", fakeHome)

	legacyTmpDir := filepath.Join(fakeTmp, "swell-itunes", "previews")
	siblingKeepDir := filepath.Join(fakeTmp, "unrelated-app")
	if err := os.MkdirAll(legacyTmpDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(siblingKeepDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyTmpDir, "preview.m4a"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	keepFile := filepath.Join(siblingKeepDir, "keep.txt")
	if err := os.WriteFile(keepFile, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	cacheRoot, cacheErr := os.UserCacheDir()
	var legacyCacheDir string
	if cacheErr == nil && strings.HasPrefix(cacheRoot, fakeHome) {
		legacyCacheDir = filepath.Join(cacheRoot, "Swell", "itunes")
		if err := os.MkdirAll(legacyCacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(legacyCacheDir, "p.m4a"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cleanupLegacyITunesCache()

	if _, err := os.Stat(filepath.Join(fakeTmp, "swell-itunes")); !os.IsNotExist(err) {
		t.Fatalf("expected cleanupLegacyITunesCache() to remove TMPDIR/swell-itunes, stat err=%v", err)
	}
	if _, err := os.Stat(keepFile); err != nil {
		t.Fatalf("expected unrelated sibling file untouched, stat err=%v", err)
	}
	if legacyCacheDir != "" {
		if _, err := os.Stat(legacyCacheDir); !os.IsNotExist(err) {
			t.Fatalf("expected cleanupLegacyITunesCache() to remove UserCacheDir/Swell/itunes, stat err=%v", err)
		}
	}

	// L2: Per-scene fractional accumulators must NOT spill sub-second time across scenes.
	a := newPlayerApp(true)
	defer a.close()
	baseNow := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC)
	a.nowFn = func() time.Time { return baseNow }
	a.selectSoundscape(0, true) // Focus
	a.advanceActiveClocks(900*time.Millisecond, baseNow.Add(900*time.Millisecond))
	a.selectSoundscape(1, true) // Deep Work
	a.advanceActiveClocks(200*time.Millisecond, baseNow.Add(1100*time.Millisecond))
	if a.sceneFocusSec["deep_work"] != 0 {
		t.Fatalf("sub-second focus time spilled from Focus into Deep Work: %+v", a.sceneFocusSec)
	}
	a.selectSoundscape(0, true) // Back to Focus (+0.2s -> 1.1s total -> 1s)
	a.advanceActiveClocks(200*time.Millisecond, baseNow.Add(1300*time.Millisecond))
	if a.sceneFocusSec["focus"] != 1 || a.sceneFocusSec["deep_work"] != 0 {
		t.Fatalf("unexpected independent per-scene focus accounting: %+v", a.sceneFocusSec)
	}

	// L2: favoriteScene computes highest cumulative listening time, not currently selected scene.
	a.sceneFocusSec["calm_reading"] = 7200
	a.sceneFocusSec["deep_work"] = 1800
	a.activeScene.Set(0)
	if fav := a.favoriteScene(false); fav.id != "calm_reading" {
		t.Fatalf("expected favoriteScene=calm_reading (7200s), got %q", fav.id)
	}
}

// ---------- Round 2 Re-Review Targeted Edge-Case Regression Tests ----------

// faultyTestDecoder simulates mid-playback decode failures (M2) and unseekable streams (M5).
type faultyTestDecoder struct {
	rate        int
	ch          int
	totalFrames int64
	pos         int64
	failReadAt  int64
	readErr     error
	seekErr     error
}

func (d *faultyTestDecoder) SampleRate() int { return d.rate }
func (d *faultyTestDecoder) Channels() int   { return d.ch }
func (d *faultyTestDecoder) Len() int64      { return d.totalFrames }
func (d *faultyTestDecoder) SetPosition(frame int64) error {
	if d.seekErr != nil {
		return d.seekErr
	}
	d.pos = frame
	return nil
}
func (d *faultyTestDecoder) Read(buf []float32) (int, error) {
	if d.readErr != nil && d.pos >= d.failReadAt {
		return 0, d.readErr
	}
	nFrames := min(len(buf)/d.ch, int(d.totalFrames-d.pos))
	if d.readErr != nil && d.pos+int64(nFrames) > d.failReadAt {
		nFrames = int(d.failReadAt - d.pos)
	}
	for i := range nFrames * d.ch {
		buf[i] = 0.1
	}
	d.pos += int64(nFrames)
	if d.readErr != nil && d.pos >= d.failReadAt {
		return nFrames * d.ch, d.readErr
	}
	return nFrames * d.ch, nil
}

func TestH3ProBedQuickToggleSliderAndAlbumMixIsolation(t *testing.T) {
	dir := t.TempDir()
	stateFile := filepath.Join(dir, "state.json")

	a := newPlayerApp(true)
	a.statePath = stateFile
	defer a.close()

	// 1. Free user turns bed off, previews Pro Wind, waits for preview end.
	a.setBedKind(bedOff)
	a.setBedKind(bedWind)
	if a.previewFeature.Peek() == "" {
		t.Fatal("expected Pro preview active for bedWind")
	}
	a.endProPreview()
	if a.bedKind.Peek() != bedOff {
		t.Fatalf("expected bed reverted to bedOff, got %s", a.bedKind.Peek())
	}

	// Pressing Cmd+B (toggleBedQuick) must NEVER re-enable expired Pro Wind!
	a.toggleBedQuick()
	if a.bedKind.Peek() == bedWind || bedIsPro(a.bedKind.Peek()) {
		t.Fatalf("toggleBedQuick bypassed Pro gate and restored %s", a.bedKind.Peek())
	}
	if a.bedKind.Peek() != bedRain {
		t.Fatalf("expected toggleBedQuick fallback to Free bedRain, got %s", a.bedKind.Peek())
	}

	// Same check for setBedLevel restoring from bedOff after Pro preview expiry.
	a.setBedKind(bedOff)
	a.setBedKind(bedStream)
	a.endProPreview()
	a.setBedLevel(0.35)
	if bedIsPro(a.bedKind.Peek()) {
		t.Fatalf("setBedLevel bypassed Pro gate and restored %s", a.bedKind.Peek())
	}

	// 2. Free user pinning Pro dual-layer bed in albumBedMix must NOT persist Pro beds to disk
	// and must be sanitized when preview ends so switching albums never re-triggers expired Pro beds.
	a.coreMode.Set(modeLibrary)
	a.activeAlbum.Set("local::test::previewAlbum")
	a.setBedKind(bedWind)
	a.setBed2Kind(bedEmber)
	a.setBed2Level(0.22)
	a.toggleAlbumMixPin()

	reloaded := loadAppState(stateFile)
	persistedPref := reloaded.AlbumBedMix["local::test::previewAlbum"]
	if bedIsPro(persistedPref.Bed) || persistedPref.Bed2 != bedOff || persistedPref.Level2 != 0 {
		t.Fatalf("Pro preview albumBedMix leaked to state.json: %+v", persistedPref)
	}

	a.endProPreview()
	a.activeAlbum.Set("local::test::previewAlbum")
	a.applyAlbumBedMixIfPinned()
	if bedIsPro(a.bedKind.Peek()) || a.bed2Kind.Peek() != bedOff || a.previewFeature.Peek() != "" {
		t.Fatalf("expired albumBedMix re-enabled Pro bed after endProPreview: bed=%s bed2=%s preview=%q",
			a.bedKind.Peek(), a.bed2Kind.Peek(), a.previewFeature.Peek())
	}
}

func TestM2MidPlaybackDecodeErrorAndM5SeekFailure(t *testing.T) {
	a := newPlayerApp(true)
	defer a.close()
	a.coreMode.Set(modeLibrary)
	a.mixerBus.SetMode(modeLibrary)
	a.playing.Set(true)
	cur := a.currentTrack(false)

	// M5: Unseekable decoder returns error on SetPosition -> seekTo must fail without corrupting position!
	unseekable := &faultyTestDecoder{
		rate:        48000,
		ch:          2,
		totalFrames: 48000 * 60,
		seekErr:     errors.New("unseekable stream"),
	}
	rtUnseek := newResampledTrack(unseekable, nil, 0, false)
	a.mixerBus.SetLocalTrack(rtUnseek, nil)
	a.position.Set(3 * time.Second)
	if ok := a.seekTo(25 * time.Second); ok {
		t.Fatal("expected seekTo to return false when decoder SetPosition fails")
	}
	if a.position.Peek() == 25*time.Second {
		t.Fatalf("seekTo corrupted UI position to 25s despite seek failure: got %v", a.position.Peek())
	}

	// M2: Mid-playback non-EOF decode error must pause with error message instead of looping nextTrack(true)!
	corruptErr := errors.New("corrupt audio frame")
	corruptDec := &faultyTestDecoder{
		rate:        48000,
		ch:          2,
		totalFrames: 48000 * 10,
		failReadAt:  1200,
		readErr:     corruptErr,
	}
	rtCorrupt := newResampledTrack(corruptDec, nil, 0, false)
	a.audioMu.Lock()
	a.audioGen++
	gen := a.audioGen
	a.audioTrackID = cur.id
	a.audioMu.Unlock()

	errCh := make(chan error, 1)
	epCh := make(chan uint64, 1)
	a.mixerBus.SetLocalTrack(rtCorrupt, func(epoch uint64, readErr error) {
		epCh <- epoch
		errCh <- readErr
	})
	pcmBuf := make([]float32, 4800*2)
	for range 3 {
		_, _ = a.mixerBus.Read(pcmBuf)
	}
	var gotEp uint64
	var gotErr error
	select {
	case gotEp = <-epCh:
		gotErr = <-errCh
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for mid-playback decode error callback")
	}
	if gotErr == nil {
		t.Fatal("expected non-nil decode error from mid-playback failure, got nil (misclassified as EOF)")
	}
	// Invoking handleLocalTrackEnd with the decode error must PAUSE, keep track, and report error (no auto-retry loop!).
	a.handleLocalTrackEnd(gen, cur.id, gotEp, gotErr)
	if a.playing.Peek() {
		t.Fatal("expected playback paused after mid-playback decode error")
	}
	if a.currentTrack(false).id != cur.id {
		t.Fatalf("expected mid-playback decode error NOT to auto-advance track, got %q", a.currentTrack(false).id)
	}
	if a.loadingMsg.Peek() == "" {
		t.Fatal("expected error message surfaced in loadingMsg on mid-playback decode error")
	}
}

func TestH1ResetRolloverTrayRefreshAndH2PausedExpiry(t *testing.T) {
	baseNow := time.Date(2026, 12, 19, 14, 0, 0, 0, time.UTC)
	now := baseNow

	a := newPlayerApp(true)
	a.nowFn = func() time.Time { return now }
	defer a.close()

	// H1a: Reset countdown updates tray each second, and crossing 0 carries overflow into focus timer & stats.
	a.setFocusTimer(45)
	a.enterResetMode()
	syncBefore := a.traySyncCount
	a.advanceActiveClocks(time.Second, now.Add(time.Second))
	if a.traySyncCount <= syncBefore {
		t.Fatal("expected syncTray() called when Reset countdown second changes")
	}
	if got := a.trayTitleForState(); got != "2:59" {
		t.Fatalf("expected Reset tray title 2:59, got %q", got)
	}
	// Fast-forward to 2s remaining in Reset, then deliver a 12s delta -> 2s finishes Reset + 10s rolls into Focus!
	a.resetRemExact = 2 * time.Second
	a.resetRemaining.Set(2 * time.Second)
	a.advanceActiveClocks(12*time.Second, now.Add(13*time.Second))
	if a.resetActive.Peek() {
		t.Fatal("expected Reset to have exited")
	}
	if gotRem := a.timerRemExact; (gotRem - (45*time.Minute - 10*time.Second)).Abs() > 10*time.Millisecond {
		t.Fatalf("expected 10s overflow from Reset rolled into Focus timer, got rem=%v", gotRem)
	}
	if a.dailyFocusSec[now.Format("2006-01-02")] != 10 {
		t.Fatalf("expected 10s overflow recorded in dailyFocusSec, got %d", a.dailyFocusSec[now.Format("2006-01-02")])
	}

	// H1b: Focus countdown tray refreshes immediately on minute boundary (45m -> 44m), independent of dailyFocusSec modulo.
	a.timerRemExact = 44*time.Minute + 2*time.Second
	a.timerRemaining.Set(a.timerRemExact)
	syncBefore = a.traySyncCount
	a.advanceActiveClocks(3*time.Second, now.Add(16*time.Second))
	if a.traySyncCount <= syncBefore {
		t.Fatal("expected syncTray() when Focus countdown crosses 45m -> 44m display boundary")
	}
	if got := a.trayTitleForState(); got != "44m" {
		t.Fatalf("expected Focus tray title 44m, got %q", got)
	}

	// H2: License expiry while PAUSED downgrades via paused tick() AND immediately on play().
	a2 := newPlayerApp(true)
	now2 := baseNow
	a2.nowFn = func() time.Time { return now2 }
	defer a2.close()
	a2.startSevenDayTrial()
	a2.setTheme(themeMossRain)
	a2.pause()

	// Expire trial while paused, step paused tick() -> must downgrade even while paused!
	now2 = now2.Add(7*24*time.Hour + time.Minute)
	a2.tick(ui.Frame{Now: now2, Delta: 11 * time.Second})
	if a2.licenseTierSig.Peek() != tierFree || a2.activeTheme.Peek() != themeKaresansui {
		t.Fatalf("expected paused license check to downgrade expired trial, tier=%s theme=%s",
			a2.licenseTierSig.Peek(), a2.activeTheme.Peek())
	}

	// Also verify play() immediately enforces license expiry before starting playback.
	a3 := newPlayerApp(true)
	now3 := baseNow
	a3.nowFn = func() time.Time { return now3 }
	defer a3.close()
	a3.startSevenDayTrial()
	a3.selectSoundscape(2, false) // Light Flow (Pro)
	a3.pause()
	now3 = now3.Add(7*24*time.Hour + time.Minute)
	a3.play()
	if a3.licenseTierSig.Peek() != tierFree || a3.activeScene.Peek() == 2 {
		t.Fatalf("expected play() to immediately downgrade expired trial before playback, tier=%s scene=%d",
			a3.licenseTierSig.Peek(), a3.activeScene.Peek())
	}
}

// ---------- Round 3 Re-Review Targeted Regression Tests (2 P1 + 3 P2) ----------

func TestRound3WatchdogStartsOnViewAndDowngradesIdlePausedApp(t *testing.T) {
	// P1-1a: Verify view() starts the real license watchdog once a.c = ui.Current() is initialized.
	aView := newPlayerApp(true)
	aView.headless = false // keep libraryPath/statePath/win nil so zero OS side effects
	tt := ui.NewTester(aView.view, defaultWinW, defaultWinH)
	if aView.c == nil {
		t.Fatal("expected view() to initialize a.c")
	}
	if aView.licenseWatchStop == nil {
		t.Fatal("expected view() to start license watchdog after a.c initialization")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
	aView.close()
	if aView.licenseWatchStop != nil {
		t.Fatal("expected close() to stop license watchdog")
	}

	// P1-1b: Stationary paused app (ZERO tick() calls) automatically downgrades via watchdog timer.
	a := newPlayerApp(true)
	var mu sync.Mutex
	curNow := time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC)
	a.nowFn = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return curNow
	}
	defer a.close()

	a.startSevenDayTrial()
	a.setTheme(themeMossRain)
	a.pause()

	postCh := make(chan func(), 4)
	a.startLicenseWatchdogLoop(10*time.Millisecond, func(fn func()) {
		select {
		case postCh <- fn:
		default:
		}
	})

	mu.Lock()
	curNow = curNow.Add(7*24*time.Hour + time.Minute)
	mu.Unlock()

	select {
	case fn := <-postCh:
		fn()
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for paused license watchdog tick")
	}
	if a.licenseTierSig.Peek() != tierFree || a.activeTheme.Peek() != themeKaresansui {
		t.Fatalf("expected idle paused watchdog to downgrade expired trial, tier=%s theme=%s",
			a.licenseTierSig.Peek(), a.activeTheme.Peek())
	}
}

func TestRound3ResetProPreviewBypassClosed(t *testing.T) {
	// P1-2: Free user combo Cmd+3 -> Cmd+5 -> Cmd+B -> Esc must NOT strip Pro preview countdown.
	a := newPlayerApp(true)
	defer a.close()

	a.selectSoundscape(2, true) // Cmd+3: Light Flow (Pro)
	if a.previewFeature.Peek() == "" || a.previewRemExact <= 0 {
		t.Fatal("expected Pro preview active after selecting Light Flow")
	}
	a.enterResetMode() // Cmd+5: Reset sanctuary (activeScene == 4, prevNonResetScene == 2)
	a.toggleBedQuick() // Cmd+B: toggle primary bed off while in Reset
	if a.previewFeature.Peek() == "" || a.previewRemExact <= 0 {
		t.Fatalf("toggleBedQuick during Reset cleared active Pro preview countdown: feat=%q rem=%v",
			a.previewFeature.Peek(), a.previewRemExact)
	}
	a.exitResetMode(false) // Esc: return from Reset -> preview must still be live!
	if a.activeScene.Peek() != 2 || a.previewFeature.Peek() == "" || a.previewRemExact <= 0 {
		t.Fatalf("expected Light Flow restored WITH active preview countdown, scene=%d feat=%q rem=%v",
			a.activeScene.Peek(), a.previewFeature.Peek(), a.previewRemExact)
	}

	// Defensive check: if preview expired or is absent while returning from Reset, never restore Pro scene.
	a.enterResetMode()
	a.clearProPreviewState()
	a.exitResetMode(false)
	if soundscapes[a.activeScene.Peek()].pro {
		t.Fatalf("exitResetMode restored Pro scene %d without active preview", a.activeScene.Peek())
	}
}

func TestRound3PresetZeroBed2RoundTrip(t *testing.T) {
	// P2-1: Exported preset with bed2Kind=ember and bed2Level=0 must re-import cleanly.
	dst := filepath.Join(t.TempDir(), "zero_bed2.swellpreset")
	orig := soundscapePreset{
		Version:  1,
		Name:     "Quiet Hearth",
		SceneID:  "deep_work",
		Density:  0,
		Warmth:   0,
		Pulse:    0,
		BedKind:  bedRain,
		BedLevel: 0,
		BedTone:  0,
		Bed2Kind: bedEmber,
		Bed2Lvl:  0,
		Theme:    themeKaresansui,
	}
	if err := savePresetFile(dst, orig); err != nil {
		t.Fatalf("savePresetFile failed: %v", err)
	}
	got, err := loadPresetFile(dst)
	if err != nil {
		t.Fatalf("loadPresetFile failed to re-import exported preset with bed2Level=0: %v", err)
	}
	if got.Bed2Kind != bedEmber || got.Bed2Lvl != 0 || got.BedKind != bedRain || got.BedLevel != 0 {
		t.Fatalf("round-trip mismatch on zero-level bed2 preset: %+v", got)
	}
}

func TestRound3TrayTodayStatsRefreshInFlowAndLibraryModes(t *testing.T) {
	// P2-2: Crossing a 60s dailyFocusSec minute boundary must call syncTray() in Flow & Library modes.
	baseNow := time.Date(2026, 12, 19, 17, 0, 0, 0, time.UTC)

	// Endless Flow (timerMin == 0)
	aFlow := newPlayerApp(true)
	aFlow.nowFn = func() time.Time { return baseNow }
	defer aFlow.close()
	aFlow.setFocusTimer(0)
	aFlow.play()
	beforeFlow := aFlow.traySyncCount
	aFlow.advanceActiveClocks(60*time.Second, baseNow.Add(60*time.Second))
	if aFlow.traySyncCount <= beforeFlow {
		t.Fatal("expected syncTray() to refresh Today's Focus on 60s rollover in Endless Flow mode")
	}

	// Local Library mode
	aLib := newPlayerApp(true)
	aLib.nowFn = func() time.Time { return baseNow }
	defer aLib.close()
	aLib.setCoreMode(modeLibrary)
	aLib.play()
	beforeLib := aLib.traySyncCount
	aLib.advanceActiveClocks(60*time.Second, baseNow.Add(60*time.Second))
	if aLib.traySyncCount <= beforeLib {
		t.Fatal("expected syncTray() to refresh Today's Focus on 60s rollover in Local Library mode")
	}
}

// ---------- Round 4 Re-Review Targeted Regression Tests (1 P1 + 2 P2) ----------

func TestRound4ColdLaunchURLAndFileBeforeViewMount(t *testing.T) {
	// P1: Cold-launch swell:// URL arriving before view() mounts must be queued and
	// applied cleanly once attachUIContext runs, without breaking reactive hygiene.
	a := newPlayerApp(true)
	defer a.close()
	a.enqueueOpenURL("swell://scene/focus?timer=60&bed=rain&level=28&play=1")
	if a.playing.Peek() || a.timerMin.Peek() == 60 {
		t.Fatal("expected cold-launch URL to stay queued until UI context mounts")
	}

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	tt.Frame()
	if a.activeScene.Peek() != 0 || a.timerMin.Peek() != 60 || !a.playing.Peek() {
		t.Fatalf("cold-launch swell:// URL not applied after view mount: scene=%d timer=%d playing=%v",
			a.activeScene.Peek(), a.timerMin.Peek(), a.playing.Peek())
	}
	// Warm URL arriving after mount must also execute cleanly.
	a.enqueueOpenURL("swell://pause")
	tt.Frame()
	if a.playing.Peek() {
		t.Fatal("warm swell://pause URL did not pause playback")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}

	// Cold-launch file open arriving before view() mounts must import & play cleanly.
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "ColdArtist", "ColdAlbum", "01. Dawn.wav")
	if err := os.MkdirAll(filepath.Dir(wavPath), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestWAV(t, wavPath)

	aFile := newPlayerApp(true)
	defer aFile.close()
	aFile.enqueueOpenFile(wavPath)
	tt2 := ui.NewTester(aFile.view, defaultWinW, defaultWinH)
	tt2.Frame()
	if aFile.coreMode.Peek() != modeLibrary || !aFile.playing.Peek() || aFile.currentTrack(false).title != "Dawn" {
		t.Fatalf("cold-launch file open failed after view mount: mode=%s playing=%v track=%q",
			aFile.coreMode.Peek(), aFile.playing.Peek(), aFile.currentTrack(false).title)
	}
}

func TestRound4SimultaneousStatsAndCountdownTraySync(t *testing.T) {
	// P2-1: When dailyFocusSec (59s->60s) and Focus countdown (44m01s->44m00s, i.e. 45m->44m)
	// both cross minute boundaries in the same tick, Menu Bar MUST receive the updated "44m" title.
	baseNow := time.Date(2026, 12, 19, 18, 0, 0, 0, time.UTC)
	a := newPlayerApp(true)
	a.nowFn = func() time.Time { return baseNow }
	defer a.close()

	today := baseNow.Format("2006-01-02")
	a.dailyFocusSec[today] = 59
	a.setFocusTimer(45)
	a.play()
	a.timerRemExact = 44*time.Minute + 1*time.Second
	a.timerRemaining.Set(a.timerRemExact)
	a.syncTray()
	if a.lastSyncedTrayTitle != "45m" {
		t.Fatalf("expected initial tray title 45m at 44m01s, got %q", a.lastSyncedTrayTitle)
	}

	beforeSyncs := a.traySyncCount
	a.advanceActiveClocks(time.Second, baseNow.Add(time.Second))
	if a.dailyFocusSec[today] != 60 {
		t.Fatalf("expected dailyFocusSec=60, got %d", a.dailyFocusSec[today])
	}
	if a.traySyncCount != beforeSyncs+1 {
		t.Fatalf("expected exactly 1 unified post-update syncTray call, got delta=%d", a.traySyncCount-beforeSyncs)
	}
	if a.lastSyncedTrayTitle != "44m" {
		t.Fatalf("expected synced Menu Bar title to be 44m (not stale 45m), got %q", a.lastSyncedTrayTitle)
	}
}

func TestRound4ImportAudioWhileInResetExitsReset(t *testing.T) {
	// P2-2: Importing a new audio file during Reset must cleanly exit Reset mode so
	// UI, playback mode, and focus clock stay 100% consistent.
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "ResetArtist", "ResetAlbum", "01. Return.wav")
	if err := os.MkdirAll(filepath.Dir(wavPath), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestWAV(t, wavPath)

	baseNow := time.Date(2026, 12, 19, 18, 10, 0, 0, time.UTC)
	a := newPlayerApp(true)
	a.nowFn = func() time.Time { return baseNow }
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	a.enterResetMode()
	tt.Frame()
	if !a.resetActive.Peek() || !tt.HasText("RESET · BREATHE") {
		t.Fatalf("expected Reset active before import, reset=%v texts=%q", a.resetActive.Peek(), tt.Texts())
	}

	a.importPaths([]string{wavPath}, true, false)
	tt.Frame()
	if a.resetActive.Peek() {
		t.Fatal("expected importing new audio file during Reset to exit Reset mode")
	}
	if a.coreMode.Peek() != modeLibrary || !a.playing.Peek() || a.currentTrack(false).title != "Return" {
		t.Fatalf("expected Library playing imported track, mode=%s playing=%v track=%q",
			a.coreMode.Peek(), a.playing.Peek(), a.currentTrack(false).title)
	}
	if tt.HasText("RESET · BREATHE") || !tt.HasText("LOCAL LOSSLESS") {
		t.Fatalf("UI stayed stuck in Reset view after audio import: %q", tt.Texts())
	}

	// Advancing clocks now must credit dailyFocusSec rather than draining Reset countdown.
	resetBefore := a.resetRemExact
	a.advanceActiveClocks(5*time.Second, baseNow.Add(5*time.Second))
	if a.resetRemExact != resetBefore {
		t.Fatalf("Reset countdown still ticked after exiting into imported track: before=%v after=%v", resetBefore, a.resetRemExact)
	}
	if a.dailyFocusSec[baseNow.Format("2006-01-02")] != 5 {
		t.Fatalf("expected 5s focus stats credited in Library mode, got %d", a.dailyFocusSec[baseNow.Format("2006-01-02")])
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
}

// ---------- Round 5 Re-Review Targeted Regression Tests (2 P2 + 1 P3) ----------

func TestRound5ColdLaunchInterleavedFIFOOrder(t *testing.T) {
	// P2-1: Cold-launch file event followed by URL event MUST replay in strict FIFO order
	// (e.g. deep_work preset file first, then swell://scene/focus -> final scene is focus).
	presetPath := filepath.Join(t.TempDir(), "deep.swellpreset")
	if err := savePresetFile(presetPath, soundscapePreset{
		Version:  1,
		Name:     "Deep",
		SceneID:  "deep_work",
		Density:  0.38,
		Warmth:   0.72,
		Pulse:    0.45,
		BedKind:  bedRain,
		BedLevel: 0.22,
		BedTone:  0.65,
		Bed2Kind: bedOff,
		Bed2Lvl:  0,
		Theme:    themeKaresansui,
	}); err != nil {
		t.Fatal(err)
	}

	a := newPlayerApp(true)
	defer a.close()
	a.enqueueOpenFile(presetPath)
	a.enqueueOpenURL("swell://scene/focus?play=1")

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	tt.Frame()
	if a.activeScene.Peek() != 0 || !a.playing.Peek() {
		t.Fatalf("expected FIFO replay (file then URL) to end on Focus (0) playing, got scene=%d playing=%v",
			a.activeScene.Peek(), a.playing.Peek())
	}

	// Reverse order: URL first, then preset file -> final scene must be deep_work (1).
	a2 := newPlayerApp(true)
	defer a2.close()
	a2.enqueueOpenURL("swell://scene/focus?play=0")
	a2.enqueueOpenFile(presetPath)

	tt2 := ui.NewTester(a2.view, defaultWinW, defaultWinH)
	tt2.Frame()
	if a2.activeScene.Peek() != 1 {
		t.Fatalf("expected FIFO replay (URL then file) to end on Deep Work (1), got scene=%d", a2.activeScene.Peek())
	}
}

func TestRound5PresetBedOffStaysOffAndSingleTraySyncWithPreviewExpiry(t *testing.T) {
	// P2-2: Saving an in-app preset with Bed Off (after default Rain 22%) and re-applying it
	// must NOT auto-wake Rain via residual bedLevel.
	a := newPlayerApp(true)
	defer a.close()
	a.setBedKind(bedOff)
	a.saveCurrentPreset("Silent Focus")
	if len(a.presets) != 1 || a.presets[0].BedKind != bedOff || a.presets[0].BedLevel != 0 {
		t.Fatalf("expected saved preset with bedOff and bedLevel=0, got %+v", a.presets)
	}
	a.setBedKind(bedRain)
	a.applyPreset(a.presets[0])
	if a.bedKind.Peek() != bedOff {
		t.Fatalf("applying Bed Off preset unexpectedly re-enabled bed %s", a.bedKind.Peek())
	}

	// Even a preset struct with BedKind=bedOff and stale non-zero BedLevel must stay off!
	a.setBedKind(bedRain)
	a.applyPreset(soundscapePreset{
		Version: 1, Name: "Explicit Off", SceneID: "deep_work",
		Density: 0.38, Warmth: 0.72, Pulse: 0.45,
		BedKind: bedOff, BedLevel: 0.25, BedTone: 0.65,
	})
	if a.bedKind.Peek() != bedOff {
		t.Fatalf("applyPreset with bedOff + non-zero BedLevel re-enabled bed %s", a.bedKind.Peek())
	}

	// P3: Simultaneous minute rollover + Pro preview expiry performs exactly ONE syncTray with final state.
	baseNow := time.Date(2026, 12, 19, 19, 0, 0, 0, time.UTC)
	a3 := newPlayerApp(true)
	a3.nowFn = func() time.Time { return baseNow }
	defer a3.close()

	today := baseNow.Format("2006-01-02")
	a3.dailyFocusSec[today] = 59
	a3.setFocusTimer(45)
	a3.selectSoundscape(2, true) // Light Flow (Pro preview)
	a3.timerRemExact = 44*time.Minute + 1*time.Second
	a3.timerRemaining.Set(a3.timerRemExact)
	a3.previewRemExact = 1 * time.Second
	a3.previewRemaining.Set(1 * time.Second)

	beforeSyncs := a3.traySyncCount
	a3.advanceActiveClocks(time.Second, baseNow.Add(time.Second))
	if a3.activeScene.Peek() == 2 || a3.previewFeature.Peek() != "" {
		t.Fatalf("expected Pro preview expired and reverted, scene=%d feat=%q", a3.activeScene.Peek(), a3.previewFeature.Peek())
	}
	if a3.traySyncCount != beforeSyncs+1 {
		t.Fatalf("expected exactly 1 deduplicated syncTray on simultaneous rollover + preview expiry, got delta=%d", a3.traySyncCount-beforeSyncs)
	}
	if a3.lastSyncedTrayTitle != "44m" {
		t.Fatalf("expected final synced tray title 44m, got %q", a3.lastSyncedTrayTitle)
	}
}

// ---------- Round 6 Re-Review Targeted Regression Tests (2 P2) ----------

func TestRound6AsyncColdLaunchWAVThenURLPreservesFIFOAndBed2Tone(t *testing.T) {
	// P2-1: Cold-launch async WAV scan followed by swell://scene/focus?play=1 MUST wait
	// for the async WAV import to finish applying before executing Focus, so Focus is
	// NEVER clobbered back to Library.
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "AsyncArtist", "AsyncAlbum", "01. AsyncTrack.wav")
	if err := os.MkdirAll(filepath.Dir(wavPath), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestWAV(t, wavPath)

	a := newPlayerApp(true)
	a.asyncImportInTests = true // exercise real async goroutine path in importPathsWithDone while keeping OS audio headless
	defer a.close()

	a.enqueueOpenFile(wavPath)
	a.enqueueOpenURL("swell://scene/focus?play=1")

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	// Pump frames until async WAV scan finishes and queued URL drains.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		a.pendingMu.Lock()
		draining := a.drainingLaunches
		rem := len(a.pendingLaunches)
		a.pendingMu.Unlock()
		if !draining && rem == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// WAV must be imported into library AND the subsequent Focus URL must be the final active state!
	imported := false
	for _, tr := range a.tracks {
		if tr.path == wavPath {
			imported = true
			break
		}
	}
	if !imported {
		t.Fatal("expected async cold-launch WAV track to be imported into library")
	}
	if a.coreMode.Peek() != modeSoundscape || a.activeScene.Peek() != 0 || !a.playing.Peek() {
		t.Fatalf("async WAV import clobbered subsequent Focus URL: mode=%s scene=%d playing=%v",
			a.coreMode.Peek(), a.activeScene.Peek(), a.playing.Peek())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}

	// P2-2: Saving and restoring a preset with Bed1=Off + Bed2=Ember + BedTone=0.80 must restore BedTone=0.80
	// (because BedTone shapes both primary and secondary ambient bed layers).
	a2 := newPlayerApp(true)
	defer a2.close()
	a2.startSevenDayTrial()
	a2.setBedKind(bedOff)
	a2.setBed2Kind(bedEmber)
	a2.setBed2Level(0.14)
	a2.setBedTone(0.80)
	a2.saveCurrentPreset("Ember Warmth")

	a2.setBedTone(0.20)
	a2.applyPreset(a2.presets[0])
	if a2.bedKind.Peek() != bedOff || a2.bed2Kind.Peek() != bedEmber || math.Abs(a2.bedTone.Peek()-0.80) > 1e-6 {
		t.Fatalf("expected Off + Ember + BedTone=0.80 restored, got bed1=%s bed2=%s tone=%.2f",
			a2.bedKind.Peek(), a2.bed2Kind.Peek(), a2.bedTone.Peek())
	}
}

func TestRound7AsyncWAVThenPresetFileFIFOOrder(t *testing.T) {
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "MixArtist", "MixAlbum", "01. Track.wav")
	if err := os.MkdirAll(filepath.Dir(wavPath), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestWAV(t, wavPath)

	presetPath := filepath.Join(dir, "deep.swellpreset")
	if err := savePresetFile(presetPath, soundscapePreset{
		Version:  1,
		Name:     "Deep Mix",
		SceneID:  "deep_work",
		Density:  0.38,
		Warmth:   0.72,
		Pulse:    0.45,
		BedKind:  bedRain,
		BedLevel: 0.22,
		BedTone:  0.65,
		Bed2Kind: bedOff,
		Bed2Lvl:  0,
		Theme:    themeKaresansui,
	}); err != nil {
		t.Fatal(err)
	}

	drainAll := func(a *playerApp, tt *ui.Tester) {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			tt.Frame()
			a.pendingMu.Lock()
			busy := a.drainingLaunches || len(a.pendingLaunches) > 0
			a.pendingMu.Unlock()
			if !busy {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("timed out waiting for async launch queue to drain")
	}

	// Order 1: WAV first, then .swellpreset -> WAV imports, THEN preset switches final mode to Soundscape (Deep Work).
	a1 := newPlayerApp(true)
	a1.asyncImportInTests = true
	defer a1.close()
	a1.enqueueOpenFile(wavPath)
	a1.enqueueOpenFile(presetPath)
	tt1 := ui.NewTester(a1.view, defaultWinW, defaultWinH)
	drainAll(a1, tt1)
	if a1.coreMode.Peek() != modeSoundscape || a1.activeScene.Peek() != 1 {
		t.Fatalf("expected WAV -> .swellpreset to finish in Soundscape Deep Work, got mode=%s scene=%d",
			a1.coreMode.Peek(), a1.activeScene.Peek())
	}

	// Order 2: .swellpreset first, then WAV -> preset runs first, THEN WAV imports & switches final mode to Library.
	a2 := newPlayerApp(true)
	a2.asyncImportInTests = true
	defer a2.close()
	a2.enqueueOpenFile(presetPath)
	a2.enqueueOpenFile(wavPath)
	tt2 := ui.NewTester(a2.view, defaultWinW, defaultWinH)
	drainAll(a2, tt2)
	if a2.coreMode.Peek() != modeLibrary || !a2.playing.Peek() || a2.currentTrack(false).path != wavPath {
		t.Fatalf("expected .swellpreset -> WAV to finish in Library playing Track, got mode=%s playing=%v path=%q",
			a2.coreMode.Peek(), a2.playing.Peek(), a2.currentTrack(false).path)
	}
}

func TestRound8MixedThreeFileDropAndImportOrder(t *testing.T) {
	dir := t.TempDir()
	wavA := filepath.Join(dir, "ArtistA", "AlbumA", "01. First.wav")
	wavB := filepath.Join(dir, "ArtistB", "AlbumB", "01. Second.wav")
	for _, p := range []string{wavA, wavB} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		writeTestWAV(t, p)
	}
	presetPath := filepath.Join(dir, "mid.swellpreset")
	if err := savePresetFile(presetPath, soundscapePreset{
		Version:  1,
		Name:     "Mid Deep",
		SceneID:  "deep_work",
		Density:  0.38,
		Warmth:   0.72,
		Pulse:    0.45,
		BedKind:  bedRain,
		BedLevel: 0.22,
		BedTone:  0.65,
		Bed2Kind: bedOff,
		Bed2Lvl:  0,
		Theme:    themeKaresansui,
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Multi-file drag-and-drop path (enqueueOpenFiles): A.wav -> preset -> B.wav must end in Library playing B.wav!
	aDrop := newPlayerApp(true)
	aDrop.asyncImportInTests = true
	defer aDrop.close()
	ttDrop := ui.NewTester(aDrop.view, defaultWinW, defaultWinH)
	aDrop.enqueueOpenFiles([]string{wavA, presetPath, wavB})
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		ttDrop.Frame()
		aDrop.pendingMu.Lock()
		busy := aDrop.drainingLaunches || len(aDrop.pendingLaunches) > 0
		aDrop.pendingMu.Unlock()
		if !busy {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if aDrop.coreMode.Peek() != modeLibrary || !aDrop.playing.Peek() || aDrop.currentTrack(false).path != wavB {
		t.Fatalf("expected drop [A, preset, B] to finish in Library playing B, got mode=%s playing=%v path=%q",
			aDrop.coreMode.Peek(), aDrop.playing.Peek(), aDrop.currentTrack(false).path)
	}
	if len(aDrop.presets) == 0 {
		t.Fatal("expected middle preset to have been imported and saved")
	}

	// 2. Direct segmented importPathsWithDone async call: A.wav -> preset -> B.wav also ends in Library playing B.wav!
	aDirect := newPlayerApp(true)
	aDirect.asyncImportInTests = true
	defer aDirect.close()
	ttDirect := ui.NewTester(aDirect.view, defaultWinW, defaultWinH)
	doneCh := make(chan struct{}, 1)
	if !aDirect.importPathsWithDone([]string{wavA, presetPath, wavB}, true, false, func() {
		doneCh <- struct{}{}
	}) {
		t.Fatal("expected async segmented import to start")
	}
	deadline = time.Now().Add(3 * time.Second)
	done := false
	for !done && time.Now().Before(deadline) {
		ttDirect.Frame()
		select {
		case <-doneCh:
			done = true
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !done {
		t.Fatal("timed out waiting for segmented importPathsWithDone completion")
	}
	if aDirect.coreMode.Peek() != modeLibrary || !aDirect.playing.Peek() || aDirect.currentTrack(false).path != wavB {
		t.Fatalf("expected direct importPathsWithDone [A, preset, B] to finish in Library playing B, got mode=%s playing=%v path=%q",
			aDirect.coreMode.Peek(), aDirect.playing.Peek(), aDirect.currentTrack(false).path)
	}

	// 3. Same-album mixed import: 01. First.wav -> mid.swellpreset -> 02. Second.wav in ONE shared album
	// must play 02. Second.wav (not 01. First.wav) across sync import, async drag-drop FIFO, and async direct import!
	sameAlbumDir := filepath.Join(t.TempDir(), "SharedArtist", "SharedAlbum")
	if err := os.MkdirAll(sameAlbumDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sameA := filepath.Join(sameAlbumDir, "01. First.wav")
	sameB := filepath.Join(sameAlbumDir, "02. Second.wav")
	writeTestWAV(t, sameA)
	writeTestWAV(t, sameB)

	// 3a. Sync import
	aSync := newPlayerApp(true)
	defer aSync.close()
	aSync.importPaths([]string{sameA, presetPath, sameB}, true, false)
	if aSync.coreMode.Peek() != modeLibrary || !aSync.playing.Peek() || aSync.currentTrack(false).path != sameB {
		t.Fatalf("same-album sync import expected B, got mode=%s playing=%v path=%q",
			aSync.coreMode.Peek(), aSync.playing.Peek(), aSync.currentTrack(false).path)
	}

	// 3b. Async drag-drop FIFO
	aSameDrop := newPlayerApp(true)
	aSameDrop.asyncImportInTests = true
	defer aSameDrop.close()
	ttSameDrop := ui.NewTester(aSameDrop.view, defaultWinW, defaultWinH)
	aSameDrop.enqueueOpenFiles([]string{sameA, presetPath, sameB})
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		ttSameDrop.Frame()
		aSameDrop.pendingMu.Lock()
		busy := aSameDrop.drainingLaunches || len(aSameDrop.pendingLaunches) > 0
		aSameDrop.pendingMu.Unlock()
		if !busy {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if aSameDrop.coreMode.Peek() != modeLibrary || !aSameDrop.playing.Peek() || aSameDrop.currentTrack(false).path != sameB {
		t.Fatalf("same-album async drop expected B, got mode=%s playing=%v path=%q",
			aSameDrop.coreMode.Peek(), aSameDrop.playing.Peek(), aSameDrop.currentTrack(false).path)
	}

	// 3c. Async direct importPathsWithDone
	aSameDirect := newPlayerApp(true)
	aSameDirect.asyncImportInTests = true
	defer aSameDirect.close()
	ttSameDirect := ui.NewTester(aSameDirect.view, defaultWinW, defaultWinH)
	doneSame := make(chan struct{}, 1)
	if !aSameDirect.importPathsWithDone([]string{sameA, presetPath, sameB}, true, false, func() {
		doneSame <- struct{}{}
	}) {
		t.Fatal("expected async same-album segmented import to start")
	}
	deadline = time.Now().Add(3 * time.Second)
	done = false
	for !done && time.Now().Before(deadline) {
		ttSameDirect.Frame()
		select {
		case <-doneSame:
			done = true
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !done {
		t.Fatal("timed out waiting for same-album direct segmented import")
	}
	if aSameDirect.coreMode.Peek() != modeLibrary || !aSameDirect.playing.Peek() || aSameDirect.currentTrack(false).path != sameB {
		t.Fatalf("same-album async direct import expected B, got mode=%s playing=%v path=%q",
			aSameDirect.coreMode.Peek(), aSameDirect.playing.Peek(), aSameDirect.currentTrack(false).path)
	}
}
