//go:build windows

package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

func (a *application) settings() {
	s := uiSpacing.Main
	ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Background(style.Palette.Background), style.Padding(s.InsetY, s.InsetX, s.InsetY, a.contentInsetX())).Children(func() {
		ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			a.settingsRail()
			ui.ScrollView().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.MaxWidth(metric("Layout/SettingsMaxWidth")), style.Padding(metric("Space/12"), metric("Space/24"), metric("Space/24"), metric("Space/24")), style.Gap(metric("Space/24"))).Children(func() {
					switch a.settingsTab {
					case 0:
						a.modelSettings()
					case 1:
						ui.Column().Style(style.Gap(uiSpacing.Main.InlineGap)).Children(func() {
							settingsBreadcrumbBar(nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("翻译"), Current: true})
							a.translationSettingsPane()
						})
					case 2:
						ui.Column().Style(style.Gap(uiSpacing.Main.InlineGap)).Children(func() {
							settingsBreadcrumbBar(nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("快捷键"), Current: true})
							a.shortcutSettingsPane()
						})
					case 3:
						ui.Column().Style(style.Gap(uiSpacing.Main.InlineGap)).Children(func() {
							settingsBreadcrumbBar(nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("外观"), Current: true})
							a.appearanceSettingsPane()
						})
					case 4:
						ui.Column().Style(style.Gap(uiSpacing.Main.InlineGap)).Children(func() {
							settingsBreadcrumbBar(nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("更新"), Current: true})
							a.updateSettings()
						})
					case 5:
						ui.Column().Style(style.Gap(uiSpacing.Main.InlineGap)).Children(func() {
							settingsBreadcrumbBar(nil,
								settingsCrumb{Label: tr("设置")}, settingsCrumb{Label: tr("学习"), Current: true})
							a.studySettingsPane()
						})
					}
				})
			})
		})
		a.settingsActions()
	})
}

func (a *application) settingsRail() {
	ui.Column().Style(style.Width(2*metric("Space/8")+uiSpacing.Controls.IconButtonSize), style.NoShrink(true), style.Padding(metric("Space/8"), 0), style.Gap(metric("Space/4")), style.Align(style.Center)).Children(func() {
		tabs := []struct{ icon, label string }{
			{"sliders", "模型"},
			{"translate", "翻译"},
			{"keyboard", "快捷键"},
			{"palette", "外观"},
			{"download", "更新"},
			{"graduation-cap", "学习"},
		}
		for i, tab := range tabs {
			tabIndex := i
			button := settingsRailButton(tab.icon, tr(tab.label), tr("设置：")+tr(tab.label), tabIndex == a.settingsTab)
			button.OnClick(func() {
				a.settingsTab = tabIndex
				if tabIndex != 2 {
					a.endShortcutRecording()
				}
				if tabIndex == 0 {
					a.resetModelSettings()
				}
				a.status = ""
				a.bump()
			})
		}
	})
}

func settingsRailButton(icon, tooltip, label string, active bool) ui.Element {
	size := uiSpacing.Controls.IconButtonSize
	b := ui.ButtonBase().Label(label).Tooltip(tooltip).Style(
		style.Width(size), style.Height(size),
		style.Radius(iconButtonRadius(size)),
		style.Background(style.Transparent),
	)
	base := style.Palette.TextMuted
	if active {
		base = style.Palette.Accent
	}
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := base
		switch {
		case p.Disabled():
			c = colorToken("Disabled")
		case !active && (p.Pressed() || p.Hovered() || b.FocusVisible()):
			c = style.Palette.Text
		}
		drawIcon(p, r, icon, c)
	})
	return b
}

func (a *application) settingsActions() {
	ui.Row().Style(style.Justify(style.End), style.Gap(metric("Space/8"))).Children(func() {
		if a.settingsTab != 4 {
			settingsPrimaryIconButton("check", tr("保存设置")).OnClick(func() {
				a.saveSettings()
				a.bump()
			})
		}
	})
}

