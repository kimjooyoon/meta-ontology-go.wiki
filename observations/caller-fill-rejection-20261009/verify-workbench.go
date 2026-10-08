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
func require(ok bool, why string) {
	if !ok {
		panic(why)
	}
}
func read(path string) []byte { b, e := os.ReadFile(path); check(e); return b }
func exact(b []byte) map[string]any {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v map[string]any
	check(d.Decode(&v))
	return v
}
func main() {
	root, local := os.Args[1], os.Args[2]
	loop := exact(read(filepath.Join(root, "ci-fill-rejection/joint-loop.json")))
	rounds := loop["rounds"].([]any)
	require(len(rounds) == 5, "round count")
	var attempts, rejected, native int64
	for _, v := range rounds {
		row := v.(map[string]any)
		s, e := workbench.ReadSnapshot(read(filepath.Join(root, "ci-fill-rejection", row["result"].(string))))
		check(e)
		require(s.Joint != nil && s.Joint.NewModelCalls == 0, "round accounting")
		attempts += s.Joint.ProgramAttempts
		rejected += s.Joint.RejectedAttempts
		native += s.Joint.NativeProgramAttempts
		for _, o := range s.Joint.Initial {
			require(o.Consistent, "initial assignment counts")
		}
	}
	require(attempts == 13 && rejected == 5 && native == 8, "attempt totals")
	s, e := workbench.ReadSnapshot(read(filepath.Join(root, "ci-fill-rejection/holdout-result.json")))
	check(e)
	require(s.Passed == 4 && s.Total == 4 && s.Joint.Replayed && s.Joint.NewModelCalls == 0 && s.Joint.ProgramAttempts == 5 && s.Joint.RejectedAttempts == 2, "final holdout")
	initial := exact(read("examples/caller-fill-rejection/initial-cases.json"))
	evaluation := exact(read("examples/caller-fill-rejection/evaluation-cases.json"))
	retained := exact(read(filepath.Join(root, "ci-fill-rejection/round-0-feedback-cases.json")))
	require(reflect.DeepEqual(append(initial["cases"].([]any), evaluation["cases"].([]any)...), retained["cases"]), "counterexample changed")
	require(bytes.Equal(read("examples/caller-fill-rejection/source.gooo"), read(filepath.Join(root, "ci-fill-rejection/source.gooo"))), "source changed")
	a := exact(read(filepath.Join(root, "ci-fill-rejection/holdout-result.json")))
	b := exact(read(filepath.Join(local, "workbench-loop/holdout-result.json")))
	require(a["construction"].(map[string]any)["selected_source"] == b["construction"].(map[string]any)["selected_source"], "selected source differs")
	runtime := func(v map[string]any) map[string]any {
		return v["evaluation"].(map[string]any)["runtime"].(map[string]any)
	}
	require(reflect.DeepEqual(runtime(a)["traces"], runtime(b)["traces"]), "exact final traces differ")
	fmt.Println("PASS: 5 rounds; 13 attempts = 5 rejected + 8 native; original source/counterexample preserved; final 4/4 exact traces and selected source match macOS; saved replay has zero new inference")
}
