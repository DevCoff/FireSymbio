// SPDX-License-Identifier: MPL-2.0
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

type protocolFile struct {
	ProtocolVersion string `json:"protocolVersion"`
	Domains         map[string]struct {
		ID        string              `json:"id"`
		Aliases   map[string][]string `json:"aliases"`
		Decisions []struct {
			Summary  string `json:"summary"`
			Why      string `json:"why"`
			Tags     string `json:"tags"`
			Ref      string `json:"ref"`
			Replaces string `json:"replaces"`
		} `json:"decisions"`
	} `json:"domains"`
	Tasks []protocolTask `json:"tasks"`
}

type protocolTask struct {
	ID       string   `json:"id"`
	Split    string   `json:"split"`
	Domain   string   `json:"domain"`
	Category string   `json:"category"`
	Prompt   string   `json:"prompt"`
	Expected []string `json:"expected"`
}

type strategyMetrics struct {
	Strategy   string  `json:"strategy"`
	Split      string  `json:"split"`
	Budget     int     `json:"budget"`
	Tasks      int     `json:"tasks"`
	Exact      int     `json:"exact"`
	TP         int     `json:"tp"`
	FP         int     `json:"fp"`
	FN         int     `json:"fn"`
	Precision  float64 `json:"precision"`
	Recall     float64 `json:"recall"`
	F1         float64 `json:"f1"`
	AvgMicros  float64 `json:"avgMicros"`
	AllocBytes uint64  `json:"allocBytes"`
}

type comparisonReport struct {
	ProtocolVersion string            `json:"protocolVersion"`
	Dataset         string            `json:"dataset"`
	GoVersion       string            `json:"goVersion"`
	OSArch          string            `json:"osArch"`
	Note            string            `json:"note"`
	Results         []strategyMetrics `json:"results"`
}

func loadProtocolRecords(path string) (string, map[string]storage.ProjectRecord, []protocolTask, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", nil, nil, err
	}
	var pf protocolFile
	if err := json.Unmarshal(raw, &pf); err != nil {
		return "", nil, nil, err
	}
	projs := make(map[string]storage.ProjectRecord, len(pf.Domains))
	for k, d := range pf.Domains {
		rec := storage.ProjectRecord{Version: 2, ID: d.ID, Aliases: d.Aliases}
		for i, dec := range d.Decisions {
			id := fmt.Sprintf("DEC-%03d", i+1)
			var rep *string
			if dec.Replaces != "" {
				r := dec.Replaces
				rep = &r
				for j := range rec.Decisions {
					if rec.Decisions[j].ID == r {
						rec.Decisions[j].Status = "superseded"
						c := id
						rec.Decisions[j].SupersededBy = &c
					}
				}
			}
			refs := []string{}
			if dec.Ref != "" {
				refs = []string{dec.Ref}
			}
			rec.Decisions = append(rec.Decisions, storage.Decision{
				ID: id, Decision: dec.Summary, Why: dec.Why,
				Tags: strings.Split(dec.Tags, ","), Refs: refs, Status: "active", Replaces: rep,
			})
		}
		projs[k] = rec
	}
	return pf.ProtocolVersion, projs, pf.Tasks, nil
}

func packBudgetIDs(id, prompt string, cands []selector.Candidate, budget int) []string {
	if budget <= 0 {
		ids := make([]string, len(cands))
		for i, c := range cands {
			ids[i] = c.Decision.ID
		}
		return ids
	}
	res := selector.SelectionResult{ID: id, Task: prompt, ActiveCount: len(cands), Candidates: cands}
	rendered := selector.RenderContextResult(res, budget, false)
	ids := make([]string, len(rendered.Selected))
	for i, c := range rendered.Selected {
		ids[i] = c.Decision.ID
	}
	return ids
}

func scoreSetDiff(got, expected []string) (int, int, int) {
	expSet, gotSet := map[string]bool{}, map[string]bool{}
	for _, e := range expected {
		expSet[e] = true
	}
	for _, g := range got {
		gotSet[g] = true
	}
	tp, fp, fnCnt := 0, 0, 0
	for g := range gotSet {
		if expSet[g] {
			tp++
		} else {
			fp++
		}
	}
	for e := range expSet {
		if !gotSet[e] {
			fnCnt++
		}
	}
	return tp, fp, fnCnt
}

