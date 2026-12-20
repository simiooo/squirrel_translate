//go:build windows

package main

import (
	"context"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/service"
	"github.com/simiooo/squirrel_translate/internal/store"
)

func studyTestApplication(t *testing.T, words map[string]string, newPerDay int) (*application, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.Review.NewPerDay = newPerDay
	if err := st.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-24 * time.Hour)
	index := 0
	for word, meaning := range words {
		entry := core.Entry{
			Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{
				Word: word, Lemma: word, SourceLanguage: "en", Pronunciation: "/" + word + "/",
				Senses: []core.Sense{{PartOfSpeech: "noun", Meaning: meaning,
					Examples: []core.Example{{Text: "This example uses " + word + ".", Translation: "这个例句使用了 " + word + "。"}}}},
			},
		}
		if _, err := st.Save(entry); err != nil {
			t.Fatal(err)
		}
		entries, err := st.List()
		if err != nil {
			t.Fatal(err)
		}
		for _, saved := range entries {
			if saved.Word != word {
				continue
			}
			if _, err := st.UpdateEntry(saved.ID, func(e *core.Entry) error {
				e.AddedAt = base.Add(-time.Duration(index) * time.Hour)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		}
		index++
	}
	svc := service.New(st)
	a := &application{store: st, svc: svc, cfg: cfg, draft: cfg.Clone(), tab: 2}
	a.loadReview()
	return a, st
}

func studyWords() map[string]string {
	return map[string]string{
		"alpha":   "阿尔法",
		"beta":    "贝塔",
		"gamma":   "伽马",
		"delta":   "德尔塔",
		"epsilon": "艾普西龙",
		"zeta":    "泽塔",
	}
}

func saveStudyPreview(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	out := os.Getenv("STUDY_PREVIEW_DIR")
	if out == "" {
		return
	}
	tt.Advance(450 * time.Millisecond)
	if err := os.MkdirAll(out, 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(out, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestStudyHomeAndChoiceFeedbackFlow(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 2)
	tt := ui.NewTester(a.view, 1040, 704)
	for _, text := range []string{tr("每日学习"), tr("开始学习"), tr("待复习"), tr("今日新词"), tr("今日单词（2）")} {
		if !tt.HasText(text) {
			t.Fatalf("study home missing %q", text)
		}
	}
	saveStudyPreview(t, tt, "01-home")
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.active || len(a.study.queue) != 6 {
		t.Fatalf("session queue = %d active=%v, want 6 exercises (intro + two choices per new word)", len(a.study.queue), a.study.active)
	}
	ex := a.study.current()
	if ex.Kind != service.ExerciseIntro || !tt.HasText(tr("新单词")) || !tt.HasText(tr("开始练习")) {
		t.Fatalf("intro exercise not rendered: %+v", ex)
	}
	if tt.HasText(ex.Meaning) {
		t.Fatalf("meaning %q should be masked before pressing the eye", ex.Meaning)
	}
	if !tt.HasText(tr("点击眼睛查看释义")) {
		t.Fatal("masked answer hint missing")
	}
	saveStudyPreview(t, tt, "02-intro-masked")
	if err := tt.Click(tr("显示释义")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(ex.Meaning) || !tt.HasText(tr("隐藏释义")) {
		t.Fatal("pressing the eye should reveal the meaning")
	}
	if err := tt.Click(tr("隐藏释义")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText(ex.Meaning) {
		t.Fatal("pressing the eye again should hide the meaning")
	}
	if err := tt.Click(tr("显示释义")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	saveStudyPreview(t, tt, "02-intro")
	if err := tt.Click(tr("开始练习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	ex = a.study.current()
	if ex.Kind != service.ExerciseChoiceMeaning || len(ex.Options) != 4 {
		t.Fatalf("expected choice-meaning exercise, got %+v", ex)
	}
	if !tt.HasText(tr("选择正确的释义")) {
		t.Fatal("choice prompt missing")
	}
	saveStudyPreview(t, tt, "03-choice")
	wrong := (ex.Answer + 1) % len(ex.Options)
	if err := tt.Click(ex.Options[wrong]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.study.selected != wrong || !a.study.checked || a.study.correct {
		t.Fatalf("wrong option should check immediately: selected=%d checked=%v correct=%v", a.study.selected, a.study.checked, a.study.correct)
	}
	if tt.HasText(tr("检查")) {
		t.Fatal("choice should not need a separate check button")
	}
	if !tt.HasText(tr("正确答案：") + ex.Options[ex.Answer]) {
		t.Fatal("wrong-answer feedback missing correct option")
	}
	if a.study.retries[ex.EntryID] != 1 || len(a.study.queue) != 6 {
		t.Fatalf("retry not queued: retries=%v queue=%d", a.study.retries, len(a.study.queue))
	}
	saveStudyPreview(t, tt, "04-choice-wrong")
	if err := tt.Click(tr("继续")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.study.answered != 2 || a.study.graded != 1 || a.study.correctCount != 0 {
		t.Fatalf("stats after wrong answer: %+v", a.study)
	}
	// Next exercise: the second question for the same new word.
	next := a.study.current()
	if next.Kind != service.ExerciseChoiceMeaning && next.Kind != service.ExerciseChoiceWord {
		t.Fatalf("unexpected next exercise %+v", next)
	}
	if err := tt.Click(next.Options[next.Answer]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.checked || !a.study.correct {
		t.Fatalf("correct answer state checked=%v correct=%v", a.study.checked, a.study.correct)
	}
	saveStudyPreview(t, tt, "04b-choice-correct")
}

func TestStudyKeyboardShortcuts(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 2)
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyE)
	tt.Frame()
	if !a.study.meaningShown {
		t.Fatal("E should reveal the intro meaning")
	}
	tt.Key(0, ui.KeyE)
	tt.Frame()
	if a.study.meaningShown {
		t.Fatal("E should hide the intro meaning again")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseChoiceMeaning && ex.Kind != service.ExerciseChoiceWord {
		t.Fatalf("Enter on intro should start the first choice, got %+v", ex)
	}
	tt.Key(0, ui.KeyA+ui.Key(ex.Answer))
	tt.Frame()
	if !a.study.checked || !a.study.correct {
		t.Fatalf("answer letter should check immediately: checked=%v correct=%v", a.study.checked, a.study.correct)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.study.answered != 2 {
		t.Fatalf("Enter on feedback should continue: answered=%d", a.study.answered)
	}
	next := a.study.current()
	if next.Kind != service.ExerciseChoiceMeaning && next.Kind != service.ExerciseChoiceWord {
		t.Fatalf("expected second choice, got %+v", next)
	}
	tt.Key(0, ui.Key1+ui.Key(next.Answer))
	tt.Frame()
	if !a.study.checked || !a.study.correct {
		t.Fatalf("number key should check immediately: checked=%v correct=%v", a.study.checked, a.study.correct)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if a.study.answered != 3 {
		t.Fatalf("Space on feedback should continue: answered=%d", a.study.answered)
	}
	if a.study.current().Kind != service.ExerciseIntro {
		t.Fatalf("expected next word intro, got %+v", a.study.current())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.study.active {
		t.Fatal("Escape should exit the study session")
	}
}

func TestStudyRecallKeyboardShortcuts(t *testing.T) {
	a, _ := studyTestApplication(t, map[string]string{"solo": "独自的"}, 1)
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseRecall {
		t.Fatalf("expected recall exercise, got %+v", ex)
	}
	if a.study.meaningShown {
		t.Fatal("recall should start masked")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !a.study.meaningShown || !tt.HasText(ex.Meaning) {
		t.Fatal("Space should reveal the recall meaning")
	}
	good := -1
	for i, preview := range ex.Previews {
		if preview.Rating == "good" {
			good = i
			break
		}
	}
	if good < 0 {
		t.Fatalf("recall previews missing good rating: %+v", ex.Previews)
	}
	tt.Key(0, ui.Key1+ui.Key(good))
	tt.Frame()
	if !a.study.finished || !tt.HasText(tr("今日学习完成！")) {
		t.Fatal("number key should rate recall and show the summary")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.study.active || !tt.HasText(tr("今日任务完成")) {
		t.Fatal("Enter on summary should return to the completed home")
	}
}

func TestStudyRecallAndCompletion(t *testing.T) {
	a, _ := studyTestApplication(t, map[string]string{"solo": "独自的"}, 1)
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(tr("开始练习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseRecall {
		t.Fatalf("expected recall fallback without distractors, got %+v", ex)
	}
	if tt.HasText(ex.Meaning) {
		t.Fatal("recall meaning should start masked")
	}
	if err := tt.Click(tr("显示释义")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.meaningShown || !tt.HasText(ex.Meaning) {
		t.Fatal("eye toggle should reveal the recall answer")
	}
	for _, label := range []string{tr("重来"), tr("困难"), tr("记得"), tr("简单")} {
		if !tt.HasText(label) {
			t.Fatalf("recall rating %q missing", label)
		}
	}
	saveStudyPreview(t, tt, "05-recall")
	if err := tt.Click(tr("记得")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.finished {
		t.Fatal("session should finish after rating the last exercise")
	}
	if !tt.HasText(tr("今日学习完成！")) {
		t.Fatal("completion summary missing")
	}
	if a.overview.Learned != 1 || a.overview.Streak != 1 {
		t.Fatalf("overview after completion: learned=%d streak=%d", a.overview.Learned, a.overview.Streak)
	}
	saveStudyPreview(t, tt, "06-summary")
	if err := tt.Click(tr("返回学习首页")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.study.active {
		t.Fatal("study session should be closed after returning home")
	}
	if !tt.HasText(tr("今日任务完成")) || !tt.HasText(tr("今日学习已完成")) {
		t.Fatal("completed home state missing")
	}
	saveStudyPreview(t, tt, "07-home-complete")
}

func TestStudyProgressBarAnimates(t *testing.T) {
	a, _ := studyTestApplication(t, map[string]string{"alpha": "阿尔法", "beta": "贝塔"}, 2)
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(tr("开始练习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	want := float32(a.study.answered) / float32(a.study.answered+len(a.study.queue))
	if a.studyProgress.Target() != want {
		t.Fatalf("progress target = %v, want %v", a.studyProgress.Target(), want)
	}
	tt.Advance(30 * time.Millisecond)
	if mid := a.studyProgress.Peek(); mid <= 0 || mid >= want {
		t.Fatalf("progress jumped instead of animating: %v want between 0 and %v", mid, want)
	}
	tt.Advance(2 * time.Second)
	if !a.studyProgress.Settled() || a.studyProgress.Peek() != want {
		t.Fatalf("progress did not settle at %v: %v", want, a.studyProgress.Peek())
	}
}

func TestStudyHomeEmptyVocabulary(t *testing.T) {
	a, _ := studyTestApplication(t, map[string]string{}, 2)
	tt := ui.NewTester(a.view, 1040, 704)
	if !tt.HasText(tr("还没有可学习的单词")) || !tt.HasText(tr("暂无学习内容")) {
		t.Fatal("empty vocabulary state missing")
	}
}

func TestStudySplitsDayIntoRounds(t *testing.T) {
	a, st := studyTestApplication(t, studyWords(), 2)
	cfg := a.cfg
	cfg.Review.SessionSize = 1
	if err := st.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a.cfg = cfg
	a.draft = cfg.Clone()
	a.loadReview()
	tt := ui.NewTester(a.view, 1040, 704)
	if !tt.HasText(fmt.Sprintf(tr("本轮 %d 个词（待复习 %d · 新词 %d）· 每轮最多 %d 个 · 约 %d 分钟"), 1, 0, 1, 1, 2)) {
		t.Fatal("home should preview the next round's size")
	}
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.study.queue) != 3 {
		t.Fatalf("first round exercises = %d, want intro + two choices for one word", len(a.study.queue))
	}
	finishStudyRound(t, a, tt)
	if !a.study.finished {
		t.Fatal("first round should be finished")
	}
	if !tt.HasText(fmt.Sprintf(tr("今日还剩 %d 个词，休息一下或继续下一轮都可以。"), 1)) {
		t.Fatal("summary should mention the remaining queue")
	}
	if !tt.HasText(tr("再来一轮")) {
		t.Fatal("summary should offer another round")
	}
	saveStudyPreview(t, tt, "10-summary-next-round")
	if err := tt.Click(tr("再来一轮")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.active || len(a.study.queue) != 3 {
		t.Fatalf("second round active=%v queue=%d, want remaining word only", a.study.active, len(a.study.queue))
	}
	finishStudyRound(t, a, tt)
	if !a.study.finished || a.overview.Total != 0 {
		t.Fatalf("second round finished=%v remaining=%d", a.study.finished, a.overview.Total)
	}
	if tt.HasText(tr("再来一轮")) {
		t.Fatal("summary should not offer another round when today's queue is empty")
	}
	if !tt.HasText(tr("返回学习首页")) || !tt.HasText(tr("查看词汇表")) {
		t.Fatal("final summary should offer home and vocabulary buttons")
	}
}

func TestStudyStartsAheadRoundAfterDailyLimit(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 2)
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	finishStudyRound(t, a, tt)
	if !a.study.finished || a.overview.NewTotal != 4 {
		t.Fatalf("after first round finished=%v newTotal=%d", a.study.finished, a.overview.NewTotal)
	}
	if !tt.HasText(tr("提前学习新词")) {
		t.Fatal("summary should offer ahead study when new words remain")
	}
	saveStudyPreview(t, tt, "10b-summary-ahead")
	if err := tt.Click(tr("提前学习新词")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.active || !a.study.ahead || len(a.study.queue) != 6 {
		t.Fatalf("ahead round active=%v ahead=%v queue=%d, want 2 new words (6 exercises)", a.study.active, a.study.ahead, len(a.study.queue))
	}
	finishStudyRound(t, a, tt)
	if a.overview.Learned != 4 || a.overview.NewTotal != 2 || !a.study.finished {
		t.Fatalf("after ahead round learned=%d newTotal=%d finished=%v", a.overview.Learned, a.overview.NewTotal, a.study.finished)
	}
	if err := tt.Click(tr("返回学习首页")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.study.active {
		t.Fatal("ahead summary should still allow returning home")
	}
	if !tt.HasText(tr("今日任务完成")) || !tt.HasText(tr("提前学习新词")) {
		t.Fatal("completed home should offer the ahead study entry")
	}
	saveStudyPreview(t, tt, "07b-home-ahead")
	if err := tt.Click(tr("提前学习新词")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.study.active || !a.study.ahead || len(a.study.queue) != 6 {
		t.Fatalf("home ahead entry active=%v ahead=%v queue=%d", a.study.active, a.study.ahead, len(a.study.queue))
	}
}

func finishStudyRound(t *testing.T, a *application, tt *ui.Tester) {
	t.Helper()
	for !a.study.finished {
		ex := a.study.current()
		if ex.Kind == service.ExerciseIntro {
			if err := tt.Click(tr("开始练习")); err != nil {
				t.Fatal(err)
			}
		} else {
			if ex.Kind != service.ExerciseChoiceMeaning && ex.Kind != service.ExerciseChoiceWord {
				t.Fatalf("unexpected exercise in a distractor-rich round: %+v", ex)
			}
			if err := tt.Click(ex.Options[ex.Answer]); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !a.study.checked || !a.study.correct {
				t.Fatalf("expected immediate correct check for %+v", ex)
			}
			if err := tt.Click(tr("继续")); err != nil {
				t.Fatal(err)
			}
		}
		tt.Frame()
	}
}

func TestStudySettingsPaneShowsRoundControls(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 2)
	a.tab = 3
	a.settingsTab = 5
	tt := ui.NewTester(a.view, 1040, 704)
	for _, text := range []string{
		tr("每日新词数量"), tr("每轮学习数量"), "20", tr("学习音频音量"), "80%",
		tr("学习计划按 FSRS 间隔重复算法安排：到期词优先，新词按每日额度从最早收藏的词开始。每轮学习数量控制一次学习包含多少个词，选「全部」则一次完成当日队列；一天可以分成多轮，做完一轮后可以从剩余队列继续下一轮。"),
	} {
		if !tt.HasText(text) {
			t.Fatalf("study settings missing %q", text)
		}
	}
	saveStudyPreview(t, tt, "11-study-settings")
}

func TestStudyWideLayoutUsesCardGrid(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 3)
	tt := ui.NewTester(a.view, 1040, 704)
	if len(a.overview.Items) < 3 {
		t.Fatalf("study queue too short: %d", len(a.overview.Items))
	}
	if !tt.HasText(tr("今日概览")) {
		t.Fatal("wide home should pair the hero with a summary panel")
	}
	if start, ok := tt.Find(tr("开始学习")); !ok || start.W >= 700 {
		t.Fatalf("wide hero action should not stretch across the whole page: %+v found=%v", start, ok)
	}
	first, ok := tt.Find(a.overview.Items[0].Entry.Word)
	if !ok {
		t.Fatalf("queue word %q not found", a.overview.Items[0].Entry.Word)
	}
	second, ok := tt.Find(a.overview.Items[1].Entry.Word)
	if !ok {
		t.Fatalf("queue word %q not found", a.overview.Items[1].Entry.Word)
	}
	third, ok := tt.Find(a.overview.Items[2].Entry.Word)
	if !ok {
		t.Fatalf("queue word %q not found", a.overview.Items[2].Entry.Word)
	}
	if math.Abs(float64(first.Y-second.Y)) > 1 || second.X <= first.X ||
		math.Abs(float64(first.Y-third.Y)) > 1 || third.X <= second.X {
		t.Fatalf("wide home should place queue cards in a responsive grid: first=%+v second=%+v third=%+v", first, second, third)
	}
	saveStudyPreview(t, tt, "12-home-wide-grid")
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(tr("开始练习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseChoiceMeaning && ex.Kind != service.ExerciseChoiceWord {
		t.Fatalf("expected choice exercise, got %+v", ex)
	}
	optA, ok := tt.Find(ex.Options[0])
	if !ok {
		t.Fatalf("option %q not found", ex.Options[0])
	}
	optB, ok := tt.Find(ex.Options[1])
	if !ok {
		t.Fatalf("option %q not found", ex.Options[1])
	}
	if math.Abs(float64(optA.Y-optB.Y)) > 1 || optB.X <= optA.X {
		t.Fatalf("wide choice options should form a two-column grid: A=%+v B=%+v", optA, optB)
	}
}

func TestStudyCompactWidthRenders(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 2)
	tt := ui.NewTester(a.view, 680, 560)
	if !tt.HasText(tr("开始学习")) {
		t.Fatal("compact study home missing start button")
	}
	saveStudyPreview(t, tt, "08-home-compact")
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(tr("开始练习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseChoiceMeaning && ex.Kind != service.ExerciseChoiceWord {
		t.Fatalf("expected choice exercise, got %+v", ex)
	}
	for _, option := range ex.Options {
		if _, ok := tt.Find(option); !ok {
			t.Fatalf("option %q not visible at compact width", option)
		}
	}
	saveStudyPreview(t, tt, "09-choice-compact")
}

func testStudyCueCount(cues []studyCue, want studyCue) int {
	count := 0
	for _, cue := range cues {
		if cue == want {
			count++
		}
	}
	return count
}

func TestStudySoundCues(t *testing.T) {
	a, _ := studyTestApplication(t, studyWords(), 2)
	var cues []studyCue
	var gains []float64
	a.studySound = func(cue studyCue, gain float64) {
		cues = append(cues, cue)
		gains = append(gains, gain)
	}
	tt := ui.NewTester(a.view, 1040, 704)
	start, ok := tt.Find(tr("开始学习"))
	if !ok {
		t.Fatal("start button not found")
	}
	center := func(r ui.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }
	x, y := center(start)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueHover); got != 1 {
		t.Fatalf("hover over start button played %d ticks, want 1", got)
	}
	if len(gains) == 0 || math.Abs(gains[0]-studyVolumeGain(a.cfg.Review.AudioVolume)) > 1e-6 {
		t.Fatalf("cue gain = %v, want configured %v", gains, studyVolumeGain(a.cfg.Review.AudioVolume))
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueHover); got != 1 {
		t.Fatalf("staying hovered replayed hover tick: %d", got)
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Frame()
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueHover); got != 2 {
		t.Fatalf("re-entering start button played %d hover ticks, want 2", got)
	}
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(tr("开始练习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseChoiceMeaning && ex.Kind != service.ExerciseChoiceWord {
		t.Fatalf("expected choice exercise, got %+v", ex)
	}
	hoverBefore := testStudyCueCount(cues, studyCueHover)
	optionRect, ok := tt.Find(ex.Options[0])
	if !ok {
		t.Fatalf("option %q not found", ex.Options[0])
	}
	x, y = center(optionRect)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueHover); got != hoverBefore+1 {
		t.Fatalf("hover over option played %d new ticks, want 1", got-hoverBefore)
	}
	wrong := (ex.Answer + 1) % len(ex.Options)
	if err := tt.Click(ex.Options[wrong]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueWrong); got != 1 {
		t.Fatalf("wrong answer played %d wrong cues, want 1", got)
	}
	if err := tt.Click(tr("继续")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	next := a.study.current()
	if next.Kind != service.ExerciseChoiceMeaning && next.Kind != service.ExerciseChoiceWord {
		t.Fatalf("expected second choice exercise, got %+v", next)
	}
	if err := tt.Click(next.Options[next.Answer]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueCorrect); got != 1 {
		t.Fatalf("correct answer played %d correct cues, want 1", got)
	}
}

func TestStudyCompletionSoundCue(t *testing.T) {
	a, _ := studyTestApplication(t, map[string]string{"solo": "独自的"}, 1)
	var cues []studyCue
	a.studySound = func(cue studyCue, _ float64) { cues = append(cues, cue) }
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	ex := a.study.current()
	if ex.Kind != service.ExerciseRecall {
		t.Fatalf("expected recall exercise, got %+v", ex)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	good := -1
	for i, preview := range ex.Previews {
		if preview.Rating == "good" {
			good = i
			break
		}
	}
	if good < 0 {
		t.Fatalf("recall previews missing good rating: %+v", ex.Previews)
	}
	tt.Key(0, ui.Key1+ui.Key(good))
	tt.Frame()
	if !a.study.finished || testStudyCueCount(cues, studyCueComplete) != 1 {
		t.Fatalf("finishing session should play one completion cue: finished=%v cues=%v", a.study.finished, cues)
	}
	tt.Frame()
	if got := testStudyCueCount(cues, studyCueComplete); got != 1 {
		t.Fatalf("summary redraw replayed completion cue: %d", got)
	}
}

func TestStudyAudioShortcutAndTooltip(t *testing.T) {
	a, _ := studyTestApplication(t, map[string]string{"solo": "独自的"}, 1)
	oldSpeak := speechSpeak
	started := make(chan int, 1)
	speechSpeak = func(ctx context.Context, word, language string, volume int) error {
		select {
		case started <- volume:
		default:
		}
		<-ctx.Done()
		return ctx.Err()
	}
	defer func() { speechSpeak = oldSpeak }()
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click(tr("开始学习")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	speaker, ok := tt.Find(tr("朗读单词"))
	if !ok {
		t.Fatal("study speech button not found")
	}
	tt.MoveTo(ui.Point{X: speaker.X + speaker.W/2, Y: speaker.Y + speaker.H/2})
	tt.Advance(time.Second)
	wantTip := tr("朗读单词") + " (R)"
	if !tt.HasText(wantTip) {
		t.Fatalf("speech tooltip missing shortcut %q; texts %q", wantTip, tt.Texts())
	}
	tt.Key(0, ui.KeyR)
	tt.Frame()
	select {
	case volume := <-started:
		if volume != a.cfg.Review.AudioVolume {
			t.Fatalf("R speech volume = %d, want configured %d", volume, a.cfg.Review.AudioVolume)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("R did not start speech playback")
	}
	owner := "study:" + a.study.current().EntryID
	if a.speech.owner != owner {
		t.Fatalf("R speech owner = %v, want %s", a.speech.owner, owner)
	}
	if _, ok := tt.Find(tr("停止朗读")); !ok {
		t.Fatal("R should flip the speech button to stop")
	}
	tt.Key(0, ui.KeyR)
	tt.Frame()
	if a.speech.owner != nil {
		t.Fatalf("second R should stop speech, owner = %v", a.speech.owner)
	}
}
