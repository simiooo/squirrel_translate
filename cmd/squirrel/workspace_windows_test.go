//go:build windows

package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/design"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/native"
	"golang.org/x/sys/windows"
)

func TestWorkspaceNavigationAndSettingsRemainReachable(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动", timeoutDraft: "90"}
	tt := ui.NewTester(a.view, 1040, 704)
	for _, size := range [][2]int{{1040, 704}, {640, 480}} {
		tt.Resize(float32(size[0]), float32(size[1]))
		for _, label := range []string{"设置", "最小化", "最大化或还原", "隐藏到托盘", "开始翻译", "目标语言"} {
			r, ok := tt.Find(label)
			if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > float32(size[0])+1 || r.Y+r.H > float32(size[1])+1 {
				t.Fatalf("%s outside %v: %+v", label, size, r)
			}
		}
		if err := tt.Click("设置"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		for _, group := range []struct{ tab, field string }{{"模型", "切换服务商"}, {"翻译", "首选语言"}, {"快捷键", "全局快捷键"}, {"外观", "应用主题"}} {
			if err := tt.Click("设置：" + group.tab); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if r, ok := tt.Find(group.field); !ok || r.W < 32 || r.Y+r.H > float32(size[1]) {
				t.Fatalf("unreachable %s: %+v", group.field, r)
			}
		}
		_ = tt.Click("导航：翻译")
	}
}

func TestModelSettingsSwitchProviderAndModel(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动", timeoutDraft: "90"}
	tt := ui.NewTester(a.view, 1040, 704)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("管理服务商与模型"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("添加服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("OpenAI"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	provider, model, err := a.draft.ActiveModel()
	if err != nil || provider.ID != "openai" || model.ModelID != "gpt-5.4" {
		t.Fatalf("adding a preset provider did not select its first model: provider=%+v model=%+v err=%v", provider, model, err)
	}
	hoverSettingsLabel(t, tt, "OpenAI")
	if err := tt.Click("添加模型：OpenAI"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("GPT-5.4 mini"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	_, model, err = a.draft.ActiveModel()
	if err != nil || model.ModelID != "gpt-5.4-mini" {
		t.Fatalf("switching the current model failed: %+v %v", model, err)
	}
	if err := tt.Click("模型"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("切换服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("DeepSeek"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	provider, model, err = a.draft.ActiveModel()
	if err != nil || provider.ID != "deepseek" || model.ModelID != "deepseek-flash" {
		t.Fatalf("switching the provider did not select the first model: provider=%+v model=%+v err=%v", provider, model, err)
	}
}

func TestSettingsParameterFieldsUseResponsiveTwoColumnGrid(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), tab: 3, mode: "自动", target: "自动", timeoutDraft: "90"}
	a.editModel(a.draft.CurrentModelID)
	a.modelForm.more = true
	for _, size := range [][2]int{{1040, 704}, {640, 480}} {
		tt := ui.NewTester(a.view, float32(size[0]), float32(size[1]))
		reasoning, ok := settingsControlRect(tt, "思考等级")
		if !ok {
			t.Fatalf("reasoning field missing at %v", size)
		}
		temperature, ok := settingsControlRect(tt, "温度")
		if !ok {
			t.Fatalf("temperature field missing at %v", size)
		}
		if reasoning.W > 280 || temperature.W > 280 {
			t.Fatalf("parameter fields stretched past their responsive maximum at %v: %+v %+v", size, reasoning, temperature)
		}
		if math.Abs(float64(reasoning.Y-temperature.Y)) > 1 {
			t.Fatalf("parameter fields did not share a row at %v: %+v %+v", size, reasoning, temperature)
		}
		if temperature.X <= reasoning.X+reasoning.W {
			t.Fatalf("parameter fields overlap at %v: %+v %+v", size, reasoning, temperature)
		}
	}
}

func settingsControlRect(tt *ui.Tester, name string) (ui.Rect, bool) {
	for _, role := range []ui.AccessRole{ui.RoleTextField, ui.RolePopUpButton, ui.RoleComboBox} {
		if info, ok := tt.AccessByRole(role, name); ok && info.Bounds.W > 0 {
			return info.Bounds, true
		}
	}
	return ui.Rect{}, false
}

func TestSettingsFieldsShareOneLeftEdge(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), tab: 3, mode: "自动", target: "自动"}
	leftEdge := func(tt *ui.Tester, names ...string) {
		t.Helper()
		first := float32(-1)
		for _, name := range names {
			rect, ok := settingsControlRect(tt, name)
			if !ok {
				t.Fatalf("settings control %q is missing", name)
			}
			if first < 0 {
				first = rect.X
			} else if absRectDelta(rect.X, first) > .5 {
				t.Fatalf("settings controls do not share a left edge: %q x=%g want %g", name, rect.X, first)
			}
		}
	}
	a.settingsTab = 1
	leftEdge(ui.NewTester(a.view, 1040, 704), "首选语言", "第二语言", "排除应用")
	a.settingsTab = 0
	a.editProvider(a.draft.Providers[0].ID)
	a.providerForm.more = true
	leftEdge(ui.NewTester(a.view, 1040, 704), "服务商 ID", "API 地址", "API Key")
	a.editModel(a.draft.CurrentModelID)
	a.modelForm.more = true
	model := ui.NewTester(a.view, 1040, 704)
	leftEdge(model, "模型 ID", "模型名称", "思考等级", "最大输出 Token")
	leftEdge(model, "温度", "输出上限格式")
}

func absRectDelta(a, b float32) float32 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestSettingsAdaptiveFieldWidthStaysBounded(t *testing.T) {
	var empty, short, long float32
	ui.NewTester(func() {
		minimalTheme()
		empty = settingsAdaptiveWidth("", 160, 300)
		short = settingsAdaptiveWidth("DeepSeek", 160, 300)
		long = settingsAdaptiveWidth(strings.Repeat("W", 200), 160, 300)
		ui.Spacer()
	}, 300, 100)
	if empty != 160 || short < empty || short > 300 || long != 300 {
		t.Fatalf("adaptive widths = empty %g short %g long %g", empty, short, long)
	}
}

func TestSettingsSelectorsStayCompactAndPickerListUsesWindowHeight(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), tab: 3, mode: "自动", target: "自动"}
	tt := ui.NewTester(a.view, 1040, 704)
	for _, test := range []struct {
		label string
		max   float32
	}{{"切换服务商", 300}, {"切换模型", 360}} {
		rect, ok := tt.Find(test.label)
		if !ok || rect.W > test.max {
			t.Fatalf("%s is not compact: %+v", test.label, rect)
		}
	}
	var short, tall float32
	ui.NewTester(func() {
		minimalTheme()
		short = settingsPickerListHeight()
		ui.Spacer()
	}, 320, 480)
	ui.NewTester(func() {
		minimalTheme()
		tall = settingsPickerListHeight()
		ui.Spacer()
	}, 320, 870)
	if short < 200 || tall <= short || tall > 560 {
		t.Fatalf("picker list height is not responsive: short=%g tall=%g", short, tall)
	}
}

func TestSettingsRowsShowVisibleLabels(t *testing.T) {
	visible := func(tt *ui.Tester) map[string]bool {
		labels := make(map[string]bool)
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleText && info.Name != "" {
				labels[info.Name] = true
			}
		}
		return labels
	}
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), tab: 3, settingsTab: 1, mode: "自动", target: "自动"}
	translations := visible(ui.NewTester(a.view, 1040, 704))
	for _, label := range []string{tr("首选语言"), tr("第二语言"), tr("是否自动划词"), tr("是否附带上下文")} {
		if !translations[label] {
			t.Fatalf("required settings label %q is not visible", label)
		}
	}
	if translations[tr("排除应用")] {
		t.Fatal("settings label 排除应用 should rely on its placeholder, not a label")
	}
	a.settingsTab = 0
	a.editModel(a.draft.CurrentModelID)
	a.modelForm.more = true
	model := visible(ui.NewTester(a.view, 1040, 704))
	for _, label := range []string{tr("思考等级"), tr("温度"), tr("输出上限"), tr("输出上限格式")} {
		if !model[label] {
			t.Fatalf("parameter label %q is not visible", label)
		}
	}
}

