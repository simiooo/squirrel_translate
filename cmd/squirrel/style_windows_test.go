//go:build windows

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/design"
	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestIconButtonGeometryUsesRoundedHitTarget(t *testing.T) {
	for _, test := range []struct {
		size  float32
		glyph float32
	}{{20, 12}, {24, 14}, {28, 16}} {
		want := min(test.size/2, metric("Radius/Control"))
		if got := iconButtonRadius(test.size); got != want {
			t.Fatalf("radius for %g = %g, want %g", test.size, got, want)
		}
		if got := iconGlyphSize(ui.Rect{W: test.size, H: test.size}); got != test.glyph {
			t.Fatalf("glyph for %g = %g, want %g", test.size, got, test.glyph)
		}
	}
}

func TestActionIconsShareOpticalSize(t *testing.T) {
	tt := ui.NewTester(func() {
		minimalTheme()
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Gap(8), style.Background(style.Palette.Surface)).Children(func() {
			for _, item := range []struct{ icon, label string }{{"globe", "globe-icon"}, {"refresh", "refresh-icon"}, {"translate", "translate-icon"}, {"copy", "copy-icon"}} {
				iconButton(item.icon, item.label)
			}
		})
	}, 180, 52)
	img := tt.Image()
	var widths, heights []int
	for _, label := range []string{"globe-icon", "refresh-icon", "translate-icon", "copy-icon"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		minX, minY, maxX, maxY := int(r.X+r.W), int(r.Y+r.H), -1, -1
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				gr, gg, gb, _ := img.At(x, y).RGBA()
				if gr < 0xf000 && gg < 0xf000 && gb < 0xf000 {
					minX, minY = min(minX, x), min(minY, y)
					maxX, maxY = max(maxX, x), max(maxY, y)
				}
			}
		}
		if maxX < minX || maxY < minY {
			t.Fatalf("%s did not render", label)
		}
		width, height := maxX-minX+1, maxY-minY+1
		if width < 14 || width > 18 || height < 14 || height > 18 {
			t.Fatalf("%s optical bounds are %dx%d, want 14..18", label, width, height)
		}
		widths = append(widths, width)
		heights = append(heights, height)
	}
	for i := 1; i < len(widths); i++ {
		if widths[i]-widths[0] > 2 || widths[0]-widths[i] > 2 || heights[i]-heights[0] > 2 || heights[0]-heights[i] > 2 {
			t.Fatalf("action icons differ optically: widths=%v heights=%v", widths, heights)
		}
	}
}

func TestRoundedSVGIconsParse(t *testing.T) {
	for name := range iconDefinitions {
		icon := iconSVG(name, style.Hex("#123456"))
		if icon == nil {
			t.Fatalf("icon %q did not render", name)
		}
		if unsupported := icon.Unsupported(); len(unsupported) > 0 {
			t.Fatalf("icon %q uses unsupported SVG: %v", name, unsupported)
		}
	}
}

func TestPrimaryActionsUseFilledAccent(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(func() {
			minimalTheme()
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Gap(12), style.Background(style.Palette.Background)).Children(func() {
				primaryButton("保存")
				primaryIconButton("arrow", "开始翻译")
			})
		}, 240, 80)
		tt.SetDark(dark)
		for _, test := range []struct{ label, token string }{{"保存", "Accent"}, {"开始翻译", "Accent"}} {
			r, ok := tt.Find(test.label)
			if !ok {
				t.Fatalf("missing %s", test.label)
			}
			want := style.Hex(design.Tokens.Colors[map[bool]string{false: "Light/", true: "Dark/"}[dark]+test.token])
			got := tt.Image().At(int(r.X+5), int(r.Y+r.H/2))
			gr, gg, gb, _ := got.RGBA()
			for _, pair := range [][2]uint32{{gr, uint32(want.R) * 257}, {gg, uint32(want.G) * 257}, {gb, uint32(want.B) * 257}} {
				if diff := int32(pair[0]) - int32(pair[1]); diff > 512 || diff < -512 {
					t.Fatalf("%s fill in dark=%v: got %v, want %v", test.label, dark, got, want)
				}
			}
		}
	}
}

