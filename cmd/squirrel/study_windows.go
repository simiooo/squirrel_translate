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
		return
	}
	if len(plan.Exercises) == 0 {
		a.loadReview()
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
}

func (a *application) studyChooseOption(ex service.StudyExercise, index int) {
	if a.study.phase(ex) != studyPhaseChoose || index < 0 || index >= len(ex.Options) {
		return
	}
	a.study.selected = index
	a.studyCheck(ex)
}

func (a *application) studyKeys(c *ui.Context, ex service.StudyExercise) bool {
	if c.Shortcut(0, ui.KeyR) {
		a.toggleSpeech("study:"+ex.EntryID, ex.Word, ex.SourceLanguage, a.window, func(message string) {
			a.status = message
		}, a.cfg.Review.AudioVolume)
		return true
	}
	switch a.study.phase(ex) {
	case studyPhaseIntro:
		enter := c.Shortcut(0, ui.KeyEnter)
		space := c.Shortcut(0, ui.KeySpace)
		reveal := c.Shortcut(0, ui.KeyE)
		if enter || space {
			a.studyAdvance()
			return true
		}
		if reveal {
			a.study.meaningShown = !a.study.meaningShown
			return true
		}
	case studyPhaseChoose:
		hit := -1
		for i := range ex.Options {
			letter := c.Shortcut(0, ui.KeyA+ui.Key(i))
			digit := c.Shortcut(0, ui.Key1+ui.Key(i))
			if (letter || digit) && hit < 0 {
				hit = i
			}
		}
		if hit >= 0 {
			a.studyChooseOption(ex, hit)
			return true
		}
	case studyPhaseFeedback:
		enter := c.Shortcut(0, ui.KeyEnter)
		space := c.Shortcut(0, ui.KeySpace)
		if enter || space {
			a.studyAdvance()
			return true
		}
	case studyPhaseRecallReveal:
		space := c.Shortcut(0, ui.KeySpace)
		enter := c.Shortcut(0, ui.KeyEnter)
		reveal := c.Shortcut(0, ui.KeyE)
		if space || enter || reveal {
			a.study.meaningShown = true
			return true
		}
	case studyPhaseRecallRate:
		hit := ""
		for i, preview := range ex.Previews {
			if c.Shortcut(0, ui.Key1+ui.Key(i)) && hit == "" {
				hit = preview.Rating
			}
		}
		if hit != "" {
			a.studyRateRecall(ex, hit)
			return true
		}
	}
	return false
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

func studyPill(c *ui.Context, icon, text string, fg, bg ui.Color) ui.Element {
	return studyPillWithBorder(c, icon, text, fg, bg, bg)
}

func studyPillWithBorder(c *ui.Context, icon, text string, fg, bg, _ ui.Color) ui.Element {
	row := ui.Row(c).Padding(metric("Space/4"), metric("Space/8")).Radius(studyChipRadius()).Background(bg).
		Gap(metric("Space/4")).AlignItems(ui.Center).Shrink(0)
	row.Children(func() {
		if icon != "" {
			ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Draw(func(p *ui.Painter, r ui.Rect) {
				studyGlyphIcon(p, r, icon, fg)
			})
		}
		ui.Text(c, text).FontSize(metric("Type/Label")).FontWeight(700).TextColor(fg).SingleLine()
	})
	return row
}

func studyMotionEnabled(c *ui.Context) bool {
	return !c.Preferences().ReduceMotion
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
func studyDrawBurst(p *ui.Painter, cx, cy float32, elapsed time.Duration, radius float32, count int, colors []ui.Color, ring ui.Color) {
	const span = 1100 * time.Millisecond
	if elapsed < 0 || elapsed >= span || count <= 0 || len(colors) == 0 {
		return
	}
	if ringT := float32(elapsed) / float32(500*time.Millisecond); ringT < 1 {
		ringT = min(1, max(0, ringT))
		r := radius * (.3 + .85*easeOut(ringT))
		if r > 0 {
			p.Stroke(ui.Rect{X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r}, ring.Alpha((1-ringT)*.55), r, 2.2*(1-ringT)+.6)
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
		p.Transform(ui.Rotation(rot), x, y, func() {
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
func studyDrawFall(p *ui.Painter, r ui.Rect, elapsed time.Duration, colors []ui.Color) {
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
		p.Transform(ui.Rotation(rot), x, y, func() {
			if i%3 == 0 {
				p.Fill(ui.Rect{X: x - size*.36, Y: y - size*.36, W: size * .72, H: size * .72}, color, size*.36)
			} else {
				p.Fill(ui.Rect{X: x - size*.3, Y: y - size*.95, W: size * .6, H: size * 1.9}, color, size*.22)
			}
		})
	}
}

func studyProgressBar(c *ui.Context, progress float32) ui.Element {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	p := studyColors(c)
	bar := ui.Box(c).Grow(1).Height(metric("Space/8"))
	shown := bar.AnimateTo("study-progress", progress, ui.Snappy)
	shown = min(1, max(0, shown))
	track := p.Track
	fill := p.Primary
	bar.Draw(func(pnt *ui.Painter, r ui.Rect) {
		radius := r.H / 2
		pnt.Fill(r, track, radius)
		if shown > 0 {
			w := r.W * shown
			if w < r.H {
				w = r.H
			}
			pnt.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, fill, radius)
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
	if a.studySound == nil && a.window == nil {
		return
	}
	state := ui.Local(el, "study-hover", func() bool { return false })
	if state == nil {
		return
	}
	hovered := enabled && el.Hovered()
	if hovered && !*state {
		*state = true
		a.playStudyCue(studyCueHover)
	} else if !hovered && *state {
		*state = false
	}
}

func (a *application) studyPrimaryButton(c *ui.Context, label, icon string, disabled bool) ui.Element {
	return a.studyPrimaryButtonKey(c, label, icon, "", disabled, false)
}

func (a *application) studyPrimaryButtonKey(c *ui.Context, label, icon, shortcut string, disabled, keepFocus bool) ui.Element {
	p := studyColors(c)
	radius := studyRadius()
	height := metric("Space/48")
	b := ui.ButtonBase(c).Label(label).Height(height).MinHeight(height).Radius(radius).
		Padding(0, metric("Space/16")).FocusRingOffset(2)
	fill, lip, color := p.Primary, p.PrimaryPressed, p.OnPrimary
	switch {
	case disabled:
		b = b.Disabled(true).Border(1, p.CardBorder)
		fill, lip, color = p.Card, p.CardLip, p.InkMuted
	case b.Pressed():
		fill, lip = p.PrimaryPressed, p.PrimaryPressed
	case b.Hovered() || b.FocusVisible():
		fill = p.PrimaryHover
	}
	colors := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}
	fill = b.AnimateColor("fill", fill, colors)
	lip = b.AnimateColor("lip", lip, colors)
	b.Draw(func(pnt *ui.Painter, r ui.Rect) {
		pnt.Fill(r, fill, radius)
		pnt.Clip(r, radius, func() {
			pnt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 3, W: r.W, H: 3}, lip, 0)
		})
	})
	b.Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.Center).Justify(ui.Center).Gap(metric("Space/8")).Children(func() {
			if icon != "" {
				iconBox := ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Draw(func(pnt *ui.Painter, r ui.Rect) {
					drawIcon(pnt, r, icon, color)
				})
				nudge := float32(0)
				if icon == "arrow" && !disabled && (b.Hovered() || b.FocusVisible()) {
					nudge = 3
				}
				iconBox.AnimatePose(ui.Pose{X: nudge}, ui.Snappy)
			}
			ui.Text(c, label).FontSize(metric("Type/Reading")).FontWeight(700).TextColor(color).SingleLine()
			if shortcut != "" {
				ui.Row(c).Padding(2, metric("Space/8")).Radius(studyChipRadius()).Background(color.Alpha(.18)).Children(func() {
					ui.Text(c, shortcut).FontSize(metric("Type/Caption")).FontWeight(700).TextColor(color).SingleLine()
				})
			}
		})
	})
	pose := ui.Pose{}
	if !disabled {
		switch {
		case b.Pressed():
			pose.Scale = .96
			pose.Y = 1
		case b.Hovered() || b.FocusVisible():
			pose.Y = -1
		}
	}
	b = b.AnimatePose(pose, studySpring(.22))
	if keepFocus {
		b = b.Focus(ui.FocusOptions{PreventScroll: true})
	}
	a.studyHoverCue(b, !disabled)
	return b
}

// studyGlyphIcon scales glyphs with their container for badges and large
// decorative icons; drawIcon caps icons at the compact control glyph size.
func studyGlyphIcon(p *ui.Painter, r ui.Rect, name string, color ui.Color) {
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

func studyKeyHint(c *ui.Context, text string) ui.Element {
	p := studyColors(c)
	row := ui.Row(c).Justify(ui.Center).AlignItems(ui.Center).Gap(metric("Space/8")).MinHeight(metric("Space/48"))
	row.Children(func() {
		ui.Box(c).Size(metric("Space/16"), metric("Space/16")).Shrink(0).Draw(func(pnt *ui.Painter, r ui.Rect) {
			drawIcon(pnt, r, "keyboard", p.InkMuted)
		})
		ui.Text(c, text).FontSize(metric("Type/Caption")).TextColor(p.InkMuted).TextAlign(ui.Center)
	})
	return row
}

func studyIconButton(c *ui.Context, icon, label string, size ...float32) ui.Element {
	p := studyColors(c)
	buttonSize := uiSpacing.Controls.IconButtonSize
	if len(size) > 0 {
		buttonSize = size[0]
	}
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).Size(buttonSize, buttonSize).
		Radius(iconButtonRadius(buttonSize)).FocusRingOffset(2)
	color := p.InkMuted
	bg := ui.Color{}
	if b.Pressed() {
		color, bg = p.PrimaryPressed, p.PrimarySoft
	} else if b.Hovered() || b.FocusVisible() {
		color, bg = p.Primary, p.PrimarySoft
	}
	if bg != (ui.Color{}) {
		b.Background(b.AnimateColor("icon-bg", bg, ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}))
	}
	b.DrawOver(func(pnt *ui.Painter, r ui.Rect) { drawIcon(pnt, r, icon, color) })
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = .88
	} else if b.Hovered() || b.FocusVisible() {
		pose.Scale = 1.06
	}
	return b.AnimatePose(pose, ui.Snappy)
}

