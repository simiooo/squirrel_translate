// Package modelsdev imports the provider and model catalog published by
// models.dev (MIT, https://models.dev). The application keeps a compact local
// cache and refreshes it periodically; the fallback below is used before the
// first successful download and when the network is unavailable.
package modelsdev

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	DefaultURL      = "https://models.dev/experimental/v2.0/api.json?type=chat"
	cacheVersion    = 1
	maxCatalogBytes = 64 << 20
	RefreshInterval = 24 * time.Hour
)

type Model struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Vision     bool   `json:"vision,omitempty"`
	Reasoning  bool   `json:"reasoning,omitempty"`
	Structured bool   `json:"structured,omitempty"`
}

type Provider struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	BaseURL string  `json:"base_url"`
	Models  []Model `json:"models"`
}

type Catalog struct {
	Version   int        `json:"version"`
	Source    string     `json:"source,omitempty"`
	UpdatedAt time.Time  `json:"updated_at,omitempty"`
	Providers []Provider `json:"providers"`
}

// fallback mirrors the small curated catalog shown before the first models.dev
// download succeeds. Models are deliberately ordered with the preferred
// default first.
var fallback = Catalog{Version: cacheVersion, Providers: []Provider{
	{
		ID: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
		Models: []Model{
			{ID: "deepseek-flash", Name: "DeepSeek Flash", Vision: true, Reasoning: true, Structured: true},
			{ID: "deepseek-v4-pro", Name: "DeepSeek V4 Pro", Reasoning: true, Structured: true},
		},
	},
	{
		ID: "openai", Name: "OpenAI", BaseURL: "https://api.openai.com/v1",
		Models: []Model{
			{ID: "gpt-5.4", Name: "GPT-5.4", Vision: true, Reasoning: true, Structured: true},
			{ID: "gpt-5.4-mini", Name: "GPT-5.4 mini", Vision: true, Reasoning: true, Structured: true},
		},
	},
	{
		ID: "alibaba-cn", Name: "Alibaba (China)", BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Models: []Model{
			{ID: "qwen3.8-flash", Name: "Qwen3.8 Flash", Vision: true, Reasoning: true, Structured: true},
			{ID: "qwen3.8-max", Name: "Qwen3.8 Max", Vision: true, Reasoning: true, Structured: true},
			{ID: "qwen3.7-plus", Name: "Qwen3.7 Plus", Vision: true, Reasoning: true, Structured: true},
		},
	},
	{
		ID: "zhipuai", Name: "Zhipu AI", BaseURL: "https://open.bigmodel.cn/api/paas/v4",
		Models: []Model{
			{ID: "glm-5.3-flash", Name: "GLM-5.3-Flash", Vision: true, Reasoning: true, Structured: true},
			{ID: "glm-5.4", Name: "GLM-5.4", Vision: true, Reasoning: true, Structured: true},
			{ID: "glm-5.3", Name: "GLM-5.3", Reasoning: true, Structured: true},
		},
	},
	{
		ID: "moonshotai", Name: "Moonshot AI", BaseURL: "https://api.moonshot.ai/v1",
		Models: []Model{
			{ID: "kimi-k3.1-pro", Name: "Kimi K3.1 Pro", Vision: true, Reasoning: true, Structured: true},
			{ID: "kimi-k3", Name: "Kimi K3", Vision: true, Reasoning: true, Structured: true},
		},
	},
}}

func (c Catalog) Clone() Catalog {
	out := c
	out.Providers = make([]Provider, len(c.Providers))
	for i, provider := range c.Providers {
		out.Providers[i] = provider
		out.Providers[i].Models = append([]Model(nil), provider.Models...)
	}
	return out
}

func Fallback() Catalog { return fallback.Clone() }

func (c Catalog) FindProvider(id string) (Provider, bool) {
	for _, provider := range c.Providers {
		if provider.ID == id {
			return provider, true
		}
	}
	return Provider{}, false
}

func (c Catalog) FindProviderByBaseURL(baseURL string) (Provider, bool) {
	want := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	for _, provider := range c.Providers {
		if strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/") == want {
			return provider, true
		}
	}
	return Provider{}, false
}

// DefaultModel prefers the curated default for a known provider and otherwise
// uses the first (newest) chat model returned by the catalog.
func (c Catalog) DefaultModel(providerID string) (Provider, Model, bool) {
	provider, ok := c.FindProvider(providerID)
	if !ok || len(provider.Models) == 0 {
		return Provider{}, Model{}, false
	}
	if preferred, ok := fallback.FindProvider(providerID); ok {
		for _, fallbackModel := range preferred.Models {
			for _, model := range provider.Models {
				if model.ID == fallbackModel.ID {
					return provider, model, true
				}
			}
		}
	}
	return provider, provider.Models[0], true
}

func (c Catalog) Stale(now time.Time) bool {
	return c.UpdatedAt.IsZero() || now.Sub(c.UpdatedAt) > RefreshInterval
}

type rawCatalog map[string]rawProvider

type rawProvider struct {
	ID     string              `json:"id"`
	Name   string              `json:"name"`
	Models map[string]rawModel `json:"models"`
}

type rawModel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	ReleaseDate string `json:"release_date"`
	Modalities  struct {
		Input []string `json:"input"`
	} `json:"modalities"`
	Capabilities struct {
		Reasoning struct {
			Supported bool `json:"supported"`
		} `json:"reasoning"`
		StructuredOutput bool `json:"structured_output"`
	} `json:"capabilities"`
	API map[string]struct {
		BaseURL string `json:"base_url"`
	} `json:"api"`
}

