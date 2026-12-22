package mahjongwall

import (
 "bytes"
 "encoding/json"
 "sort"
 "strconv"
)

// CanonicalEngineJSON serializes private engine values, not a client projection.
// The state vocabulary is printable ASCII; numeric values are safe integers.
func CanonicalEngineJSON(v any)([]byte,error){
 raw,e:=json.Marshal(v);if e!=nil{return nil,e}
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.UseNumber();var data any;if e=dec.Decode(&data);e!=nil{return nil,e}
 if !canonicalValue(data){return nil,errState}
 var buf bytes.Buffer;enc:=json.NewEncoder(&buf);enc.SetEscapeHTML(false);if e=enc.Encode(data);e!=nil{return nil,e};return bytes.TrimSuffix(buf.Bytes(),[]byte{'\n'}),nil
}
func canonicalASCII(s string)bool{for _,r:=range s{if r<32||r>126{return false}};return true}
func canonicalValue(v any)bool{switch x:=v.(type){
 case nil,bool:return true
 case string:return canonicalASCII(x)
 case json.Number:n,e:=strconv.ParseInt(string(x),10,64);return e==nil&&n>=-9007199254740991&&n<=9007199254740991&&strconv.FormatInt(n,10)==string(x)
 case []any:for _,a:=range x{if !canonicalValue(a){return false}};return true
 case map[string]any:for k,a:=range x{if !canonicalASCII(k)||!canonicalValue(a){return false}};return true
 };return false
}
// LegalHandActions exposes canonical command choices for a single seat, from trusted state.
func LegalHandActions(s HandState,seat int)([]HandCommand,error){
 if ValidateHand(s)!=nil||!validSeat(seat){return nil,errState}
 out:=[]HandCommand{};if s.Phase=="terminal"||int64(s.Rev)>=9007199254740991{return out,nil}
 add:=func(kind string)HandCommand{return HandCommand{Type:kind,Seat:seat,Rev:ptr(s.Rev)}}
 if w:=s.Window;w!=nil{if seat!=w.From&&w.Responses[seat]==nil{for i:=range w.Choices[seat]{out=append(out,HandCommand{Type:"claim",Seat:seat,Window:ptr(w.Token),Choice:ptr(i)})}}}else if seat==s.Turn{
 p:=s.Players[seat];if s.Phase=="draw"{out=append(out,add("draw"))}
 if s.Phase=="discard"||s.Phase=="called-discard"{for _,id:=range p.Hand{c:=add("discard");c.ID=id;out=append(out,c)}}
 if s.Phase=="discard"{
 id:="";if s.LastDraw!=nil{id=s.LastDraw.ID}else if s.Opening&&len(p.Hand)>0{id=p.Hand[len(p.Hand)-1]}
 if id!=""&&handScore(s,seat,"self",id,false)!=nil{out=append(out,add("mahjong"))}
 if handRemaining(s)>0{groups:=map[string][]string{};for _,id:=range p.Hand{f:=byID[id].Face;groups[f]=append(groups[f],id)}
 for _,ids:=range groups{if len(ids)==4{c:=add("concealed-kong");c.IDs=sortedIDs(ids);out=append(out,c)}}
 for i,m:=range p.Melds{if m.Kind=="pung"{for _,id:=range p.Hand{if byID[id].Face==byID[m.IDs[0]].Face{c:=add("added-kong");c.ID=id;c.MeldIndex=ptr(i);out=append(out,c)}}}}
 }
 }
 }
 type entry struct{key string;cmd HandCommand};entries:=make([]entry,len(out));for i,c:=range out{b,e:=CanonicalEngineJSON(c);if e!=nil{return nil,e};entries[i]=entry{string(b),c}};sort.Slice(entries,func(i,j int)bool{return entries[i].key<entries[j].key});for i,x:=range entries{out[i]=x.cmd};return out,nil
}
func LegalMatchActions(s MatchSnapshot,seat int)([]HandCommand,error){if !validSeat(seat){return nil,errState};switch s.Phase{case "playing":return LegalHandActions(s.Hand,seat);case "between-hands","complete":return []HandCommand{},nil};return nil,errState}
