// Read retained records only. No model, compiler, search, training or network calls.
package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type object = map[string]any

func require(ok bool, label string) {
	if !ok {
		panic(label)
	}
}

func read(dir, name string) object {
	f, err := os.Open(filepath.Join(dir, name))
	if os.IsNotExist(err) {
		f, err = os.Open(filepath.Join(dir, name+".gz"))
	}
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var input io.Reader = f
	if strings.HasSuffix(f.Name(), ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			panic(err)
		}
		defer z.Close()
		input = z
	}
	d := json.NewDecoder(input)
	d.UseNumber()
	var out object
	if err := d.Decode(&out); err != nil {
		panic(err)
	}
	return out
}

func at(v any, keys ...string) any {
	for _, key := range keys {
		v = v.(object)[key]
	}
	return v
}
func num(v any) int64 {
	n, err := strconv.ParseInt(string(v.(json.Number)), 10, 64)
	if err != nil {
		panic(err)
	}
	return n
}
func list(v any) []any { return v.([]any) }
func body(v object) object {
	return at(list(at(v, "construction", "initial", "steps"))[0], "generation", "report", "body_paths").(object)
}
func hashFile(dir, name, want string) {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		panic(err)
	}
	require(fmt.Sprintf("%x", sha256.Sum256(b)) == want, name+" hash")
}

func timing(dir, name string) object {
	b, err := os.ReadFile(filepath.Join(dir, name+".stderr-time.txt"))
	if err != nil {
		panic(err)
	}
	out := object{}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		if f[0] == "real" || f[0] == "user" || f[0] == "sys" {
			value, err := strconv.ParseFloat(f[1], 64)
			if err != nil {
				panic(err)
			}
			out[f[0]+"_seconds"] = value
		}
		if strings.Contains(line, "maximum resident set size") {
			value, err := strconv.ParseInt(f[0], 10, 64)
			if err != nil {
				panic(err)
			}
			out["time_reported_max_rss_bytes"] = value
		}
	}
	require(len(out) == 4, name+" complete resource record")
	return out
}

func main() {
	dir := "."
	if len(os.Args) == 2 {
		dir = os.Args[1]
	}
	c := read(dir, "context.stdout.json")
	m, f, r := read(dir, "model.stdout.json"), read(dir, "fixed.stdout.json"), read(dir, "replay.stdout.json")
	v := read(dir, "version.json")
	require(at(v, "compiler_source_sha") == "c96aaee02d35f50b591fd930309550f3d85d2691", "observed compiler")
	require(at(v, "source_status") == "CLEAN_VCS" && at(v, "go_version") == "go1.27.2", "clean compiler identity")
	require(at(v, "decision_runtime", "version") == "v0.2.40-experimental" && at(v, "decision_runtime", "replaced") == false, "released SDK")
	hashFile(dir, "example.gooo", "8775f9e0f88813e3342faa0fa9c2132e32f70c11f36956e2984853cfba3cef62")
	require(num(c["model_predictions"]) == 0 && num(c["candidate_tests"]) == 0, "inspection does no inference or search")
	require(at(c, "model_compatibility", "status") == "READY_FOR_RANKING", "preflight compatibility")
	p := body(m)
	rank := p["declared_contract_ranking"]
	require(at(p, "model_retention", "artifact_sha256") == "sha256:74abb7c3d8bbc1fa90be22f48cf26cef5e00cbd72cbb8f8689293ce6888a5d37", "public model identity")
	require(num(at(p, "model_retention", "resident_tensor_bytes")) == 76136, "model tensor bytes")
	require(num(at(rank, "local_model_predictions")) == 1 && num(at(rank, "predict_ns")) == 127208, "original one prediction")
	inputs, hashes := list(at(c, "context", "inputs")), list(at(rank, "source_feature_sha256"))
	require(len(inputs) == 2, "two choice inputs")
	for i, input := range inputs {
		require(at(input, "input_sha256") == "sha256:"+hashes[i].(string), "inspection/ranking same inputs")
	}
	progress := list(p["declared_contract_progress"])
	require(len(progress) == 5, "initial plus four progress records")
	for i, step := range progress {
		require(at(step, "initial_ranking_sha256") == at(rank, "ranking_sha256"), "retained ranking")
		require(num(at(step, "search", "cumulative_attempts")) == int64(i), "progress sequence")
		require(num(at(step, "search", "new_local_model_predictions")) == 0, "no new progress prediction")
	}
	attempts := list(at(p, "search", "attempts"))
	require(len(attempts) == 4, "four model local candidates")
	first := attempts[0]
	require(at(first, "status") == "CONDITION_REJECTED" && num(at(first, "training_cases_passed")) == 8 && num(at(first, "training_cases_total")) == 8, "first output pass still rejected")
	conditions := list(at(first, "condition_results"))
	passed := 0
	for _, condition := range conditions {
		if at(condition, "passed") == true {
			passed++
		}
	}
	require(len(conditions) == 3 && passed == 1, "first conditions 1/3")
	require(num(at(body(f), "search", "evaluated_candidates")) == 1 && num(at(body(f), "search", "selection", "local_model_predictions")) == 0, "fixed single candidate and no prediction")
	rows := []object{}
	for i, output := range []object{m, f, r} {
		name := []string{"model", "fixed", "replay"}[i]
		exit, err := os.ReadFile(filepath.Join(dir, name+".exit"))
		require(err == nil && strings.TrimSpace(string(exit)) == "0", name+" exit")
		require(num(at(body(output), "conditions", "passed")) == 3 && num(at(body(output), "conditions", "declared")) == 3, name+" selected source conditions")
		require(len(list(at(output, "construction", "attempts"))) == 1, name+" retained caller attempt")
		require(num(at(output, "evaluation", "runtime", "finite_passed")) == 8 && num(at(output, "evaluation", "runtime", "finite_total")) == 8, name+" native output count")
		require(num(at(output, "evaluation", "input_separation", "construction_inputs")) == 8 && num(at(output, "evaluation", "input_separation", "other_inputs")) == 0, "no separate evaluation inputs")
		traces := list(at(output, "evaluation", "runtime", "traces"))
		require(len(traces) == 8, "eight native traces")
		for _, trace := range traces {
			d := list(at(trace, "deliveries"))
			require(len(d) == 1, "one delivery")
			delivery := d[0]
			x := num(at(delivery, "input"))
			want := x - 67
			if x >= 67 {
				want = 67 - x
			}
			require(num(at(delivery, "actual")) == want && num(at(delivery, "expected")) == want && at(delivery, "passed") == true, "native distance calculation")
		}
		rows = append(rows, object{"mode": name, "native_passed": 8, "native_total": 8, "resources": timing(dir, name)})
	}
	require(r["generated_now"] == false && at(r, "evaluation", "construction_replayed") == true && num(at(r, "evaluation", "new_model_calls")) == 0, "model-free saved replay")
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(object{"status": "PASS", "scope": "read-only consistency audit of one previously evaluated example; no fresh generalization or speedup evidence", "compiler_source_sha": v["compiler_source_sha"], "model_calls": 1, "model_predict_ns": 127208, "local_candidates_model": 4, "local_candidates_fixed": 1, "first_model_outputs": "8/8", "first_model_conditions": "1/3", "rows": rows}); err != nil {
		panic(err)
	}
}
