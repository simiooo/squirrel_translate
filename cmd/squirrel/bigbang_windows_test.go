//go:build windows

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
	"github.com/simiooo/squirrel_translate/internal/store"
)

func TestScreenshotSourceEventsFeedOriginalArea(t *testing.T) {
	s := &screenshotResult{cancel: func() {}}
	s.applyEvent(llm.Event{Kind: "source", Text: "Hello world."})
	s.applyEvent(llm.Event{Kind: "source_end"})
	if s.sourceText != "Hello world." || !s.sourceComplete {
		t.Fatalf("source stream was not recorded for the original area: %q complete=%v", s.sourceText, s.sourceComplete)
	}
}

func TestSourceWordHoverChangesItsAppearance(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "Hover this word.",
		sourceComplete: true,
		text:           "悬停这个词。",
		done:           true,
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 300)
	token, ok := tt.Find("Hover")
	if !ok {
		t.Fatal("source word not found")
	}
	beforeBounds := token
	background := dominantColor(tt.Image(), token)
	before := cloneRGBA(tt.Image())
	tt.Move(token.X+token.W/2, token.Y+token.H/2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	after := tt.Image()
	if bytes.Equal(before.Pix, after.Pix) {
		t.Fatal("hovering a source word did not change its visual state")
	}
	hovered, ok := tt.Find("Hover")
	if !ok || hovered != beforeBounds {
		t.Fatalf("hover changed source geometry: before=%+v after=%+v", beforeBounds, hovered)
	}
	if kept := countColor(after, hovered, background); kept < int(hovered.W*hovered.H)/4 {
		t.Fatal("hover painted the source word background instead of changing only its text")
	}
}

func dominantColor(img *image.RGBA, r ui.Rect) color.RGBA {
	counts := map[color.RGBA]int{}
	best, bestCount := color.RGBA{}, 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if !image.Pt(x, y).In(img.Bounds()) {
				continue
			}
			c := img.RGBAAt(x, y)
			counts[c]++
			if counts[c] > bestCount {
				best, bestCount = c, counts[c]
			}
		}
	}
	return best
}

func countColor(img *image.RGBA, r ui.Rect, target color.RGBA) int {
	count := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if image.Pt(x, y).In(img.Bounds()) && img.RGBAAt(x, y) == target {
				count++
			}
		}
	}
	return count
}

func clickSourceWord(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(sourceLookupDebounce + 20*time.Millisecond)
	tt.Frame()
}

func TestBigBangPaneConsumesEscapeBeforeScreenshotWindow(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "The quick brown fox.",
		sourceComplete: true,
		text:           "敏捷的棕色狐狸。",
		done:           true,
		targetChoice:   "自动",
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 420)
	clickSourceWord(t, tt, "quick")
	if !s.sourceHover.open {
		t.Fatal("lookup pane did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if s.sourceHover.open {
		t.Fatal("Escape did not close the lookup pane")
	}
	if s.closed {
		t.Fatal("closing the lookup pane also closed the screenshot window")
	}
}

func cloneRGBA(source *image.RGBA) *image.RGBA {
	cloned := image.NewRGBA(source.Rect)
	copy(cloned.Pix, source.Pix)
	return cloned
}

