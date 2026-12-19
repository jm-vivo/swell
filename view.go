package main

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func rgba(r, g, b uint8, a float32) s.Color { return s.RGBA(r, g, b, a) }

var (
	colAmber       = s.Hex("#fdbc75")
	colObsidian    = s.Hex("#070707")
	colProgressFg  = s.Hex("#f4f2f2")
	colTrackBg     = rgba(255, 255, 255, 0.24)
	colWhite       = s.RGB(255, 255, 255)
	colWhite92     = rgba(255, 255, 255, 0.92)
	colWhite82     = rgba(255, 255, 255, 0.82)
	colWhite72     = rgba(255, 255, 255, 0.72)
	colWhite52     = rgba(255, 255, 255, 0.52)
	colDivider     = rgba(255, 255, 255, 0.20)
	colDotIdle     = s.Hex("#555555")
	colPlayGlyph   = s.Hex("#141414")
	colGlassShadow = rgba(0, 0, 0, 0.44)
	colSheetBg     = rgba(9, 10, 12, 0.84)

	glassTextShadow    = ui.TextShadow(0, 1, 10, colGlassShadow)
	obsidianTextShadow = ui.TextShadow(0, 1, 8, rgba(0, 0, 0, 0.85))

	stFill = s.Of(s.Width(s.Fill), s.Height(s.Fill))

	stStage = s.Of(
		stFill,
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Hex("#2d2f31")),
	)

	// Locked-center floating card (~56.3% W x ~81.7% H at 1280x800, aspect ~1.10).
	stCard = s.Of(
		s.Width(s.Percent(56.3)),
		s.MinWidth(660),
		s.MaxWidth(s.Percent(92)),
		s.MaxHeight(s.Percent(84)),
		s.AspectRatio(1.101),
		s.Radius(32),
		s.Direction(s.Horizontal),
		s.Align(s.Stretch),
		s.Overflow(s.Clip),
	)

	// Asymmetric ~39.2% / 60.8% split; bottom ~36% stays open for ripples.
	stLeftCol = s.Of(
		s.Width(s.Percent(39.2)),
		s.NoShrink(true),
		s.Padding(48, 28, 36, 30),
		s.Align(s.Stretch),
	)

	stRightCol = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Padding(40, 34, 34, 38),
		s.Align(s.Stretch),
	)

	stMainTimer = s.Of(
		s.FontSize(34),
		s.FontWeight(s.Semibold),
		s.TextColor(colAmber),
		s.LetterSpacing(-0.6),
		s.LineHeight(1.05),
		s.FontFeatures("tnum"),
		s.Cursor(s.CursorPointer),
		obsidianTextShadow,
	)

	stClockSmall = s.Of(
		s.FontSize(10.5),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite52),
		s.FontFeatures("tnum"),
		obsidianTextShadow,
	)

	stTransportSide = s.Of(
		s.Width(34),
		s.Height(34),
		s.Radius(17),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(colWhite92),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.08)), s.TextColor(colWhite)),
		s.Pressed(s.Scale(0.92)),
		s.FocusVisible(s.BorderWidth(1.5), s.BorderColor(colAmber)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
	)

	stPlayBtn = s.Of(
		s.Width(60),
		s.Height(60),
		s.Radius(30),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colWhite),
		s.TextColor(colPlayGlyph),
		s.Cursor(s.CursorPointer),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: rgba(0, 0, 0, 0.35)}),
		s.Hover(s.Scale(1.04)),
		s.Pressed(s.Scale(0.95)),
		s.FocusVisible(s.BorderWidth(2), s.BorderColor(colAmber)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Shadow: true}),
	)

	stVolTitle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite92),
		s.FontFeatures("tnum"),
		s.LineHeight(1.2),
		obsidianTextShadow,
	)

	stVolSub = s.Of(
		s.FontSize(10),
		s.TextColor(rgba(255, 255, 255, 0.58)),
		s.LineHeight(1.25),
		s.SingleLine(true),
		obsidianTextShadow,
	)

	stMuteBtn = s.Of(
		s.Width(22),
		s.Height(22),
		s.Radius(11),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(rgba(255, 255, 255, 0.84)),
		s.Background(rgba(7, 7, 7, 0.42)),
		s.Cursor(s.CursorPointer),
		s.Hover(s.TextColor(colWhite), s.Background(rgba(255, 255, 255, 0.08))),
		s.Pressed(s.Scale(0.9)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
	)

	stEyebrow = s.Of(
		s.FontSize(9.5),
		s.FontWeight(s.Semibold),
		s.LetterSpacing(1.4),
		s.TextColor(colWhite72),
		glassTextShadow,
	)

	stTrackTitle = s.Of(
		s.FontSize(34),
		s.FontWeight(s.Bold),
		s.LetterSpacing(-0.6),
		s.LineHeight(1.12),
		s.TextColor(colWhite),
		s.SingleLine(true),
		glassTextShadow,
	)

	stTrackSub = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite82),
		s.SingleLine(true),
		glassTextShadow,
	)

	stMetaText = s.Of(
		s.FontSize(11.5),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite82),
		s.SingleLine(true),
		s.FontFeatures("tnum"),
		glassTextShadow,
	)

	stQueueHeading = s.Of(
		s.FontSize(11.5),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite92),
		glassTextShadow,
	)

	stPillBase = s.Of(
		s.Padding(3, 8),
		s.Radius(999),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(4),
		s.FontSize(10),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite82),
		s.Background(rgba(12, 13, 15, 0.30)),
		s.BorderWidth(0.75),
		s.BorderColor(rgba(255, 255, 255, 0.16)),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.18)), s.TextColor(colWhite)),
		s.Pressed(s.Scale(0.95)),
		s.FocusVisible(s.BorderWidth(1.5), s.BorderColor(colAmber)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true, Colors: true, Pose: true}),
	)

	stPillActive = s.Of(
		stPillBase,
		s.TextColor(colAmber),
		s.BorderColor(colAmber.Alpha(0.48)),
		s.Background(rgba(12, 13, 15, 0.50)),
	)

	stAmberPill = s.Of(
		stPillBase,
		s.Padding(2, 7),
		s.FontSize(9.5),
		s.TextColor(colAmber),
		s.BorderColor(colAmber.Alpha(0.42)),
		s.Background(colAmber.Alpha(0.12)),
		s.Hover(s.Background(colAmber.Alpha(0.20)), s.TextColor(colAmber)),
	)

	stMutedObsidianPill = s.Of(
		stPillBase,
		s.Padding(2, 7),
		s.FontSize(9.5),
		s.TextColor(colWhite72),
		s.Background(rgba(255, 255, 255, 0.07)),
		s.BorderColor(rgba(255, 255, 255, 0.14)),
	)

	stIconPill = s.Of(
		s.Width(24),
		s.Height(24),
		s.Radius(12),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(colWhite82),
		s.Background(rgba(12, 13, 15, 0.30)),
		s.BorderWidth(0.75),
		s.BorderColor(rgba(255, 255, 255, 0.16)),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(12, 13, 15, 0.54)), s.BorderColor(colAmber.Alpha(0.45)), s.TextColor(colAmber)),
		s.Pressed(s.Scale(0.92)),
		s.FocusVisible(s.BorderWidth(1.5), s.BorderColor(colAmber)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}, Colors: true, Pose: true}),
	)

	stIconPillActive = s.Of(
		stIconPill,
		s.Background(rgba(12, 13, 15, 0.54)),
		s.BorderColor(colAmber.Alpha(0.50)),
		s.TextColor(colAmber),
	)

	stSegmentWrap = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(2),
		s.Radius(999),
		s.Background(rgba(12, 13, 15, 0.34)),
		s.BorderWidth(0.75),
		s.BorderColor(rgba(255, 255, 255, 0.16)),
	)

	stSegBtn = s.Of(
		s.Padding(2.5, 9),
		s.Radius(999),
		s.FontSize(10),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite72),
		s.Cursor(s.CursorPointer),
		s.Hover(s.TextColor(colWhite)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true}),
	)

	stSegBtnActive = s.Of(
		stSegBtn,
		s.Background(rgba(12, 13, 15, 0.58)),
		s.BorderWidth(0.75),
		s.BorderColor(colAmber.Alpha(0.48)),
		s.TextColor(colAmber),
	)

	stSceneRow = s.Of(
		s.Height(36),
		s.Padding(0, 7),
		s.Align(s.Center),
		s.Gap(10),
		s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.09))),
		s.Pressed(s.Background(rgba(255, 255, 255, 0.14))),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true}),
	)

	stSceneRowActive = s.Of(
		stSceneRow,
		s.Background(rgba(12, 13, 15, 0.28)),
	)

	stGlyphBox = s.Of(
		s.Width(22),
		s.Height(22),
		s.NoShrink(true),
		s.Radius(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(rgba(12, 13, 15, 0.38)),
		s.BorderWidth(0.75),
		s.BorderColor(rgba(255, 255, 255, 0.14)),
		s.TextColor(colWhite82),
	)

	stGlyphBoxActive = s.Of(
		stGlyphBox,
		s.BorderColor(colAmber.Alpha(0.45)),
		s.TextColor(colAmber),
	)

	stQueueRow = s.Of(
		s.Height(38),
		s.Padding(0, 6),
		s.Align(s.Center),
		s.Gap(10),
		s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.08))),
		s.Pressed(s.Background(rgba(255, 255, 255, 0.13))),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true}),
	)

	stQueueTitle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite),
		s.SingleLine(true),
		glassTextShadow,
	)

	stQueueDur = s.Of(
		s.FontSize(11.5),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite92),
		s.FontFeatures("tnum"),
		glassTextShadow,
	)

	stCoverWrap = s.Of(
		s.Width(24),
		s.Height(24),
		s.NoShrink(true),
		s.Radius(5),
		s.Overflow(s.Clip),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(rgba(20, 22, 24, 0.72)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: rgba(0, 0, 0, 0.30)}),
	)

	stAlbumRow = s.Of(
		s.Height(48),
		s.Padding(0, 8),
		s.Align(s.Center),
		s.Gap(10),
		s.Radius(9),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.10))),
		s.Pressed(s.Background(rgba(255, 255, 255, 0.16))),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true}),
	)

	stAlbumRowActive = s.Of(
		stAlbumRow,
		s.Background(rgba(12, 13, 15, 0.26)),
	)

	stAlbumCoverWrap = s.Of(
		s.Width(34),
		s.Height(34),
		s.NoShrink(true),
		s.Radius(7),
		s.Overflow(s.Clip),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(rgba(20, 22, 24, 0.76)),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: rgba(0, 0, 0, 0.36)}),
	)

	stAlbumTitle = s.Of(
		s.FontSize(12.5),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite),
		s.SingleLine(true),
		glassTextShadow,
	)

	stAlbumMeta = s.Of(
		s.FontSize(10.5),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite72),
		s.SingleLine(true),
		glassTextShadow,
	)

	stRemoveAlbumBtn = s.Of(
		s.Width(22),
		s.Height(22),
		s.Radius(11),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(colWhite72),
		s.Opacity(0),
		s.GroupHover(s.Opacity(0.85)),
		s.Hover(s.Background(rgba(255, 255, 255, 0.18)), s.TextColor(colWhite), s.Opacity(1)),
		s.Cursor(s.CursorPointer),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Opacity: true, Colors: true}),
	)

	stDropOverlay = s.Of(
		s.Position(s.Absolute),
		s.Insets(14),
		s.Radius(24),
		s.BorderWidth(1.5),
		s.BorderStyle(s.Dashed),
		s.BorderColor(colAmber.Alpha(0.75)),
		s.Background(rgba(7, 7, 7, 0.62)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.ZIndex(30),
	)

	stLicenseOverlay = s.Of(
		s.Position(s.Absolute),
		s.Insets(22),
		s.Radius(24),
		s.Background(colSheetBg),
		s.BorderWidth(1),
		s.BorderColor(rgba(255, 255, 255, 0.16)),
		s.Padding(22, 26),
		s.Justify(s.SpaceBetween),
		s.Gap(10),
		s.ZIndex(25),
	)

	stPreviewRibbon = s.Of(
		s.Position(s.Absolute),
		s.Bottom(16),
		s.Left(48),
		s.Right(48),
		s.Height(34),
		s.Radius(999),
		s.Padding(0, 14),
		s.Background(rgba(10, 11, 13, 0.80)),
		s.BorderWidth(0.9),
		s.BorderColor(colAmber.Alpha(0.48)),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(10),
		s.ZIndex(18),
	)

	stAmberCTA = s.Of(
		s.Padding(4, 11),
		s.Radius(999),
		s.Background(colAmber),
		s.TextColor(colPlayGlyph),
		s.FontSize(10.5),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Scale(1.03)),
		s.Pressed(s.Scale(0.96)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
	)

	stProBadge = s.Of(
		s.Padding(1, 6),
		s.Radius(999),
		s.FontSize(9),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite72),
		s.Background(rgba(12, 13, 15, 0.30)),
		s.BorderWidth(0.75),
		s.BorderColor(rgba(255, 255, 255, 0.22)),
	)
)

