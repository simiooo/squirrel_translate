//go:build windows

package main

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

type settingsPickerKind uint8

const (
	settingsPickerNone settingsPickerKind = iota
	settingsPickerProvider
	settingsPickerModel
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
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() { a.modelSettingsPane(c) })
					case 1:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() { a.translationSettingsPane(c) })
					case 2:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() { a.shortcutSettingsPane(c) })
					case 3:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() { a.appearanceSettingsPane(c) })
					case 4:
						ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() { a.updateSettings(c) })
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
		}
		for i, tab := range tabs {
			button := settingsRailButton(c, tab.icon, tr(tab.label), tr("设置：")+tr(tab.label), i == a.settingsTab)
			if button.Clicked() {
				a.settingsTab = i
				a.closeSettingsPicker()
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
		if a.settingsTab == 0 {
			button := settingsIconButton(c, "signal", tr("测试连接"), tr("使用已保存配置发送测试请求"), uiSpacing.Controls.IconButtonSize)
			if button.Disabled(a.busy).Clicked() {
				a.testConnection()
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
		b.Background(c.Theme().SurfaceHover)
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(c.Theme().Surface)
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
		b.Background(c.Theme().SurfaceHover)
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(c.Theme().Surface)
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
	ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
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
	ui.Column(c).Grow(1).MinWidth(200).MaxWidth(280).Gap(metric("Space/4")).Children(func() {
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
		Background(c.Theme().Surface).Radius(metric("Radius/Control")).FocusRing(false).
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

func (a *application) openSettingsPicker(kind settingsPickerKind) {
	a.settingsPicker = kind
	a.settingsSearch = ""
}

func (a *application) closeSettingsPicker() {
	a.settingsPicker = settingsPickerNone
	a.settingsSearch = ""
}

func (a *application) modelSettingsPane(c *ui.Context) {
	provider := currentProviderPtr(&a.draft)
	model := currentModelPtr(&a.draft)
	ui.Row(c).AlignItems(ui.Center).Gap(metric("Space/12")).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			name := tr("未选择模型")
			subtitle := tr("添加服务商和模型")
			if model != nil {
				name = model.DisplayName()
			}
			if provider != nil {
				subtitle = provider.DisplayName()
			}
			ui.Text(c, name).FontSize(metric("Type/Reading")).Bold().TextColor(c.Theme().Text).SingleLine()
			ui.Text(c, subtitle).FontSize(metric("Type/Body")).TextColor(c.Theme().TextMuted).SingleLine()
		})
		refresh := settingsIconButton(c, "refresh", tr("刷新模型目录"), a.catalogTooltip(), uiSpacing.Controls.IconButtonSize)
		if refresh.Disabled(a.catalogBusy).Clicked() {
			a.refreshModelsDev(true)
		}
	})
	if a.settingsPicker != settingsPickerNone {
		a.settingsPickerPane(c)
		return
	}
	if provider == nil || model == nil {
		ui.Row(c).Gap(metric("Space/8")).Children(func() {
			if settingsIconButton(c, "plus", tr("添加服务商"), tr("添加服务商"), uiSpacing.Controls.IconButtonSize).Clicked() {
				a.openSettingsPicker(settingsPickerProvider)
			}
		})
		return
	}
	settingsRow(c, "server", tr("服务商"), func() {
		options, labels := configuredProviderOptions(&a.draft)
		selected := provider.ID
		if settingsAdaptiveSelect(c, &selected, options, labels, 180, 300).
			Label(tr("切换服务商")).Tooltip(tr("切换服务商")).Changed() {
			a.chooseProvider(selected)
		}
		if settingsIconButton(c, "plus", tr("添加服务商"), tr("添加服务商"), uiSpacing.Controls.IconButtonSize).Clicked() {
			a.openSettingsPicker(settingsPickerProvider)
		}
		if settingsIconButton(c, "trash", tr("删除服务商"), tr("删除服务商"), uiSpacing.Controls.IconButtonSize).Disabled(len(a.draft.Providers) <= 1).Clicked() {
			a.deleteCurrentProvider()
		}
	})
	settingsRow(c, "chip", tr("模型"), func() {
		options, labels := providerModelOptions(&a.draft, provider.ID)
		selected := a.draft.CurrentModelID
		if settingsAdaptiveSelect(c, &selected, options, labels, 180, 360).
			Label(tr("切换模型")).Tooltip(tr("切换模型")).Changed() {
			a.chooseModel(selected)
		}
		if settingsIconButton(c, "plus", tr("添加模型"), tr("添加模型"), uiSpacing.Controls.IconButtonSize).Clicked() {
			a.openSettingsPicker(settingsPickerModel)
		}
		if settingsIconButton(c, "trash", tr("删除模型"), tr("删除模型"), uiSpacing.Controls.IconButtonSize).Disabled(len(a.draft.Models) <= 1).Clicked() {
			a.deleteCurrentModel()
		}
	})
	settingsRow(c, "tag", tr("服务商名称"), func() {
		a.settingsAdaptiveTextField(c, &provider.Name, tr("服务商名称"), tr("服务商名称"), 160, 300)
	})
	settingsRow(c, "link", tr("API 地址"), func() {
		a.settingsAdaptiveTextField(c, &provider.BaseURL, "https://api.example.com/v1", tr("API 地址"), 200, 420)
	})
	settingsRow(c, "key", "API Key", func() {
		visible := a.providerKeyVisible(provider.ID)
		a.settingsAdaptiveSecretField(c, a.ensureProviderKey(provider.ID), "API Key", visible, 180, 360)
		icon, label := "eye", tr("显示 API Key")
		if visible {
			icon, label = "eye-off", tr("隐藏 API Key")
		}
		if settingsIconButton(c, icon, label, label, uiSpacing.Controls.IconButtonSize).Clicked() {
			a.toggleProviderKeyVisible(provider.ID)
		}
	})
	settingsRow(c, "hash", tr("模型 ID"), func() {
		a.settingsAdaptiveTextField(c, &model.ModelID, tr("模型 ID"), tr("模型 ID"), 180, 420)
	})
	settingsRow(c, "tag", tr("模型名称"), func() {
		a.settingsAdaptiveTextField(c, &model.Name, tr("显示名称"), tr("模型名称"), 160, 300)
	})
	settingsToggleRow(c, "image", tr("模型支持图片输入"), func() {
		ui.Spacer(c)
		settingsIconToggle(c, &model.Vision, "image", tr("模型支持图片输入"), uiSpacing.Controls.IconButtonSize)
	})
	settingsDivider(c)
	ui.Row(c).Wrap().Gap(metric("Space/12")).Children(func() {
		settingsGridRow(c, "bolt", tr("思考等级"), func() {
			reasoningSelect(c, &model.ReasoningEffort).Label(tr("思考等级")).Tooltip(tr("思考等级")).Grow(1)
		})
		settingsGridRow(c, "thermometer", tr("温度"), func() {
			a.settingsTextField(c, &a.parameters.Temperature, tr("默认"), tr("温度"),
				tr("0–2；留空不发送 temperature")).Grow(1)
		})
		settingsGridRow(c, "layers", tr("输出上限"), func() {
			a.settingsTextField(c, &a.parameters.MaxOutputTokens, tr("默认"), tr("最大输出 Token"),
				tr("正整数；留空使用模型默认上限")).Grow(1)
		})
		settingsGridRow(c, "code", tr("输出上限格式"), func() {
			formSelect(c, &model.TokenLimitField, []string{"max_tokens", "max_completion_tokens"}).
				Label(tr("输出上限格式")).Tooltip(tr("按供应商支持选择上限字段")).Grow(1)
		})
	})
	settingsToggleRow(c, "sliders", tr("更多参数"), func() {
		ui.Spacer(c)
		settingsIconToggle(c, &a.moreModelParameters, "sliders", tr("更多参数"), uiSpacing.Controls.IconButtonSize)
		if a.moreModelParameters && settingsIconButton(c, "refresh", tr("重置参数"), tr("重置参数"), uiSpacing.Controls.IconButtonSize).Clicked() {
			a.parameters = modelParameterDraft{}
			model.ReasoningEffort = "default"
			model.TokenLimitField = "max_tokens"
			a.status = tr("参数已重置，保存后生效")
		}
	})
	if a.moreModelParameters {
		ui.Row(c).Wrap().Gap(metric("Space/12")).Children(func() {
			settingsGridRow(c, "sliders", "Top P", func() {
				a.settingsTextField(c, &a.parameters.TopP, tr("默认"), "Top P",
					tr("0–1；通常只调整温度或 Top P 中的一项")).Grow(1)
			})
			settingsGridRow(c, "sliders", tr("频率惩罚"), func() {
				a.settingsTextField(c, &a.parameters.FrequencyPenalty, tr("默认"), tr("频率惩罚"),
					tr("-2–2；正值降低重复内容的频率")).Grow(1)
			})
			settingsGridRow(c, "sliders", tr("存在惩罚"), func() {
				a.settingsTextField(c, &a.parameters.PresencePenalty, tr("默认"), tr("存在惩罚"),
					tr("-2–2；正值鼓励使用尚未出现的内容")).Grow(1)
			})
			settingsGridRow(c, "shuffle", tr("随机种子"), func() {
				a.settingsTextField(c, &a.parameters.Seed, tr("默认"), tr("随机种子"),
					tr("整数；需要模型支持，不保证完全复现")).Grow(1)
			})
		})
	}
	settingsDivider(c)
	settingsToggleRow(c, "plug", tr("连接选项"), func() {
		ui.Spacer(c)
		settingsIconToggle(c, &a.advanced, "settings", tr("连接选项"), uiSpacing.Controls.IconButtonSize)
	})
	if a.advanced {
		ui.Row(c).Wrap().Gap(metric("Space/12")).Children(func() {
			settingsGridRow(c, "clock", tr("请求超时"), func() {
				a.settingsTextField(c, &a.timeoutDraft, "90", tr("请求超时"),
					tr("超时需要填写 10–600 的整数")).Grow(1)
			})
			settingsGridRow(c, "code", tr("结构化输出"), func() {
				formSelect(c, &a.draft.StructuredMode, []string{"prompt", "json_object", "json_schema"}).
					Label(tr("结构化输出")).Tooltip(tr("结构化输出")).Grow(1)
			})
		})
	}
}

func (a *application) settingsPickerPane(c *ui.Context) {
	placeholder := tr("搜索服务商")
	if a.settingsPicker == settingsPickerModel {
		placeholder = tr("搜索模型")
	}
	ui.Column(c).Gap(metric("Space/8")).Children(func() {
		ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
			settingsIcon(c, "search", placeholder)
			a.settingsTextField(c, &a.settingsSearch, placeholder, placeholder).Grow(1)
			if settingsIconButton(c, "close", tr("关闭"), tr("关闭"), uiSpacing.Controls.IconButtonSize).Clicked() {
				a.closeSettingsPicker()
			}
		})
		if a.settingsPicker == settingsPickerProvider {
			a.providerPickerRows(c)
		} else {
			a.modelPickerRows(c)
		}
	})
}

