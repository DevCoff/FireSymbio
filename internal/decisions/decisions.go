// SPDX-License-Identifier: MPL-2.0
package decisions

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

const (
	MaxTagsPerDecision = 50
	MaxRefsPerDecision = 50
)

var (
	decIDRe    = regexp.MustCompile(`(?i)^DEC-(\d+)$`)
	nonAlnumRe = regexp.MustCompile(`[^a-z0-9-]+`)
)

// AddOptions holds optional fields for recording a decision.
type AddOptions struct {
	Why      string
	Tags     string
	Refs     []string
	Replaces string
}

// AddResult contains the saved decision and any currently missing references.
type AddResult struct {
	Entry       storage.Decision
	MissingRefs []string
}

// InitProject binds an ID to an explicit directory and stores read-only root clues.
func InitProject(id, folder string) (storage.ProjectRecord, error) {
	safeID, err := security.ValidateID(id)
	if err != nil {
		return storage.ProjectRecord{}, err
	}
	realRoot, err := project.ResolveProjectDir(folder)
	if err != nil {
		return storage.ProjectRecord{}, err
	}
	if err := storage.AssertStoreOutside(realRoot); err != nil {
		return storage.ProjectRecord{}, err
	}
	info, err := project.ScanRoot(realRoot)
	if err != nil {
		return storage.ProjectRecord{}, err
	}
	name := info.Nome
	if name == "" {
		name = safeID
	}
	rec := storage.ProjectRecord{
		Version:   2,
		ID:        safeID,
		Name:      name,
		RootPath:  realRoot,
		CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Signals:   info.Indicios,
		Guides:    info.Guias,
		Decisions: []storage.Decision{},
	}
	if err := storage.CreateProject(safeID, rec); err != nil {
		return storage.ProjectRecord{}, err
	}
	return rec, nil
}

func parseTags(raw string) ([]string, error) {
	tags := []string{}
	if strings.TrimSpace(raw) == "" {
		return tags, nil
	}
	seen := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		clean := strings.ToLower(security.SanitizeInlineText(part))
		if clean == "" {
			continue
		}
		if len(clean) > security.MaxRefLength {
			return nil, fmt.Errorf("Tag exceeds maximum allowed length.")
		}
		if _, ok := seen[clean]; !ok {
			seen[clean] = struct{}{}
			tags = append(tags, clean)
		}
	}
	if len(tags) > MaxTagsPerDecision {
		return nil, fmt.Errorf("Too many tags (max %d).", MaxTagsPerDecision)
	}
	return tags, nil
}

func validateRefs(realRoot string, rawRefs []string) ([]string, []string, error) {
	if len(rawRefs) > MaxRefsPerDecision {
		return nil, nil, fmt.Errorf("Too many references (max %d).", MaxRefsPerDecision)
	}
	refs := []string{}
	missing := []string{}
	seen := map[string]struct{}{}
	for _, raw := range rawRefs {
		clean, err := security.NormalizeSafeRef(raw)
		if err != nil {
			return nil, nil, err
		}
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		if realRoot != "" {
			chk := security.CheckRefBoundary(realRoot, clean)
			if chk.Status == "invalid" || chk.Status == "symlink_escape" {
				return nil, nil, fmt.Errorf("%s", chk.Reason)
			}
			if chk.Status == "missing" {
				missing = append(missing, clean)
			}
		}
		refs = append(refs, clean)
	}
	return refs, missing, nil
}

func findReplacement(list []storage.Decision, replaceID string) (*storage.Decision, error) {
	if strings.TrimSpace(replaceID) == "" {
		return nil, nil
	}
	targetKey := strings.ToUpper(strings.TrimSpace(replaceID))
	for i := range list {
		if strings.ToUpper(list[i].ID) == targetKey {
			if list[i].Status == "superseded" {
				by := ""
				if list[i].SupersededBy != nil {
					by = *list[i].SupersededBy
				}
				return nil, fmt.Errorf("Decision %s was already superseded by %s.", list[i].ID, by)
			}
			return &list[i], nil
		}
	}
	return nil, fmt.Errorf("Decision to replace not found in this project: %s", replaceID)
}

func nextDecisionID(list []storage.Decision) string {
	used := make(map[string]struct{}, len(list))
	maxNum := len(list)
	for _, d := range list {
		used[strings.ToUpper(d.ID)] = struct{}{}
		if m := decIDRe.FindStringSubmatch(d.ID); len(m) == 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > maxNum {
				maxNum = n
			}
		}
	}
	candidate := maxNum + 1
	for {
		id := fmt.Sprintf("DEC-%03d", candidate)
		if _, exists := used[id]; !exists {
			return id
		}
		candidate++
	}
}

func appendDecision(rec *storage.ProjectRecord, cleanText, cleanWhy string, tags []string, opts AddOptions) (AddResult, error) {
	realRoot, _ := project.ResolveProjectDir(rec.RootPath)
	target, err := findReplacement(rec.Decisions, opts.Replaces)
	if err != nil {
		return AddResult{}, err
	}
	refs, missing, err := validateRefs(realRoot, opts.Refs)
	if err != nil {
		return AddResult{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	newID := nextDecisionID(rec.Decisions)
	var replacesPtr *string
	if target != nil {
		target.Status = "superseded"
		idCopy := newID
		target.SupersededBy = &idCopy
		target.SupersededAt = now
		oldCopy := target.ID
		replacesPtr = &oldCopy
	}
	entry := storage.Decision{
		ID: newID, Decision: cleanText, Why: cleanWhy, Tags: tags, Refs: refs,
		Status: "active", Replaces: replacesPtr, SupersededBy: nil, CreatedAt: now,
	}
	rec.Decisions = append(rec.Decisions, entry)
	return AddResult{Entry: entry, MissingRefs: missing}, nil
}

// AddDecision atomically appends a validated decision and optionally supersedes an existing one.
func AddDecision(id, summary string, opts AddOptions) (AddResult, error) {
	cleanText := security.SanitizeInlineText(summary)
	cleanWhy := security.SanitizeInlineText(opts.Why)
	if cleanText == "" {
		return AddResult{}, fmt.Errorf("Decision summary is required.")
	}
	if cleanWhy == "" {
		return AddResult{}, fmt.Errorf("Reason is required (--why).")
	}
	if len(cleanText) > security.MaxTextLength || len(cleanWhy) > security.MaxTextLength {
		return AddResult{}, fmt.Errorf("Decision summary or reason exceeds maximum allowed length.")
	}
	tags, err := parseTags(opts.Tags)
	if err != nil {
		return AddResult{}, err
	}
	var out AddResult
	err = storage.UpdateProject(id, func(rec *storage.ProjectRecord) error {
		var mutErr error
		out, mutErr = appendDecision(rec, cleanText, cleanWhy, tags, opts)
		return mutErr
	})
	return out, err
}