func TestSettingsSwitchesUseYesNoLabelsAndStayBesideThem(t *testing.T) {
	toggleGap := func(tt *ui.Tester, textLabel, controlLabel string) float32 {
		t.Helper()
		text, ok := tt.AccessByRole(ui.RoleText, textLabel)
		if !ok {
			t.Fatalf("toggle label %q is missing", textLabel)
		}
		control, ok := tt.AccessByRole(ui.RoleCheckBox, controlLabel)
		if !ok {
			control, ok = tt.AccessByRole(ui.RoleSwitch, controlLabel)
		}
		if !ok {
			t.Fatalf("toggle control %q is missing", controlLabel)
		}
		return control.Bounds.X - (text.Bounds.X + text.Bounds.W)
	}
	check := func(tt *ui.Tester, textLabel, controlLabel string) {
		t.Helper()
		if gap := toggleGap(tt, textLabel, controlLabel); gap < 0 || gap > 16 {
			t.Fatalf("toggle %q is %.1f DIP from its label; want beside the label", textLabel, gap)
		}
	}
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), tab: 3, settingsTab: 1, mode: "自动", target: "自动", timeoutDraft: "90"}
	tt := ui.NewTester(a.view, 1040, 704)
	for _, tc := range []struct {
		tab    int
		labels [][2]string
	}{
		{1, [][2]string{{tr("是否自动划词"), tr("是否自动划词")}, {tr("是否附带上下文"), tr("是否附带上下文")}}},
		{2, [][2]string{{tr("是否开机启动"), tr("是否开机启动")}}},
		{3, [][2]string{{tr("是否记住浮窗位置与尺寸"), tr("是否记住浮窗位置与尺寸")}}},
		{4, [][2]string{{tr("是否自动检查更新"), tr("是否自动检查更新（仅提示）")}}},
	} {
		a.settingsTab = tc.tab
		a.bump()
		tt.Frame()
		for _, labels := range tc.labels {
			check(tt, labels[0], labels[1])
		}
	}
	a.settingsTab = 0
	a.showModelOverview()
	a.bump()
	tt.Frame()
	check(tt, tr("是否显示连接选项"), tr("是否显示连接选项"))
	a.editModel(a.draft.CurrentModelID)
	a.bump()
	tt.Frame()
	check(tt, tr("是否支持图片输入"), tr("是否支持图片输入"))
	check(tt, tr("是否显示更多选项"), tr("是否显示更多选项"))
	a.editProvider(a.draft.Providers[0].ID)
	a.bump()
	tt.Frame()
	check(tt, tr("是否显示更多选项"), tr("是否显示更多选项"))
}

