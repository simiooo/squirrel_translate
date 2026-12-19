//go:build windows

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/review"
	"github.com/simiooo/squirrel_translate/internal/service"
)

// The study surface pairs the application's calm, monochrome design tokens
// with Duolingo-style session mechanics: a daily goal card, a progress bar,
// one exercise at a time, immediate feedback and a completion summary.

type studyState struct {
	active       bool
	finished     bool
	queue        []service.StudyExercise
	answered     int
	selected     int
	checked      bool
	meaningShown bool
	correct      bool
	graded       int
	correctCount int
	lastInterval int
	retries      map[string]int
	learnedNew   map[string]bool
	reviewed     map[string]bool
	startedAt    time.Time
}

func (s *studyState) current() service.StudyExercise {
	if len(s.queue) == 0 {
		return service.StudyExercise{}
	}
	return s.queue[0]
}

func (a *application) loadReview() {
	if a.svc == nil {
		return
	}
	overview, err := a.svc.ReviewOverview(time.Now())
	if err != nil {
		a.status = err.Error()
		return
	}
	a.overview = overview
	a.reviewDirty = false
	if entries, err := a.svc.Vocabulary(); err == nil {
		a.entries = entries
	}
}

func (a *application) refreshEntries() {
	if a.svc == nil {
		return
	}
	if entries, err := a.svc.Vocabulary(); err == nil {
		a.entries = entries
	}
	if a.vocabDetail && a.selectedEntry != "" {
		found := false
		for _, entry := range a.entries {
			if entry.ID == a.selectedEntry {
				found = true
				break
			}
		}
		if !found {
			a.selectedEntry = ""
			a.vocabDetail = false
		}
	}
}

func (a *application) startStudy() {
	if a.svc == nil {
		return
	}
	plan, err := a.svc.StudyPlan(time.Now())
	if err != nil {
		a.status = err.Error()
		return
	}
	if len(plan.Exercises) == 0 {
		a.loadReview()
		return
	}
	a.stopSpeech(nil)
	a.study = studyState{
		active:     true,
		queue:      plan.Exercises,
		selected:   -1,
		retries:    map[string]int{},
		learnedNew: map[string]bool{},
		reviewed:   map[string]bool{},
		startedAt:  time.Now(),
	}
	a.status = ""
}

func (a *application) exitStudy() {
	a.stopSpeech(nil)
	a.study = studyState{selected: -1}
	a.loadReview()
}

func (a *application) studyAdvance() {
	a.stopSpeech("study:" + a.study.current().EntryID)
	s := &a.study
	ex := s.current()
	if ex.Kind == service.ExerciseIntro && ex.EntryID != "" {
		s.learnedNew[ex.EntryID] = true
	}
	s.answered++
	if len(s.queue) > 0 {
		s.queue = s.queue[1:]
	}
	s.selected = -1
	s.checked = false
	s.meaningShown = false
	s.correct = false
	s.lastInterval = 0
	if len(s.queue) == 0 {
		s.finished = true
		if overview, err := a.svc.ReviewOverview(time.Now()); err == nil {
			a.overview = overview
			a.reviewDirty = false
		}
		a.refreshEntries()
	}
}

func (a *application) studyCheck(ex service.StudyExercise) {
	correct := a.study.selected == ex.Answer
	rating := review.Again
	if correct {
		rating = review.Good
	}
	result, err := a.svc.ReviewRate(ex.EntryID, rating, time.Now())
	if err != nil {
		a.status = err.Error()
		return
	}
	a.study.checked = true
	a.study.correct = correct
	a.study.lastInterval = result.IntervalDays
	a.study.graded++
	if correct {
		a.study.correctCount++
	}
	if !ex.New {
		a.study.reviewed[ex.EntryID] = true
	}
	if !correct && a.study.retries[ex.EntryID] < 2 {
		a.study.retries[ex.EntryID]++
		a.study.queue = append(a.study.queue, ex)
	}
	a.refreshEntries()
}

func (a *application) studyRateRecall(ex service.StudyExercise, ratingName string) {
	rating, err := review.ParseRating(ratingName)
	if err != nil {
		a.status = err.Error()
		return
	}
	if _, err := a.svc.ReviewRate(ex.EntryID, rating, time.Now()); err != nil {
		a.status = err.Error()
		return
	}
	a.study.graded++
	if rating != review.Again {
		a.study.correctCount++
	}
	if !ex.New {
		a.study.reviewed[ex.EntryID] = true
	}
	a.refreshEntries()
	a.studyAdvance()
}

// studySessionWindow reports how many due and new words the next session will
// cover under the per-session size limit (0 means the whole remaining queue).
func studySessionWindow(overview service.ReviewOverview, sessionSize int) (due, newWords int) {
	items := overview.Items
	if sessionSize > 0 && len(items) > sessionSize {
		items = items[:sessionSize]
	}
	for _, item := range items {
		if item.New {
			newWords++
		} else {
			due++
		}
	}
	return due, newWords
}

func studyMinutes(due, newWords int) int {
	minutes := int(math.Ceil(float64(due)*0.5 + float64(newWords)*1.5))
	if minutes < 1 {
		minutes = 1
	}
	return minutes
}

