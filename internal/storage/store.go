// SPDX-License-Identifier: MPL-2.0
package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/DevCoff/FireSymbio/internal/security"
)

const MaxStoreFileBytes = 10 * 1024 * 1024

// GetStoreRoot returns FIRESYMBIO_HOME or the isolated ~/.firesymbio-poc directory.
func GetStoreRoot() (string, error) {
	if envHome := os.Getenv("FIRESYMBIO_HOME"); envHome != "" {
		return filepath.Abs(envHome)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(home, ".firesymbio-poc"))
}

// LockTimeout allows tests to configure a shorter timeout via FIRESYMBIO_LOCK_TIMEOUT_MS.
func LockTimeout() time.Duration {
	if raw := os.Getenv("FIRESYMBIO_LOCK_TIMEOUT_MS"); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms >= 50 && ms <= 30000 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return DefaultLockTimeout
}

func LegacyPath(id string) (string, error) {
	safeID, err := security.ValidateID(id)
	if err != nil {
		return "", err
	}
	root, err := GetStoreRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, safeID+".json"), nil
}

func ProjectPath(id string) (string, error) {
	safeID, err := security.ValidateID(id)
	if err != nil {
		return "", err
	}
	root, err := GetStoreRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "projects", safeID+".json"), nil
}

func canonicalizePath(target string) string {
	clean := filepath.Clean(target)
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		return resolved
	}
	suffix := []string{}
	cursor := clean
	for {
		parent := filepath.Dir(cursor)
		if parent == cursor {
			return clean
		}
		suffix = append([]string{filepath.Base(cursor)}, suffix...)
		cursor = parent
		if resolved, err := filepath.EvalSymlinks(cursor); err == nil {
			parts := append([]string{resolved}, suffix...)
			return filepath.Join(parts...)
		}
	}
}

func assertPathOutside(realProjectRoot, target string) error {
	if realProjectRoot == "" {
		return nil
	}
	canonical := canonicalizePath(target)
	if security.IsWithinRoot(realProjectRoot, canonical, true) ||
		security.IsWithinRoot(realProjectRoot, target, true) {
		return fmt.Errorf("Storage directory must be outside the analyzed project folder.")
	}
	return nil
}

func AssertStoreOutside(realProjectRoot string) error {
	storeRoot, err := GetStoreRoot()
	if err != nil {
		return err
	}
	if err := assertPathOutside(realProjectRoot, storeRoot); err != nil {
		return err
	}
	return assertPathOutside(realProjectRoot, filepath.Join(storeRoot, "projects"))
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readJSONStrict(path string, target any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("Record is inaccessible. Check the ID and path.")
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, MaxStoreFileBytes+1))
	if err != nil {
		return fmt.Errorf("Record is inaccessible. Check the ID and path.")
	}
	if len(raw) > MaxStoreFileBytes {
		return fmt.Errorf("Corrupted record: file exceeds maximum allowed size.")
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("Corrupted record: invalid JSON content.")
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("Corrupted record: invalid JSON content.")
	}
	return nil
}

func writeSyncedTemp(tempPath string, data []byte) error {
	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

func writeAtomicJSON(dest string, payload any, allowOverwrite bool) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	if info, err := os.Lstat(dest); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Refusing to write through symlink destination: %s", dest)
	}
	if !allowOverwrite && fileExists(dest) {
		return fmt.Errorf("ID already exists. Choose another ID.")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return err
	}
	encoded := buf.Bytes()
	if len(encoded) > MaxStoreFileBytes {
		return fmt.Errorf("Record exceeds maximum allowed write size (%d bytes).", MaxStoreFileBytes)
	}
	suffix, err := randomHex(8)
	if err != nil {
		return err
	}
	tempPath := dest + "." + suffix + ".tmp"
	if err := writeSyncedTemp(tempPath, encoded); err != nil {
		return err
	}
	if err := RenameWithRetry(tempPath, dest, 6); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

func HasProject(id string) bool {
	p, err := ProjectPath(id)
	return err == nil && fileExists(p)
}

func CreateProject(id string, rec ProjectRecord) error {
	if err := ValidateProjectRecord(&rec); err != nil {
		return err
	}
	dest, err := ProjectPath(id)
	if err != nil {
		return err
	}
	if err := assertPathOutside(rec.RootPath, dest); err != nil {
		return err
	}
	if err := assertPathOutside(rec.RootPath, dest+".lock"); err != nil {
		return err
	}
	legDest, err := LegacyPath(id)
	if err != nil {
		return err
	}
	return WithFileLock(dest, LockTimeout(), func() error {
		if fileExists(legDest) {
			return fmt.Errorf("ID already exists in legacy store. Choose another ID.")
		}
		return writeAtomicJSON(dest, rec, false)
	})
}

func ReadProject(id string) (ProjectRecord, error) {
	dest, err := ProjectPath(id)
	if err != nil {
		return ProjectRecord{}, err
	}
	var rec ProjectRecord
	if err := readJSONStrict(dest, &rec); err != nil {
		return ProjectRecord{}, err
	}
	if err := ValidateProjectRecord(&rec); err != nil {
		return ProjectRecord{}, err
	}
	return rec, nil
}

func UpdateProject(id string, mutator func(*ProjectRecord) error) error {
	dest, err := ProjectPath(id)
	if err != nil {
		return err
	}
	return WithFileLock(dest, LockTimeout(), func() error {
		var rec ProjectRecord
		if err := readJSONStrict(dest, &rec); err != nil {
			return err
		}
		if err := ValidateProjectRecord(&rec); err != nil {
			return err
		}
		if err := mutator(&rec); err != nil {
			return err
		}
		if err := ValidateProjectRecord(&rec); err != nil {
			return err
		}
		if err := assertPathOutside(rec.RootPath, dest); err != nil {
			return err
		}
		return writeAtomicJSON(dest, rec, true)
	})
}