func (a *application) studyChoiceCard(c *ui.Context, label, sublabel string, emphasis bool) ui.Element {
	p := studyColors(c)
	radius := studyRadius()
	b := ui.ButtonBase(c).Label(label).MinHeight(metric("Space/48")).Radius(radius).
		Padding(metric("Space/8"), metric("Space/8")).Grow(1).Basis(0).FocusRingOffset(2)
	bg, border, ink, sub := p.Card, p.CardBorder, p.Ink, p.InkMuted
	if emphasis {
		bg, border, ink, sub = p.MintSoft, p.MintBorder, p.MintInk, p.MintInk
	}
	if b.Pressed() {
		bg = p.PrimarySoft
		border = p.Primary
	} else if b.Hovered() || b.FocusVisible() {
		bg, border = p.PrimarySoft, p.Primary
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg = b.AnimateColor("rating-bg", bg, anim)
	border = b.AnimateColor("rating-border", border, anim)
	ink = b.AnimateColor("rating-ink", ink, anim)
	sub = b.AnimateColor("rating-sub", sub, anim)
	bgColor := bg
	b.Background(bgColor).BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(border)
	b.Children(func() {
		ui.Column(c).Grow(1).AlignItems(ui.Center).Gap(metric("Space/2")).Children(func() {
			ui.Text(c, label).FontSize(metric("Type/Body")).FontWeight(700).TextColor(ink).SingleLine()
			if sublabel != "" {
				ui.Text(c, sublabel).FontSize(metric("Type/Caption")).TextColor(sub).SingleLine()
			}
		})
	})
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = .95
		pose.Y = 1
	} else if b.Hovered() || b.FocusVisible() {
		pose.Y = -2
	}
	b = b.AnimatePose(pose, studySpring(.24))
	a.studyHoverCue(b, true)
	return b
}