func studyRatingLabel(rating string) string {
	switch rating {
	case "again":
		return tr("重来")
	case "hard":
		return tr("困难")
	case "good":
		return tr("记得")
	case "easy":
		return tr("简单")
	}
	return rating
}

func studyIntervalLabel(days int) string {
	if days <= 1 {
		return tr("1 天后")
	}
	return fmt.Sprintf(tr("%d 天后"), days)
}

func studyPill(c *ui.Context, icon, text string, fg, bg ui.Color) ui.Element {
	row := ui.Row(c).Padding(metric("Space/4"), metric("Space/8")).Radius(999).Background(bg).
		Gap(metric("Space/4")).AlignItems(ui.Center).Shrink(0)
	row.Children(func() {
		if icon != "" {
			ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Draw(func(p *ui.Painter, r ui.Rect) {
				drawIcon(p, r, icon, fg)
			})
		}
		ui.Text(c, text).FontSize(metric("Type/Label")).FontWeight(600).TextColor(fg).SingleLine()
	})
	return row
}

func studyProgressBar(c *ui.Context, progress float32) ui.Element {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	bar := ui.Box(c).Grow(1).Height(metric("Space/8"))
	shown := bar.AnimateTo("study-progress", progress, ui.Animation{
		Duration: 320 * time.Millisecond, Ease: ui.EaseOut,
	})
	track := colorToken(c, "Rule")
	fill := c.Theme().Accent
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := r.H / 2
		p.Fill(r, track, radius)
		if shown > 0 {
			w := r.W * shown
			if w < r.H {
				w = r.H
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, fill, radius)
		}
	})
	return bar
}

// studyEnter plays a one-shot entrance pose the first time an element is
// built. The first frame shows the starting pose and schedules the next
// frame, so the pose settles with spring or easing motion.
func studyEnter(c *ui.Context, element ui.Element, from ui.Pose, animation ui.Animation) ui.Element {
	entered := ui.Local(element, "entered", func() bool { return false })
	p := ui.Pose{}
	if entered != nil && !*entered {
		*entered = true
		p = from
		c.Invalidate()
	}
	return element.AnimatePose(p, animation)
}

func studyPrimaryButton(c *ui.Context, label, icon string, disabled bool) ui.Element {
	radius := metric("Radius/Card")
	height := metric("Space/48")
	b := ui.ButtonBase(c).Label(label).Height(height).MinHeight(height).Radius(radius).
		Padding(0, metric("Space/16")).FocusRingOffset(2)
	color := c.Theme().AccentText
	if disabled {
		b = b.Disabled(true).Border(1, colorToken(c, "PanelBorder"))
		color = colorToken(c, "Muted")
	}
	fill := c.Theme().Accent
	switch {
	case disabled:
		fill = colorToken(c, "Panel")
	case b.Pressed():
		fill = colorToken(c, "AccentPressed")
	case b.Hovered():
		fill = colorToken(c, "AccentHover")
	}
	fill = b.AnimateColor("fill", fill, ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, fill, radius)
	})
	b.Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.Center).Justify(ui.Center).Gap(metric("Space/8")).Children(func() {
			if icon != "" {
				ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Draw(func(p *ui.Painter, r ui.Rect) {
					drawIcon(p, r, icon, color)
				})
			}
			ui.Text(c, label).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(color).SingleLine()
		})
	})
	pose := ui.Pose{}
	if !disabled {
		switch {
		case b.Pressed():
			pose.Scale = .97
		case b.Hovered() || b.FocusVisible():
			pose.Y = -1
		}
	}
	return b.AnimatePose(pose, ui.Snappy)
}

func studyChoiceCard(c *ui.Context, label, sublabel string, emphasis bool) ui.Element {
	b := ui.ButtonBase(c).Label(label).MinHeight(metric("Space/48")).Radius(metric("Radius/Card")).
		Padding(metric("Space/8"), metric("Space/8")).Grow(1).Basis(0).FocusRingOffset(2)
	border := colorToken(c, "PanelBorder")
	if emphasis {
		border = c.Theme().Accent
	}
	bg := colorToken(c, "Surface")
	if b.Pressed() {
		bg = colorToken(c, "Pressed")
	} else if b.Hovered() || b.FocusVisible() {
		bg = colorToken(c, "Hover")
		border = c.Theme().Accent
	}
	anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	b.Background(b.AnimateColor("rating-bg", bg, anim)).Border(1, b.AnimateColor("rating-border", border, anim))
	b.Children(func() {
		ui.Column(c).Grow(1).AlignItems(ui.Center).Gap(metric("Space/2")).Children(func() {
			ui.Text(c, label).FontSize(metric("Type/Body")).FontWeight(600).TextColor(colorToken(c, "Text")).SingleLine()
			if sublabel != "" {
				ui.Text(c, sublabel).FontSize(metric("Type/Caption")).TextColor(colorToken(c, "Muted")).SingleLine()
			}
		})
	})
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = .97
	} else if b.Hovered() || b.FocusVisible() {
		pose.Y = -2
	}
	return b.AnimatePose(pose, ui.Snappy)
}

