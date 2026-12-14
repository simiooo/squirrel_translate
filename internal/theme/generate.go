package theme

import (
	"fmt"
	"math"
)

// Generate derives map tokens from seed. With no algorithm, the default light
// algorithm is used. Dark and compact may be combined and, as in Ant Design,
// are applied in the order given.
func Generate(seed Seed, algorithms ...Algorithm) (Tokens, error) {
	if len(algorithms) == 0 {
		algorithms = []Algorithm{AlgorithmDefault}
	}
	dark := false
	for _, algorithm := range algorithms {
		if algorithm == AlgorithmDark {
			dark = true
			break
		}
	}
	s := normalizeSeed(seed, dark)
	var tokens Tokens
	initialized := false
	for _, algorithm := range algorithms {
		switch algorithm {
		case AlgorithmDefault, "":
			t, err := defaultTokens(s, dark)
			if err != nil {
				return Tokens{}, err
			}
			tokens = t
			initialized = true
		case AlgorithmDark:
			if !initialized {
				t, err := defaultTokens(s, dark)
				if err != nil {
					return Tokens{}, err
				}
				tokens = t
				initialized = true
			}
			tokens.ColorPrimaryBg = tokens.ColorPrimaryBorder
			tokens.ColorPrimaryBgHover = tokens.ColorPrimaryBorderHover
			tokens.Dark = true
		case AlgorithmCompact:
			if !initialized {
				t, err := defaultTokens(s, dark)
				if err != nil {
					return Tokens{}, err
				}
				tokens = t
				initialized = true
			}
			applyCompact(&tokens)
		default:
			return Tokens{}, fmt.Errorf("unknown theme algorithm %q", algorithm)
		}
	}
	return tokens, nil
}

