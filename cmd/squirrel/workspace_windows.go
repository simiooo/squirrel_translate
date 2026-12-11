//go:build windows

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/native"
	"golang.org/x/image/draw"
)

func (a *application) view(c *ui.Context) {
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
				a.settings(c)
			}
			if r := a.updates.release; r != nil && !(a.tab == 2 && a.settingsTab == 4) {
				ui.Row(c).Padding(6, uiSpacing.Main.InsetX, 6, a.contentInsetX(c)).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf(tr("发现新版本 %s"), r.Version())).FontSize(12)
					if textButton(c, tr("查看更新")).Clicked() {
						a.showUpdates()
					}
				})
			}
			if a.status != "" {
				ui.Text(c, a.status).Label(tr("应用状态")).FontSize(12).TextColor(statusColor(c, a.status)).
					Padding(8, uiSpacing.Main.InsetX, 8, a.contentInsetX(c)).MaxHeight(64).Selectable()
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
	ui.Row(c).Height(metric("Layout/TitleBarHeight")).Shrink(0).Padding(4, metric("Space/8")).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
		navLabel := tr("展开导航")
		if !a.navCollapsed {
			navLabel = tr("收起导航")
		}
		if iconButton(c, "panel-left", navLabel).Clicked() {
			a.navCollapsed = !a.navCollapsed
		}
		if iconButton(c, "settings", tr("设置")).Clicked() {
			a.tab = 2
			a.status = ""
		}
		ui.Row(c).Grow(1).Height(28).AlignItems(ui.Center).Gap(metric("Space/8")).DragWindow().Label(tr("窗口拖动区")).ContextMenu(func(m *ui.Menu) {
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
		Radius(metric("Radius/Card")).Background(t.Surface.Alpha(.96)).Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, .10)).Children(func() {
		for i, label := range []string{tr("翻译"), tr("词汇表")} {
			icon := []string{"translate", "book"}[i]
			b := ui.ButtonBase(c).Label(tr("导航：")+label).Tooltip(tr(label)).Size(size, size).Radius(metric("Radius/Control"))
			color := actionAppearance(c, b, neutralAction)
			if a.tab == i {
				color = colorToken(c, "ActiveText")
				bg := "Active"
				if b.Hovered() {
					bg = "ActiveHover"
				}
				b.Background(colorToken(c, bg))
			}
			b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
			if b.Clicked() {
				a.tab = i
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
	ui.Column(c).Grow(1).MinHeight(0).Padding(uiSpacing.Main.InsetY, uiSpacing.Main.InsetX, uiSpacing.Main.InsetY, a.contentInsetX(c)).Children(func() {
		var panes ui.Element
		if available < metric("Layout/PaneBreakpoint") {
			panes = ui.Column(c).Grow(1).MinHeight(0).Gap(uiSpacing.Main.HeaderGap)
		} else {
			panes = ui.Row(c).Grow(1).MinHeight(0).Gap(uiSpacing.Main.HeaderGap).AlignItems(ui.Stretch)
		}
		panes.Children(func() {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip().Label(tr("翻译输入卡片")).Children(func() {
				a.translationInput(c)
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip().Label(tr("译文卡片")).Children(func() {
				ui.Row(c).Absolute().Top(metric("Space/12")).Right(metric("Space/12")).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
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
					ui.Column(c).Grow(1).AlignItems(ui.Center).Justify(ui.Center).Gap(6).Children(func() {
						ui.Box(c).Size(32, 32).Radius(999).Background(c.Theme().Background).Draw(func(p *ui.Painter, r ui.Rect) {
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

func (a *application) translationInput(c *ui.Context) {
	t := minimalTheme(c)
	root := ui.Box(c).Grow(1).MinHeight(40).Radius(t.Radius).Background(ui.Transparent)
	if files := root.DroppedFiles(); len(files) > 0 {
		a.loadInputImageFiles(files)
	}
	dragOver := root.FileDragOver()
	root.Children(func() {
		formSelect(c, &a.mode, core.Modes).Label(tr("翻译模式")).Absolute().Left(metric("Space/12") - uiSpacing.Controls.SelectX).Top(metric("Space/12")).MinWidth(0)
		top := metric("Space/12") + metric("Control/Height") + metric("Space/4")
		if a.inputImagePreview != nil {
			top += 72
		}
		input := textArea(c, &a.input, a.inputPlaceholder()).Fill().Padding(top, metric("Space/12"), 44, 44).FontSize(metric("Type/Reading")).Label(tr("待翻译文本"))
		if dragOver {
			input.Background(t.SurfaceHover)
		}
		input.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyV && k.Mods == ui.Ctrl {
				return a.pasteInputImage(false)
			}
			return false
		})
		if input.Changed() && len(a.inputImagePNG) > 0 && core.HasText(a.input) {
			a.clearInputImage()
		}
		if a.inputImagePreview != nil {
			ui.Row(c).Absolute().Left(metric("Space/12")).Top(metric("Space/12") + metric("Control/Height") + metric("Space/4")).Padding(4).Gap(4).AlignItems(ui.Center).Radius(t.Radius).Background(t.Background.Alpha(.94)).Children(func() {
				ui.Image(c, a.inputImagePreview).Size(56, 56).Fit(ui.Contain)
				if iconButton(c, "close", tr("移除图片")).Clicked() {
					a.clearInputImage()
				}
			})
		}
		if iconButton(c, "hand", tr("清空"), 24).Absolute().Top(metric("Space/8")).Right(metric("Space/8")).Disabled(!core.HasText(a.input) && len(a.inputImagePNG) == 0).Clicked() {
			a.input = ""
			a.clearInputImage()
		}
		ui.Row(c).Absolute().Right(metric("Space/12")).Bottom(metric("Space/12")).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
			if iconButton(c, "image", tr("选择图片")).Clicked() {
				a.openInputImageDialog()
			}
			if primaryIconButton(c, "arrow", tr("开始翻译")).Disabled(!core.HasText(a.input) && len(a.inputImagePNG) == 0).Clicked() {
				a.startWorkspace()
			}
		})
	})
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
	if err := a.setInputImage(data); err != nil {
		a.status = err.Error()
		return true
	}
	return true
}

func (a *application) openInputImageDialog() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.window,
			Title:   tr("选择图片"),
			Filters: []mygo.FileFilter{{Name: tr("图片"), Extensions: []string{"png", "jpg", "jpeg", "webp", "bmp", "gif"}}},
		})
		if err != nil || len(paths) == 0 || a.window == nil || a.window.IsDestroyed() {
			return
		}
		a.window.Update(func() { a.loadInputImageFiles(paths) })
	}()
}

func (a *application) loadInputImageFiles(paths []string) {
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || info.Size() > maxInputImageBytes {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if err := a.setInputImage(data); err == nil {
			return
		}
	}
	a.status = tr("请选择有效的图片文件")
}

func (a *application) setInputImage(data []byte) error {
	pngBytes, preview, err := normalizeInputImage(data)
	if err != nil {
		return err
	}
	if a.workspace != nil {
		a.stopSpeech(a.workspace)
		a.workspace.closed = true
		a.workspace.cancel()
		a.workspace = nil
	}
	a.input = ""
	a.inputImagePNG = pngBytes
	a.inputImagePreview = preview
	a.status = ""
	return nil
}

func (a *application) clearInputImage() {
	a.inputImagePNG = nil
	a.inputImagePreview = nil
}

const (
	maxInputImageBytes  = 20 << 20
	maxInputImageEdge   = 2560
	maxInputImagePixels = 40_000_000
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
	if len(a.inputImagePNG) > 0 {
		x, y := native.Cursor()
		a.openImageTranslation(a.inputImagePNG, core.Rect{X: x, Y: y, Width: 1, Height: 1}, a.target, tr("图片输入"))
		return
	}
	if !core.HasText(a.input) {
		return
	}
	if a.workspace != nil {
		a.stopSpeech(a.workspace)
		a.workspace.closed = true
		a.workspace.cancel()
	}
	s := &translation{app: a, window: a.window, embedded: true, selection: core.Selection{Text: limitText(a.input, 12000), Locale: native.Locale(), Source: "手动输入"},
		modeChoice: a.mode, targetChoice: a.target, includeContext: a.cfg.IncludeContext, demo: a.demo, cancel: func() {}}
	a.workspace = s
	s.run()
}

func (a *application) settings(c *ui.Context) {
	t := minimalTheme(c)
	s := uiSpacing.Main
	ui.Column(c).Grow(1).MinHeight(0).Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX(c)).Gap(s.HeaderGap).Children(func() {
		pageHeading(c, tr("设置"), nil)
		ui.Row(c).AlignSelf(ui.Start).Padding(3).Gap(2).Radius(metric("Radius/Card")).Background(t.Background).Children(func() {
			for i, label := range []string{tr("模型"), tr("翻译"), tr("快捷键"), tr("外观"), tr("更新")} {
				b := textButton(c, label).Label(tr("设置：")+label).Padding(4, 10).MinHeight(28).Radius(metric("Radius/Control"))
				if i == a.settingsTab {
					bg := "Active"
					if b.Hovered() {
						bg = "ActiveHover"
					}
					b.TextColor(colorToken(c, "ActiveText")).Background(colorToken(c, bg)).Bold()
				}
				if b.Clicked() {
					a.settingsTab = i
				}
			}
		})
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).MaxWidth(metric("Layout/SettingsMaxWidth")).Gap(s.SectionGap).Children(func() {
				section := func(title string, body func()) {
					ui.Column(c).Gap(8).Children(func() {
						sectionTitle(c, title)
						surfaceCard(c, 12, body)
					})
				}
				switch a.settingsTab {
				case 4:
					section(tr("软件更新"), func() { a.updateSettings(c) })
				case 0:
					section(tr("连接"), func() {
						formRow(c, tr("接口"), func() { field(c, &a.draft.Endpoint, "https://api.example.com/v1").Label(tr("API 地址")).Grow(1) })
						formRow(c, tr("模型"), func() { field(c, &a.draft.Model, tr("模型名称")).Label(tr("模型名称")).Grow(1) })
						formRow(c, "API Key", func() { field(c, &a.keyDraft, "").Password().Label("API Key").Grow(1) })
					})
					section(tr("生成"), func() {
						a.modelSettings(c)
						ui.Row(c).Margin(0, -uiSpacing.Controls.ButtonX).Children(func() {
							disclosure(c, tr("连接选项"), &a.advanced)
						})
						if a.advanced {
							formRow(c, tr("超时（秒）"), func() { field(c, &a.timeoutDraft, "90").Label(tr("请求超时")).Grow(1) })
							formRow(c, tr("输出格式"), func() {
								formSelect(c, &a.draft.StructuredMode, []string{"prompt", "json_object", "json_schema"}).Label(tr("结构化输出")).Grow(1)
							})
						}
					})
				case 1:
					section(tr("语言"), func() {
						formRow(c, tr("首选语言"), func() { formSelect(c, &a.draft.PrimaryLanguage, core.Languages[1:]).Label(tr("首选语言")).Grow(1) })
						formRow(c, tr("第二语言"), func() {
							formSelect(c, &a.draft.SecondaryLanguage, core.Languages[1:]).Label(tr("第二语言")).Grow(1)
						})
					})
					section(tr("划词"), func() {
						check(c, &a.draft.AutoCapture, tr("自动划词"))
						check(c, &a.draft.IncludeContext, tr("附带上下文"))
						formRow(c, tr("排除应用"), func() { field(c, &a.draft.ExcludedApps, "app.exe, other.exe").Label(tr("排除应用")).Grow(1) })
					})
				case 2:
					section(tr("快捷键与启动"), func() {
						formRow(c, tr("划词翻译"), func() { field(c, &a.draft.Shortcut, "Ctrl+Alt+T").Label(tr("全局快捷键")).Grow(1) })
						formRow(c, tr("截图翻译"), func() { field(c, &a.draft.ScreenshotShortcut, "Ctrl+Alt+S").Label(tr("截图翻译快捷键")).Grow(1) })
						ui.Text(c, tr("留空可禁用截图翻译快捷键")).FontSize(12).TextColor(colorToken(c, "Muted"))
						if check(c, &a.openAtLogin, tr("开机启动")).Changed() {
							if err := mygo.App.SetOpenAtLogin(a.openAtLogin); err != nil {
								a.openAtLogin = !a.openAtLogin
								a.status = tr("开机启动设置失败：") + err.Error()
							}
						}
					})
				case 3:
					section(tr("语言"), func() {
						formRow(c, tr("界面语言"), func() {
							formSelect(c, &a.draft.UILanguage, []string{"system", "zh-CN", "en"}).Label(tr("界面语言")).Grow(1)
						})
						ui.Text(c, tr("保存后应用界面语言；不影响翻译目标语言")).FontSize(12).TextColor(colorToken(c, "Muted"))
					})
					section(tr("主题"), func() {
						formRow(c, tr("外观"), func() {
							formSelect(c, &a.draft.Appearance, []string{"跟随系统", "浅色", "深色"}).Label(tr("应用主题")).Grow(1)
						})
						ui.Text(c, tr("窗口与浮层使用同一主题")).FontSize(12).TextColor(colorToken(c, "Muted"))
					})
					section(tr("窗口"), func() {
						check(c, &a.draft.RememberPopupPosition, tr("记住浮窗位置与尺寸"))
					})
				}
			})
		})
		ui.Row(c).Justify(ui.End).Gap(metric("Space/8")).Children(func() {
			if a.settingsTab != 4 && primaryButton(c, tr("保存")).Label(tr("保存设置")).Clicked() {
				a.saveSettings()
			}
			if a.settingsTab == 0 && textButton(c, tr("测试连接")).Tooltip(tr("使用已保存配置发送测试请求")).Disabled(a.busy).Clicked() {
				a.testConnection()
			}
		})
	})
}

func (a *application) vocabulary(c *ui.Context) {
	w, _ := c.Size()
	compact := w < metric("Layout/CompactBreakpoint")
	s := uiSpacing.Main
	ui.Column(c).Grow(1).MinHeight(0).Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX(c)).Gap(s.HeaderGap).Children(func() {
		pageHeading(c, tr("词汇表"), func() {
			ui.Text(c, fmt.Sprintf(tr("%d 条"), len(a.entries))).FontSize(12).TextColor(colorToken(c, "Muted"))
			if textButton(c, tr("导出")).Label(tr("导出 JSON")).Clicked() {
				p := filepath.Join(a.store.Dir, "vocabulary-export.json")
				if err := a.store.Export(p); err != nil {
					a.status = err.Error()
				} else {
					a.status = tr("已导出：") + p
				}
			}
		})
		field(c, &a.search, tr("搜索词汇")).Label(tr("搜索词汇")).MaxWidth(metric("Layout/SearchWidth"))
		var selected *core.Entry
		for i := range a.entries {
			if a.entries[i].ID == a.selectedEntry {
				selected = &a.entries[i]
				break
			}
		}
		if selected == nil {
			a.vocabDetail = false
		}
		ui.Row(c).Grow(1).MinHeight(0).Gap(s.HeaderGap).AlignItems(ui.Stretch).Children(func() {
			if !compact || !a.vocabDetail {
				list := ui.Column(c).Grow(1).MinHeight(0).Padding(6).Gap(2).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip()
				if !compact {
					list.Width(metric("Layout/VocabularyListWidth")).Basis(metric("Layout/VocabularyListWidth")).MinWidth(metric("Layout/VocabularyListWidth")).Grow(0).Shrink(0)
				}
				list.Children(func() {
					ui.Scroll(c).Grow(1).MinHeight(0).Gap(2).Children(func() {
						count := 0
						for _, e := range a.entries {
							hay := e.Word + " " + e.Note
							for _, sense := range e.Definition.Senses {
								hay += " " + sense.Meaning
							}
							if !strings.Contains(strings.ToLower(hay), strings.ToLower(a.search)) {
								continue
							}
							count++
							b := ui.ButtonBase(c).Key(e.ID).Label(tr("词条：") + e.Word).Padding(10).Radius(metric("Radius/Control")).Justify(ui.Start)
							color := selectedAppearance(c, b, selected != nil && e.ID == selected.ID)
							secondary := colorToken(c, "Secondary")
							if selected != nil && e.ID == selected.ID {
								secondary = colorToken(c, "SelectionText")
							}
							b.Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
									ui.Text(c, e.Word).FontSize(13).TextColor(color).SingleLine()
									if e.Definition.Pronunciation != "" {
										ui.Text(c, e.Definition.Pronunciation).FontSize(12).TextColor(secondary).SingleLine()
									}
									if len(e.Definition.Senses) > 0 {
										ui.Text(c, e.Definition.Senses[0].Meaning).FontSize(12).FontWeight(400).TextColor(secondary).SingleLine()
									}
								})
							})
							if b.Clicked() {
								a.stopSpeech(a.selectedEntry)
								a.selectedEntry = e.ID
								a.vocabDetail = true
							}
						}
						if count == 0 {
							ui.Text(c, tr("暂无词汇")).FontSize(12).TextColor(colorToken(c, "Muted")).Padding(12, 8)
						}
					})
				})
			}
			if !compact || a.vocabDetail {
				ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Padding(16).Gap(12).Radius(metric("Radius/Card")).Background(c.Theme().Surface).Clip().Children(func() {
					if compact && iconButton(c, "back", tr("返回词汇列表")).Clicked() {
						a.vocabDetail = false
					}
					if selected == nil {
						ui.Column(c).Grow(1).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Text(c, tr("选择一个词条")).FontSize(12).TextColor(colorToken(c, "Muted"))
						})
						return
					}
					e := *selected
					ui.Scroll(c).Grow(1).MinHeight(0).Gap(12).Children(func() {
						ui.Column(c).Gap(4).Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, e.Word).FontSize(22).Bold().Selectable().Shrink(1).MinWidth(0)
								a.speechButton(c, e.ID, e.Word, e.SourceLanguage, a.window, func(message string) { a.status = message }, 24)
							})
							if e.Definition.Pronunciation != "" {
								ui.Text(c, e.Definition.Pronunciation).TextColor(colorToken(c, "Secondary")).Selectable()
							}
							ui.Text(c, tr(core.ModeLabel(e.LexicalKind()))+" · "+e.SourceLanguage+" → "+e.TargetLanguage).FontSize(12).TextColor(colorToken(c, "Secondary"))
						})
						for _, sense := range e.Definition.Senses {
							ui.Column(c).Gap(4).Children(func() {
								ui.Text(c, sense.PartOfSpeech).FontSize(12).TextColor(colorToken(c, "Muted"))
								ui.Text(c, sense.Meaning).FontSize(15).Selectable()
							})
						}
						if e.Context != "" {
							ui.Text(c, e.Context).FontSize(12).TextColor(colorToken(c, "Secondary")).Selectable()
						}
						if e.Note != "" {
							ui.Text(c, e.Note).FontSize(12).TextColor(colorToken(c, "Secondary")).Selectable()
						}
					})
					ui.Row(c).Gap(8).Children(func() {
						if iconButton(c, "copy", tr("复制")).Clicked() {
							s := translation{dictionary: &e.Definition}
							mygo.Clipboard.WriteText(s.copyText())
							a.status = tr("已复制")
						}
						if textButton(c, tr("浮窗查看")).Clicked() {
							a.openStored(e)
						}
						if e.Definition.Pronunciation == "" && textButton(c, tr("补充音标")).Clicked() {
							a.openStored(e).run()
						}
						ui.Spacer(c)
						if dangerButton(c, tr("移除")).Label(tr("移除词条")).Clicked() {
							a.stopSpeech(e.ID)
							if err := a.store.Remove(e.ID); err != nil {
								a.status = tr("移除失败：") + err.Error()
							} else {
								a.entries, _ = a.store.List()
								a.selectedEntry = ""
								a.vocabDetail = false
								a.status = tr("已从词汇表移除")
								for _, session := range a.sessions {
									if session.window != nil {
										session.window.Invalidate()
									}
								}
							}
						}
					})
				})
			}
		})
	})
}
