//go:build windows

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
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
	ahead        bool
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
	feedbackAt   time.Time
	finishedAt   time.Time
}

type studyPhase int

const (
	studyPhaseIntro studyPhase = iota
	studyPhaseChoose
	studyPhaseFeedback
	studyPhaseRecallReveal
	studyPhaseRecallRate
)

func (s *studyState) phase(ex service.StudyExercise) studyPhase {
	switch ex.Kind {
	case service.ExerciseIntro:
		return studyPhaseIntro
	case service.ExerciseChoiceMeaning, service.ExerciseChoiceWord:
		if s.checked {
			return studyPhaseFeedback
		}
		return studyPhaseChoose
	case service.ExerciseRecall:
		if s.meaningShown {
			return studyPhaseRecallRate
		}
		return studyPhaseRecallReveal
	default:
		return studyPhaseChoose
	}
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
	a.startStudyPlan(false)
}

func (a *application) startStudyAhead() {
	a.startStudyPlan(true)
}

func (a *application) studyAheadAvailable() bool {
	return a.cfg.Review.NewPerDay > 0 && a.overview.Total == 0 && a.overview.NewTotal > 0
}

func (a *application) startStudyPlan(ahead bool) {
	if a.svc == nil {
		return
	}
	now := time.Now()
	var plan service.StudyPlan
	var err error
	if ahead {
		plan, err = a.svc.StudyPlanAhead(now)
	} else {
		plan, err = a.svc.StudyPlan(now)
	}
	if err != nil {
		a.status = err.Error()
		a.bump()
		return
	}
	if len(plan.Exercises) == 0 {
		a.loadReview()
		a.bump()
		return
	}
	a.stopSpeech(nil)
	a.study = studyState{
		active:     true,
		ahead:      ahead,
		queue:      plan.Exercises,
		selected:   -1,
		retries:    map[string]int{},
		learnedNew: map[string]bool{},
		reviewed:   map[string]bool{},
		startedAt:  now,
	}
	a.status = ""
	a.bump()
}

func (a *application) exitStudy() {
	a.stopSpeech(nil)
	a.study = studyState{selected: -1}
	a.loadReview()
	a.bump()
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
	s.feedbackAt = time.Time{}
	if len(s.queue) == 0 {
		s.finished = true
		s.finishedAt = ui.Current().Now()
		if overview, err := a.svc.ReviewOverview(time.Now()); err == nil {
			a.overview = overview
			a.reviewDirty = false
		}
		a.refreshEntries()
		a.playStudyCue(studyCueComplete)
	}
	a.bump()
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
		a.bump()
		return
	}
	a.study.checked = true
	a.study.correct = correct
	a.study.lastInterval = result.IntervalDays
	a.study.feedbackAt = ui.Current().Now()
	a.study.graded++
	if correct {
		a.study.correctCount++
		a.playStudyCue(studyCueCorrect)
	} else {
		a.playStudyCue(studyCueWrong)
	}
	if !ex.New {
		a.study.reviewed[ex.EntryID] = true
	}
	if !correct && a.study.retries[ex.EntryID] < 2 {
		a.study.retries[ex.EntryID]++
		a.study.queue = append(a.study.queue, ex)
	}
	a.refreshEntries()
	a.bump()
}

func (a *application) studyChooseOption(ex service.StudyExercise, index int) {
	if a.study.phase(ex) != studyPhaseChoose || index < 0 || index >= len(ex.Options) {
		return
	}
	a.study.selected = index
	a.studyCheck(ex)
}

// studyRegisterKeys installs the window shortcuts for the current exercise.
// The elements are rebuilt whenever the study state or window changes, so the
// shortcuts last exactly as long as that exercise stays on screen.
func (a *application) studyRegisterKeys(ex service.StudyExercise) {
	ui.Shortcut(0, ui.KeyR, func() {
		a.toggleSpeech("study:"+ex.EntryID, ex.Word, ex.SourceLanguage, a.window, func(message string) {
			a.status = message
			a.bump()
		}, a.cfg.Review.AudioVolume)
		a.bump()
	})
	switch a.study.phase(ex) {
	case studyPhaseIntro:
		ui.Shortcut(0, ui.KeyEnter, func() {
			a.studyAdvance()
		})
		ui.Shortcut(0, ui.KeySpace, func() {
			a.studyAdvance()
		})
		ui.Shortcut(0, ui.KeyE, func() {
			a.study.meaningShown = !a.study.meaningShown
			a.bump()
		})
	case studyPhaseChoose:
		for i := range ex.Options {
			index := i
			ui.Shortcut(0, ui.KeyA+ui.Key(index), func() {
				a.studyChooseOption(ex, index)
			})
			ui.Shortcut(0, ui.Key1+ui.Key(index), func() {
				a.studyChooseOption(ex, index)
			})
		}
	case studyPhaseFeedback:
		ui.Shortcut(0, ui.KeyEnter, func() {
			a.studyAdvance()
		})
		ui.Shortcut(0, ui.KeySpace, func() {
			a.studyAdvance()
		})
	case studyPhaseRecallReveal:
		reveal := func() {
			a.study.meaningShown = true
			a.bump()
		}
		ui.Shortcut(0, ui.KeySpace, reveal)
		ui.Shortcut(0, ui.KeyEnter, reveal)
		ui.Shortcut(0, ui.KeyE, reveal)
	case studyPhaseRecallRate:
		for i, preview := range ex.Previews {
			rating := preview.Rating
			ui.Shortcut(0, ui.Key1+ui.Key(i), func() {
				a.studyRateRecall(ex, rating)
			})
		}
	}
}

func (a *application) studyRateRecall(ex service.StudyExercise, ratingName string) {
	rating, err := review.ParseRating(ratingName)
	if err != nil {
		a.status = err.Error()
		a.bump()
		return
	}
	if _, err := a.svc.ReviewRate(ex.EntryID, rating, time.Now()); err != nil {
		a.status = err.Error()
		a.bump()
		return
	}
	a.study.graded++
	if rating != review.Again {
		a.study.correctCount++
		a.playStudyCue(studyCueCorrect)
	} else {
		a.playStudyCue(studyCueWrong)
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

func studyPill(icon, text string, fg, bg style.Color) ui.Element {
	return studyPillWithBorder(icon, text, fg, bg, bg)
}

func studyPillWithBorder(icon, text string, fg, bg, _ style.Color) ui.Element {
	row := ui.Row().Style(style.Padding(metric("Space/4"), metric("Space/8")), style.Radius(studyChipRadius()), style.Background(bg), style.Gap(metric("Space/4")), style.Align(style.Center), style.NoShrink(true))
	row.Children(func() {
		if icon != "" {
			ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size"))).Draw(func(p *ui.Painter, r ui.Rect) {
				studyGlyphIcon(p, r, icon, fg)
			})
		}
		ui.Text(text).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(fg), style.SingleLine(true))
	})
	return row
}

func studyMotionEnabled() bool {
	return !ui.Untrack(func() bool { return ui.Current().Preferences().ReduceMotion })
}

func studyEaseOut(t float32) float32 {
	return ui.CubicBezier(.22, 1, .36, 1)(min(1, max(0, t)))
}

func studyPopEase(t float32) float32 {
	t = min(1, max(0, t))
	const c1 = 1.70158
	const c3 = c1 + 1
	u := t - 1
	return 1 + c3*u*u*u + c1*u*u
}

