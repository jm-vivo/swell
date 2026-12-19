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
	colDivider     = rgba(255, 255, 255, 0.24)
	colDotIdle     = s.Hex("#555555")
	colPlayGlyph   = s.Hex("#141414")
	colGlassShadow = rgba(0, 0, 0, 0.44)

	// Shared subtle text shadow on the transparent right glass pane so crisp
	// white copy stays readable even as bright wave caustics sweep behind it.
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
	// The glass shader reads cardEl.Bounds() so the optical surface matches this box to 0 px.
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

	// Asymmetric ~39% / 61% split; bottom stays open for liquid ripples to breathe.
	stLeftCol = s.Of(
		s.Width(s.Percent(39.2)),
		s.NoShrink(true),
		s.Padding(56, 30, 40, 32),
		s.Align(s.Stretch),
	)

	stRightCol = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Padding(44, 38, 40, 44),
		s.Align(s.Stretch),
	)

	stMainTimer = s.Of(
		s.FontSize(34),
		s.FontWeight(s.Semibold),
		s.TextColor(colAmber),
		s.LetterSpacing(-0.6),
		s.LineHeight(1.05),
		s.FontFeatures("tnum"),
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
		s.Width(62),
		s.Height(62),
		s.Radius(31),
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
		s.FontSize(12.5),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite92),
		s.FontFeatures("tnum"),
		s.LineHeight(1.2),
		obsidianTextShadow,
	)

	stVolSub = s.Of(
		s.FontSize(10.5),
		s.TextColor(rgba(255, 255, 255, 0.60)),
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
		s.LetterSpacing(1.5),
		s.TextColor(colWhite72),
		glassTextShadow,
	)

	stTrackTitle = s.Of(
		s.FontSize(36),
		s.FontWeight(s.Bold),
		s.LetterSpacing(-0.7),
		s.LineHeight(1.12),
		s.TextColor(colWhite),
		s.SingleLine(true),
		glassTextShadow,
	)

	stTrackSub = s.Of(
		s.FontSize(13.5),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite82),
		s.SingleLine(true),
		glassTextShadow,
	)

	stMetaText = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite82),
		s.SingleLine(true),
		glassTextShadow,
	)

	stQueueHeading = s.Of(
		s.FontSize(12),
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
		s.FontSize(10.5),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite82),
		s.Background(rgba(255, 255, 255, 0.10)),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.20)), s.TextColor(colWhite)),
		s.Pressed(s.Scale(0.95)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}, Opacity: true, Colors: true, Pose: true}),
	)

	// Whisper-quiet action buttons revealed on card hover so the resting default
	// player remains 100% pure and faithful to Swell.
	stHoverPill = s.Of(
		stPillBase,
		s.Opacity(0),
		s.GroupHover(s.Opacity(0.90)),
		s.GroupFocusWithin(s.Opacity(0.90)),
	)

	// Visible muted glass pill once multiple albums exist (or while Albums view is open).
	stAlbumToggleVisible = s.Of(
		stPillBase,
		s.Opacity(0.86),
		s.Background(rgba(12, 13, 15, 0.26)),
		s.BorderWidth(0.75),
		s.BorderColor(rgba(255, 255, 255, 0.16)),
		s.Hover(s.Opacity(1), s.Background(rgba(255, 255, 255, 0.18)), s.TextColor(colWhite)),
	)

	stAlbumToggleActive = s.Of(
		stAlbumToggleVisible,
		s.TextColor(colAmber),
		s.BorderColor(colAmber.Alpha(0.45)),
		s.Background(rgba(12, 13, 15, 0.42)),
	)

	stBackBtn = s.Of(
		stAlbumToggleVisible,
		s.Padding(3, 8, 3, 6),
		s.Gap(3),
	)

	stQueueRow = s.Of(
		s.Height(46),
		s.Padding(0, 6),
		s.Align(s.Center),
		s.Gap(12),
		s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.08))),
		s.Pressed(s.Background(rgba(255, 255, 255, 0.13))),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true}),
	)

	stQueueTitle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.TextColor(colWhite),
		s.SingleLine(true),
		glassTextShadow,
	)

	stQueueDur = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite92),
		s.FontFeatures("tnum"),
		glassTextShadow,
	)

	stCoverWrap = s.Of(
		s.Width(26),
		s.Height(26),
		s.NoShrink(true),
		s.Radius(6),
		s.Overflow(s.Clip),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(rgba(20, 22, 24, 0.72)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: rgba(0, 0, 0, 0.30)}),
	)

	stAlbumRow = s.Of(
		s.Height(56),
		s.Padding(0, 8),
		s.Align(s.Center),
		s.Gap(12),
		s.Radius(10),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(rgba(255, 255, 255, 0.10))),
		s.Pressed(s.Background(rgba(255, 255, 255, 0.16))),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true}),
	)

	stAlbumRowActive = s.Of(
		stAlbumRow,
		s.Background(rgba(12, 13, 15, 0.24)),
	)

	stAlbumCoverWrap = s.Of(
		s.Width(38),
		s.Height(38),
		s.NoShrink(true),
		s.Radius(8),
		s.Overflow(s.Clip),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(rgba(20, 22, 24, 0.76)),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: rgba(0, 0, 0, 0.36)}),
	)

	stAlbumTitle = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Semibold),
		s.TextColor(colWhite),
		s.SingleLine(true),
		glassTextShadow,
	)

	stAlbumMeta = s.Of(
		s.FontSize(11),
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
		s.Background(rgba(7, 7, 7, 0.58)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.ZIndex(20),
	)
)