func (a *application) studyOptionButton(c *ui.Context, key string, index int, option string, selected, checked, isAnswer, grid bool) ui.Element {
	p := studyColors(c)
	radius := studyRadius()
	b := ui.ButtonBase(c).Key(key).Label(option).
		MinHeight(metric("Space/48")+metric("Space/8")).Radius(radius).
		Padding(metric("Space/8"), metric("Space/12")).
		Justify(ui.Start).AlignItems(ui.Center).FocusRingOffset(2)
	if grid {
		b.Grow(1).Basis(0).MinWidth(0)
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
	case b.Hovered() || b.FocusVisible():
		bg, border = p.PrimarySoft, p.Primary
		markerBg, markerFg = p.PrimarySoft, p.Primary
		strong = true
	}
	if b.Pressed() {
		bg = p.PrimarySoft
	}
	colors := ui.Animation{Duration: 170 * time.Millisecond, Ease: ui.EaseOut}
	bg = b.AnimateColor("option-bg", bg, colors)
	border = b.AnimateColor("option-border", border, colors)
	textColor = b.AnimateColor("option-text", textColor, colors)
	markerBg = b.AnimateColor("option-marker-bg", markerBg, colors)
	markerFg = b.AnimateColor("option-marker-fg", markerFg, colors)
	b.Background(bg)
	if strong {
		b.BorderWidth(2, 2, 4, 2).BorderColor(border)
	} else {
		b.BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(border)
	}
	b.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
			marker := ui.Row(c).Size(metric("Space/24"), metric("Space/24")).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Radius(metric("Space/8")).Background(markerBg)
			marker.Children(func() {
				ui.Text(c, string(rune('A'+index))).FontSize(metric("Type/Label")).FontWeight(800).
					TextColor(markerFg).SingleLine()
			})
			ui.Text(c, option).FontSize(metric("Type/Reading")).FontWeight(600).TextColor(textColor).Grow(1).MinWidth(0)
			if checked && (isAnswer || selected) {
				icon := "check"
				if !isAnswer {
					icon = "close"
				}
				badge := ui.Row(c).Size(metric("Space/20"), metric("Space/20")).Shrink(0).
					AlignItems(ui.Center).Justify(ui.Center).Radius(metric("Space/24") / 2).Background(markerBg)
				badge.Children(func() {
					ui.Box(c).Size(metric("Space/12")+metric("Space/2"), metric("Space/12")+metric("Space/2")).Draw(func(pnt *ui.Painter, r ui.Rect) {
						studyGlyphIcon(pnt, r, icon, markerFg)
					})
				})
				studyEnter(c, badge, ui.Pose{Scale: .3, Rotate: -30}, ui.Bouncy)
			}
		})
	})
	pose := ui.Pose{}
	animation := studySpring(.2)
	if b.Pressed() {
		pose.Scale = .96
		pose.Y = 1
	} else if (b.Hovered() || b.FocusVisible()) && !checked {
		pose.Y = -2
	} else if selected && !checked {
		pose.Y = -1
	}
	if checked && (isAnswer || selected) {
		popped := ui.Local(b, "result-pop", func() bool { return false })
		if popped != nil && !*popped {
			*popped = true
			pose.Y = 3
			pose.Scale = .93
			c.Invalidate()
		}
		animation = ui.Bouncy
	}
	entered := ui.Local(b, "entered", func() bool { return false })
	if entered != nil && !*entered {
		*entered = true
		pose.Y += 8
		pose.Scale = min(pose.Scale, .97)
		c.Invalidate()
	}
	b = b.AnimatePose(pose, animation)
	a.studyHoverCue(b, !checked)
	return b
}

func studyStatCard(c *ui.Context, icon, value, label string, grow bool) ui.Element {
	p := studyColors(c)
	iconBg, iconFg := p.Primary, p.OnPrimary
	switch icon {
	case "refresh":
		iconBg, iconFg = p.Amber, p.OnAmber
	case "star":
		iconBg, iconFg = p.Sky, p.OnSky
	case "check":
		iconBg, iconFg = p.Mint, p.OnMint
	}
	card := ui.Column(c).Gap(metric("Space/8")).Padding(metric("Space/16")).Radius(studyRadius()).
		Background(p.Card).BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(p.CardBorder)
	if grow {
		card.Grow(1).Basis(0).MinWidth(0)
	}
	card.Children(func() {
		ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
			chip := ui.Row(c).Size(metric("Space/24"), metric("Space/24")).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Radius(studyChipRadius()).Background(iconBg)
			chip.Children(func() {
				ui.Box(c).Size(metric("Space/16"), metric("Space/16")).Draw(func(pnt *ui.Painter, r ui.Rect) {
					studyGlyphIcon(pnt, r, icon, iconFg)
				})
			})
			ui.Text(c, label).FontSize(metric("Type/Label")).FontWeight(600).TextColor(p.InkMuted).SingleLine()
		})
		ui.Text(c, value).FontSize(metric("Type/Title")).FontWeight(800).TextColor(p.Ink).SingleLine()
	})
	return card
}

