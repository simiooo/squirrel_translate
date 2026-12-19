package review

import (
	"math"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestNewCardIntervalsFollowRatings(t *testing.T) {
	now := day("2026-12-18 09:00")
	cases := []struct {
		rating Rating
		days   int
	}{
		{Again, 1},
		{Hard, 1},
		{Good, 3},
		{Easy, 16},
	}
	for _, tc := range cases {
		next := Schedule(Card{}, tc.rating, now)
		if got := DayDiff(next.Due, now); got != tc.days {
			t.Fatalf("new card rated %s due in %d days, want %d", tc.rating, got, tc.days)
		}
		if next.Reps != 1 || next.Lapses != 0 {
			t.Fatalf("new card rated %s reps=%d lapses=%d", tc.rating, next.Reps, next.Lapses)
		}
		if next.Due.Hour() != 0 || next.Due.Minute() != 0 {
			t.Fatalf("due should fall on local day start, got %v", next.Due)
		}
	}
	again := Schedule(Card{}, Again, now)
	easy := Schedule(Card{}, Easy, now)
	if !(again.Difficulty > easy.Difficulty) {
		t.Fatalf("again difficulty %v should exceed easy difficulty %v", again.Difficulty, easy.Difficulty)
	}
}

func TestGoodReviewGrowsIntervalAndOverdueGrowsMore(t *testing.T) {
	now := day("2026-12-18 09:00")
	first := Schedule(Card{}, Good, now)
	onTime := Schedule(first, Good, first.Due.Add(9*time.Hour))
	late := Schedule(first, Good, first.Due.AddDate(0, 0, 5))
	if onTime.Stability <= first.Stability {
		t.Fatalf("stability did not grow: %v -> %v", first.Stability, onTime.Stability)
	}
	if late.Stability <= onTime.Stability {
		t.Fatalf("overdue review stability %v should exceed on-time %v", late.Stability, onTime.Stability)
	}
	if DayDiff(late.Due, onTime.Due) <= 0 {
		t.Fatalf("late review due date %v should be after on-time due date %v", late.Due, onTime.Due)
	}
}

func TestAgainLapseReducesStability(t *testing.T) {
	now := day("2026-12-18 09:00")
	card := Schedule(Card{}, Easy, now)
	for i := 0; i < 3; i++ {
		card = Schedule(card, Good, card.Due.Add(9*time.Hour))
	}
	before := card.Stability
	lapsed := Schedule(card, Again, card.Due.Add(9*time.Hour))
	if lapsed.Stability >= before {
		t.Fatalf("lapse stability %v should be below previous %v", lapsed.Stability, before)
	}
	if lapsed.Lapses != 1 {
		t.Fatalf("lapses = %d, want 1", lapsed.Lapses)
	}
	if DayDiff(lapsed.Due, card.Due.Add(9*time.Hour)) < 1 {
		t.Fatalf("lapsed card due too soon: %v", lapsed.Due)
	}
}

func TestPreviewDoesNotMutateCard(t *testing.T) {
	now := day("2026-12-18 09:00")
	card := Schedule(Card{}, Good, now)
	previews := Preview(card, card.Due.Add(9*time.Hour))
	if len(previews) != 4 {
		t.Fatalf("preview count = %d", len(previews))
	}
	for i := 1; i < len(previews); i++ {
		if previews[i].IntervalDays < previews[i-1].IntervalDays {
			t.Fatalf("intervals are not ordered: %v", previews)
		}
	}
	if previews[0].Rating != Again || previews[3].Rating != Easy {
		t.Fatalf("preview order = %v", previews)
	}
	if card.Reps != 1 || card.LastReview != now {
		t.Fatal("preview mutated card")
	}
}

func TestRetrievabilityAtStabilityIsNinetyPercent(t *testing.T) {
	now := day("2026-12-18 09:00")
	card := Card{Stability: 10, Difficulty: 5, LastReview: now, Reps: 1}
	got := Retrievability(card, now.AddDate(0, 0, 10))
	if math.Abs(got-0.9) > 1e-6 {
		t.Fatalf("retrievability = %v, want 0.9", got)
	}
	if Retrievability(Card{}, now) != 0 {
		t.Fatal("unintroduced card should have zero retrievability")
	}
}

func TestSameDayReviewUsesShortTermStability(t *testing.T) {
	now := day("2026-12-18 09:00")
	first := Schedule(Card{}, Good, now)
	later := Schedule(first, Good, now.Add(3*time.Hour))
	want := first.Stability * math.Exp(DefaultWeights[17]*(float64(Good)-3+DefaultWeights[18]))
	if math.Abs(later.Stability-want) > 1e-9 {
		t.Fatalf("same-day stability = %v, want %v", later.Stability, want)
	}
	if later.Reps != 2 {
		t.Fatalf("reps = %d, want 2", later.Reps)
	}
}

func TestParseRating(t *testing.T) {
	for input, want := range map[string]Rating{
		"again": Again, "HARD": Hard, "记得": Good, "4": Easy, " 简单 ": Easy,
	} {
		got, err := ParseRating(input)
		if err != nil || got != want {
			t.Fatalf("ParseRating(%q) = %v, %v; want %v", input, got, err, want)
		}
	}
	if _, err := ParseRating("impossible"); err == nil {
		t.Fatal("accepted invalid rating")
	}
}
