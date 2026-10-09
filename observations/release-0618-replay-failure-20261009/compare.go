package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
)

type object = map[string]any

func read(path string) object {
	f, err := os.Open(path)
	check(err == nil, "open "+path)
	defer f.Close()
	d := json.NewDecoder(f)
	d.UseNumber()
	var v object
	check(d.Decode(&v) == nil, "decode "+path)
	return v
}
func at(v object, keys ...string) any {
	var x any = v
	for _, k := range keys {
		x = x.(object)[k]
	}
	return x
}
func check(ok bool, message string) {
	if !ok {
		panic(message)
	}
}
func same(a, b any, message string) { check(reflect.DeepEqual(a, b), message) }
func digest(path string) string {
	raw, err := os.ReadFile(path)
	check(err == nil, "digest "+path)
	return fmt.Sprintf("sha256:%x", sha256.Sum256(raw))
}
func observation(v object, inputPath string) {
	same(v["decision"], "OBSERVED", "decision")
	same(v["inputs_digest"], digest(inputPath), "inputs digest")
	check(v["cases_digest"] == nil, "unexpected cases digest")
	runtime := at(v, "result", "evaluation", "runtime").(object)
	same(runtime["finite_total"], json.Number("0"), "finite total")
	same(runtime["finite_passed"], json.Number("0"), "finite passed")
	same(runtime["model_calls"], json.Number("0"), "runtime model calls")
	same(at(v, "result", "evaluation", "new_model_calls"), json.Number("0"), "evaluation inference")
	entry := at(v, "result", "program", "entry", "lowered_name")
	var id any
	for _, a := range at(v, "result", "construction", "selected", "plan", "activities").([]any) {
		x := a.(object)
		if x["name"] == entry { id = x["id"] }
	}
	check(id != nil, "entry identity")
	var actual []any
	for _, t := range runtime["traces"].([]any) {
		for _, d := range t.(object)["deliveries"].([]any) {
			x := d.(object)
			check(x["expected"] == nil && x["passed"] == nil, "invented oracle")
			check(x["fault"] == nil && x["blocked_by"] == nil, "unexpected native fault")
			if x["activity_id"] == id { actual = append(actual, x["actual"]) }
		}
	}
	same(actual, []any{json.Number("15"), json.Number("-50"), json.Number("-45035996273704970"), json.Number("5")}, "exact native values")
}
func main() {
	check(len(os.Args) == 9, "expected prior-fixed prior-model fixed model compatibility replay scored inputs")
	priorFixed, priorModel := read(os.Args[1]), read(os.Args[2])
	fixed, model, compatibility, replay, scored := read(os.Args[3]), read(os.Args[4]), read(os.Args[5]), read(os.Args[6]), read(os.Args[7])
	for _, v := range []object{fixed, model, compatibility, replay} { observation(v, os.Args[8]) }
	for _, pair := range [][2]object{{priorFixed, fixed}, {priorModel, model}} {
		a, b := at(pair[0], "result", "construction").(object), at(pair[1], "result", "construction").(object)
		same(a["selected_source"], b["selected_source"], "actual inputs influenced selection")
		aa, bb := a["attempts"].([]any), b["attempts"].([]any)
		check(len(aa) == len(bb), "attempt count changed")
		for i := range aa {
			for _, k := range []string{"masks", "candidates", "search_candidates", "fill_candidates", "rejection", "local_passed", "local_total"} {
				same(aa[i].(object)[k], bb[i].(object)[k], "construction choice changed: "+k)
			}
			same(at(aa[i].(object), "runtime", "traces"), at(bb[i].(object), "runtime", "traces"), "construction traces changed")
		}
	}
	same(at(priorModel, "result", "construction"), at(compatibility, "result", "construction"), "published history changed")
	same(compatibility["replayed_from_sha256"], digest(os.Args[2]), "published receipt binding")
	same(at(model, "result", "construction"), at(replay, "result", "construction"), "new observed history changed")
	same(replay["replayed_from_sha256"], digest(os.Args[4]), "observation receipt binding")
	same(scored["decision"], "COMPLETE_FINITE", "scored decision")
	same(at(scored, "result", "evaluation", "runtime", "finite_passed"), json.Number("4"), "scored pass")
	same(at(scored, "result", "evaluation", "runtime", "finite_total"), json.Number("4"), "scored total")
	same(at(scored, "result", "construction"), at(replay, "result", "construction"), "scored history changed")
	for _, v := range []object{compatibility, replay, scored} {
		same(at(v, "result", "evaluation", "construction_replayed"), true, "history not replayed")
		same(at(v, "result", "evaluation", "new_model_calls"), json.Number("0"), "new replay inference")
	}
	fmt.Println("PASS: fixed/model selection and caller history unchanged; exact large integers; 4 unscored actual rows; published and OBSERVED receipts replay with 0 new inference; later evaluation 4/4")
}
