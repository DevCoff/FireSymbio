// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DevCoff/FireSymbio/internal/i18n"
	"github.com/DevCoff/FireSymbio/internal/security"
)

// Keep user data on indented lines so it also renders as literal text in Markdown.
func handoffText(raw string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, security.SanitizeInlineText(raw))
}

func handoffWarning(flags []string, labels i18n.HandoffLabels) string {
	if len(flags) == 0 {
		return ""
	}
	return " [" + labels.Warning + ": " + strings.Join(flags, ", ") + "]"
}

func handoffHeader(res SelectionResult, pending []string, labels i18n.HandoffLabels, compact bool) (string, error) {
	if _, err := security.ValidateID(res.ID); err != nil {
		return "", err
	}
	mode := res.SelectionMode
	if mode == "" {
		mode = "auto"
	}
	title := "FireSymbio handoff v1 | " + res.ID
	if compact {
		title = "FS | " + res.ID + " | " + mode
	}
	lines := []string{title, labels.Notice, ""}
	for i, raw := range append([]string{res.Task}, pending...) {
		label := labels.Pending
		if i == 0 {
			label = labels.Task
		}
		item := handoffText(raw)
		if strings.TrimSpace(item) == "" || len(item) > security.MaxTextLength {
			return "", fmt.Errorf("%s requires 1 to %d bytes of text.", label, security.MaxTextLength)
		}
		warn := handoffWarning(security.DetectSuspiciousText(item), labels)
		lines = append(lines, "    "+label+warn+": "+item)
	}
	if len(res.Candidates) == 0 {
		lines = append(lines, "    "+labels.NoMatch)
	} else if !compact {
		lines = append(lines, "    "+labels.Active+" ("+mode+")")
	}
	return strings.Join(lines, "\n"), nil
}

// HandoffOptions controls which fields consume the budget. Reference checks
// and warnings remain active for every format.
type HandoffOptions struct {
	Compact   bool
	OmitPaths bool
}

func handoffBlock(c Candidate, labels i18n.HandoffLabels, opts HandoffOptions) (string, error) {
	d := c.Decision
	if d.Status != "active" || !explicitDecIDRe.MatchString(d.ID) {
		return "", fmt.Errorf("Invalid active decision in handoff.")
	}
	lines := []string{
		"    - " + d.ID + handoffWarning(c.SuspiciousFlags, labels) + ": " + handoffText(d.Decision),
	}
	if !opts.Compact {
		lines = append(lines, "      "+labels.Why+": "+handoffText(d.Why))
	}
	unverified := 0
	for _, check := range c.RefChecks {
		if check.Status != "ok" {
			unverified++
		} else if !opts.Compact && !opts.OmitPaths {
			lines = append(lines, "      "+labels.Exists+": "+strconv.Quote(check.Ref))
		}
	}
	if unverified > 0 {
		lines = append(lines, fmt.Sprintf("      %s: %d", labels.Unverified, unverified))
	}
	return "\n" + strings.Join(lines, "\n"), nil
}

// RenderHandoff preserves the task and all pending items. Only complete decision
// blocks fit, in selection order. Compact output drops rationale and verified
// paths but retains every warning on the decisions it includes.
func RenderHandoff(res SelectionResult, pending []string, maxChars int, labels i18n.HandoffLabels, opts HandoffOptions) (string, error) {
	header, err := handoffHeader(res, pending, labels, opts.Compact)
	if err != nil {
		return "", err
	}
	var packet strings.Builder
	packet.WriteString(header)
	remaining := maxChars - utf8.RuneCountInString(header)
	for i, c := range res.Candidates {
		block, err := handoffBlock(c, labels, opts)
		if err != nil {
			return "", err
		}
		size := utf8.RuneCountInString(block)
		left := len(res.Candidates) - i
		reserve := 0
		if left > 1 {
			reserve = utf8.RuneCountInString(fmt.Sprintf("\n    %s: %d", labels.Omitted, left-1))
		}
		if size+reserve > remaining {
			note := fmt.Sprintf("\n    %s: %d", labels.Omitted, left)
			packet.WriteString(note)
			remaining -= utf8.RuneCountInString(note)
			break
		}
		packet.WriteString(block)
		remaining -= size
	}
	if remaining < 0 {
		return "", fmt.Errorf(labels.TooSmall, maxChars-remaining)
	}
	return packet.String(), nil
}