func studyOptionButton(c *ui.Context, key string, index int, option string, selected, checked, isAnswer, grid bool) ui.Element {
	b := ui.ButtonBase(c).Key(key).Label(option).
		MinHeight(metric("Space/48")).Radius(metric("Radius/Card")).Padding(metric("Space/12"), metric("Space/16")).
		Justify(ui.Start).AlignItems(ui.Center).FocusRingOffset(2)
	if grid {
		b.Grow(1).Basis(0).MinWidth(0)
	}
	bg, border := colorToken(c, "Surface"), colorToken(c, "PanelBorder")
	textColor, markerColor := colorToken(c, "Text"), colorToken(c, "Muted")
	switch {
	case checked && isAnswer:
		bg, border = colorToken(c, "SuccessSubtle"), colorToken(c, "Success")
		textColor, markerColor = colorToken(c, "Success"), colorToken(c, "Success")
	case checked && selected:
		bg, border = colorToken(c, "DangerHover"), colorToken(c, "Danger")
		textColor, markerColor = colorToken(c, "Danger"), colorToken(c, "Danger")
	case checked:
		textColor = colorToken(c, "Muted")
	case selected:
		bg, border = colorToken(c, "Active"), c.Theme().Accent
		textColor, markerColor = colorToken(c, "ActiveText"), c.Theme().Accent
	case b.Hovered() || b.FocusVisible():
		bg, border = colorToken(c, "Hover"), c.Theme().Accent
	}
	if b.Pressed() {
		bg = colorToken(c, "Pressed")
	}
	colors := ui.Animation{Duration: 170 * time.Millisecond, Ease: ui.EaseOut}
	bg = b.AnimateColor("option-bg", bg, colors)
	border = b.AnimateColor("option-border", border, colors)
	textColor = b.AnimateColor("option-text", textColor, colors)
	markerColor = b.AnimateColor("option-marker", markerColor, colors)
	b.Background(bg).Border(1, border)
	b.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
			ui.Text(c, string(rune('A'+index))).FontSize(metric("Type/Label")).FontWeight(700).
				TextColor(markerColor).Width(metric("Space/16")).Shrink(0).SingleLine()
			ui.Text(c, option).FontSize(metric("Type/Reading")).FontWeight(400).TextColor(textColor).Grow(1).MinWidth(0)
			if checked && (isAnswer || selected) {
				icon := "check"
				if !isAnswer {
					icon = "close"
				}
				badge := ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).
					Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, markerColor) })
				studyEnter(c, badge, ui.Pose{Scale: .5, Rotate: -12}, ui.Bouncy)
			}
		})
	})
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = .985
	} else if (b.Hovered() || b.FocusVisible()) && !checked {
		pose.Y = -1
	}
	animation := ui.Snappy
	if checked && (isAnswer || selected) {
		popped := ui.Local(b, "result-pop", func() bool { return false })
		if popped != nil && !*popped {
			*popped = true
			pose.Y = 2
			pose.Scale = .96
			c.Invalidate()
		}
		animation = ui.Bouncy
	}
	return b.AnimatePose(pose, animation)
}

func studyStatCard(c *ui.Context, icon, value, label string, grow bool) ui.Element {
	card := ui.Column(c).Gap(metric("Space/4")).Padding(metric("Space/16")).Radius(metric("Radius/Card")).
		Background(colorToken(c, "Panel")).Border(1, colorToken(c, "PanelBorder"))
	if grow {
		card.Grow(1).Basis(0).MinWidth(0)
	}
	card.Children(func() {
		ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Draw(func(p *ui.Painter, r ui.Rect) {
				drawIcon(p, r, icon, colorToken(c, "Muted"))
			})
			ui.Text(c, label).FontSize(metric("Type/Label")).TextColor(colorToken(c, "Muted")).SingleLine()
		})
		ui.Text(c, value).FontSize(metric("Type/Title")).FontWeight(700).SingleLine()
	})
	return card
}

func (a *application) studyWordPrompt(c *ui.Context, ex service.StudyExercise) {
	ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
		ui.Text(c, ex.Word).FontSize(metric("Type/Prompt")).Bold().Selectable().Shrink(1).MinWidth(0)
		a.speechButton(c, "study:"+ex.EntryID, ex.Word, ex.SourceLanguage, a.window, func(message string) {
			a.status = message
		}, metric("Type/Prompt"))
	})
	if ex.Pronunciation != "" {
		ui.Text(c, ex.Pronunciation).FontSize(metric("Type/Reading")).TextColor(colorToken(c, "Secondary")).Selectable()
	}
}

