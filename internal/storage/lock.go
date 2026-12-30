// SPDX-License-Identifier: MPL-2.0
package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const DefaultLockTimeout = 4 * time.Second

func randomHex(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// RenameWithRetry handles transient Windows file lock errors during atomic replacement.
func RenameWithRetry(tempPath, destPath string, retries int) error {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if err := os.Rename(tempPath, destPath); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if attempt < retries {
			time.Sleep(time.Duration(20*(attempt+1)) * time.Millisecond)
		}
	}
	return lastErr
}

// WithFileLock acquires an exclusive lockfile and NEVER auto-removes existing locks by age.
func WithFileLock(targetPath string, timeout time.Duration, fn func() error) error {
	lockPath := targetPath + ".lock"
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o700); err != nil {
		return err
	}
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			payload := fmt.Sprintf(`{"pid":%d,"at":%d}`+"\n", os.Getpid(), time.Now().UnixMilli())
			_, _ = f.WriteString(payload)
			_ = f.Sync()
			_ = f.Close()
			break
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf(
				"Store is busy or locked (%s). Previous data preserved; remove lock manually only if no FireSymbio process is running.",
				lockPath,
			)
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer func() { _ = os.Remove(lockPath) }()
	return fn()
}
