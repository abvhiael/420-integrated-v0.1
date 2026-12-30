package api

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strings"

 "github.com/420integrated/420-integrated/indexer/model"
)

// MediaHistoryJournal is a persistent owner-side adapter. Its trusted writer
// is the Media historical authority, never an HTTP caller. Complete block
// coverage is explicit, including zero-transition blocks. Missing history is
// unavailable, not an empty successful response.
type MediaHistoryJournal struct { root string; chain uint64; network string }
type historyRecord struct {
 Schema string `json:"schema"`
 Chain uint64 `json:"chain"`
 Network string `json:"network"`
 Height uint64 `json:"height"`
 Hash string `json:"hash"`
 Parent string `json:"parent"`
 LogsSHA256 string `json:"logs_sha256"`
 Events []MediaProjectionEvent `json:"events"`
}
func NewMediaHistoryJournal(root string,chain uint64,network string)(*MediaHistoryJournal,error){
 if !filepath.IsAbs(root)||chain==0||network==""{return nil,errProjectionUnavailable}
 info,e:=os.Lstat(root);if e!=nil||!info.IsDir()||info.Mode().Perm()&0022!=0{return nil,errProjectionUnavailable}
 return &MediaHistoryJournal{root,chain,network},nil
}
func (j *MediaHistoryJournal) path(b model.BlockRecord)string{return filepath.Join(j.root,fmt.Sprintf("%020d-%s.json",b.Number,strings.TrimPrefix(b.Hash,"0x")))}
func (j *MediaHistoryJournal) record(b model.BlockRecord,logs []model.LogRecord,events []MediaProjectionEvent)(historyRecord,error){
 if b.ChainID!=j.chain||!projectionHash.MatchString(b.Hash)||(b.Number>0&&!projectionHash.MatchString(b.ParentHash)){return historyRecord{},errProjectionUnavailable}
 logs=append([]model.LogRecord{},logs...);sort.Slice(logs,func(a,b int)bool{return logs[a].LogIndex<logs[b].LogIndex})
 identities:=map[uint64]string{}
 for _,l:=range logs{
  if l.ChainID!=j.chain||l.BlockNumber!=b.Number||l.BlockHash!=b.Hash||!projectionHash.MatchString(l.TransactionHash){return historyRecord{},errProjectionUnavailable}
  if _,ok:=identities[l.LogIndex];ok{return historyRecord{},errProjectionUnavailable};identities[l.LogIndex]=l.TransactionHash
 }
 raw,e:=json.Marshal(logs);if e!=nil{return historyRecord{},e};sum:=sha256.Sum256(raw)
 events=append([]MediaProjectionEvent{},events...);sort.Slice(events,func(a,b int)bool{return events[a].LogIndex<events[b].LogIndex})
 for n,v:=range events{
  tx,ok:=identities[v.LogIndex]
  if !ok||tx!=v.TransactionHash||(n>0&&events[n-1].LogIndex==v.LogIndex)||!projectionAsset.MatchString(v.AssetID)||len(v.State)==0||len(v.State)>32||len(v.Visibility)==0||len(v.Visibility)>32||len(v.Title)>512||len(v.CreatorRef)>160{return historyRecord{},errProjectionUnavailable}
  if v.State!="READY"||v.Visibility!="PUBLIC"||!v.RightsAuthorized{events[n].Title="";events[n].CreatorRef=""}
 }
 if len(events)>2000{return historyRecord{},errProjectionUnavailable}
 return historyRecord{"media-history-v1",j.chain,j.network,b.Number,b.Hash,b.ParentHash,hex.EncodeToString(sum[:]),events},nil
}
func (j *MediaHistoryJournal) read(b model.BlockRecord)(historyRecord,error){
 var r historyRecord
 path:=j.path(b);info,e:=os.Lstat(path)
 if e!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0022!=0||info.Size()>MaxResponseBytes{return r,errProjectionUnavailable}
 f,e:=os.Open(path);if e!=nil{return r,errProjectionUnavailable};defer f.Close()
 d:=json.NewDecoder(io.LimitReader(f,MaxResponseBytes+1));d.DisallowUnknownFields()
 if e=d.Decode(&r);e!=nil{return r,errProjectionUnavailable};var extra any;if d.Decode(&extra)!=io.EOF{return r,errProjectionUnavailable}
 return r,nil
}
// RecordCompleteBlock persists a complete, historically authorized owner
// transition set. The caller MUST be the trusted Media history producer;
// this method cannot infer missing historical rights or prove completeness
// from today's state. An explicit empty set is valid only from that producer.
// Immutable per-hash files allow nonfinalized forks without rewriting history.
func(j *MediaHistoryJournal) RecordCompleteBlock(ctx context.Context,b model.BlockRecord,logs []model.LogRecord,events []MediaProjectionEvent)error{
 if ctx.Err()!=nil{return ctx.Err()}
 r,e:=j.record(b,logs,events);if e!=nil{return e}
 raw,e:=json.Marshal(r);if e!=nil||len(raw)>MaxResponseBytes{return errProjectionUnavailable}
 f,e:=os.CreateTemp(j.root,".history-*");if e!=nil{return e};defer os.Remove(f.Name())
 if _,e=f.Write(raw);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 if e=os.Link(f.Name(),j.path(b));e!=nil{
  if !errors.Is(e,os.ErrExist){return e}
  old,e:=j.read(b);if e!=nil||!reflect.DeepEqual(old,r){return errProjectionUnavailable}
 }
 dir,e:=os.Open(j.root);if e!=nil{return e};defer dir.Close();return dir.Sync()
}
func(j *MediaHistoryJournal) MediaEvents(ctx context.Context,b model.BlockRecord,logs []model.LogRecord)([]MediaProjectionEvent,error){
 if ctx.Err()!=nil{return nil,ctx.Err()}
 if b.ChainID!=j.chain||!projectionHash.MatchString(b.Hash){return nil,errProjectionUnavailable}
 r,e:=j.read(b);if e!=nil{return nil,e}
 expected,e:=j.record(b,logs,r.Events);if e!=nil||!reflect.DeepEqual(r,expected){return nil,errProjectionUnavailable}
 return r.Events,nil
}
// Compose on an existing owner server using the same canonical indexer store
// used by its ingest runtime. Only trusted server setup calls this method.
func(s *Server) ConfigureJournalProjection(indexer ProjectionIndexer,journal *MediaHistoryJournal,token string)error{
 if journal==nil{return errProjectionUnavailable}
 return s.ConfigureProjectionSource(IndexedProjectionSource{Indexer:indexer,History:journal,ChainID:journal.chain,Network:journal.network},token)
}


