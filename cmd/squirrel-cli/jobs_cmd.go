package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/simiooo/squirrel_translate/internal/service"
)

func normalizeWaitTiming(timeoutSeconds float64, intervalMS int) (time.Duration, time.Duration, error) {
	if math.IsNaN(timeoutSeconds) || math.IsInf(timeoutSeconds, 0) || timeoutSeconds <= 0 ||
		timeoutSeconds > float64(math.MaxInt64)/float64(time.Second) {
		return 0, 0, fmt.Errorf("--timeout 需要大于 0 的有限秒数")
	}
	if intervalMS < 10 {
		intervalMS = 10
	} else if int64(intervalMS) > int64(math.MaxInt64)/int64(time.Millisecond) {
		return 0, 0, fmt.Errorf("--interval 过大")
	}
	return time.Duration(timeoutSeconds * float64(time.Second)), time.Duration(intervalMS) * time.Millisecond, nil
}

func boundedWait(now, deadline time.Time, interval time.Duration) (time.Duration, bool) {
	remaining := deadline.Sub(now)
	if remaining <= 0 {
		return 0, false
	}
	if interval > remaining {
		return remaining, true
	}
	return interval, true
}

func runJobs(args []string) error {
	if len(args) == 0 || hasHelp(args) {
		printJobsHelp(os.Stdout)
		return nil
	}
	sub := args[0]
	rest := args[1:]
	svc, err := openService()
	if err != nil {
		return err
	}
	switch sub {
	case "get":
		if len(rest) != 1 {
			return fmt.Errorf("用法：jobs get <任务ID>")
		}
		job, err := svc.GetJob(strings.TrimSpace(rest[0]))
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, makeJobView(job))
	case "list":
		fs := newFlagSet("jobs list")
		status := fs.String("status", "", "按状态过滤：queued|running|succeeded|failed|cancelled")
		limit := fs.Int("limit", 0, "最多返回数量（0 表示不限制）")
		if _, _, err := parseArgs(fs, rest); err != nil {
			return err
		}
		statusValue := strings.TrimSpace(*status)
		switch statusValue {
		case "", string(service.JobQueued), string(service.JobRunning), string(service.JobSucceeded), string(service.JobFailed), string(service.JobCancelled):
		default:
			return fmt.Errorf("无效的任务状态：%s（可用 queued、running、succeeded、failed、cancelled）", *status)
		}
		if err := validateLimit(*limit); err != nil {
			return err
		}
		jobs, err := svc.ListJobs()
		if err != nil {
			return err
		}
		views := make([]jobView, 0, len(jobs))
		for i := range jobs {
			if statusValue != "" && string(jobs[i].Status) != statusValue {
				continue
			}
			if *limit > 0 && len(views) >= *limit {
				break
			}
			views = append(views, makeJobView(&jobs[i]))
		}
		return writeJSON(os.Stdout, map[string]any{"jobs": views})
	case "wait":
		fs := newFlagSet("jobs wait")
		timeout := fs.Float64("timeout", 120, "最长等待秒数")
		intervalMS := fs.Int("interval", 200, "轮询间隔毫秒")
		positional, _, err := parseArgs(fs, rest)
		if err != nil {
			return err
		}
		if len(positional) != 1 {
			return fmt.Errorf("用法：jobs wait <任务ID> [--timeout 秒] [--interval 毫秒]")
		}
		timeoutDuration, interval, err := normalizeWaitTiming(*timeout, *intervalMS)
		if err != nil {
			return err
		}
		id := strings.TrimSpace(positional[0])
		ctx, cancel := signalContext()
		defer cancel()
		deadline := time.Now().Add(timeoutDuration)
		for {
			job, err := svc.GetJob(id)
			if err != nil {
				return err
			}
			if job.Status.Terminal() {
				return writeJSON(os.Stdout, makeJobView(job))
			}
			wait, ok := boundedWait(time.Now(), deadline, interval)
			if !ok {
				return fmt.Errorf("等待任务超时；任务仍在 %s，可稍后再次执行 jobs get %s", job.Status, id)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
	case "cancel":
		if len(rest) != 1 {
			return fmt.Errorf("用法：jobs cancel <任务ID>")
		}
		job, killed, err := svc.CancelJob(strings.TrimSpace(rest[0]))
		if err != nil {
			return err
		}
		view := makeJobView(job)
		view.WorkerTerminated = &killed
		return writeJSON(os.Stdout, view)
	case "prune":
		fs := newFlagSet("jobs prune")
		olderThan := fs.String("older-than", "7d", "删除早于该时间的已结束任务（如 24h、7d）")
		all := fs.Bool("all", false, "删除全部已结束任务")
		if _, _, err := parseArgs(fs, rest); err != nil {
			return err
		}
		duration := time.Duration(0)
		if !*all {
			parsed, err := parseDurationDays(*olderThan)
			if err != nil {
				return err
			}
			duration = parsed
		}
		removed, err := svc.PruneJobs(duration)
		if err != nil {
			return err
		}
		return writeJSON(os.Stdout, map[string]any{"removed": removed})
	default:
		return fmt.Errorf("未知 jobs 子命令：%s", sub)
	}
}

func printJobsHelp(w io.Writer) {
	fmt.Fprintf(w, `用法：squirrel_translate_cli jobs <子命令>

子命令:
  get <id>                          查询任务状态与结果（自动清理已崩溃的 worker）
  list [--status 状态] [--limit N]  列出本地任务（最新在前）
  wait <id> [--timeout 秒] [--interval 毫秒]
                                    等待任务结束并输出最终结果
  cancel <id>                       取消任务并终止对应 worker 进程
  prune [--older-than 7d] [--all]   清理已结束任务的本地缓存

任务状态:
  queued | running | succeeded | failed | cancelled
`)
}
