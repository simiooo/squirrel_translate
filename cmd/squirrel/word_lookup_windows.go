//go:build windows

package main

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
)

// wordLookup is the second-level request opened by clicking a word in the
// original sentence. It deliberately reuses the existing dictionary stream
// and vocabulary store; only its responsive docked presentation and the
// context it carries are new.
type wordLookup struct {
	app           *application
	window        *mygo.Window
	selection     core.Selection
	target        string
	source        string
	demo          bool
	active        bool
	dictionary    *core.Dictionary
	reasoning     string
	done          bool
	answerStarted bool
	err           string
	notice        string
	saveFailed    bool
	copiedUntil   time.Time
	cancel        context.CancelFunc
	generation    uint64
	loading       thoughtLine
	scroll        *ui.ScrollState
	scrolledTop   bool
	rev           *ui.Signal[int]
	bumpFn        func()
}

func (l *wordLookup) bump() {
	if l == nil {
		return
	}
	if l.bumpFn != nil {
		l.bumpFn()
		return
	}
	if l.rev == nil {
		l.rev = ui.NewSignal(0)
		return
	}
	l.rev.Update(func(n int) int { return n + 1 })
}

func (l *wordLookup) scrollState() *ui.ScrollState {
	if l.scroll == nil {
		l.scroll = ui.NewScrollState()
	}
	return l.scroll
}

func (l *wordLookup) atEnd() bool {
	if l == nil || l.scroll == nil {
		return false
	}
	return l.scroll.Y() >= l.scroll.MaxY()-0.5
}

func (l *wordLookup) stop() {
	if l == nil {
		return
	}
	if l.cancel != nil {
		l.cancel()
	}
	l.cancel = func() {}
	if l.app != nil {
		l.app.stopSpeech(l)
	}
	l.generation++
	l.app = nil
	l.window = nil
	l.selection = core.Selection{}
	l.target = ""
	l.source = ""
	l.demo = false
	l.active = false
	l.dictionary = nil
	l.reasoning = ""
	l.done = false
	l.answerStarted = false
	l.err = ""
	l.notice = ""
	l.saveFailed = false
	l.copiedUntil = time.Time{}
	l.loading = thoughtLine{}
	l.scroll = nil
	l.scrolledTop = false
}

func (l *wordLookup) start(app *application, window *mygo.Window, word, contextText, target, locale, source string, demo bool, bounds core.Rect) {
	l.stop()
	l.app = app
	l.window = window
	l.target = target
	l.source = source
	l.demo = demo
	l.selection = core.Selection{Text: word, Context: contextText, Locale: locale, Source: source, Bounds: bounds}
	l.cancel = func() {}
	l.active = true
	l.scroll = ui.NewScrollState()
	if window == nil || window.IsDestroyed() {
		l.done = true
		return
	}

	cfg := core.DefaultConfig()
	key := ""
	if app != nil {
		cfg = app.cfg.Clone()
		key = app.currentKey(cfg)
	}
	cfg.IncludeContext = true
	if l.target == "" {
		l.target = core.Target(word, "自动", cfg)
	}
	req := llm.Request{
		Selection: l.selection,
		Mode:      core.ResolveMode(word, "单词 / 短语"),
		Target:    l.target,
		Config:    cfg,
		Key:       key,
		Demo:      demo,
	}
	generation := l.generation
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	go func() {
		updates := &streamUpdates{
			interval: thoughtRefresh,
			cancel:   cancel,
			emit: func(e llm.Event) {
				if window == nil || window.IsDestroyed() {
					return
				}
				switch e.Kind {
				case "reasoning", "answer_start", "dictionary":
				default:
					return
				}
				window.Update(func() {
					if generation != l.generation {
						return
					}
					l.applyEvent(e)
				})
			},
		}
		stop := context.AfterFunc(ctx, updates.close)
		err := llm.Stream(ctx, req, updates.receive)
		updates.close()
		stop()
		if window == nil || window.IsDestroyed() {
			return
		}
		window.Update(func() {
			if generation != l.generation {
				return
			}
			l.done = true
			l.finishThinking()
			if err != nil {
				if ctx.Err() != nil {
					l.notice = tr("已停止，保留已生成内容")
				} else {
					l.err = err.Error()
				}
			}
			l.bump()
		})
	}()
}

