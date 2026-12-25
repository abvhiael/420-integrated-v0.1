package appgateway

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "encoding/hex"
 "errors"
 "database/sql"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
)

// Native sign-in uses the existing confidential 420ID PKCE exchange in the
// system browser. A second, independently proof-bound, one-use handoff is
// redeemed by the native process. No provider bearer reaches either browser.
const nativeCallback="org.integrated420.smokesignals://auth/callback"
func(g *Gateway) nativeEnabled()bool{return g.App.ID=="smoke-signals"||g.App.ID=="shutterbud"}
func(g *Gateway) nativeCallbackURL()string{if g.App.ID=="shutterbud"{return "org.integrated420.shutterbud://auth/callback"};return nativeCallback}
func(g *Gateway) nativeDigest(code []byte)[32]byte{if g.App.ID=="shutterbud"{return sha256.Sum256(append([]byte("shutterbud/native-grant/v1\x00"),code...))};return nativeGrantDigest(code)}

func nativeGrantDigest(code []byte)[32]byte{return sha256.Sum256(append([]byte("smokesignals/native-grant/v1\x00"),code...))}
func(g *Gateway) nativeStart(ctx context.Context,w http.ResponseWriter,r *http.Request){
 q,e:=url.ParseQuery(r.URL.RawQuery)
 if e!=nil||len(q)!=2||len(q["challenge"])!=1||len(q["state"])!=1{deny(w,400);return}
 if _,e=decode(q.Get("challenge"));e!=nil{deny(w,400);return}
 if _,e=decode(q.Get("state"));e!=nil{deny(w,400);return}
 g.startFlow(ctx,w,r,q.Get("challenge"),q.Get("state"))
}
func(g *Gateway) finishNative(ctx context.Context,w http.ResponseWriter,r *http.Request,grant exchangeResponse,expiry time.Time,challenge,state string){
 proof,e:=decode(challenge);if e!=nil{deny(w,400);return}
 code,e:=rand32();if e!=nil{deny(w,503);return}
 sealed,e:=g.seal([]byte("N2:"+grant.AccessToken+":"+grant.Session.Subject.Sub+":"+strconv.FormatInt(expiry.Unix(),10)));if e!=nil{deny(w,503);return}
 key:=g.nativeDigest(code)
 // Separate digest domain and encrypted record type prevent ordinary SSO
 // callbacks from consuming native grants; a wrong proof consumes nothing.
 _,e=g.db.ExecContext(ctx,`INSERT INTO app420_sso.login_flows(flow_digest,state_digest,verifier_cipher,expires_at) VALUES($1,$2,$3,LEAST($4,clock_timestamp()+interval '90 seconds'))`,key[:],proof,sealed,expiry)
 if e!=nil{deny(w,503);return}
 q:=url.Values{"code":{encode(code)},"state":{state}}
 http.Redirect(w,r,g.nativeCallbackURL()+"?"+q.Encode(),http.StatusSeeOther)
}
func(g *Gateway) nativeRedeem(ctx context.Context,w http.ResponseWriter,r *http.Request){
 if r.URL.RawQuery!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Origin")!=""||r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""{deny(w,400);return}
 if !g.allow(ctx,"callback",r.RemoteAddr,60){deny(w,429);return}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,1025));if e!=nil||len(raw)>1024{deny(w,400);return}
 // Exact fields; reject duplicate keys rather than silently choosing one.
 d:=json.NewDecoder(strings.NewReader(string(raw)));first,e:=d.Token();if e!=nil||first!=json.Delim('{'){deny(w,400);return}
 fields:=map[string]string{};for d.More(){k,e:=d.Token();key,ok:=k.(string);if e!=nil||!ok||(key!="code"&&key!="verifier"){deny(w,400);return};if _,ok=fields[key];ok{deny(w,400);return};var value string;if d.Decode(&value)!=nil{deny(w,400);return};fields[key]=value}
 last,e:=d.Token();if e!=nil||last!=json.Delim('}')||d.Decode(new(any))!=io.EOF||len(fields)!=2{deny(w,400);return}
 code,e:=decode(fields["code"]);if e!=nil{deny(w,401);return};if _,e=decode(fields["verifier"]);e!=nil{deny(w,401);return}
 proof:=sha256.Sum256([]byte(fields["verifier"]));key:=g.nativeDigest(code)
 tx,e:=g.db.BeginTx(ctx,nil);if e!=nil{deny(w,503);return};defer tx.Rollback()
 var sealed []byte
 e=tx.QueryRowContext(ctx,`DELETE FROM app420_sso.login_flows WHERE flow_digest=$1 AND state_digest=$2 AND expires_at>clock_timestamp() RETURNING verifier_cipher`,key[:],proof[:]).Scan(&sealed)
 if e!=nil{deny(w,401);return}
 plain,e:=g.open(sealed);if e!=nil{deny(w,503);return}
 p:=strings.Split(string(plain),":");if len(p)!=4||p[0]!="N2"||!tokenPattern.MatchString(p[1])||!subjectPattern.MatchString(p[2]){deny(w,401);return}
 seconds,e:=strconv.ParseInt(p[3],10,64);expiry:=time.Unix(seconds,0);if e!=nil||!expiry.After(time.Now()){deny(w,401);return}
 // Revalidate revocation and exact application identity before issuing a cookie.
 var v introspection
 if e=g.upstream(ctx,"/v1/sso/introspect",map[string]string{"token":p[1]},&v);e!=nil{deny(w,503);return}
 if !v.Active||v.Subject==nil||v.Subject.App!=g.App.ID||v.Subject.Sub!=p[2]||v.Method!="sso"||!v.ExpiresAt.After(time.Now())||!v.IdleUntil.After(time.Now()){deny(w,401);return}
 if v.ExpiresAt.Before(expiry){expiry=v.ExpiresAt};if v.IdleUntil.Before(expiry){expiry=v.IdleUntil}
 cookieRaw,e:=rand32();if e!=nil{deny(w,503);return};cipher,e:=g.seal([]byte(p[1]));if e!=nil{deny(w,503);return};dh:=digest(cookieRaw)
 if _,e=tx.ExecContext(ctx,`INSERT INTO app420_sso.sessions(cookie_digest,subject_id,token_cipher,expires_at) VALUES($1,$2,$3,$4)`,dh[:],p[2],cipher,expiry);e!=nil||tx.Commit()!=nil{deny(w,503);return}
 age:=int(time.Until(expiry).Seconds());if age<1{deny(w,401);return};setCookie(w,CookieSession,encode(cookieRaw),age);jsonReply(w,200,map[string]bool{"authenticated":true})
}

