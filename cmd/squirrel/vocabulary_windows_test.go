//go:build windows

package main

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/design"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/i18n"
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

func vocabularyRichEntries(now time.Time) []core.Entry {
	return []core.Entry{
		{
			ID: "bank", Word: "bank", Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{
				Pronunciation: "/bæŋk/",
				Senses: []core.Sense{
					{PartOfSpeech: "n. 名词", Meaning: "银行；金融机构", InContext: true, Examples: []core.Example{{Text: "She deposited the money in the bank.", Translation: "她把钱存入了银行。"}}},
					{PartOfSpeech: "n. 名词", Meaning: "河岸；堤岸", Examples: []core.Example{{Text: "We sat on the river bank.", Translation: "我们坐在河岸边上。"}}},
				},
			},
			Context: "She deposited the money in the bank.",
			Note:    "注意一词多义：银行和河岸都是常见意思。",
			Review:  &core.ReviewState{Stability: 22, Reps: 8, Due: now.AddDate(0, 0, 12), LastReview: now.AddDate(0, 0, -10)},
		},
		{
			ID: "serendipity", Word: "serendipity", Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{
				Pronunciation: "/ˌserənˈdɪpəti/",
				Senses:        []core.Sense{{PartOfSpeech: "n. 名词", Meaning: "意外发现美好事物的机缘；偶然的幸运", Examples: []core.Example{{Text: "Meeting her was pure serendipity.", Translation: "遇见她纯属美好的意外。"}}}},
			},
			Review: &core.ReviewState{Stability: 3, Reps: 2, Due: now.Add(-2 * time.Hour), LastReview: now.AddDate(0, 0, -1)},
		},
		{
			ID: "take-care", Word: "take care", Kind: "phrase", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{Senses: []core.Sense{{PartOfSpeech: "短语", Meaning: "保重；当心"}}},
		},
		{
			ID: "harbor", Word: "harbor", Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{Pronunciation: "/ˈhɑːrbər/", Senses: []core.Sense{{PartOfSpeech: "n. 名词", Meaning: "海港；避风港"}}},
			Review:     &core.ReviewState{Stability: 8, Reps: 4, Due: now.AddDate(0, 0, 4), LastReview: now.AddDate(0, 0, -4)},
		},
		{
			ID: "resilient", Word: "resilient", Kind: "word", SourceLanguage: "en", TargetLanguage: "简体中文",
			Definition: core.Dictionary{Pronunciation: "/rɪˈzɪliənt/", Senses: []core.Sense{{PartOfSpeech: "adj. 形容词", Meaning: "有韧性的；能迅速恢复的"}}},
			Review:     &core.ReviewState{Stability: 1.2, Reps: 1, Due: now.Add(-time.Hour), LastReview: now.Add(-20 * time.Hour)},
		},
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

func TestVocabularyListPaneRespondsAndStacksCompact(t *testing.T) {
	a := vocabularyTestApplication(vocabularyRichEntries(time.Now()), "bank")
	tt := ui.NewTester(a.view, 900, 704)
	at900, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("vocabulary list missing at 900px")
	}
	if _, ok := tt.Find("词条详情卡片"); !ok {
		t.Fatal("detail should share the desktop layout at 900px")
	}
	tt.Resize(1200, 704)
	at1200, ok := tt.Find("词汇列表")
	if !ok || at1200.W <= at900.W {
		t.Fatalf("list width did not grow from 900px (%g) to 1200px (%g)", at900.W, at1200.W)
	}
	tt.Resize(680, 704)
	if _, ok := tt.Find("词汇列表"); ok {
		t.Fatal("compact detail view still shows the list beside it")
	}
	if _, ok := tt.Find("词条详情卡片"); !ok {
		t.Fatal("compact detail view missing")
	}
	if err := tt.Click("返回词汇列表"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("词条：bank"); !ok {
		t.Fatal("back from compact detail did not restore the list")
	}
	if _, ok := tt.Find("词条详情卡片"); ok {
		t.Fatal("compact list view still shows detail")
	}
	tt.Resize(680, 480)
	if err := tt.Click("词条：bank"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	footer, ok := tt.Find("浮窗查看")
	if !ok || footer.H == 0 || footer.Y+footer.H > 480 {
		t.Fatalf("compact detail footer is outside the 480px viewport: %+v (found=%v)", footer, ok)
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

func TestVocabularySelectedRowUsesGamePrimarySoftToken(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank",
		Definition: core.Dictionary{Pronunciation: "/bæŋk/", Senses: []core.Sense{{Meaning: "银行"}}},
	}}, "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	row, ok := tt.Find(tr("词条：") + "bank")
	if !ok {
		t.Fatal("selected vocabulary row missing")
	}
	theme, err := buildAppThemeData(lightThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	want := s.Hex(theme.colors["GamePrimarySoft"])
	got := tt.Image().At(int(row.X+row.W/2), int(row.Y+6))
	gr, gg, gb, _ := got.RGBA()
	if gr != uint32(want.R)*257 || gg != uint32(want.G)*257 || gb != uint32(want.B)*257 {
		t.Fatalf("selected row fill = %v, want GamePrimarySoft %s", got, theme.colors["GamePrimarySoft"])
	}
}

func TestVocabularyListReservesScrollbarGutter(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank",
		Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "银行"}}},
	}}, "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	list, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("vocabulary list missing")
	}
	row, ok := tt.Find("词条：bank")
	if !ok {
		t.Fatal("vocabulary row missing")
	}
	want := metric("Scrollbar/Width") + metric("Space/8")
	if gutter := list.X + list.W - (row.X + row.W); gutter < want-0.5 {
		t.Fatalf("word card right inset = %g, want at least the %g DIP scrollbar gutter", gutter, want)
	}
	search, ok := tt.Find("搜索词汇")
	if !ok {
		t.Fatal("vocabulary search field missing")
	}
	if got := list.X + list.W - (search.X + search.W); got < want-0.5 {
		t.Fatalf("search field right inset = %g, want at least %g", got, want)
	}
}

