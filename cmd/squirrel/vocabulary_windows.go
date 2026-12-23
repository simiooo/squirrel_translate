//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/review"
)

const (
	vocabFilterAll = iota
	vocabFilterNew
	vocabFilterLearning
	vocabFilterMastered
)

type vocabButtonKind uint8

const (
	vocabButtonPrimary vocabButtonKind = iota
	vocabButtonSoft
	vocabButtonSurface
)

type vocabAccent struct {
	solid, on, soft, ink, border style.Color
}

type vocabStageVisual struct {
	label, icon string
	accent      vocabAccent
}

func vocabularyAccentAt(index int) vocabAccent {
	switch index % 3 {
	case 1:
		return vocabAccent{
			colorToken("GameMint"), colorToken("GameMintOn"),
			colorToken("GameMintSoft"), colorToken("GameMintInk"), colorToken("GameMintBorder"),
		}
	case 2:
		return vocabAccent{
			colorToken("GameAmber"), colorToken("GameAmberOn"),
			colorToken("GameAmberSoft"), colorToken("GameAmberInk"), colorToken("GameAmberBorder"),
		}
	default:
		return vocabAccent{
			colorToken("GamePrimary"), colorToken("GamePrimaryOn"),
			colorToken("GamePrimarySoft"), colorToken("GamePrimaryInk"), colorToken("GamePrimaryBorder"),
		}
	}
}

func vocabularyStrength(e core.Entry) int {
	if e.Review == nil {
		return 0
	}
	switch stability := e.Review.Stability; {
	case stability >= 14:
		return 4
	case stability >= 5:
		return 3
	case stability >= 1.5:
		return 2
	default:
		return 1
	}
}

func vocabularyStage(e core.Entry) int {
	if e.Review == nil {
		return 0
	}
	if vocabularyStrength(e) >= 4 {
		return 2
	}
	return 1
}

func vocabularyMatchesFilter(e core.Entry, filter int) bool {
	switch filter {
	case vocabFilterNew:
		return e.Review == nil
	case vocabFilterLearning:
		return e.Review != nil && vocabularyStrength(e) < 4
	case vocabFilterMastered:
		return vocabularyStrength(e) >= 4
	default:
		return true
	}
}

func vocabularyStageVisual(e core.Entry) vocabStageVisual {
	switch vocabularyStage(e) {
	case 0:
		return vocabStageVisual{tr("新词"), "sparkles", vocabAccent{
			colorToken("GameAmber"), colorToken("GameAmberOn"),
			colorToken("GameAmberSoft"), colorToken("GameAmberInk"), colorToken("GameAmberBorder"),
		}}
	case 1:
		return vocabStageVisual{tr("复习中"), "refresh", vocabularyAccentAt(0)}
	default:
		return vocabStageVisual{tr("已掌握"), "check", vocabularyAccentAt(1)}
	}
}

func vocabularyRadius() float32 {
	return metric("Radius/Control") + metric("Space/2")
}

func (a *application) vocabularyStats(now time.Time) (due, newWords, learned, mastered int) {
	for _, e := range a.entries {
		if e.Review == nil {
			newWords++
		} else {
			learned++
			if review.DayDiff(now, e.Review.Due) >= 0 {
				due++
			}
		}
		if vocabularyStrength(e) >= 4 {
			mastered++
		}
	}
	return due, newWords, learned, mastered
}

