package core

import (
	"fmt"
	"github.com/simiooo/squirrel_translate/internal/i18n"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New(validator.WithRequiredStructEnabled())

type Config struct {
	UILanguage            string       `json:"ui_language,omitempty" validate:"omitempty,oneof=system zh-CN en"`
	Providers             []Provider   `json:"providers,omitempty"`
	Models                []Model      `json:"models,omitempty"`
	CurrentModelID        string       `json:"current_model,omitempty" validate:"required,max=200"`
	PrimaryLanguage       string       `json:"primary_language" validate:"required"`
	SecondaryLanguage     string       `json:"secondary_language" validate:"required"`
	Shortcut              string       `json:"shortcut" validate:"required"`
	ScreenshotShortcut    string       `json:"screenshot_shortcut"`
	TimeoutSeconds        int          `json:"timeout_seconds" validate:"min=10,max=600"`
	IncludeContext        bool         `json:"include_context"`
	AutoCapture           bool         `json:"auto_capture"`
	StructuredMode        string       `json:"structured_mode" validate:"oneof=prompt json_object json_schema"`
	ExcludedApps          string       `json:"excluded_apps"`
	Appearance            string       `json:"appearance,omitempty" validate:"omitempty,oneof=跟随系统 浅色 深色"`
	RememberPopupPosition bool         `json:"remember_popup_position"`
	Review                ReviewConfig `json:"review"`
}

// ReviewConfig controls the daily learn-and-review queue.
type ReviewConfig struct {
	NewPerDay   int `json:"new_per_day"`
	SessionSize int `json:"session_size"`
	AudioVolume int `json:"audio_volume"`
}

func DefaultReviewConfig() ReviewConfig {
	return ReviewConfig{NewPerDay: 5, SessionSize: 20, AudioVolume: 80}
}

func DefaultConfig() Config {
	provider := Provider{ID: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com"}
	models := []Model{
		{ID: "deepseek/deepseek-flash", ProviderID: provider.ID, ModelID: "deepseek-flash", Name: "DeepSeek Flash", Vision: true, ModelParameters: DefaultModelParameters()},
		{ID: "deepseek/deepseek-v4-pro", ProviderID: provider.ID, ModelID: "deepseek-v4-pro", Name: "DeepSeek V4 Pro", ModelParameters: DefaultModelParameters()},
	}
	return Config{Providers: []Provider{provider}, Models: models, CurrentModelID: models[0].ID, PrimaryLanguage: "简体中文", SecondaryLanguage: "English", Shortcut: "Ctrl+Alt+T", ScreenshotShortcut: "Ctrl+Alt+S", TimeoutSeconds: 90, IncludeContext: true, AutoCapture: true, StructuredMode: "prompt", Appearance: "跟随系统", RememberPopupPosition: true, Review: DefaultReviewConfig()}
}

var ReasoningEfforts = []string{"default", "none", "minimal", "low", "medium", "high", "xhigh", "max"}

func (c Config) Check() error {
	if err := Validate.Struct(c); err != nil {
		if fields, ok := err.(validator.ValidationErrors); ok && len(fields) > 0 {
			if message := map[string]string{
				"StructuredMode": "结构化输出格式无效",
			}[fields[0].Field()]; message != "" {
				return fmt.Errorf("%s", i18n.T(message))
			}
		}
		return fmt.Errorf(i18n.T("请检查必填配置及超时范围（10–600 秒）：%w"), err)
	}
	if err := c.checkModels(); err != nil {
		return err
	}
	if c.PrimaryLanguage == c.SecondaryLanguage {
		return fmt.Errorf("%s", i18n.T("首选语言与第二语言需要不同"))
	}
	if ss := strings.TrimSpace(c.ScreenshotShortcut); ss != "" && strings.EqualFold(ss, strings.TrimSpace(c.Shortcut)) {
		return fmt.Errorf("%s", i18n.T("划词翻译与截图翻译快捷键不能相同"))
	}
	if c.Review.NewPerDay < 0 || c.Review.NewPerDay > 50 {
		return fmt.Errorf("%s", i18n.T("每日新词数量需要在 0–50 之间"))
	}
	if c.Review.SessionSize < 0 || c.Review.SessionSize > 200 {
		return fmt.Errorf("%s", i18n.T("每轮学习数量需要在 0–200 之间"))
	}
	if c.Review.AudioVolume < 0 || c.Review.AudioVolume > 100 {
		return fmt.Errorf("%s", i18n.T("学习音频音量需要在 0–100 之间"))
	}
	return nil
}

var Languages = []string{"自动", "简体中文", "繁體中文", "English", "日本語", "한국어", "Français", "Deutsch", "Español", "Русский"}
var Modes = []string{"自动", "单词", "短语", "句子 / 段落"}

func LanguageForLocale(locale string) string {
	locale = strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	if strings.HasPrefix(locale, "zh") {
		if strings.Contains(locale, "tw") || strings.Contains(locale, "hk") || strings.Contains(locale, "hant") {
			return "繁體中文"
		}
		return "简体中文"
	}
	for code, name := range map[string]string{"en": "English", "ja": "日本語", "ko": "한국어", "fr": "Français", "de": "Deutsch", "es": "Español", "ru": "Русский"} {
		if strings.HasPrefix(locale, code) {
			return name
		}
	}
	return "English"
}

type Rect struct{ X, Y, Width, Height int }
type Selection struct {
	Text string `json:"text"`
	// ImagePNG is the user's selected image region. ContextImagePNG is an
	// optional wider view of the same screen used only to help the model
	// disambiguate the selected region.
	ImagePNG        []byte `json:"-"`
	ContextImagePNG []byte `json:"-"`
	// Images holds multiple selected input images. When set, it is the
	// primary image list; ImagePNG remains the single-image screenshot path.
	Images  [][]byte `json:"-"`
	Context string   `json:"context,omitempty"`
	Locale  string   `json:"locale,omitempty"`
	Source  string   `json:"source,omitempty"`
	Owner   uintptr  `json:"owner,omitempty"`
	Bounds  Rect     `json:"bounds"`
}

func HasImage(s Selection) bool { return len(s.ImagePNG) > 0 || len(s.Images) > 0 }

// InputImages returns the selected images in request order: the multi-image
// list when present, otherwise the single screenshot image.
func (s Selection) InputImages() [][]byte {
	if len(s.Images) > 0 {
		return s.Images
	}
	if len(s.ImagePNG) > 0 {
		return [][]byte{s.ImagePNG}
	}
	return nil
}

// HasText reports whether a selection contains readable content. Providers
// can return whitespace, zero-width spaces, a BOM or an object replacement
// character for an empty range or a non-text object. None of those should
// open the selection toolbar or a translation window.
func HasText(s string) bool {
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\uFFFC' {
			continue
		}
		return true
	}
	return false
}

