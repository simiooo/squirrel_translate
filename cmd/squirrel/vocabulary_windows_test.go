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

func TestVocabularyIsPureAndLeftNarrowRightWide(t *testing.T) {
	a := vocabularyTestApplication(vocabularyRichEntries(time.Now()), "bank")
	a.overview.Streak = 6
	a.overview.Total = 5
	a.overview.Due = 3
	tt := ui.NewTester(a.view, 1040, 704)
	list, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("vocabulary list missing")
	}
	detail, ok := tt.Find("词条详情卡片")
	if !ok {
		t.Fatal("detail card missing")
	}
	if list.W > metric("Layout/VocabularyListWidth") || list.W < metric("Layout/VocabularyListMinWidth") {
		t.Fatalf("left list width = %g, want fixed narrow track [%g, %g]", list.W, metric("Layout/VocabularyListMinWidth"), metric("Layout/VocabularyListWidth"))
	}
	if detail.W < list.W*1.8 {
		t.Fatalf("detail width %g should be much wider than list width %g", detail.W, list.W)
	}
	for _, learningText := range []string{tr("开始学习"), "记忆强度", "单词收藏册", "复习中", "已掌握", tr("待复习")} {
		if tt.HasText(learningText) {
			t.Fatalf("vocabulary page still shows learning element %q", learningText)
		}
	}
	tt.Resize(900, 704)
	narrow900, _ := tt.Find("词汇列表")
	if narrow900.W >= list.W {
		t.Fatalf("900px list width %g should be narrower than 1040px width %g", narrow900.W, list.W)
	}
	tt.Resize(1400, 704)
	wide1400, _ := tt.Find("词汇列表")
	if wide1400.W > metric("Layout/VocabularyListWidth") || wide1400.W <= narrow900.W {
		t.Fatalf("1400px list width = %g, want growth capped at %g", wide1400.W, metric("Layout/VocabularyListWidth"))
	}
	tt.Resize(680, 704)
	if _, ok := tt.Find("词汇列表"); ok {
		t.Fatal("compact detail view still shows list beside detail")
	}
	if err := tt.Click("返回词汇列表"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("词条：bank"); !ok {
		t.Fatal("back did not restore list")
	}
	tt.Resize(680, 480)
	if err := tt.Click("词条：bank"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	footer, ok := tt.Find("浮窗查看")
	if !ok || footer.H == 0 || footer.Y+footer.H > 480 {
		t.Fatalf("compact footer is outside 480px viewport: %+v", footer)
	}
}

func TestVocabularyListStacksWordAboveMeaning(t *testing.T) {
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
	meaning, ok := tt.Find("意外发现美好事物的机缘")
	if !ok {
		t.Fatal("meaning missing from list")
	}
	if meaning.Y < word.Y+word.H-1 {
		t.Fatalf("meaning %+v is not below word %+v", meaning, word)
	}
	list, _ := tt.Find("词汇列表")
	if meaning.X < list.X || meaning.X+meaning.W > list.X+list.W {
		t.Fatalf("meaning %+v escapes list bounds %+v", meaning, list)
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

func TestVocabularySelectedRowUsesActiveThemeToken(t *testing.T) {
	a := vocabularyTestApplication([]core.Entry{{
		ID: "bank", Word: "bank",
		Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "银行"}}},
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
		t.Fatalf("selected row fill = %v, want Active token overlay", got)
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

func TestVocabularyRowAndDetailBordersAreNotClipped(t *testing.T) {
	entries := vocabularyRichEntries(time.Now())
	for i := 0; i < 8; i++ {
		extra := entries[i%len(entries)]
		extra.ID = extra.ID + "-copy"
		extra.Word = extra.Word + " copy"
		entries = append(entries, extra)
	}
	a := vocabularyTestApplication(entries, entries[0].ID)
	tt := ui.NewTester(a.view, 1040, 704)
	list, ok := tt.Find("词汇列表")
	if !ok {
		t.Fatal("list missing")
	}
	label := tr("词条：") + entries[0].Word
	row, ok := tt.Find(label)
	if !ok {
		t.Fatal("first row missing")
	}
	scrollbarTrack := ui.ScrollbarStyle{}.Resolve(currentAppTheme().ui).TrackWidth
	gutter := list.X + list.W - (row.X + row.W)
	if gutter < scrollbarTrack+metric("Space/4") {
		t.Fatalf("row right edge inset %g overlaps or crowds the %gpx scrollbar track", gutter, scrollbarTrack)
	}
	if row.X < list.X+metric("Space/4")-0.5 {
		t.Fatalf("row left edge %g has no inner breathing room inside list %+v", row.X, list)
	}
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	hovered, _ := tt.Find(label)
	if hovered != row {
		t.Fatalf("hover shifted the row rect (%+v -> %+v), which can push borders into scroll clipping", row, hovered)
	}
	theme, err := buildAppThemeData(lightThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	card, _ := tt.Find("词条详情卡片")
	want := s.Hex(theme.colors["PanelBorder"])
	for _, p := range []ui.Point{
		{X: card.X, Y: card.Y + card.H/2},
		{X: card.X + card.W - 1, Y: card.Y + card.H/2},
		{X: card.X + card.W/2, Y: card.Y},
		{X: card.X + card.W/2, Y: card.Y + card.H - 1},
	} {
		got := tt.Image().At(int(p.X), int(p.Y))
		gr, gg, gb, _ := got.RGBA()
		if gr != uint32(want.R)*257 || gg != uint32(want.G)*257 || gb != uint32(want.B)*257 {
			t.Fatalf("detail border at %+v = %v, want PanelBorder %s (clipped or missing)", p, got, theme.colors["PanelBorder"])
		}
	}
}

func TestVocabularyDetailUsesCleanSurfaceAndDictionaryContent(t *testing.T) {
	a := vocabularyTestApplication(vocabularyRichEntries(time.Now()), "bank")
	theme, err := buildAppThemeData(lightThemeSpec)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1040, 704)
	card, ok := tt.Find("词条详情卡片")
	if !ok || card.W < 300 || card.H < 300 {
		t.Fatalf("detail card missing or too small: %+v", card)
	}
	got := tt.Image().At(int(card.X+8), int(card.Y+8))
	want := s.Hex(theme.colors["Surface"])
	gr, gg, gb, _ := got.RGBA()
	if gr != uint32(want.R)*257 || gg != uint32(want.G)*257 || gb != uint32(want.B)*257 {
		t.Fatalf("detail fill = %v, want Surface %s", got, theme.colors["Surface"])
	}
	for _, content := range []string{"/bæŋk/", "银行；金融机构", "河岸；堤岸", "She deposited the money in the bank.", "注意一词多义：银行和河岸都是常见意思。"} {
		if !tt.HasText(content) {
			t.Fatalf("detail missing dictionary content %q", content)
		}
	}
	footer, ok := tt.Find("浮窗查看")
	if !ok || footer.H == 0 || footer.Y+footer.H > 704 {
		t.Fatalf("detail action bar is not pinned inside viewport: %+v", footer)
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
	a.selectedEntry = ""
	a.vocabDetail = false
	a.bump()
	tt.Frame()
	save("02-light-unselected", tt)
	a.selectedEntry = "bank"
	a.vocabDetail = true
	a.bump()
	tt.Frame()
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
