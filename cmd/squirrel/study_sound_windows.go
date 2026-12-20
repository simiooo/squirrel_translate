//go:build windows

package main

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
)

type studyCue int

const (
	studyCueHover studyCue = iota
	studyCueCorrect
	studyCueWrong
	studyCueComplete
)

type studyTone struct {
	start, length time.Duration
	freq, endFreq float64
	amp, harmonic float64
	decay         float64
}

const studySoundRate = 48000

var (
	studySoundOnce sync.Once
	studySoundBank map[studyCue]*audio.Sound
)

func playStudyCue(cue studyCue, gain float64) {
	if gain <= 0 {
		return
	}
	if gain > 1 {
		gain = 1
	}
	studySoundOnce.Do(func() {
		studySoundBank = buildStudySounds()
	})
	if sound := studySoundBank[cue]; sound != nil {
		sound.NewPlayer().SetVolume(gain).Play()
	}
}

func studyVolumeGain(percent int) float64 {
	if percent <= 0 {
		return 0
	}
	if percent >= 100 {
		return 1
	}
	return float64(percent) / 100
}

func buildStudySounds() map[studyCue]*audio.Sound {
	return map[studyCue]*audio.Sound{
		studyCueHover: studySynth(70*time.Millisecond, .32, []studyTone{
			{start: 0, length: 58 * time.Millisecond, freq: 920, endFreq: 1280, amp: .12, harmonic: .12, decay: 4.5},
		}),
		studyCueCorrect: studySynth(520*time.Millisecond, .90, []studyTone{
			{start: 0, length: 200 * time.Millisecond, freq: 523.25, amp: .24, harmonic: .18, decay: 2.4},
			{start: 85 * time.Millisecond, length: 220 * time.Millisecond, freq: 659.25, amp: .24, harmonic: .18, decay: 2.4},
			{start: 170 * time.Millisecond, length: 240 * time.Millisecond, freq: 783.99, amp: .25, harmonic: .16, decay: 2.2},
			{start: 255 * time.Millisecond, length: 260 * time.Millisecond, freq: 1046.5, amp: .27, harmonic: .12, decay: 1.9},
		}),
		studyCueWrong: studySynth(320*time.Millisecond, .78, []studyTone{
			{start: 0, length: 170 * time.Millisecond, freq: 329.63, endFreq: 311.13, amp: .22, harmonic: .20, decay: 1.6},
			{start: 105 * time.Millisecond, length: 205 * time.Millisecond, freq: 246.94, endFreq: 233.08, amp: .22, harmonic: .16, decay: 1.8},
		}),
		studyCueComplete: studySynth(900*time.Millisecond, .90, []studyTone{
			{start: 0, length: 360 * time.Millisecond, freq: 523.25, amp: .22, harmonic: .15, decay: 2.2},
			{start: 95 * time.Millisecond, length: 380 * time.Millisecond, freq: 659.25, amp: .22, harmonic: .15, decay: 2.2},
			{start: 190 * time.Millisecond, length: 420 * time.Millisecond, freq: 783.99, amp: .23, harmonic: .14, decay: 2.1},
			{start: 285 * time.Millisecond, length: 560 * time.Millisecond, freq: 1046.5, amp: .25, harmonic: .12, decay: 1.9},
			{start: 460 * time.Millisecond, length: 400 * time.Millisecond, freq: 1318.5, amp: .16, harmonic: .10, decay: 2.4},
		}),
	}
}

func studySynth(total time.Duration, peak float64, tones []studyTone) *audio.Sound {
	frames := int(total.Seconds() * studySoundRate)
	if frames < 1 {
		frames = 1
	}
	samples := make([]float32, frames)
	maxAbs := 0.0
	for i := range samples {
		t := float64(i) / studySoundRate
		var value float64
		for _, tone := range tones {
			length := tone.length.Seconds()
			local := t - tone.start.Seconds()
			if local < 0 || local >= length {
				continue
			}
			const attack, release = 0.003, 0.025
			env := 1.0
			if local < attack {
				env *= local / attack
			}
			if remain := length - local; remain < release {
				env *= remain / release
			}
			if tone.decay > 0 {
				env *= math.Exp(-tone.decay * local / length)
			}
			delta := 0.0
			if tone.endFreq > 0 {
				delta = tone.endFreq - tone.freq
			}
			phase := 2 * math.Pi * (tone.freq*local + delta*local*local/(2*length))
			value += env * tone.amp * (math.Sin(phase) + tone.harmonic*math.Sin(2*phase))
		}
		samples[i] = float32(value)
		if abs := math.Abs(value); abs > maxAbs {
			maxAbs = abs
		}
	}
	if maxAbs > 0 && peak > 0 {
		scale := min(1.0, peak) / maxAbs
		for i := range samples {
			samples[i] = float32(float64(samples[i]) * scale)
		}
	}
	return audio.NewSound(studySoundRate, 1, samples)
}
