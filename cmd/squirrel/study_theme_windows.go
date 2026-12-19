//go:build windows

package main

import "github.com/egoist/mygo/ui"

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

	Coral       ui.Color
	CoralSoft   ui.Color
	CoralBorder ui.Color
	CoralInk    ui.Color

	Amber     ui.Color
	AmberSoft ui.Color
	AmberInk  ui.Color

	Sky     ui.Color
	SkySoft ui.Color
	SkyInk  ui.Color

	Card       ui.Color
	CardBorder ui.Color
	CardLip    ui.Color
	Ink        ui.Color
	InkMuted   ui.Color
	Rule       ui.Color
	Track      ui.Color
}

var lightStudyPalette = studyPalette{
	Primary:        ui.Hex("#4F46E5"),
	PrimaryHover:   ui.Hex("#4338CA"),
	PrimaryPressed: ui.Hex("#3730A3"),
	OnPrimary:      ui.Hex("#FFFFFF"),
	PrimarySoft:    ui.Hex("#EEF0FF"),
	PrimaryBorder:  ui.Hex("#C7CCFF"),

	Mint:       ui.Hex("#0EA47A"),
	MintSoft:   ui.Hex("#E8FAF3"),
	MintBorder: ui.Hex("#7ADDBD"),
	MintInk:    ui.Hex("#086B54"),

	Coral:       ui.Hex("#F25673"),
	CoralSoft:   ui.Hex("#FFF0F3"),
	CoralBorder: ui.Hex("#FFB3C2"),
	CoralInk:    ui.Hex("#A82145"),

	Amber:     ui.Hex("#F59E0B"),
	AmberSoft: ui.Hex("#FFF7E6"),
	AmberInk:  ui.Hex("#8A5300"),

	Sky:     ui.Hex("#1E9BF0"),
	SkySoft: ui.Hex("#EAF6FF"),
	SkyInk:  ui.Hex("#075E9E"),

	Card:       ui.Hex("#FFFFFF"),
	CardBorder: ui.Hex("#E1E5F0"),
	CardLip:    ui.Hex("#C8CFDF"),
	Ink:        ui.Hex("#171A26"),
	InkMuted:   ui.Hex("#667085"),
	Rule:       ui.Hex("#EEF0F6"),
	Track:      ui.Hex("#E7E9F5"),
}

var darkStudyPalette = studyPalette{
	Primary:        ui.Hex("#8385FF"),
	PrimaryHover:   ui.Hex("#9698FF"),
	PrimaryPressed: ui.Hex("#6C6EF0"),
	OnPrimary:      ui.Hex("#0B0C16"),
	PrimarySoft:    ui.Hex("#1B1D3A"),
	PrimaryBorder:  ui.Hex("#3A3D7A"),

	Mint:       ui.Hex("#3DD9AA"),
	MintSoft:   ui.Hex("#0F2A24"),
	MintBorder: ui.Hex("#1E6656"),
	MintInk:    ui.Hex("#8FF0D3"),

	Coral:       ui.Hex("#FF7D96"),
	CoralSoft:   ui.Hex("#331820"),
	CoralBorder: ui.Hex("#7A2E3F"),
	CoralInk:    ui.Hex("#FFB6C4"),

	Amber:     ui.Hex("#FFC24B"),
	AmberSoft: ui.Hex("#2E2411"),
	AmberInk:  ui.Hex("#FFDC94"),

	Sky:     ui.Hex("#55C4FF"),
	SkySoft: ui.Hex("#102532"),
	SkyInk:  ui.Hex("#A6DEFF"),

	Card:       ui.Hex("#15171F"),
	CardBorder: ui.Hex("#2C3040"),
	CardLip:    ui.Hex("#444A63"),
	Ink:        ui.Hex("#F2F3F8"),
	InkMuted:   ui.Hex("#A6ACBF"),
	Rule:       ui.Hex("#232636"),
	Track:      ui.Hex("#242738"),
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
