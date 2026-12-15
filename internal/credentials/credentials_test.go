package credentials

import "testing"

func TestProviderSecretNameTrimsProviderIdentifier(t *testing.T) {
	cases := map[string]string{
		"default":    "llm-api-key",
		" default ":  "llm-api-key",
		"openai":     "llm-api-key:openai",
		"  custom  ": "llm-api-key:custom",
	}
	for providerID, want := range cases {
		if got := ProviderSecretName(providerID); got != want {
			t.Errorf("ProviderSecretName(%q) = %q, want %q", providerID, got, want)
		}
	}
}
