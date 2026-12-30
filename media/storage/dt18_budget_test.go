package storage

import (
 "fmt"
 "testing"
 "github.com/420integrated/420-integrated/media/api"
)

// Exercise the actual owner admission budget against temporary journal
// metadata. No large allocation, real wallet, or remote provider is needed.
func TestDT18StagingBudgetAndRecovery(t *testing.T){
 u:=&ScopedVideoUploads{Root:t.TempDir()}
 size:=uint64(api.UploadMaxBytes)
 if size==0||uint64(scopedMaxActiveBytes)%size!=0{t.Fatal("unexpected configured upload ceiling")}
 n:=int(uint64(scopedMaxActiveBytes)/size)
 for i:=0;i<n;i++{
  if err:=u.budget(size);err!=nil{t.Fatal("within-limit admission",i,err)}
  id:=fmt.Sprintf("%064x",i+1)
  record:=scopedRecord{Admission:api.UploadAdmission{Size:size},View:api.UploadView{ID:id,Size:size,ChunkBytes:api.UploadChunkBytes,State:"RECEIVING"}}
  if err:=u.save(record);err!=nil{t.Fatal(err)}
 }
 if err:=u.budget(1);err==nil{t.Fatal("admission exceeded staging ceiling")}
 if err:=u.budget(uint64(scopedMaxActiveBytes)+1);err==nil{t.Fatal("oversized staging admission")}
 // Reopen the same journal to qualify capacity preservation after restart.
 u=&ScopedVideoUploads{Root:u.Root}
 if err:=u.budget(1);err==nil{t.Fatal("restart lost reserved staging budget")}
 first,err:=u.load(fmt.Sprintf("%064x",1));if err!=nil{t.Fatal(err)}
 first.View.State="ABANDONED"
 if err=u.save(first);err!=nil{t.Fatal(err)}
 if err=u.budget(size);err!=nil{t.Fatal("released staging reservation remained charged",err)}
 if err=u.budget(size+1);err==nil{t.Fatal("admission exceeded recovered budget")}
}
