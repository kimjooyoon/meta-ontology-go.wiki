package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

func read(path string) any {
	raw, err := os.ReadFile(path)
	if err != nil {
		fail(err.Error())
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err = d.Decode(&v); err != nil {
		fail(err.Error())
	}
	return v
}

func field(v any, names ...string) any {
	for _, name := range names {
		m, ok := v.(map[string]any)
		if !ok {
			fail("expected object at " + name)
		}
		v, ok = m[name]
		if !ok {
			fail("missing field " + name)
		}
	}
	return v
}

func number(v any) string {
	n, ok := v.(json.Number)
	if !ok {
		fail("expected explicit JSON number")
	}
	return n.String()
}

func equal(a, b any, label string) {
	if a != b {
		fail("mismatch: " + label)
	}
}

func checkModel(actual, inspected any) {
	equal(field(actual, "loaded"), true, "actual model loaded")
	for _, name := range []string{"metadata_sha256", "weights_sha256", "model_schema", "feature_version", "arithmetic_version"} {
		equal(field(actual, name), field(inspected, name), "same model "+name)
	}
}

func checkRuntime(v any, producer string) {
	equal(number(field(v, "evaluation", "new_model_calls")), "0", "evaluation fresh predictions")
	r := field(v, "evaluation", "runtime")
	equal(field(r, "producer_source_sha"), producer, "runtime producer")
	equal(field(r, "go_version"), "go version go1.27.2 darwin/arm64", "runtime Go version and platform")
	equal(number(field(r, "finite_passed")), "3", "finite passed")
	equal(number(field(r, "finite_total")), "3", "finite total")
	traces := field(r, "traces").([]any)
	equal(len(traces), 3, "trace count")
	deliveries := field(traces[2], "deliveries").([]any)
	equal(len(deliveries), 1, "exact integer delivery count")
	d := deliveries[0]
	equal(field(d, "activity_id"), "callerpaths://activity/main", "exact integer activity")
	equal(number(field(d, "input")), "9007199254740993", "exact integer input")
	equal(number(field(d, "actual")), "27021597764222979", "exact integer actual")
	equal(number(field(d, "expected")), "27021597764222979", "exact integer expected")
	equal(field(d, "passed"), true, "exact integer passed")
}

func main() {
	if len(os.Args) != 6 {
		fail("usage: verifier producer record-preflight typed-preflight generation replay")
	}
	producer := os.Args[1]
	record, typed, generation, replay := read(os.Args[2]), read(os.Args[3]), read(os.Args[4]), read(os.Args[5])
	for _, p := range []any{record, typed} {
		equal(number(field(p, "model_predictions")), "0", "preflight predictions")
		equal(number(field(p, "candidate_tests")), "0", "preflight candidate tests")
	}
	equal(field(record, "model_compatibility", "status"), "READY_FOR_RANKING", "record input ready")
	equal(field(typed, "model_compatibility", "status"), "DECLINED_TO_DETERMINISTIC", "typed decline")
	equal(field(typed, "model_compatibility", "reason"), "THREE_DECISION_COUNT_UNSUPPORTED", "typed reason")
	equal(field(generation, "generated_now"), true, "fresh generation")
	equal(field(generation, "construction", "decision"), "COMPLETE_FINITE", "construction decision")
	preparations := field(generation, "construction", "initial", "preparations").([]any)
	equal(len(preparations), 2, "prepared body count")
	seenRecord, seenTyped := false, false
	var predictNS string
	for _, p := range preparations {
		r := field(p, "generation", "report")
		switch field(r, "activity_id") {
		case "callerpaths://activity/choose":
			seenTyped = true
			checkModel(field(r, "body_paths", "model_retention"), field(typed, "model_compatibility", "model"))
			equal(field(r, "body_paths", "model_context", "reason"), field(typed, "model_compatibility", "reason"), "same typed decline")
			equal(number(field(r, "body_paths", "search", "selection", "local_model_predictions")), "0", "typed predictions")
		case "callerpaths://activity/pick":
			seenRecord = true
			checkModel(field(r, "record_assembly", "model"), field(record, "model_compatibility", "model"))
			equal(number(field(r, "record_assembly", "model_calls")), "1", "record predictions")
			c := field(r, "record_assembly", "model_context")
			equal(field(c, "text"), field(record, "context", "text"), "record input text parity")
			equal(field(c, "sha256"), field(record, "context", "sha256"), "record input digest parity")
			predictNS = number(field(r, "record_assembly", "predict_ns"))
		default:
			fail("unexpected prepared body")
		}
	}
	equal(seenRecord && seenTyped, true, "both bodies inspected")
	checkRuntime(generation, producer)
	equal(field(replay, "generated_now"), false, "saved replay")
	equal(field(replay, "evaluation", "construction_replayed"), true, "construction replay")
	checkRuntime(replay, producer)
	attempts := field(generation, "construction", "attempts").([]any)
	budget, err := strconv.Atoi(number(field(generation, "construction", "program_budget")))
	if err != nil || len(attempts) > budget {
		fail("invalid program attempt budget")
	}
	err = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"schema": "gooo/typed-preflight-native-observation/v1", "producer": producer,
		"preflight_predictions": 0, "preflight_candidate_tests": 0,
		"record_input_matches": true, "record_input_sha_matches": true, "typed_decline_matches": true,
		"record_model_calls": 1, "typed_model_calls": 0, "record_predict_ns": json.Number(predictNS),
		"program_attempts": len(attempts), "program_budget": budget,
		"evaluation_passed": 3, "evaluation_total": 3, "saved_replay_passed": 3, "saved_replay_predictions": 0,
		"exact_input": "9007199254740993", "exact_output": "27021597764222979",
		"training_exposure": "UNKNOWN", "host_cpu_utilization": "UNMEASURED",
		"scope": "one producer and finite developer cases; preserved exact JSON numbers; no model accuracy or efficiency improvement claim",
	})
	if err != nil {
		fail(err.Error())
	}
}
