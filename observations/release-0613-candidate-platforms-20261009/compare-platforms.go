package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

func readPlatform(path string) map[string]any {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.UseNumber()
	var r map[string]any
	if err := d.Decode(&r); err != nil {
		panic(err)
	}
	return r
}

func get(v any, keys ...string) any {
	for _, key := range keys {
		v = v.(map[string]any)[key]
	}
	return v
}

func same(a, b any, label string) {
	if !reflect.DeepEqual(a, b) {
		panic(label)
	}
}

func main() {
	if len(os.Args) < 3 {
		panic("observation root and platform IDs required")
	}
	root := os.Args[1]
	baseline := readPlatform(filepath.Join(root, "platform", "darwin-arm64-caller-search-construct.json"))
	checked := 0
	for _, platform := range os.Args[2:] {
		receipt := readPlatform(filepath.Join(root, "pr-platforms", platform, platform+".receipt.json"))
		same(receipt["head_sha"], "29394956c18dd03475350e62d3d1e634b6f62e84", "CI source differs")
		same(receipt["decision"], "PASS", "platform did not pass")
		for _, mode := range []string{"construct", "replay"} {
			r := readPlatform(filepath.Join(root, "pr-platforms", platform, platform+"-caller-search-"+mode+".json"))
			same(r["generated_now"], mode == "construct", "mode differs")
			for _, key := range []string{"schema", "decision", "stop_reason", "selected_attempt", "selected_source", "candidate_kinds"} {
				same(get(r, "construction", key), get(baseline, "construction", key), "construction "+key)
			}
			same(get(r, "construction", "selected", "generated_sha256"), get(baseline, "construction", "selected", "generated_sha256"), "generated program differs")
			same(get(r, "construction", "initial", "model"), nil, "unexpected model")
			attempts, original := get(r, "construction", "attempts").([]any), get(baseline, "construction", "attempts").([]any)
			same(len(attempts), 3, "attempt count differs")
			for i, attempt := range attempts {
				for _, key := range []string{"masks", "local_passed", "local_total", "candidates", "rejection"} {
					same(get(attempt, key), get(original[i], key), "local "+key)
				}
				search := get(attempt, "search_candidates").([]any)
				originalSearch := get(original[i], "search_candidates").([]any)
				same(len(search), 1, "search count differs")
				for _, key := range []string{"schema", "activity", "activity_id", "input_source_sha256", "selected_source_sha256", "plan_sha256", "attempt_budget", "candidate_count", "candidate_generation"} {
					same(get(search[0], key), get(originalSearch[0], key), "search "+key)
				}
				for _, key := range []string{"candidate_id", "expression", "selection_method", "typecheck_passed", "scoring_completed", "test_cases_passed", "test_cases_total", "accuracy_percent", "case_results", "error"} {
					same(get(search[0], "attempt", key), get(originalSearch[0], "attempt", key), "search attempt "+key)
				}
				for _, key := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
					same(get(attempt, "runtime", key), get(original[i], "runtime", key), "caller "+key)
				}
			}
			for _, key := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
				same(get(r, "evaluation", "runtime", key), get(baseline, "evaluation", "runtime", key), "evaluation "+key)
			}
			same(get(r, "evaluation", "construction_replayed"), mode == "replay", "history replay differs")
			same(get(r, "evaluation", "new_model_calls"), json.Number("0"), "new inference")
			same(get(r, "evaluation", "input_separation"), get(baseline, "evaluation", "input_separation"), "consumed roots differ")
			checked++
		}
	}
	fmt.Printf("PASS: %d CI command records across %d platforms match the local candidate's selected source, three attempt histories including one unscored rejection, exact local/caller/evaluation values, input separation and zero new inference. Four evaluation inputs are repeated across platforms and execution modes.\n", checked, len(os.Args)-2)
}
