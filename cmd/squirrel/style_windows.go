//go:build windows

package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// One palette and one set of control metrics for every application surface.
// The base controls retain their keyboard, focus and accessibility behavior.
func minimalTheme() *ui.Theme {
	return provideTheme().ui
}

func textButton(label string, icon ...string) ui.Element {
	return toneButton(label, neutralAction, icon...)
}
func toneButton(label string, tone actionTone, icon ...string) ui.Element {
	s := uiSpacing.Controls
	b := ui.ButtonBase().Label(tr(label)).Style(
		style.Padding(s.ButtonY, s.ButtonX),
		style.MinHeight(metric("Control/Height")),
		style.Gap(s.IconGap),
		style.FontSize(metric("Type/Label")),
	)
	fg := colorToken(colorFg(tone))
	if tone == primaryAction {
		fg = colorToken("AccentText")
		b.Style(
			style.Background(style.Palette.Accent),
			style.Hover(style.Background(style.Palette.AccentHover)),
			style.Pressed(style.Background(style.Palette.AccentPressed)),
			style.Disabled(style.Background(colorToken("Disabled"))),
			style.TextColor(fg),
		)
	} else {
		_, hover, pressed := toneColors(tone)
		b.Style(
			style.Background(style.Transparent),
			style.Radius(metric("Radius/Control")),
			style.TextColor(fg),
			style.Hover(style.Background(colorToken(hover))),
			style.Pressed(style.Background(colorToken(pressed))),
			style.Disabled(style.TextColor(colorToken("Disabled"))),
		)
	}
	b.Children(func() {
		if len(icon) > 0 {
			ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size")), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				c := fg
				if p.Disabled() {
					c = colorToken("Disabled")
				}
				drawIcon(p, r, icon[0], c)
			})
		}
		ui.Text(tr(label)).Style(style.SingleLine(true))
	})
	return b
}

func colorFg(tone actionTone) string {
	fg, _, _ := toneColors(tone)
	return fg
}

func actionColor(b ui.Element) style.Color { return colorToken("Secondary") }

// Text alone is the disclosure affordance. Expanded state remains available
// to assistive technology; weight distinguishes an open section visually.
func disclosure(label string, open *bool) ui.Element {
	sig := ui.NewSignal(*open)
	b := textButton(label)
	b.OnClick(func() {
		next := !sig.Peek()
		*open = next
		sig.Set(next)
	})
	b.Expanded(func() bool { return sig.Get() })
	b.Style(style.Dynamic(func() style.Attr {
		if sig.Get() {
			return style.FontWeight(style.Bold)
		}
		return style.Attr{}
	}))
	return b
}

func pointerString(p *string) *ui.Signal[string] {
	return ui.NewSignal(*p)
}

func pointerBool(p *bool) *ui.Signal[bool] {
	return ui.NewSignal(*p)
}

func inputStyle() style.Attr {
	t := minimalTheme()
	return style.Of(
		style.Background(style.Palette.Background),
		style.Radius(t.Radius),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Focused(style.Background(style.Palette.SurfaceHover)),
	)
}

func field(value *string, placeholder string) *ui.TextInputElement {
	s := uiSpacing.Controls
	sig := pointerString(value)
	e := ui.TextInputBase(sig).Placeholder(tr(placeholder))
	e.OnChange(func() { *value = sig.Peek() })
	e.Style(inputStyle(), style.Padding(s.InputY, s.InputX)).FocusRing(false)
	return e
}

func textArea(value *string, placeholder string) *ui.TextAreaElement {
	s := uiSpacing.Controls
	sig := pointerString(value)
	e := ui.TextAreaBase(sig).Placeholder(tr(placeholder))
	e.OnChange(func() { *value = sig.Peek() })
	e.Style(inputStyle(), style.Padding(s.InputY, s.InputX)).FocusRing(false)
	return e
}

func check(value *bool, label string) ui.Element {
	t := minimalTheme()
	s := uiSpacing.Controls
	sig := pointerBool(value)
	row := ui.CheckboxBase(sig).Label(tr(label)).Style(
		style.Gap(s.ToggleGap),
		style.Align(style.Center),
		style.Padding(s.ToggleY, s.ToggleX),
		style.Margin(0, -s.ToggleX),
		style.MinHeight(s.ToggleMinHeight),
		style.Radius(t.Radius),
		style.FontSize(metric("Type/Body")),
		style.TextColor(style.Palette.Text),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.FocusVisible(style.Background(style.Palette.SurfaceHover)),
	).FocusRing(false)
	row.OnChange(func() { *value = sig.Peek() })
	accent := colorToken("Secondary")
	tickColor := colorToken("AccentText")
	row.Children(func() {
		ui.Dynamic(func() {
			on := sig.Get()
			ui.Box().Style(style.Width(s.ToggleSize), style.Height(s.ToggleSize), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				radius := min(float32(4), r.W*.28)
				if on {
					p.Fill(r, accent, radius)
					var tick ui.Path
					tick.MoveTo(r.X+r.W*.23, r.Y+r.H*.51).LineTo(r.X+r.W*.43, r.Y+r.H*.71).LineTo(r.X+r.W*.78, r.Y+r.H*.30)
					p.StrokePath(&tick, 1.5, tickColor)
				} else {
					p.Fill(r, style.Palette.SurfaceHover, radius)
				}
			})
		})
		if label != "" {
			ui.Text(tr(label)).Style(style.SingleLine(true))
		}
	})
	return row
}

