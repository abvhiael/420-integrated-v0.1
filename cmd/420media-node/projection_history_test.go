package main

import (
 "encoding/base64"
 "encoding/json"
 "fmt"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/420integrated/420-integrated/indexer/model"
 "github.com/420integrated/420-integrated/indexer/store"
 "github.com/420integrated/420-integrated/media/api"
)
func TestDT07OwnerImportAndPrivateHistoryService(t *testing.T){
 root:=t.TempDir();indexPath:=filepath.Join(root,"index.json");journalPath:=filepath.Join(root,"history");if e:=os.Mkdir(journalPath,0700);e!=nil{t.Fatal(e)}
 hx:=func(n int)string{return fmt.Sprintf("0x%064x",n)}
 ix,e:=store.NewFileStore(indexPath);if e!=nil{t.Fatal(e)}
 b:=model.BlockRecord{ChainID:420,Number:0,Hash:hx(1),Timestamp:1700000000}
 lg:=model.LogRecord{ChainID:420,BlockNumber:0,BlockHash:b.Hash,TransactionHash:hx(2),LogIndex:1}
 if e=ix.PutBundle(b,nil,nil,[]model.LogRecord{lg});e!=nil{t.Fatal(e)}
 cp:=model.ChainCheckpoint{ChainID:420,IndexedHeight:0,IndexedHash:b.Hash,SafeHeight:0,FinalizedHeight:0,FinalizedHash:b.Hash}
 if e=ix.SaveCheckpoint(cp);e!=nil{t.Fatal(e)}
 input:=completeHistoryInput{ChainID:420,Network:"testnet",Height:0,Hash:b.Hash,Complete:true,Events:[]api.MediaProjectionEvent{{TransactionHash:lg.TransactionHash,LogIndex:1,AssetID:"asset",State:"READY",Visibility:"PUBLIC",RightsAuthorized:true}}}
 path:=filepath.Join(root,"record.json");write:=func(){data,e:=json.Marshal(input);if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,data,0600);e!=nil{t.Fatal(e)}};write()
 if e=recordHistory(indexPath,journalPath,path,420,"testnet");e!=nil{t.Fatal(e)}
 input.Complete=false;write();if e=recordHistory(indexPath,journalPath,path,420,"testnet");e==nil{t.Fatal("incomplete source accepted")}
 input.Complete=true;input.Events[0].TransactionHash=hx(9);write();if e=recordHistory(indexPath,journalPath,path,420,"testnet");e==nil{t.Fatal("foreign transaction accepted")}
 token:=base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x",32)))
 handler,e:=historyFileHandler(indexPath,journalPath,420,"testnet",token);if e!=nil{t.Fatal(e)}
 get:=func(path,auth string)*httptest.ResponseRecorder{r:=httptest.NewRequest("GET",path,nil);if auth!=""{r.Header.Set("Authorization","Bearer "+auth)};w:=httptest.NewRecorder();handler.ServeHTTP(w,r);return w}
 if w:=get("/v1/projection/checkpoint","");w.Code!=401{t.Fatal(w.Code)}
 if w:=get("/v1/projection/blocks?start=0&limit=1&snapshot_height=0&snapshot_hash="+b.Hash,token);w.Code!=200||!strings.Contains(w.Body.String(),"asset"){t.Fatal(w.Code,w.Body.String())}
 // The long-running handler must observe the new persisted Indexer tip, not
 // an in-memory stale checkpoint from when the handler was created.
 b1:=model.BlockRecord{ChainID:420,Number:1,Hash:hx(3),ParentHash:b.Hash,Timestamp:1700000001}
 if e=ix.PutBlock(b1);e!=nil{t.Fatal(e)};cp.IndexedHeight=1;cp.IndexedHash=b1.Hash;if e=ix.SaveCheckpoint(cp);e!=nil{t.Fatal(e)}
 if w:=get("/v1/projection/checkpoint",token);w.Code!=200||!strings.Contains(w.Body.String(),b1.Hash){t.Fatal(w.Code,w.Body.String())}
 if w:=get("/v1/projection/blocks?start=1&limit=1&snapshot_height=1&snapshot_hash="+b1.Hash,token);w.Code!=409{t.Fatal("missing coverage was silently admitted",w.Code)}
 ix.Close()
}
