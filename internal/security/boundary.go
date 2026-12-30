// SPDX-License-Identifier: MPL-2.0
package security

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ResolveRealPath resolves symlinks, 8.3 names and Windows NTFS junctions along an existing path.
func ResolveRealPath(target string) (string, error) {
	cur := filepath.Clean(target)
	for hop := 0; hop < 16; hop++ {
		evaled, err := filepath.EvalSymlinks(cur)
		if err != nil {
			return "", err
		}
		linkTarget, rlErr := os.Readlink(evaled)
		if rlErr != nil {
			return evaled, nil
		}
		if !filepath.IsAbs(linkTarget) {
			linkTarget = filepath.Join(filepath.Dir(evaled), linkTarget)
		}
		next := filepath.Clean(linkTarget)
		if next == evaled {
			return evaled, nil
		}
		cur = next
	}
	return "", fmt.Errorf("too many link levels")
}

// CanonicalizeBestEffort resolves the deepest existing ancestor (including junctions) plus remaining segments.
func CanonicalizeBestEffort(target string) string {
	clean := filepath.Clean(target)
	if resolved, err := ResolveRealPath(clean); err == nil {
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
		if resolved, err := ResolveRealPath(cursor); err == nil {
			parts := append([]string{resolved}, suffix...)
			return filepath.Join(parts...)
		}
	}
}

// RefCheck describes the metadata-only verification state of a relative reference.
type RefCheck struct {
	Status      string `json:"status"`
	Ref         string `json:"ref"`
	Reason      string `json:"reason,omitempty"`
	IsDirectory bool   `json:"isDirectory,omitempty"`
}

// IsWithinRoot verifies targetPath stays inside realRoot without crossing upward.
func IsWithinRoot(realRoot, targetPath string, allowEqual bool) bool {
	rootClean := filepath.Clean(realRoot)
	targetClean := filepath.Clean(targetPath)
	if runtime.GOOS == "windows" {
		if strings.EqualFold(rootClean, targetClean) {
			return allowEqual
		}
		rel, err := filepath.Rel(strings.ToLower(rootClean), strings.ToLower(targetClean))
		if err != nil {
			return false
		}
		return rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
	}
	rel, err := filepath.Rel(rootClean, targetClean)
	if err != nil {
		return false
	}
	if rel == "." {
		return allowEqual
	}
	return !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
}

func verifyNearestAncestor(realRoot, candidate string) bool {
	cursor := filepath.Dir(candidate)
	for {
		realAnc, err := ResolveRealPath(cursor)
		if err == nil {
			return IsWithinRoot(realRoot, realAnc, true)
		}
		parent := filepath.Dir(cursor)
		if parent == cursor {
			return false
		}
		cursor = parent
	}
}

// CheckRefBoundary inspects only path metadata (Lstat/EvalSymlinks), never file contents.
func CheckRefBoundary(realRoot, rawRef string) RefCheck {
	normalized, err := NormalizeSafeRef(rawRef)
	if err != nil {
		return RefCheck{Status: "invalid", Ref: rawRef, Reason: err.Error()}
	}
	candidate := filepath.Join(realRoot, filepath.FromSlash(normalized))
	if !IsWithinRoot(realRoot, candidate, false) {
		return RefCheck{Status: "invalid", Ref: normalized, Reason: "Path escapes project root."}
	}
	info, err := os.Lstat(candidate)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if !verifyNearestAncestor(realRoot, candidate) {
				return RefCheck{
					Status: "symlink_escape",
					Ref:    normalized,
					Reason: "Parent link escapes project root.",
				}
			}
			return RefCheck{Status: "missing", Ref: normalized, Reason: "Referenced path does not exist."}
		}
		return RefCheck{Status: "invalid", Ref: normalized, Reason: "Path could not be verified safely."}
	}
	realTarget, err := ResolveRealPath(candidate)
	if err != nil {
		return RefCheck{Status: "invalid", Ref: normalized, Reason: "Path could not be verified safely."}
	}
	if !IsWithinRoot(realRoot, realTarget, false) {
		return RefCheck{Status: "symlink_escape", Ref: normalized, Reason: "Link escapes project root."}
	}
	if relReal, relErr := filepath.Rel(realRoot, realTarget); relErr == nil {
		if IsSensitivePath(filepath.ToSlash(relReal)) {
			return RefCheck{Status: "invalid", Ref: normalized, Reason: "Link resolves to a sensitive or credential path."}
		}
	}
	return RefCheck{Status: "ok", Ref: normalized, IsDirectory: info.IsDir()}
}
