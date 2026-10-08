package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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
	if err := d.Decode(&r); err != nil {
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
		panic("provide platform observations, local candidate root and expected CI SHA")
	}
	root, local, sha := os.Args[1], os.Args[2], os.Args[3]
	for _, p := range []string{"linux-amd64", "darwin-amd64", "darwin-arm64", "windows-amd64"} {
		receipt := read(filepath.Join(root, "receipts", p+".receipt.json"))
		for k, v := range map[string]any{"head_sha": sha, "decision": "PASS", "resolution": "EXACT"} {
			same(receipt[k], v, p+" receipt "+k)
		}
		same(get(receipt, "platform", "id"), p, "platform id")
		same(get(receipt, "platform", "goos"), strings.Split(p, "-")[0], "native OS")
		same(get(receipt, "platform", "goarch"), strings.Split(p, "-")[1], "native architecture")
		same(get(receipt, "build", "vcs_revision"), sha, "build source")
		same(get(receipt, "build", "vcs_modified"), false, "dirty build")
		same(get(receipt, "archive", "replay_equal"), true, "unequal archive replay")
		same(get(receipt, "archive", "builds"), json.Number("2"), "archive count")
		for _, pair := range [][2]string{{"partial", "budget-3"}, {"construct", "budget-5"}, {"replay", "budget-replay"}} {
			r := read(filepath.Join(root, "receipts", p+"-caller-fill-rejection-"+pair[0]+".json"))
			b := read(filepath.Join(local, pair[1]+".json"))
			same(r["generated_now"], b["generated_now"], "construction/replay mode")
			for _, k := range []string{"schema", "stage", "decision", "stop_reason", "program_budget", "candidate_space", "candidate_kinds", "selected_attempt", "selected_source", "original_source_sha256", "construction_cases"} {
				same(get(r, "construction", k), get(b, "construction", k), p+" construction "+k)
			}
			same(get(r, "construction", "selected", "generated_sha256"), get(b, "construction", "selected", "generated_sha256"), "selected Go")
			same(get(r, "construction", "initial", "model"), nil, "unexpected model")
			x, y := get(r, "construction", "attempts").([]any), get(b, "construction", "attempts").([]any)
			same(len(x), len(y), "attempt count")
			for i := range x {
				for _, k := range []string{"masks", "fill_candidates", "candidates", "local_passed", "local_total", "rejection"} {
					same(get(x[i], k), get(y[i], k), p+" assignment "+k)
				}
				for _, k := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
					same(get(x[i], "runtime", k), get(y[i], "runtime", k), p+" caller "+k)
				}
			}
			for _, k := range []string{"traces", "finite_passed", "finite_total", "model_calls", "projection_replayed", "runtime_replayed"} {
				same(get(r, "evaluation", "runtime", k), get(b, "evaluation", "runtime", k), p+" final "+k)
			}
			for _, k := range []string{"input_separation", "construction_replayed", "new_model_calls"} {
				same(get(r, "evaluation", k), get(b, "evaluation", k), p+" evaluation "+k)
			}
		}
	}
	fmt.Println("PASS: 12 CI records on four native platforms reproduce the original partial 1/4 and complete/replay 4/4 outcomes, exact assignments and large integer values, separate local/holdout counts, same selected source and zero new model calls. Repeated platform executions are not independent programs.")
}
