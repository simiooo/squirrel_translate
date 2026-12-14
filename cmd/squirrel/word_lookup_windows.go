//go:build windows

package main

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
)

// wordLookup is the second-level request opened by clicking a word in the
// original sentence. It deliberately reuses the existing dictionary stream
// and vocabulary store; only its presentation (a responsive flat card) and
// the context it carries are new.
type wordLookup struct {
	app         *application
	window      *mygo.Window
	selection   core.Selection
	target      string
	source      string
	demo        bool
	active      bool
	dictionary  *core.Dictionary
	done        bool
	err         string
	notice      string
	saveFailed  bool
	copiedUntil time.Time
	cancel      context.CancelFunc
	generation  uint64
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
	l.done = false
	l.err = ""
	l.notice = ""
	l.saveFailed = false
	l.copiedUntil = time.Time{}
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
				if e.Kind != "dictionary" || window == nil || window.IsDestroyed() {
					return
				}
				window.Update(func() {
					if generation != l.generation {
						return
					}
					l.dictionary = e.Dictionary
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
			if err != nil {
				if ctx.Err() != nil {
					l.notice = tr("已停止，保留已生成内容")
				} else {
					l.err = err.Error()
				}
			}
		})
	}()
}

func (l *wordLookup) retry() {
	if l == nil {
		return
	}
	app, window := l.app, l.window
	selection := l.selection
	target, source, demo := l.target, l.source, l.demo
	l.start(app, window, selection.Text, selection.Context, target, selection.Locale, source, demo, selection.Bounds)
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
		a.window.Invalidate()
	}
	for _, s := range a.sessions {
		if s != nil && !s.closed && s.window != nil {
			s.window.Invalidate()
		}
	}
	for _, s := range a.imageSessions {
		if s != nil && !s.closed && s.window != nil {
			s.window.Invalidate()
		}
	}
}

func (l *wordLookup) view(c *ui.Context, panel ui.Element) {
	t := minimalTheme(c)
	width, height := c.Size()
	cardWidth := min(380, max(220, width-2*metric("Space/16")))
	cardHeight := max(120, min(360, height-2*metric("Space/16")))
	// A flat card: no border or shadow. The neutral hover surface provides
	// contrast against the window's Surface without leaving the current tokens.
	panel.Width(cardWidth).MaxHeight(cardHeight).
		Padding(metric("Space/16")).Radius(metric("Radius/Card")).
		Background(t.SurfaceHover).NoShadow()
	panel.Children(func() {
		ui.Scroll(c).MaxHeight(cardHeight - 2*metric("Space/16")).MinHeight(0).Children(func() {
			ui.Column(c).Gap(metric("Space/8")).MinWidth(0).Children(func() {
				if l.dictionary != nil {
					var speak func(word, language string)
					if l.app != nil && l.window != nil {
						speak = func(word, language string) {
							l.app.speechButton(c, l, word, language, l.window, func(message string) { l.notice = message }, metric("Type/Word"))
						}
					}
					viewDictionary(c, l.dictionary, speak)
				} else {
					ui.Text(c, l.selection.Text).FontSize(metric("Type/Word")).Bold().SingleLine().Selectable()
				}
				if !l.done && l.err == "" {
					thinkingStatus(c, tr("正在查词"))
				}
				if l.err != "" {
					ui.Column(c).Gap(metric("Space/8")).Children(func() {
						failure(c, l.err)
						if primaryIconButton(c, "refresh", tr("重试")).Clicked() {
							l.retry()
						}
					})
				}
				if l.dictionary != nil {
					ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
						if l.app != nil && l.app.store != nil {
							label, hint := l.collectionLabel()
							icon := "star"
							if label == tr("已收藏") {
								icon = "star-filled"
							}
							if iconButton(c, icon, tr("加入词汇表")).Tooltip(label + " · " + hint).Disabled(!l.done).Clicked() {
								l.save()
							}
						}
						copyIcon := "copy"
						if !l.copiedUntil.IsZero() && c.Now().Before(l.copiedUntil) {
							copyIcon = "check"
							c.After(l.copiedUntil.Sub(c.Now()))
						}
						if iconButton(c, copyIcon, tr("复制")).Disabled(strings.TrimSpace(dictionaryCopyText(l.dictionary)) == "").Clicked() {
							c.WriteClipboard(dictionaryCopyText(l.dictionary))
							l.copiedUntil = c.Now().Add(2 * time.Second)
						}
					})
				}
				if l.notice != "" {
					ui.Text(c, l.notice).FontSize(metric("Type/Caption")).TextColor(statusColor(c, l.notice)).Selectable()
				}
			})
		})
	})
}
