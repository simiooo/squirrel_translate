//go:build windows

package main

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/simiooo/squirrel_translate/internal/segment"
)

// sourceMarkdownRenderer keeps word lookup working in Markdown-rendered
// source text. The Markdown view owns block structure (headings, lists,
// quotes, code and tables); this renderer replaces its paragraph/heading
// leaves so each source word can still be hovered and clicked.
type sourceMarkdownRenderer struct {
	state     *sourceState
	view      sourceView
	hitText   strings.Builder
	hitTokens map[int][2]int
	hitRunes  int
}

type sourceInlineStyle struct {
	size   float32
	weight style.Weight
	italic bool
	strike bool
	link   bool
	color  style.Color
}

func (st sourceInlineStyle) attrs() []style.Attr {
	ink := st.color
	if st.link {
		ink = colorToken("Accent")
	}
	attrs := []style.Attr{
		style.FontSize(st.size),
		style.FontWeight(st.weight),
		style.TextColor(ink),
	}
	if st.italic {
		attrs = append(attrs, style.Italic(true))
	}
	if st.strike {
		attrs = append(attrs, style.Strikethrough(true))
	}
	if st.link {
		attrs = append(attrs, style.Underline(true))
	}
	return attrs
}

func sourceMarkdownTheme() *markdown.Theme {
	space := uiSpacing.Translation
	return &markdown.Theme{
		FontSize:     metric("Type/Reading"),
		LineHeight:   space.BodyLineHeight,
		BlockSpacing: space.ParagraphGap / 16,
		ItemSpacing:  space.ListItemGap / 16,
	}
}

func sourceScrollGutter() float32 {
	// The scrollbar track is Scrollbar/Width + 6 DIP wide; leaving 16 DIP
	// keeps a clear gap between the thumb and the text.
	return metric("Scrollbar/Width") + metric("Space/12")
}

func (s *sourceState) renderMarkdownSource(v sourceView) {
	ink := sourceTextColor()
	s.md.ShareSelection = true
	s.md.WrapCode = true
	s.md.Theme = sourceMarkdownTheme()
	s.md.Theme.Text = ink
	s.md.Theme.Strong = ink
	s.md.Theme.Code = ink
	s.md.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
	renderer := &sourceMarkdownRenderer{state: s, view: v}
	s.md.Block = renderer.block
	ui.Column().Selectable().Style(style.MinWidth(0)).Children(func() {
		markdown.View(v.text, &s.md)
	})
}

func (r *sourceMarkdownRenderer) block(d *parser.Document, i int) bool {
	b := d.Block(i)
	if b.Kind != parser.Paragraph && b.Kind != parser.Heading {
		return false
	}
	st := sourceInlineStyle{
		size:   metric("Type/Reading"),
		weight: style.Regular,
		color:  sourceTextColor(),
	}
	if b.Kind == parser.Heading && b.Level >= 1 && b.Level <= 6 {
		// Same hierarchy as the default Markdown theme, so headings keep
		// their semantic scale while their words stay lookup-enabled.
		sizes := [...]float32{1.6, 1.35, 1.15, 1, .95, .9}
		weights := [...]style.Weight{style.Bold, 650, style.Semibold, style.Semibold, style.Semibold, style.Semibold}
		st.size *= sizes[b.Level-1]
		st.weight = weights[b.Level-1]
	}
	r.hitText.Reset()
	r.hitTokens = map[int][2]int{}
	r.hitRunes = 0
	el := ui.RichText(func() {
		inlines := d.Inlines(i)
		r.inlines(d, inlines, 0, len(inlines), st)
	}).Style(style.FontSize(st.size), style.FontWeight(st.weight), style.TextColor(st.color), style.MinWidth(0))
	if r.view.interactive {
		el.OnPointer(r.state.sourcePointerEvent)
		r.state.hitBlocks = append(r.state.hitBlocks, sourceHitBlock{
			el:     el,
			text:   r.hitText.String(),
			attrs:  style.Of(style.Font(ui.Untrack(func() string { return ui.Current().Theme().Font })), style.FontSize(st.size), style.FontWeight(st.weight)),
			tokens: r.hitTokens,
		})
	}
	if b.Kind == parser.Heading {
		el.Role(ui.RoleHeading).Level(b.Level)
	}
	return true
}

