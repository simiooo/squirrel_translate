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
	usable := func(providerID string) bool {
		for _, model := range cfg.Models {
			if model.ProviderID == providerID {
				return true
			}
		}
		return false
	}
	counts := make(map[string]int)
	for _, provider := range cfg.Providers {
		if !usable(provider.ID) {
			continue
		}
		counts[provider.DisplayName()]++
	}
	options := make([]string, 0, len(cfg.Providers))
	labels := make(map[string]string, len(cfg.Providers))
	for _, provider := range cfg.Providers {
		if !usable(provider.ID) {
			continue
		}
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

// ensureModelSelection initializes the active model whenever a valid list is
// available but the saved reference is empty or stale. The selector calls this
// on every model-settings frame so a list that becomes populated after an add
// or delete always has a sensible current item.
func (a *application) ensureModelSelection() {
	if model, ok := a.draft.FindModel(a.draft.CurrentModelID); ok {
		if _, ok := a.draft.FindProvider(model.ProviderID); ok {
			return
		}
	}
	a.draft.CurrentModelID = ""
	for _, model := range a.draft.Models {
		if _, ok := a.draft.FindProvider(model.ProviderID); !ok {
			continue
		}
		a.draft.CurrentModelID = model.ID
		a.syncModelParameters()
		return
	}
	a.parameters = modelParameterDraft{}
}

func (a *application) deleteModelByID(id string) bool {
	index := -1
	removedProviderID := ""
	for i := range a.draft.Models {
		if a.draft.Models[i].ID == id {
			index = i
			removedProviderID = a.draft.Models[i].ProviderID
			a.draft.Models = append(a.draft.Models[:i], a.draft.Models[i+1:]...)
			break
		}
	}
	if index < 0 {
		return false
	}
	if a.draft.CurrentModelID == id {
		a.draft.CurrentModelID = ""
		for _, model := range a.draft.Models {
			if model.ProviderID == removedProviderID {
				a.draft.CurrentModelID = model.ID
				break
			}
		}
		a.syncModelParameters()
	}
	a.ensureModelSelection()
	a.status = tr("已删除模型，保存后生效")
	return true
}

func (a *application) deleteProviderByID(id string) bool {
	index := -1
	for i := range a.draft.Providers {
		if a.draft.Providers[i].ID == id {
			index = i
			a.draft.Providers = append(a.draft.Providers[:i], a.draft.Providers[i+1:]...)
			break
		}
	}
	if index < 0 {
		return false
	}
	models := a.draft.Models[:0]
	for _, model := range a.draft.Models {
		if model.ProviderID != id {
			models = append(models, model)
		}
	}
	a.draft.Models = models
	if current, ok := a.draft.FindModel(a.draft.CurrentModelID); !ok || current.ProviderID == id {
		a.draft.CurrentModelID = ""
	}
	a.ensureModelSelection()
	a.status = tr("已删除服务商，保存后生效")
	return true
}
