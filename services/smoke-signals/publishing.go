package smokesignals

import (
 "context"
 "crypto/rand"
 "database/sql"
 _ "embed"
 "encoding/hex"
 "errors"
 "fmt"
 "net/url"
 "regexp"
 "strings"
 "time"
 "unicode"
 "unicode/utf8"

 "github.com/lib/pq"
)

//go:embed publishing.sql
var publishingSchema string

const MaxSignalCharacters=420
const MaxThreadParts=12
var uuidRE=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var (
 ErrSignalInput=errors.New("invalid publication command")
 ErrSignalConflict=errors.New("duplicate, stale or conflicting publication command")
 ErrSignalForbidden=errors.New("publication not authorized")
)
type SignalCommand struct {
 CommandID string `json:"commandId"`
 Action string `json:"action"`
 ID string `json:"id,omitempty"`
 Revision int64 `json:"revision,omitempty"`
 Parts []string `json:"parts,omitempty"`
 Audience string `json:"audience,omitempty"`
 ParentID string `json:"parentId,omitempty"`
 ParentPart int `json:"parentPart,omitempty"`
 QuoteID string `json:"quoteId,omitempty"`
 ScheduledAt *time.Time `json:"scheduledAt,omitempty"`
}
type SignalPart struct {
 ID string `json:"id"`
 Number int `json:"number"`
 Text string `json:"text"`
 URL string `json:"url"`
 Hashtags []string `json:"hashtags"`
 Mentions []string `json:"mentions"`
 URLs []string `json:"urls"`
}
type Signal struct {
 ID string `json:"id"`
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 ParentID string `json:"parentId,omitempty"`
 ParentPart int `json:"parentPart,omitempty"`
 QuoteID string `json:"quoteId,omitempty"`
 Audience string `json:"audience"`
 State string `json:"state"`
 Revision int64 `json:"revision"`
 Parts []SignalPart `json:"parts"`
 CreatedAt time.Time `json:"createdAt"`
 UpdatedAt time.Time `json:"updatedAt"`
 ScheduledAt *time.Time `json:"scheduledAt,omitempty"`
 PublishedAt *time.Time `json:"publishedAt,omitempty"`
 URL string `json:"url"`
 Mine bool `json:"mine"`
 Sponsored bool `json:"sponsored"`
 HasRich bool `json:"hasRich"`
 ContentWarning string `json:"contentWarning,omitempty"`
}
type SignalVersion struct {
 Revision int64 `json:"revision"`
 Parts []string `json:"parts"`
 Audience string `json:"audience"`
 State string `json:"state"`
 RecordedAt time.Time `json:"recordedAt"`
}
type signalRow struct {
 Signal
 author string
 depth int
 raw []string
}
const signalColumns="p.id::text,p.author,a.handle,a.display_name,COALESCE(p.parent_id::text,''),COALESCE(p.parent_part,0),COALESCE(p.quote_id::text,''),p.depth,p.parts,p.audience,p.state,p.revision,p.created_at,p.updated_at,p.scheduled_at,p.published_at,EXISTS(SELECT 1 FROM smoke_signals.sponsored_publications sp WHERE sp.publication_id=p.id), (EXISTS(SELECT 1 FROM smoke_signals.rich_content rc WHERE rc.publication_id=p.id) OR EXISTS(SELECT 1 FROM smoke_signals.rich_uploads ru WHERE ru.publication_id=p.id AND ru.content IS NOT NULL)),concat_ws(' · ',NULLIF(smoke_signals.safety_warning(p.id),''),NULLIF((SELECT warning FROM smoke_signals.rich_content rc WHERE rc.publication_id=p.id),''))"
const signalFrom=" FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author "
func readSignal(row scanner, viewer string)(signalRow,error){
 var s signalRow
 e:=row.Scan(&s.ID,&s.author,&s.Handle,&s.DisplayName,&s.ParentID,&s.ParentPart,&s.QuoteID,&s.depth,pq.Array(&s.raw),&s.Audience,&s.State,&s.Revision,&s.CreatedAt,&s.UpdatedAt,&s.ScheduledAt,&s.PublishedAt,&s.Sponsored,&s.HasRich,&s.ContentWarning)
 if e!=nil{return s,e}
 s.Mine=s.author==viewer
 s.URL="signals.html#/signal/"+s.ID
 s.Parts=make([]SignalPart,0,len(s.raw))
 if s.State!="deleted"{for i,v:=range s.raw{n:=i+1;tags,mentions,urls:=signalTokens(v);s.Parts=append(s.Parts,SignalPart{ID:fmt.Sprintf("%s-p%d",s.ID,n),Number:n,Text:v,URL:fmt.Sprintf("%s/%d",s.URL,n),Hashtags:tags,Mentions:mentions,URLs:urls})}}
 return s,nil
}
func newSignalID()(string,error){
 var b [16]byte
 if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128
 v:=hex.EncodeToString(b[:]);return v[:8]+"-"+v[8:12]+"-"+v[12:16]+"-"+v[16:20]+"-"+v[20:],nil
}
var tokenRE=regexp.MustCompile(`https?://[^\s<>"']+|#[\p{L}\p{M}\p{N}_]+|@[A-Za-z0-9_]+`)
func signalTokens(body string)(tags,mentions,urls []string){
 tags=[]string{};mentions=[]string{};urls=[]string{}
 seen:=map[string]bool{}
 for _,v:=range tokenRE.FindAllStringIndex(body,-1){
  token:=body[v[0]:v[1]]
  if strings.HasPrefix(token,"http"){
   token=strings.TrimRight(token,".,;:!?)]}")
   u,e:=url.Parse(token);if e!=nil||u.Hostname()==""||u.User!=nil||u.Opaque!=""||(u.Scheme!="https"&&u.Scheme!="http")||strings.Contains(token,"\\"){continue}
   if !seen["u:"+token]{urls=append(urls,token);seen["u:"+token]=true};continue
  }
  if v[0]>0{previous,_:=utf8.DecodeLastRuneInString(body[:v[0]]);if unicode.IsLetter(previous)||unicode.IsNumber(previous)||previous=='_'||previous=='@'||previous=='#'{continue}}
  token=strings.ToLower(token[1:])
  if strings.HasPrefix(body[v[0]:],"#"){if utf8.RuneCountInString(token)<=100&&!seen["t:"+token]{tags=append(tags,token);seen["t:"+token]=true}}
  if strings.HasPrefix(body[v[0]:],"@")&&handleRE.MatchString(token)&&!seen["m:"+token]{mentions=append(mentions,token);seen["m:"+token]=true}
 }
 return
}
func audienceOK(s string)bool{return s=="public"||s=="followers"||s=="private"}
func validParts(parts []string,empty bool)bool{
 if len(parts)<1||len(parts)>MaxThreadParts{return false}
 for _,s:=range parts{
  if !utf8.ValidString(s)||utf8.RuneCountInString(s)>MaxSignalCharacters||(!empty&&strings.TrimSpace(s)==""){return false}
  for _,r:=range s{
   // Permit Unicode text, emoji joiners, line breaks and tabs; reject NUL,
   // other control characters and explicit bidi overrides/isolate controls.
   if unicode.IsControl(r)&&r!='\n'&&r!='\t'||r>=0x202a&&r<=0x202e||r>=0x2066&&r<=0x2069{return false}
  }
 }
 return true
}
func validateCommand(c SignalCommand)error{
 if !uuidRE.MatchString(c.CommandID){return ErrSignalInput}
 if c.Action=="create"{
  if c.QuoteID!=""&&(!uuidRE.MatchString(c.QuoteID)||c.ParentID!=""){return ErrSignalInput}
  if c.ID!=""||c.Revision!=0||c.ScheduledAt!=nil||!audienceOK(c.Audience)||!validParts(c.Parts,true){return ErrSignalInput}
  if c.ParentID==""&&c.ParentPart!=0||c.ParentID!=""&&(!uuidRE.MatchString(c.ParentID)||c.ParentPart<1||c.ParentPart>MaxThreadParts){return ErrSignalInput}
  return nil
 }
 if !uuidRE.MatchString(c.ID)||c.Revision<1||c.ParentID!=""||c.ParentPart!=0||c.QuoteID!=""{return ErrSignalInput}
 switch c.Action{
 case "edit":
  if !audienceOK(c.Audience)||!validParts(c.Parts,true)||c.ScheduledAt!=nil{return ErrSignalInput}
 case "schedule":
  if c.ScheduledAt==nil||len(c.Parts)!=0||c.Audience!=""{return ErrSignalInput}
 case "publish","unschedule","delete":
  if c.ScheduledAt!=nil||len(c.Parts)!=0||c.Audience!=""{return ErrSignalInput}
 default:return ErrSignalInput
 }
 return nil
}
func lockAuthor(ctx context.Context,tx *sql.Tx,author string)(string,error){
 // Serialize commands and profile lifecycle; do not hold a publication lock
 // while waiting for the profile row. Scheduler uses the same lock order.
 var status string
 e:=tx.QueryRowContext(ctx,"SELECT CASE WHEN status='active' AND smoke_signals.safety_restricted(subject) THEN 'restricted' ELSE status END FROM smoke_signals.profiles WHERE subject=$1 FOR SHARE",author).Scan(&status)
 if errors.Is(e,sql.ErrNoRows){return "",ErrSignalForbidden};if e!=nil{return "",e}
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(hashtextextended($1,420004))",author);e!=nil{return "",e}
 return status,nil
}
func parentVisible(ctx context.Context,tx *sql.Tx,id string,part int,author string)(int,error){
 if id==""{return 0,nil}
 var depth,n int;var visible bool
 e:=tx.QueryRowContext(ctx,"SELECT (SELECT max(level) FROM smoke_signals.signal_lineage(id)),cardinality(parts),smoke_signals.can_view_published(id,$2) FROM smoke_signals.publications WHERE id=$1",id,author).Scan(&depth,&n,&visible)
 if errors.Is(e,sql.ErrNoRows){return 0,ErrSignalForbidden};if e!=nil{return 0,e}
 if !visible||part<1||part>n||depth>=32{return 0,ErrSignalForbidden}
 var replyDepth int;if e=tx.QueryRowContext(ctx,"SELECT depth FROM smoke_signals.publications WHERE id=$1",id).Scan(&replyDepth);e!=nil{return 0,e};return replyDepth+1,nil
}
func quoteVisible(ctx context.Context,tx *sql.Tx,id,author string)error{if id==""{return nil};_,e:=parentVisible(ctx,tx,id,1,author);return e}
func snapshot(ctx context.Context,tx *sql.Tx,id,kind string)error{
 // Serialize event allocation through commit. A downstream sequence cursor
 // cannot advance past an uncommitted lower event from another transaction.
 if _,e:=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420004004)");e!=nil{return e}
 if _,e:=tx.ExecContext(ctx,`INSERT INTO smoke_signals.publication_versions(publication_id,revision,parts,audience,state)
 SELECT id,revision,CASE WHEN state='deleted' THEN NULL ELSE parts END,audience,state FROM smoke_signals.publications WHERE id=$1`,id);e!=nil{return e}
 _,e:=tx.ExecContext(ctx,`WITH event AS (
 INSERT INTO smoke_signals.publication_events(publication_id,revision,kind)
 SELECT id,revision,$2 FROM smoke_signals.publications WHERE id=$1 RETURNING sequence,publication_id
 )
 INSERT INTO smoke_signals.publication_outbox(sequence)
 SELECT e.sequence FROM event e JOIN smoke_signals.publications p ON p.id=e.publication_id WHERE p.published_at IS NOT NULL`,id,kind)
 if e!=nil{return e};if kind=="published"{return enqueuePublicationNotices(ctx,tx,id)};return nil
}
func (h *Handler) ApplySignal(ctx context.Context,author string,c SignalCommand)(Signal,error){
 return applySignal(ctx,h.db,author,c)
}
func applySignal(ctx context.Context,db *sql.DB,author string,c SignalCommand)(Signal,error){
 if !subjectRE.MatchString(author){return Signal{},ErrSignalForbidden}
 if e:=validateCommand(c);e!=nil{return Signal{},e}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return Signal{},e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return Signal{},e}
 status,e:=lockAuthor(ctx,tx,author);if e!=nil{return Signal{},e};if status!="active"&&!(status=="restricted"&&c.Action=="delete"){return Signal{},ErrSignalForbidden}
 var seen bool
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.publication_commands WHERE author=$1 AND command_id=$2)",author,c.CommandID).Scan(&seen);e!=nil{return Signal{},e}
 if seen{return Signal{},ErrSignalConflict}
 id:=c.ID;kind:=""
 if c.Action=="create"{
  var recent int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.publications WHERE author=$1 AND created_at>clock_timestamp()-interval '1 minute'",author).Scan(&recent);e!=nil{return Signal{},e};if recent>=20{return Signal{},ErrSignalForbidden}
  depth,e:=parentVisible(ctx,tx,c.ParentID,c.ParentPart,author);if e!=nil{return Signal{},e}
  if e=quoteVisible(ctx,tx,c.QuoteID,author);e!=nil{return Signal{},e}
  id,e=newSignalID();if e!=nil{return Signal{},e}
  var parent any;var part any;var quote any;if c.QuoteID!=""{quote=c.QuoteID}
  if c.ParentID!=""{parent=c.ParentID;part=c.ParentPart}
  if _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.publications(id,author,parent_id,parent_part,depth,parts,audience,state,revision,quote_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,'draft',1,$8)`,id,author,parent,part,depth,pq.Array(c.Parts),c.Audience,quote);e!=nil{return Signal{},e}
  kind="draft_created"
 }else{
  s,e:=readSignal(tx.QueryRowContext(ctx,"SELECT "+signalColumns+signalFrom+" WHERE p.id=$1 AND p.author=$2 FOR UPDATE OF p",id,author),author)
  if errors.Is(e,sql.ErrNoRows){return Signal{},ErrSignalForbidden};if e!=nil{return Signal{},e}
  if s.Revision!=c.Revision||s.State=="deleted"{return Signal{},ErrSignalConflict}
  switch c.Action{
  case "edit":
   if s.State=="published"&&len(c.Parts)!=len(s.raw){return Signal{},ErrSignalInput}
   if s.State=="published"||s.State=="scheduled"{ok,e:=richReadyToPublish(ctx,tx,id,c.Parts);if e!=nil{return Signal{},e};if !ok{return Signal{},ErrSignalInput}}
   if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publications SET parts=$2,audience=$3,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id,pq.Array(c.Parts),c.Audience);e!=nil{return Signal{},e}
   kind="edited"
  case "publish","schedule":
   if s.State!="draft"{return Signal{},ErrSignalConflict}
   ready,e:=richReadyToPublish(ctx,tx,id,s.raw);if e!=nil{return Signal{},e};if !ready{return Signal{},ErrSignalConflict}
   if _,e=parentVisible(ctx,tx,s.ParentID,s.ParentPart,author);e!=nil{return Signal{},e};if e=quoteVisible(ctx,tx,s.QuoteID,author);e!=nil{return Signal{},e}
   if c.Action=="schedule"{
    var valid bool
    if e=tx.QueryRowContext(ctx,"SELECT $1::timestamptz>clock_timestamp() AND $1::timestamptz<=clock_timestamp()+interval '365 days'",c.ScheduledAt).Scan(&valid);e!=nil{return Signal{},e};if !valid{return Signal{},ErrSignalInput}
    _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publications SET state='scheduled',scheduled_at=$2,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id,c.ScheduledAt);kind="scheduled"
   }else{
    _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publications SET state='published',published_at=clock_timestamp(),revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);kind="published"
   }
   if e!=nil{return Signal{},e}
  case "unschedule":
   if s.State!="scheduled"{return Signal{},ErrSignalConflict}
   if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publications SET state='draft',scheduled_at=NULL,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{return Signal{},e};kind="unscheduled"
  case "delete":
   if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publications SET state='deleted',parts=ARRAY['']::text[],scheduled_at=NULL,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{return Signal{},e}
   if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publication_versions SET parts=NULL WHERE publication_id=$1 AND parts IS NOT NULL",id);e!=nil{return Signal{},e};kind="deleted"
  }
 }
 if e=snapshot(ctx,tx,id,kind);e!=nil{return Signal{},e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.publication_commands(author,command_id,publication_id) VALUES($1,$2,$3)",author,c.CommandID,id);e!=nil{return Signal{},e}
 s,e:=readSignal(tx.QueryRowContext(ctx,"SELECT "+signalColumns+signalFrom+" WHERE p.id=$1",id),author);if e!=nil{return Signal{},e}
 if e=tx.Commit();e!=nil{return Signal{},e};return s.Signal,nil
}
func (h *Handler) Signal(ctx context.Context,viewer,id string)(Signal,error){
 if !uuidRE.MatchString(id){return Signal{},sql.ErrNoRows}
 s,e:=readSignal(h.db.QueryRowContext(ctx,"SELECT "+signalColumns+signalFrom+" WHERE p.id=$1 AND smoke_signals.can_read_signal(p.id,$2)",id,viewer),viewer)
 return s.Signal,e
}
func (h *Handler) listSignals(ctx context.Context,viewer,scope,parent string,limit int,offset int)([]Signal,error){
 if limit<1||limit>50||offset<0||offset>10000{return nil,ErrSignalInput}
 query:="SELECT "+signalColumns+signalFrom
 var rows *sql.Rows;var e error
 switch scope{
 case "mine":
  if viewer==""{return nil,ErrSignalForbidden}
  rows,e=h.db.QueryContext(ctx,query+" WHERE p.author=$1 AND a.status='active' AND p.state<>'deleted' ORDER BY p.updated_at DESC,p.id LIMIT $2 OFFSET $3",viewer,limit,offset)
 case "public":
  rows,e=h.db.QueryContext(ctx,query+" WHERE p.state='published' AND p.parent_id IS NULL AND smoke_signals.feed_visible(p.id,$1) ORDER BY p.published_at DESC,p.id LIMIT $2 OFFSET $3",viewer,limit,offset)
 case "replies":
  if !uuidRE.MatchString(parent){return nil,sql.ErrNoRows}
  rows,e=h.db.QueryContext(ctx,query+" WHERE p.parent_id=$2 AND p.state='published' AND smoke_signals.can_view_published(p.id,$1) AND NOT smoke_signals.signal_muted(p.id,$1) ORDER BY p.published_at,p.id LIMIT $3 OFFSET $4",viewer,parent,limit,offset)
 default:return nil,ErrSignalInput
 }
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]Signal{}
 for rows.Next(){s,e:=readSignal(rows,viewer);if e!=nil{return nil,e};out=append(out,s.Signal)}
 return out,rows.Err()
}
func(h *Handler) signalHistory(ctx context.Context,author,id string,limit,offset int)([]SignalVersion,error){
 if !uuidRE.MatchString(id){return nil,sql.ErrNoRows}
 if author==""{return nil,ErrSignalForbidden}
 rows,e:=h.db.QueryContext(ctx,`SELECT v.revision,v.parts,v.audience,v.state,v.recorded_at FROM smoke_signals.publication_versions v
 JOIN smoke_signals.publications p ON p.id=v.publication_id JOIN smoke_signals.profiles a ON a.subject=p.author
 WHERE p.id=$1 AND p.author=$2 AND a.status='active' AND p.state<>'deleted' ORDER BY v.revision DESC LIMIT $3 OFFSET $4`,id,author,limit,offset)
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]SignalVersion{}
 for rows.Next(){var v SignalVersion;if e=rows.Scan(&v.Revision,pq.Array(&v.Parts),&v.Audience,&v.State,&v.RecordedAt);e!=nil{return nil,e};out=append(out,v)}
 if e=rows.Err();e!=nil{return nil,e};if len(out)==0&&offset==0{return nil,sql.ErrNoRows};return out,nil
}
// RunScheduled is safe across concurrent workers, duplicate wakes and restarts.
// All timestamps are DB-owned; due publications are revalidated under lock.
func RunScheduled(ctx context.Context,db *sql.DB,limit int)(int,error){
 if limit<1||limit>100{return 0,ErrSignalInput}
 rows,e:=db.QueryContext(ctx,"SELECT id::text,author FROM smoke_signals.publications WHERE state='scheduled' AND scheduled_at<=clock_timestamp() ORDER BY scheduled_at,id LIMIT $1",limit)
 if e!=nil{return 0,e}
 type item struct{id,author string};var due []item
 for rows.Next(){var v item;if e=rows.Scan(&v.id,&v.author);e!=nil{rows.Close();return 0,e};due=append(due,v)}
 e=rows.Err();rows.Close();if e!=nil{return 0,e}
 n:=0
 for _,v:=range due{changed,e:=publishDue(ctx,db,v.id,v.author);if e!=nil{return n,e};if changed{n++}}
 return n,nil
}
func publishDue(ctx context.Context,db *sql.DB,id,author string)(bool,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return false,e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return false,e}
 status,e:=lockAuthor(ctx,tx,author);if e!=nil{return false,e}
 s,e:=readSignal(tx.QueryRowContext(ctx,"SELECT "+signalColumns+signalFrom+" WHERE p.id=$1 AND p.author=$2 AND p.state='scheduled' AND p.scheduled_at<=clock_timestamp() FOR UPDATE OF p",id,author),author)
 if errors.Is(e,sql.ErrNoRows){return false,nil};if e!=nil{return false,e}
 _,e=parentVisible(ctx,tx,s.ParentID,s.ParentPart,author);if e==nil{e=quoteVisible(ctx,tx,s.QuoteID,author)}
 ready,re:=richReadyToPublish(ctx,tx,id,s.raw);if re!=nil{return false,re}
 blocked:=status!="active"||errors.Is(e,ErrSignalForbidden)||!ready
 if e!=nil&&!errors.Is(e,ErrSignalForbidden){return false,e}
 kind:="published";q:="UPDATE smoke_signals.publications SET state='published',scheduled_at=NULL,published_at=clock_timestamp(),revision=revision+1,updated_at=clock_timestamp() WHERE id=$1"
 if blocked{kind="schedule_blocked";q="UPDATE smoke_signals.publications SET state='draft',scheduled_at=NULL,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1"}
 if _,e=tx.ExecContext(ctx,q,id);e!=nil{return false,e}
 if e=snapshot(ctx,tx,id,kind);e!=nil{return false,e}
 if e=tx.Commit();e!=nil{return false,e};return true,nil
}

// DownstreamEvent is an internal, metadata-only journal record. Callers must
// resolve current visibility with the authoritative read path before projecting.
type DownstreamEvent struct{
 Sequence int64 `json:"sequence"`
 PublicationID string `json:"publicationId"`
 Revision int64 `json:"revision"`
 Kind string `json:"kind"`
 OccurredAt time.Time `json:"occurredAt"`
}
func ReadDownstreamEvents(ctx context.Context,db *sql.DB,after int64,limit int)([]DownstreamEvent,error){
 if after<0||limit<1||limit>100{return nil,ErrSignalInput}
 rows,e:=db.QueryContext(ctx,`SELECT e.sequence,e.publication_id::text,e.revision,e.kind,e.occurred_at FROM smoke_signals.publication_outbox o JOIN smoke_signals.publication_events e ON e.sequence=o.sequence WHERE o.sequence>$1 ORDER BY o.sequence LIMIT $2`,after,limit)
 if e!=nil{return nil,e};defer rows.Close()
 result:=[]DownstreamEvent{};for rows.Next(){var v DownstreamEvent;if e=rows.Scan(&v.Sequence,&v.PublicationID,&v.Revision,&v.Kind,&v.OccurredAt);e!=nil{return nil,e};result=append(result,v)}
 return result,rows.Err()
}
