//go:build windows

package main

import (
	"fmt"
	"image"
	"math"

	"github.com/egoist/mygo"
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

	closed bool
	unsub  []func()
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
			a.window.Invalidate()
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

func (ov *screenshotOverlay) view(c *ui.Context) {
	t := minimalTheme(c)
	viewW, viewH := c.Size()
	root := ui.Box(c).Fill().Focusable().AutoFocus().Cursor(ui.CursorCrosshair)
	if root.Shortcut(0, ui.KeyEscape) {
		ov.close()
		return
	}
	root.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEscape {
				ov.close()
				return true
			}
		case ui.InputPointerDown:
			if ev.Button == 1 {
				ov.close()
				return true
			}
			if ev.Button == 0 {
				ov.selecting = true
				ov.startX, ov.startY = ev.X, ev.Y
				ov.curX, ov.curY = ev.X, ev.Y
				return true
			}
		case ui.InputPointerMove:
			if ov.selecting {
				ov.curX, ov.curY = ev.X, ev.Y
				return true
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && ov.selecting {
				ov.curX, ov.curY = ev.X, ev.Y
				ov.selecting = false
				ov.commit(viewW, viewH)
				return true
			}
		}
		return false
	})

	accent := colorToken(c, "Accent")
	// Dim and frame between the frozen screen and the hint cards. Painting
	// this over the root would also darken the hint and size badge.
	drawSelection := func(p *ui.Painter, r ui.Rect) {
		dim := colorToken(c, "Scrim").Alpha(0.42)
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
		p.Stroke(ui.Rect{X: x0 - 1, Y: y0 - 1, W: sw + 2, H: sh + 2}, colorToken(c, "Shadow").Alpha(.28), 0, 1)
		p.Stroke(sel, accent, 0, 1.5)
	}

	root.Children(func() {
		if ov.bitmap != nil {
			ui.Image(c, ov.bitmap).Fill().Fit(ui.FillBox)
		}
		ui.Box(c).Absolute().Left(0).Top(0).Width(viewW).Height(viewH).PassThrough().AccessHidden(true).Draw(drawSelection)
		card := func(e ui.Element, label string) {
			e.Padding(metric("Space/8"), metric("Space/12")).Radius(metric("Radius/Control")).AlignItems(ui.Center).
				Background(t.Surface.Alpha(.96)).Shadow(0, 4, 16, 0, colorToken(c, "Shadow").Alpha(.16)).PassThrough().Label(label)
		}
		if !ov.selecting {
			ui.Row(c).Absolute().Top(metric("Space/16")).Left(0).Width(viewW).Justify(ui.Center).PassThrough().Children(func() {
				hint := ui.Row(c).Gap(metric("Space/8"))
				card(hint, tr("截图提示"))
				hint.Children(func() {
					ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
						drawIcon(p, r, "screenshot", colorToken(c, "Secondary"))
					})
					ui.Text(c, tr("拖动选择翻译区域 · 右键或 Esc 取消")).FontSize(metric("Type/Label")).TextColor(t.Text).SingleLine()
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
				badge := ui.Row(c).Absolute().Left(float32(math.Round(float64(badgeX)))).Top(float32(math.Round(float64(badgeY)))).Height(badgeH)
				card(badge, tr("选区尺寸"))
				badge.Padding(0, metric("Space/8")).Radius(metric("Radius/Control"))
				badge.Children(func() {
					ui.Text(c, fmt.Sprintf("%d × %d", region.Width, region.Height)).FontSize(metric("Type/Label")).TextColor(t.Text).SingleLine()
				})
			}
		}
	})
}