// studyDrawBurst paints an expandable ring and a set of confetti pieces
// radiating from (cx, cy). The painter's clock drives the whole burst, so
// it needs paint frames only, not view rebuilds.
func studyDrawBurst(p *ui.Painter, cx, cy float32, elapsed time.Duration, radius float32, count int, colors []style.Color, ring style.Color) {
	const span = 1100 * time.Millisecond
	if elapsed < 0 || elapsed >= span || count <= 0 || len(colors) == 0 {
		return
	}
	if ringT := float32(elapsed) / float32(500*time.Millisecond); ringT < 1 {
		ringT = min(1, max(0, ringT))
		r := radius * (.3 + .85*easeOut(ringT))
		if r > 0 {
			p.Border(ui.Rect{X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r}, ring.Alpha((1-ringT)*.55), 2.2*(1-ringT)+.6, r)
		}
	}
	for i := 0; i < count; i++ {
		seed := float32(i)*1.6180339 + .31
		delay := time.Duration((i*43)%140) * time.Millisecond
		if elapsed < delay {
			continue
		}
		k := float32(elapsed-delay) / float32(span-delay)
		if k >= 1 {
			continue
		}
		k = min(1, max(0, k))
		angle := float32(i)*2*math.Pi/float32(count) + .34*float32(math.Sin(float64(seed*5)))
		speed := .6 + .4*float32(math.Abs(math.Sin(float64(seed*3.1))))
		d := radius * speed * easeOut(k)
		gravity := radius * .58 * k * k
		x := cx + float32(math.Cos(float64(angle)))*d
		y := cy + float32(math.Sin(float64(angle)))*d + gravity
		size := 5.2 + 3.2*float32(math.Abs(math.Sin(float64(seed*11))))
		alpha := 1 - min(1, max(0, (k-.56)/.44))
		color := colors[i%len(colors)].Alpha(alpha)
		rot := float32((i%2)*2-1) * (260 + 100*float32(math.Sin(float64(seed)))) * k
		p.Transform(ui.Rotation(rot).Around(x, y), func() {
			switch i % 4 {
			case 0:
				p.Fill(ui.Rect{X: x - size*.38, Y: y - size*.38, W: size * .76, H: size * .76}, color, size*.38)
			case 1:
				p.Fill(ui.Rect{X: x - size*.32, Y: y - size, W: size * .64, H: size * 2}, color, size*.24)
			case 2:
				p.Fill(ui.Rect{X: x - size*.5, Y: y - size*.5, W: size, H: size}, color, size*.22)
			default:
				p.Fill(ui.Rect{X: x - size*.55, Y: y - size*.2, W: size * 1.1, H: size * .4}, color, size*.2)
			}
		})
	}
}

// studyDrawFall drops a few ribbons and dots through r for the summary reward.
func studyDrawFall(p *ui.Painter, r ui.Rect, elapsed time.Duration, colors []style.Color) {
	const span = 1750 * time.Millisecond
	if elapsed < 0 || elapsed >= span || len(colors) == 0 {
		return
	}
	cx := r.X + r.W/2
	spread := min(r.W*.38, 178)
	for i := 0; i < 14; i++ {
		seed := float32(i)*2.113 + .7
		delay := time.Duration(i*58) * time.Millisecond
		if elapsed < delay {
			continue
		}
		k := float32(elapsed-delay) / float32(span-delay)
		if k >= 1 {
			continue
		}
		k = min(1, max(0, k))
		x := cx + float32(math.Sin(float64(seed*17)))*spread
		x += float32(math.Sin(float64(seed*9+k*5))) * 9
		y := r.Y - 6 + (r.H+12)*(.18*k+.82*k*k)
		size := 5 + 2.4*float32(math.Abs(math.Sin(float64(seed*7))))
		alpha := (1 - min(1, max(0, (k-.7)/.3))) * .92
		color := colors[i%len(colors)].Alpha(alpha)
		rot := float32((i%2)*2-1) * (220 + 120*float32(math.Sin(float64(seed)))) * k
		p.Transform(ui.Rotation(rot).Around(x, y), func() {
			if i%3 == 0 {
				p.Fill(ui.Rect{X: x - size*.36, Y: y - size*.36, W: size * .72, H: size * .72}, color, size*.36)
			} else {
				p.Fill(ui.Rect{X: x - size*.3, Y: y - size*.95, W: size * .6, H: size * 1.9}, color, size*.22)
			}
		})
	}
}

func (a *application) studyProgressValue() float32 {
	if a.study.active {
		done := a.study.answered
		total := done + len(a.study.queue)
		if total > 0 {
			return float32(done) / float32(total)
		}
		return 0
	}
	_, _, progress := studyTodayProgress(a.overview)
	return progress
}

func (a *application) studyProgressBar(progress float32) ui.Element {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	anim := a.studyProgress
	if anim == nil {
		anim = ui.NewAnimated(progress, ui.Snappy)
	} else if anim.Target() != progress {
		anim.Set(progress)
	}
	p := studyColors()
	radius := metric("Space/8") / 2
	bar := ui.Row().Style(
		style.Grow(1),
		style.Height(metric("Space/8")),
		style.Radius(radius),
		style.Background(p.Track),
	)
	bar.Children(func() {
		ui.Box().Key("study-progress-fill").Style(
			style.Height(metric("Space/8")),
			style.Radius(radius),
			style.Background(p.Primary),
			style.Dynamic(func() style.Attr {
				v := anim.Get()
				if v < 0 {
					v = 0
				}
				if v > 1 {
					v = 1
				}
				minWidth := float32(0)
				if v > 0 {
					minWidth = metric("Space/8")
				}
				return style.Of(style.Width(style.Percent(v*100)), style.MinWidth(minWidth))
			}),
		)
	})
	return bar
}

// studyEnter plays a one-shot entrance pose as the element first appears:
// it starts at from and eases to its resting pose with the given animation.
func studyEnter(element ui.Element, from style.Transform, animation ui.Animation) ui.Element {
	return element.Style(
		ui.Animate(&ui.Transition{Animation: animation, Pose: true}),
		style.Enter(style.Pose(from)),
	)
}

func studySpring(bounce float32) ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: float64(bounce)}}
}

func (a *application) playStudyCue(cue studyCue) {
	gain := studyVolumeGain(a.cfg.Review.AudioVolume)
	if gain <= 0 {
		return
	}
	if a.studySound != nil {
		a.studySound(cue, gain)
		return
	}
	if a.window == nil {
		return
	}
	playStudyCue(cue, gain)
}

// studyHoverCue plays one quiet tick as the pointer enters an important study
// control, not on every rebuilt frame while it stays there.
func (a *application) studyHoverCue(el ui.Element, enabled bool) {
	if !enabled {
		return
	}
	if a.studySound == nil && a.window == nil {
		return
	}
	el.OnHover(func(in bool) {
		if in {
			a.playStudyCue(studyCueHover)
		}
	})
}

func (a *application) studyPrimaryButton(label, icon string, disabled bool) ui.Element {
	return a.studyPrimaryButtonKey(label, icon, "", disabled, false)
}

func (a *application) studyPrimaryButtonKey(label, icon, shortcut string, disabled, keepFocus bool) ui.Element {
	p := studyColors()
	radius := studyRadius()
	height := metric("Space/48")
	fill, lip, color := p.Primary, p.PrimaryPressed, p.OnPrimary
	attrs := []style.Attr{
		style.Height(height), style.MinHeight(height), style.Radius(radius), style.Padding(0, metric("Space/16")),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
			Colors:    true, Pose: true,
		}),
	}
	if disabled {
		fill, lip, color = p.Card, p.CardLip, p.InkMuted
		attrs = append(attrs,
			style.Background(fill),
			style.BorderWidth(1),
			style.BorderColor(p.CardBorder),
		)
	} else {
		attrs = append(attrs,
			style.Background(fill),
			style.Hover(style.Background(p.PrimaryHover), style.Y(-1)),
			style.Pressed(style.Background(p.PrimaryPressed), style.Scale(.96), style.Y(1)),
			style.FocusVisible(style.Background(p.PrimaryHover), style.Y(-1)),
		)
	}
	b := ui.ButtonBase().Label(label)
	if disabled {
		b = b.Disabled(true)
	}
	b = b.Style(attrs...).FocusRingOffset(2).Group()
	b.Draw(func(pnt *ui.Painter, r ui.Rect) {
		pnt.Clip(r, radius, func() {
			pnt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 3, W: r.W, H: 3}, lip, 0)
		})
	})
	b.Children(func() {
		ui.Row().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(metric("Space/8"))).Children(func() {
			if icon != "" {
				iconBox := ui.Box().Style(
					style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size")),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
				).Draw(func(pnt *ui.Painter, r ui.Rect) {
					drawIcon(pnt, r, icon, color)
				})
				if icon == "arrow" && !disabled {
					iconBox.Style(style.GroupHover(style.X(3)), style.GroupFocusWithin(style.X(3)))
				}
			}
			ui.Text(label).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(700), style.TextColor(color), style.SingleLine(true))
			if shortcut != "" {
				ui.Row().Style(style.Padding(2, metric("Space/8")), style.Radius(studyChipRadius()), style.Background(color.Alpha(.18))).Children(func() {
					ui.Text(shortcut).Style(style.FontSize(metric("Type/Caption")), style.FontWeight(700), style.TextColor(color), style.SingleLine(true))
				})
			}
		})
	})
	if keepFocus {
		b = b.AutoFocus(ui.FocusOptions{PreventScroll: true})
	}
	a.studyHoverCue(b, !disabled)
	return b
}

