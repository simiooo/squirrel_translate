//go:build windows

package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
	"github.com/simiooo/squirrel_translate/internal/native"
	"github.com/simiooo/squirrel_translate/internal/store"
)

type translation struct {
	app                                        *application
	id                                         uint64
	window                                     *mygo.Window
	selection                                  core.Selection
	modeChoice, mode, targetChoice, target     string
	dictionary                                 *core.Dictionary
	sourceText                                 string
	sourceComplete                             bool
	text, reasoning, err, notice, note         string
	pinned, closed, done, includeContext, demo bool
	answerStarted                              bool
	saveFailed                                 bool
	embedded                                   bool
	dragging                                   bool
	accentColor                                ui.Color
	availableWidth                             float32
	copiedUntil                                time.Time
	focusOrigin                                uintptr
	activated                                  bool
	generation                                 uint64
	cancel                                     context.CancelFunc
	body                                       ui.ListState
	md                                         markdown.Options
	loading                                    thoughtLine
	sourceHover                                sourceState
	unsub                                      []func()
	geomMu                                     sync.RWMutex
	viewW, viewH                               float32
}

func (a *application) openTranslation(sel core.Selection, mode, target string) *translation {
	// Every selection entry point funnels through here. Never create the
	// floating window when the captured range contains no readable text.
	if !core.HasText(sel.Text) {
		return nil
	}
	return a.newTranslation(sel, mode, target, true)
}
func (a *application) newTranslation(sel core.Selection, mode, target string, start bool) *translation {
	a.closeToolbar()
	// A new selection replaces only transient sessions. Pinned windows own
	// their selection snapshot and remain independent of later captures.
	for _, s := range a.sessions {
		if !s.pinned {
			s.window.Close()
		}
	}
	a.next++
	s := &translation{app: a, id: a.next, selection: sel, modeChoice: mode, targetChoice: target, includeContext: a.cfg.IncludeContext, demo: a.demo, focusOrigin: native.Foreground(), cancel: func() {}}
	s.md.ShareSelection = true
	s.md.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
	work, scale := native.WorkArea(sel.Bounds.X, sel.Bounds.Y)
	maxH := min(720, int(float64(work.Height)/scale*.8))
	maxW := min(640, int(float64(work.Width)/scale*.95))
	height := 340
	if core.ResolveMode(sel.Text, mode) == "sentence" {
		height = 260 + min(240, len([]rune(sel.Text))/120*24)
	}
	s.window = mygo.NewWindow(mygo.WindowOptions{Title: tr("翻译") + " · " + productName(), Panel: true, Hidden: true, Frameless: true, Width: min(520, maxW), Height: min(height, maxH), MaxWidth: maxW, MaxHeight: maxH, MinWidth: min(360, maxW), MinHeight: min(260, maxH), Content: ui.View(s.view)})
	_ = s.window.SetIcon(appIconPNG)
	hwnd := s.window.NativeHandle()
	native.ConfigurePopupDrag(hwnd, native.PopupDragOptions{
		AllowDrag: s.allowWindowDrag,
		Resizable: true,
		OnDragState: func(dragging bool) {
			if s.closed {
				return
			}
			s.dragging = dragging
			if s.window != nil {
				h := s.window.NativeHandle()
				if dragging {
					c := s.accentColor
					if c.A == 0 {
						c = activeColor("Border")
					}
					native.SetBorderColor(h, c.R, c.G, c.B)
				} else {
					native.ResetBorderColor(h)
				}
				s.window.Invalidate()
			}
		},
		OnBoundsChanged: func(r core.Rect) {
			if s.closed {
				return
			}
			a.savePopupBounds("translation", r)
		},
	})
	a.sessions[s.id] = s
	s.unsub = append(s.unsub,
		s.window.OnFocus(func() { s.activated = true }),
		s.window.OnClosed(func() {
			if s.closed {
				return
			}
			s.closed = true
			a.stopSpeech(s)
			cancel := s.cancel
			s.cancel = func() {}
			if cancel != nil {
				cancel()
			}
			if s.window != nil {
				native.DetachPopupDrag(s.window.NativeHandle())
			}
			for _, off := range s.unsub {
				if off != nil {
					off()
				}
			}
			s.unsub = nil
			delete(a.sessions, s.id)
			s.text = ""
			s.reasoning = ""
			s.loading = thoughtLine{}
			s.sourceHover.release()
			s.dictionary = nil
			s.selection = core.Selection{}
			s.md = markdown.Options{}
			s.dragging = false
			s.window = nil
		}),
	)
	if a.cfg.RememberPopupPosition && a.windowState.TranslationPopup != nil {
		native.PlaceRemembered(hwnd, *a.windowState.TranslationPopup, a.openPopupBounds(hwnd))
	} else {
		native.Place(hwnd, sel.Bounds, min(520, maxW), min(height, maxH))
		if placed, ok := native.WindowBounds(hwnd); ok {
			if occ := a.openPopupBounds(hwnd); len(occ) > 0 {
				native.PlaceRemembered(hwnd, placed, occ)
			}
		}
	}
	// Keep the source active while reading; ordinary clicks may still activate
	// this window, so do not apply the toolbar's WS_EX_NOACTIVATE style.
	s.window.ShowInactive()
	if start {
		s.run()
	}
	return s
}

