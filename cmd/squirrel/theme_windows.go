//go:build windows

package main

import (
	"sync"
	"sync/atomic"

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

func (a *appTheme) color(name string) ui.Color {
	value, ok := a.data.colors[name]
	if !ok {
		panic("unknown app theme color: " + name)
	}
	return ui.Hex(value)
}

func (a *appTheme) metric(name string) float32 {
	value, ok := a.data.metrics[name]
	if !ok {
		panic("unknown app theme metric: " + name)
	}
	return value
}

func resolvedDark(c *ui.Context) bool {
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

func themeFor(c *ui.Context) *appTheme {
	if c != nil {
		if found, ok := appThemeByUI.Load(c.Theme()); ok {
			return found.(*appTheme)
		}
	}
	return currentAppTheme()
}

// provideTheme is the application theme provider: it resolves the current
// appearance, derives the tokens, applies the resulting mygo theme to c, and
// makes it the active theme for metrics. Both light and dark variants are
// cached, so a rebuild reuses the same provider pointer.
func provideTheme(c *ui.Context) *appTheme {
	a, err := cachedAppTheme(resolvedDark(c), false)
	if err != nil {
		panic(err)
	}
	activeAppTheme.Store(a)
	c.SetTheme(a.ui)
	return a
}

// invalidateAppThemes is called when component spacing changes; the mygo
// theme embeds the spacing unit, so cached themes must be rebuilt.
func invalidateAppThemes() {
	appThemes.Range(func(key, _ any) bool {
		appThemes.Delete(key)
		return true
	})
	activeAppTheme.Store(nil)
}

func colorToken(c *ui.Context, name string) ui.Color {
	return themeFor(c).color(name)
}

// activeColor is for callbacks that run after a build and have no context.
func activeColor(name string) ui.Color {
	return currentAppTheme().color(name)
}

func metric(name string) float32 {
	return currentAppTheme().metric(name)
}

func metricFor(c *ui.Context, name string) float32 {
	return themeFor(c).metric(name)
}

type actionTone uint8

const (
	neutralAction actionTone = iota
	primaryAction
	dangerAction
	successAction
)

func actionAppearance(c *ui.Context, b ui.Element, tone actionTone) ui.Color {
	fg, hover, pressed := "Secondary", "Hover", "Pressed"
	switch tone {
	case primaryAction:
		fg, hover, pressed = "Accent", "AccentHover", "AccentPressed"
	case dangerAction:
		fg, hover, pressed = "Danger", "DangerHover", "DangerPressed"
	case successAction:
		fg, hover, pressed = "Success", "SuccessSubtle", "SuccessSubtle"
	}
	color := colorToken(c, fg)
	b.Background(ui.Transparent).Radius(metric("Radius/Control"))
	if b.IsDisabled() {
		return colorToken(c, "Disabled")
	}
	if b.Pressed() {
		b.Background(colorToken(c, pressed))
	} else if b.Hovered() {
		b.Background(colorToken(c, hover))
	}
	return color
}

func primaryButton(c *ui.Context, label string, icon ...string) ui.Element {
	return toneButton(c, label, primaryAction, icon...)
}
func dangerButton(c *ui.Context, label string, icon ...string) ui.Element {
	return toneButton(c, label, dangerAction, icon...)
}

func sectionTitle(c *ui.Context, title string) {
	ui.Text(c, tr(title)).FontSize(metric("Type/Reading")).Bold()
}

// failure is the shared incomplete-translation message of every popup.
func failure(c *ui.Context, message string) {
	ui.Column(c).Gap(metric("Space/4")).Children(func() {
		ui.Text(c, tr("翻译未完成")).FontSize(metric("Type/Reading")).Bold()
		ui.Text(c, message).FontSize(metric("Type/Body")).TextColor(c.Theme().TextMuted).Selectable()
	})
}

func surfaceCard(c *ui.Context, padding float32, children func()) {
	ui.Column(c).Padding(padding).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip().Children(children)
}

func selectedAppearance(c *ui.Context, b ui.Element, selected bool) ui.Color {
	color := actionAppearance(c, b, neutralAction)
	if selected {
		color = colorToken(c, "SelectionText")
		bg := "Selection"
		if b.Hovered() {
			bg = "SelectionHover"
		}
		b.Background(colorToken(c, bg)).Bold()
	}
	return color
}
