//go:build windows

package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

func (a *application) settings(c *ui.Context) {
	s := uiSpacing.Main
	ui.Column(c).Grow(1).MinHeight(0).Background(c.Theme().Background).
		Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX(c)).Children(func() {
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			a.settingsRail(c)
			ui.Scroll(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				ui.Column(c).MaxWidth(metric("Layout/SettingsMaxWidth")).
					Padding(metric("Space/12"), metric("Space/24"), metric("Space/24"), metric("Space/24")).
					Gap(metric("Space/24")).Children(func() {
					switch a.settingsTab {
					case 0:
						a.modelSettings(c)
					case 1:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() {
							settingsBreadcrumbBar(c, nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("翻译"), Current: true})
							a.translationSettingsPane(c)
						})
					case 2:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() {
							settingsBreadcrumbBar(c, nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("快捷键"), Current: true})
							a.shortcutSettingsPane(c)
						})
					case 3:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() {
							settingsBreadcrumbBar(c, nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("外观"), Current: true})
							a.appearanceSettingsPane(c)
						})
					case 4:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() {
							settingsBreadcrumbBar(c, nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("更新"), Current: true})
							a.updateSettings(c)
						})
					case 5:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() {
							settingsBreadcrumbBar(c, nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("学习"), Current: true})
							a.studySettingsPane(c)
						})
					}
				})
			})
		})
		a.settingsActions(c)
	})
}

func (a *application) settingsRail(c *ui.Context) {
	ui.Column(c).Width(2*metric("Space/8")+uiSpacing.Controls.IconButtonSize).Shrink(0).Padding(metric("Space/8"), 0).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
		tabs := []struct{ icon, label string }{
			{"sliders", "模型"},
			{"translate", "翻译"},
			{"keyboard", "快捷键"},
			{"palette", "外观"},
			{"download", "更新"},
			{"graduation-cap", "学习"},
		}
		for i, tab := range tabs {
			button := settingsRailButton(c, tab.icon, tr(tab.label), tr("设置：")+tr(tab.label), i == a.settingsTab)
			if button.Clicked() {
				a.settingsTab = i
				if i != 2 {
					a.endShortcutRecording()
				}
				if i == 0 {
					a.resetModelSettings()
				}
				a.status = ""
			}
		}
	})
}

func settingsRailButton(c *ui.Context, icon, tooltip, label string, active bool) ui.Element {
	size := uiSpacing.Controls.IconButtonSize
	b := ui.ButtonBase(c).Label(label).Tooltip(tooltip).Size(size, size).Radius(iconButtonRadius(size))
	color := c.Theme().TextMuted
	if active {
		color = c.Theme().Accent
	} else if b.Pressed() || b.Hovered() || b.FocusVisible() {
		color = c.Theme().Text
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func (a *application) settingsActions(c *ui.Context) {
	ui.Row(c).Justify(ui.End).Gap(metric("Space/8")).Children(func() {
		if a.settingsTab != 4 {
			if settingsPrimaryIconButton(c, "check", tr("保存设置")).Clicked() {
				a.saveSettings()
			}
		}
	})
}

func settingsIconButton(c *ui.Context, icon, label, tooltip string, size float32) ui.Element {
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(tooltip)).Size(size, size).Radius(iconButtonRadius(size))
	color := c.Theme().TextMuted
	if b.IsDisabled() {
		color = colorToken(c, "Disabled")
	} else if b.Pressed() {
		b.Background(c.Theme().SurfacePressed)
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(c.Theme().SurfaceHover)
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func settingsPrimaryIconButton(c *ui.Context, icon, label string) ui.Element {
	size := uiSpacing.Controls.IconButtonSize
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).Size(size, size).Radius(iconButtonRadius(size))
	color := c.Theme().AccentText
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, c.Theme().Accent, iconButtonRadius(size))
	})
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func settingsIconToggle(c *ui.Context, value *bool, icon, label string, size float32) ui.Element {
	b := ui.CheckboxBase(c, value).Label(tr(label)).Tooltip(tr(label)).Size(size, size).Radius(iconButtonRadius(size))
	color := c.Theme().TextMuted
	if *value {
		color = c.Theme().AccentText
		b.Background(c.Theme().Accent)
	} else if b.Pressed() {
		b.Background(c.Theme().SurfacePressed)
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(c.Theme().SurfaceHover)
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func settingsIcon(c *ui.Context, icon, tooltip string) ui.Element {
	return ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).Tooltip(tr(tooltip)).
		Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, c.Theme().TextMuted) })
}