func (a *application) studyWordPrompt(c *ui.Context, ex service.StudyExercise) {
	p := studyColors(c)
	ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
		ui.Text(c, ex.Word).FontSize(metric("Type/Prompt")).Bold().TextColor(p.Ink).Selectable().Shrink(1).MinWidth(0)
		a.speechButtonWithShortcut(c, "study:"+ex.EntryID, ex.Word, ex.SourceLanguage, a.window, func(message string) {
			a.status = message
		}, "R", a.cfg.Review.AudioVolume, metric("Type/Prompt"))
		if ex.Pronunciation != "" {
			studyPillWithBorder(c, "", ex.Pronunciation, p.OnSky, p.Sky, p.Sky).
				Label(tr("音标"))
		}
	})
}

func (a *application) studyAnswerCard(c *ui.Context, ex service.StudyExercise) {
	p := studyColors(c)
	shown := a.study.meaningShown
	card := ui.Column(c).Gap(metric("Space/8")).Padding(metric("Space/16")).Radius(studyRadius()).
		Background(p.Card).BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(p.CardBorder)
	card.Children(func() {
		ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tr("释义")).FontSize(metric("Type/Label")).FontWeight(700).
				TextColor(p.Primary).SingleLine()
			if ex.PartOfSpeech != "" && shown {
				studyPillWithBorder(c, "", tr(ex.PartOfSpeech), p.OnSky, p.Sky, p.Sky)
			}
			ui.Spacer(c)
			label, icon := tr("显示释义"), "eye"
			if shown {
				label, icon = tr("隐藏释义"), "eye-off"
			}
			if studyIconButton(c, icon, label).Clicked() {
				a.study.meaningShown = !a.study.meaningShown
			}
		})
		if !shown {
			ui.Column(c).Gap(metric("Space/8")).Children(func() {
				studyMaskBar(c, 44)
				studyMaskBar(c, 82)
				studyMaskBar(c, 64)
				ui.Text(c, tr("点击眼睛查看释义")).FontSize(metric("Type/Caption")).
					TextColor(p.InkMuted)
			})
			return
		}
		content := ui.Column(c).Gap(metric("Space/8"))
		content.Children(func() {
			if ex.Meaning != "" {
				ui.Text(c, ex.Meaning).FontSize(metric("Type/Reading")).FontWeight(700).TextColor(p.Ink).Selectable()
			}
			if ex.Example != "" {
				ui.Column(c).Gap(metric("Space/2")).Children(func() {
					ui.Text(c, ex.Example).FontSize(metric("Type/Body")).TextColor(p.InkMuted).Selectable()
					if ex.ExampleTranslation != "" {
						ui.Text(c, ex.ExampleTranslation).FontSize(metric("Type/Body")).TextColor(p.InkMuted).Selectable()
					}
				})
			}
		})
		studyEnter(c, content, ui.Pose{Y: 8, Fade: 1}, ui.Animation{Duration: 260 * time.Millisecond, Ease: studyEaseOut})
	})
}

func studyMaskBar(c *ui.Context, widthPercent float32) ui.Element {
	p := studyColors(c)
	return ui.Box(c).Height(metric("Space/8")).WidthPercent(widthPercent).Radius(metric("Space/4")).
		Background(p.Rule)
}

