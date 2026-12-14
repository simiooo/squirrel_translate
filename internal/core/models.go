package core

import (
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"github.com/simiooo/squirrel_translate/internal/i18n"
)

// A Provider describes where a Chat Completions-compatible endpoint lives. API
// keys are deliberately not part of this persisted configuration.
type Provider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
}

// ModelParameters are optional request parameters specific to one model. They
// are kept inside the model entry so changing the active model does not carry
// unsupported settings to another model.
type ModelParameters struct {
	ReasoningEffort  string   `json:"reasoning_effort,omitempty"`
	TokenLimitField  string   `json:"token_limit_field,omitempty"`
	Temperature      *float64 `json:"temperature,omitempty"`
	TopP             *float64 `json:"top_p,omitempty"`
	MaxOutputTokens  *int     `json:"max_output_tokens,omitempty"`
	PresencePenalty  *float64 `json:"presence_penalty,omitempty"`
	FrequencyPenalty *float64 `json:"frequency_penalty,omitempty"`
	Seed             *int     `json:"seed,omitempty"`
}

func DefaultModelParameters() ModelParameters {
	return ModelParameters{ReasoningEffort: "default", TokenLimitField: "max_tokens"}
}

func (p ModelParameters) Clone() ModelParameters {
	out := p
	if p.Temperature != nil {
		v := *p.Temperature
		out.Temperature = &v
	}
	if p.TopP != nil {
		v := *p.TopP
		out.TopP = &v
	}
	if p.MaxOutputTokens != nil {
		v := *p.MaxOutputTokens
		out.MaxOutputTokens = &v
	}
	if p.PresencePenalty != nil {
		v := *p.PresencePenalty
		out.PresencePenalty = &v
	}
	if p.FrequencyPenalty != nil {
		v := *p.FrequencyPenalty
		out.FrequencyPenalty = &v
	}
	if p.Seed != nil {
		v := *p.Seed
		out.Seed = &v
	}
	return out
}

func (p ModelParameters) Check() error { return checkModelParameters(p) }

// A Model belongs to exactly one provider. ID is a stable local identifier;
// ModelID is the value sent to the provider API and may change independently.
type Model struct {
	ID         string `json:"id"`
	ProviderID string `json:"provider_id"`
	ModelID    string `json:"model_id"`
	Name       string `json:"name,omitempty"`
	Vision     bool   `json:"vision,omitempty"`
	ModelParameters
}

func (p Provider) DisplayName() string {
	if strings.TrimSpace(p.Name) != "" {
		return p.Name
	}
	return p.ID
}

func (m Model) DisplayName() string {
	if strings.TrimSpace(m.Name) != "" {
		return m.Name
	}
	return m.ModelID
}

// Clone keeps the settings editor independent from the configuration used by
// already-running requests and saved sessions.
func (c Config) Clone() Config {
	out := c
	out.Providers = append([]Provider(nil), c.Providers...)
	out.Models = make([]Model, len(c.Models))
	for i, m := range c.Models {
		m.ModelParameters = m.ModelParameters.Clone()
		out.Models[i] = m
	}
	return out
}

func (c *Config) Normalize() {
	for i := range c.Providers {
		c.Providers[i].ID = strings.TrimSpace(c.Providers[i].ID)
		c.Providers[i].Name = strings.TrimSpace(c.Providers[i].Name)
		c.Providers[i].BaseURL = strings.TrimSpace(c.Providers[i].BaseURL)
	}
	for i := range c.Models {
		m := &c.Models[i]
		m.ID = strings.TrimSpace(m.ID)
		m.ProviderID = strings.TrimSpace(m.ProviderID)
		m.ModelID = strings.TrimSpace(m.ModelID)
		m.Name = strings.TrimSpace(m.Name)
		if m.ReasoningEffort == "" {
			m.ReasoningEffort = "default"
		}
		if m.TokenLimitField == "" {
			m.TokenLimitField = "max_tokens"
		}
	}
	if c.CurrentModelID == "" && len(c.Models) > 0 {
		c.CurrentModelID = c.Models[0].ID
	}
}

func (c Config) FindProvider(id string) (Provider, bool) {
	for _, p := range c.Providers {
		if p.ID == id {
			return p, true
		}
	}
	return Provider{}, false
}

func (c Config) FindProviderByBaseURL(baseURL string) (Provider, bool) {
	want := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	for _, p := range c.Providers {
		if strings.TrimRight(strings.TrimSpace(p.BaseURL), "/") == want {
			return p, true
		}
	}
	return Provider{}, false
}

func (c Config) FindModel(id string) (Model, bool) {
	for _, m := range c.Models {
		if m.ID == id {
			return m, true
		}
	}
	return Model{}, false
}

