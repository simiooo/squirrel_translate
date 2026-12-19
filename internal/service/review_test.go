package service

import (
	"testing"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/review"
)

func reviewService(t *testing.T) *Service {
	t.Helper()
	svc, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func addReviewWord(t *testing.T, svc *Service, word, meaning string, added time.Time) string {
	t.Helper()
	entry := core.Entry{
		Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
		Definition: core.Dictionary{Word: word, Lemma: word, SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "noun", Meaning: meaning}}},
	}
	if _, err := svc.Store.Save(entry); err != nil {
		t.Fatal(err)
	}
	entries, err := svc.Store.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Word == word {
			if err := rewriteAddedAt(svc, e.ID, added); err != nil {
				t.Fatal(err)
			}
			return e.ID
		}
	}
	t.Fatalf("saved entry %q not found", word)
	return ""
}

func rewriteAddedAt(svc *Service, id string, added time.Time) error {
	_, err := svc.Store.UpdateEntry(id, func(e *core.Entry) error {
		e.AddedAt = added
		return nil
	})
	return err
}

func TestReviewQueueLimitsNewWordsAndRecordsRatings(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	cfg, _ := svc.Config()
	cfg.Review.NewPerDay = 2
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	first := addReviewWord(t, svc, "alpha", "阿尔法", now.Add(-72*time.Hour))
	addReviewWord(t, svc, "beta", "贝塔", now.Add(-48*time.Hour))
	addReviewWord(t, svc, "gamma", "伽马", now.Add(-24*time.Hour))

	overview, err := svc.ReviewOverview(now)
	if err != nil {
		t.Fatal(err)
	}
	if overview.New != 2 || overview.NewTotal != 3 || overview.Total != 2 {
		t.Fatalf("new words = %d (total %d), queued %d; want 2 of 3", overview.New, overview.NewTotal, overview.Total)
	}
	if overview.Items[0].Entry.Word != "alpha" || overview.Items[1].Entry.Word != "beta" {
		t.Fatalf("new words should be introduced oldest first, got %q, %q", overview.Items[0].Entry.Word, overview.Items[1].Entry.Word)
	}
	if len(overview.Items[0].Previews) != 4 {
		t.Fatalf("previews = %d, want 4", len(overview.Items[0].Previews))
	}
	if overview.Items[0].Previews[0].IntervalDays != 1 || overview.Items[0].Previews[2].IntervalDays != 3 {
		t.Fatalf("unexpected new-card previews: %+v", overview.Items[0].Previews)
	}

	result, err := svc.ReviewRate(first, review.Good, now)
	if err != nil {
		t.Fatal(err)
	}
	if result.IntervalDays != 3 || result.Queue.New != 1 || result.Queue.Completed != 1 {
		t.Fatalf("rating result = %+v", result)
	}
	if result.Entry.Review == nil || result.Entry.Review.Reps != 1 || result.Entry.Review.IntroducedAt.IsZero() {
		t.Fatalf("review state not persisted: %+v", result.Entry.Review)
	}
	// The daily allowance is now used up: one introduced + one queued = 2.
	overview, _ = svc.ReviewOverview(now)
	if overview.New != 1 || overview.Total != 1 || overview.Items[0].Entry.Word != "beta" {
		t.Fatalf("queue after first rating = %+v", overview)
	}
	// Next due date is recorded for the word rated good.
	if overview.NextDue == nil || !review.Day(now).AddDate(0, 0, 3).Equal(*overview.NextDue) {
		t.Fatalf("next due = %v", overview.NextDue)
	}
}

func TestDueWordReturnsOnItsDayAndOverdueFirst(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	idA := addReviewWord(t, svc, "alpha", "阿尔法", now.Add(-48*time.Hour))
	idB := addReviewWord(t, svc, "beta", "贝塔", now.Add(-48*time.Hour))
	if _, err := svc.ReviewRate(idA, review.Good, now); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReviewRate(idB, review.Good, now.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	// beta was reviewed one day earlier, so it is already due on day+2 while
	// alpha, rated Good on day 0, is due on day+3.
	overview, _ := svc.ReviewOverview(now.AddDate(0, 0, 2))
	if overview.Due != 1 || overview.Items[0].Entry.Word != "beta" || overview.Items[0].OverdueDays != 0 {
		t.Fatalf("day+2 queue = %+v", overview.Items)
	}
	overview, _ = svc.ReviewOverview(now.AddDate(0, 0, 3))
	if overview.Due != 2 || overview.Total != 2 {
		t.Fatalf("due on day+3 = %d, total = %d; want both due", overview.Due, overview.Total)
	}
	if overview.Items[0].Entry.Word != "beta" || overview.Items[0].OverdueDays != 1 {
		t.Fatalf("most overdue word should come first: %+v", overview.Items[0])
	}
	overview, _ = svc.ReviewOverview(now.AddDate(0, 0, 1))
	if overview.Due != 0 || overview.Total != 0 {
		t.Fatalf("nothing should be due on day+1, got %+v", overview.ReviewSummary)
	}
}

func TestResavingWordKeepsReviewProgress(t *testing.T) {
	svc := reviewService(t)
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.Local)
	id := addReviewWord(t, svc, "alpha", "阿尔法", now)
	if _, err := svc.ReviewRate(id, review.Easy, now); err != nil {
		t.Fatal(err)
	}
	before, _ := svc.VocabularyShow(id)
	if _, _, err := svc.SaveDictionary(before.Definition, "word", "en", "简体中文", before.Context, before.Source, before.Note); err != nil {
		t.Fatal(err)
	}
	after, _ := svc.VocabularyShow(id)
	if after.Review == nil || after.Review.Reps != 1 || after.Review.Stability != before.Review.Stability {
		t.Fatalf("re-saving lost review state: %+v", after.Review)
	}
}

func TestReviewRateRejectsUnknownWord(t *testing.T) {
	svc := reviewService(t)
	if _, err := svc.ReviewRate("missing", review.Good, time.Now()); err == nil {
		t.Fatal("rated a missing vocabulary entry")
	}
}
