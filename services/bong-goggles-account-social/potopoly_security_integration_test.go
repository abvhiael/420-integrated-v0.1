//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "strings"
 "testing"
)

func TestPT15AuthenticatedSecurity(t *testing.T) {
 store,h,ids,cookies:=pt11Fixture(t)
 p:=h.Potopoly
 ctx:=context.Background()
 v,e:=p.Create(ctx,ids[0],"public","Classic",2)
 if e!=nil {t.Fatal(e)}
 r:=pt11Decode(t,v)
 id:=r.ID
 pt11Cleanup(t,store,id)
 r=pt11Change(t,p,ids[1],id,r.Revision,"join",1,nil)
 for i:=0;i<2;i++ {r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)}
 r=pt11Change(t,p,ids[0],id,r.Revision,"start",0,nil)
 path:=pt11Base+"/"+id+"/change"
 before,digest:=pt13Read(t,p,id)
 denied:=0
 reject:=func(label string,who int,payload string,codes ...int) {
  t.Helper()
  w:=request(h,"POST",path,payload,cookies[who])
  valid:=false
  for _,c:=range codes {valid=valid||w.Code==c}
  if !valid {t.Fatalf("%s: status %d, %s",label,w.Code,w.Body.String())}
  after,d:=pt13Read(t,p,id)
  if after.Revision!=before.Revision || !bytes.Equal(after.State,before.State)||!bytes.Equal(d,digest) {t.Fatalf("%s mutated state",label)}
  denied++
 }
 intent:=func(raw string) string {return fmt.Sprintf(`{"requestId":%q,"expectedRevision":%d,"action":"act","intent":%s}`,pt11ID(t),r.Revision,raw)}
 reject("out-of-turn",1,intent(`{"kind":"roll"}`),409)
 reject("outsider",8,intent(`{"kind":"roll"}`),403,404)
 reject("subject impersonation",0,body(PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,ExpectedSubject:ids[1],Action:"act",Intent:pt11Intent("roll",nil)}),403)
 for _,raw:=range []string{`{"kind":"roll","d1":6,"d2":6}`,`{"kind":"roll","actor":1}`,`{"kind":"roll","kind":"buy"}`,`{"kind":"bid","amount":1,"amount":1500}`,`{"kind":"offer-trade","other":1,"giveCash":-1}`,`{"kind":"offer-trade","other":1,"giveCash":1501}`,`{"kind":"offer-trade","other":1,"give":[3]}`,`{"kind":"mortgage","space":3}`,`{"kind":"draw-card","card":5}`,`{"kind":"roll","state":{"pot":999999}}`,`{"kind":"roll","assets":[{"owner":0}]}`,`{"kind":"offer-trade","other":1,"give":[3,3]}`} {reject(raw,0,intent(raw),400)}
 reject("oversize",0,intent(`{"kind":"roll","extra":"`+strings.Repeat("x",5000)+`"}`),400)
 for i:=0;i<2;i++ {
  w:=request(h,"GET",pt11Base+"/"+id,"",cookies[i])
  if w.Code!=200 {t.Fatal(w.Code)}
  var out struct{Room struct{State map[string]json.RawMessage; Actions []json.RawMessage}}
  if json.Unmarshal(w.Body.Bytes(),&out)!=nil {t.Fatal("projection")}
  for _,k:=range []string{"decks","releaseOwners","payments"} {if _,ok:=out.Room.State[k];ok {t.Fatal("private projection",k)}}
  if i==1&&len(out.Room.Actions)!=0 {t.Fatal("inactive actor actions")}
 }
 // Commit a legitimate cash trade; same UUID and same subject replay only.
 x:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("offer-trade",map[string]any{"other":1,"giveCash":50})}
 v,e=p.Change(ctx,ids[0],id,x);if e!=nil {t.Fatal(e)}
 r=pt11Decode(t,v)
 x2:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("accept-trade",nil)}
 v,e=p.Change(ctx,ids[1],id,x2);if e!=nil {t.Fatal(e)}
 r=pt11Decode(t,v)
 committed,cd:=pt13Read(t,p,id)
 for i:=0;i<2;i++ {v,e=p.Change(ctx,ids[1],id,x2);if e!=nil||pt11Decode(t,v).Revision!=r.Revision {t.Fatal("duplicate settlement",e)}}
 changed:=x2;changed.Intent=pt11Intent("cancel-trade",nil)
 if _,e=p.Change(ctx,ids[1],id,changed);e!=ErrConflict {t.Fatal("changed duplicate",e)}
 if _,e=p.Change(ctx,ids[0],id,x2);e!=ErrConflict {t.Fatal("cross-subject duplicate",e)}
 after,ad:=pt13Read(t,p,id)
 if !bytes.Equal(after.State,committed.State)||!bytes.Equal(ad,cd)||after.Revision!=committed.Revision {t.Fatal("duplicate changed committed state")}
 chat:=pt11Base+"/"+id+"/chat"
 for _,a:=range []PotopolyChatAction{{Action:"send",RequestID:pt11ID(t),Body:strings.Repeat("x",501)},{Action:"send",RequestID:pt11ID(t),Body:"bad",Target:ids[8]},{Action:"send",RequestID:pt11ID(t),Body:"bad",Sequence:1},{Action:"report",Sequence:999,Reason:"spam"}} {
  w:=request(h,"POST",chat,body(a),cookies[0]);if w.Code!=400&&w.Code!=404 {t.Fatal("chat abuse accepted",w.Code,w.Body.String())}
 }
 msg:=PotopolyChatAction{Action:"send",RequestID:pt11ID(t),Body:"PT15 moderation fixture"}
 if w:=request(h,"POST",chat,body(msg),cookies[0]);w.Code!=200 {t.Fatal("chat",w.Code)}
 msg.Body="changed";if w:=request(h,"POST",chat,body(msg),cookies[0]);w.Code!=409 {t.Fatal("chat duplicate",w.Code)}
 if w:=request(h,"GET",chat,"",cookies[8]);w.Code!=404 {t.Fatal("chat outsider",w.Code)}
 // Reach an actual auction through legal server-authoritative commands.
 for step:=0;step<80;step++ {
  var state struct{Phase string}
  if json.Unmarshal(r.State,&state)!=nil {t.Fatal("state")}
  if state.Phase=="buy" {
   r=pt11Change(t,p,ids[r.Actor],id,r.Revision,"act",0,func(x *PotopolyChange){x.Intent=pt11Intent("auction",nil)})
   break
  }
  av:=pt11Get(t,p,ids[r.Actor],id)
  if len(av.Actions)==0 {t.Fatal("missing legal action",state.Phase)}
  a:=av.Actions[0];fields:=map[string]any{}
  if a.Kind=="bid" {fields["amount"]=a.Amount}
  if a.Kind=="use-release" {fields["card"]=a.Card}
  r=pt11Change(t,p,ids[r.Actor],id,r.Revision,"act",0,func(x *PotopolyChange){x.Intent=pt11Intent(a.Kind,fields)})
 }
 var auctionState struct{Phase string}
 if json.Unmarshal(r.State,&auctionState)!=nil||auctionState.Phase!="auction" {t.Fatal("auction not reached")}
 actor:=r.Actor;av:=pt11Get(t,p,ids[actor],id);amount:=0
 for _,a:=range av.Actions {if a.Kind=="bid" {amount=a.Amount}}
 if amount<1 {t.Fatal("no legal bid")}
 bid:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("bid",map[string]any{"amount":amount})}
 bid2:=bid;bid2.RequestID=pt11ID(t)
 ch:=make(chan error,2)
 go func(){_,e:=p.Change(ctx,ids[actor],id,bid);ch<-e}()
 go func(){_,e:=p.Change(ctx,ids[actor],id,bid2);ch<-e}()
 success:=0
 for i:=0;i<2;i++ {e:=<-ch;if e==nil {success++}else if e!=ErrConflict {t.Fatal("auction race",e)}}
 if success!=1||pt11Get(t,p,ids[actor],id).Revision!=r.Revision+1 {t.Fatal("auction race accepted twice")}
 t.Logf("PT15 SECURITY PASS: %d atomic denial probes, hidden projection, exactly-once settlement, serialized auction, chat rejection and replay",denied)
}
