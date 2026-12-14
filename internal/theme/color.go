package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type rgbColor struct{ r, g, b uint8 }

type rgbaColor struct {
	r, g, b uint8
	a       float64
}

type hsvColor struct{ h, s, v float64 }

const (
	hueStep           = 2
	saturationStep    = 0.16
	saturationStep2   = 0.05
	brightnessStep1   = 0.05
	brightnessStep2   = 0.15
	lightColorCount   = 5
	darkColorCount    = 4
	antDarkBackground = "#141414"
)

// Palette returns the ten-step light-to-dark palette Ant Design generates for
// a seed color. The seed sits at index 5; indices 0-4 mix toward white and
// 6-9 toward black with the hue, saturation and brightness steps from
// @ant-design/colors.
func Palette(seed string) ([10]string, error) {
	c, err := parseHex(seed)
	if err != nil {
		return [10]string{}, err
	}
	patterns := palettePatterns(c)
	var out [10]string
	for i, p := range patterns {
		out[i] = formatHex(p)
	}
	return out, nil
}

// DarkPalette returns Ant Design's dark-theme palette for a seed: the regular
// ten-step palette mixed onto #141414 with @ant-design/colors's darkColorMap.
func DarkPalette(seed string) ([10]string, error) {
	c, err := parseHex(seed)
	if err != nil {
		return [10]string{}, err
	}
	patterns := palettePatterns(c)
	background, err := parseHex(antDarkBackground)
	if err != nil {
		return [10]string{}, err
	}
	var out [10]string
	for i, step := range darkPaletteMap {
		out[i] = formatHex(mixColor(background, patterns[step.index], step.amount))
	}
	return out, nil
}

// Hue, saturation and value follow @ant-design/colors's palette generation.
func palettePatterns(seed rgbColor) [10]rgbColor {
	hsv := rgbToHSV(seed)
	var out [10]rgbColor
	i := 0
	for step := lightColorCount; step > 0; step-- {
		out[i] = hsvToRGB(
			paletteHue(hsv, step, true),
			paletteSaturation(hsv, step, true),
			paletteValue(hsv, step, true),
		)
		i++
	}
	out[i] = seed
	i++
	for step := 1; step <= darkColorCount; step++ {
		out[i] = hsvToRGB(
			paletteHue(hsv, step, false),
			paletteSaturation(hsv, step, false),
			paletteValue(hsv, step, false),
		)
		i++
	}
	return out
}

func paletteHue(hsv hsvColor, step int, light bool) float64 {
	h := math.Round(hsv.h)
	if h >= 60 && h <= 240 {
		if light {
			h -= hueStep * float64(step)
		} else {
			h += hueStep * float64(step)
		}
	} else {
		if light {
			h += hueStep * float64(step)
		} else {
			h -= hueStep * float64(step)
		}
	}
	if h < 0 {
		h += 360
	} else if h >= 360 {
		h -= 360
	}
	return h
}

func paletteSaturation(hsv hsvColor, step int, light bool) float64 {
	if hsv.h == 0 && hsv.s == 0 {
		return hsv.s
	}
	var saturation float64
	switch {
	case light:
		saturation = hsv.s - saturationStep*float64(step)
	case step == darkColorCount:
		saturation = hsv.s + saturationStep
	default:
		saturation = hsv.s + saturationStep2*float64(step)
	}
	saturation = min(1, saturation)
	if light && step == lightColorCount && saturation > 0.1 {
		saturation = 0.1
	}
	saturation = max(0.06, saturation)
	return math.Round(saturation*100) / 100
}

func paletteValue(hsv hsvColor, step int, light bool) float64 {
	value := hsv.v - brightnessStep2*float64(step)
	if light {
		value = hsv.v + brightnessStep1*float64(step)
	}
	value = max(0, min(1, value))
	return math.Round(value*100) / 100
}

// SolidColor matches Ant Design's getSolidColor: darken (light) or lighten
// (dark) a color by an HSL lightness percentage, using the HSV saturation as
// FastColor does.
func SolidColor(base string, amount float64, dark bool) (string, error) {
	c, err := parseHex(base)
	if err != nil {
		return "", err
	}
	h := colorHue(c)
	s := hsvSaturation(c)
	l := colorLightness(c)
	if dark {
		l = min(1, l+amount/100)
	} else {
		l = max(0, l-amount/100)
	}
	return formatHex(hslToRGB(h, s, l)), nil
}