func measureStrategy(name, split string, budget int, fn func(storage.ProjectRecord, string) []selector.Candidate,
	projs map[string]storage.ProjectRecord, tasks []protocolTask) strategyMetrics {
	m := strategyMetrics{Strategy: name, Split: split, Budget: budget, Tasks: len(tasks), Precision: 1, Recall: 1}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	t0 := time.Now()
	for _, t := range tasks {
		rec := projs[t.Domain]
		got := packBudgetIDs(rec.ID, t.Prompt, fn(rec, t.Prompt), budget)
		tp, fp, fnCnt := scoreSetDiff(got, t.Expected)
		m.TP, m.FP, m.FN = m.TP+tp, m.FP+fp, m.FN+fnCnt
		if fp == 0 && fnCnt == 0 {
			m.Exact++
		}
	}
	elapsed := time.Since(t0)
	runtime.ReadMemStats(&after)
	if m.TP+m.FP > 0 {
		m.Precision = float64(m.TP) / float64(m.TP+m.FP)
	}
	if m.TP+m.FN > 0 {
		m.Recall = float64(m.TP) / float64(m.TP+m.FN)
	}
	if m.Precision+m.Recall > 0 {
		m.F1 = 2 * m.Precision * m.Recall / (m.Precision + m.Recall)
	}
	if len(tasks) > 0 {
		m.AvgMicros = float64(elapsed.Microseconds()) / float64(len(tasks))
	}
	m.AllocBytes = after.TotalAlloc - before.TotalAlloc
	return m
}

type taskSplit struct {
	name  string
	tasks []protocolTask
}

func partitionSplits(allTasks []protocolTask, includeBlind bool) []taskSplit {
	var pub, hold []protocolTask
	for _, t := range allTasks {
		if t.Split == "public" {
			pub = append(pub, t)
		} else {
			hold = append(hold, t)
		}
	}
	splits := []taskSplit{{name: "public", tasks: pub}}
	if includeBlind && len(hold) > 0 {
		splits = append(splits, taskSplit{name: "holdout", tasks: hold}, taskSplit{name: "all", tasks: allTasks})
	}
	return splits
}

func runComparison(protocolPath string, includeBlind bool, budgets []int) (comparisonReport, error) {
	ver, projs, allTasks, err := loadProtocolRecords(protocolPath)
	if err != nil {
		return comparisonReport{}, err
	}
	splits := partitionSplits(allTasks, includeBlind)
	strategies := []struct {
		name string
		fn   func(storage.ProjectRecord, string) []selector.Candidate
	}{
		{"A_Frozen436", evalStrategyA},
		{"B_LexicalProd", func(r storage.ProjectRecord, q string) []selector.Candidate {
			return selector.EvaluateRecord(r, "", q, true).Candidates
		}},
		{"C_BM25_Experimental", evalStrategyCBM25},
	}
	rep := comparisonReport{
		ProtocolVersion: ver, Dataset: "docs/evidence/independent-protocol.json",
		GoVersion: runtime.Version(), OSArch: runtime.GOOS + "/" + runtime.GOARCH,
		Note: "Reproducible A/B/C comparison on the authorized in-repo 24-task regression dataset. Budget 0 measures unbounded lexical retrieval separate from formatting. BM25 is strictly experimental and excluded from cmd/firesymbio.",
	}
	for _, budget := range budgets {
		for _, sp := range splits {
			for _, st := range strategies {
				rep.Results = append(rep.Results, measureStrategy(st.name, sp.name, budget, st.fn, projs, sp.tasks))
			}
		}
	}
	return rep, nil
}

func main() {
	proto := flag.String("protocol", "docs/evidence/independent-protocol.json", "path to authorized protocol JSON")
	includeBlind := flag.Bool("include-blind", true, "include holdout split")
	asJSON := flag.Bool("json", false, "output sanitized JSON report")
	flag.Parse()
	rep, err := runComparison(*proto, *includeBlind, []int{0, 260, 500, 1500})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ir_compare error: %v\n", err)
		os.Exit(1)
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
		return
	}
	fmt.Printf("%-8s %-8s %-20s %6s %4s %4s %4s %6s %6s %6s\n",
		"Budget", "Split", "Strategy", "Exact", "TP", "FP", "FN", "Prec", "Rec", "F1")
	for _, r := range rep.Results {
		bLabel := fmt.Sprintf("%d", r.Budget)
		if r.Budget == 0 {
			bLabel = "lexical"
		}
		fmt.Printf("%-8s %-8s %-20s %2d/%-3d %4d %4d %4d %6.3f %6.3f %6.3f\n",
			bLabel, r.Split, r.Strategy, r.Exact, r.Tasks, r.TP, r.FP, r.FN, r.Precision, r.Recall, r.F1)
	}
}