func TestProviderKeyVisibilityIsPerProvider(t *testing.T) {
	a := &application{}
	if a.providerKeyVisible("one") {
		t.Fatal("API key was visible by default")
	}
	a.toggleProviderKeyVisible("one")
	if !a.providerKeyVisible("one") || a.providerKeyVisible("two") {
		t.Fatal("API key visibility leaked to another provider")
	}
}

func TestWorkspaceNavigationCollapsesWithAnimation(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动"}
	tt := ui.NewTester(a.view, 1040, 704)
	nav, ok := tt.Find("悬浮导航")
	if !ok {
		t.Fatal("floating navigation missing")
	}
	first, _ := tt.Find("导航：翻译")
	second, _ := tt.Find("导航：词汇表")
	third, ok := tt.Find("导航：学习")
	if !ok {
		t.Fatal("study navigation item missing")
	}
	inset := metric("Space/4")
	const navCount = 3
	wantHeight := 2*inset + navCount*uiSpacing.Controls.IconButtonSize + (navCount-1)*uiSpacing.Main.NavGap
	if nav.W != 2*inset+uiSpacing.Controls.IconButtonSize || nav.H != wantHeight {
		t.Fatalf("navigation container is not square-padded: %+v", nav)
	}
	if first.X-nav.X != inset || second.X-nav.X != inset || third.X-nav.X != inset || first.Y-nav.Y != inset ||
		second.Y-first.Y-first.H != uiSpacing.Main.NavGap || third.Y-second.Y-second.H != uiSpacing.Main.NavGap {
		t.Fatalf("navigation spacing is uneven: nav=%+v first=%+v second=%+v third=%+v", nav, first, second, third)
	}
	expandedInset := a.contentInsetX()
	if err := tt.Click("收起导航"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !a.navCollapsed || a.navProgress > .01 {
		t.Fatalf("navigation did not collapse: collapsed=%v progress=%g", a.navCollapsed, a.navProgress)
	}
	if a.contentInsetX() >= expandedInset {
		t.Fatal("content did not reclaim navigation space")
	}
	if err := tt.Click("展开导航"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if a.navCollapsed || a.navProgress < .99 {
		t.Fatalf("navigation did not expand: collapsed=%v progress=%g", a.navCollapsed, a.navProgress)
	}
}

func TestWorkspaceHomeUsesCompactControls(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动"}
	tt := ui.NewTester(a.view, 1040, 704)
	visible := make(map[string]bool)
	for _, line := range tt.Texts() {
		visible[line] = true
	}
	for _, unwanted := range []string{productName(), tr("原文 · 自动识别"), tr("粘贴"), tr("划词翻译已开启"), fmt.Sprintf(tr("%d 字符"), 0)} {
		if visible[unwanted] {
			t.Fatalf("compact workspace still shows %q", unwanted)
		}
	}
	placeholder := a.inputPlaceholder()
	for _, hint := range []string{tr("划词翻译"), a.cfg.Shortcut, tr("截图翻译"), a.cfg.ScreenshotShortcut} {
		if !strings.Contains(placeholder, hint) {
			t.Fatalf("placeholder %q does not include %q", placeholder, hint)
		}
	}
	for _, label := range []string{"开始翻译", "清空", "目标语言", "选择图片"} {
		if r, ok := tt.Find(label); !ok || r.W < 20 || r.H < 20 {
			t.Fatalf("compact control %q missing or too small: %+v", label, r)
		}
	}
	for _, label := range []string{"演示模式", "截图翻译", "粘贴图片", "导航：设置"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("removed control %q is still present", label)
		}
	}
	input, _ := tt.Find("待翻译文本")
	start, _ := tt.Find("开始翻译")
	clear, _ := tt.Find("清空")
	if _, ok := tt.Find("翻译模式"); ok {
		t.Fatal("home mode selector should be removed")
	}
	imageButton, _ := tt.Find("选择图片")
	if start.X-imageButton.X-imageButton.W != metric("Space/8") {
		t.Fatalf("bottom icon actions need an 8px gap: image=%+v start=%+v", imageButton, start)
	}
	if start.Y <= input.Y+input.H/2 || clear.W != uiSpacing.Controls.IconButtonSize || clear.H != uiSpacing.Controls.IconButtonSize {
		t.Fatalf("input actions are misplaced: start=%+v clear=%+v input=%+v", start, clear, input)
	}
	if err := tt.Click("目标语言"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	if a.target != "English" {
		t.Fatalf("target language = %q, want English", a.target)
	}
	a.input = "clear me"
	a.bump()
	tt.Frame()
	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	if a.input != "" {
		t.Fatalf("clear left %q", a.input)
	}
}

func TestWorkspaceSourceAndResultFirstLinesAlign(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动"}
	a.input = "The real voyage of discovery consists not in seeking new landscapes, but in having new eyes."
	a.workspace = &translation{app: a, embedded: true, mode: "sentence", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true, selection: core.Selection{Text: a.input}, text: "真正的发现之旅，不在于寻找新的风景，而在于拥有新的眼光。"}
	tt := ui.NewTester(a.view, 1040, 704)
	input, _ := tt.Find("翻译输入卡片")
	if _, ok := tt.Find(tr("原文")); ok {
		t.Fatal("source area still shows the 原文 label")
	}
	source, ok := tt.Find("voyage")
	wantY := input.Y + workspaceContentTop()
	if !ok || source.Y != wantY {
		t.Fatalf("result source line is not aligned with source input: source=%+v wantY=%g", source, wantY)
	}
	result, found := tt.Find(a.workspace.text)
	if !found || result.Y <= source.Y {
		t.Fatalf("translation did not follow the source area: result=%+v source=%+v", result, source)
	}
}

func TestWorkspaceTranslationAreasDifferentiateWithThemeColor(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动"}
	a.input = "The real voyage of discovery consists not in seeking new landscapes, but in having new eyes."
	a.workspace = &translation{app: a, embedded: true, mode: "sentence", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true,
		selection: core.Selection{Text: a.input}, text: "真正的发现之旅，不在于寻找新的风景，而在于拥有新的眼光。"}
	tt := ui.NewTester(a.view, 1040, 704)
	input, ok := tt.Find("翻译输入卡片")
	if !ok {
		t.Fatal("translation input area missing")
	}
	result, ok := tt.Find("译文卡片")
	if !ok {
		t.Fatal("translation result area missing")
	}
	img := tt.Image()
	check := func(label string, x, y int, hex string) {
		t.Helper()
		got := img.At(x, y)
		want := style.Hex(hex)
		gr, gg, gb, _ := got.RGBA()
		if gr != uint32(want.R)*257 || gg != uint32(want.G)*257 || gb != uint32(want.B)*257 {
			t.Fatalf("%s fill = %v, want %s", label, got, hex)
		}
	}
	check("input area", int(input.X+input.W/2), int(input.Y+8), design.Tokens.Colors["Light/Surface"])
	check("result area", int(result.X+result.W/2), int(result.Y+8), design.Tokens.Colors["Light/Panel"])
}

func TestWorkspaceTextAndActionsShareInsets(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动"}
	a.input = "Hello"
	a.workspace = &translation{app: a, embedded: true, mode: "sentence", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true, text: "你好"}
	tt := ui.NewTester(a.view, 1040, 704)
	inputCard, ok := tt.Find("翻译输入卡片")
	if !ok {
		t.Fatal("translation input card missing")
	}
	resultCard, ok := tt.Find("译文卡片")
	if !ok {
		t.Fatal("translation result card missing")
	}
	rect := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s missing", label)
		}
		return r
	}
	clear, target, refresh := rect("清空"), rect("目标语言"), rect("重新翻译")
	imageButton, startButton := rect("选择图片"), rect("开始翻译")
	modeButton, copyButton := rect("翻译类别"), rect("复制")

	if clear.W != uiSpacing.Controls.IconButtonSize || clear.W != target.W || clear.H != target.H {
		t.Fatalf("header actions differ: clear=%+v target=%+v", clear, target)
	}
	if clear.Y-inputCard.Y != target.Y-resultCard.Y || clear.Y-inputCard.Y != workspaceHeaderTop() {
		t.Fatalf("header rows are not aligned: clear=%+v target=%+v", clear, target)
	}
	if inputCard.X+inputCard.W-(clear.X+clear.W) != workspaceSideInset() ||
		resultCard.X+resultCard.W-(refresh.X+refresh.W) != workspaceSideInset() {
		t.Fatalf("header right insets differ: clear=%+v refresh=%+v", clear, refresh)
	}
	if imageButton.Y != modeButton.Y || startButton.Y != modeButton.Y || imageButton.Y != copyButton.Y {
		t.Fatalf("footer actions are not level: image=%+v start=%+v mode=%+v copy=%+v", imageButton, startButton, modeButton, copyButton)
	}
	if inputCard.Y+inputCard.H-(imageButton.Y+imageButton.H) != workspaceFooterBottom() ||
		resultCard.Y+resultCard.H-(copyButton.Y+copyButton.H) != workspaceFooterBottom() {
		t.Fatalf("footer bottom insets differ: image=%+v copy=%+v", imageButton, copyButton)
	}

	img := tt.Image()
	firstInkRow := func(card ui.Rect) int {
		for y := int(card.Y+workspaceContentTop()) - 2; y < int(card.Y+card.H-workspaceFooterHeight()); y++ {
			for x := int(card.X + workspaceSideInset()); x < int(card.X+card.W-workspaceSideInset()); x++ {
				cr, cg, cb, _ := img.At(x, y).RGBA()
				if cr < 0x8000 && cg < 0x8000 && cb < 0x8000 {
					return y
				}
			}
		}
		return -1
	}
	leftTop, rightTop := firstInkRow(inputCard), firstInkRow(resultCard)
	if leftTop < 0 || rightTop < 0 {
		t.Fatalf("text was not found: left=%d right=%d", leftTop, rightTop)
	}
	if diff := leftTop - rightTop; diff < -4 || diff > 4 {
		t.Fatalf("text starts at different heights: left=%d right=%d", leftTop, rightTop)
	}
	if float32(clear.Y+clear.H) > float32(leftTop) {
		t.Fatalf("clear control overlaps the input text: clear bottom=%g text top=%d", clear.Y+clear.H, leftTop)
	}
}