func settingsRow(c *ui.Context, icon, tooltip string, body func()) {
	ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
		settingsIcon(c, icon, tooltip)
		body()
	})
}

func settingsToggleRow(c *ui.Context, icon, label string, body func()) {
	ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
		settingsIcon(c, icon, label)
		ui.Text(c, tr(label)).FontSize(metric("Type/Body")).TextColor(c.Theme().TextMuted).SingleLine().Shrink(0)
		body()
	})
}

func settingsFieldHeading(c *ui.Context, icon, label string) {
	ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
		settingsIcon(c, icon, label)
		ui.Text(c, tr(label)).FontSize(metric("Type/Body")).TextColor(c.Theme().TextMuted).SingleLine().Shrink(0)
	})
}

func settingsFieldBody(c *ui.Context, body func()) {
	ui.Row(c).Padding(0, 0, 0, metric("Icon/Size")+metric("Space/12")).Children(body)
}

// settingsStackedRow puts its label above the control so fields share the
// same left edge whether or not their label is shown.
func settingsStackedRow(c *ui.Context, icon, label string, body func()) {
	ui.Column(c).Gap(metric("Space/4")).Children(func() {
		settingsFieldHeading(c, icon, label)
		settingsFieldBody(c, body)
	})
}

// settingsGridRow is a wrapping form cell: it keeps a comfortable minimum
// width, grows with the available row, and never stretches into a full-width
// single-line field.
func settingsGridRow(c *ui.Context, icon, tooltip string, body func()) {
	ui.Column(c).Grow(1).MinWidth(metric("Layout/SettingsSideMinWidth")).MaxWidth(metric("Layout/SettingsSideMaxWidth")).Gap(metric("Space/4")).Children(func() {
		settingsFieldHeading(c, icon, tooltip)
		settingsFieldBody(c, body)
	})
}

func (a *application) settingsTextField(c *ui.Context, value *string, placeholder, label string, tooltip ...string) ui.Element {
	s := uiSpacing.Controls
	tip := label
	if len(tooltip) > 0 && tooltip[0] != "" {
		tip = tooltip[0]
	}
	input := ui.TextInputBase(c, value).Placeholder(tr(placeholder)).Padding(s.InputY, s.InputX).
		Background(colorToken(c, "Panel")).Radius(metric("Radius/Control")).FocusRing(false).
		Label(tr(label)).Tooltip(tr(tip))
	if input.Hovered() || input.Focused() {
		input.Background(c.Theme().SurfaceHover)
	}
	return input
}

func settingsAdaptiveWidth(c *ui.Context, text string, minWidth, maxWidth float32) float32 {
	if text == "" {
		text = " "
	}
	measured, _ := c.MeasureText(0, ui.Span{Text: text, Font: c.Theme().Font, Size: metric("Type/Body")})
	width := measured + 2*uiSpacing.Controls.InputX + 16
	return min(max(width, minWidth), maxWidth)
}

func settingsAdaptiveSelect(c *ui.Context, value *string, options []string, labels map[string]string, minWidth, maxWidth float32, caption ...string) ui.Element {
	display := tr(*value)
	if labels != nil {
		if label, ok := labels[*value]; ok {
			display = label
		}
	}
	if len(caption) > 0 && caption[0] != "" {
		display = caption[0]
	}
	return formSelectLabeled(c, value, options, labels, caption...).
		Width(settingsAdaptiveWidth(c, display, minWidth, maxWidth))
}

// Long-form settings fields start compact, grow with their content, and stop
// at a readable maximum instead of stretching across the pane.
func (a *application) settingsAdaptiveTextField(c *ui.Context, value *string, placeholder, label string, minWidth, maxWidth float32, tooltip ...string) ui.Element {
	shown := *value
	if shown == "" {
		shown = tr(placeholder)
	}
	return a.settingsTextField(c, value, placeholder, label, tooltip...).
		Width(settingsAdaptiveWidth(c, shown, minWidth, maxWidth))
}

func (a *application) settingsAdaptiveSecretField(c *ui.Context, value *string, label string, visible bool, minWidth, maxWidth float32) ui.Element {
	shown := *value
	if !visible {
		shown = strings.Repeat("•", utf8.RuneCountInString(shown))
	}
	input := a.settingsTextField(c, value, "", label)
	if !visible {
		input = input.Password()
	}
	return input.Width(settingsAdaptiveWidth(c, shown, minWidth, maxWidth))
}

