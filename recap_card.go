package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// exportCalmCardDialog opens a native Save dialog and renders a 1080x1350 (4:5)
// portrait Karesansui liquid-glass focus summary card PNG suitable for sharing
// on Xiaohongshu, X, WeChat Moments, or desk-setup communities (zero QR clutter).
func (a *playerApp) exportCalmCardDialog() {
	if a.win == nil {
		return
	}
	defaultName := fmt.Sprintf("Swell-Focus-%s.png", time.Now().Format("2006-01-02"))
	todaySec := a.todayFocusSeconds(false)
	weekTotal, days, labels := a.weekFocusSeconds(false)
	sessions := a.totalSessions
	zh := a.isZH(false)
	sc := soundscapes[min(a.activeScene.Peek(), len(soundscapes)-1)]
	sceneName := sceneDisplayName(sc, zh)
	theme := themeByID(a.activeTheme.Peek())

	go func() {
		defPath := defaultName
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			defPath = filepath.Join(home, "Desktop", defaultName)
		}
		dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.win,
			Title:       "Export Swell Calm Recap Card",
			DefaultPath: defPath,
			Filters: []mygo.FileFilter{{
				Name:       "PNG Image",
				Extensions: []string{"png"},
				MIMETypes:  []string{"image/png"},
			}},
		})
		if err != nil || dst == "" {
			return
		}
		if err := renderCalmRecapCardPNG(dst, calmCardData{
			todaySec:  todaySec,
			weekSec:   weekTotal,
			days:      days,
			labels:    labels,
			sessions:  sessions,
			sceneName: sceneName,
			theme:     theme,
			zh:        zh,
			dateLabel: time.Now().Format("2006 · 01 · 02"),
		}); err != nil {
			if a.c != nil {
				a.c.Post(func() { a.c.Toast("Export failed: " + err.Error()) })
			}
			return
		}
		if a.c != nil {
			a.c.Post(func() {
				if a.isZH(false) {
					a.c.Toast("已导出专注回顾卡：" + filepath.Base(dst))
				} else {
					a.c.Toast("Saved Calm Card: " + filepath.Base(dst))
				}
			})
		}
	}()
}

type calmCardData struct {
	todaySec  int
	weekSec   int
	days      [7]int
	labels    [7]string
	sessions  int
	sceneName string
	theme     themeSpec
	zh        bool
	dateLabel string
}