func TestVocabularyDetailUsesGameCardSurface(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank", SourceLanguage: "en", TargetLanguage: "简体中文",
		Definition: core.Dictionary{
			Pronunciation: "/bæŋk/",
			Senses:        []core.Sense{{Meaning: "银行", Examples: []core.Example{{Text: "She deposited the money in the bank.", Translation: "她把钱存入了银行。"}}}},
		},
	}}, "bank")
	theme, err := buildAppThemeData(lightThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1040, 704)
	card, ok := tt.Find("词条详情卡片")
	if !ok || card.W < 300 || card.H < 300 {
		t.Fatalf("detail panel missing or too small: %+v", card)
	}
	got := tt.Image().At(int(card.X+8), int(card.Y+8))
	want := s.Hex(theme.colors["Surface"])
	gr, gg, gb, _ := got.RGBA()
	if gr != uint32(want.R)*257 || gg != uint32(want.G)*257 || gb != uint32(want.B)*257 {
		t.Fatalf("detail card fill = %v, want Surface %s", got, theme.colors["Surface"])
	}
	footer, ok := tt.Find("浮窗查看")
	if !ok || footer.H == 0 || footer.Y+footer.H > 704 {
		t.Fatalf("detail action bar is not pinned inside the viewport: %+v (found=%v)", footer, ok)
	}
}

func TestVocabularyHeroFollowsLightAndDarkTokens(t *testing.T) {
	a := vocabularyTestApplication(vocabularyRichEntries(time.Now()), "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	for _, dark := range []bool{false, true} {
		if dark {
			tt.SetDark(true)
		}
		hero, ok := tt.Find("词汇学习进度")
		if !ok {
			t.Fatal("hero banner missing")
		}
		spec := lightThemeSpec
		if dark {
			spec = darkThemeSpec
		}
		theme, err := buildAppThemeData(spec)
		if err != nil {
			t.Fatal(err)
		}
		want := s.Hex(theme.colors["GamePrimary"])
		got := tt.Image().At(int(hero.X+6), int(hero.Y+hero.H/2))
		gr, gg, gb, _ := got.RGBA()
		if math.Abs(float64(gr)/257-float64(want.R)) > 1 || math.Abs(float64(gg)/257-float64(want.G)) > 1 || math.Abs(float64(gb)/257-float64(want.B)) > 1 {
			t.Fatalf("dark=%v hero fill = %v, want GamePrimary %s", dark, got, theme.colors["GamePrimary"])
		}
	}
}

func TestVocabularyStageFiltersAndStrength(t *testing.T) {
	now := time.Now()
	entries := vocabularyRichEntries(now)
	a := vocabularyTestApplication(entries, "")
	tt := ui.NewTester(a.view, 1040, 704)
	clickFilter := func(label string) {
		t.Helper()
		if err := tt.Click(tr("筛选词条") + "：" + label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	clickFilter(tr("已掌握"))
	if _, ok := tt.Find("词条：bank"); !ok {
		t.Fatal("mastered filter hid mastered word")
	}
	if _, ok := tt.Find("词条：serendipity"); ok {
		t.Fatal("mastered filter kept learning word")
	}
	clickFilter(tr("新词"))
	if _, ok := tt.Find("词条：take care"); !ok {
		t.Fatal("new filter hid new phrase")
	}
	if _, ok := tt.Find("词条：bank"); ok {
		t.Fatal("new filter kept mastered word")
	}
	clickFilter(tr("复习中"))
	if _, ok := tt.Find("词条：serendipity"); !ok {
		t.Fatal("learning filter hid learning word")
	}
	if _, ok := tt.Find("词条：take care"); ok {
		t.Fatal("learning filter kept new word")
	}
	clickFilter(tr("全部"))
	a.search = "serendip"
	a.bump()
	tt.Frame()
	if _, ok := tt.Find("词条：serendipity"); !ok {
		t.Fatal("search hid matching word")
	}
	if _, ok := tt.Find("词条：bank"); ok {
		t.Fatal("search kept non-matching word")
	}
}

func TestVocabularyPreviews(t *testing.T) {
	dir := os.Getenv("VOCAB_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set VOCAB_PREVIEW_DIR to render vocabulary previews")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	save := func(name string, tt *ui.Tester) {
		t.Helper()
		tt.MoveTo(ui.Point{X: -1, Y: -1})
		tt.Advance(500 * time.Millisecond)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	a := vocabularyTestApplication(vocabularyRichEntries(now), "bank")
	a.overview.Streak = 6
	tt := ui.NewTester(a.view, 1040, 704)
	save("01-light-desktop", tt)
	if err := tt.Click("词条：serendipity"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	save("02-light-learning-detail", tt)
	tt.SetDark(true)
	save("03-dark-desktop", tt)
	tt.SetDark(false)
	a.vocabDetail = false
	a.bump()
	tt.Frame()
	tt.Resize(680, 480)
	save("04-compact-list", tt)
	if err := tt.Click("词条：bank"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	save("05-compact-detail", tt)
	empty := vocabularyTestApplication(nil, "")
	save("06-empty", ui.NewTester(empty.view, 1040, 704))
	i18n.Set("en", "")
	defer i18n.Set("zh-CN", "")
	enApp := vocabularyTestApplication(vocabularyRichEntries(now), "bank")
	save("07-en-desktop", ui.NewTester(enApp.view, 1040, 704))
}
