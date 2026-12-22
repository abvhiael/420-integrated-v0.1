package smokesignals
import("context";"database/sql")
type SocialMember struct{
 Handle string `json:"handle"`
 DisplayName string `json:"displayName"`
 Public bool `json:"public"`
 Following bool `json:"following"`
 Requested bool `json:"requested"`
 Muted bool `json:"muted"`
}
type Engagement struct{
 Likes int64 `json:"likes"`
 Reposts int64 `json:"reposts"`
 Quotes int64 `json:"quotes"`
 Replies int64 `json:"replies"`
 Liked bool `json:"liked"`
 Reposted bool `json:"reposted"`
 Bookmarked bool `json:"bookmarked"`
 Pinned bool `json:"pinned"`
}
type socialQuery interface{QueryRowContext(context.Context,string,...any)*sql.Row;QueryContext(context.Context,string,...any)(*sql.Rows,error)}
func engagementFor(ctx context.Context,db socialQuery,viewer,id string)(Engagement,error){
 var out Engagement
 e:=db.QueryRowContext(ctx,`SELECT
 (SELECT count(*) FROM smoke_signals.engagement e JOIN smoke_signals.profiles a ON a.subject=e.actor WHERE e.publication_id=p.id AND e.kind='like' AND a.status='active' AND NOT smoke_signals.is_blocked(e.actor,$2) AND smoke_signals.can_view_published(p.id,e.actor)),
 (SELECT count(*) FROM smoke_signals.engagement e JOIN smoke_signals.profiles a ON a.subject=e.actor WHERE e.publication_id=p.id AND e.kind='repost' AND a.status='active' AND NOT smoke_signals.is_blocked(e.actor,$2) AND smoke_signals.can_view_published(p.id,e.actor)),
 (SELECT count(*) FROM smoke_signals.publications q WHERE q.quote_id=p.id AND smoke_signals.can_view_published(q.id,$2)),
 (SELECT count(*) FROM smoke_signals.publications q WHERE q.parent_id=p.id AND smoke_signals.can_view_published(q.id,$2)),
 EXISTS(SELECT 1 FROM smoke_signals.engagement WHERE publication_id=p.id AND actor=$2 AND kind='like'),
 EXISTS(SELECT 1 FROM smoke_signals.engagement WHERE publication_id=p.id AND actor=$2 AND kind='repost'),
 EXISTS(SELECT 1 FROM smoke_signals.engagement WHERE publication_id=p.id AND actor=$2 AND kind='bookmark'),
 EXISTS(SELECT 1 FROM smoke_signals.engagement WHERE publication_id=p.id AND actor=$2 AND kind='pin')
 FROM smoke_signals.publications p WHERE p.id=$1 AND smoke_signals.can_view_published(p.id,$2)`,id,viewer).Scan(&out.Likes,&out.Reposts,&out.Quotes,&out.Replies,&out.Liked,&out.Reposted,&out.Bookmarked,&out.Pinned)
 return out,e
}
func(h *Handler) socialMember(ctx context.Context,viewer,handle string)(SocialMember,error){
 var m SocialMember;if !handleRE.MatchString(handle){return m,sql.ErrNoRows}
 // Exact handle lookup discloses only minimal identity for private requests.
 e:=h.db.QueryRowContext(ctx,`SELECT p.handle,p.display_name,p.public,
 EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f WHERE f.author=p.subject AND f.follower=$1),
 EXISTS(SELECT 1 FROM smoke_signals.follow_requests f WHERE f.author=p.subject AND f.follower=$1),
 EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=$1 AND m.target=p.subject)
 FROM smoke_signals.profiles p WHERE p.handle=$2 AND p.status='active' AND NOT smoke_signals.is_blocked(p.subject,$1)
 AND (p.public OR EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=$1 AND status='active'))`,viewer,handle).Scan(&m.Handle,&m.DisplayName,&m.Public,&m.Following,&m.Requested,&m.Muted)
 return m,e
}
func(h *Handler) socialMembers(ctx context.Context,viewer,scope,handle string,limit,offset int)([]SocialMember,error){
 var query string;target:=viewer
 if handle!=""{
 if !handleRE.MatchString(handle){return nil,sql.ErrNoRows}
 e:=h.db.QueryRowContext(ctx,"SELECT subject FROM smoke_signals.profiles WHERE handle=$1 AND smoke_signals.can_view_profile(subject,$2)",handle,viewer).Scan(&target);if e!=nil{return nil,e}
 }
 switch scope{
 case "followers":query="SELECT p.handle,p.display_name,p.public FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles p ON p.subject=f.follower WHERE f.author=$1"
 case "following":query="SELECT p.handle,p.display_name,p.public FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles p ON p.subject=f.author WHERE f.follower=$1"
 case "requests":query="SELECT p.handle,p.display_name,p.public FROM smoke_signals.follow_requests f JOIN smoke_signals.profiles p ON p.subject=f.follower WHERE f.author=$1"
 case "requested":query="SELECT p.handle,p.display_name,p.public FROM smoke_signals.follow_requests f JOIN smoke_signals.profiles p ON p.subject=f.author WHERE f.follower=$1"
 case "blocks":query="SELECT p.handle,p.display_name,p.public FROM smoke_signals.blocks f JOIN smoke_signals.profiles p ON p.subject=f.target WHERE f.actor=$1"
 case "mutes":query="SELECT p.handle,p.display_name,p.public FROM smoke_signals.mutes f JOIN smoke_signals.profiles p ON p.subject=f.target WHERE f.actor=$1"
 default:return nil,ErrSignalInput
 }
 query+=" AND p.status='active' AND ($1=$2 OR smoke_signals.can_view_profile($1,$2))"
 if scope=="blocks"{query+=" AND $1=$2"}else{query+=" AND NOT smoke_signals.is_blocked(p.subject,$2) AND NOT smoke_signals.is_blocked(p.subject,$1) AND ($1=$2 OR smoke_signals.can_view_profile(p.subject,$2))"}
 query+=" ORDER BY p.handle LIMIT $3 OFFSET $4"
 rows,e:=h.db.QueryContext(ctx,query,target,viewer,limit,offset);if e!=nil{return nil,e};defer rows.Close()
 result:=[]SocialMember{};for rows.Next(){var m SocialMember;if e=rows.Scan(&m.Handle,&m.DisplayName,&m.Public);e!=nil{return nil,e};result=append(result,m)};return result,rows.Err()
}
type SocialTerm struct{Kind string `json:"kind"`;Term string `json:"term"`}
func(h *Handler) socialTerms(ctx context.Context,viewer string,limit,offset int)([]SocialTerm,error){
 rows,e:=h.db.QueryContext(ctx,"SELECT kind,term FROM smoke_signals.muted_terms WHERE actor=$1 ORDER BY kind,term LIMIT $2 OFFSET $3",viewer,limit,offset);if e!=nil{return nil,e};defer rows.Close()
 out:=[]SocialTerm{};for rows.Next(){var v SocialTerm;if e=rows.Scan(&v.Kind,&v.Term);e!=nil{return nil,e};out=append(out,v)};return out,rows.Err()
}
type Repost struct{Handle string `json:"handle"`;DisplayName string `json:"displayName"`;Signal Signal `json:"signal"`}
type extraScanner struct{scanner;extra1,extra2 *string}
func(s extraScanner)Scan(args ...any)error{return s.scanner.Scan(append(args,s.extra1,s.extra2)...)}
func(h *Handler) reposts(ctx context.Context,viewer,handle string,limit,offset int)([]Repost,error){
 rows,e:=h.db.QueryContext(ctx,"SELECT "+signalColumns+",r.handle,r.display_name"+signalFrom+` JOIN smoke_signals.engagement x ON x.publication_id=p.id AND x.kind='repost' JOIN smoke_signals.profiles r ON r.subject=x.actor
 WHERE r.handle=$2 AND smoke_signals.can_view_profile(r.subject,$1) AND smoke_signals.can_view_published(p.id,$1) AND smoke_signals.can_view_published(p.id,r.subject)
 AND NOT smoke_signals.signal_muted(p.id,$1) AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes m WHERE m.actor=$1 AND m.target=r.subject)
 ORDER BY x.created_at DESC,p.id LIMIT $3 OFFSET $4`,viewer,handle,limit,offset)
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]Repost{};for rows.Next(){var v Repost;s,e:=readSignal(extraScanner{rows,&v.Handle,&v.DisplayName},viewer);if e!=nil{return nil,e};v.Signal=s.Signal;out=append(out,v)};return out,rows.Err()
}
func(h *Handler) socialSignals(ctx context.Context,viewer,scope,handle string,limit,offset int)([]Signal,error){
 query:="SELECT "+signalColumns+signalFrom;var rows *sql.Rows;var e error
 switch scope{
 case "bookmarks":rows,e=h.db.QueryContext(ctx,query+" JOIN smoke_signals.engagement x ON x.publication_id=p.id AND x.actor=$1 AND x.kind='bookmark' WHERE smoke_signals.can_view_published(p.id,$1) ORDER BY x.created_at DESC,p.id LIMIT $2 OFFSET $3",viewer,limit,offset)
 case "pinned":rows,e=h.db.QueryContext(ctx,query+" JOIN smoke_signals.engagement x ON x.publication_id=p.id AND x.actor=p.author AND x.kind='pin' WHERE a.handle=$2 AND smoke_signals.can_view_published(p.id,$1) AND NOT smoke_signals.signal_muted(p.id,$1) LIMIT $3 OFFSET $4",viewer,handle,limit,offset)
 default:return nil,ErrSignalInput
 }
 if e!=nil{return nil,e};defer rows.Close();out:=[]Signal{};for rows.Next(){s,e:=readSignal(rows,viewer);if e!=nil{return nil,e};out=append(out,s.Signal)};return out,rows.Err()
}
