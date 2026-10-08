package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func read(path string) any {
	b, e := os.ReadFile(path)
	must(e)
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	must(d.Decode(&v))
	return v
}
func field(v any, keys ...string) any {
	for _, key := range keys {
		v = v.(map[string]any)[key]
	}
	return v
}
func equal(a, b any, label string) {
	if !reflect.DeepEqual(a, b) {
		panic(label)
	}
}
func compare(a, b any) {
	for _, key := range []string{"schema", "decision", "manifest_digest"} {
		equal(field(a, key), field(b, key), key)
	}
	for _, key := range []string{"schema", "program", "construction_cases"} {
		equal(field(a, "result", key), field(b, "result", key), key)
	}
	ac, bc := field(a, "result", "construction"), field(b, "result", "construction")
	for _, key := range []string{"schema", "original_source_sha256", "construction_cases", "selected_source", "candidate_space", "candidate_kinds", "selected_attempt", "decision", "stop_reason", "program_budget"} {
		equal(field(ac, key), field(bc, key), key)
	}
	for _, key := range []string{"source", "driver_source", "plan"} {
		equal(field(ac, "selected", key), field(bc, "selected", key), "selected "+key)
	}
	aa, ba := field(ac, "attempts").([]any), field(bc, "attempts").([]any)
	equal(len(aa), len(ba), "attempt count")
	for i := range aa {
		for _, key := range []string{"candidates", "fill_candidates", "masks", "rejection", "local_passed", "local_total"} {
			equal(field(aa[i], key), field(ba[i], key), fmt.Sprintf("attempt %d %s", i, key))
		}
		equal(field(aa[i], "runtime", "traces"), field(ba[i], "runtime", "traces"), fmt.Sprintf("attempt %d traces", i))
	}
	for _, key := range []string{"construction_replayed", "input_separation", "new_model_calls"} {
		equal(field(a, "result", "evaluation", key), field(b, "result", "evaluation", key), key)
	}
	equal(field(a, "result", "evaluation", "runtime", "traces"), field(b, "result", "evaluation", "runtime", "traces"), "final traces")
	ap, bp := field(ac, "initial", "preparations").([]any), field(bc, "initial", "preparations").([]any)
	equal(len(ap), len(bp), "initial preparations")
	for i := range ap {
		ar, br := field(ap[i], "generation", "report", "record_assembly"), field(bp[i], "generation", "report", "record_assembly")
		if ar == nil || br == nil {
			equal(ar, br, "record model absence")
			continue
		}
		for _, key := range []string{"model_requested", "model_calls", "ranking", "choices", "model_context", "prediction"} {
			equal(field(ar, key), field(br, key), key)
		}
		for _, key := range []string{"metadata_sha256", "weights_sha256", "resident_tensor_bytes", "feature_version", "arithmetic_version"} {
			equal(field(ar, "model", key), field(br, "model", key), key)
		}
	}
}
func main() {
	local, ci := os.Args[1], os.Args[2]
	build := read(filepath.Join(ci, "compiler-build.json"))
	for k, v := range map[string]any{"version": "0.6.16-dev", "go_version": "go1.27.1", "vcs_revision": "e6a22ba3329c4511ce53296b65b42dc79dbad263", "vcs_modified": "false"} {
		equal(field(build, k), v, "compiler "+k)
	}
	for i := range 5 {
		name := fmt.Sprintf("round-%d.json", i)
		compare(read(filepath.Join(local, "workbench", "loop", name)), read(filepath.Join(ci, "ci-package-loop", name)))
	}
	compare(read(filepath.Join(local, "workbench", "loop", "holdout-result.json")), read(filepath.Join(ci, "ci-package-loop", "holdout-result.json")))
	compare(read(filepath.Join(local, "candidate", "mixed-model.json")), read(filepath.Join(ci, "ci-package-model.json")))
	for _, file := range []string{"construction-cases.json", "evaluation-cases.json", "holdout-cases.json", "round-0-feedback-cases.json", "workspace/gooo.workspace.json", "workspace/app.gooo.fixture", "workspace/budget.gooo.fixture"} {
		a, e := os.ReadFile(filepath.Join(local, "workbench", "loop", file))
		must(e)
		b, e := os.ReadFile(filepath.Join(ci, "ci-package-loop", file))
		must(e)
		equal(a, b, "original bytes "+file)
	}
	a := read(filepath.Join(local, "workbench", "loop", "joint-loop.json"))
	b := read(filepath.Join(ci, "ci-package-loop", "joint-loop.json"))
	for _, key := range []string{"schema", "stop_reason", "final_directory"} {
		equal(field(a, key), field(b, key), key)
	}
	aa, bb := field(a, "final_evaluation").(map[string]any), field(b, "final_evaluation").(map[string]any)
	delete(aa, "input_sha256")
	delete(bb, "input_sha256")
	equal(aa, bb, "final semantic counts")
	fmt.Println("PASS clean pinned compiler; original manifest/source/case bytes; all package mappings, selected source, native traces/faults, exact integers, model identities/choices and final counts. Raw timings and process observations remain separate.")
}
