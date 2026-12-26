package social

import (
 "bytes"
 "encoding/json"
 "io"
)

// Potopoly intents cross the Go/Node JSON boundary. Reject duplicate names,
// ambiguous field spellings and noncanonical shapes before allocating a room
// transaction or spawning the engine. The canonical engine remains the final
// authority over balances, ownership, phase, dice and all legal actions.
func pt15ValidIntent(raw json.RawMessage) bool {
 if len(raw)==0 || len(raw)>4096 { return false }
 dec:=json.NewDecoder(bytes.NewReader(raw))
 token,err:=dec.Token()
 if err!=nil || token!=json.Delim('{') { return false }
 fields:=map[string]json.RawMessage{}
 for dec.More() {
  token,err=dec.Token()
  name,ok:=token.(string)
  if err!=nil || !ok || name=="" { return false }
  if _,exists:=fields[name];exists { return false }
  var value json.RawMessage
  if dec.Decode(&value)!=nil { return false }
  fields[name]=value
 }
 token,err=dec.Token()
 if err!=nil || token!=json.Delim('}') || dec.Decode(new(any))!=io.EOF { return false }
 var kind string
 if json.Unmarshal(fields["kind"],&kind)!=nil { return false }
 allowed:=map[string]string{}
 switch kind {
 case "roll","buy","auction","pass","draw-card","end","settle","bankrupt","bail","accept-trade","cancel-trade":
 case "bid": allowed["amount"]="int"
 case "mortgage","unmortgage","develop","sell-development": allowed["space"]="int"
 case "use-release": allowed["card"]="int"
 case "offer-trade":
  for _,k:=range []string{"other","giveCash","takeCash"} { allowed[k]="int" }
  for _,k:=range []string{"give","take","giveCards","takeCards"} { allowed[k]="array" }
 default: return false
 }
 for k,v:=range fields {
  if k=="kind" {continue}
  // Null is not an integer/array, even though encoding/json would coerce it.
  switch allowed[k] {
  case "int":
   var n int64
   if len(v)==0 || v[0]=='n' || json.Unmarshal(v,&n)!=nil || n<0 || n>9007199254740991 {return false}
  case "array":
   var values []json.RawMessage
   if len(v)==0 || v[0]!='[' || json.Unmarshal(v,&values)!=nil || len(values)>29 {return false}
   for _,value:=range values {
    var n int64
    if len(value)==0 || value[0]=='n' || json.Unmarshal(value,&n)!=nil || n<0 || n>9007199254740991 {return false}
   }
  default: return false
  }
 }
 return true
}
