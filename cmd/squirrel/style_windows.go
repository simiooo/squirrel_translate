//go:build windows

package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// One palette and one set of control metrics for every application surface.
// The base controls retain their keyboard, focus and accessibility behavior.
func minimalTheme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if appearance == "浅色" {
		t.Dark = false
	} else if appearance == "深色" {
		t.Dark = true
	}
	t.Radius = metric("Radius/Control")
	t.FontSize = metric("Type/Body")
	t.Font = "Segoe UI Variable Text, Microsoft YaHei UI, Microsoft YaHei, sans-serif"
	t.Spacing = uiSpacing.Controls.Unit
	t.Background = colorToken(c, "Canvas")
	t.Surface = colorToken(c, "Surface")
	t.SurfaceHover = colorToken(c, "Hover")
	t.SurfacePressed = colorToken(c, "Pressed")
	t.Border = colorToken(c, "Rule")
	t.Text = colorToken(c, "Text")
	t.TextMuted = colorToken(c, "Muted")
	t.Accent = colorToken(c, "Accent")
	t.AccentHover = t.Accent
	t.AccentPressed = t.Accent
	t.AccentText = t.Background
	t.Success = colorToken(c, "Success")
	t.Danger = colorToken(c, "Danger")
	t.Selection = colorToken(c, "Selection")
	t.Focus = colorToken(c, "Focus")
	t.Scrollbar = colorToken(c, "Border").Alpha(.6)
	t.ScrollbarWidth = 4
	c.SetTheme(&t)
	return c.Theme()
}

func textButton(c *ui.Context, label string, icon ...string) ui.Element {
	return toneButton(c, label, neutralAction, icon...)
}
func toneButton(c *ui.Context, label string, tone actionTone, icon ...string) ui.Element {
	s := uiSpacing.Controls
	b := ui.ButtonBase(c).Label(tr(label)).Padding(s.ButtonY, s.ButtonX).MinHeight(metric("Control/Height")).Gap(s.IconGap).FontSize(metric("Type/Label"))
	color := actionAppearance(c, b, tone)
	if tone == primaryAction {
		color = c.Theme().AccentText
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			radius := metric("Radius/Control")
			if b.IsDisabled() {
				p.Fill(r, colorToken(c, "Disabled"), radius)
			} else {
				p.Fill(r, c.Theme().Accent, radius)
			}
		})
	}
	b.TextColor(color)
	b.Children(func() {
		if len(icon) > 0 {
			ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon[0], color) })
		}
		ui.Text(c, tr(label)).SingleLine()
	})
	return b
}
func actionColor(c *ui.Context, b ui.Element) ui.Color { return colorToken(c, "Secondary") }

// Text alone is the disclosure affordance. Expanded state remains available
// to assistive technology; weight distinguishes an open section visually.
func disclosure(c *ui.Context, label string, open *bool) ui.Element {
	b := textButton(c, label)
	if b.Clicked() {
		*open = !*open
	}
	b.Expanded(*open)
	if *open {
		b.Bold()
	}
	return b
}

func field(c *ui.Context, value *string, placeholder string) ui.Element {
	s := uiSpacing.Controls
	return inputAppearance(c, ui.TextInputBase(c, value)).Placeholder(tr(placeholder)).Padding(s.InputY, s.InputX)
}

func textArea(c *ui.Context, value *string, placeholder string) ui.Element {
	s := uiSpacing.Controls
	return inputAppearance(c, ui.TextAreaBase(c, value)).Placeholder(tr(placeholder)).Padding(s.InputY, s.InputX)
}

// State feedback changes only the fill, keeping glyphs, carets and rows still.
func inputAppearance(c *ui.Context, e ui.Element) ui.Element {
	t := c.Theme()
	e.Background(t.Background).Radius(t.Radius).FocusRing(false)
	if e.Hovered() || e.Focused() {
		e.Background(t.SurfaceHover)
	}
	return e
}

