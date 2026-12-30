// SPDX-License-Identifier: MPL-2.0
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/DevCoff/FireSymbio/internal/decisions"
	"github.com/DevCoff/FireSymbio/internal/i18n"
	"github.com/DevCoff/FireSymbio/internal/selector"
)

func marshalPrettyJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

type contextJSONOutput struct {
	ID               string   `json:"id"`
	Task             string   `json:"task"`
	Status           string   `json:"status"`
	MaxChars         int      `json:"maxChars"`
	Compact          bool     `json:"compact"`
	RequestedCompact bool     `json:"requestedCompact"`
	AdaptedCompact   bool     `json:"adaptedCompact"`
	LegacyV1Only     bool     `json:"legacyV1Only"`
	SelectedIDs      []string `json:"selectedIds"`
	OmittedIDs       []string `json:"omittedIds"`
	BrokenRefIDs     []string `json:"brokenRefIds"`
	CharCount        int      `json:"charCount"`
	Output           string   `json:"output"`
}

func runInit(p parsedArgs, cat i18n.Catalog) (string, int, error) {
	if len(p.positionals) != 3 || p.positionals[1] == "" || p.positionals[2] == "" {
		return "", 1, fmt.Errorf("Usage: firesymbio init <id> <dir>")
	}
	rec, err := decisions.InitProject(p.positionals[1], p.positionals[2])
	if err != nil {
		return "", 1, err
	}
	signals := cat.None
	if len(rec.Signals) > 0 {
		signals = strings.Join(rec.Signals, ", ")
	}
	guides := cat.None
	if len(rec.Guides) > 0 {
		guides = strings.Join(rec.Guides, ", ")
	}
	out := fmt.Sprintf(cat.InitSaved+"\n"+cat.InitSignals, rec.ID, rec.RootPath, signals, guides)
	return out, 0, nil
}

func runDecide(p parsedArgs, cat i18n.Catalog) (string, int, error) {
	if len(p.positionals) != 3 || p.positionals[1] == "" || p.positionals[2] == "" {
		return "", 1, fmt.Errorf("Usage: firesymbio decide <id> \"<decision>\" --why \"<reason>\"")
	}
	res, err := decisions.AddDecision(p.positionals[1], p.positionals[2], decisions.AddOptions{
		Why:      p.strings["why"],
		Tags:     p.strings["tags"],
		Refs:     p.refs,
		Replaces: p.strings["replaces"],
	})
	if err != nil {
		return "", 1, err
	}
	note := ""
	if res.Entry.Replaces != nil {
		note = fmt.Sprintf(cat.DecideReplaces, *res.Entry.Replaces)
	}
	lines := []string{fmt.Sprintf(cat.DecideRecorded, res.Entry.ID, note, p.positionals[1])}
	if len(res.MissingRefs) > 0 {
		lines = append(lines, fmt.Sprintf(cat.DecideMissingRefs, strings.Join(res.MissingRefs, ", ")))
	}
	return strings.Join(lines, "\n"), 0, nil
}

func runContext(p parsedArgs) (string, int, error) {
	if len(p.positionals) != 3 || p.positionals[1] == "" || p.positionals[2] == "" {
		return "", 1, fmt.Errorf("Usage: firesymbio context <id> \"<task>\" [--max-chars 1500]")
	}
	maxChars, err := selector.ParseMaxChars(p.strings["max-chars"], 1500)
	if err != nil {
		return "", 1, err
	}
	compact := p.bools["compact"]
	useAliases := !p.bools["no-aliases"]
	res, err := selector.SelectContext(p.positionals[1], p.positionals[2], useAliases)
	if err != nil {
		return "", 1, err
	}
	rendered := selector.RenderContextResult(res, maxChars, compact)
	if p.strings["format"] == "json" {
		return formatContextJSON(res, rendered, maxChars, compact)
	}
	return rendered.Text, 0, nil
}

func formatContextJSON(res selector.SelectionResult, rendered selector.RenderedContext, maxChars int, compact bool) (string, int, error) {
	selectedIDs := make([]string, 0, len(rendered.Selected))
	brokenIDs := []string{}
	for _, c := range rendered.Selected {
		selectedIDs = append(selectedIDs, c.Decision.ID)
		if len(c.BrokenRefs) > 0 {
			brokenIDs = append(brokenIDs, c.Decision.ID)
		}
	}
	omittedIDs := make([]string, 0, len(rendered.Omitted))
	for _, c := range rendered.Omitted {
		omittedIDs = append(omittedIDs, c.Decision.ID)
	}
	payload := contextJSONOutput{
		ID: res.ID, Task: res.Task, Status: rendered.Status, MaxChars: maxChars,
		Compact: rendered.EffectiveCompact, RequestedCompact: compact, AdaptedCompact: rendered.AdaptedCompact,
		LegacyV1Only: res.LegacyV1Only, SelectedIDs: selectedIDs, OmittedIDs: omittedIDs,
		BrokenRefIDs: brokenIDs, CharCount: utf8.RuneCountInString(rendered.Text), Output: rendered.Text,
	}
	out, err := marshalPrettyJSON(payload)
	if err != nil {
		return "", 1, err
	}
	return out, 0, nil
}

func runAlias(p parsedArgs, cat i18n.Catalog) (string, int, error) {
	if len(p.positionals) != 4 || p.positionals[1] == "" || p.positionals[2] == "" || p.positionals[3] == "" {
		return "", 1, fmt.Errorf("Usage: firesymbio alias <id> <term> \"<alias1,alias2>\"")
	}
	term, targets, err := decisions.SetProjectAlias(p.positionals[1], p.positionals[2], p.positionals[3])
	if err != nil {
		return "", 1, err
	}
	return fmt.Sprintf(cat.AliasSaved, term, strings.Join(targets, ", "), p.positionals[1]), 0, nil
}

func formatLocalizedCheck(report decisions.CheckReport, cat i18n.Catalog) string {
	lines := []string{
		fmt.Sprintf("FireSymbio check | %s (%s)", report.ID, report.RootPath),
		fmt.Sprintf(cat.CheckCounts, report.ActiveCount, report.SupersededCount),
	}
	if len(report.Findings) == 0 {
		lines = append(lines, cat.CheckOK)
	} else {
		lines = append(lines, fmt.Sprintf(cat.CheckIssues, len(report.Findings)))
		for _, f := range report.Findings {
			prefix := "[ROOT]"
			if f.DecisionID != nil {
				prefix = "[" + *f.DecisionID + "]"
			}
			lines = append(lines, fmt.Sprintf("- %s %s: %s — %s", prefix, f.Status, f.Ref, f.Reason))
		}
	}
	for _, a := range report.Advisories {
		lines = append(lines, fmt.Sprintf("- [%s] warning: suspicious instruction-like text (%s)",
			a.DecisionID, strings.Join(a.Flags, ", ")))
	}
	lines = append(lines, cat.CheckNote)
	return strings.Join(lines, "\n")
}

func runCheck(p parsedArgs, cat i18n.Catalog) (string, int, error) {
	if len(p.positionals) != 2 || p.positionals[1] == "" {
		return "", 1, fmt.Errorf("Usage: firesymbio check <id>")
	}
	report, err := decisions.CheckProject(p.positionals[1])
	if err != nil {
		return "", 1, err
	}
	if p.strings["format"] == "json" {
		out, err := marshalPrettyJSON(report)
		if err != nil {
			return "", 1, err
		}
		return out, report.ExitCode, nil
	}
	return formatLocalizedCheck(report, cat), report.ExitCode, nil
}
