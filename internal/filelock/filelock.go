// Package filelock provides a small cross-process advisory lock backed by
// operating system file locks. Locks are held on a dedicated lock file and are
// released automatically if the owning process exits unexpectedly.
package filelock

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	DefaultTimeout = 30 * time.Second
	retryInterval  = 5 * time.Millisecond
)

// Lock is an acquired exclusive lock. Call Release when the protected work is
// finished; lock files are intentionally left in place to avoid races between
// an unlock and a new opener.
type Lock struct {
	file *os.File
	path string
}

// Acquire blocks until the exclusive lock at path is acquired or timeout
// elapses.
func Acquire(path string, timeout time.Duration) (*Lock, error) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(timeout)
	for {
		acquired, lockErr := tryLock(file)
		if lockErr != nil {
			file.Close()
			return nil, lockErr
		}
		if acquired {
			return &Lock{file: file, path: path}, nil
		}
		if time.Now().After(deadline) {
			file.Close()
			return nil, fmt.Errorf("timed out waiting for lock %s", filepath.Base(path))
		}
		time.Sleep(retryInterval)
	}
}

// Release unlocks and closes the lock file. It is safe to call more than once.
func (l *Lock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	unlockErr := unlock(l.file)
	closeErr := l.file.Close()
	l.file = nil
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}