func (a *application) studyAnswerCard(c *ui.Context, ex service.StudyExercise) {
	shown := a.study.meaningShown
	card := ui.Column(c).Gap(metric("Space/8")).Padding(metric("Space/16")).Radius(metric("Radius/Card")).
		Background(colorToken(c, "Panel")).Border(1, colorToken(c, "PanelBorder"))
	card.Children(func() {
		ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tr("释义")).FontSize(metric("Type/Label")).FontWeight(600).
				TextColor(colorToken(c, "Muted")).SingleLine()
			if ex.PartOfSpeech != "" && shown {
				ui.Text(c, tr(ex.PartOfSpeech)).FontSize(metric("Type/Label")).FontWeight(600).
					TextColor(colorToken(c, "Muted")).SingleLine()
			}
			ui.Spacer(c)
			label, icon := tr("显示释义"), "eye"
			if shown {
				label, icon = tr("隐藏释义"), "eye-off"
			}
			if iconButton(c, icon, label).Clicked() {
				a.study.meaningShown = !a.study.meaningShown
			}
		})
		if !shown {
			ui.Column(c).Gap(metric("Space/8")).Children(func() {
				studyMaskBar(c, 44)
				studyMaskBar(c, 82)
				studyMaskBar(c, 64)
				ui.Text(c, tr("点击眼睛查看释义")).FontSize(metric("Type/Caption")).
					TextColor(colorToken(c, "Muted"))
			})
			return
		}
		content := ui.Column(c).Gap(metric("Space/8"))
		content.Children(func() {
			if ex.Meaning != "" {
				ui.Text(c, ex.Meaning).FontSize(metric("Type/Reading")).FontWeight(500).Selectable()
			}
			if ex.Example != "" {
				ui.Column(c).Gap(metric("Space/2")).Children(func() {
					ui.Text(c, ex.Example).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).Selectable()
					if ex.ExampleTranslation != "" {
						ui.Text(c, ex.ExampleTranslation).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).Selectable()
					}
				})
			}
		})
		studyEnter(c, content, ui.Pose{Y: 6, Scale: .985}, ui.Snappy)
	})
}

func studyMaskBar(c *ui.Context, widthPercent float32) ui.Element {
	return ui.Box(c).Height(metric("Space/8")).WidthPercent(widthPercent).Radius(metric("Space/4")).
		Background(colorToken(c, "Rule"))
}

func studyFeedback(c *ui.Context, key string, correct bool, title, subtitle string) {
	bg, fg, icon := colorToken(c, "SuccessSubtle"), colorToken(c, "Success"), "check"
	if !correct {
		bg, fg, icon = colorToken(c, "DangerHover"), colorToken(c, "Danger"), "close"
	}
	panel := ui.Row(c).Key(key).Grow(1).Padding(metric("Space/12"), metric("Space/16")).Radius(metric("Radius/Card")).
		Background(bg).Border(1, fg).Gap(metric("Space/12")).AlignItems(ui.Start)
	panel.Children(func() {
		badge := ui.Box(c).Size(metric("Icon/Size")+metric("Space/8"), metric("Icon/Size")+metric("Space/8")).Shrink(0).
			Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, fg, r.W/2)
				inset := r.W * .26
				drawIcon(p, ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, icon, bg)
			})
		studyEnter(c, badge, ui.Pose{Scale: .45, Rotate: -18}, ui.Bouncy)
		ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/2")).Children(func() {
			ui.Text(c, title).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(fg)
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(metric("Type/Body")).TextColor(fg)
			}
		})
	})
	studyEnter(c, panel, ui.Pose{Y: 10, Scale: .97}, ui.Snappy)
}

func studyEmptyNote(c *ui.Context, text string) {
	ui.Column(c).Padding(metric("Space/16")).Radius(metric("Radius/Card")).Background(colorToken(c, "Panel")).Children(func() {
		ui.Text(c, text).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted"))
	})
}

func (a *application) studyPage(c *ui.Context) {
	if a.study.active {
		a.studySession(c)
		return
	}
	a.studyHome(c)
}

func studyTodayProgress(overview service.ReviewOverview) (done, total int, progress float32) {
	done = overview.Completed
	total = overview.Completed + overview.Total
	if total > 0 {
		progress = float32(done) / float32(total)
	}
	return done, total, progress
}

func studyProgressBlock(c *ui.Context, done, total int, progress float32) ui.Element {
	block := ui.Column(c).Gap(metric("Space/4"))
	block.Children(func() {
		studyProgressBar(c, progress)
		ui.Row(c).Children(func() {
			ui.Text(c, fmt.Sprintf(tr("今日进度 %d / %d"), done, total)).
				FontSize(metric("Type/Label")).TextColor(colorToken(c, "Muted")).SingleLine()
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("%d%%", int(math.Round(float64(progress)*100)))).
				FontSize(metric("Type/Label")).FontWeight(600).TextColor(colorToken(c, "Muted")).SingleLine()
		})
	})
	return block
}

func studyStatsPanel(c *ui.Context, overview service.ReviewOverview, width float32) ui.Element {
	panel := ui.Column(c).Width(width).Shrink(0).Padding(metric("Space/16")).Radius(metric("Radius/Card")).
		Background(colorToken(c, "Panel")).Border(1, colorToken(c, "PanelBorder")).Gap(metric("Space/12"))
	panel.Children(func() {
		ui.Text(c, tr("今日概览")).FontSize(metric("Type/Label")).FontWeight(600).
			TextColor(colorToken(c, "Muted")).SingleLine()
		rows := []struct{ icon, label, value string }{
			{"refresh", tr("待复习"), fmt.Sprint(overview.Due)},
			{"star", tr("今日新词"), fmt.Sprint(overview.New)},
			{"check", tr("已学单词"), fmt.Sprint(overview.Learned)},
		}
		for _, row := range rows {
			ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).
					Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, row.icon, colorToken(c, "Muted")) })
				ui.Text(c, row.label).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).SingleLine()
				ui.Spacer(c)
				ui.Text(c, row.value).FontSize(metric("Type/Title")).FontWeight(700).SingleLine()
			})
		}
		ui.Spacer(c)
		done, total, progress := studyTodayProgress(overview)
		studyProgressBlock(c, done, total, progress)
	})
	return panel
}

