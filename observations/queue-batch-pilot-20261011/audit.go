// Read saved observations only. This program never calls a model or compiler.
package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type caseResult struct {
	Input, Expected, Actual int64
	Passed                  bool
}

type attempt struct {
	Mask    int          `json:"choice_mask"`
	Passed  int          `json:"training_cases_passed"`
	Total   int          `json:"training_cases_total"`
	Results []caseResult `json:"case_results"`
}

type paths struct {
	Native []caseResult `json:"native_case_results"`
	Search struct {
		Attempts  []attempt
		Selection struct {
			Calls int `json:"local_model_predictions"`
		}
	}
	Conditions struct {
		Declared, Passed int
		Results          []struct {
			Case struct {
				Input    int64
				Expected bool
			}
			Observation struct{ Reached, Value bool }
			Passed      bool
		}
	}
	Ranking *struct {
		Calls     int   `json:"local_model_predictions"`
		PredictNS int64 `json:"predict_ns"`
	} `json:"declared_contract_ranking"`
	Progress []struct {
		Search struct {
			Calls int `json:"new_local_model_predictions"`
		}
	} `json:"declared_contract_progress"`
}

type receipt struct {
	Generated    bool `json:"generated_now"`
	Construction struct {
		Decision   string
		SourceHash string `json:"original_source_sha256"`
		Initial    struct {
			SelectedHash string `json:"selected_source_sha256"`
			Model        struct {
				Artifact string `json:"artifact_sha256"`
			}
			Preparations []struct {
				Generation struct {
					Report struct {
						Paths paths `json:"body_paths"`
					}
				}
			}
		}
	}
	Evaluation struct {
		Replayed bool `json:"construction_replayed"`
		Calls    int  `json:"new_model_calls"`
		Runtime  struct {
			Passed   int    `json:"finite_passed"`
			Total    int    `json:"finite_total"`
			Calls    int    `json:"model_calls"`
			Producer string `json:"producer_source_sha"`
			Traces   []struct {
				Index      int `json:"case_index"`
				Deliveries []caseResult
			}
		}
	}
}

type row struct {
	Name         string  `json:"name"`
	Passed       int     `json:"native_passed"`
	Total        int     `json:"native_total"`
	Attempts     int     `json:"recorded_local_attempts"`
	NewCalls     int     `json:"new_model_calls"`
	PredictionNS int64   `json:"new_prediction_ns"`
	RealSeconds  float64 `json:"process_real_seconds"`
	CPUSeconds   float64 `json:"process_cpu_seconds"`
	MaxRSS       int64   `json:"max_rss_bytes"`
}

func require(ok bool, message string) {
	if !ok {
		panic(message)
	}
}

func read(path string) []byte {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		f, openErr := os.Open(path + ".gz")
		if openErr != nil {
			panic(openErr)
		}
		defer f.Close()
		reader, zipErr := gzip.NewReader(f)
		if zipErr != nil {
			panic(zipErr)
		}
		defer reader.Close()
		b, err = io.ReadAll(reader)
	}
	if err != nil {
		panic(err)
	}
	return b
}

func clamp(input, limit int64) int64 {
	if input < 0 {
		return 0
	}
	if input > limit {
		return limit
	}
	return input
}

