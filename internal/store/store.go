package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/filelock"
	"github.com/simiooo/squirrel_translate/internal/i18n"
	"golang.org/x/text/unicode/norm"
)

// A versioned JSON store is enough for the prototype and keeps distribution
// small. All reads and writes are protected by an in-process mutex and an
// operating-system file lock so concurrent desktop, CLI and worker processes
// never observe torn files or lose read-modify-write updates. Writes use a
// temporary file and atomic replacement.
type Store struct {
	Dir string
	mu  sync.Mutex
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

func (s *Store) withLock(name string, fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := filelock.Acquire(filepath.Join(s.Dir, "."+name+".lock"), filelock.DefaultTimeout)
	if err != nil {
		return err
	}
	defer lock.Release()
	return fn()
}

func (s *Store) LoadConfig() (core.Config, error) {
	c := core.DefaultConfig()
	err := s.withLock("settings.json", func() error {
		var e error
		c, e = s.loadConfig()
		return e
	})
	return c, err
}

func (s *Store) loadConfig() (core.Config, error) {
	c := core.DefaultConfig()
	b, e := os.ReadFile(filepath.Join(s.Dir, "settings.json"))
	if os.IsNotExist(e) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	var fields map[string]json.RawMessage
	if e = json.Unmarshal(b, &fields); e != nil {
		return c, e
	}
	_, hasProviders := fields["providers"]
	_, hasModels := fields["models"]
	_, hasReview := fields["review"]
	var stored struct {
		core.Config
		legacyConfig
	}
	stored.Config = c
	e = json.Unmarshal(b, &stored)
	c = stored.Config
	if !hasReview {
		c.Review = core.DefaultReviewConfig()
	} else if raw, ok := fields["review"]; ok {
		var reviewFields map[string]json.RawMessage
		if json.Unmarshal(raw, &reviewFields) == nil {
			if _, ok := reviewFields["session_size"]; !ok {
				c.Review.SessionSize = core.DefaultReviewConfig().SessionSize
			}
			if _, ok := reviewFields["audio_volume"]; !ok {
				c.Review.AudioVolume = core.DefaultReviewConfig().AudioVolume
			}
		}
	}
	if !hasProviders && !hasModels && (strings.TrimSpace(stored.Endpoint) != "" || strings.TrimSpace(stored.Model) != "") {
		c = migrateLegacyConfig(c, stored.legacyConfig)
	}
	c.Normalize()
	return c, e
}

// legacyConfig captures the single endpoint/model shape used before models and
// providers were independent. It is only read during migration.
type legacyConfig struct {
	Endpoint         string   `json:"endpoint"`
	Model            string   `json:"model"`
	ReasoningEffort  string   `json:"reasoning_effort"`
	TokenLimitField  string   `json:"token_limit_field"`
	Temperature      *float64 `json:"temperature"`
	TopP             *float64 `json:"top_p"`
	MaxOutputTokens  *int     `json:"max_output_tokens"`
	PresencePenalty  *float64 `json:"presence_penalty"`
	FrequencyPenalty *float64 `json:"frequency_penalty"`
	Seed             *int     `json:"seed"`
}

func migrateLegacyConfig(c core.Config, legacy legacyConfig) core.Config {
	endpoint := strings.TrimSpace(legacy.Endpoint)
	if endpoint == "" {
		endpoint = "https://api.deepseek.com"
	}
	modelID := strings.TrimSpace(legacy.Model)
	if modelID == "" {
		modelID = "deepseek-chat"
	}
	provider := core.Provider{ID: "default", Name: legacyProviderName(endpoint), BaseURL: endpoint}
	params := core.DefaultModelParameters()
	if strings.TrimSpace(legacy.ReasoningEffort) != "" {
		params.ReasoningEffort = legacy.ReasoningEffort
	}
	if strings.TrimSpace(legacy.TokenLimitField) != "" {
		params.TokenLimitField = legacy.TokenLimitField
	}
	params.Temperature, params.TopP = legacy.Temperature, legacy.TopP
	params.MaxOutputTokens, params.PresencePenalty = legacy.MaxOutputTokens, legacy.PresencePenalty
	params.FrequencyPenalty, params.Seed = legacy.FrequencyPenalty, legacy.Seed
	model := core.Model{ID: "default/" + modelID, ProviderID: provider.ID, ModelID: modelID, Name: modelID, Vision: true, ModelParameters: params}
	c.Providers = []core.Provider{provider}
	c.Models = []core.Model{model}
	c.CurrentModelID = model.ID
	return c
}

func legacyProviderName(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" {
		return "自定义服务商"
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case host == "localhost" || host == "127.0.0.1" || host == "::1":
		return "本地服务"
	case strings.Contains(host, "deepseek"):
		return "DeepSeek"
	case strings.Contains(host, "openai"):
		return "OpenAI"
	}
	return u.Hostname()
}

func (s *Store) SaveConfig(c core.Config) error {
	c.Normalize()
	if e := c.Check(); e != nil {
		return e
	}
	return s.withLock("settings.json", func() error {
		return s.write("settings.json", c)
	})
}

// UpdateConfig runs mutate against the latest stored configuration while
// holding the cross-process configuration lock, validates the result and
// writes it atomically. If mutate or the later validation/write fails, the
// optional rollback is executed before the lock is released.
func (s *Store) UpdateConfig(mutate func(*core.Config) (func() error, error)) (core.Config, error) {
	var result core.Config
	err := s.withLock("settings.json", func() error {
		c, err := s.loadConfig()
		if err != nil {
			return err
		}
		rollback, err := mutate(&c)
		fail := func(cause error) error {
			if rollback != nil {
				if rollbackErr := rollback(); rollbackErr != nil {
					return fmt.Errorf("%v；回滚失败：%w", cause, rollbackErr)
				}
			}
			return cause
		}
		if err != nil {
			return fail(err)
		}
		c.Normalize()
		if err = c.Check(); err != nil {
			return fail(err)
		}
		if err = s.write("settings.json", c); err != nil {
			return fail(err)
		}
		result = c
		return nil
	})
	return result, err
}

