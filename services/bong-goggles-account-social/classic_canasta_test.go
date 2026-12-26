package social
import(
 "bytes"
 "encoding/json"
 "testing"
 ca "github.com/420integrated/420-integrated/packages/canasta"
)
func TestCA05CommandAndProjectionBoundary(t *testing.T){
 for _,raw:=range []string{`{"type":"draw","seat":0,"version":0,"card":"x"}`,`{"type":"respond","seat":0,"version":0}`,`{"type":"draw","Seat":0,"version":0}`,`{"type":"meld","seat":0,"version":0,"melds":[{"Rank":"k","cards":[]}]}`,`{"type":"draw","seat":0,"version":null}`}{if _,e:=canastaCommand([]byte(raw));e==nil{t.Fatal("accepted malformed",raw)}}
 for players:=2;players<=4;players++{s,e:=ca.New(players);if e!=nil{t.Fatal(e)}
  for i:=0;i<players;i++{p,e:=ca.Project(s,i);if e!=nil{t.Fatal(e)};p["legalWitnesses"]=ca.LegalMoves(s,i);b,_:=json.Marshal(p)
   for _,id:=range s.Stock{if bytes.Contains(b,[]byte("\""+id+"\"")){t.Fatal("stock leaked",id)}}
   for j,h:=range s.Hands{for _,id:=range h{if bytes.Contains(b,[]byte("\""+id+"\""))!=(i==j){t.Fatal("private hand boundary",i,j,id)}}}
  }
  for _,difficulty:=range []string{"easy","medium","hard"}{seat:=canastaTurn(s);c,e:=canastaComputer(s,seat,difficulty);if e!=nil||!ca.Apply(s,c,nil).OK{t.Fatal("computer command invalid",players,difficulty,e)}}
 }
}