func TestCompactWorkspaceKeepsCardCornersAndIconActions(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动"}
	a.input = "The real voyage of discovery consists not in seeking new landscapes, but in having new eyes."
	a.workspace = &translation{app: a, embedded: true, mode: "sentence", modeChoice: "自动", targetChoice: "自动", target: "简体中文", done: true, text: "真正的发现之旅，不在于寻找新的风景，而在于拥有新的眼光。"}
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.view, 640, 480)
		tt.SetDark(dark)
		for _, label := range []string{"翻译输入卡片", "译文卡片"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			img := tt.Image()
			canvas := style.Hex(design.Tokens.Colors[map[bool]string{false: "Light/", true: "Dark/"}[dark]+"Canvas"])
			cr, cg, cb := uint32(canvas.R)*257, uint32(canvas.G)*257, uint32(canvas.B)*257
			for _, xy := range [][2]int{{int(r.X) + 1, int(r.Y+r.H) - 2}, {int(r.X+r.W) - 2, int(r.Y+r.H) - 2}} {
				gr, gg, gb, _ := img.At(xy[0], xy[1]).RGBA()
				if gr != cr || gg != cg || gb != cb {
					t.Fatalf("%s bottom corner is not clipped in dark=%v: %v", label, dark, img.At(xy[0], xy[1]))
				}
			}
		}
		for _, label := range []string{"复制", "翻译类别"} {
			r, ok := tt.Find(label)
			if !ok || r.W != uiSpacing.Controls.IconButtonSize || r.H != uiSpacing.Controls.IconButtonSize {
				t.Fatalf("%s is not a compact icon action: %+v", label, r)
			}
		}
		for _, line := range tt.Texts() {
			if line == "句子 / 段落" {
				t.Fatal("translation mode caption is still visible")
			}
		}
	}
}

