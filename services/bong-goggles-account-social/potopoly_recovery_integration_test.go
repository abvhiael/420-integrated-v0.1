//go:build account420_integration

package social
import("bytes";"context";"encoding/json";"reflect";"testing";"time")
func pt13Read(t *testing.T,p *PotopolyService,id string)(potopolyRoom,[]byte){
 t.Helper();tx,e:=p.Store.DB.BeginTx(context.Background(),nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();r,d,e:=ptRead(context.Background(),tx,id,false);if e!=nil{t.Fatal(e)};return r,d
}
func TestPT13DurableSettlementRecovery(t *testing.T){
 store,h,ids,cookies:=pt11Fixture(t);p:=h.Potopoly;ctx:=context.Background()
 v,e:=p.Create(ctx,ids[0],"public","Quick Hit",2);if e!=nil{t.Fatal(e)};r:=pt11Decode(t,v);id:=r.ID;pt11Cleanup(t,store,id)
 r=pt11Change(t,p,ids[1],id,r.Revision,"join",1,nil)
 for i:=0;i<2;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)};r=pt11Change(t,p,ids[0],id,r.Revision,"start",0,nil);match:=r.MatchID
 original,_:=pt13Read(t,p,id);var private map[string]any;_ = json.Unmarshal(original.State,&private)
 for _,k:=range []string{"players","assets","decks","releaseOwners","payments","dice","trade","auction","debt","pot","potBills","ledger","turn","phase"}{if _,ok:=private[k];!ok{t.Fatal("missing durable field",k)}}
 r=pt11Change(t,p,ids[0],id,r.Revision,"act",0,func(x *PotopolyChange){x.Intent=pt11Intent("offer-trade",map[string]any{"other":1,"giveCash":50})})
 pending,digest:=pt13Read(t,p,id);accept:=PotopolyChange{RequestID:pt11ID(t),ExpectedRevision:r.Revision,ExpectedSubject:ids[1],Action:"act",Intent:pt11Intent("accept-trade",nil)}
 // Inject a real SQL failure after room, event and checkpoint inserts.
 fn:="pt13_reject_"+id[:8];trigger:="pt13_fault_"+id[:8]
 if _,e=store.DB.Exec("CREATE FUNCTION bg_account_social."+fn+"() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.room_id='"+id+"'::uuid THEN RAISE EXCEPTION 'PT13 interrupted settlement'; END IF; RETURN NEW; END $$");e!=nil{t.Fatal(e)}
 drop:=func(){_,_=store.DB.Exec("DROP TRIGGER IF EXISTS "+trigger+" ON bg_account_social.potopoly_social_facts");_,_=store.DB.Exec("DROP FUNCTION IF EXISTS bg_account_social."+fn+"()")};defer drop()
 if _,e=store.DB.Exec("CREATE TRIGGER "+trigger+" BEFORE INSERT ON bg_account_social.potopoly_social_facts FOR EACH ROW EXECUTE FUNCTION bg_account_social."+fn+"()");e!=nil{t.Fatal(e)}
 if _,e=p.Change(ctx,ids[1],id,accept);e==nil{t.Fatal("injected fault accepted")}
 got,d:=pt13Read(t,p,id);if got.Revision!=pending.Revision||!bytes.Equal(got.State,pending.State)||!bytes.Equal(d,digest){t.Fatal("partial settlement committed")}
 var n int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.potopoly_checkpoints WHERE room_id=$1 AND revision>$2",id,r.Revision).Scan(&n);e!=nil||n!=0{t.Fatal("orphan checkpoint",n,e)}
 drop()
 if _,e=p.Change(ctx,ids[0],id,accept);e!=ErrForbidden{t.Fatal("subject mismatch",e)}
 // Terminate an actual PostgreSQL connection and recover through the pool.
 conn,e:=store.DB.Conn(ctx);if e!=nil{t.Fatal(e)};var pid int;if e=conn.QueryRowContext(ctx,"SELECT pg_backend_pid()").Scan(&pid);e!=nil{t.Fatal(e)}
 var terminated bool;if e=store.DB.QueryRow("SELECT pg_terminate_backend($1)",pid).Scan(&terminated);e!=nil||!terminated{t.Fatal("connection termination",e)}
 if e=conn.PingContext(ctx);e==nil{t.Fatal("old connection still available")};_ = conn.Close();store.DB.SetMaxIdleConns(0)
 restarted:=&PotopolyService{store,p.Node,p.Runner,make(chan struct{},4)}
 v,e=restarted.Change(ctx,ids[1],id,accept);if e!=nil{t.Fatal(e)};r=pt11Decode(t,v);committed,_:=pt13Read(t,restarted,id)
 for i:=0;i<2;i++{v,e=p.Change(ctx,ids[1],id,accept);if e!=nil||pt11Decode(t,v).Revision!=r.Revision{t.Fatal("idempotent replay",e)}}
 stats,e:=p.Statistics(ctx,ids[0]);if e!=nil||stats.Trades!=1||stats.TradeGiven!=50{t.Fatal("duplicate accounting",stats,e)}
 var money []byte;if e=store.DB.QueryRow("SELECT financial FROM bg_account_social.potopoly_checkpoints WHERE room_id=$1 AND revision=$2",id,r.Revision).Scan(&money);e!=nil{t.Fatal(e)}
 var receipt struct{Before,After struct{Players []pt13Account;Pot int64;PotBills []int64}};if json.Unmarshal(money,&receipt)!=nil||len(receipt.Before.Players)!=2||len(receipt.After.Players)!=2||receipt.Before.Players[0].Cash!=1500||receipt.After.Players[0].Cash!=1450||receipt.After.Players[1].Cash!=1550||!reflect.DeepEqual(receipt.After.Players[0].Bills,pt13Bills(1450)){t.Fatal("financial receipt",string(money))}
 // Damage only the mutable document; immutable checkpoint must recover.
 if _,e=store.DB.Exec("UPDATE bg_account_social.potopoly_rooms SET document=$2 WHERE id=$1",id,[]byte("damaged"));e!=nil{t.Fatal(e)}
 got,_=pt13Read(t,restarted,id);if !bytes.Equal(got.State,committed.State){t.Fatal("checkpoint recovery")}
 if rooms,e:=p.List(ctx,ids[1]);e!=nil||len(rooms)==0{t.Fatal("discovery recovery",e)}
 if _,e=store.DB.Exec("UPDATE bg_account_social.potopoly_rooms SET work_at=clock_timestamp()-interval '30 seconds' WHERE id=$1",id);e!=nil{t.Fatal(e)}
 if e=restarted.Work(ctx);e!=nil{t.Fatal(e)};grace,_:=pt13Read(t,p,id);if grace.Revision!=committed.Revision+1||!bytes.Equal(grace.State,committed.State)||grace.View.Actor!=committed.View.Actor||grace.Deadline==nil||time.Until(*grace.Deadline)<60*time.Second{t.Fatal("outage grace")}
 seen:=map[string]bool{};r=pt11Get(t,p,ids[0],id)
 for k:=0;k<650&&r.Status!="complete";k++{
  if _,e=store.DB.Exec("UPDATE bg_account_social.potopoly_rooms SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1",id);e!=nil{t.Fatal(e)}
  if e=p.Work(ctx);e!=nil{t.Fatal(e)};next:=pt11Get(t,restarted,ids[0],id);if next.Revision!=r.Revision+1{t.Fatal("lost revision")};r=next
  x,_:=pt13Read(t,p,id);var state struct{Phase string};if json.Unmarshal(x.State,&state)!=nil{t.Fatal("state")};seen[state.Phase]=true
 }
 if r.Status!="complete"{t.Fatal("match did not complete")};final,_:=pt13Read(t,p,id)
 if w:=request(h,"GET",pt11Base+"/"+id,"",cookies[8]);w.Code!=404{t.Fatal("outsider")}
 for i:=0;i<2;i++{r=pt11Change(t,p,ids[i],id,r.Revision,"ready",i,nil)};r=pt11Change(t,p,ids[0],id,r.Revision,"rematch",0,nil)
 if r.MatchID==match{t.Fatal("rematch identity")}
 var blob,fd []byte;var enc string;if e=store.DB.QueryRow("SELECT encoding,snapshot,digest FROM bg_account_social.potopoly_checkpoints WHERE room_id=$1 AND revision=$2 AND match_id=$3",id,final.Revision,match).Scan(&enc,&blob,&fd);e!=nil{t.Fatal(e)}
 raw,e:=pt13Unpack(enc,blob,fd);var historical potopolyRoom;if e!=nil||json.Unmarshal(raw,&historical)!=nil||!bytes.Equal(historical.State,final.State){t.Fatal("prior match lost",e)}
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.potopoly_checkpoints WHERE room_id=$1",id).Scan(&n);e!=nil||int64(n)!=r.Revision{t.Fatal("checkpoint continuity",n,e)}
 t.Logf("PT13 recovered %d committed revisions; canonical phases %v",n,seen)
}
func TestPT13SnapshotBounds(t *testing.T){
 raw:=[]byte("{\"state\":\"private\"}");z,e:=pt13Pack(raw);if e!=nil{t.Fatal(e)};out,e:=pt13Unpack("gzip",z,ptDigest(raw));if e!=nil||!bytes.Equal(out,raw){t.Fatal("roundtrip")}
 if _,e=pt13Unpack("gzip",z,ptDigest([]byte("wrong")));e!=ErrUnavailable{t.Fatal("digest mismatch")}
 if _,e=pt13Pack(make([]byte,pt13SnapshotLimit+1));e!=ErrUnavailable{t.Fatal("oversize")}
}
