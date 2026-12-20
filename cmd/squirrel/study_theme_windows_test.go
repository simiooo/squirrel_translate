//go:build windows

package main

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
)

func studyTestLuminance(c s.Color) float64 {
	channel := func(v uint8) float64 {
		n := float64(v) / 255
		if n <= 0.04045 {
			return n / 12.92
		}
		return math.Pow((n+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func studyTestContrast(a, b s.Color) float64 {
	la, lb := studyTestLuminance(a), studyTestLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestStudyPaletteContrast(t *testing.T) {
	palettes := map[string]studyPalette{"light": lightStudyPalette, "dark": darkStudyPalette}
	for theme, p := range palettes {
		pairs := []struct {
			name   string
			fg, bg s.Color
		}{
			{"primary", p.OnPrimary, p.Primary},
			{"mint", p.OnMint, p.Mint},
			{"coral", p.OnCoral, p.Coral},
			{"amber", p.OnAmber, p.Amber},
			{"sky", p.OnSky, p.Sky},
			{"mint soft", p.MintInk, p.MintSoft},
			{"coral soft", p.CoralInk, p.CoralSoft},
			{"amber soft", p.AmberInk, p.AmberSoft},
			{"sky soft", p.SkyInk, p.SkySoft},
		}
		for _, pair := range pairs {
			if ratio := studyTestContrast(pair.fg, pair.bg); ratio < 4.5 {
				t.Errorf("%s %s contrast = %.2f, want >= 4.5", theme, pair.name, ratio)
			}
		}
	}
}
