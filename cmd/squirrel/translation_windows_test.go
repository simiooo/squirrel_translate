//go:build windows

package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/llm"
	"github.com/simiooo/squirrel_translate/internal/store"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestTranslationActionsStayInsideSmallWindow(t *testing.T) {
	s := &translation{mode: "word", modeChoice: "单词 / 短语", targetChoice: "自动", target: "简体中文", done: true, demo: true, includeContext: true, selection: core.Selection{Text: "bank"}, dictionary: &core.Dictionary{Word: "bank", Lemma: "bank", SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "noun · 名词", Meaning: "银行；河岸", Examples: []core.Example{{Text: "I went to the bank.", Translation: "我去了银行。"}}}}}}
	tt := ui.NewTester(s.view, 520, 600)
	for _, size := range [][2]int{{520, 600}, {360, 260}} {
		tt.Resize(float32(size[0]), float32(size[1]))
		for _, label := range []string{"复制", "加入词汇表", "重新翻译", "目标语言", "置顶", "关闭"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			if r.X < 0 || r.Y < 0 || r.X+r.W > float32(size[0]) || r.Y+r.H > float32(size[1]) {
				t.Fatalf("%s overflowed %v: %+v", label, size, r)
			}
		}
	}
	tt.Resize(520, 600)
	if path := os.Getenv("SQUIRREL_UI_PREVIEW"); path != "" {
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = png.Encode(f, tt.Image()); e != nil {
			t.Fatal(e)
		}
	}
}

func TestThinkingEndsBeforeFirstCompleteDictionarySense(t *testing.T) {
	for _, event := range []llm.Event{{Kind: "answer_start"}, {Kind: "text", Text: "你好"}, {Kind: "dictionary", Dictionary: &core.Dictionary{Word: "bank"}}} {
		s := &translation{mode: "word", targetChoice: "自动", cancel: func() {}}
		s.applyEvent(llm.Event{Kind: "reasoning", Text: "第一行\n正在判断词义"})
		tt := ui.NewTester(s.view, 360, 260)
		if _, ok := tt.Find("最新思考"); !ok {
			t.Fatal("reasoning loading was not visible")
		}
		s.applyEvent(event)
		s.applyEvent(llm.Event{Kind: "reasoning", Text: "late delta"})
		tt.Frame()
		if _, ok := tt.Find("最新思考"); ok || s.reasoning != "" || !s.answerStarted {
			t.Fatalf("%s failed to end thinking permanently", event.Kind)
		}
	}
}

func TestLongTranslationKeepsActionsFixedAndPreservesReadingPosition(t *testing.T) {
	s := &translation{mode: "sentence", targetChoice: "自动", text: "首段译文开头。\n\n" + strings.Repeat("这是一段需要滚动阅读的译文。\n\n", 80) + "末段。", answerStarted: true,
		md: markdown.Options{ShareSelection: true, Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}}, cancel: func() {}}
	tt := ui.NewTester(s.view, 360, 260)
	before, ok := tt.Find("复制")
	if !ok || before.Y+before.H > 260 || s.atEnd() {
		t.Fatal("long result overflowed footer or did not start at the top")
	}
	first, ok := tt.Find("首段译文开头。")
	if !ok || first.W <= 0 || first.H <= 0 {
		t.Fatalf("result began above the visible area: %+v", first)
	}
	tt.Scroll(ui.Point{X: 180, Y: 140}, 0, -160)
	readBefore, ok := tt.Find("这是一段需要滚动阅读的译文。")
	if !ok || readBefore.W <= 0 || s.atEnd() {
		t.Fatal("user could not scroll away from the top")
	}
	s.text += "\n\n新生成的一段译文。"
	s.bump()
	tt.Frame()
	after, _ := tt.Find("复制")
	readAfter, ok := tt.Find("这是一段需要滚动阅读的译文。")
	if after != before || !ok || readAfter != readBefore {
		t.Fatal("new tokens moved actions or interrupted reading")
	}
}

func TestTranslationResultAfterThinkingStartsAtTop(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		t.Run(map[bool]string{false: "popup", true: "workspace"}[embedded], func(t *testing.T) {
			s := &translation{mode: "sentence", targetChoice: "自动", target: "简体中文", embedded: embedded,
				selection: core.Selection{Text: "hello world"}, cancel: func() {},
				md: markdown.Options{ShareSelection: true, Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}}}
			tt := ui.NewTester(s.view, 360, 260)
			s.applyEvent(llm.Event{Kind: "reasoning", Text: "先判断原文的含义。\n结合上下文，保留原句的语气与表达。"})
			tt.Frame()
			tt.Advance(thoughtFade)
			tt.Frame()
			if _, ok := tt.Find("最新思考"); !ok {
				t.Fatal("reasoning preview was not rendered")
			}
			s.applyEvent(llm.Event{Kind: "answer_start"})
			tt.Frame()
			s.applyEvent(llm.Event{Kind: "text", Text: "首段译文开头。\n\n" + strings.Repeat("这是一段需要滚动阅读的译文。\n\n", 40) + "末段。"})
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
		})
	}
}