// applyEvent keeps the lookup phase aligned with the primary translation:
// reasoning streams first, then the first dictionary sense replaces it.
func (l *wordLookup) applyEvent(e llm.Event) {
	switch e.Kind {
	case "answer_start":
		l.finishThinking()
	case "dictionary":
		l.finishThinking()
		l.dictionary = e.Dictionary
	case "reasoning":
		if l.done || l.answerStarted {
			return
		}
		if len(l.reasoning)+len(e.Text) <= 1024*1024 {
			l.reasoning += e.Text
		} else if l.cancel != nil {
			l.cancel()
		}
	}
	l.bump()
}

func (l *wordLookup) finishThinking() {
	l.answerStarted = true
	l.reasoning = ""
	l.loading = thoughtLine{}
}

func (l *wordLookup) copyButton() ui.Element {
	c := ui.Current()
	icon := "copy"
	if !l.copiedUntil.IsZero() && c.Now().Before(l.copiedUntil) {
		icon = "check"
	}
	b := iconButton(icon, tr("复制"), 24).
		Disabled(strings.TrimSpace(dictionaryCopyText(l.dictionary)) == "")
	b.OnClick(func() {
		c.Clipboard().SetText(dictionaryCopyText(l.dictionary))
		until := c.Now().Add(2 * time.Second)
		l.copiedUntil = until
		l.bump()
		c.After(2*time.Second, func() {
			if l.copiedUntil.Equal(until) {
				l.copiedUntil = time.Time{}
				l.bump()
			}
		})
	})
	return b
}

func (l *wordLookup) retry() {
	if l == nil {
		return
	}
	app, window := l.app, l.window
	selection := l.selection
	target, source, demo := l.target, l.source, l.demo
	l.start(app, window, selection.Text, selection.Context, target, selection.Locale, source, demo, selection.Bounds)
	l.bump()
}

func (l *wordLookup) collectionLabel() (string, string) {
	var entries []core.Entry
	if l.app != nil {
		entries = l.app.entries
	}
	return dictionaryCollectionLabel(l.done, l.saveFailed, l.dictionary, l.target, entries)
}

func (l *wordLookup) save() {
	if l == nil || l.app == nil || l.app.store == nil || l.dictionary == nil {
		return
	}
	defer func() {
		if l.app != nil {
			l.app.invalidateResultWindows()
		}
	}()
	if !l.done {
		l.notice = tr("释义尚不完整，请重新翻译后收藏")
		return
	}
	l.saveFailed = true
	if l.err != "" || core.Validate.Struct(l.dictionary) != nil {
		l.notice = tr("释义尚不完整，请重新翻译后收藏")
		return
	}
	kind := "phrase"
	if core.Classify(l.dictionary.Word) == "word" {
		kind = "word"
	}
	source := l.source
	if source == "" {
		source = tr("原文选词")
	}
	if l.demo {
		source = "本地演示 · " + source
	}
	added, err := l.app.store.Save(core.Entry{
		Kind:           kind,
		SourceLanguage: l.dictionary.SourceLanguage,
		TargetLanguage: l.target,
		Definition:     *l.dictionary,
		Context:        l.selection.Context,
		Source:         source,
	})
	if err != nil {
		l.notice = tr("收藏失败：") + err.Error()
		return
	}
	l.saveFailed = false
	entries, err := l.app.store.List()
	if err != nil {
		l.notice = tr("已保存，但词汇表刷新失败：") + err.Error()
		return
	}
	l.app.entries = entries
	if added {
		l.notice = tr("已加入词汇表")
	} else {
		l.notice = tr("词汇表中的释义已更新")
	}
}

func (a *application) invalidateResultWindows() {
	if a == nil {
		return
	}
	if a.window != nil {
		a.window.Update(func() { a.bump() })
	}
	for _, s := range a.sessions {
		if s != nil && !s.closed && s.window != nil {
			s.window.Update(func() { s.bump() })
		}
	}
	for _, s := range a.imageSessions {
		if s != nil && !s.closed && s.window != nil {
			s.window.Update(func() { s.bump() })
		}
	}
}

