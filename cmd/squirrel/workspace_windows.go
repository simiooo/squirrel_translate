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
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/native"
	"golang.org/x/image/draw"
)

type inputImage struct {
	png     []byte
	preview *ui.Bitmap
}

func (a *application) view() {
	initial := float32(1)
	if a.navCollapsed {
		initial = 0
	}
	a.navTarget = ui.NewSignal(initial)
	navTarget := a.navTarget
	a.navAnim = ui.AnimateTo(func() float32 { return navTarget.Get() }, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseInOut})
	navAnim := a.navAnim
	a.studyProgress = ui.NewAnimated(a.studyProgressValue(), ui.Snappy)
	rev := a.ensureRev()
	ui.Dynamic(func() {
		c := ui.Current()
		_ = rev.Get()
		_ = c.Size().Get()
		_ = c.Theme()
		_ = c.Preferences()
		a.navProgress = navAnim.Get()
		a.render()
	})
}

func (a *application) ensureRev() *ui.Signal[int] {
	if a.rev == nil {
		a.rev = ui.NewSignal(0)
	}
	return a.rev
}

func (a *application) render() {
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
	t := minimalTheme()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(t.Background)).Children(func() {
		a.titleBar()
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			switch a.tab {
			case 0:
				a.home()
			case 1:
				a.vocabulary()
			case 2:
				a.studyPage()
			case 3:
				a.settings()
			}
			if r := a.updates.release; r != nil && !(a.tab == 3 && a.settingsTab == 4) {
				ui.Row().Style(style.Padding(metric("Space/8"), uiSpacing.Main.InsetX, metric("Space/8"), a.contentInsetX()), style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
					ui.Textf(tr("发现新版本 %s"), r.Version()).Style(style.FontSize(metric("Type/Body")))
					textButton(tr("查看更新")).OnClick(func() {
						a.showUpdates()
						a.bump()
					})
				})
			}
			if a.status != "" {
				ui.Text(a.status).Label(tr("应用状态")).Style(style.FontSize(metric("Type/Body")), style.TextColor(statusColor(a.status)), style.Padding(metric("Space/8"), uiSpacing.Main.InsetX, metric("Space/8"), a.contentInsetX()), style.MaxHeight(metric("Layout/UpdateBannerMaxHeight"))).Selectable()
			}
		})
		ui.Overlay(func() { a.floatingNavigation() })
	})
}

func (a *application) contentInsetX() float32 {
	navWidth := 2*metric("Space/4") + uiSpacing.Controls.IconButtonSize
	expanded := metric("Space/8") + navWidth + metric("Space/12")
	return uiSpacing.Main.InsetX + (expanded-uiSpacing.Main.InsetX)*a.navProgress
}

func statusColor(text string) style.Color {
	if strings.Contains(text, "失败") || strings.Contains(text, "错误") || strings.Contains(strings.ToLower(text), "failed") || strings.Contains(text, "Could not") {
		return colorToken("Danger")
	}
	if strings.Contains(text, "成功") || strings.HasPrefix(text, "已") || strings.Contains(text, "已保存") || strings.Contains(text, "saved") || strings.HasPrefix(text, "Connected") {
		return colorToken("Success")
	}
	return colorToken("Secondary")
}

