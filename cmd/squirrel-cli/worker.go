package main

import (
	"fmt"

	"github.com/simiooo/squirrel_translate/internal/service"
)

func runWorker(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("内部 worker 缺少任务 ID")
	}
	jobID := args[0]
	ctx, cancel := signalContext()
	defer cancel()
	svc, err := openService()
	if err != nil {
		return err
	}
	job, err := svc.ExecuteJob(ctx, jobID, currentPID())
	if err != nil && job == nil {
		return err
	}
	return nil
}

func spawnAndTrack(svc *service.Service, jobReq service.JobRequest) (*service.Job, error) {
	job, err := svc.CreateJob(jobReq)
	if err != nil {
		return nil, err
	}
	if pid, err := spawnWorker(job.ID, svc.Store.Dir); err != nil {
		failed, _ := svc.FinishJob(job.ID, nil, fmt.Errorf("启动工作进程失败：%w", err))
		if failed != nil {
			job = failed
		}
		return job, fmt.Errorf("启动工作进程失败：%w", err)
	} else if updated, recordErr := svc.RecordWorkerPID(job.ID, pid); recordErr == nil && updated != nil {
		job = updated
	}
	return job, nil
}
