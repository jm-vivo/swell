package main

import (
	"log"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

// initAutomation registers the swell:// URL scheme for macOS Shortcuts, Focus
// automation, Raycast, Alfred, and shell scripts, plus graceful pause on OS
// suspend or screen lock so daily focus stats stay accurate and battery-friendly.
func initAutomation(app *playerApp) {
	if app.headless {
		return
	}
	post := func(fn func()) {
		if app.c != nil {
			app.c.Post(fn)
		} else {
			fn()
		}
	}

	if err := mygo.App.RegisterURLScheme("swell"); err != nil {
		log.Printf("swell: register url scheme failed: %v", err)
	}
	mygo.App.OnOpenURL(func(raw string) {
		post(func() {
			app.handleDeepLink(raw)
		})
	})

	mygo.Power.OnSuspend(func() {
		post(func() {
			if app.playing.Peek() {
				app.pause()
			}
			app.persistState()
		})
	})
	mygo.Power.OnLockScreen(func() {
		post(func() {
			if app.playing.Peek() {
				app.pause()
			}
			app.persistState()
		})
	})
	mygo.Power.OnResume(func() {
		post(func() {
			app.refreshLicenseState(time.Now())
		})
	})
	mygo.Power.OnUnlockScreen(func() {
		post(func() {
			app.refreshLicenseState(time.Now())
		})
	})
}

// handleDeepLink parses and executes a swell:// automation URI.
//
// Supported forms:
//   - swell://play | swell://pause | swell://toggle
//   - swell://scene/deep_work?timer=45&bed=rain&level=25&bed2=ember&level2=14&play=1
//   - swell://reset?rhythm=4-7-8
//   - swell://library?bed=rain&level=22&play=1
//   - swell://bed/rain?level=25
//   - swell://timer/45
//   - swell://zen
func (a *playerApp) handleDeepLink(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(u.Scheme, "swell") {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(u.Host))
	pathPart := strings.ToLower(strings.Trim(u.Path, "/"))
	q := u.Query()

	applyQuery := func() {
		if v := q.Get("timer"); v != "" {
			if m, err := strconv.Atoi(v); err == nil && (m == 0 || m == 25 || m == 45 || m == 60 || m == 90) {
				a.setFocusTimer(m)
			}
		}
		if b := strings.ToLower(q.Get("bed")); b != "" {
			if kind, ok := parseBedKind(b); ok {
				a.setBedKind(kind)
			}
		}
		if lv := q.Get("level"); lv != "" {
			if pct, err := strconv.ParseFloat(lv, 64); err == nil && !math.IsNaN(pct) && !math.IsInf(pct, 0) {
				if pct > 1 {
					pct /= 100.0
				}
				a.setBedLevel(pct)
			}
		}
		if b2 := strings.ToLower(q.Get("bed2")); b2 != "" {
			if kind, ok := parseBedKind(b2); ok {
				a.setBed2Kind(kind)
			}
		}
		if lv2 := q.Get("level2"); lv2 != "" {
			if pct, err := strconv.ParseFloat(lv2, 64); err == nil && !math.IsNaN(pct) && !math.IsInf(pct, 0) {
				if pct > 1 {
					pct /= 100.0
				}
				a.setBed2Level(pct)
			}
		}
		if th := themeID(strings.ToLower(q.Get("theme"))); th != "" {
			a.setTheme(th)
		}
		if p := q.Get("play"); p == "1" || strings.EqualFold(p, "true") {
			a.play()
		} else if p == "0" || strings.EqualFold(p, "false") {
			a.pause()
		}
	}

	switch host {
	case "play":
		a.play()
		applyQuery()
		return true
	case "pause":
		a.pause()
		return true
	case "toggle":
		a.togglePlay()
		return true
	case "zen":
		a.zenMode.Set(!a.zenMode.Peek())
		return true
	case "reset", "breathe":
		if r := q.Get("rhythm"); r != "" {
			a.setBreathRhythm(r)
		}
		a.enterResetMode()
		return true
	case "library":
		a.setCoreMode(modeLibrary)
		applyQuery()
		return true
	case "scene", "soundscape":
		idx := sceneIndexByID(pathPart)
		if idx < 0 {
			return false
		}
		a.selectSoundscape(idx, true)
		applyQuery()
		return true
	case "bed":
		if kind, ok := parseBedKind(pathPart); ok {
			a.setBedKind(kind)
			applyQuery()
			return true
		}
		return false
	case "timer":
		if m, err := strconv.Atoi(pathPart); err == nil && (m == 0 || m == 25 || m == 45 || m == 60 || m == 90) {
			a.setFocusTimer(m)
			applyQuery()
			return true
		}
		return false
	default:
		return false
	}
}

func sceneIndexByID(id string) int {
	id = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(id)), "-", "_")
	for i, sc := range soundscapes {
		if sc.id == id {
			return i
		}
	}
	return -1
}

func parseBedKind(s string) (bedKind, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, k := range allBedKinds {
		if string(k) == s {
			return k, true
		}
	}
	return bedOff, false
}
