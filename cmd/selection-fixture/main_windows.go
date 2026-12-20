//go:build windows

// selection-fixture is an independent process for exercising the actual
// cross-process UI Automation capture path without touching user documents.
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"log"
)

func main() {
	text := ui.NewSignal("bank\nI went to the bank to deposit a cheque.\nSelect a word here to test the floating toolbar.")
	mygo.App.SetName("Selection Test Fixture")
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Selection Test Fixture", Width: 700, Height: 360, Hidden: true, Content: ui.View(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(14)).Children(func() {
				ui.Text("Cross-process selection fixture").Style(s.FontSize(24), s.FontWeight(s.Bold))
				ui.Text("Select bank with the mouse, or press Ctrl+Home then Ctrl+Shift+Right.")
				ui.TextArea(text).ReadOnly(true).Style(s.Grow(1)).Label("Selection fixture text")
			})
		})})
		w.ShowInactive()
		w.Show()
	})
	if e := mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}
