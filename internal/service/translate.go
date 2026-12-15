package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"sync"

	_ "golang.org/x/image/webp"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/i18n"
	"github.com/simiooo/squirrel_translate/internal/llm"
)

const (
	MaxInputImages      = 9
	MaxInputImageBytes  = 20 << 20
	MaxInputImageEdge   = 20000
	MaxInputImagePixels = 40_000_000
)

type TranslateRequest struct {
	Text           string   `json:"text,omitempty"`
	Images         [][]byte `json:"images,omitempty"`
	ContextImage   []byte   `json:"context_image,omitempty"`
	Context        string   `json:"context,omitempty"`
	Mode           string   `json:"mode,omitempty"`
	Target         string   `json:"target,omitempty"`
	Locale         string   `json:"locale,omitempty"`
	Source         string   `json:"source,omitempty"`
	IncludeContext *bool    `json:"include_context,omitempty"`
	ModelID        string   `json:"model,omitempty"`
	Demo           bool     `json:"demo,omitempty"`
	Save           bool     `json:"save,omitempty"`
	Note           string   `json:"note,omitempty"`
}

type ProviderRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ModelRef struct {
	ID      string `json:"id"`
	ModelID string `json:"model_id"`
	Name    string `json:"name"`
}

type TranslateResult struct {
	Mode              string           `json:"mode"`
	TargetLanguage    string           `json:"target_language"`
	Text              string           `json:"text"`
	Dictionary        *core.Dictionary `json:"dictionary,omitempty"`
	RecognizedText    string           `json:"recognized_text,omitempty"`
	Provider          ProviderRef      `json:"provider"`
	Model             ModelRef         `json:"model"`
	Demo              bool             `json:"demo"`
	Saved             bool             `json:"saved,omitempty"`
	VocabularyEntryID string           `json:"vocabulary_entry_id,omitempty"`
	SaveError         string           `json:"save_error,omitempty"`
}

func normalizeModeChoice(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "auto", "自动":
		return "自动", nil
	case "word", "单词":
		return "单词", nil
	case "phrase", "短语":
		return "短语", nil
	case "sentence", "句子", "句子 / 段落", "段落", "paragraph":
		return "句子 / 段落", nil
	}
	return "", fmt.Errorf("无效的模式：%s（可用 auto、word、phrase、sentence）", mode)
}

func validateImage(data []byte, label string) error {
	if len(data) == 0 {
		return fmt.Errorf("%s：%s", label, i18n.T("图片内容为空"))
	}
	if len(data) > MaxInputImageBytes {
		return fmt.Errorf("%s：%s", label, i18n.T("图片文件不能超过 20 MB"))
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
	default:
		return fmt.Errorf("%s：%s", label, i18n.T("不支持的图片格式"))
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s：%s", label, i18n.T("无法读取图片"))
	}
	if cfg.Width < 1 || cfg.Height < 1 {
		return fmt.Errorf("%s：%s", label, i18n.T("无法读取图片"))
	}
	if cfg.Width > MaxInputImageEdge || cfg.Height > MaxInputImageEdge || int64(cfg.Width)*int64(cfg.Height) > MaxInputImagePixels {
		return fmt.Errorf("%s：%s", label, i18n.T("图片尺寸过大"))
	}
	return nil
}

// ValidateTranslateRequest checks local request shape before any network work
// or async job creation.
func ValidateTranslateRequest(req TranslateRequest) error {
	if _, err := normalizeModeChoice(req.Mode); err != nil {
		return err
	}
	hasText := core.HasText(req.Text)
	hasImages := len(req.Images) > 0
	if hasText && hasImages {
		return fmt.Errorf("%s", i18n.T("文本和图片不能同时提供"))
	}
	if !hasText && !hasImages {
		return fmt.Errorf("%s", i18n.T("请提供文本或至少一张图片"))
	}
	if len(req.Images) > MaxInputImages {
		return fmt.Errorf("%s", i18n.T("最多只能选择 9 张图片"))
	}
	for index, data := range req.Images {
		if err := validateImage(data, fmt.Sprintf(i18n.T("第 %d 张图片"), index+1)); err != nil {
			return err
		}
	}
	if len(req.ContextImage) > 0 {
		if len(req.Images) == 0 {
			return fmt.Errorf("%s", i18n.T("上下文图片需要与至少一张输入图片一起使用"))
		}
		if err := validateImage(req.ContextImage, i18n.T("上下文图片")); err != nil {
			return err
		}
	}
	return nil
}

