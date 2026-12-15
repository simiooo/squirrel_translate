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

func (s *sourceState) observeSourceToken(label ui.Element, index int) {
	if label.Hovered() {
		s.hoverToken = index
		if x, y, over := label.PointerPosition(); over {
			bounds := label.Bounds()
			s.pointerX = bounds.X + x
			s.pointerY = bounds.Y + y
			s.pointerValid = true
		}
	}
	if button, ok := label.PressedButton(); ok && button == 0 {
		s.pressedToken = index
		x, y, _ := label.PointerPosition()
		bounds := label.Bounds()
		s.pointerX = bounds.X + x
		s.pointerY = bounds.Y + y
		s.pointerValid = true
	}
	if index >= 0 && index < len(s.wordBounds) {
		s.wordBounds[index] = label.Bounds()
	}
}

func (s *sourceState) clickSourceToken(c *ui.Context, index int) {
	if s.longPressed {
		return
	}
	s.toggleSourceToken(c, index)
}

func (s *sourceState) toggleSourceToken(c *ui.Context, index int) {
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
		s.scheduleSourceLookup(c)
	}
	c.Invalidate()
}

func (s *sourceState) scheduleSourceLookup(c *ui.Context) {
	s.pendingLookup = true
	s.lookupAt = c.Now().Add(sourceLookupDebounce)
	c.After(sourceLookupDebounce)
}

// updateSourceSelection advances long-press and drag selection state from the
// pointer state collected while the source tokens were built. Selection
// changes during a drag are throttled and lookup requests are debounced, so
// sweeping across a long sentence never starts one request per word.
func (s *sourceState) updateSourceSelection(c *ui.Context, v sourceView) {
	now := c.Now()
	switch {
	case s.pressedToken >= 0:
		if !s.pressing {
			s.pressing = true
			s.pressToken = s.pressedToken
			s.pressStart = now
			s.longPressed = false
			s.dragging = false
			c.After(sourceLongPressDelay)
		} else if !s.longPressed {
			elapsed := now.Sub(s.pressStart)
			if elapsed >= sourceLongPressDelay {
				s.longPressed = true
				s.dragging = true
				s.dragAnchor = s.pressToken
				s.dragEnd = s.pressToken
				if target := s.sourceWordAtPointer(); target >= 0 {
					s.dragEnd = target
				}
				s.selectSourceRange(s.dragAnchor, s.dragEnd)
				s.lastDrag = now
				c.Invalidate()
			} else {
				c.After(sourceLongPressDelay - elapsed)
			}
		} else if s.dragging {
			if target := s.sourceWordAtPointer(); target >= 0 && target != s.dragEnd {
				elapsed := now.Sub(s.lastDrag)
				if elapsed >= sourceDragThrottle {
					s.dragEnd = target
					s.selectSourceRange(s.dragAnchor, s.dragEnd)
					s.lastDrag = now
					c.Invalidate()
				} else {
					c.After(sourceDragThrottle - elapsed)
				}
			}
		}
	case s.pressing:
		if s.longPressed {
			if s.dragging {
				if target := s.sourceWordAtPointer(); target >= 0 {
					s.dragEnd = target
				}
				s.selectSourceRange(s.dragAnchor, s.dragEnd)
			}
			if len(s.selected) > 0 {
				s.scheduleSourceLookup(c)
			} else {
				s.closeLookup()
			}
		}
		s.pressing = false
		s.longPressed = false
		s.dragging = false
		s.pressStart = time.Time{}
		c.Invalidate()
	}
	if s.pendingLookup {
		if !now.Before(s.lookupAt) {
			s.pendingLookup = false
			s.startSourceLookup(v)
			c.Invalidate()
		} else {
			c.After(s.lookupAt.Sub(now))
		}
	}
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
}

func (s *sourceState) sourceWordAtPointer() int {
	if !s.pointerValid {
		return -1
	}
	for i, token := range s.tokens {
		if !token.Word || i >= len(s.wordBounds) {
			continue
		}
		bounds := s.wordBounds[i]
		if bounds.W <= 0 || bounds.H <= 0 {
			continue
		}
		if s.pointerX >= bounds.X && s.pointerX <= bounds.X+bounds.W &&
			s.pointerY >= bounds.Y && s.pointerY <= bounds.Y+bounds.H {
			return i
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