func TestInputImageNormalizesAndCanBeRemoved(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3000, 20))
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	a := &application{input: "old text"}
	if err := a.addInputImage(data.Bytes()); err != nil {
		t.Fatal(err)
	}
	if a.input != "" || len(a.inputImages) != 1 || a.inputImages[0].preview == nil {
		t.Fatalf("image input did not replace text: input=%q images=%d", a.input, len(a.inputImages))
	}
	decoded, err := png.Decode(bytes.NewReader(a.inputImages[0].png))
	if err != nil {
		t.Fatal(err)
	}
	if got := decoded.Bounds().Dx(); got != maxInputImageEdge {
		t.Fatalf("normalized width = %d, want %d", got, maxInputImageEdge)
	}
	path := filepath.Join(t.TempDir(), "input.png")
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	fromFile := &application{}
	fromFile.loadInputImageFiles([]string{path})
	if len(fromFile.inputImages) != 1 || fromFile.inputImages[0].preview == nil {
		t.Fatal("file input did not create an image attachment")
	}
	tt := ui.NewTester(a.view, 1040, 704)
	if _, ok := tt.Find("移除图片"); ok {
		t.Fatal("remove control is visible before the image is hovered")
	}
	item, ok := tt.Find(tr("图片") + " 1")
	if !ok {
		t.Fatal("image thumbnail is missing")
	}
	tt.MoveTo(ui.Point{X: item.X + item.W/2, Y: item.Y + item.H/2})
	tt.Frame()
	if _, ok := tt.Find("移除图片"); !ok {
		t.Fatal("image preview remove control missing on hover")
	}
	if err := tt.Click("移除图片"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.inputImages) != 0 {
		t.Fatal("remove image left input state behind")
	}
	if _, _, err := normalizeInputImage([]byte("not an image")); err == nil {
		t.Fatal("invalid image was accepted")
	}
}

