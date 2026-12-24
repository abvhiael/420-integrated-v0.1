package livestream
import("bytes";"os";"path/filepath";"testing";"sync")
func TestSB15SegmentSpool(t *testing.T){
 root:=t.TempDir();if e:=os.Chmod(root,0700);e!=nil{t.Fatal(e)}
 s,e:=NewSegmentSpool(root);if e!=nil{t.Fatal(e)}
 id:="12345678-1234-4321-8123-123456789012";b:=[]byte{0x1a,0x45,0xdf,0xa3,1,2,3}
 var wg sync.WaitGroup;errs:=make(chan error,8);for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();errs<-s.Put(id,1,b)}()};wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal(e)}}
 if e=s.Put(id,1,[]byte{1,2,3,4});e==nil{t.Fatal("overwrite")}
 got,e:=s.Read(id,1,SegmentDigest(b));if e!=nil||!bytes.Equal(got,b){t.Fatal(e)}
 s,e=NewSegmentSpool(root);if e!=nil{t.Fatal(e)};if _,e=s.Read(id,1,SegmentDigest(b));e!=nil{t.Fatal("restart",e)}
 if _,e=s.Read("../escape",1,SegmentDigest(b));e==nil{t.Fatal("traversal")}
 if e=s.Put(id,121,b);e==nil{t.Fatal("sequence bound")}
 if e=s.Put(id,2,make([]byte,SegmentMaxBytes+1));e==nil{t.Fatal("size bound")}
 if e=os.Symlink(filepath.Join(root,id+"-001.webm"),filepath.Join(root,id+"-002.webm"));e!=nil{t.Fatal(e)}
 if _,e=s.Read(id,2,SegmentDigest(b));e==nil{t.Fatal("symlink")}
 if e=s.Remove(id,1);e!=nil{t.Fatal(e)};if _,e=s.Read(id,1,SegmentDigest(b));e==nil{t.Fatal("purge")}
}