func TestScreenshotSourceWordOpensContextualLookupPane(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "The quick brown fox.",
		sourceComplete: true,
		text:           "敏捷的棕色狐狸。",
		done:           true,
		targetChoice:   "自动",
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 420)
	if _, ok := tt.Find(tr("原文")); ok {
		t.Fatal("source area still shows the 原文 label")
	}
	token, ok := tt.Find("quick")
	if !ok {
		t.Fatal("source words are not independently hoverable")
	}
	tt.Move(token.X+token.W/2, token.Y+token.H/2)
	if tt.Cursor() != ui.CursorPointer {
		t.Fatalf("pointer over a source word is %v, want pointer", tt.Cursor())
	}
	clickSourceWord(t, tt, "quick")
	l := &s.sourceHover.lookup
	if !s.sourceHover.open || l.selection.Text != "quick" {
		t.Fatalf("clicking a source word did not open its lookup: open=%v selection=%q", s.sourceHover.open, l.selection.Text)
	}
	if !strings.Contains(l.selection.Context, "The quick brown fox.") ||
		!strings.Contains(l.selection.Context, "敏捷的棕色狐狸。") {
		t.Fatalf("second-level lookup lost the previous context: %q", l.selection.Context)
	}
	if l.target != "简体中文" {
		t.Fatalf("second-level lookup target = %q, want the parent target", l.target)
	}
	l.dictionary = &core.Dictionary{
		Word:           "quick",
		Lemma:          "quick",
		SourceLanguage: "en",
		Senses:         []core.Sense{{PartOfSpeech: "adj.", Meaning: "快的"}},
	}
	tt.Frame()
	if _, ok := tt.Find("快的"); !ok {
		t.Fatal("the lookup pane did not render its definition")
	}
}

func TestSourceWordClickMultiSelectsWithDebounce(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "one two three",
		sourceComplete: true,
		text:           "译文",
		done:           true,
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 300)
	if err := tt.Click("one"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.sourceHover.open {
		t.Fatal("single click opened lookup before the selection debounce")
	}
	if !s.sourceHover.selected[0] {
		t.Fatal("single click did not select the source word immediately")
	}
	tt.Advance(sourceLookupDebounce / 2)
	tt.Frame()
	if s.sourceHover.open {
		t.Fatal("lookup opened before the full selection debounce")
	}
	tt.Advance(sourceLookupDebounce/2 + 20*time.Millisecond)
	tt.Frame()
	if !s.sourceHover.open || s.sourceHover.lookup.selection.Text != "one" {
		t.Fatalf("clicked word did not open after debounce: open=%v selection=%q",
			s.sourceHover.open, s.sourceHover.lookup.selection.Text)
	}
	clickSourceWord(t, tt, "two")
	if s.sourceHover.lookup.selection.Text != "one two" {
		t.Fatalf("second click did not extend the lookup phrase: %q", s.sourceHover.lookup.selection.Text)
	}
	clickSourceWord(t, tt, "one")
	if s.sourceHover.lookup.selection.Text != "two" {
		t.Fatalf("deselecting a word did not update the lookup phrase: %q", s.sourceHover.lookup.selection.Text)
	}
	clickSourceWord(t, tt, "two")
	if s.sourceHover.open {
		t.Fatal("deselecting all source words left the lookup pane open")
	}
}

func TestSourceWordLongPressDragSelectsRangeWithDebounce(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "one two three four",
		sourceComplete: true,
		text:           "译文",
		done:           true,
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 300)
	one, ok := tt.Find("one")
	if !ok {
		t.Fatal("first source word not found")
	}
	three, ok := tt.Find("three")
	if !ok {
		t.Fatal("last drag source word not found")
	}
	tt.Press(one.X+one.W/2, one.Y+one.H/2)
	tt.Frame()
	if s.sourceHover.open {
		t.Fatal("pressing a source word opened lookup before the long press")
	}
	tt.Advance(sourceLongPressDelay + 20*time.Millisecond)
	tt.Frame()
	if !s.sourceHover.longPressed || !s.sourceHover.dragging {
		t.Fatal("holding a source word did not start long-press drag selection")
	}
	if s.sourceHover.open {
		t.Fatal("long-press drag opened lookup before the pointer was released")
	}
	tt.Move(three.X+three.W/2, three.Y+three.H/2)
	tt.Frame()
	tt.Release(three.X+three.W/2, three.Y+three.H/2)
	tt.Frame()
	if s.sourceHover.open {
		t.Fatal("long-press drag started lookup before the selection debounce")
	}
	text, _, _, ok := s.sourceHover.sourceSelection()
	if !ok || text != "one two three" {
		t.Fatalf("long-press drag selected %q, want one two three", text)
	}
	tt.Advance(sourceLookupDebounce + 20*time.Millisecond)
	tt.Frame()
	if !s.sourceHover.open || s.sourceHover.lookup.selection.Text != "one two three" {
		t.Fatalf("long-press drag lookup did not settle: open=%v selection=%q",
			s.sourceHover.open, s.sourceHover.lookup.selection.Text)
	}
}