// AlphaColor matches Ant Design's getAlphaColor, returning an rgba() string.
func AlphaColor(base string, alpha float64) (string, error) {
	c, err := parseHex(base)
	if err != nil {
		return "", err
	}
	return formatRGBA(rgbaColor{r: c.r, g: c.g, b: c.b, a: alpha}), nil
}

// Mix mixes a toward b by amount percent, as FastColor.mix does.
func Mix(a, b string, amount float64) (string, error) {
	ca, err := parseHex(a)
	if err != nil {
		return "", err
	}
	cb, err := parseHex(b)
	if err != nil {
		return "", err
	}
	return formatHex(mixColor(ca, cb, amount)), nil
}

type darkPaletteStep struct {
	index  int
	amount float64
}

var darkPaletteMap = [10]darkPaletteStep{
	{index: 7, amount: 15},
	{index: 6, amount: 25},
	{index: 5, amount: 30},
	{index: 5, amount: 45},
	{index: 5, amount: 65},
	{index: 5, amount: 85},
	{index: 4, amount: 90},
	{index: 3, amount: 95},
	{index: 2, amount: 97},
	{index: 1, amount: 98},
}

func mixColor(a, b rgbColor, amount float64) rgbColor {
	p := amount / 100
	mix := func(x, y uint8) uint8 {
		return uint8(math.Round((float64(y)-float64(x))*p + float64(x)))
	}
	return rgbColor{
		r: mix(a.r, b.r),
		g: mix(a.g, b.g),
		b: mix(a.b, b.b),
	}
}

func parseHex(value string) (rgbColor, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) == 3 {
		value = string([]byte{value[0], value[0], value[1], value[1], value[2], value[2]})
	}
	if len(value) != 6 {
		return rgbColor{}, fmt.Errorf("color %q is not #RRGGBB", value)
	}
	n, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		return rgbColor{}, err
	}
	return rgbColor{r: uint8(n >> 16), g: uint8(n >> 8), b: uint8(n)}, nil
}

func formatHex(c rgbColor) string {
	return fmt.Sprintf("#%02X%02X%02X", c.r, c.g, c.b)
}

func formatRGBA(c rgbaColor) string {
	alpha := strconv.FormatFloat(c.a, 'f', -1, 64)
	return fmt.Sprintf("rgba(%d,%d,%d,%s)", c.r, c.g, c.b, alpha)
}

func rgbToHSV(c rgbColor) hsvColor {
	r, g, b := float64(c.r), float64(c.g), float64(c.b)
	high, low := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	delta, v := high-low, high/255
	if delta == 0 {
		return hsvColor{v: v}
	}
	var h float64
	switch high {
	case r:
		h = 60 * (g - b) / delta
		if g < b {
			h += 360
		}
	case g:
		h = 60 * ((b-r)/delta + 2)
	default:
		h = 60 * ((r-g)/delta + 4)
	}
	return hsvColor{h: math.Round(h), s: delta / high, v: v}
}

func colorHue(c rgbColor) float64 {
	r, g, b := float64(c.r), float64(c.g), float64(c.b)
	high, low := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	delta := high - low
	if delta == 0 {
		return 0
	}
	switch high {
	case r:
		h := 60 * ((g - b) / delta)
		if g < b {
			h += 360
		}
		return math.Round(h)
	case g:
		return math.Round(60 * ((b-r)/delta + 2))
	default:
		return math.Round(60 * ((r-g)/delta + 4))
	}
}

func hsvSaturation(c rgbColor) float64 {
	high := math.Max(float64(c.r), math.Max(float64(c.g), float64(c.b)))
	low := math.Min(float64(c.r), math.Min(float64(c.g), float64(c.b)))
	if high == low {
		return 0
	}
	return (high - low) / high
}

func colorLightness(c rgbColor) float64 {
	high := math.Max(float64(c.r), math.Max(float64(c.g), float64(c.b)))
	low := math.Min(float64(c.r), math.Min(float64(c.g), float64(c.b)))
	return (high + low) / 510
}

func hsvToRGB(h, s, v float64) rgbColor {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	vv := uint8(math.Round(v * 255))
	if s <= 0 {
		return rgbColor{vv, vv, vv}
	}
	hh := h / 60
	i := math.Floor(hh)
	f := hh - i
	p := uint8(math.Round(v * (1 - s) * 255))
	q := uint8(math.Round(v * (1 - s*f) * 255))
	t := uint8(math.Round(v * (1 - s*(1-f)) * 255))
	switch i {
	case 0:
		return rgbColor{vv, t, p}
	case 1:
		return rgbColor{q, vv, p}
	case 2:
		return rgbColor{p, vv, t}
	case 3:
		return rgbColor{p, q, vv}
	case 4:
		return rgbColor{t, p, vv}
	default:
		return rgbColor{vv, p, q}
	}
}

