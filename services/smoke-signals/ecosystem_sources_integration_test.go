//go:build ss04_integration

package smokesignals

import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
 "strings"

 es "github.com/420integrated/420-integrated/events/service"
 em "github.com/420integrated/420-integrated/events/model"
 er "github.com/420integrated/420-integrated/events/repository"
 lm "github.com/420integrated/420-integrated/location/model"
 rr "github.com/420integrated/420-integrated/reefer-review"
 ma "github.com/420integrated/420-integrated/media/api"
 share "github.com/420integrated/420-integrated/internal/ecosystemshare"
)
type sourceReady struct{}
func(sourceReady) Ready(context.Context)error{return nil}
func(sourceReady) AuthorizeOrganizer(context.Context,lm.SubjectRef)error{return nil}
type sourceMedia struct{ma.Backend;asset ma.Asset}
func(m *sourceMedia)GetAsset(_ context.Context,id string)(ma.Asset,error){return m.asset,nil}

func TestSS13ActualSourceHTTPAndRewardIsolation(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};owner:=ss04Profile(t,db,true)
 memory:=rr.NewMemory()
 news:=rr.Service{Identity:rr.AllowIdentity{},Auth:rr.DevAuthorizer{},Rights:rr.DevRights{},Blobs:rr.MemoryBlob{M:memory},Store:memory,Search:rr.NoopSearch{},Notifications:rr.NoopNotifications{},Mail:rr.NoopMail{}}
 makeArticle:=func(key string,visibility rr.Visibility)string{t.Helper();p,e:=news.CreateDraft(ctx,"writer.420",rr.CreateDraftRequest{IdempotencyKey:key,Title:"Published article",Summary:"Public summary",Body:"Body not copied",Visibility:visibility});if e!=nil{t.Fatal(e)};p,_,e=news.Publish(ctx,"writer.420",p.ID);if e!=nil{t.Fatal(e)};return p.ID}
 article:=makeArticle("public",rr.VisibilityPublic);unlisted:=makeArticle("unlisted",rr.VisibilityUnlisted)
 repo,e:=er.OpenFileStore(filepath.Join(t.TempDir(),"events.json"));if e!=nil{t.Fatal(e)}
 events,e:=es.New(es.Dependencies{Events:repo,Places:sourceReady{},Authorizer:sourceReady{}});if e!=nil{t.Fatal(e)}
 now:=time.Now().UTC()
 event,e:=events.Create(ctx,em.Event{ID:"event-1",Organizer:lm.SubjectRef{Type:"ORGANIZATION",ID:"org-1"},Title:"Public event",Visibility:em.VisibilityPublic,Status:em.StatusDraft,StartAt:now.Add(time.Hour),EndAt:now.Add(2*time.Hour),Timezone:"UTC"});if e!=nil{t.Fatal(e)}
 event,e=events.Transition(ctx,event.ID,em.StatusScheduled,event.Version,"publish");if e!=nil{t.Fatal(e)}
 videoID:="dt-"+strings.Repeat("a",64)
 media:=&sourceMedia{asset:ma.Asset{ID:"video-1",Visibility:"PUBLIC",State:"READY",MimeType:"video/mp4",OwnerRef:"private-owner",PlaybackURL:"https://example.org/private-playback"}}
 ms,e:=ma.NewServer(media);if e!=nil{t.Fatal(e)}
 ms.Security=&ma.SecurityConfig{}
 publication:=&dt12SharePublication{view:ma.PublicationView{ID:videoID,Status:"PUBLISHED",Visibility:"PUBLIC",MimeType:"video/mp4",OwnerRef:"private-owner"}}
 if e=ms.ConfigureVideoPublications(publication);e!=nil{t.Fatal(e)}
 dir:=t.TempDir();pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 a:=share.Announcement{ID:"notice-1",Title:"Approved announcement",Summary:"Release notice",NotBefore:now.Unix()-60,Expires:now.Unix()+3600}
 sign:=func(){t.Helper();data,_:=json.Marshal([]any{"420/ECOSYSTEM/ANNOUNCEMENT/V1",a.ID,a.Title,a.Summary,a.NotBefore,a.Expires});a.Signature=base64.StdEncoding.EncodeToString(ed25519.Sign(priv,data));raw,_:=json.Marshal(a);if e=os.WriteFile(filepath.Join(dir,a.ID+".json"),raw,0600);e!=nil{t.Fatal(e)}}
 sign()
 mux:=http.NewServeMux();mux.Handle("/rr/",http.StripPrefix("/rr",rr.HTTP{Service:news}.Handler()));mux.Handle("/media/",http.StripPrefix("/media",ms.Handler()));mux.Handle("/events/",http.StripPrefix("/events",events.EcosystemShareHandler()));mux.Handle("/ann/",http.StripPrefix("/ann",share.AnnouncementHandler(dir,pub)))
 tls:=httptest.NewTLSServer(mux);defer tls.Close()
 sources:=map[string]CommunitySource{};for app,path:=range map[string]string{"reefer-review":"rr","doobtube":"media","events":"events","announcements":"ann"}{sources[app]=CommunitySource{Endpoint:tls.URL+"/"+path+"/v1/ecosystem-shares",Origin:"https://example.org"}}
 if e=h.ConfigureCommunitySources(sources);e!=nil{t.Fatal(e)};h.communityClient.Transport=tls.Client().Transport
 community,e:=h.applyCommunity(ctx,owner,CommunityCommand{Action:"create",Name:"Actual sources",Visibility:"public"});if e!=nil{t.Fatal(e)}
 act:=func(app,id string,want bool)string{t.Helper();v,e:=h.applyCommunity(ctx,owner,CommunityCommand{Action:"share",Community:community,App:app,Source:id});if (e==nil)!=want{t.Fatalf("%s/%s: %v",app,id,e)};return v}
 for app,id:=range map[string]string{"reefer-review":article,"doobtube":videoID,"events":event.ID,"announcements":a.ID}{for i:=0;i<2;i++{entry:=act(app,id,true);if _,e=prepareReward(ctx,db,owner,entry,make([]byte,32));e==nil{t.Fatal("share admitted to rewards",entry)}}}
 act("reefer-review",unlisted,false);act("doobtube","video-1",false)
 feed,e:=h.communityFeed(ctx,"",community);if e!=nil||len(feed)!=8{t.Fatal("actual source feed",len(feed),e)}
 raw,_:=json.Marshal(feed);for _,secret:=range []string{"private-owner","private-playback","Body not copied","writer.420"}{if strings.Contains(string(raw),secret){t.Fatal("source data leaked",secret)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.reward_requests WHERE subject=$1",owner).Scan(&n);e!=nil||n!=0{t.Fatal("reward isolation",n,e)}
 if _,_,e=news.Moderate(ctx,"moderator.420",article,"HIDE","withdraw");e!=nil{t.Fatal(e)}
 publication.private.Store(true)
 if _,e=events.Transition(ctx,event.ID,em.StatusCancelled,event.Version,"cancel");e!=nil{t.Fatal(e)}
 a.Expires=now.Unix()-1;sign()
 feed,e=h.communityFeed(ctx,owner,community);if e!=nil||len(feed)!=0{t.Fatal("revoked authority leaked",feed,e)}
 for app,id:=range map[string]string{"reefer-review":article,"doobtube":videoID,"events":event.ID,"announcements":a.ID}{act(app,id,false)}
}
