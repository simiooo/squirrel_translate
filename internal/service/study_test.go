package service

import (
	"testing"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/review"
)

func seedStudyWords(t *testing.T, svc *Service, words map[string]string, added time.Time) []core.Entry {
	t.Helper()
	for word, meaning := range words {
		entry := core.Entry{
			Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{Word: word, Lemma: word, SourceLanguage: "en", Pronunciation: "/test/",
				Senses: []core.Sense{{PartOfSpeech: "noun", Meaning: meaning, Examples: []core.Example{{Text: "An example with " + word + ".", Translation: "例句"}}}}},
		}
		if _, err := svc.Store.Save(entry); err != nil {
			t.Fatal(err)
		}
	}
	return nil
}

func TestStudyPlanBuildsIntroAndChoiceExercises(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	cfg, _ := svc.Config()
	cfg.Review.NewPerDay = 1
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	seedStudyWords(t, svc, map[string]string{
		"alpha": "阿尔法", "beta": "贝塔", "gamma": "伽马", "delta": "德尔塔",
	}, now)
	// Add entries directly with distinct AddedAt so one is deterministically oldest.
	entries, err := svc.Store.List()
	if err != nil {
		t.Fatal(err)
	}
	for i, entry := range entries {
		if _, err := svc.Store.UpdateEntry(entry.ID, func(e *core.Entry) error {
			e.AddedAt = now.Add(-time.Duration(i+1) * time.Hour)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := svc.StudyPlan(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Exercises) != 3 {
		t.Fatalf("exercises = %d, want intro + choice_meaning + choice_word", len(plan.Exercises))
	}
	intro, meaningQ, wordQ := plan.Exercises[0], plan.Exercises[1], plan.Exercises[2]
	if intro.Kind != ExerciseIntro || !intro.New || intro.Meaning == "" || intro.Example == "" {
		t.Fatalf("intro = %+v", intro)
	}
	if meaningQ.Kind != ExerciseChoiceMeaning || len(meaningQ.Options) != 4 {
		t.Fatalf("meaning question = %+v", meaningQ)
	}
	if meaningQ.Options[meaningQ.Answer] != meaningQ.Meaning {
		t.Fatalf("answer %d does not point at meaning %q in %v", meaningQ.Answer, meaningQ.Meaning, meaningQ.Options)
	}
	seen := map[string]bool{}
	for _, option := range meaningQ.Options {
		if seen[option] {
			t.Fatalf("duplicate option in %v", meaningQ.Options)
		}
		seen[option] = true
	}
	if wordQ.Kind != ExerciseChoiceWord || wordQ.Options[wordQ.Answer] != wordQ.Word {
		t.Fatalf("word question = %+v", wordQ)
	}
}

func TestStudyPlanFallsBackToRecallWithoutDistractors(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	cfg, _ := svc.Config()
	cfg.Review.NewPerDay = 1
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	seedStudyWords(t, svc, map[string]string{"solo": "独自的"}, now)
	plan, err := svc.StudyPlan(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Exercises) != 2 || plan.Exercises[0].Kind != ExerciseIntro || plan.Exercises[1].Kind != ExerciseRecall {
		t.Fatalf("plan = %+v", plan.Exercises)
	}
	if len(plan.Exercises[1].Previews) != 4 {
		t.Fatalf("recall previews = %d", len(plan.Exercises[1].Previews))
	}
}

func TestStudyPlanForDueWordsUsesQuestionOnly(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	seedStudyWords(t, svc, map[string]string{
		"alpha": "阿尔法", "beta": "贝塔", "gamma": "伽马", "delta": "德尔塔",
	}, now)
	entries, _ := svc.Store.List()
	for _, entry := range entries {
		if _, err := svc.ReviewRate(entry.ID, review.Good, now.AddDate(0, 0, -3)); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := svc.StudyPlan(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Exercises) != 4 {
		t.Fatalf("exercises = %d, want one question per due word", len(plan.Exercises))
	}
	for _, ex := range plan.Exercises {
		if ex.New || ex.Kind == ExerciseIntro {
			t.Fatalf("due word should not get an intro exercise: %+v", ex)
		}
		if ex.Kind != ExerciseChoiceMeaning && ex.Kind != ExerciseChoiceWord {
			t.Fatalf("unexpected exercise kind: %+v", ex)
		}
		if len(ex.Options) != 4 || ex.Options[ex.Answer] == "" {
			t.Fatalf("choice options broken: %+v", ex)
		}
	}
}

func TestStudyPlanAheadUsesNextNewBatch(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	cfg, _ := svc.Config()
	cfg.Review.NewPerDay = 2
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	seedStudyWords(t, svc, map[string]string{
		"alpha": "阿尔法", "beta": "贝塔", "gamma": "伽马",
		"delta": "德尔塔", "epsilon": "艾普西龙", "zeta": "泽塔",
	}, now)
	rateIntros := func(plan StudyPlan) map[string]bool {
		ids := map[string]bool{}
		for _, ex := range plan.Exercises {
			if ex.Kind != ExerciseIntro {
				continue
			}
			ids[ex.EntryID] = true
			if _, err := svc.ReviewRate(ex.EntryID, review.Good, now); err != nil {
				t.Fatal(err)
			}
		}
		return ids
	}
	first, err := svc.StudyPlan(now)
	if err != nil || first.SessionWords != 2 {
		t.Fatalf("first plan: words=%d err=%v", first.SessionWords, err)
	}
	firstIDs := rateIntros(first)
	normal, err := svc.StudyPlan(now)
	if err != nil || len(normal.Exercises) != 0 {
		t.Fatalf("normal plan should be empty after daily allowance, got %d exercises err=%v", len(normal.Exercises), err)
	}
	ahead, err := svc.StudyPlanAhead(now)
	if err != nil {
		t.Fatal(err)
	}
	if ahead.SessionWords != 2 || ahead.New != 2 || len(ahead.Exercises) != 6 {
		t.Fatalf("ahead plan: words=%d new=%d exercises=%d", ahead.SessionWords, ahead.New, len(ahead.Exercises))
	}
	for id := range rateIntros(ahead) {
		if firstIDs[id] {
			t.Fatalf("ahead plan repeated today's word %s", id)
		}
	}
	second, err := svc.StudyPlanAhead(now)
	if err != nil || second.SessionWords != 2 {
		t.Fatalf("second ahead plan: words=%d err=%v", second.SessionWords, err)
	}
	rateIntros(second)
	third, err := svc.StudyPlanAhead(now)
	if err != nil || len(third.Exercises) != 0 {
		t.Fatalf("ahead plan should be empty once all new words are introduced, got %d err=%v", len(third.Exercises), err)
	}
}

func TestStudyPlanSplitsDailyQueueIntoSessions(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	cfg, _ := svc.Config()
	cfg.Review.NewPerDay = 4
	cfg.Review.SessionSize = 2
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	seedStudyWords(t, svc, map[string]string{
		"alpha": "阿尔法", "beta": "贝塔", "gamma": "伽马", "delta": "德尔塔",
	}, now)
	entries, _ := svc.Store.List()
	for i, entry := range entries {
		if _, err := svc.Store.UpdateEntry(entry.ID, func(e *core.Entry) error {
			e.AddedAt = now.Add(-time.Duration(i+1) * time.Hour)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := svc.StudyPlan(now)
	if err != nil {
		t.Fatal(err)
	}
	if plan.SessionSize != 2 || plan.SessionWords != 2 || len(plan.Exercises) != 6 {
		t.Fatalf("first session: size=%d words=%d exercises=%d, want 2 words / 6 exercises", plan.SessionSize, plan.SessionWords, len(plan.Exercises))
	}
	if plan.Total != 4 {
		t.Fatalf("plan should still report today's full queue, got total=%d", plan.Total)
	}
	// Answer both words in the session as Good, then the next session picks up
	// the remaining two new words on the same day.
	for _, ex := range plan.Exercises {
		if ex.Kind != ExerciseIntro {
			continue
		}
		if _, err := svc.ReviewRate(ex.EntryID, review.Good, now); err != nil {
			t.Fatal(err)
		}
	}
	second, err := svc.StudyPlan(now)
	if err != nil {
		t.Fatal(err)
	}
	if second.SessionWords != 2 || len(second.Exercises) != 6 {
		t.Fatalf("second session: words=%d exercises=%d, want the remaining 2 words", second.SessionWords, len(second.Exercises))
	}
	for _, ex := range second.Exercises {
		if ex.Kind == ExerciseIntro {
			if _, err := svc.ReviewRate(ex.EntryID, review.Good, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	third, err := svc.StudyPlan(now)
	if err != nil {
		t.Fatal(err)
	}
	if third.SessionWords != 0 || len(third.Exercises) != 0 || third.Total != 0 {
		t.Fatalf("third session should be empty, got words=%d exercises=%d total=%d", third.SessionWords, len(third.Exercises), third.Total)
	}
}

func TestStudyStreakCountsConsecutiveDays(t *testing.T) {
	today := time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local)
	days := func(offsets ...int) map[string]bool {
		out := map[string]bool{}
		for _, offset := range offsets {
			out[review.DateKey(today.AddDate(0, 0, offset))] = true
		}
		return out
	}
	if got := studyStreak(days(0, -1, -2), today); got != 3 {
		t.Fatalf("streak = %d, want 3", got)
	}
	if got := studyStreak(days(0, -2, -3), today); got != 1 {
		t.Fatalf("streak = %d, want 1", got)
	}
	if got := studyStreak(days(-1, -2), today); got != 2 {
		t.Fatalf("streak = %d, want 2 for yesterday-active streak", got)
	}
	if got := studyStreak(days(-3), today); got != 0 {
		t.Fatalf("streak = %d, want 0", got)
	}
}