func studyFeedback(c *ui.Context, key string, correct bool, title, subtitle string, contentW float32) {
	p := studyColors(c)
	bg, border, ink, icon, onBadge := p.MintSoft, p.Mint, p.MintInk, "check", p.OnMint
	if !correct {
		bg, border, ink, icon, onBadge = p.CoralSoft, p.Coral, p.CoralInk, "close", p.OnCoral
	}
	wrap := ui.Column(c).Key(key).Grow(1)
	started := ui.Local(wrap, "anim-start", func() time.Time { return c.Now() })
	startedAt := c.Now()
	if started != nil {
		startedAt = *started
	}
	if !correct && studyMotionEnabled(c) {
		shake := wrap.Keyframes("shake", []ui.Keyframe{
			{At: 0, Value: 0},
			{At: 70 * time.Millisecond, Value: -8, Ease: ui.EaseOut},
			{At: 140 * time.Millisecond, Value: 7, Ease: ui.EaseInOut},
			{At: 210 * time.Millisecond, Value: -5, Ease: ui.EaseInOut},
			{At: 280 * time.Millisecond, Value: 3, Ease: ui.EaseInOut},
			{At: 350 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
		})
		wrap.Translate(shake, 0)
	}
	wrap.Children(func() {
		panel := ui.Row(c).Key(key+"-panel").Grow(1).Padding(metric("Space/12"), metric("Space/16")).
			Radius(studyRadius()).Background(bg).BorderWidth(2, 2, 4, 2).BorderColor(border).
			Gap(metric("Space/12")).AlignItems(ui.Center)
		panel.Children(func() {
			ui.Box(c).Size(metric("Space/32"), metric("Space/32")).Shrink(0).
				Draw(func(pnt *ui.Painter, r ui.Rect) {
					elapsed := pnt.Now().Sub(startedAt)
					cx, cy := r.X+r.W/2, r.Y+r.H/2
					scale := float32(1)
					if studyMotionEnabled(c) {
						t := min(1, max(0, float32(elapsed)/float32(440*time.Millisecond)))
						scale = .4 + .6*studyPopEase(t)
						if correct {
							if elapsed < 1150*time.Millisecond {
								pnt.AnimationFrame()
							}
							studyDrawBurst(pnt, cx, cy, elapsed, 62, 15,
								[]ui.Color{p.Mint, p.Amber, p.Primary, p.Sky}, p.Mint)
						}
					}
					radius := min(r.W, r.H) / 2 * scale
					pnt.Fill(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius}, border, radius)
					inset := radius * .42
					studyGlyphIcon(pnt, ui.Rect{X: cx - inset, Y: cy - inset, W: 2 * inset, H: 2 * inset}, icon, onBadge)
				})
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/2")).Children(func() {
				ui.Text(c, title).FontSize(metric("Type/Reading")).FontWeight(800).TextColor(ink)
				if subtitle != "" {
					ui.Text(c, subtitle).FontSize(metric("Type/Body")).TextColor(ink.Alpha(.82))
				}
			})
			if correct && contentW >= 500 {
				ui.Box(c).Width(metric("Space/48") + metric("Space/24")).Height(metric("Space/48")).Shrink(0).
					Draw(func(pnt *ui.Painter, r ui.Rect) {
						elapsed := pnt.Now().Sub(startedAt)
						if studyMotionEnabled(c) && elapsed < 1500*time.Millisecond {
							pnt.AnimationFrame()
						}
						pop := float32(1)
						if studyMotionEnabled(c) {
							t := min(1, max(0, float32(elapsed-140*time.Millisecond)/float32(480*time.Millisecond)))
							pop = .2 + .8*studyPopEase(t)
						}
						hornSize := metric("Space/32") * pop
						hx, hy := r.X+r.W*.34, r.Y+r.H*.56
						pnt.Transform(ui.Rotation(-10), hx, hy, func() {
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
		studyEnter(c, panel, ui.Pose{Y: 14, Scale: .96}, studySpring(bounce))
	})
}

func studyEmptyNote(c *ui.Context, text string) {
	p := studyColors(c)
	ui.Column(c).Padding(metric("Space/16")).Radius(studyRadius()).Background(p.Card).
		BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(p.CardBorder).Children(func() {
		ui.Text(c, text).FontSize(metric("Type/Body")).TextColor(p.InkMuted)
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
	p := studyColors(c)
	block := ui.Column(c).Gap(metric("Space/4"))
	block.Children(func() {
		studyProgressBar(c, progress)
		ui.Row(c).Children(func() {
			ui.Text(c, fmt.Sprintf(tr("今日进度 %d / %d"), done, total)).
				FontSize(metric("Type/Label")).FontWeight(600).TextColor(p.InkMuted).SingleLine()
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("%d%%", int(math.Round(float64(progress)*100)))).
				FontSize(metric("Type/Label")).FontWeight(800).TextColor(p.Primary).SingleLine()
		})
	})
	return block
}

func studyStatsPanel(c *ui.Context, overview service.ReviewOverview, width float32) ui.Element {
	p := studyColors(c)
	panel := ui.Column(c).Width(width).Shrink(0).Padding(metric("Space/16")).Radius(studyRadius()).
		Background(p.Card).BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(p.CardBorder).Gap(metric("Space/12"))
	panel.Children(func() {
		ui.Text(c, tr("今日概览")).FontSize(metric("Type/Label")).FontWeight(700).
			TextColor(p.InkMuted).SingleLine()
		rows := []struct {
			icon, label, value string
			iconBg, iconFg     ui.Color
		}{
			{"refresh", tr("待复习"), fmt.Sprint(overview.Due), p.Amber, p.OnAmber},
			{"star", tr("今日新词"), fmt.Sprint(overview.New), p.Sky, p.OnSky},
			{"check", tr("已学单词"), fmt.Sprint(overview.Learned), p.Mint, p.OnMint},
		}
		for _, row := range rows {
			ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
				chip := ui.Row(c).Size(metric("Space/24"), metric("Space/24")).Shrink(0).
					AlignItems(ui.Center).Justify(ui.Center).Radius(studyChipRadius()).Background(row.iconBg)
				chip.Children(func() {
					ui.Box(c).Size(metric("Space/16"), metric("Space/16")).Draw(func(pnt *ui.Painter, r ui.Rect) {
						studyGlyphIcon(pnt, r, row.icon, row.iconFg)
					})
				})
				ui.Text(c, row.label).FontSize(metric("Type/Body")).FontWeight(600).TextColor(p.InkMuted).SingleLine()
				ui.Spacer(c)
				ui.Text(c, row.value).FontSize(metric("Type/Title")).FontWeight(800).TextColor(p.Ink).SingleLine()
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
	p := studyColors(c)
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
				ui.Text(c, tr("学习")).FontSize(metric("Type/Title")).Bold().TextColor(p.Ink)
				ui.Spacer(c)
				if overview.Streak > 0 {
					studyPillWithBorder(c, "flame", fmt.Sprintf(tr("连续 %d 天"), overview.Streak), p.OnAmber, p.Amber, p.Amber).
						Label(tr("连续学习天数"))
				} else {
					studyPillWithBorder(c, "flame", fmt.Sprintf(tr("连续 %d 天"), overview.Streak), p.InkMuted, p.Rule, p.Rule).
						Label(tr("连续学习天数"))
				}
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
							FontSize(metric("Type/Reading")).FontWeight(700).TextColor(p.Ink)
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
	p := studyColors(c)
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
	hero := ui.Column(c).Gap(metric("Space/16")).Padding(metric("Space/24")).Radius(studyRadius()).
		Background(p.Card).BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(p.CardBorder)
	if grow {
		hero.Grow(1).Basis(0).MinWidth(0)
	}
	hero.Children(func() {
		ui.Row(c).Gap(metric("Space/16")).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/8")).Children(func() {
				ui.Text(c, tr("每日学习")).FontSize(metric("Type/Label")).FontWeight(700).
					TextColor(p.Primary).SingleLine()
				ui.Text(c, title).FontSize(metric("Type/Title")).Bold().TextColor(p.Ink).MaxLines(2)
				ui.Text(c, subtitle).FontSize(metric("Type/Body")).TextColor(p.InkMuted).MaxLines(3)
			})
			ui.Box(c).Size(metric("Space/48")+metric("Space/32"), metric("Space/48")+metric("Space/32")).Shrink(0).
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
			studyProgressBlock(c, done, totalToday, progress)
		}
		btn := a.studyPrimaryButton(c, cta, icon, overview.Total == 0 && !ahead)
		if btn.Clicked() {
			if overview.Total > 0 {
				a.loadReview()
				a.startStudy()
			} else if ahead {
				a.startStudyAhead()
			}
		}
	})
}

func (a *application) studyQueueRow(c *ui.Context, item service.ReviewItem, grid bool) {
	p := studyColors(c)
	b := ui.ButtonBase(c).Key(item.Entry.ID).Label(tr("学习词条：")+item.Entry.Word).
		Padding(metric("Space/12"), metric("Space/12")).Radius(studyRadius()).
		MinHeight(metric("Space/48") + metric("Space/16")).
		Justify(ui.Start).AlignItems(ui.Center).FocusRingOffset(2)
	if grid {
		b.Grow(1).Basis(0).MinWidth(0)
	}
	bg, border := p.Card, p.CardBorder
	if b.Hovered() || b.FocusVisible() {
		bg, border = p.PrimarySoft, p.Primary
	}
	if b.Pressed() {
		bg = p.PrimarySoft
	}
	colors := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	b.Background(b.AnimateColor("row-bg", bg, colors)).
		BorderWidth(1.25, 1.25, 3, 1.25).BorderColor(b.AnimateColor("row-border", border, colors))
	b.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/2")).Children(func() {
				ui.Text(c, item.Entry.Word).FontSize(metric("Type/Reading")).FontWeight(700).TextColor(p.Ink).SingleLine()
				detail := item.Entry.Definition.Pronunciation
				if len(item.Entry.Definition.Senses) > 0 {
					meaning := item.Entry.Definition.Senses[0].Meaning
					if detail != "" {
						detail += "  ·  "
					}
					detail += meaning
				}
				if detail != "" {
					ui.Text(c, detail).FontSize(metric("Type/Body")).TextColor(p.InkMuted).SingleLine()
				}
			})
			switch {
			case item.New:
				studyPillWithBorder(c, "", tr("新词"), p.OnPrimary, p.Primary, p.Primary)
			case item.OverdueDays > 0:
				studyPillWithBorder(c, "", fmt.Sprintf(tr("逾期 %d 天"), item.OverdueDays), p.OnCoral, p.Coral, p.Coral)
			default:
				studyPillWithBorder(c, "", tr("今天到期"), p.OnAmber, p.Amber, p.Amber)
			}
		})
	})
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = .98
		pose.Y = 1
	} else if b.Hovered() || b.FocusVisible() {
		pose.Y = -2
	}
	b.AnimatePose(pose, ui.Snappy)
	a.studyHoverCue(b, true)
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
	if c.Shortcut(0, ui.KeyEscape) {
		a.exitStudy()
		a.studyHome(c)
		return
	}
	if a.study.finished {
		if a.studySummaryKeys(c) {
			if !a.study.active {
				a.studyHome(c)
				return
			}
			if a.study.finished {
				a.studySummary(c, contentW)
				return
			}
		} else {
			a.studySummary(c, contentW)
			return
		}
	} else {
		ex := a.study.current()
		if a.studyKeys(c, ex) {
			if !a.study.active {
				a.studyHome(c)
				return
			}
			if a.study.finished {
				a.studySummary(c, contentW)
				return
			}
		}
	}
	p := studyColors(c)
	ex := a.study.current()
	done := a.study.answered
	total := done + len(a.study.queue)
	progress := float32(0)
	if total > 0 {
		progress = float32(done) / float32(total)
	}
	ui.Column(c).Grow(1).MinHeight(0).Padding(metric("Space/12"), s.InsetX, metric("Space/16"), a.contentInsetX(c)).
		Gap(metric("Space/12")).Children(func() {
		ui.Row(c).Justify(ui.Center).Children(func() {
			ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(metric("Space/8")).Children(func() {
				if studyIconButton(c, "close", tr("退出学习")).Clicked() {
					a.exitStudy()
				}
				studyProgressBar(c, progress)
				studyPillWithBorder(c, "", fmt.Sprintf("%d / %d", min(done+1, total), total),
					p.OnPrimary, p.Primary, p.Primary)
			})
		})
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Row(c).Justify(ui.Center).Children(func() {
				stage := ui.Column(c).Key(fmt.Sprintf("stage-%s-%s-%d", ex.EntryID, ex.Kind, done)).
					Width(contentW).Gap(metric("Space/16")).
					Padding(metric("Space/16"), 0, metric("Space/16"), 0)
				stage.Children(func() {
					a.studyExercise(c, ex, contentW)
				})
				studyEnter(c, stage, ui.Pose{Y: 14, Scale: .992}, ui.Animation{Duration: 280 * time.Millisecond, Ease: studyEaseOut})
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
	p := studyColors(c)
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		ui.Row(c).Children(func() {
			studyPillWithBorder(c, "sparkles", tr("新单词"), p.OnPrimary, p.Primary, p.Primary)
		})
		a.studyWordPrompt(c, ex)
		a.studyAnswerCard(c, ex)
		ui.Text(c, tr("先认识它，马上就能在练习里见到。")).FontSize(metric("Type/Body")).TextColor(p.InkMuted)
	})
}

func (a *application) studyChoice(c *ui.Context, ex service.StudyExercise, contentW float32) {
	p := studyColors(c)
	meaningChoice := ex.Kind == service.ExerciseChoiceMeaning
	prompt := tr("选择正确的释义")
	if !meaningChoice {
		prompt = tr("选择对应的单词")
	}
	wideOptions := contentW >= 560
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, prompt).FontSize(metric("Type/Label")).FontWeight(700).TextColor(p.InkMuted).SingleLine()
			ui.Spacer(c)
			if ex.New {
				studyPillWithBorder(c, "bolt", tr("新词练习"), p.OnSky, p.Sky, p.Sky)
			}
		})
		if meaningChoice {
			a.studyWordPrompt(c, ex)
		} else {
			ui.Column(c).Gap(metric("Space/8")).Children(func() {
				if ex.PartOfSpeech != "" {
					ui.Row(c).Children(func() {
						studyPillWithBorder(c, "", tr(ex.PartOfSpeech), p.OnSky, p.Sky, p.Sky)
					})
				}
				ui.Text(c, ex.Meaning).FontSize(metric("Type/Title")).FontWeight(700).TextColor(p.Ink).MaxLines(4)
			})
		}
		optionButton := func(index int) ui.Element {
			option := ex.Options[index]
			key := fmt.Sprintf("study-option-%s-%s-%d", ex.EntryID, ex.Kind, index)
			b := a.studyOptionButton(c, key, index, option, a.study.selected == index, a.study.checked, index == ex.Answer, wideOptions)
			if b.Clicked() {
				a.studyChooseOption(ex, index)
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
				studyFeedback(c, key, true, tr("答对了！"), fmt.Sprintf(tr("下次复习：%d 天后"), max(1, a.study.lastInterval)), contentW)
			} else {
				answerText := ""
				if ex.Answer >= 0 && ex.Answer < len(ex.Options) {
					answerText = ex.Options[ex.Answer]
				}
				studyFeedback(c, key, false, tr("正确答案：")+answerText, tr("别担心，这个词稍后还会再出现。"), contentW)
			}
		}
	})
}

