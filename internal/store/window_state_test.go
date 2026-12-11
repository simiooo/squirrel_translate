package store

import (
	"testing"

	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestWindowStateRoundTrip(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	empty, err := s.LoadWindowState()
	if err != nil {
		t.Fatal(err)
	}
	if empty.Main != nil || empty.ScreenshotPopup != nil || empty.TranslationPopup != nil {
		t.Fatalf("expected empty initial window state, got %+v", empty)
	}

	want := WindowState{
		Main:             &core.Rect{X: 120, Y: 80, Width: 1040, Height: 704},
		ScreenshotPopup:  &core.Rect{X: -800, Y: 200, Width: 440, Height: 280},
		TranslationPopup: &core.Rect{X: 600, Y: 320, Width: 500, Height: 340},
	}
	if err := s.SaveWindowState(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadWindowState()
	if err != nil {
		t.Fatal(err)
	}
	if got.Main == nil || *got.Main != *want.Main ||
		got.ScreenshotPopup == nil || *got.ScreenshotPopup != *want.ScreenshotPopup ||
		got.TranslationPopup == nil || *got.TranslationPopup != *want.TranslationPopup {
		t.Fatalf("window state mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}
