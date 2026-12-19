//go:build windows

package main

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
	"github.com/simiooo/squirrel_translate/internal/native"
)

const screenshotActionSize = 28

const (
	screenshotPopupWidthMin = 480
	screenshotPopupWidthMax = 760
)

// screenshotResult is a frameless floating translation result window designed
// for screenshot translations:
//   - No permanent header or footer chrome; translated text fills the card.
//   - A compact, always-visible top action bar reserves its own layout space,
//     so controls never cover the translation or dictionary text.
//   - Pressing and dragging selects text immediately; holding still for a
//     short moment anywhere outside controls drags the window smoothly.
//   - Closing deterministically cancels the LLM stream, detaches native hooks,
//     destroys the window, and drops the image snapshot to prevent leaks.
type screenshotResult struct {
	app            *application
	id             uint64
	window         *mygo.Window
	selection      core.Selection
	targetChoice   string
	sourceText     string
	sourceComplete bool
	text           string
	dictionary     *core.Dictionary
	reasoning      string
	err            string
	notice         string
	pinned         bool
	closed         bool
	done           bool
	saveFailed     bool
	demo           bool
	answerStarted  bool
	dragging       bool
	nativeBorder   bool
	accentColor    ui.Color
	activated      bool
	openedAt       time.Time
	copiedUntil    time.Time
	generation     uint64
	cancel         context.CancelFunc
	body           ui.ListState
	md             markdown.Options
	loading        thoughtLine
	sourceHover    sourceState
	unsub          []func()

	// Exclusion geometry updated on the UI thread for drag-vs-control hit tests.
	geomMu             sync.RWMutex
	viewWidth          float32
	controlsBounds     ui.Rect
	closeBounds        ui.Rect
	errorActionsBounds ui.Rect
}

func (a *application) openScreenshotTranslation(pngBytes, contextPNG []byte, bounds core.Rect) *screenshotResult {
	return a.openImageTranslation(pngBytes, contextPNG, bounds, "自动", tr("截图翻译"))
}

func (a *application) openImageTranslation(pngBytes, contextPNG []byte, bounds core.Rect, target, source string) *screenshotResult {
	if len(pngBytes) == 0 {
		return nil
	}
	if target == "" {
		target = "自动"
	}
	a.closeToolbar()
	// Replace only unpinned screenshot result windows; pinned ones retain
	// their own immutable image snapshot independently.
	for _, s := range a.imageSessions {
		if !s.pinned {
			s.close()
		}
	}
	a.next++
	sel := core.Selection{
		ImagePNG:        pngBytes,
		ContextImagePNG: contextPNG,
		Locale:          native.Locale(),
		Source:          source,
		Bounds:          bounds,
	}
	s := &screenshotResult{
		app:          a,
		id:           a.next,
		selection:    sel,
		targetChoice: target,
		demo:         a.demo,
		openedAt:     time.Now(),
		cancel:       func() {},
	}
	s.md.ShareSelection = true
	s.md.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}

	work, scale := native.WorkArea(bounds.X, bounds.Y)
	width, height, maxW, maxH := screenshotPopupSize(work, scale, bounds)

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     source + " · " + productName(),
		Panel:     true,
		Hidden:    true,
		Frameless: true,
		Width:     width,
		Height:    height,
		MaxWidth:  maxW,
		MaxHeight: maxH,
		MinWidth:  min(260, maxW),
		MinHeight: min(140, maxH),
		Content:   ui.View(s.view),
	})
	_ = w.SetIcon(appIconPNG)
	s.window = w
	if a.imageSessions == nil {
		a.imageSessions = map[uint64]*screenshotResult{}
	}
	a.imageSessions[s.id] = s

	hwnd := w.NativeHandle()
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
					s.nativeBorder = native.SetBorderColor(h, c.R, c.G, c.B)
				} else {
					native.ResetBorderColor(h)
					s.nativeBorder = false
				}
				s.window.Invalidate()
			}
		},
	})
	s.unsub = append(s.unsub,
		w.OnFocus(func() { s.activated = true }),
		w.OnClosed(s.release),
	)
	native.PlaceCentered(hwnd, bounds, width, height)
	if placed, ok := native.WindowBounds(hwnd); ok {
		if occ := a.openPopupBounds(hwnd); len(occ) > 0 {
			native.PlaceRemembered(hwnd, placed, occ)
		}
	}
	w.Show()
	w.Focus()
	s.activated = true
	s.run()
	return s
}

