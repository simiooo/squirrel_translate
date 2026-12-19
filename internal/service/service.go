// Package service is the headless application kernel shared by the desktop UI
// and the CLI. It owns configuration, provider/model management, translation,
// vocabulary and asynchronous job persistence so additional interaction
// surfaces can reuse the same behavior and locking rules.
package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/credentials"
	"github.com/simiooo/squirrel_translate/internal/modelsdev"
	"github.com/simiooo/squirrel_translate/internal/store"
)

type Service struct {
	Store *store.Store
	Keys  credentials.Store
}

func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "SquirrelTranslate"), nil
}

// New builds a service on an existing store so the desktop application and the
// CLI share one kernel.
func New(st *store.Store) *Service {
	return &Service{Store: st, Keys: credentials.System()}
}

func Open(dir string) (*Service, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		var err error
		dir, err = DefaultDir()
		if err != nil {
			return nil, err
		}
	}
	st, err := store.New(dir)
	if err != nil {
		return nil, err
	}
	return &Service{Store: st, Keys: credentials.System()}, nil
}

func (s *Service) keyStore() credentials.Store {
	if s != nil && s.Keys != nil {
		return s.Keys
	}
	return credentials.System()
}

func (s *Service) providerHasKey(providerID string) bool {
	key, err := s.providerKey(providerID)
	return err == nil && strings.TrimSpace(key) != ""
}

func (s *Service) providerKey(providerID string) (string, error) {
	key, err := s.keyStore().GetProviderKey(providerID)
	if err == nil {
		return key, nil
	}
	if errors.Is(err, credentials.ErrNotFound) {
		return "", nil
	}
	return "", fmt.Errorf("读取 API Key 失败：%w", err)
}

func (s *Service) Config() (core.Config, error) {
	return s.Store.LoadConfig()
}

func (s *Service) SaveConfig(c core.Config) error {
	return s.Store.SaveConfig(c)
}

type ProviderInfo struct {
	core.Provider
	Models           int  `json:"models"`
	Current          bool `json:"current"`
	APIKeyConfigured bool `json:"api_key_configured"`
}

type ModelInfo struct {
	core.Model
	ProviderName string `json:"provider_name"`
	Current      bool   `json:"current"`
}

type CurrentInfo struct {
	Provider         core.Provider `json:"provider"`
	Model            core.Model    `json:"model"`
	APIKeyConfigured bool          `json:"api_key_configured"`
}

func (s *Service) Current() (CurrentInfo, error) {
	cfg, err := s.Config()
	if err != nil {
		return CurrentInfo{}, err
	}
	provider, model, err := cfg.ActiveModel()
	if err != nil {
		return CurrentInfo{}, err
	}
	return CurrentInfo{Provider: provider, Model: model, APIKeyConfigured: s.providerHasKey(provider.ID)}, nil
}

func (s *Service) ListProviders() ([]ProviderInfo, error) {
	cfg, err := s.Config()
	if err != nil {
		return nil, err
	}
	currentProviderID := ""
	if provider, _, activeErr := cfg.ActiveModel(); activeErr == nil {
		currentProviderID = provider.ID
	}
	out := make([]ProviderInfo, 0, len(cfg.Providers))
	for _, provider := range cfg.Providers {
		models := len(cfg.ProviderModels(provider.ID))
		out = append(out, ProviderInfo{
			Provider:         provider,
			Models:           models,
			Current:          provider.ID == currentProviderID,
			APIKeyConfigured: s.providerHasKey(provider.ID),
		})
	}
	return out, nil
}

func (s *Service) GetProvider(id string) (ProviderInfo, error) {
	id = strings.TrimSpace(id)
	cfg, err := s.Config()
	if err != nil {
		return ProviderInfo{}, err
	}
	provider, ok := cfg.FindProvider(id)
	if !ok {
		return ProviderInfo{}, fmt.Errorf("服务商不存在：%s", id)
	}
	currentProviderID := ""
	if active, _, activeErr := cfg.ActiveModel(); activeErr == nil {
		currentProviderID = active.ID
	}
	return ProviderInfo{
		Provider:         provider,
		Models:           len(cfg.ProviderModels(provider.ID)),
		Current:          provider.ID == currentProviderID,
		APIKeyConfigured: s.providerHasKey(provider.ID),
	}, nil
}

func (s *Service) ProviderKeyConfigured(id string) (bool, error) {
	id = strings.TrimSpace(id)
	if _, err := s.GetProvider(id); err != nil {
		return false, err
	}
	return s.providerHasKey(id), nil
}

func (s *Service) ListModels(providerID string) ([]ModelInfo, error) {
	providerID = strings.TrimSpace(providerID)
	cfg, err := s.Config()
	if err != nil {
		return nil, err
	}
	if providerID != "" {
		if _, ok := cfg.FindProvider(providerID); !ok {
			return nil, fmt.Errorf("服务商不存在：%s", providerID)
		}
	}
	out := make([]ModelInfo, 0, len(cfg.Models))
	for _, model := range cfg.Models {
		if providerID != "" && model.ProviderID != providerID {
			continue
		}
		providerName := ""
		if provider, ok := cfg.FindProvider(model.ProviderID); ok {
			providerName = provider.DisplayName()
		}
		out = append(out, ModelInfo{Model: model, ProviderName: providerName, Current: model.ID == cfg.CurrentModelID})
	}
	return out, nil
}

func (s *Service) GetModel(id string) (ModelInfo, error) {
	id = strings.TrimSpace(id)
	cfg, err := s.Config()
	if err != nil {
		return ModelInfo{}, err
	}
	model, ok := cfg.FindModel(id)
	if !ok {
		return ModelInfo{}, fmt.Errorf("模型不存在：%s", id)
	}
	providerName := ""
	if provider, ok := cfg.FindProvider(model.ProviderID); ok {
		providerName = provider.DisplayName()
	}
	return ModelInfo{Model: model, ProviderName: providerName, Current: model.ID == cfg.CurrentModelID}, nil
}

func (s *Service) Catalog() modelsdev.Catalog {
	if cached, err := modelsdev.Load(filepath.Join(s.Store.Dir, "models.dev.json")); err == nil {
		return cached
	}
	return modelsdev.Fallback()
}

func (s *Service) RefreshCatalog(ctx context.Context) (modelsdev.Catalog, error) {
	catalog, err := modelsdev.Fetch(ctx, nil, modelsdev.DefaultURL)
	if err != nil {
		return modelsdev.Catalog{}, err
	}
	if err := modelsdev.Save(filepath.Join(s.Store.Dir, "models.dev.json"), catalog); err != nil {
		return modelsdev.Catalog{}, err
	}
	return catalog, nil
}
