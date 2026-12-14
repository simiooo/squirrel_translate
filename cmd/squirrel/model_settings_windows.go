//go:build windows

package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/modelsdev"
)

// modelSettingsPage is the navigation stack for the model tab. The top-level
// page only chooses a model; provider and model editing happen on their own
// pages so the hierarchy stays explicit.
type modelSettingsPage uint8

const (
	modelPageSelect modelSettingsPage = iota
	modelPageProviders
	modelPageAddProvider
	modelPageAddModel
	modelPageProviderForm
	modelPageModelForm
)

type settingsConfirmKind uint8

const (
	settingsConfirmNone settingsConfirmKind = iota
	settingsConfirmProvider
	settingsConfirmModel
)

type providerFormState struct {
	isNew          bool
	providerID     string
	newProviderID  string
	name           string
	baseURL        string
	apiKey         string
	keyVisible     bool
	more           bool
	suggestedModel *modelsdev.Model
}

type modelFormState struct {
	isNew           bool
	entryID         string
	providerID      string
	modelID         string
	name            string
	vision          bool
	reasoningEffort string
	tokenLimitField string
	parameters      modelParameterDraft
	more            bool
}

func (a *application) resetModelSettings() {
	a.modelPage = modelPageSelect
	a.settingsSearch = ""
	a.settingsAddModelProviderID = ""
	a.settingsConfirmOpen = false
	a.settingsConfirmKind = settingsConfirmNone
	a.settingsConfirmID = ""
	a.providerForm = providerFormState{}
	a.modelForm = modelFormState{}
}

func (a *application) showModelSelection() {
	a.resetModelSettings()
}

func (a *application) showModelOverview() {
	a.modelPage = modelPageProviders
	a.settingsSearch = ""
	a.settingsAddModelProviderID = ""
	a.clearSettingsConfirm()
	a.providerForm = providerFormState{}
	a.modelForm = modelFormState{}
}

func (a *application) showAddProviderPage() {
	a.modelPage = modelPageAddProvider
	a.settingsSearch = ""
	a.clearSettingsConfirm()
	a.providerForm = providerFormState{}
}

func (a *application) showAddModelPage(providerID string) {
	a.modelPage = modelPageAddModel
	a.settingsAddModelProviderID = providerID
	a.settingsSearch = ""
	a.clearSettingsConfirm()
	a.modelForm = modelFormState{}
}

func (a *application) clearSettingsConfirm() {
	a.settingsConfirmOpen = false
	a.settingsConfirmKind = settingsConfirmNone
	a.settingsConfirmID = ""
}

func (a *application) modelSettings(c *ui.Context) {
	a.ensureModelSelection()
	switch a.modelPage {
	case modelPageProviders:
		a.modelProvidersPage(c)
	case modelPageAddProvider:
		a.modelAddProviderPage(c)
	case modelPageAddModel:
		a.modelAddModelPage(c)
	case modelPageProviderForm:
		a.modelProviderFormPage(c)
	case modelPageModelForm:
		a.modelModelFormPage(c)
	default:
		a.modelSelectionPage(c)
	}
}

func settingsPageHeader(c *ui.Context, title, subtitle string, actions func()) {
	ui.Row(c).AlignItems(ui.Center).Gap(metric("Space/8")).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/4")).Children(func() {
			ui.Text(c, tr(title)).FontSize(metric("Type/Title")).Bold().SingleLine()
			if subtitle != "" {
				ui.Text(c, tr(subtitle)).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).SingleLine()
			}
		})
		if actions != nil {
			actions()
		}
	})
}