var scrollFadeMask = ui.LinearGradient{
	Angle: 180,
	From:  s.RGB(0, 0, 0),
	To:    s.Transparent,
	Start: 0.84,
	End:   1.0,
}

func (a *playerApp) view() {
	a.attachUIContext(ui.Current())
	a.startLicenseWatchdog()
	a.hydrateStartupLibrary()

	// Complete keyboard shortcut matrix (Phase 3 Spec Section 5.3).
	ui.Shortcut(0, ui.KeySpace, a.togglePlay)
	ui.Shortcut(ui.Cmd, ui.Key1, func() { a.selectSoundscape(0, true) })
	ui.Shortcut(ui.Cmd, ui.Key2, func() { a.selectSoundscape(1, true) })
	ui.Shortcut(ui.Cmd, ui.Key3, func() { a.selectSoundscape(2, true) })
	ui.Shortcut(ui.Cmd, ui.Key4, func() { a.selectSoundscape(3, true) })
	ui.Shortcut(ui.Cmd, ui.Key5, func() { a.enterResetMode() })
	ui.Shortcut(ui.Cmd, ui.KeyL, func() {
		if a.coreMode.Peek() == modeSoundscape {
			a.setCoreMode(modeLibrary)
		} else {
			a.setCoreMode(modeSoundscape)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyT, func() {
		if a.coreMode.Peek() != modeSoundscape {
			a.setCoreMode(modeSoundscape)
		}
		if a.rightSub.Peek() == subViewSculpt {
			a.rightSub.Set(subViewMain)
		} else {
			a.rightSub.Set(subViewSculpt)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyB, a.toggleBedQuick)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { a.zenMode.Set(!a.zenMode.Peek()) })
	ui.Shortcut(ui.Cmd, ui.KeyO, a.openFilesDialog)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyO, a.openFolderDialog)
	ui.Shortcut(0, ui.KeyM, a.toggleMute)
	ui.Shortcut(0, ui.KeyLeft, func() { a.seekTo(a.position.Peek() - 10*time.Second) })
	ui.Shortcut(0, ui.KeyRight, func() { a.seekTo(a.position.Peek() + 10*time.Second) })
	ui.Shortcut(ui.Cmd, ui.KeyLeft, func() { a.prevAction(a.playing.Peek()) })
	ui.Shortcut(ui.Cmd, ui.KeyRight, func() { a.nextAction(a.playing.Peek()) })
	ui.Shortcut(0, ui.KeyUp, func() { a.setVolume(a.volume.Peek() + 0.05) })
	ui.Shortcut(0, ui.KeyDown, func() { a.setVolume(a.volume.Peek() - 0.05) })
	ui.Shortcut(0, ui.KeyEscape, func() {
		switch {
		case a.showLicense.Peek():
			a.showLicense.Set(false)
		case a.resetActive.Peek():
			a.exitResetMode(false)
		case a.zenMode.Peek():
			a.zenMode.Set(false)
		case a.timerPickerOpen.Peek():
			a.timerPickerOpen.Set(false)
		case a.rightSub.Peek() != subViewMain:
			a.rightSub.Set(subViewMain)
		}
	})

	a.root = ui.Box().
		Style(stStage).
		Draw(a.drawStage).
		OnPointerMove(a.onPointerMove).
		OnHover(a.onWindowHover).
		OnFileDragOver(func(over bool) { a.dropHover.Set(over) }).
		OnFileDrop(func(files []string) {
			a.dropHover.Set(false)
			a.enqueueOpenFiles(files)
		}).
		Children(func() {
			// Invisible top title-bar drag strip above the floating card.
			ui.Box().
				Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(48), s.ZIndex(10)).
				DragWindow()

			// L3 floating crisp UI overlay strictly over the L2 Metal/OpenGL glass card.
			a.cardEl = ui.Box().
				Group().
				Style(stCard).
				OnPointer(a.onCardPress).
				Children(func() {
					ui.Dynamic(func() {
						switch {
						case a.showLicense.Get():
							// Keep underlying text hidden while license/theme sheet is open so only
							// the live liquid-glass shader & ripples show cleanly behind the sheet.
						case a.resetActive.Get():
							a.buildResetSanctuary()
						default:
							a.buildLeftColumn()
							a.buildRightColumn()
						}
					})

					// S7a Zen Presentation Mode Exit Pill (quiet top-right).
					ui.Show(func() bool { return a.zenMode.Get() && !a.resetActive.Get() }, func() {
						ui.Box().
							Role(ui.RoleButton).
							Label("Exit Zen Mode").
							Focusable().
							Style(stPillBase, s.Position(s.Absolute), s.Top(22), s.Right(24), s.ZIndex(16)).
							OnClick(func() { a.zenMode.Set(false) }).
							Children(func() {
								ui.Text(func() string { return a.tr(true).btnZenExit }).Style(s.FontSize(10), s.FontWeight(s.Medium))
							})
					})

					// Contextual 3-min Non-Blocking Pro Preview Ribbon (zero dark patterns).
					ui.Show(func() bool {
						return a.previewFeature.Get() != "" && !a.showLicense.Get() && !a.resetActive.Get() && !a.zenMode.Get()
					}, func() {
						ui.Row().Style(stPreviewRibbon).Children(func() {
							ui.Text(func() string {
								feat := a.previewFeature.Get()
								rem := formatClock(a.previewRemaining.Get())
								if a.isZH(true) {
									return fmt.Sprintf("正在无阻断试听 %s · 剩余 %s", feat, rem)
								}
								return fmt.Sprintf("Previewing %s · %s left", feat, rem)
							}).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(colWhite92), s.FontFeatures("tnum"))
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Show(func() bool { return a.trialEligible.Get() }, func() {
									ui.Box().
										Role(ui.RoleButton).
										Label("Start 7-Day Trial").
										Focusable().
										Style(stPillBase, s.Padding(3, 9)).
										OnClick(func() { a.startSevenDayTrial() }).
										Children(func() {
											ui.Text(func() string { return a.tr(true).btnStartTrial }).Style(s.FontSize(9.5), s.FontWeight(s.Medium))
										})
								})
								ui.Box().
									Role(ui.RoleButton).
									Label("Unlock Pro").
									Focusable().
									Style(stAmberCTA).
									OnClick(func() {
										a.refreshLicenseState(a.now())
										a.showLicense.Set(true)
									}).
									Children(func() {
										ui.Text(func() string { return a.tr(true).btnUnlockPro }).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colPlayGlyph))
									})
							})
						})
					})

					// S6 Transparent Licensing & Material Theme Sheet.
					ui.Show(a.showLicense, func() {
						a.buildLicenseOverlay()
					})

					// File Drag-and-Drop Glass Overlay.
					ui.Show(a.dropHover, func() {
						ui.Column().Style(stDropOverlay, s.Gap(6)).IgnoreInput(true).Children(func() {
							ui.Text(func() string { return a.tr(true).dropTitle }).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(colWhite))
							ui.Text(func() string { return a.tr(true).dropSub }).Style(s.FontSize(11), s.TextColor(colWhite72), s.LetterSpacing(0.5))
						})
					})
				})
		})

	a.loop = ui.OnFrame(a.tick)
}

