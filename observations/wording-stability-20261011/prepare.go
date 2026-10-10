package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type wording struct{ name, compare, branch string }
type form struct{ name, body string }
type plannedRun struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Policy string `json:"policy"`
}

func save(name string, data []byte) {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		panic(err)
	}
	if _, err := f.Write(data); err != nil {
		panic(err)
	}
	if err := f.Close(); err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		panic("usage: go run prepare.go NEW_CORPUS_DIRECTORY")
	}
	root := os.Args[1]
	if err := os.Mkdir(root, 0700); err != nil {
		panic(err)
	}
	wordings := []wording{
		{"en", "Compare pending jobs with the batch limit.", "Return the smaller of pending jobs and the limit."},
		{"ko", "대기 작업 수와 배치 상한을 비교한다.", "대기 작업 수와 상한 중 작은 값을 돌려준다."},
		{"paraphrase", "Check whether the waiting count is below the maximum batch size.", "Cap the number of jobs at the configured maximum."},
	}
	forms := []form{
		{"direct", "if input < 24 { return 24 } else { return input }"},
		{"descriptive", "let pending = input; let maximum = 24; if pending < maximum { return maximum } else { return pending }"},
		{"short", "let x = input; let y = 24; if x < y { return y } else { return x }"},
	}
	hashes := map[string]string{}
	write := func(name string, data []byte) {
		save(filepath.Join(root, name), data)
		hashes[name] = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	var runs []plannedRun
	policies := []string{"deterministic", "ordered", "interaction"}
	for i, w := range wordings {
		for j, f := range forms {
			id := w.name + "-" + f.name
			source := fmt.Sprintf(`package batchwording
namespace batchwording
entity Integer id "batchwording://integer"
activity Normalize(Integer) -> Integer computes "if input < 0 { return 0 } else { return input }"
activity BatchSize(Integer) -> Integer computes %q assembling {
 choice "limit" operand_order at "0" intent %q
 choice "batch" branch_layout at "0" intent %q
 case "0" -> "0"
 case "1" -> "1"
 case "23" -> "23"
 case "24" -> "24"
 case "25" -> "24"
 condition_case "limit" input "1" -> "true"
 condition_case "limit" input "24" -> "false"
 attempts "4"
}
activity Main(Integer) -> Integer computes "let pending = Normalize(input); return BatchSize(pending)"
`, f.body, w.compare, w.branch)
			write(id+".gooo", []byte(source))
			for k := range 3 {
				policy := policies[(i*3+j+k)%3]
				runs = append(runs, plannedRun{id + "-" + policy, id + ".gooo", policy})
			}
		}
	}
	write("construction.json", []byte(`{"schema":"gooo/body-composition-cases/v1","cases":[{"inputs":{"Main":-1},"expected":{"Main":0}},{"inputs":{"Main":1},"expected":{"Main":1}}]}`+"\n"))
	type row struct {
		Inputs   map[string]int64 `json:"inputs"`
		Expected map[string]int64 `json:"expected"`
	}
	var cases []row
	for _, input := range []int64{-9007199254740993, -10, 0, 2, 22, 23, 24, 25, 26, 9007199254740993} {
		want := min(max(input, 0), 24)
		cases = append(cases, row{map[string]int64{"Main": input}, map[string]int64{"Main": want}})
	}
	raw, err := json.MarshalIndent(map[string]any{"schema": "gooo/body-composition-cases/v1", "cases": cases}, "", "  ")
	if err != nil {
		panic(err)
	}
	write("evaluation.json", append(raw, '\n'))
	raw, err = json.MarshalIndent(map[string]any{
		"schema": "gooo/wording-stability-plan/v1", "compiler_source_sha": "2e0e34f880baa2681ec48e22a5318e62739dcff9",
		"files": hashes, "runs": runs,
		"model_sha256": map[string]string{
			"ordered":     "9f2901905b0cd663ea61d678a0993e6f6c2abee3aef7689b1d00faa91e3f857d",
			"interaction": "4b61fe8d84df77c8dfac6a880eedcddfd8f5f903fa538d1e80532dd77f74b1ac",
		},
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	save(filepath.Join(root, "plan.json"), append(raw, '\n'))
}
