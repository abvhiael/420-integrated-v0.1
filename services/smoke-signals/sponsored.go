package smokesignals

import (
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/big"
 "net/http"
 "regexp"
 "strings"
 "time"
 storage "github.com/420integrated/420-integrated/execution/storage"
)
//go:embed sponsored.sql
var sponsoredSchema string

// Creative is deliberately text-only. No HTML, URLs, media fetches, scripts,
// tracking pixels, audience attributes or advertiser-origin requests.
type SponsoredCreative struct {
 ID string `json:"id"`
 Title string `json:"title"`
 Body string `json:"body"`
 SponsorLabel string `json:"sponsorLabel"`
 Policy string `json:"policy"`
}
type SponsoredConfig struct {
 RPC,ChainID,GenesisHash,DeploymentBlock,ApprovalManifest,SharedHistoryManifest string
 Campaigns,Treasury,Proofs,Consent,Rewards,Verifier string
 CodeSHA256 map[string]string
 Creative []SponsoredCreative
 SourceCredential string
 EngagementKey,SubjectKey []byte
 Identity *sql.DB `json:"-"`
 chain *RewardConfig
}
func sponsoredDigest(v SponsoredCreative)string{
 // Canonical UTF-8 JSON array: exact text and disclosure, bound to policy.
 raw,_:=json.Marshal([]string{"420/SMOKE_SIGNALS/SPONSORED/V1","Sponsored",v.Title,v.Body,v.SponsorLabel,v.Policy})
 sum:=sha256.Sum256(raw);return "0x"+hex.EncodeToString(sum[:])
}
func validSponsoredCreative(v SponsoredCreative)bool{
 if !rewardHash.MatchString(v.ID)||!rewardHash.MatchString(v.Policy){return false}
 for _,s:=range []string{v.Title,v.Body,v.SponsorLabel}{
  if !cleanText(s,500,false)||strings.ContainsAny(s,"<>")||strings.Contains(strings.ToLower(s),"://")||strings.Contains(strings.ToLower(s),"www."){return false}
 }
 return len([]rune(v.Title))<=100&&len([]rune(v.SponsorLabel))<=100
}
func (h *Handler) ConfigureSponsored(c SponsoredConfig)error{return h.ConfigureSponsoredWithRoots(c,nil)}
func (h *Handler) ConfigureSponsoredWithRoots(c SponsoredConfig,roots *x509.CertPool)error{
 if h==nil||h.sponsored!=nil||c.Identity==nil||!rewardEndpoint(c.RPC)||!rewardQuantity.MatchString(c.ChainID)||c.ChainID=="0x0"||!rewardQuantity.MatchString(c.DeploymentBlock)||!rewardHash.MatchString(c.GenesisHash)||!rewardHash.MatchString(c.ApprovalManifest)||(c.SharedHistoryManifest!=""&&!rewardHash.MatchString(c.SharedHistoryManifest))||len(c.EngagementKey)!=32||len(c.SubjectKey)!=32||hmac.Equal(c.SubjectKey,c.EngagementKey)||len(c.SourceCredential)<32||len(c.SourceCredential)>4096||!regexp.MustCompile("^[!-~]+$").MatchString(c.SourceCredential)||len(c.Creative)>32||len(c.CodeSHA256)!=6{return ErrInvalid}
 seen:=map[string]bool{};for _,a:=range []string{c.Campaigns,c.Treasury,c.Proofs,c.Consent,c.Rewards,c.Verifier}{if !rewardAddress.MatchString(a)||seen[a]||a=="0x"+strings.Repeat("0",40)||!regexp.MustCompile("^[0-9a-f]{64}$").MatchString(c.CodeSHA256[a]){return ErrInvalid};seen[a]=true}
 for _,v:=range c.Creative{if !validSponsoredCreative(v)||seen[v.ID]{return ErrInvalid};seen[v.ID]=true}
 c.chain=&RewardConfig{RPC:c.RPC,ChainID:c.ChainID,GenesisHash:c.GenesisHash,DeploymentBlock:c.DeploymentBlock,client:&http.Client{Timeout:5*time.Second,Transport:&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 h.sponsored=&c;return nil
}
func (c *SponsoredConfig) snapshot(ctx context.Context,final bool)(rewardBlock,error){
 r:=c.chain;var chain string;if e:=r.rpc(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=c.ChainID{return rewardBlock{},ErrInvalid}
 g,e:=r.block(ctx,"0x0");if e!=nil||g.Hash!=c.GenesisHash{return rewardBlock{},ErrInvalid}
 tag:="finalized";if !final{tag="latest"}
 // RewardConfig.block requires numeric tags except finalized; pin latest explicitly.
 var b rewardBlock;if e=r.rpc(ctx,"eth_getBlockByNumber",[]any{tag,false},&b);e!=nil||!rewardQuantity.MatchString(b.Number)||!rewardHash.MatchString(b.Hash)||rewardUint(b.Number).Cmp(rewardUint(c.DeploymentBlock))<0{return b,ErrInvalid}
 for addr,digest:=range c.CodeSHA256{var code string;if e=r.rpc(ctx,"eth_getCode",[]any{addr,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code);e!=nil||!strings.HasPrefix(code,"0x"){return b,ErrInvalid};raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0{return b,ErrInvalid};sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=digest{return b,ErrInvalid}}
 for _,link:=range []struct{to,sel,want string}{{c.Verifier,"435d53f2",c.Proofs},{c.Verifier,"cb5697f9",c.Campaigns},{c.Verifier,"b3d3404a",c.Consent},{c.Proofs,"cb5697f9",c.Campaigns},{c.Proofs,"b3d3404a",c.Consent},{c.Campaigns,"2dd10d31",c.Treasury},{c.Treasury,"89f804b6",c.Rewards},{c.Rewards,"435d53f2",c.Proofs},{c.Rewards,"61d027b3",c.Treasury}}{
  w,e:=r.one(ctx,b,link.to,link.sel);if e!=nil||rewardAddr(w)!=link.want{return b,ErrInvalid}
 };if c.SharedHistoryManifest!=""{for _,check:=range []struct{sig,want string;args []string}{{"sharedReady()",sponsoredNum(1),nil},{"historyManifest()",c.SharedHistoryManifest,nil},{"managedVerifier(address)",sponsoredNum(1),[]string{sponsoredWord(c.Verifier)}}}{v,e:=r.one(ctx,b,c.Proofs,storage.EventTopic(check.sig)[2:10],check.args...);if e!=nil||v!=check.want{return b,ErrInvalid}}}else{v,e:=r.one(ctx,b,c.Proofs,storage.EventTopic("sharedReady()")[2:10]);if e==nil&&sponsoredTrue(v){return b,ErrInvalid}}
 return b,nil
}
func SponsoredReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"sponsored_admissions","sponsored_opt_in","sponsored_observations"}{
  var read,ins,del,trunc bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","smoke_signals."+t).Scan(&read,&ins,&del,&trunc)
  if e!=nil{return e};if !read||ins!=(t!="sponsored_admissions")||del!=(t=="sponsored_observations")||trunc{return ErrInvalid}
 }
 for t,cols:=range map[string][]string{"sponsored_admissions":{"subject","campaign","wallet","audience_key","approved_until"},"sponsored_opt_in":{"subject","scope","enabled","revision"},"sponsored_observations":{"engagement","subject","campaign","wallet","revisions","started_at","finished_at","common_engagement","review_commitment"}}{
  for _,col:=range cols{var allowed bool;e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","smoke_signals."+t,col).Scan(&allowed);if e!=nil{return e};if allowed!=(col=="enabled"||col=="revision"||col=="finished_at"||col=="common_engagement"||col=="review_commitment"){return ErrInvalid}}
 };return nil
}
func sponsoredWord(a string)string{return "0x"+strings.Repeat("0",24)+a[2:]}
func sponsoredNum(n int64)string{return fmt.Sprintf("0x%064x",n)}
func sponsoredTrue(s string)bool{return rewardUint(s).Cmp(big.NewInt(1))==0}
type SponsoredView struct {
 Creative SponsoredCreative `json:"creative"`
 Sponsor,Rate,Budget,AccountCap,Funded,Reserved,Paid,Refunded,StartsAt,EndsAt,State string
 Approved,Closed,Eligible,OptedIn,CanObserve bool
}
func(c *SponsoredConfig) creative(id string)(SponsoredCreative,bool){for _,v:=range c.Creative{if v.ID==id{return v,true}};return SponsoredCreative{},false}
func(c *SponsoredConfig) view(ctx context.Context,b rewardBlock,id string)(SponsoredView,error){
 v:=SponsoredView{};creative,ok:=c.creative(id);if !ok{return v,ErrInvalid};v.Creative=creative
 r:=c.chain;w,e:=r.words(ctx,b,c.Campaigns,"6a8b4a32",id);if e!=nil||len(w)!=10||rewardAddr(w[1])!=c.Verifier||w[2]!=sponsoredDigest(creative)||w[3]!=creative.Policy{return v,ErrInvalid}
 v.Sponsor=rewardAddr(w[0]);if v.Sponsor==""{return v,ErrInvalid}
 v.Budget=rewardUint(w[4]).String();v.Rate=rewardUint(w[5]).String();v.AccountCap=rewardUint(w[6]).String();v.StartsAt=rewardUint(w[7]).String();v.EndsAt=rewardUint(w[8]).String();v.State=rewardUint(w[9]).String()
 funds,e:=r.words(ctx,b,c.Treasury,"87af3ae6",id);if e!=nil||len(funds)!=6||rewardAddr(funds[0])!=v.Sponsor{return v,ErrInvalid}
 v.Funded=rewardUint(funds[1]).String();v.Reserved=rewardUint(funds[2]).String();v.Paid=rewardUint(funds[3]).String();v.Refunded=rewardUint(funds[4]).String();v.Closed=sponsoredTrue(funds[5])
 used:=new(big.Int).Add(rewardUint(funds[2]),rewardUint(funds[3]));used.Add(used,rewardUint(funds[4]));if used.Cmp(rewardUint(funds[1]))>0||rewardUint(funds[1]).Cmp(rewardUint(w[4]))>0{return v,ErrInvalid}
 approved,e:=r.one(ctx,b,c.Verifier,"7865c3ad",id);if e!=nil{return v,e};v.Approved=sponsoredTrue(approved);return v,nil
}
// A stable, privately derived central-account commitment is shared by all
// approved placements. Campaign-local admission aliases cannot reset limits.
func sponsoredSubject(key []byte,account string)string{
 m:=hmac.New(sha256.New,key);m.Write([]byte("420/ATTENTION/SUBJECT/V1\x00"+account));return "0x"+hex.EncodeToString(m.Sum(nil))
}
func(c *SponsoredConfig) identity(ctx context.Context,subject string)(string,string,error){
 chain,_:=new(big.Int).SetString(c.ChainID[2:],16);if chain==nil||!chain.IsInt64(){return "","",ErrInvalid}
 tx,e:=c.Identity.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return "","",e};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,`SELECT w.wallet_address,a.id::text,w.kind FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='smoke-signals' AND s.subject_id=$1 AND a.status='active' AND w.unlinked_at IS NULL AND w.chain_id=$2 LIMIT 2`,subject,chain.Int64());if e!=nil{return "","",e};defer rows.Close()
 var wallet,account,kind string;count:=0;for rows.Next(){if e=rows.Scan(&wallet,&account,&kind);e!=nil{return "","",e};count++}
 if rows.Err()!=nil||count!=1||!uuidRE.MatchString(account)||!rewardAddress.MatchString(wallet)||(kind!="eoa"&&kind!="contract"){return "","",ErrInvalid}
 rows.Close();if tx.Commit()!=nil{return "","",ErrInvalid};return wallet,sponsoredSubject(c.SubjectKey,account),nil
}
func(c *SponsoredConfig) wallet(ctx context.Context,subject string)(string,error){w,_,e:=c.identity(ctx,subject);return w,e}
type sponsoredRevision struct{Local,Specific int64; App,Global,Key,Audience string}
func(h *Handler) sponsoredEligibility(ctx context.Context,b rewardBlock,subject,id,wallet string)(sponsoredRevision,error){
 c:=h.sponsored;r:=c.chain;var v sponsoredRevision
 creative,ok:=c.creative(id);if !ok{return v,ErrSignalForbidden}
 e:=h.db.QueryRowContext(ctx,`SELECT a.audience_key,g.revision,s.revision FROM smoke_signals.sponsored_admissions a JOIN smoke_signals.profiles p ON p.subject=a.subject JOIN smoke_signals.sponsored_opt_in g ON g.subject=a.subject AND g.scope='all' JOIN smoke_signals.sponsored_opt_in s ON s.subject=a.subject AND s.scope=a.campaign WHERE a.subject=$1 AND a.campaign=$2 AND a.wallet=$3 AND a.approved_until>clock_timestamp() AND p.status='active' AND smoke_signals.safety_creative_allowed(a.subject,a.campaign,$4) AND g.enabled AND s.enabled`,subject,id,wallet,sponsoredDigest(creative)).Scan(&v.Audience,&v.Local,&v.Specific)
 if e!=nil{return v,e};current,key,e:=c.identity(ctx,subject);if e!=nil||current!=wallet||key!=v.Audience{return v,ErrInvalid};aw:=sponsoredWord(wallet)
 allowed,e:=r.one(ctx,b,c.Verifier,"cd03e43d",id,aw);if e!=nil||!sponsoredTrue(allowed){return v,ErrInvalid}
 a,e:=r.words(ctx,b,c.Verifier,"c639f7e2",aw);if e!=nil||len(a)!=3||!sponsoredTrue(a[0]){return v,ErrInvalid};v.App=a[1]
 g,e:=r.words(ctx,b,c.Consent,"f61864b5",aw);if e!=nil||len(g)!=3||!sponsoredTrue(g[0]){return v,ErrInvalid};v.Global=g[1]
 s,e:=r.words(ctx,b,c.Consent,"9f9f2769",aw,id);if e!=nil||len(s)!=3||!sponsoredTrue(s[0]){return v,ErrInvalid};v.Key=s[1]
 el,e:=r.words(ctx,b,c.Proofs,"b1c14a98",id,aw);if e!=nil||len(el)!=3||el[0]!=v.Audience||!sponsoredTrue(el[2]){return v,ErrInvalid}
 return v,nil
}
func(c *SponsoredConfig) canObserve(ctx context.Context,b rewardBlock,v SponsoredView,wallet string)bool{
 w,e:=c.chain.one(ctx,b,c.Verifier,"ceccc573",v.Creative.ID,sponsoredWord(wallet));if e!=nil||!sponsoredTrue(w){return false}
 earned,e:=c.chain.one(ctx,b,c.Rewards,"21e96251",v.Creative.ID,sponsoredWord(wallet));if e!=nil{return false}
 cap,ok:=new(big.Int).SetString(v.AccountCap,10);rate,ok2:=new(big.Int).SetString(v.Rate,10)
 return ok&&ok2&&new(big.Int).Add(rewardUint(earned),rate).Cmp(cap)<=0
}
func revisionString(v sponsoredRevision)string{b,_:=json.Marshal(v);return string(b)}
func (h *Handler) setSponsoredOptIn(ctx context.Context,subject,scope string,enabled bool)error{
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return e};status,e:=lockAuthor(ctx,tx,subject);if e!=nil||status!="active"&&!(status=="restricted"&&!enabled){return ErrSignalForbidden}
 _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.sponsored_opt_in(subject,scope,enabled,revision) VALUES($1,$2,$3,1) ON CONFLICT(subject,scope) DO UPDATE SET enabled=EXCLUDED.enabled,revision=smoke_signals.sponsored_opt_in.revision+1`,subject,scope,enabled);if e!=nil{return e};return tx.Commit()
}
func(h *Handler) startSponsored(ctx context.Context,subject,id,wallet string,rev sponsoredRevision)(string,error){
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback();if e=socialLock(ctx,tx);e!=nil{return "",e}
 var count int;if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM smoke_signals.sponsored_observations WHERE subject=$1 AND started_at>clock_timestamp()-interval '24 hours' AND (finished_at IS NOT NULL OR started_at>clock_timestamp()-interval '15 minutes')`,subject).Scan(&count);e!=nil||count>=3{return "",ErrInvalid}
 if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM smoke_signals.sponsored_observations WHERE subject=$1 AND campaign=$2 AND started_at>clock_timestamp()-interval '24 hours' AND (finished_at IS NOT NULL OR started_at>clock_timestamp()-interval '15 minutes')`,subject,id).Scan(&count);e!=nil||count!=0{return "",ErrInvalid}
 var nonce [32]byte;if _,e=rand.Read(nonce[:]);e!=nil{return "",e}
 mac:=hmac.New(sha256.New,h.sponsored.EngagementKey);mac.Write([]byte("420/ATTENTION/ENGAGEMENT/V1\x00"));mac.Write(nonce[:]);idKey:="0x"+hex.EncodeToString(mac.Sum(nil))
 _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.sponsored_observations(engagement,subject,campaign,wallet,revisions) VALUES($1,$2,$3,$4,$5)`,idKey,subject,id,wallet,revisionString(rev));if e!=nil{return "",e};if e=tx.Commit();e!=nil{return "",e};return idKey,nil
}
func(h *Handler) finishSponsored(ctx context.Context,subject,id,wallet,engagement string,rev sponsoredRevision)error{
 result,e:=h.db.ExecContext(ctx,`UPDATE smoke_signals.sponsored_observations SET finished_at=clock_timestamp() WHERE engagement=$1 AND subject=$2 AND campaign=$3 AND wallet=$4 AND revisions=$5 AND finished_at IS NULL AND started_at<=clock_timestamp()-interval '15 seconds' AND started_at>clock_timestamp()-interval '15 minutes'`,engagement,subject,id,wallet,revisionString(rev));if e!=nil{return e};n,e:=result.RowsAffected();if e!=nil||n!=1{return ErrInvalid};return nil
}
func PurgeSponsored(ctx context.Context,db *sql.DB)error{_,e:=db.ExecContext(ctx,"DELETE FROM smoke_signals.sponsored_observations WHERE started_at<clock_timestamp()-interval '24 hours'");return e}
func(h *Handler) serveSponsored(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return};ctx:=r.Context();subject,e:=h.auth.Current(ctx,r);if e!=nil{deny(w,401);return};if activeNoticeSubject(ctx,h.db,subject)!=nil{deny(w,403);return}
 c:=h.sponsored
 if path=="sponsored/consent"&&r.Method=="PUT"{var in struct{Scope string;Enabled *bool};if !strict(r,&in)||in.Enabled==nil||(in.Scope!="all"&&!rewardHash.MatchString(in.Scope)){deny(w,400);return};if *in.Enabled&&c==nil{deny(w,503);return};if *in.Enabled&&in.Scope!="all"{if _,ok:=c.creative(in.Scope);!ok{deny(w,404);return}};if h.setSponsoredOptIn(ctx,subject,in.Scope,*in.Enabled)!=nil{deny(w,403);return};reply(w,200,map[string]bool{"updated":true});return}
 if c==nil{if r.Method=="GET"&&path=="sponsored"{reply(w,200,map[string]any{"available":false});return};deny(w,503);return}
 if path=="sponsored"&&r.Method=="GET"{
  wallet,e:=c.wallet(ctx,subject);if e!=nil{reply(w,200,map[string]any{"available":false});return};b,e:=c.snapshot(ctx,true);if e!=nil{reply(w,200,map[string]any{"available":false});return}
  list:=[]SponsoredView{};for _,creative:=range c.Creative{v,e:=c.view(ctx,b,creative.ID);if e!=nil||!v.Approved{continue};var admitted bool;_ = h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.sponsored_admissions WHERE subject=$1 AND campaign=$2 AND wallet=$3 AND approved_until>clock_timestamp())",subject,creative.ID,wallet).Scan(&admitted)
   // Only independently admitted viewers or the sponsor can discover metadata.
   // Creative is withheld until both app scopes and canonical consent are current.
   var safe bool;if e=h.db.QueryRowContext(ctx,"SELECT smoke_signals.safety_creative_allowed($1,$2,$3)",subject,creative.ID,sponsoredDigest(creative)).Scan(&safe);e!=nil||!safe{continue};if !admitted&&v.Sponsor!=wallet{continue};_,e=h.sponsoredEligibility(ctx,b,subject,creative.ID,wallet);v.Eligible=e==nil
   _ = h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.sponsored_opt_in WHERE subject=$1 AND scope=$2 AND enabled)",subject,creative.ID).Scan(&v.OptedIn)
   if v.Eligible {v.CanObserve=c.canObserve(ctx,b,v,wallet)}
   if (!v.Eligible||!v.CanObserve)&&v.Sponsor!=wallet{v.Creative.Title="";v.Creative.Body="";v.Creative.SponsorLabel=""}
   list=append(list,v)
  };if c.chain.unchanged(ctx,b)!=nil{reply(w,200,map[string]any{"available":false});return}
  history,e:=c.history(ctx,b,wallet);if e!=nil{reply(w,200,map[string]any{"available":false});return}
  var opted bool;_ = h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.sponsored_opt_in WHERE subject=$1 AND scope='all' AND enabled)",subject).Scan(&opted)
  reply(w,200,map[string]any{"available":true,"optedIn":opted,"history":history,"wallet":wallet,"chainId":c.ChainID,"verifier":c.Verifier,"consent":c.Consent,"campaigns":c.Campaigns,"treasury":c.Treasury,"rewards":c.Rewards,"items":list});return
 }
 if r.Method=="POST"&&(path=="sponsored/start"||path=="sponsored/finish"){
  var in struct{Campaign,Engagement string};if !strict(r,&in)||!rewardHash.MatchString(in.Campaign){deny(w,400);return};wallet,e:=c.wallet(ctx,subject);if e!=nil{deny(w,403);return};b,e:=c.snapshot(ctx,false);if e!=nil{deny(w,503);return};v,e:=c.view(ctx,b,in.Campaign);if e!=nil||!v.Approved||v.State!="2"||v.Closed||v.Funded!=v.Budget{deny(w,403);return}
  rev,e:=h.sponsoredEligibility(ctx,b,subject,in.Campaign,wallet);if e!=nil{deny(w,403);return}
  if path=="sponsored/start"{if !c.canObserve(ctx,b,v,wallet){deny(w,403);return};if in.Engagement!=""{deny(w,400);return};key,e:=h.startSponsored(ctx,subject,in.Campaign,wallet,rev);if e!=nil{deny(w,403);return};reply(w,200,map[string]any{"engagement":key,"minimumSeconds":15});return}
  if !rewardHash.MatchString(in.Engagement)||h.finishSponsored(ctx,subject,in.Campaign,wallet,in.Engagement,rev)!=nil{deny(w,403);return};reply(w,200,map[string]string{"state":"independent-review-required","engagement":in.Engagement});return
 };deny(w,405)
}
// Authorized independent operator retrieves a completed observation only after
// revalidating the current identity, creative, consent and audience revision.
// No caller-supplied wallet, amount, timestamp or evidence is accepted.
func(h *Handler) serveSponsoredProof(w http.ResponseWriter,r *http.Request){
 c:=h.sponsored;if c==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||!hmac.Equal([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+c.SourceCredential)){deny(w,403);return}
 var in struct{Engagement,ReviewCommitment,ObservationID string;Reviewed bool};if !strict(r,&in)||!in.Reviewed||!rewardHash.MatchString(in.Engagement)||!rewardHash.MatchString(in.ReviewCommitment){deny(w,400);return}
 ctx:=r.Context();var subject,id,wallet,record string;var observed time.Time
 e:=h.db.QueryRowContext(ctx,`SELECT subject,campaign,wallet,revisions,finished_at FROM smoke_signals.sponsored_observations WHERE engagement=$1 AND finished_at IS NOT NULL AND finished_at>clock_timestamp()-interval '15 minutes'`,in.Engagement).Scan(&subject,&id,&wallet,&record,&observed);if e!=nil{deny(w,403);return}
 current,e:=c.wallet(ctx,subject);if e!=nil||wallet!=current{deny(w,403);return};b,e:=c.snapshot(ctx,false);if e!=nil{deny(w,503);return}
 v,e:=c.view(ctx,b,id);if e!=nil||!v.Approved||v.State!="2"||v.Closed||v.Funded!=v.Budget||!c.canObserve(ctx,b,v,wallet){deny(w,403);return};rev,e:=h.sponsoredEligibility(ctx,b,subject,id,wallet);if e!=nil||revisionString(rev)!=record{deny(w,403);return}
 engagement:=in.Engagement
 if c.SharedHistoryManifest!=""{
  if !rewardHash.MatchString(in.ObservationID){deny(w,400);return}
  mac:=hmac.New(sha256.New,c.EngagementKey);mac.Write([]byte("420/ATTENTION/ENGAGEMENT/V1\x00"+in.ObservationID));engagement="0x"+hex.EncodeToString(mac.Sum(nil))
  result,e:=h.db.ExecContext(ctx,`UPDATE smoke_signals.sponsored_observations SET common_engagement=$2,review_commitment=$3 WHERE engagement=$1 AND finished_at>clock_timestamp()-interval '15 minutes' AND (common_engagement IS NULL OR (common_engagement=$2 AND review_commitment=$3))`,in.Engagement,engagement,in.ReviewCommitment)
  if e!=nil{deny(w,403);return};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,403);return}
 }else if in.ObservationID!=""{deny(w,400);return}
 // Opaque keyed commitment; no private telemetry on-chain. The operator must
 // independently accept the observation before submitting this Wallet intent.
 mac:=hmac.New(sha256.New,c.EngagementKey);mac.Write([]byte("420/ATTENTION/EVIDENCE/V1\x00"+engagement+record+sponsoredDigest(v.Creative)+in.ReviewCommitment));evidence:="0x"+hex.EncodeToString(mac.Sum(nil))
 args:=[]string{id,sponsoredWord(wallet),rev.Audience,sponsoredNum(observed.Unix()),engagement,evidence,rev.Key,rev.App,rev.Global};data:="0xe29cfa87";for _,a:=range args{data+=a[2:]}
 if c.chain.unchanged(ctx,b)!=nil{deny(w,503);return};reply(w,200,map[string]any{"chainId":c.ChainID,"to":c.Verifier,"data":data,"value":"0x0","requiresIndependentReview":true})
}