// ---------- Left Obsidian Column (39.2%) ----------

func (a *playerApp) buildLeftColumn() {
	ui.Column().Style(stLeftCol).Children(func() {
		// 1. Top row: 9-dot amber FFT + inline Focus Timer capsule (hidden in Zen mode / Library mode).
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(0, 0, 8, 0)).Children(func() {
			a.dotsEl = ui.Box().
				Style(s.Height(14), s.Width(86)).
				Draw(a.drawDots)
			ui.Spacer()
			ui.Show(func() bool { return !a.zenMode.Get() && a.coreMode.Get() == modeSoundscape }, func() {
				ui.Box().
					Role(ui.RoleButton).
					Label("Focus timer").
					Focusable().
					Style(s.Dynamic(func() s.Attr {
						if a.timerMin.Get() > 0 {
							return stAmberPill
						}
						return stMutedObsidianPill
					})).
					OnClick(func() { a.timerPickerOpen.Set(!a.timerPickerOpen.Peek()) }).
					Children(func() {
						ui.Show(func() bool { return a.timerMin.Get() > 0 }, func() {
							ui.Box().Style(s.Width(5), s.Height(5), s.Radius(2.5), s.Background(colAmber))
						})
						ui.Text(func() string {
							m := a.timerMin.Get()
							if m <= 0 {
								return "∞ Flow"
							}
							return fmt.Sprintf("%dm", m)
						}).Style(s.FontSize(9.5), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
					})
			})
		})

		// Inline expandable timer preset pills (zero extra popups).
		ui.Show(func() bool {
			return !a.zenMode.Get() && a.coreMode.Get() == modeSoundscape && a.timerPickerOpen.Get()
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Margin(0, 0, 8, 0)).Children(func() {
				for _, m := range []int{0, 25, 45, 60, 90} {
					mins := m
					lbl := "∞"
					if mins > 0 {
						lbl = fmt.Sprintf("%dm", mins)
					}
					ui.Box().
						Role(ui.RoleButton).
						Label("Timer " + lbl).
						Focusable().
						Style(s.Dynamic(func() s.Attr {
							if a.timerMin.Get() == mins {
								return stAmberPill
							}
							return stMutedObsidianPill
						})).
						OnClick(func() { a.setFocusTimer(mins) }).
						Children(func() {
							ui.Text(lbl).Style(s.FontSize(9.5), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
						})
				}
			})
		})

		// 2. Main warm amber-gold clock (sole accent color on card).
		ui.Box().
			Role(ui.RoleButton).
			Label("Clock display").
			OnClick(func() {
				if a.coreMode.Peek() == modeSoundscape && !a.zenMode.Peek() {
					a.timerPickerOpen.Set(!a.timerPickerOpen.Peek())
				}
			}).
			Children(func() {
				ui.Text(func() string {
					if a.coreMode.Get() == modeSoundscape {
						if a.timerMin.Get() > 0 {
							return formatClock(a.timerRemaining.Get())
						}
						return formatClock(a.flowElapsed.Get())
					}
					return formatClock(a.position.Get())
				}).Style(stMainTimer)
			})

		// In Zen Presentation Mode, hide everything below the amber clock so obsidian ripples shine.
		ui.Show(func() bool { return !a.zenMode.Get() }, func() {
			// 3. Thin progress / focus rail.
			a.progEl = ui.Box().
				Role(ui.RoleSlider).
				Label("Playback position").
				Focusable().
				Style(s.Height(18), s.Width(s.Fill), s.Margin(14, 0, 2, 0), s.Cursor(s.CursorPointer)).
				OnHover(func(in bool) {
					a.hoverProg = in
					a.progEl.Repaint()
				}).
				OnPointer(a.onProgressPointer).
				Draw(a.drawProgress)

			// Left/right clock captions (in Soundscape mode right caption clicks straight to Local Stats).
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					if a.coreMode.Get() == modeSoundscape {
						sc := soundscapes[min(a.activeScene.Get(), len(soundscapes)-1)]
						name := sceneDisplayName(sc, a.isZH(true))
						if m := a.timerMin.Get(); m > 0 {
							return fmt.Sprintf("%s · %dm", name, m)
						}
						return name + " · ∞"
					}
					return formatClock(a.position.Get())
				}).Style(stClockSmall)
				ui.Spacer()
				ui.Box().
					Role(ui.RoleButton).
					Label("Focus summary trigger").
					Style(s.Cursor(s.CursorPointer)).
					OnClick(func() {
						if a.coreMode.Peek() == modeSoundscape {
							if a.rightSub.Peek() == subViewStats {
								a.rightSub.Set(subViewMain)
							} else {
								a.rightSub.Set(subViewStats)
							}
						}
					}).
					Children(func() {
						ui.Text(func() string {
							if a.coreMode.Get() == modeSoundscape {
								zh := a.isZH(true)
								durTxt := formatFocusDuration(a.todayFocusSeconds(true), zh)
								if zh {
									return "今日 " + durTxt
								}
								return "Today " + durTxt
							}
							rem := a.duration.Get() - a.position.Get()
							if rem < 0 {
								rem = 0
							}
							return "-" + formatClock(rem)
						}).Style(stClockSmall)
					})
			})

			// 4. Transport trio: previous, pure-white circular play/pause, next.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(24), s.Margin(24, 0, 32, 0)).Children(func() {
				ui.Box().
					Role(ui.RoleButton).
					Label("Previous").
					Focusable().
					Style(stTransportSide).
					OnClick(func() { a.prevAction(a.playing.Peek()) }).
					Children(func() {
						ui.Icon(iconRewind).Style(s.Width(17), s.Height(17))
					})

				ui.Box().
					Role(ui.RoleButton).
					Label(func() string {
						if a.playing.Get() {
							return "Pause"
						}
						return "Play"
					}).
					Focusable().
					Style(stPlayBtn).
					OnClick(a.togglePlay).
					Children(func() {
						ui.Dynamic(func() {
							if a.playing.Get() {
								ui.Icon(iconPause).Style(s.Width(20), s.Height(20))
							} else {
								ui.Icon(iconPlay).Style(s.Width(20), s.Height(20), s.X(1.5))
							}
						})
					})

				ui.Box().
					Role(ui.RoleButton).
					Label("Next").
					Focusable().
					Style(stTransportSide).
					OnClick(func() { a.nextAction(a.playing.Peek()) }).
					Children(func() {
						ui.Icon(iconForward).Style(s.Width(17), s.Height(17))
					})
			})

			// 5. Volume cluster + quick Ambient Bed toggle pill (works across BOTH core modes!).
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
				ui.Box().
					Role(ui.RoleButton).
					Label("Toggle mute").
					Focusable().
					Style(stMuteBtn, s.Margin(1, 0, 0, -3)).
					OnClick(a.toggleMute).
					Children(func() {
						ui.Icon(func() *ui.SVG {
							if a.muted.Get() || a.volume.Get() <= 0.001 {
								return iconVolumeMute
							}
							return iconVolume
						}).Style(s.Width(15), s.Height(15))
					})

				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text(func() string {
							pct := 0
							if !a.muted.Get() {
								pct = int(math.Round(a.volume.Get() * 100))
							}
							return a.volumeLabel(pct, true)
						}).Style(stVolTitle)
						ui.Spacer()
						ui.Box().
							Role(ui.RoleButton).
							Label("Quick ambient bed").
							Focusable().
							Style(s.Dynamic(func() s.Attr {
								if a.bedKind.Get() != bedOff && a.bedLevel.Get() > 0.01 {
									return stAmberPill
								}
								return stMutedObsidianPill
							})).
							OnClick(a.toggleBedQuick).
							Children(func() {
								ui.Text(func() string {
									k := a.bedKind.Get()
									lvl := int(math.Round(a.bedLevel.Get() * 100))
									if k == bedOff || lvl <= 0 {
										return a.tr(true).bedAdd
									}
									return fmt.Sprintf("+ %s %d%%", bedDisplayName(k, a.isZH(true)), lvl)
								}).Style(s.FontSize(9), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
							})
					})

					ui.Text(func() string { return a.tr(true).volSub }).Style(stVolSub, s.Margin(3, 0, 10, 0))

					a.volEl = ui.Box().
						Role(ui.RoleSlider).
						Label("Volume").
						Focusable().
						Style(s.Height(18), s.Width(s.Fill), s.Cursor(s.CursorPointer)).
						OnHover(func(in bool) {
							a.hoverVol = in
							a.volEl.Repaint()
						}).
						OnPointer(a.onVolumePointer).
						Draw(a.drawVolume)
				})
			})
		})

		// Sacred bottom breathing room (~36%) for obsidian specular ripples.
		ui.Spacer()
	})
}

// ---------- Right Clear Glass Column (60.8%) ----------