// PrepareTranslate validates a request against a configuration snapshot,
// resolving the model override, image support and API key availability. It
// does not mutate the configuration or perform network I/O.
func (s *Service) PrepareTranslate(cfg *core.Config, req TranslateRequest) error {
	if err := ValidateTranslateRequest(req); err != nil {
		return err
	}
	if cfg == nil {
		return fmt.Errorf("配置不能为空")
	}
	candidate := cfg.Clone()
	req.ModelID = strings.TrimSpace(req.ModelID)
	if req.ModelID != "" {
		if !candidate.ChooseModel(req.ModelID) {
			return fmt.Errorf("模型不存在：%s", req.ModelID)
		}
	}
	if err := candidate.Check(); err != nil {
		return err
	}
	provider, model, err := candidate.ActiveModel()
	if err != nil {
		return err
	}
	if len(req.Images) > 0 && !model.Vision {
		return fmt.Errorf("%s", i18n.T("当前模型不支持图片输入，请在模型设置中启用或切换模型"))
	}
	if !req.Demo {
		key, keyErr := s.providerKey(provider.ID)
		if keyErr != nil {
			return keyErr
		}
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("%s", i18n.T("请先在模型设置中保存 API Key，或打开演示模式"))
		}
	}
	return nil
}

func (s *Service) Translate(ctx context.Context, req TranslateRequest) (TranslateResult, error) {
	if err := ValidateTranslateRequest(req); err != nil {
		return TranslateResult{}, err
	}
	cfg, err := s.Config()
	if err != nil {
		return TranslateResult{}, err
	}
	return s.TranslateWithConfig(ctx, cfg, req)
}

