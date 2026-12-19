//go:build windows

package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/theme"
)

// studyPalette gives the learning surface a brighter, game-like color set
// while the rest of the app keeps its calm monochrome workspace tokens.
// Light and dark variants share the same roles so every state stays legible.
type studyPalette struct {
	Primary        ui.Color
	PrimaryHover   ui.Color
	PrimaryPressed ui.Color
	OnPrimary      ui.Color
	PrimarySoft    ui.Color
	PrimaryBorder  ui.Color

	Mint       ui.Color
	MintSoft   ui.Color
	MintBorder ui.Color
	MintInk    ui.Color
	OnMint     ui.Color

	Coral       ui.Color
	CoralSoft   ui.Color
	CoralBorder ui.Color
	CoralInk    ui.Color
	OnCoral     ui.Color

	Amber     ui.Color
	AmberSoft ui.Color
	AmberInk  ui.Color
	OnAmber   ui.Color

	Sky     ui.Color
	SkySoft ui.Color
	SkyInk  ui.Color
	OnSky   ui.Color

	Card       ui.Color
	CardBorder ui.Color
	CardLip    ui.Color
	Ink        ui.Color
	InkMuted   ui.Color
	Rule       ui.Color
	Track      ui.Color
}

// studyOnColor picks the neutral ink or white foreground that keeps the
// strongest WCAG contrast against the bright game surface underneath it.
func studyOnColor(background, ink string) ui.Color {
	best, err := theme.BestContrastAgainst([]string{background}, ink, "#FFFFFF")
	if err != nil {
		return ui.Hex(ink)
	}
	return ui.Hex(best)
}

var lightStudyPalette = studyPalette{
	Primary:        ui.Hex("#2547FF"),
	PrimaryHover:   ui.Hex("#1C38E8"),
	PrimaryPressed: ui.Hex("#1429C4"),
	OnPrimary:      studyOnColor("#2547FF", "#111014"),
	PrimarySoft:    ui.Hex("#EEF1FF"),
	PrimaryBorder:  ui.Hex("#B7C2FF"),

	Mint:       ui.Hex("#B5E61D"),
	MintSoft:   ui.Hex("#F3FAD4"),
	MintBorder: ui.Hex("#D2EE70"),
	MintInk:    ui.Hex("#35530A"),
	OnMint:     studyOnColor("#B5E61D", "#111014"),

	Coral:       ui.Hex("#FF4D79"),
	CoralSoft:   ui.Hex("#FFF0F5"),
	CoralBorder: ui.Hex("#FFB6C8"),
	CoralInk:    ui.Hex("#A1103D"),
	OnCoral:     studyOnColor("#FF4D79", "#111014"),

	Amber:     ui.Hex("#FFB21E"),
	AmberSoft: ui.Hex("#FFF6DC"),
	AmberInk:  ui.Hex("#7C4B00"),
	OnAmber:   studyOnColor("#FFB21E", "#111014"),

	Sky:     ui.Hex("#009FB0"),
	SkySoft: ui.Hex("#E4FAFC"),
	SkyInk:  ui.Hex("#00525B"),
	OnSky:   studyOnColor("#009FB0", "#111014"),

	Card:       ui.Hex("#FFFDF8"),
	CardBorder: ui.Hex("#E4DDEC"),
	CardLip:    ui.Hex("#C9C0D7"),
	Ink:        ui.Hex("#16131D"),
	InkMuted:   ui.Hex("#6E657C"),
	Rule:       ui.Hex("#F0EBF6"),
	Track:      ui.Hex("#E9E3F2"),
}

var darkStudyPalette = studyPalette{
	Primary:        ui.Hex("#7C8CFF"),
	PrimaryHover:   ui.Hex("#95A3FF"),
	PrimaryPressed: ui.Hex("#6373F5"),
	OnPrimary:      studyOnColor("#7C8CFF", "#0D0B12"),
	PrimarySoft:    ui.Hex("#1B1D3A"),
	PrimaryBorder:  ui.Hex("#3D47A8"),

	Mint:       ui.Hex("#C6F04A"),
	MintSoft:   ui.Hex("#1D2A11"),
	MintBorder: ui.Hex("#5B7D24"),
	MintInk:    ui.Hex("#D7F88F"),
	OnMint:     studyOnColor("#C6F04A", "#0D0B12"),

	Coral:       ui.Hex("#FF6B8D"),
	CoralSoft:   ui.Hex("#34131E"),
	CoralBorder: ui.Hex("#8F334B"),
	CoralInk:    ui.Hex("#FFB8C8"),
	OnCoral:     studyOnColor("#FF6B8D", "#0D0B12"),

	Amber:     ui.Hex("#FFC65A"),
	AmberSoft: ui.Hex("#2E2211"),
	AmberInk:  ui.Hex("#FFDD9A"),
	OnAmber:   studyOnColor("#FFC65A", "#0D0B12"),

	Sky:     ui.Hex("#35C8D8"),
	SkySoft: ui.Hex("#0D2830"),
	SkyInk:  ui.Hex("#9CEAF4"),
	OnSky:   studyOnColor("#35C8D8", "#0D0B12"),

	Card:       ui.Hex("#17141F"),
	CardBorder: ui.Hex("#353044"),
	CardLip:    ui.Hex("#514A66"),
	Ink:        ui.Hex("#F8F4FF"),
	InkMuted:   ui.Hex("#B2AABF"),
	Rule:       ui.Hex("#272233"),
	Track:      ui.Hex("#2D273A"),
}

func studyColors(c *ui.Context) studyPalette {
	if c.Theme().Dark {
		return darkStudyPalette
	}
	return lightStudyPalette
}

// studyRadius tightens the card geometry below the app's generic 16px cards
// so game controls read as tactile pieces instead of soft floating panels.
func studyRadius() float32 { return metric("Radius/Control") + 2 }

func studyChipRadius() float32 { return max(float32(6), metric("Radius/Control")-2) }
