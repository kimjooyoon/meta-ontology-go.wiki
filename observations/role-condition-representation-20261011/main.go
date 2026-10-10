// Read retained condition arrays without fitting, predicting or executing candidates.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
)

const sourceSHA = "4c38d8ce1aeb101e4e464a2ff7c2e3eaec9a9c61272d12e21f63daeb497c3dfa"

type spec struct {
	ID, Family, Form, Split                     string
	K                                           int64
	Reverse, OutputGoal, ConditionGoal, Wording int
}
type source struct {
	Spec                      spec
	CanonicalInputs           [][528]float32
	OutputRows, ConditionRows [][32]float32
}
type pair struct {
	IDs                  [2]string   `json:"ids"`
	ChangedRawRows       int         `json:"changed_raw_rows"`
	RawMeanDelta         [32]float64 `json:"raw_mean_delta"`
	AssociationMeanDelta [11]float64 `json:"association_mean_delta"`
	SourceAndOutputEqual bool        `json:"source_and_output_equal"`
}
type group struct {
	Pairs                                          int `json:"pairs"`
	RawMeanEqual                                   int `json:"raw_mean_equal"`
	RawRowsChanged                                 int `json:"raw_rows_changed"`
	AssociationMeanChanged                         int `json:"association_mean_changed"`
	MinimumAssociationLInf, MaximumAssociationLInf float64
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func require(ok bool, why string) {
	if !ok {
		panic(why)
	}
}
func read(name string) []source {
	f, err := os.Open(name)
	must(err)
	defer f.Close()
	z, err := gzip.NewReader(f)
	must(err)
	defer z.Close()
	raw, err := io.ReadAll(io.LimitReader(z, 32<<20))
	must(err)
	require(fmt.Sprintf("%x", sha256.Sum256(raw)) == sourceSHA, "retained source hash differs")
	d := json.NewDecoder(bytes.NewReader(raw))
	var rows []source
	for {
		var row source
		err := d.Decode(&row)
		if err == io.EOF {
			break
		}
		must(err)
		rows = append(rows, row)
	}
	require(len(rows) == 256, "source count differs")
	return rows
}

// This is the unweighted arithmetic mean of inputs to the row encoder, before
// its affine transform/tanh. It is NOT the network's learned mean-pooled state.
func means(rows [][32]float32) ([32]float64, [11]float64) {
	require(len(rows) == 3, "three original condition rows required")
	var raw [32]float64
	var associated [11]float64
	for _, row := range rows {
		require(row[0] == .125 && ((row[1] == .125 && row[2] == 0) || (row[1] == 0 && row[2] == .125)), "Boolean feature header differs")
		for j, v := range row {
			require(!math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0), "nonfinite feature")
			raw[j] += float64(v)
		}
		// Explicit formula from interaction_requirement_forward.go, condition channel:
		// expected polarity multiplied by negative/zero/positive indicators and bytes.
		polarity := (float64(row[2]) - float64(row[1])) * 8
		signs := [3]float64{float64(row[4]), float64(row[3]), float64(row[0] - row[3] - row[4])}
		for j, v := range signs {
			associated[j] += v * 8 * polarity
		}
		for j := 0; j < 8; j++ {
			associated[3+j] += float64(row[5+j]) * 8 * polarity
		}
	}
	for j := range raw {
		raw[j] /= float64(len(rows))
	}
	for j := range associated {
		associated[j] /= float64(len(rows))
	}
	return raw, associated
}
func main() {
	require(len(os.Args) == 2, "need retained sources.jsonl.gz")
	rows := read(os.Args[1])
	indexed := map[spec]source{}
	for _, row := range rows {
		key := row.Spec
		key.ID = ""
		_, exists := indexed[key]
		require(!exists, "duplicate source spec")
		indexed[key] = row
	}
	groups := map[string]group{}
	pairs := []pair{}
	for _, a := range rows {
		if a.Spec.ConditionGoal != 0 {
			continue
		}
		key := a.Spec
		key.ID = ""
		key.ConditionGoal = 1
		b, ok := indexed[key]
		require(ok, "condition partner absent")
		am, aa := means(a.ConditionRows)
		bm, ba := means(b.ConditionRows)
		p := pair{IDs: [2]string{a.Spec.ID, b.Spec.ID}, SourceAndOutputEqual: reflect.DeepEqual(a.CanonicalInputs, b.CanonicalInputs) && reflect.DeepEqual(a.OutputRows, b.OutputRows)}
		if a.Spec.Split != "unseen_family" {
			require(p.SourceAndOutputEqual, "condition-only pair changed another stream")
		}
		for j := range a.ConditionRows {
			if a.ConditionRows[j] != b.ConditionRows[j] {
				p.ChangedRawRows++
			}
		}
		rawEqual := true
		associationMax := 0.0
		for j := range am {
			p.RawMeanDelta[j] = bm[j] - am[j]
			rawEqual = rawEqual && p.RawMeanDelta[j] == 0
		}
		for j := range aa {
			p.AssociationMeanDelta[j] = ba[j] - aa[j]
			associationMax = math.Max(associationMax, math.Abs(p.AssociationMeanDelta[j]))
		}
		g := groups[a.Spec.Split]
		if g.Pairs == 0 {
			g.MinimumAssociationLInf = associationMax
		} else {
			g.MinimumAssociationLInf = math.Min(g.MinimumAssociationLInf, associationMax)
		}
		g.MaximumAssociationLInf = math.Max(g.MaximumAssociationLInf, associationMax)
		g.Pairs++
		if rawEqual {
			g.RawMeanEqual++
		}
		if p.ChangedRawRows > 0 {
			g.RawRowsChanged++
		}
		if associationMax > 0 {
			g.AssociationMeanChanged++
		}
		groups[a.Spec.Split] = g
		pairs = append(pairs, p)
	}
	require(groups["train"].Pairs == 32 && groups["in_family"].Pairs == 64 && groups["unseen_family"].Pairs == 32, "pair populations differ")
	result := map[string]any{
		"schema": "gooo/retained-condition-representation/v1", "source_sha256": sourceSHA,
		"source_count": len(rows), "groups": groups, "pairs": pairs,
		"new_fits": 0, "new_predictions": 0, "new_candidate_executions": 0,
		"scope": "Unweighted input-array means and existing signed association formula; not learned activations, logits, causal attribution, or an independent oracle. Pairs reuse known templates and overlap other reported populations.",
	}
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	must(e.Encode(result))
}
