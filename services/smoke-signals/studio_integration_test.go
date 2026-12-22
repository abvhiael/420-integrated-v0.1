//go:build ss04_integration

package smokesignals

import(
 "context"
 "encoding/json"
 "strings"
 "testing"
 "time"
)
func TestSS12StudioAnalyticsAndSchedule(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 a,other:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 p:=ss04Publish(t,db,a,ss04Draft(t,db,a,"public","public creator content"))
 private:=ss04Publish(t,db,a,ss04Draft(t,db,a,"private","private creator content"))
 draft:=ss04Draft(t,db,a,"public","scheduled content")
 when:=time.Now().Add(2*time.Hour).UTC()
 s:=ss04Command(t,db,a,SignalCommand{Action:"schedule",ID:draft.ID,Revision:draft.Revision,ScheduledAt:&when})
 foreign:=ss04Publish(t,db,other,ss04Draft(t,db,other,"public","foreign creator content"))
 actors:=[]string{};for i:=0;i<5;i++{actor:=ss04Profile(t,db,true);actors=append(actors,actor)
  if _,e:=db.Exec("INSERT INTO smoke_signals.engagement(actor,publication_id,kind) VALUES($1,$2,'like')",actor,p.ID);e!=nil{t.Fatal(e)}
  if _,e:=db.Exec("INSERT INTO smoke_signals.accepted_followers(author,follower) VALUES($1,$2)",a,actor);e!=nil{t.Fatal(e)}
  if i<4{if _,e:=db.Exec("INSERT INTO smoke_signals.engagement(actor,publication_id,kind) VALUES($1,$2,'repost')",actor,p.ID);e!=nil{t.Fatal(e)}}
 }
 if _,e:=db.Exec("INSERT INTO smoke_signals.engagement(actor,publication_id,kind) VALUES($1,$2,'bookmark')",actors[0],p.ID);e!=nil{t.Fatal(e)}
 v,e:=h.studioDashboard(ctx,a);if e!=nil||v.Published!=2||v.Scheduled!=1||v.Drafts!=0||v.Followers==nil||*v.Followers!=5||v.EngagedAudience==nil||*v.EngagedAudience!=5||v.RewardAvailable{t.Fatal("dashboard",v,e)}
 for _,x:=range v.Publications{switch x.ID{case p.ID:if x.Likes==nil||*x.Likes!=5||x.Reposts!=nil{t.Fatal("small counts",x)}
 case private.ID:if x.Likes!=nil||x.Reposts!=nil{t.Fatal("private analytics",x)}
 case s.ID:if x.State!="scheduled"||x.ScheduledAt==nil{t.Fatal("schedule",x)}
 default:t.Fatal("foreign publication",x)}}
 raw,_:=json.Marshal(v);for _,a:=range append(actors,foreign.ID){if strings.Contains(string(raw),a){t.Fatal("identity leak")}}
 if _,e=h.ApplySignal(ctx,other,SignalCommand{CommandID:ss04ID(t),Action:"unschedule",ID:s.ID,Revision:s.Revision});e==nil{t.Fatal("foreign schedule mutation")}
 uns:=ss04Command(t,db,a,SignalCommand{Action:"unschedule",ID:s.ID,Revision:s.Revision});if uns.State!="draft"{t.Fatal(uns)}
}
func TestSS12PremiumIsolationAndImmutableTerms(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 merchant:="0x"+strings.Repeat("a",64);offer,id:=ss04ID(t),ss04ID(t)
 if _,e:=db.Exec("INSERT INTO smoke_signals.studio_business(subject,merchant,label) VALUES($1,$2,'Creator')",a,merchant);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("INSERT INTO smoke_signals.studio_offers(id,creator,kind,title,price,days) VALUES($1,$2,'subscription','Membership',100,30)",offer,a);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("INSERT INTO smoke_signals.studio_premium(id,offer_id,title,body) VALUES($1,$2,'Premium','Private subscriber material')",id,offer);e!=nil{t.Fatal(e)}
 if s,e:=h.premiumBody(ctx,a,id);e!=nil||s!="Private subscriber material"{t.Fatal("owner read",s,e)}
 if s,e:=h.premiumBody(ctx,b,id);e==nil||s!=""{t.Fatal("unpaid content",s,e)}
 catalog,e:=h.studioPremiumCatalog(ctx,b);if e!=nil||len(catalog)<1{t.Fatal("catalog",catalog,e)};raw,_:=json.Marshal(catalog);if strings.Contains(string(raw),"Private subscriber material"){t.Fatal("catalog leaked body")}
 ss04Visible(t,h,b,id,false)
 if _,e=db.Exec("INSERT INTO smoke_signals.studio_offers(id,creator,kind,title,price,days) VALUES($1,$2,'subscription','Bad term',0,0)",ss04ID(t),a);e==nil{t.Fatal("invalid price and term")}
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deleted',display_name='',public=false WHERE subject=$1",a);e!=nil{t.Fatal(e)}
 var body string;var enabled bool;if e=db.QueryRow("SELECT body,enabled FROM smoke_signals.studio_premium WHERE id=$1",id).Scan(&body,&enabled);e!=nil||body!="Deleted"||enabled{t.Fatal("privacy erasure",body,enabled,e)}
}
func TestSS12ExactCommercialAmounts(t *testing.T){
 for _,s:=range []string{"","0","-1","1.5","1e3","001",strings.Repeat("9",78)}{if _,e:=commerceAmount(s);e==nil{t.Fatal("accepted",s)}}
 n,e:=commerceAmount("1000000000000000001");if e!=nil||n.String()!="1000000000000000001"||len(commerceNum(n))!=66{t.Fatal(n,e)}
}
