//go:build ss04_integration

package smokesignals
import("context";"testing")
func TestSS08MessengerPrivacy(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b,c:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 if _,e:=prepareMessage(ctx,db,a,ss05Handle(b));e==nil{t.Fatal("default off bypass")}
 if _,e:=db.Exec("INSERT INTO smoke_signals.dm_preferences(subject,mode) VALUES($1,'public')",b);e!=nil{t.Fatal(e)}
 id,e:=prepareMessage(ctx,db,a,ss05Handle(b));if e!=nil{t.Fatal(e)}
 if retry,e:=prepareMessage(ctx,db,a,ss05Handle(b));e!=nil||retry!=id{t.Fatal("duplicate context",retry,e)}
 check:=func(actor,peer,id,op string,want bool){t.Helper();ok,e:=messageAllowed(ctx,db,messageApproval{messageScope{actor,peer,id},op});if e!=nil||ok!=want{t.Fatal(op,ok,e)}}
 check(a,b,id,"request",true);check(a,b,id,"accept",false);check(c,b,id,"keys",false);check(a,a,"device","register",true);check(a,b,"device","register",false)
 if _,e=db.Exec("UPDATE smoke_signals.dm_contexts SET state='requested' WHERE id=$1",id);e!=nil{t.Fatal(e)}
 check(b,a,id,"accept",true);ss05Apply(t,db,b,"block",ss05Handle(a),"","");check(a,b,id,"send",false);check(b,a,id,"inbox",false)
}