func main() {
	require(len(os.Args) == 2, "usage: go run audit.go <observation-directory>")
	root := os.Args[1]
	inputs := []int64{-9007199254740993, 0, 2, 15, 16, 17, 31, 32, 33, 9007199254740993}
	rows := make([]row, 0, 6)
	for _, limit := range []int64{16, 32} {
		original := read(filepath.Join(root, fmt.Sprintf("batch%d.gooo", limit)))
		digest := fmt.Sprintf("sha256:%x", sha256.Sum256(original))
		var selected string
		for _, mode := range []string{"deterministic", "model", "replay"} {
			name := fmt.Sprintf("batch%d-%s", limit, mode)
			require(strings.TrimSpace(string(read(filepath.Join(root, "results", name+".exit")))) == "0", name+" exit")
			var r receipt
			err := json.Unmarshal(read(filepath.Join(root, "results", name+".json")), &r)
			if err != nil {
				panic(err)
			}
			require(r.Construction.SourceHash == digest && r.Construction.Decision == "COMPLETE_FINITE", name+" source/completion")
			require(len(r.Construction.Initial.Preparations) == 1, name+" preparation count")
			p := r.Construction.Initial.Preparations[0].Generation.Report.Paths
			require(len(p.Native) == 4 && p.Conditions.Declared == 2 && p.Conditions.Passed == 2 && len(p.Conditions.Results) == 2, name+" declared cases")
			localInputs := []int64{0, 1, limit, limit + 1}
			for i, c := range p.Native {
				require(c.Input == localInputs[i] && c.Expected == clamp(c.Input, limit) && c.Actual == c.Expected && c.Passed, name+" local output")
			}
			for i, c := range p.Conditions.Results {
				wantInput := int64(1)
				if i == 1 {
					wantInput = limit
				}
				require(c.Case.Input == wantInput && c.Case.Expected == (wantInput < limit) && c.Observation.Reached && c.Observation.Value == c.Case.Expected && c.Passed, name+" condition")
			}
			require(len(p.Search.Attempts) > 0, name+" no attempted candidate")
			for _, a := range p.Search.Attempts {
				require(a.Mask >= 0 && a.Mask < 4 && a.Total == 4 && len(a.Results) == 4, name+" attempted scope")
				passed := 0
				for i, c := range a.Results {
					predicate := c.Input < limit
					if a.Mask&1 != 0 {
						predicate = limit < c.Input
					}
					if a.Mask&2 != 0 {
						predicate = !predicate
					}
					actual := c.Input
					if predicate {
						actual = limit
					}
					require(c.Input == localInputs[i] && c.Expected == clamp(c.Input, limit) && c.Actual == actual && c.Passed == (actual == c.Expected), name+" candidate arithmetic")
					if c.Passed {
						passed++
					}
				}
				require(a.Passed == passed, name+" candidate count")
			}
			if mode == "deterministic" {
				selected = r.Construction.Initial.SelectedHash
			}
			require(selected == r.Construction.Initial.SelectedHash, name+" different selected source")
			require(r.Generated == (mode != "replay") && r.Evaluation.Replayed == (mode == "replay"), name+" replay state")
			require(r.Evaluation.Calls == 0 && r.Evaluation.Runtime.Calls == 0, name+" evaluation inference")
			runtime := r.Evaluation.Runtime
			require(runtime.Producer == "8a759cba557b6c6e22aeea57040e8e1c69e6ec68" && runtime.Passed == 10 && runtime.Total == 10 && len(runtime.Traces) == 10, name+" native scope")
			for i, trace := range runtime.Traces {
				require(trace.Index == i && len(trace.Deliveries) == 1, name+" delivery count")
				c := trace.Deliveries[0]
				require(c.Input == inputs[i] && c.Expected == clamp(inputs[i], limit) && c.Actual == c.Expected && c.Passed, name+" exact int64 output")
			}
			summary := row{Name: name, Passed: 10, Total: 10, Attempts: len(p.Search.Attempts)}
			if mode != "deterministic" {
				require(r.Construction.Initial.Model.Artifact == "sha256:aa81790884cd21ac9dd435fe5cf14b604cdd658f514f6460a526fc858ae07ab1" && p.Ranking != nil && p.Ranking.Calls == 1, name+" model identity")
				for _, progress := range p.Progress {
					require(progress.Search.Calls == 0, name+" extra inference")
				}
				if mode == "model" {
					summary.NewCalls = 1
					summary.PredictionNS = p.Ranking.PredictNS
				}
			} else {
				require(p.Ranking == nil && p.Search.Selection.Calls == 0, name+" deterministic inference")
			}
			lines := strings.Split(string(read(filepath.Join(root, "results", name+".stderr"))), "\n")
			var user, sys float64
			n, err := fmt.Sscanf(strings.TrimSpace(lines[0]), "%f real %f user %f sys", &summary.RealSeconds, &user, &sys)
			require(err == nil && n == 3, name+" process time")
			n, err = fmt.Sscanf(strings.TrimSpace(lines[1]), "%d maximum resident set size", &summary.MaxRSS)
			require(err == nil && n == 1, name+" process memory")
			summary.CPUSeconds = user + sys
			rows = append(rows, summary)
		}
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(rows); err != nil {
		panic(err)
	}
}
