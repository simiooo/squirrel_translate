// Package review implements the FSRS-5 spaced repetition scheduler used by the
// vocabulary learn-and-review queue and study sessions.
package review

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	decay  = -0.5
	factor = 19.0 / 81.0 // 0.9 ** (1 / decay) - 1
)

// DefaultWeights are the published FSRS-5 default parameters. They work well
// without per-user optimization and keep scheduling deterministic.
var DefaultWeights = [19]float64{
	0.40255, 1.18385, 3.173, 15.69105, 7.1949, 0.5345, 1.4604, 0.0046,
	1.54575, 0.1192, 1.01925, 1.9395, 0.11, 0.29605, 2.2698, 0.2315,
	2.9898, 0.51655, 0.6621,
}

const (
	defaultRetention = 0.9
	minStability     = 0.1
	maxIntervalDays  = 36500
)

// Rating is the learner's self-assessment after seeing a word.
type Rating int

const (
	Again Rating = 1
	Hard  Rating = 2
	Good  Rating = 3
	Easy  Rating = 4
)

var ratingNames = map[Rating]string{
	Again: "again",
	Hard:  "hard",
	Good:  "good",
	Easy:  "easy",
}

func (r Rating) String() string { return ratingNames[r] }

var ratingLabels = map[Rating]string{
	Again: "重来",
	Hard:  "困难",
	Good:  "记得",
	Easy:  "简单",
}

// Label returns the Chinese button label used by the review UI.
func (r Rating) Label() string { return ratingLabels[r] }

// ParseRating accepts the English rating names and the UI labels.
func ParseRating(value string) (Rating, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "again", "1", "重来", "忘记":
		return Again, nil
	case "hard", "2", "困难":
		return Hard, nil
	case "good", "3", "记得", "良好":
		return Good, nil
	case "easy", "4", "简单", "容易":
		return Easy, nil
	}
	return 0, fmt.Errorf("未知复习评分：%s（可用：again、hard、good、easy）", value)
}

// Card is the FSRS memory state of one vocabulary entry.
type Card struct {
	Stability  float64
	Difficulty float64
	Due        time.Time
	LastReview time.Time
	Reps       int
	Lapses     int
}

// Introduced reports whether the card has been reviewed at least once.
func (c Card) Introduced() bool { return c.Reps > 0 }

// Outcome describes the result of rating a card without changing it.
type Outcome struct {
	Rating       Rating
	IntervalDays int
	Due          time.Time
	Stability    float64
	Difficulty   float64
	Lapses       int
}

// Day returns the local calendar day start for t.
func Day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// DayDiff returns the number of calendar days from b to a (a - b).
func DayDiff(a, b time.Time) int {
	au := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	bu := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(au.Sub(bu) / (24 * time.Hour))
}

// DateKey formats the local calendar date as YYYY-MM-DD.
func DateKey(t time.Time) string { return t.Format("2006-01-02") }

func clamp(v, low, high float64) float64 { return math.Min(math.Max(v, low), high) }

func initialStability(rating Rating) float64 {
	return math.Max(DefaultWeights[int(rating)-1], minStability)
}

func initialDifficulty(rating Rating) float64 {
	w := DefaultWeights
	return clamp(w[4]-math.Exp(w[5]*(float64(rating)-1))+1, 1, 10)
}

func nextDifficulty(difficulty float64, rating Rating) float64 {
	w := DefaultWeights
	delta := -w[6] * (float64(rating) - 3)
	damped := difficulty + delta*(10-difficulty)/9
	next := w[7]*initialDifficulty(Easy) + (1-w[7])*damped
	return clamp(next, 1, 10)
}

func retrievability(stability float64, elapsedDays float64) float64 {
	if stability <= 0 {
		return 0
	}
	if elapsedDays < 0 {
		elapsedDays = 0
	}
	return math.Pow(1+factor*elapsedDays/stability, decay)
}

