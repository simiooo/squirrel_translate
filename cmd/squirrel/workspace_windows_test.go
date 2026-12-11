//go:build windows

package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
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
		tt.SetSize(size[0], size[1])
		for _, label := range []string{"导航：设置", "最小化", "最大化或还原", "隐藏到托盘", "开始翻译", "目标语言"} {
			r, ok := tt.Find(label)
			if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > float32(size[0])+1 || r.Y+r.H > float32(size[1])+1 {
				t.Fatalf("%s outside %v: %+v", label, size, r)
			}
		}
		if err := tt.Click("导航：设置"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		for _, group := range []struct{ tab, field string }{{"模型", "模型名称"}, {"翻译", "首选语言"}, {"快捷键", "全局快捷键"}, {"外观", "应用主题"}} {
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
	for _, label := range []string{"开始翻译", "截图翻译", "演示模式", "清空", "目标语言", "粘贴图片", "选择图片"} {
		if r, ok := tt.Find(label); !ok || r.W < 24 || r.H < 24 {
			t.Fatalf("compact control %q missing or too small: %+v", label, r)
		}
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
	tt.Frame()
	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	if a.input != "" {
		t.Fatalf("clear left %q", a.input)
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
			canvas := ui.Hex(design.Tokens.Colors[map[bool]string{false: "Light/", true: "Dark/"}[dark]+"Canvas"])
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
	if err := a.setInputImage(data.Bytes()); err != nil {
		t.Fatal(err)
	}
	if a.input != "" || len(a.inputImagePNG) == 0 || a.inputImagePreview == nil {
		t.Fatalf("image input did not replace text: input=%q png=%d preview=%v", a.input, len(a.inputImagePNG), a.inputImagePreview)
	}
	decoded, err := png.Decode(bytes.NewReader(a.inputImagePNG))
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
	if len(fromFile.inputImagePNG) == 0 || fromFile.inputImagePreview == nil {
		t.Fatal("file input did not create an image attachment")
	}
	tt := ui.NewTester(a.view, 1040, 704)
	if _, ok := tt.Find("移除图片"); !ok {
		t.Fatal("image preview remove control missing")
	}
	if err := tt.Click("移除图片"); err != nil {
		t.Fatal(err)
	}
	if len(a.inputImagePNG) != 0 || a.inputImagePreview != nil {
		t.Fatal("remove image left input state behind")
	}
	if _, _, err := normalizeInputImage([]byte("not an image")); err == nil {
		t.Fatal("invalid image was accepted")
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
	tt.SetSize(640, 480)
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
				a.window.Invalidate()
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
