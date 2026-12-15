//go:build windows

package main

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/segment"
)

// sourceState owns the hoverable original-text view and its second-level
// lookup pane. Each translation surface has one, so closing a window cancels
// both the parent request and any open lookup.
type sourceState struct {
	open          bool
	selected      map[int]bool
	cacheText     string
	tokens        []segment.Token
	lookup        wordLookup
	md            markdown.Options
	pressing      bool
	pressToken    int
	pressStart    time.Time
	longPressed   bool
	dragging      bool
	dragAnchor    int
	dragEnd       int
	lastDrag      time.Time
	hoverToken    int
	pressedToken  int
	pointerX      float32
	pointerY      float32
	pointerValid  bool
	wordBounds    []ui.Rect
	pendingLookup bool
	lookupAt      time.Time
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
	markdown    bool
}

func (s *sourceState) closeLookup() {
	s.open = false
	s.selected = nil
	s.pendingLookup = false
	s.pressing = false
	s.longPressed = false
	s.dragging = false
	s.pressToken = -1
	s.dragAnchor = -1
	s.dragEnd = -1
	s.pressStart = time.Time{}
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
		s.wordBounds = make([]ui.Rect, len(s.tokens))
		s.closeLookup()
	}
	if !v.interactive {
		s.closeLookup()
	}
	if !s.open && s.lookup.active {
		s.lookup.stop()
	}
	s.hoverToken = -1
	s.pressedToken = -1

	textColor := sourceTextColor(c)
	ui.Column(c).MinWidth(0).Children(func() {
		if v.markdown {
			s.renderMarkdownSource(c, v)
		} else {
			paragraph := ui.RichText(c).FontSize(metric("Type/Reading")).TextColor(textColor).Selectable().MinWidth(0)
			paragraph.Children(func() {
				for i, token := range s.tokens {
					if !token.Word || !v.interactive {
						label := ui.Text(c, token.Text).TextColor(textColor)
						if v.interactive && s.sourceGapSelected(i) {
							label.Underline().DecorationColor(colorToken(c, "Accent"))
						}
						continue
					}
					label := ui.Text(c, token.Text).Cursor(ui.CursorPointer)
					s.observeSourceToken(label, i)
					if label.Clicked() {
						s.clickSourceToken(c, i)
					}
					s.highlightSourceWord(c, label, i, textColor)
				}
			})
		}
		s.updateSourceSelection(c, v)
	})
}

// sourceTextColor sets the source text apart from the primary translation
// with a lighter, still readable ink instead of a heading label.
func sourceTextColor(c *ui.Context) ui.Color {
	return colorToken(c, "Secondary")
}

// lookupContext carries the local source sentence and the already visible
// translation into the second-level request. Keeping a bounded window on
// both sides of the token preserves the preceding context without sending a
// whole pasted document for every hovered word.
func lookupContext(source string, token segment.Token, reference string) string {
	return lookupContextSpan(source, token.Start, token.End, reference)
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
