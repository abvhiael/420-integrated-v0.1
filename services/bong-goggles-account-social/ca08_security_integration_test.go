//go:build account420_integration

package social

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	ca "github.com/420integrated/420-integrated/packages/canasta"
)

// A second independent connection pool and authority cache share only PostgreSQL.
func ca08Second(t *testing.T) (*Store, *CanastaMatches, *ClassicRooms) {
	t.Helper()
	db, e := sql.Open("postgres", os.Getenv("ACCOUNT420_TEST_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	s, e := NewStore(db)
	if e != nil {
		t.Fatal(e)
	}
	rooms, e := NewClassicRooms(s)
	if e != nil {
		t.Fatal(e)
	}
	return s, &CanastaMatches{Store: s}, rooms
}

type ca08Snapshot struct {
	hash string
	revision int64
	events, hands, results int
}

func ca08Snap(t *testing.T, store *Store, id string) ca08Snapshot {
	t.Helper()
	var x ca08Snapshot
	e := store.DB.QueryRow(`SELECT encode(digest,'hex'),revision,
	(SELECT count(*) FROM bg_account_social.canasta_events WHERE match_id=$1),
	(SELECT count(*) FROM bg_account_social.canasta_hands WHERE match_id=$1),
	(SELECT count(*) FROM bg_account_social.canasta_results WHERE match_id=$1)
	FROM bg_account_social.canasta_matches WHERE id=$1`,id).Scan(&x.hash,&x.revision,&x.events,&x.hands,&x.results)
	if e != nil {
		t.Fatal(e)
	}
	return x
}

func TestCA08AuthenticatedAdversarial(t *testing.T) {
	store,h,_,ids,cookies:=ca05Fixture(t)
	ctx:=context.Background()
	f:=ca05PermissionVector(t)
	v:=ca05FixtureStart(t,h,ids,cookies,4,f.Dealer,f.Deck)
	id:=v.ID
	path:=ca05Base+"/"+id+"/action"
	s:=ca05Read(t,store.DB,id)
	seat:=canastaTurn(s)
	draw:=ca05Action(t,s,ca.Command{Type:"draw",Seat:seat,Version:s.Version})
	deny:=func(name string,actor,code int,a CanastaAction){
		t.Helper()
		before:=ca08Snap(t,store,id)
		var status int
		if actor<0{status=request(h,"POST",path,body(a)).Code}else{status=request(h,"POST",path,body(a),cookies[actor]).Code}
		if status!=code||ca08Snap(t,store,id)!=before{t.Fatalf("%s: status %d want %d or durable mutation",name,status,code)}
		t.Log("CA08 ATOMIC DENIAL PASS",name)
	}
	mutate:=func(c ca.Command) CanastaAction{return ca05Action(t,ca05Read(t,store.DB,id),c)}
	deny("anonymous",-1,401,draw)
	deny("outsider",4,404,draw)
	for i:=0;i<4;i++{
		p:=ca05Response(t,request(h,"GET",ca05Base+"/"+id,"",cookies[i]),200)
		ca05AssertPrivate(t,s,p)
	}
	t.Log("CA08 OPPONENT PARTNER STOCK AND BURIED DISCARD PRIVACY PASS")
	bad:=ca.Command{Type:"draw",Seat:(seat+1)%4,Version:s.Version}
	deny("seat impersonation",seat,403,mutate(bad))
	deny("out of turn",bad.Seat,409,mutate(bad))
	deny("invalid pile capture",seat,409,mutate(ca.Command{Type:"capture",Seat:seat,Version:s.Version}))
	for _,field:=range []string{"score","bonus","wager","wallet","deck","stock"}{
		a:=draw
		a.RequestID=bc06ActionID(t)
		a.Command=json.RawMessage(fmt.Sprintf(`{"type":"draw","seat":%d,"version":%d,"%s":5000}`,seat,s.Version,field))
		deny("injection "+field,seat,400,a)
	}
	big:=draw
	big.RequestID=bc06ActionID(t)
	big.Command=json.RawMessage(fmt.Sprintf(`{"type":"discard","seat":%d,"version":%d,"card":"%s"}`,seat,s.Version,strings.Repeat("x",4200)))
	deny("oversized payload",seat,400,big)
	first:=ca05Response(t,request(h,"POST",path,body(draw),cookies[seat]),200)
	after:=ca08Snap(t,store,id)
	retry:=ca05Response(t,request(h,"POST",path,body(draw),cookies[seat]),200)
	if retry.Revision!=first.Revision||after!=ca08Snap(t,store,id){t.Fatal("replay executed twice")}
	t.Log("CA08 IDENTICAL REPLAY PASS")
	s=ca05Read(t,store.DB,id)
	deny("forged card identity",seat,400,mutate(ca.Command{Type:"discard",Seat:seat,Version:s.Version,Card:"forged"}))
	deny("opponent card identity",seat,409,mutate(ca.Command{Type:"discard",Seat:seat,Version:s.Version,Card:s.Hands[(seat+1)%4][0]}))
	deny("stock card identity",seat,409,mutate(ca.Command{Type:"discard",Seat:seat,Version:s.Version,Card:s.Stock[0]}))
	c:=f.Steps[1].Command
	kings:=c.Melds[0].Cards[:3]
	deny("duplicate card references",seat,400,mutate(ca.Command{Type:"meld",Seat:seat,Version:s.Version,Melds:[]ca.Meld{{Rank:c.Melds[0].Rank,Cards:[]string{kings[0],kings[0],kings[1]}}}}))
	deny("below opening minimum",seat,409,mutate(ca.Command{Type:"meld",Seat:seat,Version:s.Version,Melds:[]ca.Meld{{Rank:c.Melds[0].Rank,Cards:kings}}}))
	c.Type="ask"
	p:=ca05ApplyFixture(t,store,h,ids,id,c)
	if p.State["phase"]!="permission"{t.Fatal("permission fixture")}
	s=ca05Read(t,store.DB,id)
	respondent:=canastaTurn(s)
	yes:=true
	response:=ca.Command{Type:"respond",Seat:respondent,Version:s.Version,Accept:&yes}
	deny("unauthorized permission response",seat,403,mutate(response))
	response.Seat=seat
	deny("requester answering own permission",seat,409,mutate(response))
	if e:=h.Canasta.Verify(ctx,id);e!=nil{t.Fatal("journal",e)}
	private:=bc05Create(t,h,cookies[0],"canasta","private",2)
	if w:=request(h,"GET","/v1/classic-rooms/"+private.ID,"",cookies[4]);w.Code!=404{t.Fatal("private room disclosure",w.Code)}
	if code,_:=bc05Change(t,h,cookies[4],private.ID,private.Revision,1,"join",nil);code!=404{t.Fatal("private room join",code)}
	t.Log("CA08 PRIVATE ROOM DENIAL PASS")
}

func TestCA08SharedPostgresConcurrency(t *testing.T) {
	store,h,_,ids,cookies:=ca05Fixture(t)
	_,second,rooms:=ca08Second(t)
	ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute)
	defer cancel()
	v1:=ca05FixtureStart(t,h,ids,cookies,2,1,ca.IDs())
	v2:=ca05FixtureStart(t,h,ids,cookies,2,1,ca.IDs())
	s1,s2:=ca05Read(t,store.DB,v1.ID),ca05Read(t,store.DB,v2.ID)
	a1:=ca05Action(t,s1,ca.Command{Type:"draw",Seat:0,Version:s1.Version})
	a2:=ca05Action(t,s2,ca.Command{Type:"draw",Seat:0,Version:s2.Version})
	a3:=a2;a3.RequestID=bc06ActionID(t)
	type answer struct{ room int; v CanastaView; e error }
	out:=make(chan answer,4)
	start:=make(chan struct{})
	for _,x:=range []struct{room int; id string; a CanastaAction; service *CanastaMatches}{
		{1,v1.ID,a1,h.Canasta},{1,v1.ID,a1,second},{2,v2.ID,a2,h.Canasta},{2,v2.ID,a3,second},
	}{
		go func(x struct{room int;id string;a CanastaAction;service *CanastaMatches}){<-start;v,e:=x.service.Act(ctx,ids[0],x.id,x.a);out<-answer{x.room,v,e}}(x)
	}
	close(start)
	success,conflict:=[3]int{},[3]int{}
	for i:=0;i<4;i++{r:=<-out;if r.e==nil{success[r.room]++;if r.v.Revision!=2{t.Fatal("unexpected revision",r.v.Revision)}}else if errors.Is(r.e,ErrConflict){conflict[r.room]++}else{t.Fatal("concurrent command",r.e)}}
	if success[1]!=2||success[2]!=1||conflict[2]!=1||ca08Snap(t,store,v1.ID).events!=2||ca08Snap(t,store,v2.ID).events!=2{t.Fatal("room race",success,conflict)}
	t.Log("CA08 TWO ROOMS TWO DATABASE POOLS DUPLICATE AND COMPETING COMMANDS PASS")
	before:=ca05Read(t,store.DB,v1.ID)
	c,e:=canastaComputer(before,0,"hard");if e!=nil{t.Fatal(e)}
	action:=ca05Action(t,before,c)
	out=make(chan answer,2)
	go func(){v,e:=second.Get(ctx,ids[1],v1.ID);out<-answer{1,v,e}}()
	go func(){v,e:=h.Canasta.Act(ctx,ids[0],v1.ID,action);out<-answer{2,v,e}}()
	afterRead,afterAct:=<-out,<-out
	if afterRead.room!=1{afterRead,afterAct=afterAct,afterRead}
	if afterRead.e!=nil||afterAct.e!=nil{t.Fatal("reconnect race",afterRead.e,afterAct.e)}
	after:=ca05Read(t,store.DB,v1.ID)
	switch afterRead.v.Revision{case int64(before.Version)+1:ca05AssertPrivate(t,before,afterRead.v);case int64(after.Version)+1:ca05AssertPrivate(t,after,afterRead.v);default:t.Fatal("torn reconnect",afterRead.v.Revision)}
	t.Log("CA08 RECONNECT PROJECTION RACE PASS")
	for _,pair:=range [][2]string{{ids[0],ids[2]},{ids[2],ids[0]}}{if e=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
	r:=bc05Create(t,h,cookies[0],"canasta","private",2)
	code,r:=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"invite",map[string]any{"target":ids[2]})
	if code!=200{t.Fatal("invitation",code)}
	change:=RoomChange{Action:"accept",ExpectedRevision:r.Revision,Seat:1}
	errs:=make(chan error,2)
	for _,svc:=range []*ClassicRooms{h.Rooms,rooms}{go func(svc *ClassicRooms){_,e:=svc.Change(ctx,ids[2],r.ID,change);errs<-e}(svc)}
	x,y:=<-errs,<-errs
	if x!=nil{x,y=y,x}
	if x!=nil||!errors.Is(y,ErrConflict){t.Fatal("invitation acceptance race",x,y)}
	final,e:=rooms.Get(ctx,ids[2],r.ID)
	if e!=nil||final.Status!="ready"||final.Revision!=r.Revision+1||final.Seats[1].Subject!=ids[2]{t.Fatal("invitation state",e,final)}
	for _,id:=range []string{v1.ID,v2.ID}{if e=second.Verify(ctx,id);e!=nil{t.Fatal("journal",e)}}
	t.Log("CA08 SIMULTANEOUS INVITATION ACCEPTANCE PASS")
}

func TestCA08TerminalPersistenceAndHistory(t *testing.T){
	store,h,_,ids,cookies:=ca05Fixture(t)
	_,second,_:=ca08Second(t)
	ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute)
	defer cancel()
	r:=ca05Room(t,h,cookies,2,2)
	v,e:=h.Canasta.Start(ctx,ids[0],r.ID);if e!=nil{t.Fatal(e)}
	var final *ca.State
	for step:=0;step<12000;step++{
		s:=ca05Read(t,store.DB,v.ID)
		seat:=canastaTurn(s);if seat<0{t.Fatal("premature terminal",step)}
		c,e:=canastaComputer(s,seat,"hard");if e!=nil{t.Fatal(e)}
		a:=ca05Action(t,s,c)
		terminal:=false
		if c.Type!="next"{p:=ca.Apply(s,c,nil);if !p.OK{t.Fatal("authority witness",p.Error)};terminal=p.State.Phase=="match"}
		if !terminal{if _,e=h.Canasta.Act(ctx,ids[seat],v.ID,a);e!=nil{t.Fatal(step,e)};continue}
		before:=ca08Snap(t,store,v.ID)
		type result struct{v CanastaView;e error}
		out:=make(chan result,2)
		for _,svc:=range []*CanastaMatches{h.Canasta,second}{go func(svc *CanastaMatches){p,e:=svc.Act(ctx,ids[seat],v.ID,a);out<-result{p,e}}(svc)}
		for i:=0;i<2;i++{x:=<-out;if x.e!=nil||x.v.Revision!=a.ExpectedRevision+1{t.Fatal("terminal duplicate",x.e,x.v.Revision)}}
		final=ca05Read(t,store.DB,v.ID);after:=ca08Snap(t,store,v.ID)
		if final.Phase!="match"||after.events!=before.events+1||after.hands!=before.hands+1||after.results!=1||after.revision!=before.revision+1{t.Fatal("terminal persistence",before,after)}
		ca05AssertPrivate(t,final,ca05Get(t,second,ids[0],v.ID))
		late:=ca05Action(t,final,ca.Command{Type:"draw",Seat:0,Version:final.Version})
		if _,e=second.Act(ctx,ids[0],v.ID,late);!errors.Is(e,ErrConflict)||ca08Snap(t,store,v.ID)!=after{t.Fatal("late action",e)}
		break
	}
	if final==nil{t.Fatal("match did not terminate")}
	if e=second.Verify(ctx,v.ID);e!=nil{t.Fatal("terminal journal",e)}
	history,e:=second.History(ctx,ids[0]);if e!=nil||len(history.History)!=1||history.History[0].ID!=v.ID{t.Fatal("completed history",e)}
	if w:=request(h,"POST",ca05Base+"/history",body(map[string]any{"scores":[]int{99999,0}}),cookies[0]);w.Code!=404{t.Fatal("history modification",w.Code)}
	// Verify real PostgreSQL privilege denial against populated terminal rows.
	roleID,e:=newID();if e!=nil{t.Fatal(e)}
	role:="ca08_"+strings.ReplaceAll(roleID,"-","")
	if _,e=store.DB.Exec("CREATE ROLE "+role+" NOLOGIN");e!=nil{t.Fatal(e)}
	defer func(){_,_=store.DB.Exec("DROP OWNED BY "+role);_,_=store.DB.Exec("DROP ROLE "+role)}()
	if _,e=store.DB.Exec("GRANT USAGE ON SCHEMA bg_account_social TO "+role);e!=nil{t.Fatal(e)}
	grants,e:=os.ReadFile("../../deployments/bong-goggles-canasta/runtime-grants.sql");if e!=nil{t.Fatal(e)}
	if _,e=store.DB.Exec(strings.ReplaceAll(string(grants),":\"runtime_role\"",role));e!=nil{t.Fatal(e)}
	for _,table:=range []string{"canasta_hands","canasta_results","canasta_events"}{
		tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)}
		if _,e=tx.Exec("SET LOCAL ROLE "+role);e!=nil{tx.Rollback();t.Fatal(e)}
		_,e=tx.Exec("UPDATE bg_account_social."+table+" SET revision=revision WHERE match_id=$1",v.ID)
		tx.Rollback()
		if e==nil||!strings.Contains(e.Error(),"permission denied"){t.Fatal("mutable history",table,e)}
	}
	t.Logf("CA08 TERMINAL RACE IMMUTABLE HISTORY AND POST-TERMINAL DENIAL PASS commands=%d hands=%d",final.Version,len(final.History))
}