// The trigger has no permanent field outline. Only the floating option list
// needs a surface so it remains readable over the content below it.
func selectField(value *string, options []string, caption ...string) ui.Element {
	return selectControl(value, options, true, caption...)
}

func plainSelect(value *string, options []string, caption ...string) ui.Element {
	return selectControl(value, options, false, caption...)
}

func selectControl(value *string, options []string, arrow bool, caption ...string) ui.Element {
	return selectControlWithLabels(value, options, nil, arrow, caption...)
}

func formSelectLabeled(value *string, options []string, labels map[string]string, caption ...string) ui.Element {
	s := uiSpacing.Controls
	return selectControlWithLabels(value, options, labels, true, caption...).Style(style.Margin(0, s.InputX-s.SelectX))
}

func selectControlWithLabels(value *string, options []string, labels map[string]string, arrow bool, caption ...string) ui.Element {
	t := minimalTheme()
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
	sig := ui.NewSignal(labelFor(*value))
	sel := ui.SelectBase(sig)
	b := sel.Trigger
	b.Style(
		style.Padding(s.SelectY, s.SelectX),
		style.Radius(t.Radius),
		style.Align(style.Center),
		style.Background(style.Transparent),
		style.TextColor(colorToken("Secondary")),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.Disabled(style.TextColor(colorToken("Disabled"))),
	)
	if arrow {
		b.Style(style.MinWidth(s.SelectMinWidth), style.Gap(s.SelectGap), style.Justify(style.SpaceBetween))
	}
	color := colorToken("Secondary")
	shown := func() string {
		if len(caption) > 0 && caption[0] != "" {
			return caption[0]
		}
		return labelFor(sig.Get())
	}
	b.Children(func() {
		ui.Text(shown).Style(style.SingleLine(true))
		if arrow {
			ui.Box().Style(style.Width(metric("Control/ArrowSize")), style.Height(metric("Control/ArrowSize")), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				var path ui.Path
				path.MoveTo(r.X+1, r.Y+3).LineTo(r.X+5, r.Y+7).LineTo(r.X+9, r.Y+3)
				p.StrokePath(&path, 1, color)
			})
		}
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			style.Margin(s.MenuOffset, 0, 0, 0),
			style.Padding(s.MenuInset),
			style.Radius(t.Radius+2),
			style.Background(style.Palette.Background),
			style.Shadow(style.BoxShadow{Y: 4, Blur: 20, Color: colorToken("Shadow").Alpha(.14)}),
		)
		height := ui.Current().Size().Peek().Height
		anchor := b.Bounds()
		room := max(anchor.Y, height-anchor.Y-anchor.H) - s.MenuOffset - 3*s.MenuInset
		ui.ScrollView().Style(style.MaxHeight(min(metric("Layout/MenuMaxHeight"), max(metric("Layout/MenuMinHeight"), room))), style.MinHeight(0)).Children(func() {
			for _, opt := range options {
				text := labelFor(opt)
				item := sel.Item(text).Label(text).Style(
					style.Padding(s.MenuItemY, s.MenuItemX),
					style.Radius(t.Radius),
					style.TextColor(style.Palette.Text),
					style.Hover(style.Background(style.Palette.SurfaceHover)),
					style.Focused(style.Background(style.Palette.SurfaceHover)),
					style.Checked(
						style.FontWeight(style.Bold),
						style.Background(colorToken("Selection")),
						style.TextColor(colorToken("SelectionText")),
					),
				)
				item.Children(func() { ui.Text(text).Style(style.SingleLine(true)) })
			}
		})
	})
	b.OnChange(func() {
		display := sig.Peek()
		for _, opt := range options {
			if labelFor(opt) == display {
				*value = opt
				break
			}
		}
	})
	return b
}

