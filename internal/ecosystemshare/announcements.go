package ecosystemshare
import (
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "time"
 "bytes"
)
type Announcement struct { ID,Title,Summary string; NotBefore,Expires int64; Signature string }
func(a Announcement) signingBytes()[]byte{
 b,_:=json.Marshal([]any{"420/ECOSYSTEM/ANNOUNCEMENT/V1",a.ID,a.Title,a.Summary,a.NotBefore,a.Expires});return b
}
func AnnouncementHandler(dir string,key ed25519.PublicKey)http.Handler{
 trusted:=append(ed25519.PublicKey(nil),key...)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  id:=ReadID(r,"/v1/ecosystem-shares/");if id==""||len(trusted)!=ed25519.PublicKeySize{http.NotFound(w,r);return}
  path:=filepath.Join(dir,id+".json");st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()>8192{http.NotFound(w,r);return}
  raw,e:=os.ReadFile(path);if e!=nil||len(raw)>8192{http.NotFound(w,r);return}
  var a Announcement;d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
  if d.Decode(&a)!=nil||d.Decode(new(any))!=io.EOF||a.ID!=id{http.NotFound(w,r);return}
  sig,e:=base64.StdEncoding.Strict().DecodeString(a.Signature);now:=time.Now().Unix()
  if e!=nil||a.NotBefore>now||a.Expires<=now||a.Expires<=a.NotBefore||!ed25519.Verify(trusted,a.signingBytes(),sig){http.NotFound(w,r);return}
  Write(w,Projection{App:"announcements",ID:id,Kind:"announcement",Title:a.Title,Summary:a.Summary,Path:"/v1/ecosystem-shares/"+id,Public:true,Shareable:true})
 })
}
