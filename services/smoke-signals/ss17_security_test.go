package smokesignals
import("bytes";"encoding/json";"image";"image/png";"net/http/httptest";"strings";"testing")
func TestSS17StrictRequestBoundary(t *testing.T){
 type nested struct{Key string}
 type body struct{Items []nested}
 for _,raw:=range []string{
  `{"items":[{"Key":"first","key":"second"}]}`,
  `{"items":[{"Key":"first","Key":"second"}]}`,
  `{"items":[],"Items":[]}`,`{"items":[{"unknown":1}]}`,`{"items":[]}{}`,`null`,
  "{\"items\":[{\"Key\":\""+string([]byte{0xff})+"\"}]}",
  `{"items":`+strings.Repeat("[",33)+"0"+strings.Repeat("]",33)+"}",
 }{r:=httptest.NewRequest("POST",Origin,strings.NewReader(raw));r.Header.Set("Content-Type","application/json");if strictRich(r,&body{}){t.Fatalf("ambiguous input accepted: %q",raw)}}
 for _,duplicate:=range []bool{true,false}{r:=httptest.NewRequest("POST",Origin,strings.NewReader(`{"items":[{"key":"value"}]}`));r.Header.Set("Content-Type","application/json");if duplicate{r.Header.Add("Content-Type","application/json")}else{r.Header.Set("Content-Encoding","")};if strict(r,&body{}){t.Fatal("ambiguous header accepted")}}
 r:=httptest.NewRequest("POST",Origin,strings.NewReader(`{"items":[{"key":"value"}]}`));r.Header.Set("Content-Type","application/json");var out body;if !strictRich(r,&out)||len(out.Items)!=1||out.Items[0].Key!="value"{t.Fatal("valid request rejected")}
}
func TestSS17SearchAndMediaBoundary(t *testing.T){
 for _,q:=range []string{"x=a","q=a&q=b","q=%ZZ","q=a;b","q=%27%20OR%201%3D1","q=%00"}{if _,e:=profileSearchQuery(q);e==nil{t.Fatal("invalid query accepted",q)}}
 if q,e:=profileSearchQuery("q=Example_1");e!=nil||q!="example_1"{t.Fatal(q,e)}
 var b bytes.Buffer;if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,16,16)));e!=nil{t.Fatal(e)}
 b.WriteString("<script>malicious()</script>")
 r:=httptest.NewRequest("PUT",Origin,bytes.NewReader(b.Bytes()));r.Header.Set("Content-Type","image/png")
 clean,e:=normalizeMedia(r);if e!=nil||bytes.Contains(clean,[]byte("<script>")){t.Fatal("image trailer retained",e)}
 if _,e=png.Decode(bytes.NewReader(clean));e!=nil{t.Fatal(e)}
 for _,typ:=range []string{"image/svg+xml","image/jpeg","image/png"}{r:=httptest.NewRequest("PUT",Origin,strings.NewReader("<svg onload=alert(1)>"));r.Header.Set("Content-Type",typ);if _,e=normalizeMedia(r);e==nil{t.Fatal("malicious media accepted",typ)}}
 w:=httptest.NewRecorder();reply(w,200,map[string]string{"text":"<script>alert(1)</script>"});if strings.Contains(w.Body.String(),"<script>"){t.Fatal("unescaped JSON")};var v map[string]string;if json.Unmarshal(w.Body.Bytes(),&v)!=nil||v["text"]!="<script>alert(1)</script>"{t.Fatal("escaped content not preserved")}
}
