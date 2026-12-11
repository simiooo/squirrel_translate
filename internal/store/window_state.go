package store

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/simiooo/squirrel_translate/internal/core"
)

// WindowState stores remembered physical screen bounds for the main window and
// floating translation popups. Bounds are always re-clamped to connected
// monitor work areas on restore.
type WindowState struct {
	Main             *core.Rect `json:"main,omitempty"`
	ScreenshotPopup  *core.Rect `json:"screenshot_popup,omitempty"`
	TranslationPopup *core.Rect `json:"translation_popup,omitempty"`
}

func (s *Store) LoadWindowState() (WindowState, error) {
	var state WindowState
	b, err := os.ReadFile(filepath.Join(s.Dir, "window-state.json"))
	if os.IsNotExist(err) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(b, &state); err != nil {
		return WindowState{}, err
	}
	return state, nil
}

func (s *Store) SaveWindowState(state WindowState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write("window-state.json", state)
}