func testImagePNG(t *testing.T, width, height int, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i+0] = shade
			img.Pix[i+1] = uint8(40 + x*3)
			img.Pix[i+2] = uint8(80 + y*4)
			img.Pix[i+3] = 255
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestInputImagesFormHoverableHorizontalStrip(t *testing.T) {
	a := &application{cfg: core.DefaultConfig()}
	for i := 0; i < 3 && i < maxInputImages; i++ {
		if err := a.addInputImage(testImagePNG(t, 48, 32, uint8(50+i*40))); err != nil {
			t.Fatal(err)
		}
	}
	tt := ui.NewTester(a.view, 1040, 704)
	var rects []ui.Rect
	for i := 1; i <= len(a.inputImages); i++ {
		rect, ok := tt.Find(fmt.Sprintf("%s %d", tr("图片"), i))
		if !ok {
			t.Fatalf("image thumbnail %d is missing", i)
		}
		rects = append(rects, rect)
	}
	if len(rects) != 3 || rects[0].X >= rects[1].X || rects[1].X >= rects[2].X || rects[0].Y != rects[1].Y {
		t.Fatalf("image thumbnails are not laid out in one horizontal row: %+v", rects)
	}
	if _, ok := tt.Find("移除图片"); ok {
		t.Fatal("remove control is visible before any thumbnail is hovered")
	}
	tt.MoveTo(ui.Point{X: rects[1].X + rects[1].W/2, Y: rects[1].Y + rects[1].H/2})
	tt.Frame()
	if _, ok := tt.Find("移除图片"); !ok {
		t.Fatal("hovering a thumbnail did not reveal its remove control")
	}
	if err := tt.Click("移除图片"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.inputImages) != 2 {
		t.Fatalf("removing one thumbnail left %d images", len(a.inputImages))
	}
}

