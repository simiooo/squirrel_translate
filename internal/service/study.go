package service

import (
	"hash/fnv"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/simiooo/squirrel_translate/internal/core"
)

// Exercise kinds shown in a learn-and-review session.
const (
	ExerciseIntro         = "intro"
	ExerciseChoiceMeaning = "choice_meaning"
	ExerciseChoiceWord    = "choice_word"
	ExerciseRecall        = "recall"
)

// StudyExercise is one step of a learn-and-review session.
type StudyExercise struct {
	EntryID            string          `json:"entry_id"`
	Kind               string          `json:"kind"`
	New                bool            `json:"new"`
	Word               string          `json:"word"`
	SourceLanguage     string          `json:"source_language,omitempty"`
	Pronunciation      string          `json:"pronunciation,omitempty"`
	PartOfSpeech       string          `json:"part_of_speech,omitempty"`
	Meaning            string          `json:"meaning,omitempty"`
	Example            string          `json:"example,omitempty"`
	ExampleTranslation string          `json:"example_translation,omitempty"`
	Options            []string        `json:"options,omitempty"`
	Answer             int             `json:"answer,omitempty"`
	Previews           []RatingPreview `json:"previews,omitempty"`
}

// StudyPlan is one session: today's due words and new words are capped at the
// configured per-session size so a large daily queue can be split across
// several sessions. Running StudyPlan again continues with what is left.
type StudyPlan struct {
	Date         string `json:"date"`
	SessionSize  int    `json:"session_size"`
	SessionWords int    `json:"session_words"`
	ReviewSummary
	Exercises []StudyExercise `json:"exercises"`
}

const maxChoiceMeaningRunes = 80

func collapseSpace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func baseExercise(entry core.Entry, isNew bool) StudyExercise {
	ex := StudyExercise{
		EntryID:        entry.ID,
		New:            isNew,
		Word:           collapseSpace(entry.Word),
		SourceLanguage: entry.SourceLanguage,
		Pronunciation:  collapseSpace(entry.Definition.Pronunciation),
	}
	for _, sense := range entry.Definition.Senses {
		if ex.Meaning == "" {
			ex.Meaning = collapseSpace(sense.Meaning)
			ex.PartOfSpeech = collapseSpace(sense.PartOfSpeech)
		}
		if ex.Example == "" {
			for _, example := range sense.Examples {
				if text := collapseSpace(example.Text); text != "" {
					ex.Example = text
					ex.ExampleTranslation = collapseSpace(example.Translation)
					break
				}
			}
		}
		if ex.Meaning != "" && ex.Example != "" {
			break
		}
	}
	if ex.Meaning == "" {
		ex.Meaning = collapseSpace(entry.Definition.Lemma)
	}
	return ex
}

func meaningPool(entries []core.Entry) []string {
	seen := map[string]bool{}
	var pool []string
	for _, entry := range entries {
		if len(entry.Definition.Senses) == 0 {
			continue
		}
		meaning := collapseSpace(entry.Definition.Senses[0].Meaning)
		if meaning == "" || utf8.RuneCountInString(meaning) > maxChoiceMeaningRunes {
			continue
		}
		key := strings.ToLower(meaning)
		if seen[key] {
			continue
		}
		seen[key] = true
		pool = append(pool, meaning)
	}
	sort.Strings(pool)
	return pool
}

func wordPool(entries []core.Entry) []string {
	seen := map[string]bool{}
	var pool []string
	for _, entry := range entries {
		word := collapseSpace(entry.Word)
		if word == "" || utf8.RuneCountInString(word) > 32 {
			continue
		}
		key := strings.ToLower(word)
		if seen[key] {
			continue
		}
		seen[key] = true
		pool = append(pool, word)
	}
	sort.Strings(pool)
	return pool
}

func hashSeed(parts ...string) uint64 {
	h := fnv.New64a()
	for _, part := range parts {
		_, _ = h.Write([]byte(part))
		_, _ = h.Write([]byte{0})
	}
	return h.Sum64()
}

func shuffleStrings(items []string, seed uint64) {
	state := seed | 1
	for i := len(items) - 1; i > 0; i-- {
		state = state*6364136223846793005 + 1442695040888963407
		j := int(state % uint64(i+1))
		items[i], items[j] = items[j], items[i]
	}
}

