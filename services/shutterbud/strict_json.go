package shutterbud

import (
 "bytes"
 "encoding/json"
 "io"
 "strings"
 "unicode"
)

// Validate the wire representation before decoding into a Go struct. JSON
// decoding otherwise silently accepts duplicate (including case-folded)
// field names. Reject ambiguous nested keys, non-object bodies and excessive
// nesting, without changing the established typed request schemas.
func uniqueJSONObject(raw []byte) bool {
 d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
 first,e:=d.Token();if e!=nil||first!=json.Delim('{'){return false}
 return uniqueJSONContainer(d,'{',1)&&d.Decode(new(any))==io.EOF
}
func uniqueJSONContainer(d *json.Decoder,kind json.Delim,depth int)bool{
 if depth>32{return false}
 seen:=map[string]bool{}
 for d.More(){
  if kind=='{'{
   k,e:=d.Token();key,ok:=k.(string);if e!=nil||!ok{return false}
   key=foldJSONKey(key);if seen[key]{return false};seen[key]=true
  }
  v,e:=d.Token();if e!=nil{return false}
  if k,ok:=v.(json.Delim);ok{if (k!='{'&&k!='[')||!uniqueJSONContainer(d,k,depth+1){return false}}
 }
 end,e:=d.Token();return e==nil&&(kind=='{'&&end==json.Delim('}')||kind=='['&&end==json.Delim(']'))
}

// Match encoding/json's Unicode simple-fold equivalence, including non-ASCII
// keys that decode into ASCII fields (for example long-s and Kelvin sign).
func foldJSONKey(key string)string{
 return strings.Map(func(r rune)rune{min:=r;for next:=unicode.SimpleFold(r);next!=r;next=unicode.SimpleFold(next){if next<min{min=next}};return min},key)
}
