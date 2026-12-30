// SPDX-License-Identifier: MPL-2.0
package security

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	MaxRefLength  = 256
	MaxTextLength = 4096
)

var (
	idPattern        = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	reservedWin      = regexp.MustCompile(`^(con|prn|aux|nul|com[0-9]|lpt[0-9])$`)
	driveOrSchemeRe  = regexp.MustCompile(`^(?:[a-zA-Z]:|[/\\]|(?i)file:)`)
	secretNameRe     = regexp.MustCompile(`(?i)^(credentials?|secrets?|tokens?|passwords?|passwd|apikeys?|api[-_.]keys?)\b`)
	secretDataRe     = regexp.MustCompile(`(?i)(secret|credential|password|apikey).*\.(json|ya?ml|toml|ini|conf|cfg|txt|xml|properties)$`)
	serviceAccountRe = regexp.MustCompile(`(?i)^service[-_.]?account.*\.json$`)
)

var blockedSegments = map[string]struct{}{
	".env": {}, ".envrc": {}, ".ssh": {}, ".aws": {}, ".gnupg": {}, ".npmrc": {},
	".pypirc": {}, ".netrc": {}, ".git-credentials": {}, ".htpasswd": {},
	"id_rsa": {}, "id_ed25519": {}, "id_dsa": {}, "id_ecdsa": {}, "known_hosts": {},
}

var blockedExts = []string{
	".env", ".envrc", ".pem", ".key", ".p12", ".pfx", ".jks",
	".kdbx", ".ppk", ".keystore", ".der", ".secret", ".secrets",
}

// ValidateID enforces simple lowercase identifiers safe across filesystems.
func ValidateID(id string) (string, error) {
	if !idPattern.MatchString(id) || reservedWin.MatchString(id) {
		return "", fmt.Errorf("Use a simple lowercase ID (e.g. loja-1).")
	}
	return id, nil
}

// IsSensitivePath blocks secret files, keys and credential locations by name.
func IsSensitivePath(relPosixPath string) bool {
	segments := strings.Split(strings.ToLower(relPosixPath), "/")
	for _, seg := range segments {
		if _, blocked := blockedSegments[seg]; blocked {
			return true
		}
		if strings.HasPrefix(seg, ".env.") || strings.HasSuffix(seg, ".env") ||
			strings.HasPrefix(seg, ".envrc.") || strings.HasSuffix(seg, ".envrc") {
			return true
		}
	}
	base := segments[len(segments)-1]
	for _, ext := range blockedExts {
		if strings.HasSuffix(base, ext) {
			return true
		}
	}
	return secretNameRe.MatchString(base) ||
		secretDataRe.MatchString(base) ||
		serviceAccountRe.MatchString(base)
}

func hasControlChar(s string) bool {
	for _, r := range s {
		if r <= 0x1F || r == 0x7F {
			return true
		}
	}
	return false
}

// NormalizeSafeRef validates and normalizes a relative POSIX-style reference path.
func NormalizeSafeRef(rawRef string) (string, error) {
	trimmed := strings.TrimSpace(rawRef)
	if trimmed == "" || len(trimmed) > MaxRefLength || hasControlChar(trimmed) {
		return "", fmt.Errorf("Reference contains empty, oversized or control characters.")
	}
	if driveOrSchemeRe.MatchString(trimmed) || filepath.IsAbs(trimmed) {
		return "", fmt.Errorf("Absolute paths are not allowed in references: %s", trimmed)
	}
	posix := strings.ReplaceAll(trimmed, `\`, "/")
	for strings.HasPrefix(posix, "./") {
		posix = strings.TrimPrefix(posix, "./")
	}
	for strings.Contains(posix, "//") {
		posix = strings.ReplaceAll(posix, "//", "/")
	}
	clean := strings.TrimSuffix(posix, "/")
	if clean == "" {
		return "", fmt.Errorf("Path traversal is not allowed in references: %s", trimmed)
	}
	for _, seg := range strings.Split(clean, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", fmt.Errorf("Path traversal is not allowed in references: %s", trimmed)
		}
	}
	if IsSensitivePath(clean) {
		return "", fmt.Errorf("Sensitive or credential paths are blocked: %s", trimmed)
	}
	return clean, nil
}