func (a *application) modelSelectionPage(c *ui.Context) {
	provider := currentProviderPtr(&a.draft)
	model := currentModelPtr(&a.draft)
	ui.Column(c).Gap(metric("Space/16")).Children(func() {
		settingsBreadcrumbBar(c, nil,
			settingsCrumb{Label: tr("设置")},
			settingsCrumb{Label: tr("模型"), Current: true},
		)
		actions := func() {
			if provider == nil || model == nil {
				return
			}
			ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
				if textButton(c, tr("管理服务商与模型"), "settings").Clicked() {
					a.showModelOverview()
				}
			})
		}
		settingsPageHeader(c, "模型", "选择当前用于翻译的服务商和模型", actions)
		if len(a.draft.Providers) == 0 {
			settingsEmptyState(c, "server", tr("还没有服务商"),
				tr("添加一个远程或自定义服务商，然后选择要使用的模型。"),
				tr("添加服务商"), "plus", func() { a.showAddProviderPage() }, true)
			return
		}
		if len(a.draft.Models) == 0 || provider == nil || model == nil {
			settingsEmptyState(c, "chip", tr("还没有可用的模型"),
				tr("服务商已经配置，但还没有可用的模型。"),
				tr("管理服务商与模型"), "settings", func() { a.showModelOverview() }, true)
			return
		}
		ui.Row(c).Gap(metric("Space/12")).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).
				Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, "chip", colorToken(c, "Accent")) })
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/1")).Children(func() {
				ui.Text(c, model.DisplayName()).FontSize(metric("Type/Reading")).Bold().
					TextColor(colorToken(c, "Accent")).SingleLine()
				ui.Text(c, provider.DisplayName()+" · "+model.ModelID).FontSize(metric("Type/Body")).
					TextColor(colorToken(c, "Muted")).SingleLine()
			})
		})
		settingsDivider(c)
		ui.Column(c).Gap(uiSpacing.Main.InlineGap).Children(func() {
			settingsStackedRow(c, "server", tr("服务商"), func() {
				options, labels := configuredProviderOptions(&a.draft)
				selected := provider.ID
				if settingsAdaptiveSelect(c, &selected, options, labels, 180, 300).
					Label(tr("切换服务商")).Tooltip(tr("切换服务商")).Changed() {
					a.chooseProvider(selected)
				}
			})
			settingsStackedRow(c, "chip", tr("模型"), func() {
				options, labels := providerModelOptions(&a.draft, provider.ID)
				selected := a.draft.CurrentModelID
				if settingsAdaptiveSelect(c, &selected, options, labels, 180, 360).
					Label(tr("切换模型")).Tooltip(tr("切换模型")).Changed() {
					a.chooseModel(selected)
				}
			})
		})
	})
}

func settingsEmptyState(c *ui.Context, icon, title, detail, actionLabel, actionIcon string, action func(), primary bool) {
	ui.Column(c).Gap(metric("Space/8")).Padding(metric("Space/16"), 0).Children(func() {
		ui.Box(c).Size(metric("Space/32"), metric("Space/32")).Shrink(0).
			Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, icon, colorToken(c, "Muted")) })
		ui.Text(c, title).FontSize(metric("Type/Reading")).Bold().TextColor(colorToken(c, "Text"))
		ui.Text(c, detail).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).Wrap().MaxWidth(metric("Layout/IntroMaxWidth"))
		if actionLabel != "" && action != nil {
			ui.Row(c).Children(func() {
				var button ui.Element
				if primary {
					button = primaryButton(c, actionLabel, actionIcon)
				} else {
					button = textButton(c, actionLabel)
				}
				if button.Clicked() {
					action()
				}
			})
		}
	})
}

func (a *application) modelProvidersPage(c *ui.Context) {
	providers := append([]core.Provider(nil), a.draft.Providers...)
	ui.Column(c).Gap(metric("Space/16")).Children(func() {
		settingsBreadcrumbBar(c, a.showModelSelection,
			settingsCrumb{Label: tr("设置")},
			settingsCrumb{Label: tr("模型"), Action: a.showModelSelection},
			settingsCrumb{Label: tr("服务商与模型"), Current: true},
		)
		settingsPageHeader(c, "服务商与模型", "管理服务商、模型与连接参数", func() {
			ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
				if textButton(c, tr("添加服务商"), "plus").Clicked() {
					a.showAddProviderPage()
				}
			})
		})
		if len(providers) == 0 {
			settingsEmptyState(c, "server", tr("还没有服务商"),
				tr("添加服务商后，可以在这里管理它的模型和连接配置。"), "", "", nil, false)
		} else {
			for i := range providers {
				if i > 0 {
					settingsDivider(c)
				}
				a.providerGroup(c, providers[i])
			}
		}
		settingsDivider(c)
		a.modelConnectionOptions(c)
	})
}

