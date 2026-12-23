//go:build ss04_integration
package smokesignals

import(
 "context"
 "crypto/x509"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync"
 "testing"
 "github.com/420integrated/420-integrated/internal/smokeprojection"
)
func TestSS15ScopedProjectionRecovery(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);h:=&Handler{db:db};searchKey,analyticsKey:=strings.Repeat("S",43),strings.Repeat("A",43)
 config:=EcosystemProjectionConfig{SearchCredential:searchKey,AnalyticsCredential:analyticsKey}
 if e:=h.ConfigureEcosystemProjection(config);e!=nil{t.Fatal(e)}
 marker:="ss15 projection "+ss04ID(t)
 owner:=ss04Profile(t,db,true)
 makePost:=func(subject,audience,body string)Signal{return ss04Publish(t,db,subject,ss04Draft(t,db,subject,audience,marker+" "+body))}
 public:=makePost(owner,"public","public marker")
 private:=makePost(owner,"private","private marker")
 followers:=makePost(owner,"followers","followers marker")
 warned:=makePost(owner,"public","warning marker")
 sponsored:=makePost(owner,"public","advert marker")
 hidden:=makePost(owner,"public","hidden marker")
 _=ss04Draft(t,db,owner,"public",marker+" draft marker")
 nonpublic:=makePost(ss04Profile(t,db,false),"public","private account marker")
 if _,e:=db.Exec("INSERT INTO smoke_signals.rich_content(publication_id,warning) VALUES($1,'Sensitive')",warned.ID);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("INSERT INTO smoke_signals.sponsored_publications(publication_id) VALUES($1)",sponsored.ID);e!=nil{t.Fatal(e)}
 reporter,mod:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 if _,e:=db.Exec("INSERT INTO smoke_signals.safety_staff(subject,role,expires_at) VALUES($1,'moderator',clock_timestamp()+interval '1 hour')",mod);e!=nil{t.Fatal(e)}
 cid,e:=h.applySafety(ctx,reporter,SafetyCommand{Action:"report",Kind:"publication",Target:hidden.ID,Reason:"unlawful",Statement:"fixture"});if e!=nil{t.Fatal(e)}
 for _,c:=range []SafetyCommand{{Action:"assign",Case:cid},{Action:"decide",Case:cid,Decision:"hide",Statement:"fixture decision"}}{if _,e=h.applySafety(ctx,mod,c);e!=nil{t.Fatal(e)}}
 // TLS-only service relay preserves the real application host. No simulated
 // projection body: the actual SmokeSignals handler queries PostgreSQL.
 var mu sync.RWMutex;active:=h;offline:=false
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){mu.RLock();a,down:=active,offline;mu.RUnlock();if down{http.Error(w,"unavailable",503);return};r.Host="smokesignals.420integrated.org";a.ServeHTTP(w,r)}));defer server.Close()
 roots:=x509.NewCertPool();roots.AddCert(server.Certificate())
 search,e:=smokeprojection.New(server.URL,smokeprojection.ScopeSearch,searchKey,roots);if e!=nil{t.Fatal(e)}
 analytics,e:=smokeprojection.New(server.URL,smokeprojection.ScopeAnalytics,analyticsKey,roots);if e!=nil{t.Fatal(e)}
 wrong,e:=smokeprojection.New(server.URL,smokeprojection.ScopeSearch,analyticsKey,roots);if e!=nil{t.Fatal(e)}
 if _,e=wrong.Search(ctx,marker);e==nil{t.Fatal("cross-scope credential accepted")}
 check:=func(want bool){t.Helper();v,e:=search.Search(ctx,marker);if e!=nil{t.Fatal(e)};if want&&(len(v.Items)!=1||v.Items[0].ID!=public.ID)||!want&&len(v.Items)!=0{t.Fatalf("visibility: %+v",v)};for _,i:=range v.Items{for _,x:=range []string{private.ID,followers.ID,warned.ID,sponsored.ID,hidden.ID,nonpublic.ID,owner}{if strings.Contains(i.Excerpt,x)||i.ID==x{t.Fatal("private metadata leak")}}}}
 check(true)
 // Aggregate uses a complete UTC day, exact minimum five and coarse buckets.
 for i:=0;i<4;i++{s:=makePost(ss04Profile(t,db,true),"public","aggregate fixture");if _,e=db.Exec("UPDATE smoke_signals.publications SET published_at=((statement_timestamp() AT TIME ZONE 'UTC')::date::timestamp AT TIME ZONE 'UTC')-interval '12 hours' WHERE id=$1",s.ID);e!=nil{t.Fatal(e)}}
 a,e:=analytics.Aggregate(ctx);if e!=nil||a.Authors!=nil||a.Publications!=nil{t.Fatal("small cohort not suppressed",a,e)}
 fifth:=makePost(ss04Profile(t,db,true),"public","aggregate fixture")
 if _,e=db.Exec("UPDATE smoke_signals.publications SET published_at=((statement_timestamp() AT TIME ZONE 'UTC')::date::timestamp AT TIME ZONE 'UTC')-interval '12 hours' WHERE id=$1",fifth.ID);e!=nil{t.Fatal(e)}
 a,e=analytics.Aggregate(ctx);if e!=nil||a.Authors==nil||*a.Authors!=5||a.Publications==nil||*a.Publications!=5{t.Fatal("coarse aggregate",a,e)}
 // Other aggregate posts also contain marker; remove from search query using
 // a narrower query before testing restart and visibility withdrawal.
 v,e:=search.Search(ctx,marker+" public marker");if e!=nil||len(v.Items)!=1||v.Items[0].ID!=public.ID{t.Fatal("narrow query",v,e)}
 mu.Lock();offline=true;mu.Unlock()
 if _,e=search.Search(ctx,marker);e==nil{t.Fatal("stale search during outage")}
 if _,e=analytics.Aggregate(ctx);e==nil{t.Fatal("stale analytics during outage")}
 ss04Visible(t,h,"",public.ID,true)
 reopened:=ss04DB(t);restart:=&Handler{db:reopened};if e=restart.ConfigureEcosystemProjection(config);e!=nil{t.Fatal(e)}
 mu.Lock();active=restart;offline=false;mu.Unlock()
 v,e=search.Search(ctx,marker+" public marker");if e!=nil||len(v.Items)!=1{t.Fatal("search restart",v,e)}
 if _,e=applySignal(ctx,db,owner,SignalCommand{CommandID:ss04ID(t),Action:"delete",ID:public.ID,Revision:public.Revision});e!=nil{t.Fatal(e)}
 v,e=search.Search(ctx,marker+" public marker");if e!=nil||len(v.Items)!=0{t.Fatal("deleted public result leaked",v,e)}
 a,e=analytics.Aggregate(ctx);if e!=nil||a.Authors==nil||*a.Authors!=5{t.Fatal("aggregate restart",a,e)}
 w:=httptest.NewRecorder();req:=httptest.NewRequest("GET","https://search.example/v1/discovery/smoke-signals?q="+ "abc",nil);search.Handler().ServeHTTP(w,req);if w.Code!=200||strings.Contains(w.Body.String(),searchKey){t.Fatal("consumer boundary",w.Code)}
}

