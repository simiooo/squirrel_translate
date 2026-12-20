//go:build windows

package main

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/simiooo/squirrel_translate/internal/speech"
)

// Owned and updated on the UI thread. One playback across all windows.
type speechUI struct {
	owner      any
	cancel     context.CancelFunc
	generation uint64
	// rev wakes speech buttons in every window when ownership changes.
	rev *ui.Signal[int]
}

var speechSpeak = speech.SpeakVolume

func (a *application) stopSpeech(owner any) {
	if owner != nil && a.speech.owner != owner {
		return
	}
	if a.speech.cancel != nil {
		a.speech.cancel()
	}
	rev := a.speech.rev
	a.speech = speechUI{generation: a.speech.generation + 1, rev: rev}
	a.invalidateSpeech()
}

func (a *application) invalidateSpeech() {
	if a.speech.rev != nil {
		a.speech.rev.Update(func(n int) int { return n + 1 })
	}
	if a.window != nil {
		a.window.Update(func() { a.bump() })
	} else {
		a.bump()
	}
	for _, session := range a.sessions {
		if session != nil && !session.closed && session.window != nil {
			session.window.Update(func() { session.bump() })
		}
	}
	for _, session := range a.imageSessions {
		if session != nil && !session.closed && session.window != nil {
			session.window.Update(func() { session.bump() })
		}
	}
}

func (a *application) speechButton(owner any, word, language string, window *mygo.Window, report func(string), wordSize ...float32) {
	a.speechButtonWithShortcut(owner, word, language, window, report, "", 100, wordSize...)
}

func (a *application) speechButtonWithShortcut(owner any, word, language string, window *mygo.Window, report func(string), shortcut string, volume int, wordSize ...float32) {
	c := ui.Current()
	if a.speech.rev == nil {
		a.speech.rev = ui.NewSignal(0)
	}
	rev := a.speech.rev
	ui.Dynamic(func() {
		_ = rev.Get()
		label, icon := tr("朗读单词"), "speaker"
		if a.speech.owner == owner {
			label, icon = tr("停止朗读"), "stop"
		}
		offsetY := float32(0)
		if len(wordSize) > 0 {
			// Move the whole button to the word baseline, keeping its icon,
			// hover background and hit area together. Use the same position for stop.
			metrics := (ui.Font{Family: c.Theme().Font, Size: wordSize[0], Weight: 700}).Metrics()
			bottom := float32(6) // speaker path ends 6 DIPs below the icon center.
			offsetY = (metrics.Ascent-metrics.Descent)/2 - bottom
		}
		button := iconButton(icon, label)
		if shortcut != "" {
			button = button.Tooltip(label + " (" + shortcut + ")")
		}
		button.Style(s.Translate(0, offsetY)).Disabled(language == "" || word == "").OnClick(func() {
			a.toggleSpeech(owner, word, language, window, report, volume)
		})
	})
}

func (a *application) toggleSpeech(owner any, word, language string, window *mygo.Window, report func(string), volume ...int) {
	if language == "" || word == "" {
		return
	}
	level := 100
	if len(volume) > 0 {
		level = max(0, min(100, volume[0]))
	}
	playing := a.speech.owner == owner
	a.stopSpeech(nil)
	if playing || level == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	a.speech.owner, a.speech.cancel = owner, cancel
	generation := a.speech.generation
	a.invalidateSpeech()
	go func() {
		defer cancel()
		err := speechSpeak(ctx, word, language, level)
		if window == nil {
			return
		}
		window.Update(func() {
			if a.speech.generation != generation {
				return
			}
			a.stopSpeech(nil)
			if report == nil {
				return
			}
			if errors.Is(err, speech.ErrVoiceUnavailable) {
				report(tr("未安装该语言的系统语音，请在 Windows 设置中添加语音。"))
			} else if err != nil && !errors.Is(err, context.Canceled) {
				report(tr("朗读失败，请检查系统语音和音频输出。"))
			}
		})
	}()
}