func (a *application) vocabulary() {
	c := ui.Current()
	w := c.Size().Peek().Width
	s := uiSpacing.Main
	available := max(float32(240), w-s.InsetX-a.contentInsetX())
	pageW := min(metric("Layout/VocabularyMaxWidth"), available)
	compact := pageW < metric("Layout/CompactBreakpoint")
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
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX()), style.Gap(metric("Space/12")), style.Background(colorToken("Canvas"))).Children(func() {
		ui.Row().Style(style.Justify(style.Center), style.Align(style.Start), style.Shrink(0)).Children(func() {
			ui.Row().Style(style.Width(pageW), style.MinHeight(metric("Control/Height")+metric("Space/8")), style.Align(style.Center), style.Gap(metric("Space/8"))).Children(func() {
				ui.Text(tr("词汇表")).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")), style.SingleLine(true))
				studyPill("book", fmt.Sprintf(tr("%d 条"), len(a.entries)), colorToken("GamePrimaryInk"), colorToken("GamePrimarySoft")).
					Label(tr("词汇总数"))
				ui.Spacer()
				if a.overview.Streak > 0 {
					studyPillWithBorder("flame", fmt.Sprintf(tr("连续 %d 天"), a.overview.Streak), colorToken("GameAmberInk"), colorToken("GameAmberSoft"), colorToken("GameAmberBorder")).
						Label(tr("连续学习天数"))
				}
				export := vocabularyButton(tr("导出"), "download", vocabButtonSurface)
				export.Label(tr("导出 JSON")).Disabled(len(a.entries) == 0)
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
		})
		if len(a.entries) == 0 {
			a.vocabularyEmptyState(pageW)
			return
		}
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Justify(style.Center), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Width(pageW), style.Height(style.Fill), style.MinHeight(0), style.Gap(metric("Space/12"))).Children(func() {
				if !compact || !a.vocabDetail {
					a.vocabularyHero(pageW)
					if !compact {
						a.vocabularyStatStrip(pageW)
					}
				}
				ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Gap(metric("Space/16")), style.Align(style.Stretch)).Children(func() {
					if !compact || !a.vocabDetail {
						a.vocabularyList(selected, compact)
					}
					if !compact || a.vocabDetail {
						a.vocabularyDetail(selected, compact)
					}
				})
			})
		})
	})
}

func (a *application) vocabularyEmptyState(pageW float32) {
	ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Justify(style.Center), style.Align(style.Start), style.Padding(metric("Space/24"), 0)).Children(func() {
		card := ui.Column().Style(style.Width(min(pageW, metric("Layout/SettingsMaxWidth"))), style.Padding(metric("Space/32")), style.Radius(metric("Radius/Card")), style.Background(colorToken("Surface")), style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1.5, 1.5, 4, 1.5), style.Align(style.Center), style.Gap(metric("Space/16")))
		card.Children(func() {
			badge := ui.Row().Style(style.Width(metric("Space/48")+metric("Space/32")), style.Height(metric("Space/48")+metric("Space/32")), style.Radius(metric("Radius/Card")), style.Background(colorToken("GamePrimarySoft")), style.Align(style.Center), style.Justify(style.Center))
			badge.Children(func() {
				ui.Box().Style(style.Width(metric("Space/32")), style.Height(metric("Space/32"))).Draw(func(p *ui.Painter, r ui.Rect) {
					studyGlyphIcon(p, r, "book", colorToken("GamePrimaryInk"))
				})
			})
			ui.Text(tr("还没有收藏的词汇")).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")))
			ui.Text(tr("翻译时收藏单词，它们会出现在这里，变成你的长期记忆。")).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")), style.TextAlign(style.Center), style.MaxWidth(metric("Layout/IntroMaxWidth")))
			btn := vocabularyButton(tr("去翻译"), "arrow", vocabButtonPrimary)
			btn.OnClick(func() {
				a.tab = 0
				a.status = ""
				a.bump()
			})
		})
	})
}

