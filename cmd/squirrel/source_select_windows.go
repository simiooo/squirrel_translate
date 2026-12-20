//go:build windows

package main

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

const (
	sourceLongPressDelay = 350 * time.Millisecond
	sourceDragThrottle   = 40 * time.Millisecond
	sourceLookupDebounce = 220 * time.Millisecond
)

// observeSourceToken wires a source word's pointer interaction. Hover styling
// is handled by the element's style states; the handlers only track selection.
func (s *sourceState) observeSourceToken(label ui.Element, index int) {
	if index < 0 {
		return
	}
	if index >= len(s.wordEls) {
		next := make([]ui.Element, len(s.tokens))
		copy(next, s.wordEls)
		s.wordEls = next
	}
	if index < len(s.wordEls) {
		s.wordEls[index] = label
	}
	if index < len(s.wordBounds) {
		s.wordBounds[index] = label.Bounds()
	}
	label.OnClick(func() {
		s.clickSourceToken(index)
	})
}

// sourcePointerEvent receives pointer events from the paragraph holding all
// source words, since rich-text runs take clicks but not per-run pointer events.
func (s *sourceState) sourcePointerEvent(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 {
			s.pointerX, s.pointerY, s.pointerValid = ev.Window.X, ev.Window.Y, true
			if target := s.sourceWordAtPointer(); target >= 0 {
				s.sourcePointerDown(target, ev.Window)
			}
		}
	case ui.PointerMove:
		s.pointerX, s.pointerY, s.pointerValid = ev.Window.X, ev.Window.Y, true
		if s.pressing {
			s.sourcePointerMove(ev.Window)
		}
	case ui.PointerRelease:
		s.pointerX, s.pointerY, s.pointerValid = ev.Window.X, ev.Window.Y, true
		if s.pressing {
			s.sourcePointerUp(ev.Window)
		}
	case ui.PointerCancel:
		if s.pressing {
			s.sourcePointerCancel()
		}
	}
}

func (s *sourceState) sourcePointerDown(index int, p ui.Point) {
	s.pointerX, s.pointerY, s.pointerValid = p.X, p.Y, true
	s.pressedToken = index
	s.pressToken = index
	s.pressing = true
	s.longPressed = false
	s.dragging = false
	s.suppressClick = false
	s.pressStart = ui.Current().Now()
	ui.Current().After(sourceLongPressDelay, func() {
		if !s.pressing || s.pressToken != index || s.longPressed {
			return
		}
		s.longPressed = true
		s.dragging = true
		s.dragAnchor = index
		s.dragEnd = index
		if target := s.sourceWordAtPointer(); target >= 0 {
			s.dragEnd = target
		}
		s.selectSourceRange(s.dragAnchor, s.dragEnd)
		s.lastDrag = ui.Current().Now()
		s.bumpSelection()
	})
}

func (s *sourceState) sourcePointerMove(p ui.Point) {
	s.pointerX, s.pointerY, s.pointerValid = p.X, p.Y, true
	if !s.dragging {
		return
	}
	target := s.sourceWordAtPointer()
	if target < 0 || target == s.dragEnd {
		return
	}
	if ui.Current().Now().Sub(s.lastDrag) >= sourceDragThrottle {
		s.dragEnd = target
		s.selectSourceRange(s.dragAnchor, s.dragEnd)
		s.lastDrag = ui.Current().Now()
		s.bumpSelection()
	}
}

func (s *sourceState) sourcePointerUp(p ui.Point) {
	s.pointerX, s.pointerY, s.pointerValid = p.X, p.Y, true
	wasLong := s.longPressed
	if wasLong {
		if target := s.sourceWordAtPointer(); target >= 0 {
			s.dragEnd = target
		}
		s.selectSourceRange(s.dragAnchor, s.dragEnd)
		s.suppressClick = true
		if len(s.selected) > 0 {
			s.scheduleSourceLookup()
		} else {
			s.closeLookup()
		}
	}
	s.pressing = false
	s.longPressed = false
	s.dragging = false
	s.pressStart = time.Time{}
	s.requestBump()
}

func (s *sourceState) sourcePointerCancel() {
	s.pressing = false
	s.longPressed = false
	s.dragging = false
	s.pressStart = time.Time{}
	s.requestBump()
}

func (s *sourceState) clickSourceToken(index int) {
	if s.longPressed || s.suppressClick {
		s.suppressClick = false
		return
	}
	s.toggleSourceToken(index)
}

func (s *sourceState) toggleSourceToken(index int) {
	if index < 0 || index >= len(s.tokens) || !s.tokens[index].Word {
		return
	}
	if s.selected == nil {
		s.selected = map[int]bool{}
	}
	if s.selected[index] {
		delete(s.selected, index)
	} else {
		s.selected[index] = true
	}
	if len(s.selected) == 0 {
		s.closeLookup()
	} else {
		s.scheduleSourceLookup()
	}
	s.bumpSelection()
	s.requestBump()
}

