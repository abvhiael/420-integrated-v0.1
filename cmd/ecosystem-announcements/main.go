package main
import("crypto/ed25519";"encoding/base64";"log";"net/http";"os";"time";"github.com/420integrated/420-integrated/internal/ecosystemshare")
func main(){
 dir:=os.Getenv("ANNOUNCEMENT_DIRECTORY");key,e:=base64.StdEncoding.Strict().DecodeString(os.Getenv("ANNOUNCEMENT_PUBLIC_KEY"));if dir==""||e!=nil||len(key)!=ed25519.PublicKeySize{log.Fatal("approved announcement directory and public key required")}
 s:=&http.Server{Addr:"127.0.0.1:8427",Handler:ecosystemshare.AnnouncementHandler(dir,key),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:10*time.Second,MaxHeaderBytes:8192}
 log.Fatal(s.ListenAndServe())
}
