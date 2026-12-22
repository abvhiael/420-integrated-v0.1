//go:build ss04_integration

package smokesignals
import(
 "bytes"
 "context"
 "strings"
 "testing"
)
func TestSS11PrivateObservationJournal(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 h:=&Handler{db:db,sponsored:&SponsoredConfig{EngagementKey:bytes.Repeat([]byte{7},32)}}
 id:="0x"+strings.Repeat("a",64);wallet:="0x"+strings.Repeat("1",40);rev:=sponsoredRevision{Local:1,Specific:1,App:"1",Global:"1",Key:"key",Audience:"subject"}
 if e:=h.setSponsoredOptIn(ctx,a,"all",true);e!=nil{t.Fatal(e)}
 if e:=h.setSponsoredOptIn(ctx,a,id,true);e!=nil{t.Fatal(e)}
 key,e:=h.startSponsored(ctx,a,id,wallet,rev);if e!=nil||!rewardHash.MatchString(key){t.Fatal("start",key,e)}
 if _,e=h.startSponsored(ctx,a,id,wallet,rev);e==nil{t.Fatal("duplicate start")}
 if e=h.finishSponsored(ctx,a,id,wallet,key,rev);e==nil{t.Fatal("premature finish")}
 if _,e=db.Exec("UPDATE smoke_signals.sponsored_observations SET started_at=clock_timestamp()-interval '20 seconds' WHERE engagement=$1",key);e!=nil{t.Fatal(e)}
 if e=h.finishSponsored(ctx,b,id,wallet,key,rev);e==nil{t.Fatal("foreign engagement")}
 changed:=rev;changed.Global="2";if e=h.finishSponsored(ctx,a,id,wallet,key,changed);e==nil{t.Fatal("changed consent revision")}
 if e=h.finishSponsored(ctx,a,id,wallet,key,rev);e!=nil{t.Fatal("finish",e)}
 if e=h.finishSponsored(ctx,a,id,wallet,key,rev);e==nil{t.Fatal("duplicate finish")}
 for _,s:=range []string{"b","c"}{if _,e=h.startSponsored(ctx,a,"0x"+strings.Repeat(s,64),wallet,rev);e!=nil{t.Fatal(e)}}
 if _,e=h.startSponsored(ctx,a,"0x"+strings.Repeat("d",64),wallet,rev);e==nil{t.Fatal("frequency cap")}
 if e=h.setSponsoredOptIn(ctx,a,"all",false);e!=nil{t.Fatal(e)}
 var enabled bool;var revision int64;if e=db.QueryRow("SELECT enabled,revision FROM smoke_signals.sponsored_opt_in WHERE subject=$1 AND scope='all'",a).Scan(&enabled,&revision);e!=nil||enabled||revision!=2{t.Fatal("revocation",enabled,revision,e)}
 if _,e=db.Exec("UPDATE smoke_signals.sponsored_observations SET started_at=clock_timestamp()-interval '25 hours' WHERE subject=$1",a);e!=nil{t.Fatal(e)}
 if e=PurgeSponsored(ctx,db);e!=nil{t.Fatal(e)};var count int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.sponsored_observations WHERE subject=$1",a).Scan(&count);e!=nil||count!=0{t.Fatal("retention",count,e)}
}
func TestSS11StaticCreativeIntegrity(t *testing.T){
 v:=SponsoredCreative{ID:"0x"+strings.Repeat("a",64),Policy:"0x"+strings.Repeat("b",64),Title:"Approved creative",Body:"Static text only",SponsorLabel:"Approved sponsor"}
 if !validSponsoredCreative(v)||!rewardHash.MatchString(sponsoredDigest(v)){t.Fatal("valid creative")}
 initial:=sponsoredDigest(v);v.Body="Changed text";if sponsoredDigest(v)==initial{t.Fatal("integrity")}
 for _,body:=range []string{"<img src=tracker>","https://tracker.invalid","www.tracker.invalid"}{v.Body=body;if validSponsoredCreative(v){t.Fatal("tracking creative accepted")}}
}