func (a *application) providerGroup(c *ui.Context, provider core.Provider) {
	models := make([]core.Model, 0)
	for _, model := range a.draft.Models {
		if model.ProviderID == provider.ID {
			models = append(models, model)
		}
	}
	ui.Column(c).Gap(metric("Space/8")).Children(func() {
		heading := ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center)
		reveal := heading.Hovered() ||
			(a.settingsConfirmOpen && a.settingsConfirmKind == settingsConfirmProvider && a.settingsConfirmID == provider.ID)
		heading.Children(func() {
			settingsIcon(c, "server", tr("服务商"))
			ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/1")).Children(func() {
				ui.Text(c, provider.DisplayName()).FontSize(metric("Type/Reading")).Bold().
					TextColor(colorToken(c, "Text")).SingleLine()
				if provider.BaseURL != "" {
					ui.Text(c, provider.BaseURL).FontSize(metric("Type/Caption")).
						TextColor(colorToken(c, "Muted")).SingleLine()
				}
			})
			ui.Row(c).Gap(metric("Space/2")).AlignItems(ui.Center).Children(func() {
				name := provider.DisplayName()
				edit := settingsRevealIcon(settingsIconButton(c, "pencil", tr("编辑服务商：")+name, tr("编辑服务商"), uiSpacing.Controls.IconButtonSize), reveal)
				if edit.Clicked() {
					a.editProvider(provider.ID)
				}
				trash := settingsRevealIcon(settingsIconButton(c, "trash", tr("删除服务商：")+name, tr("删除服务商"), uiSpacing.Controls.IconButtonSize), reveal)
				if trash.Clicked() {
					a.requestProviderDelete(provider.ID)
				}
				if a.settingsConfirmOpen && a.settingsConfirmKind == settingsConfirmProvider && a.settingsConfirmID == provider.ID {
					detail := tr("删除后立即移出当前草稿，保存设置后生效。")
					if len(models) > 0 {
						detail = fmt.Sprintf(tr("将同时删除该服务商下的 %d 个模型。删除后保存设置生效。"), len(models))
					}
					a.settingsDeleteConfirm(c, trash, &a.settingsConfirmOpen, tr("删除服务商？"), detail, func() {
						a.deleteProviderByID(provider.ID)
					})
				}
				add := settingsRevealIcon(settingsIconButton(c, "plus", tr("添加模型：")+name, tr("添加模型"), uiSpacing.Controls.IconButtonSize), reveal)
				if add.Clicked() {
					a.showAddModelPage(provider.ID)
				}
				refresh := settingsRevealIcon(settingsIconButton(c, "refresh", tr("刷新模型列表：")+name, tr("从 models.dev 刷新模型目录"), uiSpacing.Controls.IconButtonSize).Disabled(a.catalogBusy), reveal)
				if refresh.Clicked() {
					a.refreshModelsDev(true)
				}
			})
		})
		indent := metric("Icon/Size") + metric("Space/8")
		if len(models) == 0 {
			ui.Text(c, tr("暂无模型")).FontSize(metric("Type/Body")).TextColor(colorToken(c, "Muted")).
				Padding(0, 0, 0, indent)
		} else {
			ui.Column(c).Gap(metric("Space/4")).Padding(0, 0, 0, indent).Children(func() {
				for _, model := range models {
					a.modelRow(c, model)
				}
			})
		}
	})
}

func (a *application) modelRow(c *ui.Context, model core.Model) {
	current := model.ID == a.draft.CurrentModelID
	row := ui.Row(c).WidthPercent(100).Padding(metric("Space/4"), metric("Space/8")).
		Gap(metric("Space/8")).AlignItems(ui.Center).Radius(metric("Radius/Control"))
	if current {
		row.Background(colorToken(c, "Active"))
	}
	reveal := row.Hovered() ||
		(a.settingsConfirmOpen && a.settingsConfirmKind == settingsConfirmModel && a.settingsConfirmID == model.ID)
	row.Children(func() {
		ui.Box(c).Size(metric("Icon/Size"), metric("Icon/Size")).Shrink(0).
			Draw(func(p *ui.Painter, r ui.Rect) {
				color := colorToken(c, "Muted")
				icon := "chip"
				if current {
					color = colorToken(c, "Accent")
					icon = "check"
				}
				drawIcon(p, r, icon, color)
			})
		ui.Column(c).Grow(1).MinWidth(0).Gap(metric("Space/1")).Children(func() {
			line := ui.Text(c, model.DisplayName()).FontSize(metric("Type/Body")).SingleLine()
			if current {
				line.Bold().TextColor(colorToken(c, "Accent"))
			} else {
				line.TextColor(colorToken(c, "Text"))
			}
			apiID := model.ModelID
			if apiID == "" {
				apiID = "—"
			}
			ui.Text(c, apiID).FontSize(metric("Type/Caption")).TextColor(colorToken(c, "Muted")).SingleLine()
		})
		name := model.DisplayName()
		ui.Row(c).Gap(metric("Space/2")).AlignItems(ui.Center).Children(func() {
			edit := settingsRevealIcon(settingsIconButton(c, "pencil", tr("编辑模型：")+name, tr("编辑模型"), uiSpacing.Controls.IconButtonSize), reveal)
			if edit.Clicked() {
				a.editModel(model.ID)
			}
			trash := settingsRevealIcon(settingsIconButton(c, "trash", tr("删除模型：")+name, tr("删除模型"), uiSpacing.Controls.IconButtonSize), reveal)
			if trash.Clicked() {
				a.requestModelDelete(model.ID)
			}
			if a.settingsConfirmOpen && a.settingsConfirmKind == settingsConfirmModel && a.settingsConfirmID == model.ID {
				a.settingsDeleteConfirm(c, trash, &a.settingsConfirmOpen, tr("删除模型？"),
					tr("删除后立即移出当前草稿，保存设置后生效。"), func() {
						a.deleteModelByID(model.ID)
					})
			}
			test := settingsRevealIcon(settingsIconButton(c, "signal", tr("测试模型：")+name, tr("使用已保存配置测试模型"), uiSpacing.Controls.IconButtonSize).Disabled(a.busy), reveal)
			if test.Clicked() {
				a.testModelByID(model.ID)
			}
		})
	})
}

