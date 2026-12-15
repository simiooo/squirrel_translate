//go:build windows

package main

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func spawnWorker(jobID, dataDir string) (int, error) {
	exe, err := os.Executable()
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(exe, "__worker", jobID, "--data-dir", dataDir)
	// A nil stdin/stdout/stderr makes os/exec connect the child to os.DevNull,
	// so a detached worker never inherits caller pipes and cannot keep an
	// agent's captured output open after the CLI exits.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
		HideWindow:    true,
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	// Release drops the parent-side process handle without waiting; the worker
	// owns its own lifetime and is tracked through the job record.
	_ = cmd.Process.Release()
	return pid, nil
}