func TestSourceSelectionUnderlineBridgesAdjacentWords(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "one two three",
		sourceComplete: true,
		text:           "译文",
		done:           true,
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 420, 260)
	tt.Frame()
	darkGapPixels := func() int {
		one, ok := tt.Find("one")
		if !ok {
			t.Fatal("first source word not found")
		}
		two, ok := tt.Find("two")
		if !ok {
			t.Fatal("second source word not found")
		}
		gap := image.Rect(int(one.X+one.W)+1, int(one.Y), int(two.X)-1, int(one.Y+one.H))
		img := tt.Image()
		dark := 0
		for y := gap.Min.Y; y < gap.Max.Y; y++ {
			for x := gap.Min.X; x < gap.Max.X; x++ {
				c := img.RGBAAt(x, y)
				if int(c.R)+int(c.G)+int(c.B) < 600 {
					dark++
				}
			}
		}
		return dark
	}
	if got := darkGapPixels(); got != 0 {
		t.Fatalf("unselected word gap already contains ink: %d", got)
	}
	if err := tt.Click("one"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("two"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := darkGapPixels(); got == 0 {
		t.Fatal("multi-word selection underline does not bridge the space between words")
	}
}

func TestSourceTightSentenceBoundaryKeepsWordsSelectable(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "artificial.This is fine.",
		sourceComplete: true,
		text:           "译文",
		done:           true,
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 300)
	clickSourceWord(t, tt, "artificial")
	if got := s.sourceHover.lookup.selection.Text; got != "artificial" {
		t.Fatalf("clicking the word before a tight period selected %q", got)
	}
	clickSourceWord(t, tt, "This")
	if got := s.sourceHover.lookup.selection.Text; got != "artificial This" {
		t.Fatalf("word after a tight period could not be added to the selection: %q", got)
	}
}

func TestLookupPaneDocksRightAndStacksBelow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		width  int
		height int
		wide   bool
	}{
		{name: "wide", width: 640, height: 480, wide: true},
		{name: "narrow", width: 420, height: 560},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &screenshotResult{
				sourceText:     "The quick brown fox.",
				sourceComplete: true,
				text:           "敏捷的棕色狐狸。",
				done:           true,
				targetChoice:   "自动",
				cancel:         func() {},
			}
			tt := ui.NewTester(s.view, tc.width, tc.height)
			clickSourceWord(t, tt, "quick")
			setLookupDefinition(&s.sourceHover.lookup)
			tt.Frame()
			assertLookupPaneGeometry(t, tt, &s.sourceHover, tc.width, tc.height, tc.wide, "敏捷的棕色狐狸。", "quick")
			writeLookupPreview(t, tt, "lookup-"+tc.name)
			if err := tt.Click("关闭查词"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if s.sourceHover.open || s.sourceHover.lookup.active {
				t.Fatal("lookup pane close control did not close the pane")
			}
			if s.closed {
				t.Fatal("closing the lookup pane closed the screenshot window")
			}
		})
	}
}

func TestNarrowLookupPaneStaysVisibleWithLongTranslation(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "The quick brown fox.",
		sourceComplete: true,
		text:           strings.Repeat("这是一段用于占满剩余高度的长译文。", 40),
		done:           true,
		targetChoice:   "自动",
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 420, 560)
	clickSourceWord(t, tt, "quick")
	setLookupDefinition(&s.sourceHover.lookup)
	tt.Frame()
	title, ok := tt.Find("查词")
	if !ok || title.Y < 0 || title.Y+title.H > 560 {
		t.Fatalf("lookup pane left the window with a long translation: title=%+v", title)
	}
	closeButton, ok := tt.Find("关闭查词")
	if !ok || closeButton.Y < 0 || closeButton.Y+closeButton.H > 560 {
		t.Fatalf("lookup close control left the window with a long translation: %+v", closeButton)
	}
	if _, ok := tt.Find("快的"); !ok {
		t.Fatal("lookup definition was pushed out by a long translation")
	}
	writeLookupPreview(t, tt, "lookup-narrow-long")
}