func hslToRGB(h, s, l float64) rgbColor {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	if s <= 0 {
		v := uint8(math.Round(l * 255))
		return rgbColor{v, v, v}
	}
	prime := h / 60
	chroma := (1 - math.Abs(2*l-1)) * s
	second := chroma * (1 - math.Abs(math.Mod(prime, 2)-1))
	var r, g, b float64
	switch {
	case prime < 1:
		r, g = chroma, second
	case prime < 2:
		r, g = second, chroma
	case prime < 3:
		g, b = chroma, second
	case prime < 4:
		g, b = second, chroma
	case prime < 5:
		r, b = second, chroma
	default:
		r, b = chroma, second
	}
	offset := l - chroma/2
	return rgbColor{
		r: uint8(math.Round((r + offset) * 255)),
		g: uint8(math.Round((g + offset) * 255)),
		b: uint8(math.Round((b + offset) * 255)),
	}
}

type colorPalettes struct {
	bg          string
	bgHover     string
	border      string
	borderHover string
	hover       string
	base        string
	active      string
	textHover   string
	text        string
	textActive  string
}

func paletteFor(seed string, dark bool) ([10]string, error) {
	if dark {
		return DarkPalette(seed)
	}
	return Palette(seed)
}

// mapPalette mirrors antd's generateColorPalettes (default and dark): the
// palette is generated by @ant-design/colors and mapped to antd's 1..10
// semantic positions.
func mapPalette(colors [10]string, dark bool) colorPalettes {
	if dark {
		return colorPalettes{
			bg:          colors[0],
			bgHover:     colors[1],
			border:      colors[2],
			borderHover: colors[3],
			hover:       colors[6],
			base:        colors[5],
			active:      colors[4],
			textHover:   colors[6],
			text:        colors[5],
			textActive:  colors[4],
		}
	}
	return colorPalettes{
		bg:          colors[0],
		bgHover:     colors[1],
		border:      colors[2],
		borderHover: colors[3],
		hover:       colors[4],
		base:        colors[5],
		active:      colors[6],
		textHover:   colors[4],
		text:        colors[5],
		textActive:  colors[6],
	}
}

// CanonicalHex converts a generated color token (hex or rgb()/rgba()) to
// #RRGGBB or #RRGGBBAA, so native colors and design snapshots use one
// representation.
func CanonicalHex(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "transparent" {
		return "#00000000", nil
	}
	if strings.HasPrefix(value, "rgb(") || strings.HasPrefix(value, "rgba(") {
		open, close := strings.IndexByte(value, '('), strings.LastIndexByte(value, ')')
		if open < 0 || close < open {
			return "", fmt.Errorf("color %q is not rgb()/rgba()", value)
		}
		parts := strings.Split(value[open+1:close], ",")
		if len(parts) != 3 && len(parts) != 4 {
			return "", fmt.Errorf("color %q is not rgb()/rgba()", value)
		}
		channel := func(part string) (uint8, error) {
			n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil {
				return 0, err
			}
			return uint8(math.Round(max(0, min(255, n)))), nil
		}
		r, err := channel(parts[0])
		if err != nil {
			return "", err
		}
		g, err := channel(parts[1])
		if err != nil {
			return "", err
		}
		b, err := channel(parts[2])
		if err != nil {
			return "", err
		}
		alpha := 1.0
		if len(parts) == 4 {
			alpha, err = strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			if err != nil {
				return "", err
			}
			alpha = max(0, min(1, alpha))
		}
		if alpha >= 1 {
			return formatHex(rgbColor{r: r, g: g, b: b}), nil
		}
		return fmt.Sprintf("#%02X%02X%02X%02X", r, g, b, uint8(math.Round(alpha*255))), nil
	}
	trimmed := strings.TrimPrefix(value, "#")
	if len(trimmed) == 8 {
		c, err := parseHex(trimmed[:6])
		if err != nil {
			return "", err
		}
		alpha, err := strconv.ParseUint(trimmed[6:], 16, 8)
		if err != nil {
			return "", err
		}
		if alpha == 255 {
			return formatHex(c), nil
		}
		return fmt.Sprintf("#%02X%02X%02X%02X", c.r, c.g, c.b, alpha), nil
	}
	c, err := parseHex(value)
	if err != nil {
		return "", err
	}
	return formatHex(c), nil
}