// studyGlyphIcon scales glyphs with their container for badges and large
// decorative icons; drawIcon caps icons at the compact control glyph size.
func studyGlyphIcon(p *ui.Painter, r ui.Rect, name string, color style.Color) {
	icon := iconSVG(name, color)
	if icon == nil {
		return
	}
	glyph := min(r.W, r.H)
	switch name {
	case "check":
		glyph *= 1.10
	case "close":
		glyph *= 1.22
	}
	p.Image(icon, ui.Rect{
		X: r.X + (r.W-glyph)/2,
		Y: r.Y + (r.H-glyph)/2,
		W: glyph,
		H: glyph,
	}, ui.Contain)
}

func studyKeyHint(text string) ui.Element {
	p := studyColors()
	row := ui.Row().Style(style.Justify(style.Center), style.Align(style.Center), style.Gap(metric("Space/8")), style.MinHeight(metric("Space/48")))
	row.Children(func() {
		ui.Box().Style(style.Width(metric("Space/16")), style.Height(metric("Space/16")), style.NoShrink(true)).Draw(func(pnt *ui.Painter, r ui.Rect) {
			drawIcon(pnt, r, "keyboard", p.InkMuted)
		})
		ui.Text(text).Style(style.FontSize(metric("Type/Caption")), style.TextColor(p.InkMuted), style.TextAlign(style.Center))
	})
	return row
}

func studyIconButton(icon, label string, size ...float32) ui.Element {
	p := studyColors()
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(buttonSize), style.Height(buttonSize), style.Radius(iconButtonRadius(buttonSize)),
		style.Background(style.Transparent),
		style.Hover(style.Background(p.PrimarySoft), style.Scale(1.06)),
		style.Pressed(style.Background(p.PrimarySoft), style.Scale(.88)),
		style.FocusVisible(style.Background(p.PrimarySoft), style.Scale(1.06)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
			Colors:    true, Pose: true,
		}),
	).FocusRingOffset(2)
	b.DrawOver(func(pnt *ui.Painter, r ui.Rect) {
		color := p.InkMuted
		switch {
		case pnt.Disabled():
			color = p.InkMuted
		case pnt.Pressed():
			color = p.PrimaryPressed
		case pnt.Hovered() || b.FocusVisible():
			color = p.Primary
		}
		drawIcon(pnt, r, icon, color)
	})
	return b
}

func (a *application) studyChoiceCard(label, sublabel string, emphasis bool) ui.Element {
	p := studyColors()
	radius := studyRadius()
	bg, border, ink, sub := p.Card, p.CardBorder, p.Ink, p.InkMuted
	if emphasis {
		bg, border, ink, sub = p.MintSoft, p.MintBorder, p.MintInk, p.MintInk
	}
	b := ui.ButtonBase().Label(label).Style(
		style.MinHeight(metric("Space/48")), style.Radius(radius),
		style.Padding(metric("Space/8"), metric("Space/8")), style.Grow(1), style.Basis(0),
		style.Background(bg), style.BorderWidth(1.25, 1.25, 3, 1.25), style.BorderColor(border),
		style.Hover(style.Background(p.PrimarySoft), style.BorderColor(p.Primary), style.Y(-2)),
		style.Pressed(style.Background(p.PrimarySoft), style.BorderColor(p.Primary), style.Scale(.95), style.Y(1)),
		style.FocusVisible(style.Background(p.PrimarySoft), style.BorderColor(p.Primary), style.Y(-2)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
			Colors:    true, Pose: true,
		}),
	).FocusRingOffset(2)
	b.Children(func() {
		ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Gap(metric("Space/2"))).Children(func() {
			ui.Text(label).Style(style.FontSize(metric("Type/Body")), style.FontWeight(700), style.TextColor(ink), style.SingleLine(true))
			if sublabel != "" {
				ui.Text(sublabel).Style(style.FontSize(metric("Type/Caption")), style.TextColor(sub), style.SingleLine(true))
			}
		})
	})
	a.studyHoverCue(b, true)
	return b
}

func (a *application) studyOptionButton(key string, index int, option string, selected, checked, isAnswer, grid bool) ui.Element {
	p := studyColors()
	radius := studyRadius()
	attrs := []style.Attr{
		style.MinHeight(metric("Space/48") + metric("Space/8")),
		style.Radius(radius),
		style.Padding(metric("Space/8"), metric("Space/12")),
		style.Justify(style.Start),
		style.Align(style.Center),
	}
	if grid {
		attrs = append(attrs, style.Grow(1), style.Basis(0), style.MinWidth(0))
	}
	bg, border := p.Card, p.CardBorder
	textColor, markerBg, markerFg := p.Ink, p.Rule, p.InkMuted
	strong := false
	switch {
	case checked && isAnswer:
		bg, border = p.MintSoft, p.Mint
		textColor, markerBg, markerFg = p.MintInk, p.Mint, p.OnMint
		strong = true
	case checked && selected:
		bg, border = p.CoralSoft, p.Coral
		textColor, markerBg, markerFg = p.CoralInk, p.Coral, p.OnCoral
		strong = true
	case checked:
		textColor, markerBg, markerFg = p.InkMuted, p.Rule, p.InkMuted
	case selected:
		bg, border = p.PrimarySoft, p.Primary
		textColor, markerBg, markerFg = p.PrimaryPressed, p.Primary, p.OnPrimary
		strong = true
	}
	hoverable := !checked && !selected
	animation := ui.Animation{Duration: 170 * time.Millisecond, Ease: ui.EaseOut}
	if checked && (isAnswer || selected) {
		animation = ui.Bouncy
	}
	attrs = append(attrs,
		style.Background(bg),
		style.BorderColor(border),
		ui.Animate(&ui.Transition{Animation: animation, Colors: true, Pose: true}),
	)
	if strong {
		attrs = append(attrs, style.BorderWidth(2, 2, 4, 2))
	} else {
		attrs = append(attrs, style.BorderWidth(1.25, 1.25, 3, 1.25))
	}
	if selected && !checked {
		attrs = append(attrs, style.Y(-1))
	}
	if hoverable {
		hoverAttrs := []style.Attr{
			style.Background(p.PrimarySoft), style.BorderColor(p.Primary), style.BorderWidth(2, 2, 4, 2),
			style.Y(-2),
		}
		attrs = append(attrs,
			style.Hover(hoverAttrs...),
			style.FocusVisible(hoverAttrs...),
		)
	}
	attrs = append(attrs,
		style.Pressed(style.Background(p.PrimarySoft), style.Scale(.96), style.Y(1)),
	)
	if checked && (isAnswer || selected) {
		attrs = append(attrs, style.Enter(style.Pose(style.Transform{Y: 3, Scale: .93})))
	}
	b := ui.ButtonBase().Key(key).Label(option).Style(attrs...).FocusRingOffset(2).Group()
	b.Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/12")), style.Align(style.Center)).Children(func() {
			markerAttrs := []style.Attr{
				style.Width(metric("Space/24")), style.Height(metric("Space/24")), style.NoShrink(true),
				style.Align(style.Center), style.Justify(style.Center), style.Radius(metric("Space/8")),
				style.Background(markerBg),
			}
			if hoverable {
				markerAttrs = append(markerAttrs,
					style.GroupHover(style.Background(p.PrimarySoft)),
					style.GroupFocusWithin(style.Background(p.PrimarySoft)),
				)
			}
			marker := ui.Row().Style(markerAttrs...)
			marker.Children(func() {
				textAttrs := []style.Attr{style.FontSize(metric("Type/Label")), style.FontWeight(800), style.TextColor(markerFg), style.SingleLine(true)}
				if hoverable {
					textAttrs = append(textAttrs,
						style.GroupHover(style.TextColor(p.Primary)),
						style.GroupFocusWithin(style.TextColor(p.Primary)),
					)
				}
				ui.Text(string(rune('A' + index))).Style(textAttrs...)
			})
			ui.Text(option).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(600), style.TextColor(textColor), style.Grow(1), style.MinWidth(0))
			if checked && (isAnswer || selected) {
				icon := "check"
				if !isAnswer {
					icon = "close"
				}
				badge := ui.Row().Style(style.Width(metric("Space/20")), style.Height(metric("Space/20")), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(metric("Space/24")/2), style.Background(markerBg))
				badge.Children(func() {
					ui.Box().Style(style.Width(metric("Space/12")+metric("Space/2")), style.Height(metric("Space/12")+metric("Space/2"))).Draw(func(pnt *ui.Painter, r ui.Rect) {
						studyGlyphIcon(pnt, r, icon, markerFg)
					})
				})
				studyEnter(badge, style.Transform{Scale: .3, Rotate: -30}, ui.Bouncy)
			}
		})
	})
	a.studyHoverCue(b, !checked)
	return b
}