// settingsRevealIcon keeps row actions in the accessibility tree and in the
// layout, but makes them visible and pointer-active only while their row is
// hovered or a confirmation anchored to them is open.
func settingsRevealIcon(b ui.Element, reveal bool) ui.Element {
	if reveal {
		return b
	}
	return b.IgnoreInput(true).Opacity(0)
}

func (a *application) modelConnectionOptions(c *ui.Context) {
	settingsToggleRow(c, "plug", tr("是否显示连接选项"), func() {
		settingsIconToggle(c, &a.advanced, "settings", tr("是否显示连接选项"), uiSpacing.Controls.IconButtonSize)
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

func (a *application) requestProviderDelete(id string) {
	if _, ok := a.draft.FindProvider(id); !ok {
		return
	}
	a.settingsConfirmKind = settingsConfirmProvider
	a.settingsConfirmID = id
	a.settingsConfirmOpen = true
}

func (a *application) requestModelDelete(id string) {
	if _, ok := a.draft.FindModel(id); !ok {
		return
	}
	a.settingsConfirmKind = settingsConfirmModel
	a.settingsConfirmID = id
	a.settingsConfirmOpen = true
}

func (a *application) settingsDeleteConfirm(c *ui.Context, anchor ui.Element, open *bool, title, detail string, confirm func()) {
	ui.Popover(c, anchor, open, func() {
		// The shared popover skin adds only 4 DIP of padding. Give destructive
		// confirmations their own breathing room instead of pinning the text to
		// the panel edge.
		ui.Column(c).Width(metric("Layout/SettingsActionWidth")).Padding(metric("Space/12")).Gap(metric("Space/8")).Children(func() {
			ui.Text(c, title).FontSize(metric("Type/Body")).Bold().TextColor(colorToken(c, "Text")).Wrap()
			ui.Text(c, detail).FontSize(metric("Type/Caption")).TextColor(colorToken(c, "Muted")).Wrap()
			ui.Row(c).Justify(ui.End).Gap(metric("Space/4")).Children(func() {
				if textButton(c, tr("取消")).Clicked() {
					*open = false
					a.clearSettingsConfirm()
				}
				if dangerButton(c, tr("删除")).Clicked() {
					a.clearSettingsConfirm()
					confirm()
				}
			})
		})
	})
}

func (a *application) modelAddProviderPage(c *ui.Context) {
	query := a.settingsSearch
	catalog := a.modelCatalog()
	customMatches := catalogQueryMatches(query, tr("自定义服务商"), "custom")
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		settingsBreadcrumbBar(c, a.showModelOverview,
			settingsCrumb{Label: tr("设置")},
			settingsCrumb{Label: tr("模型"), Action: a.showModelSelection},
			settingsCrumb{Label: tr("服务商与模型"), Action: a.showModelOverview},
			settingsCrumb{Label: tr("添加服务商"), Current: true},
		)
		settingsPageHeader(c, "添加服务商", "从模型目录添加远程服务商，或创建自定义服务商", nil)
		a.settingsSearchField(c, tr("搜索服务商"))
		ui.Scroll(c).MaxHeight(settingsPickerListHeight(c)).MinHeight(0).Children(func() {
			ui.Column(c).Gap(metric("Space/4")).Children(func() {
				matched := 0
				available := 0
				if query == "" {
					ui.Text(c, tr("远程服务商")).FontSize(metric("Type/Caption")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				}
				for _, provider := range catalog.Providers {
					if _, exists := a.draft.FindProvider(provider.ID); exists {
						continue
					}
					if _, exists := a.draft.FindProviderByBaseURL(provider.BaseURL); exists {
						continue
					}
					available++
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
							a.startCatalogProviderForm(provider)
						})
				}
				if query == "" && available == 0 {
					ui.Text(c, tr("暂无可添加的远程服务商")).FontSize(metric("Type/Body")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				} else if query != "" && matched == 0 && !customMatches {
					ui.Text(c, tr("没有匹配的服务商")).FontSize(metric("Type/Body")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				}
				if customMatches {
					if query == "" {
						settingsDivider(c)
						ui.Text(c, tr("自定义")).FontSize(metric("Type/Caption")).
							TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
					}
					settingsPickerRow(c, "plus", tr("自定义服务商"), "", tr("自定义服务商"), func() {
						a.startCustomProviderForm()
					})
				}
			})
		})
	})
}

func (a *application) settingsSearchField(c *ui.Context, placeholder string) {
	ui.Row(c).Gap(metric("Space/8")).AlignItems(ui.Center).Children(func() {
		settingsIcon(c, "search", placeholder)
		a.settingsTextField(c, &a.settingsSearch, placeholder, placeholder).Grow(1)
	})
}

func (a *application) modelAddModelPage(c *ui.Context) {
	provider, ok := a.draft.FindProvider(a.settingsAddModelProviderID)
	if !ok {
		ui.Column(c).Gap(metric("Space/12")).Children(func() {
			settingsBreadcrumbBar(c, a.showModelOverview,
				settingsCrumb{Label: tr("设置")},
				settingsCrumb{Label: tr("模型"), Action: a.showModelSelection},
				settingsCrumb{Label: tr("服务商与模型"), Action: a.showModelOverview},
				settingsCrumb{Label: tr("添加模型"), Current: true},
			)
			settingsPageHeader(c, "添加模型", "", nil)
			ui.Text(c, tr("服务商不存在，请重新选择")).FontSize(metric("Type/Body")).
				TextColor(colorToken(c, "Danger"))
		})
		return
	}
	query := a.settingsSearch
	customMatches := catalogQueryMatches(query, tr("自定义模型"), "custom")
	catalogProvider, catalogOK := catalogProviderFor(provider, a.modelCatalog())
	ui.Column(c).Gap(metric("Space/12")).Children(func() {
		settingsBreadcrumbBar(c, a.showModelOverview,
			settingsCrumb{Label: tr("设置")},
			settingsCrumb{Label: tr("模型"), Action: a.showModelSelection},
			settingsCrumb{Label: tr("服务商与模型"), Action: a.showModelOverview},
			settingsCrumb{Label: tr("添加模型"), Current: true},
		)
		settingsPageHeader(c, "添加模型", provider.DisplayName(), nil)
		a.settingsSearchField(c, tr("搜索模型"))
		ui.Scroll(c).MaxHeight(settingsPickerListHeight(c)).MinHeight(0).Children(func() {
			ui.Column(c).Gap(metric("Space/4")).Children(func() {
				matched := 0
				if query == "" && catalogOK {
					ui.Text(c, tr("模型目录")).FontSize(metric("Type/Caption")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				}
				if catalogOK {
					for _, model := range catalogProvider.Models {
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
							a.startCatalogModelForm(provider.ID, model)
						})
					}
				}
				if !catalogOK {
					ui.Text(c, tr("当前服务商不在模型目录中")).FontSize(metric("Type/Body")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				} else if query == "" && matched == 0 {
					ui.Text(c, tr("模型目录中暂无可添加的模型")).FontSize(metric("Type/Body")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				} else if query != "" && matched == 0 && !customMatches {
					ui.Text(c, tr("没有匹配的模型")).FontSize(metric("Type/Body")).
						TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
				}
				if customMatches {
					if query == "" {
						settingsDivider(c)
						ui.Text(c, tr("自定义")).FontSize(metric("Type/Caption")).
							TextColor(colorToken(c, "Muted")).Padding(metric("Space/4"), metric("Space/4"))
					}
					settingsPickerRow(c, "plus", tr("自定义模型"), "", tr("自定义模型"), func() {
						a.startCustomModelForm(provider.ID)
					})
				}
			})
		})
	})
}

func (a *application) editProvider(id string) {
	provider, ok := a.draft.FindProvider(id)
	if !ok {
		return
	}
	key := a.keys[id]
	if draft := a.keyDrafts[id]; draft != nil {
		key = *draft
	}
	a.providerForm = providerFormState{
		providerID: id,
		name:       provider.Name,
		baseURL:    provider.BaseURL,
		apiKey:     key,
	}
	a.modelPage = modelPageProviderForm
	a.clearSettingsConfirm()
}

func (a *application) startCatalogProviderForm(provider modelsdev.Provider) {
	_, model, ok := a.modelCatalog().DefaultModel(provider.ID)
	var suggested *modelsdev.Model
	if ok {
		copy := model
		suggested = &copy
	}
	a.providerForm = providerFormState{
		isNew:          true,
		newProviderID:  provider.ID,
		name:           provider.Name,
		baseURL:        provider.BaseURL,
		suggestedModel: suggested,
	}
	a.modelPage = modelPageProviderForm
	a.clearSettingsConfirm()
}

func (a *application) startCustomProviderForm() {
	a.providerForm = providerFormState{
		isNew:         true,
		newProviderID: "custom",
		name:          tr("自定义服务商"),
		baseURL:       "https://",
	}
	a.modelPage = modelPageProviderForm
	a.clearSettingsConfirm()
}

func (a *application) editModel(id string) {
	model, ok := a.draft.FindModel(id)
	if !ok {
		return
	}
	reasoning := model.ReasoningEffort
	if reasoning == "" {
		reasoning = "default"
	}
	limitField := model.TokenLimitField
	if limitField == "" {
		limitField = "max_tokens"
	}
	a.modelForm = modelFormState{
		entryID:         id,
		providerID:      model.ProviderID,
		modelID:         model.ModelID,
		name:            model.Name,
		vision:          model.Vision,
		reasoningEffort: reasoning,
		tokenLimitField: limitField,
		parameters:      parameterDraft(model.ModelParameters),
	}
	a.modelPage = modelPageModelForm
	a.clearSettingsConfirm()
}

func (a *application) startCatalogModelForm(providerID string, model modelsdev.Model) {
	if _, ok := a.draft.FindProvider(providerID); !ok {
		return
	}
	a.modelForm = modelFormState{
		isNew:      true,
		providerID: providerID,
		modelID:    model.ID,
		name:       model.Name,
		// New models default to image input enabled; the switch remains
		// editable in the compact form.
		vision:          true,
		reasoningEffort: "default",
		tokenLimitField: "max_tokens",
		parameters:      parameterDraft(core.DefaultModelParameters()),
	}
	a.modelPage = modelPageModelForm
	a.clearSettingsConfirm()
}

func (a *application) startCustomModelForm(providerID string) {
	if _, ok := a.draft.FindProvider(providerID); !ok {
		return
	}
	a.modelForm = modelFormState{
		isNew:           true,
		providerID:      providerID,
		name:            tr("新模型"),
		vision:          true,
		reasoningEffort: "default",
		tokenLimitField: "max_tokens",
		parameters:      parameterDraft(core.DefaultModelParameters()),
	}
	a.modelPage = modelPageModelForm
	a.clearSettingsConfirm()
}

func (a *application) cancelProviderForm() {
	isNew := a.providerForm.isNew
	a.providerForm = providerFormState{}
	if isNew {
		a.showAddProviderPage()
		return
	}
	a.showModelOverview()
}

func (a *application) cancelModelForm() {
	providerID := a.modelForm.providerID
	isNew := a.modelForm.isNew
	a.modelForm = modelFormState{}
	if isNew {
		a.showAddModelPage(providerID)
		return
	}
	a.showModelOverview()
}

func validSettingsProviderURL(endpoint string) bool {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	return err == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == "http") &&
		u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

func (a *application) applyProviderForm(navigate bool) bool {
	form := &a.providerForm
	name := strings.TrimSpace(form.name)
	baseURL := strings.TrimSpace(form.baseURL)
	if name == "" || len([]rune(name)) > 120 {
		a.status = tr("请填写服务商 ID（最多 120 个字符）")
		return false
	}
	if !validSettingsProviderURL(baseURL) {
		form.more = true
		a.status = tr("接口地址必须是 http(s) 基础地址，不含用户名、查询参数或锚点")
		return false
	}
	created := false
	if form.isNew {
		baseID := form.newProviderID
		if baseID == "" {
			baseID = "custom"
		}
		id := uniqueProviderID(&a.draft, baseID)
		a.draft.Providers = append(a.draft.Providers, core.Provider{ID: id, Name: name, BaseURL: baseURL})
		if suggested := form.suggestedModel; suggested != nil {
			entry := core.Model{
				ID:              uniqueModelID(&a.draft, id, suggested.ID),
				ProviderID:      id,
				ModelID:         suggested.ID,
				Name:            suggested.Name,
				Vision:          true,
				ModelParameters: core.DefaultModelParameters(),
			}
			a.draft.Models = append(a.draft.Models, entry)
			a.draft.CurrentModelID = entry.ID
			a.syncModelParameters()
		}
		form.isNew = false
		form.providerID = id
		form.newProviderID = ""
		form.suggestedModel = nil
		created = true
	} else {
		index := -1
		for i := range a.draft.Providers {
			if a.draft.Providers[i].ID == form.providerID {
				index = i
				break
			}
		}
		if index < 0 {
			a.status = tr("服务商不存在，请重新选择")
			return false
		}
		a.draft.Providers[index].Name = name
		a.draft.Providers[index].BaseURL = baseURL
	}
	*form = providerFormState{
		providerID: form.providerID,
		name:       name,
		baseURL:    baseURL,
		apiKey:     form.apiKey,
		keyVisible: form.keyVisible,
		more:       form.more,
	}
	key := a.ensureProviderKey(form.providerID)
	*key = form.apiKey
	form.name, form.baseURL = name, baseURL
	a.ensureModelSelection()
	if created {
		a.status = tr("已添加服务商，保存后生效")
	} else {
		a.status = tr("服务商已保存，保存设置后生效")
	}
	if navigate {
		a.showModelOverview()
	}
	return true
}

func (a *application) applyModelForm(navigate bool) bool {
	form := &a.modelForm
	modelID := strings.TrimSpace(form.modelID)
	name := strings.TrimSpace(form.name)
	if modelID == "" || len([]rune(modelID)) > 160 {
		a.status = tr("请填写模型 ID（最多 160 个字符）")
		return false
	}
	if len([]rune(name)) > 120 {
		form.more = true
		a.status = tr("模型名称最多 120 个字符")
		return false
	}
	parameters := core.DefaultModelParameters()
	parameters.ReasoningEffort = form.reasoningEffort
	parameters.TokenLimitField = form.tokenLimitField
	parameters, err := form.parameters.apply(parameters)
	if err != nil {
		form.more = true
		a.status = err.Error()
		return false
	}
	created := false
	if form.isNew {
		if _, ok := a.draft.FindProvider(form.providerID); !ok {
			a.status = tr("服务商不存在，请重新选择")
			return false
		}
		entry := core.Model{
			ID:              uniqueModelID(&a.draft, form.providerID, modelID),
			ProviderID:      form.providerID,
			ModelID:         modelID,
			Name:            name,
			Vision:          form.vision,
			ModelParameters: parameters,
		}
		a.draft.Models = append(a.draft.Models, entry)
		a.draft.CurrentModelID = entry.ID
		a.syncModelParameters()
		form.isNew = false
		form.entryID = entry.ID
		created = true
	} else {
		index := -1
		for i := range a.draft.Models {
			if a.draft.Models[i].ID == form.entryID {
				index = i
				break
			}
		}
		if index < 0 {
			a.status = tr("模型不存在，请重新选择")
			return false
		}
		a.draft.Models[index].ModelID = modelID
		a.draft.Models[index].Name = name
		a.draft.Models[index].Vision = form.vision
		a.draft.Models[index].ModelParameters = parameters
		if a.draft.CurrentModelID == form.entryID {
			a.parameters = parameterDraft(parameters)
		}
	}
	form.modelID, form.name = modelID, name
	a.ensureModelSelection()
	if created {
		a.status = tr("已添加模型，保存后生效")
	} else {
		a.status = tr("模型已保存，保存设置后生效")
	}
	if navigate {
		a.showModelOverview()
	}
	return true
}

func (a *application) modelProviderFormPage(c *ui.Context) {
	newForm := a.providerForm.isNew
	title := "编辑服务商"
	subtitle := "修改服务商 ID"
	current := tr("编辑服务商")
	if newForm {
		title = "添加服务商"
		subtitle = "填写服务商 ID"
		current = tr("添加服务商")
	}
	ui.Column(c).Gap(metric("Space/16")).Children(func() {
		settingsBreadcrumbBar(c, a.cancelProviderForm,
			settingsCrumb{Label: tr("设置")},
			settingsCrumb{Label: tr("模型"), Action: a.showModelSelection},
			settingsCrumb{Label: tr("服务商与模型"), Action: a.showModelOverview},
			settingsCrumb{Label: current, Current: true},
		)
		settingsPageHeader(c, title, subtitle, func() {
			ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
				if textButton(c, tr("取消")).Clicked() {
					a.cancelProviderForm()
				}
				if primaryButton(c, tr("完成"), "check").Clicked() {
					a.applyProviderForm(true)
				}
			})
		})
		ui.Column(c).Gap(metric("Space/12")).Children(func() {
			settingsStackedRow(c, "tag", tr("服务商 ID"), func() {
				a.settingsAdaptiveTextField(c, &a.providerForm.name, "例如 DeepSeek", tr("服务商 ID"), 180, 360)
			})
			ui.Text(c, tr("API 地址与 API Key 请在「更多选项」中设置")).FontSize(metric("Type/Caption")).
				TextColor(colorToken(c, "Muted")).Padding(0, 0, 0, metric("Icon/Size")+metric("Space/12")).Wrap()
			settingsDivider(c)
			settingsToggleRow(c, "sliders", tr("是否显示更多选项"), func() {
				settingsIconToggle(c, &a.providerForm.more, "sliders", tr("是否显示更多选项"), uiSpacing.Controls.IconButtonSize)
			})
			if a.providerForm.more {
				settingsStackedRow(c, "link", tr("API 地址"), func() {
					a.settingsAdaptiveTextField(c, &a.providerForm.baseURL, "https://api.example.com/v1", tr("API 地址"), 220, 460)
				})
				settingsStackedRow(c, "key", "API Key", func() {
					visible := a.providerForm.keyVisible
					a.settingsAdaptiveSecretField(c, &a.providerForm.apiKey, "API Key", visible, 200, 420)
					icon, label := "eye", tr("显示 API Key")
					if visible {
						icon, label = "eye-off", tr("隐藏 API Key")
					}
					if settingsIconButton(c, icon, label, label, uiSpacing.Controls.IconButtonSize).Clicked() {
						a.providerForm.keyVisible = !visible
					}
				})
				ui.Text(c, tr("API Key 只保存在本机凭据存储中")).FontSize(metric("Type/Caption")).
					TextColor(colorToken(c, "Muted")).Padding(0, 0, 0, metric("Icon/Size")+metric("Space/12")).Wrap()
			}
		})
	})
}

func (a *application) modelModelFormPage(c *ui.Context) {
	newForm := a.modelForm.isNew
	title := "编辑模型"
	subtitle := "修改模型 ID 与图片支持"
	current := tr("编辑模型")
	if newForm {
		title = "添加模型"
		subtitle = "填写模型 ID 与图片支持"
		current = tr("添加模型")
	}
	ui.Column(c).Gap(metric("Space/16")).Children(func() {
		settingsBreadcrumbBar(c, a.cancelModelForm,
			settingsCrumb{Label: tr("设置")},
			settingsCrumb{Label: tr("模型"), Action: a.showModelSelection},
			settingsCrumb{Label: tr("服务商与模型"), Action: a.showModelOverview},
			settingsCrumb{Label: current, Current: true},
		)
		settingsPageHeader(c, title, subtitle, func() {
			ui.Row(c).Gap(metric("Space/4")).AlignItems(ui.Center).Children(func() {
				if textButton(c, tr("取消")).Clicked() {
					a.cancelModelForm()
				}
				if primaryButton(c, tr("完成"), "check").Clicked() {
					a.applyModelForm(true)
				}
			})
		})
		ui.Column(c).Gap(metric("Space/12")).Children(func() {
			settingsStackedRow(c, "hash", tr("模型 ID"), func() {
				a.settingsAdaptiveTextField(c, &a.modelForm.modelID, "gpt-5.4", tr("模型 ID"), 200, 440)
			})
			settingsToggleRow(c, "image", tr("是否支持图片输入"), func() {
				settingsIconToggle(c, &a.modelForm.vision, "image", tr("是否支持图片输入"), uiSpacing.Controls.IconButtonSize)
			})
			settingsDivider(c)
			settingsToggleRow(c, "sliders", tr("是否显示更多选项"), func() {
				settingsIconToggle(c, &a.modelForm.more, "sliders", tr("是否显示更多选项"), uiSpacing.Controls.IconButtonSize)
				if a.modelForm.more && settingsIconButton(c, "refresh", tr("重置参数"), tr("重置参数"), uiSpacing.Controls.IconButtonSize).Clicked() {
					a.modelForm.parameters = modelParameterDraft{}
					a.modelForm.reasoningEffort = "default"
					a.modelForm.tokenLimitField = "max_tokens"
					a.status = tr("参数已重置")
				}
			})
			if a.modelForm.more {
				settingsStackedRow(c, "tag", tr("模型名称"), func() {
					a.settingsAdaptiveTextField(c, &a.modelForm.name, tr("显示名称"), tr("模型名称"), 180, 360)
				})
				ui.Row(c).Wrap().Gap(metric("Space/12")).Children(func() {
					settingsGridRow(c, "bolt", tr("思考等级"), func() {
						reasoningSelect(c, &a.modelForm.reasoningEffort).Label(tr("思考等级")).Tooltip(tr("思考等级")).Grow(1)
					})
					settingsGridRow(c, "thermometer", tr("温度"), func() {
						a.settingsTextField(c, &a.modelForm.parameters.Temperature, tr("默认"), tr("温度"),
							tr("0–2；留空不发送 temperature")).Grow(1)
					})
					settingsGridRow(c, "layers", tr("输出上限"), func() {
						a.settingsTextField(c, &a.modelForm.parameters.MaxOutputTokens, tr("默认"), tr("最大输出 Token"),
							tr("正整数；留空使用模型默认上限")).Grow(1)
					})
					settingsGridRow(c, "code", tr("输出上限格式"), func() {
						formSelect(c, &a.modelForm.tokenLimitField, []string{"max_tokens", "max_completion_tokens"}).
							Label(tr("输出上限格式")).Tooltip(tr("按供应商支持选择上限字段")).Grow(1)
					})
				})
				ui.Row(c).Wrap().Gap(metric("Space/12")).Children(func() {
					settingsGridRow(c, "sliders", "Top P", func() {
						a.settingsTextField(c, &a.modelForm.parameters.TopP, tr("默认"), "Top P",
							tr("0–1；通常只调整温度或 Top P 中的一项")).Grow(1)
					})
					settingsGridRow(c, "sliders", tr("频率惩罚"), func() {
						a.settingsTextField(c, &a.modelForm.parameters.FrequencyPenalty, tr("默认"), tr("频率惩罚"),
							tr("-2–2；正值降低重复内容的频率")).Grow(1)
					})
					settingsGridRow(c, "sliders", tr("存在惩罚"), func() {
						a.settingsTextField(c, &a.modelForm.parameters.PresencePenalty, tr("默认"), tr("存在惩罚"),
							tr("-2–2；正值鼓励使用尚未出现的内容")).Grow(1)
					})
					settingsGridRow(c, "shuffle", tr("随机种子"), func() {
						a.settingsTextField(c, &a.modelForm.parameters.Seed, tr("默认"), tr("随机种子"),
							tr("整数；需要模型支持，不保证完全复现")).Grow(1)
					})
				})
			}
		})
	})
}
