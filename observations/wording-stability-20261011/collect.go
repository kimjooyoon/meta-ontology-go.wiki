package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func bytesAt(name string) []byte {
	data, err := os.ReadFile(name)
	must(err)
	return data
}

func main() {
	if len(os.Args) != 4 {
		panic("usage: go run collect.go PLAN RESULTS SUMMARY_QUERY")
	}
	var plan struct{ Runs []struct{ ID, Source, Policy string } }
	must(json.Unmarshal(bytesAt(os.Args[1]), &plan))
	_ = bytesAt(filepath.Join(os.Args[2], "COMPLETED"))
	var rows []map[string]any
	for _, spec := range plan.Runs {
		root := filepath.Join(os.Args[2], spec.ID)
		var status map[string]any
		must(json.Unmarshal(bytesAt(filepath.Join(root, "status.json")), &status))
		for _, pair := range [][2]string{{"stdout.json", "stdout_sha256"}, {"stderr-time.txt", "stderr_sha256"}} {
			digest := fmt.Sprintf("%x", sha256.Sum256(bytesAt(filepath.Join(root, pair[0]))))
			if status[pair[1]] != digest {
				panic("original output digest mismatch: " + spec.ID + "/" + pair[0])
			}
		}
		row := map[string]any{"id": spec.ID, "source": spec.Source, "policy": spec.Policy, "execution": status}
		out, err := exec.Command("jq", "-e", "-f", os.Args[3], filepath.Join(root, "stdout.json")).Output()
		if err == nil {
			var summary map[string]any
			must(json.Unmarshal(out, &summary))
			row["observation"] = summary
		} else {
			row["observation"] = nil
			row["record_status"] = "UNREADABLE_OUTPUT"
		}
		timing := map[string]any{}
		for line := range strings.SplitSeq(string(bytesAt(filepath.Join(root, "stderr-time.txt"))), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && (fields[0] == "real" || fields[0] == "user" || fields[0] == "sys") {
				value, err := strconv.ParseFloat(fields[1], 64)
				must(err)
				timing[fields[0]+"_seconds"] = value
			}
			if len(fields) == 5 && strings.Join(fields[1:], " ") == "maximum resident set size" {
				value, err := strconv.ParseInt(fields[0], 10, 64)
				must(err)
				timing["peak_rss_bytes"] = value
			}
		}
		row["whole_command_time"] = timing
		rows = append(rows, row)
	}
	if len(rows) != 27 {
		panic("incomplete cohort")
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	must(encoder.Encode(map[string]any{"schema": "gooo/wording-stability-observations/v1", "rows": rows}))
}
