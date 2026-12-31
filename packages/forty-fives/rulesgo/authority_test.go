package rules

import (
 "reflect"
 "slices"
 "testing"
)
func TestFF08CryptographicAuthority(t *testing.T){
 c:=Config{Seats:4,Preset:"atlantic",Options:Options{Scoring:"trick-bonus",Finish:"hand-threshold",Robbing:true,Renege:true,VoluntaryTrump:true,DealPackets:[]int{3,2}}}
 r,s,e:=NewAuthority(c);if e!=nil{t.Fatal(e)}
 a:=LegalActions(s)[0];deck,e:=CryptoDeck();if e!=nil{t.Fatal(e)};bad:=slices.Clone(deck);bad[0]=bad[1]
 if _,e=ApplyAuthority(s,AuthorityStep{a,bad});e==nil{t.Fatal("duplicate card accepted")}
 s,e=RecordAuthority(&r,s,a);if e!=nil{t.Fatal(e)}
 if len(r.Steps)!=1||!validPrivateDeck(r.Steps[0].Deck){t.Fatal("missing private deck")}
 for n:=0;s.Phase!="complete"&&n<2000;n++{a=LegalActions(s)[0];s,e=RecordAuthority(&r,s,a);if e!=nil{t.Fatal(e)}}
 if s.Phase!="complete"{t.Fatal("match did not terminate")}
 restored,e:=ReplayAuthority(r);if e!=nil||!reflect.DeepEqual(restored,s){t.Fatal("authority replay mismatch",e)}
 for _,step:=range r.Steps{if step.Action.Type=="deal"{if !validPrivateDeck(step.Deck){t.Fatal("invalid stored shuffle")}}else if step.Deck!=nil{t.Fatal("unexpected private deck")}}
}
