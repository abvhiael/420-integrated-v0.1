package social

import("encoding/json";"testing")

func TestGO8ScoreProjection(t *testing.T){
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 for _,seat:=range []int{0,1,0,1}{
  move:="pass";f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Phase=="scoring"{move="accept"}
  raw,_,_,_,e=a.Apply(raw,seat,json.RawMessage(`{"type":"`+move+`"}`));if e!=nil{t.Fatal(e)}
  view,e:=a.View(raw,0);if e!=nil||len(view)>classicMaxActionBytes{t.Fatal("bounded view",e,len(view))}
  var v struct{Phase,Territory string;Scores,ProposedScores []int;Accepted []bool};if e=json.Unmarshal(view,&v);e!=nil{t.Fatal(e)}
  if v.Phase=="scoring"||v.Phase=="finished"{if len(v.Territory)!=361{t.Fatal("missing classification")};for _,c:=range v.Territory{if c!='7'{t.Fatal("empty board must be neutral")}};if v.ProposedScores[0]!=0||v.ProposedScores[1]!=13{t.Fatal("score",v.ProposedScores)}}
  if v.Phase=="finished"&&(v.Scores[0]!=0||v.Scores[1]!=13||!v.Accepted[0]||!v.Accepted[1]){t.Fatal("final score",v)}
 }
 if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"place","point":180}`));e==nil{t.Fatal("terminal mutation")}
}