func TestInputImagesTranslateInsideWorkspace(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), mode: "自动", target: "自动"}
	for i := 0; i < 2; i++ {
		if err := a.addInputImage(testImagePNG(t, 48, 32, uint8(60+i*60))); err != nil {
			t.Fatal(err)
		}
	}
	a.startWorkspace()
	if a.workspace == nil {
		t.Fatal("image translation did not create a workspace result")
	}
	if a.workspace.mode != "image" || len(a.workspace.selection.InputImages()) != 2 {
		t.Fatalf("workspace image result = mode %q images %d", a.workspace.mode, len(a.workspace.selection.InputImages()))
	}
	if len(a.imageSessions) != 0 {
		t.Fatalf("image translation opened %d floating result windows", len(a.imageSessions))
	}
	a.workspace.done = true
	a.workspace.sourceText = "First image. Second image."
	a.workspace.sourceComplete = true
	a.workspace.text = "第一张图。第二张图。"
	tt := ui.NewTester(a.view, 1040, 704)
	if _, ok := tt.Find("第一张图。第二张图。"); !ok {
		t.Fatal("image translation result was not rendered in the workspace result card")
	}
}

func TestVocabularyListDetailAndNarrowBack(t *testing.T) {
	a := &application{tab: 1, cfg: core.DefaultConfig(), entries: []core.Entry{
		{ID: "bank", Word: "bank", Definition: core.Dictionary{Senses: []core.Sense{{PartOfSpeech: "n.", Meaning: "银行"}}}},
		{ID: "phrase", Word: "take care", Kind: "phrase", Definition: core.Dictionary{Senses: []core.Sense{{PartOfSpeech: "短语", Meaning: "保重"}}}},
	}}
	tt := ui.NewTester(a.view, 1040, 704)
	r, ok := tt.Find("词条：bank")
	if !ok || r.W < 180 {
		t.Fatalf("list was squeezed: %+v", r)
	}
	if err := tt.Click("词条：take care"); err != nil {
		t.Fatal(err)
	}
	if a.selectedEntry != "phrase" {
		t.Fatal("selection did not reach detail")
	}
	tt.Resize(640, 480)
	if _, ok := tt.Find("移除词条"); !ok {
		t.Fatal("narrow detail missing")
	}
	if err := tt.Click("返回词汇列表"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("词条：bank"); !ok {
		t.Fatal("back did not restore list")
	}
}

func TestVocabularySearchFiltersEntries(t *testing.T) {
	a := &application{tab: 1, cfg: core.DefaultConfig(), search: "保重", entries: []core.Entry{
		{ID: "bank", Word: "bank", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "银行"}}}},
		{ID: "phrase", Word: "take care", Definition: core.Dictionary{Senses: []core.Sense{{Meaning: "保重"}}}},
	}}
	tt := ui.NewTester(a.view, 1040, 704)
	if _, ok := tt.Find("词条：bank"); ok {
		t.Fatal("search kept a non-matching entry")
	}
	if _, ok := tt.Find("词条：take care"); !ok {
		t.Fatal("search hid the matching entry")
	}
	a.search = "zzz"
	a.bump()
	tt.Frame()
	if _, ok := tt.Find("没有匹配的词汇"); !ok {
		t.Fatal("no-match state missing")
	}
}