type SponsoredReward struct{ID,Campaign,Amount,State,Account,Tx string}
func(c *SponsoredConfig) history(ctx context.Context,b rewardBlock,wallet string)([]SponsoredReward,error){
 out:=[]SponsoredReward{};if len(c.Creative)==0{return out,nil};ids:=[]string{};for _,v:=range c.Creative{ids=append(ids,v.ID)}
 logs,e:=c.chain.logs(ctx,b,c.Rewards,[]any{"0x97ff2bdcd1c624bbfe95fd59fe44435d0c239e76394111b21fb2f5910fbae5b7",nil,ids,sponsoredWord(wallet)});if e!=nil{return nil,e};seen:=map[string]bool{}
 for _,l:=range logs{
  if len(l.Topics)!=4||l.Topics[0]!="0x97ff2bdcd1c624bbfe95fd59fe44435d0c239e76394111b21fb2f5910fbae5b7"||l.Topics[3]!=sponsoredWord(wallet)||seen[l.Topics[1]]{return nil,ErrInvalid}
  if _,ok:=c.creative(l.Topics[2]);!ok{return nil,ErrInvalid};seen[l.Topics[1]]=true
  w,e:=c.chain.words(ctx,b,c.Rewards,"8d6f4b97",l.Topics[1]);if e!=nil||len(w)!=5||w[0]!=l.Topics[2]||w[2]!=l.Topics[3]||l.Data!=w[3]+w[1][2:]{return nil,ErrInvalid}
  p,e:=c.chain.words(ctx,b,c.Proofs,"bcfb013f",w[1]);if e!=nil||len(p)!=7||p[0]!=w[0]||p[1]!=w[2]||rewardAddr(p[2])!=c.Verifier||!sponsoredTrue(p[4])||!sponsoredTrue(p[6]){return nil,ErrInvalid}
  state:="reserved";if rewardUint(w[4]).Cmp(big.NewInt(2))==0{state="paid"}else if !sponsoredTrue(w[4]){return nil,ErrInvalid}
  out=append(out,SponsoredReward{ID:l.Topics[1],Campaign:w[0],Amount:rewardUint(w[3]).String(),State:state,Account:wallet,Tx:l.TransactionHash})
 };if c.chain.unchanged(ctx,b)!=nil{return nil,ErrInvalid};return out,nil
}
