//go:build windows

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/native"
	"golang.org/x/image/draw"
)

type inputImage struct {
	png     []byte
	preview *ui.Bitmap
}

func (a *application) view(c *ui.Context) {
	if a.shortcutRecording != "" && (a.tab != 3 || a.settingsTab != 2) {
		a.endShortcutRecording()
	}
	if a.tab == 2 && !a.study.active && a.reviewDirty {
		a.loadReview()
	}
	if !a.navInitialized {
		a.navProgress = 1
		a.navInitialized = true
	}
	t := minimalTheme(c)
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		a.titleBar(c)
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			switch a.tab {
			case 0:
				a.home(c)
			case 1:
				a.vocabulary(c)
			case 2:
				a.studyPage(c)
			case 3:
				a.settings(c)
			}
			if r := a.updates.release; r != nil && !(a.tab == 3 && a.settingsTab == 4) {
				ui.Row(c).Padding(metric("Space/8"), uiSpacing.Main.InsetX, metric("Space/8"), a.contentInsetX(c)).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf(tr("发现新版本 %s"), r.Version())).FontSize(metric("Type/Body"))
					if textButton(c, tr("查看更新")).Clicked() {
						a.showUpdates()
					}
				})
			}
			if a.status != "" {
				ui.Text(c, a.status).Label(tr("应用状态")).FontSize(metric("Type/Body")).TextColor(statusColor(c, a.status)).
					Padding(metric("Space/8"), uiSpacing.Main.InsetX, metric("Space/8"), a.contentInsetX(c)).MaxHeight(metric("Layout/UpdateBannerMaxHeight")).Selectable()
			}
		})
		ui.Overlay(c, func() { a.floatingNavigation(c) })
	})
}

func (a *application) contentInsetX(_ *ui.Context) float32 {
	navWidth := 2*metric("Space/4") + uiSpacing.Controls.IconButtonSize
	expanded := metric("Space/8") + navWidth + metric("Space/12")
	return uiSpacing.Main.InsetX + (expanded-uiSpacing.Main.InsetX)*a.navProgress
}

func statusColor(c *ui.Context, text string) ui.Color {
	if strings.Contains(text, "失败") || strings.Contains(text, "错误") || strings.Contains(strings.ToLower(text), "failed") || strings.Contains(text, "Could not") {
		return colorToken(c, "Danger")
	}
	if strings.Contains(text, "成功") || strings.HasPrefix(text, "已") || strings.Contains(text, "已保存") || strings.Contains(text, "saved") || strings.HasPrefix(text, "Connected") {
		return colorToken(c, "Success")
	}
	return colorToken(c, "Secondary")
}

func (a *application) titleBar(c *ui.Context) {
	ui.Row(c).Height(metric("Layout/TitleBarHeight")).Shrink(0).Padding(metric("Space/4"), metric("Space/8")).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
		navLabel := tr("展开导航")
		if !a.navCollapsed {
			navLabel = tr("收起导航")
		}
		if iconButton(c, "panel-left", navLabel).Clicked() {
			a.navCollapsed = !a.navCollapsed
		}
		if iconButton(c, "settings", tr("设置")).Clicked() {
			a.tab = 3
			if a.settingsTab == 0 {
				a.resetModelSettings()
			}
			a.status = ""
		}
		ui.Row(c).Grow(1).Height(uiSpacing.Controls.IconButtonSize).AlignItems(ui.Center).Gap(metric("Space/8")).DragWindow().Label(tr("窗口拖动区")).ContextMenu(func(m *ui.Menu) {
			if m.Item(tr("最小化")).Chosen() && a.window != nil {
				a.window.Minimize()
			}
			if m.Item(tr("最大化 / 还原")).Chosen() && a.window != nil {
				a.window.ToggleMaximize()
			}
			m.Separator()
			if m.Item(tr("隐藏到托盘")).Chosen() && a.window != nil {
				a.window.Close()
			}
		})
		if iconButton(c, "minus", tr("最小化")).Clicked() && a.window != nil {
			a.window.Minimize()
		}
		icon := "maximize"
		if a.window != nil && a.window.IsMaximized() {
			icon = "restore"
		}
		if iconButton(c, icon, tr("最大化或还原")).Clicked() && a.window != nil {
			a.window.ToggleMaximize()
		}
		if iconButton(c, "close", tr("隐藏到托盘")).Clicked() && a.window != nil {
			a.window.Close()
		}
	})
}