func TestThinkingLatestRowAndFadeDoNotRestartForEveryToken(t *testing.T) {
	s := &translation{mode: "sentence", targetChoice: "自动", reasoning: "上一行\n最新内容", cancel: func() {}}
	tt := ui.NewTester(s.view, 360, 260)
	appeared := s.loading.appeared
	tt.Advance(90 * time.Millisecond)
	s.reasoning += "继续输出"
	s.bump()
	tt.Frame()
	if s.loading.text != "上一行\n最新内容继续输出" || s.loading.appeared != appeared || !s.loading.slid.IsZero() {
		t.Fatal("same-row token restarted the reveal or moved rows")
	}
	s.reasoning += "\n\n**新的一行**"
	s.bump()
	tt.Frame()
	if s.loading.text != "上一行\n最新内容继续输出\n新的一行" || s.loading.appeared != appeared || !s.loading.slid.After(appeared) {
		t.Fatal("a new row did not slide in continuously")
	}
	// A custom-drawn wrapped layout must never paint its preceding rows over
	// the header. Capture that region before replacing a short thought.
	var header []color.Color
	// The status row below the header animates; compare the header itself.
	headerH := int(uiSpacing.Translation.HeaderTop + uiSpacing.Controls.IconButtonSize + uiSpacing.Translation.HeaderBottom)
	before := tt.Image()
	for y := 0; y < headerH; y++ {
		for x := 0; x < 360; x++ {
			header = append(header, before.At(x, y))
		}
	}
	s.reasoning = strings.Repeat("Mixed 中文 text with 👩‍💻 and é. ", 100) + "最新内容"
	s.bump()
	tt.Frame()
	tt.Advance(thoughtFade)
	after := tt.Image()
	for y := 0; y < headerH; y++ {
		for x := 0; x < 360; x++ {
			if header[y*360+x] != after.At(x, y) {
				t.Fatalf("old thought rows painted over header at %d,%d", x, y)
			}
		}
	}
	r, ok := tt.Find("最新思考")
	rowH := metric("Type/Body") * uiSpacing.Translation.LoadingLineHeight
	if !ok || r.H > thoughtRows*rowH+0.5 || r.X < 0 || r.X+r.W > 360 || s.loading.lastRow.Y <= 0 {
		t.Fatalf("wrapped thought should show only its latest rows: %+v", r)
	}
	if !strings.HasSuffix(s.loading.text, "最新内容") || !utf8.ValidString(s.loading.text) || len(s.loading.text) > 4096 {
		t.Fatal("bounded tail lost latest text or split a UTF-8 sequence")
	}
	if err := tt.Click("停止"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("最新思考"); ok {
		t.Fatal("stopping left thought visible")
	}
}

func TestStreamingWordCannotBeCollectedEarly(t *testing.T) {
	s := &translation{mode: "word", modeChoice: "单词 / 短语", targetChoice: "自动", target: "简体中文", dictionary: &core.Dictionary{Word: "bank", Senses: []core.Sense{{PartOfSpeech: "noun", Meaning: "银行"}}}}
	tt := ui.NewTester(s.view, 520, 600)
	_ = tt.Click("加入词汇表")
	if s.notice != "" {
		t.Fatal("collection action ran for incomplete stream")
	}
}

func TestCollectionClickReportsInvalidDefinition(t *testing.T) {
	s := &translation{mode: "word", targetChoice: "自动", done: true, dictionary: &core.Dictionary{Word: "bank"}}
	tt := ui.NewTester(s.view, 520, 600)
	if err := tt.Click("加入词汇表"); err != nil {
		t.Fatal(err)
	}
	if s.notice == "" {
		t.Fatal("click was lost: invalid definition must report why saving failed")
	}
}

func TestCollectionClickPersistsWordAndPhraseAndReportsState(t *testing.T) {
	for _, word := range []string{"bank", "take into account"} {
		t.Run(word, func(t *testing.T) {
			db, err := store.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			a := &application{store: db}
			s := &translation{app: a, mode: core.Classify(word), targetChoice: "自动", target: "简体中文", includeContext: true,
				selection: core.Selection{Text: word, Context: "Context snapshot"}, dictionary: &core.Dictionary{Word: word, Lemma: word, SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "n.", Meaning: "测试释义"}}}}
			tt := ui.NewTester(s.view, 360, 260)
			_ = tt.Click("加入词汇表")
			if entries, _ := db.List(); len(entries) != 0 {
				t.Fatal("saved while generating")
			}
			s.done = true
			s.bump()
			tt.Frame()
			if err := tt.Click("加入词汇表"); err != nil {
				t.Fatal(err)
			}
			if s.notice != "已加入词汇表" {
				t.Fatalf("save click did not succeed: %s", s.notice)
			}
			if label, _ := s.collectionLabel(); label != "已收藏" {
				t.Fatalf("missing saved feedback: %s", label)
			}
			reopened, _ := store.New(db.Dir)
			entries, err := reopened.List()
			if err != nil || len(entries) != 1 || entries[0].Kind != s.mode || entries[0].Context != s.selection.Context {
				t.Fatalf("saved entry did not survive reopening: %+v %v", entries, err)
			}
			s.note = "updated note"
			s.bump()
			tt.Frame()
			if err := tt.Click("加入词汇表"); err != nil {
				t.Fatal(err)
			}
			entries, err = reopened.List()
			if err != nil || len(entries) != 1 || entries[0].Note != s.note || s.notice != "词汇表中的释义已更新" {
				t.Fatalf("second click was lost or duplicated: %+v %v; %s", entries, err, s.notice)
			}
		})
	}
}