func Classify(s string) string {
	s = strings.Trim(strings.TrimSpace(s), "\"'“”‘’()[]")
	if s == "" {
		return "sentence"
	}
	words := 0
	inWord := false
	han := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			han++
		}
		if strings.ContainsRune("。！？!?；;，,：:\n\r", r) || r == '.' && strings.HasSuffix(s, ".") {
			return "sentence"
		}
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			words++
			inWord = true
		}
	}
	if looksLikeClause(s) {
		return "sentence"
	}
	if han > 0 {
		if utf8.RuneCountInString(s) <= 4 && words == 1 {
			return "word"
		}
		if utf8.RuneCountInString(s) <= 16 && words <= 6 {
			return "phrase"
		}
		return "sentence"
	}
	if words == 1 && utf8.RuneCountInString(s) <= 64 {
		return "word"
	}
	if words >= 2 && words <= 8 && utf8.RuneCountInString(s) <= 120 {
		return "phrase"
	}
	return "sentence"
}

// A fast, deliberately bounded hint, not a multilingual grammar parser.
// Ambiguous fragments can be corrected in the translation window without
// paying for a separate classification request.
func looksLikeClause(s string) bool {
	fields := strings.Fields(strings.ToLower(s))
	if len(fields) > 1 {
		first := strings.ReplaceAll(fields[0], "’", "'")
		for _, subject := range []string{"i", "you", "he", "she", "it", "we", "they", "i'm", "you're", "he's", "she's", "it's", "we're", "they're", "i've", "we've", "they've", "i'll", "you'll", "we'll"} {
			if first == subject {
				return true
			}
		}
		for _, word := range fields[1:] {
			if word == "is" || word == "are" || word == "was" || word == "were" {
				return true
			}
		}
	}
	if utf8.RuneCountInString(s) > 2 {
		for _, subject := range []string{"我", "你", "他", "她", "它", "咱们"} {
			if strings.HasPrefix(s, subject) {
				return true
			}
		}
	}
	return false
}