func TestSS15ProjectionScopeIndependence(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);key:=strings.Repeat("S",43);analytics:=strings.Repeat("A",43)
 h:=&Handler{db:db};if e:=h.ConfigureEcosystemProjection(EcosystemProjectionConfig{SearchCredential:key});e!=nil{t.Fatal(e)}
 marker:="ss15 isolated "+ss04ID(t);owner:=ss04Profile(t,db,true);post:=ss04Publish(t,db,owner,ss04Draft(t,db,owner,"public",marker))
 call:=func(h *Handler,path,credential string)int{t.Helper();r:=httptest.NewRequest("GET",Origin+"/api/v1/internal/ecosystem/"+path,nil);r.Header.Set("Authorization","Bearer "+credential);w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w.Code}
 if v,e:=h.ecosystemSearch(ctx,marker);e!=nil||len(v.Items)!=1||v.Items[0].ID!=post.ID{t.Fatal("independent search",v,e)}
 if status:=call(h,"analytics",key);status!=503{t.Fatal("missing analytics must fail closed",status)}
 a:=&Handler{db:db};if e:=a.ConfigureEcosystemProjection(EcosystemProjectionConfig{AnalyticsCredential:analytics});e!=nil{t.Fatal(e)}
 if status:=call(a,"analytics",analytics);status!=200{t.Fatal("independent analytics",status)}
 if status:=call(a,"search?q=abc",analytics);status!=503{t.Fatal("missing search must fail closed",status)}
 if e:=(&Handler{}).ConfigureEcosystemProjection(EcosystemProjectionConfig{SearchCredential:key,AnalyticsCredential:key});e==nil{t.Fatal("same credential accepted")}
 if e:=(&Handler{}).ConfigureEcosystemProjection(EcosystemProjectionConfig{SearchCredential:"bad",AnalyticsCredential:analytics});e==nil{t.Fatal("invalid credential accepted")}
 // A public quote remains an ordinary social post but is not exported by
 // the narrowly scoped top-level, independent-text discovery projection.
 q,e:=applySignal(ctx,db,owner,SignalCommand{CommandID:ss04ID(t),Action:"create",Audience:"public",Parts:[]string{marker+" quote"},QuoteID:post.ID});if e!=nil{t.Fatal(e)}
 if _,e=applySignal(ctx,db,owner,SignalCommand{CommandID:ss04ID(t),Action:"publish",ID:q.ID,Revision:q.Revision});e!=nil{t.Fatal(e)}
 v,e:=h.ecosystemSearch(ctx,marker);if e!=nil||len(v.Items)!=1||v.Items[0].ID!=post.ID{t.Fatal("quote exported",v,e)}
}
