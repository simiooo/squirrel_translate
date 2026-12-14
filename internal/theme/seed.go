// Package theme is a small, Ant Design-style theme engine. Seed tokens are
// turned into map tokens by algorithms; the translations from seed to map
// token follow Ant Design's default, dark and compact algorithms.
package theme

// Seed holds the hand-edited base tokens. A zero value falls back to Ant
// Design's default token. ColorBgBase and ColorTextBase also fall back to the
// algorithm's default (white/black for light, black/white for dark), so the
// empty seed works for both appearances.
type Seed struct {
	// Color seeds.
	ColorPrimary  string
	ColorSuccess  string
	ColorWarning  string
	ColorError    string
	ColorInfo     string
	ColorLink     string
	ColorBgBase   string
	ColorTextBase string
	// ColorOverlay is the ink layered over surfaces for hover, pressed and
	// selected states. Its light default matches Meta Astryx's #053659.
	ColorOverlay string

	// Size seeds.
	FontSize      float64
	LineWidth     float64
	BorderRadius  float64
	SizeUnit      float64
	SizeStep      float64
	ControlHeight float64
}

// Algorithm selects how seed tokens are turned into map tokens. Algorithms
// can be combined, in order, like Ant Design's theme algorithms.
type Algorithm string

const (
	AlgorithmDefault Algorithm = "default"
	AlgorithmDark    Algorithm = "dark"
	AlgorithmCompact Algorithm = "compact"
)

// DefaultSeed returns Ant Design v5's default seed tokens. The base background
// and text colors stay empty so the algorithm can pick light or dark defaults.
func DefaultSeed() Seed {
	return Seed{
		ColorPrimary:  "#1677FF",
		ColorSuccess:  "#52C41A",
		ColorWarning:  "#FAAD14",
		ColorError:    "#FF4D4F",
		ColorInfo:     "#1677FF",
		FontSize:      14,
		LineWidth:     1,
		BorderRadius:  6,
		SizeUnit:      4,
		SizeStep:      4,
		ControlHeight: 32,
	}
}

func normalizeSeed(seed Seed, dark bool) Seed {
	defaults := DefaultSeed()
	if seed.ColorPrimary == "" {
		seed.ColorPrimary = defaults.ColorPrimary
	}
	if seed.ColorSuccess == "" {
		seed.ColorSuccess = defaults.ColorSuccess
	}
	if seed.ColorWarning == "" {
		seed.ColorWarning = defaults.ColorWarning
	}
	if seed.ColorError == "" {
		seed.ColorError = defaults.ColorError
	}
	if seed.ColorInfo == "" {
		seed.ColorInfo = defaults.ColorInfo
	}
	if seed.ColorLink == "" {
		seed.ColorLink = seed.ColorInfo
	}
	if seed.ColorOverlay == "" {
		if dark {
			seed.ColorOverlay = "#FFFFFF"
		} else {
			seed.ColorOverlay = "#053659"
		}
	}
	if seed.ColorBgBase == "" {
		if dark {
			seed.ColorBgBase = "#000000"
		} else {
			seed.ColorBgBase = "#FFFFFF"
		}
	}
	if seed.ColorTextBase == "" {
		if dark {
			seed.ColorTextBase = "#FFFFFF"
		} else {
			seed.ColorTextBase = "#000000"
		}
	}
	if seed.FontSize == 0 {
		seed.FontSize = defaults.FontSize
	}
	if seed.LineWidth <= 0 {
		seed.LineWidth = defaults.LineWidth
	}
	if seed.BorderRadius == 0 {
		seed.BorderRadius = defaults.BorderRadius
	}
	if seed.SizeUnit == 0 {
		seed.SizeUnit = defaults.SizeUnit
	}
	if seed.SizeStep == 0 {
		seed.SizeStep = defaults.SizeStep
	}
	if seed.ControlHeight == 0 {
		seed.ControlHeight = defaults.ControlHeight
	}
	return seed
}
