package service

import (
	"fmt"
	"strings"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/store"
)

func (s *Service) Vocabulary() ([]core.Entry, error) {
	return s.Store.List()
}

func (s *Service) VocabularyShow(id string) (core.Entry, error) {
	id = strings.TrimSpace(id)
	entries, err := s.Store.List()
	if err != nil {
		return core.Entry{}, err
	}
	for _, entry := range entries {
		if entry.ID == id {
			return entry, nil
		}
	}
	return core.Entry{}, fmt.Errorf("词汇条目不存在：%s", id)
}

func (s *Service) VocabularyRemove(id string) error {
	id = strings.TrimSpace(id)
	entries, err := s.Store.List()
	if err != nil {
		return err
	}
	found := false
	for _, entry := range entries {
		if entry.ID == id {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("词汇条目不存在：%s", id)
	}
	return s.Store.Remove(id)
}

func (s *Service) VocabularyNote(id, note string) (core.Entry, error) {
	id = strings.TrimSpace(id)
	if _, err := s.VocabularyShow(id); err != nil {
		return core.Entry{}, err
	}
	if err := s.Store.UpdateNote(id, note); err != nil {
		return core.Entry{}, err
	}
	return s.VocabularyShow(id)
}

func (s *Service) VocabularyExport(path string) error {
	return s.Store.Export(path)
}

// SaveDictionary stores a completed lexical translation in the vocabulary and
// returns its deterministic identifier.
func (s *Service) SaveDictionary(def core.Dictionary, kind, sourceLanguage, targetLanguage, context, source, note string) (bool, string, error) {
	entry := core.Entry{
		Kind:           kind,
		SourceLanguage: sourceLanguage,
		TargetLanguage: targetLanguage,
		Definition:     def,
		Context:        context,
		Source:         source,
		Note:           note,
	}
	added, err := s.Store.Save(entry)
	if err != nil {
		return false, "", err
	}
	return added, store.EntryID(def.Lemma, sourceLanguage, targetLanguage), nil
}

// VocabularyFile returns the versioned vocabulary document without writing it
// to disk.
func (s *Service) VocabularyFile() (map[string]any, error) {
	entries, err := s.Store.List()
	if err != nil {
		return nil, err
	}
	return map[string]any{"version": 1, "entries": entries}, nil
}
