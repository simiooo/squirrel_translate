//go:build windows

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/core"
)

type modelParameterDraft struct {
	Temperature, TopP, MaxOutputTokens, PresencePenalty, FrequencyPenalty, Seed string
}

func parameterDraft(c core.ModelParameters) modelParameterDraft {
	floatText := func(value *float64) string {
		if value == nil {
			return ""
		}
		return strconv.FormatFloat(*value, 'g', -1, 64)
	}
	intText := func(value *int) string {
		if value == nil {
			return ""
		}
		return strconv.Itoa(*value)
	}
	return modelParameterDraft{Temperature: floatText(c.Temperature), TopP: floatText(c.TopP), MaxOutputTokens: intText(c.MaxOutputTokens), PresencePenalty: floatText(c.PresencePenalty), FrequencyPenalty: floatText(c.FrequencyPenalty), Seed: intText(c.Seed)}
}

func (d modelParameterDraft) apply(c core.ModelParameters) (core.ModelParameters, error) {
	for _, field := range []struct {
		name, text string
		out        **float64
	}{
		{tr("温度"), d.Temperature, &c.Temperature}, {"Top P", d.TopP, &c.TopP},
		{tr("存在惩罚"), d.PresencePenalty, &c.PresencePenalty}, {tr("频率惩罚"), d.FrequencyPenalty, &c.FrequencyPenalty},
	} {
		*field.out = nil
		if text := strings.TrimSpace(field.text); text != "" {
			value, err := strconv.ParseFloat(text, 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
				return c, fmt.Errorf(tr("%s需要填写有效数字，留空使用默认值"), field.name)
			}
			*field.out = &value
		}
	}
	for _, field := range []struct {
		name, text string
		out        **int
	}{{tr("输出上限"), d.MaxOutputTokens, &c.MaxOutputTokens}, {"Seed", d.Seed, &c.Seed}} {
		*field.out = nil
		if text := strings.TrimSpace(field.text); text != "" {
			value, err := strconv.Atoi(text)
			if err != nil {
				return c, fmt.Errorf(tr("%s需要填写整数，留空使用默认值"), field.name)
			}
			*field.out = &value
		}
	}
	return c, c.Check()
}

func reasoningSelect(c *ui.Context, value *string) ui.Element {
	labels := []string{tr("默认"), tr("关闭"), tr("极低"), tr("低"), tr("中"), tr("高"), tr("极高"), tr("最高")}
	display := *value
	for i, v := range core.ReasoningEfforts {
		if v == *value {
			display = labels[i]
		}
	}
	b := formSelect(c, &display, labels).Label(tr("思考等级")).Tooltip(tr("按模型支持选择；默认不发送 reasoning_effort"))
	if b.Changed() {
		for i, label := range labels {
			if display == label {
				*value = core.ReasoningEfforts[i]
			}
		}
	}
	return b
}
