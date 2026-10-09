package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

func read(path string) any {
	raw, err := os.ReadFile(path)
	must(err)
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value any
	must(d.Decode(&value))
	return value
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func field(value any, names ...string) any {
	for _, name := range names {
		var exists bool
		value, exists = value.(map[string]any)[name]
		if !exists {
			panic("missing " + name)
		}
	}
	return value
}
func eq(left, right any, label string) {
	if left != right {
		panic("mismatch " + label)
	}
}
func number(value any) string { return value.(json.Number).String() }

func main() {
	if len(os.Args) != 2 {
		panic("original directory required")
	}
	root := os.Args[1]
	pre := read(root + "/preflight.json")
	fixed := read(root + "/fixed.stdout.json")
	model := read(root + "/model.stdout.json")
	replay := read(root + "/replay.stdout.json")
	eq(number(field(pre, "model_predictions")), "0", "preflight predictions")
	eq(number(field(pre, "candidate_tests")), "0", "preflight tests")
	eq(field(pre, "model_compatibility", "status"), "READY_FOR_RANKING", "representation")
	inputs := field(pre, "inputs").([]any)
	eq(len(inputs), 3, "three source choices")
	eq(len(field(fixed, "construction", "attempts").([]any)), 2, "fixed program attempts")
	eq(len(field(model, "construction", "attempts").([]any)), 1, "model program attempts")
	results := []map[string]any{}
	for _, run := range []struct {
		name string
		data any
		pass string
	}{{"fixed", fixed, "3"}, {"model", model, "2"}, {"replay", replay, "2"}} {
		runtime := field(run.data, "evaluation", "runtime")
		eq(field(runtime, "producer_source_sha"), "366ee6ef8f9d2b9b57331dfd26b6f908c0289851", "actual compiler")
		eq(number(field(runtime, "finite_total")), "3", "evaluation denominator")
		eq(number(field(runtime, "finite_passed")), run.pass, "actual finite outcomes")
		eq(number(field(run.data, "evaluation", "new_model_calls")), "0", "evaluation inference")
		traces := field(runtime, "traces").([]any)
		eq(len(traces), 3, "separate input rows")
		large := field(traces[2], "deliveries").([]any)[0]
		eq(number(field(large, "input")), "9007199254740993", "exact large input")
		eq(number(field(large, "actual")), "18014398509481986", "exact large output")
		eq(number(field(large, "expected")), "18014398509481986", "exact large expectation")
		rows := []any{}
		for _, trace := range traces {
			rows = append(rows, field(trace, "deliveries").([]any)[0])
		}
		results = append(results, map[string]any{"run": run.name, "passed": field(runtime, "finite_passed"), "total": field(runtime, "finite_total"), "exact_deliveries": rows})
	}
	var calls, predictNS int64
	for runIndex, run := range []any{model, replay} {
		preparations := field(run, "construction", "initial", "preparations").([]any)
		eq(len(preparations), 1, "one helper")
		body := field(preparations[0], "generation", "report", "body_paths")
		selection := field(body, "search", "selection")
		eq(number(field(selection, "local_model_predictions")), "3", "original three model calls")
		eq(number(field(selection, "external_provider_calls")), "0", "external providers")
		actualInputs := field(body, "model_context", "inputs").([]any)
		eq(len(actualInputs), 3, "generation inputs")
		for i, input := range inputs {
			eq(field(input, "decision_id"), field(actualInputs[i], "decision_id"), "site identity")
			eq(field(input, "input_sha256"), field(actualInputs[i], "input_sha256"), "actual input parity")
		}
		for _, key := range []string{"metadata_sha256", "weights_sha256", "model_schema", "feature_version"} {
			eq(field(body, "model_retention", key), field(pre, "model_compatibility", "model", key), "model "+key)
		}
		if runIndex == 0 {
			for _, receipt := range field(selection, "receipts").([]any) {
				n, err := field(receipt, "predict_ns").(json.Number).Int64()
				must(err)
				predictNS += n
				calls++
			}
		}
	}
	eq(field(replay, "generated_now"), false, "saved projection")
	eq(field(replay, "evaluation", "construction_replayed"), true, "saved construction")
	out := map[string]any{"schema": "gooo/per-choice-native-observation/v1", "compiler_source": "366ee6ef8f9d2b9b57331dfd26b6f908c0289851",
		"model_calls": calls, "model_predict_ns": predictNS, "fixed_program_attempts": 2, "model_program_attempts": 1, "results": results,
		"scope": "One three-choice authored program. Model-only separate evaluation2/3; fixed3/3. Saved replay preserves model2/3. Classification, caller completion and finite evaluation differ. No calibrated confidence or causal speedup claim."}
	raw, err := json.MarshalIndent(out, "", "  ")
	must(err)
	must(os.WriteFile(root+"/summary.json", append(raw, '\n'), 0644))
	fmt.Println("original source/input/model parity; fixed3/3, model2/3, saved2/3 and exact integers verified")
}