// Parse converts the v2 models.dev response into the compact, persisted
// catalog. Providers whose Chat Completions endpoint depends on deployment
// variables (for example Azure or Bedrock) are skipped until the user adds
// them manually with a concrete address.
func Parse(data []byte) (Catalog, error) {
	var raw rawCatalog
	if err := json.Unmarshal(data, &raw); err != nil {
		return Catalog{}, err
	}
	providers := make([]Provider, 0, len(raw))
	for rawProviderID, rp := range raw {
		providerID := rp.ID
		if providerID == "" {
			providerID = rawProviderID
		}
		type candidate struct {
			model       rawModel
			baseURL     string
			name        string
			releaseDate string
		}
		var candidates []candidate
		baseCounts := map[string]int{}
		for rawModelID, rm := range rp.Models {
			if rm.ID == "" {
				rm.ID = rawModelID
			}
			if rm.Type != "" && rm.Type != "chat" {
				continue
			}
			if rm.Status == "deprecated" {
				continue
			}
			api, ok := rm.API["chat-completions"]
			if !ok {
				continue
			}
			baseURL := strings.TrimSpace(api.BaseURL)
			if baseURL == "" || strings.Contains(baseURL, "${") || !validBaseURL(baseURL) {
				continue
			}
			name := strings.TrimSpace(rm.Name)
			if name == "" {
				name = rm.ID
			}
			candidates = append(candidates, candidate{model: rm, baseURL: baseURL, name: name, releaseDate: rm.ReleaseDate})
			baseCounts[strings.TrimRight(baseURL, "/")]++
		}
		if len(candidates) == 0 {
			continue
		}
		bestBase, bestCount := "", -1
		for base, count := range baseCounts {
			if count > bestCount || (count == bestCount && base < bestBase) {
				bestBase, bestCount = base, count
			}
		}
		type providerModel struct {
			Model
			releaseDate string
		}
		var collected []providerModel
		for _, candidate := range candidates {
			if strings.TrimRight(candidate.baseURL, "/") != bestBase {
				continue
			}
			collected = append(collected, providerModel{
				Model: Model{
					ID:         candidate.model.ID,
					Name:       candidate.name,
					Vision:     acceptsImages(candidate.model.Modalities.Input),
					Reasoning:  candidate.model.Capabilities.Reasoning.Supported,
					Structured: candidate.model.Capabilities.StructuredOutput,
				},
				releaseDate: candidate.releaseDate,
			})
		}
		if len(collected) == 0 {
			continue
		}
		sort.SliceStable(collected, func(i, j int) bool {
			if collected[i].releaseDate != collected[j].releaseDate {
				return collected[i].releaseDate > collected[j].releaseDate
			}
			if strings.ToLower(collected[i].Name) != strings.ToLower(collected[j].Name) {
				return strings.ToLower(collected[i].Name) < strings.ToLower(collected[j].Name)
			}
			return collected[i].ID < collected[j].ID
		})
		models := make([]Model, len(collected))
		for i, model := range collected {
			models[i] = model.Model
		}
		name := strings.TrimSpace(rp.Name)
		if name == "" {
			name = providerID
		}
		providers = append(providers, Provider{
			ID:      providerID,
			Name:    name,
			BaseURL: bestBase,
			Models:  models,
		})
	}
	sort.Slice(providers, func(i, j int) bool {
		if strings.ToLower(providers[i].Name) != strings.ToLower(providers[j].Name) {
			return strings.ToLower(providers[i].Name) < strings.ToLower(providers[j].Name)
		}
		return providers[i].ID < providers[j].ID
	})
	return Catalog{Version: cacheVersion, Providers: providers}, nil
}

func acceptsImages(inputs []string) bool {
	for _, input := range inputs {
		if input == "image" || strings.HasPrefix(input, "image/") {
			return true
		}
	}
	return false
}

func validBaseURL(value string) bool {
	// Keep this check local to avoid importing application core config types.
	if !strings.HasPrefix(value, "https://") && !strings.HasPrefix(value, "http://") {
		return false
	}
	if strings.ContainsAny(value, " \t\r\n\"'") {
		return false
	}
	return true
}

func Fetch(ctx context.Context, client *http.Client, sourceURL string) (Catalog, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if sourceURL == "" {
		sourceURL = DefaultURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return Catalog{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "SquirrelTranslate")
	resp, err := client.Do(req)
	if err != nil {
		return Catalog{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Catalog{}, fmt.Errorf("models.dev returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogBytes+1))
	if err != nil {
		return Catalog{}, err
	}
	if len(data) > maxCatalogBytes {
		return Catalog{}, fmt.Errorf("models.dev catalog exceeds %d bytes", maxCatalogBytes)
	}
	catalog, err := Parse(data)
	if err != nil {
		return Catalog{}, err
	}
	catalog.Source = sourceURL
	catalog.UpdatedAt = time.Now()
	return catalog, nil
}

func Load(path string) (Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var catalog Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return Catalog{}, err
	}
	if catalog.Version != cacheVersion || len(catalog.Providers) == 0 {
		return Catalog{}, fmt.Errorf("unsupported models.dev cache")
	}
	return catalog, nil
}

func Save(path string, catalog Catalog) error {
	if catalog.Version == 0 {
		catalog.Version = cacheVersion
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".models-*")
	if err != nil {
		return err
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