func studyStatCard(icon, value, label string, grow bool) ui.Element {
	p := studyColors()
	iconBg, iconFg := p.Primary, p.OnPrimary
	switch icon {
	case "refresh":
		iconBg, iconFg = p.Amber, p.OnAmber
	case "star":
		iconBg, iconFg = p.Sky, p.OnSky
	case "check":
		iconBg, iconFg = p.Mint, p.OnMint
	}
	attrs := []style.Attr{
		style.Gap(metric("Space/8")),
		style.Padding(metric("Space/16")),
		style.Radius(studyRadius()),
		style.Background(p.Card),
		style.BorderColor(p.CardBorder),
		style.BorderWidth(1.25, 1.25, 3, 1.25),
	}
	if grow {
		attrs = append(attrs, style.Grow(1), style.Basis(0), style.MinWidth(0))
	}
	card := ui.Column().Style(attrs...)
	card.Children(func() {
		ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
			chip := ui.Row().Style(style.Width(metric("Space/24")), style.Height(metric("Space/24")), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(studyChipRadius()), style.Background(iconBg))
			chip.Children(func() {
				ui.Box().Style(style.Width(metric("Space/16")), style.Height(metric("Space/16"))).Draw(func(pnt *ui.Painter, r ui.Rect) {
					studyGlyphIcon(pnt, r, icon, iconFg)
				})
			})
			ui.Text(label).Style(style.FontSize(metric("Type/Label")), style.FontWeight(600), style.TextColor(p.InkMuted), style.SingleLine(true))
		})
		ui.Text(value).Style(style.FontSize(metric("Type/Title")), style.FontWeight(800), style.TextColor(p.Ink), style.SingleLine(true))
	})
	return card
}

func (a *application) studyWordPrompt(ex service.StudyExercise) {
	p := studyColors()
	ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
		ui.Text(ex.Word).Style(style.FontSize(metric("Type/Prompt")), style.FontWeight(style.Bold), style.TextColor(p.Ink), style.Shrink(1), style.MinWidth(0)).Selectable()
		a.speechButtonWithShortcut("study:"+ex.EntryID, ex.Word, ex.SourceLanguage, a.window, func(message string) {
			a.status = message
			a.bump()
		}, "R", a.cfg.Review.AudioVolume, metric("Type/Prompt"))
		if ex.Pronunciation != "" {
			studyPillWithBorder("", ex.Pronunciation, p.OnSky, p.Sky, p.Sky).
				Label(tr("音标"))
		}
	})
}

func (a *application) studyAnswerCard(ex service.StudyExercise) {
	p := studyColors()
	shown := a.study.meaningShown
	card := ui.Column().Style(style.Gap(metric("Space/8")), style.Padding(metric("Space/16")), style.Radius(studyRadius()), style.Background(p.Card), style.BorderColor(p.CardBorder), style.BorderWidth(1.25, 1.25, 3, 1.25))
	card.Children(func() {
		ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
			ui.Text(tr("释义")).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(p.Primary), style.SingleLine(true))
			if ex.PartOfSpeech != "" && shown {
				studyPillWithBorder("", tr(ex.PartOfSpeech), p.OnSky, p.Sky, p.Sky)
			}
			ui.Spacer()
			label, icon := tr("显示释义"), "eye"
			if shown {
				label, icon = tr("隐藏释义"), "eye-off"
			}
			studyIconButton(icon, label).OnClick(func() {
				a.study.meaningShown = !a.study.meaningShown
				a.bump()
			})
		})
		if !shown {
			ui.Column().Style(style.Gap(metric("Space/8"))).Children(func() {
				studyMaskBar(44)
				studyMaskBar(82)
				studyMaskBar(64)
				ui.Text(tr("点击眼睛查看释义")).Style(style.FontSize(metric("Type/Caption")), style.TextColor(p.InkMuted))
			})
			return
		}
		content := ui.Column().Style(style.Gap(metric("Space/8")))
		content.Children(func() {
			if ex.Meaning != "" {
				ui.Text(ex.Meaning).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(700), style.TextColor(p.Ink)).Selectable()
			}
			if ex.Example != "" {
				ui.Column().Style(style.Gap(metric("Space/2"))).Children(func() {
					ui.Text(ex.Example).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted)).Selectable()
					if ex.ExampleTranslation != "" {
						ui.Text(ex.ExampleTranslation).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted)).Selectable()
					}
				})
			}
		})
		studyEnter(content, style.Transform{Y: 8}, ui.Animation{Duration: 260 * time.Millisecond, Ease: studyEaseOut})
	})
}

func studyMaskBar(widthPercent float32) ui.Element {
	p := studyColors()
	return ui.Box().Style(style.Height(metric("Space/8")), style.Width(style.Percent(widthPercent)), style.Radius(metric("Space/4")), style.Background(p.Rule))
}

