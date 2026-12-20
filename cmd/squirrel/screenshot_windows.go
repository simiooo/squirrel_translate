//go:build windows

package main

import (
	"image"
	"math"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/native"
)

const screenshotMaxEdge = 2560
const screenshotContextMaxEdge = 2560

type screenshotOverlay struct {
	app          *application
	window       *mygo.Window
	raw          *image.RGBA
	bitmap       *ui.Bitmap
	screenBounds core.Rect

	selecting bool
	startX    float32
	startY    float32
	curX      float32
	curY      float32

	rev    *ui.Signal[int]
	closed bool
	unsub  []func()
}

func (ov *screenshotOverlay) bump() {
	if ov == nil {
		return
	}
	if ov.rev == nil {
		ov.rev = ui.NewSignal(0)
		return
	}
	ov.rev.Update(func(n int) int { return n + 1 })
}

func (a *application) startScreenshot() {
	if a.quitting {
		return
	}
	a.closeToolbar()
	a.closeScreenshot()

	img, bounds, err := native.CaptureVirtualScreen()
	if err != nil {
		a.status = err.Error()
		if a.window != nil {
			a.window.Update(func() { a.bump() })
		} else {
			a.bump()
		}
		return
	}
	ov := &screenshotOverlay{
		app:          a,
		raw:          img,
		bitmap:       ui.NewBitmap(img),
		screenBounds: bounds,
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         tr("截图翻译"),
		Width:         max(320, bounds.Width),
		Height:        max(240, bounds.Height),
		Hidden:        true,
		Frameless:     true,
		DisableResize: true,
		DisableShadow: true,
		AlwaysOnTop:   true,
		SkipTaskbar:   true,
		Content:       ui.View(ov.view),
	})
	_ = w.SetIcon(appIconPNG)
	ov.window = w
	a.screenshot = ov
	ov.unsub = append(ov.unsub, w.OnClosed(ov.release))
	native.PlaceOverlay(w.NativeHandle(), bounds)
	w.Show()
	w.Focus()
}

func (a *application) closeScreenshot() {
	if a.screenshot != nil {
		a.screenshot.close()
	}
}

func (ov *screenshotOverlay) close() {
	if ov.closed {
		return
	}
	w := ov.window
	ov.release()
	if w != nil && !w.IsDestroyed() {
		w.Destroy()
	}
}

// release drops every large pixel buffer, GPU bitmap handle, and listener
// reference deterministically so closing the overlay never leaks memory.
func (ov *screenshotOverlay) release() {
	if ov.closed {
		return
	}
	ov.closed = true
	for _, off := range ov.unsub {
		if off != nil {
			off()
		}
	}
	ov.unsub = nil
	ov.raw = nil
	ov.bitmap = nil
	ov.window = nil
	if ov.app != nil && ov.app.screenshot == ov {
		ov.app.screenshot = nil
	}
}

func (ov *screenshotOverlay) commit(viewW, viewH float32) {
	if ov.closed || ov.raw == nil {
		ov.close()
		return
	}
	region := native.MapOverlayRegion(ov.startX, ov.startY, ov.curX, ov.curY, viewW, viewH, ov.screenBounds)
	pngBytes, clamped, err := native.CropScreenshotPNG(ov.raw, ov.screenBounds, region, screenshotMaxEdge)
	var contextPNG []byte
	if err == nil {
		monitor, _ := native.WorkArea(clamped.X+clamped.Width/2, clamped.Y+clamped.Height/2)
		contextRegion := native.ExpandedCaptureRegion(clamped, ov.screenBounds, monitor)
		if contextRegion != clamped {
			if context, _, contextErr := native.CropScreenshotPNG(ov.raw, ov.screenBounds, contextRegion, screenshotContextMaxEdge); contextErr == nil {
				contextPNG = context
			}
		}
	}
	app := ov.app
	ov.close()
	if err != nil || len(pngBytes) == 0 || app == nil {
		return
	}
	app.openScreenshotTranslation(pngBytes, contextPNG, clamped)
}

func (ov *screenshotOverlay) view() {
	c := ui.Current()
	if ov.rev == nil {
		ov.rev = ui.NewSignal(0)
	}
	rev := ov.rev
	// Keep the pointer target mounted across selection updates so a drag keeps
	// receiving moves after the visual subtree is rebuilt.
	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorCrosshair)).Focusable().AutoFocus()
	ui.Shortcut(0, ui.KeyEscape, func() {
		ov.close()
	})
	root.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 1 {
				ov.close()
				return
			}
			if ev.Button == 0 {
				ov.selecting = true
				ov.startX, ov.startY = ev.X, ev.Y
				ov.curX, ov.curY = ev.X, ev.Y
				ov.bump()
			}
		case ui.PointerMove:
			if ov.selecting {
				ov.curX, ov.curY = ev.X, ev.Y
				ov.bump()
			}
		case ui.PointerRelease:
			if ev.Button == 0 && ov.selecting {
				ov.curX, ov.curY = ev.X, ev.Y
				ov.selecting = false
				size := c.Size().Get()
				ov.commit(size.Width, size.Height)
			}
		case ui.PointerCancel:
			if ov.selecting {
				ov.selecting = false
				ov.bump()
			}
		}
	})
	root.Children(func() {
		ui.Dynamic(func() {
			_ = rev.Get()
			_ = c.Size().Get()
			_ = c.Theme()
			_ = c.Preferences()
			ov.render(c)
		})
	})
}

