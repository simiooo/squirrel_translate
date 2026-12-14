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
// dictionary card. Each translation surface has one, so closing a window
// cancels both the parent request and any open lookup.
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

		anchors := make([]ui.Element, len(s.tokens))
		word := make([]bool, len(s.tokens))
		paragraph := ui.RichText(c).FontSize(metric("Type/Reading")).TextColor(textColor).Selectable().MinWidth(0)
		paragraph.Children(func() {
			for i, token := range s.tokens {
				if !token.Word || !v.interactive {
					ui.Text(c, token.Text)
					continue
				}
				label := ui.Text(c, token.Text).Cursor(ui.CursorPointer).Padding(2, 0).Radius(metric("Radius/Check"))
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
				background, ink := ui.Transparent, textColor
				switch {
				case active:
					background, ink = colorToken(c, "Active"), colorToken(c, "ActiveText")
				case hovered:
					background, ink = colorToken(c, "AccentHover"), colorToken(c, "ActiveText")
				}
				animation := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseInOut}
				label.Background(label.AnimateColor("word-background", background, animation)).
					TextColor(label.AnimateColor("word-ink", ink, animation))
				anchors[i] = label
				word[i] = true
			}
		})

		if s.open {
			i := s.token
			if i < 0 || i >= len(anchors) || !word[i] {
				s.closeLookup()
				return
			}
			panel := ui.PopoverBase(c, anchors[i], &s.open, func(panel ui.Element) {
				s.lookup.view(c, panel)
			})
			if panel.Dismissed() {
				s.closeLookup()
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
