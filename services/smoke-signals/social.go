package smokesignals
import ("context";"database/sql";_ "embed";"errors";"strings";"unicode";"unicode/utf8")
//go:embed social.sql
var socialSchema string
type SocialCommand struct{
 CommandID string `json:"commandId"`
 Action string `json:"action"`
 Handle string `json:"handle,omitempty"`
 SignalID string `json:"signalId,omitempty"`
 Term string `json:"term,omitempty"`
}
func socialLock(ctx context.Context,tx *sql.Tx)error{_,e:=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420005005)");return e}
func normalizeTerm(s,kind string)(string,bool){
 s=strings.ToLower(strings.TrimSpace(s));if kind=="hashtag"{s=strings.TrimPrefix(s,"#")}
 if !utf8.ValidString(s)||!cleanText(s,100,false)||s==""{return "",false}
 if kind=="hashtag"{for _,r:=range s{if !(unicode.IsLetter(r)||unicode.IsNumber(r)||unicode.IsMark(r)||r=='_'){return "",false}}}
 return s,true
}
func socialKind(c SocialCommand)(string,error){
 if !uuidRE.MatchString(c.CommandID){return "",ErrSignalInput}
 switch c.Action{
 case "follow","unfollow","accept","reject","block","unblock","mute","unmute":
 if !handleRE.MatchString(c.Handle)||c.SignalID!=""||c.Term!=""{return "",ErrSignalInput};return "relationship",nil
 case "like","unlike","repost","unrepost","bookmark","unbookmark","pin","unpin":
 if !uuidRE.MatchString(c.SignalID)||c.Handle!=""||c.Term!=""{return "",ErrSignalInput};return "engagement",nil
 case "mute_keyword","unmute_keyword","mute_hashtag","unmute_hashtag":
 if c.Handle!=""||c.SignalID!=""{return "",ErrSignalInput};return "term",nil
 };return "",ErrSignalInput
}
// Preserve the ability to protect oneself and withdraw engagement during restrictions.
func defensiveSocialAction(action string)bool{
 switch action{case "block","mute","mute_keyword","mute_hashtag","unfollow","reject","unlike","unrepost","unbookmark","unpin":return true};return false
}
func applySocial(ctx context.Context,db *sql.DB,actor string,c SocialCommand)error{
 if !subjectRE.MatchString(actor){return ErrSignalForbidden}
 kind,e:=socialKind(c);if e!=nil{return e}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e}
 status,e:=lockAuthor(ctx,tx,actor);if e!=nil{return e};if status!="active"{if status!="restricted"||!defensiveSocialAction(c.Action){return ErrSignalForbidden}}
 var inserted string
 e=tx.QueryRowContext(ctx,"INSERT INTO smoke_signals.social_commands(actor,command_id) VALUES($1,$2) ON CONFLICT DO NOTHING RETURNING command_id::text",actor,c.CommandID).Scan(&inserted)
 if errors.Is(e,sql.ErrNoRows){return ErrSignalConflict};if e!=nil{return e}
 exec:=func(q string,args ...any)error{_,err:=tx.ExecContext(ctx,q,args...);return err}
 switch kind{
 case "relationship":
 var target string;var public bool
 e=tx.QueryRowContext(ctx,"SELECT subject,public FROM smoke_signals.profiles WHERE handle=$1 AND status='active' FOR SHARE",c.Handle).Scan(&target,&public)
 if errors.Is(e,sql.ErrNoRows){return ErrSignalForbidden};if e!=nil{return e};if target==actor{return ErrSignalInput}
 var blocked bool;if e=tx.QueryRowContext(ctx,"SELECT smoke_signals.is_blocked($1,$2)",actor,target).Scan(&blocked);e!=nil{return e}
 switch c.Action{
 case "follow":
 if blocked{return ErrSignalForbidden}
 if public{e=exec("INSERT INTO smoke_signals.accepted_followers(author,follower) VALUES($1,$2) ON CONFLICT DO NOTHING",target,actor);if e==nil{e=exec("DELETE FROM smoke_signals.follow_requests WHERE author=$1 AND follower=$2",target,actor)}}else{e=exec("INSERT INTO smoke_signals.follow_requests(author,follower) SELECT $1,$2 WHERE NOT EXISTS(SELECT 1 FROM smoke_signals.accepted_followers WHERE author=$1 AND follower=$2) ON CONFLICT DO NOTHING",target,actor)}
 case "unfollow":
 e=exec("DELETE FROM smoke_signals.accepted_followers WHERE author=$1 AND follower=$2",target,actor);if e==nil{e=exec("DELETE FROM smoke_signals.follow_requests WHERE author=$1 AND follower=$2",target,actor)}
 case "accept","reject":
 if blocked{return ErrSignalForbidden}
 if c.Action=="accept"{e=exec("WITH req AS (DELETE FROM smoke_signals.follow_requests WHERE author=$1 AND follower=$2 RETURNING author,follower) INSERT INTO smoke_signals.accepted_followers(author,follower) SELECT author,follower FROM req ON CONFLICT DO NOTHING",actor,target)}else{e=exec("DELETE FROM smoke_signals.follow_requests WHERE author=$1 AND follower=$2",actor,target)}
 case "block":
 e=exec("INSERT INTO smoke_signals.blocks(actor,target) VALUES($1,$2) ON CONFLICT DO NOTHING",actor,target)
 if e==nil{e=exec("DELETE FROM smoke_signals.accepted_followers WHERE (author=$1 AND follower=$2) OR (author=$2 AND follower=$1)",actor,target)}
 if e==nil{e=exec("DELETE FROM smoke_signals.follow_requests WHERE (author=$1 AND follower=$2) OR (author=$2 AND follower=$1)",actor,target)}
 if e==nil{e=exec("DELETE FROM smoke_signals.engagement x USING smoke_signals.publications p WHERE x.publication_id=p.id AND ((x.actor=$1 AND p.author=$2) OR (x.actor=$2 AND p.author=$1))",actor,target)}
 case "unblock":e=exec("DELETE FROM smoke_signals.blocks WHERE actor=$1 AND target=$2",actor,target)
 case "mute":if blocked{return ErrSignalForbidden};e=exec("INSERT INTO smoke_signals.mutes(actor,target) VALUES($1,$2) ON CONFLICT DO NOTHING",actor,target)
 case "unmute":e=exec("DELETE FROM smoke_signals.mutes WHERE actor=$1 AND target=$2",actor,target)
 }
 case "engagement":
 remove:=strings.HasPrefix(c.Action,"un");k:=c.Action;if remove{k=strings.TrimPrefix(k,"un")}
 if remove{e=exec("DELETE FROM smoke_signals.engagement WHERE actor=$1 AND publication_id=$2 AND kind=$3",actor,c.SignalID,k);break}
 var visible bool;var author,audience string
 e=tx.QueryRowContext(ctx,"SELECT smoke_signals.can_view_published(id,$2),author,audience FROM smoke_signals.publications WHERE id=$1",c.SignalID,actor).Scan(&visible,&author,&audience)
 if errors.Is(e,sql.ErrNoRows){return ErrSignalForbidden};if e!=nil{return e}
 var recent int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.social_commands WHERE actor=$1 AND recorded_at>clock_timestamp()-interval '1 minute'",actor).Scan(&recent);e!=nil{return e};if recent>60{return ErrSignalForbidden}
 if !visible||k=="pin"&&author!=actor||k=="repost"&&audience=="private"{return ErrSignalForbidden}
 if k=="pin"{if e=exec("DELETE FROM smoke_signals.engagement WHERE actor=$1 AND kind='pin' AND publication_id<>$2",actor,c.SignalID);e!=nil{return e}}
 e=exec("INSERT INTO smoke_signals.engagement(actor,publication_id,kind) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",actor,c.SignalID,k)
 case "term":
 k:="keyword";if strings.HasSuffix(c.Action,"hashtag"){k="hashtag"};term,ok:=normalizeTerm(c.Term,k);if !ok{return ErrSignalInput}
 if strings.HasPrefix(c.Action,"un"){e=exec("DELETE FROM smoke_signals.muted_terms WHERE actor=$1 AND kind=$2 AND term=$3",actor,k,term)}else{e=exec("INSERT INTO smoke_signals.muted_terms(actor,kind,term) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",actor,k,term)}
 }
 if e!=nil{return e};return tx.Commit()
}
func CanDeliverSocial(ctx context.Context,db *sql.DB,id,actor,recipient string)(bool,error){
 if !uuidRE.MatchString(id)||!subjectRE.MatchString(actor)||!subjectRE.MatchString(recipient){return false,ErrSignalInput}
 var ok bool;e:=db.QueryRowContext(ctx,"SELECT smoke_signals.can_deliver_social($1,$2,$3)",id,actor,recipient).Scan(&ok);return ok,e
}