func (r *sourceMarkdownRenderer) inlines(d *parser.Document, in []parser.Inline, start, end int, st sourceInlineStyle) {
	for k := start; k < end && k < len(in); {
		n := in[k]
		switch n.Kind {
		case parser.Text:
			r.textTokens(n, st)
		case parser.SoftBreak:
			r.styledText(" ", st, false)
		case parser.LineBreak:
			r.styledText("\n", st, false)
		case parser.Code:
			r.styledText(n.Text, st, true)
		case parser.Emphasis:
			next := st
			next.italic = true
			r.inlines(d, in, k+1, min(n.Next, end), next)
		case parser.Strong:
			next := st
			next.weight = max(next.weight, style.Semibold)
			r.inlines(d, in, k+1, min(n.Next, end), next)
		case parser.Strikethrough:
			next := st
			next.strike = true
			r.inlines(d, in, k+1, min(n.Next, end), next)
		case parser.Link:
			next := st
			next.link = true
			r.inlines(d, in, k+1, min(n.Next, end), next)
		case parser.Image:
			start, stop := k+1, min(n.Next, len(in))
			if start < stop {
				if alt := parser.PlainText(in[start:stop]); alt != "" {
					r.styledText(alt, st, false)
				}
			}
		case parser.HTML:
			// The default view shows tags literally; source translation is
			// more readable when only its text content is shown.
		default:
			if n.Text != "" {
				r.styledText(n.Text, st, false)
			}
		}
		next := n.Next
		if next <= k {
			next = k + 1
		}
		k = min(next, end)
	}
}

func (r *sourceMarkdownRenderer) textTokens(in parser.Inline, st sourceInlineStyle) {
	if in.Text == "" {
		return
	}
	raw := r.view.text
	if in.Start < 0 || in.End > len(raw) || in.Start > in.End || raw[in.Start:in.End] != in.Text {
		// Decoded entities or escapes no longer map one-to-one to source
		// offsets; show the decoded text instead of misplacing lookup words.
		r.styledText(in.Text, st, false)
		return
	}
	tokens := r.state.tokens
	pos := in.Start
	first := sort.Search(len(tokens), func(i int) bool { return tokens[i].Start >= in.Start })
	for i := first; i < len(tokens); i++ {
		token := tokens[i]
		if token.Start >= in.End {
			break
		}
		if token.End > in.End {
			break
		}
		if token.Start > pos {
			r.styledText(raw[pos:token.Start], st, false)
		}
		r.token(i, token, st)
		pos = token.End
	}
	if pos < in.End {
		r.styledText(raw[pos:in.End], st, false)
	}
}

func (r *sourceMarkdownRenderer) token(index int, token segment.Token, st sourceInlineStyle) {
	r.recordHit(token.Text, index, token.Word)
	ink := st.color
	if st.link {
		ink = colorToken("Accent")
	}
	label := ui.Text(token.Text).Style(st.attrs()...)
	if !token.Word || !r.view.interactive {
		if r.view.interactive {
			label.Style(style.Dynamic(func() style.Attr {
				if r.state.selectRev != nil {
					_ = r.state.selectRev.Get()
				}
				if r.state.sourceGapSelected(index) {
					return style.Of(style.Underline(true), style.DecorationColor(colorToken("Accent")))
				}
				return style.Attr{}
			}))
		}
		return
	}
	label.Style(style.Cursor(style.CursorPointer))
	r.state.observeSourceToken(label, index)
	r.state.highlightSourceWord(label, index, ink)
}

func (r *sourceMarkdownRenderer) styledText(text string, st sourceInlineStyle, code bool) {
	if text == "" {
		return
	}
	r.recordHit(text, -1, false)
	el := ui.Text(text).Style(st.attrs()...)
	if code {
		el.Style(style.Font("Consolas"))
	}
}

func (r *sourceMarkdownRenderer) recordHit(text string, index int, word bool) {
	start := r.hitRunes
	r.hitText.WriteString(text)
	r.hitRunes += utf8.RuneCountInString(text)
	if word && index >= 0 {
		r.hitTokens[index] = [2]int{start, r.hitRunes}
	}
}

// highlightSourceWord changes only the hovered or open lookup word's ink and
// underline; it deliberately paints no background so inline text stays clean.
func (s *sourceState) highlightSourceWord(label ui.Element, index int, ink style.Color) {
	label.Style(
		style.TextColor(ink),
		style.Hover(style.TextColor(colorToken("Accent")), style.Underline(true)),
		style.Dynamic(func() style.Attr {
			if s.selectRev != nil {
				_ = s.selectRev.Get()
			}
			if s.selected[index] {
				return style.Of(style.TextColor(colorToken("Accent")), style.Underline(true))
			}
			return style.TextColor(ink)
		}),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseInOut},
			Colors:    true,
		}),
	)
}
