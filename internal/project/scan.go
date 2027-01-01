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
	return scan(folder, false)
}

// ScanProject uses metadata for v2 registrations. Legacy commands keep exact root names.
func ScanProject(folder string) (RootInfo, error) {
	return scan(folder, true)
}

func scan(folder string, registration bool) (RootInfo, error) {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return RootInfo{}, err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return RootInfo{}, err
	}
	names := make(map[string]struct{}, len(entries))
	hasCsproj, hasPHP, publicDir := false, false, false
	guideNames := make(map[string]string)
	for _, entry := range entries {
		name := entry.Name()
		if registration {
			if name == "public" && entry.IsDir() {
				publicDir = true
			}
			if !entry.Type().IsRegular() && !(name == "ProjectSettings" && entry.IsDir()) {
				continue
			}
			if strings.EqualFold(filepath.Ext(name), ".php") {
				hasPHP = true
			}
			// ReadDir is sorted. Prefer an exact spelling over the first variant.
			key := strings.ToLower(name)
			if _, exists := guideNames[key]; !exists {
				guideNames[key] = name
			}
		}
		names[name] = struct{}{}
		if strings.HasSuffix(name, ".csproj") {
			hasCsproj = true
		}
	}
	if !hasPHP && publicDir {
		hasPHP = publicIndex(abs)
	}
	signals := collectSignals(names, hasCsproj, hasPHP)
	guides := collectGuides(names, guideNames)
	return RootInfo{Nome: filepath.Base(abs), Indicios: signals, Guias: guides}, nil
}

// Probe one conventional entry point without listing nested directories or opening files.
func publicIndex(folder string) bool {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return false
	}
	defer root.Close()
	info, err := root.Lstat("public/index.php")
	return err == nil && info.Mode().IsRegular()
}

func collectSignals(names map[string]struct{}, hasCsproj, hasPHP bool) []string {
	signals := []string{}
	seen := map[string]struct{}{}
	for _, m := range rootMarkers {
		if _, ok := names[m.file]; ok || (hasPHP && m.label == "PHP") {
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

func collectGuides(names map[string]struct{}, variants map[string]string) []string {
	guides := []string{}
	for _, g := range rootGuides {
		if _, ok := names[g]; ok {
			guides = append(guides, g)
		} else if actual, ok := variants[strings.ToLower(g)]; ok {
			guides = append(guides, actual)
		}
	}
	return guides
}
