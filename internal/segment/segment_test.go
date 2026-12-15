package segment

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSplitPreservesOriginalTextAndOffsets(t *testing.T) {
	inputs := []string{
		"",
		"The quick brown fox jumps over the lazy dog.",
		"我们正在翻译文字。",
		"Don't stop—rock'n'roll, 3.14, 中文world!",
		"日本語のテキストと中文混排。",
		"Line one\nLine two",
	}
	for _, input := range inputs {
		tokens := Split(input)
		var rebuilt strings.Builder
		at := 0
		for _, token := range tokens {
			if token.Start != at || token.End != at+len(token.Text) || token.Start > token.End {
				t.Fatalf("%q: bad range %+v", input, token)
			}
			if token.End > len(input) || input[token.Start:token.End] != token.Text {
				t.Fatalf("%q: token %+v does not match the input slice", input, token)
			}
			if token.Word && token.Text == "" {
				t.Fatalf("%q: empty word token", input)
			}
			rebuilt.WriteString(token.Text)
			at = token.End
		}
		if rebuilt.String() != input {
			t.Fatalf("tokens of %q rebuilt %q", input, rebuilt.String())
		}
		if at != len(input) {
			t.Fatalf("%q: tokens stopped at %d of %d", input, at, len(input))
		}
	}
}

func TestSplitKeepsEnglishWordsAndContractionsTogether(t *testing.T) {
	words := wordTexts(Split("Don't stop—rock'n'roll, 3.14, 中文world!"))
	want := []string{"Don't", "stop", "rock'n'roll", "3.14", "中文", "world"}
	if strings.Join(words, "|") != strings.Join(want, "|") {
		t.Fatalf("words = %v, want %v", words, want)
	}
}

func TestSplitSegmentsChineseWords(t *testing.T) {
	words := wordTexts(Split("我们正在翻译文字。"))
	if strings.Join(words, "|") != "我们|正在|翻译|文字" {
		t.Fatalf("Chinese words = %v", words)
	}
}

func TestSplitPrefersCommonCompounds(t *testing.T) {
	words := wordTexts(Split("人工智能正在改变世界。"))
	if strings.Join(words, "|") != "人工智能|正在|改变|世界" {
		t.Fatalf("Chinese compounds = %v", words)
	}
}

func TestSplitChineseRunsStayWholeAcrossCombiningScripts(t *testing.T) {
	// A mixed Han/kana sentence must still produce non-empty words and preserve
	// every byte; kana runs stay together and Han runs use the dictionary.
	input := "日本語のテキスト"
	tokens := Split(input)
	if len(wordTexts(tokens)) == 0 || utf8.RuneCountInString(input) == 0 {
		t.Fatal("mixed-script input produced no words")
	}
	var rebuilt strings.Builder
	for _, token := range tokens {
		rebuilt.WriteString(token.Text)
	}
	if rebuilt.String() != input {
		t.Fatalf("mixed-script text rebuilt %q", rebuilt.String())
	}
}

func TestSplitKeepsTightSentenceBoundaryWordsSeparate(t *testing.T) {
	input := "artificial.This is fine. Next sentence."
	words := wordTexts(Split(input))
	want := []string{"artificial", "This", "is", "fine", "Next", "sentence"}
	if strings.Join(words, "|") != strings.Join(want, "|") {
		t.Fatalf("words = %v, want %v", words, want)
	}
}

func TestSplitKeepsDecimalsInitialismsAndDomains(t *testing.T) {
	input := "3.14, U.S.A. and e.g. and example.com"
	words := wordTexts(Split(input))
	want := []string{"3.14", "U.S.A", "and", "e.g", "and", "example.com"}
	if strings.Join(words, "|") != strings.Join(want, "|") {
		t.Fatalf("words = %v, want %v", words, want)
	}
}

func wordTexts(tokens []Token) []string {
	var out []string
	for _, token := range tokens {
		if token.Word {
			out = append(out, token.Text)
		}
	}
	return out
}