// WithConfigLock serializes operations that need a consistent configuration
// snapshot without changing settings.json, for example provider key edits.
func (s *Store) WithConfigLock(fn func(core.Config) error) error {
	return s.withLock("settings.json", func() error {
		c, err := s.loadConfig()
		if err != nil {
			return err
		}
		return fn(c)
	})
}

type vocabulary struct {
	Version int          `json:"version"`
	Entries []core.Entry `json:"entries"`
}

func (s *Store) read() ([]core.Entry, error) {
	b, e := os.ReadFile(filepath.Join(s.Dir, "vocabulary.json"))
	if os.IsNotExist(e) {
		return []core.Entry{}, nil
	}
	if e != nil {
		return nil, e
	}
	var v vocabulary
	if e = json.Unmarshal(b, &v); e != nil {
		return nil, fmt.Errorf(i18n.T("词汇表损坏，保留原文件：%w"), e)
	}
	if v.Version != 1 {
		return nil, fmt.Errorf(i18n.T("不支持的词汇表版本 %d"), v.Version)
	}
	if v.Entries == nil {
		v.Entries = []core.Entry{}
	}
	return v.Entries, nil
}

func (s *Store) List() ([]core.Entry, error) {
	var entries []core.Entry
	err := s.withLock("vocabulary.json", func() error {
		var e error
		entries, e = s.read()
		if e != nil {
			return e
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].UpdatedAt.After(entries[j].UpdatedAt) })
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func entryID(word, source, target string) string {
	key := norm.NFC.String(strings.TrimSpace(word)) + "\x00" + strings.ToLower(source) + "\x00" + target
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:12])
}

// EntryID exposes the deterministic vocabulary identifier for a lemma and
// language pair.
func EntryID(word, source, target string) string {
	return entryID(word, source, target)
}

func Matches(e core.Entry, lemma, source, target string) bool {
	return e.ID == entryID(lemma, source, target)
}

func (s *Store) Save(e core.Entry) (bool, error) {
	if err := core.Validate.Struct(e.Definition); err != nil {
		return false, fmt.Errorf(i18n.T("释义尚不完整，无法收藏：%w"), err)
	}
	if e.Kind == "" {
		e.Word = e.Definition.Lemma
		e.Kind = e.LexicalKind()
	}
	if !core.IsLexical(e.Kind) {
		return false, fmt.Errorf("%s", i18n.T("只有单词与短语可以加入词汇表"))
	}
	added := false
	err := s.withLock("vocabulary.json", func() error {
		entries, err := s.read()
		if err != nil {
			return err
		}
		now := time.Now()
		e.ID = entryID(e.Definition.Lemma, e.SourceLanguage, e.TargetLanguage)
		e.Word = e.Definition.Lemma
		e.UpdatedAt = now
		for i, old := range entries {
			if old.ID == e.ID {
				e.AddedAt = old.AddedAt
				e.Review = old.Review
				if e.Note == "" {
					e.Note = old.Note
				}
				entries[i] = e
				added = false
				return s.write("vocabulary.json", vocabulary{1, entries})
			}
		}
		e.AddedAt = now
		entries = append(entries, e)
		added = true
		return s.write("vocabulary.json", vocabulary{1, entries})
	})
	return added, err
}

func (s *Store) Remove(id string) error {
	return s.withLock("vocabulary.json", func() error {
		es, err := s.read()
		if err != nil {
			return err
		}
		out := make([]core.Entry, 0, len(es))
		for _, e := range es {
			if e.ID != id {
				out = append(out, e)
			}
		}
		return s.write("vocabulary.json", vocabulary{1, out})
	})
}

func (s *Store) UpdateNote(id, note string) error {
	return s.withLock("vocabulary.json", func() error {
		es, err := s.read()
		if err != nil {
			return err
		}
		for i := range es {
			if es[i].ID == id {
				es[i].Note = note
				es[i].UpdatedAt = time.Now()
			}
		}
		return s.write("vocabulary.json", vocabulary{1, es})
	})
}

// UpdateEntry mutates one vocabulary entry atomically under the vocabulary
// lock and returns the stored result.
func (s *Store) UpdateEntry(id string, mutate func(*core.Entry) error) (core.Entry, error) {
	var result core.Entry
	err := s.withLock("vocabulary.json", func() error {
		entries, err := s.read()
		if err != nil {
			return err
		}
		for i := range entries {
			if entries[i].ID != id {
				continue
			}
			next := entries[i]
			if err := mutate(&next); err != nil {
				return err
			}
			next.UpdatedAt = time.Now()
			entries[i] = next
			result = next
			return s.write("vocabulary.json", vocabulary{1, entries})
		}
		return fmt.Errorf(i18n.T("词汇条目不存在：%s"), id)
	})
	return result, err
}

func (s *Store) Export(path string) error {
	return s.withLock("vocabulary.json", func() error {
		es, e := s.read()
		if e != nil {
			return e
		}
		b, e := json.MarshalIndent(vocabulary{1, es}, "", "  ")
		if e != nil {
			return e
		}
		return os.WriteFile(path, b, 0600)
	})
}

func (s *Store) write(name string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(s.Dir, ".save-*")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return replaceFile(tmp, filepath.Join(s.Dir, name))
}
