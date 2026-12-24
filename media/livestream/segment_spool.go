// Package livestream owns Media's bounded on-node recording spool. It is
// not a production Storage agreement or an activation authorization.
package livestream
import(
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
)
const SegmentMaxBytes=1048576
const SegmentMaxCount=120
var segmentID=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
type SegmentSpool struct{root string}
func NewSegmentSpool(root string)(*SegmentSpool,error){
 if !filepath.IsAbs(root)||filepath.Clean(root)!=root{return nil,ErrInvalidRequest}
 // The deployment operator must provision an isolated, non-shared directory.
 s,e:=os.Lstat(root);if e!=nil||!s.IsDir()||s.Mode().Perm()&0077!=0{return nil,ErrInvalidRequest}
 resolved,e:=filepath.EvalSymlinks(root);if e!=nil||resolved!=root{return nil,ErrInvalidRequest}
 return &SegmentSpool{root:root},nil
}
func(s *SegmentSpool) path(id string,seq int)(string,error){
 if s==nil||!segmentID.MatchString(id)||seq<1||seq>SegmentMaxCount{return "",ErrInvalidRequest}
 // Flat names avoid path traversal and per-room directory symlinks.
 return filepath.Join(s.root,fmt.Sprintf("%s-%03d.webm",id,seq)),nil
}
func SegmentDigest(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func(s *SegmentSpool) Put(id string,seq int,b []byte)error{
 p,e:=s.path(id,seq);if e!=nil||len(b)<4||len(b)>SegmentMaxBytes{return ErrInvalidRequest}
 f,e:=os.CreateTemp(s.root,".segment-");if e!=nil{return e};defer os.Remove(f.Name())
 if _,e=f.Write(b);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 // Atomic no-replace commit. A retried exact write is idempotent.
 if e=os.Link(f.Name(),p);e!=nil{if !errors.Is(e,os.ErrExist){return e};_,e=s.Read(id,seq,SegmentDigest(b));return e}
 dir,e:=os.Open(s.root);if e!=nil{return e};defer dir.Close();return dir.Sync()
}
func(s *SegmentSpool) Read(id string,seq int,digest string)([]byte,error){
 p,e:=s.path(id,seq);if e!=nil{return nil,e};st,e:=os.Lstat(p);if e!=nil||!st.Mode().IsRegular()||st.Size()<4||st.Size()>SegmentMaxBytes{return nil,ErrInvalidRequest}
 f,e:=os.Open(p);if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,SegmentMaxBytes+1));if e!=nil||len(b)>SegmentMaxBytes||SegmentDigest(b)!=digest{return nil,ErrInvalidRequest};return b,nil
}
func(s *SegmentSpool) Remove(id string,seq int)error{
 p,e:=s.path(id,seq);if e!=nil{return e};e=os.Remove(p);if errors.Is(e,os.ErrNotExist){return nil};return e
}