func TestTranslationLookupPaneUsesSameResponsiveLayout(t *testing.T) {
	for _, tc := range []struct {
		name   string
		width  int
		height int
		wide   bool
	}{
		{name: "wide", width: 640, height: 460, wide: true},
		{name: "narrow", width: 420, height: 540},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &translation{
				mode:          "sentence",
				modeChoice:    "自动",
				targetChoice:  "自动",
				target:        "简体中文",
				selection:     core.Selection{Text: "Hello world.", Locale: "zh-CN"},
				text:          "你好，世界。",
				done:          true,
				answerStarted: true,
				cancel:        func() {},
			}
			tt := ui.NewTester(s.view, tc.width, tc.height)
			clickSourceWord(t, tt, "Hello")
			setLookupDefinition(&s.sourceHover.lookup)
			tt.Frame()
			assertLookupPaneGeometry(t, tt, &s.sourceHover, tc.width, tc.height, tc.wide, "你好，世界。", "Hello")
			writeLookupPreview(t, tt, "lookup-translation-"+tc.name)
			if err := tt.Click("关闭查词"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if s.sourceHover.open || s.sourceHover.lookup.active {
				t.Fatal("lookup pane close control did not close the pane")
			}
		})
	}
}

func setLookupDefinition(l *wordLookup) {
	l.done = true
	l.dictionary = &core.Dictionary{
		Word:           "quick",
		Lemma:          "quick",
		SourceLanguage: "en",
		Senses:         []core.Sense{{PartOfSpeech: "adj.", Meaning: "快的"}},
	}
}

func assertLookupPaneGeometry(t *testing.T, tt *ui.Tester, source *sourceState, width, height int, wide bool, bodyText, sourceWord string) {
	t.Helper()
	if !source.open {
		t.Fatal("lookup pane did not open")
	}
	if _, ok := tt.Find(tr("原文")); ok {
		t.Fatal("source area still shows the 原文 label")
	}
	sourceLine, ok := tt.Find(sourceWord)
	if !ok {
		t.Fatal("source area was not rendered")
	}
	title, ok := tt.Find("查词")
	if !ok {
		t.Fatal("lookup pane title was not rendered")
	}
	closeButton, ok := tt.Find("关闭查词")
	if !ok {
		t.Fatal("lookup pane close control was not rendered")
	}
	definition, ok := tt.Find("快的")
	if !ok {
		t.Fatal("lookup pane definition was not rendered")
	}
	body, ok := tt.Find(bodyText)
	if !ok {
		t.Fatal("primary translation was not rendered")
	}
	if title.X < 0 || title.Y < 0 || title.X+title.W > float32(width) || title.Y+title.H > float32(height) {
		t.Fatalf("lookup pane title left the window: %+v", title)
	}
	if closeButton.X < 0 || closeButton.Y < 0 || closeButton.X+closeButton.W > float32(width) || closeButton.Y+closeButton.H > float32(height) {
		t.Fatalf("lookup pane close control left the window: %+v", closeButton)
	}
	if wide {
		if title.X <= float32(width)/2 {
			t.Fatalf("wide lookup pane is not docked on the right: %+v", title)
		}
		if definition.X < title.X || body.X+body.W > title.X {
			t.Fatalf("wide lookup pane overlaps primary content: title=%+v body=%+v definition=%+v", title, body, definition)
		}
	} else {
		if title.X > float32(width)/2 {
			t.Fatalf("narrow lookup pane did not span the column: %+v", title)
		}
		if title.Y <= sourceLine.Y+sourceLine.H {
			t.Fatalf("narrow lookup pane stayed beside the source: title=%+v source=%+v", title, sourceLine)
		}
		if title.Y <= body.Y+body.H {
			t.Fatalf("narrow lookup pane did not move below the primary content: title=%+v body=%+v", title, body)
		}
		if gap := title.Y - (body.Y + body.H); gap > 96 {
			t.Fatalf("narrow lookup pane left a large blank gap below the primary content: gap=%g title=%+v body=%+v", gap, title, body)
		}
	}
}

