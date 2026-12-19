package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestWaveFieldIsotropicAndDamped(t *testing.T) {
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
	// Verify symmetry of expanding wave along +x/-x and +y/-y near center.
	cx, cy := waveW/2, waveH/2
	hL := w.curr[cy*waveW+(cx-12)]
	hR := w.curr[cy*waveW+(cx+12)]
	if math.Abs(float64(hL-hR)) > 0.08 {
		t.Fatalf("asymmetric wave: left=%.4f right=%.4f", hL, hR)
	}
	// Eventually settles back to zero.
	for range 600 {
		w.stepOnce()
	}
	if w.Active() {
		t.Fatalf("expected wave to settle, energy=%.6f", w.energy)
	}
}

func TestZenSynthAndMetering(t *testing.T) {
	synth := newZenSynth(0, 10*time.Second)
	meter := newMeteringDecoder(synth)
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
	if peak < 0.02 || peak > 1.0 {
		t.Fatalf("unexpected synth peak amplitude: %.4f", peak)
	}
	snap := meter.At(500 * time.Millisecond)
	if snap.rms <= 0 {
		t.Fatalf("expected non-zero metering RMS, got %+v", snap)
	}
	if err := meter.SetPosition(synthRate * 5); err != nil {
		t.Fatalf("SetPosition failed: %v", err)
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

func TestPlayerViewInteractions(t *testing.T) {
	a := newPlayerApp(true)
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	for _, want := range []string{"NOW LISTENING", "Raked Light", "Kiln & Moss · Garden Hours", "0:48", "-3:04", "Volume 58%", "Every note lands on the glass", "Up next", "Stone, Then Water", "Moss Hours", "Late Koi"} {
		if !tt.HasText(want) {
			t.Errorf("missing expected text %q; got %q", want, tt.Texts())
		}
	}

	// Default single-album resting view has no Back button.
	if err := tt.Click("Back to albums"); err == nil {
		t.Error("expected Back to albums to be hidden in single-album resting view")
	}

	// Entering the single album via Albums shows Back, and Escape / click both return.
	if err := tt.Click("Toggle albums"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Album Garden Hours"); err != nil {
		t.Fatal(err)
	}
	if a.showAlbums.Peek() || !a.enteredFromAlbums.Peek() {
		t.Fatalf("expected album view closed after clicking Garden Hours, showAlbums=%v entered=%v", a.showAlbums.Peek(), a.enteredFromAlbums.Peek())
	}
	if err := tt.Click("Back to albums"); err != nil {
		t.Fatalf("expected Back to albums button after entering album: %v", err)
	}
	if !a.showAlbums.Peek() {
		t.Fatal("expected Back to albums to reopen Albums view")
	}
	if err := tt.Click("Album Garden Hours"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if !a.showAlbums.Peek() {
		t.Fatal("expected Escape to return to Albums view after entering album")
	}
	if err := tt.Click("Toggle albums"); err != nil {
		t.Fatal(err)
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

	// Selecting a queued track promotes it and starts playback.
	if err := tt.Click("Play Moss Hours"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Moss Hours") || a.currentIdx.Peek() != 2 || !a.playing.Peek() {
		t.Fatalf("expected Moss Hours playing, idx=%d playing=%v", a.currentIdx.Peek(), a.playing.Peek())
	}

	// Mute toggle.
	if err := tt.Click("Toggle mute"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Volume 0%") {
		t.Errorf("expected Volume 0%% after mute, got %q", tt.Texts())
	}

	// Pointer wake injects wave energy.
	a.wave.Reset()
	tt.MoveTo(ui.Point{X: 600, Y: 420})
	tt.MoveTo(ui.Point{X: 680, Y: 470})
	if !a.wave.Active() {
		t.Error("expected pointer motion across glass card to excite wave field")
	}

	// Verify no reactive anti-patterns.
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

func TestTagParsersID3FLACMP4(t *testing.T) {
	dir := t.TempDir()
	fakeJPG := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}

	// 1. ID3v2.3 with UTF-8 title, GB18030 legacy artist/album, TRCK, and APIC front cover.
	gbArtist, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("周杰伦"))
	gbAlbum, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("范特西"))
	var apic bytes.Buffer
	apic.WriteByte(0) // latin1
	apic.WriteString("image/jpeg\x00")
	apic.WriteByte(3) // front cover
	apic.WriteByte(0) // empty description
	apic.Write(fakeJPG)

	var body bytes.Buffer
	body.Write(makeID3v23Frame("TIT2", append([]byte{3}, []byte("爱在西元前")...)))
	body.Write(makeID3v23Frame("TPE1", append([]byte{0}, gbArtist...)))
	body.Write(makeID3v23Frame("TALB", append([]byte{0}, gbAlbum...)))
	body.Write(makeID3v23Frame("TYER", append([]byte{3}, []byte("2001")...)))
	body.Write(makeID3v23Frame("TRCK", append([]byte{3}, []byte("1/10")...)))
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
	if gotID3.title != "爱在西元前" || gotID3.artist != "周杰伦" || gotID3.album != "范特西" || gotID3.year != "2001" || gotID3.trackNo != 1 {
		t.Fatalf("ID3 parse mismatch: %+v", gotID3)
	}
	if !bytes.Equal(gotID3.cover, fakeJPG) {
		t.Fatalf("ID3 APIC cover mismatch: len=%d", len(gotID3.cover))
	}

	// 2. FLAC with 24-bit STREAMINFO + VORBIS_COMMENT + PICTURE.
	var flacBuf bytes.Buffer
	flacBuf.WriteString("fLaC")
	// Block 0: STREAMINFO (34 bytes), bits-per-sample = 24 -> (24-1)=23=0b10111 -> bit12=1, bits13..16=0111
	si := make([]byte, 34)
	si[12] = 0x01
	si[13] = 0x70
	flacBuf.Write([]byte{0x00, 0, 0, 34})
	flacBuf.Write(si)
	// Block 4: VORBIS_COMMENT
	var vc bytes.Buffer
	_ = binary.Write(&vc, binary.LittleEndian, uint32(4))
	vc.WriteString("test")
	comments := []string{"TITLE=七里香", "ARTIST=周杰伦", "ALBUM=七里香", "DATE=2004", "TRACKNUMBER=2"}
	_ = binary.Write(&vc, binary.LittleEndian, uint32(len(comments)))
	for _, c := range comments {
		_ = binary.Write(&vc, binary.LittleEndian, uint32(len(c)))
		vc.WriteString(c)
	}
	vcBytes := vc.Bytes()
	flacBuf.Write([]byte{0x04, byte(len(vcBytes) >> 16), byte(len(vcBytes) >> 8), byte(len(vcBytes))})
	flacBuf.Write(vcBytes)
	// Block 6 (last): PICTURE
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
	if gotFLAC.title != "七里香" || gotFLAC.artist != "周杰伦" || gotFLAC.album != "七里香" || gotFLAC.year != "2004" || gotFLAC.trackNo != 2 || gotFLAC.bitDepth != 24 {
		t.Fatalf("FLAC parse mismatch: %+v", gotFLAC)
	}
	if !bytes.Equal(gotFLAC.cover, fakeJPG) {
		t.Fatalf("FLAC cover mismatch: len=%d", len(gotFLAC.cover))
	}

	// 3. MP4/M4A moov -> udta -> meta -> ilst atoms.
	atom := func(typ string, payload []byte) []byte {
		var b bytes.Buffer
		_ = binary.Write(&b, binary.BigEndian, uint32(8+len(payload)))
		b.WriteString(typ)
		b.Write(payload)
		return b.Bytes()
	}
	ilstData := func(typ string, val []byte) []byte {
		var d bytes.Buffer
		_ = binary.Write(&d, binary.BigEndian, uint32(16+len(val)))
		d.WriteString("data")
		d.Write(make([]byte, 8))
		d.Write(val)
		return atom(typ, d.Bytes())
	}
	var ilst bytes.Buffer
	ilst.Write(ilstData("\xa9nam", []byte("晴天")))
	ilst.Write(ilstData("\xa9ART", []byte("周杰伦")))
	ilst.Write(ilstData("\xa9alb", []byte("叶惠美")))
	ilst.Write(ilstData("\xa9day", []byte("2003-07-31")))
	ilst.Write(ilstData("trkn", []byte{0, 0, 0, 3, 0, 11, 0, 0}))
	ilst.Write(ilstData("covr", fakeJPG))
	metaBody := append([]byte{0, 0, 0, 0}, atom("ilst", ilst.Bytes())...)
	m4aBytes := append(atom("ftyp", []byte("M4A \x00\x00\x00\x00")), atom("moov", atom("udta", atom("meta", metaBody)))...)
	m4aPath := filepath.Join(dir, "sample.m4a")
	if err := os.WriteFile(m4aPath, m4aBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	gotMP4 := readAudioTags(m4aPath, true)
	if gotMP4.title != "晴天" || gotMP4.artist != "周杰伦" || gotMP4.album != "叶惠美" || gotMP4.year != "2003" || gotMP4.trackNo != 3 {
		t.Fatalf("MP4 parse mismatch: %+v", gotMP4)
	}
	if !bytes.Equal(gotMP4.cover, fakeJPG) {
		t.Fatalf("MP4 cover mismatch: len=%d", len(gotMP4.cover))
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
	jayDir := filepath.Join(root, "周杰伦")
	album1 := filepath.Join(jayDir, "2001 - 范特西")
	album2 := filepath.Join(jayDir, "2003 - 叶惠美")

	writeTestWAV(t, filepath.Join(album1, "02. 爸我回来了.wav"))
	writeTestWAV(t, filepath.Join(album1, "01. 爱在西元前.wav"))
	writeTestWAV(t, filepath.Join(album2, "01. 以父之名.wav"))
	writeTestWAV(t, filepath.Join(album2, "02. 晴天.wav"))
	// Hidden AppleDouble file must be ignored.
	_ = os.WriteFile(filepath.Join(album1, "._01. 爱在西元前.wav"), []byte("junk"), 0o600)
	// Folder cover art for 范特西.
	if err := os.WriteFile(filepath.Join(album1, "cover.jpg"), coverStoneJPG, 0o600); err != nil {
		t.Fatal(err)
	}

	libFile := filepath.Join(root, "library.json")
	a := newPlayerApp(true)
	a.libraryPath = libFile
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	a.importPaths([]string{jayDir}, true, false)
	tt.Frame()

	// Imported 2 albums + 1 built-in Garden Hours = 3 albums; active should be 范特西 (2001) track 1 (爱在西元前).
	albs := a.albums(false)
	if len(albs) != 3 {
		t.Fatalf("expected 3 albums, got %d: %+v", len(albs), albs)
	}
	cur := a.currentTrack(false)
	if cur.title != "爱在西元前" || cur.artist != "周杰伦" || cur.album != "范特西" || cur.year != "2001" {
		t.Fatalf("unexpected active track after folder import: %+v", cur)
	}
	if cur.cover == nil {
		t.Fatal("expected folder cover.jpg to attach to 范特西 track")
	}

	// Open Albums view via button and switch to 叶惠美.
	if err := tt.Click("Toggle albums"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("范特西") || !tt.HasText("叶惠美") {
		t.Fatalf("expected imported albums in Albums view, got %q", tt.Texts())
	}
	if err := tt.Click("Album 叶惠美"); err != nil {
		t.Fatal(err)
	}
	if got := a.currentTrack(false); got.album != "叶惠美" || got.title != "以父之名" {
		t.Fatalf("expected 叶惠美 / 以父之名 after switching album, got %+v", got)
	}

	// Back button returns to the Albums shelf without changing the active album.
	if err := tt.Click("Back to albums"); err != nil {
		t.Fatalf("expected Back to albums button after clicking album: %v", err)
	}
	if !a.showAlbums.Peek() || !tt.HasText("范特西") || !tt.HasText("叶惠美") {
		t.Fatalf("expected Back to albums to show album shelf, showAlbums=%v texts=%q", a.showAlbums.Peek(), tt.Texts())
	}
	if err := tt.Click("Album 叶惠美"); err != nil {
		t.Fatal(err)
	}

	// Next track stays inside 叶惠美 -> 晴天 -> wraps back to 以父之名.
	a.nextTrack(false)
	if got := a.currentTrack(false); got.title != "晴天" {
		t.Fatalf("expected 晴天 on nextTrack, got %q", got.title)
	}
	a.nextTrack(false)
	if got := a.currentTrack(false); got.title != "以父之名" {
		t.Fatalf("expected wrap to 以父之名 within album, got %q", got.title)
	}

	// Reload into a brand-new playerApp instance and verify persistence.
	reloaded := newPlayerApp(true)
	reloaded.libraryPath = libFile
	reloaded.loadLibrary()
	defer reloaded.close()
	if len(reloaded.albums(false)) != 3 {
		t.Fatalf("expected 3 persisted albums after reload, got %d", len(reloaded.albums(false)))
	}
	if got := reloaded.currentTrack(false); got.album != "叶惠美" || got.artist != "周杰伦" {
		t.Fatalf("expected persisted active album 叶惠美 after reload, got %+v", got)
	}

	// Remove 叶惠美 and verify clean fallback.
	reloaded.removeAlbum(makeAlbumKey("周杰伦", "叶惠美", false))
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

func TestITunesCatalogAndLazyAlbumLoad(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/art/fantasy.jpg" || r.URL.Path == "/art/qilixiang.jpg":
			_, _ = w.Write(coverStoneJPG)
		case r.URL.Path == "/preview/101.m4a":
			_, _ = w.Write(bytes.Repeat([]byte{0x00, 0x01}, 1024))
		case r.URL.Path == "/lookup" && r.URL.Query().Get("entity") == "album":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"resultCount":4,"results":[
				{"wrapperType":"artist","artistId":300117743,"artistName":"周杰倫"},
				{"wrapperType":"collection","collectionId":535739206,"artistName":"周杰倫","collectionName":"范特西","trackCount":10,"releaseDate":"2001-09-14T07:00:00Z","artworkUrl100":"%s/art/fantasy.jpg"},
				{"wrapperType":"collection","collectionId":536114662,"artistName":"周杰倫","collectionName":"七里香","trackCount":10,"releaseDate":"2004-08-03T07:00:00Z","artworkUrl100":"%s/art/qilixiang.jpg"},
				{"wrapperType":"collection","collectionId":999999999,"artistName":"周杰倫","collectionName":"2004 無與倫比演唱會 (Live)","trackCount":25,"releaseDate":"2004-12-01T07:00:00Z"}
			]}`, srv.URL, srv.URL)
		case r.URL.Path == "/lookup" && r.URL.Query().Get("entity") == "" && strings.Contains(r.URL.Query().Get("id"), "1722083311"):
			// Curated Beyond collection lookup (iTunes dates the 命運派對 reissue 2010 and Live '91 2010).
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"resultCount":4,"results":[
				{"wrapperType":"collection","collectionId":1443905184,"artistName":"Beyond","collectionName":"命運派對","trackCount":10,"releaseDate":"2010-01-01T08:00:00Z","artworkUrl100":"%s/art/fantasy.jpg"},
				{"wrapperType":"collection","collectionId":1722083311,"artistName":"Beyond","collectionName":"樂與怒","trackCount":12,"releaseDate":"1993-10-30T07:00:00Z","artworkUrl100":"%s/art/qilixiang.jpg"},
				{"wrapperType":"collection","collectionId":1443302817,"artistName":"Beyond","collectionName":"K2HD Beyond Live '91","trackCount":28,"releaseDate":"2010-01-01T08:00:00Z","artworkUrl100":"%s/art/fantasy.jpg"},
				{"wrapperType":"collection","collectionId":827666966,"artistName":"Beyond","collectionName":"一世Beyond (最完整精選新紀錄1993-1999)","trackCount":17,"releaseDate":"2000-02-02T08:00:00Z","artworkUrl100":"%s/art/qilixiang.jpg"}
			]}`, srv.URL, srv.URL, srv.URL, srv.URL)
		case r.URL.Path == "/lookup" && r.URL.Query().Get("entity") == "song" && r.URL.Query().Get("id") == "1443302817":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"resultCount":1,"results":[
				{"wrapperType":"track","kind":"song","collectionId":1443302817,"trackId":501,"artistId":79668659,"artistName":"Beyond","collectionName":"K2HD Beyond Live '91","trackName":"俾面派對 (Live)","trackNumber":1,"discNumber":1,"releaseDate":"2010-01-01T08:00:00Z","previewUrl":"%s/preview/101.m4a"}
			]}`, srv.URL)
		case r.URL.Path == "/lookup" && r.URL.Query().Get("entity") == "song" && strings.Contains(r.URL.Query().Get("id"), "1722083311"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"resultCount":2,"results":[
				{"wrapperType":"track","kind":"song","collectionId":1722083311,"trackId":301,"artistId":79668659,"artistName":"Beyond","collectionName":"樂與怒","trackName":"海闊天空","trackNumber":6,"discNumber":1,"releaseDate":"1993-10-30T07:00:00Z","previewUrl":"%s/preview/101.m4a"},
				{"wrapperType":"track","kind":"song","collectionId":1722083311,"trackId":302,"artistId":79668659,"artistName":"Beyond","collectionName":"樂與怒","trackName":"我是憤怒","trackNumber":1,"discNumber":1,"releaseDate":"1993-10-30T07:00:00Z","previewUrl":"%s/preview/101.m4a"}
			]}`, srv.URL, srv.URL)
		case r.URL.Path == "/lookup" && r.URL.Query().Get("entity") == "song" && r.URL.Query().Get("id") == "1443905184":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"resultCount":1,"results":[
				{"wrapperType":"track","kind":"song","collectionId":1443905184,"trackId":401,"artistId":79668659,"artistName":"Beyond","collectionName":"命運派對","trackName":"光輝歲月","trackNumber":1,"discNumber":1,"releaseDate":"2010-01-01T08:00:00Z","previewUrl":"%s/preview/101.m4a"}
			]}`, srv.URL)
		case r.URL.Path == "/lookup" && r.URL.Query().Get("entity") == "song":
			ids := r.URL.Query().Get("id")
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(ids, "536114662") && !strings.Contains(ids, "535739206") {
				_, _ = fmt.Fprintf(w, `{"resultCount":2,"results":[
					{"wrapperType":"track","kind":"song","collectionId":536114662,"trackId":201,"artistName":"周杰倫","collectionName":"七里香","trackName":"我的地盤","trackNumber":1,"discNumber":1,"releaseDate":"2004-08-03T07:00:00Z","previewUrl":"%s/preview/101.m4a"},
					{"wrapperType":"track","kind":"song","collectionId":536114662,"trackId":202,"artistName":"周杰倫","collectionName":"七里香","trackName":"七里香","trackNumber":2,"discNumber":1,"releaseDate":"2004-08-03T07:00:00Z","previewUrl":"%s/preview/101.m4a"}
				]}`, srv.URL, srv.URL)
				return
			}
			_, _ = fmt.Fprintf(w, `{"resultCount":2,"results":[
				{"wrapperType":"track","kind":"song","collectionId":535739206,"trackId":101,"artistName":"周杰倫","collectionName":"范特西","trackName":"愛在西元前","trackNumber":1,"discNumber":1,"releaseDate":"2001-09-14T07:00:00Z","previewUrl":"%s/preview/101.m4a"},
				{"wrapperType":"track","kind":"song","collectionId":535739206,"trackId":102,"artistName":"周杰倫","collectionName":"范特西","trackName":"簡單愛","trackNumber":2,"discNumber":1,"releaseDate":"2001-09-14T07:00:00Z","previewUrl":"%s/preview/101.m4a"}
			]}`, srv.URL, srv.URL)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cacheDir := t.TempDir()
	a := newPlayerApp(true)
	a.itunes = newITunesClient(srv.URL, cacheDir)
	defer a.close()

	tt := ui.NewTester(a.view, defaultWinW, defaultWinH)
	a.fetchITunesCatalogs()
	tt.Frame()

	// Unfiltered live concert album filtered out for Jay; 2 Jay studio albums +
	// 4 curated Beyond entries (2 studio + 1 Live + 1 compilation) + 1 built-in Garden Hours = 7 albums.
	albs := a.albums(false)
	if len(albs) != 7 {
		t.Fatalf("expected 7 albums (2 Jay + 4 Beyond + Garden Hours), got %d: %+v", len(albs), albs)
	}
	// Shelf groups by artist catalog: studio albums first, then Live concerts, then compilations.
	gotOrder := []string{albs[0].title, albs[1].title, albs[2].title, albs[3].title, albs[4].title, albs[5].title}
	if !slices.Equal(gotOrder, []string{"范特西", "七里香", "命運派對", "樂與怒", "Beyond Live '91", "一世 Beyond (精選)"}) {
		t.Fatalf("unexpected shelf order: %v", gotOrder)
	}
	if albs[2].year != "1990" || albs[2].catalog != "Beyond" || albs[2].badge != "" {
		t.Fatalf("expected curated 1990 Beyond studio album, got %+v", albs[2])
	}
	if albs[4].year != "1991" || albs[4].badge != "Live" || albs[5].badge != "精選" {
		t.Fatalf("expected Live/精選 badges on Beyond live and compilation entries, got live=%+v comp=%+v", albs[4], albs[5])
	}
	if cur := a.currentTrack(false); cur.album != "范特西" || cur.title != "愛在西元前" || cur.cover == nil {
		t.Fatalf("expected default 范特西 / 愛在西元前 with cover, got %+v", cur)
	}

	// Open Albums view and click unloaded 七里香 -> lazy fetches tracks and plays track 1.
	if err := tt.Click("Toggle albums"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Album 七里香"); err != nil {
		t.Fatal(err)
	}
	if cur := a.currentTrack(false); cur.album != "七里香" || cur.title != "我的地盤" || !a.playing.Peek() {
		t.Fatalf("expected lazy-loaded 七里香 / 我的地盤 playing, got %+v playing=%v", cur, a.playing.Peek())
	}

	// Filter the shelf to Beyond and lazy-load 命運派對 (title/year overridden).
	if err := tt.Click("Toggle albums"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Filter Beyond · 4"); err != nil {
		t.Fatal(err)
	}
	if got := filterAlbums(a.albums(false), a.albumFilter.Peek()); len(got) != 4 {
		t.Fatalf("expected 4 Beyond albums after filtering, got %d", len(got))
	}
	if err := tt.Click("Album 命運派對"); err != nil {
		t.Fatal(err)
	}
	if cur := a.currentTrack(false); cur.album != "命運派對" || cur.title != "光輝歲月" || cur.artist != "Beyond" || cur.year != "1990" || !a.playing.Peek() {
		t.Fatalf("expected Beyond 命運派對 / 光輝歲月 (1990) playing, got %+v", cur)
	}
	// Back button returns to Albums with the Beyond filter still selected, then lazy-load Beyond Live '91.
	if err := tt.Click("Back to albums"); err != nil {
		t.Fatalf("expected Back to albums button after loading 命運派對: %v", err)
	}
	if !a.showAlbums.Peek() || a.albumFilter.Peek() != "Beyond" {
		t.Fatalf("expected Back to albums to preserve Beyond filter, showAlbums=%v filter=%q", a.showAlbums.Peek(), a.albumFilter.Peek())
	}
	if err := tt.Click("Album Beyond Live '91"); err != nil {
		t.Fatal(err)
	}
	if cur := a.currentTrack(false); cur.album != "Beyond Live '91" || cur.title != "俾面派對 (Live)" || cur.year != "1991" || !a.playing.Peek() {
		t.Fatalf("expected Beyond Live '91 / 俾面派對 (Live) (1991) playing, got %+v", cur)
	}
	// Featured 樂與怒 was preloaded and sorted by track number.
	if idxs := a.albumTrackIndices(makeRemoteAlbumKey(1722083311), false); len(idxs) != 2 || a.tracks[idxs[0]].title != "我是憤怒" {
		t.Fatalf("expected preloaded 樂與怒 tracks, got %v", idxs)
	}

	// Verify preview audio caching works cleanly.
	p, err := a.itunes.fetchPreviewAudio(context.Background(), 101, srv.URL+"/preview/101.m4a")
	if err != nil || p == "" {
		t.Fatalf("fetchPreviewAudio failed: path=%q err=%v", p, err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("cached preview missing: %v", err)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Errorf("owned signal writes: %v", ow)
	}
}