func TestMinimalSelectKeepsKeyboardAndScrollBehavior(t *testing.T) {
	value := "English"
	tt := ui.NewTester(func() {
		minimalTheme()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Spacer()
			plainSelect(&value, core.Languages).Label("语言")
		})
	}, 240, 200)
	if err := tt.Click("语言"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	r, ok := tt.Find("Русский")
	if !ok || r.Y < 0 || r.Y+r.H > 200 {
		t.Fatalf("last option did not scroll into the available area: %+v", r)
	}
	tt.Key(0, ui.KeyEnter)
	if value != "Русский" {
		t.Fatalf("keyboard selection did not update binding: %q", value)
	}
	_ = tt.Click("语言")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEscape)
	if value != "Русский" {
		t.Fatal("Escape changed the selected value")
	}
}

func TestMinimalCheckboxKeepsKeyboardBinding(t *testing.T) {
	value := false
	tt := ui.NewTester(func() {
		minimalTheme()
		check(&value, "置顶")
	}, 200, 100)
	_ = tt.Click("置顶")
	if !value {
		t.Fatal("pointer did not toggle checkbox")
	}
	tt.Key(0, ui.KeySpace)
	if value {
		t.Fatal("Space did not toggle focused checkbox")
	}
}

// Optional rendered previews let UI changes be inspected without opening
// desktop windows or sending model requests.
func TestUIPreviews(t *testing.T) {
	dir := os.Getenv("SQUIRREL_UI_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set SQUIRREL_UI_PREVIEW_DIR to render previews")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	original := uiSpacing
	t.Cleanup(func() { uiSpacing = original })
	if err := configureSpacing(os.Getenv("SQUIRREL_SPACING_FILE")); err != nil {
		t.Fatal(err)
	}
	save := func(name string, tt *ui.Tester) {
		t.Helper()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	value := "搜索词汇 · bank"
	input := ui.NewTester(func() {
		minimalTheme()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Background(style.Palette.Background)).Children(func() {
			field(&value, "搜索词汇").Label("输入状态预览").Style(style.Width(440))
		})
	}, 464, 54)
	save("ui-input-rest", input)
	r, _ := input.Find("输入状态预览")
	input.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	save("ui-input-hover", input)
	input.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	save("ui-input-focus", input)
	input.SetDark(true)
	save("ui-input-focus-dark", input)
	options := [3]bool{true, true, false}
	checks := ui.NewTester(func() {
		minimalTheme()
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12), style.Gap(uiSpacing.Main.SectionGap), style.Align(style.Center), style.Background(style.Palette.Background)).Children(func() {
			for i, label := range []string{"自动划词", "附带上下文", "开机启动"} {
				check(&options[i], label)
			}
		})
	}, 340, 54)
	save("ui-checkboxes", checks)
	if r, ok := checks.Find("开机启动"); ok {
		checks.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		save("ui-checkboxes-hover", checks)
	}
	checks.MoveTo(ui.Point{X: -1, Y: -1})
	checks.Key(0, ui.KeyTab)
	save("ui-checkboxes-focus", checks)
	checks.SetDark(true)
	save("ui-checkboxes-dark", checks)
	dictionary := core.Dictionary{
		Word: "bank", Lemma: "bank", SourceLanguage: "en", Pronunciation: "/bæŋk/",
		Forms: []string{"banks", "banked", "banking"},
		Senses: []core.Sense{
			{PartOfSpeech: "n. 名词", Meaning: "银行；金融机构", InContext: true, Examples: []core.Example{{Text: "She deposited the money in the bank.", Translation: "她把钱存入了银行。"}}},
			{PartOfSpeech: "n. 名词", Meaning: "河岸；堤岸", Examples: []core.Example{{Text: "We sat on the river bank.", Translation: "我们坐在河岸上。"}}},
			{PartOfSpeech: "v. 动词", Meaning: "存款；依靠，指望", Usage: "bank on someone / something"},
		},
	}
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动", timeoutDraft: "90"}
	width, height := toolbarSize()
	toolbar := ui.NewTester(a.toolbarView, float32(width), float32(height))
	save("ui-toolbar", toolbar)
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		toolbar.SetScale(scale)
		save(fmt.Sprintf("ui-toolbar-%g", scale), toolbar)
	}
	toolbar.SetDark(true)
	save("ui-toolbar-dark-2", toolbar)
	home := ui.NewTester(a.view, 1040, 704)
	save("ui-home", home)
	if r, ok := home.Find("翻译模式"); ok {
		home.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		home.Frame()
		save("ui-mode-hover", home)
		home.MoveTo(ui.Point{X: -1, Y: -1})
	}
	if err := home.Click("收起导航"); err != nil {
		t.Fatal(err)
	}
	home.Advance(220 * time.Millisecond)
	save("ui-home-collapsed", home)
	if err := home.Click("展开导航"); err != nil {
		t.Fatal(err)
	}
	home.Advance(220 * time.Millisecond)
	previewImage := image.NewRGBA(image.Rect(0, 0, 96, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 96; x++ {
			i := previewImage.PixOffset(x, y)
			previewImage.Pix[i+0] = 49
			previewImage.Pix[i+1] = 94
			previewImage.Pix[i+2] = 202
			previewImage.Pix[i+3] = 255
		}
	}
	a.inputImages = []inputImage{{png: []byte("preview"), preview: ui.NewBitmap(previewImage)}}
	a.bump()
	home.Frame()
	save("ui-image-input", home)
	a.inputImages = nil
	a.input = "The real voyage of discovery consists not in seeking new landscapes, but in having new eyes."
	a.workspace = &translation{app: a, embedded: true, mode: "sentence", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true,
		text: "真正的发现之旅，不在于寻找新的风景，而在于拥有新的眼光。"}
	a.bump()
	home.Frame()
	save("ui-workspace", home)
	home.SetDark(true)
	save("ui-workspace-dark", home)
	home.Resize(640, 480)
	save("ui-workspace-narrow-dark", home)
	home.SetDark(false)
	save("ui-workspace-narrow", home)
	a.workspace = nil
	a.tab = 3
	save("ui-settings", ui.NewTester(a.view, 1040, 704))
	settings125 := ui.NewTester(a.view, 1040, 704)
	settings125.SetScale(1.25)
	save("ui-settings-125", settings125)
	a.settingsTab = 1
	save("ui-preferences", ui.NewTester(a.view, 1040, 704))
	a.settingsTab = 3
	save("ui-appearance", ui.NewTester(a.view, 1040, 704))
	a.settingsTab = 0
	for tab := 0; tab < 5; tab++ {
		a.settingsTab = tab
		save(fmt.Sprintf("ui-settings-tab-%d", tab), ui.NewTester(a.view, 1040, 704))
	}
	a.settingsTab = 0
	a.showModelOverview()
	manager := ui.NewTester(a.view, 1040, 704)
	save("ui-settings-provider-manager", manager)
	if r, ok := manager.Find("DeepSeek Flash"); ok {
		manager.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		manager.Frame()
		save("ui-settings-provider-manager-hover", manager)
	}
	a.showAddProviderPage()
	save("ui-settings-provider-picker", ui.NewTester(a.view, 1040, 704))
	a.showAddModelPage("deepseek")
	save("ui-settings-model-picker", ui.NewTester(a.view, 1040, 704))
	a.editModel(a.draft.CurrentModelID)
	save("ui-model-form", ui.NewTester(a.view, 1040, 704))
	a.modelForm.more = true
	save("ui-model-parameters", ui.NewTester(a.view, 1040, 704))
	a.modelForm.more = false
	a.showModelOverview()
	a.advanced = true
	save("ui-settings-advanced", ui.NewTester(a.view, 680, 480))
	a.advanced = false
	a.showModelOverview()
	a.editProvider(a.draft.Providers[0].ID)
	save("ui-settings-provider-form", ui.NewTester(a.view, 1040, 704))
	a.providerForm.more = true
	save("ui-settings-provider-more", ui.NewTester(a.view, 1040, 704))
	a.showModelOverview()
	a.requestModelDelete(a.draft.CurrentModelID)
	save("ui-settings-delete-confirm", ui.NewTester(a.view, 1040, 704))
	a.clearSettingsConfirm()
	a.showModelSelection()
	a.tab = 1
	a.entries = []core.Entry{{ID: "bank", Word: "bank", SourceLanguage: "en", TargetLanguage: "简体中文", Definition: dictionary, Context: "She deposited the money in the bank.", AddedAt: time.Now().Add(-2 * time.Hour)}, {ID: "serendipity", Word: "serendipity", SourceLanguage: "en", TargetLanguage: "简体中文", AddedAt: time.Now().Add(-72 * time.Hour), Definition: core.Dictionary{Pronunciation: "/ˌserənˈdɪpəti/", Senses: []core.Sense{{PartOfSpeech: "n.", Meaning: "意外发现美好事物的机缘；偶然的幸运"}}}}, {ID: "take-care", Word: "take care", Kind: "phrase", SourceLanguage: "en", TargetLanguage: "简体中文", Definition: core.Dictionary{Senses: []core.Sense{{PartOfSpeech: "短语", Meaning: "保重；当心"}}}}}
	empty := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), tab: 1}
	save("ui-vocabulary-empty", ui.NewTester(empty.view, 1040, 704))
	a.selectedEntry = "bank"
	vocab := ui.NewTester(a.view, 1040, 704)
	save("ui-vocabulary", vocab)
	if r, ok := vocab.Find("朗读单词"); ok {
		vocab.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		save("ui-vocabulary-speech-hover", vocab)
		vocab.MoveTo(ui.Point{X: -1, Y: -1})
	}
	vocab.SetDark(true)
	save("ui-vocabulary-dark", vocab)
	a.vocabDetail = true
	a.bump()
	vocab.Frame()
	vocab.Resize(640, 480)
	save("ui-vocabulary-narrow", vocab)
	s := &translation{app: a, mode: "word", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true, dictionary: &dictionary, selection: core.Selection{Text: "bank", Context: "She deposited the money in the bank."}}
	dict := ui.NewTester(s.view, 520, 600)
	save("ui-dictionary", dict)
	if r, ok := dict.Find("重新翻译"); ok {
		dict.MoveTo(ui.Point{X: r.X + 1, Y: r.Y + r.H/2})
		save("ui-button-padding", dict)
		dict.MoveTo(ui.Point{X: -1, Y: -1})
	}
	dict.SetDark(true)
	save("ui-dictionary-dark", dict)
	dict.SetDark(false)
	dict.Resize(360, 300)
	save("ui-compact", dict)
	loading := &translation{mode: "sentence", targetChoice: "自动", target: "简体中文", reasoning: "先判断原文的含义。\n结合上下文，保留原句的语气与表达。"}
	progress := ui.NewTester(loading.view, 520, 260)
	progress.Advance(thoughtFade)
	save("ui-loading", progress)
	loading.reasoning += "\n这是最新的一行思考内容。"
	loading.bump()
	progress.Frame()
	progress.Advance(70 * time.Millisecond)
	save("ui-loading-fade", progress)
	progress.Advance(thoughtFade)
	loading.reasoning = "结合句中 deposited the money，可判断 bank 指金融机构。优先列出当前语境中的含义，再补充常见词义与用法。"
	loading.bump()
	progress.Frame()
	progress.Resize(360, 260)
	progress.Advance(thoughtFade)
	save("ui-loading-wrapped", progress)
	progress.SetDark(true)
	save("ui-loading-dark", progress)
	s = &translation{mode: "sentence", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true, text: "真正的发现之旅，不在于寻找新的风景，而在于拥有新的眼光。", selection: core.Selection{Text: "The real voyage of discovery consists not in seeking new landscapes, but in having new eyes."}}
	save("ui-sentence", ui.NewTester(s.view, 520, 260))
	screenshot := &screenshotResult{app: a, done: true, dictionary: &dictionary, targetChoice: "简体中文", cancel: func() {}}
	save("ui-screenshot-dictionary", ui.NewTester(screenshot.view, 520, 360))
	screenshot = &screenshotResult{app: a, done: true, text: "真正的发现之旅，不在于寻找新的风景，而在于拥有新的眼光。", targetChoice: "简体中文", cancel: func() {}}
	save("ui-screenshot-sentence", ui.NewTester(screenshot.view, 520, 260))
	screenshot = &screenshotResult{app: a, targetChoice: "简体中文", cancel: func() {}}
	shotLoading := ui.NewTester(screenshot.view, 420, 220)
	save("ui-screenshot-loading", shotLoading)
	screenshot.reasoning = "**Reading the image**\n\n图片中是一段英文说明，先识别全部文字。\n然后按原有段落结构翻译，并保留专有名词。"
	screenshot.bump()
	shotLoading.Frame()
	shotLoading.Advance(thoughtFade)
	save("ui-screenshot-thinking", shotLoading)
	shotLoading.SetDark(true)
	save("ui-screenshot-thinking-dark", shotLoading)
	screenshot = &screenshotResult{app: a, done: true, err: "请求超时，请检查网络或模型配置。", targetChoice: "简体中文", cancel: func() {}}
	save("ui-screenshot-error", ui.NewTester(screenshot.view, 420, 240))
	overlayImage := image.NewRGBA(image.Rect(0, 0, 960, 540))
	for y := 0; y < 540; y++ {
		for x := 0; x < 960; x++ {
			i := overlayImage.PixOffset(x, y)
			overlayImage.Pix[i+0] = uint8(120 + x/8)
			overlayImage.Pix[i+1] = uint8(150 + y/8)
			overlayImage.Pix[i+2] = 210
			overlayImage.Pix[i+3] = 255
		}
	}
	ov := &screenshotOverlay{bitmap: ui.NewBitmap(overlayImage), screenBounds: core.Rect{Width: 960, Height: 540}}
	overlay := ui.NewTester(ov.view, 960, 540)
	save("ui-screenshot-overlay", overlay)
	ov.selecting, ov.startX, ov.startY, ov.curX, ov.curY = true, 180, 120, 760, 420
	ov.bump()
	overlay.Frame()
	save("ui-screenshot-selection", overlay)
	s = &translation{mode: "phrase", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true,
		dictionary: &core.Dictionary{Word: "take into account", Lemma: "take into account", SourceLanguage: "en",
			Senses: []core.Sense{{PartOfSpeech: "动词短语", Meaning: "考虑到；把……纳入考量", InContext: true}}}}
	phrase := ui.NewTester(s.view, 520, 360)
	save("ui-phrase", phrase)
	phrase.Resize(360, 260)
	save("ui-phrase-compact", phrase)
	failure := &translation{mode: "sentence", targetChoice: "自动", done: true, err: "请求超时，请检查网络或模型配置。"}
	save("ui-error", ui.NewTester(failure.view, 520, 240))
}

func TestPinToggleRedrawsWithoutParentRebuild(t *testing.T) {
	pinned := false
	tt := ui.NewTester(func() {
		minimalTheme()
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8), style.Background(style.Palette.Background)).Children(func() {
			pinToggle(&pinned)
		})
	}, 60, 60)
	r, ok := tt.Find("置顶")
	if !ok {
		t.Fatal("pin toggle missing")
	}
	tt.MoveTo(ui.Point{X: -1, Y: -1})
	tt.Frame()
	before := tt.Image()
	if err := tt.Click("置顶"); err != nil {
		t.Fatal(err)
	}
	if !pinned {
		t.Fatal("pin toggle did not update its binding")
	}
	tt.MoveTo(ui.Point{X: -1, Y: -1})
	tt.Frame()
	after := tt.Image()
	changed := false
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if before.At(x, y) != after.At(x, y) {
				changed = true
			}
		}
	}
	if !changed {
		t.Fatal("pin icon did not redraw after toggling")
	}
}