func writeLookupPreview(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("SQUIRREL_UI_PREVIEW_DIR")
	if dir == "" {
		return
	}
	path := filepath.Join(dir, name+".png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestInputTranslationSourceHoverUsesPreviousContext(t *testing.T) {
	s := &translation{
		mode:          "sentence",
		modeChoice:    "自动",
		targetChoice:  "自动",
		target:        "简体中文",
		selection:     core.Selection{Text: "Hello world.", Locale: "zh-CN"},
		text:          "你好，世界。",
		done:          true,
		answerStarted: true,
		cancel:        func() {},
	}
	tt := ui.NewTester(s.view, 560, 500)
	if _, ok := tt.Find(tr("原文")); ok {
		t.Fatal("input translation still shows the 原文 label")
	}
	clickSourceWord(t, tt, "Hello")
	l := &s.sourceHover.lookup
	if !s.sourceHover.open || l.selection.Text != "Hello" {
		t.Fatalf("clicking the source word in input translation did not open lookup: open=%v selection=%q", s.sourceHover.open, l.selection.Text)
	}
	if !strings.Contains(l.selection.Context, "Hello world.") || !strings.Contains(l.selection.Context, "你好，世界。") {
		t.Fatalf("input lookup context is missing previous text: %q", l.selection.Context)
	}
	if l.target != "简体中文" {
		t.Fatalf("input lookup target = %q", l.target)
	}
}

func TestInputTranslationSourceRendersMarkdownAndKeepsLookup(t *testing.T) {
	s := &translation{
		mode:          "sentence",
		modeChoice:    "自动",
		targetChoice:  "自动",
		target:        "简体中文",
		selection:     core.Selection{Text: "## Source heading\n\n- **bold** item", Locale: "zh-CN"},
		text:          "译文",
		done:          true,
		answerStarted: true,
		cancel:        func() {},
	}
	tt := ui.NewTester(s.view, 560, 500)
	if tt.HasText(tr("悬停查词")) {
		t.Fatal("source area still shows the lookup hint")
	}
	if tt.HasText("##") || tt.HasText("**") {
		t.Fatal("source Markdown syntax was rendered raw")
	}
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Source heading"); !ok {
		t.Fatal("source Markdown heading was not rendered as a heading")
	}
	clickSourceWord(t, tt, "bold")
	if !s.sourceHover.open || s.sourceHover.lookup.selection.Text != "bold" {
		t.Fatalf("lookup on a Markdown source word was lost: open=%v selection=%q",
			s.sourceHover.open, s.sourceHover.lookup.selection.Text)
	}
}

func TestLookupHeaderPlacesFavoriteButtonBesideTitle(t *testing.T) {
	db, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	l := &wordLookup{
		app:       &application{cfg: core.DefaultConfig(), store: db},
		done:      true,
		target:    "简体中文",
		source:    "截图翻译",
		selection: core.Selection{Context: "Source context"},
		dictionary: &core.Dictionary{
			Word:           "bank",
			Lemma:          "bank",
			SourceLanguage: "en",
			Senses:         []core.Sense{{PartOfSpeech: "n.", Meaning: "银行"}},
		},
	}
	tt := ui.NewTester(func(c *ui.Context) { l.view(c, 320, func() {}) }, 320, 420)
	title, ok := tt.Find(tr("查词"))
	if !ok {
		t.Fatal("lookup title missing")
	}
	favorite, ok := tt.Find(tr("加入词汇表"))
	if !ok {
		t.Fatal("lookup favorite button missing")
	}
	closeButton, ok := tt.Find(tr("关闭查词"))
	if !ok {
		t.Fatal("lookup close button missing")
	}
	copyButton, ok := tt.Find(tr("复制"))
	if !ok {
		t.Fatal("lookup copy button missing")
	}
	if favorite.X < title.X+title.W-0.5 {
		t.Fatalf("favorite button %+v is not to the right of the title %+v", favorite, title)
	}
	if favorite.Y >= title.Y+title.H || title.Y >= favorite.Y+favorite.H {
		t.Fatalf("favorite button %+v is not on the title row %+v", favorite, title)
	}
	if closeButton.X <= favorite.X {
		t.Fatalf("close button %+v is not to the right of the favorite button %+v", closeButton, favorite)
	}
	if diff := (closeButton.X + closeButton.W) - (copyButton.X + copyButton.W); diff < 0 || diff > 4.5 {
		t.Fatalf("copy button right edge %g is not optically aligned with close button right edge %g",
			copyButton.X+copyButton.W, closeButton.X+closeButton.W)
	}
}

