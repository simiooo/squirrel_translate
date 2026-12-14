//go:build windows

package main

import (
	"fmt"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/modelsdev"
)

func currentModelPtr(cfg *core.Config) *core.Model {
	for i := range cfg.Models {
		if cfg.Models[i].ID == cfg.CurrentModelID {
			return &cfg.Models[i]
		}
	}
	return nil
}

func currentProviderPtr(cfg *core.Config) *core.Provider {
	model := currentModelPtr(cfg)
	if model == nil {
		return nil
	}
	for i := range cfg.Providers {
		if cfg.Providers[i].ID == model.ProviderID {
			return &cfg.Providers[i]
		}
	}
	return nil
}

func currentModelParameters(cfg core.Config) core.ModelParameters {
	if model, ok := cfg.FindModel(cfg.CurrentModelID); ok {
		return model.ModelParameters
	}
	return core.DefaultModelParameters()
}

func configuredProviderOptions(cfg *core.Config) ([]string, map[string]string) {
	counts := make(map[string]int)
	for _, provider := range cfg.Providers {
		counts[provider.DisplayName()]++
	}
	options := make([]string, 0, len(cfg.Providers))
	labels := make(map[string]string, len(cfg.Providers))
	for _, provider := range cfg.Providers {
		label := provider.DisplayName()
		if counts[label] > 1 {
			label += " (" + provider.ID + ")"
		}
		options = append(options, provider.ID)
		labels[provider.ID] = label
	}
	return options, labels
}

func providerModelOptions(cfg *core.Config, providerID string) ([]string, map[string]string) {
	counts := make(map[string]int)
	for _, model := range cfg.Models {
		if model.ProviderID == providerID {
			counts[model.DisplayName()]++
		}
	}
	options := []string{}
	labels := make(map[string]string)
	for _, model := range cfg.Models {
		if model.ProviderID != providerID {
			continue
		}
		label := model.DisplayName()
		if counts[label] > 1 {
			label += " (" + model.ModelID + ")"
		}
		options = append(options, model.ID)
		labels[model.ID] = label
	}
	return options, labels
}

