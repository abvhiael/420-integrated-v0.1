package smokesignals
import("database/sql";"errors";"net/http";"strings";gateway "github.com/420integrated/420-integrated/services/420id/app-gateway")
func(h *Handler) viewer(r *http.Request)(string,error){
 v,e:=h.auth.Current(r.Context(),r);if errors.Is(e,gateway.ErrNotAuthenticated){return "",nil};if e!=nil||!subjectRE.MatchString(v){return "",gateway.ErrUnavailable};return v,nil
}
func(h *Handler) serveSocial(w http.ResponseWriter,r *http.Request,path string){
 ctx:=r.Context();viewer,e:=h.viewer(r);if e!=nil{deny(w,503);return}
 if path=="social/commands"{
 if r.Method!="POST"{deny(w,405);return};if viewer==""{deny(w,401);return};if r.URL.RawQuery!=""{deny(w,400);return}
 var c SocialCommand;if !strict(r,&c){deny(w,400);return}
 if e=applySocial(ctx,h.db,viewer,c);e!=nil{signalError(w,e);return};reply(w,200,map[string]bool{"applied":true});return
 }
 if r.Method!="GET"{deny(w,405);return}
 p:=strings.Split(path,"/");limit,offset,e:=signalPage(r);if e!=nil{signalError(w,e);return}
 var result any
 switch{
 case len(p)==3&&p[1]=="member":if r.URL.RawQuery!=""{deny(w,400);return};result,e=h.socialMember(ctx,viewer,p[2])
 case len(p)==3&&p[1]=="engagement":if r.URL.RawQuery!=""||!uuidRE.MatchString(p[2]){deny(w,400);return};result,e=engagementFor(ctx,h.db,viewer,p[2])
 case len(p)==4&&p[1]=="profile"&&handleRE.MatchString(p[2]):
 switch p[3]{case "followers","following":result,e=h.socialMembers(ctx,viewer,p[3],p[2],limit,offset)
 case "reposts":result,e=h.reposts(ctx,viewer,p[2],limit,offset)
 case "pinned":result,e=h.socialSignals(ctx,viewer,p[3],p[2],limit,offset)
 default:deny(w,404);return}
 case len(p)==3&&p[1]=="me":
 if viewer==""{deny(w,401);return}
 var active bool;if e=h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=$1 AND status='active')",viewer).Scan(&active);e!=nil{deny(w,503);return};if !active{deny(w,403);return}
 switch p[2]{case "followers","following","requests","requested","blocks","mutes":result,e=h.socialMembers(ctx,viewer,p[2],"",limit,offset)
 case "terms":result,e=h.socialTerms(ctx,viewer,limit,offset)
 case "bookmarks":result,e=h.socialSignals(ctx,viewer,p[2],"",limit,offset)
 default:deny(w,404);return}
 default:deny(w,404);return
 }
 if e!=nil{if errors.Is(e,sql.ErrNoRows){deny(w,404)}else{signalError(w,e)};return};reply(w,200,result)
}
