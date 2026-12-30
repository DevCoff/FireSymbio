// SPDX-License-Identifier: MPL-2.0
package main

import (
	"fmt"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/decisions"
	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/security"
)

func resolveOptionalID(positionals []string, usage string) (string, error) {
	if len(positionals) == 2 && positionals[1] != "" {
		return positionals[1], nil
	}
	if len(positionals) == 1 {
		return project.DetectProjectFromCwd()
	}
	return "", fmt.Errorf("%s", usage)
}

func resolveIDAndArg(positionals []string, usage string) (string, string, error) {
	if len(positionals) == 3 && positionals[1] != "" && positionals[2] != "" {
		return positionals[1], positionals[2], nil
	}
	if len(positionals) == 2 && positionals[1] != "" {
		id, err := project.DetectProjectFromCwd()
		if err != nil {
			return "", "", err
		}
		return id, positionals[1], nil
	}
	return "", "", fmt.Errorf("%s", usage)
}

func formatListText(rep decisions.ListReport) string {
	filterDesc := rep.Filter
	if rep.Tag != "" {
		filterDesc += ", tag=" + rep.Tag
	}
	header := fmt.Sprintf("FireSymbio list | %s (%d/%d; filter: %s)", rep.ID, rep.MatchedCount, rep.TotalCount, filterDesc)
	if len(rep.Decisions) == 0 {
		return fmt.Sprintf("%s\nNo decisions match filter (active: %d, superseded: %d).", header, rep.ActiveCount, rep.SupersededCount)
	}
	lines := []string{header}
	for _, d := range rep.Decisions {
		statusBadge := "[ACTIVE]"
		if d.Status == "superseded" {
			if d.SupersededBy != nil {
				statusBadge = fmt.Sprintf("[SUPERSEDED -> %s]", *d.SupersededBy)
			} else {
				statusBadge = "[SUPERSEDED]"
			}
		}
		meta := []string{}
		if d.Replaces != nil {
			meta = append(meta, "replaces "+*d.Replaces)
		}
		if len(d.Tags) > 0 {
			meta = append(meta, "tags: "+strings.Join(d.Tags, ","))
		}
		if len(d.Refs) > 0 {
			meta = append(meta, "refs: "+strings.Join(d.Refs, ", "))
		}
		suffix := ""
		if len(meta) > 0 {
			suffix = " | " + strings.Join(meta, " | ")
		}
		lines = append(lines, fmt.Sprintf("- %s %s %s%s", d.ID, statusBadge, security.SanitizeInlineText(d.Decision), suffix))
	}
	return strings.Join(lines, "\n")
}

func runList(p parsedArgs) (string, int, error) {
	if p.bools["all"] && p.bools["superseded"] {
		return "", 1, fmt.Errorf("Cannot combine --all and --superseded.")
	}
	id, err := resolveOptionalID(p.positionals, "Usage: firesymbio list [id] [--all|--superseded] [--tag <tag>] [--format text|json]")
	if err != nil {
		return "", 1, err
	}
	filter := "active"
	if p.bools["all"] {
		filter = "all"
	} else if p.bools["superseded"] {
		filter = "superseded"
	}
	rep, err := decisions.ListDecisions(id, decisions.ListOptions{Filter: filter, Tag: p.strings["tag"]})
	if err != nil {
		return "", 1, err
	}
	if p.strings["format"] == "json" {
		out, err := marshalPrettyJSON(rep)
		if err != nil {
			return "", 1, err
		}
		return out, 0, nil
	}
	return formatListText(rep), 0, nil
}

func formatShowText(rep decisions.ShowReport) string {
	d := rep.Decision
	tags := "none"
	if len(d.Tags) > 0 {
		tags = strings.Join(d.Tags, ", ")
	}
	refs := "none"
	if len(d.Refs) > 0 {
		refs = strings.Join(d.Refs, ", ")
	}
	lines := []string{
		fmt.Sprintf("FireSymbio show | %s | %s [%s]", rep.ID, d.ID, strings.ToUpper(d.Status)),
		"Decision: " + security.SanitizeInlineText(d.Decision),
		"Why: " + security.SanitizeInlineText(d.Why),
		"Status: " + d.Status,
		"Tags: " + tags,
		"Refs: " + refs,
		"Created: " + d.CreatedAt,
	}
	if len(rep.ReplacesChain) > 0 {
		lines = append(lines, "Replaces: "+strings.Join(rep.ReplacesChain, " -> "))
	}
	if len(rep.SupersededByChain) > 0 {
		lines = append(lines, "Superseded by: "+strings.Join(rep.SupersededByChain, " -> "))
	}
	return strings.Join(lines, "\n")
}

func runShow(p parsedArgs) (string, int, error) {
	id, decID, err := resolveIDAndArg(p.positionals, "Usage: firesymbio show [id] <DEC-ID> [--format text|json]")
	if err != nil {
		return "", 1, err
	}
	rep, err := decisions.ShowDecision(id, decID)
	if err != nil {
		return "", 1, err
	}
	if p.strings["format"] == "json" {
		out, err := marshalPrettyJSON(rep)
		if err != nil {
			return "", 1, err
		}
		return out, 0, nil
	}
	return formatShowText(rep), 0, nil
}