func (a *application) vocabularyHero(pageW float32) {
	due, _, learned, mastered := a.vocabularyStats(time.Now())
	total := len(a.entries)
	progress := float32(0)
	if total > 0 {
		progress = float32(learned) / float32(total)
	}
	title := tr("词汇量正在悄悄增长")
	if due > 0 {
		title = fmt.Sprintf(tr("还有 %d 个词等你复习"), due)
	}
	hero := ui.Column().Style(
		style.Padding(metric("Space/16"), metric("Space/20")), style.Radius(metric("Radius/Card")),
		style.Background(colorToken("GamePrimary")), style.BorderColor(colorToken("GamePrimaryPressed")),
		style.BorderWidth(1.5, 1.5, 5, 1.5), style.Gap(metric("Space/12")), style.Shrink(0),
	).Label(tr("词汇学习进度"))
	hero.Children(func() {
		ui.Row().Style(style.Gap(metric("Space/16")), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/8"))).Children(func() {
				ui.Row().Children(func() {
					studyPill("sparkles", tr("单词收藏册"), colorToken("GamePrimaryOn"), colorToken("GamePrimaryHover"))
				})
				ui.Text(title).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(colorToken("GamePrimaryOn")), style.MaxLines(2))
				ui.Textf(tr("已学习 %d / %d · 已掌握 %d"), learned, total, mastered).Style(style.FontSize(metric("Type/Body")), style.FontWeight(600), style.TextColor(colorToken("GamePrimaryOn").Alpha(.9)), style.SingleLine(true))
				ui.Row().Style(style.Gap(metric("Space/12")), style.Align(style.Center)).Children(func() {
					bar := ui.Row().Style(style.Grow(1), style.Height(metric("Space/8")), style.Radius(metric("Space/4")), style.Background(colorToken("GamePrimaryOn").Alpha(.24)))
					bar.Children(func() {
						minFill := float32(0)
						if progress > 0 {
							minFill = metric("Space/8")
						}
						ui.Box().Style(style.Height(metric("Space/8")), style.Radius(metric("Space/4")), style.Background(colorToken("GamePrimaryOn")), style.Width(style.Percent(progress*100)), style.MinWidth(minFill))
					})
					ui.Textf("%d%%", int(progress*100+.5)).Style(style.FontSize(metric("Type/Label")), style.FontWeight(800), style.TextColor(colorToken("GamePrimaryOn")), style.MinWidth(metric("Space/32")), style.TextAlign(style.End))
				})
			})
			if pageW >= metric("Layout/CompactBreakpoint")-metric("Space/48") {
				ui.Box().Style(style.Width(metric("Space/48")+metric("Space/24")), style.Height(metric("Space/48")+metric("Space/24")), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, colorToken("GamePrimaryOn").Alpha(.18), r.W/2.4)
					inset := r.W * .22
					studyGlyphIcon(p, ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, "graduation-cap", colorToken("GamePrimaryOn"))
				})
			}
			cta := vocabularyButton(tr("开始学习"), "arrow", vocabButtonSoft)
			cta.OnClick(func() {
				a.tab = 2
				a.reviewDirty = true
				a.status = ""
				a.bump()
			})
		})
	})
}

func (a *application) vocabularyStatStrip(pageW float32) {
	due, newWords, _, mastered := a.vocabularyStats(time.Now())
	stats := []struct {
		icon, label, value string
		index              int
	}{
		{"refresh", tr("待复习"), fmt.Sprint(due), 2},
		{"sparkles", tr("新词"), fmt.Sprint(newWords), 0},
		{"check", tr("已掌握"), fmt.Sprint(mastered), 1},
	}
	wrap := ui.Row().Style(style.Gap(metric("Space/12")), style.Align(style.Stretch), style.Shrink(0))
	if pageW < metric("Layout/PaneBreakpoint") {
		wrap.Style(style.Gap(metric("Space/8")))
	}
	wrap.Children(func() {
		for _, stat := range stats {
			stat := stat
			accent := vocabularyAccentAt(stat.index)
			card := ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(metric("Space/8"), metric("Space/12")), style.Radius(vocabularyRadius()), style.Background(colorToken("Surface")), style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1.25, 1.25, 3, 1.25), style.Gap(metric("Space/8")), style.Align(style.Center))
			card.Children(func() {
				tile := ui.Row().Style(style.Width(metric("Space/32")+metric("Space/4")), style.Height(metric("Space/32")+metric("Space/4")), style.NoShrink(true), style.Radius(metric("Radius/Control")), style.Background(accent.solid), style.Align(style.Center), style.Justify(style.Center))
				tile.Children(func() {
					ui.Box().Style(style.Width(metric("Space/16")+metric("Space/4")), style.Height(metric("Space/16")+metric("Space/4"))).Draw(func(p *ui.Painter, r ui.Rect) {
						studyGlyphIcon(p, r, stat.icon, accent.on)
					})
				})
				ui.Column().Style(style.MinWidth(0), style.Gap(metric("Space/1"))).Children(func() {
					ui.Text(stat.value).Style(style.FontSize(metric("Type/Title")), style.FontWeight(800), style.TextColor(colorToken("Text")), style.SingleLine(true))
					ui.Text(stat.label).Style(style.FontSize(metric("Type/Caption")), style.FontWeight(600), style.TextColor(colorToken("Muted")), style.SingleLine(true))
				})
			})
		}
	})
}

