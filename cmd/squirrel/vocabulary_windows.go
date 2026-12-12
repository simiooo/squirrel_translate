//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

// The vocabulary is organised by typography and layout alone: one shared
// left edge, a fixed list column, whitespace between groups, and hierarchy
// carried by size, weight and colour rather than containers or ornaments.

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
	ui.Column(c).Grow(1).MinHeight(0).Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX(c)).Gap(metric("Space/16")).Children(func() {
		pageHeading(c, tr("词汇表"), func() {
			ui.Text(c, fmt.Sprintf(tr("%d 条"), len(a.entries))).FontSize(metric("Type/Label")).TextColor(colorToken(c, "Muted"))
			if textButton(c, tr("导出")).Label(tr("导出 JSON")).Disabled(len(a.entries) == 0).Margin(0, -uiSpacing.Controls.ButtonX, 0, 0).Clicked() && a.store != nil {
				p := filepath.Join(a.store.Dir, "vocabulary-export.json")
				if err := a.store.Export(p); err != nil {
					a.status = err.Error()
				} else {
					a.status = tr("已导出：") + p
				}
			}
		})
		if len(a.entries) == 0 {
			vocabularyNote(c, tr("还没有收藏的词汇"))
			return
		}
		ui.Row(c).Grow(1).MinHeight(0).Gap(metric("Space/32")).AlignItems(ui.Stretch).Children(func() {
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
	rowX := metric("Space/8")
	col := ui.Column(c).Grow(1).MinHeight(0).Gap(metric("Space/8"))
	if !compact {
		width := metric("Layout/VocabularyListWidth")
		col.Width(width).Basis(width).MinWidth(width).Grow(0).Shrink(0)
	}
	col.Children(func() {
		// Like the rows below, the field's fill extends past the column so its
		// text shares the heading's left edge.
		search := field(c, &a.search, tr("搜索词汇")).Label(tr("搜索词汇")).MinHeight(metric("Control/Height")).Margin(0, -uiSpacing.Controls.InputX)
		if !search.Hovered() && !search.Focused() {
			search.Background(c.Theme().Surface) // Visible on the page canvas.
		}
		// Rows keep their hit padding outside the column, so row text shares
		// the left edge of the heading and the search text above.
		ui.Scroll(c).Grow(1).MinHeight(0).Margin(0, -rowX).Children(func() {
			query := strings.ToLower(strings.TrimSpace(a.search))
			count := 0
			for _, e := range a.entries {
				if query != "" && !strings.Contains(strings.ToLower(entryHaystack(e)), query) {
					continue
				}
				count++
				active := selected != nil && e.ID == selected.ID
				b := ui.ButtonBase(c).Key(e.ID).Label(tr("词条：")+e.Word).Padding(metric("Space/8"), rowX).Radius(metric("Radius/Row")).Justify(ui.Start)
				b.Background(ui.Transparent)
				if active {
					b.Background(colorToken(c, "Selection"))
				} else if b.Hovered() {
					b.Background(colorToken(c, "Hover"))
				}
				b.Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Baseline).MinWidth(0).Children(func() {
							ui.Text(c, e.Word).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(colorToken(c, "Text")).SingleLine().Shrink(0)
							if e.Definition.Pronunciation != "" {
								ui.Text(c, e.Definition.Pronunciation).FontSize(metric("Type/Body")).FontWeight(400).TextColor(colorToken(c, "Muted")).SingleLine().Shrink(1).MinWidth(0)
							}
						})
						if len(e.Definition.Senses) > 0 {
							ui.Text(c, e.Definition.Senses[0].Meaning).FontSize(metric("Type/Body")).FontWeight(400).TextColor(colorToken(c, "Secondary")).SingleLine()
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
				ui.Text(c, tr("没有匹配的词汇")).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).Padding(metric("Space/8"), rowX)
			}
		})
	})
}

func (a *application) vocabularyDetail(c *ui.Context, selected *core.Entry, compact bool) {
	muted, secondary := colorToken(c, "Muted"), colorToken(c, "Secondary")
	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Gap(metric("Space/16")).Children(func() {
		if compact {
			if iconButton(c, "back", tr("返回词汇列表")).Margin(0, 0, 0, -metric("Space/8")).Clicked() {
				a.vocabDetail = false
			}
		}
		if selected == nil {
			vocabularyNote(c, tr("选择一个词条"))
			return
		}
		e := *selected
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).MaxWidth(metric("Layout/SettingsMaxWidth")).Gap(metric("Space/24")).Children(func() {
				// Headword group: word, pronunciation and classification, tight.
				ui.Column(c).Gap(metric("Space/4")).Children(func() {
					ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
						ui.Text(c, e.Word).FontSize(metric("Type/Word")).Bold().Selectable().Shrink(1).MinWidth(0)
						a.speechButton(c, e.ID, e.Word, e.SourceLanguage, a.window, func(message string) { a.status = message }, metric("Type/Word"))
					})
					if e.Definition.Pronunciation != "" {
						ui.Text(c, e.Definition.Pronunciation).FontSize(metric("Type/Reading")).TextColor(secondary).Selectable()
					}
					meta := tr(core.ModeLabel(e.LexicalKind()))
					if e.SourceLanguage != "" && e.TargetLanguage != "" {
						meta += " · " + e.SourceLanguage + " → " + e.TargetLanguage
					}
					ui.Text(c, meta).FontSize(metric("Type/Label")).TextColor(muted)
				})
				// Senses: label, meaning, then usage and examples as one unit.
				ui.Column(c).Gap(metric("Space/20")).Children(func() {
					for _, sense := range e.Definition.Senses {
						ui.Column(c).Gap(metric("Space/4")).Selectable().Children(func() {
							label := sense.PartOfSpeech
							if sense.InContext {
								label += tr(" · 当前语境")
							}
							if label != "" {
								ui.Text(c, tr(label)).FontSize(metric("Type/Label")).TextColor(muted)
							}
							ui.Text(c, sense.Meaning).FontSize(metric("Type/Reading"))
							if sense.Usage != "" {
								ui.Text(c, sense.Usage).FontSize(metric("Type/Body")).TextColor(secondary)
							}
							for _, example := range sense.Examples {
								ui.Column(c).Gap(2).Margin(metric("Space/4"), 0, 0).Children(func() {
									ui.Text(c, example.Text).FontSize(metric("Type/Body"))
									if example.Translation != "" {
										ui.Text(c, example.Translation).FontSize(metric("Type/Body")).TextColor(muted)
									}
								})
							}
						})
					}
				})
				for _, part := range [][2]string{{tr("语境"), e.Context}, {tr("备注"), e.Note}} {
					if part[1] == "" {
						continue
					}
					ui.Column(c).Gap(metric("Space/4")).Children(func() {
						ui.Text(c, part[0]).FontSize(metric("Type/Label")).TextColor(muted)
						ui.Text(c, part[1]).FontSize(metric("Type/Body")).TextColor(secondary).Selectable()
					})
				}
			})
		})
		ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Margin(0, -uiSpacing.Controls.ButtonX).Children(func() {
			if textButton(c, tr("复制"), "copy").Clicked() {
				s := translation{dictionary: &e.Definition}
				mygo.Clipboard.WriteText(s.copyText())
				a.status = tr("已复制")
			}
			if textButton(c, tr("浮窗查看")).Clicked() {
				a.openStored(e)
			}
			if e.Definition.Pronunciation == "" && textButton(c, tr("补充音标")).Clicked() {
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

// vocabularyNote is a plain, muted line for empty and unselected states.
func vocabularyNote(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted"))
}