func (a *playerApp) buildRightColumn() {
	ui.Column().Style(stRightCol).Children(func() {
		// Top bar: Eyebrow + Dual-Core Segmented Pill [Soundscapes | Library] + quiet action icons.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(func() string {
				st := a.tr(true)
				if a.coreMode.Get() == modeSoundscape {
					return st.eyebrowSoundscape
				}
				return st.eyebrowLibrary
			}).Style(stEyebrow)

			ui.Spacer()

			ui.Show(func() bool { return !a.zenMode.Get() }, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
					// Dual-core mode switcher
					ui.Row().Style(stSegmentWrap).Children(func() {
						ui.Box().
							Role(ui.RoleButton).
							Label("Soundscapes mode").
							Focusable().
							Style(s.Dynamic(func() s.Attr {
								if a.coreMode.Get() == modeSoundscape {
									return stSegBtnActive
								}
								return stSegBtn
							})).
							OnClick(func() { a.setCoreMode(modeSoundscape) }).
							Children(func() {
								ui.Text(func() string { return a.tr(true).segSoundscapes }).Style(s.FontSize(10), s.FontWeight(s.Medium))
							})
						ui.Box().
							Role(ui.RoleButton).
							Label("Library mode").
							Focusable().
							Style(s.Dynamic(func() s.Attr {
								if a.coreMode.Get() == modeLibrary {
									return stSegBtnActive
								}
								return stSegBtn
							})).
							OnClick(func() { a.setCoreMode(modeLibrary) }).
							Children(func() {
								ui.Text(func() string { return a.tr(true).segLibrary }).Style(s.FontSize(10), s.FontWeight(s.Medium))
							})
					})

					// Reset 3m breathe icon
					ui.Box().
						Role(ui.RoleButton).
						Label("Reset breathe").
						Focusable().
						Style(stIconPill).
						OnClick(a.enterResetMode).
						Children(func() {
							ui.Icon(iconBreathe).Style(s.Width(12), s.Height(12))
						})

					// Zen desk presentation icon
					ui.Box().
						Role(ui.RoleButton).
						Label("Zen mode").
						Focusable().
						Style(stIconPill).
						OnClick(func() { a.zenMode.Set(true) }).
						Children(func() {
							ui.Icon(iconZenEye).Style(s.Width(12), s.Height(12))
						})

					// Pro / Themes / License icon
					ui.Box().
						Role(ui.RoleButton).
						Label("Pro and themes").
						Focusable().
						Style(s.Dynamic(func() s.Attr {
							if a.showLicense.Get() {
								return stIconPillActive
							}
							return stIconPill
						})).
						OnClick(func() {
							next := !a.showLicense.Peek()
							if next {
								a.refreshLicenseState(a.now())
							}
							a.showLicense.Set(next)
						}).
						Children(func() {
							ui.Icon(iconSpark).Style(s.Width(12), s.Height(12))
						})

					// Compact EN/中 toggle
					ui.Box().
						Role(ui.RoleButton).
						Label("Switch language").
						Focusable().
						Style(stPillBase, s.Padding(3, 6.5)).
						OnClick(a.toggleLocale).
						Children(func() {
							ui.Text(func() string {
								if a.isZH(true) {
									return "EN"
								}
								return "中"
							}).Style(s.FontSize(9.5), s.FontWeight(s.Semibold))
						})
				})
			})
		})

		// Hero Title & Subtitle.
		ui.Text(func() string {
			if a.coreMode.Get() == modeSoundscape {
				sc := soundscapes[min(a.activeScene.Get(), len(soundscapes)-1)]
				return sceneDisplayName(sc, a.isZH(true))
			}
			return a.currentTrack(true).title
		}).Style(stTrackTitle, s.Margin(8, 0, 0, 0))

		ui.Text(func() string {
			if a.coreMode.Get() == modeSoundscape {
				sc := soundscapes[min(a.activeScene.Get(), len(soundscapes)-1)]
				return sceneDisplaySub(sc, a.isZH(true))
			}
			return a.currentTrack(true).subtitle()
		}).Style(stTrackSub, s.Margin(4, 0, 0, 0))

		// In Zen Presentation Mode, stop right after subtitle so 75%+ is pure living glass.
		ui.Show(func() bool { return !a.zenMode.Get() }, func() {
			// Two crisp interactive metadata rows (matching original Swell typography).
			ui.Column().Style(s.Gap(6), s.Margin(14, 0, 0, 0)).Children(func() {
				// Row 1: Output device + live Ambient Bed summary (clickable -> opens Sculpt & Bed).
				ui.Row().
					Role(ui.RoleButton).
					Label("Ambient bed status").
					Style(s.Align(s.Center), s.Gap(7), s.Cursor(s.CursorPointer)).
					OnClick(func() {
						if a.coreMode.Peek() == modeSoundscape {
							a.rightSub.Set(subViewSculpt)
						} else {
							a.toggleBedQuick()
						}
					}).
					Children(func() {
						ui.Icon(iconSpeaker).Style(s.Width(12.5), s.Height(12.5), s.TextColor(colWhite82))
						ui.Text("Den speakers ·").Style(stMetaText)
						ui.Icon(iconRain).Style(s.Width(12), s.Height(12), s.TextColor(colAmber))
						ui.Text(func() string {
							k := a.bedKind.Get()
							lvl := int(math.Round(a.bedLevel.Get() * 100))
							zh := a.isZH(true)
							if k == bedOff || lvl <= 0 {
								return a.tr(true).bedOff
							}
							txt := fmt.Sprintf("%s %d%%", bedDisplayName(k, zh), lvl)
							if k2 := a.bed2Kind.Get(); k2 != bedOff && a.bed2Level.Get() > 0.01 {
								txt += fmt.Sprintf(" + %s", bedDisplayName(k2, zh))
							}
							if a.coreMode.Get() == modeLibrary {
								txt += " · " + a.tr(true).bedContinuous
							}
							return txt
						}).Style(stMetaText, s.TextColor(colAmber))
					})

				// Row 2: Mode 1 -> 3D Sculpt summary (clickable -> Sculpt); Mode 2 -> Lossless quality.
				ui.Row().
					Role(ui.RoleButton).
					Label("Audio parameters").
					Style(s.Align(s.Center), s.Gap(7), s.Cursor(s.CursorPointer)).
					OnClick(func() {
						if a.coreMode.Peek() == modeSoundscape {
							if a.rightSub.Peek() == subViewSculpt {
								a.rightSub.Set(subViewMain)
							} else {
								a.rightSub.Set(subViewSculpt)
							}
						}
					}).
					Children(func() {
						ui.Icon(iconHiRes).Style(s.Width(12.5), s.Height(12.5), s.TextColor(colWhite82))
						ui.Text(func() string {
							if a.coreMode.Get() == modeSoundscape {
								st := a.tr(true)
								return fmt.Sprintf("%s %d%% · %s %d%% · %s %d%% ›",
									st.lblDensity, int(math.Round(a.sculptDensity.Get()*100)),
									st.lblWarmth, int(math.Round(a.sculptWarmth.Get()*100)),
									st.lblPulse, int(math.Round(a.sculptPulse.Get()*100)),
								)
							}
							return a.currentTrack(true).quality
						}).Style(stMetaText)
					})
			})

			// Lower-right dynamic stage strictly capped to protect bottom ~36% basalt & ripples.
			ui.Dynamic(func() {
				sub := a.rightSub.Get()
				mode := a.coreMode.Get()
				switch {
				case sub == subViewStats:
					a.buildStatsSection()
				case mode == modeSoundscape && sub == subViewSculpt:
					a.buildSculptBedSection()
				case mode == modeSoundscape:
					a.buildSoundscapesSection()
				case sub == subViewAlbums:
					a.buildAlbumsSection()
				default:
					a.buildLocalQueueSection()
				}
			})
		})

		// Open lower pane reserved for the refracted black basalt stone & ripples.
		ui.Spacer()
	})
}

// ---------- S1: 5 Endless Soundscapes List ----------

func (a *playerApp) buildSoundscapesSection() {
	ui.Column().Style(s.Width(s.Fill), s.Margin(18, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(0, 0, 6, 0), s.Gap(6)).Children(func() {
			ui.Text(func() string { return a.tr(true).secSoundscapes }).Style(stQueueHeading)
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("Open sculpt").
				Focusable().
				Style(stPillBase).
				OnClick(func() { a.rightSub.Set(subViewSculpt) }).
				Children(func() {
					ui.Icon(iconSliders).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnSculpt }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Open stats").
				Focusable().
				Style(stPillBase).
				OnClick(func() { a.rightSub.Set(subViewStats) }).
				Children(func() {
					ui.Icon(iconChart).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnStats }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
		})

		ui.Dynamic(func() {
			cur := a.activeScene.Get()
			zh := a.isZH(true)
			hasPro := a.hasProAccess(true)
			ui.Column().Style(s.Width(s.Fill), s.MaxHeight(192)).Children(func() {
				for i, sc := range soundscapes {
					idx := i
					spec := sc
					isAct := cur == idx
					rowSt := stSceneRow
					glyphSt := stGlyphBox
					if isAct {
						rowSt = stSceneRowActive
						glyphSt = stGlyphBoxActive
					}
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Row().
							Role(ui.RoleButton).
							Label("Soundscape " + spec.nameEN).
							Focusable().
							Style(rowSt).
							OnClick(func() { a.selectSoundscape(idx, true) }).
							Children(func() {
								ui.Box().Style(glyphSt).Children(func() {
									if spec.isReset {
										ui.Icon(iconBreathe).Style(s.Width(12), s.Height(12))
									} else {
										ui.Icon(iconWave).Style(s.Width(12), s.Height(12))
									}
								})
								ui.Text(sceneDisplayName(spec, zh)).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(colWhite), s.NoShrink(true), glassTextShadow)
								ui.Text(sceneDisplayDesc(spec, zh)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(10.5), s.TextColor(colWhite72), s.SingleLine(true), glassTextShadow)
								if spec.pro && !hasPro {
									ui.Box().Style(stProBadge).Children(func() {
										ui.Text("Pro").Style(s.FontSize(9), s.FontWeight(s.Semibold), s.TextColor(colWhite72))
									})
								}
								if isAct {
									ui.Box().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3), s.Background(colAmber))
								}
							})
						if idx < len(soundscapes)-1 {
							ui.Box().Style(s.Height(0.75), s.Margin(0, 6, 0, 6), s.Background(colDivider))
						}
					})
				}
			})
		})
	})
}

// ---------- S2: Inline 3D Sculpt & Ambient Bed Studio ----------