func studyFeedback(key string, correct bool, title, subtitle string, contentW float32, startedAt time.Time) {
	p := studyColors()
	bg, border, ink, icon, onBadge := p.MintSoft, p.Mint, p.MintInk, "check", p.OnMint
	if !correct {
		bg, border, ink, icon, onBadge = p.CoralSoft, p.Coral, p.CoralInk, "close", p.OnCoral
	}
	wrap := ui.Column().Key(key).Style(style.Grow(1))
	if !correct && studyMotionEnabled() {
		shake := ui.Keyframes([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 70 * time.Millisecond, Value: -8, Ease: ui.EaseOut},
			{At: 140 * time.Millisecond, Value: 7, Ease: ui.EaseInOut},
			{At: 210 * time.Millisecond, Value: -5, Ease: ui.EaseInOut},
			{At: 280 * time.Millisecond, Value: 3, Ease: ui.EaseInOut},
			{At: 350 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
		})
		wrap.Style(ui.LivePose(ui.AnimatedPose{X: shake}))
	}
	wrap.Children(func() {
		panel := ui.Row().Key(key+"-panel").Style(style.Grow(1), style.Padding(metric("Space/12"), metric("Space/16")), style.Radius(studyRadius()), style.Background(bg), style.BorderColor(border), style.Gap(metric("Space/12")), style.Align(style.Center), style.BorderWidth(2, 2, 4, 2))
		panel.Children(func() {
			ui.Box().Style(style.Width(metric("Space/32")), style.Height(metric("Space/32")), style.NoShrink(true)).
				Draw(func(pnt *ui.Painter, r ui.Rect) {
					elapsed := pnt.Now().Sub(startedAt)
					cx, cy := r.X+r.W/2, r.Y+r.H/2
					scale := float32(1)
					if !pnt.ReduceMotion() {
						t := min(1, max(0, float32(elapsed)/float32(440*time.Millisecond)))
						scale = .4 + .6*studyPopEase(t)
						if correct {
							if elapsed < 1150*time.Millisecond {
								pnt.AnimationFrame()
							}
							studyDrawBurst(pnt, cx, cy, elapsed, 62, 15,
								[]style.Color{p.Mint, p.Amber, p.Primary, p.Sky}, p.Mint)
						}
					}
					radius := min(r.W, r.H) / 2 * scale
					pnt.Fill(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, border, radius)
					inset := radius * .42
					studyGlyphIcon(pnt, ui.Rect{X: cx - inset, Y: cy - inset, W: 2 * inset, H: 2 * inset}, icon, onBadge)
				})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/2"))).Children(func() {
				ui.Text(title).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(800), style.TextColor(ink))
				if subtitle != "" {
					ui.Text(subtitle).Style(style.FontSize(metric("Type/Body")), style.TextColor(ink.Alpha(.82)))
				}
			})
			if correct && contentW >= 500 {
				ui.Box().Style(style.Width(metric("Space/48")+metric("Space/24")), style.Height(metric("Space/48")), style.NoShrink(true)).
					Draw(func(pnt *ui.Painter, r ui.Rect) {
						elapsed := pnt.Now().Sub(startedAt)
						if !pnt.ReduceMotion() && elapsed < 1500*time.Millisecond {
							pnt.AnimationFrame()
						}
						pop := float32(1)
						if !pnt.ReduceMotion() {
							t := min(1, max(0, float32(elapsed-140*time.Millisecond)/float32(480*time.Millisecond)))
							pop = .2 + .8*studyPopEase(t)
						}
						hornSize := metric("Space/32") * pop
						hx, hy := r.X+r.W*.34, r.Y+r.H*.56
						pnt.Transform(ui.Rotation(-10).Around(hx, hy), func() {
							studyGlyphIcon(pnt, ui.Rect{X: hx - hornSize/2, Y: hy - hornSize/2, W: hornSize, H: hornSize}, "party-popper", p.Coral)
						})
						sparkSize := metric("Space/16") * pop
						sx, sy := r.X+r.W*.78, r.Y+r.H*.34
						studyGlyphIcon(pnt, ui.Rect{X: sx - sparkSize/2, Y: sy - sparkSize/2, W: sparkSize, H: sparkSize}, "sparkles", p.Amber)
						spark2 := sparkSize * .68
						sx2, sy2 := r.X+r.W*.72, r.Y+r.H*.76
						studyGlyphIcon(pnt, ui.Rect{X: sx2 - spark2/2, Y: sy2 - spark2/2, W: spark2, H: spark2}, "sparkles", p.Mint)
					})
			}
		})
		bounce := float32(.08)
		if correct {
			bounce = .2
		}
		studyEnter(panel, style.Transform{Y: 14, Scale: .96}, studySpring(bounce))
	})
}

func studyEmptyNote(text string) {
	p := studyColors()
	ui.Column().Style(style.Padding(metric("Space/16")), style.Radius(studyRadius()), style.Background(p.Card), style.BorderColor(p.CardBorder), style.BorderWidth(1.25, 1.25, 3, 1.25)).Children(func() {
		ui.Text(text).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted))
	})
}

func (a *application) studyPage() {
	if a.study.active {
		a.studySession()
		return
	}
	a.studyHome()
}

func studyTodayProgress(overview service.ReviewOverview) (done, total int, progress float32) {
	done = overview.Completed
	total = overview.Completed + overview.Total
	if total > 0 {
		progress = float32(done) / float32(total)
	}
	return done, total, progress
}

func (a *application) studyProgressBlock(done, total int, progress float32) ui.Element {
	p := studyColors()
	block := ui.Column().Style(style.Gap(metric("Space/4")))
	block.Children(func() {
		a.studyProgressBar(progress)
		ui.Row().Children(func() {
			ui.Textf(tr("今日进度 %d / %d"), done, total).
				Style(style.FontSize(metric("Type/Label")), style.FontWeight(600), style.TextColor(p.InkMuted), style.SingleLine(true))
			ui.Spacer()
			ui.Textf("%d%%", int(math.Round(float64(progress)*100))).
				Style(style.FontSize(metric("Type/Label")), style.FontWeight(800), style.TextColor(p.Primary), style.SingleLine(true))
		})
	})
	return block
}

func (a *application) studyStatsPanel(overview service.ReviewOverview, width float32) ui.Element {
	p := studyColors()
	panel := ui.Column().Style(style.Width(width), style.NoShrink(true), style.Padding(metric("Space/16")), style.Radius(studyRadius()), style.Background(p.Card), style.BorderColor(p.CardBorder), style.Gap(metric("Space/12")), style.BorderWidth(1.25, 1.25, 3, 1.25))
	panel.Children(func() {
		ui.Text(tr("今日概览")).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(p.InkMuted), style.SingleLine(true))
		rows := []struct {
			icon, label, value string
			iconBg, iconFg     style.Color
		}{
			{"refresh", tr("待复习"), fmt.Sprint(overview.Due), p.Amber, p.OnAmber},
			{"star", tr("今日新词"), fmt.Sprint(overview.New), p.Sky, p.OnSky},
			{"check", tr("已学单词"), fmt.Sprint(overview.Learned), p.Mint, p.OnMint},
		}
		for _, row := range rows {
			ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
				chip := ui.Row().Style(style.Width(metric("Space/24")), style.Height(metric("Space/24")), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(studyChipRadius()), style.Background(row.iconBg))
				chip.Children(func() {
					ui.Box().Style(style.Width(metric("Space/16")), style.Height(metric("Space/16"))).Draw(func(pnt *ui.Painter, r ui.Rect) {
						studyGlyphIcon(pnt, r, row.icon, row.iconFg)
					})
				})
				ui.Text(row.label).Style(style.FontSize(metric("Type/Body")), style.FontWeight(600), style.TextColor(p.InkMuted), style.SingleLine(true))
				ui.Spacer()
				ui.Text(row.value).Style(style.FontSize(metric("Type/Title")), style.FontWeight(800), style.TextColor(p.Ink), style.SingleLine(true))
			})
		}
		ui.Spacer()
		done, total, progress := studyTodayProgress(overview)
		a.studyProgressBlock(done, total, progress)
	})
	return panel
}

