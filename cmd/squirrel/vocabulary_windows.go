//go:build windows

package main

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

// The vocabulary sits on the white page: a fluid word column of separate row
// cards, then an elevated, softly tinted detail panel. Word, pronunciation
// and the first sense stack vertically so narrow columns stay readable.

func (a *application) vocabulary() {
	c := ui.Current()
	w := c.Size().Peek().Width
	compact := w < metric("Layout/CompactBreakpoint")
	s := uiSpacing.Main
	available := w - a.contentInsetX() - s.InsetX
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
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX()), style.Gap(metric("Space/16"))).Children(func() {
		pageHeading(tr("词汇表"), func() {
			ui.Textf(tr("%d 条"), len(a.entries)).Style(style.FontSize(metric("Type/Label")), style.TextColor(colorToken("Muted")))
			export := textButton(tr("导出")).Label(tr("导出 JSON")).Disabled(len(a.entries) == 0).Style(style.Margin(0, -uiSpacing.Controls.ButtonX, 0, 0))
			export.OnClick(func() {
				if a.store == nil {
					return
				}
				p := filepath.Join(a.store.Dir, "vocabulary-export.json")
				if err := a.store.Export(p); err != nil {
					a.status = err.Error()
				} else {
					a.status = tr("已导出：") + p
				}
				a.bump()
			})
		})
		if len(a.entries) == 0 {
			vocabularyNote(tr("还没有收藏的词汇"))
			return
		}
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Gap(metric("Space/24")), style.Align(style.Stretch)).Children(func() {
			if !compact || !a.vocabDetail {
				a.vocabularyList(selected, compact, available)
			}
			if !compact || a.vocabDetail {
				a.vocabularyDetail(selected, compact)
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

func (a *application) vocabularyList(selected *core.Entry, compact bool, available float32) {
	col := ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Gap(metric("Space/8"))).Label(tr("词汇列表"))
	if !compact {
		width := vocabularyListWidth(available)
		col.Style(style.Width(width), style.Basis(width), style.MinWidth(width), style.Grow(0), style.NoShrink(true))
	}
	scrollGutter := metric("Scrollbar/Width") + metric("Space/8")
	col.Children(func() {
		field(&a.search, tr("搜索词汇")).Label(tr("搜索词汇")).Style(
			style.MinHeight(metric("Control/Height")),
			style.Margin(0, scrollGutter, 0, 0),
			style.Background(colorToken("Panel")),
		).OnChange(func() { a.bump() })
		// Reserve a gutter for the scroll bar so its thumb never sits on the
		// word cards; the search field uses the same right inset.
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Gap(uiSpacing.Vocabulary.EntryGap), style.Padding(0, scrollGutter, 0, 0)).Children(func() {
			query := strings.ToLower(strings.TrimSpace(a.search))
			count := 0
			for _, e := range a.entries {
				if query != "" && !strings.Contains(strings.ToLower(entryHaystack(e)), query) {
					continue
				}
				count++
				active := selected != nil && e.ID == selected.ID
				wordColor, pronunciationColor, meaningColor := colorToken("Text"), colorToken("Muted"), colorToken("Secondary")
				rowStyle := []style.Attr{
					style.Padding(uiSpacing.Vocabulary.EntryY, metric("Space/8")),
					style.Radius(metric("Radius/Row")),
					style.Justify(style.Start),
					style.Align(style.Start),
					style.Background(style.Transparent),
				}
				if active {
					rowStyle = append(rowStyle,
						style.Background(colorToken("Active")),
						style.Hover(style.Background(colorToken("ActiveHover"))),
					)
					ink := colorToken("ActiveText")
					wordColor, pronunciationColor, meaningColor = ink, ink.Alpha(.72), ink.Alpha(.88)
				} else {
					rowStyle = append(rowStyle,
						style.Hover(style.Background(colorToken("Hover"))),
						style.Pressed(style.Background(colorToken("Pressed"))),
					)
				}
				entry := e
				b := ui.ButtonBase().Key(entry.ID).Label(tr("词条：") + entry.Word).Style(rowStyle...).FocusRingOffset(-2)
				b.Children(func() {
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(uiSpacing.Vocabulary.DetailGap)).Children(func() {
						ui.Text(entry.Word).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(600), style.TextColor(wordColor), style.MaxLines(2))
						if entry.Definition.Pronunciation != "" {
							ui.Text(entry.Definition.Pronunciation).Style(style.FontSize(metric("Type/Body")), style.FontWeight(400), style.TextColor(pronunciationColor), style.MaxLines(2))
						}
						if len(entry.Definition.Senses) > 0 {
							ui.Text(entry.Definition.Senses[0].Meaning).Style(style.FontSize(metric("Type/Body")), style.FontWeight(400), style.TextColor(meaningColor), style.MaxLines(2))
						}
					})
				})
				b.OnClick(func() {
					a.stopSpeech(a.selectedEntry)
					a.selectedEntry = entry.ID
					a.vocabDetail = true
					a.bump()
				})
			}
			if count == 0 {
				ui.Text(tr("没有匹配的词汇")).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")), style.Padding(metric("Space/8")))
			}
		})
	})
}

