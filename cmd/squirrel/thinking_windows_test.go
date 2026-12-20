//go:build windows

package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThoughtPreviewHasNoGuideRule(t *testing.T) {
	line := &thoughtLine{}
	tt := ui.NewTester(func() {
		theme := minimalTheme()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(theme.Surface)).Children(func() {
			line.view("先判断原文的含义。\n结合上下文，保留原句的语气与表达。", "思考中", 280)
		})
	}, 340, 140)
	tt.Advance(thoughtFade)
	tt.Frame()
	preview, ok := tt.Find("最新思考")
	if !ok {
		t.Fatal("thought preview was not rendered")
	}
	img := tt.Image()
	indent := metric("Icon/Size") - 2 + uiSpacing.Translation.LoadingGap
	background := img.RGBAAt(int(preview.X)-1, int(preview.Y+preview.H/2))
	for y := int(preview.Y) + 2; y < int(preview.Y+preview.H)-2; y++ {
		for x := int(preview.X-indent) + 2; x < int(preview.X)-2; x++ {
			if got := img.RGBAAt(x, y); got != background {
				t.Fatalf("thought preview still draws a guide rule at %d,%d: got %v want %v", x, y, got, background)
			}
		}
	}
}
