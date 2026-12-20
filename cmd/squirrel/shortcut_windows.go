//go:build windows

package main

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	shortcutRecordSelection  = "selection"
	shortcutRecordScreenshot = "screenshot"
)

// shortcutHooks lets tests stand in for the native global shortcut registry.
type shortcutHooks struct {
	register   func(acc string, fn func()) error
	unregister func(acc string)
}

func (a *application) registerShortcut(acc string, fn func()) error {
	if a.shortcutHooks != nil {
		return a.shortcutHooks.register(acc, fn)
	}
	return mygo.GlobalShortcut.Register(acc, fn)
}

func (a *application) unregisterShortcut(acc string) {
	if acc == "" {
		return
	}
	if a.shortcutHooks != nil {
		a.shortcutHooks.unregister(acc)
		return
	}
	mygo.GlobalShortcut.Unregister(acc)
}

// beginShortcutRecording pauses the registered global shortcuts so a
// combination that is currently bound can be captured instead of firing.
func (a *application) beginShortcutRecording(field string) {
	if a.shortcutRecording == field {
		return
	}
	if !a.shortcutsSuspended {
		a.unregisterShortcut(a.cfg.Shortcut)
		a.unregisterShortcut(a.cfg.ScreenshotShortcut)
		a.shortcutsSuspended = true
	}
	a.shortcutRecording = field
}

func (a *application) endShortcutRecording() {
	if a.shortcutRecording == "" {
		return
	}
	a.shortcutRecording = ""
	if a.shortcutsSuspended {
		a.shortcutsSuspended = false
		a.registerShortcuts("", "")
	}
}

// shortcutRecordKey handles the focused recorder: when it is not yet
// recording, Enter or Space starts it; while recording, a chord is
// captured, Escape cancels, and Delete or Backspace clears the optional
// screenshot shortcut.
func (a *application) shortcutRecordKey(field string, value *string, ev ui.KeyEvent) bool {
	if a.shortcutRecording != field {
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			a.beginShortcutRecording(field)
			a.bump()
			return true
		}
		return false
	}
	if ev.Repeat {
		return true
	}
	if ev.Key == ui.KeyEscape && ev.Mods == 0 {
		a.endShortcutRecording()
		a.bump()
		return true
	}
	if field == shortcutRecordScreenshot && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && ev.Mods == 0 {
		*value = ""
		a.endShortcutRecording()
		a.bump()
		return true
	}
	if combo, ok := shortcutFromPress(ev.Key, ev.Mods); ok {
		*value = combo
		a.endShortcutRecording()
		a.bump()
		return true
	}
	return false
}

func (a *application) shortcutRecordField(field string, value *string, placeholder, label string, minWidth, maxWidth float32, tooltip ...string) ui.Element {
	s := uiSpacing.Controls
	tip := label
	if len(tooltip) > 0 && tooltip[0] != "" {
		tip = tooltip[0]
	}
	recording := a.shortcutRecording == field
	shown := *value
	muted := false
	if recording {
		shown = tr("请按下快捷键…")
		muted = true
	} else if shown == "" {
		shown = tr(placeholder)
		muted = true
	}
	row := ui.Row().Focusable().FocusRing(false).Style(
		style.Padding(s.InputY, s.InputX),
		style.Width(settingsAdaptiveWidth(shown, minWidth, maxWidth)),
		style.Background(colorToken("Panel")),
		style.Radius(metric("Radius/Control")),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Focused(style.Background(style.Palette.SurfaceHover)),
	).Label(tr(label)).Tooltip(tr(tip))
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress || ev.Button != 0 {
			return
		}
		if a.shortcutRecording != field {
			a.beginShortcutRecording(field)
			a.bump()
		}
	})
	row.OnFocus(func(in bool) {
		if in {
			return
		}
		if a.shortcutRecording == field {
			a.endShortcutRecording()
			a.bump()
		}
	})
	row.OnKey(func(ev ui.KeyEvent) bool {
		return a.shortcutRecordKey(field, value, ev)
	})
	row.OnKeyUp(func(ev ui.KeyEvent) bool {
		return a.shortcutRecording == field
	})
	row.Children(func() {
		color := colorToken("Text")
		if muted {
			color = colorToken("Muted")
		}
		ui.Text(shown).Style(style.FontSize(metric("Type/Body")), style.TextColor(color), style.SingleLine(true))
	})
	return row
}

// shortcutFromPress formats a captured key press as an accelerator string
// GlobalShortcut accepts, such as "Ctrl+Alt+K". Modifier-only presses and
// bare typing keys are rejected; function keys work on their own.
func shortcutFromPress(key ui.Key, mods ui.Modifiers) (string, bool) {
	name, ok := shortcutKeyName(key)
	if !ok {
		return "", false
	}
	mods &= ui.Super | ui.Ctrl | ui.Alt | ui.Shift
	functionKey := key >= ui.KeyF1 && key <= ui.KeyF12
	if mods&(ui.Super|ui.Ctrl|ui.Alt) == 0 && !functionKey {
		return "", false
	}
	var parts []string
	if mods&ui.Super != 0 {
		parts = append(parts, "Super")
	}
	if mods&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, name)
	return strings.Join(parts, "+"), true
}

func shortcutKeyName(key ui.Key) (string, bool) {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return string(rune('A' + rune(key-ui.KeyA))), true
	case key >= ui.Key0 && key <= ui.Key9:
		return string(rune('0' + rune(key-ui.Key0))), true
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		return "F" + strconv.Itoa(int(key-ui.KeyF1)+1), true
	}
	switch key {
	case ui.KeySpace:
		return "Space", true
	case ui.KeyTab:
		return "Tab", true
	case ui.KeyEnter:
		return "Enter", true
	case ui.KeyBackspace:
		return "Backspace", true
	case ui.KeyDelete:
		return "Delete", true
	case ui.KeyInsert:
		return "Insert", true
	case ui.KeyHome:
		return "Home", true
	case ui.KeyEnd:
		return "End", true
	case ui.KeyPageUp:
		return "PageUp", true
	case ui.KeyPageDown:
		return "PageDown", true
	case ui.KeyLeft:
		return "Left", true
	case ui.KeyRight:
		return "Right", true
	case ui.KeyUp:
		return "Up", true
	case ui.KeyDown:
		return "Down", true
	case ui.KeyMinus:
		return "-", true
	case ui.KeyEqual:
		return "=", true
	case ui.KeyComma:
		return ",", true
	case ui.KeyPeriod:
		return ".", true
	case ui.KeySlash:
		return "/", true
	case ui.KeySemicolon:
		return ";", true
	case ui.KeyQuote:
		return "'", true
	case ui.KeyBracketLeft:
		return "[", true
	case ui.KeyBracketRight:
		return "]", true
	case ui.KeyBackslash:
		return "\\", true
	case ui.KeyBackquote:
		return "`", true
	}
	return "", false
}
