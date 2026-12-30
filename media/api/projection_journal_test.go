package api

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os/exec"
 "os"
 "strings"
 "testing"

 "github.com/420integrated/420-integrated/indexer/model"
 "github.com/420integrated/420-integrated/indexer/store"
)
type historyIndexer struct{ blocks map[uint64]model.BlockRecord; logs map[uint64][]model.LogRecord; cp model.ChainCheckpoint }
func(i *historyIndexer) Checkpoint()(model.ChainCheckpoint,bool,error){return i.cp,true,nil}
func(i *historyIndexer) Block(n uint64)(model.BlockRecord,bool,error){b,ok:=i.blocks[n];return b,ok,nil}
func(i *historyIndexer) LogsByBlock(n uint64)([]model.LogRecord,error){return i.logs[n],nil}
func hx(n int)string{return fmt.Sprintf("0x%064x",n)}
func TestDT07OwnerJournalHTTP(t *testing.T){
 ctx:=context.Background();j,e:=NewMediaHistoryJournal(t.TempDir(),420,"testnet");if e!=nil{t.Fatal(e)}
 b0:=model.BlockRecord{ChainID:420,Number:0,Hash:hx(1),Timestamp:1700000000}
 b1:=model.BlockRecord{ChainID:420,Number:1,Hash:hx(2),ParentHash:b0.Hash,Timestamp:1700000001}
 logs:=[]model.LogRecord{{ChainID:420,BlockNumber:1,BlockHash:b1.Hash,TransactionHash:hx(3),LogIndex:4},{ChainID:420,BlockNumber:1,BlockHash:b1.Hash,TransactionHash:hx(4),LogIndex:5}}
 events:=[]MediaProjectionEvent{{TransactionHash:hx(3),LogIndex:4,AssetID:"asset-a",State:"READY",Visibility:"PUBLIC",RightsAuthorized:true,Title:"A"},{TransactionHash:hx(4),LogIndex:5,AssetID:"asset-b",State:"READY",Visibility:"PRIVATE",Title:"secret"}}
 if _,e=j.MediaEvents(ctx,b0,nil);e==nil{t.Fatal("missing coverage admitted")}
 if e=j.RecordCompleteBlock(ctx,b0,nil,nil);e!=nil{t.Fatal(e)}
 if e=j.RecordCompleteBlock(ctx,b1,logs,events);e!=nil{t.Fatal(e)}
 if e=j.RecordCompleteBlock(ctx,b1,logs,events);e!=nil{t.Fatal(e)}
 changed:=append([]MediaProjectionEvent{},events...);changed[0].Title="rewrite"
 if e=j.RecordCompleteBlock(ctx,b1,logs,changed);e==nil{t.Fatal("rewrite accepted")}
 if _,e=j.MediaEvents(ctx,b1,logs[:1]);e==nil{t.Fatal("incomplete logs admitted")}
 j,e=NewMediaHistoryJournal(j.root,420,"testnet");if e!=nil{t.Fatal(e)}
 ix,e:=store.NewFileStore(t.TempDir()+"/index.json");if e!=nil{t.Fatal(e)};defer ix.Close()
 if e=ix.PutBlock(b0);e!=nil{t.Fatal(e)};if e=ix.PutBundle(b1,nil,nil,logs);e!=nil{t.Fatal(e)}
 cp:=model.ChainCheckpoint{ChainID:420,IndexedHeight:1,IndexedHash:b1.Hash,SafeHeight:1,FinalizedHeight:0,FinalizedHash:b0.Hash};if e=ix.SaveCheckpoint(cp);e!=nil{t.Fatal(e)}
 srv,e:=NewServer(&testBackend{});if e!=nil{t.Fatal(e)}
 token:=base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x",32)))
 if e=srv.ConfigureJournalProjection(ix,j,token);e!=nil{t.Fatal(e)}
 path:="/v1/projection/blocks?start=0&limit=2&snapshot_height=1&snapshot_hash="+b1.Hash
 get:=func(path,auth string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();q:=httptest.NewRequest(http.MethodGet,path,nil);if auth!=""{q.Header.Set("Authorization","Bearer "+auth)};srv.Handler().ServeHTTP(w,q);return w}
 if w:=get(path,"");w.Code!=401{t.Fatal(w.Code)}
 if w:=get("/v1/projection/checkpoint",token);w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 w:=get(path,token);if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 var env Envelope[MediaProjectionBatch];if e=json.Unmarshal(w.Body.Bytes(),&env);e!=nil{t.Fatal(e)}
 if len(env.Data.Blocks)!=2||len(env.Data.Blocks[1].Events)!=2||env.Data.Blocks[1].Events[1].Title!=""{t.Fatal(env.Data)}
 // Real Python consumer over the actual Go HTTP handler and persisted Indexer.
 hs:=httptest.NewServer(srv.Handler());defer hs.Close()
 if os.Getenv("DT_R07_PYTHON_INTEGRATION")=="1"{
  cmd:=exec.Command("python3","-c","import sys\nfrom doobtube.integrations.transport import Endpoint,Transport\nfrom doobtube.integrations.native import MediaClient\nfrom doobtube.integrations.history import MediaHistory\nfrom doobtube.api import Backend,RuntimeConfig\nfrom doobtube.api.synchronizer import Synchronizer\ns=MediaHistory(MediaClient(Transport(Endpoint(sys.argv[1],\"127.0.0.1\",True)),420,\"testnet\"),sys.argv[2])\nb=Backend(RuntimeConfig(420,\"testnet\",\":memory:\"))\nassert Synchronizer(b,s).sync()==2\nassert [x[\"media_asset_id\"] for x in b.projection.local_page(\"\",20)[\"items\"]]==[\"asset-a\"]\nb.close()\nprint(\"Go Media journal to Python projection PASS\")",hs.URL,token);cmd.Dir="../..";out,e:=cmd.CombinedOutput();if e!=nil{t.Fatal(e,string(out))};t.Log(string(out))
 }
 fork:=b1;fork.Hash=hx(9);if e=ix.DeleteBlocksAbove(0);e!=nil{t.Fatal(e)};if e=ix.PutBlock(fork);e!=nil{t.Fatal(e)};cp.IndexedHash=fork.Hash;if e=ix.SaveCheckpoint(cp);e!=nil{t.Fatal(e)}
 if w=get(path,token);w.Code!=409{t.Fatal(w.Code)}
}
