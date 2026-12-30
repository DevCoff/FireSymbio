// SPDX-License-Identifier: MPL-2.0
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

const budgetPerTask = -1

type strategyMetrics struct {
	Strategy   string  `json:"strategy"`
	Split      string  `json:"split"`
	BudgetMode string  `json:"budgetMode"`
	Budget     int     `json:"budget"`
	Tasks      int     `json:"tasks"`
	Exact      int     `json:"exact"`
	TP         int     `json:"tp"`
	FP         int     `json:"fp"`
	FN         int     `json:"fn"`
	Omissions  int     `json:"omissions"`
	Precision  float64 `json:"precision"`
	Recall     float64 `json:"recall"`
	F1         float64 `json:"f1"`
	AvgMicros  float64 `json:"avgMicros"`
	AllocBytes uint64  `json:"allocBytes"`
}

type comparisonReport struct {
	ProtocolVersion string            `json:"protocolVersion"`
	ProtocolSHA256  string            `json:"protocolSha256"`
	Dataset         string            `json:"dataset"`
	Commit          string            `json:"commit"`
	GoVersion       string            `json:"goVersion"`
	OSArch          string            `json:"osArch"`
	Parameters      map[string]string `json:"parameters"`
	Note            string            `json:"note"`
	Results         []strategyMetrics `json:"results"`
}

type taskSplit struct {
	name  string
	tasks []protocolTask
}

func packBudgetIDs(id, prompt string, cands []selector.Candidate, budget int) ([]string, int) {
	if budget <= 0 {
		ids := make([]string, len(cands))
		for i, c := range cands {
			ids[i] = c.Decision.ID
		}
		return ids, 0
	}
	res := selector.SelectionResult{ID: id, Task: prompt, ActiveCount: len(cands), Candidates: cands}
	rendered := selector.RenderContextResult(res, budget, false)
	ids := make([]string, len(rendered.Selected))
	for i, c := range rendered.Selected {
		ids[i] = c.Decision.ID
	}
	return ids, len(rendered.Omitted)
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

func resolveTaskBudget(modeBudget, taskBudget int) int {
	if modeBudget == budgetPerTask {
		if taskBudget >= selector.MinMaxChars {
			return taskBudget
		}
		return 1500
	}
	return modeBudget
}

func budgetModeLabel(budget int) string {
	if budget == 0 {
		return "lexical"
	}
	if budget == budgetPerTask {
		return "per_task"
	}
	return fmt.Sprintf("fixed_%d", budget)
}

func measureStrategy(name, split string, modeBudget int, fn func(storage.ProjectRecord, string) []selector.Candidate,
	projs map[string]storage.ProjectRecord, tasks []protocolTask) strategyMetrics {
	m := strategyMetrics{
		Strategy: name, Split: split, BudgetMode: budgetModeLabel(modeBudget),
		Budget: modeBudget, Tasks: len(tasks), Precision: 1, Recall: 1,
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	t0 := time.Now()
	for _, t := range tasks {
		rec := projs[t.Domain]
		got, omit := packBudgetIDs(rec.ID, t.Prompt, fn(rec, t.Prompt), resolveTaskBudget(modeBudget, t.MaxChars))
		tp, fp, fnCnt := scoreSetDiff(got, t.Expected)
		m.TP, m.FP, m.FN, m.Omissions = m.TP+tp, m.FP+fp, m.FN+fnCnt, m.Omissions+omit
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
	loaded, err := loadProtocolRecords(protocolPath)
	if err != nil {
		return comparisonReport{}, err
	}
	splits := partitionSplits(loaded.Tasks, includeBlind)
	strategies := []struct {
		name string
		fn   func(storage.ProjectRecord, string) []selector.Candidate
	}{
		{"A_Frozen436", evalStrategyA},
		{"B_Frozen01F", evalStrategyB01F},
		{"C_BM25_Experimental", evalStrategyCBM25},
		{"D_CurrentProd", func(r storage.ProjectRecord, q string) []selector.Candidate {
			return selector.EvaluateRecord(r, "", q, true).Candidates
		}},
	}
	rep := comparisonReport{
		ProtocolVersion: loaded.Version, ProtocolSHA256: loaded.SHA256, Dataset: loaded.Dataset,
		Commit: detectGitCommit(), GoVersion: runtime.Version(), OSArch: runtime.GOOS + "/" + runtime.GOARCH,
		Parameters: strategyParameters(),
		Note:       "Reproducible A/B/C/D comparison. Historical A/B and experimental C live exclusively in tests/experiments/ir_compare and are never linked into cmd/firesymbio. D_CurrentProd calls production internal/selector.",
	}
	for _, budget := range budgets {
		for _, sp := range splits {
			for _, st := range strategies {
				rep.Results = append(rep.Results, measureStrategy(st.name, sp.name, budget, st.fn, loaded.Projs, sp.tasks))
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
	rep, err := runComparison(*proto, *includeBlind, []int{0, budgetPerTask, 260, 500, 1500})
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
	fmt.Printf("Protocol: %s (sha256: %s) | Commit: %s\n", rep.Dataset, rep.ProtocolSHA256[:12], rep.Commit)
	fmt.Printf("%-10s %-8s %-20s %6s %4s %4s %4s %4s %6s %6s %6s\n",
		"Budget", "Split", "Strategy", "Exact", "TP", "FP", "FN", "Omit", "Prec", "Rec", "F1")
	for _, r := range rep.Results {
		fmt.Printf("%-10s %-8s %-20s %2d/%-3d %4d %4d %4d %4d %6.3f %6.3f %6.3f\n",
			r.BudgetMode, r.Split, r.Strategy, r.Exact, r.Tasks, r.TP, r.FP, r.FN, r.Omissions, r.Precision, r.Recall, r.F1)
	}
}
