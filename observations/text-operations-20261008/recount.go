package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
)

type comparison struct {
	Actual   json.RawMessage `json:"actual"`
	Expected json.RawMessage `json:"expected"`
	Passed   bool            `json:"passed"`
	Fields   []struct {
		Actual, Expected string
		Passed           bool
	} `json:"fields"`
}

type assembly struct {
	Status      string       `json:"status"`
	Passed      int          `json:"passed"`
	Total       int          `json:"total"`
	FieldsPass  int          `json:"fields_passed"`
	FieldsTotal int          `json:"fields_total"`
	ModelCalls  int          `json:"model_calls"`
	PredictNS   int64        `json:"predict_ns"`
	Attempts    []any        `json:"attempts"`
	Cases       []comparison `json:"cases"`
}

type observation struct {
	GeneratedNow bool `json:"generated_now"`
	Composition  struct {
		GeneratedSHA string `json:"generated_sha256"`
		Model        any    `json:"model"`
		Steps        []struct {
			Generation struct {
				Report struct {
					Assembly *assembly `json:"record_assembly"`
				} `json:"report"`
			} `json:"generation"`
		} `json:"steps"`
	} `json:"composition"`
	Runtime struct {
		ProducerSHA        string `json:"producer_source_sha"`
		GeneratedSHA       string `json:"generated_sha256"`
		Passed             int    `json:"finite_passed"`
		Total              int    `json:"finite_total"`
		ModelCalls         int    `json:"model_calls"`
		ProjectionReplayed bool   `json:"projection_replayed"`
		RuntimeReplayed    bool   `json:"runtime_replayed"`
		InputSeparation    any    `json:"input_separation"`
		Traces             []struct {
			Deliveries []comparison `json:"deliveries"`
		} `json:"traces"`
	} `json:"runtime"`
}

func require(ok bool, message string) {
	if !ok {
		panic(message)
	}
}

func decode(data []byte) any {
	var value any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber() // Preserve exact int64 boundary values during comparison.
	if err := d.Decode(&value); err != nil {
		panic(err)
	}
	return value
}

func match(c comparison) bool {
	require(len(c.Actual) > 0 && len(c.Expected) > 0, "missing expected or actual value")
	matched := reflect.DeepEqual(decode(c.Actual), decode(c.Expected))
	require(matched == c.Passed, "case flag differs from its actual/expected values")
	return matched
}

func inspect(path string) map[string]any {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var o observation
	if err := json.Unmarshal(data, &o); err != nil {
		panic(err)
	}
	r := o.Runtime
	require(r.ProjectionReplayed && r.RuntimeReplayed, "projection or runtime replay missing")
	require(r.GeneratedSHA != "" && r.GeneratedSHA == o.Composition.GeneratedSHA, "generated code mismatch")
	require(r.ModelCalls == 0, "runtime performed model inference")
	passed, total := 0, 0
	for _, t := range r.Traces {
		for _, c := range t.Deliveries {
			total++
			if match(c) {
				passed++
			}
		}
	}
	require(total > 0 && passed == r.Passed && total == r.Total, "native finite counts mismatch")
	assemblies := []map[string]any{}
	for _, step := range o.Composition.Steps {
		a := step.Generation.Report.Assembly
		if a == nil {
			continue
		}
		cp, fp, ft := 0, 0, 0
		for _, c := range a.Cases {
			if match(c) {
				cp++
			}
			for _, f := range c.Fields {
				ft++
				matched := f.Actual == f.Expected
				require(matched == f.Passed, "field flag mismatch")
				if matched {
					fp++
				}
			}
		}
		require(cp == a.Passed && len(a.Cases) == a.Total && fp == a.FieldsPass && ft == a.FieldsTotal, "construction counts mismatch")
		assemblies = append(assemblies, map[string]any{
			"status": a.Status, "cases_passed": cp, "cases_total": len(a.Cases),
			"fields_passed": fp, "fields_total": ft, "attempted_candidates": len(a.Attempts),
			"original_model_calls": a.ModelCalls, "original_prediction_ns": a.PredictNS,
		})
	}
	require(len(assemblies) > 0, "no record assembly in this observation")
	return map[string]any{
		"file": path, "generated_now": o.GeneratedNow, "producer_source_sha": r.ProducerSHA,
		"generated_sha256": r.GeneratedSHA, "native_passed": passed, "native_total": total,
		"new_runtime_model_calls": r.ModelCalls, "assemblies": assemblies,
		"model": o.Composition.Model, "input_separation": r.InputSeparation,
	}
}

func main() {
	require(len(os.Args) > 1, "provide composition output JSON paths")
	results := []map[string]any{}
	for _, path := range os.Args[1:] {
		results = append(results, inspect(path))
	}
	encoded, err := json.MarshalIndent(map[string]any{
		"schema": "gooo/release-native-recount/v1", "observations": results,
		"scope": "Exact JSON values, finite case/field recount and replay flags; no claim about unobserved inputs or model-training independence.",
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(encoded))
}
