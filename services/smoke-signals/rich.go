package smokesignals
import("context";"database/sql";_ "embed";"errors";"strings";"time";"github.com/lib/pq")
//go:embed rich.sql
var richSchema string
type RichInput struct{
 Revision int64 `json:"revision"`
 Title string `json:"title"`
 Article string `json:"article"`
 Warning string `json:"warning"`
 PollOptions []string `json:"pollOptions"`
 PollSeconds int `json:"pollSeconds"`
}
type Attachment struct{
 ID string `json:"id"`
 MIME string `json:"mime"`
 Alt string `json:"alt"`
 Size int `json:"size"`
 Offset int `json:"offset"`
 Ready bool `json:"ready"`
 SHA256 string `json:"sha256,omitempty"`
}
type RichView struct{
 Title string `json:"title"`
 Article string `json:"article"`
 Warning string `json:"warning"`
 PollOptions []string `json:"pollOptions"`
 PollSeconds int `json:"pollSeconds"`
 PollCounts []int64 `json:"pollCounts"`
 MyVote *int `json:"myVote,omitempty"`
 PollOpen bool `json:"pollOpen"`
 Attachments []Attachment `json:"attachments"`
}
func validRich(c RichInput)bool{
 if c.Revision<1||!cleanText(c.Title,160,false)||!cleanText(c.Article,30000,true)||!cleanText(c.Warning,200,false){return false}
 if (strings.TrimSpace(c.Title)=="")!=(strings.TrimSpace(c.Article)==""){return false}
 if len(c.PollOptions)==0{return c.PollSeconds==0}
 if len(c.PollOptions)<2||len(c.PollOptions)>4||c.PollSeconds<60||c.PollSeconds>604800{return false}
 seen:=map[string]bool{};for _,v:=range c.PollOptions{k:=strings.ToLower(strings.TrimSpace(v));if k==""||seen[k]||!cleanText(v,120,false){return false};seen[k]=true};return true
}
func draftLock(ctx context.Context,tx *sql.Tx,actor,id string)(int64,error){
 if !subjectRE.MatchString(actor)||!uuidRE.MatchString(id){return 0,ErrSignalForbidden}
 status,e:=lockAuthor(ctx,tx,actor);if e!=nil{return 0,e};if status!="active"{return 0,ErrSignalForbidden}
 var rev int64;e=tx.QueryRowContext(ctx,"SELECT revision FROM smoke_signals.publications WHERE id=$1 AND author=$2 AND state='draft' FOR UPDATE",id,actor).Scan(&rev)
 if errors.Is(e,sql.ErrNoRows){return 0,ErrSignalForbidden};return rev,e
}
func(h *Handler) setRich(ctx context.Context,actor,id string,c RichInput)error{
 if !validRich(c){return ErrSignalInput}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 rev,e:=draftLock(ctx,tx,actor,id);if e!=nil{return e};if rev!=c.Revision{return ErrSignalConflict}
 opts:=c.PollOptions;if opts==nil{opts=[]string{}}
 _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.rich_content(publication_id,title,article,warning,poll_options,poll_seconds) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(publication_id) DO UPDATE SET title=EXCLUDED.title,article=EXCLUDED.article,warning=EXCLUDED.warning,poll_options=EXCLUDED.poll_options,poll_seconds=EXCLUDED.poll_seconds`,id,c.Title,c.Article,c.Warning,pq.Array(opts),c.PollSeconds);if e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.publications SET revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{return e}
 if e=snapshot(ctx,tx,id,"edited");e!=nil{return e};return tx.Commit()
}
// All projections share the same current authorization predicate. Draft
// uploads are owner only; published media requires live ancestry visibility.
const richVisible="(smoke_signals.can_view_published(p.id,$2) OR (p.state IN ('draft','scheduled') AND p.author=$2 AND smoke_signals.can_read_signal(p.id,$2)))"
func(h *Handler) richView(ctx context.Context,viewer,id string)(RichView,error){
 out:=RichView{PollOptions:[]string{},PollCounts:[]int64{},Attachments:[]Attachment{}}
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return out,e};defer tx.Rollback()
 var published *time.Time
 e=tx.QueryRowContext(ctx,`SELECT COALESCE(c.title,''),COALESCE(c.article,''),COALESCE(c.warning,''),COALESCE(c.poll_options,'{}'),COALESCE(c.poll_seconds,0),p.published_at,
 COALESCE(cardinality(c.poll_options)>=2 AND p.state='published' AND clock_timestamp()<p.published_at+make_interval(secs=>c.poll_seconds),false)
 FROM smoke_signals.publications p LEFT JOIN smoke_signals.rich_content c ON c.publication_id=p.id WHERE p.id=$1 AND `+richVisible,id,viewer).Scan(&out.Title,&out.Article,&out.Warning,pq.Array(&out.PollOptions),&out.PollSeconds,&published,&out.PollOpen);if e!=nil{return out,e}
 rows,e:=tx.QueryContext(ctx,"SELECT u.id::text,CASE WHEN content IS NOT NULL AND mime IN ('image/jpeg','image/png') THEN 'image/png' WHEN content IS NOT NULL AND mime='video/mp4' AND substring(content from 1 for 4)=decode('1a45dfa3','hex') THEN 'video/webm' ELSE mime END,alt,expected_size,CASE WHEN content IS NULL THEN octet_length(received) ELSE expected_size END,content IS NOT NULL,CASE WHEN content IS NULL THEN expected_sha ELSE COALESCE(content_sha,'') END FROM smoke_signals.rich_uploads u JOIN smoke_signals.publications p ON p.id=u.publication_id WHERE p.id=$1 AND (u.content IS NOT NULL OR p.author=$2 AND p.state='draft') ORDER BY u.created_at,u.id",id,viewer);if e!=nil{return out,e}
 for rows.Next(){var a Attachment;if e=rows.Scan(&a.ID,&a.MIME,&a.Alt,&a.Size,&a.Offset,&a.Ready,&a.SHA256);e!=nil{rows.Close();return out,e};out.Attachments=append(out.Attachments,a)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 out.PollCounts=make([]int64,len(out.PollOptions));if published!=nil&&len(out.PollOptions)>0{
 rows,e=tx.QueryContext(ctx,"SELECT v.choice,count(*) FROM smoke_signals.poll_votes v JOIN smoke_signals.profiles a ON a.subject=v.voter AND a.status='active' WHERE v.publication_id=$1 AND smoke_signals.can_view_published(v.publication_id,v.voter) GROUP BY v.choice",id);if e!=nil{return out,e}
 for rows.Next(){var n int;var count int64;if e=rows.Scan(&n,&count);e!=nil{rows.Close();return out,e};if n>=0&&n<len(out.PollCounts){out.PollCounts[n]=count}};e=rows.Err();rows.Close();if e!=nil{return out,e}
 var choice int;e=tx.QueryRowContext(ctx,"SELECT choice FROM smoke_signals.poll_votes WHERE publication_id=$1 AND voter=$2",id,viewer).Scan(&choice);if e==nil{out.MyVote=&choice}else if !errors.Is(e,sql.ErrNoRows){return out,e}
 }
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
func(h *Handler) vote(ctx context.Context,viewer,id string,choice int)error{
 if !subjectRE.MatchString(viewer)||choice<0||choice>3{return ErrSignalInput}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e}
 status,e:=lockAuthor(ctx,tx,viewer);if e!=nil{return e};if status!="active"{return ErrSignalForbidden}
 var n int;e=tx.QueryRowContext(ctx,`SELECT cardinality(c.poll_options) FROM smoke_signals.rich_content c JOIN smoke_signals.publications p ON p.id=c.publication_id
 WHERE p.id=$1 AND smoke_signals.can_view_published(p.id,$2) AND clock_timestamp()<p.published_at+make_interval(secs=>c.poll_seconds) FOR SHARE OF p`,id,viewer).Scan(&n)
 if errors.Is(e,sql.ErrNoRows){return ErrSignalForbidden};if e!=nil{return e};if choice>=n{return ErrSignalInput}
 res,e:=tx.ExecContext(ctx,"INSERT INTO smoke_signals.poll_votes(publication_id,voter,choice) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",id,viewer,choice);if e!=nil{return e};count,e:=res.RowsAffected();if e!=nil{return e};if count!=1{return ErrSignalConflict};return tx.Commit()
}
func richReadyToPublish(ctx context.Context,tx *sql.Tx,id string,parts []string)(bool,error){
 if !validParts(parts,true){return false,nil}
 textOK:=validParts(parts,false)
 if !textOK&&len(parts)!=1{return false,nil}
 var ok bool
 e:=tx.QueryRowContext(ctx,`SELECT NOT EXISTS(SELECT 1 FROM smoke_signals.rich_uploads WHERE publication_id=$1 AND content IS NULL)
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.canonical_media j JOIN smoke_signals.rich_uploads u ON u.id=j.upload_id WHERE u.publication_id=$1 AND (j.stage<>'READY' OR j.withdrawn))
 AND ($2 OR EXISTS(SELECT 1 FROM smoke_signals.rich_uploads WHERE publication_id=$1 AND content IS NOT NULL)
 OR EXISTS(SELECT 1 FROM smoke_signals.rich_content WHERE publication_id=$1 AND (length(btrim(article))>0 OR cardinality(poll_options)>=2)))`,id,textOK).Scan(&ok)
 return ok,e
}
func PurgeRichUploads(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"DELETE FROM smoke_signals.rich_uploads WHERE content IS NULL AND created_at<clock_timestamp()-interval '24 hours'");return e
}
func RichReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"rich_content","rich_uploads","poll_votes"}{
 var read,insert,del,update,trunc bool
 e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_any_column_privilege(current_user,$1,'UPDATE'),has_table_privilege(current_user,$1,'TRUNCATE')","smoke_signals."+table).Scan(&read,&insert,&del,&update,&trunc);if e!=nil{return e};if !read||!insert||!del||trunc||update!=(table!="poll_votes"){return ErrSignalForbidden}
 }
 for _,entry:=range []struct{table string;allowed,denied []string}{
 {"rich_content",[]string{"title","article","warning","poll_options","poll_seconds"},[]string{"publication_id"}},
 {"rich_uploads",[]string{"received","content","thumbnail","content_sha","thumbnail_sha"},[]string{"id","publication_id","mime","expected_size","expected_sha","alt","created_at"}},
 }{for _,group:=range []struct{cols []string;want bool}{{entry.allowed,true},{entry.denied,false}}{for _,col:=range group.cols{var ok bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","smoke_signals."+entry.table,col).Scan(&ok);e!=nil{return e};if ok!=group.want{return ErrSignalForbidden}}}}
 return canonicalMediaReady(ctx,db)
}
