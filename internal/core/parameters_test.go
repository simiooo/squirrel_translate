package core

import (
	"math"
	"testing"
)

func parameterValue[T any](v T) *T { return &v }

func TestOptionalModelParametersValidateZeroAndBoundaries(t *testing.T) {
	c := DefaultConfig()
	m := &c.Models[0]
	m.Temperature, m.TopP = parameterValue(0.0), parameterValue(0.0)
	m.PresencePenalty, m.FrequencyPenalty = parameterValue(-2.0), parameterValue(2.0)
	m.MaxOutputTokens, m.Seed = parameterValue(1), parameterValue(0)
	for _, effort := range ReasoningEfforts {
		m.ReasoningEffort = effort
		if err := c.Check(); err != nil {
			t.Fatalf("valid parameters with effort %s: %v", effort, err)
		}
	}
	for _, mutate := range []func(*Model){
		func(c *Model) { c.Temperature = parameterValue(-0.1) },
		func(c *Model) { c.Temperature = parameterValue(2.1) },
		func(c *Model) { c.Temperature = parameterValue(math.NaN()) },
		func(c *Model) { c.TopP = parameterValue(math.Inf(1)) },
		func(c *Model) { c.TopP = parameterValue(1.1) },
		func(c *Model) { c.PresencePenalty = parameterValue(-2.1) },
		func(c *Model) { c.FrequencyPenalty = parameterValue(2.1) },
		func(c *Model) { c.MaxOutputTokens = parameterValue(0) },
		func(c *Model) { c.TokenLimitField = "unknown" },
		func(c *Model) { c.ReasoningEffort = "unknown" },
	} {
		bad := DefaultConfig()
		mutate(&bad.Models[0])
		if err := bad.Check(); err == nil {
			t.Fatalf("accepted invalid model parameters: %+v", bad)
		}
	}
}