func (a *application) floatingNavigation(c *ui.Context) {
	t := minimalTheme(c)
	size := uiSpacing.Controls.IconButtonSize
	fullWidth := 2*metric("Space/4") + size
	nav := ui.Column(c).Absolute().Left(metric("Space/8")).Top(metric("Layout/TitleBarHeight") + metric("Space/8")).MinWidth(0).Clip().Label(tr("悬浮导航"))
	target := float32(1)
	if a.navCollapsed {
		target = 0
	}
	progress := nav.AnimateTo("navigation", target, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseInOut})
	a.navProgress = progress
	nav.Width(fullWidth*progress).Translate(-(1-progress)*fullWidth, 0).Opacity(progress).
		Padding(metric("Space/4")).Gap(uiSpacing.Main.NavGap).AlignItems(ui.Center).
		Radius(metric("Radius/Card")).Background(t.Surface.Alpha(.96)).Shadow(0, 4, 16, 0, colorToken(c, "Shadow").Alpha(.10)).Children(func() {
		for i, label := range []string{tr("翻译"), tr("词汇表"), tr("学习")} {
			icon := []string{"translate", "book", "graduation-cap"}[i]
			b := ui.ButtonBase(c).Label(tr("导航：")+label).Tooltip(tr(label)).Size(size, size).Radius(metric("Radius/Control"))
			color := actionAppearance(c, b, neutralAction)
			if a.tab == i {
				color = c.Theme().Accent
			}
			b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
			if b.Clicked() {
				a.tab = i
				if i == 2 {
					a.reviewDirty = true
				}
				a.status = ""
			}
		}
	})
}

func pageHeading(c *ui.Context, title string, actions func()) {
	ui.Row(c).MinHeight(metric("Control/Height")).AlignItems(ui.Center).Gap(metric("Space/4")).Children(func() {
		ui.Text(c, tr(title)).FontSize(metric("Type/Title")).Bold()
		ui.Spacer(c)
		if actions != nil {
			actions()
		}
	})
}

func (a *application) home(c *ui.Context) {
	width, _ := c.Size()
	available := width - a.contentInsetX(c) - uiSpacing.Main.InsetX
	cardWidth := available
	if available >= metric("Layout/PaneBreakpoint") {
		cardWidth = (available - uiSpacing.Main.HeaderGap) / 2
	}
	ui.Column(c).Grow(1).MinHeight(0).Padding(uiSpacing.Main.InsetY, uiSpacing.Main.InsetX, uiSpacing.Main.InsetY, a.contentInsetX(c)).Children(func() {
		var panes ui.Element
		if available < metric("Layout/PaneBreakpoint") {
			panes = ui.Column(c).Grow(1).MinHeight(0).Gap(uiSpacing.Main.HeaderGap)
		} else {
			panes = ui.Row(c).Grow(1).MinHeight(0).Gap(uiSpacing.Main.HeaderGap).AlignItems(ui.Stretch)
		}
		panes.Children(func() {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip().Label(tr("翻译输入卡片")).Children(func() {
				a.translationInput(c, cardWidth)
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Radius(metric("Radius/Card")).Background(colorToken(c, "Panel")).Clip().Label(tr("译文卡片")).Children(func() {
				ui.Row(c).Absolute().Top(workspaceHeaderTop()).Right(workspaceSideInset()).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
					label := core.Target(a.input, a.target, a.cfg)
					if a.workspace != nil && a.workspace.target != "" {
						label = a.workspace.target // The displayed result owns its language snapshot.
					}
					if targetLanguageSelect(c, &a.target, label).Changed() && a.workspace != nil {
						a.startWorkspace()
					}
					if a.workspace != nil && iconButton(c, "refresh", tr("重新翻译")).Clicked() {
						a.startWorkspace()
					}
				})
				if a.workspace == nil {
					ui.Column(c).Grow(1).AlignItems(ui.Center).Justify(ui.Center).Gap(metric("Space/8")).Children(func() {
						ui.Box(c).Size(metric("Space/32"), metric("Space/32")).Draw(func(p *ui.Painter, r ui.Rect) {
							drawIcon(p, r, "globe", colorToken(c, "Muted"))
						})
						ui.Text(c, tr("译文")).FontSize(metric("Type/Reading")).TextColor(colorToken(c, "Muted"))
					})
				} else {
					a.workspace.availableWidth = available
					if available >= metric("Layout/PaneBreakpoint") {
						a.workspace.availableWidth = (available - uiSpacing.Main.HeaderGap) / 2
					}
					a.workspace.view(c)
				}
			})
		})
	})
}

func (a *application) inputPlaceholder() string {
	parts := []string{tr("输入文本或拖入图片")}
	if !a.cfg.AutoCapture || a.paused {
		parts = append(parts, tr("划词翻译已暂停"))
	} else if a.cfg.Shortcut != "" {
		parts = append(parts, tr("划词翻译")+" "+a.cfg.Shortcut)
	} else {
		parts = append(parts, tr("划词翻译已开启"))
	}
	if a.cfg.ScreenshotShortcut != "" {
		parts = append(parts, tr("截图翻译")+" "+a.cfg.ScreenshotShortcut)
	}
	return strings.Join(parts, "\n")
}

