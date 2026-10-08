package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type selection struct {
	Order      int `json:"order"`
	Mask       int `json:"selected_mask"`
	Attempts   int `json:"attempts"`
	Cases      int `json:"passed_cases"`
	Fields     int `json:"passed_fields"`
	ModelCalls int `json:"model_calls"`
}

func main() {
	compiler := flag.String("compiler", "", "source-bound compiler executable")
	input := flag.String("input", "", "source export observation directory")
	out := flag.String("out", "", "new finite observation directory")
	flag.Parse()
	if *compiler == "" || *input == "" || *out == "" {
		panic("compiler, input and out required")
	}
	must(os.Mkdir(*out, 0755))
	var rows []selection
	for order := range 8 {
		name := filepath.Join(*input, fmt.Sprintf("order-%d.gooo", order))
		raw, err := exec.Command(*compiler, "body-codegen", "--json", "--activity", "Classify", name).Output()
		must(err)
		must(os.WriteFile(filepath.Join(*out, fmt.Sprintf("order-%d.json", order)), raw, 0644))
		var generation struct {
			Report struct {
				Assembly struct {
					Mask        int               `json:"selected_mask"`
					Attempts    []json.RawMessage `json:"attempts"`
					Passed      int               `json:"passed"`
					Total       int               `json:"total"`
					Fields      int               `json:"fields_passed"`
					FieldsTotal int               `json:"fields_total"`
					Calls       int               `json:"model_calls"`
					Cases       []struct {
						Passed bool `json:"passed"`
						Fields []struct {
							Expected string `json:"expected"`
							Actual   string `json:"actual"`
							Passed   bool   `json:"passed"`
						} `json:"fields"`
					} `json:"cases"`
				} `json:"record_assembly"`
			} `json:"report"`
		}
		must(json.Unmarshal(raw, &generation))
		a := generation.Report.Assembly
		if a.Mask != 7^order || a.Passed != 5 || a.Total != 5 || a.Fields != 15 || a.FieldsTotal != 15 || a.Calls != 0 {
			panic("selection did not agree with supplied expected mask")
		}
		cases, fields := 0, 0
		for _, c := range a.Cases {
			if !c.Passed {
				panic("failed case")
			}
			cases++
			for _, f := range c.Fields {
				if !f.Passed || f.Expected != f.Actual {
					panic("raw field mismatch")
				}
				fields++
			}
		}
		if cases != a.Passed || fields != a.Fields {
			panic("raw counts disagree")
		}
		rows = append(rows, selection{order, a.Mask, len(a.Attempts), cases, fields, a.Calls})
	}
	raw, err := json.MarshalIndent(rows, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(*out, "summary.json"), append(raw, '\n'), 0644))
	fmt.Println(string(raw))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
