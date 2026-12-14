//go:build windows

package main

import (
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
	icon := iconSVG(name, color)
	if icon == nil {
		return
	}
	glyph := iconGlyphSize(r)
	if name == "close" {
		glyph = min(glyph+2, min(r.W, r.H))
	}
	p.Image(icon, ui.Rect{
		X: r.X + (r.W-glyph)/2,
		Y: r.Y + (r.H-glyph)/2,
		W: glyph,
		H: glyph,
	}, ui.Contain)
}

func iconGlyphSize(r ui.Rect) float32 {
	size := min(r.W, r.H)
	switch {
	case size >= uiSpacing.Controls.IconButtonSize:
		return metric("Icon/Size")
	case size >= 24:
		return metric("Icon/Size") - 2
	default:
		return metric("Icon/Size") - 4
	}
}
