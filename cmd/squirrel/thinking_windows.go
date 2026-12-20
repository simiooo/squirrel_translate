//go:build windows

package main

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	thoughtFade = 180 * time.Millisecond
	// thoughtRows is how many of the latest reasoning rows stay readable.
	// The older row fades towards the top, so the preview reads as a
	// continuous stream rather than a hard-clipped fragment.
	thoughtRows = 2
	// thoughtShimmer and thoughtSpin are the periods of the status label's
	// highlight sweep and the progress ring's rotation.
	thoughtShimmer = 1600 * time.Millisecond
	thoughtSpin    = 900 * time.Millisecond
	// thoughtTextAlpha de-emphasizes reasoning against the full-ink answer.
	thoughtTextAlpha = .72
)

// Cache only a bounded tail of the reasoning. Shape it with the native text
// engine so the visible rows respect wrapping, graphemes and bidi text.
type thoughtLine struct {
	text      string
	width     float32
	font      ui.Font
	layout    *ui.TextLayout
	lastRow   ui.Rect
	appeared  time.Time // when the preview first appeared (fade in)
	slid      time.Time // when the latest row started sliding in
	slideFrom float32   // vertical offset the latest slide starts from
	frame     *ui.Signal[int]
	ticking   bool
}

// thoughtTail keeps the readable end of the reasoning: at most 4096 bytes,
// lightweight Markdown markers removed and blank lines collapsed, so
// paragraphs flow as consecutive rows instead of replacing each other.
func thoughtTail(text string) string {
	if len(text) > 4096 {
		start := len(text) - 4096
		for start < len(text) && !utf8.RuneStart(text[start]) {
			start++
		}
		text = text[start:]
	}
	lines := strings.Split(text, "\n")
	out := lines[:0]
	for _, l := range lines {
		l = strings.TrimSpace(l)
		l = strings.TrimSpace(strings.TrimLeft(l, "#>"))
		l = strings.NewReplacer("**", "", "__", "", "`", "").Replace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// thoughtPitch is the distance between shaped rows, so the preview window
// always shows whole rows rather than slivers of neighbouring ones.
func thoughtPitch(layout *ui.TextLayout, fallback float32) float32 {
	lines := layout.Lines
	if len(lines) >= 2 {
		if pitch := lines[1].Y - lines[0].Y; pitch > 0 {
			return pitch
		}
	}
	if len(lines) == 1 && lines[0].Height > 0 {
		return lines[0].Height
	}
	return fallback
}

func easeOut(k float32) float32 {
	k = min(1, max(0, k))
	return 1 - (1-k)*(1-k)*(1-k)
}

// view renders the reasoning state: a progress ring and a softly shimmering
// status, then the latest reasoning rows in a lighter gray. New rows slide up
// instead of jumping, and the previous row fades out at the top.
func (line *thoughtLine) bump() {
	if line == nil || line.frame == nil {
		return
	}
	line.frame.Update(func(n int) int { return n + 1 })
}

func (line *thoughtLine) view(reasoning, status string, available float32) {
	c := ui.Current()
	if line.frame == nil {
		line.frame = ui.NewSignal(0)
	}
	frame := line.frame
	ui.Dynamic(func() {
		_ = frame.Get()
		_ = c.Theme()
		_ = c.Preferences()
		line.render(c, reasoning, status, available)
	})
}

func (line *thoughtLine) render(c *ui.Context, reasoning, status string, available float32) {
	space, theme := uiSpacing.Translation, c.Theme()
	width := available
	if width <= 0 {
		width = c.Size().Get().Width
	}
	indicator := metric("Icon/Size") - 2
	textX := indicator + space.LoadingGap
	textW := max(1, width-textX)
	font := ui.Font{Family: theme.Font, Size: metric("Type/Body"), Lang: c.Locale()}
	rowH := font.Size * space.LoadingLineHeight
	if line.layout != nil && line.font == font {
		rowH = thoughtPitch(line.layout, rowH)
	}
	boxH := thoughtRows * rowH
	now, motion := c.Now(), !c.Preferences().ReduceMotion
	text := thoughtTail(reasoning)

	if line.layout == nil || text != line.text || textW != line.width || font != line.font {
		attrs := s.Of(s.Font(font.Family), s.FontSize(font.Size))
		layout := ui.ShapeText(text, attrs, textW)
		x, y, h := layout.CaretAt(ui.TextCaretPosition{Index: utf8.RuneCountInString(text), Affinity: ui.TextUpstream})
		last := ui.Rect{X: x, Y: y, W: 0, H: h}
		rowH = thoughtPitch(layout, font.Size*space.LoadingLineHeight)
		boxH = thoughtRows * rowH
		switch {
		case text == "":
			line.appeared, line.slid, line.slideFrom = time.Time{}, time.Time{}, 0
		case line.text == "" || line.layout == nil:
			line.appeared, line.slid, line.slideFrom = now, time.Time{}, 0
		case textW == line.width && last.Y > line.lastRow.Y:
			// A new row: carry any unfinished slide so motion stays continuous.
			before := min(0, boxH-(line.lastRow.Y+line.lastRow.H))
			after := min(0, boxH-(last.Y+last.H))
			if shift := before - after; shift > 0 {
				residual := float32(0)
				if !line.slid.IsZero() {
					residual = line.slideFrom * (1 - easeOut(float32(now.Sub(line.slid))/float32(thoughtFade)))
				}
				line.slideFrom, line.slid = min(boxH, shift+residual), now
			}
		}
		line.text, line.width, line.font = text, textW, font
		line.layout, line.lastRow = layout, last
	}

	alpha, slide := float32(1), float32(0)
	animating := false
	if motion && text != "" {
		if line.appeared.IsZero() {
			line.appeared = now
		}
		alpha = easeOut(float32(now.Sub(line.appeared)) / float32(thoughtFade))
		if alpha < 1 {
			animating = true
		}
		if !line.slid.IsZero() {
			k := float32(now.Sub(line.slid)) / float32(thoughtFade)
			slide = line.slideFrom * (1 - easeOut(k))
			if k < 1 {
				animating = true
			}
		}
	}
	if animating && !line.ticking && line.frame != nil {
		line.ticking = true
		frame := line.frame
		c.After(16*time.Millisecond, func() {
			line.ticking = false
			frame.Update(func(n int) int { return n + 1 })
		})
	}
	if text != "" {
		status = tr("思考中")
	}

	ui.Column().Style(s.Gap(metric("Space/4")), s.NoShrink(true), s.MinWidth(0)).Children(func() {
		thinkingStatus(status)
		if text == "" {
			return
		}
		layout, last := line.layout, line.lastRow
		contentH := last.Y + last.H
		offset := min(0, boxH-contentH) + slide
		ui.Row().Style(s.Height(boxH), s.NoShrink(true), s.MinWidth(0), s.Opacity(alpha)).Children(func() {
			// Keep the thought column aligned with the status label without a
			// decorative guide rule.
			ui.Box().Style(s.Width(textX), s.Height(boxH), s.NoShrink(true)).AccessHidden(true)
			preview := ui.Box().Style(s.Width(textW), s.Height(boxH), s.Overflow(s.Clip)).Label(tr("最新思考"))
			if contentH > rowH*1.25 {
				// Fade the older row; keep the newest row fully legible.
				black := s.RGB(0, 0, 0)
				preview.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: black.Alpha(.28), At: 0}, {Color: black, At: .55}}}})
			}
			preview.Children(func() {
				// Clip applies to descendants; keep the custom drawing inside it.
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Text(layout, r.X, r.Y+offset, s.Palette.TextMuted.Alpha(thoughtTextAlpha))
				})
			})
		})
	})
}

