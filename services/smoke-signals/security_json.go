package smokesignals

import (
 "bytes"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "unicode/utf8"
 "unicode"
)

// Reject ambiguous request representations before decoding into authority-bearing
// structs. encoding/json accepts duplicate case-insensitive fields (last wins),
// including nested objects, and silently replaces malformed UTF-8. Keep both
// limits and schema checks; never coerce ambiguous security inputs.
func strictJSON(r *http.Request,out any,max int64)bool{
 if len(r.Header.Values("Content-Type"))!=1||r.Header.Get("Content-Type")!="application/json"||len(r.Header.Values("Content-Encoding"))!=0{return false}
 b,e:=io.ReadAll(io.LimitReader(r.Body,max+1));if e!=nil||int64(len(b))>max{return false}
 return DecodeSecurityJSON(b,out)
}

// DecodeSecurityJSON checks the entire bounded document before decoding it.
// Callers must bound input bytes before invoking it. It also protects private
// operator configuration from ambiguous keys or silently ignored fields.
func DecodeSecurityJSON(b []byte,out any)bool{
 if !securityJSONObject(b){return false}
 d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
 return d.Decode(out)==nil&&d.Decode(new(any))==io.EOF
}
// RPC objects may carry additional canonical provider metadata; reject ambiguous
// representations throughout the document without imposing an application schema.
func securityJSONObject(b []byte)bool{
 if !utf8.Valid(b){return false}
 d:=json.NewDecoder(bytes.NewReader(b));d.UseNumber()
 first,e:=d.Token();if e!=nil||first!=json.Delim('{')||!strictContainer(d,'{',1){return false}
 _,e=d.Token();return e==io.EOF
}
func strictContainer(d *json.Decoder,kind json.Delim,depth int)bool{
 if depth>32{return false}
 keys:=map[string]bool{}
 for d.More(){
  if kind=='{'{
   k,e:=d.Token();s,ok:=k.(string);if e!=nil||!ok{return false}
   // Match encoding/json's Unicode simple-fold semantics rather than
   // lowercasing only: e.g. Kelvin sign and ASCII K can alias.
   canonical:=foldJSONKey(s);if keys[canonical]{return false};keys[canonical]=true
  }
  tok,e:=d.Token();if e!=nil{return false}
  if delim,ok:=tok.(json.Delim);ok{if (delim!='{'&&delim!='[')||!strictContainer(d,delim,depth+1){return false}}
 }
 end,e:=d.Token();return e==nil&&(kind=='{'&&end==json.Delim('}')||kind=='['&&end==json.Delim(']'))
}
func foldJSONKey(s string)string{
 var b strings.Builder
 for _,r:=range s{min:=r;for next:=unicode.SimpleFold(r);next!=r;next=unicode.SimpleFold(next){if next<min{min=next}};b.WriteRune(min)}
 return b.String()
}
var profilePrefix=regexp.MustCompile("^[a-z0-9_]+$")
func profileSearchQuery(raw string)(string,error){
 q,e:=url.ParseQuery(raw);if e!=nil{return "",ErrInvalid}
 for k,v:=range q{if k!="q"||len(v)!=1{return "",ErrInvalid}}
 term:=strings.ToLower(strings.TrimSpace(q.Get("q")))
 if len(term)>30||term!=""&&!profilePrefix.MatchString(term){return "",ErrInvalid}
 return term,nil
}