func chooseOptions(target string, pool []string, seedParts ...string) ([]string, int, bool) {
	var distractors []string
	lowerTarget := strings.ToLower(target)
	for _, candidate := range pool {
		if strings.ToLower(candidate) == lowerTarget {
			continue
		}
		distractors = append(distractors, candidate)
	}
	if len(distractors) < 3 {
		return nil, 0, false
	}
	copyPool := append([]string(nil), distractors...)
	shuffleStrings(copyPool, hashSeed(seedParts...))
	options := []string{target, copyPool[0], copyPool[1], copyPool[2]}
	shuffleStrings(options, hashSeed(append(append([]string(nil), seedParts...), "place")...))
	answer := 0
	for i, option := range options {
		if option == target {
			answer = i
			break
		}
	}
	return options, answer, true
}

// StudyPlan builds the next session's exercise sequence from the review
// queue, limited to the configured number of words per session.
func (s *Service) StudyPlan(now time.Time) (StudyPlan, error) {
	return s.studyPlan(now, false)
}

// StudyPlanAhead builds an optional extra session from the next batch of new
// words after today's daily allowance has been used up.
func (s *Service) StudyPlanAhead(now time.Time) (StudyPlan, error) {
	return s.studyPlan(now, true)
}

func (s *Service) studyPlan(now time.Time, ahead bool) (StudyPlan, error) {
	overview, err := s.reviewOverview(now, ahead)
	if err != nil {
		return StudyPlan{}, err
	}
	cfg, err := s.Store.LoadConfig()
	if err != nil {
		return StudyPlan{}, err
	}
	entries, err := s.Store.List()
	if err != nil {
		return StudyPlan{}, err
	}
	meanings := meaningPool(entries)
	words := wordPool(entries)
	items := overview.Items
	if cfg.Review.SessionSize > 0 && len(items) > cfg.Review.SessionSize {
		items = items[:cfg.Review.SessionSize]
	}
	plan := StudyPlan{
		Date:          overview.Date,
		SessionSize:   cfg.Review.SessionSize,
		SessionWords:  len(items),
		ReviewSummary: overview.ReviewSummary,
		Exercises:     []StudyExercise{},
	}
	withChoice := func(ex StudyExercise, kind string) (StudyExercise, bool) {
		ex.Kind = kind
		switch kind {
		case ExerciseChoiceMeaning:
			if utf8.RuneCountInString(ex.Meaning) > maxChoiceMeaningRunes {
				return ex, false
			}
			options, answer, ok := chooseOptions(ex.Meaning, meanings, ex.EntryID, overview.Date, kind)
			if !ok {
				return ex, false
			}
			ex.Options, ex.Answer = options, answer
			return ex, true
		case ExerciseChoiceWord:
			options, answer, ok := chooseOptions(ex.Word, words, ex.EntryID, overview.Date, kind)
			if !ok {
				return ex, false
			}
			ex.Options, ex.Answer = options, answer
			return ex, true
		}
		return ex, false
	}
	for _, item := range items {
		entry := item.Entry
		isWord := entry.LexicalKind() == "word"
		if item.New {
			intro := baseExercise(entry, true)
			intro.Kind = ExerciseIntro
			plan.Exercises = append(plan.Exercises, intro)
			if question, ok := withChoice(baseExercise(entry, true), ExerciseChoiceMeaning); ok {
				plan.Exercises = append(plan.Exercises, question)
			} else {
				recall := baseExercise(entry, true)
				recall.Kind = ExerciseRecall
				recall.Previews = item.Previews
				plan.Exercises = append(plan.Exercises, recall)
				continue
			}
			if isWord {
				if question, ok := withChoice(baseExercise(entry, true), ExerciseChoiceWord); ok {
					plan.Exercises = append(plan.Exercises, question)
				}
			}
			continue
		}
		if isWord {
			kind := ExerciseChoiceMeaning
			if hashSeed(entry.ID, overview.Date, "kind")%2 == 0 {
				kind = ExerciseChoiceWord
			}
			if question, ok := withChoice(baseExercise(entry, false), kind); ok {
				plan.Exercises = append(plan.Exercises, question)
				continue
			}
		}
		recall := baseExercise(entry, false)
		recall.Kind = ExerciseRecall
		recall.Previews = item.Previews
		plan.Exercises = append(plan.Exercises, recall)
	}
	return plan, nil
}