// NativeSessionBinding is a private source-side binding. The opaque cookie
// never reaches 420Notifications. Only a digest of a validated session does.
func(g *Gateway) NativeSessionBinding(ctx context.Context,r *http.Request)(string,string,error){
 if g.App.ID!="smoke-signals"{return "","",ErrNotAuthenticated}
 subject,e:=g.Current(ctx,r);if e!=nil{return "","",e}
 raw,e:=decode(cookie(r,CookieSession));if e!=nil{return "","",ErrNotAuthenticated};d:=digest(raw)
 return subject,hex.EncodeToString(d[:]),nil
}
func(g *Gateway) NativeSessionActive(ctx context.Context,subject,binding string)(bool,error){
 if g.App.ID!="smoke-signals"||!subjectPattern.MatchString(subject)||len(binding)!=64{return false,ErrInvalid}
 raw,e:=hex.DecodeString(binding);if e!=nil||hex.EncodeToString(raw)!=binding||len(raw)!=32{return false,ErrInvalid}
 var d [32]byte;copy(d[:],raw)
 tx,e:=g.db.BeginTx(ctx,nil);if e!=nil{return false,e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock_shared($1)",sessionLockKey(d));e!=nil{return false,e}
 var sealed []byte
 e=tx.QueryRowContext(ctx,"SELECT token_cipher FROM app420_sso.sessions WHERE cookie_digest=$1 AND subject_id=$2 AND expires_at>clock_timestamp()",d[:],subject).Scan(&sealed)
 if errors.Is(e,sql.ErrNoRows){return false,nil};if e!=nil{return false,e}
 plain,e:=g.open(sealed);if e!=nil{return false,e};var v introspection
 if e=g.upstream(ctx,"/v1/sso/introspect",map[string]string{"token":string(plain)},&v);e!=nil{return false,e}
 if !v.Active||v.Subject==nil||v.Subject.App!=g.App.ID||v.Subject.Sub!=subject||v.Method!="sso"||!v.ExpiresAt.After(time.Now())||!v.IdleUntil.After(time.Now()){return false,nil}
 return true,tx.Commit()
}