func (s *translation) allowWindowDrag(dipX, dipY float32) bool {
	if s.sourceHover.open {
		return false
	}
	s.geomMu.RLock()
	vw, vh := s.viewW, s.viewH
	s.geomMu.RUnlock()
	// Keep header bar (has its own immediate DragWindow + controls), footer bar,
	// and right scrollbar track outside the long-press drag zone.
	if dipY < 50 || (vh > 100 && dipY > vh-50) {
		return false
	}
	if vw > 24 && dipX >= vw-14 {
		return false
	}
	return true
}

func (s *translation) closeOnFocusChange(foreground uintptr) {
	if s.closed || s.pinned || s.dragging {
		return
	}
	if native.Related(foreground, s.window.NativeHandle()) {
		s.activated = true
		return
	}
	// Before the first activation, the original foreground window is expected
	// to keep focus. Afterwards, returning to it is a real focus loss.
	if !s.activated && foreground != 0 && foreground == s.focusOrigin {
		return
	}
	s.window.Close()
}

func (a *application) openStored(entry core.Entry) *translation {
	x, y := native.Cursor()
	s := a.newTranslation(core.Selection{Text: entry.Word, Context: entry.Context, Locale: native.Locale(), Source: entry.Source, Bounds: core.Rect{X: x, Y: y}}, core.ModeLabel(entry.LexicalKind()), entry.TargetLanguage, false)
	s.mode = entry.LexicalKind()
	s.target = entry.TargetLanguage
	s.done = true
	s.dictionary = &entry.Definition
	s.note = entry.Note
	s.demo = strings.HasPrefix(entry.Source, "本地演示")
	s.window.Invalidate()
	return s
}
func (s *translation) run() {
	if s.closed {
		return
	}
	if s.app != nil {
		s.app.stopSpeech(s)
	}
	s.sourceHover.closeLookup()
	s.cancel()
	s.generation++
	generation := s.generation
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.done = false
	s.err = ""
	s.notice = ""
	s.saveFailed = false
	s.text = ""
	s.reasoning = ""
	s.answerStarted = false
	s.loading = thoughtLine{}
	s.dictionary = nil
	s.sourceText = ""
	s.sourceComplete = false
	s.body = ui.ListState{}
	if core.HasImage(s.selection) {
		s.mode = "image"
		s.target = s.targetChoice
		if s.target == "" {
			s.target = "自动"
		}
	} else {
		s.mode = core.ResolveMode(s.selection.Text, s.modeChoice)
		s.target = core.Target(s.selection.Text, s.targetChoice, s.app.cfg)
	}
	cfg := s.app.cfg.Clone()
	cfg.IncludeContext = s.includeContext
	req := llm.Request{Selection: s.selection, Mode: s.mode, Target: s.target, Config: cfg, Key: s.app.currentKey(cfg), Demo: s.demo}
	w := s.window
	go func() {
		updates := &streamUpdates{interval: thoughtRefresh, cancel: cancel, emit: func(e llm.Event) {
			if w == nil || w.IsDestroyed() {
				return
			}
			w.Update(func() {
				if s.closed || generation != s.generation {
					return
				}
				s.applyEvent(e)
			})
		}}
		stop := context.AfterFunc(ctx, updates.close)
		err := llm.Stream(ctx, req, updates.receive)
		updates.close()
		stop()
		if w == nil || w.IsDestroyed() {
			return
		}
		w.Update(func() {
			if s.closed || generation != s.generation {
				return
			}
			s.done = true
			s.finishThinking()
			if s.sourceText != "" {
				s.sourceComplete = true
			}
			if err != nil {
				if ctx.Err() != nil {
					s.notice = tr("已停止，保留已生成内容")
				} else {
					s.err = err.Error()
				}
			}
		})
	}()
}

