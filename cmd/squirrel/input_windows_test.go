//go:build windows

package main

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInputStatesKeepTextAndNeighborGeometryStill(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, test := range []struct {
			name, value string
			build       func(*string) ui.Element
		}{
			{"text", "搜索词汇 bank", func(v *string) ui.Element { return field(v, "搜索词汇").Style(s.Width(260)) }},
			{"placeholder", "", func(v *string) ui.Element { return field(v, "搜索词汇").Style(s.Width(260)) }},
			{"password", "example-key", func(v *string) ui.Element { return field(v, "").Password(true).Style(s.Width(260)) }},
			{"multiline", "第一行文本\nSecond line", func(v *string) ui.Element { return textArea(v, "输入文本").Style(s.Height(96), s.Width(260)) }},
		} {
			t.Run(test.name+map[bool]string{false: "-light", true: "-dark"}[dark], func(t *testing.T) {
				value := test.value
				tt := ui.NewTester(func() {
					minimalTheme()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8), s.Background(s.Palette.Background)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							test.build(&value).Label("输入框")
							ui.Text("相邻文字").Label("同行")
						})
						textButton("移开焦点")
					})
				}, 400, 180)
				tt.SetDark(dark)
				tt.MoveTo(ui.Point{X: -1, Y: -1})
				input, _ := tt.Find("输入框")
				neighbor, _ := tt.Find("同行")
				x0, y0 := int(math.Ceil(float64(input.X))), int(math.Ceil(float64(input.Y)))
				x1, y1 := int(input.X+input.W), int(input.Y+input.H)-2
				before := tt.Image()
				pixels := make(map[[2]int]color.Color)
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						pixels[[2]int{x, y}] = before.At(x, y)
					}
				}
				assertStill := func(state string, focused bool) {
					t.Helper()
					if r, _ := tt.Find("输入框"); r != input {
						t.Fatalf("%s changed input geometry: %+v -> %+v", state, input, r)
					}
					if r, _ := tt.Find("同行"); r != neighbor {
						t.Fatalf("%s moved adjacent text: %+v -> %+v", state, neighbor, r)
					}
					after := tt.Image()
					caret, _ := tt.TextCaret()
					dominant := func(get func(int, int) color.Color) color.Color {
						counts := make(map[[4]uint32]int)
						var best [4]uint32
						bestCount := 0
						for y := y0; y < y1; y++ {
							for x := x0; x < x1; x++ {
								r, g, b, a := get(x, y).RGBA()
								key := [4]uint32{r, g, b, a}
								counts[key]++
								if counts[key] > bestCount {
									best, bestCount = key, counts[key]
								}
							}
						}
						return color.RGBA64{R: uint16(best[0]), G: uint16(best[1]), B: uint16(best[2]), A: uint16(best[3])}
					}
					beforeBg, afterBg := dominant(before.At), dominant(after.At)
					abs := func(v int32) int32 {
						if v < 0 {
							return -v
						}
						return v
					}
					distance := func(a, b color.Color) uint32 {
						ar, ag, ab, _ := a.RGBA()
						br, bg, bb, _ := b.RGBA()
						return uint32(max(max(abs(int32(ar)-int32(br)), abs(int32(ag)-int32(bg))), abs(int32(ab)-int32(bb)))) >> 8
					}
					for xy, pixel := range pixels {
						if xy[0] < x0+6 || xy[0] > x1-6 || xy[1] < y0+6 || xy[1] > y1-6 {
							continue
						}
						// The focused caret is expected to appear; the underlying
						// glyph mask must stay put while the neutral fill changes.
						if focused && float32(xy[0]) >= caret.X-1 && float32(xy[0]) <= caret.X+caret.W+1 {
							continue
						}
						beforeText := distance(pixel, beforeBg) > 4
						afterText := distance(after.At(xy[0], xy[1]), afterBg) > 4
						if beforeText != afterText {
							t.Fatalf("%s moved input text at %d,%d", state, xy[0], xy[1])
						}
					}
				}
				tt.MoveTo(ui.Point{X: input.X + input.W/2, Y: input.Y + input.H/2})
				assertStill("hover", false)
				tt.ClickAt(ui.Point{X: input.X + input.W - 4, Y: input.Y + input.H/2})
				if !tt.Focused("输入框") {
					t.Fatal("input lost focus behavior")
				}
				assertStill("focus", true)
				tt.MoveTo(ui.Point{X: -1, Y: -1})
				assertStill("focused pointer exit", true)
				if err := tt.Click("移开焦点"); err != nil {
					t.Fatal(err)
				}
				assertStill("blur", false)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("输入框") {
					t.Fatal("input lost keyboard focus behavior")
				}
				if r, _ := tt.Find("输入框"); r != input {
					t.Fatal("keyboard focus changed input geometry")
				}
			})
		}
	}
}
