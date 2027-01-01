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
	"github.com/DevCoff/FireSymbio/internal/project"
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
	SelectionMode    string   `json:"selectionMode,omitempty"`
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
	id, text, err := resolveIDAndArg(p.positionals, "Usage: firesymbio decide [id] \"<decision>\" --why \"<reason>\"")
	if err != nil {
		return "", 1, err
	}
	res, err := decisions.AddDecision(id, text, decisions.AddOptions{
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
	lines := []string{fmt.Sprintf(cat.DecideRecorded, res.Entry.ID, note, id)}
	if len(res.MissingRefs) > 0 {
		lines = append(lines, fmt.Sprintf(cat.DecideMissingRefs, strings.Join(res.MissingRefs, ", ")))
	}
	return strings.Join(lines, "\n"), 0, nil
}

func runContext(p parsedArgs, cat i18n.Catalog) (string, int, error) {
	id, task, err := resolveIDAndArg(p.positionals, "Usage: firesymbio context [id] \"<task>\" [--ids DEC-001,DEC-002 | --tag <tag>] [--max-chars 1500]")
	if err != nil {
		return "", 1, err
	}
	maxChars, err := selector.ParseMaxChars(p.strings["max-chars"], 1500)
	if err != nil {
		return "", 1, err
	}
	compact := p.bools["compact"]
	res, err := selectDecisions(p, id, task)
	if err != nil {
		return "", 1, err
	}
	rendered := selector.RenderContextResult(res, maxChars, compact)
	if p.strings["format"] == "json" {
		return formatContextJSON(res, rendered, maxChars, compact)
	}
	if cat.Language == i18n.LangPTBR {
		return contextTextPTBR(res, rendered, maxChars), 0, nil
	}
	return rendered.Text, 0, nil
}

func contextTextPTBR(res selector.SelectionResult, rendered selector.RenderedContext, maxChars int) string {
	if rendered.Status == "no_match" {
		return i18n.NoMatchPTBR(res.ID, res.Task, res.SelectionMode, res.ActiveCount, res.SupersededCount, maxChars)
	}
	if rendered.OmissionLine != "" {
		ids := make([]string, len(rendered.Omitted))
		for i, c := range rendered.Omitted {
			ids[i] = c.Decision.ID
		}
		prefix := strings.TrimSuffix(rendered.Text, rendered.OmissionLine)
		return i18n.BudgetTextPTBR(prefix, ids, len(rendered.Selected) == 0, maxChars)
	}
	return rendered.Text
}

func selectDecisions(p parsedArgs, id, task string) (selector.SelectionResult, error) {
	rawIDs, hasIDs := p.strings["ids"]
	rawTag, hasTag := p.strings["tag"]
	switch {
	case hasIDs && hasTag:
		return selector.SelectionResult{}, fmt.Errorf("Cannot combine --ids and --tag in the same %s command.", p.cmd)
	case hasIDs:
		return selector.SelectContextByIDs(id, task, rawIDs)
	case hasTag:
		return selector.SelectContextByTag(id, task, rawTag)
	default:
		return selector.SelectContext(id, task, !p.bools["no-aliases"])
	}
}

func runHandoff(p parsedArgs, cat i18n.Catalog) (string, int, error) {
	id, task, err := resolveIDAndArg(p.positionals, "Usage: firesymbio handoff [id] \"<task>\" [--pending \"<item>\"]")
	if err != nil {
		return "", 1, err
	}
	maxChars, err := selector.ParseMaxChars(p.strings["max-chars"], 1500)
	if err != nil {
		return "", 1, err
	}
	res, err := selectDecisions(p, id, task)
	if err != nil {
		return "", 1, err
	}
	if res.LegacyV1Only || res.ID != id {
		return "", 1, fmt.Errorf("Handoff requires a matching v2 project record.")
	}
	options := selector.HandoffOptions{Compact: p.bools["compact"], OmitPaths: p.bools["no-paths"]}
	out, err := selector.RenderHandoff(res, p.pending, maxChars, cat.Handoff, options)
	if err != nil {
		return "", 1, err
	}
	return out, 0, nil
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
		ID: res.ID, Task: res.Task, SelectionMode: res.SelectionMode, Status: rendered.Status, MaxChars: maxChars,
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
	var id, term, rawTargets string
	switch len(p.positionals) {
	case 4:
		id, term, rawTargets = p.positionals[1], p.positionals[2], p.positionals[3]
	case 3:
		detected, err := project.DetectProjectFromCwd()
		if err != nil {
			return "", 1, err
		}
		id, term, rawTargets = detected, p.positionals[1], p.positionals[2]
	default:
		return "", 1, fmt.Errorf("Usage: firesymbio alias [id] <term> \"<alias1,alias2>\"")
	}
	if id == "" || term == "" || rawTargets == "" {
		return "", 1, fmt.Errorf("Usage: firesymbio alias [id] <term> \"<alias1,alias2>\"")
	}
	savedTerm, targets, err := decisions.SetProjectAlias(id, term, rawTargets)
	if err != nil {
		return "", 1, err
	}
	return fmt.Sprintf(cat.AliasSaved, savedTerm, strings.Join(targets, ", "), id), 0, nil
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
	id, err := resolveOptionalID(p.positionals, "Usage: firesymbio check [id]")
	if err != nil {
		return "", 1, err
	}
	report, err := decisions.CheckProject(id)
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