func check(c *ui.Context, value *bool, label string) ui.Element {
	t := c.Theme()
	s := uiSpacing.Controls
	row := ui.CheckboxBase(c, value).Label(tr(label)).Gap(s.ToggleGap).AlignItems(ui.Center).
		Padding(s.ToggleY, s.ToggleX).Margin(0, -s.ToggleX).MinHeight(s.ToggleMinHeight).
		Radius(t.Radius).FontSize(metric("Type/Body")).TextColor(t.Text).FocusRing(false)
	accent := actionColor(c, row)
	if row.Pressed() {
		row.Background(t.SurfacePressed)
	} else if row.Hovered() || row.FocusVisible() {
		row.Background(t.SurfaceHover)
	}
	on := *value
	row.Children(func() {
		ui.Box(c).Size(s.ToggleSize, s.ToggleSize).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
			radius := min(float32(4), r.W*.28)
			if on {
				p.Fill(r, accent, radius)
				var tick ui.Path
				tick.MoveTo(r.X+r.W*.23, r.Y+r.H*.51).LineTo(r.X+r.W*.43, r.Y+r.H*.71).LineTo(r.X+r.W*.78, r.Y+r.H*.30)
				p.StrokePath(&tick, 1.5, t.AccentText)
			} else {
				p.Fill(r, t.SurfaceHover, radius)
			}
		})
		if label != "" {
			ui.Text(c, tr(label)).SingleLine()
		}
	})
	return row
}

// The trigger has no permanent field outline. Only the floating option list
// needs a surface so it remains readable over the content below it.
func selectField(c *ui.Context, value *string, options []string, caption ...string) ui.Element {
	return selectControl(c, value, options, true, caption...)
}

func plainSelect(c *ui.Context, value *string, options []string, caption ...string) ui.Element {
	return selectControl(c, value, options, false, caption...)
}

func selectControl(c *ui.Context, value *string, options []string, arrow bool, caption ...string) ui.Element {
	return selectControlWithLabels(c, value, options, nil, arrow, caption...)
}

func formSelectLabeled(c *ui.Context, value *string, options []string, labels map[string]string, caption ...string) ui.Element {
	s := uiSpacing.Controls
	return selectControlWithLabels(c, value, options, labels, true, caption...).Margin(0, s.InputX-s.SelectX)
}

func selectControlWithLabels(c *ui.Context, value *string, options []string, labels map[string]string, arrow bool, caption ...string) ui.Element {
	t := c.Theme()
	s := uiSpacing.Controls
	labelFor := func(option string) string {
		if labels != nil {
			if label, ok := labels[option]; ok {
				return label
			}
		}
		return tr(option)
	}
	// Bind the control to a localized display value; persist the original domain value.
	display := labelFor(*value)
	sel := ui.SelectBase(c, &display)
	b := sel.Trigger
	b.Padding(s.SelectY, s.SelectX).Radius(t.Radius).AlignItems(ui.Center)
	if arrow {
		b.MinWidth(s.SelectMinWidth).Gap(s.SelectGap).Justify(ui.SpaceBetween)
	}
	color := actionAppearance(c, b, neutralAction)
	b.TextColor(color)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	label := *value
	if len(caption) > 0 && caption[0] != "" {
		label = caption[0]
	} else {
		label = labelFor(*value)
	}
	b.Children(func() {
		ui.Text(c, label).SingleLine()
		if arrow {
			ui.Box(c).Size(10, 10).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				var path ui.Path
				path.MoveTo(r.X+1, r.Y+3).LineTo(r.X+5, r.Y+7).LineTo(r.X+9, r.Y+3)
				p.StrokePath(&path, 1, color)
			})
		}
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(s.MenuOffset, 0, 0, 0).Padding(s.MenuInset).Radius(t.Radius+2).Background(t.Background).Shadow(0, 4, 20, 0, ui.RGBA(0, 0, 0, .14))
		_, height := c.Size()
		anchor := b.Bounds()
		room := max(anchor.Y, height-anchor.Y-anchor.H) - s.MenuOffset - 3*s.MenuInset
		ui.Scroll(c).MaxHeight(min(280, max(32, room))).MinHeight(0).Children(func() {
			for _, opt := range options {
				text := labelFor(opt)
				item := sel.Item(text).Label(text).Padding(s.MenuItemY, s.MenuItemX).Radius(t.Radius).TextColor(t.Text)
				if item.Highlighted() {
					item.Background(t.SurfaceHover)
				}
				if opt == *value {
					item.Bold().Background(colorToken(c, "Selection")).TextColor(colorToken(c, "SelectionText"))
				}
				item.Children(func() { ui.Text(c, text).SingleLine() })
			}
		})
	})
	if b.Changed() {
		for _, opt := range options {
			if labelFor(opt) == display {
				*value = opt
				break
			}
		}
	}
	return b
}