func vocabularyButton(label, icon string, kind vocabButtonKind, disabled ...bool) ui.Element {
	isDisabled := len(disabled) > 0 && disabled[0]
	radius := metric("Radius/Control")
	height := metric("Control/Height") + metric("Space/8")
	bg, hoverBg, pressedBg := colorToken("Surface"), colorToken("GamePrimarySoft"), colorToken("GamePrimarySoftHover")
	fg, border := colorToken("Text"), colorToken("PanelBorder")
	hoverBorder := colorToken("GamePrimaryBorder")
	switch kind {
	case vocabButtonPrimary:
		bg, hoverBg, pressedBg = colorToken("GamePrimary"), colorToken("GamePrimaryHover"), colorToken("GamePrimaryPressed")
		fg, border, hoverBorder = colorToken("GamePrimaryOn"), colorToken("GamePrimaryPressed"), colorToken("GamePrimaryPressed")
	case vocabButtonSoft:
		bg, hoverBg, pressedBg = colorToken("GamePrimarySoft"), colorToken("GamePrimarySoftHover"), colorToken("GamePrimarySoftHover")
		fg, border, hoverBorder = colorToken("GamePrimaryInk"), colorToken("GamePrimaryBorder"), colorToken("GamePrimaryInk")
	}
	if isDisabled {
		bg, border = colorToken("Panel"), colorToken("PanelBorder")
		fg = colorToken("Disabled")
	}
	attrs := []style.Attr{
		style.MinHeight(height), style.Height(height), style.Radius(radius),
		style.Padding(0, metric("Space/12")), style.Gap(metric("Space/8")),
		style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		style.Background(bg), style.BorderColor(border), style.BorderWidth(1.25, 1.25, 4, 1.25),
	}
	if !isDisabled {
		attrs = append(attrs,
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}, Colors: true, Pose: true}),
			style.Hover(style.Background(hoverBg), style.BorderColor(hoverBorder), style.Y(-1)),
			style.FocusVisible(style.Background(hoverBg), style.BorderColor(hoverBorder), style.Y(-1)),
			style.Pressed(style.Background(pressedBg), style.Scale(.97), style.Y(1)),
		)
	}
	b := ui.ButtonBase().Label(label).Tooltip(label).Style(attrs...).FocusRingOffset(2).Disabled(isDisabled)
	b.Children(func() {
		if icon != "" {
			ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size")), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				drawIcon(p, r, icon, fg)
			})
		}
		ui.Text(label).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(fg), style.SingleLine(true))
	})
	return b
}

func vocabularyIconButton(icon, label string, danger bool) ui.Element {
	size := metric("Control/Height") + metric("Space/8")
	hoverBg, activeIcon := colorToken("GamePrimarySoft"), colorToken("GamePrimaryInk")
	baseIcon := colorToken("Secondary")
	if danger {
		hoverBg, activeIcon, baseIcon = colorToken("DangerHover"), colorToken("Danger"), colorToken("Danger")
	}
	b := ui.ButtonBase().Label(label).Tooltip(label).Style(
		style.Width(size), style.Height(size), style.MinWidth(size), style.NoShrink(true),
		style.Radius(metric("Radius/Control")), style.Padding(0),
		style.Background(colorToken("Surface")), style.BorderColor(colorToken("PanelBorder")),
		style.BorderWidth(1.25, 1.25, 3, 1.25),
		style.Hover(style.Background(hoverBg), style.BorderColor(activeIcon)),
		style.FocusVisible(style.Background(hoverBg), style.BorderColor(activeIcon)),
		style.Pressed(style.Y(1), style.Scale(.94)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}, Colors: true, Pose: true}),
	).FocusRingOffset(2)
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := baseIcon
		if p.Disabled() {
			c = colorToken("Disabled")
		} else if p.Hovered() || p.Pressed() || b.FocusVisible() {
			c = activeIcon
		}
		drawIcon(p, r, icon, c)
	})
	return b
}