func (a *playerApp) buildSculptBedSection() {
	ui.Column().Style(s.Width(s.Fill), s.Margin(18, 0, 0, 0), s.Gap(8)).Children(func() {
		// Section header with Back to Scenes, Save Preset, Export & Reset Defaults.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5)).Children(func() {
			ui.Box().
				Role(ui.RoleButton).
				Label("Back to soundscapes").
				Focusable().
				Style(stPillBase, s.Padding(3, 8, 3, 6)).
				OnClick(func() { a.rightSub.Set(subViewMain) }).
				Children(func() {
					ui.Icon(iconBack).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnBackScenes }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Text(func() string { return a.tr(true).secSculpt }).Style(stQueueHeading)
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("Save preset").
				Focusable().
				Style(stPillBase).
				OnClick(func() { a.saveCurrentPreset("") }).
				Children(func() {
					ui.Text(func() string { return a.tr(true).btnSavePreset }).Style(s.FontSize(9.5), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Export preset").
				Focusable().
				Style(stPillBase).
				OnClick(a.exportPresetDialog).
				Children(func() {
					ui.Text(func() string { return a.tr(true).btnExportPreset }).Style(s.FontSize(9.5), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Reset sculpt defaults").
				Focusable().
				Style(stPillBase).
				OnClick(a.resetSculptDefaults).
				Children(func() {
					ui.Text(func() string { return a.tr(true).btnResetDefaults }).Style(s.FontSize(9.5), s.FontWeight(s.Medium))
				})
		})

		// 3D Sculpt Sliders: Density, Warmth, Pulse.
		a.buildLabeledSliderRow("Density", &a.densEl,
			func() string { return a.tr(true).lblDensity },
			func() float64 { return a.sculptDensity.Get() },
			func() float64 { return a.sculptDensity.Peek() },
			func(v float64) { a.setSculpt(v, a.sculptWarmth.Peek(), a.sculptPulse.Peek()) },
			false,
		)
		a.buildLabeledSliderRow("Warmth", &a.warmEl,
			func() string { return a.tr(true).lblWarmth },
			func() float64 { return a.sculptWarmth.Get() },
			func() float64 { return a.sculptWarmth.Peek() },
			func(v float64) { a.setSculpt(a.sculptDensity.Peek(), v, a.sculptPulse.Peek()) },
			false,
		)
		a.buildLabeledSliderRow("Pulse", &a.pulseEl,
			func() string { return a.tr(true).lblPulse },
			func() float64 { return a.sculptPulse.Get() },
			func() float64 { return a.sculptPulse.Peek() },
			func(v float64) { a.setSculpt(a.sculptDensity.Peek(), a.sculptWarmth.Peek(), v) },
			false,
		)

		// Ambient Bed 7-texture chip selector.
		ui.Dynamic(func() {
			curBed := a.bedKind.Get()
			zh := a.isZH(true)
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Margin(4, 0, 2, 0)).Children(func() {
				for _, k := range allBedKinds {
					kind := k
					st := stPillBase
					if curBed == kind {
						st = stPillActive
					}
					ui.Box().
						Role(ui.RoleButton).
						Label("Bed "+string(kind)).
						Focusable().
						Style(st, s.Padding(2.5, 7)).
						OnClick(func() { a.setBedKind(kind) }).
						Children(func() {
							ui.Text(bedDisplayName(kind, zh)).Style(s.FontSize(9.5), s.FontWeight(s.Medium))
						})
				}
			})
		})

		// Bed Level & Tone sliders + compact Dual-Layer Secondary Bed & Saved Presets row.
		a.buildLabeledSliderRow("Bed level", &a.bedLvlEl,
			func() string { return a.tr(true).lblBedLevel },
			func() float64 { return a.bedLevel.Get() },
			func() float64 { return a.bedLevel.Peek() },
			a.setBedLevel,
			true,
		)
		a.buildLabeledSliderRow("Bed tone", &a.bedToneEl,
			func() string { return a.tr(true).lblBedTone },
			func() float64 { return a.bedTone.Get() },
			func() float64 { return a.bedTone.Peek() },
			a.setBedTone,
			false,
		)

		ui.Dynamic(func() {
			a.presetsRev.Get()
			k2 := a.bed2Kind.Get()
			lvl2 := a.bed2Level.Get()
			zh := a.isZH(true)
			st := a.tr(true)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.Margin(2, 0, 0, 0)).Children(func() {
				pillSt := stPillBase
				lbl := st.lblBed2
				if k2 != bedOff {
					pillSt = stPillActive
					lbl = fmt.Sprintf("+ %s %d%%", bedDisplayName(k2, zh), int(math.Round(lvl2*100)))
				}
				ui.Box().
					Role(ui.RoleButton).
					Label("Cycle secondary bed").
					Focusable().
					Style(pillSt, s.Padding(2, 7)).
					OnClick(a.cycleSecondaryBed).
					Children(func() {
						ui.Text(lbl).Style(s.FontSize(9.5), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
					})
				for _, p := range a.presets {
					preset := p
					ui.Box().
						Role(ui.RoleButton).
						Label("Preset "+preset.Name).
						Focusable().
						Style(stPillBase, s.Padding(2, 7)).
						OnClick(func() { a.applyPreset(preset) }).
						Children(func() {
							ui.Text(preset.Name).Style(s.FontSize(9.5), s.FontWeight(s.Medium), s.SingleLine(true))
						})
				}
			})
		})
	})
}

func (a *playerApp) buildLabeledSliderRow(
	id string,
	slot *ui.Element,
	labelFn func() string,
	valTracked func() float64,
	valPeek func() float64,
	onSet func(float64),
	amber bool,
) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Height(20)).Children(func() {
		lblCol := colWhite82
		if amber {
			lblCol = colAmber
		}
		ui.Text(labelFn).Style(s.Width(68), s.NoShrink(true), s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(lblCol), glassTextShadow)
		el := ui.Box().
			Role(ui.RoleSlider).
			Label(id).
			Focusable().
			Style(s.Grow(1), s.Height(18), s.Cursor(s.CursorPointer)).
			OnPointer(func(ev ui.PointerEvent) {
				b := (*slot).Bounds()
				if b.W <= 1 {
					return
				}
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						a.draggingSlider = id
						onSet(float64(clamp01(ev.X / b.W)))
					}
				case ui.PointerMove:
					if a.draggingSlider == id {
						onSet(float64(clamp01(ev.X / b.W)))
					}
				case ui.PointerRelease, ui.PointerCancel:
					if a.draggingSlider == id {
						a.draggingSlider = ""
					}
				}
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				a.drawSlimSlider(p, r, float32(valPeek()), amber)
			})
		*slot = el
		ui.Text(func() string {
			return fmt.Sprintf("%d%%", int(math.Round(valTracked()*100)))
		}).Style(s.Width(32), s.NoShrink(true), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(lblCol), s.FontFeatures("tnum"), glassTextShadow)
	})
}

// ---------- S3: Mode 2 Local Lossless × Continuous Ambient Bed ----------

func (a *playerApp) buildLocalAmbientStrip() {
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Height(30),
			s.Padding(0, 9),
			s.Radius(10),
			s.Align(s.Center),
			s.Gap(8),
			s.Background(rgba(12, 13, 15, 0.34)),
			s.BorderWidth(0.75),
			s.BorderColor(colAmber.Alpha(0.32)),
		).
		Children(func() {
			ui.Box().
				Role(ui.RoleButton).
				Label("Cycle local ambient bed").
				Focusable().
				Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Cursor(s.CursorPointer)).
				OnClick(func() {
					cur := a.bedKind.Peek()
					next := bedRain
					for i, k := range allBedKinds {
						if k == cur {
							next = allBedKinds[(i+1)%len(allBedKinds)]
							break
						}
					}
					a.setBedKind(next)
				}).
				Children(func() {
					ui.Icon(iconRain).Style(s.Width(11), s.Height(11), s.TextColor(colAmber))
					ui.Text(func() string {
						k := a.bedKind.Get()
						lvl := int(math.Round(a.bedLevel.Get() * 100))
						if k == bedOff || lvl <= 0 {
							return a.tr(true).bedOff
						}
						return fmt.Sprintf("%s %d%%", bedDisplayName(k, a.isZH(true)), lvl)
					}).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colAmber), s.FontFeatures("tnum"))
				})

			a.localBedEl = ui.Box().
				Role(ui.RoleSlider).
				Label("Local ambient bed level").
				Focusable().
				Style(s.Grow(1), s.Height(18), s.Cursor(s.CursorPointer)).
				OnPointer(func(ev ui.PointerEvent) {
					b := a.localBedEl.Bounds()
					if b.W <= 1 {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							a.draggingSlider = "localBed"
							a.setBedLevel(float64(clamp01(ev.X / b.W)))
						}
					case ui.PointerMove:
						if a.draggingSlider == "localBed" {
							a.setBedLevel(float64(clamp01(ev.X / b.W)))
						}
					case ui.PointerRelease, ui.PointerCancel:
						if a.draggingSlider == "localBed" {
							a.draggingSlider = ""
						}
					}
				}).
				Draw(func(p *ui.Painter, r ui.Rect) {
					a.drawSlimSlider(p, r, float32(a.bedLevel.Peek()), true)
				})

			ui.Box().
				Role(ui.RoleButton).
				Label("Pin album bed mix").
				Focusable().
				Style(s.Dynamic(func() s.Attr {
					if a.albumMixPinned.Get() {
						return stPillActive
					}
					return stPillBase
				}), s.Padding(2, 7)).
				OnClick(a.toggleAlbumMixPin).
				Children(func() {
					ui.Icon(iconPin).Style(s.Width(9.5), s.Height(9.5))
					ui.Text(func() string { return a.tr(true).albumMixPin }).Style(s.FontSize(9.5), s.FontWeight(s.Medium))
				})
		})
}

