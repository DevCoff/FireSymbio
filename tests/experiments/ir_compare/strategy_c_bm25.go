// SPDX-License-Identifier: MPL-2.0
package main

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/DevCoff/FireSymbio/internal/security"
	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

// Strategy C parameters: Experimental stdlib-only field-weighted Okapi BM25.
// Preserved strictly for experimentation; never linked into cmd/firesymbio.
const (
	bm25K1               = 1.2
	bm25B                = 0.75
	bm25TagWeight        = 2.5
	bm25SummaryWeight    = 1.5
	bm25RefWeight        = 1.0
	bm25WhyWeight        = 0.7
	bm25OldTagWeight     = 0.8
	bm25OldSummaryWeight = 0.5
	bm25AliasQueryWeight = 0.75
	bm25MinCutoff        = 1.0
	bm25RelCutTrigger    = 3.0
	bm25RelCutRatio      = 0.30
)

type bm25Doc struct {
	dec    storage.Decision
	tf     map[string]float64
	length float64
}

func tokenizeFreqList(text string) []string {
	valid := selector.Tokenize(text)
	folded := security.FoldText(text)
	parts := strings.FieldsFunc(folded, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		st := selector.StemToken(p)
		if _, ok := valid[st]; ok {
			out = append(out, st)
		}
	}
	return out
}

func supersededChainsForBM25(list []storage.Decision) map[string][]storage.Decision {
	byID := make(map[string]storage.Decision, len(list))
	for _, d := range list {
		byID[strings.ToUpper(d.ID)] = d
	}
	chains := map[string][]storage.Decision{}
	for _, d := range list {
		if d.Status != "superseded" || d.SupersededBy == nil {
			continue
		}
		cur := *d.SupersededBy
		seen := map[string]bool{strings.ToUpper(d.ID): true}
		for cur != "" && !seen[strings.ToUpper(cur)] {
			seen[strings.ToUpper(cur)] = true
			next, ok := byID[strings.ToUpper(cur)]
			if !ok {
				break
			}
			if next.Status == "active" {
				chains[next.ID] = append(chains[next.ID], d)
				break
			}
			if next.SupersededBy == nil {
				break
			}
			cur = *next.SupersededBy
		}
	}
	return chains
}

func buildBM25Index(rec storage.ProjectRecord) ([]bm25Doc, map[string]int, float64) {
	chains := supersededChainsForBM25(rec.Decisions)
	active := []bm25Doc{}
	df := map[string]int{}
	totalLen := 0.0
	for _, d := range rec.Decisions {
		if d.Status != "active" {
			continue
		}
		tf := map[string]float64{}
		addField := func(text string, w float64) {
			for _, tok := range tokenizeFreqList(text) {
				tf[tok] += w
			}
		}
		addField(strings.Join(d.Tags, " "), bm25TagWeight)
		addField(d.Decision, bm25SummaryWeight)
		addField(selector.RefBasenames(d.Refs), bm25RefWeight)
		addField(d.Why, bm25WhyWeight)
		for _, old := range chains[d.ID] {
			addField(strings.Join(old.Tags, " "), bm25OldTagWeight)
			addField(old.Decision, bm25OldSummaryWeight)
		}
		docLen := 0.0
		for tok, v := range tf {
			df[tok]++
			docLen += v
		}
		totalLen += docLen
		active = append(active, bm25Doc{dec: d, tf: tf, length: docLen})
	}
	avgLen := 1.0
	if len(active) > 0 && totalLen > 0 {
		avgLen = totalLen / float64(len(active))
	}
	return active, df, avgLen
}

func scoreBM25Doc(dv bm25Doc, df map[string]int, nDocs, avgLen float64, taskTokens map[string]struct{}, aliasTokens map[string]string) float64 {
	s := 0.0
	addTerm := func(tok string, qWeight float64) {
		f := dv.tf[tok]
		if f == 0 {
			return
		}
		idf := math.Log((nDocs-float64(df[tok])+0.5)/(float64(df[tok])+0.5) + 1.0)
		num := f * (bm25K1 + 1.0)
		den := f + bm25K1*(1.0-bm25B+bm25B*(dv.length/avgLen))
		s += qWeight * idf * (num / den)
	}
	for tok := range taskTokens {
		addTerm(tok, 1.0)
	}
	for at := range aliasTokens {
		addTerm(at, bm25AliasQueryWeight)
	}
	return s
}

func evalStrategyCBM25(rec storage.ProjectRecord, prompt string) []selector.Candidate {
	taskTokens := selector.Tokenize(prompt)
	aliasTokens := selector.ExpandWithAliases(taskTokens, rec.Aliases)
	active, df, avgLen := buildBM25Index(rec)
	if len(active) == 0 {
		return nil
	}
	type scoredDoc struct {
		dec   storage.Decision
		score float64
	}
	var scored []scoredDoc
	maxScore := 0.0
	nDocs := float64(len(active))
	for _, dv := range active {
		if s := scoreBM25Doc(dv, df, nDocs, avgLen, taskTokens, aliasTokens); s > 0 {
			if s > maxScore {
				maxScore = s
			}
			scored = append(scored, scoredDoc{dec: dv.dec, score: s})
		}
	}
	cut := bm25MinCutoff
	if maxScore >= bm25RelCutTrigger && bm25RelCutRatio*maxScore > cut {
		cut = bm25RelCutRatio * maxScore
	}
	var cands []selector.Candidate
	for _, sc := range scored {
		if sc.score >= cut {
			cands = append(cands, selector.Candidate{Decision: sc.dec, Score: int(math.Round(sc.score * 100))})
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].Score != cands[j].Score {
			return cands[i].Score > cands[j].Score
		}
		return cands[i].Decision.ID < cands[j].Decision.ID
	})
	return cands
}