func (a *application) studyHome() {
	c := ui.Current()
	w := c.Size().Peek().Width
	s := uiSpacing.Main
	overview := a.overview
	p := studyColors()
	homeW := min(metric("Layout/StudyMaxWidth"), max(float32(240), w-s.InsetX-a.contentInsetX()))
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
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX()), style.Gap(metric("Space/16"))).Children(func() {
		ui.Row().Style(style.Justify(style.Center)).Children(func() {
			ui.Row().Style(style.Width(homeW), style.MinHeight(metric("Control/Height")), style.Align(style.Center)).Children(func() {
				ui.Text(tr("学习")).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(p.Ink))
				ui.Spacer()
				if overview.Streak > 0 {
					studyPillWithBorder("flame", fmt.Sprintf(tr("连续 %d 天"), overview.Streak), p.OnAmber, p.Amber, p.Amber).
						Label(tr("连续学习天数"))
				} else {
					studyPillWithBorder("flame", fmt.Sprintf(tr("连续 %d 天"), overview.Streak), p.InkMuted, p.Rule, p.Rule).
						Label(tr("连续学习天数"))
				}
			})
		})
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Row().Style(style.Justify(style.Center), style.Align(style.Start)).Children(func() {
				ui.Column().Style(style.Width(homeW), style.Gap(metric("Space/16"))).Children(func() {
					if sidePanel {
						ui.Row().Style(style.Gap(cardGap), style.Align(style.Stretch)).Children(func() {
							a.studyHero(overview, true, false)
							a.studyStatsPanel(overview, sideW)
						})
					} else {
						a.studyHero(overview, false, true)
						var statsWrap ui.Element
						if stackedStats {
							statsWrap = ui.Column().Style(style.Gap(metric("Space/8")))
						} else {
							statsWrap = ui.Row().Style(style.Gap(metric("Space/12")), style.Align(style.Stretch))
						}
						statsWrap.Children(func() {
							studyStatCard("refresh", fmt.Sprint(overview.Due), tr("待复习"), !stackedStats)
							studyStatCard("star", fmt.Sprint(overview.New), tr("今日新词"), !stackedStats)
							studyStatCard("check", fmt.Sprint(overview.Learned), tr("已学单词"), !stackedStats)
						})
					}
					ui.Column().Style(style.Gap(metric("Space/8"))).Children(func() {
						ui.Textf(tr("今日单词（%d）"), overview.Total).
							Style(style.FontSize(metric("Type/Reading")), style.FontWeight(700), style.TextColor(p.Ink))
						if len(overview.Items) == 0 {
							studyEmptyNote(tr("今天没有待学习的单词"))
						} else if queueCols == 1 {
							for _, item := range overview.Items {
								a.studyQueueRow(item, false)
							}
						} else {
							for i := 0; i < len(overview.Items); i += queueCols {
								row := ui.Row().Style(style.Gap(cardGap), style.Align(style.Stretch))
								row.Children(func() {
									for j := 0; j < queueCols; j++ {
										if index := i + j; index < len(overview.Items) {
											a.studyQueueRow(overview.Items[index], true)
										} else {
											ui.Box().Style(style.Grow(1), style.Basis(0))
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

func (a *application) studyHero(overview service.ReviewOverview, grow, showProgress bool) {
	p := studyColors()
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
	case a.cfg.Review.NewPerDay > 0 && overview.NewTotal > 0:
		title = tr("今日任务完成")
		subtitle = fmt.Sprintf(tr("还有 %d 个新词未学，可以提前学习。"), overview.NewTotal)
		cta = tr("提前学习新词")
		icon = "bolt"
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
	ahead := overview.Total == 0 && a.cfg.Review.NewPerDay > 0 && overview.NewTotal > 0
	done, totalToday, progress := studyTodayProgress(overview)
	heroAttrs := []style.Attr{
		style.Gap(metric("Space/16")),
		style.Padding(metric("Space/24")),
		style.Radius(studyRadius()),
		style.Background(p.Card),
		style.BorderColor(p.CardBorder),
		style.BorderWidth(1.25, 1.25, 3, 1.25),
	}
	if grow {
		heroAttrs = append(heroAttrs, style.Grow(1), style.Basis(0), style.MinWidth(0))
	}
	hero := ui.Column().Style(heroAttrs...)
	hero.Children(func() {
		ui.Row().Style(style.Gap(metric("Space/16")), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/8"))).Children(func() {
				ui.Text(tr("每日学习")).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(p.Primary), style.SingleLine(true))
				ui.Text(title).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold), style.TextColor(p.Ink), style.MaxLines(2))
				ui.Text(subtitle).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted), style.MaxLines(3))
			})
			ui.Box().Style(style.Width(metric("Space/48")+metric("Space/32")), style.Height(metric("Space/48")+metric("Space/32")), style.NoShrink(true)).
				Draw(func(pnt *ui.Painter, r ui.Rect) {
					pnt.FillGradient(r, ui.LinearGradient{
						Angle: 135,
						Stops: []ui.GradientStop{{Color: p.Primary, At: 0}, {Color: p.Sky, At: 1}},
					}, r.W/2)
					inset := r.W * 0.20
					studyGlyphIcon(pnt, ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, icon, p.OnPrimary)
				})
		})
		if showProgress {
			a.studyProgressBlock(done, totalToday, progress)
		}
		btn := a.studyPrimaryButton(cta, icon, overview.Total == 0 && !ahead)
		btn.OnClick(func() {
			if overview.Total > 0 {
				a.loadReview()
				a.startStudy()
			} else if ahead {
				a.startStudyAhead()
			}
			a.bump()
		})
	})
}

func (a *application) studyQueueRow(item service.ReviewItem, grid bool) {
	p := studyColors()
	attrs := []style.Attr{
		style.Padding(metric("Space/12"), metric("Space/12")),
		style.Radius(studyRadius()),
		style.MinHeight(metric("Space/48") + metric("Space/16")),
		style.Justify(style.Start),
		style.Align(style.Center),
		style.Background(p.Card),
		style.BorderWidth(1.25, 1.25, 3, 1.25),
		style.BorderColor(p.CardBorder),
		style.Hover(style.Background(p.PrimarySoft), style.BorderColor(p.Primary), style.Y(-2)),
		style.FocusVisible(style.Background(p.PrimarySoft), style.BorderColor(p.Primary), style.Y(-2)),
		style.Pressed(style.Background(p.PrimarySoft), style.Scale(.98), style.Y(1)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
			Colors:    true, Pose: true,
		}),
	}
	if grid {
		attrs = append(attrs, style.Grow(1), style.Basis(0), style.MinWidth(0))
	}
	b := ui.ButtonBase().Key(item.Entry.ID).Label(tr("学习词条：") + item.Entry.Word).Style(attrs...).FocusRingOffset(2)
	b.Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/12")), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/2"))).Children(func() {
				ui.Text(item.Entry.Word).Style(style.FontSize(metric("Type/Reading")), style.FontWeight(700), style.TextColor(p.Ink), style.SingleLine(true))
				detail := item.Entry.Definition.Pronunciation
				if len(item.Entry.Definition.Senses) > 0 {
					meaning := item.Entry.Definition.Senses[0].Meaning
					if detail != "" {
						detail += "  ·  "
					}
					detail += meaning
				}
				if detail != "" {
					ui.Text(detail).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted), style.SingleLine(true))
				}
			})
			switch {
			case item.New:
				studyPillWithBorder("", tr("新词"), p.OnPrimary, p.Primary, p.Primary)
			case item.OverdueDays > 0:
				studyPillWithBorder("", fmt.Sprintf(tr("逾期 %d 天"), item.OverdueDays), p.OnCoral, p.Coral, p.Coral)
			default:
				studyPillWithBorder("", tr("今天到期"), p.OnAmber, p.Amber, p.Amber)
			}
		})
	})
	a.studyHoverCue(b, true)
	b.OnClick(func() {
		a.stopSpeech(a.selectedEntry)
		a.selectedEntry = item.Entry.ID
		a.vocabDetail = true
		a.tab = 1
		a.status = ""
		a.bump()
	})
}

