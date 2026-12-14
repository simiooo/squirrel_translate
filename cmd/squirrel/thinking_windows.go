//go:build windows

package main

import (
	"math"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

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
	lines := layout.Lines()
	if len(lines) >= 2 {
		if pitch := lines[1].Rect.Y - lines[0].Rect.Y; pitch > 0 {
			return pitch
		}
	}
	if len(lines) == 1 && lines[0].Rect.H > 0 {
		return lines[0].Rect.H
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
func (line *thoughtLine) view(c *ui.Context, reasoning, status string, available float32) {
	space, theme := uiSpacing.Translation, c.Theme()
	width := available
	if width <= 0 {
		width, _ = c.Size()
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
		layout := ui.ShapeText(text, font, textW)
		units := 0
		for _, r := range text {
			units += utf16.RuneLen(r)
		}
		last := layout.CaretAt(ui.TextCaretPosition{Index: units, Affinity: ui.TextUpstream})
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
	if motion && text != "" {
		alpha = easeOut(float32(now.Sub(line.appeared)) / float32(thoughtFade))
		if !line.slid.IsZero() {
			k := float32(now.Sub(line.slid)) / float32(thoughtFade)
			slide = line.slideFrom * (1 - easeOut(k))
			if k < 1 {
				c.AnimationFrame()
			}
		}
		if alpha < 1 {
			c.AnimationFrame()
		}
	}
	if text != "" {
		status = tr("思考中")
	}

	ui.Column(c).Gap(metric("Space/4")).Shrink(0).MinWidth(0).Children(func() {
		thinkingStatus(c, status)
		if text == "" {
			return
		}
		layout, last := line.layout, line.lastRow
		contentH := last.Y + last.H
		offset := min(0, boxH-contentH) + slide
		ui.Row(c).Height(boxH).Shrink(0).MinWidth(0).Opacity(alpha).Children(func() {
			// Keep the thought column aligned with the status label without a
			// decorative guide rule.
			ui.Box(c).Width(textX).Height(boxH).Shrink(0).AccessHidden(true)
			preview := ui.Box(c).Width(textW).Height(boxH).Clip().Label(tr("最新思考"))
			if contentH > rowH*1.25 {
				// Fade the older row; keep the newest row fully legible.
				black := ui.RGB(0, 0, 0)
				preview.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: black.Alpha(.28), At: 0}, {Color: black, At: .55}}})
			}
			preview.Children(func() {
				// Clip applies to descendants; keep the custom drawing inside it.
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
					p.TextLayout(layout, r.X, r.Y+offset, theme.TextMuted.Alpha(thoughtTextAlpha))
				})
			})
		})
	})
}

// thinkingStatus is the compact progress line shared by every translation
// surface: a rotating ring and a status whose highlight sweeps across it.
func thinkingStatus(c *ui.Context, label string) {
	space := uiSpacing.Translation
	ui.Row(c).Gap(space.LoadingGap).AlignItems(ui.Center).Shrink(0).Height(metric("Type/Label") * space.LoadingLineHeight).Children(func() {
		thinkingRing(c, metric("Icon/Size")-2)
		thinkingLabel(c, label)
	})
}

func thinkingRing(c *ui.Context, size float32) {
	motion := !c.Preferences().ReduceMotion
	turn := float32(0.12)
	if motion {
		c.AnimationFrame()
		turn = float32(math.Mod(float64(c.Now().UnixNano())/float64(thoughtSpin), 1))
	}
	track, accent := colorToken(c, "Rule"), colorToken(c, "Accent")
	ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius, stroke := r.W/2-1, float32(1.5)
		var ring ui.Path
		ring.Circle(cx, cy, radius)
		p.StrokePath(&ring, stroke, track)
		var arc ui.Path
		arc.Circle(cx, cy, radius).Trim(0, .28)
		p.Transform(ui.Rotation(turn*360), cx, cy, func() { p.StrokePath(&arc, stroke, accent) })
	})
}

func thinkingLabel(c *ui.Context, label string) {
	t := c.Theme()
	size := metric("Type/Label")
	ui.Box(c).Shrink(0).Children(func() {
		ui.Text(c, label).FontSize(size).TextColor(t.TextMuted).SingleLine()
		if c.Preferences().ReduceMotion {
			return
		}
		c.AnimationFrame()
		phase := float32(math.Mod(float64(c.Now().UnixNano())/float64(thoughtShimmer), 1))
		center := -0.35 + 1.7*phase
		at := func(v float32) float32 { return min(1, max(0, v)) }
		black := ui.RGB(0, 0, 0)
		ui.Text(c, label).FontSize(size).TextColor(t.Text).SingleLine().
			Absolute().Left(0).Top(0).PassThrough().AccessHidden(true).
			MaskLinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: at(center - .35)},
				{Color: black, At: at(center)},
				{Color: ui.Transparent, At: at(center + .35)},
			}})
	})
}