// The first answer delta ends thinking, even when a dictionary is still
// waiting for its first complete sense. Late reasoning cannot reopen it.
func (s *translation) applyEvent(e llm.Event) {
	switch e.Kind {
	case "answer_start":
		s.finishThinking()
	case "text":
		s.finishThinking()
		s.text += e.Text
	case "source":
		s.sourceText += e.Text
	case "source_end":
		s.sourceComplete = true
	case "dictionary":
		s.finishThinking()
		s.dictionary = e.Dictionary
	case "reasoning":
		if s.answerStarted || s.done {
			return
		}
		if len(s.reasoning)+len(e.Text) <= 1024*1024 {
			s.reasoning += e.Text
		} else {
			s.cancel()
		}
	}
}

func (s *translation) finishThinking() {
	s.answerStarted = true
	s.reasoning = ""
	s.loading = thoughtLine{}
}

func (s *translation) view(c *ui.Context) {
	t := minimalTheme(c)
	s.accentColor = colorToken(c, "Secondary")
	space := uiSpacing.Translation
	vw, vh := c.Size()
	s.geomMu.Lock()
	s.viewW, s.viewH = vw, vh
	s.geomMu.Unlock()
	s.md.Theme = &markdown.Theme{FontSize: metric("Type/Reading"), LineHeight: space.BodyLineHeight, BlockSpacing: space.ParagraphGap / 16, ItemSpacing: space.ListItemGap / 16}
	root := ui.Column(c).Fill().MinHeight(0).Radius(metric("Radius/Window")).Background(t.Surface).Clip()
	if s.embedded {
		root.Background(ui.Transparent) // Let the workspace card provide the tinted canvas.
	}
	if s.sourceHover.open && c.Shortcut(0, ui.KeyEscape) {
		s.sourceHover.closeLookup()
		return
	}
	root.Children(func() {
		if !s.embedded {
			ui.Row(c).Padding(space.HeaderTop, space.InsetX, space.HeaderBottom).Gap(space.HeaderGap).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr("翻译")).FontSize(metric("Type/Reading")).Bold().DragWindow()
				if iconButton(c, "refresh", tr("重新翻译")).Clicked() {
					s.run()
				}
				ui.Box(c).Grow(1).Height(uiSpacing.Controls.IconButtonSize).DragWindow()
				language := s.targetChoice
				if language == "自动" && s.target != "" {
					language = s.target
				}
				if plainSelect(c, &s.targetChoice, core.Languages, language).Label(tr("目标语言")).Tooltip(tr("目标语言")).Changed() {
					s.run()
				}
				if pinToggle(c, &s.pinned).Changed() {
					s.window.SetAlwaysOnTop(s.pinned)
				}
				if iconButton(c, "close", tr("关闭")).Clicked() {
					s.window.Close()
				}
			})
		}
		inset := space.InsetX
		contentY := space.ContentY
		headerHeight := float32(0)
		footerBottom := space.FooterY
		if s.embedded {
			inset = space.InsetX
			contentY = workspaceContentTop()
			footerBottom = workspaceFooterBottom()
		} else {
			headerHeight = space.HeaderTop + uiSpacing.Controls.IconButtonSize + space.HeaderBottom
		}
		footerHeight := space.FooterY + uiSpacing.Controls.IconButtonSize + footerBottom
		contentHeight := vh - headerHeight - footerHeight
		s.sourceHover.content(c, vw, contentHeight, func() {
			listTop := contentY
			source := s.selection.Text
			sourceInteractive := true
			if core.HasImage(s.selection) {
				source = s.sourceText
				sourceInteractive = s.sourceComplete
			}
			showSource := s.mode == "sentence" || s.mode == "image"
			if showSource && strings.TrimSpace(source) != "" {
				sourceMax := min(200, max(24, vh*0.28))
				s.sourceArea(c, inset, contentY, sourceMax, source, sourceInteractive)
				listTop = space.ContentY
			}
			ui.List(c, &s.body, 1, func(i int) {
				if !s.done && !s.answerStarted {
					contentWidth := max(1, vw-2*inset)
					if s.embedded && s.availableWidth > 0 {
						contentWidth = max(1, s.availableWidth-2*inset)
					}
					s.loading.view(c, s.reasoning, tr("翻译中"), contentWidth)
				}
				s.result(c)
				if s.err != "" {
					failure(c, s.err)
				}
			}).Grow(1).MinHeight(space.BodyMinHeight).Padding(listTop, inset).
				PaddingRight(inset + metric("Space/8"))
			if s.notice != "" {
				ui.Text(c, s.notice).FontSize(metric("Type/Body")).Padding(space.FooterY, inset).MaxHeight(metric("Layout/NoticeMaxHeight")).TextColor(statusColor(c, s.notice))
			}
		})
		ui.Row(c).Padding(space.FooterY, inset, footerBottom).Gap(space.ActionGap).AlignItems(ui.Center).Children(func() {
			if s.err != "" {
				if iconButton(c, "settings", tr("模型设置")).Clicked() && s.app != nil {
					s.app.tab = 2
					s.app.settingsTab = 0
					s.app.resetModelSettings()
					s.app.window.Show()
				}
				ui.Spacer(c)
				if primaryIconButton(c, "refresh", tr("重试")).Clicked() {
					s.run()
				}
				return
			}
			if core.IsLexical(s.mode) || (s.mode == "image" && s.dictionary != nil) {
				label, hint := s.collectionLabel()
				icon := "star"
				if label == tr("已收藏") {
					icon = "star-filled"
				}
				if iconButton(c, icon, tr("加入词汇表")).Tooltip(label + " · " + hint).Disabled(!s.done).Clicked() {
					s.saveWord()
				}
			}
			if !s.done {
				if iconButton(c, "stop", tr("停止")).Clicked() {
					s.cancel()
					s.finishThinking()
				}
			}
			ui.Spacer(c)
			if !core.HasImage(s.selection) {
				if iconSelect(c, &s.modeChoice, core.Modes, "translate", tr("翻译类别"), tr("纠正单词、短语或句子识别")).Changed() {
					s.run()
				}
			}
			copyLabel, copyIcon := tr("复制"), "copy"
			if c.Now().Before(s.copiedUntil) {
				copyLabel, copyIcon = tr("已复制"), "check"
				c.After(s.copiedUntil.Sub(c.Now()))
			}
			if iconButton(c, copyIcon, tr("复制")).Tooltip(copyLabel).Disabled(s.text == "" && s.dictionary == nil).Clicked() {
				mygo.Clipboard.WriteText(s.copyText())
				s.copiedUntil = c.Now().Add(2 * time.Second)
			}
		})
	})
}
func (s *translation) result(c *ui.Context) {
	if s.dictionary != nil {
		viewDictionary(c, s.dictionary, func(word, language string) {
			if s.app != nil {
				s.app.speechButton(c, s, word, language, s.window, func(message string) { s.notice = message }, metric("Type/Word"))
			}
		})
		if s.note != "" {
			ui.Text(c, s.note).Label(tr("已有备注")).FontSize(metric("Type/Body")).TextColor(c.Theme().TextMuted).Selectable()
		}
		return
	}
	if s.mode == "sentence" || s.mode == "image" {
		root := ui.Column(c).Selectable().MinWidth(0)
		root.ContextMenu(func(m *ui.Menu) {
			if m.Item(tr("查询选词并收藏…")).Chosen() {
				parts := root.SelectedTexts()
				var text []string
				for _, p := range parts {
					runes := []rune(p.Text)
					start, end := max(0, p.Start), min(len(runes), p.End)
					if start < end {
						text = append(text, string(runes[start:end]))
					}
				}
				word := strings.TrimSpace(strings.Join(text, " "))
				if core.HasText(word) {
					s.lookupWord(word)
				}
			}
			m.Separator()
			m.EditItems()
		})
		root.Children(func() {
			if s.text == "" {
				return
			} else if s.done {
				markdown.View(c, markdownWithLineBreaks(s.text), &s.md)
			} else {
				markdown.Stream(c, markdownWithLineBreaks(s.text), &s.md)
			}
		})
		return
	}
	if !s.done && s.answerStarted {
		thinkingStatus(c, tr("正在生成释义"))
	}
}