func (a *application) studyRecall(c *ui.Context, ex service.StudyExercise) {
	p := studyColors(c)
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		ui.Text(c, tr("回想它的意思")).FontSize(metric("Type/Label")).FontWeight(700).TextColor(p.InkMuted).SingleLine()
		a.studyWordPrompt(c, ex)
		a.studyAnswerCard(c, ex)
		if !a.study.meaningShown {
			return
		}
		ui.Text(c, tr("你记住了吗？")).FontSize(metric("Type/Label")).FontWeight(700).TextColor(p.InkMuted).SingleLine()
		var wrap ui.Element
		if len(ex.Previews) <= 2 {
			wrap = ui.Column(c).Gap(metric("Space/8"))
		} else {
			wrap = ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Stretch)
		}
		wrap.Children(func() {
			for _, preview := range ex.Previews {
				button := a.studyChoiceCard(c, studyRatingLabel(preview.Rating), studyIntervalLabel(preview.IntervalDays), preview.Rating == "good")
				if button.Clicked() {
					a.studyRateRecall(ex, preview.Rating)
				}
			}
		})
	})
}

func (a *application) studyFooter(c *ui.Context, ex service.StudyExercise) {
	p := studyColors(c)
	switch a.study.phase(ex) {
	case studyPhaseIntro:
		btn := a.studyPrimaryButtonKey(c, tr("开始练习"), "arrow", "Enter", false, false)
		if btn.Clicked() {
			a.studyAdvance()
		}
		studyKeyHint(c, tr("按 E 显示或隐藏释义"))
	case studyPhaseChoose:
		studyKeyHint(c, tr("按 A–D 或 1–4 选择答案"))
	case studyPhaseFeedback:
		btn := a.studyPrimaryButtonKey(c, tr("继续"), "arrow", "Enter", false, true)
		if btn.Clicked() {
			a.studyAdvance()
		}
	case studyPhaseRecallReveal:
		studyKeyHint(c, tr("按空格或 Enter 显示释义"))
	case studyPhaseRecallRate:
		ui.Text(c, tr("根据回忆的难易程度选择")).FontSize(metric("Type/Body")).
			TextColor(p.InkMuted).TextAlign(ui.Center)
		studyKeyHint(c, tr("按 1–4 评分"))
	}
}