func (a *application) studyHome(c *ui.Context) {
	w, _ := c.Size()
	s := uiSpacing.Main
	overview := a.overview
	homeW := min(metric("Layout/StudyMaxWidth"), max(float32(240), w-s.InsetX-a.contentInsetX(c)))
	stackedStats := homeW < 420
	cardGap := metric("Space/12")
	queueCols := max(1, min(4, int((homeW+cardGap)/(260+cardGap))))
	sidePanel := false
	sideW := float32(0)
	if queueCols >= 3 {
		// Span the hero over two board columns and keep the summary card in
		// the third so every card below shares the same column track.
		columnW := (homeW - float32(queueCols-1)*cardGap) / float32(queueCols)
		sideW, sidePanel = columnW, true
	} else if homeW >= 660 {
		sideW, sidePanel = 232, true
	}
	ui.Column(c).Grow(1).MinHeight(0).Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX(c)).Gap(metric("Space/16")).Children(func() {
		ui.Row(c).Justify(ui.Center).Children(func() {
			ui.Row(c).Width(homeW).MinHeight(metric("Control/Height")).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr("学习")).FontSize(metric("Type/Title")).Bold()
				ui.Spacer(c)
				streakColor := colorToken(c, "Muted")
				if overview.Streak > 0 {
					streakColor = colorToken(c, "Warning")
				}
				studyPill(c, "flame", fmt.Sprintf(tr("连续 %d 天"), overview.Streak), streakColor, colorToken(c, "Panel")).
					Label(tr("连续学习天数"))
			})
		})
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Row(c).Justify(ui.Center).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Width(homeW).Gap(metric("Space/16")).Children(func() {
					if sidePanel {
						ui.Row(c).Gap(cardGap).AlignItems(ui.Stretch).Children(func() {
							a.studyHero(c, overview, true, false)
							studyStatsPanel(c, overview, sideW)
						})
					} else {
						a.studyHero(c, overview, false, true)
						var statsWrap ui.Element
						if stackedStats {
							statsWrap = ui.Column(c).Gap(metric("Space/8"))
						} else {
							statsWrap = ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Stretch)
						}
						statsWrap.Children(func() {
							studyStatCard(c, "refresh", fmt.Sprint(overview.Due), tr("待复习"), !stackedStats)
							studyStatCard(c, "star", fmt.Sprint(overview.New), tr("今日新词"), !stackedStats)
							studyStatCard(c, "check", fmt.Sprint(overview.Learned), tr("已学单词"), !stackedStats)
						})
					}
					ui.Column(c).Gap(metric("Space/8")).Children(func() {
						ui.Text(c, fmt.Sprintf(tr("今日单词（%d）"), overview.Total)).
							FontSize(metric("Type/Reading")).FontWeight(600)
						if len(overview.Items) == 0 {
							studyEmptyNote(c, tr("今天没有待学习的单词"))
						} else if queueCols == 1 {
							for _, item := range overview.Items {
								a.studyQueueRow(c, item, false)
							}
						} else {
							for i := 0; i < len(overview.Items); i += queueCols {
								row := ui.Row(c).Gap(cardGap).AlignItems(ui.Stretch)
								row.Children(func() {
									for j := 0; j < queueCols; j++ {
										if index := i + j; index < len(overview.Items) {
											a.studyQueueRow(c, overview.Items[index], true)
										} else {
											ui.Box(c).Grow(1).Basis(0)
										}
									}
								})
							}
						}
					})
				})
			})
		})
	})
}