// markdownWithLineBreaks turns single line endings outside code blocks into
// Markdown hard breaks, so plain model output keeps its paragraph line
// structure instead of joining lines into one paragraph.
func markdownWithLineBreaks(src string) string {
	if !strings.ContainsAny(src, "\r\n") {
		return src
	}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	lines := strings.Split(src, "\n")
	var b strings.Builder
	b.Grow(len(src) + len(lines)*2)
	var fenceChar byte
	fenceLen := 0
	mathBlock := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fenceChar != 0 {
			b.WriteString(line)
			if n := strings.Count(trimmed, string(fenceChar)); n >= fenceLen && strings.Trim(trimmed, string(fenceChar)) == "" {
				fenceChar, fenceLen = 0, 0
			}
		} else if c, n := markdownFence(trimmed); n > 0 {
			fenceChar, fenceLen = c, n
			b.WriteString(line)
		} else if trimmed == "$$" {
			mathBlock = !mathBlock
			b.WriteString(line)
		} else if !mathBlock && trimmed != "" && i < len(lines)-1 && !strings.HasSuffix(line, "  ") && !strings.HasSuffix(line, "\\") &&
			!strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "\t") {
			b.WriteString(strings.TrimRight(line, " \t"))
			b.WriteString("  ")
		} else {
			b.WriteString(line)
		}
		if i < len(lines)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func markdownFence(trimmed string) (byte, int) {
	if len(trimmed) < 3 || trimmed[0] != '`' && trimmed[0] != '~' {
		return 0, 0
	}
	c := trimmed[0]
	n := 0
	for n < len(trimmed) && trimmed[n] == c {
		n++
	}
	if n < 3 {
		return 0, 0
	}
	return c, n
}

