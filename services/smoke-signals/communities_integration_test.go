//go:build ss04_integration

package smokesignals

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)
func TestSS13CommunityLifecycle(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 owner,mod,member,other:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,false),ss04Profile(t,db,true)
 handle:=func(s string)string{var v string;if e:=db.QueryRow("SELECT handle FROM smoke_signals.profiles WHERE subject=$1",s).Scan(&v);e!=nil{t.Fatal(e)};return v}
 act:=func(s string,c CommunityCommand,want bool)string{t.Helper();v,e:=h.applyCommunity(ctx,s,c);if (e==nil)!=want{t.Fatalf("%s: %s %v",c.Action,v,e)};return v}
 restricted:=act(owner,CommunityCommand{Action:"create",Name:"Restricted",Rules:"Private rules",Visibility:"restricted"},true)
 public:=act(other,CommunityCommand{Action:"create",Name:"Public",Visibility:"public"},true)
 cmd:=func(s,a,id,target,role,body,entry string,want bool)string{return act(s,CommunityCommand{Action:a,Community:id,Target:target,Role:role,Body:body,Entry:entry},want)}
 cmd(other,"join",restricted,"","","","",false)
 if _,e:=h.communityFeed(ctx,other,restricted);e==nil{t.Fatal("restricted feed leaked")}
 if _,e:=h.communityFeed(ctx,"",public);e!=nil{t.Fatal("public feed denied",e)}
 cmd(owner,"invite",restricted,handle(mod),"","","",true);cmd(mod,"accept",restricted,"","","","",true)
 cmd(owner,"role",restricted,handle(mod),"moderator","","",true)
 cmd(mod,"invite",restricted,handle(member),"","","",true)
 list,e:=h.communityList(ctx,member);if e!=nil{t.Fatal(e)};for _,v:=range list{if v.ID==restricted&&(v.Rules!=""||v.State!="invited"){t.Fatal("invitation metadata",v)}}
 cmd(member,"accept",restricted,"","","","",true)
 cmd(member,"role",restricted,handle(other),"moderator","","",false)
 cmd(mod,"role",restricted,handle(member),"moderator","","",false)
 cmd(mod,"ban",restricted,handle(owner),"","","",false)
 cmd(member,"announcement",restricted,"","","unauthorized","",false)
 announcement:=cmd(mod,"announcement",restricted,"","","Approved announcement","",true)
 post:=cmd(member,"post",restricted,"","","Members only","",true)
 cmd(member,"pin",restricted,"","","",post,false)
 cmd(mod,"pin",restricted,"","","",announcement,true)
 cmd(other,"pin",public,"","","",announcement,false)
 feed,e:=h.communityFeed(ctx,member,restricted);if e!=nil||len(feed)!=2||feed[0].ID!=announcement||!feed[0].Pinned{t.Fatal("pin/feed",feed,e)}
 if _,e=h.communityMembers(ctx,member,restricted);e==nil{t.Fatal("membership list leak")}
 if list,e:=h.communityMembers(ctx,mod,restricted);e!=nil||len(list)!=3{t.Fatal("moderation members",list,e)}
 ss04Visible(t,h,member,post,false)
 var n int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publications WHERE id=$1",post).Scan(&n);e!=nil||n!=0{t.Fatal("community entry in reward-eligible table",e,n)}
 cmd(mod,"ban",restricted,handle(member),"","","",true);if _,e=h.communityFeed(ctx,member,restricted);e==nil{t.Fatal("revoked member access")}
 cmd(mod,"unban",restricted,handle(member),"","","",true);cmd(member,"accept",restricted,"","","","",false)
 cmd(mod,"invite",restricted,handle(member),"","","",true);cmd(member,"accept",restricted,"","","","",true)
 cmd(mod,"hide",restricted,"","","",post,true);feed,e=h.communityFeed(ctx,member,restricted);if e!=nil||len(feed)!=1{t.Fatal("hidden feed",feed,e)}
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deleted',display_name='',public=false WHERE subject=$1",mod);e!=nil{t.Fatal(e)}
 feed,e=h.communityFeed(ctx,member,restricted);if e!=nil||len(feed)!=0{t.Fatal("deletion leak",feed,e)}
 if _,e=db.Exec("UPDATE smoke_signals.profiles SET status='deactivated',public=false WHERE subject=$1",owner);e!=nil{t.Fatal(e)}
 if _,e=h.communityFeed(ctx,member,restricted);e==nil{t.Fatal("inactive owner access")}
}
func TestSS13VerifiedEcosystemSharing(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db}
 owner:=ss04Profile(t,db,true);var revoke atomic.Bool
 svc:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!=""||r.Header.Get("Cookie")!=""{t.Error("forwarded credentials")}
  parts:=strings.Split(strings.Trim(r.URL.Path,"/"),"/");if len(parts)!=2{http.NotFound(w,r);return};app,id:=parts[0],parts[1];path:="/record/"+id;if app=="doobtube"{path="/#/watch/"+id};if app=="reefer-review"{path="/#article/"+id}
  if id=="redirect"{http.Redirect(w,r,"https://example.org",302);return};if id=="escape"{path="//evil.example"}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(CommunityPreview{App:app,ID:id,Kind:communityKinds[app],Title:"Verified public reference",Summary:"Public preview",Path:path,Public:id!="private"&&!revoke.Load(),Shareable:id!="unlisted"})
 }));defer svc.Close()
 sources:=map[string]CommunitySource{};for app:=range communityKinds{sources[app]=CommunitySource{Endpoint:svc.URL+"/"+app,Origin:"https://example.org"}}
 if e:=h.ConfigureCommunitySources(sources);e!=nil{t.Fatal(e)};h.communityClient.Transport=svc.Client().Transport
 act:=func(c CommunityCommand,want bool)string{t.Helper();v,e:=h.applyCommunity(ctx,owner,c);if (e==nil)!=want{t.Fatalf("%s %s: %v",c.Action,c.App,e)};return v}
 id:=act(CommunityCommand{Action:"create",Name:"Sharing",Visibility:"public"},true)
 for app:=range communityKinds{act(CommunityCommand{Action:"share",Community:id,App:app,Source:"public"},true)}
 for _,source:=range []string{"private","unlisted","escape","redirect"}{act(CommunityCommand{Action:"share",Community:id,App:"events",Source:source},false)}
 event:=act(CommunityCommand{Action:"event",Community:id,App:"events",Source:"event1"},true)
 reply:=act(CommunityCommand{Action:"reply",Community:id,Parent:event,Body:"Event discussion"},true)
 other:=act(CommunityCommand{Action:"create",Name:"Other",Visibility:"restricted"},true)
 act(CommunityCommand{Action:"reply",Community:other,Parent:event,Body:"Cross-community reply"},false)
 feed,e:=h.communityFeed(ctx,"",id);if e!=nil||len(feed)!=7{t.Fatal("shared feed",len(feed),e)}
 for _,v:=range feed{if v.ID!=reply&&(v.Preview==nil||v.Preview.Link==""||!strings.HasPrefix(v.Preview.Link,"https://example.org/")){t.Fatal("preview",v)};ss04Visible(t,h,owner,v.ID,false)}
 revoke.Store(true);feed,e=h.communityFeed(ctx,owner,id);if e!=nil||len(feed)!=0{t.Fatal("revoked share leaked",feed,e)}
 act(CommunityCommand{Action:"reply",Community:id,Parent:event,Body:"Revoked event"},false)
}
