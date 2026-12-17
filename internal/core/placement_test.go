package core

import "testing"

func TestPlaceCenteredAnchorsPopupToSelection(t *testing.T) {
	work := Rect{X: 0, Y: 0, Width: 2560, Height: 1400}
	anchor := Rect{X: 1200, Y: 500, Width: 400, Height: 120}
	if got := PlaceCentered(anchor, work, 620, 360, 8); got != (Rect{X: 1090, Y: 628, Width: 620, Height: 360}) {
		t.Fatalf("hovering popup should center under the selection, got %+v", got)
	}
	right := Rect{X: 2440, Y: 500, Width: 100, Height: 40}
	if got := PlaceCentered(right, work, 620, 360, 8); got.X != work.Width-620 {
		t.Fatalf("right-edge popup did not clamp inside work area: %+v", got)
	}
	bottom := Rect{X: 800, Y: 1250, Width: 400, Height: 120}
	if got := PlaceCentered(bottom, work, 620, 360, 8); got.Y != 1250-360-8 {
		t.Fatalf("bottom-edge popup did not flip above the selection: %+v", got)
	}
}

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
