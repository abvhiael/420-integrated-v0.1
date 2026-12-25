package shutterbud

import (
 "context"
 "bytes"
 "image/png"
 "strconv"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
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

// Creative consists of inert first-party normalized visual media and text. No HTML, remote URLs, scripts,
// tracking pixels, audience attributes or advertiser-origin requests.
type SponsoredFrame struct { MIME string `json:"mime"`; Alt string `json:"alt"`; Digest string `json:"digest"`; Captions string `json:"captions,omitempty"`; Data []byte `json:"-"` }
type SponsoredAsset struct { MIME string; Alt string; Captions string; Digest string; Data []byte }
type SponsoredCreative struct {
 ID string `json:"id"`
 Title string `json:"title"`
 Body string `json:"body"`
 SponsorLabel string `json:"sponsorLabel"`
 Policy string `json:"policy"`
 Kind string `json:"kind"`
 Frames []SponsoredFrame `json:"frames,omitempty"`
}
type SponsoredConfig struct {
 RPC,ChainID,GenesisHash,DeploymentBlock,ApprovalManifest,HistoryManifest string
 Campaigns,Treasury,Proofs,Consent,Rewards,Verifier string
 CodeSHA256 map[string]string
 Creative []SponsoredCreative
 Assets map[string][]SponsoredAsset
 HTTP *http.Client `json:"-"`
 SourceCredential string
 EngagementKey []byte
 Identity WalletBindingClient `json:"-"`
 chain *RewardConfig
}
func SponsoredDigest(v SponsoredCreative)string{
 // Canonical UTF-8 JSON array: exact text and disclosure, bound to policy.
 parts:=[]string{"420/SHUTTERBUD/SPONSORED/V1","Sponsored",v.Kind,v.Title,v.Body,v.SponsorLabel,v.Policy};for _,f:=range v.Frames{parts=append(parts,f.MIME,f.Alt,f.Digest,f.Captions)};raw,_:=json.Marshal(parts)
 sum:=sha256.Sum256(raw);return "0x"+hex.EncodeToString(sum[:])
}
func validSponsoredCreative(v SponsoredCreative)bool{
 if !rewardHash.MatchString(v.ID)||!rewardHash.MatchString(v.Policy){return false}
 for _,s:=range []string{v.Title,v.Body,v.SponsorLabel}{
  if strings.TrimSpace(s)==""||!textOK(s,500,false)||strings.ContainsAny(s,"<>")||strings.Contains(strings.ToLower(s),"://")||strings.Contains(strings.ToLower(s),"www."){return false}
 }
 if len([]rune(v.Title))>100||len([]rune(v.SponsorLabel))>100{return false}
 switch v.Kind{case "PHOTO":if len(v.Frames)!=1||v.Frames[0].MIME!="image/png"{return false};case "CAROUSEL":if len(v.Frames)<2||len(v.Frames)>10{return false};case "REEL":if len(v.Frames)!=1||v.Frames[0].MIME!="video/webm"{return false};case "STORY":if len(v.Frames)<1||len(v.Frames)>10{return false};default:return false}
 for _,f:=range v.Frames{if !textOK(f.Alt,500,false)||strings.TrimSpace(f.Alt)==""||!rewardHash.MatchString(f.Digest)||(f.MIME!="image/png"&&f.MIME!="video/webm")||v.Kind=="CAROUSEL"&&f.MIME!="image/png"{return false}}
 return true
}
func (h *Handler) ConfigureSponsored(c SponsoredConfig)error{return h.ConfigureSponsoredWithRoots(c,nil)}
func (h *Handler) ConfigureSponsoredWithRoots(c SponsoredConfig,roots *x509.CertPool)error{
 if h==nil||h.sponsored!=nil||!c.Identity.valid()||!rewardEndpoint(c.RPC)||!rewardQuantity.MatchString(c.ChainID)||c.ChainID=="0x0"||!rewardQuantity.MatchString(c.DeploymentBlock)||!rewardHash.MatchString(c.GenesisHash)||!rewardHash.MatchString(c.ApprovalManifest)||!rewardHash.MatchString(c.HistoryManifest)||len(c.EngagementKey)!=32||len(c.SourceCredential)<32||len(c.SourceCredential)>4096||!regexp.MustCompile("^[!-~]+$").MatchString(c.SourceCredential)||len(c.Creative)>8||len(c.CodeSHA256)!=6{return ErrInvalid}
 seen:=map[string]bool{};for _,a:=range []string{c.Campaigns,c.Treasury,c.Proofs,c.Consent,c.Rewards,c.Verifier}{if !rewardAddress.MatchString(a)||seen[a]||a=="0x"+strings.Repeat("0",40)||!regexp.MustCompile("^[0-9a-f]{64}$").MatchString(c.CodeSHA256[a]){return ErrInvalid};seen[a]=true}
 total:=0;creatives:=make([]SponsoredCreative,len(c.Creative))
 for i,v:=range c.Creative{
  if seen[v.ID]||len(v.Frames)!=0||len(c.Assets[v.ID])>10{return ErrInvalid};seen[v.ID]=true
  for _,a:=range c.Assets[v.ID]{total+=len(a.Data);if total>64*1024*1024||len(a.Data)==0{return ErrInvalid}
   if !rewardHash.MatchString(a.Digest){return ErrInvalid}
   digest:=sha256.Sum256(a.Data);if "0x"+hex.EncodeToString(digest[:])!=a.Digest{return ErrInvalid}
   if _,e:=prepareSponsoredAsset(context.Background(),v.Kind,a);e!=nil{return e}
   v.Frames=append(v.Frames,SponsoredFrame{MIME:a.MIME,Alt:a.Alt,Captions:a.Captions,Digest:a.Digest,Data:append([]byte(nil),a.Data...)})
  }
  if !validSponsoredCreative(v){return ErrInvalid};creatives[i]=v
 };c.Creative=creatives;c.Assets=nil
 pins:=map[string]string{};for a,v:=range c.CodeSHA256{pins[a]=v};c.CodeSHA256=pins;c.EngagementKey=append([]byte(nil),c.EngagementKey...)
 c.chain=&RewardConfig{RPC:c.RPC,ChainID:c.ChainID,GenesisHash:c.GenesisHash,DeploymentBlock:c.DeploymentBlock,client:&http.Client{Timeout:5*time.Second,Transport:&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 if c.HTTP!=nil{cl:=*c.HTTP;cl.Timeout=5*time.Second;cl.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse};cl.Jar=nil;c.chain.client=&cl}
 h.sponsored=&c;return nil
}
func (c *SponsoredConfig) snapshot(ctx context.Context,final bool)(rewardBlock,error){
 r:=c.chain;var chain string;if e:=r.rpc(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=c.ChainID{return rewardBlock{},ErrInvalid}
 g,e:=r.block(ctx,"0x0");if e!=nil||g.Hash!=c.GenesisHash{return rewardBlock{},ErrInvalid}
 tag:="finalized";if !final{tag="latest"}
 // RewardConfig.block requires numeric tags except finalized; pin latest explicitly.
 var b rewardBlock;if e=r.rpc(ctx,"eth_getBlockByNumber",[]any{tag,false},&b);e!=nil||!rewardQuantity.MatchString(b.Number)||!rewardHash.MatchString(b.Hash)||rewardUint(b.Number).Cmp(rewardUint(c.DeploymentBlock))<0{return b,ErrInvalid}
 for addr,digest:=range c.CodeSHA256{var code string;if e=r.rpc(ctx,"eth_getCode",[]any{addr,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code);e!=nil||!strings.HasPrefix(code,"0x"){return b,ErrInvalid};raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0{return b,ErrInvalid};sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=digest{return b,ErrInvalid}}
 for _,link:=range []struct{to,sel,want string}{{c.Verifier,rewardSelector("proofs()"),c.Proofs},{c.Verifier,rewardSelector("campaigns()"),c.Campaigns},{c.Verifier,rewardSelector("consent()"),c.Consent},{c.Proofs,rewardSelector("campaigns()"),c.Campaigns},{c.Proofs,rewardSelector("consent()"),c.Consent},{c.Campaigns,rewardSelector("attentionTreasury()"),c.Treasury},{c.Treasury,rewardSelector("rewardRegistry()"),c.Rewards},{c.Rewards,rewardSelector("proofs()"),c.Proofs},{c.Rewards,rewardSelector("treasury()"),c.Treasury}}{
  w,e:=r.one(ctx,b,link.to,link.sel);if e!=nil||rewardAddr(w)!=link.want{return b,ErrInvalid}
 };for _,check:=range []struct{sel,want string;args []string}{{rewardSelector("sharedReady()"),sponsoredNum(1),nil},{rewardSelector("historyManifest()"),c.HistoryManifest,nil},{rewardSelector("managedVerifier(address)"),sponsoredNum(1),[]string{sponsoredWord(c.Verifier)}}}{v,e:=r.one(ctx,b,c.Proofs,check.sel,check.args...);if e!=nil||v!=check.want{return b,ErrInvalid}};return b,nil
}
func SponsoredReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"sponsored_admissions","sponsored_opt_in","sponsored_observations"}{
  var read,ins,del,trunc bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+t).Scan(&read,&ins,&del,&trunc)
  if e!=nil{return e};if !read||ins!=(t!="sponsored_admissions")||del!=(t=="sponsored_observations")||trunc{return ErrInvalid}
 }
 for t,cols:=range map[string][]string{"sponsored_admissions":{"subject","campaign","wallet","audience_key","approved_until","policy","adult_verified","jurisdiction_approved","revision"},"sponsored_opt_in":{"subject","scope","enabled","revision"},"sponsored_observations":{"engagement","subject","campaign","wallet","revisions","started_at","finished_at","cancelled","canonical_engagement","review_commitment","last_sample_at","foreground_ms","seen_mask"}}{
  for _,col:=range cols{var allowed bool;e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+t,col).Scan(&allowed);if e!=nil{return e};if allowed!=(col=="enabled"||(col=="revision"&&t=="sponsored_opt_in")||col=="finished_at"||col=="cancelled"||col=="canonical_engagement"||col=="review_commitment"||col=="last_sample_at"||col=="foreground_ms"||col=="seen_mask"){return ErrInvalid}}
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
 r:=c.chain;w,e:=r.words(ctx,b,c.Campaigns,rewardSelector("campaign(bytes32)"),id);if e!=nil||len(w)!=10||rewardAddr(w[1])!=c.Verifier||w[2]!=SponsoredDigest(creative)||w[3]!=creative.Policy{return v,ErrInvalid}
 v.Sponsor=rewardAddr(w[0]);if v.Sponsor==""||v.Sponsor=="0x"+strings.Repeat("0",40){return v,ErrInvalid}
 v.Budget=rewardUint(w[4]).String();v.Rate=rewardUint(w[5]).String();v.AccountCap=rewardUint(w[6]).String();v.StartsAt=rewardUint(w[7]).String();v.EndsAt=rewardUint(w[8]).String();v.State=rewardUint(w[9]).String()
 funds,e:=r.words(ctx,b,c.Treasury,rewardSelector("campaignFunds(bytes32)"),id);if e!=nil||len(funds)!=6||rewardAddr(funds[0])!=v.Sponsor{return v,ErrInvalid}
 v.Funded=rewardUint(funds[1]).String();v.Reserved=rewardUint(funds[2]).String();v.Paid=rewardUint(funds[3]).String();v.Refunded=rewardUint(funds[4]).String();v.Closed=sponsoredTrue(funds[5])
 used:=new(big.Int).Add(rewardUint(funds[2]),rewardUint(funds[3]));used.Add(used,rewardUint(funds[4]));if used.Cmp(rewardUint(funds[1]))>0||rewardUint(funds[1]).Cmp(rewardUint(w[4]))>0{return v,ErrInvalid}
 approved,e:=r.one(ctx,b,c.Verifier,rewardSelector("approved(bytes32)"),id);if e!=nil{return v,e};v.Approved=sponsoredTrue(approved);return v,nil
}
// A stable, privately derived central-account commitment is shared by all
// approved placements. Campaign-local admission aliases cannot reset limits.
func(c *SponsoredConfig) identity(ctx context.Context,subject string)(string,string,error){return c.Identity.Resolve(ctx,subject,c.ChainID)}
func(c *SponsoredConfig) wallet(ctx context.Context,subject string)(string,error){w,_,e:=c.identity(ctx,subject);return w,e}
type sponsoredRevision struct{Local,Specific,Admission int64; App,Global,Key,Audience,CampaignRevision,EligibleAt string}
func(h *Handler) sponsoredEligibility(ctx context.Context,b rewardBlock,subject,id,wallet string)(sponsoredRevision,error){
 c:=h.sponsored;r:=c.chain;var v sponsoredRevision
 creative,ok:=c.creative(id);if !ok{return v,errDenied}
 e:=h.db.QueryRowContext(ctx,`SELECT a.audience_key,g.revision,s.revision,a.revision FROM shutterbud.sponsored_admissions a JOIN shutterbud.profiles p ON p.subject=a.subject JOIN shutterbud.sponsored_opt_in g ON g.subject=a.subject AND g.scope='all' JOIN shutterbud.sponsored_opt_in s ON s.subject=a.subject AND s.scope=a.campaign WHERE a.subject=$1 AND a.campaign=$2 AND a.wallet=$3 AND a.approved_until>clock_timestamp() AND p.status='active' AND NOT shutterbud.safety_hidden('account',p.subject) AND a.policy=$4 AND a.adult_verified AND a.jurisdiction_approved AND g.enabled AND s.enabled`,subject,id,wallet,creative.Policy).Scan(&v.Audience,&v.Local,&v.Specific,&v.Admission)
 if e!=nil{return v,e};current,key,e:=c.identity(ctx,subject);if e!=nil||current!=wallet||key!=v.Audience{return v,ErrInvalid};aw:=sponsoredWord(wallet)
 allowed,e:=r.one(ctx,b,c.Verifier,rewardSelector("allowed(bytes32,address)"),id,aw);if e!=nil||!sponsoredTrue(allowed){return v,ErrInvalid}
 a,e:=r.words(ctx,b,c.Verifier,rewardSelector("appConsent(address)"),aw);if e!=nil||len(a)!=3||!sponsoredTrue(a[0]){return v,ErrInvalid};v.App=a[1]
 g,e:=r.words(ctx,b,c.Consent,rewardSelector("globalConsent(address)"),aw);if e!=nil||len(g)!=3||!sponsoredTrue(g[0]){return v,ErrInvalid};v.Global=g[1]
 s,e:=r.words(ctx,b,c.Consent,rewardSelector("campaignConsent(address,bytes32)"),aw,id);if e!=nil||len(s)!=3||!sponsoredTrue(s[0]){return v,ErrInvalid};effective,e:=r.words(ctx,b,c.Consent,rewardSelector("effectiveConsent(address,bytes32)"),aw,id);if e!=nil||len(effective)!=3||!sponsoredTrue(effective[0]){return v,ErrInvalid};v.Key=effective[1];v.CampaignRevision=s[1]
 el,e:=r.words(ctx,b,c.Proofs,rewardSelector("eligibility(bytes32,address)"),id,aw);if e!=nil||len(el)!=3||el[0]!=v.Audience||!sponsoredTrue(el[2]){return v,ErrInvalid};v.EligibleAt=el[1];independent,e:=r.one(ctx,b,c.Proofs,rewardSelector("independentlyAdmitted(bytes32,address)"),id,aw);if e!=nil||!sponsoredTrue(independent){return v,ErrInvalid}
 return v,nil
}
func(c *SponsoredConfig) canObserve(ctx context.Context,b rewardBlock,v SponsoredView,wallet string)bool{
 w,e:=c.chain.one(ctx,b,c.Verifier,rewardSelector("ready(bytes32,address)"),v.Creative.ID,sponsoredWord(wallet));if e!=nil||!sponsoredTrue(w){return false}
 earned,e:=c.chain.one(ctx,b,c.Rewards,rewardSelector("earnedByCampaign(bytes32,address)"),v.Creative.ID,sponsoredWord(wallet));if e!=nil{return false}
 cap,ok:=new(big.Int).SetString(v.AccountCap,10);rate,ok2:=new(big.Int).SetString(v.Rate,10)
 return ok&&ok2&&new(big.Int).Add(rewardUint(earned),rate).Cmp(cap)<=0
}
func revisionString(v sponsoredRevision)string{b,_:=json.Marshal(v);return string(b)}
func (h *Handler) setSponsoredOptIn(ctx context.Context,subject,scope string,enabled bool)error{
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,subject);e!=nil{return e}
 _,e=tx.ExecContext(ctx,`INSERT INTO shutterbud.sponsored_opt_in(subject,scope,enabled,revision) VALUES($1,$2,$3,1) ON CONFLICT(subject,scope) DO UPDATE SET enabled=EXCLUDED.enabled,revision=shutterbud.sponsored_opt_in.revision+1`,subject,scope,enabled);if e!=nil{return e};return tx.Commit()
}
func(h *Handler) startSponsored(ctx context.Context,subject,id,wallet string,rev sponsoredRevision)(string,error){
 tx,e:=socialTx(ctx,h.db);if e!=nil{return "",e};defer tx.Rollback();
 // Admission and consent are checked again under the application transaction.
 var allowed bool
 if e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM shutterbud.sponsored_admissions a JOIN shutterbud.profiles p ON p.subject=a.subject JOIN shutterbud.sponsored_opt_in g ON g.subject=a.subject AND g.scope='all' JOIN shutterbud.sponsored_opt_in s ON s.subject=a.subject AND s.scope=a.campaign WHERE a.subject=$1 AND a.campaign=$2 AND a.wallet=$3 AND a.audience_key=$4 AND a.revision=$5 AND g.revision=$6 AND s.revision=$7 AND a.adult_verified AND a.jurisdiction_approved AND a.approved_until>clock_timestamp() AND p.status='active' AND NOT shutterbud.safety_hidden('account',p.subject) AND g.enabled AND s.enabled)`,subject,id,wallet,rev.Audience,rev.Admission,rev.Local,rev.Specific).Scan(&allowed);e!=nil||!allowed{return "",ErrInvalid}
 // Count against stable audience identity as well as local account and wallet.
 // An abandoned/cancelled attempt still consumes the bounded start allowance;
 // simultaneous viewing windows cannot be used to farm several campaigns.
 var count,attempts,completed,open int
 if e=tx.QueryRowContext(ctx,`SELECT count(*),count(*) FILTER(WHERE NOT cancelled AND finished_at IS NOT NULL),count(*) FILTER(WHERE NOT cancelled AND finished_at IS NULL AND started_at>clock_timestamp()-interval '15 minutes') FROM shutterbud.sponsored_observations WHERE (subject=$1 OR wallet=$2 OR revisions::jsonb->>'Audience'=$3) AND started_at>clock_timestamp()-interval '24 hours'`,subject,wallet,rev.Audience).Scan(&attempts,&completed,&open);e!=nil||attempts>=12||completed>=3||open!=0{return "",ErrInvalid}
 if e=tx.QueryRowContext(ctx,`SELECT count(*) FROM shutterbud.sponsored_observations WHERE (subject=$1 OR wallet=$3 OR revisions::jsonb->>'Audience'=$4) AND campaign=$2 AND started_at>clock_timestamp()-interval '24 hours' AND NOT cancelled AND (finished_at IS NOT NULL OR started_at>clock_timestamp()-interval '15 minutes')`,subject,id,wallet,rev.Audience).Scan(&count);e!=nil||count!=0{return "",ErrInvalid}
 var nonce [32]byte;if _,e=rand.Read(nonce[:]);e!=nil{return "",e}
 mac:=hmac.New(sha256.New,h.sponsored.EngagementKey);mac.Write([]byte("420/ATTENTION/ENGAGEMENT/V1\x00"));mac.Write(nonce[:]);idKey:="0x"+hex.EncodeToString(mac.Sum(nil))
 _,e=tx.ExecContext(ctx,`INSERT INTO shutterbud.sponsored_observations(engagement,subject,campaign,wallet,revisions) VALUES($1,$2,$3,$4,$5)`,idKey,subject,id,wallet,revisionString(rev));if e!=nil{return "",e};if e=tx.Commit();e!=nil{return "",e};return idKey,nil
}
func(h *Handler) finishSponsored(ctx context.Context,subject,id,wallet,engagement string,rev sponsoredRevision,mask int)error{
 result,e:=h.db.ExecContext(ctx,`UPDATE shutterbud.sponsored_observations o SET finished_at=clock_timestamp() WHERE engagement=$1 AND subject=$2 AND campaign=$3 AND wallet=$4 AND revisions=$5 AND NOT cancelled AND finished_at IS NULL AND started_at<=clock_timestamp()-interval '15 seconds' AND started_at>clock_timestamp()-interval '15 minutes' AND foreground_ms>=15000 AND seen_mask=$6 AND last_sample_at>clock_timestamp()-interval '4 seconds' AND EXISTS(SELECT 1 FROM shutterbud.sponsored_admissions a JOIN shutterbud.profiles p ON p.subject=a.subject JOIN shutterbud.sponsored_opt_in g ON g.subject=a.subject AND g.scope='all' JOIN shutterbud.sponsored_opt_in s ON s.subject=a.subject AND s.scope=a.campaign WHERE a.subject=o.subject AND a.campaign=o.campaign AND a.wallet=o.wallet AND a.audience_key=o.revisions::jsonb->>'Audience' AND a.adult_verified AND a.jurisdiction_approved AND a.approved_until>clock_timestamp() AND a.revision=(o.revisions::jsonb->>'Admission')::bigint AND g.enabled AND s.enabled AND g.revision=(o.revisions::jsonb->>'Local')::bigint AND s.revision=(o.revisions::jsonb->>'Specific')::bigint AND p.status='active' AND NOT shutterbud.safety_hidden('account',p.subject))`,engagement,subject,id,wallet,revisionString(rev),mask);if e!=nil{return e};n,e:=result.RowsAffected();if e!=nil||n!=1{return ErrInvalid};return nil
}
func PurgeSponsored(ctx context.Context,db *sql.DB)error{_,e:=db.ExecContext(ctx,"DELETE FROM shutterbud.sponsored_observations WHERE engagement IN (SELECT engagement FROM shutterbud.sponsored_observations WHERE started_at<=clock_timestamp()-interval '24 hours' LIMIT 500)");return e}
func(h *Handler) serveSponsored(w http.ResponseWriter,r *http.Request,ctx context.Context,subject,path string){
 if r.URL.RawQuery!=""{deny(w,400);return};if active(ctx,h.db,subject)!=nil{deny(w,403);return}
 c:=h.sponsored
 if strings.HasPrefix(path,"sponsored/media/")&&(r.Method=="GET"||r.Method=="HEAD"){h.serveSponsoredMedia(w,r,ctx,subject,strings.TrimPrefix(path,"sponsored/media/"));return}
 if path=="sponsored/consent"&&r.Method=="PUT"{var in struct{Scope string;Enabled *bool};if !strict(w,r,&in)||in.Enabled==nil||(in.Scope!="all"&&!rewardHash.MatchString(in.Scope)){deny(w,400);return};if *in.Enabled&&c==nil{deny(w,503);return};if *in.Enabled&&in.Scope!="all"{if _,ok:=c.creative(in.Scope);!ok{deny(w,404);return}};if h.setSponsoredOptIn(ctx,subject,in.Scope,*in.Enabled)!=nil{deny(w,403);return};reply(w,200,map[string]bool{"updated":true});return}
 if c==nil{if r.Method=="GET"&&path=="sponsored"{reply(w,200,map[string]any{"available":false});return};deny(w,503);return}
 if path=="sponsored"&&r.Method=="GET"{
  wallet,e:=c.wallet(ctx,subject);if e!=nil{reply(w,200,map[string]any{"available":false});return};b,e:=c.snapshot(ctx,false);if e!=nil{reply(w,200,map[string]any{"available":false});return}
  list:=[]SponsoredView{};for _,creative:=range c.Creative{v,e:=c.view(ctx,b,creative.ID);if e!=nil||(!v.Approved&&v.Sponsor!=wallet){continue};var admitted bool;_ = h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.sponsored_admissions WHERE subject=$1 AND campaign=$2 AND wallet=$3 AND policy=$4 AND adult_verified AND jurisdiction_approved AND approved_until>clock_timestamp() AND NOT shutterbud.safety_hidden('account',subject))",subject,creative.ID,wallet,creative.Policy).Scan(&admitted)
   // Only independently admitted viewers or the sponsor can discover metadata.
   // Creative is withheld until both app scopes and canonical consent are current.
   if !admitted&&v.Sponsor!=wallet{continue};_,e=h.sponsoredEligibility(ctx,b,subject,creative.ID,wallet);v.Eligible=e==nil
   _ = h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.sponsored_opt_in WHERE subject=$1 AND scope=$2 AND enabled)",subject,creative.ID).Scan(&v.OptedIn)
   if v.Eligible {v.CanObserve=c.canObserve(ctx,b,v,wallet)}
   if !v.Eligible||!v.CanObserve{v.Creative.Title="";v.Creative.Body="";v.Creative.SponsorLabel="";v.Creative.Frames=nil}
   list=append(list,v)
  };if c.chain.unchanged(ctx,b)!=nil{reply(w,200,map[string]any{"available":false});return}
  final,e:=c.snapshot(ctx,true);if e!=nil{reply(w,200,map[string]any{"available":false});return};history,e:=c.history(ctx,final,wallet);if e!=nil{reply(w,200,map[string]any{"available":false});return}
  var opted bool;_ = h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.sponsored_opt_in WHERE subject=$1 AND scope='all' AND enabled)",subject).Scan(&opted)
  limits:=map[string]string{};for _,name:=range []string{"maxRate","maxAccount","maxBudget"}{x,e:=c.chain.one(ctx,b,c.Verifier,rewardSelector(name+"()"));if e!=nil{deny(w,503);return};limits[name]=rewardUint(x).String()}
  reply(w,200,map[string]any{"available":true,"limits":limits,"optedIn":opted,"history":history,"wallet":wallet,"chainId":c.ChainID,"genesisHash":c.GenesisHash,"codeSHA256":c.CodeSHA256,"verifier":c.Verifier,"consent":c.Consent,"campaigns":c.Campaigns,"treasury":c.Treasury,"rewards":c.Rewards,"items":list});return
 }
 if r.Method=="POST"&&path=="sponsored/sample"{
  var in struct{Campaign,Engagement string;Slot int};if !strict(w,r,&in)||!rewardHash.MatchString(in.Campaign)||!rewardHash.MatchString(in.Engagement){deny(w,400);return}
  creative,ok:=c.creative(in.Campaign);if !ok||in.Slot<0||in.Slot>=len(creative.Frames){deny(w,400);return}
  wallet,key,e:=c.identity(ctx,subject);if e!=nil{deny(w,403);return}
  result,e:=h.db.ExecContext(ctx,`UPDATE shutterbud.sponsored_observations o SET foreground_ms=foreground_ms+CASE WHEN last_sample_at IS NULL THEN 0 ELSE LEAST(4000,extract(epoch FROM (clock_timestamp()-last_sample_at))*1000)::integer END,last_sample_at=clock_timestamp(),seen_mask=seen_mask|$5 WHERE engagement=$1 AND subject=$2 AND campaign=$3 AND wallet=$4 AND NOT cancelled AND finished_at IS NULL AND started_at>clock_timestamp()-interval '15 minutes' AND (last_sample_at IS NULL AND started_at>clock_timestamp()-interval '4 seconds' OR last_sample_at<=clock_timestamp()-interval '1 second' AND last_sample_at>clock_timestamp()-interval '4 seconds') AND EXISTS(SELECT 1 FROM shutterbud.sponsored_admissions a JOIN shutterbud.sponsored_opt_in g ON g.subject=a.subject AND g.scope='all' JOIN shutterbud.sponsored_opt_in s ON s.subject=a.subject AND s.scope=a.campaign WHERE a.subject=o.subject AND a.campaign=o.campaign AND a.wallet=o.wallet AND a.audience_key=$6 AND a.adult_verified AND a.jurisdiction_approved AND a.policy=$7 AND a.approved_until>clock_timestamp() AND a.revision=(o.revisions::jsonb->>'Admission')::bigint AND g.enabled AND s.enabled AND g.revision=(o.revisions::jsonb->>'Local')::bigint AND s.revision=(o.revisions::jsonb->>'Specific')::bigint)`,in.Engagement,subject,in.Campaign,wallet,1<<in.Slot,key,creative.Policy)
  if e!=nil{deny(w,403);return};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,403);return};reply(w,200,map[string]bool{"sampled":true});return
 }
 if r.Method=="POST"&&path=="sponsored/cancel"{
  var in struct{Campaign,Engagement string};if !strict(w,r,&in)||!rewardHash.MatchString(in.Campaign)||!rewardHash.MatchString(in.Engagement){deny(w,400);return}
  _,e:=h.db.ExecContext(ctx,"UPDATE shutterbud.sponsored_observations SET cancelled=true WHERE subject=$1 AND campaign=$2 AND engagement=$3 AND finished_at IS NULL",subject,in.Campaign,in.Engagement);if e!=nil{deny(w,503);return};reply(w,200,map[string]bool{"cancelled":true});return
 }
 if r.Method=="POST"&&(path=="sponsored/start"||path=="sponsored/finish"){
  var in struct{Campaign,Engagement string};if !strict(w,r,&in)||!rewardHash.MatchString(in.Campaign){deny(w,400);return};wallet,e:=c.wallet(ctx,subject);if e!=nil{deny(w,403);return};b,e:=c.snapshot(ctx,false);if e!=nil{deny(w,503);return};v,e:=c.view(ctx,b,in.Campaign);if e!=nil||!v.Approved||v.State!="2"||v.Closed||v.Funded!=v.Budget{deny(w,403);return}
  rev,e:=h.sponsoredEligibility(ctx,b,subject,in.Campaign,wallet);if e!=nil{deny(w,403);return}
  if path=="sponsored/start"{if !c.canObserve(ctx,b,v,wallet){deny(w,403);return};if in.Engagement!=""{deny(w,400);return};key,e:=h.startSponsored(ctx,subject,in.Campaign,wallet,rev);if e!=nil{deny(w,403);return};reply(w,200,map[string]any{"engagement":key,"minimumSeconds":15});return}
  if !c.canObserve(ctx,b,v,wallet)||!rewardHash.MatchString(in.Engagement)||h.finishSponsored(ctx,subject,in.Campaign,wallet,in.Engagement,rev,(1<<len(v.Creative.Frames))-1)!=nil{deny(w,403);return};reply(w,200,map[string]string{"state":"independent-review-required","engagement":in.Engagement});return
 };deny(w,405)
}
// Authorized independent operator retrieves a completed observation only after
// revalidating the current identity, creative, consent and audience revision.
// No caller-supplied wallet, amount, timestamp or evidence is accepted.
func(h *Handler) serveSponsoredProof(w http.ResponseWriter,r *http.Request){
 c:=h.sponsored;if c==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||!hmac.Equal([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+c.SourceCredential)){deny(w,403);return}
 var in struct{Engagement,ReviewCommitment,ObservationID string;Reviewed bool};if !strict(w,r,&in)||!in.Reviewed||!rewardHash.MatchString(in.Engagement)||!rewardHash.MatchString(in.ReviewCommitment)||!rewardHash.MatchString(in.ObservationID){deny(w,400);return}
 ctx,cancel:=context.WithTimeout(r.Context(),40*time.Second);defer cancel();var subject,id,wallet,record string;var observed time.Time
 e:=h.db.QueryRowContext(ctx,`SELECT subject,campaign,wallet,revisions,finished_at FROM shutterbud.sponsored_observations WHERE engagement=$1 AND NOT cancelled AND finished_at IS NOT NULL AND finished_at>clock_timestamp()-interval '15 minutes'`,in.Engagement).Scan(&subject,&id,&wallet,&record,&observed);if e!=nil{deny(w,403);return}
 current,e:=c.wallet(ctx,subject);if e!=nil||wallet!=current{deny(w,403);return};b,e:=c.snapshot(ctx,false);if e!=nil{deny(w,503);return}
 v,e:=c.view(ctx,b,id);if e!=nil||!v.Approved||v.State!="2"||v.Closed||v.Funded!=v.Budget||!c.canObserve(ctx,b,v,wallet){deny(w,403);return};rev,e:=h.sponsoredEligibility(ctx,b,subject,id,wallet);if e!=nil||revisionString(rev)!=record{deny(w,403);return}
 // Opaque keyed commitment; no private telemetry on-chain. The operator must
 // independently accept the observation before submitting this Wallet intent.
 // The independent common reviewer assigns ObservationID to the actual
 // observation, not to a campaign or an app. Persist its stable mapping.
 common:=rewardOpaque(c.EngagementKey,"420/ATTENTION/ENGAGEMENT/V1",[]byte(in.ObservationID))
 result,e:=h.db.ExecContext(ctx,`UPDATE shutterbud.sponsored_observations o SET canonical_engagement=$2,review_commitment=$3 WHERE engagement=$1 AND NOT cancelled AND finished_at>clock_timestamp()-interval '15 minutes' AND (canonical_engagement IS NULL OR (canonical_engagement=$2 AND review_commitment=$3)) AND EXISTS(SELECT 1 FROM shutterbud.sponsored_admissions a JOIN shutterbud.profiles p ON p.subject=a.subject JOIN shutterbud.sponsored_opt_in g ON g.subject=a.subject AND g.scope='all' JOIN shutterbud.sponsored_opt_in s ON s.subject=a.subject AND s.scope=a.campaign WHERE a.subject=o.subject AND a.campaign=o.campaign AND a.wallet=o.wallet AND a.audience_key=o.revisions::jsonb->>'Audience' AND a.adult_verified AND a.jurisdiction_approved AND a.approved_until>clock_timestamp() AND a.revision=(o.revisions::jsonb->>'Admission')::bigint AND g.enabled AND s.enabled AND g.revision=(o.revisions::jsonb->>'Local')::bigint AND s.revision=(o.revisions::jsonb->>'Specific')::bigint AND p.status='active' AND NOT shutterbud.safety_hidden('account',p.subject))`,in.Engagement,common,in.ReviewCommitment)
 if e!=nil{deny(w,403);return};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,403);return}
 mac:=hmac.New(sha256.New,c.EngagementKey);mac.Write([]byte("420/ATTENTION/EVIDENCE/V1\x00"+common+record+SponsoredDigest(v.Creative)+in.ReviewCommitment));evidence:="0x"+hex.EncodeToString(mac.Sum(nil))
 args:=[]string{id,sponsoredWord(wallet),rev.Audience,sponsoredNum(observed.Unix()),common,evidence,rev.Key,rev.App,rev.Global};data:="0x"+rewardSelector("commit(bytes32,address,bytes32,uint64,bytes32,bytes32,bytes32,uint64,uint64)");for _,a:=range args{data+=a[2:]}
 if c.chain.unchanged(ctx,b)!=nil{deny(w,503);return};reply(w,200,map[string]any{"genesisHash":c.GenesisHash,"codeSHA256":c.CodeSHA256,"chainId":c.ChainID,"to":c.Verifier,"data":data,"value":"0x0","requiresIndependentReview":true})
}

type SponsoredReward struct{ID,Campaign,Amount,State,Account,Tx string;PaymentTx string `json:"paymentTx,omitempty"`}
func(c *SponsoredConfig) history(ctx context.Context,b rewardBlock,wallet string)([]SponsoredReward,error){
 out:=[]SponsoredReward{};
 logs,e:=c.chain.logs(ctx,b,c.Rewards,[]any{storage.EventTopic("RewardAccrued(bytes32,bytes32,address,uint256,bytes32)"),nil,nil,sponsoredWord(wallet)});if e!=nil{return nil,e};seen:=map[string]bool{}
 for _,l:=range logs{
  if len(l.Topics)!=4||l.Topics[0]!=storage.EventTopic("RewardAccrued(bytes32,bytes32,address,uint256,bytes32)")||l.Topics[3]!=sponsoredWord(wallet)||seen[l.Topics[1]]{return nil,ErrInvalid}
  seen[l.Topics[1]]=true
  w,e:=c.chain.words(ctx,b,c.Rewards,rewardSelector("reward(bytes32)"),l.Topics[1]);if e!=nil||len(w)!=5||w[0]!=l.Topics[2]||w[2]!=l.Topics[3]||l.Data!=w[3]+w[1][2:]{return nil,ErrInvalid}
  p,e:=c.chain.words(ctx,b,c.Proofs,rewardSelector("proof(bytes32)"),w[1]);if e!=nil||len(p)!=7||p[0]!=w[0]||p[1]!=w[2]||!sponsoredTrue(p[6]){return nil,ErrInvalid};if rewardAddr(p[2])==c.Verifier&&!sponsoredTrue(p[4]){return nil,ErrInvalid}
  if rewardAddr(p[2])!=c.Verifier{continue}
  state:="reserved";if rewardUint(w[4]).Cmp(big.NewInt(2))==0{state="paid"}else if !sponsoredTrue(w[4]){return nil,ErrInvalid}
  item:=SponsoredReward{ID:l.Topics[1],Campaign:w[0],Amount:rewardUint(w[3]).String(),State:state,Account:wallet,Tx:l.TransactionHash}
  if state=="paid"{payments,e:=c.chain.logs(ctx,b,c.Rewards,[]any{storage.EventTopic("RewardClaimed(bytes32,address,uint256)"),l.Topics[1],sponsoredWord(wallet)});if e!=nil||len(payments)!=1||len(payments[0].Topics)!=3||payments[0].Data!=w[3]{return nil,ErrInvalid};item.PaymentTx=payments[0].TransactionHash}
  out=append(out,item)
 };if c.chain.unchanged(ctx,b)!=nil{return nil,ErrInvalid};return out,nil
}

func(h *Handler) serveSponsoredMedia(w http.ResponseWriter,r *http.Request,ctx context.Context,subject,path string){
 c:=h.sponsored;parts:=strings.Split(path,"/");if c==nil||len(parts)!=3||!rewardHash.MatchString(parts[0]){deny(w,404);return}
 slot,e:=strconv.Atoi(parts[1]);v,ok:=c.creative(parts[0]);if e!=nil||!ok||slot<0||slot>=len(v.Frames){deny(w,404);return}
 wallet,e:=c.wallet(ctx,subject);if e!=nil{deny(w,403);return};b,e:=c.snapshot(ctx,false);if e!=nil{deny(w,503);return}
 view,e:=c.view(ctx,b,v.ID);if e!=nil||!view.Approved||!c.canObserve(ctx,b,view,wallet){deny(w,403);return}
 if _,e=h.sponsoredEligibility(ctx,b,subject,v.ID,wallet);e!=nil||c.chain.unchanged(ctx,b)!=nil{deny(w,403);return}
 f:=v.Frames[slot];if parts[2]=="captions"{if f.MIME!="video/webm"||f.Captions==""{deny(w,404);return};w.Header().Set("Content-Type","text/vtt; charset=utf-8");if r.Method=="GET"{_,_=w.Write([]byte(f.Captions))};return}
 if parts[2]!="asset"{deny(w,404);return};sum:=sha256.Sum256(f.Data);if "0x"+hex.EncodeToString(sum[:])!=f.Digest{deny(w,503);return}
 w.Header().Set("Content-Type",f.MIME);http.ServeContent(w,r,"",time.Time{},bytes.NewReader(f.Data))
}

func prepareSponsoredAsset(ctx context.Context,kind string,a SponsoredAsset)(SponsoredAsset,error){
 if len(a.Data)==0||!textOK(a.Alt,500,false)||strings.TrimSpace(a.Alt)==""{return a,ErrInvalid}
 var data []byte
 switch a.MIME{
 case "image/png":
  if len(a.Data)>maxImage||a.Captions!=""{return a,ErrInvalid}
  cfg,e:=png.DecodeConfig(bytes.NewReader(a.Data));if e!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>2048||cfg.Height>2048{return a,ErrInvalid}
  im,e:=png.Decode(bytes.NewReader(a.Data));if e!=nil{return a,ErrInvalid};var buf bytes.Buffer;if e=png.Encode(&buf,im);e!=nil||buf.Len()>maxImage{return a,ErrInvalid};data=buf.Bytes()
 case "video/webm":
  k:="exposure";if kind=="REEL"{k="reel"};m,e:=normalizeVisual(ctx,a.MIME,a.Data,k,a.Captions);if e!=nil{return a,e};data=m.content
 default:return a,ErrInvalid
 }
 a.Data=data;digest:=sha256.Sum256(data);a.Digest="0x"+hex.EncodeToString(digest[:]);return a,nil
}
// Offline preparation: normalize once, commit the exact prepared bytes and
// disclosure, then configure the approved canonical campaign ID separately.
func PrepareSponsoredCreative(ctx context.Context,v SponsoredCreative,assets []SponsoredAsset)(SponsoredCreative,[]SponsoredAsset,error){
 if len(assets)<1||len(assets)>10||len(v.Frames)!=0{return v,nil,ErrInvalid}
 out:=make([]SponsoredAsset,0,len(assets));total:=0
 for _,a:=range assets{total+=len(a.Data);if total>64*1024*1024{return v,nil,ErrInvalid};prepared,e:=prepareSponsoredAsset(ctx,v.Kind,a);if e!=nil{return v,nil,e};out=append(out,prepared);v.Frames=append(v.Frames,SponsoredFrame{MIME:prepared.MIME,Alt:prepared.Alt,Digest:prepared.Digest,Captions:prepared.Captions})}
 originalID:=v.ID;if v.ID==""{v.ID="0x"+strings.Repeat("0",64)};if !validSponsoredCreative(v){return v,nil,ErrInvalid};v.ID=originalID;return v,out,nil
}
