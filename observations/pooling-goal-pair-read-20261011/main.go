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
	"reflect"
	"sort"
)

type spec struct {
	ID, Split, Family, Form                     string
	K                                           int64
	Reverse, OutputGoal, ConditionGoal, Wording int
}
type source struct {
	Spec                      spec
	Acceptable                uint64
	CanonicalInputs           [][528]float32
	OutputRows, ConditionRows [][32]float32
	Document                  struct {
		Plan struct {
			Decisions []struct{ ID, Kind string } `json:"decisions"`
		} `json:"path_plan"`
	}
}
type ranking struct {
	Proposed uint16         `json:"proposed_mask"`
	Logits   [16][2]float32 `json:"choice_logits"`
}
type search struct {
	ID, Mode, Split, Family, Form string
	Stages                        []struct {
		Ranking  ranking
		Progress []struct {
			Search struct {
				Attempts []struct {
					Mask uint16 `json:"choice_mask"`
				} `json:"new_attempts"`
			} `json:"search"`
		}
	}
}
type key struct {
	Split, Family, Form                         string
	K                                           int64
	Reverse, Wording, OutputGoal, ConditionGoal int
}
type group struct {
	Pairs                                                        int
	RequiredBitChanges, ProposedBitChanges, RecordedLogitChanges [2]int
	BothFirstCorrect, EitherFirstCorrect                         int
}
type pair struct {
	Kind, Mode, Split, Left, Right string
	Required, Proposed             [2]uint16
	Logits                         [2][2][2]float32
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
func lines[T any](path, hash string) []T {
	raw, err := os.ReadFile(path)
	must(err)
	require(fmt.Sprintf("%x", sha256.Sum256(raw)) == hash, "record identity mismatch")
	f, err := os.Open(path)
	must(err)
	defer f.Close()
	z, err := gzip.NewReader(f)
	must(err)
	defer z.Close()
	d := json.NewDecoder(z)
	var all []T
	for {
		var x T
		err := d.Decode(&x)
		if err == io.EOF {
			break
		}
		must(err)
		all = append(all, x)
	}
	return all
}
func identity(s source) key {
	p := s.Spec
	return key{p.Split, p.Family, p.Form, p.K, p.Reverse, p.Wording, p.OutputGoal, p.ConditionGoal}
}
func target(s source) uint16 {
	require(bits.OnesCount64(s.Acceptable) == 1, "nonunique answer")
	v := bits.TrailingZeros64(s.Acceptable)
	require(v < 4, "answer out of range")
	return uint16(v)
}
func main() {
	require(len(os.Args) == 2, "need original result directory")
	const sourcesSHA = "a0a1fdd9f1543fcb7a510d900a5657114709b693f18240cc7e03ea7e8606b11b"
	const searchesSHA = "b4b16d4600c24723d85e7dbe84dfac1ebe8a280debc2e3a72b0c1a875fd370ae"
	ss := lines[source](filepath.Join(os.Args[1], "sources.jsonl.gz"), sourcesSHA)
	rr := lines[search](filepath.Join(os.Args[1], "searches.jsonl.gz"), searchesSHA)
	require(len(ss) == 256 && len(rr) == 768, "population differs")
	byKey := map[key]source{}
	byID := map[string]source{}
	records := map[string]ranking{}
	for _, s := range ss {
		d := s.Document.Plan.Decisions
		require(len(d) == 2 && d[0].ID == "comparison" && d[0].Kind == "operand_order" && d[1].ID == "branches" && d[1].Kind == "branch_layout", "decision identity differs")
		_, ok := byKey[identity(s)]
		require(!ok, "duplicate source key")
		_, ok = byID[s.Spec.ID]
		require(!ok, "duplicate source ID")
		byKey[identity(s)] = s
		byID[s.Spec.ID] = s
		target(s)
	}
	for _, r := range rr {
		require(r.Mode == "fixed" || r.Mode == "mean" || r.Mode == "extreme", "mode differs")
		s, ok := byID[r.ID]
		require(ok && r.Split == s.Spec.Split && r.Family == s.Spec.Family && r.Form == s.Spec.Form, "search/source differs")
		require(len(r.Stages) == 1, "feedback stage found")
		name := r.ID + "/" + r.Mode
		_, ok = records[name]
		require(!ok, "duplicate search")
		q := r.Stages[0].Ranking
		found := false
		for _, p := range r.Stages[0].Progress {
			if len(p.Search.Attempts) > 0 {
				first := p.Search.Attempts[0].Mask
				require(first < 4, "invalid first mask")
				if r.Mode == "fixed" {
					q.Proposed = first
				} else {
					require(q.Proposed == first, "proposal/attempt differs")
				}
				found = true
				break
			}
		}
		require(found, "no first attempt")
		records[name] = q
	}
	sort.Slice(ss, func(i, j int) bool { return ss[i].Spec.ID < ss[j].Spec.ID })
	groups := map[string]*group{}
	var pairs []pair
	for _, kind := range []string{"output_goal", "condition_goal"} {
		for _, a := range ss {
			k := identity(a)
			if kind == "output_goal" {
				if k.OutputGoal != 0 {
					continue
				}
				k.OutputGoal = 1
			} else {
				if k.ConditionGoal != 0 {
					continue
				}
				k.ConditionGoal = 1
			}
			b, ok := byKey[k]
			require(ok, "missing matched pair")
			require(reflect.DeepEqual(a.CanonicalInputs, b.CanonicalInputs), "source inputs differ in paired goals")
			pairKind := kind
			if kind == "output_goal" {
				require(reflect.DeepEqual(a.ConditionRows, b.ConditionRows) && !reflect.DeepEqual(a.OutputRows, b.OutputRows), "output pair streams differ unexpectedly")
			} else {
				require(!reflect.DeepEqual(a.ConditionRows, b.ConditionRows), "condition goal input did not change")
				if !reflect.DeepEqual(a.OutputRows, b.OutputRows) {
					pairKind = "condition_goal_with_output_change"
				}
			}
			for _, mode := range []string{"fixed", "mean", "extreme"} {
				x, ok := records[a.Spec.ID+"/"+mode]
				require(ok, "left record missing")
				y, ok := records[b.Spec.ID+"/"+mode]
				require(ok, "right record missing")
				ta, tb := target(a), target(b)
				name := pairKind + "/" + a.Spec.Split + "/" + mode
				if groups[name] == nil {
					groups[name] = &group{}
				}
				g := groups[name]
				g.Pairs++
				for bit := range 2 {
					if (ta^tb)>>bit&1 == 1 {
						g.RequiredBitChanges[bit]++
					}
					if (x.Proposed^y.Proposed)>>bit&1 == 1 {
						g.ProposedBitChanges[bit]++
					}
					if x.Logits[bit] != y.Logits[bit] {
						g.RecordedLogitChanges[bit]++
					}
				}
				ca, cb := ta == x.Proposed, tb == y.Proposed
				if ca && cb {
					g.BothFirstCorrect++
				}
				if ca || cb {
					g.EitherFirstCorrect++
				}
				pairs = append(pairs, pair{pairKind, mode, a.Spec.Split, a.Spec.ID, b.Spec.ID, [2]uint16{ta, tb}, [2]uint16{x.Proposed, y.Proposed}, [2][2][2]float32{{x.Logits[0], x.Logits[1]}, {y.Logits[0], y.Logits[1]}}})
			}
		}
	}
	require(len(pairs) == 768 && len(groups) == 18, "pair populations differ")
	for name, g := range groups {
		var first int
		for _, p := range pairs {
			if p.Kind+"/"+p.Split+"/"+p.Mode != name {
				continue
			}
			for side := range 2 {
				if p.Required[side] == p.Proposed[side] {
					first++
				}
			}
		}
		require(first == g.BothFirstCorrect+g.EitherFirstCorrect, "paired first-choice count differs")
	}
	out := struct {
		Schema, Scope, SourcesSHA256, SearchesSHA256    string
		NewFits, NewPredictions, NewCandidateExecutions int
		Groups                                          map[string]*group
		Pairs                                           []pair
	}{"gooo/retained-goal-pair-read/v1", "post-hoc comparison of original records; two overlapping pairings of the same 256 synthetic documents; affine condition-goal pairs also change output requirements and are named separately; no independent oracle or causal learning claim", sourcesSHA, searchesSHA, 0, 0, 0, groups, pairs}
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	must(e.Encode(out))
}
