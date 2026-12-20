//go:build windows

package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemeProviderScopesColorsToItsSubtree(t *testing.T) {
	old := appearance
	appearance = "浅色"
	defer func() { appearance = old }()

	light, err := cachedAppTheme(false, false)
	if err != nil {
		t.Fatal(err)
	}
	dark, err := cachedAppTheme(true, false)
	if err != nil {
		t.Fatal(err)
	}
	var outer, inner s.Color
	_ = ui.NewTester(func() {
		provideTheme()
		outer = colorToken("Accent")
		ui.Themed(dark.ui).Children(func() {
			inner = colorToken("Accent")
		})
	}, 160, 40)
	if outer != light.color("Accent") {
		t.Fatalf("outer accent = %v, want light %v", outer, light.color("Accent"))
	}
	if inner != dark.color("Accent") {
		t.Fatalf("nested accent = %v, want dark %v", inner, dark.color("Accent"))
	}
}
