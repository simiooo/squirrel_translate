//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

// The vocabulary follows the Instagram / Threads visual language: plain white
// surfaces, high-contrast semibold names, quiet grey metadata, circular
// avatars, pill controls and hairline separators instead of boxed chrome.
// Entries saved within the last day wear a story ring.

const freshEntry = 24 * time.Hour

func (a *application) vocabulary(c *ui.Context) {
	w, _ := c.Size()
	compact := w < metric("Layout/CompactBreakpoint")
	s := uiSpacing.Main
	var selected *core.Entry
	for i := range a.entries {
		if a.entries[i].ID == a.selectedEntry {
			selected = &a.entries[i]
			break
		}
	}
	if selected == nil {
		a.vocabDetail = false
	}
	ui.Column(c).Grow(1).MinHeight(0).Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX(c)).Gap(s.SectionGap).Children(func() {
		ui.Row(c).MinHeight(metric("Control/NavHeight")).AlignItems(ui.Center).Gap(metric("Space/8")).Children(func() {
			ui.Text(c, tr("词汇表")).FontSize(metric("Type/Title")).Bold()
			ui.Text(c, fmt.Sprintf(tr("%d 条"), len(a.entries))).FontSize(metric("Type/Label")).TextColor(colorToken(c, "Muted"))
			ui.Spacer(c)
			searchField(c, &a.search, "搜索词汇").Label(tr("搜索词汇"))
			if pillButton(c, "导出").Label(tr("导出 JSON")).Disabled(len(a.entries) == 0).Clicked() && a.store != nil {
				p := filepath.Join(a.store.Dir, "vocabulary-export.json")
				if err := a.store.Export(p); err != nil {
					a.status = err.Error()
				} else {
					a.status = tr("已导出：") + p
				}
			}
		})
		ui.Row(c).Grow(1).MinHeight(0).Gap(s.SectionGap).AlignItems(ui.Stretch).Children(func() {
			if len(a.entries) == 0 {
				// Nothing to list or select: one calm card instead of two empty panes.
				ui.Column(c).Grow(1).MinWidth(0).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Children(func() {
					emptyState(c, "book", tr("还没有收藏的词汇"), "")
				})
				return
			}
			if !compact || !a.vocabDetail {
				a.vocabularyList(c, selected, compact)
			}
			if !compact || a.vocabDetail {
				a.vocabularyDetail(c, selected, compact)
			}
		})
	})
}

func (a *application) vocabularyList(c *ui.Context, selected *core.Entry, compact bool) {
	list := ui.Column(c).Grow(1).MinHeight(0).Padding(metric("Space/8")).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip()
	if !compact {
		width := metric("Layout/VocabularyListWidth") + metric("Space/32")
		list.Width(width).Basis(width).MinWidth(width).Grow(0).Shrink(0)
	}
	list.Children(func() {
		ui.Scroll(c).Grow(1).MinHeight(0).Gap(2).Children(func() {
			query := strings.ToLower(strings.TrimSpace(a.search))
			count := 0
			for _, e := range a.entries {
				if query != "" && !strings.Contains(strings.ToLower(entryHaystack(e)), query) {
					continue
				}
				count++
				active := selected != nil && e.ID == selected.ID
				b := ui.ButtonBase(c).Key(e.ID).Label(tr("词条：") + e.Word).Padding(metric("Space/8")).Gap(metric("Space/12")).AlignItems(ui.Center).Radius(metric("Radius/Card")).Justify(ui.Start)
				b.Background(ui.Transparent)
				if active {
					b.Background(colorToken(c, "Selection"))
				} else if b.Pressed() {
					b.Background(colorToken(c, "Pressed"))
				} else if b.Hovered() {
					b.Background(colorToken(c, "Hover"))
				}
				b.Children(func() {
					wordAvatar(c, e.Word, metric("Avatar/Row"), isFresh(c, e))
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
							ui.Text(c, e.Word).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(colorToken(c, "Text")).SingleLine().Shrink(1).MinWidth(0)
							ui.Spacer(c)
							if when := relativeTime(c.Now(), e.AddedAt); when != "" {
								ui.Text(c, when).FontSize(metric("Type/Caption")).TextColor(colorToken(c, "Muted")).SingleLine().Shrink(0)
							}
						})
						if summary := entrySummary(e); summary != "" {
							ui.Text(c, summary).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).SingleLine()
						}
					})
				})
				if b.Clicked() {
					a.stopSpeech(a.selectedEntry)
					a.selectedEntry = e.ID
					a.vocabDetail = true
				}
			}
			if count == 0 {
				emptyState(c, "search", tr("没有匹配的词汇"), "")
			}
		})
	})
}

