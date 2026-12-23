package ecosystemshare

import (
 "encoding/json"
 "net/http"
 "regexp"
 "strings"
 "unicode"
 "unicode/utf8"
)

var idPattern=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$")
func ValidID(id string)bool{return idPattern.MatchString(id)}
type Projection struct { App,ID,Kind,Title,Summary,Path string; Public,Shareable bool }
func Text(s string,max int,empty bool)bool{
 if !utf8.ValidString(s)||utf8.RuneCountInString(s)>max||(!empty&&strings.TrimSpace(s)==""){return false}
 for _,r:=range s{if unicode.IsControl(r)&&r!='\n'||unicode.Is(unicode.Cf,r){return false}};return true
}
func Write(w http.ResponseWriter,p Projection){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
 if !ValidID(p.ID)||!p.Public||!p.Shareable||!Text(p.Title,120,false)||strings.Contains(p.Title,"\n")||!Text(p.Summary,500,true){http.NotFound(w,nil);return}
 w.Header().Set("Content-Type","application/json");_ =json.NewEncoder(w).Encode(p)
}
func ReadID(r *http.Request,prefix string)string{
 if r.Method!="GET"||r.URL.RawQuery!=""||r.URL.RawPath!=""||r.URL.ForceQuery||!strings.HasPrefix(r.URL.Path,prefix){return ""}
 id:=strings.TrimPrefix(r.URL.Path,prefix);if !ValidID(id){return ""};return id
}