func settingsDivider(c *ui.Context) {
	ui.Box(c).Height(1).Background(colorToken(c, "Rule"))
}

type settingsCrumb struct {
	Label   string
	Current bool
	Action  func()
}

// settingsBreadcrumbBar makes the settings hierarchy explicit. Parent pages
// also get a plain back icon, so either breadcrumb links or the back control
// can return the user to the previous level.
func settingsBreadcrumbBar(c *ui.Context, parent func(), crumbs ...settingsCrumb) {
	ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).MinHeight(metric("Control/MinHitHeight")).Children(func() {
		if parent != nil {
			if settingsIconButton(c, "back", tr("返回上一级"), tr("返回上一级"), 24).Clicked() {
				parent()
			}
		}
		for i, crumb := range crumbs {
			if i > 0 {
				ui.Text(c, "/").FontSize(metric("Type/Caption")).TextColor(colorToken(c, "Muted")).Shrink(0)
			}
			if crumb.Current {
				ui.Text(c, crumb.Label).FontSize(metric("Type/Caption")).Bold().
					TextColor(colorToken(c, "Text")).SingleLine()
				continue
			}
			if crumb.Action == nil {
				ui.Text(c, crumb.Label).FontSize(metric("Type/Caption")).TextColor(colorToken(c, "Muted")).SingleLine()
				continue
			}
			b := ui.ButtonBase(c).Label(crumb.Label).FontSize(metric("Type/Caption")).
				Padding(metric("Space/4"), metric("Space/4")).Radius(metric("Radius/Control")).
				TextColor(colorToken(c, "Muted"))
			if b.Pressed() {
				b.Background(colorToken(c, "Pressed"))
			} else if b.Hovered() || b.FocusVisible() {
				b.Background(colorToken(c, "Hover"))
			}
			b.Children(func() {
				ui.Text(c, crumb.Label).FontSize(metric("Type/Caption")).SingleLine()
			})
			if b.Clicked() {
				crumb.Action()
			}
		}
	})
}

func settingsPickerRow(c *ui.Context, icon, title, subtitle, label string, activate func()) {
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).WidthPercent(100).
		Padding(metric("Space/4"), metric("Space/8")).Radius(metric("Radius/Control")).
		Gap(metric("Space/8")).AlignItems(ui.Center)
	if b.Pressed() {
		b.Background(c.Theme().SurfacePressed)
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(c.Theme().SurfaceHover)
	}
	b.Children(func() {
		ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).
			Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, c.Theme().TextMuted) })
		ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/1")).Children(func() {
			ui.Text(c, title).FontSize(metric("Type/Body")).TextColor(c.Theme().Text).SingleLine()
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(metric("Type/Caption")).
					TextColor(c.Theme().TextMuted).SingleLine()
			}
		})
	})
	if b.Clicked() {
		activate()
	}
}

func settingsPickerListHeight(c *ui.Context) float32 {
	_, height := c.Size()
	return max(200, min(560, height-240))
}

func (a *application) translationSettingsPane(c *ui.Context) {
	settingsStackedRow(c, "translate", tr("首选语言"), func() {
		settingsAdaptiveSelect(c, &a.draft.PrimaryLanguage, core.Languages[1:], nil, 160, 260).
			Label(tr("首选语言")).Tooltip(tr("首选语言"))
	})
	settingsStackedRow(c, "globe", tr("第二语言"), func() {
		settingsAdaptiveSelect(c, &a.draft.SecondaryLanguage, core.Languages[1:], nil, 160, 260).
			Label(tr("第二语言")).Tooltip(tr("第二语言"))
	})
	settingsDivider(c)
	settingsToggleRow(c, "cursor", tr("是否自动划词"), func() {
		settingsIconToggle(c, &a.draft.AutoCapture, "cursor", tr("是否自动划词"), uiSpacing.Controls.IconButtonSize)
	})
	settingsToggleRow(c, "layers", tr("是否附带上下文"), func() {
		settingsIconToggle(c, &a.draft.IncludeContext, "layers", tr("是否附带上下文"), uiSpacing.Controls.IconButtonSize)
	})
	settingsRow(c, "filter", tr("排除应用"), func() {
		a.settingsAdaptiveTextField(c, &a.draft.ExcludedApps, "app.exe, other.exe", tr("排除应用"), 180, 420)
	})
}

