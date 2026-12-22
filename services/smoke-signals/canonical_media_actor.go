package smokesignals
import("context";"net/http";"strings";"time";mediaapi "github.com/420integrated/420-integrated/media/api";mediasecurity "github.com/420integrated/420-integrated/media/security")
// BindCanonicalMediaActor revalidates the actual app session, including
// gateway origin/CSRF rules, then independently verifies a Media bearer.
// No request-body wallet or app subject is accepted. Restricted-acceptance
// publishing does not call this function or acquire canonical authority.
func(h *Handler) BindCanonicalMediaActor(r *http.Request,verifier mediasecurity.SessionVerifier,chain uint64,network,capability string)(context.Context,error){
 if h==nil||h.auth==nil||r==nil{return nil,mediasecurity.ErrSessionRequired}
 subject,err:=h.auth.Current(r.Context(),r);if err!=nil{return nil,err}
 values:=r.Header.Values("Authorization")
 if len(values)!=1||!strings.HasPrefix(values[0],"Bearer "){return nil,mediasecurity.ErrSessionRequired}
 token:=strings.TrimPrefix(values[0],"Bearer ")
 if token==""||strings.ContainsAny(token," \t\r\n,"){return nil,mediasecurity.ErrSessionRequired}
 return mediaapi.BindSmokeSignalsActor(r.Context(),verifier,token,subject,chain,network,capability,time.Now().UTC())
}