func (s *sourceState) scheduleSourceLookup() {
	s.pendingLookup = true
	s.lookupAt = ui.Current().Now().Add(sourceLookupDebounce)
	ui.Current().After(sourceLookupDebounce, func() {
		if !s.pendingLookup {
			return
		}
		s.pendingLookup = false
		s.startSourceLookup(s.viewCtx)
		s.requestBump()
	})
}

func (s *sourceState) selectSourceRange(anchor, end int) {
	if anchor > end {
		anchor, end = end, anchor
	}
	anchor = max(0, min(anchor, len(s.tokens)-1))
	end = max(0, min(end, len(s.tokens)-1))
	s.selected = map[int]bool{}
	for i := anchor; i <= end; i++ {
		if s.tokens[i].Word {
			s.selected[i] = true
		}
	}
	s.bumpSelection()
}

func (s *sourceState) bumpSelection() {
	if s != nil && s.selectRev != nil {
		s.selectRev.Update(func(n int) int { return n + 1 })
	}
}

func (s *sourceState) sourceWordAtPointer() int {
	if !s.pointerValid {
		return -1
	}
	for _, block := range s.hitBlocks {
		if !block.el.Valid() {
			continue
		}
		bounds := block.el.Bounds()
		if bounds.W <= 0 || bounds.H <= 0 {
			continue
		}
		layout := ui.ShapeText(block.text, block.attrs, bounds.W)
		for i, span := range block.tokens {
			if i < 0 || i >= len(s.tokens) || !s.tokens[i].Word {
				continue
			}
			for _, rect := range layout.Selection(span[0], span[1]) {
				x, y := bounds.X+rect.X, bounds.Y+rect.Y
				if s.pointerX >= x && s.pointerX <= x+rect.W && s.pointerY >= y && s.pointerY <= y+rect.H {
					return i
				}
			}
		}
	}
	return -1
}

// sourceGapSelected reports whether a separator token sits between two
// selected words. Such a gap takes part in the selection so the underline
// stays continuous across a multi-word phrase.
func (s *sourceState) sourceGapSelected(index int) bool {
	if index < 0 || index >= len(s.tokens) || s.tokens[index].Word {
		return false
	}
	if strings.ContainsAny(s.tokens[index].Text, "\r\n") {
		return false
	}
	left, right := -1, -1
	for i := index - 1; i >= 0; i-- {
		if s.tokens[i].Word {
			left = i
			break
		}
	}
	for i := index + 1; i < len(s.tokens); i++ {
		if s.tokens[i].Word {
			right = i
			break
		}
	}
	return left >= 0 && right >= 0 && s.selected[left] && s.selected[right]
}

func (s *sourceState) sourceSelection() (string, int, int, bool) {
	if len(s.selected) == 0 {
		return "", 0, 0, false
	}
	var words []string
	start, end := -1, -1
	for i, token := range s.tokens {
		if !s.selected[i] || !token.Word {
			continue
		}
		if start < 0 {
			start = token.Start
		}
		end = token.End
		words = append(words, token.Text)
	}
	if len(words) == 0 {
		return "", 0, 0, false
	}
	var text strings.Builder
	for i, word := range words {
		if i > 0 && sourceWordsNeedSpace(words[i-1], word) {
			text.WriteByte(' ')
		}
		text.WriteString(word)
	}
	return text.String(), start, end, true
}

func (s *sourceState) startSourceLookup(v sourceView) {
	word, start, end, ok := s.sourceSelection()
	if !ok {
		s.closeLookup()
		return
	}
	s.open = true
	s.lookup.bumpFn = s.requestBump
	s.lookup.start(v.app, v.window, word, lookupContextSpan(v.text, start, end, v.reference), v.target, v.locale, v.source, v.demo, v.bounds)
}

func sourceWordsNeedSpace(a, b string) bool {
	left, _ := utf8.DecodeLastRuneInString(a)
	right, _ := utf8.DecodeRuneInString(b)
	if left == utf8.RuneError || right == utf8.RuneError {
		return true
	}
	cjk := func(r rune) bool {
		return unicode.Is(unicode.Han, r) ||
			unicode.Is(unicode.Hiragana, r) ||
			unicode.Is(unicode.Katakana, r) ||
			unicode.Is(unicode.Hangul, r)
	}
	return !(cjk(left) && cjk(right))
}

func lookupContextSpan(source string, start, end int, reference string) string {
	context := contextWindow(source, start, end, 400)
	if strings.TrimSpace(reference) == "" {
		return context
	}
	return "Source context:\n" + context + "\n\nReference translation:\n" + limitText(strings.TrimSpace(reference), 2000)
}
