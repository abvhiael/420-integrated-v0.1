package ecosystemshare

import (
 "bytes"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/internal/smokeprojection"
)

// PhotoGrant is issued by the source application's independently trusted
// operator after checking the creator's public-sharing and media rights consent.
// The serving process has only the verification key, not the signing key.
type PhotoGrant struct {
 App, ID, Title, Summary, Path, ConsentDigest string
 Public, Shareable, Revoked bool
 NotBefore, Expires int64
 Signature string
}
var photoKinds=map[string]string{"420bnb":"property-photography","420travel":"destination-gallery","doobr":"business-photography","liftd":"travel-photography"}
var photoDigest=regexp.MustCompile("^[a-f0-9]{64}$")
var photoPath=regexp.MustCompile("^/[A-Za-z0-9_-]+(/[A-Za-z0-9_-]+)*$")
func(g PhotoGrant) SigningBytes()[]byte{
 b,_:=json.Marshal([]any{"420/ECOSYSTEM/PHOTO-GRANT/V1",g.App,g.ID,g.Title,g.Summary,g.Path,g.ConsentDigest,g.Public,g.Shareable,g.Revoked,g.NotBefore,g.Expires});return b
}
func PhotoHandler(app,dir,credential string,key ed25519.PublicKey)(http.Handler,error){
 kind,ok:=photoKinds[app];if !ok||!filepath.IsAbs(dir)||!smokeprojection.ValidCredential(credential)||len(key)!=ed25519.PublicKeySize{return nil,errors.New("invalid photo source configuration")}
 trusted:=append(ed25519.PublicKey(nil),key...)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  id:=ReadID(r,"/v1/ecosystem-shares/");if id==""||r.Header.Get("Cookie")!=""||r.Header.Get("Origin")!=""||!smokeprojection.Authorized(r,credential){http.Error(w,"Forbidden",403);return}
  path:=filepath.Join(dir,id+".json");st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()>8192{http.NotFound(w,r);return}
  f,e:=os.Open(path);if e!=nil{http.NotFound(w,r);return};defer f.Close()
  actual,e:=f.Stat();if e!=nil||!os.SameFile(st,actual){http.NotFound(w,r);return}
  raw,e:=io.ReadAll(io.LimitReader(f,8193));if e!=nil||len(raw)>8192{http.NotFound(w,r);return}
  var g PhotoGrant;d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
  if d.Decode(&g)!=nil||d.Decode(new(any))!=io.EOF||g.App!=app||g.ID!=id||!g.Public||!g.Shareable||g.Revoked||!photoDigest.MatchString(g.ConsentDigest)||!photoPath.MatchString(g.Path)||strings.Contains(g.Path,"//"){http.NotFound(w,r);return}
  sig,e:=base64.StdEncoding.Strict().DecodeString(g.Signature);now:=time.Now().Unix()
  if e!=nil||g.NotBefore>now||g.Expires<=now||g.Expires<=g.NotBefore||g.Expires-g.NotBefore>30*86400||!ed25519.Verify(trusted,g.SigningBytes(),sig){http.NotFound(w,r);return}
  Write(w,Projection{App:app,ID:id,Kind:kind,Title:g.Title,Summary:g.Summary,Path:g.Path,Public:true,Shareable:true})
 }),nil
}