func (a *application) studySummaryKeys(c *ui.Context) bool {
	enter := c.Shortcut(0, ui.KeyEnter)
	space := c.Shortcut(0, ui.KeySpace)
	if !enter && !space {
		return false
	}
	a.study = studyState{selected: -1}
	if a.overview.Total > 0 {
		a.startStudy()
	} else if a.studyAheadAvailable() {
		a.startStudyAhead()
	} else {
		a.loadReview()
	}
	return true
}

func (a *application) studySummary(c *ui.Context, contentW float32) {
	s := a.study
	p := studyColors(c)
	accuracy := 0
	if s.graded > 0 {
		accuracy = int(math.Round(float64(s.correctCount) * 100 / float64(s.graded)))
	}
	confetti := []ui.Color{p.Primary, p.Amber, p.Mint, p.Sky, p.Coral}
	scroll := ui.Scroll(c).Grow(1).MinHeight(0)
	celebrated := ui.Local(scroll, "complete-sound", func() bool { return false })
	if celebrated != nil && !*celebrated {
		*celebrated = true
		a.playStudyCue(studyCueComplete)
	}
	scroll.Children(func() {
		ui.Row(c).Justify(ui.Center).Children(func() {
			ui.Column(c).Width(contentW).Padding(metric("Space/24"), 0).Gap(metric("Space/16")).Children(func() {
				celebrate := ui.Box(c).Grow(1).Width(contentW).Height(148)
				start := ui.Local(celebrate, "celebrate-start", func() time.Time { return c.Now() })
				celebrate.Draw(func(pnt *ui.Painter, r ui.Rect) {
					elapsed := time.Duration(0)
					if start != nil {
						elapsed = pnt.Now().Sub(*start)
					} else {
						elapsed = 4 * time.Second
					}
					motion := studyMotionEnabled(c)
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
								pnt.Transform(ui.Rotation(-22), cx-badge*1.02, cy-badge*.34, func() {
									studyGlyphIcon(pnt, ui.Rect{X: cx - badge*1.02 - left/2, Y: cy - badge*.34 - left/2, W: left, H: left}, "party-popper", p.Coral)
								})
								right := 24 * deco
								pnt.Transform(ui.Rotation(16), cx+badge*1.06, cy-badge*.68, func() {
									studyGlyphIcon(pnt, ui.Rect{X: cx + badge*1.06 - right/2, Y: cy - badge*.68 - right/2, W: right, H: right}, "sparkles", p.Amber)
								})
							}
						} else if !motion {
							studyGlyphIcon(pnt, ui.Rect{X: cx - badge*1.02 - 15, Y: cy - badge*.34 - 15, W: 30, H: 30}, "party-popper", p.Coral)
							studyGlyphIcon(pnt, ui.Rect{X: cx + badge*1.06 - 12, Y: cy - badge*.68 - 12, W: 24, H: 24}, "sparkles", p.Amber)
						}
					}
				})
				title := ui.Text(c, tr("今日学习完成！")).FontSize(metric("Type/Prompt")).Bold().TextColor(p.Ink).TextAlign(ui.Center)
				studyEnter(c, title, ui.Pose{Y: 10, Fade: 1}, ui.Animation{Duration: 300 * time.Millisecond, Ease: studyEaseOut})
				studyEnter(c, ui.Text(c, fmt.Sprintf(tr("完成了 %d 个练习，记忆会更牢固。"), s.answered)).
					FontSize(metric("Type/Body")).TextColor(p.InkMuted).TextAlign(ui.Center),
					ui.Pose{Y: 8, Fade: 1}, ui.Animation{Duration: 280 * time.Millisecond, Ease: studyEaseOut, Delay: 80 * time.Millisecond})
				var statsWrap ui.Element
				if contentW >= 420 {
					statsWrap = ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Stretch)
				} else {
					statsWrap = ui.Column(c).Gap(metric("Space/8"))
				}
				statsWrap.Children(func() {
					statEnter := func(index int, card ui.Element) {
						studyEnter(c, card, ui.Pose{Y: 14, Scale: .96}, ui.Animation{
							Duration: 280 * time.Millisecond, Ease: ui.EaseOut,
							Delay: time.Duration(160+index*70) * time.Millisecond,
						})
					}
					statEnter(0, studyStatCard(c, "graduation-cap", fmt.Sprint(len(s.learnedNew)), tr("新学单词"), contentW >= 420))
					statEnter(1, studyStatCard(c, "refresh", fmt.Sprint(len(s.reviewed)), tr("复习单词"), contentW >= 420))
					statEnter(2, studyStatCard(c, "check", fmt.Sprintf("%d%%", accuracy), tr("正确率"), contentW >= 420))
				})
				ui.Row(c).Justify(ui.Center).Children(func() {
					pill := studyPillWithBorder(c, "flame", fmt.Sprintf(tr("连续 %d 天"), a.overview.Streak), p.OnAmber, p.Amber, p.Amber)
					studyEnter(c, pill, ui.Pose{Y: 8, Scale: .9}, studySpring(.3))
				})
				if remaining := a.overview.Total; remaining > 0 {
					ui.Text(c, fmt.Sprintf(tr("今日还剩 %d 个词，休息一下或继续下一轮都可以。"), remaining)).
						FontSize(metric("Type/Body")).TextColor(p.InkMuted).TextAlign(ui.Center)
					btn := a.studyPrimaryButtonKey(c, tr("再来一轮"), "arrow", "Enter", false, false)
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
					if a.studyAheadAvailable() {
						ui.Text(c, fmt.Sprintf(tr("还有 %d 个新词未学，可以提前学习。"), a.overview.NewTotal)).
							FontSize(metric("Type/Body")).TextColor(p.InkMuted).TextAlign(ui.Center)
						btn := a.studyPrimaryButtonKey(c, tr("提前学习新词"), "bolt", "Enter", false, false)
						if btn.Clicked() {
							a.study = studyState{selected: -1}
							a.startStudyAhead()
						}
					} else {
						btn := a.studyPrimaryButtonKey(c, tr("返回学习首页"), "arrow", "Enter", false, false)
						if btn.Clicked() {
							a.study = studyState{selected: -1}
							a.loadReview()
						}
					}
					ui.Row(c).Justify(ui.Center).Gap(metric("Space/16")).Children(func() {
						if a.studyAheadAvailable() {
							if textButton(c, tr("返回学习首页")).Clicked() {
								a.study = studyState{selected: -1}
								a.loadReview()
							}
						}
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