func vocabularyFilterChip(accessibleLabel, label string, filter, current int) ui.Element {
	active := filter == current
	bg, border, fg := colorToken("Surface"), colorToken("PanelBorder"), colorToken("Secondary")
	if active {
		bg, border, fg = colorToken("GamePrimary"), colorToken("GamePrimaryPressed"), colorToken("GamePrimaryOn")
	}
	attrs := []style.Attr{
		style.Grow(1), style.Basis(0), style.MinWidth(0),
		style.MinHeight(metric("Control/Height") + metric("Space/4")),
		style.Padding(metric("Space/4"), metric("Space/4")),
		style.Radius(metric("Radius/Control")),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(bg), style.BorderColor(border), style.BorderWidth(1.25, 1.25, 3, 1.25),
	}
	if active {
		attrs = append(attrs, style.Y(-1))
	} else {
		attrs = append(attrs,
			style.Hover(style.Background(colorToken("GamePrimarySoft")), style.BorderColor(colorToken("GamePrimaryBorder")), style.Y(-1)),
			style.FocusVisible(style.Background(colorToken("GamePrimarySoft")), style.BorderColor(colorToken("GamePrimaryBorder")), style.Y(-1)),
		)
	}
	attrs = append(attrs,
		style.Pressed(style.Scale(.96), style.Y(1)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}, Colors: true, Pose: true}),
	)
	b := ui.ButtonBase().Label(accessibleLabel).Style(attrs...).FocusRingOffset(2)
	b.Children(func() {
		ui.Text(label).Style(style.FontSize(metric("Type/Caption")), style.FontWeight(700), style.TextColor(fg), style.SingleLine(true))
	})
	return b
}

func vocabularyStrengthBar(strength int, height float32) ui.Element {
	fill := colorToken("GameAmber")
	if strength >= 4 {
		fill = colorToken("GameMint")
	} else if strength >= 2 {
		fill = colorToken("GamePrimary")
	}
	row := ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/4")), style.Height(height), style.Align(style.Stretch))
	row.Children(func() {
		for i := 0; i < 4; i++ {
			color := colorToken("PanelBorder")
			if i < strength {
				color = fill
			}
			ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(height), style.Radius(metric("Space/2")), style.Background(color))
		}
	})
	return row
}

func (a *application) vocabularyList(selected *core.Entry, compact bool) {
	col := ui.Column().Style(
		style.Grow(.94), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Height(style.Fill),
		style.Gap(metric("Space/8")),
	).Label(tr("词汇列表"))
	if compact {
		col.Style(style.Grow(1), style.Basis(0))
	}
	col.Children(func() {
		gutter := metric("Scrollbar/Width") + metric("Space/8")
		searchBox := ui.Row().Style(
			style.MinHeight(metric("Control/Height")+metric("Space/12")), style.Shrink(0),
			style.Margin(0, gutter, 0, 0),
			style.Padding(metric("Space/4"), metric("Space/8")),
			style.Radius(vocabularyRadius()), style.Background(colorToken("Surface")),
			style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1.5, 1.5, 3, 1.5),
			style.Hover(style.BorderColor(colorToken("GamePrimaryBorder"))),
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
			if a.search != "" {
				clear := vocabularyIconButton("close", tr("清除搜索"), false)
				clear.Style(style.Width(metric("Control/Height")), style.Height(metric("Control/Height")), style.MinWidth(metric("Control/Height")), style.BorderWidth(0))
				clear.OnClick(func() {
					a.search = ""
					a.bump()
				})
			}
		})
		chips := []struct {
			label  string
			filter int
		}{
			{tr("全部"), vocabFilterAll},
			{tr("新词"), vocabFilterNew},
			{tr("复习中"), vocabFilterLearning},
			{tr("已掌握"), vocabFilterMastered},
		}
		ui.Row().Style(style.Gap(metric("Space/4")), style.Shrink(0), style.Margin(0, gutter, 0, 0), style.Align(style.Center)).Children(func() {
			for _, chip := range chips {
				chip := chip
				b := vocabularyFilterChip(tr("筛选词条")+"："+chip.label, chip.label, chip.filter, a.vocabFilter)
				b.OnClick(func() {
					a.vocabFilter = chip.filter
					a.bump()
				})
			}
		})
		scroll := ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Padding(0, gutter, 0, 0))
		scroll.Children(func() {
			ui.Column().Style(style.Gap(metric("Space/8")), style.Padding(0, 0, metric("Space/8"), 0)).Children(func() {
				query := strings.ToLower(strings.TrimSpace(a.search))
				count := 0
				for _, e := range a.entries {
					if !vocabularyMatchesFilter(e, a.vocabFilter) || (query != "" && !strings.Contains(strings.ToLower(entryHaystack(e)), query)) {
						continue
					}
					count++
					active := selected != nil && e.ID == selected.ID
					card := a.vocabularyWordCard(e, active)
					card.OnClick(func() {
						a.stopSpeech(a.selectedEntry)
						a.selectedEntry = e.ID
						a.vocabDetail = true
						a.bump()
					})
				}
				if count == 0 {
					vocabularyEmptyMatch()
				}
			})
		})
	})
}

