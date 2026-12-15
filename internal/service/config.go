package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/credentials"
)

type ProviderInput struct {
	ID      string
	Name    string
	BaseURL string
	APIKey  *string
}

type ProviderUpdate struct {
	Name    *string
	BaseURL *string
	APIKey  *string
}

type ModelInput struct {
	ProviderID string
	ID         string
	ModelID    string
	Name       string
	Vision     *bool
	Parameters *core.ModelParameters
}

type ModelUpdate struct {
	ModelID    *string
	Name       *string
	Vision     *bool
	Parameters *core.ModelParameters
}

// changeKey applies an optional key mutation inside a configuration
// transaction and returns a rollback that restores the previous credential.
func (s *Service) changeKey(providerID string, newKey *string) (func() error, error) {
	if newKey == nil {
		return nil, nil
	}
	old, oldErr := s.keyStore().GetProviderKey(providerID)
	if oldErr != nil && !errors.Is(oldErr, credentials.ErrNotFound) {
		return nil, fmt.Errorf("读取原有密钥失败：%w", oldErr)
	}
	oldKey := ""
	hadOld := false
	if oldErr == nil && old != "" {
		oldKey = old
		hadOld = true
	}
	if err := s.keyStore().SetProviderKey(providerID, *newKey); err != nil {
		return nil, err
	}
	return func() error {
		if hadOld {
			return s.keyStore().SetProviderKey(providerID, oldKey)
		}
		return s.keyStore().DeleteProviderKey(providerID)
	}, nil
}

func (s *Service) deleteKey(providerID string) (func() error, error) {
	old, oldErr := s.keyStore().GetProviderKey(providerID)
	if oldErr != nil && !errors.Is(oldErr, credentials.ErrNotFound) {
		return nil, fmt.Errorf("读取原有密钥失败：%w", oldErr)
	}
	oldKey := ""
	hadOld := false
	if oldErr == nil && old != "" {
		oldKey = old
		hadOld = true
	}
	if err := s.keyStore().DeleteProviderKey(providerID); err != nil {
		return nil, err
	}
	return func() error {
		if hadOld {
			return s.keyStore().SetProviderKey(providerID, oldKey)
		}
		return nil
	}, nil
}

func (s *Service) AddProvider(in ProviderInput) (core.Provider, error) {
	id := strings.TrimSpace(in.ID)
	name := strings.TrimSpace(in.Name)
	baseURL := strings.TrimSpace(in.BaseURL)
	if id == "" {
		return core.Provider{}, fmt.Errorf("请填写服务商标识")
	}
	var rollback func() error
	cfg, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if _, exists := c.FindProvider(id); exists {
			return nil, fmt.Errorf("服务商已存在：%s", id)
		}
		c.Providers = append(c.Providers, core.Provider{ID: id, Name: name, BaseURL: baseURL})
		var keyErr error
		rollback, keyErr = s.changeKey(id, in.APIKey)
		if keyErr != nil {
			return nil, fmt.Errorf("密钥保存失败：%w", keyErr)
		}
		return rollback, nil
	})
	if err != nil {
		return core.Provider{}, err
	}
	provider, _ := cfg.FindProvider(id)
	return provider, nil
}

func (s *Service) UpdateProvider(id string, in ProviderUpdate) (core.Provider, error) {
	id = strings.TrimSpace(id)
	cfg, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		index := -1
		for i := range c.Providers {
			if c.Providers[i].ID == id {
				index = i
				break
			}
		}
		if index < 0 {
			return nil, fmt.Errorf("服务商不存在：%s", id)
		}
		if in.Name != nil {
			c.Providers[index].Name = strings.TrimSpace(*in.Name)
		}
		if in.BaseURL != nil {
			c.Providers[index].BaseURL = strings.TrimSpace(*in.BaseURL)
		}
		rollback, keyErr := s.changeKey(id, in.APIKey)
		if keyErr != nil {
			return nil, fmt.Errorf("密钥保存失败：%w", keyErr)
		}
		return rollback, nil
	})
	if err != nil {
		return core.Provider{}, err
	}
	provider, _ := cfg.FindProvider(id)
	return provider, nil
}

func (s *Service) RemoveProvider(id string) error {
	id = strings.TrimSpace(id)
	_, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if _, ok := c.FindProvider(id); !ok {
			return nil, fmt.Errorf("服务商不存在：%s", id)
		}
		if !c.DeleteProvider(id) {
			return nil, fmt.Errorf("服务商不存在：%s", id)
		}
		rollback, keyErr := s.deleteKey(id)
		if keyErr != nil {
			return nil, fmt.Errorf("密钥删除失败：%w", keyErr)
		}
		return rollback, nil
	})
	return err
}

func (s *Service) UseProvider(id string) (CurrentInfo, error) {
	id = strings.TrimSpace(id)
	cfg, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if _, ok := c.FindProvider(id); !ok {
			return nil, fmt.Errorf("服务商不存在：%s", id)
		}
		if !c.ChooseProvider(id) {
			return nil, fmt.Errorf("服务商还没有可用模型：%s", id)
		}
		return nil, nil
	})
	if err != nil {
		return CurrentInfo{}, err
	}
	provider, model, err := cfg.ActiveModel()
	if err != nil {
		return CurrentInfo{}, err
	}
	return CurrentInfo{Provider: provider, Model: model, APIKeyConfigured: s.providerHasKey(provider.ID)}, nil
}

