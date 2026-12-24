package shutterbud

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "database/sql"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
)
type MessengerConfig struct {
 Origin,ManifestSHA256,KeyID,DeviceProofKey,SourceCredential string
 ChainID uint64
 ReceiptKey,IngressKey []byte
 client *http.Client
}
var hex64=regexp.MustCompile("^[0-9a-f]{64}$")
var safeCredential=regexp.MustCompile("^[!-~]+$")
func(h *Handler) ConfigureMessenger(c MessengerConfig)error{return h.ConfigureMessengerWithRoots(c,nil)}
// Explicit trusted roots permit private owner PKI without disabling TLS verification.
func(h *Handler) ConfigureMessengerWithRoots(c MessengerConfig,roots *x509.CertPool)error{
 u,e:=url.Parse(c.Origin);key,k:=base64.StdEncoding.Strict().DecodeString(c.DeviceProofKey)
 if h==nil||h.messenger!=nil||e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path!=""||u.Opaque!=""||c.ChainID==0||c.ChainID>=1<<53||!hex64.MatchString(c.ManifestSHA256)||len(c.KeyID)==0||len(c.KeyID)>128||len(c.ReceiptKey)!=ed25519.PublicKeySize||len(c.IngressKey)!=32||k!=nil||len(key)!=65||key[0]!=4||len(c.SourceCredential)<32||len(c.SourceCredential)>4096||!safeCredential.MatchString(c.SourceCredential){return ErrInvalid}
 transport:=http.DefaultTransport.(*http.Transport).Clone();transport.Proxy=nil;transport.TLSClientConfig=&tls.Config{MinVersion:tls.VersionTLS12,RootCAs:roots}
 c.client=&http.Client{Transport:transport,Timeout:25*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 h.messenger=&c;return nil
}
func MessengerReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"dm_preferences","dm_contexts","dm_rate"}{
  var read,ins,del,trunc bool
  e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+table).Scan(&read,&ins,&del,&trunc)
  if e!=nil{return e};if !read||!ins||del||trunc{return errDenied}
 }
 for table,cols:=range map[string][]string{"dm_preferences":{"subject","mode"},"dm_contexts":{"id","requester","recipient","state","created_at"},"dm_rate":{"subject","hour","attempts"}}{
  for _,col:=range cols{var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+table,col).Scan(&ok);if e!=nil{return e};if ok!=(col=="mode"||col=="state"||col=="hour"||col=="attempts"){return errDenied}}
 };return nil
}
type messageScope struct{Actor string `json:"actor"`;Peer string `json:"peer"`;Context string `json:"context_id"`}
type messageApproval struct{Scope messageScope `json:"scope"`;Operation string `json:"operation"`}
func deviceOp(op string)bool{return op=="register"||op=="rotate"||op=="revoke"||op=="devices"}
func pairOp(op string)bool{switch op{case "request","accept","close","keys","send","inbox","history","ack":return true};return false}
const pairAllowed=`EXISTS(SELECT 1 FROM shutterbud.profiles a JOIN shutterbud.profiles b ON b.subject=$2
 LEFT JOIN shutterbud.dm_preferences p ON p.subject=b.subject
 WHERE a.subject=$1 AND a.status='active' AND b.status='active' AND NOT shutterbud.blocked(a.subject,b.subject)
 AND shutterbud.can_interact(a.subject,b.subject) AND shutterbud.can_interact(b.subject,a.subject)
 AND (p.mode='public' OR (p.mode='followers' AND EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=a.subject AND f.target=b.subject AND f.state='accepted'))))`