func iconSelect(c *ui.Context, value *string, options []string, icon, label, tooltip string) ui.Element {
	t := c.Theme()
	s := uiSpacing.Controls
	display := tr(*value)
	sel := ui.SelectBase(c, &display)
	b := sel.Trigger
	b.Label(tr(label)).Tooltip(tr(tooltip)+": "+tr(*value)).Size(s.IconButtonSize, s.IconButtonSize).AlignItems(ui.Center).Justify(ui.Center)
	color := actionAppearance(c, b, neutralAction)
	b.Radius(iconButtonRadius(s.IconButtonSize))
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	sel.Popup(func(panel ui.Element) {
		panel.Margin(s.MenuOffset, 0, 0, 0).Padding(s.MenuInset).Radius(t.Radius+2).Background(t.Background).Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, .12))
		_, height := c.Size()
		anchor := b.Bounds()
		room := max(anchor.Y, height-anchor.Y-anchor.H) - s.MenuOffset - 3*s.MenuInset
		ui.Scroll(c).MaxHeight(min(240, max(32, room))).MinHeight(0).Children(func() {
			for _, opt := range options {
				item := sel.Item(tr(opt)).Label(tr(opt)).Padding(s.MenuItemY, s.MenuItemX).Radius(t.Radius).TextColor(t.Text)
				if item.Highlighted() {
					item.Background(t.SurfaceHover)
				}
				if opt == *value {
					item.Bold().Background(colorToken(c, "Selection")).TextColor(colorToken(c, "SelectionText"))
				}
				item.Children(func() { ui.Text(c, tr(opt)).SingleLine() })
			}
		})
	})
	if b.Changed() {
		for _, opt := range options {
			if tr(opt) == display {
				*value = opt
				break
			}
		}
	}
	return b
}

// Preserve the select's hit padding while aligning its text with inputs.
func formSelect(c *ui.Context, value *string, options []string, caption ...string) ui.Element {
	s := uiSpacing.Controls
	return selectField(c, value, options, caption...).Margin(0, s.InputX-s.SelectX)
}

func iconButton(c *ui.Context, icon, label string, size ...float32) ui.Element {
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).Size(buttonSize, buttonSize)
	color := colorToken(c, "Secondary")
	b.Radius(iconButtonRadius(buttonSize))
	switch {
	case b.IsDisabled():
		color = colorToken(c, "Disabled")
	case icon == "close":
		color = colorToken(c, "Close")
	case icon == "star-filled" || icon == "check":
		color = colorToken(c, "Success")
	}
	if !b.IsDisabled() && icon != "star-filled" && icon != "check" && (b.Hovered() || b.Pressed() || b.FocusVisible()) {
		color = colorToken(c, "Text")
	}
	if b.Pressed() {
		b.Background(colorToken(c, "Pressed"))
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(colorToken(c, "Hover"))
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func primaryIconButton(c *ui.Context, icon, label string) ui.Element {
	size := uiSpacing.Controls.IconButtonSize
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).Size(size, size)
	color := actionAppearance(c, b, primaryAction)
	color = c.Theme().AccentText
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if b.IsDisabled() {
			p.Fill(r, colorToken(c, "Disabled"), iconButtonRadius(size))
		} else {
			p.Fill(r, c.Theme().Accent, iconButtonRadius(size))
		}
	})
	b.Radius(iconButtonRadius(size))
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

