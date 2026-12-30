// SPDX-License-Identifier: MPL-2.0
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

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
	MaxChars int      `json:"maxChars,omitempty"`
	Expected []string `json:"expected"`
}

type loadedProtocol struct {
	Version string
	SHA256  string
	Dataset string
	Projs   map[string]storage.ProjectRecord
	Tasks   []protocolTask
}

func loadProtocolRecords(path string) (loadedProtocol, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return loadedProtocol{}, err
	}
	sum := sha256.Sum256(raw)
	var pf protocolFile
	if err := json.Unmarshal(raw, &pf); err != nil {
		return loadedProtocol{}, err
	}
	projs := make(map[string]storage.ProjectRecord, len(pf.Domains))
	for k, d := range pf.Domains {
		projs[k] = buildDomainRecord(d.ID, d.Aliases, d.Decisions)
	}
	return loadedProtocol{
		Version: pf.ProtocolVersion,
		SHA256:  hex.EncodeToString(sum[:]),
		Dataset: filepath.Base(path),
		Projs:   projs,
		Tasks:   pf.Tasks,
	}, nil
}

func buildDomainRecord(id string, aliases map[string][]string, list []struct {
	Summary  string `json:"summary"`
	Why      string `json:"why"`
	Tags     string `json:"tags"`
	Ref      string `json:"ref"`
	Replaces string `json:"replaces"`
}) storage.ProjectRecord {
	rec := storage.ProjectRecord{Version: 2, ID: id, Aliases: aliases}
	for i, dec := range list {
		decID := fmt.Sprintf("DEC-%03d", i+1)
		var rep *string
		if dec.Replaces != "" {
			r := dec.Replaces
			rep = &r
			for j := range rec.Decisions {
				if rec.Decisions[j].ID == r {
					rec.Decisions[j].Status = "superseded"
					c := decID
					rec.Decisions[j].SupersededBy = &c
				}
			}
		}
		refs := []string{}
		if dec.Ref != "" {
			refs = []string{dec.Ref}
		}
		rec.Decisions = append(rec.Decisions, storage.Decision{
			ID: decID, Decision: dec.Summary, Why: dec.Why,
			Tags: strings.Split(dec.Tags, ","), Refs: refs, Status: "active", Replaces: rep,
		})
	}
	return rec
}

func detectGitCommit() string {
	out, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

func strategyParameters() map[string]string {
	return map[string]string{
		"A_Frozen436":         "ASCII regex [^a-z0-9]+; 36 PT/EN stopwords; tag +5/+4, sum +2/+1, why +1/+1, ref +2/+1; minScore > 0; no replaces bridge",
		"B_Frozen01F":         "Unicode FieldsFunc; PT/EN/ES stopwords; basename refs; alias tags+summary only; replaces bridge; minScore >= 2; no DF dampening or relative cutoff",
		"C_BM25_Experimental": "Okapi BM25 (k1=1.2, b=0.75); weights tag=2.5, sum=1.5, ref=1.0, why=0.7, oldTag=0.8, oldSum=0.5, aliasQ=0.75; cutoff max(1.0, 0.30*maxScore when >=3.0)",
		"D_CurrentProd":       "Production internal/selector: B_Frozen01F + explicit uppercase/sole/corroborated tags + ubiquitous body DF dampening (>=60% when active>=4) + integer relative cutoff (<35% when maxScore>=6)",
	}
}
