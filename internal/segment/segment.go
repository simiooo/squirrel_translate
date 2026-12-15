// Package segment splits mixed-language text into hoverable words while
// preserving the original bytes. Latin and other spaced scripts use
// punctuation boundaries. Han runs use a compact embedded word-frequency
// dictionary with a dynamic-programming shortest-path segmentation, which
// is enough for the translation overlay without shipping a multi-megabyte
// NLP dictionary. Kana and Hangul runs stay together for the same reason.
package segment

import (
	"bufio"
	_ "embed"
	"math"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Token is a byte range of the input. Word tokens are hoverable; separator
// tokens preserve spaces and punctuation exactly. Concatenating every
// Token.Text returns the original input.
type Token struct {
	Text  string
	Word  bool
	Start int
	End   int
}

//go:embed zh_words.txt
var zhWords string

type zhDictionary struct {
	words    map[string]float64
	logTotal float64
	maxLen   int
}

var (
	dictionaryOnce sync.Once
	dictionary     zhDictionary
)

func loadDictionary() zhDictionary {
	dictionaryOnce.Do(func() {
		d := zhDictionary{words: make(map[string]float64, 56000), maxLen: 1}
		var total float64
		scanner := bufio.NewScanner(strings.NewReader(zhWords))
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			sep := strings.LastIndexByte(line, ' ')
			if sep <= 0 || sep == len(line)-1 {
				continue
			}
			word := line[:sep]
			freq, err := strconv.ParseFloat(line[sep+1:], 64)
			if err != nil || freq <= 0 {
				continue
			}
			if previous, ok := d.words[word]; ok && previous >= freq {
				continue
			}
			d.words[word] = freq
			total += freq
			if length := utf8.RuneCountInString(word); length > d.maxLen {
				d.maxLen = length
			}
		}
		if total <= 0 {
			total = 1
		}
		d.logTotal = math.Log(total)
		dictionary = d
	})
	return dictionary
}

// Warm loads the embedded word list. Callers may start it in the background
// so the first hover does not pay for parsing.
func Warm() {
	loadDictionary()
}

type runeClass uint8

const (
	classSeparator runeClass = iota
	classHan
	classKana
	classHangul
	classWord
	classJoiner
)

func classify(r rune) runeClass {
	switch {
	case unicode.Is(unicode.Han, r):
		return classHan
	case unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) ||
		r == 'ー' || r == 'ゝ' || r == 'ゞ' || r == 'ヽ' || r == 'ヾ':
		return classKana
	case unicode.Is(unicode.Hangul, r):
		return classHangul
	case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
		return classWord
	case r == '\'' || r == '’' || r == '-' || r == '‐' || r == '‑' || r == '.':
		return classJoiner
	default:
		return classSeparator
	}
}

// Split returns alternating words and the separators between them.
func Split(s string) []Token {
	if s == "" {
		return nil
	}
	runes := []rune(s)
	offsets := make([]int, len(runes)+1)
	at := 0
	for i, r := range runes {
		offsets[i] = at
		at += utf8.RuneLen(r)
	}
	offsets[len(runes)] = len(s)

	tokens := make([]Token, 0, len(runes)/2+1)
	for i := 0; i < len(runes); {
		switch classify(runes[i]) {
		case classHan:
			j := i + 1
			for j < len(runes) && classify(runes[j]) == classHan {
				j++
			}
			for _, span := range segmentHan(runes[i:j]) {
				a, b := i+span[0], i+span[1]
				tokens = append(tokens, Token{Text: string(runes[a:b]), Word: true, Start: offsets[a], End: offsets[b]})
			}
			i = j
		case classKana:
			j := i + 1
			for j < len(runes) && classify(runes[j]) == classKana {
				j++
			}
			tokens = append(tokens, Token{Text: string(runes[i:j]), Word: true, Start: offsets[i], End: offsets[j]})
			i = j
		case classHangul:
			j := i + 1
			for j < len(runes) && classify(runes[j]) == classHangul {
				j++
			}
			tokens = append(tokens, Token{Text: string(runes[i:j]), Word: true, Start: offsets[i], End: offsets[j]})
			i = j
		case classWord:
			j := scanWord(runes, i)
			tokens = append(tokens, Token{Text: string(runes[i:j]), Word: true, Start: offsets[i], End: offsets[j]})
			i = j
		case classJoiner:
			// A joiner with no word before it is punctuation. Keeping it
			// separate lets a tight sentence boundary like ".This" leave
			// "This" as its own lookupable word.
			tokens = append(tokens, Token{Text: string(runes[i : i+1]), Start: offsets[i], End: offsets[i+1]})
			i++
		default:
			j := i + 1
			for j < len(runes) && classify(runes[j]) == classSeparator {
				j++
			}
			tokens = append(tokens, Token{Text: string(runes[i:j]), Start: offsets[i], End: offsets[j]})
			i = j
		}
	}
	return tokens
}

func scanWord(runes []rune, i int) int {
	j := i + 1
	for j < len(runes) {
		kind := classify(runes[j])
		if kind == classWord {
			j++
			continue
		}
		if kind == classJoiner && j+1 < len(runes) && classify(runes[j+1]) == classWord {
			if runes[j] == '.' && !periodJoins(runes, j) {
				break
			}
			j += 2
			continue
		}
		break
	}
	return j
}

// periodJoins reports whether a '.' belongs inside the current word. It keeps
// decimals, lowercase abbreviations, domains and single-letter initialisms
// together, while a tight sentence boundary such as "artificial.This" stays a
// boundary so the next capitalized word remains its own lookupable token.
func periodJoins(runes []rune, j int) bool {
	if j <= 0 || j+1 >= len(runes) {
		return false
	}
	prev, next := runes[j-1], runes[j+1]
	if !unicode.IsLetter(next) && !unicode.IsDigit(next) {
		return false
	}
	if unicode.IsDigit(prev) && unicode.IsDigit(next) {
		return true
	}
	if unicode.IsLower(next) || unicode.IsDigit(next) {
		return true
	}
	if !unicode.IsUpper(prev) || !unicode.IsUpper(next) {
		return false
	}
	// Keep single-letter initialisms like U.S.A. together, but do not turn
	// "U.S.A.Then" into one word.
	if j >= 2 && classify(runes[j-2]) == classWord {
		return false
	}
	return j+2 >= len(runes) || classify(runes[j+2]) != classWord
}

// segmentHan returns rune-range spans covering the whole Han run. Summing
// the log frequencies and subtracting the dictionary total for each word
// keeps the chosen path preferring meaningful multi-character words;
// unknown single characters still receive a valid fallback candidate.
func segmentHan(runes []rune) [][2]int {
	n := len(runes)
	if n == 0 {
		return nil
	}
	d := loadDictionary()
	best := make([]float64, n+1)
	step := make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		best[i] = math.Inf(-1)
		limit := min(d.maxLen, n-i)
		for length := 1; length <= limit; length++ {
			word := string(runes[i : i+length])
			freq, ok := d.words[word]
			if !ok {
				if length > 1 {
					continue
				}
				freq = 1
			}
			score := math.Log(freq) - d.logTotal + best[i+length]
			if score > best[i] {
				best[i] = score
				step[i] = length
			}
		}
		if step[i] == 0 {
			step[i] = 1
		}
	}
	spans := make([][2]int, 0, n)
	for i := 0; i < n; {
		length := step[i]
		if length < 1 || i+length > n {
			length = 1
		}
		spans = append(spans, [2]int{i, i + length})
		i += length
	}
	return spans
}
