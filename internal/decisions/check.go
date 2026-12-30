// SPDX-License-Identifier: MPL-2.0
package decisions

import (
	"fmt"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

// Finding describes a missing, invalid or escaping reference.
type Finding struct {
	DecisionID *string `json:"decisionId"`
	Ref        string  `json:"ref"`
	Status     string  `json:"status"`
	Reason     string  `json:"reason"`
}

// Advisory records heuristic suspicious-text flags without claiming absolute protection.
type Advisory struct {
	DecisionID string   `json:"decisionId"`
	Flags      []string `json:"flags"`
}

// CheckReport is the structured output of check (exit 0 = ok, exit 2 = findings).
type CheckReport struct {
	ID              string     `json:"id"`
	RootPath        string     `json:"rootPath"`
	RootOK          bool       `json:"rootOk"`
	ActiveCount     int        `json:"activeCount"`
	SupersededCount int        `json:"supersededCount"`
	Findings        []Finding  `json:"findings"`
	Advisories      []Advisory `json:"advisories"`
	ExitCode        int        `json:"exitCode"`
	Note            string     `json:"note"`
}

// InspectDecisionRefs checks each reference path metadata-only against realRoot.
func InspectDecisionRefs(realRoot string, dec storage.Decision) []security.RefCheck {
	results := make([]security.RefCheck, 0, len(dec.Refs))
	for _, ref := range dec.Refs {
		if realRoot == "" {
			results = append(results, security.RefCheck{
				Status: "missing", Ref: ref, Reason: "Project root is missing.",
			})
			continue
		}
		results = append(results, security.CheckRefBoundary(realRoot, ref))
	}
	return results
}

func inspectActiveDecisions(realRoot string, list []storage.Decision) (int, []Finding, []Advisory) {
	findings := []Finding{}
	advisories := []Advisory{}
	activeCount := 0
	for _, dec := range list {
		if dec.Status != "active" {
			continue
		}
		activeCount++
		for _, r := range InspectDecisionRefs(realRoot, dec) {
			if r.Status != "ok" {
				decID := dec.ID
				findings = append(findings, Finding{
					DecisionID: &decID, Ref: r.Ref, Status: r.Status, Reason: r.Reason,
				})
			}
		}
		if flags := security.DetectSuspiciousText(dec.Decision + " " + dec.Why); len(flags) > 0 {
			advisories = append(advisories, Advisory{DecisionID: dec.ID, Flags: flags})
		}
	}
	return activeCount, findings, advisories
}

// CheckProject verifies project root and active decision references without modifying files.
func CheckProject(id string) (CheckReport, error) {
	rec, err := storage.ReadProject(id)
	if err != nil {
		return CheckReport{}, err
	}
	realRoot, rootErr := project.ResolveProjectDir(rec.RootPath)
	rootOK := rootErr == nil
	findings := []Finding{}
	if !rootOK {
		findings = append(findings, Finding{
			DecisionID: nil, Ref: rec.RootPath, Status: "root_missing",
			Reason: "Project root directory is missing.",
		})
	}
	activeCount, decFindings, advisories := inspectActiveDecisions(realRoot, rec.Decisions)
	findings = append(findings, decFindings...)
	exitCode := 0
	if len(findings) > 0 {
		exitCode = 2
	}
	return CheckReport{
		ID: rec.ID, RootPath: rec.RootPath, RootOK: rootOK,
		ActiveCount: activeCount, SupersededCount: len(rec.Decisions) - activeCount,
		Findings: findings, Advisories: advisories, ExitCode: exitCode,
		Note: "An existing file does not prove the decision is still technically valid.",
	}, nil
}

// FormatCheckReport renders human-readable text matching the Node.js prototype.
func FormatCheckReport(report CheckReport) string {
	lines := []string{
		fmt.Sprintf("FireSymbio check | %s (%s)", report.ID, report.RootPath),
		fmt.Sprintf("Active decisions: %d | Superseded: %d", report.ActiveCount, report.SupersededCount),
	}
	if len(report.Findings) == 0 {
		lines = append(lines, "Status: OK (no missing or invalid references detected).")
	} else {
		lines = append(lines, fmt.Sprintf("Status: ISSUES FOUND (%d)", len(report.Findings)))
		for _, f := range report.Findings {
			prefix := "[ROOT]"
			if f.DecisionID != nil {
				prefix = "[" + *f.DecisionID + "]"
			}
			lines = append(lines, fmt.Sprintf("- %s %s: %s — %s", prefix, f.Status, f.Ref, f.Reason))
		}
	}
	for _, a := range report.Advisories {
		lines = append(lines, fmt.Sprintf(
			"- [%s] warning: suspicious instruction-like text (%s)",
			a.DecisionID, strings.Join(a.Flags, ", "),
		))
	}
	lines = append(lines, "Note: "+report.Note)
	return strings.Join(lines, "\n")
}
