// Recount retained observations without loading a model or making predictions.
package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type score struct {
	Round           int        `json:"round"`
	Choice          string     `json:"choice"`
	Variant         string     `json:"variant"`
	Input           string     `json:"input"`
	InputSHA        string     `json:"input_sha256"`
	InputBytes      int        `json:"input_bytes"`
	EligibleLabel   string     `json:"eligible_label"`
	EligibleForward float32    `json:"eligible_forward_probability"`
	Probabilities   [8]float32 `json:"raw_probabilities"`
	AbsMaxChange    float32    `json:"max_absolute_probability_change"`
}

type summary struct {
	Variant       string  `json:"variant"`
	Inputs        int     `json:"inputs"`
	ChangedLabels int     `json:"changed_eligible_labels"`
	MaxChange     float32 `json:"max_absolute_probability_change"`
}

func require(ok bool, why string) {
	if !ok {
		panic(why)
	}
}
func sha(raw []byte) string { s := sha256.Sum256(raw); return hex.EncodeToString(s[:]) }
func read(root, name string) []byte {
	f, err := os.Open(filepath.Join(root, name+".gz"))
	require(err == nil, "open "+name)
	defer f.Close()
	z, err := gzip.NewReader(f)
	require(err == nil, "gzip "+name)
	defer z.Close()
	raw, err := io.ReadAll(z)
	require(err == nil, "read "+name)
	return raw
}
func main() {
	require(len(os.Args) == 2, "usage: recount.go original-directory")
	root := os.Args[1]
	var record struct {
		Schema      string  `json:"schema"`
		OriginalSHA string  `json:"original_record_sha256"`
		MetadataSHA string  `json:"model_metadata_sha256"`
		WeightsSHA  string  `json:"model_weights_sha256"`
		Calls       int     `json:"actual_local_predictions"`
		External    int     `json:"external_calls"`
		Rows        []score `json:"rows"`
	}
	raw := read(root, "result.json")
	require(sha(raw) == "0c724814e1fe289159c4b599894e50bc3da7165e03285494fa8fe204e365ad72", "original ablation bytes")
	require(json.Unmarshal(raw, &record) == nil, "decode ablation")
	originalRaw := read(root, "feedback.json")
	require(sha(originalRaw) == record.OriginalSHA, "original feedback bytes")
	require(record.Schema == "gooo/condition-feedback-input-ablation/v1" && record.Calls == 24 && record.External == 0 && len(record.Rows) == 24, "scope")
	require(record.MetadataSHA == "5fb633a05efa101e354e914d0f7c2765769bb832e5b268fd7ead0df05184d4ef" && sha(read(root, "model.json")) == record.MetadataSHA, "metadata")
	require(record.WeightsSHA == "dcd8e44591626d421d4961bfef82ec197e947cb1d5d2cd92868d908bc7de4aed" && sha(read(root, "weights.bin")) == record.WeightsSHA, "weights")
	var original struct {
		Report struct {
			Paths struct {
				Feedback []struct {
					Round     int `json:"round"`
					Judgments []struct {
						ID         string `json:"decision_id"`
						Input      string `json:"input"`
						InputSHA   string `json:"input_sha256"`
						Prediction struct {
							Probabilities [8]float32 `json:"raw_probabilities"`
						} `json:"prediction"`
					} `json:"judgments"`
				} `json:"feedback_judgments"`
			} `json:"body_paths"`
		} `json:"report"`
	}
	require(json.Unmarshal(originalRaw, &original) == nil, "decode feedback")
	expected := map[string]score{}
	for _, round := range original.Report.Paths.Feedback {
		for _, j := range round.Judgments {
			require(sha([]byte(j.Input)) == j.InputSHA, "original input digest")
			key := fmt.Sprintf("%d/%s", round.Round, j.ID)
			_, dup := expected[key]
			require(!dup, "duplicate original judgment")
			expected[key] = score{Round: round.Round, Choice: j.ID, Input: j.Input, Probabilities: j.Prediction.Probabilities}
		}
	}
	require(len(expected) == 6, "six original inputs")
	names := []string{"observed", "without_condition", "blank_condition", "reversed_counterexample"}
	totals := make([]summary, len(names))
	for i, name := range names {
		totals[i].Variant = name
	}
	seen := map[string]bool{}
	for _, row := range record.Rows {
		key := fmt.Sprintf("%d/%s", row.Round, row.Choice)
		base, ok := expected[key]
		require(ok, "unknown original input")
		seenKey := key + "/" + row.Variant
		require(!seen[seenKey], "duplicate ablation row")
		seen[seenKey] = true
		a := strings.Index(base.Input, " condition_rejected=")
		b := strings.Index(base.Input, " selected=")
		require(a > 0 && b > a, "condition clause boundaries")
		clause := base.Input[a:b]
		require(strings.Contains(clause, "condition_input=-9007199254740995"), "exact integer preserved as text")
		want := base.Input
		index := -1
		for i, name := range names {
			if name == row.Variant {
				index = i
			}
		}
		require(index >= 0, "variant")
		switch row.Variant {
		case "observed":
			require(row.Probabilities == base.Probabilities, "stored original probabilities")
		case "without_condition":
			want = base.Input[:a] + base.Input[b:]
		case "blank_condition":
			want = base.Input[:a] + strings.Repeat(" ", b-a) + base.Input[b:]
		case "reversed_counterexample":
			require(strings.Count(clause, "condition_expected=true condition_actual=false") == 1, "one hypothetical reversal")
			want = base.Input[:a] + strings.Replace(clause, "condition_expected=true condition_actual=false", "condition_expected=false condition_actual=true", 1) + base.Input[b:]
		}
		require(row.Input == want && len(want) == row.InputBytes && len(want) <= 512 && sha([]byte(want)) == row.InputSHA, "derived input bytes")
		maxChange := float32(0)
		sum := float64(0)
		for i, p := range row.Probabilities {
			require(!math.IsNaN(float64(p)) && !math.IsInf(float64(p), 0) && p >= 0 && p <= 1, "finite probability")
			sum += float64(p)
			d := p - base.Probabilities[i]
			if d < 0 {
				d = -d
			}
			maxChange = max(maxChange, d)
		}
		require(math.Abs(sum-1) < 1e-6 && row.AbsMaxChange == maxChange, "probability accounting")
		label := "layout_forward"
		if row.Probabilities[5] > row.Probabilities[4] {
			label = "layout_reverse"
		}
		baseLabel := "layout_forward"
		if base.Probabilities[5] > base.Probabilities[4] {
			baseLabel = "layout_reverse"
		}
		require(row.EligibleLabel == label && row.EligibleForward == row.Probabilities[4]/(row.Probabilities[4]+row.Probabilities[5]), "eligible ranking")
		totals[index].Inputs++
		if label != baseLabel {
			totals[index].ChangedLabels++
		}
		totals[index].MaxChange = max(totals[index].MaxChange, maxChange)
	}
	for _, total := range totals {
		require(total.Inputs == 6, "complete six-input variant")
	}
	output := struct {
		Schema              string    `json:"schema"`
		NewPredictions      int       `json:"new_predictions"`
		OriginalPredictions int       `json:"retained_predictions"`
		Summaries           []summary `json:"summaries"`
	}{"gooo/condition-feedback-ablation-recount/v1", 0, 24, totals}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	require(enc.Encode(output) == nil, "encode summary")
}