func settingsIconButton(icon, label, tooltip string, size float32) ui.Element {
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).Style(
		style.Width(size), style.Height(size),
		style.Radius(iconButtonRadius(size)),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.FocusVisible(style.Background(style.Palette.SurfaceHover)),
		style.Disabled(style.Background(style.Transparent)),
	)
	color := style.Palette.TextMuted
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := color
		if p.Disabled() {
			c = colorToken("Disabled")
		}
		drawIcon(p, r, icon, c)
	})
	return b
}

func settingsPrimaryIconButton(icon, label string) ui.Element {
	size := uiSpacing.Controls.IconButtonSize
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(size), style.Height(size),
		style.Radius(iconButtonRadius(size)),
		style.Background(style.Palette.Accent),
		style.Hover(style.Background(style.Palette.AccentHover)),
		style.Pressed(style.Background(style.Palette.AccentPressed)),
		style.FocusVisible(style.Background(style.Palette.AccentHover)),
		style.Disabled(style.Background(colorToken("Disabled"))),
	)
	color := style.Palette.AccentText
	b.DrawOver(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, color) })
	return b
}

func settingsIconToggle(value *bool, icon, label string, size float32) ui.Element {
	sig := pointerBool(value)
	b := ui.CheckboxBase(sig).Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(size), style.Height(size),
		style.Radius(iconButtonRadius(size)),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.FocusVisible(style.Background(style.Palette.SurfaceHover)),
		style.Checked(style.Background(style.Palette.Accent)),
	)
	b.OnChange(func() {
		*value = sig.Peek()
		b.Repaint()
	})
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		c := style.Palette.TextMuted
		switch {
		case sig.Peek():
			c = style.Palette.AccentText
		case p.Disabled():
			c = colorToken("Disabled")
		}
		drawIcon(p, r, icon, c)
	})
	return b
}

func settingsIcon(icon, tooltip string) ui.Element {
	return ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size")), style.NoShrink(true)).Tooltip(tr(tooltip)).
		Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, style.Palette.TextMuted) })
}

func settingsRow(icon, tooltip string, body func()) {
	ui.Row().Style(style.Gap(metric("Space/12")), style.Align(style.Center)).Children(func() {
		settingsIcon(icon, tooltip)
		body()
	})
}

func settingsToggleRow(icon, label string, body func()) {
	ui.Row().Style(style.Gap(metric("Space/8")), style.Align(style.Center)).Children(func() {
		settingsIcon(icon, label)
		ui.Text(tr(label)).Style(style.FontSize(metric("Type/Body")), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.NoShrink(true))
		body()
	})
}

func settingsFieldHeading(icon, label string) {
	ui.Row().Style(style.Gap(metric("Space/12")), style.Align(style.Center)).Children(func() {
		settingsIcon(icon, label)
		ui.Text(tr(label)).Style(style.FontSize(metric("Type/Body")), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.NoShrink(true))
	})
}

func settingsFieldBody(body func()) {
	ui.Row().Style(style.Padding(0, 0, 0, metric("Icon/Size")+metric("Space/12"))).Children(body)
}

// settingsStackedRow puts its label above the control so fields share the
// same left edge whether or not their label is shown.
func settingsStackedRow(icon, label string, body func()) {
	ui.Column().Style(style.Gap(metric("Space/4"))).Children(func() {
		settingsFieldHeading(icon, label)
		settingsFieldBody(body)
	})
}

// settingsGridRow is a wrapping form cell: it keeps a comfortable minimum
// width, grows with the available row, and never stretches into a full-width
// single-line field.
func settingsGridRow(icon, tooltip string, body func()) {
	ui.Column().Style(style.Grow(1), style.MinWidth(metric("Layout/SettingsSideMinWidth")), style.MaxWidth(metric("Layout/SettingsSideMaxWidth")), style.Gap(metric("Space/4"))).Children(func() {
		settingsFieldHeading(icon, tooltip)
		settingsFieldBody(body)
	})
}