func iconSelect(value *string, options []string, icon, label, tooltip string) ui.Element {
	t := minimalTheme()
	s := uiSpacing.Controls
	sig := ui.NewSignal(tr(*value))
	sel := ui.SelectBase(sig)
	b := sel.Trigger
	b.Label(tr(label)).Tooltip(func() string { return tr(tooltip) + ": " + sig.Get() }).Style(
		style.Width(s.IconButtonSize), style.Height(s.IconButtonSize),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(iconButtonRadius(s.IconButtonSize)),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.Disabled(style.TextColor(colorToken("Disabled"))),
	)
	color := colorToken("Secondary")
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := color
		if p.Disabled() {
			c = colorToken("Disabled")
		} else if p.Hovered() || p.Pressed() {
			c = colorToken("Text")
		}
		drawIcon(p, r, icon, c)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			style.Margin(s.MenuOffset, 0, 0, 0),
			style.Padding(s.MenuInset),
			style.Radius(t.Radius+2),
			style.Background(style.Palette.Background),
			style.Shadow(style.BoxShadow{Y: 4, Blur: 16, Color: colorToken("Shadow").Alpha(.12)}),
		)
		height := ui.Current().Size().Peek().Height
		anchor := b.Bounds()
		room := max(anchor.Y, height-anchor.Y-anchor.H) - s.MenuOffset - 3*s.MenuInset
		ui.ScrollView().Style(style.MaxHeight(min(metric("Layout/IconMenuMaxHeight"), max(metric("Layout/MenuMinHeight"), room))), style.MinHeight(0)).Children(func() {
			for _, opt := range options {
				item := sel.Item(tr(opt)).Label(tr(opt)).Style(
					style.Padding(s.MenuItemY, s.MenuItemX),
					style.Radius(t.Radius),
					style.TextColor(style.Palette.Text),
					style.Hover(style.Background(style.Palette.SurfaceHover)),
					style.Focused(style.Background(style.Palette.SurfaceHover)),
					style.Checked(
						style.FontWeight(style.Bold),
						style.Background(colorToken("Selection")),
						style.TextColor(colorToken("SelectionText")),
					),
				)
				item.Children(func() { ui.Text(tr(opt)).Style(style.SingleLine(true)) })
			}
		})
	})
	b.OnChange(func() {
		display := sig.Peek()
		for _, opt := range options {
			if tr(opt) == display {
				*value = opt
				break
			}
		}
	})
	return b
}

// Preserve the select's hit padding while aligning its text with inputs.
func formSelect(value *string, options []string, caption ...string) ui.Element {
	s := uiSpacing.Controls
	return selectField(value, options, caption...).Style(style.Margin(0, s.InputX-s.SelectX))
}

func iconButton(icon, label string, size ...float32) ui.Element {
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(buttonSize), style.Height(buttonSize),
		style.Radius(iconButtonRadius(buttonSize)),
		style.Background(style.Transparent),
		style.Hover(style.Background(colorToken("Hover"))),
		style.Pressed(style.Background(colorToken("Pressed"))),
		style.FocusVisible(style.Background(colorToken("Hover"))),
	)
	base := colorToken("Secondary")
	switch {
	case icon == "close":
		base = colorToken("Close")
	case icon == "star-filled" || icon == "check":
		base = colorToken("Success")
	}
	special := icon == "star-filled" || icon == "check"
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := base
		switch {
		case p.Disabled():
			c = colorToken("Disabled")
		case !special && (p.Hovered() || p.Pressed() || b.FocusVisible()):
			c = colorToken("Text")
		}
		drawIcon(p, r, icon, c)
	})
	return b
}

func primaryIconButton(icon, label string) ui.Element {
	size := uiSpacing.Controls.IconButtonSize
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(size), style.Height(size),
		style.Radius(iconButtonRadius(size)),
		style.Background(style.Palette.Accent),
		style.Hover(style.Background(style.Palette.AccentHover)),
		style.Pressed(style.Background(style.Palette.AccentPressed)),
		style.Disabled(style.Background(colorToken("Disabled"))),
	)
	color := colorToken("AccentText")
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

// accentIconButton highlights only the glyph itself. It is used where a filled
// button would be too heavy for a compact floating surface.
func accentIconButton(icon, label string, size ...float32) ui.Element {
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(buttonSize), style.Height(buttonSize),
		style.Radius(iconButtonRadius(buttonSize)),
		style.Background(style.Transparent),
		style.Hover(style.Background(colorToken("Hover"))),
		style.Pressed(style.Background(colorToken("Pressed"))),
		style.FocusVisible(style.Background(colorToken("Hover"))),
	)
	color := colorToken("Accent")
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := color
		if p.Disabled() {
			c = colorToken("Disabled")
		}
		drawIcon(p, r, icon, c)
	})
	return b
}

func iconButtonRadius(size float32) float32 {
	return min(size/2, metric("Radius/Control"))
}

func pinToggle(value *bool, size ...float32) ui.Element {
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	sig := pointerBool(value)
	b := ui.CheckboxBase(sig).Label(tr("置顶")).Tooltip(func() string {
		if sig.Get() {
			return tr("取消置顶")
		}
		return tr("置顶")
	}).Style(
		style.Width(buttonSize), style.Height(buttonSize),
		style.Radius(iconButtonRadius(buttonSize)),
		style.Background(style.Transparent),
		style.Hover(style.Background(colorToken("Hover"))),
		style.Pressed(style.Background(colorToken("Pressed"))),
		style.FocusVisible(style.Background(colorToken("Hover"))),
	)
	b.OnChange(func() {
		*value = sig.Peek()
		b.Repaint()
	})
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		on := sig.Peek()
		icon := "pin"
		color := colorToken("Secondary")
		if on {
			icon = "pinned"
			color = colorToken("Accent")
		}
		if p.Disabled() {
			color = colorToken("Disabled")
		}
		drawIcon(p, r, icon, color)
	})
	return b
}

func drawIcon(p *ui.Painter, r ui.Rect, name string, color style.Color) {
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
