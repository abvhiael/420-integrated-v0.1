// Package smokesafety composes existing 420Identity, 420Trust and
// 420Reputation read authorities; it has no writes or moderation decisions.
package smokesafety
import (
 "context"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
 account "github.com/420integrated/420-integrated/services/420id"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
 model "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/projection"
 "github.com/420integrated/420-integrated/reputation/trust"
)
type Config struct{
 RPC,GenesisHash,Identity,IdentityCodeHash,Names,NamesCodeHash,Trust,TrustCodeSHA256,TrustSubjectType,MetricID,MetricDomain,MetricUnit,ReadMetricSelector,ReputationOrigin string
 ChainID int64
 IdentityDB *sql.DB `json:"-"`
}
type Authority struct{cfg Config;identity account.IdentityNamesReader;rpc *trust.HTTPRPC;client *http.Client}
var hash=regexp.MustCompile("^0x[0-9a-f]{64}$")
var addr=regexp.MustCompile("^0x[0-9a-f]{40}$")
var digest=regexp.MustCompile("^[0-9a-f]{64}$")
func endpoint(raw string,origin bool)bool{u,e:=url.Parse(raw);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""&&u.RawPath==""&&(!origin||u.Path=="")&&!strings.HasSuffix(raw,"/")}
func New(cfg Config,roots *x509.CertPool)(*Authority,error){
 if cfg.IdentityDB==nil||cfg.ChainID<=0||!endpoint(cfg.RPC,false)||!endpoint(cfg.ReputationOrigin,true)||!addr.MatchString(cfg.Trust)||!digest.MatchString(cfg.TrustCodeSHA256)||!regexp.MustCompile("^[0-9a-f]{8}$").MatchString(cfg.ReadMetricSelector){return nil,ss.ErrInvalid}
 for _,v:=range []string{cfg.GenesisHash,cfg.TrustSubjectType,cfg.MetricID,cfg.MetricDomain,cfg.MetricUnit}{if !hash.MatchString(v)||v=="0x"+strings.Repeat("0",64){return nil,ss.ErrInvalid}}
 tr:=http.DefaultTransport.(*http.Transport).Clone();tr.Proxy=nil;tr.TLSClientConfig=&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}
 client:=&http.Client{Transport:tr,Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 identity,e:=account.NewIdentityNamesRPC(cfg.RPC,cfg.ChainID,cfg.Identity,cfg.IdentityCodeHash,cfg.Names,cfg.NamesCodeHash,client);if e!=nil{return nil,e}
 rpc,e:=trust.NewHTTPRPC(cfg.RPC,client);if e!=nil{return nil,e}
 return &Authority{cfg:cfg,identity:identity,rpc:rpc,client:client},nil
}
// Resolve only consented app-scoped profiles with a still-current active wallet
// link. No global account id, address or profile id leaves this reader.
func(a *Authority) binding(ctx context.Context,subject string)(profile,wallet string,e error){
 e=a.cfg.IdentityDB.QueryRowContext(ctx,`SELECT n.identity_profile_id,n.wallet_address FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.identity_names_preferences n ON n.account_id=a.id JOIN account420.wallet_links w ON w.account_id=a.id AND w.wallet_address=n.wallet_address AND w.chain_id=n.chain_id WHERE s.app_id='smoke-signals' AND s.subject_id=$1 AND a.status='active' AND n.chain_id=$2 AND w.unlinked_at IS NULL`,subject,a.cfg.ChainID).Scan(&profile,&wallet)
 return
}
type pinnedTrust struct{rpc *trust.HTTPRPC;contract,block string}
func(p pinnedTrust)Call(ctx context.Context,method string,params any,out any)error{
 args,ok:=params.([]any);if !ok||len(args)!=2||method!="eth_call"{return ss.ErrInvalid}
 call,ok:=args[0].(map[string]any);if !ok||call["to"]!=p.contract{return ss.ErrInvalid}
 return p.rpc.Call(ctx,method,[]any{call,map[string]any{"blockHash":p.block,"requireCanonical":true}},out)
}
func(a *Authority) trustMetric(ctx context.Context,profile,block string)(model.TrustMetricRef,error){
 var zero model.TrustMetricRef;var code string
 if e:=a.rpc.Call(ctx,"eth_getCode",[]any{a.cfg.Trust,map[string]any{"blockHash":block,"requireCanonical":true}},&code);e!=nil||!strings.HasPrefix(code,"0x"){return zero,ss.ErrInvalid}
 raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0||len(raw)>65536{return zero,ss.ErrInvalid};sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=a.cfg.TrustCodeSHA256{return zero,ss.ErrInvalid}
 var typ [32]byte;v,_:=hex.DecodeString(a.cfg.TrustSubjectType[2:]);copy(typ[:],v)
 var selector [4]byte;v,_=hex.DecodeString(a.cfg.ReadMetricSelector);copy(selector[:],v)
 adapter,e:=trust.NewAdapter(pinnedTrust{a.rpc,a.cfg.Trust,block},trust.Config{Aggregator:a.cfg.Trust,ReadMetricSelector:selector,SubjectTypes:map[string][32]byte{"PROFILE":typ}});if e!=nil{return zero,e}
 metric,e:=adapter.ReadMetric(ctx,model.SubjectRef{Type:"PROFILE",ID:profile},a.cfg.MetricID);if e!=nil||metric.DomainID!=a.cfg.MetricDomain||metric.UnitID!=a.cfg.MetricUnit{return zero,ss.ErrInvalid};return metric,nil
}
func(a *Authority) reputation(ctx context.Context,profile string)(projection.Document,error){
 var v projection.Document
 r,e:=http.NewRequestWithContext(ctx,http.MethodGet,a.cfg.ReputationOrigin+"/v1/reputation/COMMUNITY/PROFILE/"+profile+"/projection",nil);if e!=nil{return v,e};r.Header.Set("Accept","application/json")
 res,e:=a.client.Do(r);if e!=nil{return v,e};defer res.Body.Close();if res.StatusCode!=200||res.TLS==nil||!strings.HasPrefix(res.Header.Get("Content-Type"),"application/json"){return v,ss.ErrInvalid}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,16385));if e!=nil||len(raw)>16384||json.Unmarshal(raw,&v)!=nil||v.Validate()!=nil||v.Domain!=model.DomainCommunity||v.Subject.Type!="PROFILE"||v.Subject.ID!=profile{return projection.Document{},ss.ErrInvalid};return v,nil
}
func(a *Authority) Review(ctx context.Context,subject string)(ss.SafetyAuthorityContext,error){
 out:=ss.SafetyAuthorityContext{ContextOnly:true}
 profile,wallet,e:=a.binding(ctx,subject);if e!=nil||!hash.MatchString(profile)||!addr.MatchString(wallet){return out,ss.ErrInvalid}
 var chain string;var genesis struct{Hash string}
 if e=a.rpc.Call(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=fmt.Sprintf("0x%x",a.cfg.ChainID){return out,ss.ErrInvalid}
 if e=a.rpc.Call(ctx,"eth_getBlockByNumber",[]any{"0x0",false},&genesis);e!=nil||genesis.Hash!=a.cfg.GenesisHash{return out,ss.ErrInvalid}
 observed,e:=a.identity.Verify(ctx,a.cfg.ChainID,wallet,profile,"");if e!=nil||!observed.IdentityActive||observed.IdentityProfileID!=profile||observed.WalletAddress!=wallet||!hash.MatchString(observed.FinalizedBlockHash){return out,ss.ErrInvalid}
 out.IdentityVerified=true
 if metric,e:=a.trustMetric(ctx,profile,observed.FinalizedBlockHash);e==nil{out.TrustAvailable=true;out.TrustMetricRevision=metric.MetricRevision;if metric.ActiveSignals>=5{out.TrustActiveSignals=metric.ActiveSignals}}
 if rep,e:=a.reputation(ctx,profile);e==nil{out.ReputationAvailable=true;if rep.VisibleReviewCount>=5{out.VisibleReviews=rep.VisibleReviewCount;out.VerifiedReviews=rep.VerifiedReviewCount}}
 // A concurrent unlink, consent withdrawal or account revocation invalidates
 // all review context; do not persist an authority snapshot or use it to punish.
 p,w,e:=a.binding(ctx,subject);if e!=nil||p!=profile||w!=wallet{return ss.SafetyAuthorityContext{ContextOnly:true},ss.ErrInvalid}
 return out,nil
}

func(a *Authority) Ready(ctx context.Context)error{
 for _,table:=range []string{"account420.app_subjects","account420.accounts","account420.identity_names_preferences","account420.wallet_links"}{
  var canRead,write bool
  e:=a.cfg.IdentityDB.QueryRowContext(ctx,"SELECT has_any_column_privilege(current_user,$1,'SELECT'),has_any_column_privilege(current_user,$1,'INSERT') OR has_any_column_privilege(current_user,$1,'UPDATE') OR has_table_privilege(current_user,$1,'DELETE') OR has_table_privilege(current_user,$1,'TRUNCATE')",table).Scan(&canRead,&write)
  if e!=nil||!canRead||write{return ss.ErrInvalid}
 }
 return nil
}
