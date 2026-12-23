package main

import (
	"fmt"

	"github.com/simiooo/squirrel_translate/internal/theme"
)

// appThemeSpec is Squirrel Translate's view of an Ant Design-style theme
// config: seed tokens plus layout constants. Every color role is derived from
// the seed by the selected algorithm; there are no hand-pinned role colors.
type appThemeSpec struct {
	dark     bool
	compact  bool
	seed     theme.Seed
	gameSeed theme.Seed
	layout   map[string]float32
}

// appThemeData holds the final tokens for one appearance. Colors use the
// unprefixed role names used by colorToken; metrics use the same names as the
// design token file. Color values are #RRGGBB or #RRGGBBAA.
type appThemeData struct {
	dark    bool
	colors  map[string]string
	metrics map[string]float32
}

// appColorRoles are the role tokens every application theme must provide.
// Warning and Shadow/Scrim are not part of the design file but are used by
// the native controls and overlays.
var appColorRoles = []string{
	"Surface", "Canvas", "Panel", "PanelBorder",
	"Text", "Secondary", "Close", "Muted",
	"Accent", "Rule", "Hover", "Pressed",
	"Selection", "SelectionHover", "SelectionText",
	"Active", "ActiveHover", "ActiveText",
	"AccentHover", "AccentPressed",
	"Focus", "Border", "Success", "SuccessSubtle",
	"Danger", "DangerHover", "DangerPressed",
	"Disabled", "Warning", "Shadow", "Scrim",
	"AccentText", "TextSelection", "Scrollbar",
	"GamePrimary", "GamePrimaryHover", "GamePrimaryPressed", "GamePrimaryOn",
	"GamePrimarySoft", "GamePrimarySoftHover", "GamePrimaryBorder", "GamePrimaryInk",
	"GameMint", "GameMintHover", "GameMintPressed", "GameMintOn",
	"GameMintSoft", "GameMintSoftHover", "GameMintBorder", "GameMintInk",
	"GameAmber", "GameAmberHover", "GameAmberPressed", "GameAmberOn",
	"GameAmberSoft", "GameAmberSoftHover", "GameAmberBorder", "GameAmberInk",
	"GameCoral", "GameCoralHover", "GameCoralPressed", "GameCoralOn",
	"GameCoralSoft", "GameCoralSoftHover", "GameCoralBorder", "GameCoralInk",
}

func gameColorSeeds(dark bool) theme.Seed {
	bg, text := "#FFFFFF", "#000000"
	if dark {
		bg, text = "#000000", "#FFFFFF"
	}
	return theme.Seed{
		ColorPrimary:  "#2547FF",
		ColorSuccess:  "#58A700",
		ColorWarning:  "#FFAA00",
		ColorError:    "#E5486B",
		ColorBgBase:   bg,
		ColorTextBase: text,
	}
}

var appLayoutBase = map[string]float32{
	"Layout/CompactBreakpoint":      760,
	"Layout/PaneBreakpoint":         560,
	"Layout/VocabularyListWidth":    200,
	"Layout/VocabularyListMinWidth": 168,
	"Layout/MainWidth":              1040,
	"Layout/MainHeight":             704,
	"Layout/MinWidth":               640,
	"Layout/MinHeight":              480,
	"Layout/SettingsMaxWidth":       640,
	"Layout/StudyMaxWidth":          920,
	"Layout/VocabularyMaxWidth":     960,
	"Layout/SearchWidth":            320,
	"Layout/SettingsSideMinWidth":   200,
	"Layout/SettingsSideMaxWidth":   280,
	"Layout/SettingsActionWidth":    252,
	"Layout/IntroMaxWidth":          420,
	"Layout/UpdateBannerMaxHeight":  64,
	"Layout/NoticeMaxHeight":        50,
	"Layout/ComposerMinHeight":      40,
	"Layout/InputImageSize":         56,
	"Layout/MenuMaxHeight":          280,
	"Layout/IconMenuMaxHeight":      240,
	"Layout/MenuMinHeight":          32,
}

var lightThemeSpec = appThemeSpec{
	seed: theme.Seed{
		ColorPrimary:  "#404040",
		ColorSuccess:  "#52C41A",
		ColorWarning:  "#FAAD14",
		ColorError:    "#FF4D4F",
		ColorInfo:     "#404040",
		ColorBgBase:   "#FFFFFF",
		ColorTextBase: "#000000",
		ColorOverlay:  "#053659",
		FontSize:      12,
		LineWidth:     1,
		BorderRadius:  10,
		SizeUnit:      4,
		SizeStep:      4,
		ControlHeight: 28,
	},
	gameSeed: gameColorSeeds(false),
	layout:   appLayoutBase,
}