func (a *application) vocabularyWordCard(entry core.Entry, active bool) ui.Element {
	visual := vocabularyStageVisual(entry)
	bg, border := colorToken("Surface"), colorToken("PanelBorder")
	borderWidth := style.BorderWidth(1.25, 1.25, 4, 1.25)
	if active {
		bg, border = colorToken("GamePrimarySoft"), colorToken("GamePrimary")
		borderWidth = style.BorderWidth(2, 2, 4, 2)
	}
	attrs := []style.Attr{
		style.MinHeight(metric("Space/48") + metric("Space/32")),
		style.Padding(metric("Space/12")), style.Radius(vocabularyRadius()),
		style.Align(style.Center), style.Justify(style.Start), style.NoShrink(false),
		style.Background(bg), style.BorderColor(border), borderWidth,
		style.Hover(style.Background(colorToken("GamePrimarySoft")), style.BorderColor(colorToken("GamePrimary")), style.Y(-2)),
		style.FocusVisible(style.Background(colorToken("GamePrimarySoft")), style.BorderColor(colorToken("GamePrimary")), style.Y(-2)),
		style.Pressed(style.Background(colorToken("GamePrimarySoftHover")), style.Scale(.99), style.Y(1)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}, Colors: true, Pose: true}),
	}
	b := ui.ButtonBase().Key(entry.ID).Label(tr("词条：") + entry.Word).Style(attrs...).FocusRingOffset(2)
	b.Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(metric("Space/12"))).Children(func() {
			tile := ui.Row().Style(style.Width(metric("Space/32")+metric("Space/8")), style.Height(metric("Space/32")+metric("Space/8")), style.NoShrink(true), style.Radius(metric("Radius/Control")), style.Background(visual.accent.solid), style.Align(style.Center), style.Justify(style.Center))
			tile.Children(func() {
				ui.Box().Style(style.Width(metric("Space/20")), style.Height(metric("Space/20"))).Draw(func(p *ui.Painter, r ui.Rect) {
					studyGlyphIcon(p, r, visual.icon, visual.accent.on)
				})
			})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/4"))).Children(func() {
				ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
					ui.Text(entry.Word).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(700), style.TextColor(colorToken("Text")), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					studyPill("", visual.label, visual.accent.ink, visual.accent.soft)
				})
				if entry.Definition.Pronunciation != "" {
					ui.Text(entry.Definition.Pronunciation).Style(style.FontSize(metric("Type/Label")), style.TextColor(colorToken("Muted")), style.MaxLines(1))
				}
				if len(entry.Definition.Senses) > 0 {
					ui.Text(entry.Definition.Senses[0].Meaning).Style(style.FontSize(metric("Type/Body")), style.FontWeight(500), style.TextColor(colorToken("Secondary")), style.MaxLines(2))
				}
				ui.Row().Style(style.Padding(metric("Space/4"), 0, 0, 0)).Children(func() {
					vocabularyStrengthBar(vocabularyStrength(entry), metric("Space/4"))
				})
			})
		})
	})
	return b
}

func vocabularyEmptyMatch() {
	ui.Column().Style(style.Grow(1), style.MinHeight(metric("Space/48")*3), style.Padding(metric("Space/24")), style.Radius(vocabularyRadius()), style.Background(colorToken("Panel")), style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1, 1, 3, 1), style.Align(style.Center), style.Justify(style.Center), style.Gap(metric("Space/8"))).Children(func() {
		ui.Box().Style(style.Width(metric("Space/32")), style.Height(metric("Space/32"))).Draw(func(p *ui.Painter, r ui.Rect) {
			studyGlyphIcon(p, r, "search", colorToken("Muted"))
		})
		ui.Text(tr("没有匹配的词汇")).Style(style.FontSize(metric("Type/Body")), style.FontWeight(600), style.TextColor(colorToken("Muted")), style.TextAlign(style.Center))
	})
}

