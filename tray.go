package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"time"

	"github.com/egoist/mygo"
)

// swellTray manages Swell's native macOS Menu Bar / Windows System Tray icon,
// quick-action menu, and system-wide global shortcuts.
type swellTray struct {
	app  *playerApp
	tray *mygo.Tray

	playItem   *mygo.MenuItem
	statusItem *mygo.MenuItem
	todayItem  *mygo.MenuItem
	sceneItems [5]*mygo.MenuItem
	libItem    *mygo.MenuItem
	bedItems   map[bedKind]*mygo.MenuItem
	timerItems map[int]*mygo.MenuItem
}

// buildTrayTemplatePNG renders a crisp 32x32 Retina monochrome concentric ripple
// template PNG in pure Go so macOS/Windows/Linux tint it natively.
func buildTrayTemplatePNG() []byte {
	const sz = 32
	img := image.NewNRGBA(image.Rect(0, 0, sz, sz))
	cx, cy := float64(sz-1)/2.0, float64(sz-1)/2.0
	for y := range sz {
		for x := range sz {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			// Outer liquid ring (r=11.0, thickness ~2.2) + inner droplet dot (r=3.4).
			outer := clamp01(float32(1.0 - math.Abs(d-11.0)/1.35))
			inner := clamp01(float32(1.0 - max(0.0, d-3.0)/1.1))
			a := max(outer, inner)
			if a > 0.01 {
				img.SetNRGBA(x, y, color.NRGBA{R: 0, G: 0, B: 0, A: uint8(math.Round(float64(a) * 255))})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func initTrayAndShortcuts(app *playerApp) *swellTray {
	if app.headless {
		return nil
	}
	st := &swellTray{
		app:        app,
		bedItems:   map[bedKind]*mygo.MenuItem{},
		timerItems: map[int]*mygo.MenuItem{},
	}

	post := func(fn func()) {
		if app.c != nil {
			app.c.Post(fn)
		} else {
			fn()
		}
	}

	st.statusItem = &mygo.MenuItem{
		ID:       "status",
		Label:    "Swell · Deep Work",
		Disabled: true,
	}
	st.playItem = &mygo.MenuItem{
		ID:       "play_toggle",
		Label:    "Play",
		KeepOpen: true,
		Click:    func(*mygo.MenuItem, *mygo.Window) { post(app.togglePlay) },
	}

	sceneSub := make([]*mygo.MenuItem, 0, 6)
	for i, sc := range soundscapes {
		idx := i
		item := &mygo.MenuItem{
			ID:       "scene_" + sc.id,
			Label:    sc.nameEN,
			KeepOpen: !sc.isReset,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				post(func() { app.selectSoundscape(idx, true) })
			},
		}
		st.sceneItems[i] = item
		sceneSub = append(sceneSub, item)
	}
	st.libItem = &mygo.MenuItem{
		ID:       "mode_library",
		Label:    "Local Lossless Library",
		KeepOpen: true,
		Click:    func(*mygo.MenuItem, *mygo.Window) { post(func() { app.setCoreMode(modeLibrary) }) },
	}

	bedSub := make([]*mygo.MenuItem, 0, len(allBedKinds))
	for _, k := range allBedKinds {
		kind := k
		item := &mygo.MenuItem{
			ID:       "bed_" + string(kind),
			Label:    bedDisplayName(kind, false),
			KeepOpen: true,
			Click:    func(*mygo.MenuItem, *mygo.Window) { post(func() { app.setBedKind(kind) }) },
		}
		st.bedItems[kind] = item
		bedSub = append(bedSub, item)
	}

	timerMins := []int{0, 25, 45, 60, 90}
	timerSub := make([]*mygo.MenuItem, 0, len(timerMins))
	for _, m := range timerMins {
		mins := m
		lbl := "∞ Endless Flow"
		if mins > 0 {
			lbl = fmt.Sprintf("%d min Focus", mins)
		}
		item := &mygo.MenuItem{
			ID:       fmt.Sprintf("timer_%d", mins),
			Label:    lbl,
			KeepOpen: true,
			Click:    func(*mygo.MenuItem, *mygo.Window) { post(func() { app.setFocusTimer(mins) }) },
		}
		st.timerItems[mins] = item
		timerSub = append(timerSub, item)
	}

	st.todayItem = &mygo.MenuItem{
		ID:       "today_focus",
		Label:    "Today Focus: 0m",
		Disabled: true,
	}

	items := []*mygo.MenuItem{
		st.statusItem,
		st.playItem,
		mygo.Separator(),
	}
	items = append(items, sceneSub...)
	items = append(items,
		st.libItem,
		mygo.Separator(),
		&mygo.MenuItem{ID: "bed_menu", Label: "Ambient Bed", Submenu: bedSub},
		&mygo.MenuItem{ID: "timer_menu", Label: "Focus Timer", Submenu: timerSub},
		mygo.Separator(),
		st.todayItem,
		&mygo.MenuItem{
			ID:          "show_window",
			Label:       "Show / Focus Swell",
			Accelerator: "CmdOrCtrl+0",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if app.win != nil {
					app.win.Show()
					app.win.Focus()
				}
			},
		},
		&mygo.MenuItem{
			ID:    "license_open",
			Label: "Pro & Material Themes…",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if app.win != nil {
					app.win.Show()
					app.win.Focus()
				}
				post(func() {
					app.refreshLicenseState(app.now())
					app.showLicense.Set(true)
				})
			},
		},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:              "swell-menubar",
		Icon:            buildTrayTemplatePNG(),
		IconIsTemplate:  true,
		MonospacedTitle: true,
		ToolTip:         "Swell — Native Liquid-Glass Focus Soundscape",
		Menu:            mygo.NewMenu(items),
	})
	if err == nil {
		st.tray = tray
		st.sync()
	}

	// Register non-intrusive system-wide global hotkeys for IDE/Figma workflows.
	_ = mygo.GlobalShortcut.Register("Ctrl+Alt+Space", func() { post(app.togglePlay) })
	_ = mygo.GlobalShortcut.Register("Ctrl+Alt+R", func() {
		post(func() {
			if app.resetActive.Peek() {
				app.exitResetMode(false)
			} else {
				app.enterResetMode()
			}
		})
	})
	_ = mygo.GlobalShortcut.Register("Ctrl+Alt+S", func() {
		if app.win == nil {
			return
		}
		if app.win.IsVisible() {
			app.win.Hide()
		} else {
			app.win.Show()
			app.win.Focus()
		}
	})

	return st
}