func (a *application) studyHero(c *ui.Context, overview service.ReviewOverview, grow, showProgress bool) {
	title, subtitle, cta, icon := "", "", "", "graduation-cap"
	switch {
	case overview.Vocabulary == 0:
		title = tr("还没有可学习的单词")
		subtitle = tr("在翻译结果中收藏单词，它们会自动进入这里的学习计划。")
		cta = tr("暂无学习内容")
		icon = "book"
	case overview.Total > 0:
		due, newWords := studySessionWindow(overview, a.cfg.Review.SessionSize)
		minutes := studyMinutes(due, newWords)
		title = fmt.Sprintf(tr("今天还有 %d 个词"), overview.Total)
		if a.cfg.Review.SessionSize > 0 && overview.Total > a.cfg.Review.SessionSize {
			subtitle = fmt.Sprintf(tr("本轮 %d 个词（待复习 %d · 新词 %d）· 每轮最多 %d 个 · 约 %d 分钟"),
				due+newWords, due, newWords, a.cfg.Review.SessionSize, minutes)
		} else {
			subtitle = fmt.Sprintf(tr("待复习 %d 个 · 新词 %d 个 · 约 %d 分钟"), due, newWords, minutes)
		}
		cta = tr("开始学习")
		if overview.Completed > 0 {
			cta = tr("继续学习")
		}
	default:
		title = tr("今日任务完成")
		if overview.NextDue != nil {
			subtitle = fmt.Sprintf(tr("下一次复习：%d月%d日 · 连续学习 %d 天"),
				int(overview.NextDue.Month()), overview.NextDue.Day(), overview.Streak)
		} else {
			subtitle = tr("今天的单词都复习完了，明天再来巩固记忆。")
		}
		cta = tr("今日学习已完成")
		icon = "check"
	}
	done, totalToday, progress := studyTodayProgress(overview)
	hero := ui.Column(c).Gap(metric("Space/16")).Padding(metric("Space/24")).Radius(metric("Radius/Card")).
		Background(colorToken(c, "Panel")).Border(1, colorToken(c, "PanelBorder"))
	if grow {
		hero.Grow(1).Basis(0).MinWidth(0)
	}
	hero.Children(func() {
		ui.Row(c).Gap(metric("Space/16")).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/8")).Children(func() {
				ui.Text(c, tr("每日学习")).FontSize(metric("Type/Label")).FontWeight(600).
					TextColor(colorToken(c, "Muted")).SingleLine()
				ui.Text(c, title).FontSize(metric("Type/Title")).Bold().MaxLines(2)
				ui.Text(c, subtitle).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).MaxLines(3)
			})
			ui.Box(c).Size(metric("Space/48")+metric("Space/32"), metric("Space/48")+metric("Space/32")).Shrink(0).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, c.Theme().Accent, r.W/2)
					inset := r.W * 0.28
					drawIcon(p, ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, icon, c.Theme().AccentText)
				})
		})
		if showProgress {
			studyProgressBlock(c, done, totalToday, progress)
		}
		btn := studyPrimaryButton(c, cta, icon, overview.Total == 0)
		if btn.Clicked() && overview.Total > 0 {
			a.loadReview()
			a.startStudy()
		}
	})
}

func (a *application) studyQueueRow(c *ui.Context, item service.ReviewItem, grid bool) {
	b := ui.ButtonBase(c).Key(item.Entry.ID).Label(tr("学习词条：")+item.Entry.Word).
		Padding(metric("Space/12"), metric("Space/12")).Radius(metric("Radius/Card")).
		MinHeight(metric("Space/48") + metric("Space/16")).
		Justify(ui.Start).AlignItems(ui.Center).FocusRingOffset(2)
	if grid {
		b.Grow(1).Basis(0).MinWidth(0)
	}
	bg, border := colorToken(c, "Surface"), colorToken(c, "PanelBorder")
	if b.Hovered() || b.FocusVisible() {
		bg, border = colorToken(c, "Hover"), c.Theme().Accent
	}
	if b.Pressed() {
		bg = colorToken(c, "Pressed")
	}
	colors := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	b.Background(b.AnimateColor("row-bg", bg, colors)).Border(1, b.AnimateColor("row-border", border, colors))
	b.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/2")).Children(func() {
				ui.Text(c, item.Entry.Word).FontSize(metric("Type/Reading")).FontWeight(600).SingleLine()
				detail := item.Entry.Definition.Pronunciation
				if len(item.Entry.Definition.Senses) > 0 {
					meaning := item.Entry.Definition.Senses[0].Meaning
					if detail != "" {
						detail += "  ·  "
					}
					detail += meaning
				}
				if detail != "" {
					ui.Text(c, detail).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).SingleLine()
				}
			})
			switch {
			case item.New:
				studyPill(c, "", tr("新词"), colorToken(c, "ActiveText"), colorToken(c, "Active"))
			case item.OverdueDays > 0:
				studyPill(c, "", fmt.Sprintf(tr("逾期 %d 天"), item.OverdueDays), colorToken(c, "Warning"), colorToken(c, "Panel"))
			default:
				studyPill(c, "", tr("今天到期"), colorToken(c, "Secondary"), colorToken(c, "Panel"))
			}
		})
	})
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = .99
	} else if b.Hovered() || b.FocusVisible() {
		pose.Y = -1
	}
	b.AnimatePose(pose, ui.Snappy)
	if b.Clicked() {
		a.stopSpeech(a.selectedEntry)
		a.selectedEntry = item.Entry.ID
		a.vocabDetail = true
		a.tab = 1
		a.status = ""
	}
}

func (a *application) studySession(c *ui.Context) {
	s := uiSpacing.Main
	w, _ := c.Size()
	pageWidth := w - s.InsetX - a.contentInsetX(c)
	contentW := min(float32(680), pageWidth-2*metric("Space/24"))
	if contentW < 160 {
		contentW = 160
	}
	if a.study.finished {
		a.studySummary(c, contentW)
		return
	}
	ex := a.study.current()
	done := a.study.answered
	total := done + len(a.study.queue)
	progress := float32(0)
	if total > 0 {
		progress = float32(done) / float32(total)
	}
	ui.Column(c).Grow(1).MinHeight(0).Padding(metric("Space/12"), s.InsetX, metric("Space/16"), a.contentInsetX(c)).
		Gap(metric("Space/12")).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(metric("Space/12")).Children(func() {
			if iconButton(c, "close", tr("退出学习")).Clicked() {
				a.exitStudy()
			}
			studyProgressBar(c, progress)
			ui.Text(c, fmt.Sprintf("%d / %d", min(done+1, total), total)).
				FontSize(metric("Type/Label")).FontWeight(600).TextColor(colorToken(c, "Muted")).Shrink(0).SingleLine()
		})
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Row(c).Justify(ui.Center).Children(func() {
				ui.Column(c).Width(contentW).Gap(metric("Space/16")).
					Padding(metric("Space/16"), 0, metric("Space/16"), 0).Children(func() {
					a.studyExercise(c, ex, contentW)
				})
			})
		})
		ui.Row(c).Justify(ui.Center).Children(func() {
			ui.Column(c).Width(contentW).Gap(metric("Space/8")).Children(func() {
				a.studyFooter(c, ex)
			})
		})
	})
}

