//go:build account420_integration

package social

import("context";"database/sql";"encoding/json";"errors";"fmt";"net/http";"os";"strings";"testing";"time")
func TestBAC10TournamentHistory(t *testing.T){
 ctx:=context.Background();store,broker,_,h:=fixture(t);svc:=&BaccaratTables{Store:store};h.Baccarat=svc
 ids:=[]string{};cookies:=[]*http.Cookie{}
 for i:=0;i<4;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",180+i)))}
 if _,e:=svc.CreateConfigured(ctx,ids[0],"public",1,10,2);!errors.Is(e,ErrInvalid){t.Fatal("solo tournament",e)}
 if _,e:=svc.CreateConfigured(ctx,ids[0],"public",2,10,101);!errors.Is(e,ErrInvalid){t.Fatal("round limit",e)}
 base:="/v1/baccarat-tables"
 w:=request(h,"POST",base,body(map[string]any{"visibility":"public","capacity":3,"selectionSeconds":10,"tournamentRounds":2}),cookies[0]);if w.Code!=201{t.Fatal(w.Code,w.Body.String())}
 var wire struct{Table map[string]any};if e:=json.Unmarshal(w.Body.Bytes(),&wire);e!=nil{t.Fatal(e)};id:=wire.Table["id"].(string)
 rev:=int64(1)
 act:=func(who int,kind,sel string,stake int64)(map[string]any,error){rq,_:=newID();return svc.Act(ctx,ids[who],id,BACCommand{rq,rev,kind,"",sel,stake})}
 must:=func(who int,kind,sel string,stake int64)map[string]any{t.Helper();v,e:=act(who,kind,sel,stake);if e!=nil{t.Fatal(kind,e)};rev=v["revision"].(int64);return v}
 reject:=func(who int,kind string,want error){t.Helper();if _,e:=act(who,kind,"",0);!errors.Is(e,want){t.Fatal("unexpected allowed command",kind,e)}}
 expire:=func(tableID string){t.Helper();tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();s,e:=bacRead(ctx,tx,tableID);if e!=nil{t.Fatal(e)};s.Deadline=time.Now().Add(-time.Second).UnixMilli();if e=bacSave(ctx,tx,s);e!=nil{t.Fatal(e)};if e=tx.Commit();e!=nil{t.Fatal(e)};if e=svc.Sweep(ctx);e!=nil{t.Fatal(e)}}
 must(0,"ready","",0);reject(0,"start",ErrConflict);must(1,"join","",0);must(2,"join","",0);reject(0,"reset",ErrConflict)
 for i:=0;i<3;i++{v,e:=svc.Get(ctx,ids[i],id);if e!=nil||v["seats"].([]map[string]any)[i]["balanceMinor"]!=bacStarting{t.Fatal("equal start",v,e)};must(i,"ready","",0)}
 reject(1,"start",ErrForbidden);must(0,"start","",0)
 must(0,"select","BANKER",100);must(1,"select","BANKER",100);must(2,"select","BANKER",100)
 historyURL:=base+"/"+id+"/history?after=0"
 w=request(h,"GET",historyURL,"",cookies[3]);if w.Code!=200||!strings.Contains(w.Body.String(),`"rows":[]`){t.Fatal("open round leakage",w.Code,w.Body.String())}
 must(2,"disconnect","",0);expire(id)
 v,e:=svc.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)};rev=v["revision"].(int64);reject(0,"reset",ErrConflict);reject(1,"leave",ErrConflict);reject(0,"close",ErrConflict);reject(3,"join",ErrConflict)
 hist,e:=svc.History(ctx,ids[0],id,0);if e!=nil{t.Fatal(e)};first:=hist["rows"].([]bacHistoryRow);if len(first)!=1||first[0].Generation!=1||first[0].Own==nil{t.Fatal(first)}
 for i:=0;i<2;i++{must(i,"ready","",0)};must(0,"start","",0)
 // All abstain in round two; disconnected entrant retains the same balance and rank.
 expire(id)
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();cold:=&BaccaratTables{Store:&Store{DB:db}}
 v,e=cold.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)};rev=v["revision"].(int64)
 q:=v["tournament"].(map[string]any);if q["complete"]!=true||q["completedRounds"]!=int64(2){t.Fatal(q)}
 standings:=q["standings"].([]bacStanding);for _,s:=range standings{if s.Rank!=1||s.Balance==nil||*s.Balance!=first[0].Own.Balance{t.Fatal("shared rank",s)}}
 reject(0,"start",ErrConflict);reject(0,"reset",ErrConflict);reject(1,"leave",ErrConflict)
 full,e:=cold.History(ctx,ids[0],id,0);if e!=nil{t.Fatal(e)};rs:=full["rows"].([]bacHistoryRow);if len(rs)!=2||rs[1].Own==nil||rs[1].Own.Stake!=0||rs[1].Own.Balance!=first[0].Own.Balance||full["hasMore"]!=false{t.Fatal(full)}
 cursor,e:=cold.History(ctx,ids[0],id,1);if e!=nil||len(cursor["rows"].([]bacHistoryRow))!=1||cursor["nextAfter"]!=int64(2){t.Fatal(cursor,e)}
 spectator,e:=cold.History(ctx,ids[3],id,0);if e!=nil{t.Fatal(e)};for _,row:=range spectator["rows"].([]bacHistoryRow){if row.Own!=nil{t.Fatal("spectator accounting leak")}}
 raw:=string(bacJSON(spectator));for _,forbidden:=range []string{`"copy"`,`"Before"`,`"After"`,`"balanceMinor"`,`"stakeMinor"`}{if strings.Contains(raw,forbidden){t.Fatal("history leaked",forbidden)}}
 if w=request(h,"GET",historyURL+"&other=1","",cookies[0]);w.Code!=400{t.Fatal("unknown query",w.Code)}
 if w=request(h,"GET",base+"/"+id+"/history?after=-1","",cookies[0]);w.Code!=400{t.Fatal("negative cursor",w.Code)}
 if w=request(h,"GET",historyURL,"");w.Code!=401{t.Fatal("unauthenticated",w.Code)}
 must(0,"close","",0);sessions,e:=cold.HistorySessions(ctx,ids[0]);if e!=nil||len(sessions)==0||sessions[0]["phase"]!="CLOSED"{t.Fatal(sessions,e)}
 private,e:=svc.Create(ctx,ids[0],"private",2,10);if e!=nil{t.Fatal(e)};pid:=private["id"].(string)
 if _,e=cold.History(ctx,ids[3],pid,0);!errors.Is(e,ErrNotFound){t.Fatal("private history leak",e)}
 if e=store.Relationship(ctx,ids[0],ids[1],"block",true);e!=nil{t.Fatal(e)}
 if _,e=cold.History(ctx,ids[1],id,0);!errors.Is(e,ErrNotFound){t.Fatal("blocked history leak",e)}
 t.Log("BAC10_TOURNAMENT_PASS actual PostgreSQL fixed rounds, equal starting balances, no reset/late join/early close, disconnected abstention, persisted tie ranks, cursor and access boundaries")
}
