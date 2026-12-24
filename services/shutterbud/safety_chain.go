package shutterbud
import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "io"
 "math"
 "math/big"
 "net/http"
 "regexp"
 "strings"
 "time"
 "github.com/420integrated/420-integrated/reputation/model"
 repProjection "github.com/420integrated/420-integrated/reputation/projection"
)
type SafetyConfig struct{
 RPC,ChainID,GenesisHash,ApprovalManifest,TrustAggregator,TrustSubjectType,TrustMetric,TrustDomain,TrustUnit,ReputationOrigin,ReputationSubjectType,CaseRegistry,RulingRegistry,ArbitrationDomain,OriginComponent string
 CodeSHA256 map[string]string
 HTTP *http.Client `json:"-"`
 chain RewardConfig
 client *http.Client
}
func(h *Handler) ConfigureSafety(c SafetyConfig)error{
 if h==nil||h.safety!=nil||!rewardEndpoint(c.RPC)||!rewardEndpoint(c.ReputationOrigin)||strings.HasSuffix(c.ReputationOrigin,"/")||!rewardQuantity.MatchString(c.ChainID)||c.ChainID=="0x0"||!regexp.MustCompile("^[A-Z][A-Z0-9_]{0,31}$").MatchString(c.ReputationSubjectType){return ErrInvalid}
 for _,v:=range []string{c.GenesisHash,c.ApprovalManifest,c.TrustSubjectType,c.TrustMetric,c.TrustDomain,c.TrustUnit,c.ArbitrationDomain,c.OriginComponent}{if !rewardHash.MatchString(v)||v=="0x"+strings.Repeat("0",64){return ErrInvalid}}
 pins:=map[string]string{};if len(c.CodeSHA256)!=3{return ErrInvalid}
 for _,v:=range []string{c.TrustAggregator,c.CaseRegistry,c.RulingRegistry}{if !rewardAddress.MatchString(v)||v=="0x"+strings.Repeat("0",40)||!liveDigest.MatchString(c.CodeSHA256[v])||pins[v]!=""{return ErrInvalid};pins[v]=c.CodeSHA256[v]}
 var cl http.Client;if c.HTTP!=nil{cl=*c.HTTP};cl.Timeout=6*time.Second;cl.Jar=nil;cl.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 c.client=&cl;c.CodeSHA256=pins;c.chain=RewardConfig{RPC:c.RPC,ChainID:c.ChainID,GenesisHash:c.GenesisHash,client:&cl};h.safety=&c;return nil
}
func(c *SafetyConfig) snapshot(ctx context.Context)(rewardBlock,error){
 var chain string;if e:=c.chain.rpc(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=c.ChainID{return rewardBlock{},errDenied}
 g,e:=c.chain.block(ctx,"0x0");if e!=nil||g.Hash!=c.GenesisHash{return rewardBlock{},errDenied}
 b,e:=c.chain.block(ctx,"finalized");if e!=nil{return b,e}
 for addr,want:=range c.CodeSHA256{var code string;if e=c.chain.rpc(ctx,"eth_getCode",[]any{addr,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code);e!=nil||len(code)<4||!strings.HasPrefix(code,"0x"){return b,errDenied};raw,e:=hex.DecodeString(code[2:]);if e!=nil{return b,e};sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=want{return b,errDenied}}
 w,e:=c.chain.one(ctx,b,c.CaseRegistry,rewardSelector("rulingRegistry()"));if e!=nil||rewardAddr(w)!=c.RulingRegistry{return b,errDenied}
 w,e=c.chain.one(ctx,b,c.RulingRegistry,rewardSelector("cases()"));if e!=nil||rewardAddr(w)!=c.CaseRegistry{return b,errDenied};return b,nil
}
func(c *SafetyConfig) current(ctx context.Context,b rewardBlock)bool{a,e:=c.chain.block(ctx,b.Number);return e==nil&&a.Hash==b.Hash}
func safetyBinding(ctx context.Context,db canonicalDB,subject string)(canonical,wallet string,e error){
 e=db.QueryRowContext(ctx,"SELECT canonical_subject,wallet FROM shutterbud.safety_identity WHERE subject=$1 AND NOT revoked AND approved_until>clock_timestamp()",subject).Scan(&canonical,&wallet);return
}
func safetyObject(id string)string{sum:=sha256.Sum256([]byte("420/SHUTTERBUD/SAFETY-CASE/V1\x00"+id));return "0x"+hex.EncodeToString(sum[:])}
func(c *SafetyConfig) metric(ctx context.Context,b rewardBlock,subject string)(model.TrustMetricRef,error){
 var v model.TrustMetricRef
 words,e:=c.chain.words(ctx,b,c.TrustAggregator,rewardSelector("readMetric(bytes32,bytes32,bytes32)"),c.TrustSubjectType,subject,c.TrustMetric)
 if e!=nil||len(words)!=6||words[0]!=c.TrustDomain||words[1]!=c.TrustUnit||words[3]!=sponsoredNum(1)||rewardUint(words[2]).BitLen()>32||rewardUint(words[5]).BitLen()>64{return v,errDenied}
 total:=rewardUint(words[4]);if total.Bit(255)==1{total.Sub(total,new(big.Int).Lsh(big.NewInt(1),256))}
 v=model.TrustMetricRef{DomainID:words[0],UnitID:words[1],MetricID:c.TrustMetric,MetricRevision:uint32(rewardUint(words[2]).Uint64()),Active:true,Total:total.String(),ActiveSignals:rewardUint(words[5]).Uint64()};return v,v.Validate()
}
func(c *SafetyConfig) reputation(ctx context.Context,subject string)(repProjection.Document,error){
 var d repProjection.Document
 if !rewardHash.MatchString(subject){return d,ErrInvalid}
 req,e:=http.NewRequestWithContext(ctx,"GET",c.ReputationOrigin+"/v1/reputation/CREATOR/"+c.ReputationSubjectType+"/"+subject+"/projection",nil);if e!=nil{return d,e}
 res,e:=c.client.Do(req);if e!=nil{return d,e};defer res.Body.Close();if res.StatusCode!=200||res.TLS==nil{return d,errDenied}
 b,e:=io.ReadAll(io.LimitReader(res.Body,65537));if e!=nil||len(b)>65536||json.Unmarshal(b,&d)!=nil||d.Validate()!=nil||d.Domain!=model.DomainCreator||d.Subject.Type!=c.ReputationSubjectType||d.Subject.ID!=subject||math.IsNaN(d.AverageRating)||math.IsInf(d.AverageRating,0)||d.AverageRating<0||d.AverageRating>5||d.VisibleReviewCount>1000000000||d.VerifiedReviewCount>1000000000||d.UnverifiedReviewCount>1000000000||d.RatingDistribution.One>1000000000||d.RatingDistribution.Two>1000000000||d.RatingDistribution.Three>1000000000||d.RatingDistribution.Four>1000000000||d.RatingDistribution.Five>1000000000||d.UpdatedAt.IsZero()||d.UpdatedAt.After(time.Now().Add(time.Minute)){return d,errDenied};return d,nil
}
func(h *Handler) serveSafetyTrust(w http.ResponseWriter,ctx context.Context,actor,handle string){
 if h.safety==nil{deny(w,503);return};if !handleRE.MatchString(handle){deny(w,400);return}
 var subject string;e:=h.db.QueryRowContext(ctx,"SELECT subject FROM shutterbud.profiles WHERE handle=$1 AND shutterbud.can_view(subject,$2)",handle,actor).Scan(&subject);if e!=nil{dbError(w,e);return}
 key,_,e:=safetyBinding(ctx,h.db,subject);if e!=nil{deny(w,404);return}
 c:=h.safety;b,e:=c.snapshot(ctx);if e!=nil{deny(w,503);return}
 trust,e:=c.metric(ctx,b,key);if e!=nil{deny(w,503);return};rep,e:=c.reputation(ctx,key);if e!=nil||!c.current(ctx,b){deny(w,503);return}
 // Never return linked wallet, canonical subject, review identities or
 // unpublished subjective feedback. Low-count ratings are withheld.
 current,_,e:=safetyBinding(ctx,h.db,subject);var visible bool;if e!=nil||current!=key||h.db.QueryRowContext(ctx,"SELECT shutterbud.can_view($1,$2)",subject,actor).Scan(&visible)!=nil||!visible{deny(w,404);return}
 out:=map[string]any{"trust":trust,"block":b.Number,"reputation":map[string]any{"policy":rep.PolicyVersion,"authoritative":false,"count":rep.VisibleReviewCount,"suppressed":rep.VisibleReviewCount<5}}
 if rep.VisibleReviewCount>=5{out["reputation"]=map[string]any{"policy":rep.PolicyVersion,"authoritative":false,"count":rep.VisibleReviewCount,"average":rep.AverageRating,"verified":rep.VerifiedReviewCount}}
 reply(w,200,out)
}
func(c *SafetyConfig) caseOrigin(ctx context.Context,b rewardBlock,id,claimant,respondent,object string)(uint64,error){
 a,e:=c.chain.words(ctx,b,c.CaseRegistry,rewardSelector("caseOrigin(bytes32)"),id);if e!=nil||len(a)!=6||rewardAddr(a[0])!=claimant||rewardAddr(a[1])!=respondent||a[2]!=c.ArbitrationDomain||a[3]!=c.OriginComponent||a[4]!=object||rewardUint(a[5]).BitLen()>2||rewardUint(a[5]).Sign()==0{return 0,errDenied};return rewardUint(a[5]).Uint64(),nil
}
func(h *Handler) safetyLink(ctx context.Context,actor string,in safetyCommand)error{
 if h.safety==nil||!subjectRE.MatchString(in.ID)||!rewardHash.MatchString(in.CanonicalID){return ErrInvalid}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 c,e:=safetyGet(ctx,tx,in.ID);if e!=nil{return e};if c.Reporter!=actor||c.Revision!=in.Revision||!drEnum(c.Reason,"copyright","impersonation")||!drEnum(c.State,"hidden","appealed","upheld"){return errDenied}
 _,claimant,e:=safetyBinding(ctx,tx,c.Reporter);if e!=nil{return errDenied};_,respondent,e:=safetyBinding(ctx,tx,c.Subject);if e!=nil||claimant==respondent{return errDenied}
 cfg:=h.safety;b,e:=cfg.snapshot(ctx);if e!=nil{return errDenied};if _,e=cfg.caseOrigin(ctx,b,in.CanonicalID,claimant,respondent,safetyObject(c.ID));e!=nil||!cfg.current(ctx,b){return errDenied}
 if e=execPub(ctx,tx,"INSERT INTO shutterbud.safety_disputes(case_id,canonical_id) VALUES($1,$2)",c.ID,in.CanonicalID);e!=nil{return e}
 if e=execPub(ctx,tx,"UPDATE shutterbud.safety_cases SET revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",c.ID);e!=nil{return e}
 if e=safetyAudit(ctx,tx,c.ID,actor,"link-dispute",c.Revision+1);e!=nil{return e};return tx.Commit()
}
func(h *Handler) serveSafetyDispute(w http.ResponseWriter,ctx context.Context,actor,id string){
 if h.safety==nil{deny(w,503);return};if !subjectRE.MatchString(id){deny(w,400);return}
 c,e:=safetyGet(ctx,h.db,id);if e!=nil{dbError(w,e);return};if c.Subject!=actor&&c.Reporter!=actor&&!safetyAuthority(ctx,h.db,actor,c.Kind){deny(w,404);return}
 var canonical string;if e=h.db.QueryRowContext(ctx,"SELECT canonical_id FROM shutterbud.safety_disputes WHERE case_id=$1",id).Scan(&canonical);e!=nil{dbError(w,e);return}
 _,claimant,e:=safetyBinding(ctx,h.db,c.Reporter);if e!=nil{deny(w,403);return};_,respondent,e:=safetyBinding(ctx,h.db,c.Subject);if e!=nil{deny(w,403);return}
 cfg:=h.safety;b,e:=cfg.snapshot(ctx);if e!=nil{deny(w,503);return}
 state,e:=cfg.caseOrigin(ctx,b,canonical,claimant,respondent,safetyObject(id));if e!=nil{deny(w,403);return}
 out:=map[string]any{"case":canonical,"state":[]string{"none","open","ruled","finalized"}[state],"block":b.Number,"localDecision":c.State}
 if state==3{
  round,e:=cfg.chain.one(ctx,b,cfg.CaseRegistry,rewardSelector("caseRound(bytes32)"),canonical);if e!=nil||rewardUint(round).BitLen()>8{deny(w,503);return}
  ruling,e:=cfg.chain.words(ctx,b,cfg.RulingRegistry,rewardSelector("getRuling(bytes32,uint8)"),canonical,round);if e!=nil||len(ruling)!=7||ruling[6]!=sponsoredNum(1)||rewardUint(ruling[0]).BitLen()>32{deny(w,503);return}
  out["ruling"]=map[string]any{"outcome":rewardUint(ruling[0]).Uint64(),"rulingHash":ruling[1],"remedyCommitment":ruling[2],"round":rewardUint(round).Uint64()}
 }
 if !cfg.current(ctx,b){deny(w,503);return};if c.Subject!=actor&&c.Reporter!=actor&&!safetyAuthority(ctx,h.db,actor,c.Kind){deny(w,404);return};_,a,e:=safetyBinding(ctx,h.db,c.Reporter);if e!=nil||a!=claimant{deny(w,403);return};_,z,e:=safetyBinding(ctx,h.db,c.Subject);if e!=nil||z!=respondent{deny(w,403);return};reply(w,200,out)
}
