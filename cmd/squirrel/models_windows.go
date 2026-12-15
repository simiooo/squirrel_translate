//go:build windows

package main

import (
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/credentials"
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
	return core.UniqueProviderID(*cfg, base)
}

func uniqueModelID(cfg *core.Config, providerID, modelID string) string {
	return core.UniqueModelID(*cfg, providerID, modelID)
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
		value, _ := credentials.System().GetProviderKey(provider.ID)
		a.keys[provider.ID] = value
		draft := value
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
	if !a.draft.ChooseModel(id) {
		return false
	}
	a.syncModelParameters()
	return true
}

func (a *application) chooseProvider(id string) bool {
	if !a.draft.ChooseProvider(id) {
		return false
	}
	a.syncModelParameters()
	return true
}

// ensureModelSelection initializes the active model whenever a valid list is
// available but the saved reference is empty or stale. The selector calls this
// on every model-settings frame so a list that becomes populated after an add
// or delete always has a sensible current item.
func (a *application) ensureModelSelection() {
	if a.draft.EnsureModelSelection() {
		a.syncModelParameters()
	}
	if currentModelPtr(&a.draft) == nil {
		a.parameters = modelParameterDraft{}
	}
}

func (a *application) deleteModelByID(id string) bool {
	previous := a.draft.CurrentModelID
	if !a.draft.DeleteModel(id) {
		return false
	}
	if a.draft.CurrentModelID != previous {
		a.syncModelParameters()
	}
	a.status = tr("已删除模型，保存后生效")
	return true
}

func (a *application) deleteProviderByID(id string) bool {
	previous := a.draft.CurrentModelID
	if !a.draft.DeleteProvider(id) {
		return false
	}
	if a.draft.CurrentModelID != previous {
		a.syncModelParameters()
	}
	a.status = tr("已删除服务商，保存后生效")
	return true
}