func messageAllowed(ctx context.Context,db *sql.DB,q messageApproval)(bool,error){
 s:=q.Scope
 if !subjectRE.MatchString(s.Actor)||!subjectRE.MatchString(s.Peer){return false,nil}
 var ok bool
 if s.Context=="device"&&s.Actor==s.Peer&&deviceOp(q.Operation){
  e:=db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=$1 AND status='active')",s.Actor).Scan(&ok);return ok,e
 }
 if !subjectRE.MatchString(s.Context)||s.Actor==s.Peer||!pairOp(q.Operation){return false,nil}
 var a,b,state string
 e:=db.QueryRowContext(ctx,"SELECT requester,recipient,state FROM shutterbud.dm_contexts WHERE id=$1",s.Context).Scan(&a,&b,&state)
 if errors.Is(e,sql.ErrNoRows){return false,nil};if e!=nil{return false,e}
 if !((s.Actor==a&&s.Peer==b)||(s.Actor==b&&s.Peer==a)){return false,nil}
 if q.Operation=="request"&&s.Actor!=a||q.Operation=="accept"&&s.Actor!=b||state=="closed"&&q.Operation!="close"||q.Operation=="send"&&state!="active"{return false,nil}
 if q.Operation=="close"{e=db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=$1 AND status='active')",s.Actor).Scan(&ok);return ok,e}
 // Current recipient consent applies to the original pair in both directions.
 e=db.QueryRowContext(ctx,"SELECT "+pairAllowed,a,b).Scan(&ok);return ok,e
}
func(h *Handler) serveMessengerSource(w http.ResponseWriter,r *http.Request){
 c:=h.messenger
 if c==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||!hmac.Equal([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+c.SourceCredential)){deny(w,403);return}
 var q messageApproval;if !strict(w,r,&q){deny(w,400);return}
 ok,e:=messageAllowed(r.Context(),h.db,q);if e!=nil{deny(w,503);return};reply(w,200,map[string]bool{"approved":ok})
}
func messageID()(string,error){var b [16]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};b[6]=b[6]&15|64;b[8]=b[8]&63|128;s:=hex.EncodeToString(b[:]);return s[:8]+"-"+s[8:12]+"-"+s[12:16]+"-"+s[16:20]+"-"+s[20:],nil}
func prepareMessage(ctx context.Context,db *sql.DB,actor,handle string)(string,error){
 if !subjectRE.MatchString(actor)||!handleRE.MatchString(handle){return "",ErrInvalid}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420004003)");e!=nil{return "",e}
 var peer string;e=tx.QueryRowContext(ctx,"SELECT subject FROM shutterbud.profiles WHERE handle=$1 AND status='active'",handle).Scan(&peer);if e!=nil{return "",e};if actor==peer{return "",errDenied}
 var ok bool;e=tx.QueryRowContext(ctx,"SELECT "+pairAllowed,actor,peer).Scan(&ok);if e!=nil{return "",e};if !ok{return "",errDenied}
 var id string
 e=tx.QueryRowContext(ctx,"SELECT id::text FROM shutterbud.dm_contexts WHERE LEAST(requester,recipient)=LEAST($1,$2) AND GREATEST(requester,recipient)=GREATEST($1,$2) AND state<>'closed'",actor,peer).Scan(&id)
 if e==nil{return id,tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return "",e}
 e=tx.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM shutterbud.dm_contexts WHERE requester=$1 AND created_at>clock_timestamp()-interval '1 day')<10 AND (SELECT count(*) FROM shutterbud.dm_contexts WHERE recipient=$2 AND created_at>clock_timestamp()-interval '1 day')<30",actor,peer).Scan(&ok);if e!=nil{return "",e};if !ok{return "",errDenied}
 id,e=messageID();if e!=nil{return "",e};_,e=tx.ExecContext(ctx,"INSERT INTO shutterbud.dm_contexts(id,requester,recipient) VALUES($1,$2,$3)",id,actor,peer);if e!=nil{return "",e};return id,tx.Commit()
}
type messengerRequest struct{Schema string `json:"schema"`;Operation string `json:"operation"`;Scope messageScope `json:"scope"`;Payload json.RawMessage `json:"payload"`;Nonce string `json:"nonce"`;Manifest string `json:"manifest_sha256"`}
type messengerClaims struct{Schema string `json:"schema"`;Service string `json:"service"`;KeyID string `json:"key_id"`;Digest string `json:"request_sha256"`;Nonce string `json:"nonce"`;Issued int64 `json:"issued_at"`;Expires int64 `json:"expires_at"`;Result json.RawMessage `json:"result"`}
func(c *MessengerConfig) exchange(ctx context.Context,s messageScope,op string,payload json.RawMessage,proof string)(json.RawMessage,error){
 var nonce [32]byte;if _,e:=rand.Read(nonce[:]);e!=nil{return nil,e}
 q:=messengerRequest{"shutterbud-messenger-request/v1",op,s,payload,hex.EncodeToString(nonce[:]),c.ManifestSHA256}
 raw,e:=json.Marshal(q);if e!=nil||len(raw)>65536{return nil,ErrInvalid}
 r,e:=http.NewRequestWithContext(ctx,"POST",c.Origin+"/v1/shutterbud/communication",bytes.NewReader(raw));if e!=nil{return nil,e}
 m:=hmac.New(sha256.New,c.IngressKey);m.Write(raw);m.Write([]byte(proof));r.Header.Set("X-ShutterBud-Ingress",hex.EncodeToString(m.Sum(nil)));r.Header.Set("Authorization","Bearer "+proof);r.Header.Set("Content-Type","application/json")
 res,e:=c.client.Do(r);if e!=nil{return nil,e};defer res.Body.Close();if res.StatusCode!=200||res.TLS==nil{return nil,errDenied}
 rawResponse,e:=io.ReadAll(io.LimitReader(res.Body,400001));if e!=nil||len(rawResponse)>400000{return nil,ErrInvalid}
 var envelope struct{Claims,Signature []byte}
 if json.Unmarshal(rawResponse,&envelope)!=nil||!ed25519.Verify(c.ReceiptKey,envelope.Claims,envelope.Signature){return nil,ErrInvalid}
 var cl messengerClaims;d:=sha256.Sum256(raw);now:=time.Now().Unix()
 if json.Unmarshal(envelope.Claims,&cl)!=nil||cl.Schema!="shutterbud-messenger-receipt/v1"||cl.Service!="420Messenger"||cl.KeyID!=c.KeyID||cl.Digest!=hex.EncodeToString(d[:])||cl.Nonce!=q.Nonce||cl.Issued>now||cl.Expires<=now||cl.Expires-cl.Issued>60||len(cl.Result)==0{return nil,ErrInvalid}
 return cl.Result,nil
}
func(h *Handler) serveMessages(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return};ctx:=r.Context()
 actor,e:=h.auth.Current(ctx,r);if e!=nil||!subjectRE.MatchString(actor){deny(w,401);return}
 var active bool;e=h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.profiles WHERE subject=$1 AND status='active')",actor).Scan(&active);if e!=nil{deny(w,503);return};if !active{deny(w,403);return}
 if path=="messages"&&r.Method=="GET"{
  var mode string;e=h.db.QueryRowContext(ctx,"SELECT COALESCE((SELECT mode FROM shutterbud.dm_preferences WHERE subject=$1),'off')",actor).Scan(&mode);if e!=nil{deny(w,503);return}
  rows,e:=h.db.QueryContext(ctx,`SELECT c.id::text,p.handle,c.state,c.requester=$1 FROM shutterbud.dm_contexts c JOIN shutterbud.profiles p ON p.subject=CASE WHEN c.requester=$1 THEN c.recipient ELSE c.requester END
 WHERE (c.requester=$1 OR c.recipient=$1 AND c.state<>'prepared') AND p.status='active' AND shutterbud.can_view(p.subject,$1) AND NOT shutterbud.blocked(p.subject,$1) ORDER BY c.created_at DESC LIMIT 100`,actor);if e!=nil{deny(w,503);return};defer rows.Close()
  out:=[]map[string]any{};for rows.Next(){var id,handle,state string;var requester bool;if rows.Scan(&id,&handle,&state,&requester)!=nil{deny(w,503);return};out=append(out,map[string]any{"id":id,"handle":handle,"state":state,"requester":requester})};if rows.Err()!=nil{deny(w,503);return}
  reply(w,200,map[string]any{"available":h.messenger!=nil,"mode":mode,"conversations":out});return
 }
 if path=="messages/preferences"&&r.Method=="PUT"{var q struct{Mode string `json:"mode"`};if !strict(w,r,&q)||(q.Mode!="off"&&q.Mode!="public"&&q.Mode!="followers"){deny(w,400);return};_,e=h.db.ExecContext(ctx,"INSERT INTO shutterbud.dm_preferences(subject,mode) VALUES($1,$2) ON CONFLICT(subject) DO UPDATE SET mode=EXCLUDED.mode",actor,q.Mode);if e!=nil{deny(w,503);return};reply(w,200,map[string]bool{"updated":true});return}
 c:=h.messenger;if c==nil{deny(w,503);return}
 if path=="messages/prepare"&&r.Method=="POST"{var q struct{Handle string `json:"handle"`};if !strict(w,r,&q){deny(w,400);return};id,e:=prepareMessage(ctx,h.db,actor,q.Handle);if e!=nil{deny(w,403);return};reply(w,200,map[string]string{"id":id});return}
 p:=strings.Split(path,"/");if len(p)!=3{deny(w,404);return};id:=p[1];scope:=messageScope{actor,actor,id}
 if id!="device"{if !subjectRE.MatchString(id){deny(w,404);return};e=h.db.QueryRowContext(ctx,"SELECT CASE WHEN requester=$1 THEN recipient ELSE requester END FROM shutterbud.dm_contexts WHERE id=$2 AND (requester=$1 OR recipient=$1 AND state<>'prepared')",actor,id).Scan(&scope.Peer);if e!=nil{deny(w,404);return}}
 if p[2]=="authorization"&&r.Method=="GET"{op:="keys";if id=="device"{op="devices"};ok,e:=messageAllowed(ctx,h.db,messageApproval{scope,op});if e!=nil||!ok{deny(w,403);return};reply(w,200,map[string]any{"schema":"shutterbud-messenger-context/v1","chain_id":c.ChainID,"manifest_sha256":c.ManifestSHA256,"context_id":id,"actor_subject":actor,"peer_subject":scope.Peer,"device_proof_key":c.DeviceProofKey});return}
 if p[2]!="operation"||r.Method!="POST"{deny(w,404);return}
 if r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""{deny(w,400);return}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,65537));if e!=nil||len(raw)>65536{deny(w,400);return}
 var q struct{Operation string `json:"operation"`;Payload json.RawMessage `json:"payload"`;Proof string `json:"wallet_proof"`}
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields();if dec.Decode(&q)!=nil||dec.Decode(new(any))!=io.EOF||len(q.Proof)<32||len(q.Proof)>8192||!safeCredential.MatchString(q.Proof)||len(q.Payload)==0{deny(w,400);return}
 ok,e:=messageAllowed(ctx,h.db,messageApproval{scope,q.Operation});if e!=nil||!ok{deny(w,403);return}
 hour:=time.Now().Unix()/3600
 e=h.db.QueryRowContext(ctx,`INSERT INTO shutterbud.dm_rate(subject,hour,attempts) VALUES($1,$2,1) ON CONFLICT(subject) DO UPDATE SET hour=EXCLUDED.hour,attempts=CASE WHEN shutterbud.dm_rate.hour=EXCLUDED.hour THEN shutterbud.dm_rate.attempts+1 ELSE 1 END WHERE shutterbud.dm_rate.hour<>EXCLUDED.hour OR shutterbud.dm_rate.attempts<1200 RETURNING attempts`,actor,hour).Scan(new(int));if e!=nil{deny(w,429);return}
 result,e:=c.exchange(ctx,scope,q.Operation,q.Payload,q.Proof);if e!=nil{deny(w,503);return}
 current,e:=h.auth.Current(ctx,r);if e!=nil||current!=actor{deny(w,401);return}
 ok,e=messageAllowed(ctx,h.db,messageApproval{scope,q.Operation});if e!=nil||!ok{deny(w,403);return}
 var state struct{Status string;Conversation string `json:"conversation_state"`}
 if json.Unmarshal(result,&state)!=nil{deny(w,503);return}
 if state.Status=="accepted"&&(q.Operation=="request"||q.Operation=="accept"||q.Operation=="close"){
  if state.Conversation!="requested"&&state.Conversation!="active"&&state.Conversation!="closed"{deny(w,503);return}
  _,e=h.db.ExecContext(ctx,"UPDATE shutterbud.dm_contexts SET state=$2 WHERE id=$1 AND CASE state WHEN 'prepared' THEN 0 WHEN 'requested' THEN 1 WHEN 'active' THEN 2 ELSE 3 END <= CASE $2 WHEN 'requested' THEN 1 WHEN 'active' THEN 2 ELSE 3 END",id,state.Conversation);if e!=nil{deny(w,503);return}
 }
 reply(w,200,result)
}