var darkThemeSpec = appThemeSpec{
	dark: true,
	seed: theme.Seed{
		ColorPrimary:  "#8C8C8C",
		ColorSuccess:  "#52C41A",
		ColorWarning:  "#FAAD14",
		ColorError:    "#FF4D4F",
		ColorInfo:     "#8C8C8C",
		ColorBgBase:   "#000000",
		ColorTextBase: "#FFFFFF",
		ColorOverlay:  "#FFFFFF",
		FontSize:      12,
		LineWidth:     1,
		BorderRadius:  10,
		SizeUnit:      4,
		SizeStep:      4,
		ControlHeight: 28,
	},
	gameSeed: gameColorSeeds(true),
	layout:   appLayoutBase,
}

func buildAppThemeData(spec appThemeSpec) (appThemeData, error) {
	algorithms := []theme.Algorithm{theme.AlgorithmDefault}
	if spec.dark {
		algorithms = append(algorithms, theme.AlgorithmDark)
	}
	if spec.compact {
		algorithms = append(algorithms, theme.AlgorithmCompact)
	}
	tokens, err := theme.Generate(spec.seed, algorithms...)
	if err != nil {
		return appThemeData{}, err
	}
	colors, err := appColors(spec, tokens)
	if err != nil {
		return appThemeData{}, err
	}
	return appThemeData{
		dark:    spec.dark,
		colors:  colors,
		metrics: appMetrics(spec, tokens),
	}, nil
}

// appColors maps the application's semantic roles onto Ant Design's generated
// tokens and palettes. The interface is a single neutral, monochrome family:
// Canvas/Surface come from the background seed, while panels, borders and text
// use Ant Design's neutral tokens. Hover/pressed/selection/active states use
// Meta's Astryx overlay recipe (a translucent ink at quantified alpha steps)
// so list cards stay light instead of turning into opaque gray blocks. The
// primary seed is also neutral and supplies only the accent (buttons and
// active icons) so no blue remains in the interface. Primary and status
// foregrounds use the palette step that meets text contrast (dark steps in
// light themes, light steps in dark themes).
func appColors(spec appThemeSpec, tokens theme.Tokens) (map[string]string, error) {
	primary := tokens.PrimaryPalette
	success := tokens.SuccessPalette
	warning := tokens.WarningPalette
	errors := tokens.ErrorPalette

	// Light button states use darker palette steps so white AccentText stays
	// legible on hover and press; dark states use lighter steps so the dark
	// AccentText stays legible on the light accent.
	accent, accentHover, accentPressed := primary[5], primary[6], primary[7]
	activeText := tokens.ColorText
	surface := tokens.ColorBgContainer
	panel := tokens.ColorBgLayout
	panelBorder, border := tokens.ColorBorder, tokens.ColorBorder
	rule := tokens.ColorBorderSecondary
	selectionText := tokens.ColorText
	if spec.dark {
		accent, accentHover, accentPressed = primary[8], primary[9], primary[7]
		panel = tokens.ColorBgElevated
	}
	accentText, err := theme.BestContrastAgainst(
		[]string{accent, accentHover, accentPressed},
		tokens.ColorBgBase, "#FFFFFF", "#000000",
	)
	if err != nil {
		return nil, err
	}
	textBackgrounds := []string{tokens.ColorBgBase, tokens.ColorBgContainer, tokens.ColorBgLayout}
	preferredStep := 7
	if spec.dark {
		preferredStep = 8
	}
	successForeground, err := readablePaletteStep(success, preferredStep,
		append(append([]string{}, textBackgrounds...), tokens.ColorSuccessBg), 4.5)
	if err != nil {
		return nil, err
	}
	dangerForeground, err := readablePaletteStep(errors, preferredStep,
		append(append([]string{}, textBackgrounds...), tokens.ColorErrorBg, tokens.ColorErrorBgActive), 4.5)
	if err != nil {
		return nil, err
	}
	warningForeground, err := readablePaletteStep(warning, 8, textBackgrounds, 4.5)
	if err != nil {
		return nil, err
	}
	overlayInk := tokens.Seed.ColorOverlay
	hover, err := theme.StateOverlay(overlayInk, theme.OverlayHover)
	if err != nil {
		return nil, err
	}
	pressed, err := theme.StateOverlay(overlayInk, theme.OverlayPressed)
	if err != nil {
		return nil, err
	}
	selection, selectionHover := hover, pressed
	// Meta treats a highlighted row as already showing the hover tone, so an
	// active vocabulary card keeps the same subtle layer instead of darkening
	// further while hovered.
	active, activeHover := hover, hover

	raw := map[string]string{
		"Surface":        surface,
		"Canvas":         tokens.ColorBgBase,
		"Panel":          panel,
		"PanelBorder":    panelBorder,
		"Text":           tokens.ColorText,
		"Secondary":      tokens.ColorTextSecondary,
		"Close":          tokens.ColorTextSecondary,
		"Muted":          tokens.ColorTextSecondary,
		"Accent":         accent,
		"AccentHover":    accentHover,
		"AccentPressed":  accentPressed,
		"Rule":           rule,
		"Hover":          hover,
		"Pressed":        pressed,
		"Selection":      selection,
		"SelectionHover": selectionHover,
		"SelectionText":  selectionText,
		"Active":         active,
		"ActiveHover":    activeHover,
		"ActiveText":     activeText,
		// The keyboard focus ring uses a softer neutral than the accent so it
		// outlines list cards without becoming a heavy dark border.
		"Focus":         tokens.ColorTextTertiary,
		"Border":        border,
		"Success":       successForeground,
		"SuccessSubtle": tokens.ColorSuccessBg,
		"Danger":        dangerForeground,
		"DangerHover":   tokens.ColorErrorBg,
		"DangerPressed": tokens.ColorErrorBgActive,
		"Disabled":      tokens.ColorTextDisabled,
		"Warning":       warningForeground,
		"Shadow":        tokens.ColorBgMask,
		"Scrim":         tokens.ColorBgMask,
		"AccentText":    accentText,
		"TextSelection": tokens.ColorFill,
		"Scrollbar":     tokens.ColorTextQuaternary,
	}
	game, err := gameColors(spec)
	if err != nil {
		return nil, err
	}
	for role, value := range game {
		raw[role] = value
	}
	colors := make(map[string]string, len(raw))
	for role, value := range raw {
		canonical, err := theme.CanonicalHex(value)
		if err != nil {
			return nil, fmt.Errorf("app color %s: %w", role, err)
		}
		colors[role] = canonical
	}
	for _, role := range appColorRoles {
		if colors[role] == "" {
			return nil, fmt.Errorf("app theme is missing color role %q", role)
		}
	}
	return colors, nil
}

