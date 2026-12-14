package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/simiooo/squirrel_translate/internal/core"
)

func TestLegacyConfigMigratesToProviderAndModel(t *testing.T) {
	s, _ := New(t.TempDir())
	path := filepath.Join(s.Dir, "settings.json")
	legacy := `{"endpoint":"https://api.deepseek.com","model":"legacy-model","reasoning_effort":"low","temperature":0,"seed":0,"max_output_tokens":4096,"token_limit_field":"max_completion_tokens"}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := s.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	provider, model, err := c.ActiveModel()
	if err != nil {
		t.Fatal(err)
	}
	if provider.ID != "default" || provider.Name != "DeepSeek" || provider.BaseURL != "https://api.deepseek.com" {
		t.Fatalf("legacy provider was not migrated: %+v", provider)
	}
	if model.ModelID != "legacy-model" || model.Name != "legacy-model" || model.ProviderID != provider.ID || model.Vision != true {
		t.Fatalf("legacy model was not migrated: %+v", model)
	}
	if c.CurrentModelID != model.ID || model.ReasoningEffort != "low" || model.TokenLimitField != "max_completion_tokens" ||
		model.Temperature == nil || *model.Temperature != 0 || model.Seed == nil || *model.Seed != 0 ||
		model.MaxOutputTokens == nil || *model.MaxOutputTokens != 4096 {
		t.Fatalf("legacy generation parameters were not migrated: current=%q model=%+v", c.CurrentModelID, model)
	}
	if err = s.SaveConfig(c); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var stored map[string]any
	if err = json.Unmarshal(data, &stored); err != nil {
		t.Fatal(err)
	}
	for _, legacyKey := range []string{"endpoint", "model", "reasoning_effort", "temperature", "token_limit_field"} {
		if _, ok := stored[legacyKey]; ok {
			t.Fatalf("new settings still contain legacy key %q: %v", legacyKey, stored)
		}
	}
	reloaded, err := s.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	_, saved, err := reloaded.ActiveModel()
	if err != nil || saved.ModelID != "legacy-model" || saved.Temperature == nil || *saved.Temperature != 0 ||
		saved.Seed == nil || *saved.Seed != 0 || saved.ReasoningEffort != "low" || saved.TokenLimitField != "max_completion_tokens" {
		t.Fatalf("migrated settings lost values across reload: %+v %v", saved, err)
	}
}

func TestModelParametersPersistWithZeroAndUnsetDefaults(t *testing.T) {
	s, _ := New(t.TempDir())
	path := filepath.Join(s.Dir, "settings.json")
	c := core.DefaultConfig()
	zero, limit, seed := 0.0, 4096, 0
	model := &c.Models[0]
	model.Temperature, model.PresencePenalty = &zero, &zero
	model.MaxOutputTokens, model.Seed = &limit, &seed
	model.TokenLimitField, model.ReasoningEffort = "max_completion_tokens", "xhigh"
	if err := s.SaveConfig(c); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var stored map[string]any
	_ = json.Unmarshal(data, &stored)
	savedModels, _ := stored["models"].([]any)
	if len(savedModels) != len(c.Models) {
		t.Fatalf("new settings did not persist a model list: %v", stored)
	}
	savedModel := savedModels[0].(map[string]any)
	if _, ok := stored["temperature"]; ok || savedModel["temperature"] != 0.0 || savedModel["presence_penalty"] != 0.0 || savedModel["seed"] != 0.0 {
		t.Fatal("persistent format conflated unset and zero", stored)
	}
	if _, ok := savedModel["top_p"]; ok {
		t.Fatal("unset parameter was written", savedModel)
	}
	reloaded, err := s.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	_, saved, err := reloaded.ActiveModel()
	if err != nil || saved.Temperature == nil || *saved.Temperature != 0 || saved.TopP != nil || *saved.Seed != 0 ||
		*saved.MaxOutputTokens != limit || saved.ReasoningEffort != "xhigh" || saved.TokenLimitField != "max_completion_tokens" {
		t.Fatal("settings lost optional parameters across reload", err)
	}
}
