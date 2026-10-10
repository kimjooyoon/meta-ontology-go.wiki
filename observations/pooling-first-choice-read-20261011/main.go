package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
)

type source struct {
	Spec                        struct{ ID, Split, Family, Form string }
	Acceptable, ProbeAcceptable uint64
	Document                    struct {
		PathPlan struct {
			Decisions []struct{ ID, Kind string } `json:"decisions"`
		} `json:"path_plan"`
	}
	Candidates []struct {
		Mask                        uint16
		Acceptable, ProbeAcceptable bool
		Declared                    struct {
			Outputs, Conditions []struct{ Passed bool }
		}
	}
}
type attempt struct {
	Mask uint16 `json:"choice_mask"`
}
type search struct {
	ID, Mode, Split, Family, Form string
	Stages                        []struct {
		Ranking struct {
			Proposed uint16 `json:"proposed_mask"`
		}
		Progress []struct {
			Search struct {
				Attempts []attempt `json:"new_attempts"`
			} `json:"search"`
		}
	}
}
type group struct {
	Documents, FirstComplete, FirstOutputComplete, FirstConditionComplete int
	UniqueAnswerDocuments, ComparisonBitMatches, BranchBitMatches         int
	ProposedMasks                                                         [4]int
	AcceptableMasks                                                       [4]int
}

func readLines[T any](path string) []T {
	f, err := os.Open(path)
	must(err)
	defer f.Close()
	z, err := gzip.NewReader(f)
	must(err)
	defer z.Close()
	d := json.NewDecoder(z)
	var rows []T
	for {
		var row T
		err := d.Decode(&row)
		if err == io.EOF {
			break
		}
		must(err)
		rows = append(rows, row)
	}
	return rows
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func require(ok bool, message string) {
	if !ok {
		panic(message)
	}
}
func main() {
	require(len(os.Args) == 2, "need retained result directory")
	identities := map[string]string{
		"sources.jsonl.gz":  "a0a1fdd9f1543fcb7a510d900a5657114709b693f18240cc7e03ea7e8606b11b",
		"searches.jsonl.gz": "b4b16d4600c24723d85e7dbe84dfac1ebe8a280debc2e3a72b0c1a875fd370ae",
	}
	for name, expected := range identities {
		raw, err := os.ReadFile(filepath.Join(os.Args[1], name))
		must(err)
		require(fmt.Sprintf("%x", sha256.Sum256(raw)) == expected, "retained file identity differs: "+name)
	}
	sources := readLines[source](filepath.Join(os.Args[1], "sources.jsonl.gz"))
	searches := readLines[search](filepath.Join(os.Args[1], "searches.jsonl.gz"))
	require(len(sources) == 256 && len(searches) == 768, "unexpected record populations")
	byID := map[string]source{}
	seen := map[string]bool{}
	groups := map[string]*group{}
	for _, s := range sources {
		d := s.Document.PathPlan.Decisions
		require(len(d) == 2 && d[0].ID == "comparison" && d[0].Kind == "operand_order" && d[1].ID == "branches" && d[1].Kind == "branch_layout", "unexpected mask interpretation")
		_, exists := byID[s.Spec.ID]
		require(!exists, "duplicate source")
		byID[s.Spec.ID] = s
	}
	for _, r := range searches {
		require(r.Mode == "fixed" || r.Mode == "mean" || r.Mode == "extreme", "unexpected mode")
		require(!seen[r.ID+"/"+r.Mode], "duplicate search")
		seen[r.ID+"/"+r.Mode] = true
		s, ok := byID[r.ID]
		require(ok, "missing source")
		require(r.Split == s.Spec.Split && r.Family == s.Spec.Family && r.Form == s.Spec.Form, "source grouping differs")
		require(len(r.Stages) == 1, "unexpected feedback stage")
		var first *attempt
		for _, p := range r.Stages[0].Progress {
			if len(p.Search.Attempts) > 0 {
				a := p.Search.Attempts[0]
				first = &a
				break
			}
		}
		require(first != nil && first.Mask < 4, "missing four-candidate first attempt")
		if r.Mode != "fixed" {
			require(first.Mask == r.Stages[0].Ranking.Proposed, "first attempt differs from proposal")
		}
		out, cond, found := false, false, false
		for _, c := range s.Candidates {
			if c.Mask != first.Mask {
				continue
			}
			require(!found, "duplicate candidate")
			found = true
			out = len(c.Declared.Outputs) > 0
			cond = len(c.Declared.Conditions) > 0
			for _, x := range c.Declared.Outputs {
				out = out && x.Passed
			}
			for _, x := range c.Declared.Conditions {
				cond = cond && x.Passed
			}
			require(c.Acceptable == (out && cond), "stored acceptable differs")
		}
		require(found, "candidate not retained")
		for _, key := range []string{r.Split + "/" + r.Mode, r.Split + "/" + r.Family + "/" + r.Mode} {
			g := groups[key]
			if g == nil {
				g = &group{}
				groups[key] = g
			}
			g.Documents++
			g.ProposedMasks[first.Mask]++
			if out {
				g.FirstOutputComplete++
			}
			if cond {
				g.FirstConditionComplete++
			}
			if out && cond {
				g.FirstComplete++
			}
			if bits.OnesCount64(s.Acceptable) == 1 {
				want := uint16(bits.TrailingZeros64(s.Acceptable))
				require(want < 4, "invalid acceptable mask")
				g.UniqueAnswerDocuments++
				g.AcceptableMasks[want]++
				if first.Mask&1 == want&1 {
					g.ComparisonBitMatches++
				}
				if first.Mask&2 == want&2 {
					g.BranchBitMatches++
				}
			}
		}
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	type row struct {
		Group  string
		Counts *group
	}
	rows := make([]row, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, row{k, groups[k]})
	}
	output := struct {
		Scope                                                              string
		InputSHA256                                                        map[string]string
		Sources, Searches, NewFits, NewPredictions, NewCandidateExecutions int
		Rows                                                               []row
	}{Scope: "Post-hoc descriptive read of retained canonical-pooling records. No independent oracle rerun, new data or causal diagnosis.", InputSHA256: identities, Sources: len(sources), Searches: len(searches), Rows: rows}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	must(enc.Encode(output))
	fmt.Fprintln(os.Stderr, "Read-only aggregation complete; zero fitting, prediction and candidate execution calls.")
}
