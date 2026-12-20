//go:build windows

package main

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/design"
	"github.com/simiooo/squirrel_translate/internal/core"
)

func vocabularyTestApplication(entries []core.Entry, selected string) *application {
	return &application{
		cfg:           core.DefaultConfig(),
		draft:         core.DefaultConfig(),
		tab:           1,
		entries:       entries,
		selectedEntry: selected,
		vocabDetail:   selected != "",
	}
}

func TestLightMainCanvasIsWhite(t *testing.T) {
	if got := design.Tokens.Colors["Light/Canvas"]; got != "#FFFFFF" {
		t.Fatalf("light canvas = %s, want #FFFFFF", got)
	}
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig()}
	tt := ui.NewTester(a.view, 1040, 704)
	left, ok := tt.Find("翻译输入卡片")
	if !ok {
		t.Fatal("translation input card missing")
	}
	right, ok := tt.Find("译文卡片")
	if !ok {
		t.Fatal("translation result card missing")
	}
	x := int((left.X + left.W + right.X) / 2)
	got := tt.Image().At(x, 300)
	gr, gg, gb, _ := got.RGBA()
	if gr != 0xffff || gg != 0xffff || gb != 0xffff {
		t.Fatalf("page gap between cards = %v, want white", got)
	}
}

func TestVocabularyListWidthRespondsAndNarrows(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{
		{ID: "bank", Word: "bank", Definition: core.Dictionary{Pronunciation: "/bæŋk/", Senses: []core.Sense{{Meaning: "银行"}}}},
		{ID: "care", Word: "take care", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "保重"}}}},
	}, "")
	tt := ui.NewTester(a.view, 1040, 704)
	wide, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("vocabulary list missing")
	}
	if wide.W >= 240 || wide.W < metric("Layout/VocabularyListMinWidth") || wide.W > metric("Layout/VocabularyListWidth") {
		t.Fatalf("1040px list width = %g, want a narrow responsive column", wide.W)
	}
	tt.Resize(1400, 704)
	wider, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("vocabulary list missing at 1400px")
	}
	if wider.W <= wide.W || wider.W > metric("Layout/VocabularyListWidth") {
		t.Fatalf("1400px list width = %g, want it to grow up to the maximum", wider.W)
	}
	tt.Resize(760, 704)
	narrowest, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("vocabulary list missing at 760px")
	}
	if narrowest.W < metric("Layout/VocabularyListMinWidth") || narrowest.W >= wide.W {
		t.Fatalf("760px list width = %g, want the responsive minimum", narrowest.W)
	}
}

func TestVocabularyListStacksWordPronunciationAndSense(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "serendipity", Word: "serendipity",
		Definition: core.Dictionary{
			Pronunciation: "/ˌserənˈdɪpəti/",
			Senses:        []core.Sense{{Meaning: "意外发现美好事物的机缘"}},
		},
	}}, "")
	tt := ui.NewTester(a.view, 1040, 704)
	word, ok := tt.Find("serendipity")
	if !ok {
		t.Fatal("word missing from list")
	}
	pronunciation, ok := tt.Find("/ˌserənˈdɪpəti/")
	if !ok {
		t.Fatal("pronunciation missing from list")
	}
	meaning, ok := tt.Find("意外发现美好事物的机缘")
	if !ok {
		t.Fatal("meaning missing from list")
	}
	if pronunciation.Y < word.Y+word.H-1 || pronunciation.X < word.X-1 {
		t.Fatalf("pronunciation %+v is not below the word %+v", pronunciation, word)
	}
	if meaning.Y < pronunciation.Y+pronunciation.H-1 {
		t.Fatalf("meaning %+v is not below the pronunciation %+v", meaning, pronunciation)
	}
}

func TestVocabularyRowsKeepSpaceBetweenThem(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{
		{ID: "bank", Word: "bank", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "银行"}}}},
		{ID: "care", Word: "take care", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "保重"}}}},
	}, "")
	tt := ui.NewTester(a.view, 1040, 704)
	first, ok := tt.Find(tr("词条：") + "bank")
	if !ok {
		t.Fatal("first vocabulary row missing")
	}
	second, ok := tt.Find(tr("词条：") + "take care")
	if !ok {
		t.Fatal("second vocabulary row missing")
	}
	if gap := second.Y - (first.Y + first.H); gap < 4 {
		t.Fatalf("row gap = %g, want visible separation", gap)
	}
}

func TestVocabularySelectedRowUsesThemeTint(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank",
		Definition: core.Dictionary{Pronunciation: "/bæŋk/", Senses: []core.Sense{{Meaning: "银行"}}},
	}}, "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	row, ok := tt.Find(tr("词条：") + "bank")
	if !ok {
		t.Fatal("selected vocabulary row missing")
	}
	got := tt.Image().At(int(row.X+4), int(row.Y+row.H/2))
	base := parseThemeColor(t, design.Tokens.Colors["Light/Canvas"])
	want := parseThemeColor(t, design.Tokens.Colors["Light/Active"]).over(base)
	gr, gg, gb, _ := got.RGBA()
	if math.Abs(float64(gr)/257-want.r) > 1 || math.Abs(float64(gg)/257-want.g) > 1 || math.Abs(float64(gb)/257-want.b) > 1 {
		t.Fatalf("selected row fill = %v, want the theme overlay over the canvas", got)
	}
}

func TestVocabularyListReservesScrollbarGutter(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank",
		Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "银行"}}},
	}}, "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	list, ok := tt.Find(tr("词汇列表"))
	if !ok {
		t.Fatal("vocabulary list missing")
	}
	row, ok := tt.Find(tr("词条：") + "bank")
	if !ok {
		t.Fatal("vocabulary row missing")
	}
	gutter := list.X + list.W - (row.X + row.W)
	want := metric("Scrollbar/Width") + metric("Space/8")
	if gutter < want-0.5 {
		t.Fatalf("word card right inset = %g, want at least the %g DIP scrollbar gutter", gutter, want)
	}
	search, ok := tt.Find(tr("搜索词汇"))
	if !ok {
		t.Fatal("vocabulary search field missing")
	}
	if got := list.X + list.W - (search.X + search.W); got < want-0.5 {
		t.Fatalf("search field right inset = %g, want at least %g", got, want)
	}
}

func TestVocabularyDetailUsesFloatingTintedPanel(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank", SourceLanguage: "en", TargetLanguage: "简体中文",
		Definition: core.Dictionary{
			Pronunciation: "/bæŋk/",
			Senses:        []core.Sense{{Meaning: "银行", Examples: []core.Example{{Text: "She deposited the money in the bank.", Translation: "她把钱存入了银行。"}}}},
		},
	}}, "bank")
	panelColor := design.Tokens.Colors["Light/Panel"]
	if panelColor == "" || panelColor == "#FFFFFF" {
		t.Fatalf("light panel color = %q, want a visible non-white tint", panelColor)
	}
	tt := ui.NewTester(a.view, 1040, 704)
	card, ok := tt.Find("词条详情卡片")
	if !ok || card.W < 300 || card.H < 300 {
		t.Fatalf("detail panel missing or too small: %+v", card)
	}
	got := tt.Image().At(int(card.X+card.W/2), int(card.Y+8))
	want := s.Hex(panelColor)
	gr, gg, gb, _ := got.RGBA()
	if gr != uint32(want.R)*257 || gg != uint32(want.G)*257 || gb != uint32(want.B)*257 {
		t.Fatalf("detail panel fill = %v, want %s", got, panelColor)
	}
}
