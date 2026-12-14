package design

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestAppIconKeepsTransparentRoundedCorners(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(IconPNG))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	for _, p := range []image.Point{
		{b.Min.X, b.Min.Y},
		{b.Max.X - 1, b.Min.Y},
		{b.Min.X, b.Max.Y - 1},
		{b.Max.X - 1, b.Max.Y - 1},
	} {
		if _, _, _, a := img.At(p.X, p.Y).RGBA(); a != 0 {
			t.Fatalf("icon corner %v alpha = %d, want transparent", p, a)
		}
	}
	if _, _, _, a := img.At(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2).RGBA(); a != 0xffff {
		t.Fatalf("icon center alpha = %d, want opaque", a)
	}
	if bytes.Contains(IconSVG, []byte(`<rect width="256" height="256" fill="#FFFFFF"/>`)) {
		t.Fatal("icon SVG still contains an opaque white background")
	}
}