// A separate process owns hidden native windows, without a tray, global
// shortcuts, user files, credentials or network requests.
func TestMain(m *testing.M) {
	if os.Getenv("SQUIRREL_FOCUS_PROBE") == "1" {
		if err := nativeTranslationFocusProbe(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if os.Getenv("SQUIRREL_WINDOW_PROBE") == "1" {
		if err := nativeWorkspaceProbe(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestNativeWorkspaceStreamAndFrame(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "SQUIRREL_WINDOW_PROBE=1")
	cmd.SysProcAttr = native.HideConsoleChild()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("native window probe: %v\n%s", err, out)
	}
}
func nativeWorkspaceProbe() error {
	var failure error
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig(), mode: "自动", target: "自动", demo: true, input: "take into account"}
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{Title: "Squirrel UI verification", Width: 1040, Height: 704, Frameless: true, Hidden: true, Content: ui.View(a.view)})
		native.ConfigureMainFrame(a.window.NativeHandle())
		// Windows 11 supports DWM's native rounded outline. Older systems
		// reject the attribute, so only assert when the query is supported.
		var border uint32
		hr, _, _ := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute").Call(
			a.window.NativeHandle(), 34, uintptr(unsafe.Pointer(&border)), 4)
		if hr == 0 && border == 0xfffffffe {
			failure = fmt.Errorf("native window outline is explicitly disabled")
		}
		var rect struct{ Left, Top, Right, Bottom int32 }
		u := windows.NewLazySystemDLL("user32.dll")
		u.NewProc("GetWindowRect").Call(a.window.NativeHandle(), uintptr(unsafe.Pointer(&rect)))
		x, y := int(rect.Left+(rect.Right-rect.Left)/2), int(rect.Top+1)
		lp := uintptr(uint32(uint16(x)) | uint32(uint16(y))<<16)
		hit, _, _ := u.NewProc("SendMessageW").Call(a.window.NativeHandle(), 0x0084, 0, lp)
		if hit != 12 {
			failure = fmt.Errorf("top resize border returned %d", hit)
		}
		a.startWorkspace()
		old := a.workspace
		a.input = "bank"
		a.startWorkspace()
		if !old.closed {
			failure = fmt.Errorf("replacement did not release previous request")
		}
		go func() {
			time.Sleep(3 * time.Second)
			a.window.Update(func() {
				s := a.workspace
				if !s.done || s.dictionary == nil || s.dictionary.Word != "bank" || s.err != "" {
					failure = fmt.Errorf("embedded stream incomplete: done=%v mode=%s err=%s", s.done, s.mode, s.err)
				}
				a.tab = 1
				a.bump()
				a.tab = 0
				if a.workspace != s {
					failure = fmt.Errorf("navigation lost the session")
				}
				s.closed = true
				s.cancel()
				a.window.Destroy()
				mygo.App.Quit()
			})
		}()
	})
	if err := mygo.App.Run(); err != nil {
		return err
	}
	return failure
}
