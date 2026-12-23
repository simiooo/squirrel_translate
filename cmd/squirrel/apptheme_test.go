package main

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/simiooo/squirrel_translate/design"
)

var updateDesignTokens = flag.Bool("update-design-tokens", false, "rewrite design/tokens.json from the generated app theme")

// The design file and the runtime theme must not drift apart. Generated
// values are the source of truth; design/tokens.json is the snapshot shared
// with OpenPencil.
func TestAppThemeMatchesDesignTokens(t *testing.T) {
	light, err := buildAppThemeData(lightThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	dark, err := buildAppThemeData(darkThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	if *updateDesignTokens {
		writeDesignTokens(t, light, dark)
		return
	}
	for _, test := range []struct {
		name   string
		data   appThemeData
		prefix string
	}{
		{"light", light, "Light/"},
		{"dark", dark, "Dark/"},
	} {
		for name, want := range design.Tokens.Colors {
			if !strings.HasPrefix(name, test.prefix) {
				continue
			}
			role := strings.TrimPrefix(name, test.prefix)
			if got, ok := test.data.colors[role]; !ok || got != want {
				t.Errorf("%s color %s = %q (present=%v), design token = %q", test.name, role, got, ok, want)
			}
		}
		for name, want := range design.Tokens.Scalars {
			if got, ok := test.data.metrics[name]; !ok || got != want {
				t.Errorf("%s metric %s = %v (present=%v), design token = %v", test.name, name, got, ok, want)
			}
		}
	}
}

func writeDesignTokens(t *testing.T, themes ...appThemeData) {
	t.Helper()
	colors := map[string]string{}
	scalars := map[string]float32{}
	for _, data := range themes {
		prefix := "Light/"
		if data.dark {
			prefix = "Dark/"
		}
		for role, value := range data.colors {
			colors[prefix+role] = value
		}
		for name, value := range data.metrics {
			scalars[name] = value
		}
	}
	if len(themes) > 0 {
		colors["Status/Success"] = themes[0].colors["Success"]
		colors["Status/Error"] = themes[0].colors["Danger"]
	}
	payload := struct {
		Colors  map[string]string  `json:"colors"`
		Scalars map[string]float32 `json:"scalars"`
	}{colors, scalars}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate apptheme_test.go")
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(file)))
	path := filepath.Join(root, "design", "tokens.json")
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestAppThemeColorsAreDerivedFromSeeds(t *testing.T) {
	base, err := buildAppThemeData(lightThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	checkChanged := func(t *testing.T, spec appThemeSpec, roles []string) {
		t.Helper()
		data, err := buildAppThemeData(spec)
		if err != nil {
			t.Fatal(err)
		}
		for _, role := range roles {
			if data.colors[role] == base.colors[role] {
				t.Errorf("%s did not follow its seed", role)
			}
		}
	}

	t.Run("primary", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorPrimary = "#1677FF"
		checkChanged(t, spec, []string{"Accent", "AccentHover", "AccentPressed"})
	})
	t.Run("success", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorSuccess = "#389E0D"
		checkChanged(t, spec, []string{"Success", "SuccessSubtle"})
	})
	t.Run("error", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorError = "#CF1322"
		checkChanged(t, spec, []string{"Danger", "DangerHover", "DangerPressed"})
	})
	t.Run("warning", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorWarning = "#D48806"
		checkChanged(t, spec, []string{"Warning"})
	})
	t.Run("background", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorBgBase = "#FAFAFA"
		checkChanged(t, spec, []string{"Canvas", "Surface", "Panel", "PanelBorder", "Rule", "Border"})
	})
	t.Run("text", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorTextBase = "#102030"
		checkChanged(t, spec, []string{
			"Text", "Secondary", "Muted", "Close", "Disabled", "Scrollbar",
			"SelectionText", "ActiveText", "TextSelection", "Focus",
		})
	})
	t.Run("overlay", func(t *testing.T) {
		spec := lightThemeSpec
		spec.seed.ColorOverlay = "#334455"
		checkChanged(t, spec, []string{
			"Hover", "Pressed", "Selection", "SelectionHover", "Active", "ActiveHover",
		})
	})
	t.Run("game colors", func(t *testing.T) {
		spec := lightThemeSpec
		spec.gameSeed.ColorPrimary = "#00A0C6"
		spec.gameSeed.ColorSuccess = "#D48806"
		checkChanged(t, spec, []string{"GamePrimary", "GamePrimarySoft", "GamePrimaryInk", "GameMint", "GameMintSoft"})
	})
	t.Run("dark primary", func(t *testing.T) {
		spec := darkThemeSpec
		spec.seed.ColorPrimary = "#1677FF"
		data, err := buildAppThemeData(spec)
		if err != nil {
			t.Fatal(err)
		}
		darkBase, err := buildAppThemeData(darkThemeSpec)
		if err != nil {
			t.Fatal(err)
		}
		for _, role := range []string{"Accent", "AccentHover", "AccentPressed"} {
			if data.colors[role] == darkBase.colors[role] {
				t.Errorf("dark %s did not follow the primary seed", role)
			}
		}
	})
}

