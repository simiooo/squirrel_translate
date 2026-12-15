package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/filelock"
)

type JobStatus string

const (
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobSucceeded JobStatus = "succeeded"
	JobFailed    JobStatus = "failed"
	JobCancelled JobStatus = "cancelled"
)

func (s JobStatus) Terminal() bool {
	return s == JobSucceeded || s == JobFailed || s == JobCancelled
}

type JobRequest struct {
	Translate TranslateRequest `json:"translate"`
	Config    *core.Config     `json:"config,omitempty"`
}

// Job is the persisted async translation record. Requests never include API
// keys; workers resolve provider credentials from the system credential store
// when they execute.
type Job struct {
	ID              string           `json:"id"`
	Status          JobStatus        `json:"status"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	StartedAt       *time.Time       `json:"started_at,omitempty"`
	CompletedAt     *time.Time       `json:"completed_at,omitempty"`
	WorkerPID       int              `json:"worker_pid,omitempty"`
	WorkerCreatedAt *time.Time       `json:"worker_created_at,omitempty"`
	Request         JobRequest       `json:"request"`
	Result          *TranslateResult `json:"result,omitempty"`
	Error           string           `json:"error,omitempty"`
}

var (
	ErrJobNotFound = errors.New("任务不存在")
	ErrJobFinished = errors.New("任务已结束")
	errJobCorrupt  = errors.New("任务记录损坏")
)

var jobIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (s *Service) jobsDir() string { return filepath.Join(s.Store.Dir, "jobs") }

func (s *Service) jobPath(id string) (string, error) {
	if !jobIDPattern.MatchString(id) {
		return "", fmt.Errorf("无效的任务 ID：%s", id)
	}
	return filepath.Join(s.jobsDir(), id+".json"), nil
}

func newJobID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func copyJob(job *Job) *Job {
	if job == nil {
		return nil
	}
	copy := *job
	return &copy
}

func readJobFile(path string) (*Job, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, ErrJobNotFound
	}
	if err != nil {
		return nil, err
	}
	var job Job
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, fmt.Errorf("%w：%v", errJobCorrupt, err)
	}
	id := strings.TrimSuffix(filepath.Base(path), ".json")
	if !jobIDPattern.MatchString(id) || job.ID != id {
		return nil, fmt.Errorf("%w：%s", errJobCorrupt, filepath.Base(path))
	}
	switch job.Status {
	case JobQueued, JobRunning, JobSucceeded, JobFailed, JobCancelled:
	default:
		return nil, fmt.Errorf("%w：%s", errJobCorrupt, filepath.Base(path))
	}
	return &job, nil
}

func (s *Service) writeJobFile(path string, job *Job) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(job, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".job-*")
	if err != nil {
		return err
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Service) CreateJob(req JobRequest) (*Job, error) {
	if err := os.MkdirAll(s.jobsDir(), 0700); err != nil {
		return nil, err
	}
	id, err := newJobID()
	if err != nil {
		return nil, err
	}
	path, err := s.jobPath(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	job := &Job{
		ID:        id,
		Status:    JobQueued,
		CreatedAt: now,
		UpdatedAt: now,
		Request:   req,
	}
	if err := s.writeJobFile(path, job); err != nil {
		return nil, err
	}
	return copyJob(job), nil
}

func jobMaxDuration(job *Job) time.Duration {
	seconds := 90
	if job.Request.Config != nil && job.Request.Config.TimeoutSeconds > 0 {
		seconds = job.Request.Config.TimeoutSeconds
	}
	return time.Duration(seconds)*time.Second + time.Minute
}

// reconcileJob repairs records left behind by a crashed, hung or never-started
// worker so stale jobs never masquerade as active work.
func reconcileJob(job *Job, now time.Time) bool {
	switch job.Status {
	case JobRunning:
		started := job.UpdatedAt
		if job.StartedAt != nil {
			started = *job.StartedAt
		}
		if job.WorkerPID > 0 && !processMatches(job.WorkerPID, job.WorkerCreatedAt) && now.Sub(started) >= 500*time.Millisecond {
			job.Status = JobFailed
			job.Error = "工作进程意外退出"
			completed := now
			job.CompletedAt = &completed
			job.WorkerPID = 0
			job.WorkerCreatedAt = nil
			return true
		}
		if now.Sub(started) > jobMaxDuration(job) {
			job.Status = JobFailed
			job.Error = "工作进程超时，已终止"
			completed := now
			job.CompletedAt = &completed
			if job.WorkerPID > 0 && processMatches(job.WorkerPID, job.WorkerCreatedAt) {
				_ = terminateProcess(job.WorkerPID)
			}
			job.WorkerPID = 0
			job.WorkerCreatedAt = nil
			return true
		}
		if job.WorkerPID == 0 && now.Sub(job.UpdatedAt) >= time.Minute {
			job.Status = JobFailed
			job.Error = "工作进程未启动"
			completed := now
			job.CompletedAt = &completed
			return true
		}
	case JobQueued:
		if job.WorkerPID > 0 && !processMatches(job.WorkerPID, job.WorkerCreatedAt) && now.Sub(job.CreatedAt) >= 500*time.Millisecond {
			job.Status = JobFailed
			job.Error = "工作进程意外退出"
			completed := now
			job.CompletedAt = &completed
			job.WorkerPID = 0
			job.WorkerCreatedAt = nil
			return true
		}
		if now.Sub(job.CreatedAt) >= time.Minute {
			job.Status = JobFailed
			job.Error = "工作进程未启动"
			completed := now
			job.CompletedAt = &completed
			if job.WorkerPID > 0 && processMatches(job.WorkerPID, job.WorkerCreatedAt) {
				_ = terminateProcess(job.WorkerPID)
			}
			job.WorkerPID = 0
			job.WorkerCreatedAt = nil
			return true
		}
	}
	return false
}

func (s *Service) updateJob(id string, fn func(*Job, time.Time) (bool, error)) (*Job, error) {
	path, err := s.jobPath(id)
	if err != nil {
		return nil, err
	}
	lock, err := filelock.Acquire(filepath.Join(s.jobsDir(), id+".lock"), filelock.DefaultTimeout)
	if err != nil {
		return nil, err
	}
	defer lock.Release()
	job, err := readJobFile(path)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	changed := reconcileJob(job, now)
	if err := func() error {
		fnChanged, fnErr := fn(job, now)
		if fnErr != nil {
			return fnErr
		}
		if fnChanged {
			changed = true
		}
		return nil
	}(); err != nil {
		if changed {
			job.UpdatedAt = now
			_ = s.writeJobFile(path, job)
		}
		return copyJob(job), err
	}
	if changed {
		job.UpdatedAt = now
		if err := s.writeJobFile(path, job); err != nil {
			return nil, err
		}
	}
	return copyJob(job), nil
}

func (s *Service) GetJob(id string) (*Job, error) {
	return s.updateJob(id, func(*Job, time.Time) (bool, error) { return false, nil })
}

func (s *Service) ListJobs() ([]Job, error) {
	dir := s.jobsDir()
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []Job{}, nil
	}
	if err != nil {
		return nil, err
	}
	jobs := make([]Job, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if !jobIDPattern.MatchString(id) {
			continue
		}
		job, err := s.GetJob(id)
		if errors.Is(err, ErrJobNotFound) || errors.Is(err, errJobCorrupt) {
			continue
		}
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, *job)
	}
	sort.SliceStable(jobs, func(i, j int) bool {
		if !jobs[i].CreatedAt.Equal(jobs[j].CreatedAt) {
			return jobs[i].CreatedAt.After(jobs[j].CreatedAt)
		}
		return jobs[i].ID > jobs[j].ID
	})
	return jobs, nil
}

// RecordWorkerPID stores the spawned worker process identifier before the
// worker starts, so cancellation and stale reconciliation can reach a process
// that has not claimed its job yet.
func (s *Service) RecordWorkerPID(id string, pid int) (*Job, error) {
	return s.updateJob(id, func(j *Job, now time.Time) (bool, error) {
		if j.WorkerPID == 0 && (j.Status == JobQueued || j.Status == JobRunning) {
			j.WorkerPID = pid
			j.WorkerCreatedAt = nil
			if created, ok := processCreatedAt(pid); ok {
				value := created
				j.WorkerCreatedAt = &value
			}
			return true, nil
		}
		return false, nil
	})
}

// StartJob atomically moves a queued job to running and records the worker PID.
// It returns run=false when the job was cancelled or already claimed.
func (s *Service) StartJob(id string, pid int) (*Job, bool, error) {
	run := false
	job, err := s.updateJob(id, func(j *Job, now time.Time) (bool, error) {
		if j.Status != JobQueued {
			return false, nil
		}
		j.Status = JobRunning
		j.WorkerPID = pid
		j.WorkerCreatedAt = nil
		if created, ok := processCreatedAt(pid); ok {
			value := created
			j.WorkerCreatedAt = &value
		}
		started := now
		j.StartedAt = &started
		run = true
		return true, nil
	})
	return job, run, err
}

func (s *Service) FinishJob(id string, result *TranslateResult, runErr error) (*Job, error) {
	return s.updateJob(id, func(j *Job, now time.Time) (bool, error) {
		if j.Status == JobCancelled || j.Status.Terminal() {
			return false, nil
		}
		completed := now
		j.CompletedAt = &completed
		j.WorkerPID = 0
		j.WorkerCreatedAt = nil
		if runErr != nil {
			j.Status = JobFailed
			j.Error = runErr.Error()
			j.Result = nil
		} else {
			j.Status = JobSucceeded
			j.Result = result
			j.Error = ""
		}
		return true, nil
	})
}

// CancelJob marks a queued or running job cancelled and terminates its worker.
func (s *Service) CancelJob(id string) (*Job, bool, error) {
	pid := 0
	var createdAt *time.Time
	job, err := s.updateJob(id, func(j *Job, now time.Time) (bool, error) {
		if j.Status == JobCancelled {
			return false, nil
		}
		if j.Status.Terminal() {
			return false, fmt.Errorf("%w：%s", ErrJobFinished, j.Status)
		}
		j.Status = JobCancelled
		j.Error = ""
		completed := now
		j.CompletedAt = &completed
		pid = j.WorkerPID
		createdAt = j.WorkerCreatedAt
		j.WorkerPID = 0
		j.WorkerCreatedAt = nil
		return true, nil
	})
	if err != nil {
		return job, false, err
	}
	killed := false
	if pid > 0 && processMatches(pid, createdAt) {
		if err := terminateProcess(pid); err == nil {
			killed = true
		}
	}
	return job, killed, nil
}

// PruneJobs removes terminal jobs completed before the cutoff and returns the
// number of deleted records.
func (s *Service) PruneJobs(olderThan time.Duration) (int, error) {
	dir := s.jobsDir()
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	cutoff := time.Now().UTC().Add(-olderThan)
	removed := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		path, pathErr := s.jobPath(id)
		if pathErr != nil {
			continue
		}
		lock, lockErr := filelock.Acquire(filepath.Join(dir, id+".lock"), filelock.DefaultTimeout)
		if lockErr != nil {
			return removed, lockErr
		}
		job, readErr := readJobFile(path)
		if readErr == nil {
			now := time.Now().UTC()
			if reconcileJob(job, now) {
				job.UpdatedAt = now
				_ = s.writeJobFile(path, job)
			}
			if job.Status.Terminal() {
				completed := job.UpdatedAt
				if job.CompletedAt != nil {
					completed = *job.CompletedAt
				}
				if !completed.After(cutoff) {
					if removeErr := os.Remove(path); removeErr == nil || os.IsNotExist(removeErr) {
						removed++
					} else {
						lock.Release()
						return removed, removeErr
					}
				}
			}
		}
		_ = lock.Release()
	}
	return removed, nil
}

// ExecuteJob performs a claimed job in the current process. It recovers panics
// and always records a terminal state unless the job was cancelled.
func (s *Service) ExecuteJob(ctx context.Context, id string, pid int) (final *Job, err error) {
	job, run, err := s.StartJob(id, pid)
	if err != nil {
		return nil, err
	}
	if !run {
		return job, nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("工作进程异常：%v", recovered)
			final, _ = s.FinishJob(id, nil, err)
		}
	}()
	cfg := core.DefaultConfig()
	if job.Request.Config != nil {
		cfg = job.Request.Config.Clone()
	} else {
		cfg, err = s.Config()
		if err != nil {
			final, _ = s.FinishJob(id, nil, err)
			return final, err
		}
	}
	taskCtx, cancel := context.WithTimeout(ctx, jobMaxDuration(job))
	defer cancel()
	result, translateErr := s.TranslateWithConfig(taskCtx, cfg, job.Request.Translate)
	var resultPtr *TranslateResult
	if translateErr == nil {
		copy := result
		resultPtr = &copy
	}
	final, finishErr := s.FinishJob(id, resultPtr, translateErr)
	if finishErr != nil {
		if translateErr != nil {
			return final, translateErr
		}
		return final, finishErr
	}
	return final, translateErr
}
