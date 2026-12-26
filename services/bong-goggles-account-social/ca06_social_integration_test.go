//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "testing"
 "reflect"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
)

func TestCA06RoomChatAndHistory(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t)
 ca06EnableChat(t,store,h)
 r:=ca05Room(t,h,cookies,2,2)
 endpoint:="/v1/classic-rooms/"+r.ID+"/chat"
 payload:=body(map[string]any{"requestId":bc06ActionID(t),"body":"<b>room message</b>"})
 if w:=request(h,"POST",endpoint,payload,cookies[0]);w.Code!=200{t.Fatal("send",w.Code,w.Body.String())}
 if w:=request(h,"POST",endpoint,payload,cookies[0]);w.Code!=200{t.Fatal("retry",w.Code)}
 w:=request(h,"GET",endpoint,"",cookies[1]);var result struct{Chat ClassicRoomChat}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||len(result.Chat.Messages)!=1||result.Chat.Messages[0].Body!="<b>room message</b>"{t.Fatal("chat",w.Code,w.Body.String())}
 if w:=request(h,"GET",endpoint,"",cookies[4]);w.Code!=404{t.Fatal("outsider chat",w.Code)}
 if e:=store.Relationship(context.Background(),ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",endpoint,"",cookies[0]);w.Code!=404{t.Fatal("blocked chat",w.Code)}
 if w:=request(h,"GET",ca05Base+"/history","");w.Code!=401{t.Fatal("anonymous history",w.Code)}
 w=request(h,"GET",ca05Base+"/history","",cookies[4]);var history struct{History []CanastaHistoryEntry}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&history)!=nil||len(history.History)!=0{t.Fatal("empty history",w.Code,w.Body.String())}
}

func TestCA06CompletedHistoryAndRematch(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t);ctx:=context.Background()
 room:=ca05Room(t,h,cookies,2,2)
 match:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":room.ID}),cookies[0]),201)
 rid:=bc06ActionID(t);payload:=body(map[string]string{"requestId":rid});path:=ca05Base+"/"+match.ID+"/rematch"
 if w:=request(h,"POST",path,payload,cookies[0]);w.Code!=409{t.Fatal("active rematch",w.Code)}
 for step:=0;step<12000;step++{
  s:=ca05Read(t,store.DB,match.ID);if s.Phase=="match"{break}
  seat:=canastaTurn(s);if seat<0{t.Fatal("deadlock")}
  cmd,e:=canastaComputer(s,seat,"hard");if e!=nil{t.Fatal(e)}
  if _,e=h.Canasta.Act(ctx,ids[seat],match.ID,ca05Action(t,s,cmd));e!=nil{t.Fatal(step,e)}
 }
 final:=ca05Read(t,store.DB,match.ID);if final.Phase!="match"{t.Fatal("match not complete")}
 var histories [2]CanastaHistory
 for i:=0;i<2;i++{
  w:=request(h,"GET",ca05Base+"/history","",cookies[i]);if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&histories[i])!=nil{t.Fatal("history",w.Code,w.Body.String())}
  v:=histories[i];if len(v.History)!=1||v.CompletedMatches!=1||v.Master||v.History[0].ID!=match.ID||v.History[0].HandsPlayed!=len(final.History)||!reflect.DeepEqual(v.History[0].Scores,final.Scores){t.Fatal("incorrect history",v)}
  clean,mixed:=0,0;for _,hand:=range final.History{clean+=hand.Entries[i].Clean/500;mixed+=hand.Entries[i].Mixed/300}
  if v.History[0].CleanCanastas!=clean||v.History[0].DirtyCanastas!=mixed{t.Fatal("score breakdown",v)}
 }
 cold:=&CanastaMatches{Store:store};v,e:=cold.History(ctx,ids[0]);if e!=nil||!reflect.DeepEqual(v,histories[0]){t.Fatal("restart history",e,v)}
 if w:=request(h,"POST",path,payload,cookies[4]);w.Code!=404{t.Fatal("outsider rematch",w.Code)}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if w:=request(h,"POST",path,payload,cookies[0]);w.Code!=403{t.Fatal("blocked rematch",w.Code)}
 blocked,e:=h.Canasta.History(ctx,ids[0]);if e!=nil||len(blocked.History)!=0{t.Fatal("blocked history",e,blocked)}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",false);e!=nil{t.Fatal(e)}
 w:=request(h,"POST",path,payload,cookies[0]);if w.Code!=201{t.Fatal("rematch",w.Code,w.Body.String())};next:=bc05Read(t,w.Body.Bytes())
 if next.ID==room.ID||!next.CanastaRematch||next.Seats[1].Controller!="invited"||next.Seats[1].Subject!=ids[1]{t.Fatal("roster",next)}
 if w=request(h,"POST",path,payload,cookies[0]);w.Code!=201||bc05Read(t,w.Body.Bytes()).ID!=next.ID{t.Fatal("retry",w.Code)}
 if code,_:=bc05Change(t,h,cookies[0],next.ID,next.Revision,1,"bot",map[string]any{"difficulty":"easy"});code!=403{t.Fatal("roster substitution",code)}
 code,next:=bc05Change(t,h,cookies[1],next.ID,next.Revision,1,"accept",nil);if code!=200||next.Status!="ready"{t.Fatal("consent",code,next)}
 if w=request(h,"POST",ca05Base,body(map[string]string{"roomId":next.ID}),cookies[0]);w.Code!=409{t.Fatal("fresh readiness",w.Code)}
 for i:=0;i<2;i++{if _,e=h.Canasta.SetReady(ctx,ids[i],next.ID,next.Revision,true,canastaAvatar(i+1));e!=nil{t.Fatal(e)}}
 fresh:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":next.ID}),cookies[0]),201)
 if fresh.ID==match.ID||fresh.Revision!=1{t.Fatal("fresh match",fresh)}
 after,e:=h.Canasta.History(ctx,ids[0]);if e!=nil||!reflect.DeepEqual(after,histories[0]){t.Fatal("history preservation",e,after)}
 t.Log("CA06 COMPLETED HISTORY REMATCH CONSENT RECOVERY PASS")
}