func TestLookupCardSavesIntoVocabulary(t *testing.T) {
	db, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := &application{cfg: core.DefaultConfig(), store: db}
	l := &wordLookup{
		app:       a,
		done:      true,
		target:    "简体中文",
		source:    "截图翻译",
		selection: core.Selection{Context: "Source context"},
		dictionary: &core.Dictionary{
			Word:           "bank",
			Lemma:          "bank",
			SourceLanguage: "en",
			Senses:         []core.Sense{{PartOfSpeech: "n.", Meaning: "银行"}},
		},
	}
	l.save()
	if l.notice != tr("已加入词汇表") {
		t.Fatalf("lookup save notice = %q", l.notice)
	}
	entries, err := db.List()
	if err != nil || len(entries) != 1 || entries[0].Context != "Source context" {
		t.Fatalf("saved lookup entry = %+v, err=%v", entries, err)
	}
	if label, _ := l.collectionLabel(); label != tr("已收藏") {
		t.Fatalf("lookup collection label = %q", label)
	}
}

func TestLookupStreamsReasoningThenDefinitions(t *testing.T) {
	l := &wordLookup{
		active:    true,
		selection: core.Selection{Text: "quick"},
		cancel:    func() {},
		body:      ui.ListState{FollowEnd: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		l.view(c, 320, func() {})
	}, 320, 420)

	l.applyEvent(llm.Event{Kind: "reasoning", Text: "先判断原句的语境，再确定词义。"})
	tt.Frame()
	tt.Advance(thoughtFade)
	tt.Frame()
	if _, ok := tt.Find("思考中"); !ok {
		t.Fatal("streaming lookup reasoning status was not rendered")
	}
	if _, ok := tt.Find("最新思考"); !ok {
		t.Fatal("streaming lookup reasoning rows were not rendered")
	}
	writeLookupPreview(t, tt, "lookup-thinking")

	l.applyEvent(llm.Event{Kind: "reasoning", Text: "\n这里的含义需要结合整句判断。"})
	tt.Frame()
	if !strings.Contains(l.reasoning, "整句") {
		t.Fatalf("lookup lost a reasoning delta: %q", l.reasoning)
	}

	l.applyEvent(llm.Event{Kind: "answer_start"})
	tt.Frame()
	if l.reasoning != "" || !l.answerStarted {
		t.Fatal("answer start did not end lookup reasoning")
	}
	if _, ok := tt.Find("思考中"); ok {
		t.Fatal("lookup reasoning stayed visible after the answer started")
	}
	if _, ok := tt.Find("正在查词"); !ok {
		t.Fatal("lookup progress status disappeared before the first sense arrived")
	}

	l.applyEvent(llm.Event{Kind: "dictionary", Dictionary: &core.Dictionary{
		Word:           "quick",
		Lemma:          "quick",
		SourceLanguage: "en",
		Senses:         []core.Sense{{PartOfSpeech: "adj.", Meaning: "快的"}},
	}})
	tt.Frame()
	if _, ok := tt.Find("快的"); !ok {
		t.Fatal("first streamed lookup sense was not rendered")
	}
	if _, ok := tt.Find("正在查词"); !ok {
		t.Fatal("lookup progress status disappeared while streaming")
	}
	word, ok := tt.Find("quick")
	if !ok {
		t.Fatal("streamed lookup word was not rendered")
	}
	copyButton, ok := tt.Find("复制")
	if !ok {
		t.Fatal("lookup copy control was not rendered")
	}
	if copyButton.W > 24.5 || copyButton.H > 24.5 {
		t.Fatalf("lookup copy control is not compact: %+v", copyButton)
	}
	if copyButton.X <= word.X+word.W {
		t.Fatalf("lookup copy control is not on the right of the entry: word=%+v copy=%+v", word, copyButton)
	}
	writeLookupPreview(t, tt, "lookup-streaming")
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != dictionaryCopyText(l.dictionary) {
		t.Fatalf("lookup copy control copied %q, want %q", got, dictionaryCopyText(l.dictionary))
	}
	l.applyEvent(llm.Event{Kind: "dictionary", Dictionary: &core.Dictionary{
		Word:           "quick",
		Lemma:          "quick",
		SourceLanguage: "en",
		Senses: []core.Sense{
			{PartOfSpeech: "adj.", Meaning: "快的"},
			{PartOfSpeech: "adj.", Meaning: "迅速的"},
		},
	}})
	tt.Frame()
	if _, ok := tt.Find("迅速的"); !ok {
		t.Fatal("a later streamed lookup sense was not rendered")
	}
	l.applyEvent(llm.Event{Kind: "reasoning", Text: "late"})
	if l.reasoning != "" {
		t.Fatal("late reasoning reopened after the dictionary answer started")
	}
	l.done = true
	tt.Frame()
	if _, ok := tt.Find("正在查词"); ok {
		t.Fatal("lookup progress status remained after completion")
	}
}

