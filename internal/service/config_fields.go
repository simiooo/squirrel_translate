package service

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
)

var configFieldSetters = map[string]func(*core.Config, string) error{
	"ui_language":             setStringField(func(c *core.Config, v string) *string { return &c.UILanguage }),
	"primary_language":        setStringField(func(c *core.Config, v string) *string { return &c.PrimaryLanguage }),
	"secondary_language":      setStringField(func(c *core.Config, v string) *string { return &c.SecondaryLanguage }),
	"shortcut":                setStringField(func(c *core.Config, v string) *string { return &c.Shortcut }),
	"screenshot_shortcut":     setStringField(func(c *core.Config, v string) *string { return &c.ScreenshotShortcut }),
	"structured_mode":         setEnumField(func(c *core.Config, v string) *string { return &c.StructuredMode }),
	"excluded_apps":           setStringField(func(c *core.Config, v string) *string { return &c.ExcludedApps }),
	"timeout_seconds":         setIntField(func(c *core.Config, v int) *int { return &c.TimeoutSeconds }),
	"include_context":         setBoolField(func(c *core.Config, v bool) *bool { return &c.IncludeContext }),
	"auto_capture":            setBoolField(func(c *core.Config, v bool) *bool { return &c.AutoCapture }),
	"remember_popup_position": setBoolField(func(c *core.Config, v bool) *bool { return &c.RememberPopupPosition }),
	"appearance":              setAppearanceField,
	"review_new_per_day":      setIntField(func(c *core.Config, v int) *int { return &c.Review.NewPerDay }),
	"review_session_size":     setIntField(func(c *core.Config, v int) *int { return &c.Review.SessionSize }),
	"review_audio_volume":     setIntField(func(c *core.Config, v int) *int { return &c.Review.AudioVolume }),
	"current_model":           setCurrentModelField,
}

// ConfigFields returns the stable list of fields accepted by config get/set.
func ConfigFields() []string {
	return []string{
		"ui_language", "primary_language", "secondary_language", "shortcut",
		"screenshot_shortcut", "timeout_seconds", "include_context", "auto_capture",
		"structured_mode", "excluded_apps", "appearance", "remember_popup_position",
		"review_new_per_day", "review_session_size", "review_audio_volume", "current_model",
	}
}

func setStringField(ptr func(*core.Config, string) *string) func(*core.Config, string) error {
	return func(c *core.Config, value string) error {
		*ptr(c, value) = strings.TrimSpace(value)
		return nil
	}
}

func setEnumField(ptr func(*core.Config, string) *string) func(*core.Config, string) error {
	return func(c *core.Config, value string) error {
		*ptr(c, value) = strings.TrimSpace(value)
		return nil
	}
}

func setIntField(ptr func(*core.Config, int) *int) func(*core.Config, string) error {
	return func(c *core.Config, value string) error {
		parsed, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("需要整数：%s", value)
		}
		*ptr(c, 0) = parsed
		return nil
	}
}

func setBoolField(ptr func(*core.Config, bool) *bool) func(*core.Config, string) error {
	return func(c *core.Config, value string) error {
		parsed, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("需要 true 或 false：%s", value)
		}
		*ptr(c, false) = parsed
		return nil
	}
}

func setAppearanceField(c *core.Config, value string) error {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "system", "跟随系统":
		value = "跟随系统"
	case "light", "浅色":
		value = "浅色"
	case "dark", "深色":
		value = "深色"
	}
	c.Appearance = value
	return nil
}

func setCurrentModelField(c *core.Config, value string) error {
	id := strings.TrimSpace(value)
	if !c.ChooseModel(id) {
		return fmt.Errorf("模型不存在：%s", id)
	}
	return nil
}

func getConfigField(c core.Config, field string) (any, error) {
	field = strings.TrimSpace(field)
	switch field {
	case "ui_language":
		return c.UILanguage, nil
	case "primary_language":
		return c.PrimaryLanguage, nil
	case "secondary_language":
		return c.SecondaryLanguage, nil
	case "shortcut":
		return c.Shortcut, nil
	case "screenshot_shortcut":
		return c.ScreenshotShortcut, nil
	case "timeout_seconds":
		return c.TimeoutSeconds, nil
	case "include_context":
		return c.IncludeContext, nil
	case "auto_capture":
		return c.AutoCapture, nil
	case "structured_mode":
		return c.StructuredMode, nil
	case "excluded_apps":
		return c.ExcludedApps, nil
	case "appearance":
		return c.Appearance, nil
	case "remember_popup_position":
		return c.RememberPopupPosition, nil
	case "review_new_per_day":
		return c.Review.NewPerDay, nil
	case "review_session_size":
		return c.Review.SessionSize, nil
	case "review_audio_volume":
		return c.Review.AudioVolume, nil
	case "current_model":
		return c.CurrentModelID, nil
	}
	return nil, fmt.Errorf("不支持的配置项：%s", field)
}

func setConfigField(c *core.Config, field, value string) error {
	setter, ok := configFieldSetters[field]
	if !ok {
		return fmt.Errorf("不支持的配置项：%s", field)
	}
	return setter(c, value)
}

// GetConfigField reads a single supported configuration field.
func GetConfigField(c core.Config, field string) (any, error) {
	return getConfigField(c, field)
}