func (a *application) vocabularyDetail(c *ui.Context, selected *core.Entry, compact bool) {
	t := c.Theme()
	pad := metric("Space/20")
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Radius(metric("Radius/Card")).Background(t.Surface).Clip().Children(func() {
		if compact {
			ui.Row(c).Padding(metric("Space/8"), metric("Space/8"), 0).Children(func() {
				if iconButton(c, "back", tr("返回词汇列表")).Clicked() {
					a.vocabDetail = false
				}
			})
		}
		if selected == nil {
			emptyState(c, "book", tr("选择一个词条"), "")
			return
		}
		e := *selected
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Padding(pad).Gap(metric("Space/16")).Children(func() {
				// Profile-style header: avatar, name, then quiet metadata.
				ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
					wordAvatar(c, e.Word, metric("Avatar/Detail"), isFresh(c, e))
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
							ui.Text(c, e.Word).FontSize(metric("Type/Word")).Bold().Selectable().Shrink(1).MinWidth(0)
							a.speechButton(c, e.ID, e.Word, e.SourceLanguage, a.window, func(message string) { a.status = message }, metric("Type/Word"))
						})
						meta := []string{tr(core.ModeLabel(e.LexicalKind()))}
						if e.SourceLanguage != "" || e.TargetLanguage != "" {
							meta = append(meta, strings.TrimSpace(e.SourceLanguage+" → "+e.TargetLanguage))
						}
						if when := relativeTime(c.Now(), e.AddedAt); when != "" {
							meta = append(meta, when)
						}
						ui.Text(c, strings.Join(meta, " · ")).FontSize(metric("Type/Label")).TextColor(colorToken(c, "Muted")).SingleLine()
					})
				})
				if e.Definition.Pronunciation != "" {
					ui.Text(c, e.Definition.Pronunciation).FontSize(metric("Type/Reading")).TextColor(colorToken(c, "Secondary")).Selectable()
				}
				hairline(c)
				for _, sense := range e.Definition.Senses {
					ui.Column(c).Gap(metric("Space/8")).Selectable().Children(func() {
						ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
							if sense.PartOfSpeech != "" {
								chip(c, sense.PartOfSpeech, false)
							}
							if sense.InContext {
								chip(c, tr("当前语境"), true)
							}
						})
						ui.Text(c, sense.Meaning).FontSize(metric("Type/Reading")).FontWeight(600)
						if sense.Usage != "" {
							ui.Text(c, sense.Usage).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary"))
						}
						for _, example := range sense.Examples {
							quote(c, func() {
								ui.Text(c, example.Text).FontSize(metric("Type/Body"))
								if example.Translation != "" {
									ui.Text(c, example.Translation).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted"))
								}
							})
						}
					})
				}
				if e.Context != "" || e.Note != "" {
					hairline(c)
				}
				for _, part := range [][2]string{{tr("语境"), e.Context}, {tr("备注"), e.Note}} {
					if part[1] == "" {
						continue
					}
					ui.Column(c).Gap(metric("Space/4")).Children(func() {
						ui.Text(c, part[0]).FontSize(metric("Type/Caption")).FontWeight(600).TextColor(colorToken(c, "Muted"))
						quote(c, func() {
							ui.Text(c, part[1]).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).Selectable()
						})
					})
				}
			})
		})
		hairline(c)
		// Threads-style action row: bare icons, then a quiet destructive end.
		ui.Row(c).Padding(metric("Space/8"), pad-metric("Space/8")).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
			if iconButton(c, "copy", tr("复制")).Clicked() {
				s := translation{dictionary: &e.Definition}
				mygo.Clipboard.WriteText(s.copyText())
				a.status = tr("已复制")
			}
			if iconButton(c, "popout", tr("浮窗查看")).Clicked() {
				a.openStored(e)
			}
			if e.Definition.Pronunciation == "" && pillButton(c, "补充音标").Clicked() {
				a.openStored(e).run()
			}
			ui.Spacer(c)
			if dangerButton(c, tr("移除")).Label(tr("移除词条")).Clicked() {
				a.removeEntry(e.ID)
			}
		})
	})
}

func (a *application) removeEntry(id string) {
	a.stopSpeech(id)
	if a.store == nil {
		return
	}
	if err := a.store.Remove(id); err != nil {
		a.status = tr("移除失败：") + err.Error()
		return
	}
	a.entries, _ = a.store.List()
	a.selectedEntry = ""
	a.vocabDetail = false
	a.status = tr("已从词汇表移除")
	for _, session := range a.sessions {
		if session.window != nil {
			session.window.Invalidate()
		}
	}
}

