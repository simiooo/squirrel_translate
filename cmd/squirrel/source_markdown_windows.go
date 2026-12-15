//go:build windows

package main

import (
	"sort"
	"time"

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
	state *sourceState
	view  sourceView
	words []bool
}

type sourceInlineStyle struct {
	size   float32
	weight int
	italic bool
	strike bool
	link   bool
	color  ui.Color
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

func (s *sourceState) renderMarkdownSource(c *ui.Context, v sourceView, words []bool) {
	s.md.ShareSelection = true
	s.md.WrapCode = true
	s.md.Theme = sourceMarkdownTheme()
	s.md.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
	renderer := &sourceMarkdownRenderer{state: s, view: v, words: words}
	s.md.Block = renderer.block
	ui.Column(c).Selectable().MinWidth(0).Children(func() {
		markdown.View(c, v.text, &s.md)
	})
}

func (r *sourceMarkdownRenderer) block(c *ui.Context, d *parser.Document, i int) bool {
	b := d.Block(i)
	if b.Kind != parser.Paragraph && b.Kind != parser.Heading {
		return false
	}
	style := sourceInlineStyle{
		size:   metric("Type/Reading"),
		weight: 400,
		color:  colorToken(c, "Text"),
	}
	if b.Kind == parser.Heading && b.Level >= 1 && b.Level <= 6 {
		// Same hierarchy as the default Markdown theme, so headings keep
		// their semantic scale while their words stay lookup-enabled.
		sizes := [...]float32{1.6, 1.35, 1.15, 1, .95, .9}
		weights := [...]int{700, 650, 600, 600, 600, 600}
		style.size *= sizes[b.Level-1]
		style.weight = weights[b.Level-1]
	}
	el := ui.RichText(c).FontSize(style.size).FontWeight(style.weight).TextColor(style.color).MinWidth(0)
	if b.Kind == parser.Heading {
		el.Role(ui.RoleHeading).Level(b.Level)
	}
	el.Children(func() {
		inlines := d.Inlines(i)
		r.inlines(c, d, inlines, 0, len(inlines), style)
	})
	return true
}

func (r *sourceMarkdownRenderer) inlines(c *ui.Context, d *parser.Document, in []parser.Inline, start, end int, style sourceInlineStyle) {
	for k := start; k < end && k < len(in); {
		n := in[k]
		switch n.Kind {
		case parser.Text:
			r.textTokens(c, n, style)
		case parser.SoftBreak:
			r.styledText(c, " ", style, false)
		case parser.LineBreak:
			r.styledText(c, "\n", style, false)
		case parser.Code:
			r.styledText(c, n.Text, style, true)
		case parser.Emphasis:
			next := style
			next.italic = true
			r.inlines(c, d, in, k+1, min(n.Next, end), next)
		case parser.Strong:
			next := style
			next.weight = max(next.weight, 600)
			r.inlines(c, d, in, k+1, min(n.Next, end), next)
		case parser.Strikethrough:
			next := style
			next.strike = true
			r.inlines(c, d, in, k+1, min(n.Next, end), next)
		case parser.Link:
			next := style
			next.link = true
			r.inlines(c, d, in, k+1, min(n.Next, end), next)
		case parser.Image:
			start, stop := k+1, min(n.Next, len(in))
			if start < stop {
				if alt := parser.PlainText(in[start:stop]); alt != "" {
					r.styledText(c, alt, style, false)
				}
			}
		case parser.HTML:
			// The default view shows tags literally; source translation is
			// more readable when only its text content is shown.
		default:
			if n.Text != "" {
				r.styledText(c, n.Text, style, false)
			}
		}
		next := n.Next
		if next <= k {
			next = k + 1
		}
		k = min(next, end)
	}
}

func (r *sourceMarkdownRenderer) textTokens(c *ui.Context, in parser.Inline, style sourceInlineStyle) {
	if in.Text == "" {
		return
	}
	raw := r.view.text
	if in.Start < 0 || in.End > len(raw) || in.Start > in.End || raw[in.Start:in.End] != in.Text {
		// Decoded entities or escapes no longer map one-to-one to source
		// offsets; show the decoded text instead of misplacing lookup words.
		r.styledText(c, in.Text, style, false)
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
			r.styledText(c, raw[pos:token.Start], style, false)
		}
		r.token(c, i, token, style)
		pos = token.End
	}
	if pos < in.End {
		r.styledText(c, raw[pos:in.End], style, false)
	}
}

func (r *sourceMarkdownRenderer) token(c *ui.Context, index int, token segment.Token, style sourceInlineStyle) {
	ink := style.color
	if style.link {
		ink = colorToken(c, "Accent")
	}
	label := ui.Text(c, token.Text).FontSize(style.size).FontWeight(style.weight).TextColor(ink)
	if style.italic {
		label.Italic()
	}
	if style.strike {
		label.Strikethrough()
	}
	if style.link {
		label.Underline()
	}
	if !token.Word || !r.view.interactive {
		return
	}
	label.Cursor(ui.CursorPointer)
	if label.Clicked() {
		r.state.toggleWordLookup(r.view, index)
	}
	r.state.highlightSourceWord(c, label, index, ink)
	r.words[index] = true
}

func (r *sourceMarkdownRenderer) styledText(c *ui.Context, text string, style sourceInlineStyle, code bool) {
	if text == "" {
		return
	}
	ink := style.color
	if style.link {
		ink = colorToken(c, "Accent")
	}
	if code {
		ink = colorToken(c, "Text")
	}
	el := ui.Text(c, text).FontSize(style.size).FontWeight(style.weight).TextColor(ink)
	if style.italic {
		el.Italic()
	}
	if style.strike {
		el.Strikethrough()
	}
	if style.link {
		el.Underline()
	}
	if code {
		el.Font("Consolas")
	}
}

// highlightSourceWord paints the hovered or open lookup word with a light
// Meta overlay and the accent ink, so the target is visible even when the
// interface accent itself is neutral.
func (s *sourceState) highlightSourceWord(c *ui.Context, label ui.Element, index int, ink ui.Color) {
	hovered := label.Hovered()
	active := s.open && s.token == index
	if hovered || active {
		ink = colorToken(c, "Accent")
		label.Background(colorToken(c, "Pressed")).Underline()
	}
	animation := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseInOut}
	label.TextColor(label.AnimateColor("word-ink", ink, animation))
}

func (s *sourceState) toggleWordLookup(v sourceView, index int) {
	if index < 0 || index >= len(s.tokens) {
		return
	}
	if s.open && s.token == index {
		s.closeLookup()
		return
	}
	s.open = true
	s.token = index
	token := s.tokens[index]
	s.lookup.start(v.app, v.window, token.Text, lookupContext(v.text, token, v.reference), v.target, v.locale, v.source, v.demo, v.bounds)
}
