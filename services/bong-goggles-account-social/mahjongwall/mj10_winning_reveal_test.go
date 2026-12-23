package mahjongwall

import (
 "bytes"
 "compress/gzip"
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

func TestMJ10WinningReveal(t *testing.T){
 f,e:=os.Open("../../../qualification/mj3-8/match-traces.json.gz");if e!=nil{t.Fatal(e)};defer f.Close()
 z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close()
 var traces []matchTrace;if e=json.NewDecoder(z).Decode(&traces);e!=nil{t.Fatal(e)}
 active,wins,draws:=0,0,0
 for _,tr:=range traces{
  snaps:=[]MatchSnapshot{tr.Initial};for _,st:=range tr.Steps{if !st.Reject&&st.Snapshot!=nil{snaps=append(snaps,*st.Snapshot)}}
  for _,s:=range snaps{
   h:=s.Hand
   settled:=(s.Phase=="between-hands"||s.Phase=="complete")&&h.Phase=="terminal"&&h.Result!=nil&&h.Result.Winner!=nil
   for seat:=0;seat<4;seat++{
    v,e:=ProjectSeat(s,seat);if e!=nil{t.Fatal(e)}
    if !settled{if v.Reveal!=nil{t.Fatal("premature reveal")};continue}
    if v.Reveal==nil{t.Fatal("missing settled reveal")}
    winner:=*h.Result.Winner;p:=h.Players[winner]
    want:=[]WinningFace{};for _,id:=range p.Hand{want=append(want,WinningFace{Face:faceOf(id),Winning:h.Result.WinningID!=nil&&id==*h.Result.WinningID})}
    if !reflect.DeepEqual(v.Reveal.Tiles,want)||!reflect.DeepEqual(v.Reveal.Bonuses,facesOf(p.Bonuses)){t.Fatal("winner projection differs")}
    if len(v.Reveal.Melds)!=len(p.Melds){t.Fatal("meld count")}
    for i,m:=range p.Melds{if !reflect.DeepEqual(v.Reveal.Melds[i],PublicMeld{m.Kind,facesOf(m.IDs),len(m.IDs)}){t.Fatal("meld projection differs")}}
    raw,e:=json.Marshal(v.Reveal);if e!=nil{t.Fatal(e)};if bytes.Contains(raw,[]byte("#")){t.Fatal("physical identity leaked")}
   }
   if settled{wins++}else if s.Phase=="playing"{active++}else{draws++}
  }
 }
 if active==0||wins==0{t.Fatal("missing active or settled fixture")}
 t.Logf("MJ10 WINNING REVEAL PASS active=%d wins=%d draws=%d four-seat projections",active,wins,draws)
}