func nextRecallStability(difficulty, stability, r float64, rating Rating) float64 {
	w := DefaultWeights
	hardPenalty, easyBonus := 1.0, 1.0
	if rating == Hard {
		hardPenalty = w[15]
	}
	if rating == Easy {
		easyBonus = w[16]
	}
	growth := math.Exp(w[8]) * (11 - difficulty) * math.Pow(stability, -w[9]) *
		(math.Exp((1-r)*w[10]) - 1) * hardPenalty * easyBonus
	return stability * (1 + growth)
}

func nextForgetStability(difficulty, stability, r float64) float64 {
	w := DefaultWeights
	longTerm := w[11] * math.Pow(difficulty, -w[12]) *
		(math.Pow(stability+1, w[13]) - 1) * math.Exp((1-r)*w[14])
	shortTermCap := stability / math.Exp(w[17]*w[18])
	return math.Min(longTerm, shortTermCap)
}

func shortTermStability(stability float64, rating Rating) float64 {
	w := DefaultWeights
	return stability * math.Exp(w[17]*(float64(rating)-3+w[18]))
}

func intervalForStability(stability float64) int {
	days := math.Round((stability / factor) * (math.Pow(defaultRetention, 1/decay) - 1))
	if days < 1 {
		return 1
	}
	if days > maxIntervalDays {
		return maxIntervalDays
	}
	return int(days)
}

// Schedule applies rating to card at now and returns the next memory state.
// Intervals are whole days and the next due date falls on the local calendar
// day, matching a daily review workflow.
func Schedule(card Card, rating Rating, now time.Time) Card {
	// Calendar-day elapsed time keeps overdue reviews and same-day reviews
	// well defined regardless of the wall-clock time of day.
	elapsedDays := 0
	if card.Introduced() && !card.LastReview.IsZero() {
		elapsedDays = DayDiff(now, card.LastReview)
		if elapsedDays < 0 {
			elapsedDays = 0
		}
	}
	next := card
	switch {
	case !card.Introduced():
		next.Stability = initialStability(rating)
		next.Difficulty = initialDifficulty(rating)
		next.Reps = 0
		next.Lapses = 0
	case elapsedDays < 1:
		next.Stability = shortTermStability(card.Stability, rating)
		next.Difficulty = nextDifficulty(card.Difficulty, rating)
	default:
		r := retrievability(card.Stability, float64(elapsedDays))
		if rating == Again {
			next.Stability = nextForgetStability(card.Difficulty, card.Stability, r)
		} else {
			next.Stability = nextRecallStability(card.Difficulty, card.Stability, r, rating)
		}
		next.Difficulty = nextDifficulty(card.Difficulty, rating)
	}
	if next.Stability < minStability {
		next.Stability = minStability
	}
	interval := intervalForStability(next.Stability)
	next.Reps++
	if rating == Again && card.Introduced() {
		next.Lapses++
	}
	next.LastReview = now
	next.Due = Day(now).AddDate(0, 0, interval)
	return next
}

// Preview returns the four possible outcomes for card at now without changing
// it. New cards (Reps == 0) start from the initial memory state.
func Preview(card Card, now time.Time) []Outcome {
	ratings := []Rating{Again, Hard, Good, Easy}
	out := make([]Outcome, 0, len(ratings))
	for _, rating := range ratings {
		next := Schedule(card, rating, now)
		out = append(out, Outcome{
			Rating:       rating,
			IntervalDays: DayDiff(next.Due, now),
			Due:          next.Due,
			Stability:    next.Stability,
			Difficulty:   next.Difficulty,
			Lapses:       next.Lapses,
		})
	}
	return out
}

// Retrievability estimates the probability of recalling the card at now.
func Retrievability(card Card, now time.Time) float64 {
	if !card.Introduced() || card.LastReview.IsZero() {
		return 0
	}
	elapsed := DayDiff(now, card.LastReview)
	if elapsed < 0 {
		elapsed = 0
	}
	return retrievability(card.Stability, float64(elapsed))
}
