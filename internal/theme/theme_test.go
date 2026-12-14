package theme

import "testing"

func TestPaletteMatchesAntDesignPresetBlue(t *testing.T) {
	got, err := Palette("#1677FF")
	if err != nil {
		t.Fatal(err)
	}
	want := [10]string{
		"#E6F4FF", "#BAE0FF", "#91CAFF", "#69B1FF", "#4096FF",
		"#1677FF", "#0958D9", "#003EB3", "#002C8C", "#001D66",
	}
	if got != want {
		t.Fatalf("palette = %v, want %v", got, want)
	}
}

func TestDefaultTokensMatchAntDesign(t *testing.T) {
	got, err := Generate(Seed{})
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ got, want string }{
		"colorPrimaryBg":          {got.ColorPrimaryBg, "#E6F4FF"},
		"colorPrimaryBgHover":     {got.ColorPrimaryBgHover, "#BAE0FF"},
		"colorPrimaryBorder":      {got.ColorPrimaryBorder, "#91CAFF"},
		"colorPrimaryBorderHover": {got.ColorPrimaryBorderHover, "#69B1FF"},
		"colorPrimaryHover":       {got.ColorPrimaryHover, "#4096FF"},
		"colorPrimary":            {got.ColorPrimary, "#1677FF"},
		"colorPrimaryActive":      {got.ColorPrimaryActive, "#0958D9"},
		"colorPrimaryTextHover":   {got.ColorPrimaryTextHover, "#4096FF"},
		"colorPrimaryText":        {got.ColorPrimaryText, "#1677FF"},
		"colorPrimaryTextActive":  {got.ColorPrimaryTextActive, "#0958D9"},
		"colorBgLayout":           {got.ColorBgLayout, "#F5F5F5"},
		"colorBgContainer":        {got.ColorBgContainer, "#FFFFFF"},
		"colorBgElevated":         {got.ColorBgElevated, "#FFFFFF"},
		"colorBorder":             {got.ColorBorder, "#D9D9D9"},
		"colorBorderSecondary":    {got.ColorBorderSecondary, "#F0F0F0"},
		"colorText":               {got.ColorText, "rgba(0,0,0,0.88)"},
		"colorTextSecondary":      {got.ColorTextSecondary, "rgba(0,0,0,0.65)"},
		"colorFill":               {got.ColorFill, "rgba(0,0,0,0.15)"},
		"colorTextDisabled":       {got.ColorTextDisabled, "rgba(0,0,0,0.25)"},
	} {
		if test.got != test.want {
			t.Errorf("%s = %s, want %s", name, test.got, test.want)
		}
	}
}

func TestSizeFontAndRadiusAlgorithmsMatchAntDesign(t *testing.T) {
	got, err := Generate(Seed{})
	if err != nil {
		t.Fatal(err)
	}
	wantSizes := map[string]float64{
		"sizeXXS": 4, "sizeXS": 8, "sizeSM": 12, "size": 16, "sizeMD": 20,
		"sizeMS": 16, "sizeLG": 24, "sizeXL": 32, "sizeXXL": 48,
		"paddingXXS": 4, "paddingXS": 8, "paddingSM": 12, "padding": 16,
		"paddingMD": 20, "paddingLG": 24, "paddingXL": 32,
		"marginXXS": 4, "marginXS": 8, "marginSM": 12, "margin": 16,
		"marginMD": 20, "marginLG": 24, "marginXL": 32, "marginXXL": 48,
	}
	gotSizes := map[string]float64{
		"sizeXXS": got.SizeXXS, "sizeXS": got.SizeXS, "sizeSM": got.SizeSM, "size": got.Size,
		"sizeMD": got.SizeMD, "sizeMS": got.SizeMS, "sizeLG": got.SizeLG, "sizeXL": got.SizeXL,
		"sizeXXL":    got.SizeXXL,
		"paddingXXS": got.PaddingXXS, "paddingXS": got.PaddingXS, "paddingSM": got.PaddingSM,
		"padding": got.Padding, "paddingMD": got.PaddingMD, "paddingLG": got.PaddingLG,
		"paddingXL": got.PaddingXL,
		"marginXXS": got.MarginXXS, "marginXS": got.MarginXS, "marginSM": got.MarginSM,
		"margin": got.Margin, "marginMD": got.MarginMD, "marginLG": got.MarginLG,
		"marginXL": got.MarginXL, "marginXXL": got.MarginXXL,
	}
	for name, want := range wantSizes {
		if gotSizes[name] != want {
			t.Errorf("%s = %v, want %v", name, gotSizes[name], want)
		}
	}
	wantFonts := map[string]float64{
		"fontSizeSM": 12, "fontSize": 14, "fontSizeLG": 16, "fontSizeXL": 20,
		"fontSizeHeading5": 16, "fontSizeHeading4": 20, "fontSizeHeading3": 24,
		"fontSizeHeading2": 30, "fontSizeHeading1": 38,
	}
	gotFonts := map[string]float64{
		"fontSizeSM": got.FontSizeSM, "fontSize": got.FontSize, "fontSizeLG": got.FontSizeLG,
		"fontSizeXL": got.FontSizeXL, "fontSizeHeading5": got.FontSizeHeading5,
		"fontSizeHeading4": got.FontSizeHeading4, "fontSizeHeading3": got.FontSizeHeading3,
		"fontSizeHeading2": got.FontSizeHeading2, "fontSizeHeading1": got.FontSizeHeading1,
	}
	for name, want := range wantFonts {
		if gotFonts[name] != want {
			t.Errorf("%s = %v, want %v", name, gotFonts[name], want)
		}
	}
	wantHeights := map[string]float64{
		"controlHeight": 32, "controlHeightSM": 24, "controlHeightXS": 16, "controlHeightLG": 40,
	}
	gotHeights := map[string]float64{
		"controlHeight": got.ControlHeight, "controlHeightSM": got.ControlHeightSM,
		"controlHeightXS": got.ControlHeightXS, "controlHeightLG": got.ControlHeightLG,
	}
	for name, want := range wantHeights {
		if gotHeights[name] != want {
			t.Errorf("%s = %v, want %v", name, gotHeights[name], want)
		}
	}
	wantRadius := map[string]float64{
		"borderRadius": 6, "borderRadiusXS": 2, "borderRadiusSM": 4,
		"borderRadiusLG": 8, "borderRadiusOuter": 4,
	}
	gotRadius := map[string]float64{
		"borderRadius": got.BorderRadius, "borderRadiusXS": got.BorderRadiusXS,
		"borderRadiusSM": got.BorderRadiusSM, "borderRadiusLG": got.BorderRadiusLG,
		"borderRadiusOuter": got.BorderRadiusOuter,
	}
	for name, want := range wantRadius {
		if gotRadius[name] != want {
			t.Errorf("%s = %v, want %v", name, gotRadius[name], want)
		}
	}
}

