// Verify retained CLI records; this command makes no model or native calls.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func must(ok bool, why string) {
	if !ok {
		panic(why)
	}
}
func digest(raw []byte) string { s := sha256.Sum256(raw); return hex.EncodeToString(s[:]) }
func read(root, name string) []byte {
	raw, err := os.ReadFile(filepath.Join(root, name))
	must(err == nil, name)
	return raw
}
func decode(raw []byte) any {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	must(d.Decode(&v) == nil, "decode")
	return v
}
func at(v any, path ...any) any {
	for _, k := range path {
		switch k := k.(type) {
		case string:
			v = v.(map[string]any)[k]
		case int:
			v = v.([]any)[k]
		}
	}
	return v
}
func number(v any, n string) bool { return v == json.Number(n) }
func conditions(v any) {
	must(at(v, "schema") == "gooo/typed-path-conditions/v1" && at(v, "status") == "MATCHED", "condition schema")
	must(number(at(v, "declared"), "3") && number(at(v, "passed"), "3") && number(at(v, "not_reached"), "0"), "condition counts")
	must(at(v, "selected_tree_sha256") == at(v, "emitted_tree_sha256") && at(v, "selected_tree_sha256") != "", "condition tree")
	rows := at(v, "results").([]any)
	must(len(rows) == 3, "condition rows")
	for i, input := range []string{"-9007199254740995", "0", "9007199254740995"} {
		r := rows[i]
		must(at(r, "case", "choice_id") == "comparison" && number(at(r, "case", "input"), input), "condition exact input")
		must(at(r, "case", "expected") == (i == 0) && at(r, "observation", "value") == (i == 0) && at(r, "observation", "reached") == true && at(r, "passed") == true, "condition exact truth")
	}
}
func main() {
	must(len(os.Args) == 2, "usage: verify.go observation-directory")
	root := os.Args[1]
	build := decode(read(root, "build.json"))
	must(at(build, "compiler_source_sha") == "92dc06b38f72518443f8a90e5c98a645f0c756f1" && at(build, "source_status") == "CLEAN_VCS", "accepted producer")
	must(at(build, "go_version") == "go1.27.2" && at(build, "decision_runtime", "version") == "v0.2.28-experimental" && at(build, "decision_runtime", "replaced") == false, "toolchain and SDK")
	cases := at(decode(read(root, "evaluation-cases.json")), "cases").([]any)
	must(len(cases) == 11, "evaluation cases")
	selected := ""
	for _, name := range []string{"construct.json", "replay.json"} {
		v := decode(read(root, name))
		replay := name == "replay.json"
		must(at(v, "generated_now") == !replay && at(v, "evaluation", "construction_replayed") == replay, "replay mode")
		c := at(v, "construction")
		must(at(c, "stage") == "COMPLETE" && at(c, "decision") == "COMPLETE_FINITE", "construction status")
		must(at(c, "original_source_sha256") == "sha256:"+digest(read(root, "source.gooo")), "source binding")
		paths := at(c, "initial", "preparations", 0, "generation", "report", "body_paths")
		conditions(at(paths, "conditions"))
		must(number(at(paths, "search", "selection", "local_model_predictions"), "0"), "deterministic model count")
		sha := at(c, "selected", "generated_sha256").(string)
		must(sha != "" && (!replay || sha == selected), "same saved program")
		selected = sha
		must(number(at(v, "evaluation", "new_model_calls"), "0"), "new model count")
		runtime := at(v, "evaluation", "runtime")
		must(at(runtime, "stage") == "COMPLETE" && number(at(runtime, "finite_passed"), "11") && number(at(runtime, "finite_total"), "11"), "native totals")
		must(at(runtime, "projection_replayed") == true && at(runtime, "runtime_replayed") == true, "native replay")
		rows := at(runtime, "traces").([]any)
		must(len(rows) == 11, "all native rows")
		for i, r := range rows {
			must(number(at(r, "case_index"), fmt.Sprint(i)), "native index")
			deliveries := at(r, "deliveries").([]any)
			must(len(deliveries) == 1, "one delivery")
			d := deliveries[0]
			must(at(d, "activity_id") == "callerpaths://activity/main" && at(d, "passed") == true, "caller identity")
			must(at(d, "input") == at(cases[i], "inputs", "Main") && at(d, "expected") == at(cases[i], "expected", "Main") && at(d, "actual") == at(d, "expected"), "exact native integer")
		}
	}
	feedback := decode(read(root, "feedback.json"))
	p := at(feedback, "report", "body_paths")
	conditions(at(p, "conditions"))
	must(number(at(p, "finite_functional_completeness_percent"), "100"), "finite model output cases")
	s := at(p, "search", "selection")
	must(number(at(s, "local_model_predictions"), "9") && number(at(s, "external_provider_calls"), "0"), "model calls")
	must(at(s, "model_weights_sha256") == "dcd8e44591626d421d4961bfef82ec197e947cb1d5d2cd92868d908bc7de4aed", "frozen model")
	results := at(p, "native_case_results").([]any)
	must(len(results) == 7, "model output cases")
	for _, row := range results {
		must(at(row, "passed") == true, "model output result")
	}
	rounds := at(p, "feedback_judgments").([]any)
	must(len(rounds) == 2, "feedback rounds")
	for _, round := range rounds {
		judgments := at(round, "judgments").([]any)
		must(len(judgments) == 3, "feedback choices")
		for _, j := range judgments {
			input := at(j, "input").(string)
			must(digest([]byte(input)) == at(j, "input_sha256"), "input digest")
		}
	}
	fmt.Println(`{"schema":"gooo/accepted-condition-smoke/v1","source":"92dc06b38f72518443f8a90e5c98a645f0c756f1","native_passed":11,"native_total":11,"saved_passed":11,"saved_total":11,"deterministic_model_calls":0,"replay_new_model_calls":0,"feedback_model_calls":9,"feedback_output_passed":7,"feedback_output_total":7,"conditions_passed":3,"conditions_total":3,"external_calls":0,"new_verifier_predictions":0}`)
}