func (a *application) settingsTextFieldInput(value *string, placeholder, label, tip string) (*ui.TextInputElement, *ui.Signal[string]) {
	s := uiSpacing.Controls
	sig := pointerString(value)
	input := ui.TextInputBase(sig).Placeholder(tr(placeholder))
	input.OnChange(func() { *value = sig.Peek() })
	input.Style(
		style.Padding(s.InputY, s.InputX),
		style.Background(colorToken("Panel")),
		style.Radius(metric("Radius/Control")),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Focused(style.Background(style.Palette.SurfaceHover)),
	).FocusRing(false).Label(tr(label)).Tooltip(tr(tip))
	return input, sig
}

func (a *application) settingsTextField(value *string, placeholder, label string, tooltip ...string) ui.Element {
	tip := label
	if len(tooltip) > 0 && tooltip[0] != "" {
		tip = tooltip[0]
	}
	input, _ := a.settingsTextFieldInput(value, placeholder, label, tip)
	return input.Element
}

func settingsAdaptiveWidth(text string, minWidth, maxWidth float32) float32 {
	if text == "" {
		text = " "
	}
	layout := ui.ShapeText(text, style.Of(style.Font(minimalTheme().Font), style.FontSize(metric("Type/Body"))), 0)
	width := layout.Width + 2*uiSpacing.Controls.InputX + 16
	return min(max(width, minWidth), maxWidth)
}

func settingsAdaptiveSelect(value *string, options []string, labels map[string]string, minWidth, maxWidth float32, caption ...string) ui.Element {
	display := tr(*value)
	if labels != nil {
		if label, ok := labels[*value]; ok {
			display = label
		}
	}
	if len(caption) > 0 && caption[0] != "" {
		display = caption[0]
	}
	return formSelectLabeled(value, options, labels, caption...).
		Style(style.Width(settingsAdaptiveWidth(display, minWidth, maxWidth)))
}

// Long-form settings fields start compact, grow with their content, and stop
// at a readable maximum instead of stretching across the pane.
func (a *application) settingsAdaptiveTextField(value *string, placeholder, label string, minWidth, maxWidth float32, tooltip ...string) ui.Element {
	tip := label
	if len(tooltip) > 0 && tooltip[0] != "" {
		tip = tooltip[0]
	}
	input, sig := a.settingsTextFieldInput(value, placeholder, label, tip)
	return input.Style(style.Width(func() float32 {
		shown := sig.Get()
		if shown == "" {
			shown = tr(placeholder)
		}
		return settingsAdaptiveWidth(shown, minWidth, maxWidth)
	}))
}

func (a *application) settingsAdaptiveSecretField(value *string, label string, visible bool, minWidth, maxWidth float32) ui.Element {
	s := uiSpacing.Controls
	sig := pointerString(value)
	input := ui.TextInputBase(sig).Password(!visible)
	input.OnChange(func() { *value = sig.Peek() })
	input.Style(
		style.Padding(s.InputY, s.InputX),
		style.Background(colorToken("Panel")),
		style.Radius(metric("Radius/Control")),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Focused(style.Background(style.Palette.SurfaceHover)),
		style.Width(func() float32 {
			shown := sig.Get()
			if !visible {
				shown = strings.Repeat("•", utf8.RuneCountInString(shown))
			}
			return settingsAdaptiveWidth(shown, minWidth, maxWidth)
		}),
	).FocusRing(false).Label(tr(label)).Tooltip(tr(label))
	return input.Element
}

func settingsDivider() {
	ui.Box().Style(style.Height(1), style.Background(colorToken("Rule")))
}

type settingsCrumb struct {
	Label   string
	Current bool
	Action  func()
}

