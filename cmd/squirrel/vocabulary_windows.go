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

// Pure dictionary layout: a narrow, fixed-track word column on the left and a
// wide typographic detail pane on the right, using only application tokens.

func (a *application) vocabulary() {
	c := ui.Current()
	w := c.Size().Peek().Width
	s := uiSpacing.Main
	available := max(float32(240), w-a.contentInsetX()-s.InsetX)
	compact := available < metric("Layout/CompactBreakpoint")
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
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX()), style.Gap(metric("Space/16")), style.Background(colorToken("Canvas"))).Children(func() {
		ui.Row().Style(style.MinHeight(metric("Control/Height")), style.Shrink(0), style.Align(style.Center), style.Gap(metric("Space/8"))).Children(func() {
			ui.Text(tr("词汇表")).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")), style.SingleLine(true))
			ui.Textf(tr("%d 条"), len(a.entries)).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")), style.SingleLine(true))
			ui.Spacer()
			export := textButton(tr("导出"), "download").Label(tr("导出 JSON")).Disabled(len(a.entries) == 0).Style(style.Margin(0, -uiSpacing.Controls.ButtonX, 0, 0))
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
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(metric("Space/12"))).Children(func() {
				ui.Text(tr("还没有收藏的词汇")).Style(style.FontSize(metric("Type/Reading")), style.TextColor(colorToken("Secondary")))
				textButton(tr("翻译"), "arrow").OnClick(func() {
					a.tab = 0
					a.status = ""
					a.bump()
				})
			})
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

const vocabularyListShare = .30

// vocabularyListWidth keeps the left column narrow and proportional, while the
// detail pane takes all remaining width.
func vocabularyListWidth(available float32) float32 {
	return min(metric("Layout/VocabularyListWidth"), max(metric("Layout/VocabularyListMinWidth"), available*vocabularyListShare))
}

func (a *application) vocabularyList(selected *core.Entry, compact bool, available float32) {
	col := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Height(style.Fill), style.Gap(metric("Space/8"))).Label(tr("词汇列表"))
	if !compact {
		width := vocabularyListWidth(available)
		col.Style(style.Width(width), style.Basis(width), style.MinWidth(width), style.Grow(0), style.NoShrink(true))
	}
	gutter := metric("Scrollbar/Width") + metric("Space/12")
	col.Children(func() {
		searchBox := ui.Row().Style(
			style.MinHeight(metric("Control/Height")), style.Margin(0, gutter+metric("Space/4"), 0, metric("Space/4")), style.Shrink(0),
			style.Padding(metric("Space/2"), metric("Space/8")),
			style.Radius(metric("Radius/Control")), style.Background(colorToken("Surface")),
			style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1),
			style.Hover(style.BorderColor(colorToken("Border"))),
			style.Align(style.Center), style.Gap(metric("Space/8")),
		)
		searchBox.Children(func() {
			ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size")), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				drawIcon(p, r, "search", colorToken("Muted"))
			})
			field(&a.search, tr("搜索词汇")).Label(tr("搜索词汇")).Style(
				style.Grow(1), style.Basis(0), style.MinWidth(0),
				style.MinHeight(metric("Control/Height")), style.Background(style.Transparent),
				style.Padding(metric("Space/2"), metric("Space/4")),
			).OnChange(func() { a.bump() })
		})
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Padding(0, gutter, 0, 0)).Children(func() {
			ui.Column().Style(style.Gap(uiSpacing.Vocabulary.EntryGap), style.Padding(metric("Space/4"), metric("Space/4"), metric("Space/4"), metric("Space/4"))).Children(func() {
				query := strings.ToLower(strings.TrimSpace(a.search))
				count := 0
				for _, e := range a.entries {
					if query != "" && !strings.Contains(strings.ToLower(entryHaystack(e)), query) {
						continue
					}
					count++
					active := selected != nil && e.ID == selected.ID
					row := a.vocabularyRow(e, active)
					entry := e
					row.OnClick(func() {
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
	})
}

func (a *application) vocabularyRow(entry core.Entry, active bool) ui.Element {
	wordColor, meaningColor := colorToken("Text"), colorToken("Secondary")
	attrs := []style.Attr{
		style.MinHeight(metric("Control/Height") + metric("Space/20")),
		style.Padding(metric("Space/8"), metric("Space/12")),
		style.Radius(metric("Radius/Row")),
		style.Justify(style.Start), style.Align(style.Start), style.NoShrink(false),
		style.Background(style.Transparent),
	}
	if active {
		attrs = append(attrs,
			style.Background(colorToken("Active")),
			style.Hover(style.Background(colorToken("ActiveHover"))),
			style.Pressed(style.Background(colorToken("ActiveHover"))),
		)
		wordColor, meaningColor = colorToken("ActiveText"), colorToken("ActiveText")
	} else {
		attrs = append(attrs,
			style.Hover(style.Background(colorToken("Hover"))),
			style.Pressed(style.Background(colorToken("Pressed"))),
		)
	}
	b := ui.ButtonBase().Key(entry.ID).Label(tr("词条：") + entry.Word).Style(attrs...).FocusRingOffset(-2)
	b.Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(uiSpacing.Vocabulary.DetailGap)).Children(func() {
			ui.Text(entry.Word).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(600), style.TextColor(wordColor), style.SingleLine(true))
			if len(entry.Definition.Senses) > 0 {
				ui.Text(entry.Definition.Senses[0].Meaning).Style(style.FontSize(metric("Type/Body")), style.TextColor(meaningColor), style.MaxLines(1))
			}
		})
	})
	return b
}

func (a *application) vocabularyDetail(selected *core.Entry, compact bool) {
	card := ui.Column().Style(
		style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Height(style.Fill),
		style.Gap(metric("Space/16")), style.Padding(metric("Space/20"), metric("Space/24")),
		style.Radius(metric("Radius/Card")), style.Background(colorToken("Surface")),
		style.BorderWidth(1), style.BorderColor(colorToken("PanelBorder")), style.Overflow(style.Clip),
	).Label(tr("词条详情卡片"))
	card.Children(func() {
		if compact {
			back := textButton(tr("返回词汇列表"), "back").Style(style.Shrink(0), style.AlignSelf(style.Start), style.Margin(0, 0, 0, -uiSpacing.Controls.ButtonX))
			back.OnClick(func() {
				a.stopSpeech(a.selectedEntry)
				a.vocabDetail = false
				a.bump()
			})
		}
		if selected == nil {
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Text(tr("选择一个词条")).Style(style.FontSize(metric("Type/Reading")), style.TextColor(colorToken("Muted")))
			})
			return
		}
		e := *selected
		ui.Column().Style(style.Gap(metric("Space/4")), style.Shrink(0)).Children(func() {
			ui.Row().Style(style.Gap(metric("Space/4")), style.Align(style.Center)).Children(func() {
				ui.Text(e.Word).Style(style.FontSize(metric("Type/Word")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")), style.Shrink(1), style.MinWidth(0)).Selectable()
				a.speechButton(e.ID, e.Word, e.SourceLanguage, a.window, func(message string) {
					a.status = message
					a.bump()
				}, metric("Type/Word"))
			})
			if e.Definition.Pronunciation != "" {
				ui.Text(e.Definition.Pronunciation).Style(style.FontSize(metric("Type/Reading")), style.TextColor(colorToken("Secondary"))).Selectable()
			}
			meta := tr(core.ModeLabel(e.LexicalKind()))
			if e.SourceLanguage != "" && e.TargetLanguage != "" {
				meta += " · " + e.SourceLanguage + " → " + e.TargetLanguage
			}
			ui.Text(meta).Style(style.FontSize(metric("Type/Label")), style.TextColor(colorToken("Muted")), style.SingleLine(true))
		})
		ui.Divider().Style(style.Shrink(0))
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(metric("Space/20")), style.Padding(0, metric("Scrollbar/Width"), metric("Space/8"), 0)).Children(func() {
				if len(e.Definition.Senses) > 0 {
					ui.Column().Style(style.Gap(metric("Space/16")), style.Align(style.Stretch)).Children(func() {
						for i, sense := range e.Definition.Senses {
							if i > 0 {
								ui.Divider()
							}
							vocabularySense(sense)
						}
					})
				}
				for _, part := range [][2]string{{tr("语境"), e.Context}, {tr("备注"), e.Note}} {
					if part[1] == "" {
						continue
					}
					ui.Column().Style(style.Gap(metric("Space/4")), style.Align(style.Stretch)).Children(func() {
						ui.Text(part[0]).Style(style.FontSize(metric("Type/Label")), style.FontWeight(600), style.TextColor(colorToken("Muted")))
						ui.Text(part[1]).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Secondary"))).Selectable()
					})
				}
			})
		})
		ui.Column().Style(style.Gap(metric("Space/8")), style.Shrink(0)).Children(func() {
			ui.Divider()
			ui.Row().Style(style.Gap(metric("Space/4")), style.Align(style.Center)).Children(func() {
				textButton(tr("复制"), "copy").OnClick(func() {
					s := translation{dictionary: &e.Definition}
					mygo.Clipboard.WriteText(s.copyText())
					a.status = tr("已复制")
					a.bump()
				})
				textButton(tr("浮窗查看")).OnClick(func() {
					a.openStored(e)
				})
				if e.Definition.Pronunciation == "" {
					textButton(tr("补充音标")).OnClick(func() {
						a.openStored(e).run()
					})
				}
				ui.Spacer()
				dangerButton(tr("移除")).Label(tr("移除词条")).OnClick(func() {
					a.removeEntry(e.ID)
				})
			})
		})
	})
}

