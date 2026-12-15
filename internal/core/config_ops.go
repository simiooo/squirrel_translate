package core

import (
	"fmt"
	"strings"
)

// UniqueProviderID derives a stable unused provider identifier from base.
func UniqueProviderID(c Config, base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "custom"
	}
	id := base
	for i := 2; ; i++ {
		if _, exists := c.FindProvider(id); !exists {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

// UniqueModelID derives a stable unused local model identifier for a provider.
func UniqueModelID(c Config, providerID, modelID string) string {
	base := providerID + "/" + modelID
	if modelID == "" {
		base = providerID + "/model"
	}
	id := base
	for i := 2; ; i++ {
		if _, exists := c.FindModel(id); !exists {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

func (c Config) ProviderModels(providerID string) []Model {
	var out []Model
	for _, model := range c.Models {
		if model.ProviderID == providerID {
			out = append(out, model)
		}
	}
	return out
}

// ChooseModel selects an existing local model identifier.
func (c *Config) ChooseModel(id string) bool {
	if _, ok := c.FindModel(id); !ok {
		return false
	}
	c.CurrentModelID = id
	return true
}

// ChooseProvider selects the first model belonging to providerID.
func (c *Config) ChooseProvider(id string) bool {
	for _, model := range c.Models {
		if model.ProviderID == id {
			c.CurrentModelID = model.ID
			return true
		}
	}
	return false
}

// EnsureModelSelection repairs an empty or stale current model reference. It
// reports whether CurrentModelID changed.
func (c *Config) EnsureModelSelection() bool {
	previous := c.CurrentModelID
	if model, ok := c.FindModel(c.CurrentModelID); ok {
		if _, ok := c.FindProvider(model.ProviderID); ok {
			return false
		}
	}
	c.CurrentModelID = ""
	for _, model := range c.Models {
		if _, ok := c.FindProvider(model.ProviderID); !ok {
			continue
		}
		c.CurrentModelID = model.ID
		break
	}
	return c.CurrentModelID != previous
}

// DeleteModel removes a local model and keeps the current selection valid.
func (c *Config) DeleteModel(id string) bool {
	index := -1
	removedProviderID := ""
	for i := range c.Models {
		if c.Models[i].ID == id {
			index = i
			removedProviderID = c.Models[i].ProviderID
			c.Models = append(c.Models[:i], c.Models[i+1:]...)
			break
		}
	}
	if index < 0 {
		return false
	}
	if c.CurrentModelID == id {
		c.CurrentModelID = ""
		for _, model := range c.Models {
			if model.ProviderID == removedProviderID {
				c.CurrentModelID = model.ID
				break
			}
		}
	}
	c.EnsureModelSelection()
	return true
}

// DeleteProvider removes a provider together with all of its models and keeps
// the current selection valid when another provider remains.
func (c *Config) DeleteProvider(id string) bool {
	index := -1
	for i := range c.Providers {
		if c.Providers[i].ID == id {
			index = i
			c.Providers = append(c.Providers[:i], c.Providers[i+1:]...)
			break
		}
	}
	if index < 0 {
		return false
	}
	models := c.Models[:0]
	for _, model := range c.Models {
		if model.ProviderID != id {
			models = append(models, model)
		}
	}
	c.Models = models
	if current, ok := c.FindModel(c.CurrentModelID); !ok || current.ProviderID == id {
		c.CurrentModelID = ""
	}
	c.EnsureModelSelection()
	return true
}

// DictionaryText renders a dictionary entry in the compact copy format shared
// by every presentation surface.
func DictionaryText(d *Dictionary) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", d.Word, d.Pronunciation)
	for _, sense := range d.Senses {
		fmt.Fprintf(&b, "%s  %s\n", sense.PartOfSpeech, sense.Meaning)
		for _, example := range sense.Examples {
			fmt.Fprintf(&b, "%s\n%s\n", example.Text, example.Translation)
		}
	}
	return b.String()
}
