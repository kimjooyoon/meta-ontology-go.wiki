// Post-fit input-only diagnosis. Reads recorded feature rows; no model loading,
// prediction, training, source lowering or candidate execution.
package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "reflect"
)

type source struct {
 Spec struct { ID,Pair,Form,Split string; ConditionGoal int }
 Inputs [][384]float32
 OrderedInputs [][528]float32
 CaseRows,ConditionRows [][32]float32
 Acceptable uint64
}
type pair struct {
 IDs [2]string
 Split string
 SameSource,SameOutputRows,SameConditionRows,SameConditionMean,DisjointAcceptable bool
 ConditionRows int
}
func mean(rows [][32]float32) (m [32]float64) {
 for _,row:=range rows { for j,v:=range row { m[j]+=float64(v) } }
 for j:=range m { m[j]/=float64(len(rows)) }
 return
}
func check(ok bool,msg string) { if !ok { panic(msg) } }
func must(e error) { if e!=nil {panic(e)} }
func main() {
 check(len(os.Args)==4,"usage: INPUT_GZIP EXPECTED_UNCOMPRESSED_SHA FRESH_REPORT")
 f,e:=os.Open(os.Args[1]);must(e);defer f.Close()
 z,e:=gzip.NewReader(f);must(e);defer z.Close()
 raw,e:=io.ReadAll(io.LimitReader(z,8<<20));must(e)
 digest:=fmt.Sprintf("%x",sha256.Sum256(raw));check(digest==os.Args[2],"original record hash")
 dec:=json.NewDecoder(bytes.NewReader(raw));var rows []source
 for { var x source;e:=dec.Decode(&x);if e==io.EOF {break};must(e);rows=append(rows,x) }
 check(len(rows)==48,"48 fixed sources")
 var pairs []pair
 equal:=0
 for i:=0;i<len(rows);i+=2 {
  a,b:=rows[i],rows[i+1]
  check(a.Spec.Pair==b.Spec.Pair && a.Spec.ConditionGoal==0 && b.Spec.ConditionGoal==1,"condition contrast order")
  p:=pair{IDs:[2]string{a.Spec.ID,b.Spec.ID},Split:a.Spec.Split,
   SameSource:reflect.DeepEqual(a.Inputs,b.Inputs)&&reflect.DeepEqual(a.OrderedInputs,b.OrderedInputs),
   SameOutputRows:reflect.DeepEqual(a.CaseRows,b.CaseRows),SameConditionRows:reflect.DeepEqual(a.ConditionRows,b.ConditionRows),
   SameConditionMean:mean(a.ConditionRows)==mean(b.ConditionRows),DisjointAcceptable:a.Acceptable&b.Acceptable==0,
   ConditionRows:len(a.ConditionRows)}
  check(p.SameSource && p.SameOutputRows && !p.SameConditionRows && p.DisjointAcceptable,"contrast inputs and requirements")
  if p.SameConditionMean {equal++}
  pairs=append(pairs,p)
 }
 out,e:=os.OpenFile(os.Args[3],os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);must(e)
 enc:=json.NewEncoder(out);enc.SetIndent("","  ")
 must(enc.Encode(struct { Schema,SourceRecordsSHA string; Pairs,RawMeanCollisions,Fits,Predictions,CandidateExecutions int; Rows []pair }{
  Schema:"gooo/condition-mean-input-diagnosis/v1",SourceRecordsSHA:digest,Pairs:len(pairs),RawMeanCollisions:equal,Rows:pairs}))
 must(out.Close())
 fmt.Printf("%d/%d condition contrasts have equal raw means; complete row sets differ. Zero model or candidate calls.\n",equal,len(pairs))
}
