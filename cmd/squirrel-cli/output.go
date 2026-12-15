package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/simiooo/squirrel_translate/internal/service"
)

var Version = "dev"

type globalOptions struct {
	dataDir string
	compact bool
	version bool
}

var global globalOptions

type jsonError struct {
	Error string `json:"error"`
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if !global.compact {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(value)
}

func writeError(w io.Writer, err error) {
	if err == nil {
		return
	}
	_ = writeJSON(w, jsonError{Error: err.Error()})
}

func openService() (*service.Service, error) {
	return service.Open(global.dataDir)
}

type jobView struct {
	ID               string                   `json:"id"`
	Status           service.JobStatus        `json:"status"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
	StartedAt        *time.Time               `json:"started_at,omitempty"`
	CompletedAt      *time.Time               `json:"completed_at,omitempty"`
	Result           *service.TranslateResult `json:"result,omitempty"`
	Error            string                   `json:"error,omitempty"`
	WorkerTerminated *bool                    `json:"worker_terminated,omitempty"`
}

func makeJobView(job *service.Job) jobView {
	if job == nil {
		return jobView{}
	}
	return jobView{
		ID:          job.ID,
		Status:      job.Status,
		CreatedAt:   job.CreatedAt,
		UpdatedAt:   job.UpdatedAt,
		StartedAt:   job.StartedAt,
		CompletedAt: job.CompletedAt,
		Result:      job.Result,
		Error:       job.Error,
	}
}

func parseDurationDays(value string) (time.Duration, error) {
	trimmed := strings.TrimSpace(value)
	var duration time.Duration
	if strings.HasSuffix(strings.ToLower(trimmed), "d") {
		days, err := strconv.ParseFloat(trimmed[:len(trimmed)-1], 64)
		if err != nil || math.IsNaN(days) || math.IsInf(days, 0) || days <= 0 || days > float64(math.MaxInt64)/float64(24*time.Hour) {
			return 0, fmt.Errorf("无效的时间间隔：%s（需要大于 0，如 24h、7d）", value)
		}
		duration = time.Duration(days * float64(24*time.Hour))
	} else {
		parsed, err := time.ParseDuration(trimmed)
		if err != nil {
			return 0, fmt.Errorf("无效的时间间隔：%s（示例：24h、7d）", value)
		}
		duration = parsed
	}
	if duration <= 0 {
		return 0, fmt.Errorf("时间间隔需要大于 0：%s", value)
	}
	return duration, nil
}

func abort(err error) {
	if err == nil {
		return
	}
	writeError(os.Stderr, err)
	os.Exit(1)
}
