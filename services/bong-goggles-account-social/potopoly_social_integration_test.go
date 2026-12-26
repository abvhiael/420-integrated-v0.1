//go:build account420_integration

package social
import("context";"encoding/json";"testing";"strings")
func TestPT12AchievementThresholds(t *testing.T){
 s:=PotopolyStats{Purchases:1,Wins:25,GrowRooms:1,Complexes:1,Networks:true,Utilities:true,JackpotCash:10000,Jackpots:10,Trades:50,Comeback:true,HardSeven:true,Corporate:true,Pacifist:true,Multiplayer:50}
 if len(pt12Achievements(s))!=15||len(pt12Achievements(PotopolyStats{}))!=0{t.Fatal("achievement coverage")}
 s.JackpotCash=9999;s.Jackpots=9;s.Trades=49;s.Multiplayer=49;s.Wins=24;if len(pt12Achievements(s))!=10{t.Fatal("threshold boundaries",pt12Achievements(s))}
 var a,b pt12State;_ = json.Unmarshal([]byte(`{"players":[{"cash":1500},{"cash":1500}],"assets":[],"trade":{"from":0,"to":1,"giveCash":50,"takeCash":0}}`),&a)
 for len(a.Assets)<40{a.Assets=append(a.Assets,struct{Owner,Level int}{Owner:-1})};raw,_:=json.Marshal(a);_ = json.Unmarshal(raw,&b);b.Players[0].Cash=1450;b.Players[1].Cash=1550
 f,e:=pt12Observe(a,b,"accept-trade");if e!=nil||f[0].Trades!=1||f[0].TradeGiven!=50||f[1].TradeReceived!=50{t.Fatal("trade observation",f,e)}
}
func TestPT12SocialAuthorityAndHistory(t *testing.T){
 store,h,ids,cookies:=pt11Fixture(t);p:=h.Potopoly;ctx:=context.Background()
 v,e:=p.Create(ctx,ids[0],"public","Quick Hit",3);if e!=nil{t.Fatal(e)};r:=pt11Decode(t,v);id:=r.ID;pt11Cleanup(t,store,id)
 for i:=1;i<3;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"join",i,nil)}
 for i:=0;i<3;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)};r=pt11Change(t,p,ids[0],id,r.Revision,"start",0,nil);match:=r.MatchID
 chat:=pt11Base+"/"+id+"/chat"
 if w:=request(h,"GET",chat,"",cookies[8]);w.Code!=404{t.Fatal("outsider",w.Code)}
 msg:=PotopolyChatAction{Action:"send",RequestID:pt11ID(t),Body:"Private trade terms",Target:ids[1]};for k:=0;k<2;k++{if w:=request(h,"POST",chat,body(msg),cookies[0]);w.Code!=200{t.Fatal("send",w.Code,w.Body.String())}}
 list,e:=p.Chat(ctx,ids[1],id,nil);if e!=nil||len(list)!=1{t.Fatal("idempotent private message",list,e)}
 if list,e=p.Chat(ctx,ids[2],id,nil);e!=nil||len(list)!=0{t.Fatal("private leak",list,e)}
 if _,e=p.Chat(ctx,ids[2],id,&PotopolyChatAction{Action:"report",Sequence:1,Reason:"other"});e!=ErrNotFound{t.Fatal("private moderation leak",e)}
 if _,e=p.Chat(ctx,ids[1],id,&PotopolyChatAction{Action:"report",Sequence:1,Reason:"harassment"});e!=nil{t.Fatal(e)}
 if _,e=p.Chat(ctx,ids[1],id,&PotopolyChatAction{Action:"hide",Sequence:1});e!=nil{t.Fatal(e)}
 if list,e=p.Chat(ctx,ids[0],id,nil);e!=nil||len(list)!=1{t.Fatal("private hide scope",list,e)}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if list,e=p.Chat(ctx,ids[1],id,nil);e!=nil||len(list)!=0{t.Fatal("blocked",list,e)}
 msg.RequestID=pt11ID(t);if _,e=p.Chat(ctx,ids[0],id,&msg);e!=ErrNotFound{t.Fatal("blocked send",e)}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",false);e!=nil{t.Fatal(e)}
 r=pt11Change(t,p,ids[0],id,r.Revision,"act",0,func(x *PotopolyChange){x.Intent=pt11Intent("offer-trade",map[string]any{"other":1,"giveCash":50})})
 accept:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,Action:"act",Intent:pt11Intent("accept-trade",nil)}
 for k:=0;k<2;k++{v,e=p.Change(ctx,ids[1],id,accept);if e!=nil{t.Fatal(e)};r=pt11Decode(t,v)}
 s,e:=p.Statistics(ctx,ids[0]);if e!=nil||s.Trades!=1||s.TradeGiven!=50||s.Completed!=0{t.Fatal("trade stats",s,e)}
 for k:=0;k<650&&r.Status!="complete";k++{if _,e=store.DB.Exec("UPDATE bg_account_social.potopoly_rooms SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1",id);e!=nil{t.Fatal(e)};if e=p.Work(ctx);e!=nil{t.Fatal(e)};r=pt11Get(t,p,ids[0],id)}
 if r.Status!="complete"{t.Fatal("worker match not complete")}
 histories,e:=p.History(ctx,ids[0]);if e!=nil||len(histories)!=1||histories[0].MatchID!=match{t.Fatal("history",histories,e)}
 s,e=p.Statistics(ctx,ids[0]);if e!=nil||s.Completed!=1||s.Multiplayer!=1||s.Trades!=1{t.Fatal("complete stats",s,e)}
 if _,e=p.Share(ctx,ids[8],match,nil);e!=ErrNotFound{t.Fatal("share outsider",e)}
 xp,e:=NewContributions(store);if e!=nil{t.Fatal(e)};before,e:=xp.Summary(ctx,ids[0]);if e!=nil{t.Fatal(e)}
 post,e:=p.Share(ctx,ids[0],match,xp);if e!=nil{t.Fatal(e)};again,e:=p.Share(ctx,ids[0],match,xp);if e!=nil||again!=post{t.Fatal("share idempotency",e)}
 after,e:=xp.Summary(ctx,ids[0]);if e!=nil||after.Total-before.Total!=5{t.Fatal("canonical post XP",before.Total,after.Total,e)}
 t.Cleanup(func(){_,_=store.DB.Exec("DELETE FROM bg_account_social.potopoly_shares WHERE match_id=$1",match)})
 if e=p.RankConsent(ctx,ids[0],true);e!=nil{t.Fatal(e)};ranks,e:=p.Leaderboard(ctx,ids[1]);if e!=nil{t.Fatal(e)};for _,v:=range ranks{if v.Subject==ids[0]{t.Fatal("minimum sample")}}
 for i:=0;i<3;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)};r=pt11Change(t,p,ids[0],id,r.Revision,"rematch",0,nil)
 histories,e=p.History(ctx,ids[0]);if e!=nil||len(histories)!=1||histories[0].MatchID!=match||r.MatchID==match{t.Fatal("history survives rematch",e)}
 if w:=request(h,"GET",pt11Base+"/social/statistics","",cookies[0]);w.Code!=200||!strings.Contains(w.Body.String(),"\"completed\":1"){t.Fatal("stats API",w.Code,w.Body.String())}
}