func ca06EnableChat(t *testing.T,store *Store,h *Handler){
 t.Helper()
 sessions,e:=NewClassicSessions(store,h.Rooms,bc06Resolver);if e!=nil{t.Fatal(e)}
 if e=h.EnableClassicSessions(sessions);e!=nil{t.Fatal(e)}
 if e=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
}
func TestCA06InvitationExpiry(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t);ctx:=context.Background()
 for _,pair:=range [][2]string{{ids[0],ids[1]},{ids[1],ids[0]}}{if e:=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 r:=bc05Create(t,h,cookies[0],"canasta","private",2)
 if code,_:=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"invite",map[string]any{"target":ids[4]});code!=403{t.Fatal("nonfriend invitation",code)}
 code,r:=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"invite",map[string]any{"target":ids[1]});if code!=200{t.Fatal("friend invitation",code)}
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",cookies[1]);w.Code!=200{t.Fatal("private invitation",w.Code)}
 if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_room_invites SET expires_at=clock_timestamp()-interval '1 second' WHERE room_id=$1",r.ID);e!=nil{t.Fatal(e)}
 if code,_:=bc05Change(t,h,cookies[1],r.ID,r.Revision,1,"accept",nil);code!=409{t.Fatal("expired invitation",code)}
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",cookies[1]);w.Code!=404{t.Fatal("expired room visibility",w.Code)}
 if code,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"cancel-invite",nil);code!=200{t.Fatal("cancel expired",code)}
 if e:=store.Relationship(ctx,ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if code,_:=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"invite",map[string]any{"target":ids[1]});code!=403{t.Fatal("blocked invitation",code)}
 t.Log("CA06 PRIVATE INVITATION EXPIRY BLOCKING PASS")
}
func TestCA06AuthenticatedBrowserSocial(t *testing.T){
 store,h,_,_,cookies:=ca05Fixture(t);ca06EnableChat(t,store,h)
 r:=ca05Room(t,h,cookies,2,2)
 match:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":r.ID}),cookies[0]),201)
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 files:=http.FileServer(http.Dir(filepath.Join(root,"dist")))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return};files.ServeHTTP(w,r)
 }));defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 cmd:=exec.CommandContext(ctx,"node","scripts/qualify-ca06-browser.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"CA06_URL="+server.URL,"CA06_MATCH="+match.ID,"CA06_COOKIE_NAME="+cookies[0].Name,"CA06_HOST="+cookies[0].Value,"CA06_PEER="+cookies[1].Value,"CA06_OUTSIDER="+cookies[4].Value)
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser: %v\n%s",e,output)};t.Logf("%s",output)
}