func (a *application) studyExercise(c *ui.Context, ex service.StudyExercise, contentW float32) {
	switch ex.Kind {
	case service.ExerciseIntro:
		a.studyIntro(c, ex)
	case service.ExerciseChoiceMeaning, service.ExerciseChoiceWord:
		a.studyChoice(c, ex, contentW)
	case service.ExerciseRecall:
		a.studyRecall(c, ex)
	}
}

func (a *application) studyIntro(c *ui.Context, ex service.StudyExercise) {
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		ui.Row(c).Children(func() {
			studyPill(c, "", tr("新单词"), colorToken(c, "ActiveText"), colorToken(c, "Active"))
		})
		a.studyWordPrompt(c, ex)
		a.studyAnswerCard(c, ex)
		ui.Text(c, tr("先认识它，马上就能在练习里见到。")).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted"))
	})
}

func (a *application) studyChoice(c *ui.Context, ex service.StudyExercise, contentW float32) {
	meaningChoice := ex.Kind == service.ExerciseChoiceMeaning
	prompt := tr("选择正确的释义")
	if !meaningChoice {
		prompt = tr("选择对应的单词")
	}
	wideOptions := contentW >= 600
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, prompt).FontSize(metric("Type/Label")).FontWeight(600).TextColor(colorToken(c, "Muted")).SingleLine()
			ui.Spacer(c)
			if ex.New {
				studyPill(c, "", tr("新词练习"), colorToken(c, "ActiveText"), colorToken(c, "Active"))
			}
		})
		if meaningChoice {
			a.studyWordPrompt(c, ex)
		} else {
			ui.Column(c).Gap(metric("Space/4")).Children(func() {
				if ex.PartOfSpeech != "" {
					ui.Text(c, tr(ex.PartOfSpeech)).FontSize(metric("Type/Label")).TextColor(colorToken(c, "Muted")).SingleLine()
				}
				ui.Text(c, ex.Meaning).FontSize(metric("Type/Title")).FontWeight(600).MaxLines(4)
			})
		}
		optionButton := func(index int) ui.Element {
			option := ex.Options[index]
			key := fmt.Sprintf("study-option-%s-%s-%d", ex.EntryID, ex.Kind, index)
			b := studyOptionButton(c, key, index, option, a.study.selected == index, a.study.checked, index == ex.Answer, wideOptions)
			if b.Clicked() && !a.study.checked {
				a.study.selected = index
			}
			return b
		}
		if wideOptions {
			for i := 0; i < len(ex.Options); i += 2 {
				ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Stretch).Children(func() {
					optionButton(i)
					if i+1 < len(ex.Options) {
						optionButton(i + 1)
					} else {
						ui.Box(c).Grow(1).Basis(0)
					}
				})
			}
		} else {
			ui.Column(c).Gap(metric("Space/8")).Children(func() {
				for i := range ex.Options {
					optionButton(i)
				}
			})
		}
		if a.study.checked {
			key := fmt.Sprintf("study-feedback-%s-%s-%d", ex.EntryID, ex.Kind, a.study.answered)
			if a.study.correct {
				studyFeedback(c, key, true, tr("答对了！"), fmt.Sprintf(tr("下次复习：%d 天后"), max(1, a.study.lastInterval)))
			} else {
				answerText := ""
				if ex.Answer >= 0 && ex.Answer < len(ex.Options) {
					answerText = ex.Options[ex.Answer]
				}
				studyFeedback(c, key, false, tr("正确答案：")+answerText, tr("别担心，这个词稍后还会再出现。"))
			}
		}
	})
}

func (a *application) studyRecall(c *ui.Context, ex service.StudyExercise) {
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		ui.Text(c, tr("回想它的意思")).FontSize(metric("Type/Label")).FontWeight(600).TextColor(colorToken(c, "Muted")).SingleLine()
		a.studyWordPrompt(c, ex)
		a.studyAnswerCard(c, ex)
		if !a.study.meaningShown {
			return
		}
		ui.Text(c, tr("你记住了吗？")).FontSize(metric("Type/Label")).FontWeight(600).TextColor(colorToken(c, "Muted")).SingleLine()
		var wrap ui.Element
		if len(ex.Previews) <= 2 {
			wrap = ui.Column(c).Gap(metric("Space/8"))
		} else {
			wrap = ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Stretch)
		}
		wrap.Children(func() {
			for _, preview := range ex.Previews {
				button := studyChoiceCard(c, studyRatingLabel(preview.Rating), studyIntervalLabel(preview.IntervalDays), preview.Rating == "good")
				if button.Clicked() {
					a.studyRateRecall(ex, preview.Rating)
				}
			}
		})
	})
}

