// Recount the captured values against the separate expected-input file.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

func read(filename string, target any) {
	f, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.UseNumber()
	if err = d.Decode(target); err != nil {
		panic(err)
	}
}

type runtimeObservation struct {
	Calls  int `json:"model_calls"`
	Passed int `json:"finite_passed"`
	Total  int `json:"finite_total"`
	Traces []struct {
		Index      int `json:"case_index"`
		Deliveries []struct {
			ID       string `json:"activity_id"`
			Input    any    `json:"input"`
			Actual   any    `json:"actual"`
			Expected any    `json:"expected"`
		} `json:"deliveries"`
	} `json:"traces"`
}
type program struct {
	Construction struct {
		Source   string `json:"selected_source"`
		Attempts []any  `json:"attempts"`
		Initial  struct {
			Preparations []struct {
				Generation struct {
					Report struct {
						Assembly struct {
							Calls   int   `json:"model_calls"`
							Predict int64 `json:"predict_ns"`
						} `json:"record_assembly"`
					} `json:"report"`
				} `json:"generation"`
			} `json:"preparations"`
		} `json:"initial"`
	} `json:"construction"`
	Evaluation struct {
		Runtime runtimeObservation `json:"runtime"`
		Calls   int                `json:"new_model_calls"`
	} `json:"evaluation"`
}

func observe(root, mode string, expectedRounds, wantAttempts, wantCalls int) string {
	var loop struct {
		Stop   string `json:"stop_reason"`
		Rounds []struct {
			Budget   int    `json:"program_budget"`
			Attempts int    `json:"program_attempts"`
			Passed   int    `json:"evaluation_passed"`
			Total    int    `json:"evaluation_total"`
			Action   string `json:"action"`
			Next     int    `json:"proposed_program_budget"`
			Elapsed  int64  `json:"construction_elapsed_ns"`
			Result   string `json:"result"`
		} `json:"rounds"`
	}
	read(filepath.Join(root, "joint-loop.json"), &loop)
	var cases struct {
		Cases []struct {
			Inputs   map[string]any `json:"inputs"`
			Expected map[string]any `json:"expected"`
		} `json:"cases"`
	}
	read(filepath.Join(root, "evaluation-cases.json"), &cases)
	if loop.Stop != "observe-new-inputs" || len(loop.Rounds) != expectedRounds || len(cases.Cases) != 7 {
		panic("loop identity differs")
	}
	totalAttempts, totalCalls := 0, 0
	var elapsed, predict int64
	var source string
	for i, round := range loop.Rounds {
		var p program
		read(filepath.Join(root, round.Result), &p)
		if round.Budget != 1<<i || round.Attempts != len(p.Construction.Attempts) || p.Evaluation.Calls != 0 || p.Evaluation.Runtime.Calls != 0 || len(p.Evaluation.Runtime.Traces) != 7 {
			panic("round differs")
		}
		matched := 0
		seen := map[int]bool{}
		for _, trace := range p.Evaluation.Runtime.Traces {
			if trace.Index < 0 || trace.Index >= 7 || seen[trace.Index] || len(trace.Deliveries) != 1 {
				panic("case membership differs")
			}
			seen[trace.Index] = true
			d := trace.Deliveries[0]
			c := cases.Cases[trace.Index]
			if d.ID != "caller-model://activity/main" || !reflect.DeepEqual(d.Input, c.Inputs["Main"]) || !reflect.DeepEqual(d.Expected, c.Expected["Main"]) {
				panic("case values differ")
			}
			if reflect.DeepEqual(d.Actual, c.Expected["Main"]) {
				matched++
			}
		}
		if matched != p.Evaluation.Runtime.Passed || p.Evaluation.Runtime.Total != 7 || round.Passed != matched || round.Total != 7 {
			panic("counts differ")
		}
		action, next := "rerun-with-larger-program-budget", round.Budget*2
		if i == len(loop.Rounds)-1 {
			action, next = "observe-new-inputs", 0
			if matched != 7 {
				panic("final program is partial")
			}
			source = p.Construction.Source
		}
		if round.Action != action || round.Next != next {
			panic("Gooo continuation differs")
		}
		totalAttempts += round.Attempts
		elapsed += round.Elapsed
		for _, step := range p.Construction.Initial.Preparations {
			totalCalls += step.Generation.Report.Assembly.Calls
			predict += step.Generation.Report.Assembly.Predict
		}
	}
	if totalAttempts != wantAttempts || totalCalls != wantCalls {
		panic("attempt/prediction count differs")
	}
	fmt.Printf("%s: rounds=%d program_attempts=%d final_outputs=7/7 initial_predictions=%d predict_ns=%d construction_command_ns=%d\n", mode, len(loop.Rounds), totalAttempts, totalCalls, predict, elapsed)
	return source
}

func main() {
	if len(os.Args) != 4 {
		panic("provide extracted local, CI and published-binary directories")
	}
	fixed := observe(filepath.Join(os.Args[1], "fixed"), "local-fixed", 4, 15, 0)
	model := observe(filepath.Join(os.Args[1], "model"), "local-model", 1, 1, 1)
	ciFixed := observe(filepath.Join(os.Args[2], "ci-joint-fixed"), "ci-fixed", 4, 15, 0)
	ciModel := observe(filepath.Join(os.Args[2], "ci-joint-model"), "ci-model", 1, 1, 1)
	publicFixed := observe(filepath.Join(os.Args[3], "fixed"), "published-fixed", 4, 15, 0)
	publicModel := observe(filepath.Join(os.Args[3], "model"), "published-model", 1, 1, 1)
	if fixed != model || fixed != ciFixed || fixed != ciModel || fixed != publicFixed || fixed != publicModel {
		panic("selected Gooo source differs")
	}
	fmt.Println("selected Gooo source: identical across all six recorded loops")
}
