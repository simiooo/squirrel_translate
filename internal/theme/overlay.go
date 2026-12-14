package theme

import "fmt"

// Meta's Astryx design system expresses hover and pressed feedback as
// translucent state layers over the current surface:
//
//	--color-overlay-hover:   #0536590C (light), #FFFFFF0C (dark)
//	--color-overlay-pressed: #05365919 (light), #FFFFFF19 (dark)
//
// The alpha bytes (0x0C and 0x19) keep state feedback in Meta's documented
// ~4.7% to ~9.8% band instead of painting an opaque card. The overlay ink is
// supplied by Seed.ColorOverlay (light #053659, dark #FFFFFF by default), so
// an application can theme the state ink with the rest of its seeds.
const (
	OverlayHover   uint8 = 0x0C
	OverlayPressed uint8 = 0x19
)

// StateOverlay derives a translucent state fill from an overlay ink and an
// alpha byte. The result is #RRGGBBAA so it can be composited on any surface.
func StateOverlay(ink string, alpha uint8) (string, error) {
	c, err := parseHex(ink)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.r, c.g, c.b, alpha), nil
}
