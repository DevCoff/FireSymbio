// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// RenderedContext holds the final formatted string and budget packing metadata.
type RenderedContext struct {
	Text             string
	Selected         []Candidate
	Omitted          []Candidate
	EffectiveCompact bool
	AdaptedCompact   bool
}

func joinOutput(header string, blocks []string, footer string, compact bool) string {
	sep := "\n\n"
	if compact {
		sep = "\n"
	}
	body := strings.Join(blocks, sep)
	parts := []string{}
	for _, p := range []string{header, body, footer} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "\n\n")
}

func packCandidates(header string, candidates []Candidate, maxChars int, compact bool) ([]Candidate, []string, []Candidate) {
	selected := []Candidate{}
	blocks := []string{}
	omitted := []Candidate{}
	for i, c := range candidates {
		block := formatDetailedBlock(c)
		if compact {
			block = formatCompactBlock(c)
		}
		nextBlocks := append(append([]string{}, blocks...), block)
		restAfter := candidates[i+1:]
		baseAfter := utf8.RuneCountInString(joinOutput(header, nextBlocks, "", compact))
		availAfter := maxChars - baseAfter - 2
		if availAfter < 0 {
			availAfter = 0
		}
		footerReserve := buildOmissionLine(restAfter, availAfter)
		trial := joinOutput(header, nextBlocks, footerReserve, compact)
		if utf8.RuneCountInString(trial) <= maxChars {
			selected = append(selected, c)
			blocks = nextBlocks
		} else {
			omitted = append(omitted, candidates[i:]...)
			break
		}
	}
	return selected, blocks, omitted
}

func renderWithMode(res SelectionResult, maxChars int, compact bool) RenderedContext {
	header := buildHeader(res, maxChars, compact)
	selected, blocks, omitted := packCandidates(header, res.Candidates, maxChars, compact)
	baseLen := utf8.RuneCountInString(joinOutput(header, blocks, "", compact))
	avail := maxChars - baseLen - 2
	if avail < 0 {
		avail = 0
	}
	footer := buildOmissionLine(omitted, avail)
	text := joinOutput(header, blocks, footer, compact)
	if utf8.RuneCountInString(text) > maxChars {
		text = joinOutput(header, blocks, "", compact)
	}
	return RenderedContext{
		Text:             text,
		Selected:         selected,
		Omitted:          omitted,
		EffectiveCompact: compact,
	}
}

// RenderContextResult formats selected decisions with adaptive fallback to compact when needed.
func RenderContextResult(res SelectionResult, maxChars int, compact bool) RenderedContext {
	if res.LegacyV1Only {
		header := buildHeader(res, maxChars, compact)
		note := fmt.Sprintf("No approved decisions. Legacy v1 exists for %q and was not dumped (use \"contexto %s\").", res.ID, res.ID)
		return RenderedContext{Text: truncateRunes(joinOutput(header, nil, note, compact), maxChars)}
	}
	if len(res.Candidates) == 0 {
		header := buildHeader(res, maxChars, compact)
		note := fmt.Sprintf("No matching active decisions (active: %d, superseded: %d).", res.ActiveCount, res.SupersededCount)
		return RenderedContext{Text: truncateRunes(joinOutput(header, nil, note, compact), maxChars)}
	}
	if compact {
		return renderWithMode(res, maxChars, true)
	}
	detailed := renderWithMode(res, maxChars, false)
	if len(detailed.Omitted) == 0 {
		return detailed
	}
	fallback := renderWithMode(res, maxChars, true)
	if len(fallback.Selected) > len(detailed.Selected) || len(detailed.Selected) == 0 {
		fallback.AdaptedCompact = true
		return fallback
	}
	return detailed
}