func settingsPickerRow(c *ui.Context, icon, title, subtitle, label string, activate func()) {
	b := ui.ButtonBase(c).Label(tr(label)).Tooltip(tr(label)).WidthPercent(100).
		Padding(metric("Space/4"), metric("Space/8")).Radius(metric("Radius/Control")).
		Gap(metric("Space/8")).AlignItems(ui.Center)
	if b.Pressed() {
		b.Background(c.Theme().SurfaceHover)
	} else if b.Hovered() || b.FocusVisible() {
		b.Background(c.Theme().Surface)
	}
	b.Children(func() {
		ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).
			Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, c.Theme().TextMuted) })
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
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

func (a *application) providerPickerRows(c *ui.Context) {
	catalog := a.modelCatalog()
	query := a.settingsSearch
	ui.Scroll(c).MaxHeight(settingsPickerListHeight(c)).MinHeight(0).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			matched := 0
			for _, provider := range catalog.Providers {
				if _, exists := a.draft.FindProvider(provider.ID); exists {
					continue
				}
				if _, exists := a.draft.FindProviderByBaseURL(provider.BaseURL); exists {
					continue
				}
				if !catalogQueryMatches(query, provider.Name, provider.ID, provider.BaseURL) {
					continue
				}
				matched++
				if matched > 40 {
					break
				}
				provider := provider
				settingsPickerRow(c, "server", provider.Name, provider.ID+" · "+provider.BaseURL,
					tr("添加服务商：")+provider.Name, func() {
						a.addProviderFromCatalog(provider.ID)
						a.closeSettingsPicker()
					})
			}
			if catalogQueryMatches(query, tr("自定义服务商"), "custom") {
				settingsPickerRow(c, "plus", tr("自定义服务商"), "", tr("自定义服务商"), func() {
					a.addCustomProvider()
					a.closeSettingsPicker()
				})
			}
			if matched == 0 {
				ui.Text(c, tr("没有匹配的服务商")).FontSize(metric("Type/Body")).
					TextColor(c.Theme().TextMuted)
			}
		})
	})
}