func (a *application) titleBar() {
	ui.Row().Style(style.Height(metric("Layout/TitleBarHeight")), style.NoShrink(true), style.Padding(metric("Space/4"), metric("Space/8")), style.Gap(metric("Space/4")), style.Align(style.Center)).Children(func() {
		navLabel := tr("展开导航")
		if !a.navCollapsed {
			navLabel = tr("收起导航")
		}
		iconButton("panel-left", navLabel).OnClick(func() {
			a.navCollapsed = !a.navCollapsed
			if a.navTarget != nil {
				target := float32(1)
				if a.navCollapsed {
					target = 0
				}
				a.navTarget.Set(target)
			}
			a.bump()
		})
		iconButton("settings", tr("设置")).OnClick(func() {
			a.tab = 3
			if a.settingsTab == 0 {
				a.resetModelSettings()
			}
			a.status = ""
			a.bump()
		})
		ui.Row().Style(style.Grow(1), style.Height(uiSpacing.Controls.IconButtonSize), style.Align(style.Center), style.Gap(metric("Space/8"))).DragWindow().Label(tr("窗口拖动区")).ContextMenu(func(m *ui.Menu) {
			m.Item(tr("最小化")).OnClick(func() {
				if a.window != nil {
					a.window.Minimize()
				}
			})
			m.Item(tr("最大化 / 还原")).OnClick(func() {
				if a.window != nil {
					a.window.ToggleMaximize()
					a.bump()
				}
			})
			m.Separator()
			m.Item(tr("隐藏到托盘")).OnClick(func() {
				if a.window != nil {
					a.window.Close()
				}
			})
		})
		iconButton("minus", tr("最小化")).OnClick(func() {
			if a.window != nil {
				a.window.Minimize()
			}
		})
		icon := "maximize"
		if a.window != nil && a.window.IsMaximized() {
			icon = "restore"
		}
		iconButton(icon, tr("最大化或还原")).OnClick(func() {
			if a.window != nil {
				a.window.ToggleMaximize()
				a.bump()
			}
		})
		iconButton("close", tr("隐藏到托盘")).OnClick(func() {
			if a.window != nil {
				a.window.Close()
			}
		})
	})
}

func (a *application) floatingNavigation() {
	t := minimalTheme()
	size := uiSpacing.Controls.IconButtonSize
	fullWidth := 2*metric("Space/4") + size
	progress := a.navProgress
	nav := ui.Column().Style(
		style.Position(style.Absolute),
		style.Left(metric("Space/8")),
		style.Top(metric("Layout/TitleBarHeight")+metric("Space/8")),
		style.MinWidth(0),
		style.Overflow(style.Clip),
		style.Width(fullWidth*progress),
		style.Translate(-(1-progress)*fullWidth, 0),
		style.Opacity(progress),
		style.Padding(metric("Space/4")),
		style.Gap(uiSpacing.Main.NavGap),
		style.Align(style.Center),
		style.Radius(metric("Radius/Card")),
		style.Background(t.Surface.Alpha(.96)),
		style.Shadow(style.BoxShadow{Y: 4, Blur: 16, Color: colorToken("Shadow").Alpha(.10)}),
	).Label(tr("悬浮导航"))
	nav.Children(func() {
		for i, label := range []string{tr("翻译"), tr("词汇表"), tr("学习")} {
			icon := []string{"translate", "book", "graduation-cap"}[i]
			b := ui.ButtonBase().Label(tr("导航：")+label).Tooltip(tr(label)).Style(style.Width(size), style.Height(size), style.Radius(metric("Radius/Control")))
			color := actionAppearance(b, neutralAction)
			if a.tab == i {
				color = style.Palette.Accent
			}
			b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
			tabIndex := i
			b.OnClick(func() {
				a.tab = tabIndex
				if tabIndex == 2 {
					a.reviewDirty = true
				}
				a.status = ""
				a.bump()
			})
		}
	})
}

func pageHeading(title string, actions func()) {
	ui.Row().Style(style.MinHeight(metric("Control/Height")), style.Align(style.Center), style.Gap(metric("Space/4"))).Children(func() {
		ui.Text(tr(title)).Style(style.FontSize(metric("Type/Title")), style.FontWeight(style.Bold))
		ui.Spacer()
		if actions != nil {
			actions()
		}
	})
}