func (a *playerApp) view() {
	a.c = ui.Current()
	a.hydrateStartupLibrary()

	// Keyboard shortcuts.
	ui.Shortcut(0, ui.KeySpace, a.togglePlay)
	ui.Shortcut(ui.Cmd, ui.KeyO, a.openFilesDialog)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyO, a.openFolderDialog)
	ui.Shortcut(ui.Cmd, ui.KeyL, a.toggleAlbums)
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !a.showAlbums.Peek() && a.enteredFromAlbums.Peek() {
			a.backToAlbums()
		}
	})
	ui.Shortcut(0, ui.KeyM, a.toggleMute)
	ui.Shortcut(0, ui.KeyLeft, func() { a.seekTo(a.position.Peek() - 10*time.Second) })
	ui.Shortcut(0, ui.KeyRight, func() { a.seekTo(a.position.Peek() + 10*time.Second) })
	ui.Shortcut(ui.Cmd, ui.KeyLeft, func() { a.prevTrack(a.playing.Peek()) })
	ui.Shortcut(ui.Cmd, ui.KeyRight, func() { a.nextTrack(a.playing.Peek()) })
	ui.Shortcut(0, ui.KeyUp, func() { a.setVolume(a.volume.Peek() + 0.05) })
	ui.Shortcut(0, ui.KeyDown, func() { a.setVolume(a.volume.Peek() - 0.05) })

	a.root = ui.Box().
		Style(stStage).
		Draw(a.drawStage).
		OnPointerMove(a.onPointerMove).
		OnHover(a.onWindowHover).
		OnFileDragOver(func(over bool) { a.dropHover.Set(over) }).
		OnFileDrop(func(files []string) {
			a.dropHover.Set(false)
			a.importPaths(files, true, false)
		}).
		Children(func() {
			// Invisible top title-bar drag strip above the floating card (keeps traffic
			// lights clean and allows dragging the frameless-titlebar window anywhere along the top).
			ui.Box().
				Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(48), s.ZIndex(10)).
				DragWindow()

			// L3 floating crisp UI overlay positioned strictly over the L2 Metal/OpenGL glass card.
			a.cardEl = ui.Box().
				Group().
				Style(stCard).
				OnPointer(a.onCardPress).
				Children(func() {
					a.buildLeftColumn()
					a.buildRightColumn()

					ui.Show(a.dropHover, func() {
						ui.Column().Style(stDropOverlay, s.Gap(6)).IgnoreInput(true).Children(func() {
							ui.Text("Drop songs or album folders onto the glass").Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(colWhite))
							ui.Text("FLAC · WAV · MP3 · M4A · AAC · OGG · AIFF · Tags & Covers").Style(s.FontSize(11), s.TextColor(colWhite72), s.LetterSpacing(0.6))
						})
					})
				})
		})

	a.loop = ui.OnFrame(a.tick)
}