type gameMapTokens struct {
	base        string
	bg, bgHover string
	border      string
	palette     [10]string
}

// gameColors derives the playful, high-saturation tokens from their own seed
// through the same Ant Design algorithms as the rest of the theme. Solid fills
// pick black or white foregrounds at the base step, then move hover and pressed
// fills away from the foreground's luminance so contrast never drops below the
// base step. Soft surfaces pick a palette text step readable on both soft states.
func gameColors(spec appThemeSpec) (map[string]string, error) {
	algorithms := []theme.Algorithm{theme.AlgorithmDefault}
	if spec.dark {
		algorithms = append(algorithms, theme.AlgorithmDark)
	}
	t, err := theme.Generate(spec.gameSeed, algorithms...)
	if err != nil {
		return nil, err
	}
	families := []struct {
		prefix string
		tokens gameMapTokens
	}{
		{"GamePrimary", gameMapTokens{t.ColorPrimary, t.ColorPrimaryBg, t.ColorPrimaryBgHover, t.ColorPrimaryBorder, t.PrimaryPalette}},
		{"GameMint", gameMapTokens{t.ColorSuccess, t.ColorSuccessBg, t.ColorSuccessBgHover, t.ColorSuccessBorder, t.SuccessPalette}},
		{"GameAmber", gameMapTokens{t.ColorWarning, t.ColorWarningBg, t.ColorWarningBgHover, t.ColorWarningBorder, t.WarningPalette}},
		{"GameCoral", gameMapTokens{t.ColorError, t.ColorErrorBg, t.ColorErrorBgHover, t.ColorErrorBorder, t.ErrorPalette}},
	}
	raw := map[string]string{}
	for _, family := range families {
		m := family.tokens
		on, err := theme.BestContrastAgainst([]string{m.base}, "#FFFFFF", "#000000")
		if err != nil {
			return nil, err
		}
		darkOn := on == "#000000"
		direction := 1.0
		if spec.dark {
			direction = -1
		}
		if darkOn {
			direction = -direction
		}
		hover, err := theme.SolidColor(m.base, 8*direction, spec.dark)
		if err != nil {
			return nil, err
		}
		pressed, err := theme.SolidColor(m.base, 14*direction, spec.dark)
		if err != nil {
			return nil, err
		}
		preferredStep := 7
		if spec.dark {
			preferredStep = 8
		}
		ink, err := readablePaletteStep(m.palette, preferredStep, []string{m.bg, m.bgHover}, 4.5)
		if err != nil {
			return nil, err
		}
		raw[family.prefix] = m.base
		raw[family.prefix+"Hover"] = hover
		raw[family.prefix+"Pressed"] = pressed
		raw[family.prefix+"On"] = on
		raw[family.prefix+"Soft"] = m.bg
		raw[family.prefix+"SoftHover"] = m.bgHover
		raw[family.prefix+"Border"] = m.border
		raw[family.prefix+"Ink"] = ink
	}
	out := make(map[string]string, len(raw))
	for role, value := range raw {
		canonical, err := theme.CanonicalHex(value)
		if err != nil {
			return nil, fmt.Errorf("game color %s: %w", role, err)
		}
		out[role] = canonical
	}
	return out, nil
}

