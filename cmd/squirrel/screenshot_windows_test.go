//go:build windows

package main

import (
	"context"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
	"github.com/simiooo/squirrel_translate/internal/store"
)

func TestConfigRejectsDuplicateScreenshotShortcut(t *testing.T) {
	cfg := core.DefaultConfig()
	if err := cfg.Check(); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
	cfg.ScreenshotShortcut = ""
	if err := cfg.Check(); err != nil {
		t.Fatalf("blank screenshot shortcut should be allowed: %v", err)
	}
	cfg.ScreenshotShortcut = "ctrl+alt+t"
	if err := cfg.Check(); err == nil {
		t.Fatal("expected duplicate shortcut to be rejected")
	}
}

func TestScreenshotOverlayHintUsesCenteredSurfaceCard(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 960, 540))
	ov := &screenshotOverlay{bitmap: ui.NewBitmap(img), screenBounds: core.Rect{Width: 960, Height: 540}}
	tt := ui.NewTester(ov.view, 960, 540)
	hint, ok := tt.Find("截图提示")
	if !ok {
		t.Fatal("screenshot hint missing")
	}
	if center := hint.X + hint.W/2; center < 479 || center > 481 {
		t.Fatalf("screenshot hint is not centered: %+v", hint)
	}
	if hint.Y < 15.9 || hint.Y > 16.1 || hint.H < 31.9 || hint.H > 32.1 {
		t.Fatalf("screenshot hint does not use shared card spacing: %+v", hint)
	}
}

func TestScreenshotPopupWidthGrowsForLongContent(t *testing.T) {
	work := core.Rect{Width: 1920, Height: 1080}
	narrow, _, _, _ := screenshotPopupSize(work, 1, core.Rect{Width: 300, Height: 80})
	if narrow < screenshotPopupWidthMin {
		t.Fatalf("popup width %d is narrower than the minimum %d", narrow, screenshotPopupWidthMin)
	}
	wide, _, _, _ := screenshotPopupSize(work, 1, core.Rect{Width: 900, Height: 200})
	if wide != screenshotPopupWidthMax {
		t.Fatalf("wide popup width = %d, want %d", wide, screenshotPopupWidthMax)
	}
	small, _, _, _ := screenshotPopupSize(core.Rect{Width: 500, Height: 600}, 1, core.Rect{Width: 900, Height: 200})
	if small > int(500*0.92) {
		t.Fatalf("popup width %d exceeds the work area", small)
	}
}