func (a *application) vocabularyDetail(selected *core.Entry, compact bool) {
	card := ui.Column().Style(
		style.Grow(1.06), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Height(style.Fill),
		style.Padding(metric("Space/16")), style.Gap(metric("Space/12")),
		style.Radius(metric("Radius/Card")), style.Background(colorToken("Surface")),
		style.BorderWidth(1.5, 1.5, 4, 1.5), style.BorderColor(colorToken("PanelBorder")),
		style.Overflow(style.Clip),
	).Label(tr("词条详情卡片"))
	card.Children(func() {
		if compact {
			back := vocabularyButton(tr("返回词汇列表"), "back", vocabButtonSurface)
			back.Style(style.Shrink(0), style.AlignSelf(style.Start))
			back.OnClick(func() {
				a.stopSpeech(a.selectedEntry)
				a.vocabDetail = false
				a.bump()
			})
		}
		if selected == nil {
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(metric("Space/12")), style.Padding(metric("Space/16"))).Children(func() {
				badge := ui.Row().Style(style.Width(metric("Space/48")+metric("Space/24")), style.Height(metric("Space/48")+metric("Space/24")), style.Radius(metric("Radius/Card")), style.Background(colorToken("GamePrimarySoft")), style.Align(style.Center), style.Justify(style.Center))
				badge.Children(func() {
					ui.Box().Style(style.Width(metric("Space/32")), style.Height(metric("Space/32"))).Draw(func(p *ui.Painter, r ui.Rect) {
						studyGlyphIcon(p, r, "graduation-cap", colorToken("GamePrimaryInk"))
					})
				})
				ui.Text(tr("选择一个词条")).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")))
				ui.Text(tr("点击单词卡查看释义、例句和记忆强度。")).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")), style.TextAlign(style.Center))
			})
			return
		}
		e := *selected
		visual := vocabularyStageVisual(e)
		banner := ui.Column().Style(
			style.Padding(metric("Space/12"), metric("Space/16")), style.Radius(vocabularyRadius()),
			style.Background(colorToken("GamePrimarySoft")), style.BorderColor(colorToken("GamePrimaryBorder")),
			style.BorderWidth(1.5, 1.5, 4, 1.5), style.Gap(metric("Space/8")), style.Shrink(0),
		)
		banner.Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(metric("Space/4"))).Children(func() {
				ui.Text(e.Word).Style(style.FontSize(metric("Type/Word")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")), style.Shrink(1), style.MinWidth(0)).Selectable()
				a.speechButton(e.ID, e.Word, e.SourceLanguage, a.window, func(message string) {
					a.status = message
					a.bump()
				}, metric("Type/Word"))
			})
			if e.Definition.Pronunciation != "" {
				ui.Row().Children(func() {
					studyPill("", e.Definition.Pronunciation, colorToken("GamePrimaryInk"), colorToken("GamePrimarySoftHover"))
				})
			}
			ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
				studyPill("tag", tr(core.ModeLabel(e.LexicalKind())), visual.accent.ink, visual.accent.soft)
				studyPill("", visual.label, visual.accent.ink, visual.accent.soft)
				if e.SourceLanguage != "" && e.TargetLanguage != "" {
					ui.Text(e.SourceLanguage+" → "+e.TargetLanguage).Style(style.FontSize(metric("Type/Caption")), style.TextColor(colorToken("Muted")), style.SingleLine(true))
				}
			})
			ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
				ui.Text(tr("记忆强度")).Style(style.FontSize(metric("Type/Caption")), style.FontWeight(700), style.TextColor(colorToken("GamePrimaryInk")), style.SingleLine(true))
				vocabularyStrengthBar(vocabularyStrength(e), metric("Space/8"))
				status := tr("尚未学习")
				if e.Review != nil {
					status = fmt.Sprintf(tr("已复习 %d 次"), e.Review.Reps)
				}
				ui.Text(status).Style(style.FontSize(metric("Type/Caption")), style.FontWeight(600), style.TextColor(colorToken("GamePrimaryInk")), style.SingleLine(true))
			})
		})
		scroll := ui.ScrollView().Style(style.Grow(1), style.MinHeight(0))
		scroll.Children(func() {
			ui.Column().Style(style.Gap(metric("Space/16")), style.Padding(0, metric("Space/4"), metric("Space/8"), 0)).Children(func() {
				ui.Column().Style(style.Gap(metric("Space/8"))).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(metric("Space/8"))).Children(func() {
						ui.Text(tr("释义")).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(800), style.TextColor(colorToken("Text")))
						ui.Textf("%d", len(e.Definition.Senses)).Style(style.FontSize(metric("Type/Label")), style.FontWeight(800), style.TextColor(colorToken("GamePrimaryInk")))
					})
					for i, sense := range e.Definition.Senses {
						vocabularySenseCard(sense, i)
					}
					if len(e.Definition.Senses) == 0 {
						ui.Text(tr("还没有释义")).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")))
					}
				})
				for _, part := range [][2]string{{tr("语境"), e.Context}, {tr("备注"), e.Note}} {
					if part[1] == "" {
						continue
					}
					accent := vocabAccent{soft: colorToken("GameAmberSoft"), ink: colorToken("GameAmberInk")}
					if part[0] == tr("备注") {
						accent = vocabAccent{soft: colorToken("GameMintSoft"), ink: colorToken("GameMintInk")}
					}
					vocabularyNoteCard(part[0], part[1], accent)
				}
			})
		})
		ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center), style.Shrink(0)).Children(func() {
			open := vocabularyButton(tr("浮窗查看"), "arrow", vocabButtonPrimary)
			open.Style(style.Grow(1), style.MinWidth(0))
			open.OnClick(func() {
				a.openStored(e)
			})
			copyBtn := vocabularyButton(tr("复制"), "copy", vocabButtonSurface)
			copyBtn.OnClick(func() {
				s := translation{dictionary: &e.Definition}
				mygo.Clipboard.WriteText(s.copyText())
				a.status = tr("已复制")
				a.bump()
			})
			if e.Definition.Pronunciation == "" {
				more := vocabularyIconButton("pencil", tr("补充音标"), false)
				more.OnClick(func() {
					a.openStored(e).run()
				})
			}
			remove := vocabularyIconButton("trash", tr("移除词条"), true)
			remove.OnClick(func() {
				a.removeEntry(e.ID)
			})
		})
	})
}

