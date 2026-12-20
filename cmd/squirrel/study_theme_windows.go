//go:build windows

package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/theme"
)

// studyPalette gives the learning surface a brighter, game-like color set
// while the rest of the app keeps its calm monochrome workspace tokens.
// Light and dark variants share the same roles so every state stays legible.
type studyPalette struct {
	Primary        s.Color
	PrimaryHover   s.Color
	PrimaryPressed s.Color
	OnPrimary      s.Color
	PrimarySoft    s.Color
	PrimaryBorder  s.Color

	Mint       s.Color
	MintSoft   s.Color
	MintBorder s.Color
	MintInk    s.Color
	OnMint     s.Color

	Coral       s.Color
	CoralSoft   s.Color
	CoralBorder s.Color
	CoralInk    s.Color
	OnCoral     s.Color

	Amber     s.Color
	AmberSoft s.Color
	AmberInk  s.Color
	OnAmber   s.Color

	Sky     s.Color
	SkySoft s.Color
	SkyInk  s.Color
	OnSky   s.Color

	Card       s.Color
	CardBorder s.Color
	CardLip    s.Color
	Ink        s.Color
	InkMuted   s.Color
	Rule       s.Color
	Track      s.Color
}

// studyOnColor picks the neutral ink or white foreground that keeps the
// strongest WCAG contrast against the bright game surface underneath it.
func studyOnColor(background, ink string) s.Color {
	best, err := theme.BestContrastAgainst([]string{background}, ink, "#FFFFFF")
	if err != nil {
		return s.Hex(ink)
	}
	return s.Hex(best)
}

var lightStudyPalette = studyPalette{
	Primary:        s.Hex("#2547FF"),
	PrimaryHover:   s.Hex("#1C38E8"),
	PrimaryPressed: s.Hex("#1429C4"),
	OnPrimary:      studyOnColor("#2547FF", "#111014"),
	PrimarySoft:    s.Hex("#EEF1FF"),
	PrimaryBorder:  s.Hex("#B7C2FF"),

	Mint:       s.Hex("#3D7A14"),
	MintSoft:   s.Hex("#F3FAD4"),
	MintBorder: s.Hex("#D2EE70"),
	MintInk:    s.Hex("#35530A"),
	OnMint:     studyOnColor("#3D7A14", "#111014"),

	Coral:       s.Hex("#DC2859"),
	CoralSoft:   s.Hex("#FFF0F5"),
	CoralBorder: s.Hex("#FFB6C8"),
	CoralInk:    s.Hex("#A1103D"),
	OnCoral:     studyOnColor("#DC2859", "#111014"),

	Amber:     s.Hex("#C2410C"),
	AmberSoft: s.Hex("#FFF6DC"),
	AmberInk:  s.Hex("#7C4B00"),
	OnAmber:   studyOnColor("#C2410C", "#111014"),

	Sky:     s.Hex("#007F8E"),
	SkySoft: s.Hex("#E4FAFC"),
	SkyInk:  s.Hex("#00525B"),
	OnSky:   studyOnColor("#007F8E", "#111014"),

	Card:       s.Hex("#FFFDF8"),
	CardBorder: s.Hex("#E4DDEC"),
	CardLip:    s.Hex("#C9C0D7"),
	Ink:        s.Hex("#16131D"),
	InkMuted:   s.Hex("#6E657C"),
	Rule:       s.Hex("#F0EBF6"),
	Track:      s.Hex("#E9E3F2"),
}

var darkStudyPalette = studyPalette{
	Primary:        s.Hex("#7C8CFF"),
	PrimaryHover:   s.Hex("#95A3FF"),
	PrimaryPressed: s.Hex("#6373F5"),
	OnPrimary:      studyOnColor("#7C8CFF", "#0D0B12"),
	PrimarySoft:    s.Hex("#1B1D3A"),
	PrimaryBorder:  s.Hex("#3D47A8"),

	Mint:       s.Hex("#C6F04A"),
	MintSoft:   s.Hex("#1D2A11"),
	MintBorder: s.Hex("#5B7D24"),
	MintInk:    s.Hex("#D7F88F"),
	OnMint:     studyOnColor("#C6F04A", "#0D0B12"),

	Coral:       s.Hex("#FF6B8D"),
	CoralSoft:   s.Hex("#34131E"),
	CoralBorder: s.Hex("#8F334B"),
	CoralInk:    s.Hex("#FFB8C8"),
	OnCoral:     studyOnColor("#FF6B8D", "#0D0B12"),

	Amber:     s.Hex("#FFC65A"),
	AmberSoft: s.Hex("#2E2211"),
	AmberInk:  s.Hex("#FFDD9A"),
	OnAmber:   studyOnColor("#FFC65A", "#0D0B12"),

	Sky:     s.Hex("#35C8D8"),
	SkySoft: s.Hex("#0D2830"),
	SkyInk:  s.Hex("#9CEAF4"),
	OnSky:   studyOnColor("#35C8D8", "#0D0B12"),

	Card:       s.Hex("#17141F"),
	CardBorder: s.Hex("#353044"),
	CardLip:    s.Hex("#514A66"),
	Ink:        s.Hex("#F8F4FF"),
	InkMuted:   s.Hex("#B2AABF"),
	Rule:       s.Hex("#272233"),
	Track:      s.Hex("#2D273A"),
}

func studyColors() studyPalette {
	if ui.Untrack(func() bool { return ui.Current().Theme().Dark }) {
		return darkStudyPalette
	}
	return lightStudyPalette
}

// studyRadius tightens the card geometry below the app's generic 16px cards
// so game controls read as tactile pieces instead of soft floating panels.
func studyRadius() float32 { return metric("Radius/Control") + 2 }

func studyChipRadius() float32 { return max(float32(6), metric("Radius/Control")-2) }
