package social

import(
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "slices"
 "strings"
 "testing"
 ff "github.com/420integrated/420-integrated/packages/forty-fives/rulesgo"
)
func TestFF08TopologyAndProjection(t *testing.T){
 for n:=1;n<=11;n++{
  want:=slices.Contains([]int{2,3,4,5,6,8,10},n)
  if classicSeatsValid("45s",n)!=want{t.Fatal("seat validity",n)}
  if !want{continue}
  teams,_:=ff.Seating(n);c:=ffDefaultConfig();r,s,e:=ff.NewAuthority(ffRules(c,n));if e!=nil{t.Fatal(e)}
  s,e=ff.RecordAuthority(&r,s,ff.LegalActions(s)[0]);if e!=nil{t.Fatal(e)}
  m:=&ffMatch{Private:ffPrivate{Status:"active",Config:c,Replay:r,Presence:make([]ffPresence,n)},Engine:s}
  for i:=0;i<n;i++{if classicTeam("45s",n,i)!=teams[i]{t.Fatal("team",n,i)};m.Seats=append(m.Seats,FFSeat{Seat:i,Subject:string(rune('a'+i)),Team:teams[i]})}
  for i,p:=range m.Seats{
   v:=ffProject(m,p.Subject,0);if v.Seat!=i||!slices.Equal(v.State["hand"].([]string),s.Hands[i]){t.Fatal("own projection")}
   if s.Active==nil||*s.Active!=i{if len(v.State["legalActions"].([]ff.Action))!=0{t.Fatal("foreign legal actions")}}
   if s.Phase=="rob"&&*s.Active!=i&&v.State["active"]!=nil{t.Fatal("rob seat leaked")}
   raw:=ffJSON(v);for _,k:=range []string{`"replay":`,`"seed":`,`"rng":`,`"stock":`,`"hands":`,`"dead":`,`"history":`,`"robbingSeat":`,`"deck":`}{if bytes.Contains(raw,[]byte(k)){t.Fatal("concealed key",k)}}
  }
  spectator:=ffProject(m,"outsider",0);if spectator.Seat!=-1||len(spectator.State["hand"].([]string))!=0||len(spectator.State["legalActions"].([]ff.Action))!=0{t.Fatal("spectator")}
  active:=*s.Active;m.Private.Presence[active].Substituted=true
  if ffProject(m,m.Seats[active].Subject,0).Seat!=-1{t.Fatal("substituted player retained control")}
  for _,diff:=range []string{"easy","medium","hard"}{m.Seats[active].Difficulty=diff;a,e:=ffBotAction(m);if e!=nil||!slices.Contains(ff.LegalActions(s),a){t.Fatal("illegal bot",n,diff,e)}}
 }
 if classicSeatsValid("rummy",5)||classicSeatsValid("chess",3){t.Fatal("unrelated room bounds changed")}
}
func TestFF08StrictWire(t *testing.T){
 c:=ffDefaultConfig();decoded,ok:=ffWireConfig(ffJSON(c));if !ok||!bytes.Equal(ffJSON(c),ffJSON(decoded)){t.Fatal("config decode")}
 for _,raw:=range []string{strings.Replace(string(ffJSON(c)),`"robbing":true`,`"robbing":true,"robbing":false`,1),strings.Replace(string(ffJSON(c)),`"turnSeconds":60`,`"turnSeconds":null`,1),strings.Replace(string(ffJSON(c)),`"preset":"atlantic"`,`"preset":"atlantic","seed":12`,1)}{if _,ok=ffWireConfig([]byte(raw));ok{t.Fatal("invalid config accepted")}}
 id:="11111111-1111-4111-8111-111111111111"
 good:=FFRequest{1,id,2,"play","AH"};b,_:=json.Marshal(good)
 parse:=func(raw string)bool{r:=httptest.NewRequest(http.MethodPost,"/v1/forty-fives-matches/x/action",strings.NewReader(raw));r.Header.Set("Content-Type","application/json");_,ok:=ffWireRequest(r);return ok}
 if !parse(string(b)){t.Fatal("valid command refused")}
 for _,bad:=range []string{strings.Replace(string(b),`"card":"AH"`,`"card":"AH","seat":0`,1),strings.Replace(string(b),`"card":"AH"`,`"card":"ZZ"`,1),strings.Replace(string(b),`"type":"play"`,`"type":"deal"`,1),strings.Replace(string(b),`"version":1`,`"version":1,"version":1`,1),strings.Replace(string(b),`"expectedRevision":2`,`"expectedRevision":null`,1)}{if parse(bad){t.Fatal("invalid command accepted")}}
}