func (s *translation) sourceTarget() string {
	if s.target != "" && s.target != "自动" {
		return s.target
	}
	text := s.selection.Text
	if core.HasImage(s.selection) {
		text = s.sourceText
	}
	cfg := core.DefaultConfig()
	if s.app != nil {
		cfg = s.app.cfg
	}
	return core.Target(text, s.targetChoice, cfg)
}

func (s *translation) sourceArea(c *ui.Context, inset, top, maxHeight float32, source string, interactive bool) {
	if strings.TrimSpace(source) == "" {
		return
	}
	ui.Column(c).Shrink(0).Padding(top, inset, 0, inset).Children(func() {
		ui.Scroll(c).MaxHeight(maxHeight).MinHeight(0).Shrink(0).
			Padding(0, sourceScrollGutter(), 0, 0).Children(func() {
			s.sourceHover.view(c, sourceView{
				app:         s.app,
				window:      s.window,
				text:        source,
				reference:   s.text,
				target:      s.sourceTarget(),
				locale:      s.selection.Locale,
				source:      s.selection.Source,
				bounds:      s.selection.Bounds,
				demo:        s.demo,
				interactive: interactive,
				markdown:    !core.IsLexical(s.mode),
			})
		})
	})
}

func viewDictionary(c *ui.Context, d *core.Dictionary, speak func(word, language string)) {
	t := c.Theme()
	space := uiSpacing.Dictionary
	ui.Column(c).Gap(space.SectionGap).Children(func() {
		ui.Column(c).Gap(space.MetadataGap).Children(func() {
			ui.Row(c).Gap(space.MetadataGap).AlignItems(ui.Center).Children(func() {
				ui.Text(c, d.Word).FontSize(metric("Type/Word")).Bold().Selectable().Shrink(1).MinWidth(0)
				if speak != nil {
					speak(d.Word, d.SourceLanguage)
				}
			})
			if d.Pronunciation != "" {
				ui.Text(c, d.Pronunciation).TextColor(t.TextMuted).Selectable()
			}
			if d.Lemma != "" && d.Lemma != d.Word {
				ui.Text(c, d.Lemma).FontSize(metric("Type/Body")).TextColor(t.TextMuted)
			}
			if len(d.Forms) > 0 {
				ui.Text(c, strings.Join(d.Forms, " · ")).FontSize(metric("Type/Body")).TextColor(t.TextMuted)
			}
		})
		ui.Column(c).Gap(space.SenseGap).Children(func() {
			for _, sense := range d.Senses {
				ui.Column(c).Gap(space.DetailGap).Selectable().Children(func() {
					label := sense.PartOfSpeech
					if sense.InContext {
						label += tr(" · 当前语境")
					}
					ui.Column(c).Gap(space.PairGap).Children(func() {
						ui.Text(c, tr(label)).FontSize(metric("Type/Label")).TextColor(t.TextMuted)
						ui.Text(c, sense.Meaning).FontSize(metric("Type/Reading"))
					})
					if sense.Usage != "" {
						ui.Text(c, sense.Usage).FontSize(metric("Type/Body")).TextColor(t.TextMuted)
					}
					for _, example := range sense.Examples {
						ui.Column(c).Gap(space.PairGap).Children(func() {
							ui.Text(c, example.Text).FontSize(metric("Type/Body"))
							ui.Text(c, example.Translation).FontSize(metric("Type/Caption")).TextColor(t.TextMuted)
						})
					}
				})
			}
		})
		if len(d.Collocations) > 0 {
			ui.Text(c, tr("搭配：")+strings.Join(d.Collocations, " · ")).FontSize(metric("Type/Body"))
		}
	})
}
func (s *translation) lookupWord(word string) {
	if !core.HasText(word) {
		return
	}
	sel := core.Selection{Text: limitText(word, 160), Context: limitText(s.text, 2400), Locale: s.selection.Locale, Source: tr("译文选词"), Bounds: s.selection.Bounds}
	s.app.openTranslation(sel, core.ModeLabel(core.ResolveMode(word, "单词 / 短语")), s.targetChoice)
}

