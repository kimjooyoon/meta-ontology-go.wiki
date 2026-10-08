package main
import (
 "compress/gzip"
 "encoding/json"
 "fmt"
 "math"
 "os"
 workbench "github.com/kimjooyoon/gooo-ecosystem-workbench"
 "github.com/kimjooyoon/gooo-decision-runtime/jointdecision"
)
type group struct { Counts [2]int `json:"counts"`; IDs []string `json:"ids"` }
func main() {
 f,e:=os.Open("examples/feature-audit/three-family-intent-contrasts.json.gz"); if e!=nil {panic(e)}; defer f.Close()
 gz,e:=gzip.NewReader(f); if e!=nil {panic(e)}; defer gz.Close()
 var input workbench.FeatureAuditInput; if e=json.NewDecoder(gz).Decode(&input);e!=nil{panic(e)}
 groups:=map[[256]uint32]*group{}
 for _,row:=range input.Cases {
  text,e:=jointdecision.EncodeRecordGraphThree(*row.Graph);if e!=nil{panic(e)}
  var x [jointdecision.ThreeFeatureDim]float32
  if e=jointdecision.FeaturesIntoRecordGraphThree(text,&x);e!=nil{panic(e)}
  for field:=range 3 {
   var key [256]uint32
   for i:=range 256 {key[i]=math.Float32bits(x[field*256+i])}
   g:=groups[key];if g==nil{g=&group{};groups[key]=g}
   g.Counts[(row.AcceptedMasks[0]>>field)&1]++
   g.IDs=append(g.IDs,fmt.Sprintf("%s/field%d",row.ID,field))
  }
 }
 bound:=0;conflicting:=0;var conflicts []group
 for _,g:=range groups {bound+=max(g.Counts[0],g.Counts[1]);if g.Counts[0]>0&&g.Counts[1]>0{conflicting++;conflicts=append(conflicts,*g)}}
 out:=map[string]any{"schema":"gooo/shared-field-posthoc-audit/v1","scope":"Post-hoc exact shared 256-float input grouping. Fieldwise upper bound does not assert network learnability or whole-program correctness.","rows":len(input.Cases),"field_rows":len(input.Cases)*3,"distinct_shared_inputs":len(groups),"conflicting_groups":conflicting,"maximum_compatible_fields":bound,"conflicts":conflicts}
 enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");if e=enc.Encode(out);e!=nil{panic(e)}
}
