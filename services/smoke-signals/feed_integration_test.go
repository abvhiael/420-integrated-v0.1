//go:build ss04_integration
package smokesignals
import("context";"database/sql";"errors";"strings";"testing";"time")
func containsFeed(p FeedPage,id string)bool{for _,i:=range p.Items{if i.Signal.ID==id{return true}};return false}
func ss06Feed(t *testing.T,h *Handler,v,mode,q,c string,n int)FeedPage{t.Helper();p,e:=h.feed(context.Background(),v,FeedRequest{Mode:mode,Query:q,Cursor:c,Limit:n});if e!=nil{t.Fatal(mode,e)};return p}
func ss06Post(t *testing.T,db *sql.DB,a,vis,body string)Signal{return ss04Publish(t,db,a,ss04Draft(t,db,a,vis,body))}
func TestSS06FeedsAndCursor(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 a,b,c:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 tag:="feed"+strings.ReplaceAll(a,"-","")[:12]
 first:=ss06Post(t,db,a,"public","first #"+tag)
 second:=ss06Post(t,db,b,"public","second #"+tag)
 third:=ss06Post(t,db,b,"public","third #"+tag)
 hidden:=ss06Post(t,db,b,"private","private #"+tag)
 draft:=ss04Draft(t,db,b,"public","draft #"+tag)
 sponsored:=ss06Post(t,db,b,"public","sponsored #"+tag)
 if _,e:=db.Exec("INSERT INTO smoke_signals.sponsored_publications(publication_id) VALUES($1)",sponsored.ID);e!=nil{t.Fatal(e)}
 marked,e:=h.Signal(ctx,c,sponsored.ID);if e!=nil||!marked.Sponsored{t.Fatal("sponsored classification missing",e)}
 p:=ss06Feed(t,h,c,"topic",tag,"",2)
 if len(p.Items)!=2||p.Items[0].Signal.ID!=third.ID||p.Items[1].Signal.ID!=second.ID||p.Next==""{t.Fatal("topic ordering/cursor",p)}
 newer:=ss06Post(t,db,a,"public","new after cursor #"+tag)
 rest:=ss06Feed(t,h,c,"topic",tag,p.Next,2)
 if len(rest.Items)!=1||rest.Items[0].Signal.ID!=first.ID||rest.Next!=""{t.Fatal("keyset snapshot",rest)}
 if _,e:=h.feed(ctx,c,FeedRequest{Mode:"search",Query:tag,Cursor:p.Next,Limit:2});!errors.Is(e,ErrSignalInput){t.Fatal("cross-query cursor accepted",e)}
 if _,e:=h.feed(ctx,b,FeedRequest{Mode:"topic",Query:tag,Cursor:p.Next,Limit:2});!errors.Is(e,ErrSignalInput){t.Fatal("cross-viewer cursor accepted",e)}
 latest:=ss06Feed(t,h,c,"latest","","",50);if !containsFeed(latest,newer.ID)||containsFeed(latest,hidden.ID)||containsFeed(latest,draft.ID)||containsFeed(latest,sponsored.ID){t.Fatal("latest leakage")}
 search:=ss06Feed(t,h,c,"search",tag,"",50);if len(search.Items)!=4{t.Fatal("text search",search)}
 profile:=ss06Feed(t,h,c,"profile",ss05Handle(b),"",50);if len(profile.Items)!=2{t.Fatal("profile privacy",profile)}
 ss05Apply(t,db,c,"follow",ss05Handle(a),"","")
 following:=ss06Feed(t,h,c,"following","","",50);if !containsFeed(following,first.ID)||containsFeed(following,second.ID){t.Fatal("following filter",following)}
 ss05Apply(t,db,a,"repost","",second.ID,"")
 following=ss06Feed(t,h,c,"following","","",50);if !containsFeed(following,second.ID){t.Fatal("following repost missing")}
 for _,i:=range following.Items{if i.Signal.ID==second.ID&&i.RepostedBy!=ss05Handle(a){t.Fatal("repost attribution")}}
 // Revocation is evaluated at each page read, including after cursor issue.
 ss05Apply(t,db,c,"block",ss05Handle(a),"","")
 rest=ss06Feed(t,h,c,"topic",tag,p.Next,2);if containsFeed(rest,first.ID){t.Fatal("blocked old cursor leak")}
 ss05Apply(t,db,c,"unblock",ss05Handle(a),"","")
 ss05Apply(t,db,c,"mute_keyword","","","second")
 search=ss06Feed(t,h,c,"search",tag,"",50);if containsFeed(search,second.ID){t.Fatal("muted original or repost")}
 ss05Apply(t,db,c,"unmute_keyword","","","second")
 _=ss04Command(t,db,b,SignalCommand{Action:"delete",ID:third.ID,Revision:third.Revision})
 search=ss06Feed(t,h,c,"search",tag,"",50);if containsFeed(search,third.ID){t.Fatal("deleted content")}
 restricted:=ss06Post(t,db,b,"followers","restricted #"+tag)
 if containsFeed(ss06Feed(t,h,c,"topic",tag,"",50),restricted.ID){t.Fatal("restricted content")}
 ss05Apply(t,db,c,"follow",ss05Handle(b),"","")
 if !containsFeed(ss06Feed(t,h,c,"topic",tag,"",50),restricted.ID){t.Fatal("accepted follower visibility")}
 quote:=ss04Command(t,db,c,SignalCommand{Action:"create",QuoteID:sponsored.ID,Audience:"public",Parts:[]string{"quote #"+tag}})
 quote=ss04Publish(t,db,c,quote)
 if containsFeed(ss06Feed(t,h,c,"topic",tag,"",50),quote.ID){t.Fatal("sponsored ancestor escaped organic exclusion")}
}
func TestSS06DiscoverTrendsAndPreferences(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 a,b,c,d:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 tag:="topic"+strings.ReplaceAll(a,"-","")[:12];spam:="spam"+strings.ReplaceAll(a,"-","")[:12]
 x:=ss06Post(t,db,a,"public","original #"+tag);_=ss06Post(t,db,b,"public","different #"+tag);_=ss06Post(t,db,a,"public","repeat author #"+tag)
 for _,actor:=range []string{a,b,c}{_=ss06Post(t,db,actor,"public","coordinated identical #"+spam)}
 _=ss06Post(t,db,c,"private","private #"+tag)
 _=ss06Post(t,db,c,"public","unrelated newer")
 if e:=h.setPreferences(ctx,d,FeedPreference{Personalized:true,Interests:[]string{"#"+strings.ToUpper(tag)}});e!=nil{t.Fatal(e)}
 pref,e:=h.preferences(ctx,d);if e!=nil||!pref.Personalized||len(pref.Interests)!=1||pref.Interests[0]!=tag{t.Fatal("prefs",pref,e)}
 p:=ss06Feed(t,h,d,"discover","","",50);if len(p.Items)<3||!containsFeed(p,x.ID){t.Fatal("discover missing interest")}
 for _,item:=range p.Items[:3]{if !strings.Contains(item.Signal.Parts[0].Text,"#"+tag){t.Fatal("interest ranking",item)}}
 suggestions,e:=h.feedAccounts(ctx,d,"","",true,50);if e!=nil{t.Fatal(e)}
 for _,v:=range suggestions.Accounts{if v.Handle==ss05Handle(c)||v.Handle==ss05Handle(d){t.Fatal("suggestion preference",v)}}
 if len(suggestions.Accounts)!=2{t.Fatal("suggestions",suggestions)}
 accounts,e:=h.feedAccounts(ctx,d,ss05Handle(a),"",false,1);if e!=nil||len(accounts.Accounts)!=1||accounts.Accounts[0].Handle!=ss05Handle(a){t.Fatal("account search",accounts,e)}
 for _,window:=range []string{"24h","7d"}{
 topics,e:=h.topics(ctx,d,window,tag);if e!=nil||len(topics.Topics)!=1||topics.Topics[0].Authors!=2{t.Fatal("unique author count",window,topics,e)}
 topics,e=h.topics(ctx,d,window,spam);if e!=nil||len(topics.Topics)!=0{t.Fatal("copy manipulation",topics,e)}
 }
 ss05Apply(t,db,d,"block",ss05Handle(a),"","")
 topics,e:=h.topics(ctx,d,"24h",tag);if e!=nil||len(topics.Topics)!=0{t.Fatal("viewer trend privacy",topics,e)}
 if e=h.setPreferences(ctx,d,FeedPreference{Personalized:false,Interests:[]string{tag}});e!=nil{t.Fatal(e)}
 p=ss06Feed(t,h,d,"discover","","",50);if len(p.Items)==0||p.Items[0].Signal.Parts[0].Text!="unrelated newer"{t.Fatal("opt-out chronology",p)}
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deleted',display_name='',public=false WHERE subject=$1",d);e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT subject FROM smoke_signals.feed_preferences WHERE subject=$1",d).Scan(new(string));!errors.Is(e,sql.ErrNoRows){t.Fatal("preferences deletion",e)}
}
func TestSS06CursorValidation(t *testing.T){
 now:=time.Now();c:=feedCursor{Scope:"scope",AsOf:now,At:now,ID:ss04ID(t),Rank:4};raw:=encodeFeedCursor(c)
 if _,e:=decodeFeedCursor(raw,"scope");e!=nil{t.Fatal(e)}
 for _,s:=range []string{"bad",strings.Repeat("a",1025),raw+"!"}{if _,e:=decodeFeedCursor(s,"scope");e==nil{t.Fatal("invalid cursor")}}
 if _,e:=decodeFeedCursor(raw,"other");e==nil{t.Fatal("scope accepted")}
}