func (a *application) studyFooter(c *ui.Context, ex service.StudyExercise) {
	switch ex.Kind {
	case service.ExerciseIntro:
		btn := studyPrimaryButton(c, tr("开始练习"), "arrow", false)
		if btn.Clicked() {
			a.studyAdvance()
		}
	case service.ExerciseChoiceMeaning, service.ExerciseChoiceWord:
		if a.study.checked {
			btn := studyPrimaryButton(c, tr("继续"), "arrow", false)
			if btn.Clicked() {
				a.studyAdvance()
			}
		} else {
			btn := studyPrimaryButton(c, tr("检查"), "check", a.study.selected < 0)
			if btn.Clicked() && a.study.selected >= 0 {
				a.studyCheck(ex)
			}
		}
	case service.ExerciseRecall:
		if a.study.meaningShown {
			ui.Text(c, tr("根据回忆的难易程度选择")).FontSize(metric("Type/Body")).
				TextColor(colorToken(c, "Muted")).TextAlign(ui.Center)
		} else {
			ui.Text(c, tr("点击眼睛查看释义")).FontSize(metric("Type/Body")).
				TextColor(colorToken(c, "Muted")).TextAlign(ui.Center)
		}
	}
}

func (a *application) studySummary(c *ui.Context, contentW float32) {
	s := a.study
	accuracy := 0
	if s.graded > 0 {
		accuracy = int(math.Round(float64(s.correctCount) * 100 / float64(s.graded)))
	}
	ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
		ui.Row(c).Justify(ui.Center).Children(func() {
			ui.Column(c).Width(contentW).Padding(metric("Space/24"), 0).Gap(metric("Space/16")).Children(func() {
				ui.Row(c).Justify(ui.Center).Children(func() {
					badge := ui.Box(c).Size(metric("Space/48")+metric("Space/32"), metric("Space/48")+metric("Space/32")).
						Draw(func(p *ui.Painter, r ui.Rect) {
							p.Fill(r, colorToken(c, "Active"), r.W/2)
							inset := r.W * 0.27
							drawIcon(p, ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, "check", c.Theme().Accent)
						})
					studyEnter(c, badge, ui.Pose{Scale: .4, Rotate: -18}, ui.Bouncy)
				})
				ui.Text(c, tr("今日学习完成！")).FontSize(metric("Type/Prompt")).Bold().TextAlign(ui.Center)
				ui.Text(c, fmt.Sprintf(tr("完成了 %d 个练习，记忆会更牢固。"), s.answered)).
					FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).TextAlign(ui.Center)
				var statsWrap ui.Element
				if contentW >= 420 {
					statsWrap = ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Stretch)
				} else {
					statsWrap = ui.Column(c).Gap(metric("Space/8"))
				}
				statsWrap.Children(func() {
					statEnter := func(index int, card ui.Element) {
						studyEnter(c, card, ui.Pose{Y: 14, Scale: .96}, ui.Animation{
							Duration: 260 * time.Millisecond, Ease: ui.EaseOut,
							Delay: time.Duration(index) * 60 * time.Millisecond,
						})
					}
					statEnter(0, studyStatCard(c, "graduation-cap", fmt.Sprint(len(s.learnedNew)), tr("新学单词"), contentW >= 420))
					statEnter(1, studyStatCard(c, "refresh", fmt.Sprint(len(s.reviewed)), tr("复习单词"), contentW >= 420))
					statEnter(2, studyStatCard(c, "check", fmt.Sprintf("%d%%", accuracy), tr("正确率"), contentW >= 420))
				})
				ui.Row(c).Justify(ui.Center).Children(func() {
					pill := studyPill(c, "flame", fmt.Sprintf(tr("连续 %d 天"), a.overview.Streak), colorToken(c, "Warning"), colorToken(c, "Panel"))
					studyEnter(c, pill, ui.Pose{Y: 8, Scale: .9}, ui.Snappy)
				})
				if remaining := a.overview.Total; remaining > 0 {
					ui.Text(c, fmt.Sprintf(tr("今日还剩 %d 个词，休息一下或继续下一轮都可以。"), remaining)).
						FontSize(metric("Type/Body")).TextColor(colorToken(c, "Secondary")).TextAlign(ui.Center)
					btn := studyPrimaryButton(c, tr("再来一轮"), "arrow", false)
					if btn.Clicked() {
						a.study = studyState{selected: -1}
						a.startStudy()
					}
					ui.Row(c).Justify(ui.Center).Children(func() {
						if textButton(c, tr("返回学习首页")).Clicked() {
							a.study = studyState{selected: -1}
							a.loadReview()
						}
					})
				} else {
					btn := studyPrimaryButton(c, tr("返回学习首页"), "arrow", false)
					if btn.Clicked() {
						a.study = studyState{selected: -1}
						a.loadReview()
					}
					ui.Row(c).Justify(ui.Center).Children(func() {
						if textButton(c, tr("查看词汇表")).Clicked() {
							a.study = studyState{selected: -1}
							a.tab = 1
							a.loadReview()
						}
					})
				}
			})
		})
	})
}