func (a *playerApp) buildLeftColumn() {
	ui.Column().Style(stLeftCol).Children(func() {
		// 1. Nine-dot horizontal indicator (idle #555555, live 9-band pulse when playing).
		a.dotsEl = ui.Box().
			Style(s.Height(14), s.Width(86), s.Margin(0, 0, 8, 0)).
			Draw(a.drawDots)

		// 2. Main warm amber-gold timer (sole accent color on the card).
		ui.Text(func() string {
			return formatClock(a.position.Get())
		}).Style(stMainTimer)

		// 3. Thin progress rail (20.7% filled at 0:48 / 3:52, thumb-less at rest, scrubbable).
		a.progEl = ui.Box().
			Role(ui.RoleSlider).
			Label("Playback position").
			Focusable().
			Style(s.Height(18), s.Width(s.Fill), s.Margin(18, 0, 2, 0), s.Cursor(s.CursorPointer)).
			OnHover(func(in bool) {
				a.hoverProg = in
				a.progEl.Repaint()
			}).
			OnPointer(a.onProgressPointer).
			Draw(a.drawProgress)

		// Elapsed and remaining timestamps.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return formatClock(a.position.Get()) }).Style(stClockSmall)
			ui.Spacer()
			ui.Text(func() string {
				rem := a.duration.Get() - a.position.Get()
				if rem < 0 {
					rem = 0
				}
				return "-" + formatClock(rem)
			}).Style(stClockSmall)
		})

		// 4. Transport trio: rewind, pure-white circular play/pause, forward.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(26), s.Margin(28, 0, 40, 0)).Children(func() {
			ui.Box().
				Role(ui.RoleButton).
				Label("Previous track").
				Focusable().
				Style(stTransportSide).
				OnClick(func() { a.prevTrack(a.playing.Peek()) }).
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
							ui.Icon(iconPause).Style(s.Width(21), s.Height(21))
						} else {
							ui.Icon(iconPlay).Style(s.Width(21), s.Height(21), s.X(1.5))
						}
					})
				})

			ui.Box().
				Role(ui.RoleButton).
				Label("Next track").
				Focusable().
				Style(stTransportSide).
				OnClick(func() { a.nextTrack(a.playing.Peek()) }).
				Children(func() {
					ui.Icon(iconForward).Style(s.Width(17), s.Height(17))
				})
		})

		// 5. Volume cluster: speaker wireframe + "Volume 58%" / subtitle + white-thumb slider.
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
				ui.Text(func() string {
					if a.muted.Get() {
						return "Volume 0%"
					}
					return fmt.Sprintf("Volume %d%%", int(math.Round(a.volume.Get()*100)))
				}).Style(stVolTitle)
				ui.Text("Every note lands on the glass").Style(stVolSub, s.Margin(3, 0, 12, 0))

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

		// Generous bottom breathing room so waves reflect brightly on the obsidian glass.
		ui.Spacer()
	})
}

func (a *playerApp) buildRightColumn() {
	ui.Column().Style(stRightCol).Children(func() {
		// Eyebrow row: "NOW LISTENING" + whisper-quiet Albums switcher pill (hidden at rest
		// until hovered when only the built-in album exists; quietly shown once user albums exist).
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("NOW LISTENING").Style(stEyebrow)
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("Toggle albums").
				Focusable().
				Style(s.Dynamic(func() s.Attr {
					open := a.showAlbums.Get()
					count := len(a.albums(true))
					if open {
						return stAlbumToggleActive
					}
					if count > 1 {
						return stAlbumToggleVisible
					}
					return stHoverPill
				})).
				OnClick(a.toggleAlbums).
				Children(func() {
					ui.Icon(iconAlbums).Style(s.Width(10.5), s.Height(10.5))
					ui.Text(func() string {
						if a.showAlbums.Get() {
							return "Up next"
						}
						n := len(a.albums(true))
						if n > 1 {
							return fmt.Sprintf("Albums · %d", n)
						}
						return "Albums"
					}).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
				})
		})

		ui.Text(func() string { return a.currentTrack(true).title }).
			Style(stTrackTitle, s.Margin(8, 0, 0, 0))

		ui.Text(func() string { return a.currentTrack(true).subtitle() }).
			Style(stTrackSub, s.Margin(6, 0, 0, 0))

		// Two crisp metadata lines with mini wireframe icons.
		ui.Column().Style(s.Gap(7), s.Margin(20, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(iconSpeaker).Style(s.Width(13), s.Height(13), s.TextColor(colWhite82))
				ui.Text("Den speakers").Style(stMetaText)
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(iconHiRes).Style(s.Width(13), s.Height(13), s.TextColor(colWhite82))
				ui.Text(func() string { return a.currentTrack(true).quality }).Style(stMetaText)
			})
		})

		// Lower right section toggles seamlessly between "Up next" queue and "Albums" shelf.
		ui.Dynamic(func() {
			if a.showAlbums.Get() {
				a.buildAlbumsSection()
			} else {
				a.buildQueueSection()
			}
		})

		// Open lower pane reserved for the refracted black basalt stone & ripples.
		ui.Spacer()
	})
}