func (a *playerApp) buildLocalQueueSection() {
	ui.Column().Style(s.Width(s.Fill), s.Margin(14, 0, 0, 0), s.Gap(6)).Children(func() {
		a.buildLocalAmbientStrip()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Box().
				Role(ui.RoleButton).
				Label("Up next tab").
				Focusable().
				Style(stPillActive).
				OnClick(func() { a.rightSub.Set(subViewMain) }).
				Children(func() {
					ui.Text(func() string { return a.tr(true).secUpNext }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Toggle albums").
				Focusable().
				Style(stPillBase).
				OnClick(a.toggleAlbumsView).
				Children(func() {
					ui.Icon(iconAlbums).Style(s.Width(10), s.Height(10))
					ui.Text(func() string {
						return fmt.Sprintf("%s · %d", a.tr(true).secAlbums, len(a.albums(true)))
					}).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Show(func() bool { return a.loadingMsg.Get() != "" }, func() {
				ui.Text(a.loadingMsg).Style(s.FontSize(10), s.TextColor(colAmber), glassTextShadow)
			})
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("Import album folder").
				Focusable().
				Style(stPillBase).
				OnClick(a.openFolderDialog).
				Children(func() {
					ui.Icon(iconFolder).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnFolder }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
		})

		ui.Dynamic(func() {
			list := a.trackList(true)
			order := a.queueIndices(true)
			sv := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(138), s.Margin(0, -6, 0, -6))
			if len(order) > 3 {
				sv = sv.Mask(ui.Mask{Image: &scrollFadeMask})
			}
			sv.Children(func() {
				if len(order) == 0 {
					ui.Text(func() string { return a.tr(true).singleTrackMsg }).Style(s.FontSize(11.5), s.TextColor(colWhite72), s.Padding(10, 8), glassTextShadow)
					return
				}
				for _, idx := range order {
					tr := list[idx]
					trackIdx := idx
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Row().
							Role(ui.RoleButton).
							Label("Play " + tr.title).
							Focusable().
							Style(stQueueRow).
							OnClick(func() { a.selectTrack(trackIdx, true) }).
							Children(func() {
								ui.Box().Style(stCoverWrap).Children(func() {
									if tr.cover != nil {
										ui.Image(tr.cover).Fit(ui.Cover).Style(stFill)
									} else {
										ui.Icon(iconDisc).Style(s.Width(13), s.Height(13), s.TextColor(colWhite72))
									}
								})
								ui.Text(tr.title).Style(stQueueTitle)
								ui.Text(formatClock(tr.duration)).Style(stQueueDur)
							})
						ui.Box().Style(s.Height(0.75), s.Margin(0, 6, 0, 6), s.Background(colDivider))
					})
				}
			})
		})
	})
}

func (a *playerApp) buildAlbumsSection() {
	ui.Column().Style(s.Width(s.Fill), s.Margin(14, 0, 0, 0), s.Gap(6)).Children(func() {
		a.buildLocalAmbientStrip()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Box().
				Role(ui.RoleButton).
				Label("Up next tab").
				Focusable().
				Style(stPillBase).
				OnClick(func() { a.rightSub.Set(subViewMain) }).
				Children(func() {
					ui.Text(func() string { return a.tr(true).secUpNext }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Toggle albums").
				Focusable().
				Style(stPillActive).
				OnClick(a.toggleAlbumsView).
				Children(func() {
					ui.Icon(iconAlbums).Style(s.Width(10), s.Height(10))
					ui.Text(func() string {
						return fmt.Sprintf("%s · %d", a.tr(true).secAlbums, len(a.albums(true)))
					}).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Spacer()
			ui.Dynamic(func() {
				a.tracksRev.Get()
				if len(a.libraryFolders) > 0 {
					ui.Box().
						Role(ui.RoleButton).
						Label("Rescan folders").
						Focusable().
						Style(stPillBase, s.Padding(4, 6)).
						OnClick(a.rescanFolders).
						Children(func() {
							ui.Icon(iconRefresh).Style(s.Width(10.5), s.Height(10.5))
						})
				}
			})
			ui.Box().
				Role(ui.RoleButton).
				Label("Import album folder").
				Focusable().
				Style(stPillBase).
				OnClick(a.openFolderDialog).
				Children(func() {
					ui.Icon(iconFolder).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnFolder }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Add audio files").
				Focusable().
				Style(stPillBase).
				OnClick(a.openFilesDialog).
				Children(func() {
					ui.Icon(iconPlus).Style(s.Width(9.5), s.Height(9.5))
					ui.Text(func() string { return a.tr(true).btnFiles }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
		})

		ui.Dynamic(func() {
			albums := a.albums(true)
			activeKey := a.activeAlbum.Get()
			sv := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(146), s.Margin(0, -8, 0, -8))
			if len(albums) > 3 {
				sv = sv.Mask(ui.Mask{Image: &scrollFadeMask})
			}
			sv.Children(func() {
				for _, alb := range albums {
					album := alb
					isActive := album.key == activeKey
					rowStyle := stAlbumRow
					if isActive {
						rowStyle = stAlbumRowActive
					}
					meta := album.artist
					if album.year != "" {
						meta += " · " + album.year
					}
					trUnit := "tracks"
					if album.trackCount == 1 {
						trUnit = "track"
					}
					meta += fmt.Sprintf(" · %d %s", album.trackCount, trUnit)

					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Row().
							Group().
							Role(ui.RoleButton).
							Label("Album " + album.title).
							Focusable().
							Style(rowStyle).
							OnClick(func() { a.selectAlbum(album.key) }).
							Children(func() {
								ui.Box().Style(stAlbumCoverWrap).Children(func() {
									if album.cover != nil {
										ui.Image(album.cover).Fit(ui.Cover).Style(stFill)
									} else {
										ui.Icon(iconDisc).Style(s.Width(16), s.Height(16), s.TextColor(colWhite72))
									}
								})
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(album.title).Style(stAlbumTitle)
									ui.Text(meta).Style(stAlbumMeta)
								})
								if !album.builtin {
									ui.Box().
										Role(ui.RoleButton).
										Label("Remove " + album.title).
										Focusable().
										Style(stRemoveAlbumBtn).
										OnClick(func() { a.removeAlbum(album.key) }).
										Children(func() {
											ui.Icon(iconClose).Style(s.Width(11), s.Height(11))
										})
								}
								if isActive {
									ui.Box().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3), s.Background(colAmber))
								}
							})
						ui.Box().Style(s.Height(0.75), s.Margin(0, 8, 0, 8), s.Background(colDivider))
					})
				}
			})
		})
	})
}

// ---------- S4: Full-Card Reset / Breathe Sanctuary ----------

func (a *playerApp) buildResetSanctuary() {
	ui.Column().Style(stFill, s.Padding(30, 34), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		// Quiet top header
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if a.isZH(true) {
					return "呼吸微恢复 · RESET"
				}
				return "RESET · BREATHE"
			}).Style(stEyebrow)
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("End Reset").
				Focusable().
				Style(stPillBase).
				OnClick(func() { a.exitResetMode(false) }).
				Children(func() {
					ui.Text(func() string { return a.tr(true).btnEndReset }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
		})

		// Centered calm breathing halo over live concentric wave ripples.
		ui.Column().
			Style(
				s.Width(168),
				s.Height(168),
				s.Radius(84),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(colAmber.Alpha(0.10)),
				s.BorderWidth(1.4),
				s.BorderColor(colAmber.Alpha(0.55)),
				s.Gap(6),
			).
			Children(func() {
				ui.Text(a.breathPhaseSignal).Style(s.FontSize(22), s.FontWeight(s.Medium), s.TextColor(colWhite), glassTextShadow)
				ui.Text(a.breathSecSignal).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(colWhite82), s.FontFeatures("tnum"), glassTextShadow)
			})

		// Footer: Amber countdown + rhythm pills.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return formatClock(a.resetRemaining.Get()) }).
				Style(s.FontSize(24), s.FontWeight(s.Semibold), s.TextColor(colAmber), s.FontFeatures("tnum"), obsidianTextShadow)
			ui.Spacer()
			ui.Dynamic(func() {
				cur := a.rhythmID.Get()
				ui.Row().Style(s.Gap(6)).Children(func() {
					for _, r := range breathRhythms {
						id := r.id
						st := stPillBase
						if cur == id {
							st = stPillActive
						}
						ui.Box().
							Role(ui.RoleButton).
							Label("Rhythm " + id).
							Focusable().
							Style(st).
							OnClick(func() { a.setBreathRhythm(id) }).
							Children(func() {
								ui.Text(id).Style(s.FontSize(10), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
							})
					}
				})
			})
		})
	})
}

// ---------- S7b: Pure Local 7-Day Focus Summary ----------

func (a *playerApp) buildStatsSection() {
	ui.Column().Style(s.Width(s.Fill), s.Margin(18, 0, 0, 0), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Box().
				Role(ui.RoleButton).
				Label("Back from stats").
				Focusable().
				Style(stPillBase, s.Padding(3, 8, 3, 6)).
				OnClick(func() { a.rightSub.Set(subViewMain) }).
				Children(func() {
					ui.Icon(iconBack).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnBack }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
			ui.Text(func() string { return a.tr(true).secLocalStats }).Style(stQueueHeading)
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("Enter Zen Mode").
				Focusable().
				Style(stPillBase).
				OnClick(func() { a.zenMode.Set(true) }).
				Children(func() {
					ui.Icon(iconZenEye).Style(s.Width(10), s.Height(10))
					ui.Text(func() string { return a.tr(true).btnZenEnter }).Style(s.FontSize(10), s.FontWeight(s.Medium))
				})
		})

		ui.Dynamic(func() {
			zh := a.isZH(true)
			st := a.tr(true)
			todaySec := a.todayFocusSeconds(true)
			weekTotal, days, labels := a.weekFocusSeconds(true)
			maxDay := 1800 // minimum 30m scale so small bars look graceful
			for _, d := range days {
				if d > maxDay {
					maxDay = d
				}
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				// Top 3 calm summary tiles
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					tile := func(num, lbl string) {
						ui.Column().Style(
							s.Grow(1),
							s.Padding(8, 10),
							s.Radius(10),
							s.Background(rgba(12, 13, 15, 0.34)),
							s.BorderWidth(0.75),
							s.BorderColor(rgba(255, 255, 255, 0.14)),
							s.Gap(2),
						).Children(func() {
							ui.Text(num).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(colAmber), s.FontFeatures("tnum"))
							ui.Text(lbl).Style(s.FontSize(9.5), s.TextColor(colWhite72))
						})
					}
					tile(formatFocusDuration(todaySec, zh), st.lblToday)
					tile(formatFocusDuration(weekTotal, zh), st.lblThisWeek)
					tile(fmt.Sprintf("%d", a.totalSessions), st.lblSessions)
				})

				// Calm 7-day bar matrix (zero streak shaming)
				ui.Row().Style(s.Width(s.Fill), s.Height(64), s.Align(s.End), s.Justify(s.SpaceBetween), s.Padding(0, 12)).Children(func() {
					for i := range 7 {
						h := float32(6 + 40*float64(days[i])/float64(maxDay))
						barCol := rgba(255, 255, 255, 0.44)
						if i == 6 {
							barCol = colAmber
						}
						ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
							ui.Box().Style(s.Width(9), s.Height(h), s.Radius(4.5), s.Background(barCol))
							ui.Text(labels[i]).Style(s.FontSize(9.5), s.TextColor(colWhite72), glassTextShadow)
						})
					}
				})

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(st.lblStoredLocally).Style(s.FontSize(9.5), s.TextColor(colWhite72), glassTextShadow)
					ui.Spacer()
					ui.Box().
						Role(ui.RoleButton).
						Label("Export Calm Card").
						Focusable().
						Style(stAmberPill, s.Padding(3, 9)).
						OnClick(a.exportCalmCardDialog).
						Children(func() {
							ui.Text(st.btnExportCard).Style(s.FontSize(9.5), s.FontWeight(s.Semibold))
						})
				})
			})
		})
	})
}

