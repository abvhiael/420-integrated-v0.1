package smokesignals
import("context";"crypto/x509";"net/http/httptest";"strings";"sync/atomic";"testing";mediaapi "github.com/420integrated/420-integrated/media/api")
type dt12SharePublication struct{view mediaapi.PublicationView;private atomic.Bool}
func(p *dt12SharePublication) List(context.Context,string,int)(mediaapi.Page[mediaapi.PublicationView],error){return mediaapi.Page[mediaapi.PublicationView]{},nil}
func(p *dt12SharePublication) View(_ context.Context,id string)(mediaapi.PublicationView,error){v:=p.view;if v.ID!=id{return mediaapi.PublicationView{},context.Canceled};if p.private.Load(){v.Visibility="PRIVATE"};return v,nil}
func(p *dt12SharePublication) Change(context.Context,string,mediaapi.PublicationChange)(mediaapi.PublicationView,error){panic("unexpected mutation")}
func(p *dt12SharePublication) Issue(context.Context,string)(mediaapi.PlaybackGrant,error){panic("unexpected playback")}
func(p *dt12SharePublication) Read(context.Context,string,string)([]byte,string,error){panic("unexpected media read")}
func TestDT12DoobTubeShareConsumer(t *testing.T){
 id:="dt-"+strings.Repeat("a",64);p:=&dt12SharePublication{view:mediaapi.PublicationView{ID:id,Status:"PUBLISHED",Visibility:"PUBLIC",MimeType:"video/mp4",OwnerRef:"owner-not-public"}}
 s:=&mediaapi.Server{Security:&mediaapi.SecurityConfig{}};if e:=s.ConfigureVideoPublications(p);e!=nil{t.Fatal(e)}
 ts:=httptest.NewTLSServer(s.Handler());defer ts.Close();roots:=x509.NewCertPool();roots.AddCert(ts.Certificate())
 h:=&Handler{};if e:=h.ConfigureCommunitySourcesWithRoots(map[string]CommunitySource{"doobtube":{Endpoint:ts.URL+"/v1/ecosystem-shares",Origin:"https://doobtube.420integrated.org"}},roots);e!=nil{t.Fatal(e)}
 v,e:=h.communityPreview(context.Background(),"doobtube",id);if e!=nil||v.Link!="https://doobtube.420integrated.org/#/watch/"+id||v.Kind!="video"||!v.Shareable{t.Fatal(v,e)}
 if _,e=h.communityPreview(context.Background(),"doobtube","legacy-asset");e==nil{t.Fatal("unplayable legacy projection accepted")}
 if _,e=h.communityPreview(context.Background(),"doobtube","dt-"+strings.Repeat("b",64));e==nil{t.Fatal("substituted identity accepted")}
 for _,state:=range []string{"UNLISTED","PRIVATE"}{p.view.Visibility=state;if _,e=h.communityPreview(context.Background(),"doobtube",id);e==nil{t.Fatal("nonpublic projection accepted",state)}}
 p.view.Visibility="PUBLIC";p.view.Status="UNAVAILABLE";if _,e=h.communityPreview(context.Background(),"doobtube",id);e==nil{t.Fatal("withdrawn projection accepted")}
 p.view.Status="PUBLISHED";p.private.Store(true);if _,e=h.communityPreview(context.Background(),"doobtube",id);e==nil{t.Fatal("private projection accepted")}
}