// thinkingStatus is the compact progress line shared by every translation
// surface: a rotating ring and a status whose highlight sweeps across it.
func thinkingStatus(label string) {
	space := uiSpacing.Translation
	ui.Row().Style(s.Gap(space.LoadingGap), s.Align(s.Center), s.NoShrink(true), s.Height(metric("Type/Label")*space.LoadingLineHeight)).Children(func() {
		thinkingRing(metric("Icon/Size") - 2)
		thinkingLabel(label)
	})
}

func thinkingRing(size float32) {
	track, accent := colorToken("Rule"), colorToken("Accent")
	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		turn := float32(0.12)
		if !p.ReduceMotion() {
			p.RepaintNext()
			turn = float32(math.Mod(float64(p.Now().UnixNano())/float64(thoughtSpin), 1))
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius, stroke := r.W/2-1, float32(1.5)
		var ring ui.Path
		ring.Circle(cx, cy, radius)
		p.StrokePath(&ring, stroke, track)
		var arc ui.Path
		arc.Circle(cx, cy, radius).Trim(0, .28)
		p.Transform(ui.Rotation(turn*360).Around(cx, cy), func() { p.StrokePath(&arc, stroke, accent) })
	})
}

func thinkingLabel(label string) {
	c := ui.Current()
	size := metric("Type/Label")
	font := ui.Untrack(func() string { return c.Theme().Font })
	layout := ui.ShapeText(label, s.Of(s.Font(font), s.FontSize(size), s.SingleLine(true)), 0)
	ui.Box().Style(s.NoShrink(true), s.Width(layout.Width), s.Height(layout.Height)).Children(func() {
		ui.Text(label).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		if ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
			return
		}
		base, strong := s.Palette.TextMuted, s.Palette.Text
		text := label
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(layout.Width), s.Height(layout.Height)).PassThrough(true).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			p.RepaintNext()
			phase := float32(math.Mod(float64(p.Now().UnixNano())/float64(thoughtShimmer), 1))
			center := -0.35 + 1.7*phase
			runes := []rune(text)
			total := float32(max(1, len(runes)))
			p.TextColored(layout, r.X, r.Y, base, func(i int) (s.Color, bool) {
				d := float32(math.Abs(float64(float32(i)/total - center)))
				if d < .35 {
					return base.Mix(strong, 1-d/.35), true
				}
				return base, false
			})
		})
	})
}
