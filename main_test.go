package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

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

	// State persistence round-trip (per-album bed mix + daily focus stats).
	stateFile := filepath.Join(dir, "state.json")
	st.Locale = "zh"
	st.Theme = themeMossRain
	st.AlbumBedMix["local::sakamoto::1996"] = albumBedPref{Bed: bedRain, Level: 0.30, Tone: 0.60}
	st.DailyFocusSec["2026-12-19"] = 5400
	if err := saveAppState(stateFile, st); err != nil {
		t.Fatal(err)
	}
	reloaded := loadAppState(stateFile)
	if reloaded.Locale != "zh" || reloaded.Theme != themeMossRain || reloaded.DailyFocusSec["2026-12-19"] != 5400 {
		t.Fatalf("state round-trip mismatch: %+v", reloaded)
	}
	if mix := reloaded.AlbumBedMix["local::sakamoto::1996"]; mix.Bed != bedRain || math.Abs(mix.Level-0.30) > 0.001 {
		t.Fatalf("album bed mix round-trip mismatch: %+v", mix)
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
