//go:build windows

package main

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/segment"
)

// sourceState owns the hoverable original-text view and its second-level
// lookup pane. Each translation surface has one, so closing a window cancels
// both the parent request and any open lookup.
type sourceState struct {
	open      bool
	token     int
	cacheText string
	tokens    []segment.Token
	lookup    wordLookup
}

type sourceView struct {
	app         *application
	window      *mygo.Window
	text        string
	reference   string
	target      string
	locale      string
	source      string
	bounds      core.Rect
	demo        bool
	interactive bool
}

func (s *sourceState) closeLookup() {
	s.open = false
	s.token = -1
	s.lookup.stop()
}

func (s *sourceState) release() {
	s.closeLookup()
	s.cacheText = ""
	s.tokens = nil
}

// content splits the translation surface when a lookup is open. On wide
// windows the lookup becomes a docked column on the right; on narrow ones it
// moves below the primary content instead of covering it. width and height are
// the content area available to the caller, excluding its own header/footer.
func (s *sourceState) content(c *ui.Context, width, height float32, main func()) {
	if !s.open {
		main()
		return
	}
	if width >= metric("Layout/PaneBreakpoint") {
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Clip().Children(main)
			ui.Divider(c)
			paneWidth := lookupPaneWidth(width)
			pane := ui.Column(c).Width(paneWidth).Shrink(0).MinHeight(0).AlignSelf(ui.Stretch)
			pane.Children(func() { s.lookupPane(c, paneWidth) })
		})
		return
	}
	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		// On narrow windows the lookup follows the content instead of being
		// pinned to the bottom of the window. The primary column hugs short
		// content and shrinks into its own scroll area when it is taller than
		// the remaining space; the unused height stays below the stack rather
		// than as a gap between the content and the lookup.
		ui.Column(c).MinWidth(0).MinHeight(0).Clip().Children(main)
		ui.Divider(c)
		pane := ui.Column(c).Height(lookupStackHeight(height)).Shrink(0).MinHeight(0)
		pane.Children(func() { s.lookupPane(c, width) })
	})
}

func (s *sourceState) lookupPane(c *ui.Context, width float32) {
	s.lookup.view(c, width, s.closeLookup)
}

func lookupPaneWidth(width float32) float32 {
	return min(320, max(260, width*0.42))
}

func lookupStackHeight(height float32) float32 {
	if height <= 0 {
		return 0
	}
	return min(height, min(240, max(96, height*0.42)))
}

func (s *sourceState) view(c *ui.Context, v sourceView) {
	if strings.TrimSpace(v.text) == "" {
		s.closeLookup()
		return
	}
	if s.cacheText != v.text {
		s.cacheText = v.text
		s.tokens = segment.Split(v.text)
		s.closeLookup()
	}
	if !v.interactive {
		s.closeLookup()
	}
	if !s.open && s.lookup.active {
		s.lookup.stop()
	}

	textColor := colorToken(c, "Text")
	muted := colorToken(c, "Muted")
	ui.Column(c).Gap(metric("Space/8")).MinWidth(0).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(metric("Space/8")).Children(func() {
			ui.Text(c, tr("原文")).FontSize(metric("Type/Label")).TextColor(muted).SingleLine()
			if v.interactive && len(s.tokens) > 1 {
				ui.Spacer(c)
				ui.Text(c, tr("悬停查词")).FontSize(metric("Type/Caption")).TextColor(muted).SingleLine()
			}
		})

		word := make([]bool, len(s.tokens))
		paragraph := ui.RichText(c).FontSize(metric("Type/Reading")).TextColor(textColor).Selectable().MinWidth(0)
		paragraph.Children(func() {
			for i, token := range s.tokens {
				if !token.Word || !v.interactive {
					ui.Text(c, token.Text)
					continue
				}
				label := ui.Text(c, token.Text).Cursor(ui.CursorPointer)
				if label.Clicked() {
					if s.open && s.token == i {
						s.closeLookup()
					} else {
						s.open = true
						s.token = i
						s.lookup.start(v.app, v.window, token.Text, lookupContext(v.text, token, v.reference), v.target, v.locale, v.source, v.demo, v.bounds)
					}
				}
				hovered := label.Hovered()
				active := s.open && s.token == i
				ink := textColor
				if hovered || active {
					ink = colorToken(c, "Accent")
				}
				animation := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseInOut}
				label.TextColor(label.AnimateColor("word-ink", ink, animation))
				word[i] = true
			}
		})

		if s.open {
			i := s.token
			if i < 0 || i >= len(word) || !word[i] {
				s.closeLookup()
				return
			}
		}
	})
}

// lookupContext carries the local source sentence and the already visible
// translation into the second-level request. Keeping a bounded window on
// both sides of the token preserves the preceding context without sending a
// whole pasted document for every hovered word.
func lookupContext(source string, token segment.Token, reference string) string {
	context := contextWindow(source, token.Start, token.End, 400)
	if strings.TrimSpace(reference) == "" {
		return context
	}
	return "Source context:\n" + context + "\n\nReference translation:\n" + limitText(strings.TrimSpace(reference), 2000)
}

func contextWindow(source string, start, end, radius int) string {
	start = max(0, min(start, len(source)))
	end = max(start, min(end, len(source)))
	runes := []rune(source)
	first := utf8.RuneCountInString(source[:start])
	last := first + utf8.RuneCountInString(source[start:end])
	lo := max(0, first-radius)
	hi := min(len(runes), last+radius)
	return strings.TrimSpace(string(runes[lo:hi]))
}
