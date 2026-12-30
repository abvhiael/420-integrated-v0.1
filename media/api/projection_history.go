package api

import (
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "errors"
 "net/http"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/indexer/model"
)

// IndexedMediaHistory is an owner-side historical resolver, not a caller
// assertion. It must return the COMPLETE ordered set of Media transitions
// for the exact canonical block, including withdrawals/tombstones. An owner
// without historical Rights/Storage/Media state must return an error rather
// than synthesize past events from today's public asset list.
type IndexedMediaHistory interface {
 MediaEvents(context.Context, model.BlockRecord, []model.LogRecord) ([]MediaProjectionEvent, error)
}
type ProjectionIndexer interface {
 Checkpoint() (model.ChainCheckpoint, bool, error)
 Block(uint64) (model.BlockRecord, bool, error)
 LogsByBlock(uint64) ([]model.LogRecord, error)
}
type MediaProjectionEvent struct {
 TransactionHash string `json:"transaction_hash"`
 LogIndex uint64 `json:"log_index"`
 AssetID string `json:"asset_id"`
 State string `json:"state"`
 Visibility string `json:"visibility"`
 RightsAuthorized bool `json:"rights_authorized"`
 Title string `json:"title"`
 CreatorRef string `json:"creator_ref"`
}
type MediaProjectionBlock struct {
 Height uint64 `json:"height"`
 Hash string `json:"hash"`
 ParentHash string `json:"parent_hash"`
 Timestamp uint64 `json:"timestamp"`
 Events []MediaProjectionEvent `json:"events"`
}
type MediaProjectionCheckpoint struct {
 ChainID uint64 `json:"chain_id"`
 Network string `json:"network"`
 Height uint64 `json:"height"`
 Hash string `json:"hash"`
 SafeHeight uint64 `json:"safe_height"`
 FinalizedHeight uint64 `json:"finalized_height"`
 FinalizedHash string `json:"finalized_hash"`
}
type MediaProjectionBatch struct {
 SnapshotHeight uint64 `json:"snapshot_height"`
 SnapshotHash string `json:"snapshot_hash"`
 Blocks []MediaProjectionBlock `json:"blocks"`
}
type IndexedProjectionSource struct {
 Indexer ProjectionIndexer
 History IndexedMediaHistory
 ChainID uint64
 Network string
}
var projectionHash=regexp.MustCompile("^0x[0-9a-f]{64}$")
var projectionAsset=regexp.MustCompile("^[A-Za-z0-9._:-]{1,160}$")
var errProjectionUnavailable=errors.New("canonical Media history unavailable")
func (s IndexedProjectionSource) Checkpoint(ctx context.Context)(MediaProjectionCheckpoint,error){
 if ctx.Err()!=nil||s.Indexer==nil||s.History==nil||s.ChainID==0||s.Network==""{return MediaProjectionCheckpoint{},errProjectionUnavailable}
 cp,ok,err:=s.Indexer.Checkpoint()
 if err!=nil||!ok||cp.ChainID!=s.ChainID||cp.FinalizedHeight>cp.SafeHeight||cp.SafeHeight>cp.IndexedHeight||!projectionHash.MatchString(cp.IndexedHash)||!projectionHash.MatchString(cp.FinalizedHash){return MediaProjectionCheckpoint{},errProjectionUnavailable}
 for _,anchor:=range []struct{n uint64;h string}{{cp.IndexedHeight,cp.IndexedHash},{cp.FinalizedHeight,cp.FinalizedHash}}{
  b,ok,err:=s.Indexer.Block(anchor.n)
  if err!=nil||!ok||b.ChainID!=cp.ChainID||b.Number!=anchor.n||b.Hash!=anchor.h{return MediaProjectionCheckpoint{},errProjectionUnavailable}
 }
 return MediaProjectionCheckpoint{cp.ChainID,s.Network,cp.IndexedHeight,cp.IndexedHash,cp.SafeHeight,cp.FinalizedHeight,cp.FinalizedHash},nil
}
func (s IndexedProjectionSource) Batch(ctx context.Context,start,limit,snapshot uint64,hash string)(MediaProjectionBatch,error){
 cp,err:=s.Checkpoint(ctx)
 if err!=nil||limit==0||limit>32||start>snapshot||snapshot>cp.Height||!projectionHash.MatchString(hash){return MediaProjectionBatch{},errProjectionUnavailable}
 check:=func()bool{b,ok,e:=s.Indexer.Block(snapshot);return e==nil&&ok&&b.ChainID==s.ChainID&&b.Number==snapshot&&b.Hash==hash}
 if !check(){return MediaProjectionBatch{},errProjectionUnavailable}
 result:=MediaProjectionBatch{snapshot,hash,make([]MediaProjectionBlock,0,limit)}
 var parent string
 if start>0 {b,ok,e:=s.Indexer.Block(start-1);if e!=nil||!ok||b.ChainID!=s.ChainID||b.Number!=start-1||!projectionHash.MatchString(b.Hash){return MediaProjectionBatch{},errProjectionUnavailable};parent=b.Hash}
 for n:=start; n<=snapshot&&uint64(len(result.Blocks))<limit;n++ {
  if ctx.Err()!=nil{return MediaProjectionBatch{},errProjectionUnavailable}
  b,ok,e:=s.Indexer.Block(n)
  if e!=nil||!ok||b.ChainID!=s.ChainID||b.Number!=n||!projectionHash.MatchString(b.Hash)||(n>0&&b.ParentHash!=parent){return MediaProjectionBatch{},errProjectionUnavailable}
  logs,e:=s.Indexer.LogsByBlock(n);if e!=nil{return MediaProjectionBatch{},errProjectionUnavailable}
  byLog:=map[uint64]string{}
  for _,l:=range logs{
   if l.ChainID!=s.ChainID||l.BlockNumber!=n||l.BlockHash!=b.Hash||!projectionHash.MatchString(l.TransactionHash){return MediaProjectionBatch{},errProjectionUnavailable}
   if _,ok:=byLog[l.LogIndex];ok{return MediaProjectionBatch{},errProjectionUnavailable};byLog[l.LogIndex]=l.TransactionHash
  }
  events,e:=s.History.MediaEvents(ctx,b,logs);if e!=nil||len(events)>2000{return MediaProjectionBatch{},errProjectionUnavailable}
  events=append([]MediaProjectionEvent{},events...)
  sort.Slice(events,func(i,j int)bool{return events[i].LogIndex<events[j].LogIndex})
  for j,ev:=range events{
   tx,ok:=byLog[ev.LogIndex]
   if !ok||tx!=ev.TransactionHash||(j>0&&events[j-1].LogIndex==ev.LogIndex)||!projectionAsset.MatchString(ev.AssetID)||len(ev.State)==0||len(ev.State)>32||len(ev.Visibility)==0||len(ev.Visibility)>32||len(ev.Title)>512||len(ev.CreatorRef)>160{return MediaProjectionBatch{},errProjectionUnavailable}
   // Historical nonpublic transitions carry only identity and denial state.
   if ev.State!="READY"||ev.Visibility!="PUBLIC"||!ev.RightsAuthorized{events[j].Title="";events[j].CreatorRef=""}
  }
  result.Blocks=append(result.Blocks,MediaProjectionBlock{n,b.Hash,b.ParentHash,b.Timestamp,events})
  parent=b.Hash
  if n==snapshot{break}
 }
 if !check(){return MediaProjectionBatch{},errProjectionUnavailable}
 for _,b:=range result.Blocks { current,ok,e:=s.Indexer.Block(b.Height);if e!=nil||!ok||current.Hash!=b.Hash||current.ChainID!=s.ChainID{return MediaProjectionBatch{},errProjectionUnavailable} }
 return result,nil
}