// ImportIndexedBlock is the trusted owner's ingestion boundary. It binds an
// explicit complete transition record to the existing canonical Indexer. The
// record is not itself authority; only the trusted owner can supply it.
func(j *MediaHistoryJournal) ImportIndexedBlock(ctx context.Context, indexer ProjectionIndexer, height uint64, hash string, events []MediaProjectionEvent) error {
 if indexer==nil||!projectionHash.MatchString(hash)||events==nil||ctx.Err()!=nil{return errProjectionUnavailable}
 cp,ok,e:=indexer.Checkpoint()
 if e!=nil||!ok||cp.ChainID!=j.chain||height>cp.IndexedHeight||cp.FinalizedHeight>cp.SafeHeight||cp.SafeHeight>cp.IndexedHeight{return errProjectionUnavailable}
 b,ok,e:=indexer.Block(height)
 if e!=nil||!ok||b.Number!=height||b.Hash!=hash||b.ChainID!=j.chain{return errProjectionUnavailable}
 logs,e:=indexer.LogsByBlock(height);if e!=nil{return errProjectionUnavailable}
 // Confirm that the indexed checkpoint and complete block/log view still
 // identify the same canonical branch before admitting the immutable record.
 current,ok,e:=indexer.Block(height)
 if e!=nil||!ok||!reflect.DeepEqual(b,current){return errProjectionUnavailable}
 again,e:=indexer.LogsByBlock(height);if e!=nil{return errProjectionUnavailable}
 before,e:=j.record(b,logs,events);if e!=nil{return e}
 after,e:=j.record(current,again,events);if e!=nil||!reflect.DeepEqual(before,after){return errProjectionUnavailable}
 return j.RecordCompleteBlock(ctx,b,logs,events)
}