func (a *application) vocabularyDetail(selected *core.Entry, compact bool) {
	muted, secondary := colorToken("Muted"), colorToken("Secondary")
	card := ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Gap(metric("Space/16")), style.Padding(metric("Space/20"), metric("Space/24")), style.Radius(metric("Radius/Card")), style.Background(colorToken("Panel")), style.BorderWidth(1), style.BorderColor(colorToken("PanelBorder")), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: colorToken("Shadow").Alpha(.03)}, style.BoxShadow{X: 0, Y: 1, Blur: 6, Spread: -1, Color: colorToken("Shadow").Alpha(.02)}, style.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: 0, Color: colorToken("Shadow").Alpha(.02)}), style.Overflow(style.Clip)).Label(tr("词条详情卡片"))
	card.Children(func() {
		if compact || selected != nil {
			ui.Row().Style(style.MinHeight(uiSpacing.Controls.IconButtonSize), style.Shrink(0), style.Align(style.Center)).Children(func() {
				if compact {
					iconButton("back", tr("返回词汇列表")).Style(style.Margin(0, 0, 0, -metric("Space/8"))).OnClick(func() {
						a.vocabDetail = false
						a.bump()
					})
				}
				ui.Spacer()
				if selected != nil {
					e := *selected
					iconButton("copy", tr("复制")).OnClick(func() {
						s := translation{dictionary: &e.Definition}
						mygo.Clipboard.WriteText(s.copyText())
						a.status = tr("已复制")
						a.bump()
					})
					iconButton("trash", tr("移除词条")).Tooltip(tr("移除")).OnClick(func() {
						a.removeEntry(e.ID)
					})
				}
			})
		}
		if selected == nil {
			vocabularyNote(tr("选择一个词条"))
			return
		}
		e := *selected
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.MaxWidth(metric("Layout/SettingsMaxWidth")), style.Gap(metric("Space/24"))).Children(func() {
				// Headword group: word, pronunciation and classification, tight.
				ui.Column().Style(style.Gap(metric("Space/4")), style.Align(style.Start)).Children(func() {
					ui.Row().Style(style.Gap(metric("Space/4")), style.Align(style.Center)).Children(func() {
						ui.Text(e.Word).Style(style.FontSize(metric("Type/Word")), style.FontWeight(style.Bold), style.Shrink(1), style.MinWidth(0)).Selectable()
						a.speechButton(e.ID, e.Word, e.SourceLanguage, a.window, func(message string) {
							a.status = message
							a.bump()
						}, metric("Type/Word"))
					})
					if e.Definition.Pronunciation != "" {
						ui.Text(e.Definition.Pronunciation).Style(style.FontSize(metric("Type/Reading")), style.TextColor(secondary)).Selectable()
					} else {
						textButton(tr("补充音标")).Style(style.Margin(0, 0, 0, -uiSpacing.Controls.ButtonX)).OnClick(func() {
							a.openStored(e).run()
						})
					}
					meta := tr(core.ModeLabel(e.LexicalKind()))
					if e.SourceLanguage != "" && e.TargetLanguage != "" {
						meta += " · " + e.SourceLanguage + " → " + e.TargetLanguage
					}
					ui.Text(meta).Style(style.FontSize(metric("Type/Label")), style.TextColor(muted))
				})
				// Senses: label, meaning, then usage and examples as one unit.
				ui.Column().Style(style.Gap(metric("Space/20"))).Children(func() {
					for _, sense := range e.Definition.Senses {
						ui.Column().Style(style.Gap(metric("Space/4"))).Selectable().Children(func() {
							label := sense.PartOfSpeech
							if sense.InContext {
								label += tr(" · 当前语境")
							}
							if label != "" {
								ui.Text(tr(label)).Style(style.FontSize(metric("Type/Label")), style.TextColor(muted))
							}
							ui.Text(sense.Meaning).Style(style.FontSize(metric("Type/Reading")))
							if sense.Usage != "" {
								ui.Text(sense.Usage).Style(style.FontSize(metric("Type/Body")), style.TextColor(secondary))
							}
							for _, example := range sense.Examples {
								ui.Column().Style(style.Gap(metric("Space/2")), style.Margin(metric("Space/4"), 0, 0)).Children(func() {
									ui.Text(example.Text).Style(style.FontSize(metric("Type/Body")))
									if example.Translation != "" {
										ui.Text(example.Translation).Style(style.FontSize(metric("Type/Body")), style.TextColor(muted))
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
					ui.Column().Style(style.Gap(metric("Space/4"))).Children(func() {
						ui.Text(part[0]).Style(style.FontSize(metric("Type/Label")), style.TextColor(muted))
						ui.Text(part[1]).Style(style.FontSize(metric("Type/Body")), style.TextColor(secondary)).Selectable()
					})
				}
			})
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
		a.bump()
		return
	}
	a.entries, _ = a.store.List()
	a.selectedEntry = ""
	a.vocabDetail = false
	a.status = tr("已从词汇表移除")
	a.bump()
	for _, session := range a.sessions {
		if session != nil && !session.closed && session.window != nil {
			session.window.Update(func() { session.bump() })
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
func vocabularyNote(text string) {
	ui.Text(text).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")))
}
