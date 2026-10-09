package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

func load(path string) any {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value any
	if err := d.Decode(&value); err != nil {
		panic(err)
	}
	return value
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
func eq(left, right any) {
	if left != right {
		panic("original finite feedback mismatch")
	}
}
func n(value any) string { return value.(json.Number).String() }
func main() {
	if len(os.Args) != 2 {
		panic("original directory required")
	}
	root := os.Args[1]
	feedback := load(root + "/feedback-cases.json")
	holdout := load(root + "/feedback-evaluation-cases.json")
	rows := field(feedback, "cases").([]any)
	eq(len(rows), 2)
	eq(n(field(rows[0], "inputs", "Main")), "3")
	eq(n(field(rows[1], "inputs", "Main")), "-5")
	eq(n(field(rows[1], "expected", "Main")), "0")
	unseen := field(holdout, "cases").([]any)
	eq(len(unseen), 5)
	seen := map[string]bool{"3": true, "-5": true, "7": true, "9007199254740993": true}
	for _, row := range unseen {
		input := n(field(row, "inputs", "Main"))
		if seen[input] {
			panic("feedback or earlier input cannot be new holdout")
		}
		seen[input] = true
	}
	for _, file := range []string{"feedback.stdout.json", "feedback-replay.stdout.json"} {
		value := load(root + "/" + file)
		eq(field(value, "construction", "original_source_sha256"), field(load(root+"/model.stdout.json"), "construction", "original_source_sha256"))
		eq(len(field(value, "construction", "attempts").([]any)), 2)
		preparations := field(value, "construction", "initial", "preparations").([]any)
		eq(n(field(preparations[0], "generation", "report", "body_paths", "search", "selection", "local_model_predictions")), "0")
		eq(n(field(value, "evaluation", "new_model_calls")), "0")
		runtime := field(value, "evaluation", "runtime")
		eq(field(runtime, "producer_source_sha"), "366ee6ef8f9d2b9b57331dfd26b6f908c0289851")
		eq(n(field(runtime, "finite_total")), "5")
		eq(n(field(runtime, "finite_passed")), "5")
		traces := field(runtime, "traces").([]any)
		eq(len(traces), 5)
		for i, trace := range traces {
			delivery := field(trace, "deliveries").([]any)[0]
			eq(n(field(delivery, "input")), n(field(unseen[i], "inputs", "Main")))
			eq(n(field(delivery, "actual")), n(field(unseen[i], "expected", "Main")))
			eq(n(field(delivery, "expected")), n(field(unseen[i], "expected", "Main")))
			eq(field(delivery, "passed"), true)
		}
	}
	value := load(root + "/feedback-replay.stdout.json")
	eq(field(value, "generated_now"), false)
	eq(field(value, "evaluation", "construction_replayed"), true)
	fmt.Println("one consumed original counterexample; unchanged source, deterministic2 attempts, fresh5/5, saved5/5 and zero new inference verified")
}