// settingsBreadcrumbBar makes the settings hierarchy explicit. Parent pages
// also get a plain back icon, so either breadcrumb links or the back control
// can return the user to the previous level.
func settingsBreadcrumbBar(parent func(), crumbs ...settingsCrumb) {
	ui.Row().Style(style.Gap(metric("Space/4")), style.Align(style.Center), style.MinHeight(metric("Control/MinHitHeight"))).Children(func() {
		if parent != nil {
			settingsIconButton("back", tr("返回上一级"), tr("返回上一级"), 24).OnClick(func() {
				parent()
			})
		}
		for i, crumb := range crumbs {
			if i > 0 {
				ui.Text("/").Style(style.FontSize(metric("Type/Caption")), style.TextColor(colorToken("Muted")), style.NoShrink(true))
			}
			if crumb.Current {
				ui.Text(crumb.Label).Style(style.FontSize(metric("Type/Caption")), style.FontWeight(style.Bold), style.TextColor(colorToken("Text")), style.SingleLine(true))
				continue
			}
			if crumb.Action == nil {
				ui.Text(crumb.Label).Style(style.FontSize(metric("Type/Caption")), style.TextColor(colorToken("Muted")), style.SingleLine(true))
				continue
			}
			b := ui.ButtonBase().Label(crumb.Label).Style(
				style.FontSize(metric("Type/Caption")),
				style.Padding(metric("Space/4"), metric("Space/4")),
				style.Radius(metric("Radius/Control")),
				style.TextColor(colorToken("Muted")),
				style.Hover(style.Background(colorToken("Hover"))),
				style.Pressed(style.Background(colorToken("Pressed"))),
				style.FocusVisible(style.Background(colorToken("Hover"))),
			)
			b.Children(func() {
				ui.Text(crumb.Label).Style(style.FontSize(metric("Type/Caption")), style.SingleLine(true))
			})
			b.OnClick(func() {
				crumb.Action()
			})
		}
	})
}

func settingsPickerRow(icon, title, subtitle, label string, activate func()) {
	b := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).Style(
		style.Width(style.Percent(100)),
		style.Padding(metric("Space/4"), metric("Space/8")),
		style.Radius(metric("Radius/Control")),
		style.Gap(metric("Space/8")),
		style.Align(style.Center),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.FocusVisible(style.Background(style.Palette.SurfaceHover)),
	)
	b.Children(func() {
		ui.Box().Style(style.Width(metric("Icon/Size")), style.Height(metric("Icon/Size")), style.NoShrink(true)).
			Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, style.Palette.TextMuted) })
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(metric("Space/1"))).Children(func() {
			ui.Text(title).Style(style.FontSize(metric("Type/Body")), style.TextColor(style.Palette.Text), style.SingleLine(true))
			if subtitle != "" {
				ui.Text(subtitle).Style(style.FontSize(metric("Type/Caption")), style.TextColor(style.Palette.
					TextMuted), style.SingleLine(true))
			}
		})
	})
	b.OnClick(func() {
		activate()
	})
}

func settingsPickerListHeight() float32 {
	c := ui.Current()
	height := c.Size().Peek().Height
	return max(200, min(560, height-240))
}

func (a *application) translationSettingsPane() {
	settingsStackedRow("translate", tr("首选语言"), func() {
		settingsAdaptiveSelect(&a.draft.PrimaryLanguage, core.Languages[1:], nil, 160, 260).
			Label(tr("首选语言")).Tooltip(tr("首选语言")).OnChange(func() { a.bump() })
	})
	settingsStackedRow("globe", tr("第二语言"), func() {
		settingsAdaptiveSelect(&a.draft.SecondaryLanguage, core.Languages[1:], nil, 160, 260).
			Label(tr("第二语言")).Tooltip(tr("第二语言")).OnChange(func() { a.bump() })
	})
	settingsDivider()
	settingsToggleRow("cursor", tr("是否自动划词"), func() {
		settingsIconToggle(&a.draft.AutoCapture, "cursor", tr("是否自动划词"), uiSpacing.Controls.IconButtonSize).OnChange(func() { a.bump() })
	})
	settingsToggleRow("layers", tr("是否附带上下文"), func() {
		settingsIconToggle(&a.draft.IncludeContext, "layers", tr("是否附带上下文"), uiSpacing.Controls.IconButtonSize).OnChange(func() { a.bump() })
	})
	settingsRow("filter", tr("排除应用"), func() {
		a.settingsAdaptiveTextField(&a.draft.ExcludedApps, "app.exe, other.exe", tr("排除应用"), 180, 420)
	})
}