func (a *application) translationInput(c *ui.Context, cardWidth float32) {
	t := minimalTheme(c)
	// The input and result share one header row, text inset and action footer.
	// Keeping the three measures in one place prevents the two columns from
	// drifting apart as the surrounding spacing theme changes.
	root := ui.Box(c).Grow(1).MinHeight(metric("Layout/ComposerMinHeight")).Radius(t.Radius).Background(ui.Transparent)
	if files := root.DroppedFiles(); len(files) > 0 {
		a.loadInputImageFiles(files)
	}
	dragOver := root.FileDragOver()
	root.Children(func() {
		hasImages := len(a.inputImages) > 0
		top := workspaceContentTop()
		if hasImages {
			top = workspaceHeaderTop() + metric("Layout/InputImageSize") + metric("Space/12")
		}
		input := textArea(c, &a.input, a.inputPlaceholder()).Fill().
			Padding(top, workspaceSideInset(), workspaceFooterHeight(), workspaceSideInset()).
			FontSize(metric("Type/Reading")).Label(tr("待翻译文本"))
		if dragOver {
			input.Background(t.SurfaceHover)
		}
		input.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyV && k.Mods == ui.Ctrl {
				return a.pasteInputImage(false)
			}
			return false
		})
		if input.Changed() && len(a.inputImages) > 0 && core.HasText(a.input) {
			a.clearInputImages()
		}
		if hasImages {
			stripWidth := max(1, cardWidth-2*workspaceSideInset()-uiSpacing.Controls.IconButtonSize-metric("Space/8"))
			images := a.inputImages
			remove := -1
			ui.ScrollHorizontal(c).Absolute().Left(workspaceSideInset()).Top(workspaceHeaderTop()).
				Width(stripWidth).Height(metric("Layout/InputImageSize")).Gap(metric("Space/8")).Children(func() {
				for i, image := range images {
					if a.inputImageThumb(c, i, image) {
						remove = i
					}
				}
			})
			if remove >= 0 {
				a.removeInputImage(remove)
			}
		}
		if iconButton(c, "hand", tr("清空")).Absolute().Top(workspaceHeaderTop()).Right(workspaceSideInset()).Disabled(!core.HasText(a.input) && len(a.inputImages) == 0).Clicked() {
			a.input = ""
			a.clearInputImages()
		}
		ui.Row(c).Absolute().Right(workspaceSideInset()).Bottom(workspaceFooterBottom()).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
			if iconButton(c, "image", tr("选择图片")).Clicked() {
				a.openInputImageDialog()
			}
			if primaryIconButton(c, "arrow", tr("开始翻译")).Disabled(!core.HasText(a.input) && len(a.inputImages) == 0).Clicked() {
				a.startWorkspace()
			}
		})
	})
}

func (a *application) inputImageThumb(c *ui.Context, index int, image inputImage) bool {
	thumb := metric("Layout/InputImageSize")
	removed := false
	item := ui.Box(c).Size(thumb, thumb).Radius(metric("Radius/Card")).Clip().
		Label(tr("图片") + " " + fmt.Sprint(index+1))
	item.Children(func() {
		ui.Image(c, image.preview).Fill().Fit(ui.Cover)
		if !item.Hovered() {
			return
		}
		remove := ui.ButtonBase(c).Label(tr("移除图片")).Tooltip(tr("移除图片")).
			Size(18, 18).Radius(9).Background(colorToken(c, "Panel").Alpha(.94))
		color := colorToken(c, "Text")
		if remove.Pressed() {
			remove.Background(colorToken(c, "Pressed"))
		} else if remove.Hovered() || remove.FocusVisible() {
			remove.Background(colorToken(c, "Hover"))
		}
		remove.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, "close", color) })
		remove.Absolute().Top(2).Right(2)
		if remove.Clicked() {
			removed = true
		}
	})
	return removed
}

// Shared geometry for the embedded translation workspace. Header, content and
// footer use the same insets on both the input and result cards.
func workspaceHeaderTop() float32 { return metric("Space/12") }
func workspaceSideInset() float32 { return uiSpacing.Translation.InsetX }
func workspaceContentTop() float32 {
	return workspaceHeaderTop() + uiSpacing.Controls.IconButtonSize + metric("Space/4")
}
func workspaceFooterBottom() float32 { return metric("Space/12") }
func workspaceFooterHeight() float32 {
	return uiSpacing.Translation.FooterY + uiSpacing.Controls.IconButtonSize + workspaceFooterBottom()
}

func targetLanguageSelect(c *ui.Context, value *string, label string) ui.Element {
	return iconSelect(c, value, core.Languages, "globe", tr("目标语言"), tr("目标语言")+": "+tr(label))
}

