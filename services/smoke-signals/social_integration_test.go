//go:build ss04_integration
package smokesignals
import("context";"database/sql";"errors";"strings";"sync";"testing")
func ss05Handle(id string)string{return "ss_"+strings.ReplaceAll(id,"-","")[:20]}
func ss05Apply(t *testing.T,db *sql.DB,a,action,handle,id,term string)SocialCommand{
 t.Helper();c:=SocialCommand{CommandID:ss04ID(t),Action:action,Handle:handle,SignalID:id,Term:term};if e:=applySocial(context.Background(),db,a,c);e!=nil{t.Fatal(action,e)};return c
}
func TestSS05SocialGraph(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};a,b,c:=ss04Profile(t,db,false),ss04Profile(t,db,true),ss04Profile(t,db,true)
 ha,hb,hc:=ss05Handle(a),ss05Handle(b),ss05Handle(c)
 s:=ss04Publish(t,db,a,ss04Draft(t,db,a,"public","private profile signal"))
 ss04Visible(t,h,b,s.ID,false)
 request:=ss05Apply(t,db,b,"follow",ha,"","")
 m,e:=h.socialMember(ctx,b,ha);if e!=nil||m.Following||!m.Requested{t.Fatal("private request",m,e)}
 if _,e=h.socialMember(ctx,"",ha);!errors.Is(e,sql.ErrNoRows){t.Fatal("guest private identity",e)}
 rows,e:=h.socialMembers(ctx,a,"requests","",30,0);if e!=nil||len(rows)!=1||rows[0].Handle!=hb{t.Fatal("private requests",rows,e)}
 ss05Apply(t,db,c,"accept",hb,"","");ss04Visible(t,h,b,s.ID,false)
 ss05Apply(t,db,a,"accept",hb,"","");ss04Visible(t,h,b,s.ID,true)
 rows,e=h.socialMembers(ctx,b,"following","",30,0);if e!=nil||len(rows)!=1||rows[0].Handle!=ha{t.Fatal("following list",rows,e)}
 ss05Apply(t,db,b,"unfollow",ha,"","");ss04Visible(t,h,b,s.ID,false)
 if e=applySocial(ctx,db,b,request);!errors.Is(e,ErrSignalConflict){t.Fatal("replayed follow resurrected",e)}
 ss05Apply(t,db,b,"follow",ha,"","");ss05Apply(t,db,a,"reject",hb,"","")
 m,e=h.socialMember(ctx,b,ha);if e!=nil||m.Requested||m.Following{t.Fatal("reject",m,e)}
 ss05Apply(t,db,a,"follow",hc,"","")
 ss05Apply(t,db,c,"follow",ha,"","");ss05Apply(t,db,a,"accept",hc,"","")
 ss05Apply(t,db,a,"block",hc,"","")
 for _,pair:=range [][2]string{{a,hc},{c,ha}}{if _,e=h.socialMember(ctx,pair[0],pair[1]);!errors.Is(e,sql.ErrNoRows){t.Fatal("block lookup",e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.accepted_followers WHERE (author=$1 AND follower=$2) OR (author=$2 AND follower=$1)",a,c).Scan(&n);e!=nil||n!=0{t.Fatal("block removes both edges",n,e)}
 ss04Visible(t,h,c,s.ID,false)
 if e=applySocial(ctx,db,c,SocialCommand{CommandID:ss04ID(t),Action:"follow",Handle:ha});!errors.Is(e,ErrSignalForbidden){t.Fatal("blocked follow",e)}
 ss05Apply(t,db,a,"unblock",hc,"","");ss04Visible(t,h,c,s.ID,false)
}
func TestSS05EngagementVisibilityAndReplay(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};a,b,c:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 ha,hb:=ss05Handle(a),ss05Handle(b)
 s:=ss04Publish(t,db,a,ss04Draft(t,db,a,"public","Smoke #garden and flowers"))
 var wg sync.WaitGroup
 for i:=0;i<6;i++{cmd:=SocialCommand{CommandID:ss04ID(t),Action:"like",SignalID:s.ID};wg.Add(1);go func(){defer wg.Done();if e:=applySocial(ctx,db,b,cmd);e!=nil{t.Error(e)}}()};wg.Wait()
 counts,e:=engagementFor(ctx,db,c,s.ID);if e!=nil||counts.Likes!=1||counts.Liked{t.Fatal("authoritative counts",counts,e)}
 like:=ss05Apply(t,db,b,"like","",s.ID,"");ss05Apply(t,db,b,"unlike","",s.ID,"")
 if e=applySocial(ctx,db,b,like);!errors.Is(e,ErrSignalConflict){t.Fatal("like replay",e)}
 ss05Apply(t,db,b,"repost","",s.ID,"");ss05Apply(t,db,b,"bookmark","",s.ID,"")
 rows,e:=h.reposts(ctx,c,hb,30,0);if e!=nil||len(rows)!=1||rows[0].Signal.ID!=s.ID{t.Fatal("repost",rows,e)}
 marks,e:=h.socialSignals(ctx,b,"bookmarks","",30,0);if e!=nil||len(marks)!=1{t.Fatal("bookmark",marks,e)}
 marks,e=h.socialSignals(ctx,c,"bookmarks","",30,0);if e!=nil||len(marks)!=0{t.Fatal("bookmark leak",e)}
 ss05Apply(t,db,a,"pin","",s.ID,"")
 if e=applySocial(ctx,db,b,SocialCommand{CommandID:ss04ID(t),Action:"pin",SignalID:s.ID});!errors.Is(e,ErrSignalForbidden){t.Fatal("foreign pin",e)}
 pin2:=ss04Publish(t,db,a,ss04Draft(t,db,a,"public","second"))
 ss05Apply(t,db,a,"pin","",pin2.ID,"")
 pins,e:=h.socialSignals(ctx,c,"pinned",ha,30,0);if e!=nil||len(pins)!=1||pins[0].ID!=pin2.ID{t.Fatal("one pin",pins,e)}
 quote:=ss04Command(t,db,b,SignalCommand{Action:"create",QuoteID:s.ID,Audience:"public",Parts:[]string{"quote"}});quote=ss04Publish(t,db,b,quote)
 nested:=ss04Command(t,db,c,SignalCommand{Action:"create",ParentID:quote.ID,ParentPart:1,Audience:"public",Parts:[]string{"reply to quote"}});nested=ss04Publish(t,db,c,nested)
 ss04Visible(t,h,"",nested.ID,true)
 counts,e=engagementFor(ctx,db,c,s.ID);if e!=nil||counts.Likes!=0||counts.Reposts!=1||counts.Quotes!=1{t.Fatal("derived counts",counts,e)}
 ss05Apply(t,db,c,"mute_hashtag","","","#GARDEN")
 ok,e:=CanDeliverSocial(ctx,db,nested.ID,b,c);if e!=nil||ok{t.Fatal("muted ancestor notification",ok,e)}
 list,e:=h.listSignals(ctx,c,"public","",50,0);if e!=nil{t.Fatal(e)};for _,p:=range list{if p.ID==s.ID||p.ID==quote.ID{t.Fatal("muted hashtag leaked",p.ID)}}
 ss05Apply(t,db,c,"unmute_hashtag","","","garden")
 ss05Apply(t,db,c,"mute_keyword","","","FLOWERS")
 ok,e=CanDeliverSocial(ctx,db,s.ID,b,c);if e!=nil||ok{t.Fatal("muted keyword",ok,e)}
 ss05Apply(t,db,c,"unmute_keyword","","","flowers")
 ss05Apply(t,db,c,"mute",ha,"","");rows,e=h.reposts(ctx,c,hb,30,0);if e!=nil||len(rows)!=0{t.Fatal("muted original via repost",rows,e)}
 ss05Apply(t,db,c,"unmute",ha,"","")
 ok,e=CanDeliverSocial(ctx,db,s.ID,b,c);if e!=nil||!ok{t.Fatal("eligible notification",ok,e)}
 ss05Apply(t,db,a,"block",hb,"","")
 ss04Visible(t,h,b,s.ID,false);ss04Visible(t,h,"",quote.ID,false);ss04Visible(t,h,c,nested.ID,true) // owner can recover only own reply
 ss04Visible(t,h,"",nested.ID,false)
 rows,e=h.reposts(ctx,c,hb,30,0);if e!=nil||len(rows)!=0{t.Fatal("blocked relationship leaked through third-party repost",rows,e)}
 ok,e=CanDeliverSocial(ctx,db,s.ID,b,c);if e!=nil||ok{t.Fatal("blocked sender delivery",ok,e)}
 if _,e=applySignal(ctx,db,b,SignalCommand{CommandID:ss04ID(t),Action:"create",QuoteID:s.ID,Audience:"public",Parts:[]string{"forged quote"}});!errors.Is(e,ErrSignalForbidden){t.Fatal("blocked quote accepted",e)}
 if _,e=engagementFor(ctx,db,b,s.ID);!errors.Is(e,sql.ErrNoRows){t.Fatal("blocked count disclosed",e)}
 ss05Apply(t,db,a,"unblock",hb,"","")
 counts,e=engagementFor(ctx,db,c,s.ID);if e!=nil||counts.Reposts!=0{t.Fatal("block removal restored repost",counts,e)}
 ss05Apply(t,db,b,"repost","",s.ID,"");ss05Apply(t,db,b,"unrepost","",s.ID,"")
 ss05Apply(t,db,b,"bookmark","",s.ID,"");ss05Apply(t,db,b,"unbookmark","",s.ID,"")
 ss05Apply(t,db,a,"unpin","",pin2.ID,"")
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deleted',display_name='',public=false WHERE subject=$1",b);e!=nil{t.Fatal(e)}
 var n int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.engagement WHERE actor=$1",b).Scan(&n);e!=nil||n!=0{t.Fatal("lifecycle cleanup",n,e)}
}
func TestSS05CommandValidation(t *testing.T){
 id:=ss04ID(t);for _,c:=range []SocialCommand{{CommandID:id,Action:"like",SignalID:id,Handle:"forged"},{CommandID:id,Action:"follow",Handle:"x"},{CommandID:id,Action:"set_count",SignalID:id},{CommandID:"bad",Action:"follow",Handle:"valid"}}{if _,e:=socialKind(c);e==nil{t.Fatal("invalid accepted",c)}}
 if _,ok:=normalizeTerm("#foo bar","hashtag");ok{t.Fatal("invalid tag")}
 if v,ok:=normalizeTerm("#日本語","hashtag");!ok||v!="日本語"{t.Fatal("Unicode tag",v)}
}