// TranslateWithConfig runs one complete translation with a configuration
// snapshot and returns the aggregated result. The underlying model stream is
// consumed internally; streaming is not exposed.
func (s *Service) TranslateWithConfig(ctx context.Context, cfg core.Config, req TranslateRequest) (TranslateResult, error) {
	modeChoice, err := normalizeModeChoice(req.Mode)
	if err != nil {
		return TranslateResult{}, err
	}
	if err := ValidateTranslateRequest(req); err != nil {
		return TranslateResult{}, err
	}
	cfg = cfg.Clone()
	req.ModelID = strings.TrimSpace(req.ModelID)
	if req.ModelID != "" {
		if !cfg.ChooseModel(req.ModelID) {
			return TranslateResult{}, fmt.Errorf("模型不存在：%s", req.ModelID)
		}
	}
	if err := cfg.Check(); err != nil {
		return TranslateResult{}, err
	}
	provider, model, err := cfg.ActiveModel()
	if err != nil {
		return TranslateResult{}, err
	}
	isImage := len(req.Images) > 0
	if isImage && !model.Vision {
		return TranslateResult{}, fmt.Errorf("%s", i18n.T("当前模型不支持图片输入，请在模型设置中启用或切换模型"))
	}
	key := ""
	if !req.Demo {
		var keyErr error
		key, keyErr = s.providerKey(provider.ID)
		if keyErr != nil {
			return TranslateResult{}, keyErr
		}
		if strings.TrimSpace(key) == "" {
			return TranslateResult{}, fmt.Errorf("%s", i18n.T("请先在模型设置中保存 API Key，或打开演示模式"))
		}
	}
	targetChoice := strings.TrimSpace(req.Target)
	if targetChoice == "" || strings.EqualFold(targetChoice, "auto") || targetChoice == "自动" {
		targetChoice = "自动"
	}
	includeContext := cfg.IncludeContext
	if req.IncludeContext != nil {
		includeContext = *req.IncludeContext
	}
	cfg.IncludeContext = includeContext
	selection := core.Selection{
		Text:            req.Text,
		Images:          req.Images,
		ContextImagePNG: req.ContextImage,
		Context:         req.Context,
		Locale:          req.Locale,
		Source:          req.Source,
	}
	resolvedMode := ""
	if isImage {
		resolvedMode = "image"
	} else {
		resolvedMode = core.ResolveMode(req.Text, modeChoice)
	}
	llmTarget := targetChoice
	if !isImage {
		llmTarget = core.Target(req.Text, targetChoice, cfg)
	}
	llmReq := llm.Request{
		Selection: selection,
		Mode:      resolvedMode,
		Target:    llmTarget,
		Config:    cfg,
		Key:       key,
		Demo:      req.Demo,
	}
	collector := &translationCollector{}
	if err := llm.Stream(ctx, llmReq, collector.emit); err != nil {
		return TranslateResult{}, err
	}
	collected := collector.snapshot()
	targetLanguage := ""
	if isImage {
		if targetChoice != "自动" {
			targetLanguage = targetChoice
		} else if collected.dictionary != nil {
			targetLanguage = core.Target(collected.dictionary.Word, "自动", cfg)
		} else if core.HasText(collected.source) {
			targetLanguage = core.Target(collected.source, "自动", cfg)
		} else {
			targetLanguage = core.Target("", "自动", cfg)
		}
	} else {
		targetLanguage = core.Target(req.Text, targetChoice, cfg)
	}
	text := collected.text
	if collected.dictionary != nil {
		text = core.DictionaryText(collected.dictionary)
	} else if isImage {
		text = strings.TrimSpace(text)
	}
	result := TranslateResult{
		Mode:           resolvedMode,
		TargetLanguage: targetLanguage,
		Text:           text,
		Dictionary:     collected.dictionary,
		RecognizedText: collected.source,
		Provider:       ProviderRef{ID: provider.ID, Name: provider.DisplayName()},
		Model:          ModelRef{ID: model.ID, ModelID: model.ModelID, Name: model.DisplayName()},
		Demo:           req.Demo,
	}
	if req.Save {
		if collected.dictionary == nil {
			result.SaveError = i18n.T("只有单词与短语可以加入词汇表")
		} else {
			if err := core.Validate.Struct(collected.dictionary); err != nil {
				result.SaveError = fmt.Sprintf("%s：%v", i18n.T("释义尚不完整，无法收藏"), err)
			} else {
				kind := resolvedMode
				if !core.IsLexical(kind) {
					kind = "phrase"
					if core.Classify(collected.dictionary.Word) == "word" {
						kind = "word"
					}
				}
				saveTarget := targetLanguage
				if isImage {
					saveTarget = core.Target(collected.dictionary.Word, targetChoice, cfg)
				}
				contextText := ""
				if includeContext {
					contextText = req.Context
				}
				_, entryID, saveErr := s.SaveDictionary(*collected.dictionary, kind, collected.dictionary.SourceLanguage, saveTarget, contextText, req.Source, req.Note)
				if saveErr != nil {
					result.SaveError = saveErr.Error()
				} else {
					result.Saved = entryID != ""
					result.VocabularyEntryID = entryID
				}
			}
		}
	}
	return result, nil
}

type collectedTranslation struct {
	text       string
	source     string
	dictionary *core.Dictionary
}

type translationCollector struct {
	mu     sync.Mutex
	text   strings.Builder
	source strings.Builder
	dict   *core.Dictionary
}

func (c *translationCollector) emit(e llm.Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch e.Kind {
	case "text":
		c.text.WriteString(e.Text)
	case "source":
		c.source.WriteString(e.Text)
	case "dictionary":
		if e.Dictionary != nil {
			copy := cloneDictionary(*e.Dictionary)
			c.dict = &copy
		}
	}
}

func (c *translationCollector) snapshot() collectedTranslation {
	c.mu.Lock()
	defer c.mu.Unlock()
	return collectedTranslation{text: c.text.String(), source: c.source.String(), dictionary: c.dict}
}

func cloneDictionary(d core.Dictionary) core.Dictionary {
	d.Senses = append([]core.Sense(nil), d.Senses...)
	d.Forms = append([]string(nil), d.Forms...)
	d.Collocations = append([]string(nil), d.Collocations...)
	for i := range d.Senses {
		d.Senses[i].Examples = append([]core.Example(nil), d.Senses[i].Examples...)
	}
	return d
}