func screenshotPopupSize(work core.Rect, scale float64, bounds core.Rect) (width, height, maxW, maxH int) {
	maxH = min(680, int(float64(work.Height)/scale*0.8))
	maxW = min(screenshotPopupWidthMax, int(float64(work.Width)/scale*0.92))
	width = min(max(screenshotPopupWidthMin, int(float64(bounds.Width)/scale)), maxW)
	height = min(max(200, min(320, int(float64(bounds.Height)/scale)+96)), maxH)
	return width, height, maxW, maxH
}

func (s *screenshotResult) allowWindowDrag(dipX, dipY float32) bool {
	if s.sourceHover.open {
		return false
	}
	s.geomMu.RLock()
	defer s.geomMu.RUnlock()
	if rectContains(s.controlsBounds, dipX, dipY) || rectContains(s.closeBounds, dipX, dipY) {
		return false
	}
	if rectContains(s.errorActionsBounds, dipX, dipY) {
		return false
	}
	// Reserve the right scrollbar track so dragging the scrollbar stays native.
	if s.viewWidth > 24 && dipX >= s.viewWidth-14 {
		return false
	}
	return true
}

func rectContains(r ui.Rect, x, y float32) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

func (s *screenshotResult) closeOnFocusChange(foreground uintptr) {
	if s.closed || s.pinned || s.dragging {
		return
	}
	if time.Since(s.openedAt) < 250*time.Millisecond {
		return
	}
	if s.window == nil || native.Related(foreground, s.window.NativeHandle()) {
		s.activated = true
		return
	}
	s.close()
}

func (s *screenshotResult) close() {
	if s.closed {
		return
	}
	w := s.window
	s.release()
	if w != nil && !w.IsDestroyed() {
		w.Destroy()
	}
}

// release cancels in-flight requests, removes Win32 subclasses, unsubscribes
// window events, and zeroes image/text buffers so closed windows release all
// managed and native resources promptly.
func (s *screenshotResult) release() {
	if s.closed {
		return
	}
	s.closed = true
	if s.app != nil {
		s.app.stopSpeech(s)
	}
	s.sourceHover.release()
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
	s.window = nil
	if s.app != nil {
		delete(s.app.imageSessions, s.id)
	}
	s.selection = core.Selection{}
	s.sourceText = ""
	s.sourceComplete = false
	s.text = ""
	s.dictionary = nil
	s.reasoning = ""
	s.err = ""
	s.notice = ""
	s.saveFailed = false
	s.loading = thoughtLine{}
	s.md = markdown.Options{}
	s.dragging = false
}

