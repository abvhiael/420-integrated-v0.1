package social
import (
 "context"
 "net/http"
 "time"
 "github.com/420integrated/420-integrated/internal/ecosystemshare"
)
var achievementLabels=map[string]string{"first-crown":"First Crown","double-trouble":"Double Trouble","triple-threat":"Triple Threat","royal-court":"Royal Court","clean-sweep":"Clean Sweep","against-odds":"Against the Odds","wrong-game":"Wrong Game","champion":"Champion"}
func(h *Handler) EnableEcosystemShares(ctx context.Context)error{
 if h.Sessions==nil||h.SignOn==nil{return ErrUnavailable}
 var ok bool
 e:=h.Store.DB.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'bg_account_social.ecosystem_shares','SELECT') AND has_table_privilege(current_user,'bg_account_social.ecosystem_shares','INSERT') AND has_column_privilege(current_user,'bg_account_social.ecosystem_shares','revoked','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.ecosystem_shares','subject','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.ecosystem_shares','id','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.ecosystem_shares','session_digest','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.ecosystem_shares','achievement','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.ecosystem_shares','expires_at','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.ecosystem_shares','DELETE') AND NOT has_table_privilege(current_user,'bg_account_social.ecosystem_shares','TRUNCATE')`).Scan(&ok)
 if e!=nil||!ok{return ErrUnavailable};h.EcosystemSharesEnabled=true;return nil
}
func(h *Handler) earnedAchievement(ctx context.Context,subject,achievement string)bool{
 if achievementLabels[achievement]==""||h.Sessions==nil{return false}
 v,e:=h.Sessions.CheckersPersonalHistory(ctx,subject);if e!=nil{return false}
 for _,id:=range v.Achievements{if id==achievement{return true}};return false
}
func(h *Handler) achievementShareCommand(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 if !h.EcosystemSharesEnabled{deny(w,404);return}
 if r.Method=="GET"{
  rows,e:=h.Store.DB.QueryContext(ctx,"SELECT id::text,achievement,expires_at FROM bg_account_social.ecosystem_shares WHERE subject=$1 AND NOT revoked AND expires_at>clock_timestamp() ORDER BY expires_at DESC,id LIMIT 100",viewer);if e!=nil{deny(w,503);return};defer rows.Close()
  type item struct{ID,Achievement string; ExpiresAt time.Time};items:=[]item{}
  for rows.Next(){var v item;if e=rows.Scan(&v.ID,&v.Achievement,&v.ExpiresAt);e!=nil{deny(w,503);return};items=append(items,v)}
  if rows.Err()!=nil{deny(w,503);return};writeJSON(w,200,map[string]any{"shares":items});return
 }
 if r.Method!="POST"{deny(w,405);return}
 var in struct{Action,Achievement,ID string}
 if strictJSON(r,&in)!=nil{deny(w,400);return}
 switch in.Action{
 case "create":
  if in.ID!=""||!h.earnedAchievement(ctx,viewer,in.Achievement){deny(w,403);return}
  raw,e:=decodeToken(getCookie(r,sessionCookieName));if e!=nil{deny(w,401);return};digest:=digestValue(raw);id,e:=newID();if e!=nil{deny(w,503);return}
  res,e:=h.Store.DB.ExecContext(ctx,`INSERT INTO bg_account_social.ecosystem_shares(id,subject,session_digest,achievement,expires_at) SELECT $1,subject,cookie_digest,$4,LEAST(expires_at,clock_timestamp()+interval '24 hours') FROM bg_account_social.sessions WHERE cookie_digest=$2 AND subject=$3 AND expires_at>clock_timestamp()`,id,digest[:],viewer,in.Achievement)
  if e!=nil{deny(w,503);return};n,e:=res.RowsAffected();if e!=nil||n!=1{deny(w,403);return};writeJSON(w,201,map[string]string{"id":id});return
 case "revoke":
  if !uuid.MatchString(in.ID)||in.Achievement!=""{deny(w,400);return}
  res,e:=h.Store.DB.ExecContext(ctx,"UPDATE bg_account_social.ecosystem_shares SET revoked=true WHERE id=$1 AND subject=$2",in.ID,viewer);if e!=nil{deny(w,503);return};n,e:=res.RowsAffected();if e!=nil||n!=1{deny(w,404);return};writeJSON(w,200,map[string]bool{"revoked":true})
 default:deny(w,400)
 }
}
func(h *Handler) publicAchievementShare(w http.ResponseWriter,r *http.Request){
 id:=ecosystemshare.ReadID(r,"/v1/ecosystem-shares/")
 if !h.EcosystemSharesEnabled||!uuid.MatchString(id){deny(w,404);return}
 ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel()
 if !h.rate(ctx,"ecosystem-share",r.RemoteAddr,60){deny(w,429);return}
 var subject,achievement string;var sealed []byte
 e:=h.Store.DB.QueryRowContext(ctx,`SELECT a.subject,a.achievement,s.token_cipher FROM bg_account_social.ecosystem_shares a JOIN bg_account_social.sessions s ON s.cookie_digest=a.session_digest AND s.subject=a.subject WHERE a.id=$1 AND NOT a.revoked AND a.expires_at>clock_timestamp() AND s.expires_at>clock_timestamp()`,id).Scan(&subject,&achievement,&sealed);if e!=nil{deny(w,404);return}
 token,e:=h.SignOn.open(sealed);if e!=nil{deny(w,404);return}
 actual,active,e:=h.SignOn.Broker.Introspect(ctx,string(token));if e!=nil||!active||actual!=subject||!h.earnedAchievement(ctx,subject,achievement){deny(w,404);return}
 var valid bool;e=h.Store.DB.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM bg_account_social.ecosystem_shares a JOIN bg_account_social.sessions s ON s.cookie_digest=a.session_digest AND s.subject=a.subject WHERE a.id=$1 AND NOT a.revoked AND a.expires_at>clock_timestamp() AND s.expires_at>clock_timestamp())`,id).Scan(&valid);if e!=nil||!valid{deny(w,404);return}
 ecosystemshare.Write(w,ecosystemshare.Projection{App:"bong-goggles",ID:id,Kind:"achievement",Title:achievementLabels[achievement],Summary:"Verified Checkers achievement, shared with player consent",Path:"/games/checkers",Public:true,Shareable:true})
}