// ConfigureProjectionSource must be called only during owner server setup.
// This independent service credential has no Wallet/session/financial scope.
// Do not put it in the browser-facing application or a Registry descriptor.
func (s *Server) ConfigureProjectionSource(source IndexedProjectionSource, token string) error {
 decoded,decodeErr:=base64.RawURLEncoding.Strict().DecodeString(token)
 if source.Indexer==nil||source.History==nil||source.ChainID==0||source.Network==""||decodeErr!=nil||len(decoded)!=32{return errProjectionUnavailable}
 s.projectionSource=&source
 s.projectionToken=sha256.Sum256([]byte("Bearer "+token))
 return nil
}
func (s *Server) handleProjection(w http.ResponseWriter,r *http.Request){
 if s.projectionSource==nil{s.fail(w,503,CodeUnavailable,"canonical Media history unavailable");return}
 provided:=sha256.Sum256([]byte(r.Header.Get("Authorization")))
 if len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare(provided[:],s.projectionToken[:])!=1||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""{s.fail(w,401,CodeUnauthorized,"projection service credential required");return}
 q:=r.URL.Query()
 if r.URL.Path=="/v1/projection/checkpoint"&&len(q)==0{
  cp,e:=s.projectionSource.Checkpoint(r.Context());if e!=nil{s.fail(w,503,CodeUnavailable,"canonical Media history unavailable");return};s.write(w,200,cp);return
 }
 if r.URL.Path!="/v1/projection/blocks"||len(q)!=4{s.fail(w,400,CodeInvalidRequest,"invalid projection query");return}
 for _,k:=range []string{"start","limit","snapshot_height","snapshot_hash"}{if len(q[k])!=1{s.fail(w,400,CodeInvalidRequest,"invalid projection query");return}}
 start,e1:=strconv.ParseUint(q.Get("start"),10,63);limit,e2:=strconv.ParseUint(q.Get("limit"),10,8);height,e3:=strconv.ParseUint(q.Get("snapshot_height"),10,63)
 hash:=q.Get("snapshot_hash")
 if e1!=nil||e2!=nil||e3!=nil||limit<1||limit>32||!projectionHash.MatchString(hash)||strings.TrimSpace(hash)!=hash{s.fail(w,400,CodeInvalidRequest,"invalid projection query");return}
 batch,e:=s.projectionSource.Batch(r.Context(),start,limit,height,hash)
 if e!=nil{s.fail(w,409,CodeConflict,"canonical projection snapshot unavailable");return}
 encoded,e:=s.encodeEnvelope(batch);if e!=nil||len(encoded)>MaxResponseBytes-1{s.fail(w,503,CodeUnavailable,"projection response exceeds bound");return}
 s.writeRaw(w,200,encoded)
}


// JournalProjectionHandler provides only the two private read-only history
// routes, for an owner deployment that mounts them separately from its
// existing Media API. No stub Backend and no additional service authority.
func JournalProjectionHandler(indexer ProjectionIndexer,journal *MediaHistoryJournal,token string)(http.Handler,error){
 s:=&Server{Now:time.Now}
 if err:=s.ConfigureJournalProjection(indexer,journal,token);err!=nil{return nil,err}
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /v1/projection/checkpoint",s.handleProjection)
 mux.HandleFunc("GET /v1/projection/blocks",s.handleProjection)
 return s.common(mux),nil
}