func (s *translation) collectionLabel() (string, string) {
	var entries []core.Entry
	if s.app != nil {
		entries = s.app.entries
	}
	target := s.target
	if s.mode == "image" && s.dictionary != nil && s.app != nil {
		target = core.Target(s.dictionary.Word, s.targetChoice, s.app.cfg)
	}
	return dictionaryCollectionLabel(s.done, s.saveFailed, s.dictionary, target, entries)
}

func dictionaryCollectionLabel(done, saveFailed bool, dictionary *core.Dictionary, target string, entries []core.Entry) (string, string) {
	if !done {
		return tr("生成中"), tr("释义生成完成后可收藏")
	}
	if saveFailed {
		return tr("重试收藏"), tr("上次保存失败，点击重试")
	}
	if dictionary != nil {
		for _, entry := range entries {
			if store.Matches(entry, dictionary.Lemma, dictionary.SourceLanguage, target) {
				return tr("已收藏"), tr("点击更新已收藏的释义")
			}
		}
	}
	return tr("收藏"), tr("加入词汇表")
}

func (s *translation) saveWord() {
	// The button and the action both guard against partial, cancelled or
	// failed generations. Persist first; only then show a successful state.
	if !s.done || (!core.IsLexical(s.mode) && s.mode != "image") {
		return
	}
	defer func() {
		if s.window != nil {
			s.window.Invalidate()
		}
	}()
	s.saveFailed = true
	if s.err != "" || s.dictionary == nil || core.Validate.Struct(s.dictionary) != nil {
		s.notice = tr("释义尚不完整，请重新翻译后收藏")
		return
	}
	source := s.selection.Source
	if s.demo {
		source = "本地演示 · " + source
	}
	contextText := ""
	if s.includeContext {
		contextText = s.selection.Context
	}
	kind, target := s.mode, s.target
	if s.mode == "image" && s.dictionary != nil {
		kind = "phrase"
		if core.Classify(s.dictionary.Word) == "word" {
			kind = "word"
		}
		target = core.Target(s.dictionary.Word, s.targetChoice, s.app.cfg)
	}
	added, e := s.app.store.Save(core.Entry{Kind: kind, SourceLanguage: s.dictionary.SourceLanguage, TargetLanguage: target, Definition: *s.dictionary, Context: contextText, Source: source, Note: s.note})
	if e != nil {
		s.notice = tr("收藏失败：") + e.Error()
		return
	}
	s.saveFailed = false
	entries, listErr := s.app.store.List()
	if listErr != nil {
		s.notice = tr("已保存，但词汇表刷新失败：") + listErr.Error()
		return
	}
	s.app.entries = entries
	if s.app.window != nil {
		s.app.window.Invalidate()
	}
	for _, session := range s.app.sessions {
		if session.window != nil && !session.closed {
			session.window.Invalidate()
		}
	}
	if added {
		s.notice = tr("已加入词汇表")
	} else {
		s.notice = tr("词汇表中的释义已更新")
	}
}
func (s *translation) copyText() string {
	if s.mode == "sentence" || (s.mode == "image" && s.dictionary == nil) {
		return s.text
	}
	return dictionaryCopyText(s.dictionary)
}

func dictionaryCopyText(d *core.Dictionary) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", d.Word, d.Pronunciation)
	for _, sense := range d.Senses {
		fmt.Fprintf(&b, "%s  %s\n", sense.PartOfSpeech, sense.Meaning)
		for _, ex := range sense.Examples {
			fmt.Fprintf(&b, "%s\n%s\n", ex.Text, ex.Translation)
		}
	}
	return b.String()
}
func testModel(cfg core.Config, key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return llm.Stream(ctx, llm.Request{Selection: core.Selection{Text: "Hello, world.", Locale: native.Locale()}, Mode: "sentence", Target: cfg.PrimaryLanguage, Config: cfg, Key: key}, func(llm.Event) {})
}
