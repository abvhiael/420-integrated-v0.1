// An independently operated source-side public photograph grant service.
// TLS termination is operator-managed; listen only on loopback.
package main
import("crypto/ed25519";"encoding/base64";"encoding/json";"log";"net";"net/http";"os";"time";"github.com/420integrated/420-integrated/internal/ecosystemshare")
func main(){
 path:=os.Getenv("PHOTO_SOURCE_CONFIG");st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>8192{log.Fatal("unsafe photo source configuration")}
 raw,e:=os.ReadFile(path);if e!=nil{log.Fatal("configuration unavailable")}
 var c struct{App,Directory,Credential,PublicKey,Listen string};if json.Unmarshal(raw,&c)!=nil{log.Fatal("invalid configuration")}
 key,e:=base64.StdEncoding.Strict().DecodeString(c.PublicKey);if e!=nil{log.Fatal("invalid public key")}
 h,e:=ecosystemshare.PhotoHandler(c.App,c.Directory,c.Credential,ed25519.PublicKey(key));if e!=nil{log.Fatal("invalid photo source")}
 host,_,e:=net.SplitHostPort(c.Listen);if e!=nil||net.ParseIP(host)==nil||!net.ParseIP(host).IsLoopback(){log.Fatal("loopback listener required")}
 s:=&http.Server{Addr:c.Listen,Handler:h,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16384};log.Fatal(s.ListenAndServe())
}
