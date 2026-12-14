package theme

// Tokens are the map tokens produced from a Seed by one or more algorithms.
// Field names follow Ant Design's token names. Colors are hex strings, or
// rgba() strings where Ant Design uses alpha.
type Tokens struct {
	Seed    Seed
	Dark    bool
	Compact bool

	// Full ten-step palettes for the seed colors, in @ant-design/colors
	// order: lightest at 0 for light themes, darkest at 0 for dark themes.
	PrimaryPalette [10]string
	SuccessPalette [10]string
	WarningPalette [10]string
	ErrorPalette   [10]string
	InfoPalette    [10]string
	LinkPalette    [10]string

	// Color: primary family.
	ColorPrimaryBg          string
	ColorPrimaryBgHover     string
	ColorPrimaryBorder      string
	ColorPrimaryBorderHover string
	ColorPrimaryHover       string
	ColorPrimary            string
	ColorPrimaryActive      string
	ColorPrimaryTextHover   string
	ColorPrimaryText        string
	ColorPrimaryTextActive  string

	// Color: success family.
	ColorSuccessBg          string
	ColorSuccessBgHover     string
	ColorSuccessBorder      string
	ColorSuccessBorderHover string
	ColorSuccessHover       string
	ColorSuccess            string
	ColorSuccessActive      string
	ColorSuccessTextHover   string
	ColorSuccessText        string
	ColorSuccessTextActive  string

	// Color: error family.
	ColorErrorBg            string
	ColorErrorBgHover       string
	ColorErrorBgFilledHover string
	ColorErrorBgActive      string
	ColorErrorBorder        string
	ColorErrorBorderHover   string
	ColorErrorHover         string
	ColorError              string
	ColorErrorActive        string
	ColorErrorTextHover     string
	ColorErrorText          string
	ColorErrorTextActive    string

	// Color: warning family.
	ColorWarningBg          string
	ColorWarningBgHover     string
	ColorWarningBorder      string
	ColorWarningBorderHover string
	ColorWarningHover       string
	ColorWarning            string
	ColorWarningActive      string
	ColorWarningTextHover   string
	ColorWarningText        string
	ColorWarningTextActive  string

	// Color: info family.
	ColorInfoBg          string
	ColorInfoBgHover     string
	ColorInfoBorder      string
	ColorInfoBorderHover string
	ColorInfoHover       string
	ColorInfo            string
	ColorInfoActive      string
	ColorInfoTextHover   string
	ColorInfoText        string
	ColorInfoTextActive  string

	// Color: links and neutrals.
	ColorLinkHover  string
	ColorLink       string
	ColorLinkActive string
	ColorBgMask     string
	ColorWhite      string

	ColorBgBase          string
	ColorTextBase        string
	ColorShadow          string
	ColorText            string
	ColorTextSecondary   string
	ColorTextTertiary    string
	ColorTextQuaternary  string
	ColorTextDisabled    string
	ColorFill            string
	ColorFillSecondary   string
	ColorFillTertiary    string
	ColorFillQuaternary  string
	ColorBgSolid         string
	ColorBgSolidHover    string
	ColorBgSolidActive   string
	ColorBgLayout        string
	ColorBgContainer     string
	ColorBgElevated      string
	ColorBgSpotlight     string
	ColorBgBlur          string
	ColorBorder          string
	ColorBorderDisabled  string
	ColorBorderSecondary string

	// Font sizes and line heights.
	FontSizeSM         float64
	FontSize           float64
	FontSizeLG         float64
	FontSizeXL         float64
	FontSizeHeading1   float64
	FontSizeHeading2   float64
	FontSizeHeading3   float64
	FontSizeHeading4   float64
	FontSizeHeading5   float64
	LineHeight         float64
	LineHeightSM       float64
	LineHeightLG       float64
	LineHeightHeading1 float64
	LineHeightHeading2 float64
	LineHeightHeading3 float64
	LineHeightHeading4 float64
	LineHeightHeading5 float64

	// Size scale.
	SizeXXS float64
	SizeXS  float64
	SizeSM  float64
	Size    float64
	SizeMD  float64
	SizeMS  float64
	SizeLG  float64
	SizeXL  float64
	SizeXXL float64

	// Padding and margin aliases derived from the size scale.
	PaddingXXS float64
	PaddingXS  float64
	PaddingSM  float64
	Padding    float64
	PaddingMD  float64
	PaddingLG  float64
	PaddingXL  float64
	MarginXXS  float64
	MarginXS   float64
	MarginSM   float64
	Margin     float64
	MarginMD   float64
	MarginLG   float64
	MarginXL   float64
	MarginXXL  float64

	// Control heights.
	ControlHeight   float64
	ControlHeightSM float64
	ControlHeightXS float64
	ControlHeightLG float64

	// Radius and line.
	BorderRadius      float64
	BorderRadiusXS    float64
	BorderRadiusSM    float64
	BorderRadiusLG    float64
	BorderRadiusOuter float64
	LineWidth         float64
	LineWidthBold     float64
}
