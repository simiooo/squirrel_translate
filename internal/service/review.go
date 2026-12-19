package service

import (
	"sort"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/review"
)

// RatingPreview shows what one of the four rating buttons would schedule.
type RatingPreview struct {
	Rating       string    `json:"rating"`
	IntervalDays int       `json:"interval_days"`
	Due          time.Time `json:"due"`
	Stability    float64   `json:"stability"`
	Difficulty   float64   `json:"difficulty"`
}

// ReviewItem is one word in today's review queue.
type ReviewItem struct {
	Entry          core.Entry      `json:"entry"`
	New            bool            `json:"new"`
	OverdueDays    int             `json:"overdue_days,omitempty"`
	Retrievability float64         `json:"retrievability,omitempty"`
	Previews       []RatingPreview `json:"previews"`
}

// ReviewSummary carries the queue counts shared by the learn and review views.
type ReviewSummary struct {
	Due        int        `json:"due"`
	New        int        `json:"new"`
	NewTotal   int        `json:"new_total"`
	Completed  int        `json:"completed"`
	Total      int        `json:"total"`
	Vocabulary int        `json:"vocabulary"`
	Learned    int        `json:"learned"`
	Streak     int        `json:"streak"`
	NextDue    *time.Time `json:"next_due,omitempty"`
}

// ReviewOverview is today's review queue with FSRS previews.
type ReviewOverview struct {
	Date string `json:"date"`
	ReviewSummary
	Items []ReviewItem `json:"items"`
}

// ReviewRateResult is returned after recording one rating.
type ReviewRateResult struct {
	Entry        core.Entry    `json:"entry"`
	Rating       string        `json:"rating"`
	IntervalDays int           `json:"interval_days"`
	Due          time.Time     `json:"due"`
	Stability    float64       `json:"stability"`
	Difficulty   float64       `json:"difficulty"`
	Queue        ReviewSummary `json:"queue"`
}

func cardFromEntry(entry core.Entry) review.Card {
	if entry.Review == nil {
		return review.Card{}
	}
	state := entry.Review
	return review.Card{
		Stability:  state.Stability,
		Difficulty: state.Difficulty,
		Due:        state.Due,
		LastReview: state.LastReview,
		Reps:       state.Reps,
		Lapses:     state.Lapses,
	}
}

func previewsFor(entry core.Entry, now time.Time) []RatingPreview {
	out := review.Preview(cardFromEntry(entry), now)
	previews := make([]RatingPreview, 0, len(out))
	for _, item := range out {
		previews = append(previews, RatingPreview{
			Rating:       item.Rating.String(),
			IntervalDays: item.IntervalDays,
			Due:          item.Due,
			Stability:    item.Stability,
			Difficulty:   item.Difficulty,
		})
	}
	return previews
}

// ReviewOverview builds today's queue: overdue and due words first, followed
// by new words within the daily allowance. Entries accumulate review history
// from the moment they are added; words never reviewed are treated as new.
func (s *Service) ReviewOverview(now time.Time) (ReviewOverview, error) {
	return s.reviewOverview(now, false)
}

