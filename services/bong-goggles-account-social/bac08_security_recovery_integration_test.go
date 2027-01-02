//go:build account420_integration

package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "os/exec"
 "strings"
 "testing"
 "time"
)
func TestBAC08RuntimeSecurityRecovery(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 ctx:=context.Background();store,broker,_,h:=fixture(t)
 ids:=[]string{};cookies:=[]*http.Cookie{};for i:=0;i<3;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",230+i)))}
 for _,pair:=range [][2]string{{ids[0],ids[1]},{ids[1],ids[0]}}{if e:=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 role:="bac08_runtime_"+strings.ReplaceAll(ids[0],"-","")
 admin:=func(q string){t.Helper();if _,e:=store.DB.ExecContext(ctx,q);e!=nil{t.Fatal(q,e)}}
 admin("CREATE ROLE "+role+" NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT")
 defer func(){admin("DROP OWNED BY "+role);admin("DROP ROLE "+role)}()
 admin("GRANT USAGE ON SCHEMA bg_account_social TO "+role)
 admin("GRANT SELECT,UPDATE(display_name) ON bg_account_social.members TO "+role)
 admin("GRANT SELECT ON bg_account_social.blocks,bg_account_social.follows TO "+role)
 grants,e:=os.ReadFile("../../deployments/bong-goggles-baccarat/runtime-grants.sql");if e!=nil{t.Fatal(e)}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();db.SetMaxOpenConns(1);db.SetMaxIdleConns(1)
 if _,e=db.ExecContext(ctx,"SET ROLE "+role);e!=nil{t.Fatal(e)}
 runtime:=&Store{DB:db};probe:=&Handler{Store:runtime}
 if e=probe.EnableBaccarat(ctx);!errors.Is(e,ErrUnavailable){t.Fatal("missing grants accepted",e)}
 admin(strings.ReplaceAll(string(grants),`:"runtime_role"`,role))
 if e=probe.EnableBaccarat(ctx);e!=nil{t.Fatal("actual runtime grants",e)}
 admin("GRANT UPDATE ON bg_account_social.bac_rounds TO "+role)
 if e=(&Handler{Store:runtime}).EnableBaccarat(ctx);!errors.Is(e,ErrUnavailable){t.Fatal("excess grant accepted",e)}
 admin("REVOKE UPDATE ON bg_account_social.bac_rounds FROM "+role)
 for _,q:=range []string{"DELETE FROM bg_account_social.bac_tables WHERE false","TRUNCATE bg_account_social.bac_rounds","UPDATE bg_account_social.bac_rounds SET result='{}' WHERE false","UPDATE bg_account_social.bac_requests SET revision=1 WHERE false","UPDATE bg_account_social.bac_tables SET host=host WHERE false"}{if _,e=db.ExecContext(ctx,q);e==nil{t.Fatal("forbidden runtime write accepted",q)}}
 svc:=probe.Baccarat;h.Baccarat=svc
 v,e:=svc.Create(ctx,ids[0],"private",2,10);if e!=nil{t.Fatal("least privilege create",e)};id:=v["id"].(string);rev:=int64(1)
 act:=func(who int,kind,target,sel string,stake int64)(map[string]any,error){rq,_:=newID();return svc.Act(ctx,ids[who],id,BACCommand{rq,rev,kind,target,sel,stake})}
 must:=func(who int,kind,target,sel string,stake int64){t.Helper();x,e:=act(who,kind,target,sel,stake);if e!=nil{t.Fatal(kind,e)};rev=x["revision"].(int64)}
 if _,e=act(2,"join","","",0);!errors.Is(e,ErrNotFound){t.Fatal("uninvited join",e)}
 must(0,"invite",ids[1],"",0);must(1,"join","","",0)
 if _,e=act(1,"start","","",0);!errors.Is(e,ErrForbidden){t.Fatal("nonhost start",e)}
 must(0,"ready","","",0);must(1,"ready","","",0);must(0,"start","","",0)
 if _,e=act(0,"select","","PLAYER",500001);!errors.Is(e,ErrInvalid){t.Fatal("invalid stake",e)}
 must(0,"select","","BANKER",100);must(1,"disconnect","","",0)
 path:="/v1/baccarat-tables/"+id+"/action"
 if w:=request(h,"POST",path,`{"requestId":"x","expectedRevision":1,"type":"select","cards":[]}`,cookies[0]);w.Code!=400{t.Fatal("client card injection",w.Code)}
 if w:=request(h,"GET","/v1/baccarat-tables/"+id,"",cookies[2]);w.Code!=404{t.Fatal("private read",w.Code)}
 // The worker must recover the same durable round after interruption.
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};s,e:=bacRead(ctx,tx,id);if e!=nil{t.Fatal(e)};s.Deadline=time.Now().Add(-time.Second).UnixMilli();if e=bacSave(ctx,tx,s);e!=nil{t.Fatal(e)};if e=tx.Commit();e!=nil{t.Fatal(e)}
 if e=svc.Sweep(ctx);e!=nil{t.Fatal("runtime worker",e)}
 v,e=svc.Get(ctx,ids[0],id);if e!=nil||v["phase"]!="SETTLED"{t.Fatal("recovery",e)}
 history,e:=svc.History(ctx,ids[0],id,0);if e!=nil||len(history["rows"].([]bacHistoryRow))!=1||history["rows"].([]bacHistoryRow)[0].Own==nil{t.Fatal("restricted runtime history",history,e)}

 // Independent process and connection, no shared authority memory.
 raw:=bacJSON(v["last"]);proc:=exec.Command(os.Args[0],"-test.run=^TestBAC08ColdRecoveryHelper$","-test.v")
 proc.Env=append(os.Environ(),"BAC08_COLD_ID="+id,"BAC08_COLD_VIEWER="+ids[0],"BAC08_COLD_RESULT="+string(raw))
 log,e:=proc.CombinedOutput();if e!=nil||!strings.Contains(string(log),"BAC08_COLD_PASS"){t.Fatal("cold process",e,string(log))}
 if e=store.Relationship(ctx,ids[0],ids[1],"block",true);e!=nil{t.Fatal(e)}
 if _,e=svc.Get(ctx,ids[1],id);!errors.Is(e,ErrNotFound){t.Fatal("blocked read",e)}
 rev=v["revision"].(int64);if _,e=act(1,"reconnect","","",0);!errors.Is(e,ErrNotFound){t.Fatal("blocked mutation",e)}
 t.Log("BAC08 runtime role grants, forbidden DML, private admission, host authority, invalid stake, wire rejection, deadline worker, cold process and block enforcement PASS")
}
func TestBAC08ColdRecoveryHelper(t *testing.T){
 id:=os.Getenv("BAC08_COLD_ID");if id==""{return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close()
 svc:=&BaccaratTables{Store:&Store{DB:db}}
 v,e:=svc.Get(context.Background(),os.Getenv("BAC08_COLD_VIEWER"),id);if e!=nil{t.Fatal(e)}
 var expected,actual any;if json.Unmarshal([]byte(os.Getenv("BAC08_COLD_RESULT")),&expected)!=nil||json.Unmarshal(bacJSON(v["last"]),&actual)!=nil||string(bacJSON(expected))!=string(bacJSON(actual))||v["phase"]!="SETTLED"{t.Fatal("cold projection mismatch")}
 t.Log("BAC08_COLD_PASS")
}
