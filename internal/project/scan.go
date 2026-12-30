// SPDX-License-Identifier: MPL-2.0
package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type marker struct {
	file  string
	label string
}

var rootMarkers = []marker{
	{"package.json", "Node.js"},
	{"composer.json", "PHP"},
	{"pyproject.toml", "Python"},
	{"requirements.txt", "Python"},
	{"pom.xml", "Java/Maven"},
	{"build.gradle", "Gradle"},
	{"build.gradle.kts", "Gradle"},
	{"Cargo.toml", "Rust"},
	{"go.mod", "Go"},
	{"Dockerfile", "Docker"},
	{"ProjectSettings", "possível projeto Unity"},
}

var rootGuides = []string{
	"AGENTS.md", "README.md", "CONTRIBUTING.md", "CLAUDE.md", "GEMINI.md",
}

// RootInfo mirrors the legacy analisar JSON structure.
type RootInfo struct {
	Nome     string   `json:"nome"`
	Indicios []string `json:"indicios"`
	Guias    []string `json:"guias"`
}

// ResolveProjectDir verifies an explicit directory exists and returns its canonical path.
func ResolveProjectDir(folder string) (string, error) {
	if strings.TrimSpace(folder) == "" {
		return "", fmt.Errorf("Explicit project folder path is required.")
	}
	abs, err := filepath.Abs(folder)
	if err != nil {
		return "", fmt.Errorf("Project folder does not exist or is inaccessible: %s", folder)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("Project folder does not exist or is inaccessible: %s", folder)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("Project path is not a directory: %s", folder)
	}
	return filepath.EvalSymlinks(abs)
}

// ScanRoot inspects entry names at the folder root in read-only mode (never reads contents).
func ScanRoot(folder string) (RootInfo, error) {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return RootInfo{}, err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return RootInfo{}, err
	}
	names := make(map[string]struct{}, len(entries))
	hasCsproj := false
	for _, entry := range entries {
		name := entry.Name()
		names[name] = struct{}{}
		if strings.HasSuffix(name, ".csproj") {
			hasCsproj = true
		}
	}
	signals := collectSignals(names, hasCsproj)
	guides := collectGuides(names)
	return RootInfo{Nome: filepath.Base(abs), Indicios: signals, Guias: guides}, nil
}

func collectSignals(names map[string]struct{}, hasCsproj bool) []string {
	signals := []string{}
	seen := map[string]struct{}{}
	for _, m := range rootMarkers {
		if _, ok := names[m.file]; ok {
			if _, dup := seen[m.label]; !dup {
				seen[m.label] = struct{}{}
				signals = append(signals, m.label)
			}
		}
	}
	if hasCsproj {
		signals = append(signals, "C#")
	}
	return signals
}

func collectGuides(names map[string]struct{}) []string {
	guides := []string{}
	for _, g := range rootGuides {
		if _, ok := names[g]; ok {
			guides = append(guides, g)
		}
	}
	return guides
}