func (s *Service) reviewOverview(now time.Time, ahead bool) (ReviewOverview, error) {
	cfg, err := s.Store.LoadConfig()
	if err != nil {
		return ReviewOverview{}, err
	}
	entries, err := s.Store.List()
	if err != nil {
		return ReviewOverview{}, err
	}
	overview := ReviewOverview{Date: review.DateKey(now), Items: []ReviewItem{}}
	introducedToday := 0
	studyDays := map[string]bool{}
	for _, entry := range entries {
		if entry.Review == nil {
			overview.NewTotal++
			continue
		}
		overview.Learned++
		if !entry.Review.IntroducedAt.IsZero() && review.DayDiff(now, entry.Review.IntroducedAt) == 0 {
			introducedToday++
		}
		if review.DayDiff(now, entry.Review.LastReview) == 0 {
			overview.Completed++
		}
		if !entry.Review.LastReview.IsZero() {
			studyDays[review.DateKey(entry.Review.LastReview)] = true
		}
	}
	overview.Streak = studyStreak(studyDays, review.Day(now))
	var dueEntries, newEntries []core.Entry
	for _, entry := range entries {
		if entry.Review == nil {
			newEntries = append(newEntries, entry)
			continue
		}
		overdue := review.DayDiff(now, entry.Review.Due)
		if overdue >= 0 {
			dueEntries = append(dueEntries, entry)
			continue
		}
		due := entry.Review.Due
		if overview.NextDue == nil || due.Before(*overview.NextDue) {
			copy := due
			overview.NextDue = &copy
		}
	}
	sort.SliceStable(dueEntries, func(i, j int) bool {
		if !dueEntries[i].Review.Due.Equal(dueEntries[j].Review.Due) {
			return dueEntries[i].Review.Due.Before(dueEntries[j].Review.Due)
		}
		return dueEntries[i].Word < dueEntries[j].Word
	})
	sort.SliceStable(newEntries, func(i, j int) bool {
		if !newEntries[i].AddedAt.Equal(newEntries[j].AddedAt) {
			return newEntries[i].AddedAt.Before(newEntries[j].AddedAt)
		}
		return newEntries[i].Word < newEntries[j].Word
	})
	allowance := cfg.Review.NewPerDay - introducedToday
	if ahead && allowance <= 0 {
		allowance = cfg.Review.NewPerDay
	}
	if allowance < 0 {
		allowance = 0
	}
	if len(newEntries) > allowance {
		newEntries = newEntries[:allowance]
	}
	for _, entry := range dueEntries {
		overview.Items = append(overview.Items, ReviewItem{
			Entry:          entry,
			OverdueDays:    review.DayDiff(now, entry.Review.Due),
			Retrievability: review.Retrievability(cardFromEntry(entry), now),
			Previews:       previewsFor(entry, now),
		})
	}
	for _, entry := range newEntries {
		overview.Items = append(overview.Items, ReviewItem{
			Entry:    entry,
			New:      true,
			Previews: previewsFor(entry, now),
		})
	}
	overview.Due = len(dueEntries)
	overview.New = len(newEntries)
	overview.Total = len(overview.Items)
	overview.Vocabulary = len(entries)
	return overview, nil
}

// ReviewRate records an FSRS rating for one vocabulary entry. The first rating
// introduces the word and starts its memory state.
func (s *Service) ReviewRate(id string, rating review.Rating, now time.Time) (ReviewRateResult, error) {
	if rating < review.Again || rating > review.Easy {
		return ReviewRateResult{}, &ratingError{rating: rating}
	}
	entry, err := s.Store.UpdateEntry(id, func(e *core.Entry) error {
		next := review.Schedule(cardFromEntry(*e), rating, now)
		state := &core.ReviewState{
			Stability:    next.Stability,
			Difficulty:   next.Difficulty,
			Due:          next.Due,
			LastReview:   next.LastReview,
			Reps:         next.Reps,
			Lapses:       next.Lapses,
			IntervalDays: review.DayDiff(next.Due, now),
		}
		if e.Review != nil && !e.Review.IntroducedAt.IsZero() {
			state.IntroducedAt = e.Review.IntroducedAt
		} else {
			state.IntroducedAt = now
		}
		e.Review = state
		return nil
	})
	if err != nil {
		return ReviewRateResult{}, err
	}
	overview, err := s.ReviewOverview(now)
	if err != nil {
		return ReviewRateResult{}, err
	}
	return ReviewRateResult{
		Entry:        entry,
		Rating:       rating.String(),
		IntervalDays: entry.Review.IntervalDays,
		Due:          entry.Review.Due,
		Stability:    entry.Review.Stability,
		Difficulty:   entry.Review.Difficulty,
		Queue:        overview.ReviewSummary,
	}, nil
}

func studyStreak(days map[string]bool, today time.Time) int {
	if len(days) == 0 {
		return 0
	}
	cursor := today
	if !days[review.DateKey(cursor)] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	streak := 0
	for days[review.DateKey(cursor)] {
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak
}

type ratingError struct{ rating review.Rating }

func (e *ratingError) Error() string {
	return "无效的复习评分：" + e.rating.String()
}