func TestDarkAlgorithmUsesDarkSeedsAndPalette(t *testing.T) {
	got, err := Generate(Seed{}, AlgorithmDark)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Dark || got.ColorBgBase != "#000000" || got.ColorTextBase != "#FFFFFF" {
		t.Fatalf("dark seeds = %s/%s, Dark=%v", got.ColorBgBase, got.ColorTextBase, got.Dark)
	}
	if got.ColorBgContainer != "#141414" || got.ColorBgElevated != "#1F1F1F" {
		t.Fatalf("dark containers = %s/%s", got.ColorBgContainer, got.ColorBgElevated)
	}
	if got.ColorBgLayout != "#000000" {
		t.Fatalf("dark layout = %s", got.ColorBgLayout)
	}
	if got.ColorText != "rgba(255,255,255,0.85)" {
		t.Fatalf("dark text = %s", got.ColorText)
	}
	if got.ColorPrimaryBg != got.ColorPrimaryBorder || got.ColorPrimaryBgHover != got.ColorPrimaryBorderHover {
		t.Fatal("dark algorithm should use the primary border as the selected background")
	}
}

func TestCompactAlgorithmShrinksSizes(t *testing.T) {
	got, err := Generate(Seed{}, AlgorithmCompact)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Compact {
		t.Fatal("compact flag not set")
	}
	if got.Size != 8 || got.SizeSM != 8 || got.SizeXS != 4 || got.SizeXXS != 4 ||
		got.SizeMS != 12 || got.SizeMD != 16 || got.SizeLG != 16 || got.SizeXL != 32 || got.SizeXXL != 48 {
		t.Fatalf("compact sizes = %v %v %v %v %v %v %v %v %v",
			got.SizeXXS, got.SizeXS, got.SizeSM, got.Size, got.SizeMD, got.SizeMS, got.SizeLG, got.SizeXL, got.SizeXXL)
	}
	if got.FontSize != 12 || got.FontSizeSM != 10 || got.FontSizeLG != 14 ||
		got.FontSizeHeading1 != 32 || got.FontSizeHeading5 != 14 {
		t.Fatalf("compact font sizes = %v/%v/%v headings %v/%v",
			got.FontSizeSM, got.FontSize, got.FontSizeLG, got.FontSizeHeading1, got.FontSizeHeading5)
	}
	if got.ControlHeight != 28 || got.ControlHeightSM != 21 ||
		got.ControlHeightXS != 14 || got.ControlHeightLG != 35 {
		t.Fatalf("compact control heights = %v/%v/%v/%v",
			got.ControlHeight, got.ControlHeightSM, got.ControlHeightXS, got.ControlHeightLG)
	}
}

func TestSeedColorDrivesDerivedTokens(t *testing.T) {
	got, err := Generate(Seed{ColorPrimary: "#315ECA"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ColorPrimary != "#315ECA" || got.ColorPrimaryBg != "#F0F7FF" ||
		got.ColorPrimaryBgHover != "#DEEBFC" || got.ColorPrimaryActive != "#1F42A3" {
		t.Fatalf("primary family = %s/%s/%s/%s",
			got.ColorPrimary, got.ColorPrimaryBg, got.ColorPrimaryBgHover, got.ColorPrimaryActive)
	}
}

func TestInvalidSeedColorFails(t *testing.T) {
	if _, err := Generate(Seed{ColorPrimary: "blue"}); err == nil {
		t.Fatal("invalid seed color was accepted")
	}
	if _, err := Generate(Seed{ColorBgBase: "#12345"}); err == nil {
		t.Fatal("invalid background color was accepted")
	}
}

func TestSolidColorMatchesAntDesignNeutralHelpers(t *testing.T) {
	for _, test := range []struct {
		base   string
		amount float64
		dark   bool
		want   string
	}{
		{"#FFFFFF", 4, false, "#F5F5F5"},
		{"#FFFFFF", 10, false, "#E6E6E6"},
		{"#FFFFFF", 15, false, "#D9D9D9"},
		{"#000000", 8, true, "#141414"},
		{"#000000", 26, true, "#424242"},
	} {
		got, err := SolidColor(test.base, test.amount, test.dark)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("SolidColor(%s, %v, %v) = %s, want %s",
				test.base, test.amount, test.dark, got, test.want)
		}
	}
}
