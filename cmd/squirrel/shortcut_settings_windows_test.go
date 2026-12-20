//go:build windows

package main

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestShortcutFromPressFormatsAccelerators(t *testing.T) {
	cases := []struct {
		key  ui.Key
		mods ui.Modifiers
		want string
		ok   bool
	}{
		{ui.KeyK, ui.Ctrl | ui.Alt, "Ctrl+Alt+K", true},
		{ui.KeyZ, ui.Super | ui.Ctrl | ui.Alt | ui.Shift, "Super+Ctrl+Alt+Shift+Z", true},
		{ui.KeyF5, 0, "F5", true},
		{ui.KeyF12, ui.Shift, "Shift+F12", true},
		{ui.KeyEqual, ui.Ctrl | ui.Shift, "Ctrl+Shift+=", true},
		{ui.KeyComma, ui.Ctrl | ui.Alt, "Ctrl+Alt+,", true},
		{ui.KeySpace, ui.Ctrl | ui.Alt, "Ctrl+Alt+Space", true},
		{ui.KeyK, 0, "", false},
		{ui.KeyK, ui.Shift, "", false},
		{ui.KeyUnknown, ui.Ctrl | ui.Alt, "", false},
		{ui.KeyEscape, ui.Ctrl, "", false},
	}
	for _, tc := range cases {
		got, ok := shortcutFromPress(tc.key, tc.mods)
		if got != tc.want || ok != tc.ok {
			t.Errorf("shortcutFromPress(%v,%v)=%q,%v want %q,%v", tc.key, tc.mods, got, ok, tc.want, tc.ok)
		}
	}
}

type fakeShortcuts struct {
	registered map[string]bool
}

func (f *fakeShortcuts) register(acc string, _ func()) error {
	if f.registered == nil {
		f.registered = map[string]bool{}
	}
	if f.registered[acc] {
		return fmt.Errorf("already registered: %s", acc)
	}
	f.registered[acc] = true
	return nil
}

func (f *fakeShortcuts) unregister(acc string) {
	delete(f.registered, acc)
}

func TestShortcutSettingsRecordCombinations(t *testing.T) {
	cfg := core.DefaultConfig()
	fake := &fakeShortcuts{}
	a := &application{
		cfg: cfg, draft: cfg.Clone(), tab: 3, settingsTab: 2, timeoutDraft: "90",
		shortcutHooks: &shortcutHooks{register: fake.register, unregister: fake.unregister},
	}
	a.registerShortcuts("", "")
	if !fake.registered[cfg.Shortcut] || !fake.registered[cfg.ScreenshotShortcut] {
		t.Fatalf("startup shortcuts not registered: %+v", fake.registered)
	}
	tt := ui.NewTester(a.view, 1040, 704)

	if err := tt.Click("全局快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.shortcutRecording != shortcutRecordSelection || len(fake.registered) != 0 {
		t.Fatalf("click did not start recording and suspend shortcuts: recording=%q registered=%+v", a.shortcutRecording, fake.registered)
	}
	if _, ok := tt.Find("请按下快捷键…"); !ok {
		t.Fatalf("recording hint missing; texts=%v", tt.Texts())
	}

	// Bare and Shift-only keys must neither capture nor leave recording.
	tt.Key(0, ui.KeyK)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyK)
	tt.Frame()
	if a.shortcutRecording != shortcutRecordSelection || a.draft.Shortcut != cfg.Shortcut {
		t.Fatalf("typing keys changed the shortcut: recording=%q shortcut=%q", a.shortcutRecording, a.draft.Shortcut)
	}

	tt.Key(ui.Ctrl|ui.Alt, ui.KeyK)
	tt.Frame()
	if a.shortcutRecording != "" || a.draft.Shortcut != "Ctrl+Alt+K" {
		t.Fatalf("chord not captured: recording=%q shortcut=%q", a.shortcutRecording, a.draft.Shortcut)
	}
	if !fake.registered[cfg.Shortcut] || !fake.registered[cfg.ScreenshotShortcut] {
		t.Fatalf("shortcuts not restored after capture: %+v", fake.registered)
	}
	if _, ok := tt.Find("Ctrl+Alt+K"); !ok {
		t.Fatalf("captured shortcut not shown: %v", tt.Texts())
	}

	// Escape cancels without changing the value.
	if err := tt.Click("截图翻译快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.shortcutRecording != "" || a.draft.ScreenshotShortcut != cfg.ScreenshotShortcut {
		t.Fatalf("escape did not cancel: recording=%q shortcut=%q", a.shortcutRecording, a.draft.ScreenshotShortcut)
	}
	if len(fake.registered) != 2 {
		t.Fatalf("shortcuts not restored after cancel: %+v", fake.registered)
	}

	// Delete clears the optional screenshot shortcut so it can be disabled.
	if err := tt.Click("截图翻译快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if a.shortcutRecording != "" || a.draft.ScreenshotShortcut != "" {
		t.Fatalf("delete did not clear screenshot shortcut: recording=%q shortcut=%q", a.shortcutRecording, a.draft.ScreenshotShortcut)
	}
	if len(fake.registered) != 2 {
		t.Fatalf("shortcuts not restored after clearing: %+v", fake.registered)
	}

	// Losing focus ends recording and restores shortcuts.
	if err := tt.Click("全局快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.shortcutRecording == "" {
		t.Fatal("second click did not start recording")
	}
	tt.ClickAt(ui.Point{X: 760, Y: 560})
	tt.Frame()
	if a.shortcutRecording != "" || len(fake.registered) != 2 {
		t.Fatalf("focus loss did not end recording: recording=%q registered=%+v", a.shortcutRecording, fake.registered)
	}

	// Leaving the shortcut pane also ends recording and restores shortcuts.
	if err := tt.Click("全局快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("设置：外观"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.shortcutRecording != "" || len(fake.registered) != 2 {
		t.Fatalf("pane switch did not end recording: recording=%q registered=%+v", a.shortcutRecording, fake.registered)
	}
}
