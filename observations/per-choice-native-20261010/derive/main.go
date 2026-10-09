package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type row struct {
	Inputs   map[string]json.RawMessage `json:"inputs"`
	Expected map[string]json.RawMessage `json:"expected"`
}
type cases struct {
	Schema string `json:"schema"`
	Rows   []row  `json:"cases"`
}

func load(path string, value any) {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, value); err != nil {
		panic(err)
	}
}
func save(path string, value any) {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0644); err != nil {
		panic(err)
	}
}
func main() {
	if len(os.Args) != 2 {
		panic("original directory required")
	}
	root := os.Args[1]
	var construction, evaluation cases
	load(root+"/construction-cases.json", &construction)
	load(root+"/evaluation-cases.json", &evaluation)
	var original struct {
		Evaluation struct {
			Runtime struct {
				Traces []struct {
					CaseIndex  int `json:"case_index"`
					Deliveries []struct {
						Input, Actual, Expected json.RawMessage
						Passed                  bool
					}
				}
			}
		}
	}
	load(root+"/model.stdout.json", &original)
	if construction.Schema != "gooo/body-composition-cases/v1" || evaluation.Schema != construction.Schema || len(construction.Rows) != 1 {
		panic("original case contracts required")
	}
	feedback := cases{Schema: construction.Schema, Rows: append([]row(nil), construction.Rows...)}
	added := 0
	for _, trace := range original.Evaluation.Runtime.Traces {
		for _, delivery := range trace.Deliveries {
			if delivery.Passed {
				continue
			}
			if trace.CaseIndex < 0 || trace.CaseIndex >= len(evaluation.Rows) {
				panic("original case index absent")
			}
			r := evaluation.Rows[trace.CaseIndex]
			if string(r.Inputs["Main"]) != string(delivery.Input) || string(r.Expected["Main"]) != string(delivery.Expected) || string(delivery.Input) != "-5" || string(delivery.Actual) != "-10" || string(delivery.Expected) != "0" {
				panic("exact original negative counterexample required")
			}
			feedback.Rows = append(feedback.Rows, r)
			added++
		}
	}
	if added != 1 {
		panic("one original mismatch required")
	}
	save(root+"/feedback-cases.json", feedback)
	save(root+"/feedback-derivation.json", map[string]any{
		"schema": "gooo/native-counterexample-feedback/v1", "original_construction_rows": 1, "consumed_evaluation_rows": added,
		"new_construction_rows": len(feedback.Rows), "new_model_calls": 0,
		"scope": "Original mismatched -5→0 labelled evaluation row is now consumed feedback. It is not held out again. Source and QAT weights unchanged; original model outcome stays2/3."})
	fmt.Println("one exact original counterexample copied to new feedback; initial model observation unchanged")
}