func TestScreenshotResultKeepsCompactControlsAboveText(t *testing.T) {
	s := &screenshotResult{
		text:   "第一段截图译文，用于验证固定紧凑操作栏与文本选择互不干扰。",
		done:   true,
		cancel: func() {},
	}
	tt := ui.NewTester(s.view, 420, 240)

	textBefore, ok := tt.Find("第一段截图译文，用于验证固定紧凑操作栏与文本选择互不干扰。")
	if !ok {
		t.Fatal("translation text not rendered")
	}
	var controls [3]ui.Rect
	for i, label := range []string{"复制", "置顶", "关闭"} {
		r, found := tt.Find(label)
		if !found {
			t.Fatalf("fixed control %q missing", label)
		}
		if r.W > screenshotActionSize || r.H > screenshotActionSize {
			t.Fatalf("control %q was not compact: %+v", label, r)
		}
		if r.Y < uiSpacing.Translation.HeaderTop || r.Y+r.H > textBefore.Y {
			t.Fatalf("control %q overlaps text: %+v text=%+v", label, r, textBefore)
		}
		if label == "关闭" {
			if r.X+r.W > 420-uiSpacing.Translation.InsetX+0.5 {
				t.Fatalf("close left the top-right corner: %+v", r)
			}
		} else if r.X < uiSpacing.Translation.InsetX-0.5 {
			t.Fatalf("control %q left the top-left action group: %+v", label, r)
		}
		controls[i] = r
		if s.allowWindowDrag(r.X+r.W/2, r.Y+r.H/2) {
			t.Fatalf("allowWindowDrag returned true over control %q", label)
		}
	}
	if screenshotActionSize != uiSpacing.Controls.IconButtonSize {
		t.Fatalf("screenshot actions use %d, workspace uses %g", screenshotActionSize, uiSpacing.Controls.IconButtonSize)
	}
	if controls[1].X-controls[0].X-controls[0].W != uiSpacing.Translation.HeaderGap {
		t.Fatalf("screenshot action gap is inconsistent: %+v", controls)
	}
	if !(controls[0].X < controls[1].X && controls[1].X < controls[2].X) {
		t.Fatalf("expected left action group and right Close, got %+v", controls)
	}
	if _, found := tt.Find("加入词汇表"); found {
		t.Fatal("sentence screenshot should not expose vocabulary collection")
	}

	// Hovering must not reveal, hide, or move the fixed action bar.
	tt.MoveTo(ui.Point{X: 120, Y: 120})
	textAfter, ok := tt.Find("第一段截图译文，用于验证固定紧凑操作栏与文本选择互不干扰。")
	if !ok || textAfter != textBefore {
		t.Fatalf("hover shifted body text: before=%+v after=%+v", textBefore, textAfter)
	}
	if path := os.Getenv("SQUIRREL_SCREENSHOT_UI_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	// Body area remains eligible for long-press dragging.
	if !s.allowWindowDrag(textAfter.X+20, textAfter.Y+10) {
		t.Fatal("allowWindowDrag returned false over body text")
	}
	// Right scrollbar track stays excluded from long-press dragging.
	if s.allowWindowDrag(414, 120) {
		t.Fatal("allowWindowDrag returned true over scrollbar strip")
	}

	// Copy control copies full text to clipboard.
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != s.text {
		t.Fatalf("copy button copied %q, want %q", tt.Clipboard(), s.text)
	}

	// Pin control toggles pinned state.
	if err := tt.Click("置顶"); err != nil {
		t.Fatal(err)
	}
	if !s.pinned {
		t.Fatal("pin button did not toggle pinned state")
	}

	// Close control releases resources and marks session closed.
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if !s.closed || s.text != "" {
		t.Fatalf("close button did not release session: closed=%v text=%q", s.closed, s.text)
	}
}

func TestScreenshotResultTextSelectionWorksAndCopiesSelectedText(t *testing.T) {
	s := &screenshotResult{
		text:   "Alpha Beta Gamma",
		done:   true,
		cancel: func() {},
	}
	tt := ui.NewTester(s.view, 420, 220)
	r, ok := tt.Find("Alpha Beta Gamma")
	if !ok {
		t.Fatal("text not found")
	}
	// Quick drag across text selects it natively without being blocked.
	tt.Press(ui.Point{X: r.X + 2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got == "" {
		t.Fatal("dragging across screenshot translation text did not select text")
	}
}

func TestScreenshotResultRendersDictionaryAndCopiesDetails(t *testing.T) {
	s := &screenshotResult{done: true, cancel: func() {}}
	s.applyEvent(llm.Event{Kind: "dictionary", Dictionary: &core.Dictionary{
		Word:           "take into account",
		Lemma:          "take into account",
		SourceLanguage: "en",
		Pronunciation:  "/ˌteɪk ˈɪn.tə əˈkaʊnt/",
		Senses: []core.Sense{{
			PartOfSpeech: "短语",
			Meaning:      "考虑到",
			Usage:        "用于说明在做决定时考虑某因素",
			Examples:     []core.Example{{Text: "We take costs into account.", Translation: "我们考虑了成本。"}},
		}},
		Collocations: []string{"take something into account"},
	}})
	tt := ui.NewTester(s.view, 420, 360)
	for _, text := range []string{"take into account", "/ˌteɪk ˈɪn.tə əˈkaʊnt/", "短语", "考虑到", "用于说明在做决定时考虑某因素", "We take costs into account.", "我们考虑了成本。", "搭配：take something into account"} {
		if _, found := tt.Find(text); !found {
			t.Fatalf("dictionary detail %q was not rendered", text)
		}
	}
	tt.MoveTo(ui.Point{X: 120, Y: 120})
	if save, found := tt.Find("加入词汇表"); !found {
		t.Fatal("dictionary screenshot did not expose vocabulary collection")
	} else if save.W > screenshotActionSize || save.H > screenshotActionSize {
		t.Fatalf("dictionary save control was not compact: %+v", save)
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != dictionaryCopyText(s.dictionary) || !strings.Contains(got, "考虑到") {
		t.Fatalf("copy did not include dictionary details: %q", got)
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if !s.closed || s.dictionary != nil {
		t.Fatalf("close did not release dictionary state: closed=%v dictionary=%+v", s.closed, s.dictionary)
	}
}

func TestScreenshotResultCollectionPersistsWordAndPhraseAndReportsState(t *testing.T) {
	for _, word := range []string{"bank", "take care"} {
		t.Run(word, func(t *testing.T) {
			db, err := store.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			cfg := core.DefaultConfig()
			a := &application{cfg: cfg, store: db, sessions: map[uint64]*translation{}, imageSessions: map[uint64]*screenshotResult{}}
			s := &screenshotResult{
				app:          a,
				id:           1,
				done:         true,
				targetChoice: "自动",
				selection:    core.Selection{Source: "截图翻译"},
				dictionary: &core.Dictionary{
					Word:           word,
					Lemma:          word,
					SourceLanguage: "en",
					Senses:         []core.Sense{{PartOfSpeech: "n.", Meaning: "测试释义"}},
				},
			}
			a.imageSessions[s.id] = s
			tt := ui.NewTester(s.view, 420, 360)
			tt.MoveTo(ui.Point{X: 120, Y: 120})
			if label, _ := s.collectionLabel(); label != "收藏" {
				t.Fatalf("initial collection state = %q", label)
			}
			if err := tt.Click("加入词汇表"); err != nil {
				t.Fatal(err)
			}
			if s.notice != "已加入词汇表" {
				t.Fatalf("save click did not succeed: %s", s.notice)
			}
			entries, err := db.List()
			if err != nil || len(entries) != 1 {
				t.Fatalf("screenshot entry was not persisted: %+v %v", entries, err)
			}
			wantKind := "phrase"
			if core.Classify(word) == "word" {
				wantKind = "word"
			}
			if entries[0].Kind != wantKind || entries[0].Source != "截图翻译" || entries[0].TargetLanguage != core.Target(word, "自动", cfg) {
				t.Fatalf("saved screenshot metadata is wrong: %+v", entries[0])
			}
			if label, _ := s.collectionLabel(); label != "已收藏" {
				t.Fatalf("saved collection state = %q", label)
			}
			if err := tt.Click("加入词汇表"); err != nil {
				t.Fatal(err)
			}
			entries, err = db.List()
			if err != nil || len(entries) != 1 || s.notice != "词汇表中的释义已更新" {
				t.Fatalf("second save duplicated or lost the entry: %+v %v %s", entries, err, s.notice)
			}
		})
	}
}

func TestScreenshotResultCollectionGuardsIncompleteGeneration(t *testing.T) {
	db, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &screenshotResult{
		app:        &application{cfg: core.DefaultConfig(), store: db},
		done:       false,
		dictionary: &core.Dictionary{Word: "bank", Lemma: "bank", SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "n.", Meaning: "银行"}}},
	}
	s.saveWord()
	if label, _ := s.collectionLabel(); label != "生成中" {
		t.Fatalf("incomplete collection state = %q", label)
	}
	if entries, _ := db.List(); len(entries) != 0 {
		t.Fatal("incomplete screenshot dictionary was saved")
	}
	s.done = true
	s.saveFailed = true
	if label, _ := s.collectionLabel(); label != "重试收藏" {
		t.Fatalf("failed collection state = %q", label)
	}
}

func TestScreenshotOverlayEscAndRightClickCancelAndRelease(t *testing.T) {
	for _, method := range []string{"esc", "right-click"} {
		t.Run(method, func(t *testing.T) {
			a := &application{cfg: core.DefaultConfig(), imageSessions: map[uint64]*screenshotResult{}}
			img := image.NewRGBA(image.Rect(0, 0, 200, 120))
			ov := &screenshotOverlay{
				app:          a,
				raw:          img,
				bitmap:       ui.NewBitmap(img),
				screenBounds: core.Rect{Width: 200, Height: 120},
			}
			a.screenshot = ov
			tt := ui.NewTester(ov.view, 200, 120)
			if method == "esc" {
				tt.Key(0, ui.KeyEscape)
			} else {
				tt.RightClickAt(ui.Point{X: 50, Y: 50})
			}
			if !ov.closed || ov.raw != nil || ov.bitmap != nil || a.screenshot != nil {
				t.Fatalf("%s did not close and release overlay memory", method)
			}
		})
	}
}

func TestScreenshotLifecycleReleasesBuffersAndHandlesRepeatedCycles(t *testing.T) {
	a := &application{
		cfg:           core.DefaultConfig(),
		sessions:      map[uint64]*translation{},
		imageSessions: map[uint64]*screenshotResult{},
		stop:          make(chan struct{}),
	}

	for i := uint64(1); i <= 50; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 64, 64))
		unsubCount := 0
		ov := &screenshotOverlay{
			app:    a,
			raw:    img,
			bitmap: ui.NewBitmap(img),
			unsub:  []func(){func() { unsubCount++ }},
		}
		a.screenshot = ov
		ov.close()
		ov.close() // Idempotent.
		if !ov.closed || ov.raw != nil || ov.bitmap != nil || a.screenshot != nil || unsubCount != 1 {
			t.Fatalf("overlay cycle %d leaked state", i)
		}

		ctx, cancel := context.WithCancel(context.Background())
		resUnsub := 0
		s := &screenshotResult{
			app:        a,
			id:         i,
			selection:  core.Selection{ImagePNG: make([]byte, 4096)},
			text:       "translated output",
			dictionary: &core.Dictionary{Word: "bank"},
			reasoning:  "thinking",
			cancel:     cancel,
			unsub:      []func(){func() { resUnsub++ }},
		}
		a.imageSessions[i] = s
		s.close()
		s.close() // Idempotent.
		if !s.closed || ctx.Err() == nil || s.selection.ImagePNG != nil || s.text != "" || s.dictionary != nil || s.reasoning != "" || resUnsub != 1 {
			t.Fatalf("result cycle %d leaked state", i)
		}
	}
	if len(a.imageSessions) != 0 {
		t.Fatalf("expected 0 lingering imageSessions, got %d", len(a.imageSessions))
	}
}