func (st *swellTray) sync() {
	if st == nil || st.tray == nil || st.app == nil {
		return
	}
	a := st.app
	zh := a.isZH(false)
	playing := a.playing.Peek()
	mode := a.coreMode.Peek()
	scIdx := a.activeScene.Peek()
	bed := a.bedKind.Peek()

	if playing {
		if zh {
			st.playItem.SetLabel("暂停播放")
		} else {
			st.playItem.SetLabel("Pause")
		}
	} else {
		if zh {
			st.playItem.SetLabel("开始播放")
		} else {
			st.playItem.SetLabel("Play")
		}
	}

	// Menu bar compact title: show countdown minutes while actively focusing.
	if playing && a.resetActive.Peek() {
		st.tray.SetTitle(formatClock(a.resetRemaining.Peek()))
	} else if playing && mode == modeSoundscape && a.timerMin.Peek() > 0 {
		rem := a.timerRemaining.Peek()
		mins := max(1, int((rem+time.Minute-time.Second)/time.Minute))
		st.tray.SetTitle(fmt.Sprintf("%dm", mins))
	} else {
		st.tray.SetTitle("")
	}

	if mode == modeSoundscape && scIdx >= 0 && scIdx < len(soundscapes) {
		title := sceneDisplayName(soundscapes[scIdx], zh)
		if bed != bedOff && a.bedLevel.Peek() > 0.01 {
			st.statusItem.SetLabel(fmt.Sprintf("%s · %s %d%%", title, bedDisplayName(bed, zh), int(math.Round(a.bedLevel.Peek()*100))))
		} else {
			st.statusItem.SetLabel(title)
		}
	} else {
		tr := a.currentTrack(false)
		st.statusItem.SetLabel(tr.title)
	}

	for i, sc := range soundscapes {
		st.sceneItems[i].SetLabel(sceneDisplayName(sc, zh))
		st.sceneItems[i].SetChecked(mode == modeSoundscape && scIdx == i)
	}
	if zh {
		st.libItem.SetLabel("本地无损曲库")
	} else {
		st.libItem.SetLabel("Local Lossless Library")
	}
	st.libItem.SetChecked(mode == modeLibrary)

	for _, k := range allBedKinds {
		if it := st.bedItems[k]; it != nil {
			it.SetLabel(bedDisplayName(k, zh))
			it.SetChecked(bed == k)
		}
	}
	for m, it := range st.timerItems {
		it.SetChecked(a.timerMin.Peek() == m)
	}

	todayTxt := formatFocusDuration(a.todayFocusSeconds(false), zh)
	if zh {
		st.todayItem.SetLabel("今日专注：" + todayTxt)
	} else {
		st.todayItem.SetLabel("Today Focus: " + todayTxt)
	}
}

func (st *swellTray) close() {
	if st == nil {
		return
	}
	mygo.GlobalShortcut.UnregisterAll()
	if st.tray != nil {
		st.tray.Destroy()
		st.tray = nil
	}
}