func (a *application) home() {
	c := ui.Current()
	width := c.Size().Peek().Width
	available := width - a.contentInsetX() - uiSpacing.Main.InsetX
	cardWidth := available
	if available >= metric("Layout/PaneBreakpoint") {
		cardWidth = (available - uiSpacing.Main.HeaderGap) / 2
	}
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(uiSpacing.Main.InsetY, uiSpacing.Main.InsetX, uiSpacing.Main.InsetY, a.contentInsetX())).Children(func() {
		var panes ui.Element
		if available < metric("Layout/PaneBreakpoint") {
			panes = ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Gap(uiSpacing.Main.HeaderGap))
		} else {
			panes = ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Gap(uiSpacing.Main.HeaderGap), style.Align(style.Stretch))
		}
		panes.Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Radius(metric("Radius/Card")), style.Background(style.Palette.Surface), style.Overflow(style.Clip)).Label(tr("翻译输入卡片")).Children(func() {
				a.translationInput(cardWidth)
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0), style.Radius(metric("Radius/Card")), style.Background(colorToken("Panel")), style.Overflow(style.Clip)).Label(tr("译文卡片")).Children(func() {
				ui.Row().Style(style.Position(style.Absolute), style.Top(workspaceHeaderTop()), style.Right(workspaceSideInset()), style.Gap(metric("Space/4")), style.Align(style.Center)).Children(func() {
					label := core.Target(a.input, a.target, a.cfg)
					if a.workspace != nil && a.workspace.target != "" {
						label = a.workspace.target // The displayed result owns its language snapshot.
					}
					targetLanguageSelect(&a.target, label).OnChange(func() {
						if a.workspace != nil {
							a.startWorkspace()
						}
						a.bump()
					})
					if a.workspace != nil {
						iconButton("refresh", tr("重新翻译")).OnClick(func() {
							a.startWorkspace()
							a.bump()
						})
					}
				})
				if a.workspace == nil {
					ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(metric("Space/8"))).Children(func() {
						ui.Box().Style(style.Width(metric("Space/32")), style.Height(metric("Space/32"))).Draw(func(p *ui.Painter, r ui.Rect) {
							drawIcon(p, r, "globe", colorToken("Muted"))
						})
						ui.Text(tr("译文")).Style(style.FontSize(metric("Type/Reading")), style.TextColor(colorToken("Muted")))
					})
				} else {
					a.workspace.availableWidth = available
					if available >= metric("Layout/PaneBreakpoint") {
						a.workspace.availableWidth = (available - uiSpacing.Main.HeaderGap) / 2
					}
					a.workspace.view()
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

func (a *application) translationInput(cardWidth float32) {
	t := minimalTheme()
	// The input and result share one header row, text inset and action footer.
	// Keeping the three measures in one place prevents the two columns from
	// drifting apart as the surrounding spacing theme changes.
	root := ui.Box().Style(style.Grow(1), style.MinHeight(metric("Layout/ComposerMinHeight")), style.Radius(t.Radius), style.Background(style.Transparent))
	dragOver := ui.NewSignal(false)
	root.OnFileDrop(func(files []string) {
		a.loadInputImageFiles(files)
	})
	root.OnFileDragOver(func(over bool) {
		dragOver.Set(over)
	})
	root.Children(func() {
		hasImages := len(a.inputImages) > 0
		top := workspaceContentTop()
		if hasImages {
			top = workspaceHeaderTop() + metric("Layout/InputImageSize") + metric("Space/12")
		}
		inputField := textArea(&a.input, a.inputPlaceholder())
		inputField.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyV && k.Mods == ui.Ctrl {
				return a.pasteInputImage(false)
			}
			return false
		})
		input := inputField.Style(
			style.Width(style.Fill), style.Height(style.Fill),
			style.Padding(top, workspaceSideInset(), workspaceFooterHeight(), workspaceSideInset()),
			style.FontSize(metric("Type/Reading")),
			style.Dynamic(func() style.Attr {
				if dragOver.Get() {
					return style.Background(t.SurfaceHover)
				}
				return style.Background(t.Background)
			}),
		).Label(tr("待翻译文本"))
		input.OnChange(func() {
			if len(a.inputImages) > 0 && core.HasText(a.input) {
				a.clearInputImages()
			}
			a.bump()
		})
		if hasImages {
			stripWidth := max(1, cardWidth-2*workspaceSideInset()-uiSpacing.Controls.IconButtonSize-metric("Space/8"))
			images := a.inputImages
			ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Position(style.Absolute), style.Left(workspaceSideInset()), style.Top(workspaceHeaderTop()), style.Width(stripWidth), style.Height(metric("Layout/InputImageSize")), style.Gap(metric("Space/8"))).Children(func() {
				for i, image := range images {
					a.inputImageThumb(i, image)
				}
			})
		}
		iconButton("hand", tr("清空")).Style(style.Position(style.Absolute), style.Top(workspaceHeaderTop()), style.Right(workspaceSideInset())).Disabled(!core.HasText(a.input) && len(a.inputImages) == 0).OnClick(func() {
			a.input = ""
			a.clearInputImages()
			a.bump()
		})
		ui.Row().Style(style.Position(style.Absolute), style.Right(workspaceSideInset()), style.Bottom(workspaceFooterBottom()), style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
			iconButton("image", tr("选择图片")).OnClick(func() {
				a.openInputImageDialog()
			})
			primaryIconButton("arrow", tr("开始翻译")).Disabled(!core.HasText(a.input) && len(a.inputImages) == 0).OnClick(func() {
				a.startWorkspace()
				a.bump()
			})
		})
	})
}

