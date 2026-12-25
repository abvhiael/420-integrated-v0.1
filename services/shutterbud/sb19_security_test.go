package shutterbud
import("bytes";"encoding/json";"net/http/httptest";"strings";"testing")
func TestSB19StrictJSONBoundary(t *testing.T){
 for _,raw:=range []string{`null`,`[]`,`{"handle":"one","handle":"two"}`,`{"handle":"one","HANDLE":"two"}`,`{"handle":"one","\u0068andle":"two"}`,`{"outer":{"a":1,"A":2}}`,`{"outer":[{"x":1,"x":2}]}`,`{} {}`,`{"a":}`,`{"unknown":true}`,`{"handle":123}`,`{"handle":"`+strings.Repeat("x",8192)+`"}`,`{"handle":"`+string([]byte{255})+`"}`}{
  r:=httptest.NewRequest("PUT",Origin+"/api/v1/me",strings.NewReader(raw));r.Header.Set("Content-Type","application/json");var v Input
  if strict(httptest.NewRecorder(),r,&v){t.Fatalf("ambiguous or invalid input accepted: %.80q",raw)}
 }
 for _,raw:=range []string{`{"handle":"one","displayName":"name","classification":"personal","public":false}`,`{"handle":"one","bio":"a < b"}`}{
  r:=httptest.NewRequest("PUT",Origin+"/api/v1/me",strings.NewReader(raw));r.Header.Set("Content-Type","application/json; charset=utf-8");var v Input
  if !strict(httptest.NewRecorder(),r,&v){t.Fatalf("valid input denied: %s",raw)}
 }
 r:=httptest.NewRequest("PUT",Origin+"/api/v1/me",bytes.NewReader([]byte("{}")));r.Header.Add("Content-Type","application/json");r.Header.Add("Content-Type","text/plain");var v Input;if strict(httptest.NewRecorder(),r,&v){t.Fatal("duplicate content type")}
}
func TestSB19UnicodeFoldCollision(t *testing.T){
 for _,raw:=range []string{`{"scope":"all","ſcope":"other"}`,`{"key":1,"Key":2}`,`{"outer":{"Σ":1,"ς":2}}`}{
  if uniqueJSONObject([]byte(raw)){t.Fatalf("Unicode-fold duplicate accepted: %s",raw)}
 }
 if !uniqueJSONObject([]byte(`{"scope":"all","key":"value"}`)){t.Fatal("unambiguous JSON rejected")}
}
func FuzzSB19JSONBoundary(f *testing.F){
 for _,seed:=range []string{`{"a":1}`,`{"x":{"y":[1,2]}}`,`{"a":1,"A":2}`,`{"a":[}`}{f.Add([]byte(seed))}
 f.Fuzz(func(t *testing.T,b []byte){if len(b)>8192{return};if uniqueJSONObject(b)&&!json.Valid(b){t.Fatal("accepted invalid JSON")}})
}
