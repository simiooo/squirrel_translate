//go:build windows

package main

import (
	"bytes"
	"image"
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
	before := cloneRGBA(tt.Image())
	tt.Move(token.X+token.W/2, token.Y+token.H/2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	after := tt.Image()
	if bytes.Equal(before.Pix, after.Pix) {
		t.Fatal("hovering a source word did not change its visual state")
	}
}

func TestBigBangCardConsumesEscapeBeforeScreenshotWindow(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "The quick brown fox.",
		sourceComplete: true,
		text:           "敏捷的棕色狐狸。",
		done:           true,
		targetChoice:   "自动",
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 420)
	if err := tt.Click("quick"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !s.sourceHover.open {
		t.Fatal("lookup card did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if s.sourceHover.open {
		t.Fatal("Escape did not close the lookup card")
	}
	if s.closed {
		t.Fatal("closing the lookup card also closed the screenshot window")
	}
}

func cloneRGBA(source *image.RGBA) *image.RGBA {
	cloned := image.NewRGBA(source.Rect)
	copy(cloned.Pix, source.Pix)
	return cloned
}

func TestScreenshotSourceWordOpensContextualLookupCard(t *testing.T) {
	s := &screenshotResult{
		sourceText:     "The quick brown fox.",
		sourceComplete: true,
		text:           "敏捷的棕色狐狸。",
		done:           true,
		targetChoice:   "自动",
		cancel:         func() {},
	}
	tt := ui.NewTester(s.view, 560, 420)
	if _, ok := tt.Find("原文"); !ok {
		t.Fatal("screenshot source area was not rendered")
	}
	token, ok := tt.Find("quick")
	if !ok {
		t.Fatal("source words are not independently hoverable")
	}
	tt.Move(token.X+token.W/2, token.Y+token.H/2)
	if tt.Cursor() != ui.CursorPointer {
		t.Fatalf("pointer over a source word is %v, want pointer", tt.Cursor())
	}
	if err := tt.Click("quick"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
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
		t.Fatal("the flat lookup card did not render its definition")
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
	if _, ok := tt.Find("原文"); !ok {
		t.Fatal("input translation did not render its source area")
	}
	if err := tt.Click("Hello"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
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