func defaultTokens(s Seed, dark bool) (Tokens, error) {
	primaryColors, err := paletteFor(s.ColorPrimary, dark)
	if err != nil {
		return Tokens{}, err
	}
	primary := mapPalette(primaryColors, dark)
	successColors, err := paletteFor(s.ColorSuccess, dark)
	if err != nil {
		return Tokens{}, err
	}
	success := mapPalette(successColors, dark)
	warningColors, err := paletteFor(s.ColorWarning, dark)
	if err != nil {
		return Tokens{}, err
	}
	warning := mapPalette(warningColors, dark)
	errorPalette, err := paletteFor(s.ColorError, dark)
	if err != nil {
		return Tokens{}, err
	}
	errorColors := mapPalette(errorPalette, dark)
	infoColors, err := paletteFor(s.ColorInfo, dark)
	if err != nil {
		return Tokens{}, err
	}
	info := mapPalette(infoColors, dark)
	linkColors, err := paletteFor(s.ColorLink, dark)
	if err != nil {
		return Tokens{}, err
	}
	link := mapPalette(linkColors, dark)
	neutral, err := generateNeutralPalette(s.ColorBgBase, s.ColorTextBase, dark)
	if err != nil {
		return Tokens{}, err
	}
	errorBgFilledHover, err := Mix(errorColors.bg, errorColors.border, 50)
	if err != nil {
		return Tokens{}, err
	}

	tokens := Tokens{
		Seed:                    s,
		Dark:                    dark,
		PrimaryPalette:          primaryColors,
		SuccessPalette:          successColors,
		WarningPalette:          warningColors,
		ErrorPalette:            errorPalette,
		InfoPalette:             infoColors,
		LinkPalette:             linkColors,
		ColorPrimaryBg:          primary.bg,
		ColorPrimaryBgHover:     primary.bgHover,
		ColorPrimaryBorder:      primary.border,
		ColorPrimaryBorderHover: primary.borderHover,
		ColorPrimaryHover:       primary.hover,
		ColorPrimary:            primary.base,
		ColorPrimaryActive:      primary.active,
		ColorPrimaryTextHover:   primary.textHover,
		ColorPrimaryText:        primary.text,
		ColorPrimaryTextActive:  primary.textActive,

		ColorSuccessBg:          success.bg,
		ColorSuccessBgHover:     success.bgHover,
		ColorSuccessBorder:      success.border,
		ColorSuccessBorderHover: success.borderHover,
		ColorSuccessHover:       success.borderHover,
		ColorSuccess:            success.base,
		ColorSuccessActive:      success.active,
		ColorSuccessTextHover:   success.textHover,
		ColorSuccessText:        success.text,
		ColorSuccessTextActive:  success.textActive,

		ColorErrorBg:            errorColors.bg,
		ColorErrorBgHover:       errorColors.bgHover,
		ColorErrorBgFilledHover: errorBgFilledHover,
		ColorErrorBgActive:      errorColors.border,
		ColorErrorBorder:        errorColors.border,
		ColorErrorBorderHover:   errorColors.borderHover,
		ColorErrorHover:         errorColors.hover,
		ColorError:              errorColors.base,
		ColorErrorActive:        errorColors.active,
		ColorErrorTextHover:     errorColors.textHover,
		ColorErrorText:          errorColors.text,
		ColorErrorTextActive:    errorColors.textActive,

		ColorWarningBg:          warning.bg,
		ColorWarningBgHover:     warning.bgHover,
		ColorWarningBorder:      warning.border,
		ColorWarningBorderHover: warning.borderHover,
		ColorWarningHover:       warning.borderHover,
		ColorWarning:            warning.base,
		ColorWarningActive:      warning.active,
		ColorWarningTextHover:   warning.textHover,
		ColorWarningText:        warning.text,
		ColorWarningTextActive:  warning.textActive,

		ColorInfoBg:          info.bg,
		ColorInfoBgHover:     info.bgHover,
		ColorInfoBorder:      info.border,
		ColorInfoBorderHover: info.borderHover,
		ColorInfoHover:       info.borderHover,
		ColorInfo:            info.base,
		ColorInfoActive:      info.active,
		ColorInfoTextHover:   info.textHover,
		ColorInfoText:        info.text,
		ColorInfoTextActive:  info.textActive,

		ColorLinkHover:  link.borderHover,
		ColorLink:       link.base,
		ColorLinkActive: link.active,
		ColorBgMask:     "rgba(0,0,0,0.45)",
		ColorWhite:      "#FFFFFF",

		ColorBgBase:          neutral.bgBase,
		ColorTextBase:        neutral.textBase,
		ColorShadow:          neutral.shadow,
		ColorText:            neutral.text,
		ColorTextSecondary:   neutral.textSecondary,
		ColorTextTertiary:    neutral.textTertiary,
		ColorTextQuaternary:  neutral.textQuaternary,
		ColorTextDisabled:    neutral.textQuaternary,
		ColorFill:            neutral.fill,
		ColorFillSecondary:   neutral.fillSecondary,
		ColorFillTertiary:    neutral.fillTertiary,
		ColorFillQuaternary:  neutral.fillQuaternary,
		ColorBgSolid:         neutral.bgSolid,
		ColorBgSolidHover:    neutral.bgSolidHover,
		ColorBgSolidActive:   neutral.bgSolidActive,
		ColorBgLayout:        neutral.layout,
		ColorBgContainer:     neutral.container,
		ColorBgElevated:      neutral.elevated,
		ColorBgSpotlight:     neutral.spotlight,
		ColorBgBlur:          neutral.blur,
		ColorBorder:          neutral.border,
		ColorBorderDisabled:  neutral.borderDisabled,
		ColorBorderSecondary: neutral.borderSecondary,
	}
	setFontMap(&tokens, s.FontSize)
	setSizeMap(&tokens, s)
	setControlHeight(&tokens, s.ControlHeight)
	setRadius(&tokens, s.BorderRadius)
	setPaddingAndMargin(&tokens)
	tokens.LineWidth = s.LineWidth
	tokens.LineWidthBold = s.LineWidth + 1
	return tokens, nil
}

func applyCompact(tokens *Tokens) {
	s := tokens.Seed
	fontBase := tokens.FontSizeSM
	compactStep := s.SizeStep - 2
	tokens.SizeXXL = s.SizeUnit * (compactStep + 10)
	tokens.SizeXL = s.SizeUnit * (compactStep + 6)
	tokens.SizeLG = s.SizeUnit * (compactStep + 2)
	tokens.SizeMD = s.SizeUnit * (compactStep + 2)
	tokens.SizeMS = s.SizeUnit * (compactStep + 1)
	tokens.Size = s.SizeUnit * compactStep
	tokens.SizeSM = s.SizeUnit * compactStep
	tokens.SizeXS = s.SizeUnit * (compactStep - 1)
	tokens.SizeXXS = s.SizeUnit * (compactStep - 1)
	setFontMap(tokens, fontBase)
	setControlHeight(tokens, tokens.ControlHeight-4)
	setPaddingAndMargin(tokens)
	tokens.Compact = true
}

func setFontMap(tokens *Tokens, base float64) {
	sizes := genFontSizes(base)
	tokens.FontSizeSM = sizes[0].size
	tokens.FontSize = sizes[1].size
	tokens.FontSizeLG = sizes[2].size
	tokens.FontSizeXL = sizes[3].size
	tokens.FontSizeHeading5 = sizes[2].size
	tokens.FontSizeHeading4 = sizes[3].size
	tokens.FontSizeHeading3 = sizes[4].size
	tokens.FontSizeHeading2 = sizes[5].size
	tokens.FontSizeHeading1 = sizes[6].size
	tokens.LineHeight = sizes[1].lineHeight
	tokens.LineHeightSM = sizes[0].lineHeight
	tokens.LineHeightLG = sizes[2].lineHeight
	tokens.LineHeightHeading5 = sizes[2].lineHeight
	tokens.LineHeightHeading4 = sizes[3].lineHeight
	tokens.LineHeightHeading3 = sizes[4].lineHeight
	tokens.LineHeightHeading2 = sizes[5].lineHeight
	tokens.LineHeightHeading1 = sizes[6].lineHeight
}

