package mahjongwall

import (
 "bytes"
 "compress/gzip"
 "encoding/json"
 "os"
 "reflect"
 "testing"
)

func TestMJ6RestoreAndProjection(t *testing.T){
 f,e:=os.Open("../../../qualification/mj3-8/match-traces.json.gz");if e!=nil{t.Fatal(e)};defer f.Close();z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close()
 var traces []matchTrace;if e=json.NewDecoder(z).Decode(&traces);e!=nil{t.Fatal(e)}
 states:=0;for _,tr:=range traces{
  snaps:=[]MatchSnapshot{tr.Initial};for _,st:=range tr.Steps{if !st.Reject&&st.Snapshot!=nil{snaps=append(snaps,*st.Snapshot)}}
  for _,s:=range snaps{
   m,e:=RestoreMatch(s);if e!=nil{t.Fatalf("%s hand %d phase %s: %v",tr.Name,s.HandNumber,s.Phase,e)}
   copy,e:=m.Snapshot();if e!=nil||!reflect.DeepEqual(copy,s){t.Fatal("restored divergence",e)}
   for seat:=0;seat<4;seat++{
    v,e:=ProjectSeat(s,seat);if e!=nil{t.Fatal(e)};if !reflect.DeepEqual(v.Hand,s.Hand.Players[seat].Hand){t.Fatal("wrong private rack")}
    raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)}
    for _,key:=range []string{"\"wall\":","\"responses\":","\"choices\":","\"pending\":","\"winningId\":","\"initialPoints\":"}{if bytes.Contains(raw,[]byte(key)){t.Fatal("private field leaked",key)}}
    for _,id:=range s.Hand.Wall[s.Hand.Head:s.Hand.Tail]{if bytes.Contains(raw,[]byte("\""+id+"\"")){t.Fatal("future wall leak")}}
    for j,p:=range s.Hand.Players{if j==seat{continue};for _,id:=range p.Hand{if bytes.Contains(raw,[]byte("\""+id+"\"")){t.Fatal("opponent concealed leak")}}}
    a,e:=LegalMatchActions(s,seat);if e!=nil||len(a)!=len(v.Actions){t.Fatal("actions",e)}
    if len(a)>0{for _,d:=range []string{"easy","medium","hard"}{cmd,e:=ChooseComputer(v,d);if e!=nil{t.Fatal(e)};valid:=false;for _,x:=range a{if reflect.DeepEqual(x,cmd){valid=true}};if !valid{t.Fatal("illegal computer action")};for _,x:=range v.Actions{if x.Kind=="mahjong"&&!reflect.DeepEqual(x.Command,cmd){t.Fatal("declined legal win")}}}}
   };states++
  }
 }
 if states!=310{t.Fatal("trace inventory",states)}
 m,e:=NewSecureMatch();if e!=nil{t.Fatal(e)};s,e:=m.Snapshot();if e!=nil{t.Fatal(e)};s.Points[0]++;if _,e=RestoreMatch(s);e==nil{t.Fatal("corrupt balances accepted")}
 t.Logf("MJ6 RESTORE PASS states=%d projections=%d",states,states*4)
}
