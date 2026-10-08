package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kimjooyoon/gooo-decision-runtime/jointdecision"
)

type group struct {
	SHA     string `json:"feature_sha256"`
	Orders  []int  `json:"orders"`
	Votes   [8]int `json:"accepted_mask_counts"`
	Maximum int    `json:"maximum_compatible_rows"`
}
type observation struct {
	Version  string  `json:"feature_version"`
	Rows     int     `json:"rows"`
	Families int     `json:"source_families"`
	Groups   []group `json:"groups"`
	Maximum  int     `json:"maximum_compatible_rows"`
}

func main() {
	compiler := flag.String("compiler", "", "source-bound compiler executable")
	source := flag.String("source", "", "filename-classifier Gooo source")
	out := flag.String("out", "", "new output directory")
	flag.Parse()
	if *compiler == "" || *source == "" || *out == "" {
		panic("compiler, source and out required")
	}
	raw, err := os.ReadFile(*source)
	must(err)
	must(os.Mkdir(*out, 0755))
	var reports []observation
	for _, version := range []string{jointdecision.RecordSharedFeatureVersion, jointdecision.RecordOriginSharedFeatureVersion, jointdecision.RecordGraphSharedFeatureVersion} {
		groups := map[string]*group{}
		for order := range 8 {
			text := string(raw)
			for bit, pair := range [][4]string{
				{"source: suffix || visible", "source: suffix && visible", "alternative \"suffix && visible\"", "alternative \"suffix || visible\""},
				{"stem: input", "stem: stem", "alternative \"stem\"", "alternative \"input\""},
				{"bytes: 0", "bytes: bytes", "alternative \"bytes\"", "alternative \"0\""},
			} {
				if order&(1<<bit) != 0 {
					for _, p := range [][2]string{{pair[0], pair[1]}, {pair[2], pair[3]}} {
						if strings.Count(text, p[0]) != 1 {
							panic("source selector differs: " + p[0])
						}
						text = strings.Replace(text, p[0], p[1], 1)
					}
				}
			}
			name := filepath.Join(*out, fmt.Sprintf("order-%d.gooo", order))
			must(os.WriteFile(name, []byte(text), 0644))
			data, err := exec.Command(*compiler, "body-context", "--value-flow", "--activity", "Classify", "--feature-version", version, name).Output()
			must(err)
			must(os.WriteFile(filepath.Join(*out, fmt.Sprintf("%s-%d.json", version, order)), data, 0644))
			var value struct {
				Context struct {
					Status string
					Text   string
				}
				Flow        struct{ Status string } `json:"value_flow"`
				Predictions int                     `json:"model_predictions"`
				Tests       int                     `json:"candidate_tests"`
			}
			must(json.Unmarshal(data, &value))
			if value.Context.Status != "ENCODED" || value.Flow.Status != "RESOLVED" || value.Predictions != 0 || value.Tests != 0 {
				panic("context incomplete or executed outcomes")
			}
			var features [jointdecision.ThreeFeatureDim]float32
			if version == jointdecision.RecordSharedFeatureVersion {
				must(jointdecision.FeaturesIntoRecordThree(value.Context.Text, &features))
			} else if version == jointdecision.RecordOriginSharedFeatureVersion {
				must(jointdecision.FeaturesIntoRecordOriginThree(value.Context.Text, &features))
			} else {
				must(jointdecision.FeaturesIntoRecordGraphThree(value.Context.Text, &features))
			}
			var bits [4 * jointdecision.ThreeFeatureDim]byte
			for i, v := range features {
				binary.LittleEndian.PutUint32(bits[4*i:], math.Float32bits(v))
			}
			key := string(bits[:])
			if groups[key] == nil {
				groups[key] = &group{SHA: fmt.Sprintf("%x", sha256.Sum256(bits[:]))}
			}
			groups[key].Orders = append(groups[key].Orders, order)
			groups[key].Votes[7^order]++
		}
		r := observation{Version: version, Rows: 8, Families: 1}
		for _, g := range groups {
			for _, votes := range g.Votes {
				g.Maximum = max(g.Maximum, votes)
			}
			r.Maximum += g.Maximum
			r.Groups = append(r.Groups, *g)
		}
		sort.Slice(r.Groups, func(i, j int) bool { return r.Groups[i].Orders[0] < r.Groups[j].Orders[0] })
		reports = append(reports, r)
	}
	data, err := json.MarshalIndent(reports, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(*out, "summary.json"), append(data, '\n'), 0644))
	fmt.Println(string(data))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
