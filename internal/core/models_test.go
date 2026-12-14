package core

import "testing"

func TestCurrentModelValidationAndIsolation(t *testing.T) {
	c := DefaultConfig()
	c.CurrentModelID = "deepseek/deepseek-v4-pro"
	provider, model, err := c.ActiveModel()
	if err != nil || provider.ID != "deepseek" || model.ModelID != "deepseek-v4-pro" {
		t.Fatalf("active model was not resolved: %+v %+v %v", provider, model, err)
	}
	if err := c.Check(); err != nil {
		t.Fatalf("multiple valid models were rejected: %v", err)
	}
	copy := c.Clone()
	copy.Models[1].Name = "changed"
	copy.Models[1].ReasoningEffort = "high"
	if c.Models[1].Name != "DeepSeek V4 Pro" || c.Models[1].ReasoningEffort != "default" {
		t.Fatal("editing a cloned configuration changed the source")
	}
}

func TestInvalidProviderAndModelReferencesAreRejected(t *testing.T) {
	for name, mutate := range map[string]func(*Config){
		"missing current model": func(c *Config) { c.CurrentModelID = "missing" },
		"missing provider":      func(c *Config) { c.Models[0].ProviderID = "missing" },
		"duplicate model id": func(c *Config) {
			c.Models = append(c.Models, c.Models[0])
		},
		"duplicate provider id": func(c *Config) {
			c.Providers = append(c.Providers, c.Providers[0])
		},
		"invalid provider id": func(c *Config) { c.Providers[0].ID = "bad id" },
		"invalid base url":    func(c *Config) { c.Providers[0].BaseURL = "https://host?key=secret" },
		"empty model id":      func(c *Config) { c.Models[0].ModelID = " " },
		"invalid reasoning":   func(c *Config) { c.Models[0].ReasoningEffort = "unknown" },
	} {
		t.Run(name, func(t *testing.T) {
			c := DefaultConfig()
			mutate(&c)
			if err := c.Check(); err == nil {
				t.Fatalf("invalid configuration was accepted: %+v", c)
			}
		})
	}
}