// renderCalmRecapCardPNG renders a 1080x1350 (4:5) GPU liquid-glass recap card PNG.
func renderCalmRecapCardPNG(dst string, data calmCardData) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	garden := mustBitmap(gardenJPG)
	wf := newWaveField()
	wf.Drop(0.28, 0.78, 12.0, -0.78)
	for range 28 {
		wf.stepOnce()
	}
	wf.Drop(0.72, 0.74, 10.5, -0.62)
	for range 18 {
		wf.stepOnce()
	}
	wf.Upload()

	vals := glassShader.NewValues()
	uCardRect := glassShader.Uniform("CardRect")
	uRadius := glassShader.Uniform("Radius")
	uParallax := glassShader.Uniform("Parallax")
	uWaveGain := glassShader.Uniform("WaveGain")
	uGlow := glassShader.Uniform("Glow")
	uThemeTint := glassShader.Uniform("ThemeTint")
	uObsidianCol := glassShader.Uniform("ObsidianCol")
	uRimTint := glassShader.Uniform("RimTint")

	const (
		cardW = 1080
		cardH = 1350
	)
	var glassEl ui.Element

	maxDay := 1800
	for _, d := range data.days {
		if d > maxDay {
			maxDay = d
		}
	}

	eyebrow := "FOCUS RECAP · LOCAL ONLY"
	lblToday, lblWeek, lblSess, lblScene := "Today", "7-Day Total", "Sessions", "Favorite Soundscape"
	tagline := "Every note lands on the glass."
	if data.zh {
		eyebrow = "心流专注回顾 · 本地数据"
		lblToday, lblWeek, lblSess, lblScene = "今日专注", "近 7 日累计", "心流回合", "常用声景"
		tagline = "每一颗音符落在玻璃上。"
	}

	viewFn := func(_ render.Frame) {
		ui.Box().
			Style(stFill, s.Align(s.Center), s.Justify(s.Center)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				cb := glassEl.Bounds()
				rect := ui.Rect{X: cb.X - r.X, Y: cb.Y - r.Y, W: cb.W, H: cb.H}
				if rect.W <= 1 {
					rect = ui.Rect{X: 110, Y: 140, W: 860, H: 1070}
				}
				vals.
					Vec4(uCardRect, rect.X, rect.Y, rect.W, rect.H).
					Float(uRadius, 44).
					Vec2(uParallax, 0, 0).
					Float(uWaveGain, 1.0).
					Float(uGlow, 0.48).
					Vec4(uThemeTint, data.theme.tintRGB[0], data.theme.tintRGB[1], data.theme.tintRGB[2], data.theme.sunLift).
					Vec4(uObsidianCol, data.theme.obsidianRGB[0], data.theme.obsidianRGB[1], data.theme.obsidianRGB[2], 0.72).
					Vec4(uRimTint, data.theme.rimRGB[0], data.theme.rimRGB[1], data.theme.rimRGB[2], 1.0)
				glassShader.Draw(p, r, shader.Options{
					Values: vals,
					Images: [4]*ui.Bitmap{garden, wf.bmp},
				})
			}).
			Children(func() {
				glassEl = ui.Column().
					Style(
						s.Width(860),
						s.Height(1070),
						s.Radius(44),
						s.Padding(68, 66, 62, 66),
						s.Justify(s.SpaceBetween),
					).
					Children(func() {
						// Top header
						ui.Column().Style(s.Gap(12)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
								ui.Text(eyebrow).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.LetterSpacing(2.2), s.TextColor(colWhite72), glassTextShadow)
								ui.Spacer()
								ui.Text(data.dateLabel).Style(s.FontSize(15), s.FontWeight(s.Medium), s.TextColor(colWhite72), s.FontFeatures("tnum"), glassTextShadow)
							})
							ui.Text(formatFocusDuration(data.weekSec, data.zh)).Style(s.FontSize(82), s.FontWeight(s.Bold), s.LetterSpacing(-2.0), s.TextColor(colAmber), s.FontFeatures("tnum"), obsidianTextShadow)
							ui.Text(lblWeek).Style(s.FontSize(22), s.FontWeight(s.Medium), s.TextColor(colWhite82), glassTextShadow)
						})

						// Middle metrics + 7-day calm bar chart
						ui.Column().Style(s.Gap(36)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(20)).Children(func() {
								metricBox := func(val, lbl string) {
									ui.Column().Style(
										s.Grow(1),
										s.Padding(22, 24),
										s.Radius(20),
										s.Background(rgba(10, 11, 13, 0.44)),
										s.BorderWidth(1),
										s.BorderColor(rgba(255, 255, 255, 0.16)),
										s.Gap(6),
									).Children(func() {
										ui.Text(val).Style(s.FontSize(34), s.FontWeight(s.Semibold), s.TextColor(colWhite), s.FontFeatures("tnum"))
										ui.Text(lbl).Style(s.FontSize(15), s.TextColor(colWhite72))
									})
								}
								metricBox(formatFocusDuration(data.todaySec, data.zh), lblToday)
								metricBox(fmt.Sprintf("%d", data.sessions), lblSess)
								metricBox(data.sceneName, lblScene)
							})

							ui.Row().
								Style(
									s.Width(s.Fill),
									s.Height(210),
									s.Padding(26, 40, 22, 40),
									s.Radius(24),
									s.Background(rgba(10, 11, 13, 0.36)),
									s.BorderWidth(1),
									s.BorderColor(rgba(255, 255, 255, 0.14)),
									s.Align(s.End),
									s.Justify(s.SpaceBetween),
								).
								Children(func() {
									for i := range 7 {
										barH := float32(18 + 114*float64(data.days[i])/float64(maxDay))
										c := rgba(255, 255, 255, 0.48)
										if i == 6 {
											c = colAmber
										}
										ui.Column().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
											ui.Box().Style(s.Width(24), s.Height(barH), s.Radius(12), s.Background(c))
											ui.Text(data.labels[i]).Style(s.FontSize(16), s.FontWeight(s.Medium), s.TextColor(colWhite72))
										})
									}
								})
						})

						// Sacred open ripple band + serene bottom wordmark
						ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Margin(120, 0, 0, 0)).Children(func() {
							ui.Column().Style(s.Gap(4)).Children(func() {
								ui.Text("Swell").Style(s.FontSize(30), s.FontWeight(s.Bold), s.TextColor(colWhite), glassTextShadow)
								ui.Text(tagline).Style(s.FontSize(16), s.TextColor(colWhite72), glassTextShadow)
							})
							ui.Spacer()
							ui.Text(themeDisplayName(data.theme, data.zh)).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(colAmber), glassTextShadow)
						})
					})
			})
	}

	tmpDir, err := os.MkdirTemp("", "swell-recap-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	pattern := filepath.Join(tmpDir, "card_%02d.png")
	comp := render.Composition{
		Width:      cardW,
		Height:     cardH,
		FPS:        30,
		Frames:     2,
		Scale:      1,
		Dark:       true,
		Background: s.Hex("#2d2f31"),
		View:       viewFn,
	}
	if err := render.Images(context.Background(), comp, pattern, render.Options{
		Renderer: render.GPU,
		Workers:  1,
	}); err != nil {
		return err
	}

	var picked string
	for _, cand := range []string{fmt.Sprintf(pattern, 2), fmt.Sprintf(pattern, 1), fmt.Sprintf(pattern, 0)} {
		if _, statErr := os.Stat(cand); statErr == nil {
			picked = cand
			break
		}
	}
	if picked == "" {
		return fmt.Errorf("recap card renderer produced no frame")
	}
	raw, err := os.ReadFile(picked)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o644)
}