func alpha(base string, a float64) (string, error) {
	return AlphaColor(base, a)
}

func solid(base string, amount float64, dark bool) (string, error) {
	return SolidColor(base, amount, dark)
}

type neutralPalette struct {
	bgBase          string
	textBase        string
	shadow          string
	text            string
	textSecondary   string
	textTertiary    string
	textQuaternary  string
	fill            string
	fillSecondary   string
	fillTertiary    string
	fillQuaternary  string
	bgSolid         string
	bgSolidHover    string
	bgSolidActive   string
	blur            string
	layout          string
	container       string
	elevated        string
	spotlight       string
	border          string
	borderDisabled  string
	borderSecondary string
}

// generateNeutralPalette mirrors antd's generateNeutralColorPalettes. The
// light version takes darker solids of the background; the dark version takes
// lighter ones. Alpha values are antd's.
func generateNeutralPalette(bgBase, textBase string, dark bool) (neutralPalette, error) {
	if _, err := parseHex(bgBase); err != nil {
		return neutralPalette{}, err
	}
	if _, err := parseHex(textBase); err != nil {
		return neutralPalette{}, err
	}
	if dark {
		text, err := alpha(textBase, 0.85)
		if err != nil {
			return neutralPalette{}, err
		}
		textSecondary, _ := alpha(textBase, 0.65)
		textTertiary, _ := alpha(textBase, 0.45)
		textQuaternary, _ := alpha(textBase, 0.25)
		fill, _ := alpha(textBase, 0.18)
		fillSecondary, _ := alpha(textBase, 0.12)
		fillTertiary, _ := alpha(textBase, 0.08)
		fillQuaternary, _ := alpha(textBase, 0.04)
		bgSolid, _ := alpha(textBase, 0.95)
		bgSolidHover, _ := alpha(textBase, 1)
		bgSolidActive, _ := alpha(textBase, 0.9)
		blur, _ := alpha(textBase, 0.04)
		container, _ := solid(bgBase, 8, true)
		elevated, _ := solid(bgBase, 12, true)
		spotlight, _ := solid(bgBase, 26, true)
		border, _ := solid(bgBase, 26, true)
		borderSecondary, _ := solid(bgBase, 19, true)
		return neutralPalette{
			bgBase: bgBase, textBase: textBase, shadow: "rgba(255,255,255,0.2)",
			text: text, textSecondary: textSecondary, textTertiary: textTertiary, textQuaternary: textQuaternary,
			fill: fill, fillSecondary: fillSecondary, fillTertiary: fillTertiary, fillQuaternary: fillQuaternary,
			bgSolid: bgSolid, bgSolidHover: bgSolidHover, bgSolidActive: bgSolidActive, blur: blur,
			layout: bgBase, container: container, elevated: elevated, spotlight: spotlight,
			border: border, borderDisabled: border, borderSecondary: borderSecondary,
		}, nil
	}
	text, err := alpha(textBase, 0.88)
	if err != nil {
		return neutralPalette{}, err
	}
	textSecondary, _ := alpha(textBase, 0.65)
	textTertiary, _ := alpha(textBase, 0.45)
	textQuaternary, _ := alpha(textBase, 0.25)
	fill, _ := alpha(textBase, 0.15)
	fillSecondary, _ := alpha(textBase, 0.06)
	fillTertiary, _ := alpha(textBase, 0.04)
	fillQuaternary, _ := alpha(textBase, 0.02)
	bgSolid, _ := alpha(textBase, 1)
	bgSolidHover, _ := alpha(textBase, 0.75)
	bgSolidActive, _ := alpha(textBase, 0.95)
	layout, _ := solid(bgBase, 4, false)
	container, _ := solid(bgBase, 0, false)
	elevated, _ := solid(bgBase, 0, false)
	spotlight, _ := alpha(textBase, 0.85)
	border, _ := solid(bgBase, 15, false)
	borderSecondary, _ := solid(bgBase, 6, false)
	return neutralPalette{
		bgBase: bgBase, textBase: textBase, shadow: "#000000",
		text: text, textSecondary: textSecondary, textTertiary: textTertiary, textQuaternary: textQuaternary,
		fill: fill, fillSecondary: fillSecondary, fillTertiary: fillTertiary, fillQuaternary: fillQuaternary,
		bgSolid: bgSolid, bgSolidHover: bgSolidHover, bgSolidActive: bgSolidActive, blur: "transparent",
		layout: layout, container: container, elevated: elevated, spotlight: spotlight,
		border: border, borderDisabled: border, borderSecondary: borderSecondary,
	}, nil
}