func entryHaystack(e core.Entry) string {
	hay := e.Word + " " + e.Note + " " + e.Definition.Pronunciation
	for _, sense := range e.Definition.Senses {
		hay += " " + sense.Meaning
	}
	return hay
}

// entrySummary is the one-line preview under a list name, like the last
// message under a conversation: pronunciation first, then the first sense.
func entrySummary(e core.Entry) string {
	var parts []string
	if e.Definition.Pronunciation != "" {
		parts = append(parts, e.Definition.Pronunciation)
	}
	if len(e.Definition.Senses) > 0 && e.Definition.Senses[0].Meaning != "" {
		parts = append(parts, e.Definition.Senses[0].Meaning)
	}
	return strings.Join(parts, " · ")
}

func isFresh(c *ui.Context, e core.Entry) bool {
	return !e.AddedAt.IsZero() && c.Now().Sub(e.AddedAt) < freshEntry
}

// relativeTime is the compact age shown beside names, as Threads does.
func relativeTime(now, then time.Time) string {
	if then.IsZero() || then.After(now.Add(time.Minute)) {
		return ""
	}
	d := now.Sub(then)
	switch {
	case d < time.Minute:
		return tr("刚刚")
	case d < time.Hour:
		return fmt.Sprintf(tr("%d 分钟前"), int(d/time.Minute))
	case d < 24*time.Hour:
		return fmt.Sprintf(tr("%d 小时前"), int(d/time.Hour))
	case d < 7*24*time.Hour:
		return fmt.Sprintf(tr("%d 天前"), int(d/(24*time.Hour)))
	default:
		return then.Local().Format("2006-01-02")
	}
}

// wordAvatar is a circular monogram. Fresh entries wear the story ring.
func wordAvatar(c *ui.Context, word string, size float32, fresh bool) {
	letter := "·"
	if r, _ := utf8.DecodeRuneInString(strings.TrimSpace(word)); r != utf8.RuneError {
		letter = string(unicode.ToUpper(r))
	}
	fill, ink := colorToken(c, "Hover"), colorToken(c, "Secondary")
	var ring []ui.GradientStop
	if fresh {
		for i, name := range []string{"Story1", "Story2", "Story3", "Story4", "Story5", "Story1"} {
			ring = append(ring, ui.GradientStop{Color: colorToken(c, name), At: float32(i) / 5})
		}
	}
	ui.Box(c).Size(size, size).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		inner := r
		if fresh {
			var circle ui.Path
			circle.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-1)
			p.StrokePathConicGradient(&circle, 2, ui.ConicGradient{Stops: ring, Angle: 45})
			inner = ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}
		}
		p.Fill(inner, fill, inner.W/2)
	}).Children(func() {
		ui.Text(c, letter).FontSize(size * .4).FontWeight(600).TextColor(ink).SingleLine()
	})
}

// chip is a small pill label; active chips use the accent tint.
func chip(c *ui.Context, label string, active bool) {
	bg, fg := colorToken(c, "Hover"), colorToken(c, "Secondary")
	if active {
		bg, fg = colorToken(c, "Active"), colorToken(c, "ActiveText")
	}
	ui.Row(c).Padding(2, metric("Space/8")).Radius(metric("Radius/Pill")).Background(bg).Shrink(0).Children(func() {
		ui.Text(c, label).FontSize(metric("Type/Caption")).FontWeight(600).TextColor(fg).SingleLine()
	})
}

// quote is an indented block under a thin rule, as Threads shows a quote.
func quote(c *ui.Context, children func()) {
	rule := colorToken(c, "Rule")
	ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Stretch).Children(func() {
		ui.Box(c).Width(2).Shrink(0).Radius(1).Background(rule)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(children)
	})
}

func hairline(c *ui.Context) {
	ui.Box(c).Height(1).Shrink(0).Background(colorToken(c, "Rule")).AccessHidden(true)
}

func emptyState(c *ui.Context, icon, title, hint string) {
	ui.Column(c).Grow(1).MinHeight(metric("Space/32") * 5).AlignItems(ui.Center).Justify(ui.Center).Gap(metric("Space/8")).Padding(metric("Space/24")).Children(func() {
		size := metric("Avatar/Detail")
		ui.Box(c).Size(size, size).Radius(metric("Radius/Pill")).Border(1.5, colorToken(c, "Rule")).Draw(func(p *ui.Painter, r ui.Rect) {
			drawIcon(p, r, icon, colorToken(c, "Muted"))
		})
		ui.Text(c, title).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(colorToken(c, "Text"))
		if hint != "" {
			ui.Text(c, hint).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted"))
		}
	})
}