func IsLexical(mode string) bool { return mode == "word" || mode == "phrase" }

func ResolveMode(text, choice string) string {
	switch strings.TrimSpace(choice) {
	case "单词", "word":
		return "word"
	case "短语", "phrase":
		return "phrase"
	case "句子 / 段落", "句子", "段落", "sentence", "paragraph":
		return "sentence"
	case "单词 / 短语": // Previous UI and stored sessions.
		if Classify(text) == "word" {
			return "word"
		}
		return "phrase"
	default:
		return Classify(text)
	}
}

func ModeLabel(mode string) string {
	switch mode {
	case "word":
		return "单词"
	case "phrase":
		return "短语"
	default:
		return "句子 / 段落"
	}
}

func SourceLanguage(s string) string {
	for _, r := range s {
		if unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			return "ja"
		}
		if unicode.Is(unicode.Hangul, r) {
			return "ko"
		}
	}
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return "zh"
		}
		if unicode.Is(unicode.Cyrillic, r) {
			return "ru"
		}
	}
	// Latin text is ambiguous (especially short words). The model supplies the
	// exact language; this hint is used only for choosing a useful default target.
	return "latin"
}

func Target(text, requested string, cfg Config) string {
	requested = strings.TrimSpace(requested)
	if requested != "" && !strings.EqualFold(requested, "auto") && requested != "自动" {
		return requested
	}
	lang := SourceLanguage(text)
	primary := cfg.PrimaryLanguage
	same := (lang == "zh" && strings.Contains(primary, "中文")) || (lang == "ja" && primary == "日本語") || (lang == "ko" && primary == "한국어") || (lang == "latin" && primary == "English") || (lang == "ru" && primary == "Русский")
	if same {
		return cfg.SecondaryLanguage
	}
	return primary
}

type Example struct {
	Text        string `json:"text" validate:"required,max=2000"`
	Translation string `json:"translation" validate:"required,max=2000"`
}
type Sense struct {
	PartOfSpeech string    `json:"part_of_speech" validate:"required,max=120"`
	Meaning      string    `json:"meaning" validate:"required,max=3000"`
	Usage        string    `json:"usage" validate:"max=1500"`
	InContext    bool      `json:"in_context"`
	Examples     []Example `json:"examples" validate:"max=3,dive"`
}
type Dictionary struct {
	Word           string   `json:"word" validate:"required,max=160"`
	Lemma          string   `json:"lemma" validate:"required,max=160"`
	SourceLanguage string   `json:"source_language" validate:"required,max=40"`
	Pronunciation  string   `json:"pronunciation" validate:"max=200"`
	Forms          []string `json:"forms" validate:"max=16,dive,max=160"`
	Senses         []Sense  `json:"senses" validate:"required,min=1,max=32,dive"`
	Collocations   []string `json:"collocations" validate:"max=16,dive,max=300"`
}

type Entry struct {
	ID             string       `json:"id"`
	Word           string       `json:"word"`
	Kind           string       `json:"kind,omitempty"`
	SourceLanguage string       `json:"source_language"`
	TargetLanguage string       `json:"target_language"`
	Definition     Dictionary   `json:"definition"`
	Context        string       `json:"context,omitempty"`
	Source         string       `json:"source,omitempty"`
	Note           string       `json:"note,omitempty"`
	AddedAt        time.Time    `json:"added_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
	Review         *ReviewState `json:"review,omitempty"`
}

// ReviewState stores the FSRS memory state of a vocabulary entry.
type ReviewState struct {
	Stability    float64   `json:"stability"`
	Difficulty   float64   `json:"difficulty"`
	Due          time.Time `json:"due"`
	LastReview   time.Time `json:"last_review"`
	IntroducedAt time.Time `json:"introduced_at"`
	Reps         int       `json:"reps"`
	Lapses       int       `json:"lapses"`
	IntervalDays int       `json:"interval_days,omitempty"`
}

// Version-1 files saved before categories remain readable.
func (e Entry) LexicalKind() string {
	if IsLexical(e.Kind) {
		return e.Kind
	}
	if Classify(e.Word) == "word" {
		return "word"
	}
	return "phrase"
}
