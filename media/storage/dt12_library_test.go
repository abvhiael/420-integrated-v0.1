package storage
import("context";"encoding/json";"net/http/httptest";"strings";"testing";"time";"github.com/420integrated/420-integrated/media/api";"github.com/420integrated/420-integrated/media/security")
type dt12Sessions map[string]security.SessionClaims
func(s dt12Sessions) Verify(_ context.Context,token string)(security.SessionClaims,error){c,ok:=s[token];if !ok{return c,security.ErrSessionRequired};return c,nil}
func TestDT12OwnerLibrary(t *testing.T){
 a:="0x"+strings.Repeat("a",40);b:="0x"+strings.Repeat("b",40)
 u:=&ScopedVideoUploads{Root:t.TempDir(),ChainID:420,Network:"testnet"}
 for i,w:=range []string{a,a,b}{id:=strings.Repeat(string(rune('a'+i)),64);rec:=scopedRecord{Wallet:w,Chain:420,Network:"testnet",Admission:api.UploadAdmission{Size:16,Mime:"video/mp4",Visibility:"PRIVATE"},View:api.UploadView{ID:id,AssetID:"dt-"+id,State:"RECEIVING",Size:16,Offset:uint64(i),ChunkBytes:api.UploadChunkBytes}};if e:=u.save(rec);e!=nil{t.Fatal(e)}}
 claims:=func(w string)security.SessionClaims{return security.SessionClaims{SessionID:"session",Actor:w,Wallet:w,ChainID:420,Network:"testnet",ExpiresAt:time.Now().Add(time.Hour),Capabilities:map[string]bool{"media.upload":true}}}
 s:=&api.Server{Security:&api.SecurityConfig{Sessions:dt12Sessions{"a":claims(a),"b":claims(b)},ExpectedChainID:420,ExpectedNetwork:"testnet"}}
 if e:=s.ConfigureVideoPublications(&VideoPublication{uploads:u,key:[32]byte{1},now:time.Now});e!=nil{t.Fatal(e)}
 call:=func(token,path string,want int)api.Page[api.LibraryItem]{r:=httptest.NewRequest("GET",path,nil);if token!=""{r.Header.Set("Authorization","Bearer "+token)};w:=httptest.NewRecorder();s.Handler().ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %d want %d %s",path,w.Code,want,w.Body.String())};var v api.Envelope[api.Page[api.LibraryItem]];if want==200&&json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("bad response")};return v.Data}
 call("","/v1/library",401);p:=call("a","/v1/library?limit=1",200);if len(p.Items)!=1||p.Items[0].OwnerRef!=a||p.Items[0].Status!="DRAFT"||p.Items[0].Upload.ID==""||p.NextCursor==""{t.Fatal(p)}
 path:="/v1/library?limit=1&cursor="+p.NextCursor;call("b",path,400);p2:=call("a",path,200);if len(p2.Items)!=1||p2.Items[0].OwnerRef!=a||p2.Items[0].Status!="PENDING"||p2.NextCursor!=""{t.Fatal(p2)}
 p3:=call("b","/v1/library",200);if len(p3.Items)!=1||p3.Items[0].OwnerRef!=b{t.Fatal(p3)}
}