func (ov *screenshotOverlay) render(c *ui.Context) {
	t := minimalTheme()
	size := c.Size().Get()
	viewW, viewH := size.Width, size.Height
	accent := colorToken("Accent")
	// Dim and frame between the frozen screen and the hint cards. Painting
	// this over the root would also darken the hint and size badge.
	drawSelection := func(p *ui.Painter, r ui.Rect) {
		dim := colorToken("Scrim").Alpha(0.42)
		if !ov.selecting {
			p.Fill(r, dim, 0)
			return
		}
		x0 := max(r.X, min(ov.startX, ov.curX))
		y0 := max(r.Y, min(ov.startY, ov.curY))
		x1 := min(r.X+r.W, max(ov.startX, ov.curX))
		y1 := min(r.Y+r.H, max(ov.startY, ov.curY))
		sw, sh := max(float32(0), x1-x0), max(float32(0), y1-y0)
		// Dim the four bands outside the selected rectangle so the captured
		// content stays crisp inside the frame.
		if y0 > r.Y {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: y0 - r.Y}, dim, 0)
		}
		if y1 < r.Y+r.H {
			p.Fill(ui.Rect{X: r.X, Y: y1, W: r.W, H: r.Y + r.H - y1}, dim, 0)
		}
		if x0 > r.X && sh > 0 {
			p.Fill(ui.Rect{X: r.X, Y: y0, W: x0 - r.X, H: sh}, dim, 0)
		}
		if x1 < r.X+r.W && sh > 0 {
			p.Fill(ui.Rect{X: x1, Y: y0, W: r.X + r.W - x1, H: sh}, dim, 0)
		}
		if sw < 2 || sh < 2 {
			return
		}
		sel := ui.Rect{X: x0, Y: y0, W: sw, H: sh}
		// A dark hairline keeps the accent outline visible over light content.
		p.Border(ui.Rect{X: x0 - 1, Y: y0 - 1, W: sw + 2, H: sh + 2}, colorToken("Shadow").Alpha(.28), 1, 0)
		p.Border(sel, accent, 1.5, 0)
	}

	if ov.bitmap != nil {
		ui.Image(ov.bitmap).Fit(ui.FillBox).Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(viewW), s.Height(viewH)).PassThrough(true).AccessHidden(true).Draw(drawSelection)
	card := func(e ui.Element, label string) {
		e.Style(
			s.Padding(metric("Space/8"), metric("Space/12")),
			s.Radius(metric("Radius/Control")),
			s.Align(s.Center),
			s.Background(t.Surface.Alpha(.96)),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: colorToken("Shadow").Alpha(.16)}),
		).PassThrough(true).Label(label)
	}
	if !ov.selecting {
		ui.Row().Style(s.Position(s.Absolute), s.Top(metric("Space/16")), s.Left(0), s.Width(viewW), s.Justify(s.Center)).PassThrough(true).Children(func() {
			hint := ui.Row().Style(s.Gap(metric("Space/8")))
			card(hint, tr("截图提示"))
			hint.Children(func() {
				ui.Box().Style(s.Width(metric("Icon/Size")), s.Height(metric("Icon/Size")), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
					drawIcon(p, r, "screenshot", colorToken("Secondary"))
				})
				ui.Text(tr("拖动选择翻译区域 · 右键或 Esc 取消")).Style(s.FontSize(metric("Type/Label")), s.TextColor(t.Text), s.SingleLine(true))
			})
		})
	} else {
		region := native.MapOverlayRegion(ov.startX, ov.startY, ov.curX, ov.curY, viewW, viewH, ov.screenBounds)
		if region.Width >= 2 && region.Height >= 2 {
			gap := metric("Space/8")
			badgeH := metric("Control/Height") - 4
			badgeX := max(gap, min(min(ov.startX, ov.curX), viewW-120))
			badgeY := min(ov.startY, ov.curY) - badgeH - gap
			if badgeY < gap {
				badgeY = min(viewH-badgeH-gap, max(ov.startY, ov.curY)+gap)
			}
			badge := ui.Row().Style(s.Position(s.Absolute), s.Left(float32(math.Round(float64(badgeX)))), s.Top(float32(math.Round(float64(badgeY)))), s.Height(badgeH))
			card(badge, tr("选区尺寸"))
			badge.Style(s.Padding(0, metric("Space/8")), s.Radius(metric("Radius/Control")))
			badge.Children(func() {
				ui.Textf("%d × %d", region.Width, region.Height).Style(s.FontSize(metric("Type/Label")), s.TextColor(t.Text), s.SingleLine(true))
			})
		}
	}
}
