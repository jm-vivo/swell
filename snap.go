//go:build snap

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
)

func maybeRunSnap() bool {
	outDir := flag.String("snap-dir", "", "render Metal GPU verification frames into directory and exit")
	flag.Parse()
	if *outDir == "" {
		return false
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	renderOne := func(name string, w, h int, scale float32, setup func(*playerApp)) {
		a := newPlayerApp(true)
		a.forceShader = true
		a.freezeTick = true
		if setup != nil {
			setup(a)
		}
		a.wave.Upload()
		var backendName string
		comp := render.Composition{
			Width:      w,
			Height:     h,
			FPS:        30,
			Frames:     2,
			Scale:      scale,
			Dark:       true,
			Background: s.Hex("#2d2f31"),
			View: func(_ render.Frame) {
				a.view()
			},
		}
		pattern := filepath.Join(*outDir, name+"_%02d.png")
		err := render.Images(context.Background(), comp, pattern, render.Options{
			Renderer: render.GPU,
			Workers:  1,
			Progress: func(p render.Progress) { backendName = p.Renderer },
		})
		if err != nil {
			log.Fatalf("render %s: %v", name, err)
		}
		dst := filepath.Join(*outDir, name+".png")
		var picked string
		for _, cand := range []string{fmt.Sprintf(pattern, 2), fmt.Sprintf(pattern, 1), fmt.Sprintf(pattern, 0)} {
			if _, statErr := os.Stat(cand); statErr == nil {
				if picked == "" {
					picked = cand
				} else {
					_ = os.Remove(cand)
				}
			}
		}
		if picked == "" {
			log.Fatalf("render %s produced no frame", name)
		}
		if err := os.Rename(picked, dst); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("rendered %s via %s\n", dst, backendName)
	}

	seedRipples := func(a *playerApp) {
		a.playing.Set(true)
		a.bands = [9]float32{0.42, 0.85, 0.64, 0.35, 0.72, 0.94, 0.58, 0.28, 0.48}
		a.glow = 0.52
		a.wave.Drop(0.22, 0.76, 9.8, -0.72)
		for range 26 {
			a.wave.stepOnce()
		}
		a.wave.Drop(0.68, 0.72, 8.8, -0.60)
		for range 18 {
			a.wave.stepOnce()
		}
	}

	seedLocalStats := func(a *playerApp) {
		now := time.Now()
		mins := [7]int{65, 110, 88, 140, 102, 48, 135}
		for i := range 7 {
			day := now.AddDate(0, 0, -(6 - i)).Format("2006-01-02")
			a.dailyFocusSec[day] = mins[i] * 60
		}
		a.totalSessions = 19
		a.statsRev.Update(func(n int) int { return n + 1 })
	}

	// 1. S1 Default Endless Soundscape (Deep Work, playing with beat ripples).
	renderOne("s1_soundscape", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("zh")
		a.timerRemaining.Set(44*time.Minute + 12*time.Second)
		seedLocalStats(a)
		seedRipples(a)
	})

	// 2. S2 Inline 3D Sculpt & Dual-Layer Ambient Bed Studio + Saved Preset.
	renderOne("s2_sculpt_bed", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("zh")
		a.timerRemaining.Set(44*time.Minute + 12*time.Second)
		a.bed2Kind.Set(bedEmber)
		a.bed2Level.Set(0.14)
		a.presets = []soundscapePreset{
			{Name: "深夜编码 · 细雨", SceneID: "deep_work", Density: 0.32, Warmth: 0.78, Pulse: 0.40, BedKind: bedRain, BedLevel: 0.24, BedTone: 0.68},
		}
		a.presetsRev.Update(func(n int) int { return n + 1 })
		a.rightSub.Set(subViewSculpt)
		seedLocalStats(a)
		seedRipples(a)
	})

	// 3. S3 Mode 2: Local Lossless x Continuous Ambient Bed (clean local albums, zero iTunes).
	renderOne("s3_local_bed", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("zh")
		stone := mustBitmap(coverStoneJPG)
		moss := mustBitmap(coverMossJPG)
		koi := mustBitmap(coverKoiJPG)
		mock := []track{
			{
				id: "local-1", title: "Merry Christmas Mr. Lawrence", artist: "坂本龙一", albumArtist: "坂本龙一",
				album: "1996 (Piano Trio)", albumKey: makeAlbumKey("坂本龙一", "1996 (Piano Trio)", false),
				year: "1996", trackNo: 1, discNo: 1, quality: "Hi-res · 24-bit / 96 kHz · ReplayGain",
				duration: 4*time.Minute + 38*time.Second, path: "/mock/1.flac", cover: stone,
			},
			{
				id: "local-2", title: "Energy Flow", artist: "坂本龙一", albumArtist: "坂本龙一",
				album: "1996 (Piano Trio)", albumKey: makeAlbumKey("坂本龙一", "1996 (Piano Trio)", false),
				year: "1996", trackNo: 2, discNo: 1, quality: "Hi-res · 24-bit / 96 kHz · ReplayGain",
				duration: 4*time.Minute + 12*time.Second, path: "/mock/2.flac", cover: stone,
			},
			{
				id: "local-3", title: "Summer (Orchestra)", artist: "久石让", albumArtist: "久石让",
				album: "Piano Stories", albumKey: makeAlbumKey("久石让", "Piano Stories", false),
				year: "2004", trackNo: 1, discNo: 1, quality: "Hi-res · 24-bit / 48 kHz · ReplayGain",
				duration: 3*time.Minute + 54*time.Second, path: "/mock/3.flac", cover: moss,
			},
			{
				id: "local-4", title: "Ashitaka and San", artist: "久石让", albumArtist: "久石让",
				album: "Piano Stories", albumKey: makeAlbumKey("久石让", "Piano Stories", false),
				year: "2004", trackNo: 2, discNo: 1, quality: "Hi-res · 24-bit / 48 kHz · ReplayGain",
				duration: 3*time.Minute + 18*time.Second, path: "/mock/4.flac", cover: koi,
			},
		}
		a.tracks = append(a.tracks, mock...)
		sortTracksInPlace(a.tracks)
		a.coreMode.Set(modeLibrary)
		key := makeAlbumKey("坂本龙一", "1996 (Piano Trio)", false)
		a.activeAlbum.Set(key)
		a.albumMixPinned.Set(true)
		for i, tr := range a.tracks {
			if tr.id == "local-1" {
				a.currentIdx.Set(i)
				a.duration.Set(tr.duration)
				a.position.Set(1*time.Minute + 12*time.Second)
				break
			}
		}
		seedRipples(a)
	})

	// 4. S4 Full-Card Reset / Breathe Sanctuary with concentric wave rings.
	renderOne("s4_reset_breathe", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("zh")
		a.resetActive.Set(true)
		a.resetRemaining.Set(2*time.Minute + 48*time.Second)
		a.breathPhaseSignal.Set("吸气 · Inhale")
		a.breathSecSignal.Set("4s · 4-4-6")
		a.wave.BreathePulse(0.56, 0.50, 14, 10, -0.45)
		for range 16 {
			a.wave.stepOnce()
		}
		a.wave.BreathePulse(0.56, 0.50, 26, 11, -0.34)
		for range 12 {
			a.wave.stepOnce()
		}
	})

	// 5. S6 Transparent Licensing & Material Theme Sheet (Kyoto Moss Rain shader preview).
	renderOne("s6_license_themes", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("zh")
		a.activeTheme.Set(themeMossRain)
		a.showLicense.Set(true)
		seedRipples(a)
	})

	// 6. S7a Pure Zen Desk Presentation Mode.
	renderOne("s7_zen_mode", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("en")
		a.timerRemaining.Set(44*time.Minute + 12*time.Second)
		a.zenMode.Set(true)
		seedRipples(a)
	})

	// 7. S7b Pure Local 7-Day Focus Summary.
	renderOne("s7_stats", 1280, 800, 1, func(a *playerApp) {
		a.locale.Set("zh")
		a.timerRemaining.Set(44*time.Minute + 12*time.Second)
		a.rightSub.Set(subViewStats)
		seedLocalStats(a)
		seedRipples(a)
	})

	// 8. Compact desktop window check (840x640).
	renderOne("compact_840", 840, 640, 1, func(a *playerApp) {
		a.locale.Set("en")
		a.timerRemaining.Set(44*time.Minute + 12*time.Second)
		seedLocalStats(a)
		seedRipples(a)
	})

	// 9. 1080x1350 (4:5) Calm Focus Recap Card PNG for social sharing.
	recapDst := filepath.Join(*outDir, "recap_card.png")
	if err := renderCalmRecapCardPNG(recapDst, calmCardData{
		todaySec:  135 * 60,
		weekSec:   688 * 60,
		days:      [7]int{65 * 60, 110 * 60, 88 * 60, 140 * 60, 102 * 60, 48 * 60, 135 * 60},
		labels:    [7]string{"日", "一", "二", "三", "四", "五", "六"},
		sessions:  19,
		sceneName: "深度攻坚",
		theme:     themeByID(themeKaresansui),
		zh:        true,
		dateLabel: "2026 · 12 · 19",
	}); err != nil {
		log.Fatalf("render recap_card: %v", err)
	}
	fmt.Printf("rendered %s via Metal GPU\n", recapDst)

	return true
}
