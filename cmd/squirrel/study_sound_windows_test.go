//go:build windows

package main

import (
	"testing"
	"time"
)

func TestStudySoundBank(t *testing.T) {
	bank := buildStudySounds()
	for _, cue := range []studyCue{studyCueHover, studyCueCorrect, studyCueWrong, studyCueComplete} {
		sound := bank[cue]
		if sound == nil || sound.Duration() <= 0 {
			t.Fatalf("cue %d missing or empty", cue)
		}
	}
	if hover := bank[studyCueHover].Duration(); hover > 100*time.Millisecond {
		t.Fatalf("hover cue = %v, want a short tick", hover)
	}
	if complete := bank[studyCueComplete].Duration(); complete <= bank[studyCueCorrect].Duration() {
		t.Fatalf("complete cue = %v, want longer than the correct cue", complete)
	}
}

func TestStudyVolumeGain(t *testing.T) {
	for _, test := range []struct {
		percent int
		want    float64
	}{
		{-10, 0}, {0, 0}, {20, .2}, {80, .8}, {100, 1}, {150, 1},
	} {
		if got := studyVolumeGain(test.percent); got != test.want {
			t.Errorf("studyVolumeGain(%d) = %v, want %v", test.percent, got, test.want)
		}
	}
}
