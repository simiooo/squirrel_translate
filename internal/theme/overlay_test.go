package theme

import "testing"

func TestMetaStateOverlayTokens(t *testing.T) {
	hover, err := StateOverlay("#053659", OverlayHover)
	if err != nil {
		t.Fatal(err)
	}
	if hover != "#0536590C" {
		t.Fatalf("light hover overlay = %s, want #0536590C", hover)
	}
	pressed, err := StateOverlay("#053659", OverlayPressed)
	if err != nil {
		t.Fatal(err)
	}
	if pressed != "#05365919" {
		t.Fatalf("light pressed overlay = %s, want #05365919", pressed)
	}
	darkHover, err := StateOverlay("#FFFFFF", OverlayHover)
	if err != nil {
		t.Fatal(err)
	}
	if darkHover != "#FFFFFF0C" {
		t.Fatalf("dark hover overlay = %s, want #FFFFFF0C", darkHover)
	}
	darkPressed, err := StateOverlay("#FFFFFF", OverlayPressed)
	if err != nil {
		t.Fatal(err)
	}
	if darkPressed != "#FFFFFF19" {
		t.Fatalf("dark pressed overlay = %s, want #FFFFFF19", darkPressed)
	}
	if _, err := StateOverlay("not-a-color", OverlayHover); err == nil {
		t.Fatal("invalid overlay ink was accepted")
	}
}