func vocabularySenseCard(sense core.Sense, index int) {
	accent := vocabularyAccentAt(index)
	card := ui.Column().Style(style.Gap(metric("Space/8")), style.Padding(metric("Space/12")), style.Radius(vocabularyRadius()), style.Background(colorToken("Panel")), style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1, 1, 3, 1)).Selectable()
	card.Children(func() {
		label := sense.PartOfSpeech
		if sense.InContext {
			if label != "" {
				label += " · "
			}
			label += tr("当前语境")
		}
		if label != "" {
			ui.Row().Children(func() {
				studyPill("", tr(label), accent.ink, accent.soft)
			})
		}
		ui.Text(sense.Meaning).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(700), style.TextColor(colorToken("Text")))
		if sense.Usage != "" {
			ui.Text(sense.Usage).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Secondary")))
		}
		for _, example := range sense.Examples {
			ui.Row().Style(style.Gap(metric("Space/8")), style.Padding(metric("Space/8"), metric("Space/12")), style.Radius(metric("Radius/Control")), style.Background(colorToken("Surface")), style.Align(style.Start)).Children(func() {
				ui.Text("“").Style(style.FontSize(metric("Type/Title")), style.FontWeight(800), style.TextColor(accent.ink), style.NoShrink(true))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/2"))).Children(func() {
					ui.Text(example.Text).Style(style.FontSize(metric("Type/Body")), style.FontWeight(500), style.TextColor(colorToken("Text")))
					if example.Translation != "" {
						ui.Text(example.Translation).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")))
					}
				})
			})
		}
	})
}

func vocabularyNoteCard(label, value string, accent vocabAccent) {
	ui.Column().Style(style.Gap(metric("Space/8")), style.Padding(metric("Space/12")), style.Radius(vocabularyRadius()), style.Background(colorToken("Panel")), style.BorderColor(colorToken("PanelBorder")), style.BorderWidth(1, 1, 2, 1)).Children(func() {
		ui.Row().Children(func() {
			studyPill("", label, accent.ink, accent.soft)
		})
		ui.Text(value).Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Secondary"))).Selectable()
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
