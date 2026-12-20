//go:build windows

package main

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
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
	wordEls       []ui.Element
	hitBlocks     []sourceHitBlock
	suppressClick bool
	pendingLookup bool
	lookupAt      time.Time
	viewCtx       sourceView
	selectRev     *ui.Signal[int]
	bump          func()
}

func (s *sourceState) requestBump() {
	if s != nil && s.bump != nil {
		s.bump()
	}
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

type sourceHitBlock struct {
	el     ui.Element
	text   string
	attrs  style.Attr
	tokens map[int][2]int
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
	s.suppressClick = false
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
func (s *sourceState) content(width, height float32, main func()) {
	if !s.open {
		main()
		return
	}
	if width >= metric("Layout/PaneBreakpoint") {
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Children(main)
			ui.Divider()
			paneWidth := lookupPaneWidth(width)
			pane := ui.Column().Style(style.Width(paneWidth), style.NoShrink(true), style.MinHeight(0), style.AlignSelf(style.Stretch))
			pane.Children(func() { s.lookupPane(paneWidth) })
		})
		return
	}
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		// On narrow windows the lookup follows the content and takes the
		// remaining height instead of leaving a blank band below the stack.
		// The primary column hugs short content and shrinks into its own
		// scroll area when it is taller than the space the lookup leaves.
		ui.Column().Style(style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Children(main)
		ui.Divider()
		pane := ui.Column().Style(style.Basis(lookupStackHeight(height)), style.Grow(1), style.NoShrink(true), style.MinHeight(0))
		pane.Children(func() { s.lookupPane(width) })
	})
}

func (s *sourceState) lookupPane(width float32) {
	s.lookup.view(width, s.closeLookup)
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

func (s *sourceState) view(v sourceView) {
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
	s.viewCtx = v
	if s.selectRev == nil {
		s.selectRev = ui.NewSignal(0)
	}
	s.wordEls = make([]ui.Element, len(s.tokens))
	s.wordBounds = make([]ui.Rect, len(s.tokens))
	s.hitBlocks = nil

	textColor := sourceTextColor()
	ui.Column().Style(style.MinWidth(0)).Children(func() {
		if v.markdown {
			s.renderMarkdownSource(v)
			return
		}
		paragraph := ui.RichText(func() {
			for i, token := range s.tokens {
				if !token.Word || !v.interactive {
					label := ui.Text(token.Text).Style(style.TextColor(textColor))
					if v.interactive {
						index := i
						label.Style(style.Dynamic(func() style.Attr {
							if s.selectRev != nil {
								_ = s.selectRev.Get()
							}
							if s.sourceGapSelected(index) {
								return style.Of(style.Underline(true), style.DecorationColor(colorToken("Accent")))
							}
							return style.Attr{}
						}))
					}
					continue
				}
				label := ui.Text(token.Text)
				s.highlightSourceWord(label, i, textColor)
				s.observeSourceToken(label, i)
			}
		}).Style(style.FontSize(metric("Type/Reading")), style.TextColor(textColor), style.MinWidth(0)).Selectable()
		if v.interactive {
			paragraph.OnPointer(s.sourcePointerEvent)
			hit := sourceHitBlock{
				el:     paragraph,
				attrs:  style.Of(style.Font(ui.Untrack(func() string { return ui.Current().Theme().Font })), style.FontSize(metric("Type/Reading"))),
				tokens: map[int][2]int{},
			}
			var plain strings.Builder
			pos := 0
			for i, token := range s.tokens {
				start := pos
				plain.WriteString(token.Text)
				pos += utf8.RuneCountInString(token.Text)
				if token.Word {
					hit.tokens[i] = [2]int{start, pos}
				}
			}
			hit.text = plain.String()
			s.hitBlocks = append(s.hitBlocks, hit)
		}
	})
}

// sourceTextColor sets the source text apart from the primary translation
// with a lighter, still readable ink instead of a heading label.
func sourceTextColor() style.Color {
	return colorToken("Secondary")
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