func (l *wordLookup) view(width float32, close func()) {
	if l.rev == nil {
		l.rev = ui.NewSignal(0)
	}
	rev := l.rev
	ui.Dynamic(func() {
		c := ui.Current()
		_ = rev.Get()
		_ = c.Size().Get()
		_ = c.Theme()
		_ = c.Preferences()
		l.viewContent(width, close)
	})
}

func (l *wordLookup) viewContent(width float32, close func()) {
	// While definitions stream the list follows the newest content. Once the
	// lookup completes, return to the head so the word and first sense are not
	// left scrolled above the viewport.
	if l.done && !l.scrolledTop {
		l.scrolledTop = true
		l.scrollState().ScrollTo(0, 0)
	} else if !l.done {
		l.scrolledTop = false
	}
	t := minimalTheme()
	insetRight := uiSpacing.Translation.InsetX
	contentWidth := max(1, width-metric("Space/16")-insetRight)
	ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Gap(metric("Space/8")), style.Padding(metric("Space/16"), insetRight, metric("Space/16"), metric("Space/16"))).Children(func() {
		ui.Row().Style(style.MinHeight(uiSpacing.Controls.IconButtonSize), style.Align(style.Center), style.Gap(metric("Space/4"))).Children(func() {
			ui.Text(tr("查词")).Style(style.FontSize(metric("Type/Label")), style.TextColor(t.TextMuted), style.SingleLine(true))
			if l.dictionary != nil && l.app != nil && l.app.store != nil {
				label, hint := l.collectionLabel()
				icon := "star"
				if label == tr("已收藏") {
					icon = "star-filled"
				}
				iconButton(icon, tr("加入词汇表")).Tooltip(label + " · " + hint).Disabled(!l.done).OnClick(func() {
					l.save()
					l.bump()
				})
			}
			ui.Spacer()
			iconButton("close", tr("关闭查词")).OnClick(func() {
				if close != nil {
					close()
				}
				l.bump()
			})
		})
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Start)).Children(func() {
			scroller := ui.ScrollView().TrackScroll(l.scrollState()).Style(style.AlignSelf(style.Stretch), style.Grow(1), style.MinHeight(0), style.Padding(0, metric("Scrollbar/Width")+metric("Space/8"), 0, 0))
			if !l.done {
				scroller.FollowEnd()
			}
			scroller.Children(func() {
				ui.Column().Style(style.Gap(metric("Space/8")), style.MinWidth(0)).Children(func() {
					if l.dictionary != nil {
						var speak func(word, language string)
						if l.app != nil && l.window != nil {
							speak = func(word, language string) {
								l.app.speechButton(l, word, language, l.window, func(message string) { l.notice = message; l.bump() }, metric("Type/Word"))
							}
						}
						viewDictionary(l.dictionary, speak)
					} else {
						ui.Text(l.selection.Text).Style(style.FontSize(metric("Type/Word")), style.FontWeight(style.Bold), style.SingleLine(true)).Selectable()
					}
					if l.reasoning != "" && l.err == "" {
						l.loading.view(l.reasoning, tr("正在查词"), contentWidth)
					} else if !l.done && l.err == "" {
						thinkingStatus(tr("正在查词"))
					}
					if l.err != "" {
						ui.Column().Style(style.Gap(metric("Space/8"))).Children(func() {
							failure(l.err)
							primaryIconButton("refresh", tr("重试")).OnClick(func() {
								l.retry()
							})
						})
					}
					if l.notice != "" {
						ui.Text(l.notice).Style(style.FontSize(metric("Type/Caption")), style.TextColor(statusColor(l.notice))).Selectable()
					}
				})
			})
			if l.dictionary != nil {
				// Match the close button's right edge optically: the copy
				// glyph is wider inside its button, so its 24 DIP button sits
				// a few DIPs in from the 28 DIP column used by the close icon.
				ui.Column().Style(style.Width(uiSpacing.Controls.IconButtonSize), style.NoShrink(true), style.Padding(0, metric("Space/4"), 0, 0)).Children(func() {
					l.copyButton()
				})
			}
		})
	})
}