func TestCollectionFailureCanBeRetriedAndSentenceHasNoButton(t *testing.T) {
	db, _ := store.New(t.TempDir())
	path := filepath.Join(db.Dir, "vocabulary.json")
	if err := os.WriteFile(path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	s := &translation{app: &application{store: db}, mode: "phrase", done: true, targetChoice: "自动", target: "简体中文",
		dictionary: &core.Dictionary{Word: "take care", Lemma: "take care", SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "短语", Meaning: "保重"}}}}
	tt := ui.NewTester(s.view, 520, 360)
	_ = tt.Click("加入词汇表")
	if label, _ := s.collectionLabel(); label != "重试收藏" || !strings.HasPrefix(s.notice, "收藏失败：") {
		t.Fatal("failed save has no actionable feedback")
	}
	if got, _ := os.ReadFile(path); string(got) != "{broken" {
		t.Fatal("failed save destroyed original vocabulary")
	}
	if err := os.Remove(path); err != nil { // Test fixture only.
		t.Fatal(err)
	}
	tt.Frame()
	_ = tt.Click("加入词汇表")
	if s.saveFailed || len(s.app.entries) != 1 {
		t.Fatal("save did not recover on retry")
	}
	s.mode = "sentence"
	s.bump()
	tt.Frame()
	if _, found := tt.Find("加入词汇表"); found {
		t.Fatal("sentence incorrectly exposes collection")
	}
	if _, found := tt.Find("翻译类别"); !found {
		t.Fatal("ambiguous sentence has no category correction")
	}
}

func TestTranslationOmitsNoteEditorAndPreservesExistingNote(t *testing.T) {
	s := &translation{mode: "phrase", done: true, targetChoice: "自动", note: "旧版本保存的个人备注",
		dictionary: &core.Dictionary{Word: "take care", Lemma: "take care", SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "短语", Meaning: "保重"}}}}
	tt := ui.NewTester(s.view, 520, 360)
	for _, removed := range []string{"笔记", "词条笔记"} {
		if _, found := tt.Find(removed); found {
			t.Fatalf("removed note control remains: %s", removed)
		}
	}
	if _, found := tt.Find("已有备注"); !found {
		t.Fatal("existing note was lost")
	}
}

func TestTranslationRendersLongTextLineBreaks(t *testing.T) {
	s := &translation{mode: "sentence", targetChoice: "自动", target: "简体中文", done: true,
		text: "第一行内容\n第二行内容\n第三行内容", cancel: func() {},
		md: markdown.Options{ShareSelection: true, Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}}}
	tt := ui.NewTester(s.view, 360, 260)
	r, ok := tt.Find("第一行内容\n第二行内容\n第三行内容")
	rowH := metric("Type/Reading") * uiSpacing.Translation.BodyLineHeight
	if !ok || r.H <= 2.5*rowH {
		t.Fatalf("single newlines were collapsed instead of rendered as lines: %+v (found=%v)", r, ok)
	}
}

func TestTranslationPopupFollowsSystemThemeChange(t *testing.T) {
	old := appearance
	appearance = "跟随系统"
	defer func() { appearance = old }()
	s := &translation{
		mode: "word", targetChoice: "自动", target: "简体中文", done: true, cancel: func() {},
		selection:  core.Selection{Text: "bank"},
		dictionary: &core.Dictionary{Word: "bank", Lemma: "bank", SourceLanguage: "en", Senses: []core.Sense{{PartOfSpeech: "noun", Meaning: "银行"}}},
	}
	tt := ui.NewTester(s.view, 520, 360)
	lightTheme, err := cachedAppTheme(false, false)
	if err != nil {
		t.Fatal(err)
	}
	darkTheme, err := cachedAppTheme(true, false)
	if err != nil {
		t.Fatal(err)
	}
	light, dark := lightTheme.color("Surface"), darkTheme.color("Surface")
	matches := func(c color.Color, want style.Color) bool {
		r, g, b, _ := c.RGBA()
		return r>>8 == uint32(want.R) && g>>8 == uint32(want.G) && b>>8 == uint32(want.B)
	}
	if got := tt.Image().At(2, 180); !matches(got, light) {
		t.Fatalf("light popup background = %v, want %v", got, light)
	}
	tt.SetDark(true)
	if got := tt.Image().At(2, 180); !matches(got, dark) {
		t.Fatalf("dark popup background = %v, want %v", got, dark)
	}
}