func (a *application) shortcutSettingsPane() {
	settingsRow("keyboard", tr("全局快捷键"), func() {
		a.shortcutRecordField(shortcutRecordSelection, &a.draft.Shortcut, "Ctrl+Alt+T", tr("全局快捷键"), 160, 300,
			tr("划词翻译"))
	})
	settingsRow("screenshot", tr("截图翻译快捷键"), func() {
		a.shortcutRecordField(shortcutRecordScreenshot, &a.draft.ScreenshotShortcut, "Ctrl+Alt+S", tr("截图翻译快捷键"), 160, 300,
			tr("留空可禁用截图翻译快捷键"))
	})
	settingsToggleRow("power", tr("是否开机启动"), func() {
		settingsIconToggle(&a.openAtLogin, "power", tr("是否开机启动"), uiSpacing.Controls.IconButtonSize).OnChange(func() {
			if err := mygo.App.SetOpenAtLogin(a.openAtLogin); err != nil {
				a.openAtLogin = !a.openAtLogin
				a.status = tr("开机启动设置失败：") + err.Error()
			}
			a.bump()
		})
	})
}

func (a *application) appearanceSettingsPane() {
	settingsRow("globe", tr("界面语言"), func() {
		settingsAdaptiveSelect(&a.draft.UILanguage, []string{"system", "zh-CN", "en"}, nil, 160, 240).
			Label(tr("界面语言")).Tooltip(tr("界面语言")).OnChange(func() { a.bump() })
	})
	settingsRow("palette", tr("应用主题"), func() {
		settingsAdaptiveSelect(&a.draft.Appearance, []string{"跟随系统", "浅色", "深色"}, nil, 160, 240).
			Label(tr("应用主题")).Tooltip(tr("应用主题")).OnChange(func() { a.bump() })
	})
	settingsDivider()
	settingsToggleRow("window", tr("是否记住浮窗位置与尺寸"), func() {
		settingsIconToggle(&a.draft.RememberPopupPosition, "window", tr("是否记住浮窗位置与尺寸"), uiSpacing.Controls.IconButtonSize).OnChange(func() { a.bump() })
	})
}

func (a *application) studySettingsPane() {
	newOptions := []string{"0", "1", "2", "3", "5", "8", "10", "15", "20"}
	newValue := fmt.Sprint(a.draft.Review.NewPerDay)
	settingsRow("graduation-cap", tr("每日新词数量"), func() {
		settingsAdaptiveSelect(&newValue, newOptions, nil, 120, 160).
			Label(tr("每日新词数量")).Tooltip(tr("每日新词数量")).OnChange(func() {
			if n, err := strconv.Atoi(newValue); err == nil {
				a.draft.Review.NewPerDay = n
			}
			a.bump()
		})
	})
	sessionOptions := []string{"10", "20", "30", "50", "100", "0"}
	sessionValue := strconv.Itoa(a.draft.Review.SessionSize)
	if sessionValue != "0" && !containsString(sessionOptions, sessionValue) {
		sessionOptions = append([]string{sessionValue}, sessionOptions...)
	}
	sessionLabels := map[string]string{"0": tr("全部")}
	settingsRow("layers", tr("每轮学习数量"), func() {
		settingsAdaptiveSelect(&sessionValue, sessionOptions, sessionLabels, 120, 160).
			Label(tr("每轮学习数量")).Tooltip(tr("每轮学习数量")).OnChange(func() {
			if n, err := strconv.Atoi(sessionValue); err == nil {
				a.draft.Review.SessionSize = n
			}
			a.bump()
		})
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
	settingsRow("speaker", tr("学习音频音量"), func() {
		settingsAdaptiveSelect(&audioValue, audioOptions, audioLabels, 120, 160).
			Label(tr("学习音频音量")).Tooltip(tr("学习音频音量")).OnChange(func() {
			if n, err := strconv.Atoi(audioValue); err == nil {
				a.draft.Review.AudioVolume = n
			}
			a.bump()
		})
	})
	settingsDivider()
	ui.Text(tr("学习计划按 FSRS 间隔重复算法安排：到期词优先，新词按每日额度从最早收藏的词开始。每轮学习数量控制一次学习包含多少个词，选「全部」则一次完成当日队列；一天可以分成多轮，做完一轮后可以从剩余队列继续下一轮。")).
		Style(style.FontSize(metric("Type/Body")), style.TextColor(colorToken("Muted")))
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