// ActiveModel resolves the single current model and its provider. Every model
// request uses this pair, while saved sessions keep their own selection.
func (c Config) ActiveModel() (Provider, Model, error) {
	m, ok := c.FindModel(c.CurrentModelID)
	if !ok {
		return Provider{}, Model{}, fmt.Errorf("%s", i18n.T("请选择一个可用的模型"))
	}
	p, ok := c.FindProvider(m.ProviderID)
	if !ok {
		return Provider{}, Model{}, fmt.Errorf("%s", i18n.T("当前模型引用了不存在的服务商"))
	}
	return p, m, nil
}

func validProviderID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func validBaseURL(endpoint string) bool {
	u, err := url.Parse(endpoint)
	return err == nil && u.Host != "" && (u.Scheme == "https" || u.Scheme == "http") && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

func checkModelParameters(p ModelParameters) error {
	if p.ReasoningEffort != "" && !slices.Contains(ReasoningEfforts, p.ReasoningEffort) {
		return fmt.Errorf("%s", i18n.T("思考等级无效"))
	}
	if p.TokenLimitField != "" && p.TokenLimitField != "max_tokens" && p.TokenLimitField != "max_completion_tokens" {
		return fmt.Errorf("%s", i18n.T("输出上限参数格式无效"))
	}
	if p.Temperature != nil && (math.IsNaN(*p.Temperature) || math.IsInf(*p.Temperature, 0) || *p.Temperature < 0 || *p.Temperature > 2) {
		return fmt.Errorf("%s", i18n.T("温度需要在 0–2 之间"))
	}
	if p.TopP != nil && (math.IsNaN(*p.TopP) || math.IsInf(*p.TopP, 0) || *p.TopP < 0 || *p.TopP > 1) {
		return fmt.Errorf("%s", i18n.T("Top P 需要在 0–1 之间"))
	}
	if p.MaxOutputTokens != nil && *p.MaxOutputTokens < 1 {
		return fmt.Errorf("%s", i18n.T("输出上限需要是大于 0 的整数"))
	}
	if p.PresencePenalty != nil && (math.IsNaN(*p.PresencePenalty) || math.IsInf(*p.PresencePenalty, 0) || *p.PresencePenalty < -2 || *p.PresencePenalty > 2) {
		return fmt.Errorf("%s", i18n.T("存在惩罚需要在 -2–2 之间"))
	}
	if p.FrequencyPenalty != nil && (math.IsNaN(*p.FrequencyPenalty) || math.IsInf(*p.FrequencyPenalty, 0) || *p.FrequencyPenalty < -2 || *p.FrequencyPenalty > 2) {
		return fmt.Errorf("%s", i18n.T("频率惩罚需要在 -2–2 之间"))
	}
	return nil
}

func (c Config) checkModels() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("%s", i18n.T("请至少配置一个服务商"))
	}
	if len(c.Models) == 0 {
		return fmt.Errorf("%s", i18n.T("请至少配置一个模型"))
	}
	providers := make(map[string]bool, len(c.Providers))
	for _, p := range c.Providers {
		if !validProviderID(p.ID) {
			return fmt.Errorf("%s", i18n.T("服务商标识只能包含字母、数字、点、下划线和短横线"))
		}
		if providers[p.ID] {
			return fmt.Errorf(i18n.T("服务商标识重复：%s"), p.ID)
		}
		providers[p.ID] = true
		if strings.TrimSpace(p.Name) == "" || len([]rune(p.Name)) > 120 {
			return fmt.Errorf("%s", i18n.T("请填写服务商名称（最多 120 个字符）"))
		}
		if !validBaseURL(p.BaseURL) {
			return fmt.Errorf("%s", i18n.T("接口地址必须是 http(s) 基础地址，不含用户名、查询参数或锚点"))
		}
	}
	models := make(map[string]bool, len(c.Models))
	for _, m := range c.Models {
		if strings.TrimSpace(m.ID) == "" || len([]rune(m.ID)) > 200 {
			return fmt.Errorf("%s", i18n.T("模型配置缺少有效标识"))
		}
		if models[m.ID] {
			return fmt.Errorf(i18n.T("模型标识重复：%s"), m.ID)
		}
		models[m.ID] = true
		if !providers[m.ProviderID] {
			return fmt.Errorf(i18n.T("模型 %s 引用了不存在的服务商"), m.DisplayName())
		}
		if strings.TrimSpace(m.ModelID) == "" || len([]rune(m.ModelID)) > 160 {
			return fmt.Errorf("%s", i18n.T("请填写模型 ID（最多 160 个字符）"))
		}
		if len([]rune(m.Name)) > 120 {
			return fmt.Errorf("%s", i18n.T("模型名称最多 120 个字符"))
		}
		if err := checkModelParameters(m.ModelParameters); err != nil {
			return err
		}
	}
	if !models[c.CurrentModelID] {
		return fmt.Errorf("%s", i18n.T("当前模型不存在，请重新选择"))
	}
	return nil
}