func uniqueProviderID(cfg *core.Config, base string) string {
	id := base
	for i := 2; ; i++ {
		if _, exists := cfg.FindProvider(id); !exists {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

func uniqueModelID(cfg *core.Config, providerID, modelID string) string {
	base := providerID + "/" + modelID
	if modelID == "" {
		base = providerID + "/model"
	}
	id := base
	for i := 2; ; i++ {
		if _, exists := cfg.FindModel(id); !exists {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

func (a *application) modelCatalog() modelsdev.Catalog {
	if len(a.catalog.Providers) > 0 {
		return a.catalog
	}
	return modelsdev.Fallback()
}

func catalogProviderFor(provider core.Provider, catalog modelsdev.Catalog) (modelsdev.Provider, bool) {
	if found, ok := catalog.FindProvider(provider.ID); ok {
		return found, true
	}
	return catalog.FindProviderByBaseURL(provider.BaseURL)
}

func (a *application) catalogProviderForCurrent() (modelsdev.Provider, bool) {
	provider := currentProviderPtr(&a.draft)
	if provider == nil {
		return modelsdev.Provider{}, false
	}
	return catalogProviderFor(*provider, a.modelCatalog())
}

func catalogQueryMatches(query string, values ...string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}
	return false
}

func (a *application) ensureProviderKey(providerID string) *string {
	if a.keys == nil {
		a.keys = map[string]string{}
	}
	if a.keyDrafts == nil {
		a.keyDrafts = map[string]*string{}
	}
	if draft, ok := a.keyDrafts[providerID]; ok {
		return draft
	}
	value := a.keys[providerID]
	a.keyDrafts[providerID] = &value
	return &value
}

func (a *application) loadProviderKeys(cfg core.Config) {
	a.keys = map[string]string{}
	a.keyDrafts = map[string]*string{}
	for _, provider := range cfg.Providers {
		value, _ := appSecrets.Get(providerSecretName(provider.ID))
		a.keys[provider.ID] = string(value)
		draft := string(value)
		a.keyDrafts[provider.ID] = &draft
	}
}

func (a *application) providerKeyVisible(providerID string) bool {
	return a.keyVisible != nil && a.keyVisible[providerID]
}

func (a *application) toggleProviderKeyVisible(providerID string) {
	if a.keyVisible == nil {
		a.keyVisible = map[string]bool{}
	}
	a.keyVisible[providerID] = !a.keyVisible[providerID]
}

func (a *application) currentKey(cfg core.Config) string {
	provider, _, err := cfg.ActiveModel()
	if err != nil {
		return ""
	}
	return a.keys[provider.ID]
}

func (a *application) commitModelParameters() bool {
	model := currentModelPtr(&a.draft)
	if model == nil {
		return true
	}
	parameters, err := a.parameters.apply(model.ModelParameters)
	if err != nil {
		a.status = err.Error()
		return false
	}
	model.ModelParameters = parameters
	return true
}

func (a *application) syncModelParameters() {
	if model := currentModelPtr(&a.draft); model != nil {
		a.parameters = parameterDraft(model.ModelParameters)
	} else {
		a.parameters = modelParameterDraft{}
	}
}

func (a *application) chooseModel(id string) bool {
	if _, ok := a.draft.FindModel(id); !ok {
		return false
	}
	if !a.commitModelParameters() {
		return false
	}
	a.draft.CurrentModelID = id
	a.syncModelParameters()
	return true
}

func (a *application) chooseProvider(id string) bool {
	for _, model := range a.draft.Models {
		if model.ProviderID == id {
			return a.chooseModel(model.ID)
		}
	}
	return false
}

func (a *application) addProviderFromCatalog(id string) {
	provider, model, ok := a.modelCatalog().DefaultModel(id)
	if !ok {
		return
	}
	if _, exists := a.draft.FindProvider(provider.ID); exists {
		a.chooseProvider(provider.ID)
		return
	}
	if !a.commitModelParameters() {
		return
	}
	a.draft.Providers = append(a.draft.Providers, core.Provider{ID: provider.ID, Name: provider.Name, BaseURL: provider.BaseURL})
	entry := core.Model{
		ID:              uniqueModelID(&a.draft, provider.ID, model.ID),
		ProviderID:      provider.ID,
		ModelID:         model.ID,
		Name:            model.Name,
		Vision:          model.Vision,
		ModelParameters: core.DefaultModelParameters(),
	}
	a.draft.Models = append(a.draft.Models, entry)
	a.ensureProviderKey(provider.ID)
	a.draft.CurrentModelID = entry.ID
	a.syncModelParameters()
	a.status = tr("已添加服务商，保存后生效")
}

func (a *application) addCustomProvider() {
	if !a.commitModelParameters() {
		return
	}
	id := uniqueProviderID(&a.draft, "custom")
	a.draft.Providers = append(a.draft.Providers, core.Provider{ID: id, Name: tr("自定义服务商"), BaseURL: "https://"})
	model := core.Model{
		ID:              uniqueModelID(&a.draft, id, ""),
		ProviderID:      id,
		Name:            tr("新模型"),
		ModelParameters: core.DefaultModelParameters(),
	}
	a.draft.Models = append(a.draft.Models, model)
	a.ensureProviderKey(id)
	a.draft.CurrentModelID = model.ID
	a.syncModelParameters()
	a.status = tr("已添加服务商，请填写地址和模型 ID 后保存")
}

func (a *application) addCatalogModel(model modelsdev.Model) {
	current := currentModelPtr(&a.draft)
	if current == nil || !a.commitModelParameters() {
		return
	}
	for _, existing := range a.draft.Models {
		if existing.ProviderID == current.ProviderID && existing.ModelID == model.ID {
			a.chooseModel(existing.ID)
			return
		}
	}
	entry := core.Model{
		ID:              uniqueModelID(&a.draft, current.ProviderID, model.ID),
		ProviderID:      current.ProviderID,
		ModelID:         model.ID,
		Name:            model.Name,
		Vision:          model.Vision,
		ModelParameters: core.DefaultModelParameters(),
	}
	a.draft.Models = append(a.draft.Models, entry)
	a.draft.CurrentModelID = entry.ID
	a.syncModelParameters()
	a.status = tr("已添加模型，保存后生效")
}

func (a *application) addCustomModel() {
	current := currentModelPtr(&a.draft)
	if current == nil || !a.commitModelParameters() {
		return
	}
	entry := core.Model{
		ID:              uniqueModelID(&a.draft, current.ProviderID, ""),
		ProviderID:      current.ProviderID,
		Name:            tr("新模型"),
		ModelParameters: core.DefaultModelParameters(),
	}
	a.draft.Models = append(a.draft.Models, entry)
	a.draft.CurrentModelID = entry.ID
	a.syncModelParameters()
	a.status = tr("已添加模型，请填写模型 ID 后保存")
}

func (a *application) deleteCurrentModel() {
	if len(a.draft.Models) <= 1 {
		return
	}
	index := -1
	for i := range a.draft.Models {
		if a.draft.Models[i].ID == a.draft.CurrentModelID {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	providerID := a.draft.Models[index].ProviderID
	a.draft.Models = append(a.draft.Models[:index], a.draft.Models[index+1:]...)
	if len(a.draft.Providers) > 1 {
		hasModel := false
		for _, model := range a.draft.Models {
			if model.ProviderID == providerID {
				hasModel = true
				break
			}
		}
		if !hasModel {
			for i := range a.draft.Providers {
				if a.draft.Providers[i].ID == providerID {
					a.draft.Providers = append(a.draft.Providers[:i], a.draft.Providers[i+1:]...)
					break
				}
			}
		}
	}
	next := a.draft.Models[0].ID
	for _, model := range a.draft.Models {
		if model.ProviderID == providerID {
			next = model.ID
			break
		}
	}
	a.draft.CurrentModelID = next
	a.syncModelParameters()
	a.status = tr("已删除模型，保存后生效")
}

func (a *application) deleteCurrentProvider() {
	if len(a.draft.Providers) <= 1 {
		return
	}
	provider := currentProviderPtr(&a.draft)
	if provider == nil {
		return
	}
	providerID := provider.ID
	providers := a.draft.Providers[:0]
	for _, p := range a.draft.Providers {
		if p.ID != providerID {
			providers = append(providers, p)
		}
	}
	a.draft.Providers = providers
	models := a.draft.Models[:0]
	for _, m := range a.draft.Models {
		if m.ProviderID != providerID {
			models = append(models, m)
		}
	}
	a.draft.Models = models
	if len(a.draft.Models) > 0 {
		a.draft.CurrentModelID = a.draft.Models[0].ID
	}
	a.syncModelParameters()
	a.status = tr("已删除服务商，保存后生效")
}
