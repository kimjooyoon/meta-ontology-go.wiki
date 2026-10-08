package main
import("bytes";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"reflect")
func read(path string) any {b,e:=os.ReadFile(path);must(e); d:=json.NewDecoder(bytes.NewReader(b)); d.UseNumber();var v any;must(d.Decode(&v));return v}
func must(e error){if e!=nil{panic(e)}}
func at(v any, path ...string) any {for _,p:=range path{v=v.(map[string]any)[p]};return v}
func require(ok bool,msg string){if !ok{panic(msg)}}
func main(){root:=os.Args[1]; a,b,c:=read(root+"/mixed-fixed.json"),read(root+"/mixed-model.json"),read(root+"/mixed-replay.json")
 for _,v:=range []any{a,b,c}{require(at(v,"decision")=="COMPLETE_FINITE","decision");require(at(v,"result","evaluation","runtime","finite_passed")==json.Number("4"),"count");require(at(v,"result","evaluation","input_separation","other_inputs")==json.Number("4"),"separation")}
 require(at(a,"result","construction","selected_source")==at(b,"result","construction","selected_source"),"selected source"); require(reflect.DeepEqual(at(b,"result","construction"),at(c,"result","construction")),"saved construction changed")
 require(at(c,"result","evaluation","construction_replayed")==true,"replay"); require(at(c,"result","evaluation","new_model_calls")==json.Number("0"),"inference")
 raw,e:=os.ReadFile(root+"/mixed-model.json");must(e);sum:=sha256.Sum256(raw);require(at(c,"replayed_from_sha256")=="sha256:"+hex.EncodeToString(sum[:]),"receipt digest")
 for _,v:=range []any{a,b}{require(reflect.DeepEqual(at(v,"result","construction_cases"),read(os.Args[2]+"/mixed-construction-cases.json")),"original caller cases changed")}
 // Compare every native delivery, retaining JSON numbers as their exact decimal strings.
 require(reflect.DeepEqual(at(a,"result","evaluation","runtime","traces"),at(b,"result","evaluation","runtime","traces")),"fixed/model traces");require(reflect.DeepEqual(at(b,"result","evaluation","runtime","traces"),at(c,"result","evaluation","runtime","traces")),"model/replay traces")
 eval,_:=json.Marshal(at(c,"result","evaluation","runtime","traces"));require(bytes.Contains(eval,[]byte("-45035996273704965")),"large output changed");require(bytes.Contains(eval,[]byte("9007199254740993")),"large input changed")
 fmt.Println("PASS exact original package caller cases, selected source, four native traces, large integer input/output, full saved construction, replay digest and zero new inference")
}