// ---------- S6: Transparent Licensing & Material Themes Overlay ----------

func (a *playerApp) buildLicenseOverlay() {
	ui.Column().Style(stLicenseOverlay).Children(func() {
		// Header
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Text(func() string { return a.tr(true).licTitle }).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(colWhite))
				ui.Text(func() string { return a.tr(true).licSub }).Style(s.FontSize(11), s.TextColor(colWhite72))
			})
			ui.Box().
				Role(ui.RoleButton).
				Label("Close license sheet").
				Focusable().
				Style(stIconPill).
				OnClick(func() { a.showLicense.Set(false) }).
				Children(func() {
					ui.Icon(iconClose).Style(s.Width(11), s.Height(11))
				})
		})

		// Transparent 3-tier pricing cards (clickable plans with explicit purchase CTAs)
		ui.Dynamic(func() {
			st := a.tr(true)
			zh := a.isZH(true)
			tier := a.licenseTierSig.Get()
			selected := a.selectedPlan.Get()

			type ctaTone int
			const (
				ctaMuted ctaTone = iota
				ctaOutlineAmber
				ctaSolidAmber
				ctaOwnedAmber
			)
			type cardInfo struct {
				plan              licenseTier
				a11yLabel         string
				name, price, note string
				items             []string
				ctaText           string
				ctaStyle          ctaTone
				highlight         bool
				active            bool
			}

			freeCTA := st.btnPlanIncluded
			if tier == tierFree {
				freeCTA = st.btnPlanCurrent
			}

			annualCTA := st.btnBuyAnnual
			annualTone := ctaSolidAmber
			if selected == tierLifetime && (tier == tierFree || tier == tierTrial) {
				annualTone = ctaOutlineAmber
			}
			switch tier {
			case tierAnnual:
				annualCTA = st.btnPlanActive
				annualTone = ctaOwnedAmber
			case tierLifetime:
				annualCTA = st.btnPlanIncluded
				annualTone = ctaMuted
			}

			lifetimeCTA := st.btnBuyLifetime
			lifetimeTone := ctaOutlineAmber
			if selected == tierLifetime && tier != tierLifetime {
				lifetimeTone = ctaSolidAmber
			}
			switch tier {
			case tierAnnual:
				lifetimeCTA = st.btnUpgradeLifetime
				lifetimeTone = ctaSolidAmber
			case tierLifetime:
				lifetimeCTA = st.btnPlanActive
				lifetimeTone = ctaOwnedAmber
			}

			annualHighlight := tier == tierAnnual || (tier != tierLifetime && selected == tierAnnual)
			lifetimeHighlight := tier == tierLifetime || (tier != tierLifetime && selected == tierLifetime)

			var cards []cardInfo
			if zh {
				cards = []cardInfo{
					{
						plan:      tierFree,
						a11yLabel: "Select Free Forever plan",
						name:      "永久免费版",
						price:     "¥0",
						note:      "无限时长 · 零广告",
						items:     []string{"· 日常专注 & 深度攻坚", "· 完整本地无损播放", "· 粉红噪 & 细雨基础叠层"},
						ctaText:   freeCTA,
						ctaStyle:  ctaMuted,
						active:    tier == tierFree,
					},
					{
						plan:      tierAnnual,
						a11yLabel: "Purchase Pro Annual",
						name:      "Pro 年付",
						price:     "¥88/年",
						note:      "早鸟 ¥68 · 海外 $39",
						items:     []string{"· 全部 5 声景 + 3D 调音", "· 全部纹理 + 专辑记忆", "· 菜单栏高阶控制与统计"},
						ctaText:   annualCTA,
						ctaStyle:  annualTone,
						highlight: annualHighlight,
						active:    tier == tierAnnual,
					},
					{
						plan:      tierLifetime,
						a11yLabel: "Purchase Pro Lifetime v1",
						name:      "Pro 买断 v1",
						price:     "¥128",
						note:      "早鸟 ¥98 · 海外 $79",
						items:     []string{"· 一次性买断 v1.x 全量", "· 永久保留 · 离线密钥", "· 3 台个人电脑通用"},
						ctaText:   lifetimeCTA,
						ctaStyle:  lifetimeTone,
						highlight: lifetimeHighlight,
						active:    tier == tierLifetime,
					},
				}
			} else {
				cards = []cardInfo{
					{
						plan:      tierFree,
						a11yLabel: "Select Free Forever plan",
						name:      "Free Forever",
						price:     "$0",
						note:      "Unlimited time · Zero ads",
						items:     []string{"· Focus & Deep Work DSP", "· Full local FLAC/WAV", "· Pink noise & Rain bed"},
						ctaText:   freeCTA,
						ctaStyle:  ctaMuted,
						active:    tier == tierFree,
					},
					{
						plan:      tierAnnual,
						a11yLabel: "Purchase Pro Annual",
						name:      "Pro Annual",
						price:     "$39/yr",
						note:      "Early Bird $29/yr",
						items:     []string{"· All 5 scenes + 3D sculpt", "· Full beds + album mix", "· Menu Bar & local stats"},
						ctaText:   annualCTA,
						ctaStyle:  annualTone,
						highlight: annualHighlight,
						active:    tier == tierAnnual,
					},
					{
						plan:      tierLifetime,
						a11yLabel: "Purchase Pro Lifetime v1",
						name:      "Pro Lifetime v1",
						price:     "$79",
						note:      "Early Bird $49–$59",
						items:     []string{"· One-time v1.x license", "· Never revoked · Offline", "· 3 personal devices"},
						ctaText:   lifetimeCTA,
						ctaStyle:  lifetimeTone,
						highlight: lifetimeHighlight,
						active:    tier == tierLifetime,
					},
				}
			}

			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
				for _, c := range cards {
					card := c
					bg := rgba(255, 255, 255, 0.05)
					bd := rgba(255, 255, 255, 0.15)
					hoverBg := rgba(255, 255, 255, 0.09)
					hoverBd := rgba(255, 255, 255, 0.32)
					priceCol := colWhite
					if card.highlight {
						bg = colAmber.Alpha(0.09)
						bd = colAmber.Alpha(0.52)
						hoverBg = colAmber.Alpha(0.15)
						hoverBd = colAmber.Alpha(0.85)
						priceCol = colAmber
					} else if card.plan != tierFree {
						hoverBg = colAmber.Alpha(0.08)
						hoverBd = colAmber.Alpha(0.58)
					}

					ctaBg := rgba(255, 255, 255, 0.07)
					ctaBd := rgba(255, 255, 255, 0.16)
					ctaFg := colWhite72
					ctaWeight := s.Medium
					switch card.ctaStyle {
					case ctaSolidAmber:
						ctaBg = colAmber
						ctaBd = colAmber
						ctaFg = colPlayGlyph
						ctaWeight = s.Semibold
					case ctaOutlineAmber:
						ctaBg = colAmber.Alpha(0.14)
						ctaBd = colAmber.Alpha(0.56)
						ctaFg = colAmber
						ctaWeight = s.Semibold
					case ctaOwnedAmber:
						ctaBg = colAmber.Alpha(0.12)
						ctaBd = colAmber.Alpha(0.45)
						ctaFg = colAmber
						ctaWeight = s.Semibold
					}

					ui.Column().
						Role(ui.RoleButton).
						Label(card.a11yLabel).
						Focusable().
						Style(
							s.Grow(1),
							s.Padding(11, 12),
							s.Radius(14),
							s.Background(bg),
							s.BorderWidth(0.95),
							s.BorderColor(bd),
							s.Justify(s.SpaceBetween),
							s.Gap(8),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(hoverBg), s.BorderColor(hoverBd)),
							s.Pressed(s.Scale(0.985)),
							s.FocusVisible(s.BorderWidth(1.5), s.BorderColor(colAmber)),
							ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true}),
						).
						OnClick(func() {
							if card.plan == tierFree {
								a.selectFreePlan()
							} else {
								a.startCheckout(card.plan)
							}
						}).
						Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
									ui.Text(card.name).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(colWhite92))
									ui.Spacer()
									if card.active {
										ui.Icon(iconCheck).Style(s.Width(11), s.Height(11), s.TextColor(colAmber))
									}
								})
								ui.Text(card.price).Style(s.FontSize(19), s.FontWeight(s.Bold), s.TextColor(priceCol), s.FontFeatures("tnum"))
								ui.Text(card.note).Style(s.FontSize(9.5), s.TextColor(colWhite52))
								ui.Column().Style(s.Gap(2.5), s.Margin(3, 0, 0, 0)).Children(func() {
									for _, it := range card.items {
										ui.Text(it).Style(s.FontSize(10), s.TextColor(colWhite82))
									}
								})
							})
							ui.Box().Style(
								s.Width(s.Fill),
								s.Height(26),
								s.Radius(999),
								s.Background(ctaBg),
								s.BorderWidth(0.85),
								s.BorderColor(ctaBd),
								s.Align(s.Center),
								s.Justify(s.Center),
							).Children(func() {
								ui.Text(card.ctaText).Style(s.FontSize(10), s.FontWeight(ctaWeight), s.TextColor(ctaFg), s.SingleLine(true))
							})
						})
				}
			})
		})

		// Zero-card 7-day trial strip
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(9, 12),
			s.Radius(12),
			s.Background(rgba(255, 255, 255, 0.06)),
			s.BorderWidth(0.75),
			s.BorderColor(rgba(255, 255, 255, 0.14)),
			s.Align(s.Center),
			s.Gap(10),
		).Children(func() {
			ui.Text(func() string {
				tier := a.licenseTierSig.Get()
				eligible := a.trialEligible.Get()
				switch tier {
				case tierLifetime:
					if a.isZH(true) {
						return "Pro 买断 v1 已永久激活 · v1.x 全量功能与 3 台设备离线授权生效中"
					}
					return "Pro Lifetime v1 active · All v1.x features unlocked offline (3 devices)"
				case tierAnnual:
					if a.isZH(true) {
						return "Pro 年付授权生效中 · 全部 5 声景、3D 调音与材质主题已解锁"
					}
					return "Pro Annual license active · All 5 scenes, 3D sculpt & themes unlocked"
				case tierTrial:
					d := a.trialDaysLeft.Get()
					if a.isZH(true) {
						return fmt.Sprintf("7 天免绑卡 Pro 体验进行中 · 剩余 %d 天", d)
					}
					return fmt.Sprintf("7-day no-card Pro trial active · %d days remaining", d)
				}
				if tier == tierFree && !eligible {
					if a.isZH(true) {
						return "7 天免绑卡 Pro 体验已使用 · 免费版仍可永久不限时长使用"
					}
					return "7-day Pro trial already used · Free Forever remains unlimited"
				}
				return a.tr(true).licTrialCopy
			}).Style(s.Grow(1), s.FontSize(10.5), s.TextColor(colWhite92))
			ui.Show(func() bool { return a.trialEligible.Get() }, func() {
				ui.Box().
					Role(ui.RoleButton).
					Label("Start 7-day trial button").
					Focusable().
					Style(stAmberCTA).
					OnClick(a.startSevenDayTrial).
					Children(func() {
						ui.Text(func() string { return a.tr(true).btnStartTrial }).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colPlayGlyph))
					})
			})
		})

		// Offline Ed25519 License Key Activation Row
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconKey).Style(s.Width(13), s.Height(13), s.TextColor(colWhite72))
			ui.TextInput(a.licenseInput).
				Placeholder(func() string { return a.tr(true).licKeyPlaceholder }).
				OnSubmit(func() { _ = a.activateLicenseKey(a.licenseInput.Peek()) }).
				Style(
					s.Grow(1),
					s.Height(30),
					s.Padding(0, 10),
					s.Radius(8),
					s.Background(rgba(255, 255, 255, 0.07)),
					s.BorderWidth(0.75),
					s.BorderColor(rgba(255, 255, 255, 0.18)),
					s.FontSize(11),
					s.TextColor(colWhite),
				)
			ui.Box().
				Role(ui.RoleButton).
				Label("Activate license key").
				Focusable().
				Style(stPillBase, s.Padding(6, 12)).
				OnClick(func() { _ = a.activateLicenseKey(a.licenseInput.Peek()) }).
				Children(func() {
					ui.Text(func() string { return a.tr(true).btnActivateKey }).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
				})
		})

		ui.Show(func() bool { return a.licenseStatusMsg.Get() != "" }, func() {
			ui.Text(a.licenseStatusMsg).Style(s.FontSize(10), s.TextColor(colAmber))
		})

		// v1.5 Master Material Theme Switcher (live GPU shader preview)
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text(func() string { return a.tr(true).licThemeHead }).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colWhite82))
			ui.Dynamic(func() {
				cur := a.activeTheme.Get()
				zh := a.isZH(true)
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					for _, ts := range themeSpecs {
						spec := ts
						isAct := cur == spec.id
						bd := rgba(255, 255, 255, 0.18)
						if isAct {
							bd = colAmber
						}
						swatch := s.RGB(
							uint8(clamp01(spec.tintRGB[0]*0.32)*255),
							uint8(clamp01(spec.tintRGB[1]*0.32)*255),
							uint8(clamp01(spec.tintRGB[2]*0.32)*255),
						)
						ui.Column().
							Role(ui.RoleButton).
							Label("Theme "+string(spec.id)).
							Focusable().
							Style(
								s.Grow(1),
								s.Height(72),
								s.Padding(10, 12),
								s.Radius(12),
								s.Background(swatch),
								s.BorderWidth(1.2),
								s.BorderColor(bd),
								s.Justify(s.SpaceBetween),
								s.Cursor(s.CursorPointer),
							).
							OnClick(func() { a.setTheme(spec.id) }).
							Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
									ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.RGB(
										uint8(clamp01(spec.rimRGB[0])*255),
										uint8(clamp01(spec.rimRGB[1])*255),
										uint8(clamp01(spec.rimRGB[2])*255),
									)))
									ui.Spacer()
									if isAct {
										ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(colAmber))
									}
								})
								ui.Text(themeDisplayName(spec, zh)).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(colWhite), s.SingleLine(true))
							})
					}
				})
			})
		})
	})
}

