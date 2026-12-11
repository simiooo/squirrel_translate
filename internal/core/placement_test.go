package core

import "testing"

func TestPlaceRememberedClampsAndCascadesMultiWindow(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 1920, Height: 1040}

	// Restores saved bounds cleanly when inside work area and unoccupied.
	saved := Rect{X: 500, Y: 300, Width: 420, Height: 260}
	if got := PlaceRemembered(saved, work, nil, 28); got != saved {
		t.Fatalf("PlaceRemembered = %+v, want %+v", got, saved)
	}

	// Clamps off-screen bounds (e.g. disconnected secondary monitor) into work area.
	offscreen := Rect{X: 3000, Y: -200, Width: 420, Height: 260}
	got := PlaceRemembered(offscreen, work, nil, 28)
	if got.X != 1920-420 || got.Y != 0 {
		t.Fatalf("offscreen bounds not clamped: %+v", got)
	}

	// Cascades away from occupied pinned windows at the same slot.
	occupied := []Rect{
		{X: 500, Y: 300, Width: 420, Height: 260},
		{X: 528, Y: 328, Width: 420, Height: 260},
	}
	cascaded := PlaceRemembered(saved, work, occupied, 28)
	if cascaded.X != 556 || cascaded.Y != 356 {
		t.Fatalf("expected cascaded slot (556,356), got %+v", cascaded)
	}
}
