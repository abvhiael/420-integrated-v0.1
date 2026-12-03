package storage

import (
 "bytes"
 "context"
 "errors"
 "os"
 "sync"
 "testing"
)

func TestA88ConcurrentCapacityAndRetrievalIntegrity(t *testing.T) {
 ctx:=context.Background()
 payload:=[]byte("capacity")
 a:=assignmentFor(payload,"a88-one","node")
 b:=assignmentFor(payload,"a88-two","node")
 b.AgreementID="agreement-two"
 store,err:=OpenFileStore(t.TempDir());if err!=nil{t.Fatal(err)}
 r,err:=NewRuntime("node",uint64(len(payload)),store,fakeChain{assignments:map[string]Assignment{a.CommitmentID:a,b.CommitmentID:b}},nil);if err!=nil{t.Fatal(err)}
 var wg sync.WaitGroup
 results:=make(chan error,2)
 start:=make(chan struct{})
 for _,id:=range []string{a.CommitmentID,b.CommitmentID}{
  wg.Add(1);go func(id string){defer wg.Done();<-start;_,err:=r.StoreShard(ctx,id,bytes.NewReader(payload));results<-err}(id)
 }
 close(start);wg.Wait();close(results)
 success,rejected:=0,0
 for err:=range results{if err==nil{success++}else if errors.Is(err,ErrCapacityExceeded){rejected++}else{t.Fatal(err)}}
 if success!=1||rejected!=1||r.Capacity().UsedBytes!=uint64(len(payload)){t.Fatal("oversubscribed",success,rejected,r.Capacity())}
 records,err:=store.List(ctx);if err!=nil||len(records)!=1{t.Fatal(records,err)}
 id:=records[0].CommitmentID
 data,_,err:=r.Retrieve(ctx,id,0,0);if err!=nil||!bytes.Equal(data,payload){t.Fatal("retrieval",err)}
 if err:=os.WriteFile(store.shardPath(id),bytes.Repeat([]byte("x"),len(payload)),0600);err!=nil{t.Fatal(err)}
 if _,_,err:=r.Retrieve(ctx,id,1,2);!errors.Is(err,ErrCommitmentMismatch){t.Fatal("corruption accepted",err)}
 if err:=r.Delete(ctx,id);err!=nil{t.Fatal(err)}
 if r.Capacity().UsedBytes!=0{t.Fatal("capacity leak")}
 other:=a.CommitmentID;if other==id{other=b.CommitmentID}
 if _,err:=r.StoreShard(ctx,other,bytes.NewReader(payload));err!=nil{t.Fatal(err)}
}

func TestA88FailedUploadReleasesReservation(t *testing.T){
 ctx:=context.Background();payload:=[]byte("payload");a:=assignmentFor(payload,"a88-failed","node")
 store,err:=OpenFileStore(t.TempDir());if err!=nil{t.Fatal(err)}
 r,err:=NewRuntime("node",uint64(len(payload)),store,fakeChain{assignments:map[string]Assignment{a.CommitmentID:a}},nil);if err!=nil{t.Fatal(err)}
 if _,err:=r.StoreShard(ctx,a.CommitmentID,bytes.NewReader([]byte("bad")));err==nil{t.Fatal("invalid upload")}
 if r.Capacity().UsedBytes!=0||r.reservedBytes!=0{t.Fatal("failed upload leaked capacity")}
 if _,err:=r.StoreShard(ctx,a.CommitmentID,bytes.NewReader(payload));err!=nil{t.Fatal(err)}
}