func (a *application) inputImageThumb(index int, image inputImage) {
	thumb := metric("Layout/InputImageSize")
	hovered := ui.NewSignal(false)
	item := ui.Box().Style(style.Width(thumb), style.Height(thumb), style.Radius(metric("Radius/Card")), style.Overflow(style.Clip)).
		Label(tr("图片") + " " + fmt.Sprint(index+1))
	item.OnHover(func(inside bool) {
		hovered.Set(inside)
	})
	item.Children(func() {
		ui.Image(image.preview).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
		ui.Dynamic(func() {
			if !hovered.Get() {
				return
			}
			remove := ui.ButtonBase().Label(tr("移除图片")).Tooltip(tr("移除图片")).
				Style(
					style.Width(18), style.Height(18), style.Radius(9),
					style.Position(style.Absolute), style.Top(2), style.Right(2),
					style.Background(colorToken("Panel").Alpha(.94)),
					style.Hover(style.Background(colorToken("Hover"))),
					style.Pressed(style.Background(colorToken("Pressed"))),
					style.FocusVisible(style.Background(colorToken("Hover"))),
				)
			color := colorToken("Text")
			remove.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, "close", color) })
			remove.OnClick(func() {
				a.removeInputImage(index)
				a.bump()
			})
		})
	})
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

func targetLanguageSelect(value *string, label string) ui.Element {
	return iconSelect(value, core.Languages, "globe", tr("目标语言"), tr("目标语言")+": "+tr(label))
}

func (a *application) pasteInputImage(notify bool) bool {
	data := mygo.Clipboard.ReadImage()
	if len(data) == 0 {
		if notify {
			a.status = tr("剪贴板中没有图片")
			a.bump()
		}
		return false
	}
	if err := a.addInputImage(data); err != nil {
		a.status = err.Error()
		a.bump()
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
	a.bump()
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
	a.bump()
	return nil
}

func (a *application) removeInputImage(index int) {
	if index < 0 || index >= len(a.inputImages) {
		return
	}
	a.inputImages = append(a.inputImages[:index], a.inputImages[index+1:]...)
	a.stopWorkspace()
	a.status = ""
	a.bump()
}

func (a *application) clearInputImages() {
	a.inputImages = nil
	a.stopWorkspace()
	a.bump()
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
	a.bump()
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