func (s *Service) SetProviderKey(providerID, key string) error {
	providerID = strings.TrimSpace(providerID)
	return s.Store.WithConfigLock(func(cfg core.Config) error {
		if _, ok := cfg.FindProvider(providerID); !ok {
			return fmt.Errorf("服务商不存在：%s", providerID)
		}
		if err := s.keyStore().SetProviderKey(providerID, key); err != nil {
			return fmt.Errorf("密钥保存失败：%w", err)
		}
		return nil
	})
}

func (s *Service) ClearProviderKey(providerID string) error {
	providerID = strings.TrimSpace(providerID)
	return s.Store.WithConfigLock(func(cfg core.Config) error {
		if _, ok := cfg.FindProvider(providerID); !ok {
			return fmt.Errorf("服务商不存在：%s", providerID)
		}
		if err := s.keyStore().DeleteProviderKey(providerID); err != nil {
			return fmt.Errorf("密钥删除失败：%w", err)
		}
		return nil
	})
}

func (s *Service) AddModel(in ModelInput) (core.Model, error) {
	providerID := strings.TrimSpace(in.ProviderID)
	modelID := strings.TrimSpace(in.ModelID)
	if modelID == "" {
		return core.Model{}, fmt.Errorf("请填写模型 ID")
	}
	localID := strings.TrimSpace(in.ID)
	vision := true
	if in.Vision != nil {
		vision = *in.Vision
	}
	params := core.DefaultModelParameters()
	if in.Parameters != nil {
		params = in.Parameters.Clone()
	}
	var returned core.Model
	_, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if _, ok := c.FindProvider(providerID); !ok {
			return nil, fmt.Errorf("服务商不存在：%s", providerID)
		}
		if localID == "" {
			localID = core.UniqueModelID(*c, providerID, modelID)
		} else if _, exists := c.FindModel(localID); exists {
			return nil, fmt.Errorf("模型已存在：%s", localID)
		}
		entry := core.Model{
			ID:              localID,
			ProviderID:      providerID,
			ModelID:         modelID,
			Name:            strings.TrimSpace(in.Name),
			Vision:          vision,
			ModelParameters: params.Clone(),
		}
		c.Models = append(c.Models, entry)
		c.CurrentModelID = entry.ID
		returned = entry
		return nil, nil
	})
	if err != nil {
		return core.Model{}, err
	}
	return returned, nil
}

func (s *Service) UpdateModel(id string, in ModelUpdate) (core.Model, error) {
	id = strings.TrimSpace(id)
	var returned core.Model
	_, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		index := -1
		for i := range c.Models {
			if c.Models[i].ID == id {
				index = i
				break
			}
		}
		if index < 0 {
			return nil, fmt.Errorf("模型不存在：%s", id)
		}
		model := &c.Models[index]
		if in.ModelID != nil {
			modelID := strings.TrimSpace(*in.ModelID)
			if modelID == "" {
				return nil, fmt.Errorf("请填写模型 ID")
			}
			model.ModelID = modelID
		}
		if in.Name != nil {
			model.Name = strings.TrimSpace(*in.Name)
		}
		if in.Vision != nil {
			model.Vision = *in.Vision
		}
		if in.Parameters != nil {
			model.ModelParameters = in.Parameters.Clone()
		}
		returned = *model
		return nil, nil
	})
	if err != nil {
		return core.Model{}, err
	}
	return returned, nil
}

func (s *Service) RemoveModel(id string) error {
	id = strings.TrimSpace(id)
	_, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if _, ok := c.FindModel(id); !ok {
			return nil, fmt.Errorf("模型不存在：%s", id)
		}
		if !c.DeleteModel(id) {
			return nil, fmt.Errorf("模型不存在：%s", id)
		}
		return nil, nil
	})
	return err
}

func (s *Service) UseModel(id string) (CurrentInfo, error) {
	id = strings.TrimSpace(id)
	cfg, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if !c.ChooseModel(id) {
			return nil, fmt.Errorf("模型不存在：%s", id)
		}
		return nil, nil
	})
	if err != nil {
		return CurrentInfo{}, err
	}
	provider, model, err := cfg.ActiveModel()
	if err != nil {
		return CurrentInfo{}, err
	}
	return CurrentInfo{Provider: provider, Model: model, APIKeyConfigured: s.providerHasKey(provider.ID)}, nil
}

// SetConfigField updates one supported configuration field transactionally.
func (s *Service) SetConfigField(field, value string) (any, error) {
	field = strings.TrimSpace(field)
	if _, ok := configFieldSetters[field]; !ok {
		return nil, fmt.Errorf("不支持的配置项：%s", field)
	}
	cfg, err := s.Store.UpdateConfig(func(c *core.Config) (func() error, error) {
		if err := setConfigField(c, field, value); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return getConfigField(cfg, field)
}