func TestLookupPaneFollowsNewDefinitions(t *testing.T) {
	l := &wordLookup{
		active:    true,
		selection: core.Selection{Text: "quick"},
		cancel:    func() {},
		body:      ui.ListState{FollowEnd: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		l.view(c, 280, func() {})
	}, 280, 220)
	l.applyEvent(llm.Event{Kind: "dictionary", Dictionary: &core.Dictionary{
		Word:           "quick",
		SourceLanguage: "en",
		Senses:         []core.Sense{{PartOfSpeech: "adj.", Meaning: "快的"}},
	}})
	tt.Frame()
	var senses []core.Sense
	for i := 0; i < 3; i++ {
		sense := core.Sense{
			PartOfSpeech: "adj.",
			Meaning:      strings.Repeat("结合当前语境展开的较长释义，", 8),
			Usage:        strings.Repeat("用法说明", 10),
		}
		for j := 0; j < 3; j++ {
			sense.Examples = append(sense.Examples, core.Example{
				Text:        strings.Repeat("A long streamed example sentence. ", 3),
				Translation: strings.Repeat("一条较长的流式例句译文。", 3),
			})
		}
		senses = append(senses, sense)
	}
	l.applyEvent(llm.Event{Kind: "dictionary", Dictionary: &core.Dictionary{
		Word:           "quick",
		SourceLanguage: "en",
		Senses:         senses,
	}})
	tt.Frame()
	if !l.body.AtEnd() {
		t.Fatal("lookup pane did not follow newly streamed definitions")
	}
}

func lookupScratchDefinition() *core.Dictionary {
	return &core.Dictionary{
		Word:           "comprehensive",
		Lemma:          "comprehensive",
		SourceLanguage: "en",
		Pronunciation:  "/ˌkɒmprɪˈhensɪv/",
		Senses: []core.Sense{
			{PartOfSpeech: "adj.", Meaning: "包括所有或几乎所有的方面；全面的；综合的", Usage: "常用于描述计划、报告、研究或教育。"},
			{PartOfSpeech: "adj.", Meaning: "有理解力的；领悟力强的", Usage: "较正式用法。"},
			{PartOfSpeech: "adj.", Meaning: "广泛的；包罗万象的", Usage: "示例用法。"},
		},
		Collocations: []string{"comprehensive reform", "comprehensive coverage"},
	}
}