func (a *playerApp) buildQueueSection() {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(24, 0, 8, 0), s.Gap(6)).Children(func() {
			ui.Show(func() bool { return a.canGoBackToAlbums(true) }, func() {
				ui.Box().
					Role(ui.RoleButton).
					Label("Back to albums").
					Focusable().
					Style(stBackBtn).
					OnClick(a.backToAlbums).
					Children(func() {
						ui.Icon(iconBack).Style(s.Width(11), s.Height(11))
						ui.Text("Back").Style(s.FontSize(10.5), s.FontWeight(s.Medium))
					})
			})
			ui.Text("Up next").Style(stQueueHeading)
			ui.Show(func() bool { return a.loadingMsg.Get() != "" }, func() {
				ui.Text(a.loadingMsg).Style(s.FontSize(10.5), s.TextColor(colAmber), glassTextShadow)
			})
			ui.Spacer()
			ui.Box().
				Role(ui.RoleButton).
				Label("Import album folder").
				Focusable().
				Style(stHoverPill).
				OnClick(a.openFolderDialog).
				Children(func() {
					ui.Icon(iconFolder).Style(s.Width(10.5), s.Height(10.5))
					ui.Text("Folder").Style(s.FontSize(10.5), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Add audio files").
				Focusable().
				Style(stHoverPill).
				OnClick(a.openFilesDialog).
				Children(func() {
					ui.Icon(iconPlus).Style(s.Width(10), s.Height(10))
					ui.Text("Add").Style(s.FontSize(10.5), s.FontWeight(s.Medium))
				})
		})

		ui.Dynamic(func() {
			list := a.trackList(true)
			order := a.queueIndices(true)
			sv := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(196), s.Margin(0, -6, 0, -6))
			if len(order) > 4 {
				sv = sv.Mask(ui.Mask{Image: &scrollFadeMask})
			}
			sv.Children(func() {
				if len(order) == 0 {
					ui.Text("Single track in this album").Style(s.FontSize(12), s.TextColor(colWhite72), s.Padding(12, 8), glassTextShadow)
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
										ui.Icon(iconDisc).Style(s.Width(14), s.Height(14), s.TextColor(colWhite72))
									}
								})
								ui.Text(tr.title).Style(stQueueTitle)
								ui.Text(formatClock(tr.duration)).Style(stQueueDur)
							})
						// Subtle hairline divider between tracks (matches Swell's glass rule).
						ui.Box().Style(s.Height(0.75), s.Margin(0, 6, 0, 6), s.Background(colDivider))
					})
				}
			})
		})
	})
}

var scrollFadeMask = ui.LinearGradient{
	Angle: 180,
	From:  s.RGB(0, 0, 0),
	To:    s.Transparent,
	Start: 0.84,
	End:   1.0,
}

