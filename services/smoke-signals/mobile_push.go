package smokesignals

import (
 "context"
 "crypto/subtle"
 "errors"
 "net/http"
 "regexp"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
)

type MobilePushConfig struct {
 URL,Credential,SourceCredential string
 ReceiptKey []byte
 client *notify.SmokeDeviceClient
}
func(h *Handler) ConfigureMobilePush(cfg MobilePushConfig)error{return h.ConfigureMobilePushWithClient(cfg,nil)}
func(h *Handler) ConfigureMobilePushWithClient(cfg MobilePushConfig,client *http.Client)error{
 if h==nil||h.mobilePush!=nil||len(cfg.SourceCredential)<32||len(cfg.SourceCredential)>4096||!regexp.MustCompile("^[!-~]+$").MatchString(cfg.SourceCredential)||cfg.SourceCredential==cfg.Credential{return ErrInvalid}
 c,e:=notify.NewSmokeDeviceClient(cfg.URL,cfg.Credential,cfg.ReceiptKey,client);if e!=nil{return e};cfg.client=c;h.mobilePush=&cfg;return nil
}
func(h *Handler) mobilePushConsent(ctx context.Context,subject string)(bool,error){
 var active bool
 e:=h.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM smoke_signals.profiles p WHERE p.subject=$1 AND p.status='active' AND NOT smoke_signals.safety_restricted(p.subject) AND EXISTS(SELECT 1 FROM smoke_signals.notification_preferences x WHERE x.recipient=p.subject AND x.channel='push'))`,subject).Scan(&active)
 return active,e
}
func(h *Handler) serveMobilePush(w http.ResponseWriter,r *http.Request){
 if h.mobilePush==nil{deny(w,503);return}
 if r.Method!="POST"||r.URL.RawQuery!=""||len(r.Header.Values("Origin"))!=1||r.Header.Get("Origin")!=Origin{deny(w,403);return}
 var input struct{Operation string `json:"operation"`;Platform string `json:"platform"`;Installation string `json:"installation"`;Token string `json:"token"`}
 if !strict(r,&input){deny(w,400);return}
 subject,digest,e:=h.auth.NativeSessionBinding(r.Context(),r)
 if errors.Is(e,gateway.ErrNotAuthenticated){deny(w,401);return};if e!=nil{deny(w,503);return}
 q:=notify.SmokeDeviceRequest{Operation:input.Operation,Recipient:subject,SessionDigest:digest,Platform:input.Platform,Installation:input.Installation,Token:input.Token}
 if !q.Valid(){deny(w,400);return}
 if q.Operation=="register"{ok,e:=h.mobilePushConsent(r.Context(),subject);if e!=nil{deny(w,503);return};if !ok{deny(w,403);return}}
 status,e:=h.mobilePush.client.Change(r.Context(),q);if e!=nil{deny(w,503);return}
 reply(w,200,map[string]string{"status":status})
}
func(h *Handler) serveMobilePushAuthority(w http.ResponseWriter,r *http.Request){
 cfg:=h.mobilePush
 if cfg==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+cfg.SourceCredential))!=1{deny(w,403);return}
 var b notify.SmokeDeviceBinding
 if !strict(r,&b)||!subjectRE.MatchString(b.Recipient)||!regexp.MustCompile("^[0-9a-f]{64}$").MatchString(b.SessionDigest){deny(w,400);return}
 active,e:=h.auth.NativeSessionActive(r.Context(),b.Recipient,b.SessionDigest);if e!=nil{deny(w,503);return}
 if active{active,e=h.mobilePushConsent(r.Context(),b.Recipient);if e!=nil{deny(w,503);return}}
 reply(w,200,notify.SmokeDeviceApproval{Binding:b,Active:active})
}
