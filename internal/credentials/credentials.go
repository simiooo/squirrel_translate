// Package credentials shares API key naming and storage between every surface
// of the product. Keys live only in the operating system credential store and
// are never written to configuration files or job records.
package credentials

import "strings"

const ServiceName = "Squirrel Translate"

// ProviderSecretName preserves the legacy single-endpoint credential name.
func ProviderSecretName(providerID string) string {
	providerID = strings.TrimSpace(providerID)
	if providerID == "default" {
		return "llm-api-key"
	}
	return "llm-api-key:" + providerID
}

// Store is the small key/value contract needed by the service kernel.
type Store interface {
	GetProviderKey(providerID string) (string, error)
	SetProviderKey(providerID, key string) error
	DeleteProviderKey(providerID string) error
}

// SystemStore stores provider keys in the system credential store.
type systemStore struct{}

func System() Store { return systemStore{} }

func (systemStore) GetProviderKey(providerID string) (string, error) {
	value, err := getSecret(ProviderSecretName(providerID))
	if err != nil {
		return "", err
	}
	return string(value), nil
}

func (systemStore) SetProviderKey(providerID, key string) error {
	if key == "" {
		return deleteSecret(ProviderSecretName(providerID))
	}
	return setSecret(ProviderSecretName(providerID), []byte(key))
}

func (systemStore) DeleteProviderKey(providerID string) error {
	return deleteSecret(ProviderSecretName(providerID))
}