func (a *application) modelPickerRows(c *ui.Context) {
	provider, ok := a.catalogProviderForCurrent()
	query := a.settingsSearch
	ui.Scroll(c).MaxHeight(settingsPickerListHeight(c)).MinHeight(0).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			matched := 0
			if ok {
				for _, model := range provider.Models {
					duplicate := false
					for _, configured := range a.draft.Models {
						if configured.ProviderID == provider.ID && configured.ModelID == model.ID {
							duplicate = true
							break
						}
					}
					if duplicate || !catalogQueryMatches(query, model.Name, model.ID) {
						continue
					}
					matched++
					if matched > 60 {
						break
					}
					model := model
					settingsPickerRow(c, "chip", model.Name, model.ID, tr("添加模型：")+model.Name, func() {
						a.addCatalogModel(model)
						a.closeSettingsPicker()
					})
				}
			}
			if catalogQueryMatches(query, tr("自定义模型"), "custom") {
				settingsPickerRow(c, "plus", tr("自定义模型"), "", tr("自定义模型"), func() {
					a.addCustomModel()
					a.closeSettingsPicker()
				})
			}
			if !ok {
				ui.Text(c, tr("当前服务商不在模型目录中")).FontSize(metric("Type/Body")).
					TextColor(c.Theme().TextMuted)
			} else if matched == 0 {
				ui.Text(c, tr("没有匹配的模型")).FontSize(metric("Type/Body")).
					TextColor(c.Theme().TextMuted)
			}
		})
	})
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
	settingsToggleRow(c, "cursor", tr("自动划词"), func() {
		ui.Spacer(c)
		settingsIconToggle(c, &a.draft.AutoCapture, "cursor", tr("自动划词"), uiSpacing.Controls.IconButtonSize)
	})
	settingsToggleRow(c, "layers", tr("附带上下文"), func() {
		ui.Spacer(c)
		settingsIconToggle(c, &a.draft.IncludeContext, "layers", tr("附带上下文"), uiSpacing.Controls.IconButtonSize)
	})
	settingsRow(c, "filter", tr("排除应用"), func() {
		a.settingsAdaptiveTextField(c, &a.draft.ExcludedApps, "app.exe, other.exe", tr("排除应用"), 180, 420)
	})
}

func (a *application) shortcutSettingsPane(c *ui.Context) {
	settingsRow(c, "keyboard", tr("全局快捷键"), func() {
		a.settingsAdaptiveTextField(c, &a.draft.Shortcut, "Ctrl+Alt+T", tr("全局快捷键"), 160, 300,
			tr("划词翻译"))
	})
	settingsRow(c, "screenshot", tr("截图翻译快捷键"), func() {
		a.settingsAdaptiveTextField(c, &a.draft.ScreenshotShortcut, "Ctrl+Alt+S", tr("截图翻译快捷键"), 160, 300,
			tr("留空可禁用截图翻译快捷键"))
	})
	settingsToggleRow(c, "power", tr("开机启动"), func() {
		ui.Spacer(c)
		if settingsIconToggle(c, &a.openAtLogin, "power", tr("开机启动"), uiSpacing.Controls.IconButtonSize).Changed() {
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
	settingsToggleRow(c, "window", tr("记住浮窗位置与尺寸"), func() {
		ui.Spacer(c)
		settingsIconToggle(c, &a.draft.RememberPopupPosition, "window", tr("记住浮窗位置与尺寸"), uiSpacing.Controls.IconButtonSize)
	})
}
