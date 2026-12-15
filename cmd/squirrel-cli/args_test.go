package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func TestBoundedWaitNeverSleepsPastDeadline(t *testing.T) {
	now := time.Unix(100, 0)
	deadline := now.Add(50 * time.Millisecond)
	wait, ok := boundedWait(now, deadline, 200*time.Millisecond)
	if !ok || wait != 50*time.Millisecond {
		t.Fatalf("wait was not capped by deadline: %v %v", wait, ok)
	}
	wait, ok = boundedWait(now, deadline, 10*time.Millisecond)
	if !ok || wait != 10*time.Millisecond {
		t.Fatalf("shorter interval changed: %v %v", wait, ok)
	}
	if _, ok := boundedWait(deadline, deadline, time.Millisecond); ok {
		t.Fatal("expired deadline still allowed waiting")
	}
}

func TestJobViewIncludesFalseWorkerTerminatedWhenSet(t *testing.T) {
	view := jobView{ID: "job", Status: "cancelled"}
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "worker_terminated") {
		t.Fatalf("ordinary job view exposed worker_terminated: %s", data)
	}
	terminated := false
	view.WorkerTerminated = &terminated
	data, err = json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"worker_terminated":false`) {
		t.Fatalf("false worker_terminated was omitted: %s", data)
	}
}

func TestNormalizeWaitTimingRejectsInvalidValues(t *testing.T) {
	for _, timeout := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1), 1e300} {
		if _, _, err := normalizeWaitTiming(timeout, 200); err == nil {
			t.Errorf("invalid timeout accepted: %v", timeout)
		}
	}
	if timeout, interval, err := normalizeWaitTiming(1.5, 1); err != nil || timeout != 1500*time.Millisecond || interval != 10*time.Millisecond {
		t.Fatalf("unexpected wait timing: %v %v %v", timeout, interval, err)
	}
	if _, _, err := normalizeWaitTiming(1, math.MaxInt); err == nil {
		t.Fatal("overflowing interval accepted")
	}
}

func TestValidateLimitRejectsNegative(t *testing.T) {
	if err := validateLimit(-1); err == nil {
		t.Fatal("negative limit accepted")
	}
	if err := validateLimit(0); err != nil {
		t.Fatal(err)
	}
	if err := validateLimit(20); err != nil {
		t.Fatal(err)
	}
}

func TestParseArgsAllowsFlagsAfterPositionalArguments(t *testing.T) {
	fs := newFlagSet("test")
	name := fs.String("name", "", "")
	required := fs.Bool("required", false, "")
	var images stringList
	fs.Var(&images, "image", "")
	positional, set, err := parseArgs(fs, []string{"my-id", "--name", "value", "--required", "--image", "a.png", "--image=b.png"})
	if err != nil {
		t.Fatal(err)
	}
	if len(positional) != 1 || positional[0] != "my-id" || *name != "value" || !*required {
		t.Fatalf("unexpected parse result: %v %q %v", positional, *name, *required)
	}
	if len(images) != 2 || images[0] != "a.png" || images[1] != "b.png" {
		t.Fatalf("unexpected repeated values: %v", images)
	}
	if !set["name"] || !set["required"] || !set["image"] {
		t.Fatalf("visited flags missing: %v", set)
	}
}

func TestParseArgsStopsAtDoubleDash(t *testing.T) {
	fs := newFlagSet("test")
	flagValue := fs.String("flag", "", "")
	positional, _, err := parseArgs(fs, []string{"--", "--flag", "text"})
	if err != nil {
		t.Fatal(err)
	}
	if len(positional) != 2 || positional[0] != "--flag" || *flagValue != "" {
		t.Fatalf("unexpected positional: %v %q", positional, *flagValue)
	}
}

func TestParseDurationDays(t *testing.T) {
	cases := map[string]time.Duration{
		"7d":   7 * 24 * time.Hour,
		"1.5d": 36 * time.Hour,
		"12h":  12 * time.Hour,
	}
	for input, want := range cases {
		got, err := parseDurationDays(input)
		if err != nil || got != want {
			t.Errorf("%s: got %v err %v want %v", input, got, err, want)
		}
	}
	for _, invalid := range []string{"nonsense", "-1h", "0", "-1d", "0d", "NaN", "Inf", "1e30d"} {
		if _, err := parseDurationDays(invalid); err == nil {
			t.Errorf("invalid duration accepted: %s", invalid)
		}
	}
}

func TestAPIKeyFlagsRejectEmptyKeyUnlessClearing(t *testing.T) {
	fs := newFlagSet("test")
	flags := addAPIKeyFlags(fs, true)
	_, set, err := parseArgs(fs, []string{"--api-key", ""})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := flags.resolve(set); err == nil {
		t.Fatal("empty API key was accepted")
	}
	fs2 := newFlagSet("test")
	flags2 := addAPIKeyFlags(fs2, true)
	_, set2, err := parseArgs(fs2, []string{"--clear-api-key"})
	if err != nil {
		t.Fatal(err)
	}
	key, err := flags2.resolve(set2)
	if err != nil || key == nil || *key != "" {
		t.Fatalf("explicit clear failed: %v %v", key, err)
	}
}

func TestExtractGlobalFlags(t *testing.T) {
	args, options, err := extractGlobalFlags([]string{"translate", "--text", "hi", "--compact", "--data-dir", "C:\\tmp\\data"})
	if err != nil {
		t.Fatal(err)
	}
	if options.dataDir != "C:\\tmp\\data" || !options.compact {
		t.Fatalf("global options lost: %+v", options)
	}
	if len(args) != 3 || args[0] != "translate" || args[2] != "hi" {
		t.Fatalf("unexpected remaining args: %v", args)
	}
}

func TestExtractGlobalFlagsKeepsOptionValues(t *testing.T) {
	args, options, err := extractGlobalFlags([]string{"translate", "--context", "--data-dir", "--text", "--compact", "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if options.compact || options.dataDir != "" {
		t.Fatalf("option value was treated as global flag: %+v", options)
	}
	if len(args) != 6 || args[2] != "--data-dir" || args[4] != "--compact" {
		t.Fatalf("unexpected remaining args: %v", args)
	}
}

func TestExtractGlobalFlagsSupportsVersionAnywhere(t *testing.T) {
	args, options, err := extractGlobalFlags([]string{"translate", "--text", "hi", "--version"})
	if err != nil {
		t.Fatal(err)
	}
	if !options.version || len(args) != 3 {
		t.Fatalf("version was not extracted as a global flag: %v %+v", args, options)
	}
	args, options, err = extractGlobalFlags([]string{"translate", "--text", "--version"})
	if err != nil {
		t.Fatal(err)
	}
	if options.version || len(args) != 3 || args[2] != "--version" {
		t.Fatalf("version used as an option value was extracted: %v %+v", args, options)
	}
}