type fontSizeToken struct {
	size       float64
	lineHeight float64
}

// genFontSizes follows antd's genFontSizes: an exponential scale around the
// base font size, rounded to even pixels.
func genFontSizes(base float64) [10]fontSizeToken {
	var sizes [10]fontSizeToken
	for index := 0; index < len(sizes); index++ {
		i := index - 1
		baseSize := base * math.Exp(float64(i)/5)
		var intSize float64
		if index > 1 {
			intSize = math.Floor(baseSize)
		} else {
			intSize = math.Ceil(baseSize)
		}
		sizes[index].size = math.Floor(intSize/2) * 2
	}
	sizes[1].size = base
	for i := range sizes {
		sizes[i].lineHeight = (sizes[i].size + 8) / sizes[i].size
	}
	return sizes
}

func setSizeMap(tokens *Tokens, s Seed) {
	tokens.SizeXXL = s.SizeUnit * (s.SizeStep + 8)
	tokens.SizeXL = s.SizeUnit * (s.SizeStep + 4)
	tokens.SizeLG = s.SizeUnit * (s.SizeStep + 2)
	tokens.SizeMD = s.SizeUnit * (s.SizeStep + 1)
	tokens.SizeMS = s.SizeUnit * s.SizeStep
	tokens.Size = s.SizeUnit * s.SizeStep
	tokens.SizeSM = s.SizeUnit * (s.SizeStep - 1)
	tokens.SizeXS = s.SizeUnit * (s.SizeStep - 2)
	tokens.SizeXXS = s.SizeUnit * (s.SizeStep - 3)
}

func setControlHeight(tokens *Tokens, controlHeight float64) {
	tokens.ControlHeight = controlHeight
	tokens.ControlHeightSM = controlHeight * 0.75
	tokens.ControlHeightXS = controlHeight * 0.5
	tokens.ControlHeightLG = controlHeight * 1.25
}

func setRadius(tokens *Tokens, radiusBase float64) {
	radiusLG, radiusSM, radiusXS, radiusOuter := radiusBase, radiusBase, radiusBase, radiusBase
	switch {
	case radiusBase < 6 && radiusBase >= 5:
		radiusLG = radiusBase + 1
	case radiusBase < 16 && radiusBase >= 6:
		radiusLG = radiusBase + 2
	case radiusBase >= 16:
		radiusLG = 16
	}
	switch {
	case radiusBase < 7 && radiusBase >= 5:
		radiusSM = 4
	case radiusBase < 8 && radiusBase >= 7:
		radiusSM = 5
	case radiusBase < 14 && radiusBase >= 8:
		radiusSM = 6
	case radiusBase < 16 && radiusBase >= 14:
		radiusSM = 7
	case radiusBase >= 16:
		radiusSM = 8
	}
	switch {
	case radiusBase < 6 && radiusBase >= 2:
		radiusXS = 1
	case radiusBase >= 6:
		radiusXS = 2
	}
	switch {
	case radiusBase > 4 && radiusBase < 8:
		radiusOuter = 4
	case radiusBase >= 8:
		radiusOuter = 6
	}
	tokens.BorderRadius = radiusBase
	tokens.BorderRadiusXS = radiusXS
	tokens.BorderRadiusSM = radiusSM
	tokens.BorderRadiusLG = radiusLG
	tokens.BorderRadiusOuter = radiusOuter
}

func setPaddingAndMargin(tokens *Tokens) {
	tokens.PaddingXXS = tokens.SizeXXS
	tokens.PaddingXS = tokens.SizeXS
	tokens.PaddingSM = tokens.SizeSM
	tokens.Padding = tokens.Size
	tokens.PaddingMD = tokens.SizeMD
	tokens.PaddingLG = tokens.SizeLG
	tokens.PaddingXL = tokens.SizeXL
	tokens.MarginXXS = tokens.SizeXXS
	tokens.MarginXS = tokens.SizeXS
	tokens.MarginSM = tokens.SizeSM
	tokens.Margin = tokens.Size
	tokens.MarginMD = tokens.SizeMD
	tokens.MarginLG = tokens.SizeLG
	tokens.MarginXL = tokens.SizeXL
	tokens.MarginXXL = tokens.SizeXXL
}
