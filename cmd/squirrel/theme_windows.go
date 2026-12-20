//go:build windows

package main

import (
	"sync"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var appearance = "跟随系统"

const appFontFamily = "Segoe UI Variable Text, Microsoft YaHei UI, Microsoft YaHei, sans-serif"

// appTheme is one generated appearance: the mygo theme handed to the context
// plus the application role colors and metrics. The *ui.Theme pointer is the
// provider key, so code with only a *ui.Context can resolve the tokens that
// belong to its subtree.
type appTheme struct {
	data appThemeData
	ui   *ui.Theme
}

type appThemeKey struct {
	dark    bool
	compact bool
}

var (
	appThemes      sync.Map // appThemeKey -> *appTheme
	appThemeByUI   sync.Map // *ui.Theme -> *appTheme
	activeAppTheme atomic.Pointer[appTheme]
)

func (a *appTheme) color(name string) s.Color {
	value, ok := a.data.colors[name]
	if !ok {
		panic("unknown app theme color: " + name)
	}
	return s.Hex(value)
}

func (a *appTheme) metric(name string) float32 {
	value, ok := a.data.metrics[name]
	if !ok {
		panic("unknown app theme metric: " + name)
	}
	return value
}

func resolvedDark() bool {
	c := ui.Current()
	dark := c.Theme().Dark
	switch appearance {
	case "浅色":
		dark = false
	case "深色":
		dark = true
	}
	return dark
}

func newAppTheme(dark, compact bool) (*appTheme, error) {
	spec := lightThemeSpec
	if dark {
		spec = darkThemeSpec
	}
	spec.compact = compact
	data, err := buildAppThemeData(spec)
	if err != nil {
		return nil, err
	}
	t := *ui.LightTheme()
	if dark {
		t = *ui.DarkTheme()
	}
	theme := &appTheme{data: data, ui: &t}
	applyAppTheme(theme)
	appThemeByUI.Store(theme.ui, theme)
	return theme, nil
}

func applyAppTheme(a *appTheme) {
	t := a.ui
	t.Dark = a.data.dark
	t.Radius = a.metric("Radius/Control")
	t.FontSize = a.metric("Type/Body")
	t.Font = appFontFamily
	t.Spacing = uiSpacing.Controls.Unit
	t.Background = a.color("Canvas")
	t.Surface = a.color("Surface")
	t.SurfaceHover = a.color("Hover")
	t.SurfacePressed = a.color("Pressed")
	t.Border = a.color("Rule")
	t.Text = a.color("Text")
	t.TextMuted = a.color("Muted")
	t.Accent = a.color("Accent")
	t.AccentHover = a.color("AccentHover")
	t.AccentPressed = a.color("AccentPressed")
	t.AccentText = a.color("AccentText")
	t.Warning = a.color("Warning")
	t.Success = a.color("Success")
	t.Danger = a.color("Danger")
	t.Selection = a.color("TextSelection")
	t.Focus = a.color("Focus")
	// Meta Astryx's keyboard focus ring uses a 2px outline 3px outside the
	// element; keep the width default and match the offset.
	t.FocusRingOffset = 3
	t.Scrollbar = a.color("Scrollbar")
	t.ScrollbarWidth = a.metric("Scrollbar/Width")
}

func cachedAppTheme(dark, compact bool) (*appTheme, error) {
	key := appThemeKey{dark: dark, compact: compact}
	if cached, ok := appThemes.Load(key); ok {
		return cached.(*appTheme), nil
	}
	generated, err := newAppTheme(dark, compact)
	if err != nil {
		return nil, err
	}
	actual, _ := appThemes.LoadOrStore(key, generated)
	return actual.(*appTheme), nil
}

func currentAppTheme() *appTheme {
	if a := activeAppTheme.Load(); a != nil {
		return a
	}
	a, err := cachedAppTheme(false, false)
	if err != nil {
		panic(err)
	}
	activeAppTheme.Store(a)
	return a
}

func themeFor() *appTheme {
	c := ui.Current()
	if c != nil {
		if found, ok := appThemeByUI.Load(c.Theme()); ok {
			return found.(*appTheme)
		}
	}
	return currentAppTheme()
}

// provideTheme is the application theme provider: it resolves the current
// appearance, derives the tokens, applies the resulting mygo theme to the
// window, and makes it the active theme for metrics. Both light and dark
// variants are cached, so a rebuild reuses the same provider pointer.
func provideTheme() *appTheme {
	c := ui.Current()
	a, err := cachedAppTheme(resolvedDark(), false)
	if err != nil {
		panic(err)
	}
	activeAppTheme.Store(a)
	if appearance == "跟随系统" {
		light, _ := cachedAppTheme(false, false)
		dark, _ := cachedAppTheme(true, false)
		if light != nil && dark != nil {
			c.SetThemes(light.ui, dark.ui)
			if resolvedDark() != a.data.dark {
				if resolvedDark() {
					a = dark
				} else {
					a = light
				}
				activeAppTheme.Store(a)
			}
		}
	} else {
		c.SetTheme(a.ui)
	}
	return a
}

// invalidateAppThemes is called when component spacing changes; the mygo
// theme embeds the spacing unit, so cached themes must be rebuilt.
func invalidateAppThemes() {
	appThemes.Range(func(key, _ any) bool {
		appThemes.Delete(key)
		return true
	})
	appThemeByUI.Range(func(key, _ any) bool {
		appThemeByUI.Delete(key)
		return true
	})
	activeAppTheme.Store(nil)
}

func colorToken(name string) s.Color {
	return themeFor().color(name)
}

// activeColor is for callbacks that run after a build and have no context.
func activeColor(name string) s.Color {
	return currentAppTheme().color(name)
}

func metric(name string) float32 {
	return currentAppTheme().metric(name)
}

func metricFor(name string) float32 {
	return themeFor().metric(name)
}

type actionTone uint8

const (
	neutralAction actionTone = iota
	primaryAction
	dangerAction
	successAction
)

func toneColors(tone actionTone) (fg, hover, pressed string) {
	fg, hover, pressed = "Secondary", "Hover", "Pressed"
	switch tone {
	case primaryAction:
		fg, hover, pressed = "Accent", "AccentHover", "AccentPressed"
	case dangerAction:
		fg, hover, pressed = "Danger", "DangerHover", "DangerPressed"
	case successAction:
		fg, hover, pressed = "Success", "SuccessSubtle", "SuccessSubtle"
	}
	return fg, hover, pressed
}

func actionAppearance(b ui.Element, tone actionTone) s.Color {
	fg, hover, pressed := toneColors(tone)
	color := colorToken(fg)
	b.Style(
		s.Background(s.Transparent),
		s.Radius(metric("Radius/Control")),
		s.TextColor(color),
		s.Hover(s.Background(colorToken(hover))),
		s.Pressed(s.Background(colorToken(pressed))),
		s.Disabled(s.TextColor(colorToken("Disabled"))),
	)
	return color
}

func primaryButton(label string, icon ...string) ui.Element {
	return toneButton(label, primaryAction, icon...)
}
func dangerButton(label string, icon ...string) ui.Element {
	return toneButton(label, dangerAction, icon...)
}

func sectionTitle(title string) {
	ui.Text(tr(title)).Style(s.FontSize(metric("Type/Reading")), s.FontWeight(s.Bold))
}

// failure is the shared incomplete-translation message of every popup.
func failure(message string) {
	ui.Column().Style(s.Gap(metric("Space/4"))).Children(func() {
		ui.Text(tr("翻译未完成")).Style(s.FontSize(metric("Type/Reading")), s.FontWeight(s.Bold))
		ui.Text(message).Style(s.FontSize(metric("Type/Body")), s.TextColor(s.Palette.TextMuted)).Selectable()
	})
}

func surfaceCard(padding float32, children func()) {
	ui.Column().Style(s.Padding(padding), s.Radius(metric("Radius/Card")), s.Background(s.Palette.Surface), s.Overflow(s.Clip)).Children(children)
}

func selectedAppearance(b ui.Element, selected bool) s.Color {
	color := actionAppearance(b, neutralAction)
	if selected {
		color = colorToken("SelectionText")
		b.Style(
			s.Background(colorToken("Selection")),
			s.Hover(s.Background(colorToken("SelectionHover"))),
			s.TextColor(color),
			s.FontWeight(s.Bold),
		)
	}
	return color
}
