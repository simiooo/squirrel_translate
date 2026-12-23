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
	"github.com/simiooo/squirrel_translate/internal/store"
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

func TestVocabularyFooterRemovedAndTopIconsWork(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Save(core.Entry{
		ID: "bank", Word: "bank", SourceLanguage: "en", TargetLanguage: "简体中文",
		Definition: core.Dictionary{Word: "bank", Lemma: "bank", SourceLanguage: "en", Pronunciation: "/bæŋk/", Senses: []core.Sense{{PartOfSpeech: "n.", Meaning: "银行"}}},
	}); err != nil {
		t.Fatal(err)
	}
	entries, err := st.List()
	if err != nil || len(entries) != 1 {
		t.Fatalf("saved entries = %v, err=%v", entries, err)
	}
	a := vocabularyTestApplication(entries, entries[0].ID)
	a.store = st
	tt := ui.NewTester(a.view, 1040, 704)
	card, ok := tt.Find("词条详情卡片")
	if !ok {
		t.Fatal("detail card missing")
	}
	if _, ok := tt.Find("浮窗查看"); ok {
		t.Fatal("bottom floating-window action was not removed")
	}
	if _, ok := tt.Find("补充音标"); ok {
		t.Fatal("pronunciation-present entry still shows add-pronunciation action")
	}
	copyRect, ok := tt.Find(tr("复制"))
	if !ok {
		t.Fatal("top copy icon button missing")
	}
	delRect, ok := tt.Find("移除词条")
	if !ok {
		t.Fatal("top remove icon button missing")
	}
	if copyRect.Y < card.Y || copyRect.Y > card.Y+metric("Space/48") {
		t.Fatalf("copy icon button is not at the top of detail: card=%+v copy=%+v", card, copyRect)
	}
	if delRect.X < card.X+card.W*0.8 || delRect.X <= copyRect.X {
		t.Fatalf("remove icon button is not at the top right beside copy: card=%+v copy=%+v del=%+v", card, copyRect, delRect)
	}
	if math.Abs(float64((copyRect.Y+copyRect.H/2)-(delRect.Y+delRect.H/2))) > 2 {
		t.Fatalf("copy and remove icon buttons are not aligned in one row: %+v vs %+v", copyRect, delRect)
	}
	if err := tt.Click("移除词条"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.entries) != 0 || a.selectedEntry != "" || a.vocabDetail {
		t.Fatalf("remove icon click did not remove entry: entries=%d selected=%q detail=%v", len(a.entries), a.selectedEntry, a.vocabDetail)
	}

	noPron := []core.Entry{{ID: "phrase", Word: "take care", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "保重"}}}}}
	np := vocabularyTestApplication(noPron, "phrase")
	tt2 := ui.NewTester(np.view, 1040, 704)
	card2, _ := tt2.Find("词条详情卡片")
	more, ok := tt2.Find("补充音标")
	if !ok || more.Y > card2.Y+metric("Space/48")*3 {
		t.Fatalf("add-pronunciation action should sit in headword group, got %+v (found=%v) card=%+v", more, ok, card2)
	}
	if _, ok := tt2.Find("浮窗查看"); ok {
		t.Fatal("bottom footer still rendered for entry without pronunciation")
	}
}

func TestVocabularyRowsDoNotShiftIntoScrollClip(t *testing.T) {
	entries := []core.Entry{
		{ID: "bank", Word: "bank", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "银行"}}}},
		{ID: "care", Word: "take care", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "保重"}}}},
	}
	a := vocabularyTestApplication(entries, "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	before, ok := tt.Find("词条：bank")
	if !ok {
		t.Fatal("selected row missing")
	}
	tt.MoveTo(ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2})
	tt.Frame()
	after, _ := tt.Find("词条：bank")
	if before != after {
		t.Fatalf("hover shifted row geometry (%+v -> %+v), risking border clipping", before, after)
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
		tt.Advance(400 * time.Millisecond)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	entries := []core.Entry{
		{ID: "bank", Word: "bank", SourceLanguage: "en", TargetLanguage: "简体中文", Context: "She deposited the money in the bank.", Definition: core.Dictionary{Pronunciation: "/bæŋk/", Senses: []core.Sense{{PartOfSpeech: "n. 名词", Meaning: "银行；金融机构", InContext: true, Examples: []core.Example{{Text: "She deposited the money in the bank.", Translation: "她把钱存入了银行。"}}}, {PartOfSpeech: "n. 名词", Meaning: "河岸；堤岸"}}}},
		{ID: "serendipity", Word: "serendipity", SourceLanguage: "en", TargetLanguage: "简体中文", Definition: core.Dictionary{Pronunciation: "/ˌserənˈdɪpəti/", Senses: []core.Sense{{Meaning: "意外发现美好事物的机缘"}}}},
		{ID: "take-care", Word: "take care", Kind: "phrase", SourceLanguage: "en", TargetLanguage: "简体中文", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "保重；当心"}}}},
	}
	a := vocabularyTestApplication(entries, "bank")
	tt := ui.NewTester(a.view, 1040, 704)
	save("01-light-desktop", tt)
	tt.SetDark(true)
	save("02-dark-desktop", tt)
	tt.SetDark(false)
	a.vocabDetail = false
	a.bump()
	tt.Frame()
	tt.Resize(640, 480)
	save("03-compact-list", tt)
	if err := tt.Click("词条：bank"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	save("04-compact-detail", tt)
	empty := vocabularyTestApplication(nil, "")
	save("05-empty", ui.NewTester(empty.view, 1040, 704))
	i18n.Set("en", "")
	defer i18n.Set("zh-CN", "")
	enApp := vocabularyTestApplication(entries, "bank")
	save("06-en-desktop", ui.NewTester(enApp.view, 1040, 704))
}
