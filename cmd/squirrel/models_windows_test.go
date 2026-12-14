//go:build windows

package main

import (
	"testing"

	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestModelSelectionKeepsPerModelParametersAndProviderKeys(t *testing.T) {
	a := &application{cfg: core.DefaultConfig(), draft: core.DefaultConfig()}
	a.keys = map[string]string{}
	a.keyDrafts = map[string]*string{}
	a.parameters = parameterDraft(currentModelParameters(a.draft))
	a.parameters.Temperature = "0.25"
	if !a.commitModelParameters() {
		t.Fatal(a.status)
	}
	if model := currentModelPtr(&a.draft); model.Temperature == nil || *model.Temperature != 0.25 {
		t.Fatal("edited parameters were not stored on the current model")
	}
	if !a.chooseModel("deepseek/deepseek-v4-pro") {
		t.Fatal(a.status)
	}
	if model := currentModelPtr(&a.draft); model.Temperature != nil || a.parameters.Temperature != "" {
		t.Fatalf("another model inherited parameters: model=%+v draft=%+v", model.Temperature, a.parameters)
	}
	if !a.chooseModel("deepseek/deepseek-flash") || a.parameters.Temperature != "0.25" {
		t.Fatalf("switching back lost the model's parameters: %+v", a.parameters)
	}
	openAI, ok := a.modelCatalog().FindProvider("openai")
	if !ok {
		t.Fatal("test catalog has no OpenAI provider")
	}
	a.startCatalogProviderForm(openAI)
	if !a.applyProviderForm(false) {
		t.Fatal(a.status)
	}
	provider, model, err := a.draft.ActiveModel()
	if err != nil || provider.ID != "openai" || model.ModelID != "gpt-5.4" {
		t.Fatalf("preset provider did not select its first model: %+v %+v %v", provider, model, err)
	}
	*a.ensureProviderKey("openai") = "draft-key"
	if got := a.currentKey(a.draft); got != "" {
		t.Fatalf("unsaved key was used for a request: %q", got)
	}
	if providerSecretName("default") != "llm-api-key" || providerSecretName("openai") != "llm-api-key:openai" {
		t.Fatal("provider credential names do not preserve the legacy key")
	}
	if !a.deleteProviderByID("openai") {
		t.Fatal("could not delete OpenAI")
	}
	if provider, _, err = a.draft.ActiveModel(); err != nil || provider.ID != "deepseek" {
		t.Fatalf("deleting the provider did not select a remaining model: %+v %v", provider, err)
	}
}

func TestCatalogMatchesMigratedProviderByBaseURL(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.Providers[0].ID = "default"
	for i := range cfg.Models {
		cfg.Models[i].ProviderID = "default"
	}
	a := &application{draft: cfg}
	provider, ok := a.catalogProviderForCurrent()
	if !ok || provider.ID != "deepseek" {
		t.Fatalf("migrated provider did not match the models.dev entry: %+v %v", provider, ok)
	}
}