func vocabularySense(sense core.Sense) {
	ui.Column().Style(style.Gap(metric("Space/8")), style.Align(style.Stretch)).Selectable().Children(func() {
		label := sense.PartOfSpeech
		if sense.InContext {
			if label != "" {
				label += " · "
			}
			label += tr("当前语境")
		}
		if label != "" {
			ui.Text(tr(label)).Style(style.FontSize(metric("Type/Label")), style.FontWeight(600), style.TextColor(colorToken("Muted")))
		}
		ui.Text(sense.Meaning).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(600), style.TextColor(colorToken("Text")))
		if sense.Usage != "" {
			ui.Text(sense.Usage).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Secondary")))
		}
		if len(sense.Examples) > 0 {
			ui.Column().Style(style.Gap(metric("Space/8")), style.Padding(metric("Space/4"), 0, 0, 0), style.Align(style.Stretch)).Children(func() {
				for _, example := range sense.Examples {
					ui.Row().Style(style.Gap(metric("Space/12")), style.Align(style.Stretch)).Children(func() {
						ui.Box().Style(style.Width(metric("Space/2")), style.MinWidth(metric("Space/2")), style.Radius(metric("Space/1")), style.Background(colorToken("Rule")))
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/2"))).Children(func() {
							ui.Text(example.Text).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Text")))
							if example.Translation != "" {
								ui.Text(example.Translation).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")))
							}
						})
					})
				}
			})
		}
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