func TestStackedLookupPaneUsesRemainingHeightAndShowsDefinitionFromTop(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "The comprehensive plan covers every detail.",
		sourceComplete: true,
		text:           "综合方案涵盖每个细节。",
		done:           true,
		targetChoice:   "自动",
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 500, 500)
	clickSourceWord(t, tt, "comprehensive")
	s.sourceHover.lookup.dictionary = lookupScratchDefinition()
	s.sourceHover.lookup.done = true
	tt.Frame()
	word, ok := tt.Find("comprehensive")
	if !ok || word.H <= 0 || word.Y <= 0 || word.Y+word.H > 500 {
		t.Fatalf("definition head was pushed out of view: %+v (found=%v)", word, ok)
	}
	last, ok := tt.Find("搭配：comprehensive reform · comprehensive coverage")
	if !ok || last.H <= 0 || last.Y+last.H > 500 {
		t.Fatalf("stacked lookup pane did not use the remaining height: %+v (found=%v)", last, ok)
	}
}

func TestLookupPaneReturnsToTopWhenCompletedAfterFollowingEnd(t *testing.T) {
	l := &wordLookup{
		active:    true,
		selection: core.Selection{Text: "comprehensive"},
		cancel:    func() {},
		body:      ui.ListState{FollowEnd: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		l.view(c, 280, func() {})
	}, 280, 240)
	l.applyEvent(llm.Event{Kind: "dictionary", Dictionary: lookupScratchDefinition()})
	tt.Frame()
	if !l.body.AtEnd() {
		t.Fatal("streaming lookup did not follow the newest definitions")
	}
	l.done = true
	tt.Frame()
	word, ok := tt.Find("comprehensive")
	if !ok || word.H <= 0 || word.Y <= 0 || word.Y+word.H > 240 {
		t.Fatalf("completed lookup stayed scrolled past its head: %+v (found=%v)", word, ok)
	}
}

func TestLookupPaneAfterThinkingShowsDefinitionFromTop(t *testing.T) {
	l := &wordLookup{
		active:    true,
		selection: core.Selection{Text: "Bunny"},
		cancel:    func() {},
		body:      ui.ListState{FollowEnd: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		l.view(c, 280, func() {})
	}, 280, 260)
	l.applyEvent(llm.Event{Kind: "reasoning", Text: "先判断原文的含义。\n结合上下文，保留原句的语气与表达。"})
	tt.Frame()
	tt.Advance(thoughtFade)
	tt.Frame()
	if _, ok := tt.Find("最新思考"); !ok {
		t.Fatal("reasoning preview was not rendered")
	}
	// Thinking ends, the first complete definition and stream completion
	// arrive before the next frame, as they do when updates coalesce.
	l.applyEvent(llm.Event{Kind: "answer_start"})
	l.applyEvent(llm.Event{Kind: "dictionary", Dictionary: &core.Dictionary{
		Word:           "Bunny",
		Lemma:          "bunny",
		SourceLanguage: "en",
		Pronunciation:  "/ˈbʌni/",
		Senses:         []core.Sense{{PartOfSpeech: "noun · 当前语境", Meaning: "rabbit; bunny (diminutive of rabbit)"}},
	}})
	l.done = true
	tt.Frame()
	word, ok := tt.Find("Bunny")
	if !ok || word.W <= 0 || word.H <= 0 {
		t.Fatalf("definition started scrolled out of view after thinking: %+v (found=%v)", word, ok)
	}
	meaning, ok := tt.Find("rabbit; bunny (diminutive of rabbit)")
	if !ok || meaning.W <= 0 || meaning.H <= 0 || meaning.Y <= word.Y || meaning.Y+meaning.H > 260 {
		t.Fatalf("definition was displaced after thinking: word=%+v meaning=%+v (found=%v)", word, meaning, ok)
	}
}