// ---------- Custom Painted Precision Sliders & FFT Dots ----------

func (a *playerApp) drawDots(p *ui.Painter, r ui.Rect) {
	const (
		count = 9
		dotW  = float32(3.5)
		gap   = float32(4.5)
		minH  = float32(3.5)
		maxH  = float32(13.0)
	)
	cy := r.Y + r.H*0.5
	for i := range count {
		lvl := a.bands[i]
		h := minH + (maxH-minH)*lvl
		x := r.X + float32(i)*(dotW+gap)
		y := cy - h*0.5
		c := colDotIdle
		if lvl > 0.01 {
			c = colDotIdle.Mix(colAmber, clamp01(lvl*1.15))
		}
		p.Fill(ui.Rect{X: x, Y: y, W: dotW, H: h}, c, dotW*0.42)
	}
}

func (a *playerApp) drawProgress(p *ui.Painter, r ui.Rect) {
	var frac float32
	isSound := a.coreMode.Peek() == modeSoundscape
	if isSound {
		mins := a.timerMin.Peek()
		if mins > 0 {
			total := float64(mins * 60)
			rem := a.timerRemaining.Peek().Seconds()
			frac = clamp01(float32(1.0 - rem/total))
		} else {
			frac = 0.42 // calm steady flow band
		}
	} else {
		dur := a.duration.Peek().Seconds()
		pos := a.position.Peek().Seconds()
		if dur > 0 {
			frac = clamp01(float32(pos / dur))
		}
	}

	trackH := float32(3.0)
	if !isSound && (a.hoverProg || a.draggingProg) {
		trackH = 4.0
	}
	ty := r.Y + (r.H-trackH)*0.5
	p.Fill(ui.Rect{X: r.X, Y: ty, W: r.W, H: trackH}, colTrackBg, trackH*0.5)
	fillCol := colProgressFg
	if isSound && a.timerMin.Peek() == 0 {
		fillCol = colAmber.Alpha(0.75)
	}
	if fillW := r.W * frac; fillW > 0.5 {
		p.Fill(ui.Rect{X: r.X, Y: ty, W: fillW, H: trackH}, fillCol, trackH*0.5)
	}
	if !isSound && (a.hoverProg || a.draggingProg) {
		knob := float32(9.0)
		kx := r.X + r.W*frac - knob*0.5
		ky := r.Y + (r.H-knob)*0.5
		p.Shadow(ui.Rect{X: kx, Y: ky, W: knob, H: knob}, knob*0.5, 0, 1, 4, 0, rgba(0, 0, 0, 0.45))
		p.Fill(ui.Rect{X: kx, Y: ky, W: knob, H: knob}, colWhite, knob*0.5)
	}
}

func (a *playerApp) onProgressPointer(ev ui.PointerEvent) {
	if a.coreMode.Peek() != modeLibrary {
		return
	}
	b := a.progEl.Bounds()
	if b.W <= 1 {
		return
	}
	apply := func(x float32) {
		frac := clamp01(x / b.W)
		a.seekTo(time.Duration(float64(frac) * float64(a.duration.Peek())))
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 {
			a.draggingProg = true
			apply(ev.X)
		}
	case ui.PointerMove:
		if a.draggingProg {
			apply(ev.X)
		}
	case ui.PointerRelease, ui.PointerCancel:
		if a.draggingProg {
			a.draggingProg = false
			a.progEl.Repaint()
		}
	}
}

func (a *playerApp) drawVolume(p *ui.Painter, r ui.Rect) {
	a.drawSlimSlider(p, r, float32(a.effectiveVolume()), false)
}

func (a *playerApp) drawSlimSlider(p *ui.Painter, r ui.Rect, frac float32, amber bool) {
	frac = clamp01(frac)
	trackH := float32(2.8)
	ty := r.Y + (r.H-trackH)*0.5
	p.Fill(ui.Rect{X: r.X, Y: ty, W: r.W, H: trackH}, colTrackBg, trackH*0.5)
	fillCol := colProgressFg
	if amber {
		fillCol = colAmber
	}
	if fillW := r.W * frac; fillW > 0.5 {
		p.Fill(ui.Rect{X: r.X, Y: ty, W: fillW, H: trackH}, fillCol, trackH*0.5)
	}
	knob := float32(9.5)
	kx := r.X + r.W*frac - knob*0.5
	ky := r.Y + (r.H-knob)*0.5
	p.Shadow(ui.Rect{X: kx, Y: ky, W: knob, H: knob}, knob*0.5, 0, 1.5, 5, 0, rgba(0, 0, 0, 0.5))
	p.Fill(ui.Rect{X: kx, Y: ky, W: knob, H: knob}, colWhite, knob*0.5)
}

func (a *playerApp) onVolumePointer(ev ui.PointerEvent) {
	b := a.volEl.Bounds()
	if b.W <= 1 {
		return
	}
	apply := func(x float32) {
		a.setVolume(float64(clamp01(x / b.W)))
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 {
			a.draggingVol = true
			apply(ev.X)
		}
	case ui.PointerMove:
		if a.draggingVol {
			apply(ev.X)
		}
	case ui.PointerRelease, ui.PointerCancel:
		if a.draggingVol {
			a.draggingVol = false
			a.volEl.Repaint()
		}
	}
}
