package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

func read(path string) map[string]any {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.UseNumber()
	var r map[string]any
	if err = d.Decode(&r); err != nil {
		panic(err)
	}
	return r
}
func get(v any, keys ...string) any {
	for _, k := range keys {
		v = v.(map[string]any)[k]
	}
	return v
}
func same(a, b any, why string) {
	if !reflect.DeepEqual(a, b) {
		panic(why)
	}
}
func main() {
	if len(os.Args) != 4 {
		panic("published directory, frozen local directory, exact release SHA required")
	}
	root, baseline, sha := os.Args[1], os.Args[2], os.Args[3]
	build := read(filepath.Join(root, "installed-build.json"))
	same(build["vcs_revision"], sha, "installed source")
	same(build["vcs_modified"], "false", "installed source dirty")
	same(build["version"], "0.6.15-dev", "installed version")
	for _, name := range []string{"budget-3", "budget-5", "budget-replay", "mixed-fixed", "mixed-model", "mixed-replay"} {
		r, b := read(filepath.Join(root, name+".json")), read(filepath.Join(baseline, name+".json"))
		same(r["generated_now"], b["generated_now"], name+" fresh/replay")
		for _, key := range []string{"schema", "stage", "decision", "stop_reason", "program_budget", "candidate_space", "candidate_kinds", "selected_attempt", "selected_source", "original_source_sha256", "construction_cases"} {
			same(get(r, "construction", key), get(b, "construction", key), name+" construction "+key)
		}
		x, y := get(r, "construction", "attempts").([]any), get(b, "construction", "attempts").([]any)
		same(len(x), len(y), name+" attempts")
		for i := range x {
			for _, key := range []string{"masks", "fill_candidates", "candidates", "local_passed", "local_total", "rejection"} {
				same(get(x[i], key), get(y[i], key), name+" candidate "+key)
			}
			for _, key := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
				same(get(x[i], "runtime", key), get(y[i], "runtime", key), name+" caller "+key)
			}
		}
		for _, key := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
			same(get(r, "evaluation", "runtime", key), get(b, "evaluation", "runtime", key), name+" final "+key)
		}
		same(get(r, "evaluation", "runtime", "producer_source_sha"), sha, name+" runtime compiler identity")
		for _, key := range []string{"input_separation", "construction_replayed", "new_model_calls"} {
			same(get(r, "evaluation", key), get(b, "evaluation", key), name+" evaluation "+key)
		}
	}
	for _, pair := range [][2]string{{"public-budget-reuse", "budget-5"}, {"public-mixed-reuse", "mixed-model"}} {
		r := read(filepath.Join(root, pair[0]+".json"))
		b := read(filepath.Join(root, pair[1]+".json"))
		for _, key := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
			same(get(r, "runtime", key), get(b, "evaluation", "runtime", key), pair[0]+" ordinary reuse "+key)
		}
		same(get(r, "runtime", "producer_source_sha"), sha, pair[0]+" runtime compiler identity")
	}
	fmt.Println("PASS: actual installed release reproduces six frozen construction/replay records and two ordinary source executions, including failures, exact values, original budgets and zero-inference replay/reuse.")
}
