// SPDX-License-Identifier: MPL-2.0
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DevCoff/FireSymbio/internal/security"
)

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
	return security.CanonicalizeBestEffort(target)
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

// ListProjects reads all valid v2 project records in deterministic ID order without mutating storage.
func ListProjects() ([]ProjectRecord, error) {
	root, err := GetStoreRoot()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(root, "projects"))
	if err != nil {
		if os.IsNotExist(err) {
			return []ProjectRecord{}, nil
		}
		return nil, err
	}
	records := []ProjectRecord{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		var rec ProjectRecord
		p := filepath.Join(root, "projects", entry.Name())
		if err := readJSONStrict(p, &rec); err != nil {
			continue
		}
		if err := ValidateProjectRecord(&rec); err != nil {
			continue
		}
		records = append(records, rec)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	return records, nil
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
