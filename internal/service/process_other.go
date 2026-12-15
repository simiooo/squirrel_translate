//go:build !windows

package service

import (
	"errors"
	"os"
	"syscall"
	"time"
)

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = process.Signal(syscall.Signal(0))
	return err == nil || errors.Is(err, syscall.EPERM)
}

func processCreatedAt(pid int) (time.Time, bool) {
	return time.Time{}, false
}

func processMatches(pid int, createdAt *time.Time) bool {
	return processAlive(pid)
}

func terminateProcess(pid int) error {
	if pid <= 0 {
		return errors.New("invalid pid")
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return process.Kill()
}

func processExistsForTest(pid int) bool { return processAlive(pid) }
