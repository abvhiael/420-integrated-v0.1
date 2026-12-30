package authgateway

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"

 appgateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

// This is a controlled local gateway fixture, not a live target test.
// Authority-bearing routes must reject requests without matching browser
// provenance before forwarding to the canonical owner.
func TestDT17BrowserOriginPolicy(t *testing.T){
 var forwarded atomic.Int32
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  forwarded.Add(1);reply(w,200,map[string]bool{"ok":true})
 }));defer upstream.Close()
 g,_:=fixture(t,upstream.URL);b:=newBrowser(g)
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43)}
 login(t,b,key(t,0x62))
 id:="dt-"+strings.Repeat("a",64)
 sub:="dt-sub-"+strings.Repeat("a",64)
 upload:=strings.Repeat("a",64)
 broadcast:="10000000-0000-4000-8000-000000000001"
 routes:=[]struct{method,path string}{
  {"PUT","/v1/preferences"},
  {"POST","/native/media/v1/uploads/admit"},
  {"POST","/native/media/v1/uploads/"+upload+"/chunk"},
  {"POST","/native/media/v1/uploads/"+upload+"/finish"},
  {"POST","/native/media/v1/uploads/"+upload+"/abandon"},
  {"POST","/native/media/v1/publications/"+id},
  {"POST","/native/media/v1/publications/"+id+"/deletion"},
  {"POST","/native/media/v1/publications/"+id+"/hold"},
  {"POST","/native/media/v1/broadcasts"},
  {"POST","/native/media/v1/broadcasts/"+broadcast+"/grant"},
  {"POST","/native/media/v1/broadcasts/"+broadcast+"/clip"},
  {"POST","/native/media/v1/broadcasts/"+broadcast+"/stop"},
  {"POST","/native/media/v1/livestreams"},
  {"POST","/native/media/v1/livestreams/session/start"},
  {"POST","/native/media/v1/livestreams/session/stop"},
  {"POST","/native/media/v1/creator-subscriptions"},
  {"DELETE","/native/media/v1/creator-subscriptions/"+sub},
  {"POST","/native/media/v1/notifications/subscriptions"},
  {"DELETE","/native/media/v1/notifications/subscriptions/subscription"},
  {"POST","/native/media/v1/moderation/cases/"+id},
  {"POST","/native/media/v1/moderation/cases/"+id+"/review"},
  {"POST","/native/media/v1/moderation/reports"},
  {"POST","/native/media/v1/moderation/decisions/decision/appeals"},
  {"POST","/native/media/v1/signing/intents"},
  {"POST","/doobtube-auth/challenge"},
  {"POST","/doobtube-auth/verify"},
  {"POST","/doobtube-auth/logout"},
  {"POST","/420id-api/auth/logout"},
 }
 for _,route:=range routes{
  t.Run(route.method+" "+route.path,func(t *testing.T){
   before:=forwarded.Load()
   want(t,b.call(route.method,route.path,nil,"",nil),403)
   want(t,b.call(route.method,route.path,nil,"https://other.example",nil),403)
   want(t,b.call(route.method,route.path,nil,Origin,map[string]string{"Sec-Fetch-Site":"cross-site"}),403)
   if forwarded.Load()!=before{t.Fatal("unapproved request forwarded")}
  })
 }
 for _,path:=range []string{"/v1/preferences","/native/media/v1/library","/native/media/v1/publications/"+id+"/export","/native/media/v1/creator-subscriptions","/doobtube-auth/session"}{
  want(t,b.call("GET",path,nil,"https://other.example",nil),403)
 }
 want(t,b.call("PUT","/v1/preferences",map[string]bool{"autoplay":true},Origin,map[string]string{"Sec-Fetch-Site":"same-origin"}),200)
 want(t,b.call("GET","/v1/preferences",nil,"",nil),200)
 // The current callback fixture does not establish a new central session.
 old:=b.cookies[SessionCookie].Value
 want(t,b.call("GET","/420id-api/auth/callback",nil,"",nil),200)
 if b.cookies[SessionCookie]==nil||b.cookies[SessionCookie].Value!=old{t.Fatal("unconfirmed callback altered wallet context")}
}
func TestDT17CallbackSessionTransition(t *testing.T){
 for _,v:=range []struct{status int;newSession bool;want bool}{{400,false,false},{401,true,false},{303,false,false},{303,true,true}}{
  called:=false;raw:=httptest.NewRecorder()
  w:=&accountCallbackWriter{ResponseWriter:raw,onSuccess:func(){called=true}}
  if v.newSession{http.SetCookie(w,&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43),MaxAge:60})}
  w.WriteHeader(v.status)
  if called!=v.want||raw.Code!=v.status{t.Fatal("incorrect confirmed account transition")}
 }
}
