// SPDX-License-Identifier: MPL-2.0
package main

import (
	"path/filepath"
	"testing"
)

func TestReproducibleABCComparisonDeterministic(t *testing.T) {
	proto := filepath.Join("..", "..", "..", "docs", "evidence", "independent-protocol.json")
	r1, err := runComparison(proto, true, []int{0, 1500})
	if err != nil {
		t.Fatalf("runComparison failed: %v", err)
	}
	r2, err := runComparison(proto, true, []int{0, 1500})
	if err != nil {
		t.Fatalf("second runComparison failed: %v", err)
	}
	if len(r1.Results) != len(r2.Results) || len(r1.Results) == 0 {
		t.Fatalf("unexpected results length: %d vs %d", len(r1.Results), len(r2.Results))
	}
	for i := range r1.Results {
		a, b := r1.Results[i], r2.Results[i]
		if a.Strategy != b.Strategy || a.Split != b.Split || a.Exact != b.Exact || a.TP != b.TP || a.FP != b.FP || a.FN != b.FN {
			t.Fatalf("non-deterministic A/B/C result at %d: %+v vs %+v", i, a, b)
		}
	}
}