func TestGameThemeTokensContrast(t *testing.T) {
	for _, test := range []struct {
		name string
		spec appThemeSpec
	}{
		{"light", lightThemeSpec},
		{"dark", darkThemeSpec},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, err := buildAppThemeData(test.spec)
			if err != nil {
				t.Fatal(err)
			}
			colors := data.colors
			for _, prefix := range []string{"GamePrimary", "GameMint", "GameAmber", "GameCoral"} {
				for _, suffix := range []string{"", "Hover", "Pressed"} {
					bg := prefix + suffix
					ratio := testThemeContrast(t, colors[prefix+"On"], colors[bg], colors["Surface"])
					if ratio < 4.5 {
						t.Errorf("%s on %s contrast %.2f < 4.5", prefix+"On", bg, ratio)
					}
				}
				for _, suffix := range []string{"Soft", "SoftHover"} {
					bg := prefix + suffix
					ratio := testThemeContrast(t, colors[prefix+"Ink"], colors[bg], colors["Surface"])
					if ratio < 4.5 {
						t.Errorf("%s on %s contrast %.2f < 4.5", prefix+"Ink", bg, ratio)
					}
				}
			}
		})
	}
}

func TestAppThemeStateOverlaysFollowMetaAstryx(t *testing.T) {
	for _, test := range []struct {
		name         string
		spec         appThemeSpec
		hover, press string
	}{
		{"light", lightThemeSpec, "#0536590C", "#05365919"},
		{"dark", darkThemeSpec, "#FFFFFF0C", "#FFFFFF19"},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, err := buildAppThemeData(test.spec)
			if err != nil {
				t.Fatal(err)
			}
			colors := data.colors
			if colors["Hover"] != test.hover || colors["Active"] != test.hover ||
				colors["ActiveHover"] != test.hover || colors["Selection"] != test.hover {
				t.Fatalf("hover/active/selection = %s/%s/%s/%s, want the Meta overlay %s",
					colors["Hover"], colors["Active"], colors["ActiveHover"], colors["Selection"], test.hover)
			}
			if colors["Pressed"] != test.press || colors["SelectionHover"] != test.press {
				t.Fatalf("pressed/selection-hover = %s/%s, want the Meta overlay %s",
					colors["Pressed"], colors["SelectionHover"], test.press)
			}
		})
	}
}

func TestAppThemeRejectsInvalidSeed(t *testing.T) {
	spec := lightThemeSpec
	spec.seed.ColorPrimary = "blue"
	if _, err := buildAppThemeData(spec); err == nil {
		t.Fatal("invalid seed color was accepted")
	}
}