func (a *application) studySession() {
	c := ui.Current()
	s := uiSpacing.Main
	w := c.Size().Peek().Width
	pageWidth := w - s.InsetX - a.contentInsetX()
	contentW := min(float32(680), pageWidth-2*metric("Space/24"))
	if contentW < 160 {
		contentW = 160
	}
	ui.Shortcut(0, ui.KeyEscape, func() {
		a.exitStudy()
	})
	if a.study.finished {
		a.studySummary(contentW)
		return
	}
	ex := a.study.current()
	a.studyRegisterKeys(ex)
	p := studyColors()
	done := a.study.answered
	total := done + len(a.study.queue)
	progress := float32(0)
	if total > 0 {
		progress = float32(done) / float32(total)
	}
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(metric("Space/12"), s.InsetX, metric("Space/16"), a.contentInsetX()), style.Gap(metric("Space/12"))).Children(func() {
		ui.Row().Style(style.Justify(style.Center)).Children(func() {
			ui.Row().Style(style.Width(contentW), style.Align(style.Center), style.Gap(metric("Space/8"))).Children(func() {
				studyIconButton("close", tr("退出学习")).OnClick(func() {
					a.exitStudy()
				})
				a.studyProgressBar(progress)
				studyPillWithBorder("", fmt.Sprintf("%d / %d", min(done+1, total), total),
					p.OnPrimary, p.Primary, p.Primary)
			})
		})
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Row().Style(style.Justify(style.Center)).Children(func() {
				stage := ui.Column().Key(fmt.Sprintf("stage-%s-%s-%d", ex.EntryID, ex.Kind, done)).
					Style(style.Width(contentW), style.Gap(metric("Space/16")), style.Padding(metric("Space/16"), 0, metric("Space/16"), 0))
				stage.Children(func() {
					a.studyExercise(ex, contentW)
				})
				studyEnter(stage, style.Transform{Y: 14, Scale: .992}, ui.Animation{Duration: 280 * time.Millisecond, Ease: studyEaseOut})
			})
		})
		ui.Row().Style(style.Justify(style.Center)).Children(func() {
			ui.Column().Style(style.Width(contentW), style.Gap(metric("Space/8"))).Children(func() {
				a.studyFooter(ex)
			})
		})
	})
}

func (a *application) studyExercise(ex service.StudyExercise, contentW float32) {
	switch ex.Kind {
	case service.ExerciseIntro:
		a.studyIntro(ex)
	case service.ExerciseChoiceMeaning, service.ExerciseChoiceWord:
		a.studyChoice(ex, contentW)
	case service.ExerciseRecall:
		a.studyRecall(ex)
	}
}

func (a *application) studyIntro(ex service.StudyExercise) {
	p := studyColors()
	ui.Column().Style(style.Gap(metric("Space/12"))).Children(func() {
		ui.Row().Children(func() {
			studyPillWithBorder("sparkles", tr("新单词"), p.OnPrimary, p.Primary, p.Primary)
		})
		a.studyWordPrompt(ex)
		a.studyAnswerCard(ex)
		ui.Text(tr("先认识它，马上就能在练习里见到。")).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted))
	})
}

func (a *application) studyChoice(ex service.StudyExercise, contentW float32) {
	p := studyColors()
	meaningChoice := ex.Kind == service.ExerciseChoiceMeaning
	prompt := tr("选择正确的释义")
	if !meaningChoice {
		prompt = tr("选择对应的单词")
	}
	wideOptions := contentW >= 560
	ui.Column().Style(style.Gap(metric("Space/12"))).Children(func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			ui.Text(prompt).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(p.InkMuted), style.SingleLine(true))
			ui.Spacer()
			if ex.New {
				studyPillWithBorder("bolt", tr("新词练习"), p.OnSky, p.Sky, p.Sky)
			}
		})
		if meaningChoice {
			a.studyWordPrompt(ex)
		} else {
			ui.Column().Style(style.Gap(metric("Space/8"))).Children(func() {
				if ex.PartOfSpeech != "" {
					ui.Row().Children(func() {
						studyPillWithBorder("", tr(ex.PartOfSpeech), p.OnSky, p.Sky, p.Sky)
					})
				}
				ui.Text(ex.Meaning).Style(style.FontSize(metric("Type/Title")), style.FontWeight(700), style.TextColor(p.Ink), style.MaxLines(4))
			})
		}
		optionButton := func(index int) ui.Element {
			option := ex.Options[index]
			key := fmt.Sprintf("study-option-%s-%s-%d", ex.EntryID, ex.Kind, index)
			b := a.studyOptionButton(key, index, option, a.study.selected == index, a.study.checked, index == ex.Answer, wideOptions)
			b.OnClick(func() {
				a.studyChooseOption(ex, index)
			})
			return b
		}
		if wideOptions {
			for i := 0; i < len(ex.Options); i += 2 {
				ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Stretch)).Children(func() {
					optionButton(i)
					if i+1 < len(ex.Options) {
						optionButton(i + 1)
					} else {
						ui.Box().Style(style.Grow(1), style.Basis(0))
					}
				})
			}
		} else {
			ui.Column().Style(style.Gap(metric("Space/8"))).Children(func() {
				for i := range ex.Options {
					optionButton(i)
				}
			})
		}
		if a.study.checked {
			key := fmt.Sprintf("study-feedback-%s-%s-%d", ex.EntryID, ex.Kind, a.study.answered)
			if a.study.correct {
				studyFeedback(key, true, tr("答对了！"), fmt.Sprintf(tr("下次复习：%d 天后"), max(1, a.study.lastInterval)), contentW, a.study.feedbackAt)
			} else {
				answerText := ""
				if ex.Answer >= 0 && ex.Answer < len(ex.Options) {
					answerText = ex.Options[ex.Answer]
				}
				studyFeedback(key, false, tr("正确答案：")+answerText, tr("别担心，这个词稍后还会再出现。"), contentW, a.study.feedbackAt)
			}
		}
	})
}

func (a *application) studyRecall(ex service.StudyExercise) {
	p := studyColors()
	ui.Column().Style(style.Gap(metric("Space/12"))).Children(func() {
		ui.Text(tr("回想它的意思")).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(p.InkMuted), style.SingleLine(true))
		a.studyWordPrompt(ex)
		a.studyAnswerCard(ex)
		if !a.study.meaningShown {
			return
		}
		ui.Text(tr("你记住了吗？")).Style(style.FontSize(metric("Type/Label")), style.FontWeight(700), style.TextColor(p.InkMuted), style.SingleLine(true))
		var wrap ui.Element
		if len(ex.Previews) <= 2 {
			wrap = ui.Column().Style(style.Gap(metric("Space/8")))
		} else {
			wrap = ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Stretch))
		}
		wrap.Children(func() {
			for _, preview := range ex.Previews {
				rating := preview.Rating
				button := a.studyChoiceCard(studyRatingLabel(preview.Rating), studyIntervalLabel(preview.IntervalDays), preview.Rating == "good")
				button.OnClick(func() {
					a.studyRateRecall(ex, rating)
				})
			}
		})
	})
}

func (a *application) studyFooter(ex service.StudyExercise) {
	p := studyColors()
	switch a.study.phase(ex) {
	case studyPhaseIntro:
		btn := a.studyPrimaryButtonKey(tr("开始练习"), "arrow", "Enter", false, false)
		btn.OnClick(func() {
			a.studyAdvance()
		})
		studyKeyHint(tr("按 E 显示或隐藏释义"))
	case studyPhaseChoose:
		studyKeyHint(tr("按 A–D 或 1–4 选择答案"))
	case studyPhaseFeedback:
		btn := a.studyPrimaryButtonKey(tr("继续"), "arrow", "Enter", false, true)
		btn.OnClick(func() {
			a.studyAdvance()
		})
	case studyPhaseRecallReveal:
		studyKeyHint(tr("按空格或 Enter 显示释义"))
	case studyPhaseRecallRate:
		ui.Text(tr("根据回忆的难易程度选择")).Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted), style.TextAlign(style.Center))
		studyKeyHint(tr("按 1–4 评分"))
	}
}

func (a *application) studySummaryContinue() {
	a.study = studyState{selected: -1}
	if a.overview.Total > 0 {
		a.startStudy()
	} else if a.studyAheadAvailable() {
		a.startStudyAhead()
	} else {
		a.loadReview()
	}
	a.bump()
}