func (a *playerApp) buildAlbumsSection() {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(24, 0, 8, 0), s.Gap(6)).Children(func() {
			ui.Text("Albums").Style(stQueueHeading)
			ui.Show(func() bool { return a.loadingMsg.Get() != "" }, func() {
				ui.Text(a.loadingMsg).Style(s.FontSize(10.5), s.TextColor(colAmber), glassTextShadow)
			})
			ui.Spacer()
			ui.Dynamic(func() {
				a.tracksRev.Get()
				if len(a.libraryFolders) > 0 {
					ui.Box().
						Role(ui.RoleButton).
						Label("Rescan folders").
						Focusable().
						Style(stAlbumToggleVisible, s.Padding(4.5, 7)).
						OnClick(a.rescanFolders).
						Children(func() {
							ui.Icon(iconRefresh).Style(s.Width(11), s.Height(11))
						})
				}
			})
			ui.Box().
				Role(ui.RoleButton).
				Label("Import album folder").
				Focusable().
				Style(stAlbumToggleVisible).
				OnClick(a.openFolderDialog).
				Children(func() {
					ui.Icon(iconFolder).Style(s.Width(10.5), s.Height(10.5))
					ui.Text("Folder").Style(s.FontSize(10.5), s.FontWeight(s.Medium))
				})
			ui.Box().
				Role(ui.RoleButton).
				Label("Add audio files").
				Focusable().
				Style(stAlbumToggleVisible).
				OnClick(a.openFilesDialog).
				Children(func() {
					ui.Icon(iconPlus).Style(s.Width(10), s.Height(10))
					ui.Text("Files").Style(s.FontSize(10.5), s.FontWeight(s.Medium))
				})
		})

		// Artist filter chips (All · 周杰倫 · Beyond …) once more than one iTunes
		// artist catalog is on the shelf.
		ui.Dynamic(func() {
			all := a.albums(true)
			names, counts := albumCatalogs(all)
			if len(names) < 2 {
				return
			}
			current := a.albumFilter.Get()
			chip := func(label, value string) {
				st := stAlbumToggleVisible
				if current == value {
					st = stAlbumToggleActive
				}
				v := value
				ui.Box().
					Role(ui.RoleButton).
					Label("Filter " + label).
					Focusable().
					Style(st).
					OnClick(func() { a.albumFilter.Set(v) }).
					Children(func() {
						ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
					})
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Margin(0, 0, 8, 0)).Children(func() {
				chip(fmt.Sprintf("All · %d", len(all)), "")
				for _, n := range names {
					chip(fmt.Sprintf("%s · %d", n, counts[n]), n)
				}
			})
		})

		ui.Dynamic(func() {
			albums := filterAlbums(a.albums(true), a.albumFilter.Get())
			activeKey := a.activeAlbum.Get()
			sv := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(228), s.Margin(0, -8, 0, -8))
			if len(albums) > 4 {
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
					if album.badge != "" {
						meta += " · " + album.badge
					}
					trUnit := "tracks"
					if album.trackCount == 1 {
						trUnit = "track"
					}
					meta += fmt.Sprintf(" · %d %s", album.trackCount, trUnit)
					if album.remote {
						meta += " · 30s"
					}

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
										ui.Icon(iconDisc).Style(s.Width(18), s.Height(18), s.TextColor(colWhite72))
									}
								})
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(album.title).Style(stAlbumTitle)
									ui.Text(meta).Style(stAlbumMeta)
								})
								if !album.builtin && !album.remote {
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
	dur := a.duration.Peek().Seconds()
	pos := a.position.Peek().Seconds()
	frac := float32(0)
	if dur > 0 {
		frac = clamp01(float32(pos / dur))
	}
	trackH := float32(3.0)
	if a.hoverProg || a.draggingProg {
		trackH = 4.0
	}
	ty := r.Y + (r.H-trackH)*0.5
	p.Fill(ui.Rect{X: r.X, Y: ty, W: r.W, H: trackH}, colTrackBg, trackH*0.5)
	if fillW := r.W * frac; fillW > 0.5 {
		p.Fill(ui.Rect{X: r.X, Y: ty, W: fillW, H: trackH}, colProgressFg, trackH*0.5)
	}
	// Clean thumb-less rail at rest (matching Swell); subtle white bead appears on hover/scrub.
	if a.hoverProg || a.draggingProg {
		knob := float32(9.0)
		kx := r.X + r.W*frac - knob*0.5
		ky := r.Y + (r.H-knob)*0.5
		p.Shadow(ui.Rect{X: kx, Y: ky, W: knob, H: knob}, knob*0.5, 0, 1, 4, 0, rgba(0, 0, 0, 0.45))
		p.Fill(ui.Rect{X: kx, Y: ky, W: knob, H: knob}, colWhite, knob*0.5)
	}
}

func (a *playerApp) onProgressPointer(ev ui.PointerEvent) {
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
	frac := float32(a.effectiveVolume())
	trackH := float32(2.6)
	ty := r.Y + (r.H-trackH)*0.5
	p.Fill(ui.Rect{X: r.X, Y: ty, W: r.W, H: trackH}, colTrackBg, trackH*0.5)
	if fillW := r.W * frac; fillW > 0.5 {
		p.Fill(ui.Rect{X: r.X, Y: ty, W: fillW, H: trackH}, colProgressFg, trackH*0.5)
	}
	knob := float32(10.0)
	if a.hoverVol || a.draggingVol {
		knob = 12.0
	}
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
