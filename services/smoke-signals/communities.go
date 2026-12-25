package smokesignals

import (
 "context"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 _ "embed"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
)

//go:embed communities.sql
var communitySchema string

type CommunitySource struct { Endpoint, Origin, Credential string }
type CommunityPreview struct { App, ID, Kind, Title, Summary, Path string; Public, Shareable bool; Link string `json:"link,omitempty"` }
var communityID=regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,79}$`)
var communityPath=regexp.MustCompile(`^/(#/?[A-Za-z0-9_-]+(/[A-Za-z0-9_-]+)*|[A-Za-z0-9_-]+(/[A-Za-z0-9_-]+)*)$`)
var communityKinds=map[string]string{"bong-goggles":"achievement","doobtube":"video","reefer-review":"publication","events":"event","announcements":"announcement","shutterbud":"photograph"}

func communityHTTPS(raw string,origin bool)bool{
 u,e:=url.Parse(raw);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.RawQuery==""&&u.Fragment==""&&u.RawPath==""&&(!origin||u.Path=="")&&!strings.HasSuffix(raw,"/")
}
// Operator supplies approved public projection endpoints and app origins.
// No source URL, headers, identity token or arbitrary link comes from a user.
func(h *Handler) ConfigureCommunitySources(s map[string]CommunitySource)error{return h.ConfigureCommunitySourcesWithRoots(s,nil)}
// Private service CA roots may be explicitly provided by trusted composition;
// default configuration uses system trust. TLS verification is never disabled.
func(h *Handler) ConfigureCommunitySourcesWithRoots(s map[string]CommunitySource,roots *x509.CertPool)error{
 copyMap:=map[string]CommunitySource{}
 for app,c:=range s{if communityKinds[app]==""||!communityHTTPS(c.Endpoint,false)||!communityHTTPS(c.Origin,true)||app=="shutterbud"&&(!regexp.MustCompile("^[A-Za-z0-9_-]{43,128}$").MatchString(c.Credential)||c.Origin!="https://shutterbud.420integrated.org")||app!="shutterbud"&&c.Credential!=""{return ErrInvalid};copyMap[app]=c}
 var transport http.RoundTripper
 if roots!=nil{t:=http.DefaultTransport.(*http.Transport).Clone();t.TLSClientConfig=&tls.Config{RootCAs:roots.Clone(),MinVersion:tls.VersionTLS12};transport=t}
 h.communitySources=copyMap;h.communityClient=&http.Client{Transport:transport,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}};return nil
}
func(h *Handler) communityPreview(ctx context.Context,app,id string)(CommunityPreview,error){
 var v CommunityPreview;c,ok:=h.communitySources[app];if !ok||h.communityClient==nil||!communityID.MatchString(id){return v,ErrSignalForbidden}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,c.Endpoint+"/"+id,nil);if e!=nil{return v,e};req.Header.Set("Accept","application/json");if c.Credential!=""{req.Header.Set("Authorization","Bearer "+c.Credential)}
 resp,e:=h.communityClient.Do(req);if e!=nil{return v,e};defer resp.Body.Close()
 if resp.StatusCode!=200||!strings.HasPrefix(resp.Header.Get("Content-Type"),"application/json"){return v,ErrSignalForbidden}
 raw,e:=io.ReadAll(io.LimitReader(resp.Body,8193));if e!=nil||len(raw)>8192{return v,ErrSignalForbidden}
 d:=json.NewDecoder(strings.NewReader(string(raw)));d.DisallowUnknownFields()
 if d.Decode(&v)!=nil||d.Decode(new(any))!=io.EOF||v.App!=app||v.ID!=id||v.Kind!=communityKinds[app]||!v.Public||!v.Shareable||v.Link!=""||!(communityPath.MatchString(v.Path)||app=="shutterbud"&&regexp.MustCompile("^/account#post=[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$").MatchString(v.Path))||!studioText(v.Title,120,false)||!cleanText(v.Summary,500,true){return CommunityPreview{},ErrSignalForbidden}
 // SPA routes are bound to the same opaque record, not a source-supplied redirect.
 if app=="shutterbud"&&!strings.HasPrefix(v.Path,"/account#post="){return CommunityPreview{},ErrSignalForbidden};if app=="doobtube"&&v.Path!="/#/watch/"+id||app=="reefer-review"&&v.Path!="/#article/"+id{return CommunityPreview{},ErrSignalForbidden}
 v.Link=c.Origin+v.Path;return v,nil
}
type CommunityView struct { ID,Name,Rules,Visibility,Role,State string }
type CommunityEntry struct { ID,Kind,Body,Author,Parent string; Pinned bool; CreatedAt time.Time; Preview *CommunityPreview `json:"preview,omitempty"` }
type CommunityCommand struct { Action,Community,Name,Rules,Visibility,Target,Role,Entry,Body,App,Source,Parent string }
func(h *Handler) serveCommunities(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return}
 ctx,cancel:=context.WithTimeout(r.Context(),12*time.Second);defer cancel()
 subject,e:=h.viewer(r);if e!=nil{deny(w,503);return}
 if subject!=""&&activeNoticeSubject(ctx,h.db,subject)!=nil{deny(w,403);return}
 if r.Method=="GET"&&path=="communities"{v,e:=h.communityList(ctx,subject);if e!=nil{deny(w,503);return};reply(w,200,v);return}
 if r.Method=="GET"&&strings.HasPrefix(path,"communities/"){id:=strings.TrimPrefix(path,"communities/");if strings.HasSuffix(id,"/members"){id=strings.TrimSuffix(id,"/members");if !uuidRE.MatchString(id){deny(w,404);return};v,e:=h.communityMembers(ctx,subject,id);if e!=nil{signalError(w,e);return};reply(w,200,v);return};if !uuidRE.MatchString(id){deny(w,404);return};v,e:=h.communityFeed(ctx,subject,id);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method!="POST"||path!="communities"{deny(w,405);return}
 if subject==""||r.Header.Get("Origin")!=Origin{deny(w,401);return}
 var in CommunityCommand;if !strict(r,&in){deny(w,400);return}
 v,e:=h.applyCommunity(ctx,subject,in);if e!=nil{signalError(w,e);return};reply(w,200,map[string]string{"id":v})
}
const communityVisible=`o.status='active' AND smoke_signals.safety_visible('community',c.id::text,'') AND smoke_signals.safety_visible('account',c.owner,'') AND NOT smoke_signals.is_blocked(c.owner,$1) AND COALESCE(m.state,'')<>'banned' AND (c.visibility='public' OR m.state='active')`
func(h *Handler) communityList(ctx context.Context,subject string)([]CommunityView,error){
 rows,e:=h.db.QueryContext(ctx,`SELECT c.id::text,c.name,CASE WHEN (`+communityVisible+`) THEN c.rules ELSE '' END,c.visibility,COALESCE(m.role,''),COALESCE(m.state,'') FROM smoke_signals.communities c JOIN smoke_signals.profiles o ON o.subject=c.owner LEFT JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$1 WHERE (`+communityVisible+`) OR (m.state='invited' AND o.status='active' AND smoke_signals.safety_visible('community',c.id::text,'') AND smoke_signals.safety_visible('account',c.owner,'') AND NOT smoke_signals.is_blocked(c.owner,$1)) ORDER BY c.created_at DESC,c.id LIMIT 100`,subject);if e!=nil{return nil,e};defer rows.Close()
 out:=[]CommunityView{};for rows.Next(){var v CommunityView;if e=rows.Scan(&v.ID,&v.Name,&v.Rules,&v.Visibility,&v.Role,&v.State);e!=nil{return nil,e};out=append(out,v)};return out,rows.Err()
}
type CommunityMember struct { Handle, Role, State string }
func(h *Handler) communityMembers(ctx context.Context,subject,id string)([]CommunityMember,error){
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return nil,e};defer tx.Rollback()
 var allowed bool;e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM smoke_signals.communities c JOIN smoke_signals.profiles o ON o.subject=c.owner JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$1 JOIN smoke_signals.profiles a ON a.subject=m.subject WHERE c.id=$2 AND o.status='active' AND smoke_signals.safety_visible('community',c.id::text,$1) AND smoke_signals.safety_visible('account',c.owner,$1) AND a.status='active' AND m.state='active' AND m.role IN ('owner','moderator') AND NOT smoke_signals.is_blocked(c.owner,$1))`,subject,id).Scan(&allowed);if e!=nil{return nil,e};if !allowed{return nil,ErrSignalForbidden}
 rows,e:=tx.QueryContext(ctx,`SELECT a.handle,m.role,m.state FROM smoke_signals.community_members m JOIN smoke_signals.profiles a ON a.subject=m.subject WHERE m.community=$1 AND a.status='active' AND NOT smoke_signals.is_blocked(a.subject,$2) ORDER BY a.handle LIMIT 100`,id,subject);if e!=nil{return nil,e};defer rows.Close()
 out:=[]CommunityMember{};for rows.Next(){var v CommunityMember;if e=rows.Scan(&v.Handle,&v.Role,&v.State);e!=nil{return nil,e};out=append(out,v)};if e=rows.Err();e!=nil{return nil,e};rows.Close();return out,tx.Commit()
}
func(h *Handler) communityFeed(ctx context.Context,subject,id string)([]CommunityEntry,error){
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return nil,e};defer tx.Rollback()
 var allowed bool;e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM smoke_signals.communities c JOIN smoke_signals.profiles o ON o.subject=c.owner LEFT JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$1 WHERE c.id=$2 AND `+communityVisible+`)`,subject,id).Scan(&allowed);if e!=nil{return nil,e};if !allowed{return nil,ErrSignalForbidden}
 rows,e:=tx.QueryContext(ctx,`SELECT p.id::text,p.kind,p.body,a.handle,COALESCE(p.parent::text,''),p.pinned,p.created_at,p.source_app,p.source_id,COALESCE(q.source_app,''),COALESCE(q.source_id,'') FROM smoke_signals.community_entries p JOIN smoke_signals.profiles a ON a.subject=p.author LEFT JOIN smoke_signals.community_entries q ON q.id=p.parent LEFT JOIN smoke_signals.profiles qa ON qa.subject=q.author WHERE p.community=$1 AND NOT p.hidden AND smoke_signals.safety_visible('entry',p.id::text,$2) AND smoke_signals.safety_visible('account',p.author,$2) AND a.status='active' AND NOT smoke_signals.is_blocked(a.subject,$2) AND NOT EXISTS(SELECT 1 FROM smoke_signals.mutes WHERE actor=$2 AND target=a.subject) AND (p.parent IS NULL OR (q.community=p.community AND NOT q.hidden AND smoke_signals.safety_visible('entry',q.id::text,$2) AND smoke_signals.safety_visible('account',q.author,$2) AND qa.status='active' AND NOT smoke_signals.is_blocked(qa.subject,$2))) ORDER BY p.pinned DESC,p.created_at DESC,p.id LIMIT 50`,id,subject);if e!=nil{return nil,e}
 type item struct{v CommunityEntry;app,source,pa,ps string};items:=[]item{}
 for rows.Next(){var x item;if e=rows.Scan(&x.v.ID,&x.v.Kind,&x.v.Body,&x.v.Author,&x.v.Parent,&x.v.Pinned,&x.v.CreatedAt,&x.app,&x.source,&x.pa,&x.ps);e!=nil{rows.Close();return nil,e};items=append(items,x)};e=rows.Err();rows.Close();if e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e}
 out:=[]CommunityEntry{};cache:=map[string]*CommunityPreview{};verify:=func(app,id string)*CommunityPreview{key:=app+"/"+id;if v,ok:=cache[key];ok{return v};if len(cache)>=10{return nil};v,e:=h.communityPreview(ctx,app,id);if e!=nil{cache[key]=nil;return nil};cache[key]=&v;return &v}
 for _,x:=range items{if x.pa!=""&&verify(x.pa,x.ps)==nil{continue};if x.app!=""{x.v.Preview=verify(x.app,x.source);if x.v.Preview==nil{continue}};out=append(out,x.v)}
 // Recheck community access after remote requests: revocation fails closed.
 e=h.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM smoke_signals.communities c JOIN smoke_signals.profiles o ON o.subject=c.owner LEFT JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$1 WHERE c.id=$2 AND `+communityVisible+`)`,subject,id).Scan(&allowed);if e!=nil{return nil,e};if !allowed{return nil,ErrSignalForbidden};return out,nil
}
func(h *Handler) applyCommunity(ctx context.Context,subject string,in CommunityCommand)(string,error){
 if !subjectRE.MatchString(subject){return "",ErrSignalForbidden}
 // All shared metadata is verified before entering a transaction. Only the
 // pointer is retained; external public status is checked again on every read.
 if in.Action=="share"||in.Action=="event"{if in.Action=="event"&&in.App!="events"{return "",ErrSignalInput};if _,e:=h.communityPreview(ctx,in.App,in.Source);e!=nil{return "",ErrSignalForbidden}}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return "",e}
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420013013)");e!=nil{return "",e}
 var active bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=$1 AND status='active' AND NOT smoke_signals.safety_restricted(subject))",subject).Scan(&active);e!=nil{return "",e};if !active{return "",ErrSignalForbidden}
 exec:=func(q string,args ...any)error{res,e:=tx.ExecContext(ctx,q,args...);if e!=nil{return e};n,e:=res.RowsAffected();if e!=nil{return e};if n!=1{return ErrSignalForbidden};return nil}
 id:=in.Community
 if in.Action=="create"{
  if !studioText(in.Name,80,false)||!cleanText(in.Rules,2000,true)||(in.Visibility!="public"&&in.Visibility!="restricted"){return "",ErrSignalInput}
  id,e=newSignalID();if e!=nil{return "",e};if e=exec("INSERT INTO smoke_signals.communities(id,owner,name,rules,visibility) VALUES($1,$2,$3,$4,$5)",id,subject,in.Name,in.Rules,in.Visibility);e!=nil{return "",e}
  if e=exec("INSERT INTO smoke_signals.community_members(community,subject,role,state) VALUES($1,$2,'owner','active')",id,subject);e!=nil{return "",e};return id,tx.Commit()
 }
 if !uuidRE.MatchString(id){return "",ErrSignalInput}
 var owner,visibility,role,state string
 e=tx.QueryRowContext(ctx,`SELECT c.owner,c.visibility,COALESCE(m.role,''),COALESCE(m.state,'') FROM smoke_signals.communities c JOIN smoke_signals.profiles o ON o.subject=c.owner LEFT JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$2 WHERE c.id=$1 AND o.status='active' AND smoke_signals.safety_visible('community',c.id::text,'') AND smoke_signals.safety_visible('account',c.owner,'') AND NOT smoke_signals.is_blocked(c.owner,$2)`,id,subject).Scan(&owner,&visibility,&role,&state);if errors.Is(e,sql.ErrNoRows){return "",ErrSignalForbidden};if e!=nil{return "",e}
 member:=state=="active";moderator:=member&&(role=="owner"||role=="moderator");isOwner:=member&&role=="owner"&&owner==subject
 switch in.Action{
 case "join","accept":
  if (in.Action=="join"&&(visibility!="public"||state=="banned"||state=="active"))||(in.Action=="accept"&&state!="invited"){return "",ErrSignalForbidden}
  e=exec(`INSERT INTO smoke_signals.community_members(community,subject,role,state) VALUES($1,$2,'member','active') ON CONFLICT(community,subject) DO UPDATE SET state='active',role='member' WHERE smoke_signals.community_members.state IN ('invited','left')`,id,subject)
 case "leave","decline":
  if role=="owner"||(in.Action=="leave"&&!member)||(in.Action=="decline"&&state!="invited"){return "",ErrSignalForbidden}
  e=exec("UPDATE smoke_signals.community_members SET state='left',role='member' WHERE community=$1 AND subject=$2",id,subject)
 case "invite","ban","unban","role":
  if !moderator||!handleRE.MatchString(in.Target){return "",ErrSignalForbidden}
  var target string;e=tx.QueryRowContext(ctx,"SELECT subject FROM smoke_signals.profiles WHERE handle=$1 AND status='active' AND NOT smoke_signals.is_blocked(subject,$2) AND NOT smoke_signals.is_blocked(subject,$3)",in.Target,subject,owner).Scan(&target);if e!=nil||target==owner||target==subject{return "",ErrSignalForbidden}
  switch in.Action{
  case "invite":e=exec(`INSERT INTO smoke_signals.community_members(community,subject,role,state) VALUES($1,$2,'member','invited') ON CONFLICT(community,subject) DO UPDATE SET state='invited',role='member' WHERE smoke_signals.community_members.state='left'`,id,target)
  case "ban":e=exec(`INSERT INTO smoke_signals.community_members(community,subject,role,state) VALUES($1,$2,'member','banned') ON CONFLICT(community,subject) DO UPDATE SET state='banned',role='member' WHERE smoke_signals.community_members.role='member' OR $3`,id,target,isOwner)
  case "unban":e=exec("UPDATE smoke_signals.community_members SET state='left' WHERE community=$1 AND subject=$2 AND state='banned'",id,target)
  case "role":if !isOwner||(in.Role!="member"&&in.Role!="moderator"){return "",ErrSignalForbidden};e=exec("UPDATE smoke_signals.community_members SET role=$3 WHERE community=$1 AND subject=$2 AND state='active' AND role<>'owner'",id,target,in.Role)
  }
 case "rules":
  if !isOwner||!cleanText(in.Rules,2000,true){return "",ErrSignalForbidden};e=exec("UPDATE smoke_signals.communities SET rules=$2 WHERE id=$1",id,in.Rules)
 case "post","announcement","share","event","reply":
  if !member||in.Action=="announcement"&&!moderator||!cleanText(in.Body,2000,true){return "",ErrSignalForbidden}
  if in.Action!="share"&&in.Action!="event"&&!studioText(in.Body,2000,true){return "",ErrSignalInput}
  var parent any;app,source:="","";if in.Action=="share"||in.Action=="event"{app,source=in.App,in.Source}
  if in.Action=="reply"{if !uuidRE.MatchString(in.Parent){return "",ErrSignalInput};var parentSource string;e=tx.QueryRowContext(ctx,`SELECT p.source_id FROM smoke_signals.community_entries p JOIN smoke_signals.profiles a ON a.subject=p.author WHERE p.id=$1 AND p.community=$2 AND p.kind='event' AND NOT p.hidden AND smoke_signals.safety_visible('entry',p.id::text,$3) AND smoke_signals.safety_visible('account',p.author,$3) AND a.status='active' AND NOT smoke_signals.is_blocked(p.author,$3)`,in.Parent,id,subject).Scan(&parentSource);if e!=nil{return "",ErrSignalForbidden};if _,e=h.communityPreview(ctx,"events",parentSource);e!=nil{return "",ErrSignalForbidden};parent=in.Parent}
  entry,err:=newSignalID();if err!=nil{return "",err};e=exec("INSERT INTO smoke_signals.community_entries(id,community,author,kind,body,source_app,source_id,parent) VALUES($1,$2,$3,$4,$5,$6,$7,$8)",entry,id,subject,in.Action,in.Body,app,source,parent);id=entry
 case "pin","unpin","hide":
  if !uuidRE.MatchString(in.Entry)||(!moderator&&in.Action!="hide"){return "",ErrSignalForbidden}
  if in.Action=="hide"{e=exec("UPDATE smoke_signals.community_entries SET hidden=true,pinned=false,body='' WHERE id=$1 AND community=$2 AND NOT hidden AND ($3 OR author=$4)",in.Entry,id,moderator,subject)}else{e=exec("UPDATE smoke_signals.community_entries SET pinned=$3 WHERE id=$1 AND community=$2 AND NOT hidden",in.Entry,id,in.Action=="pin")}
 default:return "",ErrSignalInput
 }
 if e!=nil{return "",e};return id,tx.Commit()
}
func CommunitiesReady(ctx context.Context,db *sql.DB)error{
 cols:=map[string]map[string]bool{"communities":{"id":false,"owner":false,"name":true,"rules":true,"visibility":false,"created_at":false},"community_members":{"community":false,"subject":false,"role":true,"state":true},"community_entries":{"id":false,"community":false,"author":false,"kind":false,"body":true,"source_app":false,"source_id":false,"parent":false,"pinned":true,"hidden":true,"created_at":false}}
 for table,columns:=range cols{t:="smoke_signals."+table;var read,insert,del,trunc bool;if e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')",t).Scan(&read,&insert,&del,&trunc);e!=nil{return e};if !read||!insert||del||trunc{return ErrInvalid};for col,want:=range columns{var got bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')",t,col).Scan(&got);e!=nil{return e};if got!=want{return ErrInvalid}}};return nil
}
