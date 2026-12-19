package theme

import (
	"fmt"
	"math"
)

// RelativeLuminance returns the WCAG relative luminance of a solid hex color.
func RelativeLuminance(value string) (float64, error) {
	c, err := parseHex(value)
	if err != nil {
		return 0, err
	}
	channel := func(v uint8) float64 {
		n := float64(v) / 255
		if n <= 0.04045 {
			return n / 12.92
		}
		return math.Pow((n+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.r) + 0.7152*channel(c.g) + 0.0722*channel(c.b), nil
}

// ContrastRatio returns the WCAG contrast ratio between two solid colors.
func ContrastRatio(foreground, background string) (float64, error) {
	fg, err := RelativeLuminance(foreground)
	if err != nil {
		return 0, err
	}
	bg, err := RelativeLuminance(background)
	if err != nil {
		return 0, err
	}
	if fg < bg {
		fg, bg = bg, fg
	}
	return (fg + 0.05) / (bg + 0.05), nil
}

// MinContrast returns the lowest contrast ratio between foreground and any of
// the backgrounds.
func MinContrast(foreground string, backgrounds []string) (float64, error) {
	if len(backgrounds) == 0 {
		return 0, fmt.Errorf("no backgrounds to compare against")
	}
	lowest := math.Inf(1)
	for _, background := range backgrounds {
		ratio, err := ContrastRatio(foreground, background)
		if err != nil {
			return 0, err
		}
		if ratio < lowest {
			lowest = ratio
		}
	}
	return lowest, nil
}

// BestContrastAgainst picks the candidate that keeps the highest minimum
// contrast ratio across all backgrounds.
func BestContrastAgainst(backgrounds []string, candidates ...string) (string, error) {
	if len(backgrounds) == 0 || len(candidates) == 0 {
		return "", fmt.Errorf("contrast selection needs backgrounds and candidates")
	}
	best, bestScore := "", -1.0
	for _, candidate := range candidates {
		ratio, err := MinContrast(candidate, backgrounds)
		if err != nil {
			return "", err
		}
		if ratio > bestScore {
			best, bestScore = candidate, ratio
		}
	}
	canonical, err := CanonicalHex(best)
	if err != nil {
		return "", err
	}
	return canonical, nil
}
