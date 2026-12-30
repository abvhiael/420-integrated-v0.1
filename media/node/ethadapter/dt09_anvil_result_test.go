package ethadapter

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "testing"
 "time"
)

// Uses the real deployed MediaJobMarket420 and its canonical lifecycle.
// The lost-acknowledgement wrapper simulates transport failure only.
type dt09LostAck struct{ inner Signer; calls int }
func(s *dt09LostAck) SendTransaction(ctx context.Context,to string,data []byte)(string,error){
 s.calls++
 tx,err:=s.inner.SendTransaction(ctx,to,data)
 if err!=nil{return tx,err}
 return "",errors.New("local qualification: response lost after mining")
}
func TestDT09AnvilFinalizedResult(t *testing.T){
 if os.Getenv("MEDIA420_ANVIL")!="1"{t.Skip("requires locally deployed Media contracts")}
 rpc,err:=NewHTTPRPC(mustEnv(t,"MEDIA420_RPC_URL"),nil);if err!=nil{t.Fatal(err)}
 cursor,err:=NewFileCursor(filepath.Join(t.TempDir(),"cursor.json"));if err!=nil{t.Fatal(err)}
 op:=mustBytes32(t,mustEnv(t,"MEDIA420_OPERATOR_ID"))
 id:=mustBytes32(t,mustEnv(t,"MEDIA420_FUNDED_JOB"))
 ref:=mustBytes32(t,mustEnv(t,"MEDIA420_OUTPUT_REF"))
 abi:=ABIConfig{JobsSelector:mustSelector(t,mustEnv(t,"MEDIA420_JOBS_SELECTOR")),AcceptSelector:mustSelector(t,mustEnv(t,"MEDIA420_ACCEPT_SELECTOR")),MarkRunningSelector:mustSelector(t,mustEnv(t,"MEDIA420_MARK_RUNNING_SELECTOR")),CommitResultSelector:mustSelector(t,mustEnv(t,"MEDIA420_COMMIT_RESULT_SELECTOR")),JobCreatedTopic:mustEnv(t,"MEDIA420_JOB_CREATED_TOPIC")}
 signer:=anvilSigner{rpc:rpc,from:mustEnv(t,"MEDIA420_OPERATOR_ACCOUNT")}
 b,err:=NewRPCBackend(rpc,signer,cursor,mustEnv(t,"MEDIA420_MARKET"),op,abi,1);if err!=nil{t.Fatal(err)}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 if err=b.MarkRunning(ctx,id);err!=nil{t.Fatal(err)}
 if yes,err:=b.ObserveResult(ctx,id,ref);err!=nil||yes{t.Fatal("running job counted as confirmed",yes,err)}
 lost:=&dt09LostAck{inner:signer}
 b.signer=lost
 if err=b.CommitResult(ctx,id,ref);err==nil||lost.calls!=1{t.Fatal("expected lost acknowledgement",err)}
 if err=rpc.Call(ctx,"anvil_mine",[]any{"0x50"},nil);err!=nil{t.Fatal(err)}
 reopened,err:=NewRPCBackend(rpc,lost,cursor,mustEnv(t,"MEDIA420_MARKET"),op,abi,1);if err!=nil{t.Fatal(err)}
 if yes,err:=reopened.ObserveResult(ctx,id,ref);err!=nil||!yes{t.Fatal("mined result not reconciled",yes,err)}
 if yes,err:=reopened.ObserveResult(ctx,id,ref);err!=nil||!yes||lost.calls!=1{t.Fatal("duplicate observation failed",yes,err)}
 wrong:=ref;wrong[0]^=1
 if yes,err:=reopened.ObserveResult(ctx,id,wrong);yes||!errors.Is(err,ErrResultConflict){t.Fatal("wrong result accepted",yes,err)}
}
