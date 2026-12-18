//go:build snap

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
)

func maybeRunSnap() bool {
	outDir := flag.String("snap-dir", "", "render Metal GPU verification frames into directory and exit")
	liveITunes := flag.Bool("live-itunes", false, "also render live Apple iTunes Jay Chou catalog previews")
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
		// Keep the final frame (after layout settled) regardless of 0- or 1-based numbering.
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

	// 1. Calm resting state matching Swell t=0.05s (0:48 / -3:04, 58% volume).
	renderOne("still", 1280, 800, 1, nil)

	// 2. Active pointer-wake ripple state matching Swell t=3.0s (broad waves crossing full obsidian & clear zones).
	renderOne("ripple", 1280, 800, 1, func(a *playerApp) {
		a.parX, a.parY = -0.006, 0.004
		a.parTX, a.parYTarget = a.parX, a.parY
		const steps = 140
		var prevU, prevV float32
		for i := range steps {
			t := float64(i) / float64(steps)
			u := float32(0.10 + 0.74*t + 0.09*math.Sin(t*math.Pi*2.8))
			v := float32(0.18 + 0.68*t - 0.16*math.Sin(t*math.Pi*2.1))
			if i > 0 && i < 108 {
				a.wave.Stroke(prevU, prevV, u, v, 7.6, -0.38)
			}
			if i == 18 || i == 48 || i == 78 || i == 102 {
				a.wave.Drop(u, v, 9.8, -0.62)
			}
			if i == 92 {
				// Secondary wake crossing lower-left obsidian so full vertical span glints cleanly.
				a.wave.Drop(0.18, 0.80, 9.0, -0.56)
			}
			prevU, prevV = u, v
			a.wave.stepOnce()
		}
	})

	// 3. Playing state with 9-dot amber spectrum pulse, pause icon, and beat raindrops.
	renderOne("playing", 1280, 800, 1, func(a *playerApp) {
		a.playing.Set(true)
		a.bands = [9]float32{0.42, 0.85, 0.64, 0.35, 0.72, 0.94, 0.58, 0.28, 0.48}
		a.glow = 0.55
		a.wave.Drop(0.22, 0.74, 10.2, -0.76)
		for range 28 {
			a.wave.stepOnce()
		}
		a.wave.Drop(0.68, 0.68, 9.2, -0.64)
		for range 20 {
			a.wave.stepOnce()
		}
		a.wave.Drop(0.14, 0.80, 7.8, -0.58)
		a.wave.Drop(0.46, 0.36, 6.4, -0.38)
		for range 12 {
			a.wave.stepOnce()
		}
	})

	// 4. Compact desktop window check (760x600 minimum window bounds).
	renderOne("compact", 760, 600, 1, func(a *playerApp) {
		a.wave.Drop(0.64, 0.70, 8.4, -0.48)
		for range 28 {
			a.wave.stepOnce()
		}
	})

	// 5. Albums switcher preview (synthetic metadata + local bespoke covers to verify CJK layout).
	addMockCJKAlbums := func(a *playerApp) {
		stone := mustBitmap(coverStoneJPG)
		moss := mustBitmap(coverMossJPG)
		koi := mustBitmap(coverKoiJPG)
		mock := []track{
			{
				id: "mock-1", title: "晴天", artist: "周杰伦", albumArtist: "周杰伦",
				album: "叶惠美", albumKey: makeAlbumKey("周杰伦", "叶惠美", false),
				year: "2003", trackNo: 1, discNo: 1, quality: "Lossless · 16-bit / 44.1 kHz",
				duration: 4*time.Minute + 29*time.Second, path: "/mock/1.flac", cover: moss,
			},
			{
				id: "mock-2", title: "以父之名", artist: "周杰伦", albumArtist: "周杰伦",
				album: "叶惠美", albumKey: makeAlbumKey("周杰伦", "叶惠美", false),
				year: "2003", trackNo: 2, discNo: 1, quality: "Lossless · 16-bit / 44.1 kHz",
				duration: 5*time.Minute + 42*time.Second, path: "/mock/2.flac", cover: moss,
			},
			{
				id: "mock-3", title: "东风破", artist: "周杰伦", albumArtist: "周杰伦",
				album: "叶惠美", albumKey: makeAlbumKey("周杰伦", "叶惠美", false),
				year: "2003", trackNo: 3, discNo: 1, quality: "Lossless · 16-bit / 44.1 kHz",
				duration: 5*time.Minute + 15*time.Second, path: "/mock/3.flac", cover: moss,
			},
			{
				id: "mock-4", title: "三年二班", artist: "周杰伦", albumArtist: "周杰伦",
				album: "叶惠美", albumKey: makeAlbumKey("周杰伦", "叶惠美", false),
				year: "2003", trackNo: 4, discNo: 1, quality: "Lossless · 16-bit / 44.1 kHz",
				duration: 4*time.Minute + 40*time.Second, path: "/mock/4.flac", cover: moss,
			},
			{
				id: "mock-5", title: "爱在西元前", artist: "周杰伦", albumArtist: "周杰伦",
				album: "范特西", albumKey: makeAlbumKey("周杰伦", "范特西", false),
				year: "2001", trackNo: 1, discNo: 1, quality: "Hi-res · 24-bit / 96 kHz",
				duration: 3*time.Minute + 54*time.Second, path: "/mock/5.flac", cover: stone,
			},
			{
				id: "mock-6", title: "七里香", artist: "周杰伦", albumArtist: "周杰伦",
				album: "七里香", albumKey: makeAlbumKey("周杰伦", "七里香", false),
				year: "2004", trackNo: 1, discNo: 1, quality: "Lossless · 16-bit / 44.1 kHz",
				duration: 4*time.Minute + 59*time.Second, path: "/mock/6.flac", cover: koi,
			},
		}
		a.tracks = append(a.tracks, mock...)
		sortTracksInPlace(a.tracks)
		a.libraryFolders = []string{"/mock/周杰伦"}
		yhmKey := makeAlbumKey("周杰伦", "叶惠美", false)
		a.activeAlbum.Set(yhmKey)
		for i, tr := range a.tracks {
			if tr.id == "mock-1" {
				a.currentIdx.Set(i)
				a.duration.Set(tr.duration)
				a.position.Set(1*time.Minute + 12*time.Second)
				break
			}
		}
	}

	renderOne("albums", 1280, 800, 1, func(a *playerApp) {
		addMockCJKAlbums(a)
		a.showAlbums.Set(true)
	})

	renderOne("cjk_playing", 1280, 800, 1, func(a *playerApp) {
		addMockCJKAlbums(a)
		a.playing.Set(true)
		a.bands = [9]float32{0.35, 0.78, 0.62, 0.44, 0.86, 0.70, 0.52, 0.30, 0.45}
		a.glow = 0.48
		a.wave.Drop(0.24, 0.76, 9.6, -0.62)
		for range 26 {
			a.wave.stepOnce()
		}
		a.wave.Drop(0.66, 0.72, 8.6, -0.54)
		for range 20 {
			a.wave.stepOnce()
		}
	})

	if *liveITunes {
		liveClient := newITunesClient(itunesBaseURL, defaultITunesCacheDir())
		renderOne("jay_live", 1280, 800, 1, func(a *playerApp) {
			a.itunes = liveClient
			a.fetchITunesCatalogs()
			a.playing.Set(true)
			a.bands = [9]float32{0.40, 0.82, 0.65, 0.48, 0.90, 0.74, 0.56, 0.34, 0.50}
			a.glow = 0.50
			a.wave.Drop(0.24, 0.76, 9.6, -0.62)
			for range 26 {
				a.wave.stepOnce()
			}
			a.wave.Drop(0.66, 0.72, 8.6, -0.54)
			for range 20 {
				a.wave.stepOnce()
			}
		})
		renderOne("jay_albums_live", 1280, 800, 1, func(a *playerApp) {
			a.itunes = liveClient
			a.fetchITunesCatalogs()
			a.showAlbums.Set(true)
		})
		// Beyond 《樂與怒》· 海闊天空, playing.
		renderOne("beyond_live", 1280, 800, 1, func(a *playerApp) {
			a.itunes = liveClient
			a.fetchITunesCatalogs()
			key := makeRemoteAlbumKey(1722083311)
			if idxs := a.albumTrackIndices(key, false); len(idxs) > 0 {
				pick := idxs[0]
				for _, i := range idxs {
					if a.tracks[i].title == "海闊天空" {
						pick = i
					}
				}
				a.activeAlbum.Set(key)
				a.currentIdx.Set(pick)
				a.duration.Set(a.tracks[pick].duration)
				a.position.Set(11 * time.Second)
			}
			a.playing.Set(true)
			a.bands = [9]float32{0.52, 0.88, 0.70, 0.46, 0.80, 0.66, 0.58, 0.38, 0.44}
			a.glow = 0.52
			a.wave.Drop(0.30, 0.70, 9.8, -0.62)
			for range 24 {
				a.wave.stepOnce()
			}
			a.wave.Drop(0.70, 0.78, 8.0, -0.50)
			for range 18 {
				a.wave.stepOnce()
			}
		})
		renderOne("beyond_albums_live", 1280, 800, 1, func(a *playerApp) {
			a.itunes = liveClient
			a.fetchITunesCatalogs()
			key := makeRemoteAlbumKey(1722083311)
			if idxs := a.albumTrackIndices(key, false); len(idxs) > 0 {
				a.currentIdx.Set(idxs[0])
				a.duration.Set(a.tracks[idxs[0]].duration)
			}
			a.activeAlbum.Set(key)
			a.albumFilter.Set("Beyond")
			a.showAlbums.Set(true)
		})
	}

	return true
}
