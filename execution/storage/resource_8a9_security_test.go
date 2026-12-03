package storage

import (
 "context"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestResource8A9RateBound(t *testing.T) {
 g,e:=newGatewayAbuseGuard(GatewayHTTPPolicy{MaxConcurrentRequests:1,RateLimitRequests:1,RateLimitWindow:time.Minute});if e!=nil{t.Fatal(e)}
 now:=time.Unix(100,0)
 for i:=0;i<gatewayMaxRateClients;i++{if ok,_:=g.allowClient(fmt.Sprintf("client-%d:1",i),now);!ok{t.Fatal(i)}}
 if ok,_:=g.allowClient("overflow:1",now);ok{t.Fatal("unbounded admission")}
 if ok,_:=g.allowClient("client-0:2",now);ok{t.Fatal("quota reset")}
 if len(g.clients)!=gatewayMaxRateClients{t.Fatal(len(g.clients))}
 if ok,_:=g.allowClient("overflow:1",now.Add(time.Minute));!ok||len(g.clients)!=1{t.Fatal("expired state retained")}
}

func TestResource8A9PrivateIsolation(t *testing.T) {
 payload:=[]byte("abcd");req:=gatewayRequest(payload)
 req.Access=GatewayAccess{Mode:GatewayAccessPrivate,Subject:"alice",SessionID:"session",Capability:GatewayAccessRead}
 denied:=false;calls:=0
 public:=gatewaySourceFunc(func(context.Context,GatewayRequest)([]byte,error){t.Fatal("public path reached");return nil,nil})
 g:=GatewayRouter{Cache:[]GatewaySource{public},Store:[]GatewaySource{public},Discovery:gatewayDiscoveryFunc(func(context.Context,GatewayRequest)([]GatewayCandidate,error){t.Fatal("public discovery reached");return nil,nil}),Authorizer:gatewayAuthorizerFunc(func(context.Context,GatewayAccess,GatewayRequest)error{if denied{return ErrGatewayUnauthorized};return nil})}
 if _,e:=g.Route(context.Background(),req);!errors.Is(e,ErrGatewayRoute){t.Fatal(e)}
 g.PrivateStore=[]GatewaySource{gatewaySourceFunc(func(context.Context,GatewayRequest)([]byte,error){calls++;return payload,nil})}
 if result,e:=g.Route(context.Background(),req);e!=nil||string(result.Payload)!="abcd"||calls!=1{t.Fatal(result,e)}
 req.Access=GatewayAccess{}
 if _,e:=g.Route(context.Background(),req);!errors.Is(e,ErrGatewayUnauthorized){t.Fatal(e)}
 req.Access=GatewayAccess{Mode:GatewayAccessPrivate,Subject:"alice",SessionID:"session",Capability:GatewayAccessRead}
 g.PrivateStore=[]GatewaySource{gatewaySourceFunc(func(context.Context,GatewayRequest)([]byte,error){denied=true;return payload,nil})}
 if result,e:=g.Route(context.Background(),req);!errors.Is(e,ErrGatewayUnauthorized)||len(result.Payload)!=0{t.Fatal(result,e)}
}

func TestResource8A9CacheAuthAndTransport(t *testing.T) {
 h:=CacheHTTPHandler{AuthToken:"secret"}
 for _,v:=range []string{"","secret","Basic secret","Bearer  secret","Bearer secret ","Bearer secret,other"}{
  r:=httptest.NewRequest(http.MethodGet,"/v1/cache",nil);r.Header.Set("Authorization",v)
  if h.authorized(r){t.Fatalf("accepted %q",v)}
 }
 r:=httptest.NewRequest(http.MethodGet,"/v1/cache",nil);r.Header.Add("Authorization","Bearer secret");r.Header.Add("Authorization","Bearer secret")
 if h.authorized(r){t.Fatal("duplicate authorization")}
 if (CacheHTTPHandler{}).authorized(r){t.Fatal("empty token accepted")}
 for _,v:=range []string{"http://example.com","http://127.0.0.1","https://user:pass@example.com","https://example.com?x=1"}{
  if ValidateResourceHTTPOrigin(v,"secret")==nil{t.Fatal(v)}
 }
 if ValidateResourceHTTPOrigin("https://example.com","secret")!=nil{t.Fatal("TLS origin rejected")}
}