func TestAppThemeTextContrast(t *testing.T) {
	for _, test := range []struct {
		name string
		spec appThemeSpec
	}{
		{"light", lightThemeSpec},
		{"dark", darkThemeSpec},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, err := buildAppThemeData(test.spec)
			if err != nil {
				t.Fatal(err)
			}
			colors := data.colors
			surface := colors["Surface"]
			check := func(fg, bg, base string, minimum float64) {
				t.Helper()
				ratio := testThemeContrast(t, colors[fg], colors[bg], base)
				if ratio < minimum {
					t.Errorf("%s (%s) on %s (%s) contrast %.2f < %.1f",
						fg, colors[fg], bg, colors[bg], ratio, minimum)
				}
			}
			for _, fg := range []string{"Text", "Secondary", "Muted", "Close"} {
				for _, bg := range []string{"Canvas", "Surface", "Panel"} {
					check(fg, bg, colors[bg], 4.5)
				}
			}
			for _, bg := range []string{"Hover", "Pressed", "Selection"} {
				check("Secondary", bg, surface, 4.5)
				check("Muted", bg, surface, 4.5)
			}
			for _, bg := range []string{"Selection", "SelectionHover"} {
				check("SelectionText", bg, surface, 4.5)
			}
			for _, bg := range []string{"Active", "ActiveHover"} {
				check("ActiveText", bg, surface, 4.5)
			}
			check("Success", "SuccessSubtle", surface, 4.5)
			check("Danger", "DangerHover", surface, 4.5)
			check("Danger", "DangerPressed", surface, 4.5)
			for _, bg := range []string{"Canvas", "Surface", "Panel"} {
				check("Success", bg, colors[bg], 4.5)
				check("Danger", bg, colors[bg], 4.5)
				check("Warning", bg, colors[bg], 4.5)
			}
			for _, bg := range []string{"Canvas", "Surface", "Panel", "Hover", "Pressed", "Selection", "Active"} {
				check("Accent", bg, surface, 4.5)
			}
			check("AccentText", "Accent", surface, 4.5)
			check("AccentText", "AccentHover", surface, 4.5)
			check("AccentText", "AccentPressed", surface, 4.5)
		})
	}
}

type testColor struct{ r, g, b, a float64 }

func parseThemeColor(t *testing.T, value string) testColor {
	t.Helper()
	if !strings.HasPrefix(value, "#") {
		t.Fatalf("color %q is not a hex token", value)
	}
	hex := strings.TrimPrefix(value, "#")
	alpha := 1.0
	if len(hex) == 8 {
		n, err := strconv.ParseUint(hex[6:], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		alpha = float64(n) / 255
		hex = hex[:6]
	}
	if len(hex) != 6 {
		t.Fatalf("color %q is not a hex token", value)
	}
	parse := func(s string) float64 {
		n, err := strconv.ParseUint(s, 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		return float64(n)
	}
	return testColor{r: parse(hex[0:2]), g: parse(hex[2:4]), b: parse(hex[4:6]), a: alpha}
}

func (c testColor) over(background testColor) testColor {
	alpha := c.a + background.a*(1-c.a)
	if alpha == 0 {
		return testColor{r: 255, g: 255, b: 255, a: 1}
	}
	return testColor{
		r: (c.r*c.a + background.r*background.a*(1-c.a)) / alpha,
		g: (c.g*c.a + background.g*background.a*(1-c.a)) / alpha,
		b: (c.b*c.a + background.b*background.a*(1-c.a)) / alpha,
		a: alpha,
	}
}

func relativeLuminance(c testColor) float64 {
	adjust := func(v float64) float64 {
		v /= 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*adjust(c.r) + 0.7152*adjust(c.g) + 0.0722*adjust(c.b)
}

func testThemeContrast(t *testing.T, foreground, background, base string) float64 {
	t.Helper()
	bg := parseThemeColor(t, background).over(parseThemeColor(t, base))
	fg := parseThemeColor(t, foreground).over(bg)
	light, dark := relativeLuminance(fg), relativeLuminance(bg)
	if light < dark {
		light, dark = dark, light
	}
	return (light + 0.05) / (dark + 0.05)
}