// readablePaletteStep keeps the preferred Ant Design palette step when it
// already meets the minimum contrast, otherwise walks outward to the nearest
// step that does, falling back to the highest-contrast step.
func readablePaletteStep(palette [10]string, preferred int, backgrounds []string, minimum float64) (string, error) {
	ratio, err := theme.MinContrast(palette[preferred], backgrounds)
	if err != nil {
		return "", err
	}
	if ratio >= minimum {
		return palette[preferred], nil
	}
	for distance := 1; distance < len(palette); distance++ {
		for _, index := range []int{preferred - distance, preferred + distance} {
			if index < 0 || index >= len(palette) {
				continue
			}
			ratio, err := theme.MinContrast(palette[index], backgrounds)
			if err != nil {
				return "", err
			}
			if ratio >= minimum {
				return palette[index], nil
			}
		}
	}
	best, err := theme.BestContrastAgainst(backgrounds, palette[:]...)
	if err != nil {
		return "", err
	}
	return best, nil
}

func appMetrics(spec appThemeSpec, tokens theme.Tokens) map[string]float32 {
	s := tokens
	metrics := map[string]float32{
		"Icon/Size":             float32(s.Size),
		"Icon/CloseSize":        float32(s.SizeSM),
		"Icon/CloseStroke":      1.2,
		"Space/1":               float32(s.SizeXXS / 4),
		"Space/2":               float32(s.SizeXXS / 2),
		"Space/4":               float32(s.SizeXXS),
		"Space/8":               float32(s.SizeXS),
		"Space/12":              float32(s.SizeSM),
		"Space/16":              float32(s.Size),
		"Space/20":              float32(s.SizeMD),
		"Space/24":              float32(s.SizeLG),
		"Space/32":              float32(s.SizeXL),
		"Space/48":              float32(s.SizeXXL),
		"Type/Caption":          float32(s.FontSize - 1),
		"Type/Label":            float32(s.FontSize),
		"Type/Body":             float32(s.FontSize),
		"Type/Reading":          float32(s.FontSize + 2),
		"Type/Title":            float32(s.FontSize + 6),
		"Type/Word":             float32(s.FontSize + 10),
		"Type/Prompt":           float32(s.FontSize + 18),
		"Radius/Control":        float32(s.BorderRadius),
		"Radius/Icon":           float32(s.BorderRadius),
		"Radius/Nav":            float32(s.BorderRadiusLG),
		"Radius/Row":            float32(s.BorderRadiusLG),
		"Radius/Window":         float32(s.BorderRadius + s.FontSize/2),
		"Radius/Card":           float32(s.BorderRadius + s.FontSize/2),
		"Radius/Check":          float32(s.BorderRadius / 2),
		"Control/Height":        float32(s.ControlHeight),
		"Control/NavHeight":     float32(s.ControlHeight + s.SizeXXS),
		"Control/ArrowSize":     float32(s.FontSize - 2),
		"Control/MinHitHeight":  float32(s.SizeLG),
		"Scrollbar/Width":       float32(s.LineWidth * 4),
		"Layout/PopupInset":     float32(s.Size),
		"Layout/GhostInset":     float32(s.SizeXS),
		"Layout/TitleBarHeight": float32(s.ControlHeight + s.SizeXS),
	}
	for name, value := range spec.layout {
		metrics[name] = value
	}
	return metrics
}
