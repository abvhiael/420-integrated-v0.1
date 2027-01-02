//go:build account420_integration

package social
import("context";"database/sql";"encoding/json";"errors";"fmt";"net/http";"os";"strings";"sync";"testing";"time")
func TestBAC08PostgresComposition(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 ctx:=context.Background();store,broker,_,h:=fixture(t);h.Baccarat=&BaccaratTables{Store:store}
 ids:=[]string{};cookies:=[]*http.Cookie{};for i:=0;i<8;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",220+i)))}
 base:="/v1/baccarat-tables";if w:=request(h,"GET",base,"");w.Code!=401{t.Fatal("guest",w.Code)}
 w:=request(h,"POST",base,body(map[string]any{"visibility":"private","capacity":7,"selectionSeconds":10}),cookies[0]);if w.Code!=201{t.Fatal(w.Code,w.Body.String())}
 var wire struct{Table map[string]any};if e:=json.Unmarshal(w.Body.Bytes(),&wire);e!=nil{t.Fatal(e)};id:=wire.Table["id"].(string)
 if w=request(h,"GET",base+"/"+id,"",cookies[7]);w.Code!=404{t.Fatal("private leakage",w.Code)}
 svc:=h.Baccarat;var rev int64=1
 command:=func(who int,kind,target,sel string,stake int64)map[string]any{t.Helper();rq,e:=newID();if e!=nil{t.Fatal(e)};v,e:=svc.Act(ctx,ids[who],id,BACCommand{rq,rev,kind,target,sel,stake});if e!=nil{t.Fatal(kind,who,e)};rev=v["revision"].(int64);return v}
 for i:=1;i<7;i++{for _,pair:=range [][2]string{{ids[0],ids[i]},{ids[i],ids[0]}}{if e:=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}};command(0,"invite",ids[i],"",0);command(i,"join","","",0)}
 for i:=0;i<7;i++{command(i,"ready","","",0)};command(0,"start","","",0)
 for i:=0;i<7;i++{sel:=[]string{"PLAYER","BANKER","TIE"}[i%3];command(i,"select","",sel,100)}
 rq,_:=newID();c:=BACCommand{rq,rev,"disconnect","","",0}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();other:=&BaccaratTables{Store:&Store{DB:db}}
 var wg sync.WaitGroup;errs:=make(chan error,2);for _,s:=range []*BaccaratTables{svc,other}{wg.Add(1);go func(s *BaccaratTables){defer wg.Done();_,e:=s.Act(ctx,ids[1],id,c);errs<-e}(s)};wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal("duplicate",e)}}
 rev++;c.Type="heartbeat";if _,e=other.Act(ctx,ids[1],id,c);!errors.Is(e,ErrConflict){t.Fatal("collision",e)}
 command(1,"reconnect","","",0)
 // Force the persisted deadline to the past using isolated fixture SQL.
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};s,e:=bacRead(ctx,tx,id);if e!=nil{t.Fatal(e)};s.Deadline=time.Now().Add(-time.Second).UnixMilli();if e=bacSave(ctx,tx,s);e!=nil{t.Fatal(e)};if e=tx.Commit();e!=nil{t.Fatal(e)}
 errs=make(chan error,2);for _,svc:=range []*BaccaratTables{svc,other}{wg.Add(1);go func(svc *BaccaratTables){defer wg.Done();errs<-svc.Sweep(ctx)}(svc)};wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal("settle",e)}}
 var count int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.bac_rounds WHERE table_id=$1",id).Scan(&count);e!=nil||count!=1{t.Fatal(count,e)}
 v,e:=other.Get(ctx,ids[0],id);if e!=nil||v["phase"]!="SETTLED"{t.Fatal(v,e)};round:=v["last"];result:=round.(map[string]any)["result"].(bacResult)
 for i:=0;i<7;i++{v,e:=other.Get(ctx,ids[i],id);if e!=nil||string(bacJSON(v["last"]))!=string(bacJSON(round)){t.Fatal("shared outcome",i,e)};seats:=v["seats"].([]map[string]any);want,_:=bacCredit(500000,100,[]string{"PLAYER","BANKER","TIE"}[i%3],result.Outcome);if seats[i]["balanceMinor"]!=want{t.Fatal("balance",i,seats[i],want)};for j,p:=range seats{if i!=j&&p["balanceMinor"]!=nil{t.Fatal("balance leakage")}};raw:=string(bacJSON(v));if strings.Contains(raw,`"shoe"`)||strings.Contains(raw,`"copy"`){t.Fatal("private shoe leaked")}}
 rev=v["revision"].(int64);command(0,"close","","",0)
 pub,e:=svc.Create(ctx,ids[0],"public",2,10);if e!=nil{t.Fatal(e)};pid:=pub["id"].(string);list,e:=other.List(ctx,ids[7]);if e!=nil||len(list)<1{t.Fatal("public list",e)};req,_:=newID();if _,e=other.Act(ctx,ids[7],pid,BACCommand{req,1,"join","","",0});e!=nil{t.Fatal(e)};req,_=newID();if _,e=other.Act(ctx,ids[6],pid,BACCommand{req,2,"join","","",0});!errors.Is(e,ErrConflict){t.Fatal("capacity",e)}
 t.Log("BAC08 authenticated private/public lifecycle, 7 seats, concurrent request and timeout settlement, persisted reconnect and projection PASS")
}
