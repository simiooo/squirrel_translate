//go:build windows

package native

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestMapOverlayRegionSupportsNegativeOriginAndReversedDrag(t *testing.T) {
	// Virtual desktop spanning a left secondary monitor (-1920, 0) + primary (1920x1080) = 3840x1080.
	screen := core.Rect{X: -1920, Y: 0, Width: 3840, Height: 1080}
	// Overlay rendered at 150% DPI -> logical view size 2560 x 720.
	got := MapOverlayRegion(600, 300, 200, 100, 2560, 720, screen)
	want := core.Rect{X: -1920 + 300, Y: 150, Width: 600, Height: 300}
	if got != want {
		t.Fatalf("MapOverlayRegion = %+v, want %+v", got, want)
	}
}

func TestCropScreenshotPNGCropsDownscalesAndRejectsTinyRegions(t *testing.T) {
	screen := core.Rect{X: -100, Y: -50, Width: 400, Height: 300}
	src := image.NewRGBA(image.Rect(0, 0, screen.Width, screen.Height))
	mark := color.RGBA{R: 42, G: 128, B: 220, A: 255}
	for y := 40; y < 140; y++ {
		for x := 60; x < 260; x++ {
			src.SetRGBA(x, y, mark)
		}
	}

	// Tiny accidental click must be rejected.
	if _, _, err := CropScreenshotPNG(src, screen, core.Rect{X: 0, Y: 0, Width: 4, Height: 4}, 2560); err == nil {
		t.Fatal("expected tiny region to be rejected")
	}

	// Normal crop in negative virtual-desktop coordinates.
	data, clamped, err := CropScreenshotPNG(src, screen, core.Rect{X: -40, Y: -10, Width: 200, Height: 100}, 2560)
	if err != nil {
		t.Fatal(err)
	}
	if clamped != (core.Rect{X: -40, Y: -10, Width: 200, Height: 100}) {
		t.Fatalf("unexpected clamped bounds: %+v", clamped)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 200 || decoded.Bounds().Dy() != 100 {
		t.Fatalf("unexpected cropped size: %v", decoded.Bounds())
	}
	r, g, b, _ := decoded.At(10, 10).RGBA()
	if uint8(r>>8) != mark.R || uint8(g>>8) != mark.G || uint8(b>>8) != mark.B {
		t.Fatalf("unexpected pixel color: (%d,%d,%d)", r>>8, g>>8, b>>8)
	}

	// Downscale when exceeding maxEdge.
	scaledBytes, _, err := CropScreenshotPNG(src, screen, core.Rect{X: -40, Y: -10, Width: 200, Height: 100}, 100)
	if err != nil {
		t.Fatal(err)
	}
	scaledImg, err := png.Decode(bytes.NewReader(scaledBytes))
	if err != nil {
		t.Fatal(err)
	}
	if scaledImg.Bounds().Dx() != 100 || scaledImg.Bounds().Dy() != 50 {
		t.Fatalf("expected 100x50 downscaled image, got %v", scaledImg.Bounds())
	}
}

func TestExpandedCaptureRegionUsesMonitorWorkArea(t *testing.T) {
	screen := core.Rect{X: -1920, Y: 0, Width: 3840, Height: 1080}
	leftMonitor := core.Rect{X: -1920, Y: 0, Width: 1920, Height: 1040}
	region := core.Rect{X: -1000, Y: 400, Width: 200, Height: 40}
	got := ExpandedCaptureRegion(region, screen, leftMonitor)
	if got != leftMonitor {
		t.Fatalf("context region did not expand to the monitor work area: %+v", got)
	}
	if got.X > region.X || got.Y > region.Y ||
		got.X+got.Width < region.X+region.Width || got.Y+got.Height < region.Y+region.Height {
		t.Fatalf("context region does not contain the selection: %+v", got)
	}

	// A selection crossing past the work area still stays inside the context.
	taskbarSelection := core.Rect{X: -1200, Y: 1020, Width: 200, Height: 60}
	got = ExpandedCaptureRegion(taskbarSelection, screen, leftMonitor)
	if got.Y+got.Height < taskbarSelection.Y+taskbarSelection.Height {
		t.Fatalf("context region clipped away the selection: %+v", got)
	}

	// A full-screen selection can only be as large as the screen.
	edge := core.Rect{X: -1920, Y: 0, Width: 3840, Height: 1080}
	if got := ExpandedCaptureRegion(edge, screen, core.Rect{}); got != screen {
		t.Fatalf("full-screen selection expanded past the screen: %+v", got)
	}
	// An empty monitor bounds falls back to the screen bounds.
	if got := ExpandedCaptureRegion(region, screen, core.Rect{}); got != screen {
		t.Fatalf("missing monitor bounds did not fall back to the screen: %+v", got)
	}
	// Selections outside the screen are clamped rather than producing negative sizes.
	if got := ExpandedCaptureRegion(core.Rect{X: 5000, Y: 5000, Width: 10, Height: 10}, screen, leftMonitor); got.Width < 0 || got.Height < 0 {
		t.Fatalf("off-screen selection produced an invalid region: %+v", got)
	}
}

func TestLongPressDragStateDisambiguatesDragAndTextSelection(t *testing.T) {
	base := time.Unix(1000, 0)

	t.Run("blocked control never starts drag", func(t *testing.T) {
		s := LongPressDragState{HoldDuration: 240 * time.Millisecond, SlopPx: 5}
		if phase := s.OnDown(10, 10, base, false); phase != DragBlocked {
			t.Fatalf("expected DragBlocked, got %v", phase)
		}
		if s.OnTimer(base.Add(300*time.Millisecond), 10, 10, true) {
			t.Fatal("blocked control triggered drag")
		}
		if s.OnUp() {
			t.Fatal("blocked release should not report pending timer")
		}
	})

	t.Run("immediate movement commits to text selection", func(t *testing.T) {
		s := LongPressDragState{HoldDuration: 240 * time.Millisecond, SlopPx: 5}
		if phase := s.OnDown(100, 100, base, true); phase != DragPending {
			t.Fatalf("expected DragPending, got %v", phase)
		}
		// Small jitter within slop keeps waiting.
		if phase, cancel := s.OnMove(103, 103); phase != DragPending || cancel {
			t.Fatalf("jitter within slop cancelled drag prematurely: phase=%v cancel=%v", phase, cancel)
		}
		// Exceeding slop switches permanently to text selection.
		if phase, cancel := s.OnMove(112, 100); phase != DragSelecting || !cancel {
			t.Fatalf("movement beyond slop did not switch to selecting: phase=%v cancel=%v", phase, cancel)
		}
		// Moving back to origin before hold duration must NOT re-arm dragging.
		if s.OnTimer(base.Add(300*time.Millisecond), 100, 100, true) {
			t.Fatal("selecting gesture flipped into window drag")
		}
	})

	t.Run("holding still past threshold starts window drag", func(t *testing.T) {
		s := LongPressDragState{HoldDuration: 240 * time.Millisecond, SlopPx: 5}
		s.OnDown(50, 50, base, true)
		// Too early: no drag yet.
		if s.OnTimer(base.Add(150*time.Millisecond), 51, 51, true) {
			t.Fatal("drag started before hold duration")
		}
		// Still within slop at 240ms with button down -> start window drag.
		if !s.OnTimer(base.Add(240*time.Millisecond), 52, 48, true) {
			t.Fatal("hold past duration did not trigger window drag")
		}
		if s.Phase() != DragActive {
			t.Fatalf("expected DragActive, got %v", s.Phase())
		}
		s.Reset()
		if s.Phase() != DragIdle {
			t.Fatalf("expected DragIdle after Reset, got %v", s.Phase())
		}
	})

	t.Run("quick release cancels pending timer", func(t *testing.T) {
		s := LongPressDragState{HoldDuration: 240 * time.Millisecond, SlopPx: 5}
		s.OnDown(20, 20, base, true)
		if !s.OnUp() {
			t.Fatal("expected pending timer cancellation on quick release")
		}
		if s.OnTimer(base.Add(300*time.Millisecond), 20, 20, false) {
			t.Fatal("released button triggered drag")
		}
	})
}