func (s *screenshotResult) run() {
	if s.closed || !core.HasImage(s.selection) {
		return
	}
	if s.app != nil {
		s.app.stopSpeech(s)
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.generation++
	generation := s.generation
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.done = false
	s.saveFailed = false
	s.err = ""
	s.notice = ""
	s.text = ""
	s.dictionary = nil
	s.reasoning = ""
	s.sourceText = ""
	s.sourceComplete = false
	s.answerStarted = false
	s.loading = thoughtLine{}
	s.body = ui.ListState{}
	s.sourceHover.closeLookup()

	cfg := core.DefaultConfig()
	key := ""
	if s.app != nil {
		cfg = s.app.cfg.Clone()
		key = s.app.currentKey(cfg)
	}
	req := llm.Request{
		Selection: s.selection,
		Mode:      "image",
		Target:    s.targetChoice,
		Config:    cfg,
		Key:       key,
		Demo:      s.demo,
	}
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

func (s *screenshotResult) applyEvent(e llm.Event) {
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

func (s *screenshotResult) finishThinking() {
	s.answerStarted = true
	s.reasoning = ""
	s.loading = thoughtLine{}
}

// stop cancels the stream but keeps whatever was already generated.
func (s *screenshotResult) stop() {
	if s.closed || s.done {
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.finishThinking()
}

func (s *screenshotResult) copyText() string {
	if s.dictionary != nil {
		return dictionaryCopyText(s.dictionary)
	}
	return s.text
}

func (s *screenshotResult) collectionLabel() (string, string) {
	var entries []core.Entry
	if s.app != nil {
		entries = s.app.entries
	}
	return dictionaryCollectionLabel(s.done, s.saveFailed, s.dictionary, s.collectionTarget(), entries)
}

func (s *screenshotResult) collectionTarget() string {
	cfg := core.DefaultConfig()
	if s.app != nil {
		cfg = s.app.cfg
	}
	word := ""
	if s.dictionary != nil {
		word = s.dictionary.Word
	}
	return core.Target(word, s.targetChoice, cfg)
}

func (s *screenshotResult) sourceTarget() string {
	cfg := core.DefaultConfig()
	if s.app != nil {
		cfg = s.app.cfg
	}
	return core.Target(s.sourceText, s.targetChoice, cfg)
}

func (s *screenshotResult) saveWord() {
	if s.closed || !s.done || s.dictionary == nil {
		return
	}
	defer func() {
		if s.window != nil {
			s.window.Invalidate()
		}
	}()
	s.saveFailed = true
	if s.err != "" || core.Validate.Struct(s.dictionary) != nil {
		s.notice = tr("释义尚不完整，请重新翻译后收藏")
		return
	}
	if s.app == nil || s.app.store == nil {
		s.notice = tr("收藏失败：") + tr("词汇表不可用")
		return
	}
	kind := "phrase"
	if core.Classify(s.dictionary.Word) == "word" {
		kind = "word"
	}
	source := s.selection.Source
	if source == "" {
		source = tr("截图翻译")
	}
	if s.demo {
		source = "本地演示 · " + source
	}
	added, err := s.app.store.Save(core.Entry{
		Kind:           kind,
		SourceLanguage: s.dictionary.SourceLanguage,
		TargetLanguage: s.collectionTarget(),
		Definition:     *s.dictionary,
		Source:         source,
	})
	if err != nil {
		s.notice = tr("收藏失败：") + err.Error()
		return
	}
	s.saveFailed = false
	entries, err := s.app.store.List()
	if err != nil {
		s.notice = tr("已保存，但词汇表刷新失败：") + err.Error()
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
	for _, session := range s.app.imageSessions {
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

func (s *screenshotResult) view(c *ui.Context) {
	t := minimalTheme(c)
	space := uiSpacing.Translation
	viewW, viewH := c.Size()
	s.md.Theme = &markdown.Theme{
		FontSize:     metric("Type/Reading"),
		LineHeight:   space.BodyLineHeight,
		BlockSpacing: space.ParagraphGap / 16,
		ItemSpacing:  space.ListItemGap / 16,
	}

	s.accentColor = colorToken(c, "Secondary")
	root := ui.Column(c).Fill().MinHeight(0).Radius(metric("Radius/Window")).Background(t.Surface).Clip()
	if s.sourceHover.open && c.Shortcut(0, ui.KeyEscape) {
		s.sourceHover.closeLookup()
		return
	}
	if !s.pinned && !s.sourceHover.open && root.Shortcut(0, ui.KeyEscape) {
		s.close()
		return
	}
	// On Windows 11, DWMWA_BORDER_COLOR highlights the true outer rounded border
	// with zero gap. Only paint a flush edge fallback on older Windows builds.
	if s.dragging && !s.nativeBorder {
		accent := s.accentColor
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, accent, metric("Radius/Window"), 1.5)
		})
	}
	var controlsRect, closeRect, errActionsRect ui.Rect
	root.Children(func() {
		ui.Row(c).Height(space.HeaderTop+screenshotActionSize+space.HeaderBottom).Shrink(0).Padding(space.HeaderTop, space.InsetX, space.HeaderBottom, space.InsetX).Gap(space.HeaderGap).AlignItems(ui.Center).Children(func() {
			actions := ui.Row(c).Gap(space.HeaderGap).AlignItems(ui.Center).Children(func() {
				copyIcon, copyLabel := "copy", tr("复制")
				if c.Now().Before(s.copiedUntil) {
					copyIcon, copyLabel = "check", tr("已复制")
					c.After(s.copiedUntil.Sub(c.Now()))
				}
				copyBtn := iconButton(c, copyIcon, copyLabel, screenshotActionSize).Label(tr("复制")).Disabled(strings.TrimSpace(s.copyText()) == "")
				if copyBtn.Clicked() {
					c.WriteClipboard(s.copyText())
					s.copiedUntil = c.Now().Add(2 * time.Second)
				}
				if s.dictionary != nil {
					saveLabel, saveHint := s.collectionLabel()
					saveIcon := "star"
					if saveLabel == tr("已收藏") {
						saveIcon = "star-filled"
					}
					if iconButton(c, saveIcon, tr("加入词汇表"), screenshotActionSize).Tooltip(saveLabel + " · " + saveHint).Disabled(!s.done).Clicked() {
						s.saveWord()
					}
				}
				if pinToggle(c, &s.pinned, screenshotActionSize).Changed() && s.window != nil {
					s.window.SetAlwaysOnTop(s.pinned)
				}
				if !s.done {
					if iconButton(c, "stop", tr("停止"), screenshotActionSize).Clicked() {
						s.stop()
					}
				} else if iconButton(c, "refresh", tr("重新翻译"), screenshotActionSize).Clicked() {
					s.run()
				}
			})
			controlsRect = actions.Bounds()
			ui.Box(c).Grow(1).Height(screenshotActionSize).DragWindow()
			closeBtn := iconButton(c, "close", tr("关闭"), screenshotActionSize)
			closeRect = closeBtn.Bounds()
			if closeRect.W <= 0 {
				closeRect = ui.Rect{X: max(0, viewW-space.InsetX-screenshotActionSize), Y: space.HeaderTop, W: screenshotActionSize, H: screenshotActionSize}
			}
			if closeBtn.Clicked() {
				s.close()
			}
		})

		contentHeight := viewH - (space.HeaderTop + screenshotActionSize + space.HeaderBottom)
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			s.sourceHover.content(c, viewW, contentHeight, func() {
				if strings.TrimSpace(s.sourceText) != "" {
					free := contentHeight - 2*space.ContentY - space.BodyMinHeight
					sourceMax := min(200, max(24, free*0.5))
					ui.Column(c).Shrink(0).Padding(space.ContentY, space.InsetX, 0, space.InsetX).Children(func() {
						ui.Scroll(c).MaxHeight(sourceMax).MinHeight(0).Shrink(0).
							Padding(0, sourceScrollGutter(), 0, 0).Children(func() {
							s.sourceHover.view(c, sourceView{
								app:         s.app,
								window:      s.window,
								text:        s.sourceText,
								reference:   s.text,
								target:      s.sourceTarget(),
								locale:      s.selection.Locale,
								source:      s.selection.Source,
								bounds:      s.selection.Bounds,
								demo:        s.demo,
								interactive: s.sourceComplete,
								markdown:    s.dictionary == nil,
							})
						})
					})
				}

				ui.List(c, &s.body, 1, func(int) {
					if !s.done && !s.answerStarted {
						s.loading.view(c, s.reasoning, tr("识别并翻译中"), max(120, viewW-2*space.InsetX))
					}

					if s.text != "" || s.dictionary != nil {
						bodyCol := ui.Column(c).Selectable().MinWidth(0)
						bodyCol.ContextMenu(func(m *ui.Menu) {
							if m.Item(tr("重新翻译")).Chosen() {
								s.run()
							}
							if m.Item(tr("复制全部译文")).Chosen() {
								c.WriteClipboard(s.copyText())
								s.copiedUntil = c.Now().Add(2 * time.Second)
							}
							m.Separator()
							m.EditItems()
						})
						bodyCol.Children(func() {
							if s.dictionary != nil {
								viewDictionary(c, s.dictionary, func(word, language string) {
									if s.app != nil {
										s.app.speechButton(c, s, word, language, s.window, func(message string) { s.notice = message }, metric("Type/Word"))
									}
								})
								return
							}
							if s.done {
								markdown.View(c, markdownWithLineBreaks(s.text), &s.md)
							} else {
								markdown.Stream(c, markdownWithLineBreaks(s.text), &s.md)
							}
						})
					}
					if !s.done && s.text == "" && s.dictionary == nil && s.answerStarted {
						thinkingStatus(c, tr("翻译中"))
					}

					if s.err != "" {
						ui.Column(c).Gap(metric("Space/12")).Margin(metric("Space/8"), 0, 0).Children(func() {
							failure(c, s.err)
							actions := ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center)
							actions.Children(func() {
								if primaryIconButton(c, "refresh", tr("重试")).Clicked() {
									s.run()
								}
								if iconButton(c, "settings", tr("模型设置")).Clicked() && s.app != nil {
									s.app.tab = 2
									s.app.settingsTab = 0
									s.app.resetModelSettings()
									s.app.window.Show()
								}
							})
							errActionsRect = actions.Bounds()
						})
					}

					if s.notice != "" {
						ui.Text(c, s.notice).FontSize(metric("Type/Body")).Margin(metric("Space/8"), 0, 0).TextColor(statusColor(c, s.notice))
					}
				}).Grow(1).MinHeight(space.BodyMinHeight).Padding(space.ContentY, space.InsetX).
					PaddingRight(space.InsetX + metric("Space/8"))
			})
		})

		if controlsRect.W <= 0 || controlsRect.H <= 0 {
			controlCount := float32(3)
			if s.dictionary != nil {
				controlCount = 4
			}
			barW := controlCount*screenshotActionSize + (controlCount-1)*space.HeaderGap
			controlsRect = ui.Rect{X: space.InsetX, Y: space.HeaderTop, W: barW, H: screenshotActionSize}
			closeRect = ui.Rect{X: max(0, viewW-space.InsetX-screenshotActionSize), Y: space.HeaderTop, W: screenshotActionSize, H: screenshotActionSize}
		}
	})

	s.geomMu.Lock()
	s.viewWidth = viewW
	s.controlsBounds = controlsRect
	s.closeBounds = closeRect
	s.errorActionsBounds = errActionsRect
	s.geomMu.Unlock()
}
