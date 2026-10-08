package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	workbench "github.com/kimjooyoon/gooo-ecosystem-workbench"
	"os"
	"path/filepath"
	"reflect"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func read(path string) []byte { b, e := os.ReadFile(path); check(e); return b }
func exact(raw []byte) any {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	check(d.Decode(&v))
	return v
}
func require(ok bool, why string) {
	if !ok {
		panic(why)
	}
}
func obj(raw []byte) map[string]any { return exact(raw).(map[string]any) }
func main() {
	root := os.Args[1]
	local := os.Args[2]
	loop := obj(read(filepath.Join(root, "ci-source-fill/joint-loop.json")))
	rounds := loop["rounds"].([]any)
	require(len(rounds) == 4, "round count")
	var attempts int64
	for _, v := range rounds {
		row := v.(map[string]any)
		s, err := workbench.ReadSnapshot(read(filepath.Join(root, "ci-source-fill", row["result"].(string))))
		check(err)
		require(s.Joint != nil && s.Joint.NewModelCalls == 0, "round identity")
		attempts += s.Joint.ProgramAttempts
	}
	require(attempts == 7, "attempt count")
	s, err := workbench.ReadSnapshot(read(filepath.Join(root, "ci-source-fill/holdout-result.json")))
	check(err)
	require(s.Passed == 4 && s.Total == 4 && s.Joint.Replayed && s.Joint.FillHoldoutPassed == 1, "final cases")
	initial := obj(read("examples/caller-source-fill/initial-cases.json"))
	evaluation := obj(read("examples/caller-source-fill/evaluation-cases.json"))
	retained := obj(read(filepath.Join(root, "ci-source-fill/round-0-feedback-cases.json")))
	expected := append(initial["cases"].([]any), evaluation["cases"].([]any)...)
	require(reflect.DeepEqual(expected, retained["cases"]), "counterexample changed")
	require(bytes.Equal(read("examples/caller-source-fill/source.gooo"), read(filepath.Join(root, "ci-source-fill/source.gooo"))), "source changed")
	for _, pair := range [][2]string{{"ci-source-fill/holdout-result.json", "workbench-loop/holdout-result.json"}, {"ci-source-fill-model.json", "mixed-model.json"}} {
		ciRaw, localRaw := read(filepath.Join(root, pair[0])), read(filepath.Join(local, pair[1]))
		s, err := workbench.ReadSnapshot(ciRaw)
		check(err)
		require(s.Passed == 4 && s.Total == 4 && s.Joint.ProgramAttempts == 3 && s.Joint.NewModelCalls == 0, "model or replay counts")
		c, l := obj(ciRaw), obj(localRaw)
		require(c["construction"].(map[string]any)["selected_source"] == l["construction"].(map[string]any)["selected_source"], "selected source differs")
		runtime := func(v map[string]any) map[string]any {
			return v["evaluation"].(map[string]any)["runtime"].(map[string]any)
		}
		require(reflect.DeepEqual(runtime(c)["traces"], runtime(l)["traces"]), "exact final observations differ")
	}
	model := obj(read(filepath.Join(root, "ci-source-fill-model.json")))["construction"].(map[string]any)["initial"].(map[string]any)
	retainedModel := model["model"].(map[string]any)
	require(retainedModel["metadata_sha256"] == "3c68205a660695103712e2115ce90accd298b406dced8ad5ad5c9b84bab0a202" && retainedModel["weights_sha256"] == "76f68845a03ed8c8bc261a57c919e96dcdd352d3c35bcdaeb3d9b51a88975c6f", "model identity")
	calls := 0
	for _, step := range model["preparations"].([]any) {
		report := step.(map[string]any)["generation"].(map[string]any)["report"].(map[string]any)
		if a, ok := report["record_assembly"].(map[string]any); ok {
			n, e := a["model_calls"].(json.Number).Int64()
			check(e)
			calls += int(n)
		}
		if a, ok := report["body_fill"].(map[string]any); ok {
			require(a["local_model_predictions"] == json.Number("0"), "unexpected fill model")
		}
	}
	require(calls == 1, "fresh model count")
	for _, pair := range [][2]string{{"public-budget-reuse.json", "budget-3.json"}, {"public-mixed-reuse.json", "mixed-model.json"}} {
		reused := obj(read(filepath.Join(local, pair[0])))["runtime"].(map[string]any)
		selected := obj(read(filepath.Join(local, pair[1])))["evaluation"].(map[string]any)["runtime"].(map[string]any)
		require(reflect.DeepEqual(reused["traces"], selected["traces"]) && reused["model_calls"] == json.Number("0"), "ordinary public-CLI reuse differs")
	}
	fmt.Println("PASS: exact final values and selected sources match local runs; original counterexample retained; 4 rounds / 7 combinations; mixed 3 combinations / 1 initial model prediction; replay zero new inference")
	fmt.Println("PASS: both selected ordinary sources reproduce the same exact traces in the installed public 0.6.13 CLI, zero runtime model calls")
}
