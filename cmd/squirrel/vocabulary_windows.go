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

// The vocabulary sits on the white page: a fluid word column of separate row
// cards, then an elevated, softly tinted detail panel. Word, pronunciation
// and the first sense stack vertically so narrow columns stay readable.

func (a *application) vocabulary(c *ui.Context) {
	w, _ := c.Size()
	compact := w < metric("Layout/CompactBreakpoint")
	s := uiSpacing.Main
	available := w - a.contentInsetX(c) - s.InsetX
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
		ui.Row(c).Grow(1).MinHeight(0).Gap(metric("Space/24")).AlignItems(ui.Stretch).Children(func() {
			if !compact || !a.vocabDetail {
				a.vocabularyList(c, selected, compact, available)
			}
			if !compact || a.vocabDetail {
				a.vocabularyDetail(c, selected, compact)
			}
		})
	})
}

// The share includes the scrollbar gutter so the card content keeps its
// previous readable width after the gutter is reserved.
const vocabularyListShare = .20

// vocabularyListWidth keeps the word column proportional on wide windows,
// then clamps it so pronunciation and long headwords still have room.
func vocabularyListWidth(available float32) float32 {
	return min(metric("Layout/VocabularyListWidth"), max(metric("Layout/VocabularyListMinWidth"), available*vocabularyListShare))
}

func (a *application) vocabularyList(c *ui.Context, selected *core.Entry, compact bool, available float32) {
	col := ui.Column(c).Grow(1).MinHeight(0).Gap(metric("Space/8")).Label(tr("词汇列表"))
	if !compact {
		width := vocabularyListWidth(available)
		col.Width(width).Basis(width).MinWidth(width).Grow(0).Shrink(0)
	}
	scrollGutter := metric("Scrollbar/Width") + metric("Space/8")
	col.Children(func() {
		search := field(c, &a.search, tr("搜索词汇")).Label(tr("搜索词汇")).MinHeight(metric("Control/Height")).
			Margin(0, scrollGutter, 0, 0)
		if !search.Hovered() && !search.Focused() {
			search.Background(colorToken(c, "Panel"))
		}
		// Reserve a gutter for the scroll bar so its thumb never sits on the
		// word cards; the search field uses the same right inset.
		ui.Scroll(c).Grow(1).MinHeight(0).Gap(uiSpacing.Vocabulary.EntryGap).
			Padding(0, scrollGutter, 0, 0).Children(func() {
			query := strings.ToLower(strings.TrimSpace(a.search))
			count := 0
			for _, e := range a.entries {
				if query != "" && !strings.Contains(strings.ToLower(entryHaystack(e)), query) {
					continue
				}
				count++
				active := selected != nil && e.ID == selected.ID
				b := ui.ButtonBase(c).Key(e.ID).Label(tr("词条：")+e.Word).
					Padding(uiSpacing.Vocabulary.EntryY, metric("Space/8")).Radius(metric("Radius/Row")).
					FocusRingOffset(-2).
					Justify(ui.Start).AlignItems(ui.Start)
				b.Background(ui.Transparent)
				wordColor, pronunciationColor, meaningColor := colorToken(c, "Text"), colorToken(c, "Muted"), colorToken(c, "Secondary")
				if active {
					b.Background(colorToken(c, "Active"))
					if b.Hovered() {
						b.Background(colorToken(c, "ActiveHover"))
					}
					ink := colorToken(c, "ActiveText")
					wordColor, pronunciationColor, meaningColor = ink, ink.Alpha(.72), ink.Alpha(.88)
				} else if b.Pressed() {
					b.Background(colorToken(c, "Pressed"))
				} else if b.Hovered() {
					b.Background(colorToken(c, "Hover"))
				}
				b.Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(uiSpacing.Vocabulary.DetailGap).Children(func() {
						ui.Text(c, e.Word).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(wordColor).MaxLines(2)
						if e.Definition.Pronunciation != "" {
							ui.Text(c, e.Definition.Pronunciation).FontSize(metric("Type/Body")).FontWeight(400).TextColor(pronunciationColor).MaxLines(2)
						}
						if len(e.Definition.Senses) > 0 {
							ui.Text(c, e.Definition.Senses[0].Meaning).FontSize(metric("Type/Body")).FontWeight(400).TextColor(meaningColor).MaxLines(2)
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
				ui.Text(c, tr("没有匹配的词汇")).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).Padding(metric("Space/8"))
			}
		})
	})
}

func (a *application) vocabularyDetail(c *ui.Context, selected *core.Entry, compact bool) {
	muted, secondary := colorToken(c, "Muted"), colorToken(c, "Secondary")
	card := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Gap(metric("Space/16")).
		Padding(metric("Space/20"), metric("Space/24")).Radius(metric("Radius/Card")).
		Background(colorToken(c, "Panel")).Border(1, colorToken(c, "PanelBorder")).
		Shadow(0, 1, 2, 0, colorToken(c, "Shadow").Alpha(.03)).
		Shadow(0, 1, 6, -1, colorToken(c, "Shadow").Alpha(.02)).
		Shadow(0, 2, 4, 0, colorToken(c, "Shadow").Alpha(.02)).
		Clip().Label(tr("词条详情卡片"))
	card.Children(func() {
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
								ui.Column(c).Gap(metric("Space/2")).Margin(metric("Space/4"), 0, 0).Children(func() {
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
