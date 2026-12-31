// SPDX-License-Identifier: MPL-2.0
package selector

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// RenderedContext holds the final formatted string, delivery status, and budget metadata.
type RenderedContext struct {
	Text             string
	OmissionLine     string `json:"-"` // Exact suffix for localization after packing.
	Status           string
	Selected         []Candidate
	Omitted          []Candidate
	EffectiveCompact bool
	AdaptedCompact   bool
}

func sectionSeparator(compact bool, maxChars int) string {
	if compact && maxChars < 300 {
		return "\n"
	}
	return "\n\n"
}

func joinOutput(header string, blocks []string, footer string, compact bool, maxChars int) string {
	blockSep := "\n\n"
	if compact {
		blockSep = "\n"
	}
	body := strings.Join(blocks, blockSep)
	parts := []string{}
	for _, p := range []string{header, body, footer} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, sectionSeparator(compact, maxChars))
}

func tryFitBlock(header string, blocks []string, block string, restAfter []Candidate, maxChars int, compact bool) bool {
	nextBlocks := append(append([]string{}, blocks...), block)
	sepLen := utf8.RuneCountInString(sectionSeparator(compact, maxChars))
	baseAfter := utf8.RuneCountInString(joinOutput(header, nextBlocks, "", compact, maxChars))
	availAfter := maxChars - baseAfter - sepLen
	if availAfter < 0 {
		availAfter = 0
	}
	footerReserve := buildOmissionLine(restAfter, availAfter, false)
	trial := joinOutput(header, nextBlocks, footerReserve, compact, maxChars)
	return utf8.RuneCountInString(trial) <= maxChars
}

func packCandidates(header string, candidates []Candidate, maxChars int, compact, includeRefs bool) ([]Candidate, []string, []Candidate) {
	selected := []Candidate{}
	blocks := []string{}
	omitted := []Candidate{}
	for i, c := range candidates {
		block := formatDetailedBlock(c)
		if compact {
			block = formatCompactBlock(c, includeRefs)
		}
		if tryFitBlock(header, blocks, block, candidates[i+1:], maxChars, compact) {
			selected = append(selected, c)
			blocks = append(blocks, block)
		} else {
			omitted = append(omitted, candidates[i:]...)
			break
		}
	}
	return selected, blocks, omitted
}

func resolveDeliveryStatus(selectedCount, omittedCount int) string {
	if selectedCount == 0 && omittedCount > 0 {
		return "omitted_by_budget"
	}
	if omittedCount > 0 {
		return "partial"
	}
	return "complete"
}

func renderWithMode(res SelectionResult, maxChars int, compact bool) RenderedContext {
	header := buildHeader(res, maxChars, compact)
	selected, blocks, omitted := packCandidates(header, res.Candidates, maxChars, compact, true)
	// Priority: drop file references before omitting decisions under tight compact budgets.
	if compact && len(omitted) > 0 {
		s2, b2, o2 := packCandidates(header, res.Candidates, maxChars, true, false)
		if len(s2) > len(selected) {
			selected, blocks, omitted = s2, b2, o2
		}
	}
	sepLen := utf8.RuneCountInString(sectionSeparator(compact, maxChars))
	baseLen := utf8.RuneCountInString(joinOutput(header, blocks, "", compact, maxChars))
	avail := maxChars - baseLen - sepLen
	if avail < 0 {
		avail = 0
	}
	footer := buildOmissionLine(omitted, avail, len(selected) == 0 && len(omitted) > 0)
	text := joinOutput(header, blocks, footer, compact, maxChars)
	if utf8.RuneCountInString(text) > maxChars {
		footer = ""
		text = joinOutput(header, blocks, "", compact, maxChars)
	}
	return RenderedContext{
		Text:             text,
		OmissionLine:     footer,
		Status:           resolveDeliveryStatus(len(selected), len(omitted)),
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
		return RenderedContext{Text: truncateRunes(joinOutput(header, nil, note, compact, maxChars), maxChars), Status: "legacy_v1_only"}
	}
	if len(res.Candidates) == 0 {
		header := buildHeader(res, maxChars, compact)
		note := fmt.Sprintf("No matching active decisions (active: %d, superseded: %d).", res.ActiveCount, res.SupersededCount)
		return RenderedContext{Text: truncateRunes(joinOutput(header, nil, note, compact, maxChars), maxChars), Status: "no_match"}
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