// accentIconButton highlights only the glyph itself. It is used where a filled
// button would be too heavy for a compact floating surface.
func accentIconButton(c *ui.Context, icon, label string, size ...float32) ui.Element {
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).Size(buttonSize, buttonSize).Radius(iconButtonRadius(buttonSize))
	color := c.Theme().Accent
	if b.IsDisabled() {
		color = colorToken(c, "Disabled")
	}
	if b.Pressed() {
		b.Background(colorToken(c, "Pressed"))
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(colorToken(c, "Hover"))
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func iconButtonRadius(size float32) float32 {
	return min(size/2, metric("Radius/Control"))
}

func pinToggle(c *ui.Context, value *bool, size ...float32) ui.Element {
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.CheckboxBase(c, value).Label(tr("置顶")).Size(buttonSize, buttonSize).Radius(iconButtonRadius(buttonSize))
	color := colorToken(c, "Secondary")
	icon, label := "pin", tr("置顶")
	if *value {
		icon, label = "pinned", tr("取消置顶")
		color = c.Theme().Accent
	}
	b.Tooltip(tr(label))
	if b.Pressed() {
		b.Background(colorToken(c, "Pressed"))
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(colorToken(c, "Hover"))
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func drawIcon(p *ui.Painter, r ui.Rect, name string, color ui.Color) {
	glyph := iconGlyphSize(r)
	if name == "close" {
		drawCloseIcon(p, r, glyph, color)
		return
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	sx, sy := iconOpticalScale(name)
	p.Transform(ui.Scaling(glyph/18*sx, glyph/18*sy), cx, cy, func() {
		x, y := cx-9, cy-9
		var path ui.Path
		switch name {
		case "panel-left":
			path.MoveTo(x+2, y+4).CubeTo(x+2, y+2.5, x+3, y+2, x+4.5, y+2).LineTo(x+14, y+2).
				CubeTo(x+15.5, y+2, x+16, y+3, x+16, y+4.5).LineTo(x+16, y+14).
				CubeTo(x+16, y+15.5, x+15, y+16, x+13.5, y+16).LineTo(x+4.5, y+16).
				CubeTo(x+3, y+16, x+2, y+15, x+2, y+13.5).Close()
			path.MoveTo(x+7, y+3).LineTo(x+7, y+15)
		case "hand":
			path.MoveTo(x+5, y+9).LineTo(x+5, y+5).CubeTo(x+5, y+3.5, x+7, y+3.5, x+7, y+5).LineTo(x+7, y+8).
				MoveTo(x+7, y+8).LineTo(x+7, y+3).CubeTo(x+7, y+1.5, x+9, y+1.5, x+9, y+3).LineTo(x+9, y+8).
				MoveTo(x+9, y+8).LineTo(x+9, y+4).CubeTo(x+9, y+2.5, x+11, y+2.5, x+11, y+4).LineTo(x+11, y+9).
				MoveTo(x+11, y+9).LineTo(x+11, y+6).CubeTo(x+11, y+4.5, x+13, y+4.5, x+13, y+6).LineTo(x+13, y+11).
				CubeTo(x+13, y+14, x+11.5, y+16, x+9, y+16).CubeTo(x+7, y+16, x+6, y+15, x+5, y+13).LineTo(x+2, y+9).
				CubeTo(x+1, y+7.5, x+3, y+6.5, x+4, y+8).Close()
		case "speaker":
			x -= .875 // Center the path's actual bounds, including the curved waves.
			path.MoveTo(x+2, y+7).LineTo(x+5, y+7).LineTo(x+9, y+3).LineTo(x+9, y+15).LineTo(x+5, y+11).LineTo(x+2, y+11).Close()
			path.MoveTo(x+12, y+6).CubeTo(x+15, y+7, x+15, y+11, x+12, y+12)
			path.MoveTo(x+14, y+3).CubeTo(x+19, y+6, x+19, y+12, x+14, y+15)
		case "stop":
			path.MoveTo(x+4, y+4).LineTo(x+14, y+4).LineTo(x+14, y+14).LineTo(x+4, y+14).Close()
		case "translate":
			path.MoveTo(x+1, y+4).LineTo(x+11, y+4).MoveTo(x+6, y+1).LineTo(x+6, y+4).
				MoveTo(x+3, y+6).CubeTo(x+4, y+10, x+7, y+12, x+10, y+13).
				MoveTo(x+10, y+4).CubeTo(x+9, y+9, x+6, y+13, x+1, y+15).
				MoveTo(x+10, y+16).LineTo(x+14, y+7).LineTo(x+18, y+16).MoveTo(x+12, y+13).LineTo(x+16, y+13)
		case "book":
			path.MoveTo(x+2, y+3).LineTo(x+7, y+3).LineTo(x+9, y+4).LineTo(x+11, y+3).LineTo(x+16, y+3).
				LineTo(x+16, y+15).LineTo(x+11, y+15).LineTo(x+9, y+16).LineTo(x+7, y+15).LineTo(x+2, y+15).Close().
				MoveTo(x+9, y+4).LineTo(x+9, y+16)
		case "settings":
			path.MoveTo(x+7, y+1).LineTo(x+11, y+1).LineTo(x+12, y+4).LineTo(x+15, y+5).LineTo(x+17, y+9).
				LineTo(x+15, y+13).LineTo(x+12, y+14).LineTo(x+11, y+17).LineTo(x+7, y+17).LineTo(x+6, y+14).
				LineTo(x+3, y+13).LineTo(x+1, y+9).LineTo(x+3, y+5).LineTo(x+6, y+4).Close()
			path.MoveTo(x+12, y+9).CubeTo(x+12, y+13, x+6, y+13, x+6, y+9).CubeTo(x+6, y+5, x+12, y+5, x+12, y+9)
		case "minus":
			path.MoveTo(x+4, y+9).LineTo(x+14, y+9)
		case "maximize":
			path.MoveTo(x+4, y+4).LineTo(x+14, y+4).LineTo(x+14, y+14).LineTo(x+4, y+14).Close()
		case "restore":
			path.MoveTo(x+6, y+5).LineTo(x+6, y+2).LineTo(x+16, y+2).LineTo(x+16, y+12).LineTo(x+13, y+12).
				MoveTo(x+3, y+5).LineTo(x+13, y+5).LineTo(x+13, y+15).LineTo(x+3, y+15).Close()
		case "arrow":
			path.MoveTo(x+2, y+9).LineTo(x+16, y+9).MoveTo(x+11, y+4).LineTo(x+16, y+9).LineTo(x+11, y+14)
		case "back":
			path.MoveTo(x+15, y+9).LineTo(x+2, y+9).MoveTo(x+7, y+4).LineTo(x+2, y+9).LineTo(x+7, y+14)
		case "grip":
			for _, dx := range []float32{6, 11} {
				for _, dy := range []float32{4, 9, 14} {
					p.Fill(ui.Rect{X: x + dx, Y: y + dy, W: 2, H: 2}, color, 1)
				}
			}
		case "check":
			path.MoveTo(x+3, y+9).LineTo(x+7, y+13).LineTo(x+15, y+4)
		case "star", "star-filled":
			path.MoveTo(x+9, y+1.5).LineTo(x+11.3, y+6.2).
				LineTo(x+16.5, y+6.9).LineTo(x+12.75, y+10.55).
				LineTo(x+13.65, y+15.7).LineTo(x+9, y+13.25).
				LineTo(x+4.35, y+15.7).LineTo(x+5.25, y+10.55).
				LineTo(x+1.5, y+6.9).LineTo(x+6.7, y+6.2).Close()
			if name == "star-filled" {
				p.FillPath(&path, color)
			}
		case "refresh":
			path.MoveTo(x+15, y+7).CubeTo(x+14, y+3, x+9, y+1, x+5, y+4).CubeTo(x+1, y+7, x+2, y+13, x+6, y+15).CubeTo(x+9, y+17, x+13, y+15, x+15, y+12)
			path.MoveTo(x+15, y+2).LineTo(x+15, y+7).LineTo(x+10, y+7)
		case "pin", "pinned":
			path.MoveTo(x+9, y+2).LineTo(x+16, y+9).MoveTo(x+10, y+3).LineTo(x+5, y+7).LineTo(x+3, y+7).LineTo(x+3, y+9).LineTo(x+9, y+15).LineTo(x+11, y+15).LineTo(x+11, y+13).LineTo(x+15, y+8).MoveTo(x+6, y+12).LineTo(x+2, y+16)
			if name == "pinned" {
				path.MoveTo(x+1, y+1).LineTo(x+17, y+17)
			}
		case "copy":
			path.MoveTo(x+6, y+5).LineTo(x+6, y+2).LineTo(x+15, y+2).LineTo(x+15, y+12).LineTo(x+12, y+12).MoveTo(x+3, y+5).LineTo(x+12, y+5).LineTo(x+12, y+16).LineTo(x+3, y+16).Close()
		case "image":
			path.MoveTo(x+2, y+3).LineTo(x+16, y+3).LineTo(x+16, y+15).LineTo(x+2, y+15).Close()
			path.MoveTo(x+3, y+13).LineTo(x+7, y+9).LineTo(x+10, y+12).LineTo(x+13, y+8).LineTo(x+16, y+12)
			p.Fill(ui.Rect{X: x + 12, Y: y + 5, W: 2, H: 2}, color, 1)
		case "clipboard":
			path.MoveTo(x+6, y+4).LineTo(x+4, y+4).LineTo(x+4, y+2).LineTo(x+14, y+2).LineTo(x+14, y+4).LineTo(x+12, y+4).
				LineTo(x+12, y+6).LineTo(x+6, y+6).Close()
			path.MoveTo(x+5, y+6).LineTo(x+5, y+16).LineTo(x+13, y+16).LineTo(x+13, y+6)
		case "globe":
			path.MoveTo(x+9, y+1).CubeTo(x+4, y+1, x+1, y+4, x+1, y+9).CubeTo(x+1, y+14, x+4, y+17, x+9, y+17).
				CubeTo(x+14, y+17, x+17, y+14, x+17, y+9).CubeTo(x+17, y+4, x+14, y+1, x+9, y+1).Close()
			path.MoveTo(x+1, y+9).LineTo(x+17, y+9)
			path.MoveTo(x+9, y+1).CubeTo(x+5, y+5, x+5, y+13, x+9, y+17).CubeTo(x+13, y+13, x+13, y+5, x+9, y+1)
		case "screenshot":
			path.MoveTo(x+2, y+6).LineTo(x+2, y+2).LineTo(x+6, y+2).
				MoveTo(x+12, y+2).LineTo(x+16, y+2).LineTo(x+16, y+6).
				MoveTo(x+16, y+12).LineTo(x+16, y+16).LineTo(x+12, y+16).
				MoveTo(x+6, y+16).LineTo(x+2, y+16).LineTo(x+2, y+12).
				MoveTo(x+6, y+9).LineTo(x+12, y+9).MoveTo(x+9, y+6).LineTo(x+9, y+12)
		case "plus":
			path.MoveTo(x+9, y+3).LineTo(x+9, y+15).MoveTo(x+3, y+9).LineTo(x+15, y+9)
		case "trash":
			path.MoveTo(x+3, y+5).LineTo(x+15, y+5).MoveTo(x+7, y+3).LineTo(x+11, y+3).
				MoveTo(x+5, y+5).LineTo(x+5, y+15).LineTo(x+13, y+15).LineTo(x+13, y+5).
				MoveTo(x+8, y+8).LineTo(x+8, y+12).MoveTo(x+10, y+8).LineTo(x+10, y+12)
		case "key":
			path.MoveTo(x+8, y+6).CubeTo(x+3, y+6, x+2, y+9, x+2, y+10).
				CubeTo(x+2, y+14, x+8, y+15, x+10, y+12).
				CubeTo(x+11, y+9, x+10, y+6, x+8, y+6).Close()
			path.MoveTo(x+10, y+10).LineTo(x+16, y+10).MoveTo(x+14, y+10).LineTo(x+14, y+12).
				MoveTo(x+16, y+10).LineTo(x+16, y+13)
		case "link":
			path.MoveTo(x+7, y+6).LineTo(x+5, y+6).CubeTo(x+2, y+6, x+2, y+12, x+5, y+12).LineTo(x+7, y+12)
			path.MoveTo(x+11, y+6).LineTo(x+13, y+6).CubeTo(x+16, y+6, x+16, y+12, x+13, y+12).LineTo(x+11, y+12)
			path.MoveTo(x+6, y+9).LineTo(x+12, y+9)
		case "tag":
			path.MoveTo(x+3, y+3).LineTo(x+9, y+3).LineTo(x+16, y+10).LineTo(x+10, y+16).LineTo(x+3, y+9).Close()
			p.Fill(ui.Rect{X: x + 6, Y: y + 6, W: 2, H: 2}, color, 1)
		case "hash":
			path.MoveTo(x+7, y+3).LineTo(x+6, y+15).MoveTo(x+12, y+3).LineTo(x+11, y+15)
			path.MoveTo(x+3, y+7).LineTo(x+15, y+7).MoveTo(x+2, y+11).LineTo(x+14, y+11)
		case "server":
			path.MoveTo(x+3, y+4).LineTo(x+15, y+4).LineTo(x+15, y+8).LineTo(x+3, y+8).Close()
			path.MoveTo(x+3, y+11).LineTo(x+15, y+11).LineTo(x+15, y+15).LineTo(x+3, y+15).Close()
			p.Fill(ui.Rect{X: x + 5, Y: y + 5.5, W: 2, H: 2}, color, 1)
			p.Fill(ui.Rect{X: x + 5, Y: y + 12.5, W: 2, H: 2}, color, 1)
		case "chip":
			path.MoveTo(x+6, y+6).LineTo(x+12, y+6).LineTo(x+12, y+12).LineTo(x+6, y+12).Close()
			path.MoveTo(x+9, y+3).LineTo(x+9, y+6).MoveTo(x+9, y+12).LineTo(x+9, y+15).
				MoveTo(x+3, y+9).LineTo(x+6, y+9).MoveTo(x+12, y+9).LineTo(x+15, y+9)
		case "sliders":
			path.MoveTo(x+2, y+5).LineTo(x+16, y+5).MoveTo(x+2, y+9).LineTo(x+16, y+9).MoveTo(x+2, y+13).LineTo(x+16, y+13)
			p.Fill(ui.Rect{X: x + 5, Y: y + 3.5, W: 3, H: 3}, color, 1.5)
			p.Fill(ui.Rect{X: x + 10, Y: y + 7.5, W: 3, H: 3}, color, 1.5)
			p.Fill(ui.Rect{X: x + 6, Y: y + 11.5, W: 3, H: 3}, color, 1.5)
		case "keyboard":
			path.MoveTo(x+2, y+5).LineTo(x+16, y+5).LineTo(x+16, y+14).LineTo(x+2, y+14).Close()
			path.MoveTo(x+5, y+8).LineTo(x+6, y+8).MoveTo(x+8, y+8).LineTo(x+9, y+8).
				MoveTo(x+11, y+8).LineTo(x+12, y+8).MoveTo(x+13, y+8).LineTo(x+14, y+8).
				MoveTo(x+5, y+11).LineTo(x+13, y+11)
		case "palette":
			path.MoveTo(x+9, y+2).CubeTo(x+4, y+2, x+1, y+5, x+1, y+9).
				CubeTo(x+1, y+14, x+5, y+16, x+9, y+16).
				CubeTo(x+11, y+16, x+12, y+14, x+11, y+12).
				CubeTo(x+10, y+10, x+12, y+8, x+14, y+8).
				CubeTo(x+16, y+8, x+17, y+6, x+16, y+5).
				CubeTo(x+14, y+3, x+12, y+2, x+9, y+2).Close()
			p.Fill(ui.Rect{X: x + 5, Y: y + 6, W: 2, H: 2}, color, 1)
			p.Fill(ui.Rect{X: x + 9, Y: y + 4, W: 2, H: 2}, color, 1)
			p.Fill(ui.Rect{X: x + 13, Y: y + 6, W: 2, H: 2}, color, 1)
		case "download":
			path.MoveTo(x+9, y+2).LineTo(x+9, y+12).MoveTo(x+5, y+8).LineTo(x+9, y+12).LineTo(x+13, y+8)
			path.MoveTo(x+3, y+15).LineTo(x+15, y+15)
		case "signal":
			path.MoveTo(x+3, y+5).CubeTo(x+6, y+2, x+12, y+2, x+15, y+5)
			path.MoveTo(x+5, y+8).CubeTo(x+7, y+6, x+11, y+6, x+13, y+8)
			path.MoveTo(x+7, y+11).CubeTo(x+8, y+10, x+10, y+10, x+11, y+11)
			p.Fill(ui.Rect{X: x + 8, Y: y + 13, W: 2, H: 2}, color, 1)
		case "thermometer":
			path.MoveTo(x+8, y+3).CubeTo(x+6, y+3, x+6, y+5, x+6, y+6).
				LineTo(x+6, y+11).CubeTo(x+6, y+15, x+12, y+15, x+12, y+11).
				LineTo(x+12, y+6).CubeTo(x+12, y+4, x+10, y+3, x+8, y+3).Close()
			path.MoveTo(x+9, y+7).LineTo(x+9, y+12)
		case "bolt":
			path.MoveTo(x+10, y+1).LineTo(x+4, y+10).LineTo(x+8, y+10).LineTo(x+7, y+17).
				LineTo(x+14, y+7).LineTo(x+10, y+7).Close()
		case "layers":
			path.MoveTo(x+2, y+6).LineTo(x+9, y+3).LineTo(x+16, y+6).LineTo(x+9, y+9).Close()
			path.MoveTo(x+2, y+10).LineTo(x+9, y+13).LineTo(x+16, y+10)
			path.MoveTo(x+2, y+14).LineTo(x+9, y+17).LineTo(x+16, y+14)
		case "shuffle":
			path.MoveTo(x+2, y+5).LineTo(x+7, y+5).LineTo(x+11, y+13).LineTo(x+16, y+13)
			path.MoveTo(x+2, y+13).LineTo(x+7, y+13).LineTo(x+11, y+5).LineTo(x+16, y+5)
			path.MoveTo(x+14, y+3).LineTo(x+16, y+5).LineTo(x+14, y+7)
			path.MoveTo(x+14, y+11).LineTo(x+16, y+13).LineTo(x+14, y+15)
		case "plug":
			path.MoveTo(x+8, y+2).LineTo(x+8, y+7).MoveTo(x+12, y+2).LineTo(x+12, y+7)
			path.MoveTo(x+5, y+7).LineTo(x+15, y+7).LineTo(x+15, y+10).
				CubeTo(x+15, y+13, x+13, y+14, x+11, y+14).LineTo(x+9, y+14).
				CubeTo(x+7, y+14, x+5, y+13, x+5, y+10).Close()
			path.MoveTo(x+10, y+14).LineTo(x+10, y+17)
		case "clock":
			path.MoveTo(x+9, y+2).CubeTo(x+4, y+2, x+2, y+5, x+2, y+9).
				CubeTo(x+2, y+14, x+5, y+16, x+9, y+16).
				CubeTo(x+14, y+16, x+16, y+13, x+16, y+9).
				CubeTo(x+16, y+4, x+13, y+2, x+9, y+2).Close()
			path.MoveTo(x+9, y+5).LineTo(x+9, y+9).LineTo(x+12, y+11)
		case "code":
			path.MoveTo(x+6, y+4).LineTo(x+2, y+9).LineTo(x+6, y+14)
			path.MoveTo(x+12, y+4).LineTo(x+16, y+9).LineTo(x+12, y+14)
		case "info":
			path.MoveTo(x+9, y+2).CubeTo(x+4, y+2, x+2, y+5, x+2, y+9).
				CubeTo(x+2, y+14, x+5, y+16, x+9, y+16).
				CubeTo(x+14, y+16, x+16, y+13, x+16, y+9).
				CubeTo(x+16, y+4, x+13, y+2, x+9, y+2).Close()
			path.MoveTo(x+9, y+8).LineTo(x+9, y+12)
			p.Fill(ui.Rect{X: x + 8, Y: y + 5, W: 2, H: 1.5}, color, 1)
		case "search":
			path.MoveTo(x+8, y+2).CubeTo(x+4, y+2, x+2, y+4, x+2, y+8).
				CubeTo(x+2, y+12, x+4, y+14, x+8, y+14).
				CubeTo(x+12, y+14, x+14, y+12, x+14, y+8).
				CubeTo(x+14, y+4, x+12, y+2, x+8, y+2).Close()
			path.MoveTo(x+12, y+12).LineTo(x+16, y+16)
		case "cursor":
			path.MoveTo(x+5, y+2).LineTo(x+5, y+15).LineTo(x+8, y+12).LineTo(x+11, y+17).
				LineTo(x+13, y+16).LineTo(x+10, y+11).LineTo(x+14, y+11).Close()
		case "filter":
			path.MoveTo(x+2, y+3).LineTo(x+16, y+3).LineTo(x+10, y+10).LineTo(x+10, y+15).
				LineTo(x+8, y+16).LineTo(x+8, y+10).Close()
		case "power":
			path.MoveTo(x+9, y+2).LineTo(x+9, y+9)
			path.MoveTo(x+5, y+5).CubeTo(x+2, y+7, x+2, y+12, x+5, y+14).
				CubeTo(x+8, y+17, x+12, y+16, x+14, y+13).
				CubeTo(x+16, y+10, x+15, y+6, x+13, y+5)
		case "window":
			path.MoveTo(x+2, y+4).LineTo(x+16, y+4).LineTo(x+16, y+15).LineTo(x+2, y+15).Close()
			path.MoveTo(x+2, y+7).LineTo(x+16, y+7)
		case "eye", "eye-off":
			path.MoveTo(x+1, y+9).CubeTo(x+4, y+4, x+14, y+4, x+17, y+9).
				CubeTo(x+14, y+14, x+4, y+14, x+1, y+9).Close()
			path.MoveTo(x+9, y+6).CubeTo(x+6.5, y+6, x+6, y+7, x+6, y+9).
				CubeTo(x+6, y+11.5, x+7.5, y+13, x+9, y+13).
				CubeTo(x+11, y+13, x+12.5, y+11.5, x+12.5, y+9).
				CubeTo(x+12.5, y+7, x+11, y+6, x+9, y+6).Close()
			if name == "eye-off" {
				path.MoveTo(x+2, y+2).LineTo(x+16, y+16)
			}
		}
		p.StrokePath(&path, 1.65, color)
	})
}

func iconOpticalScale(name string) (float32, float32) {
	switch name {
	case "refresh":
		return 16.0 / 14.0, 1
	case "copy":
		return 16.0 / 12.0, 16.0 / 14.0
	case "translate":
		return 16.0 / 17.0, 1
	default:
		return 1, 1
	}
}

func iconGlyphSize(r ui.Rect) float32 {
	size := min(r.W, r.H)
	if size >= uiSpacing.Controls.IconButtonSize {
		return metric("Icon/Size")
	}
	if size >= 28 {
		return metric("Icon/Size") - 2
	}
	return metric("Icon/Size") - 4
}

func drawCloseIcon(p *ui.Painter, r ui.Rect, glyph float32, color ui.Color) {
	scale := max(float32(1), p.Scale())
	strokePx := max(float32(1), float32(math.Round(float64(metric("Icon/CloseStroke")*glyph/18*scale))))
	spanPx := metric("Icon/CloseSize") * glyph / 18 * scale
	leftPx := float32(math.Round(float64((r.X+r.W/2)*scale - spanPx/2 - strokePx/2)))
	topPx := float32(math.Round(float64((r.Y+r.H/2)*scale - spanPx/2 - strokePx/2)))
	x0, y0 := (leftPx+strokePx/2)/scale, (topPx+strokePx/2)/scale
	x1, y1 := (leftPx+spanPx+strokePx/2)/scale, (topPx+spanPx+strokePx/2)/scale
	var path ui.Path
	path.MoveTo(x0, y0).LineTo(x1, y1).MoveTo(x1, y0).LineTo(x0, y1)
	p.StrokePath(&path, strokePx/scale, color)
}
