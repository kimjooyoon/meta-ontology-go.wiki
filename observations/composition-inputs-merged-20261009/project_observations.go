package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Retain trace JSON as raw bytes: no numeric conversion or oracle synthesis.
func main() {
	result := make(map[string]json.RawMessage)
	for _, path := range os.Args[1:] {
		raw, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		var envelope struct {
			InputSchema  string `json:"input_schema"`
			GeneratedNow bool   `json:"generated_now"`
			Composition  struct {
				OriginalSourceSHA string `json:"original_source_sha256"`
				GeneratedSHA      string `json:"generated_sha256"`
				Steps             []struct {
					Generation struct {
						Report struct {
							Assembly *struct {
								Passed       int `json:"passed"`
								Total        int `json:"total"`
								FieldsPassed int `json:"fields_passed"`
								FieldsTotal  int `json:"fields_total"`
								ModelCalls   int `json:"model_calls"`
							} `json:"record_assembly"`
						} `json:"report"`
					} `json:"generation"`
				} `json:"steps"`
			} `json:"composition"`
			Runtime struct {
				ProducerSourceSHA string          `json:"producer_source_sha"`
				FinitePassed      int             `json:"finite_passed"`
				FiniteTotal       int             `json:"finite_total"`
				ModelCalls        int             `json:"model_calls"`
				RuntimeReplayed   bool            `json:"runtime_replayed"`
				Traces            json.RawMessage `json:"traces"`
				InputSeparation   json.RawMessage `json:"input_separation"`
			} `json:"runtime"`
			RuntimeHistory []struct {
				FinitePassed    int  `json:"finite_passed"`
				FiniteTotal     int  `json:"finite_total"`
				ModelCalls      int  `json:"model_calls"`
				RuntimeReplayed bool `json:"runtime_replayed"`
				Build           struct {
					Started bool `json:"started"`
				} `json:"build"`
				Artifact        json.RawMessage `json:"artifact"`
				Traces          json.RawMessage `json:"traces"`
				InputSeparation json.RawMessage `json:"input_separation"`
			} `json:"runtime_history,omitempty"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			panic(err)
		}
		projected, err := json.Marshal(envelope)
		if err != nil {
			panic(err)
		}
		name := filepath.Base(path)
		if result[name] != nil {
			panic("duplicate observation label")
		}
		wrapped, err := json.Marshal(struct {
			OriginalSHA   string          `json:"original_sha256"`
			OriginalBytes int             `json:"original_bytes"`
			Observation   json.RawMessage `json:"observation"`
		}{fmt.Sprintf("sha256:%x", sha256.Sum256(raw)), len(raw), projected})
		if err != nil {
			panic(err)
		}
		result[name] = wrapped
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		panic(err)
	}
}