func (a *application) studySummary(contentW float32) {
	s := a.study
	p := studyColors()
	accuracy := 0
	if s.graded > 0 {
		accuracy = int(math.Round(float64(s.correctCount) * 100 / float64(s.graded)))
	}
	confetti := []style.Color{p.Primary, p.Amber, p.Mint, p.Sky, p.Coral}
	ui.Shortcut(0, ui.KeyEnter, func() {
		a.studySummaryContinue()
	})
	ui.Shortcut(0, ui.KeySpace, func() {
		a.studySummaryContinue()
	})
	scroll := ui.ScrollView().Style(style.Grow(1), style.MinHeight(0))
	startedAt := s.finishedAt
	scroll.Children(func() {
		ui.Row().Style(style.Justify(style.Center)).Children(func() {
			ui.Column().Style(style.Width(contentW), style.Padding(metric("Space/24"), 0), style.Gap(metric("Space/16"))).Children(func() {
				celebrate := ui.Box().Style(style.Grow(1), style.Width(contentW), style.Height(148))
				celebrate.Draw(func(pnt *ui.Painter, r ui.Rect) {
					elapsed := time.Duration(0)
					if !startedAt.IsZero() {
						elapsed = pnt.Now().Sub(startedAt)
					} else {
						elapsed = 4 * time.Second
					}
					motion := !pnt.ReduceMotion()
					if motion && elapsed < 1900*time.Millisecond {
						pnt.AnimationFrame()
					}
					cx, cy := r.X+r.W/2, r.Y+r.H*.46
					if motion {
						studyDrawFall(pnt, r, elapsed, confetti)
						studyDrawBurst(pnt, cx, cy, elapsed, 96, 24, confetti, p.Mint)
					}
					pop := float32(1)
					if motion {
						pop = max(.001, studyPopEase(float32(elapsed)/float32(520*time.Millisecond)))
					}
					badge := 64 * pop
					if badge > 0 {
						rect := ui.Rect{X: cx - badge/2, Y: cy - badge/2, W: badge, H: badge}
						pnt.FillGradient(rect, ui.LinearGradient{
							Angle: 135,
							Stops: []ui.GradientStop{{Color: p.Mint, At: 0}, {Color: p.Sky, At: 1}},
						}, badge/2)
						inset := badge * .20
						studyGlyphIcon(pnt, ui.Rect{X: rect.X + inset, Y: rect.Y + inset, W: badge - 2*inset, H: badge - 2*inset}, "check", p.OnMint)
						if motion && elapsed > 140*time.Millisecond {
							deco := studyPopEase(float32(elapsed-140*time.Millisecond) / float32(460*time.Millisecond))
							if deco > 0 {
								left := 30 * deco
								pnt.Transform(ui.Rotation(-22).Around(cx-badge*1.02, cy-badge*.34), func() {
									studyGlyphIcon(pnt, ui.Rect{X: cx - badge*1.02 - left/2, Y: cy - badge*.34 - left/2, W: left, H: left}, "party-popper", p.Coral)
								})
								right := 24 * deco
								pnt.Transform(ui.Rotation(16).Around(cx+badge*1.06, cy-badge*.68), func() {
									studyGlyphIcon(pnt, ui.Rect{X: cx + badge*1.06 - right/2, Y: cy - badge*.68 - right/2, W: right, H: right}, "sparkles", p.Amber)
								})
							}
						} else if !motion {
							studyGlyphIcon(pnt, ui.Rect{X: cx - badge*1.02 - 15, Y: cy - badge*.34 - 15, W: 30, H: 30}, "party-popper", p.Coral)
							studyGlyphIcon(pnt, ui.Rect{X: cx + badge*1.06 - 12, Y: cy - badge*.68 - 12, W: 24, H: 24}, "sparkles", p.Amber)
						}
					}
				})
				title := ui.Text(tr("今日学习完成！")).Style(style.FontSize(metric("Type/Prompt")), style.FontWeight(style.Bold), style.TextColor(p.Ink), style.TextAlign(style.Center))
				studyEnter(title, style.Transform{Y: 10}, ui.Animation{Duration: 300 * time.Millisecond, Ease: studyEaseOut})
				studyEnter(ui.Textf(tr("完成了 %d 个练习，记忆会更牢固。"), s.answered).
					Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted), style.TextAlign(style.Center)),
					style.Transform{Y: 8}, ui.Animation{Duration: 280 * time.Millisecond, Ease: studyEaseOut, Delay: 80 * time.Millisecond})
				var statsWrap ui.Element
				if contentW >= 420 {
					statsWrap = ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Stretch))
				} else {
					statsWrap = ui.Column().Style(style.Gap(metric("Space/8")))
				}
				statsWrap.Children(func() {
					statEnter := func(index int, card ui.Element) {
						studyEnter(card, style.Transform{Y: 14, Scale: .96}, ui.Animation{
							Duration: 280 * time.Millisecond, Ease: ui.EaseOut,
							Delay: time.Duration(160+index*70) * time.Millisecond,
						})
					}
					statEnter(0, studyStatCard("graduation-cap", fmt.Sprint(len(s.learnedNew)), tr("新学单词"), contentW >= 420))
					statEnter(1, studyStatCard("refresh", fmt.Sprint(len(s.reviewed)), tr("复习单词"), contentW >= 420))
					statEnter(2, studyStatCard("check", fmt.Sprintf("%d%%", accuracy), tr("正确率"), contentW >= 420))
				})
				ui.Row().Style(style.Justify(style.Center)).Children(func() {
					pill := studyPillWithBorder("flame", fmt.Sprintf(tr("连续 %d 天"), a.overview.Streak), p.OnAmber, p.Amber, p.Amber)
					studyEnter(pill, style.Transform{Y: 8, Scale: .9}, studySpring(.3))
				})
				if remaining := a.overview.Total; remaining > 0 {
					ui.Textf(tr("今日还剩 %d 个词，休息一下或继续下一轮都可以。"), remaining).
						Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted), style.TextAlign(style.Center))
					btn := a.studyPrimaryButtonKey(tr("再来一轮"), "arrow", "Enter", false, false)
					btn.OnClick(func() {
						a.study = studyState{selected: -1}
						a.startStudy()
						a.bump()
					})
					ui.Row().Style(style.Justify(style.Center)).Children(func() {
						textButton(tr("返回学习首页")).OnClick(func() {
							a.study = studyState{selected: -1}
							a.loadReview()
							a.bump()
						})
					})
				} else {
					if a.studyAheadAvailable() {
						ui.Textf(tr("还有 %d 个新词未学，可以提前学习。"), a.overview.NewTotal).
							Style(style.FontSize(metric("Type/Body")), style.TextColor(p.InkMuted), style.TextAlign(style.Center))
						btn := a.studyPrimaryButtonKey(tr("提前学习新词"), "bolt", "Enter", false, false)
						btn.OnClick(func() {
							a.study = studyState{selected: -1}
							a.startStudyAhead()
							a.bump()
						})
					} else {
						btn := a.studyPrimaryButtonKey(tr("返回学习首页"), "arrow", "Enter", false, false)
						btn.OnClick(func() {
							a.study = studyState{selected: -1}
							a.loadReview()
							a.bump()
						})
					}
					ui.Row().Style(style.Justify(style.Center), style.Gap(metric("Space/16"))).Children(func() {
						if a.studyAheadAvailable() {
							textButton(tr("返回学习首页")).OnClick(func() {
								a.study = studyState{selected: -1}
								a.loadReview()
								a.bump()
							})
						}
						textButton(tr("查看词汇表")).OnClick(func() {
							a.study = studyState{selected: -1}
							a.tab = 1
							a.loadReview()
							a.bump()
						})
					})
				}
			})
		})
	})
}
