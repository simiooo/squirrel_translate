package modelsdev

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

const sampleCatalog = `{
  "one": {
    "id": "one",
    "name": "Provider One",
    "models": {
      "chat-a": {"id":"chat-a","name":"Chat A","type":"chat","release_date":"2026-02-01","modalities":{"input":["text","image/png"]},"capabilities":{"reasoning":{"supported":true},"structured_output":true},"api":{"chat-completions":{"base_url":"https://one.example/v1"}}},
      "chat-b": {"id":"chat-b","name":"Chat B","type":"chat","release_date":"2026-01-01","modalities":{"input":["text"]},"api":{"chat-completions":{"base_url":"https://one.example/v1"}}},
      "old": {"id":"old","name":"Old","type":"chat","status":"deprecated","api":{"chat-completions":{"base_url":"https://one.example/v1"}}},
      "image": {"id":"image","name":"Image","type":"image","api":{"chat-completions":{"base_url":"https://one.example/v1"}}},
      "no-chat": {"id":"no-chat","name":"No Chat","type":"chat","api":{"responses":{"base_url":"https://one.example/v1"}}}
    }
  },
  "templated": {
    "id": "templated",
    "name": "Templated",
    "models": {
      "regional": {"id":"regional","name":"Regional","type":"chat","api":{"chat-completions":{"base_url":"https://${REGION}.example/v1"}}}
    }
  }
}`

func TestParseKeepsOnlyUsableChatModels(t *testing.T) {
	catalog, err := Parse([]byte(sampleCatalog))
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Providers) != 1 {
		t.Fatalf("unexpected providers: %+v", catalog.Providers)
	}
	provider := catalog.Providers[0]
	if provider.ID != "one" || provider.BaseURL != "https://one.example/v1" || len(provider.Models) != 2 {
		t.Fatalf("unexpected provider: %+v", provider)
	}
	if provider.Models[0].ID != "chat-a" || !provider.Models[0].Vision || !provider.Models[0].Reasoning || !provider.Models[0].Structured {
		t.Fatalf("capabilities or release ordering were lost: %+v", provider.Models)
	}
	if provider.Models[1].ID != "chat-b" || provider.Models[1].Vision {
		t.Fatalf("unexpected second model: %+v", provider.Models[1])
	}
}

func TestCatalogCacheFetchAndDefaultModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			t.Error("catalog request does not accept JSON")
		}
		_, _ = w.Write([]byte(sampleCatalog))
	}))
	defer server.Close()
	catalog, err := Fetch(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Source != server.URL || catalog.UpdatedAt.IsZero() || catalog.Stale(time.Now()) {
		t.Fatalf("fetched catalog metadata is incomplete: %+v", catalog)
	}
	path := filepath.Join(t.TempDir(), "models.dev.json")
	if err := Save(path, catalog); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || len(loaded.Providers) != 1 || loaded.Providers[0].BaseURL != "https://one.example/v1" {
		t.Fatalf("cache did not round-trip: %+v %v", loaded, err)
	}
	fallback := Fallback()
	provider, model, ok := fallback.DefaultModel("deepseek")
	if !ok || provider.ID != "deepseek" || model.ID != "deepseek-flash" {
		t.Fatalf("fallback default model was not preferred: %+v %+v %v", provider, model, ok)
	}
}
