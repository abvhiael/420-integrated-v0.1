//go:build account420_integration && hr9_acceptance

package social

import (
 "context"
 "errors"
 "os"
 "testing"
)

func TestHR9RematchAuthorization(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,_,_,_:=bg81IsolatedFixture(t,"198.51.100.245")
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 s:=h.Sessions;s.Rules=func(game string)ClassicRule{if game==HeartsGameID{return a};return nil}
 if e=s.EnableBots(map[string]ClassicBotPolicies{HeartsGameID:NewHeartsBotPolicies()});e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 ids:=make([]string,4);for i:=range ids{ids[i],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,ids[i]);e!=nil{t.Fatal(e)}}
 nonce:=func()string{id,err:=newID();if err!=nil{t.Fatal(err)};return id}
 room,e:=s.Rooms.CreateWithFormat(ctx,ids[0],HeartsGameID,"public",4,"");if e!=nil{t.Fatal(e)}
 if _,e=s.Rooms.Change(ctx,ids[0],room.ID,RoomChange{Action:"invite",Seat:1,Target:ids[1],ExpectedRevision:room.Revision});!errors.Is(e,ErrForbidden){t.Fatal("ordinary nonfriend invite",e)}
 for i:=1;i<=2;i++{room,e=s.Rooms.Change(ctx,ids[i],room.ID,RoomChange{Action:"join",Seat:i,ExpectedRevision:room.Revision});if e!=nil{t.Fatal(e)}}
 room,e=s.Rooms.Change(ctx,ids[0],room.ID,RoomChange{Action:"bot",Seat:3,Difficulty:"hard",ExpectedRevision:room.Revision});if e!=nil{t.Fatal(e)}
 match,e:=s.Start(ctx,ids[0],room.ID);if e!=nil{t.Fatal(e)}
 if _,e=s.Rematch(ctx,ids[0],match.ID,nonce());!errors.Is(e,ErrConflict){t.Fatal("active rematch",e)}
 ended,e:=s.Act(ctx,ids[0],match.ID,ClassicSessionAction{RequestID:nonce(),Action:"resign",ExpectedSequence:match.Sequence+1});if e!=nil||ended.Status!="resigned"{t.Fatal("end",e)}
 if _,e=s.Rematch(ctx,ids[3],match.ID,nonce());e==nil{t.Fatal("outsider rematch")}
 req:=nonce();next,e:=s.Rematch(ctx,ids[0],match.ID,req);if e!=nil{t.Fatal(e)}
 retry,e:=s.Rematch(ctx,ids[0],match.ID,req);if e!=nil||retry.ID!=next.ID{t.Fatal("duplicate",e)}
 if next.Visibility!="private"||next.Seats[1].Controller!="invited"||next.Seats[2].Controller!="invited"{t.Fatal("roster")}
 accept:=RoomChange{Action:"accept",Seat:1,ExpectedRevision:next.Revision}
 if _,e=s.Rooms.Change(ctx,ids[3],next.ID,accept);!errors.Is(e,ErrNotFound){t.Fatal("outsider accept",e)}
 if _,e=s.Rooms.Change(ctx,ids[2],next.ID,accept);!errors.Is(e,ErrNotFound){t.Fatal("wrong seat accept",e)}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if _,e=s.Rooms.Change(ctx,ids[1],next.ID,accept);!errors.Is(e,ErrForbidden){t.Fatal("blocked accept",e)}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",false);e!=nil{t.Fatal(e)}
 next,e=s.Rooms.Change(ctx,ids[1],next.ID,accept);if e!=nil||next.Seats[1].Controller!="human"{t.Fatal("former opponent acceptance",e)}
 if _,e=s.Rooms.Change(ctx,ids[2],next.ID,RoomChange{Action:"accept",Seat:2,ExpectedRevision:accept.ExpectedRevision});!errors.Is(e,ErrConflict){t.Fatal("stale revision",e)}
 next,e=s.Rooms.Change(ctx,ids[2],next.ID,RoomChange{Action:"accept",Seat:2,ExpectedRevision:next.Revision});if e!=nil||next.Status!="ready"{t.Fatal("second opponent acceptance",e)}
 second,e:=s.Start(ctx,ids[0],next.ID);if e!=nil||second.ID==match.ID{t.Fatal("start rematch",e)}
 t.Log("HR9 REMATCH AUTH PASS nonfriends, ordinary invitations, wrong seat, outsider, block, stale revision, idempotency, new session")
}