func (a *application) pasteInputImage(notify bool) bool {
	data := mygo.Clipboard.ReadImage()
	if len(data) == 0 {
		if notify {
			a.status = tr("剪贴板中没有图片")
		}
		return false
	}
	if err := a.addInputImage(data); err != nil {
		a.status = err.Error()
		return true
	}
	return true
}

func (a *application) openInputImageDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   a.window,
			Title:    tr("选择图片"),
			Multiple: true,
			Filters:  []mygo.FileFilter{{Name: tr("图片"), Extensions: []string{"png", "jpg", "jpeg", "webp", "bmp", "gif"}}},
		})
		if err != nil || len(paths) == 0 || a.window == nil || a.window.IsDestroyed() {
			return
		}
		a.window.Update(func() { a.loadInputImageFiles(paths) })
	}()
}

func (a *application) loadInputImageFiles(paths []string) {
	added := 0
	lastErr := error(nil)
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || info.Size() > maxInputImageBytes {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if err := a.addInputImage(data); err != nil {
			lastErr = err
			continue
		}
		added++
	}
	if added > 0 {
		a.status = ""
	} else if lastErr != nil {
		a.status = lastErr.Error()
	} else {
		a.status = tr("请选择有效的图片文件")
	}
}

func (a *application) addInputImage(data []byte) error {
	if len(a.inputImages) >= maxInputImages {
		return fmt.Errorf("%s", tr("最多只能选择 9 张图片"))
	}
	pngBytes, preview, err := normalizeInputImage(data)
	if err != nil {
		return err
	}
	a.stopWorkspace()
	a.input = ""
	a.inputImages = append(a.inputImages, inputImage{png: pngBytes, preview: preview})
	a.status = ""
	return nil
}

func (a *application) removeInputImage(index int) {
	if index < 0 || index >= len(a.inputImages) {
		return
	}
	a.inputImages = append(a.inputImages[:index], a.inputImages[index+1:]...)
	a.stopWorkspace()
	a.status = ""
}

func (a *application) clearInputImages() {
	a.inputImages = nil
	a.stopWorkspace()
}

func (a *application) stopWorkspace() {
	if a.workspace == nil {
		return
	}
	a.stopSpeech(a.workspace)
	a.workspace.closed = true
	a.workspace.cancel()
	a.workspace.sourceHover.release()
	a.workspace = nil
}

const (
	maxInputImageBytes  = 20 << 20
	maxInputImageEdge   = 2560
	maxInputImagePixels = 40_000_000
	maxInputImages      = 9
)

func normalizeInputImage(data []byte) ([]byte, *ui.Bitmap, error) {
	if len(data) == 0 {
		return nil, nil, fmt.Errorf("%s", tr("图片内容为空"))
	}
	if len(data) > maxInputImageBytes {
		return nil, nil, fmt.Errorf("%s", tr("图片文件不能超过 20 MB"))
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("%s", tr("无法读取图片"))
	}
	if cfg.Width < 8 || cfg.Height < 8 {
		return nil, nil, fmt.Errorf("%s", tr("图片尺寸过小"))
	}
	if cfg.Width > 20000 || cfg.Height > 20000 || int64(cfg.Width)*int64(cfg.Height) > maxInputImagePixels {
		return nil, nil, fmt.Errorf("%s", tr("图片尺寸过大"))
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("%s", tr("无法读取图片"))
	}
	bounds := img.Bounds()
	if bounds.Dx() > maxInputImageEdge || bounds.Dy() > maxInputImageEdge {
		scale := float64(maxInputImageEdge) / float64(max(bounds.Dx(), bounds.Dy()))
		w, h := max(1, int(float64(bounds.Dx())*scale+0.5)), max(1, int(float64(bounds.Dy())*scale+0.5))
		scaled := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.BiLinear.Scale(scaled, scaled.Bounds(), img, bounds, draw.Src, nil)
		img = scaled
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), ui.NewBitmap(img), nil
}

func (a *application) startWorkspace() {
	if len(a.inputImages) > 0 {
		a.stopWorkspace()
		images := make([][]byte, len(a.inputImages))
		for i, image := range a.inputImages {
			images[i] = image.png
		}
		s := &translation{app: a, window: a.window, embedded: true,
			selection:  core.Selection{Images: images, Locale: native.Locale(), Source: tr("图片输入")},
			modeChoice: a.mode, targetChoice: a.target, demo: a.demo, cancel: func() {}}
		a.workspace = s
		s.run()
		return
	}
	if !core.HasText(a.input) {
		return
	}
	a.stopWorkspace()
	s := &translation{app: a, window: a.window, embedded: true, selection: core.Selection{Text: limitText(a.input, 12000), Locale: native.Locale(), Source: "手动输入"},
		modeChoice: a.mode, targetChoice: a.target, includeContext: a.cfg.IncludeContext, demo: a.demo, cancel: func() {}}
	a.workspace = s
	s.run()
}