func (a *application) shortcutSettingsPane(c *ui.Context) {
	settingsRow(c, "keyboard", tr("全局快捷键"), func() {
		a.shortcutRecordField(c, shortcutRecordSelection, &a.draft.Shortcut, "Ctrl+Alt+T", tr("全局快捷键"), 160, 300,
			tr("划词翻译"))
	})
	settingsRow(c, "screenshot", tr("截图翻译快捷键"), func() {
		a.shortcutRecordField(c, shortcutRecordScreenshot, &a.draft.ScreenshotShortcut, "Ctrl+Alt+S", tr("截图翻译快捷键"), 160, 300,
			tr("留空可禁用截图翻译快捷键"))
	})
	settingsToggleRow(c, "power", tr("是否开机启动"), func() {
		if settingsIconToggle(c, &a.openAtLogin, "power", tr("是否开机启动"), uiSpacing.Controls.IconButtonSize).Changed() {
			if err := mygo.App.SetOpenAtLogin(a.openAtLogin); err != nil {
				a.openAtLogin = !a.openAtLogin
				a.status = tr("开机启动设置失败：") + err.Error()
			}
		}
	})
}

func (a *application) appearanceSettingsPane(c *ui.Context) {
	settingsRow(c, "globe", tr("界面语言"), func() {
		settingsAdaptiveSelect(c, &a.draft.UILanguage, []string{"system", "zh-CN", "en"}, nil, 160, 240).
			Label(tr("界面语言")).Tooltip(tr("界面语言"))
	})
	settingsRow(c, "palette", tr("应用主题"), func() {
		settingsAdaptiveSelect(c, &a.draft.Appearance, []string{"跟随系统", "浅色", "深色"}, nil, 160, 240).
			Label(tr("应用主题")).Tooltip(tr("应用主题"))
	})
	settingsDivider(c)
	settingsToggleRow(c, "window", tr("是否记住浮窗位置与尺寸"), func() {
		settingsIconToggle(c, &a.draft.RememberPopupPosition, "window", tr("是否记住浮窗位置与尺寸"), uiSpacing.Controls.IconButtonSize)
	})
}

func (a *application) studySettingsPane(c *ui.Context) {
	newOptions := []string{"0", "1", "2", "3", "5", "8", "10", "15", "20"}
	newValue := fmt.Sprint(a.draft.Review.NewPerDay)
	settingsRow(c, "graduation-cap", tr("每日新词数量"), func() {
		settingsAdaptiveSelect(c, &newValue, newOptions, nil, 120, 160).
			Label(tr("每日新词数量")).Tooltip(tr("每日新词数量"))
		if n, err := strconv.Atoi(newValue); err == nil {
			a.draft.Review.NewPerDay = n
		}
	})
	sessionOptions := []string{"10", "20", "30", "50", "100", "0"}
	sessionValue := strconv.Itoa(a.draft.Review.SessionSize)
	if sessionValue != "0" && !containsString(sessionOptions, sessionValue) {
		sessionOptions = append([]string{sessionValue}, sessionOptions...)
	}
	sessionLabels := map[string]string{"0": tr("全部")}
	settingsRow(c, "layers", tr("每轮学习数量"), func() {
		settingsAdaptiveSelect(c, &sessionValue, sessionOptions, sessionLabels, 120, 160).
			Label(tr("每轮学习数量")).Tooltip(tr("每轮学习数量"))
		if n, err := strconv.Atoi(sessionValue); err == nil {
			a.draft.Review.SessionSize = n
		}
	})
	audioOptions := []string{"0", "20", "40", "60", "80", "100"}
	audioValue := strconv.Itoa(a.draft.Review.AudioVolume)
	if !containsString(audioOptions, audioValue) {
		audioOptions = append([]string{audioValue}, audioOptions...)
	}
	audioLabels := map[string]string{"0": tr("静音")}
	for _, option := range audioOptions {
		if option != "0" {
			audioLabels[option] = option + "%"
		}
	}
	settingsRow(c, "speaker", tr("学习音频音量"), func() {
		settingsAdaptiveSelect(c, &audioValue, audioOptions, audioLabels, 120, 160).
			Label(tr("学习音频音量")).Tooltip(tr("学习音频音量"))
		if n, err := strconv.Atoi(audioValue); err == nil {
			a.draft.Review.AudioVolume = n
		}
	})
	settingsDivider(c)
	ui.Text(c, tr("学习计划按 FSRS 间隔重复算法安排：到期词优先，新词按每日额度从最早收藏的词开始。每轮学习数量控制一次学习包含多少个词，选「全部」则一次完成当日队列；一天可以分成多轮，做完一轮后可以从剩余队列继续下一轮。")).
		FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted"))
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