func TestScreenshotResultAfterThinkingStartsAtTop(t *testing.T) {
	s := &screenshotResult{cancel: func() {}, sourceText: "source text", sourceComplete: true,
		md: markdown.Options{ShareSelection: true, Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}}}
	tt := ui.NewTester(s.view, 360, 180)
	s.applyEvent(llm.Event{Kind: "reasoning", Text: "先判断原文的含义。\n结合上下文，保留原句的语气与表达。"})
	tt.Frame()
	tt.Advance(thoughtFade)
	tt.Frame()
	if _, ok := tt.Find("最新思考"); !ok {
		t.Fatal("reasoning preview was not rendered")
	}
	s.applyEvent(llm.Event{Kind: "answer_start"})
	tt.Frame()
	s.applyEvent(llm.Event{Kind: "text", Text: "首段译文开头。\n\n" + strings.Repeat("这是一段需要滚动阅读的译文。\n\n", 20) + "末段。"})
	tt.Frame()
	tt.Advance(thoughtFade)
	tt.Frame()
	first, ok := tt.Find("首段译文开头。")
	if !ok || first.W <= 0 || first.H <= 0 || first.Y < 0 {
		t.Fatalf("result was displaced after thinking: %+v (found=%v)", first, ok)
	}
	if s.atEnd() {
		t.Fatal("result list stayed scrolled to the end after thinking")
	}
}

func TestScreenshotResultRendersLongTextLineBreaks(t *testing.T) {
	s := &screenshotResult{done: true, cancel: func() {},
		text: "第一行译文\n第二行译文\n第三行译文",
		md:   markdown.Options{ShareSelection: true, Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}}}
	tt := ui.NewTester(s.view, 360, 200)
	r, ok := tt.Find("第一行译文\n第二行译文\n第三行译文")
	rowH := metric("Type/Reading") * uiSpacing.Translation.BodyLineHeight
	if !ok || r.H <= 2.5*rowH {
		t.Fatalf("single newlines were collapsed instead of rendered as lines: %+v (found=%v)", r, ok)
	}
}
