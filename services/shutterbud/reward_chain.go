package shutterbud

import(
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "io"
 "math/big"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
 storage "github.com/420integrated/420-integrated/execution/storage"
)
var rewardHash=regexp.MustCompile("^0x[0-9a-f]{64}$")
var rewardAddress=regexp.MustCompile("^0x[0-9a-f]{40}$")
var rewardQuantity=regexp.MustCompile("^0x(0|[1-9a-f][0-9a-f]{0,63})$")
const rewardApp="0xf853af19b836ea756f48746e8dd6478f9cacfef8962e6e3f975320097cee1791"
const submittedTopic="0x5ec1d15d286b57657b10b70a74435248b53acba20f7523844253f4dd40d5b1db"
const releasedTopic="0x522f9db4de71f10d9ad888a47d31b7c544b1e74776762c887bbaf27f9894e649"
const accruedTopic="0xfeec5f6da77b45f07af882cf76eebd85285197cffd03ca8fd32b22bca891351a"
var rewardTypes=map[string]string{"PHOTO":"0xcb195860f35c5db7f09620793288eafb2ff0bd6b81f8f65bd99841a5abdd3a68","CAROUSEL":"0x73645cdb5f80c3c69c3e16fcbc536853fe176eabf9abb2b560c2108a87845cc5","REEL":"0xf297088d72a0bd46a1d32388bc42e7a63881978727b77c58dd8c95e78cc3d00f"}
type RewardConfig struct{
 RPC,Explorer,ChainID,GenesisHash,DeploymentBlock,HistoryManifest,ApprovalManifest string
 Registry,Campaigns,Pool,Distributor,Admission,Adapter,Verifier,Authorization,Capabilities string
 CodeSHA256 map[string]string
 SourceCredential string
 EvidenceKey,SourceKey []byte
 HTTP *http.Client `json:"-"`
 client *http.Client
}
func rewardEndpoint(s string)bool{u,e:=url.Parse(s);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""}
func(h *Handler) ConfigureRewards(c RewardConfig)error{
 if h==nil||h.rewards!=nil||!rewardEndpoint(c.RPC)||!rewardEndpoint(c.Explorer)||strings.HasSuffix(c.Explorer,"/")||!rewardQuantity.MatchString(c.ChainID)||c.ChainID=="0x0"||!rewardQuantity.MatchString(c.DeploymentBlock)||!rewardHash.MatchString(c.GenesisHash)||!rewardHash.MatchString(c.HistoryManifest)||!rewardHash.MatchString(c.ApprovalManifest)||len(c.EvidenceKey)!=32||len(c.SourceKey)!=32||bytes.Equal(c.SourceKey,c.EvidenceKey)||len(c.SourceCredential)<32||len(c.SourceCredential)>4096||!regexp.MustCompile("^[!-~]+$").MatchString(c.SourceCredential){return ErrInvalid}
 seen:=map[string]bool{};if len(c.CodeSHA256)!=9{return ErrInvalid}
 for _,a:=range []string{c.Registry,c.Campaigns,c.Pool,c.Distributor,c.Admission,c.Adapter,c.Verifier,c.Authorization,c.Capabilities}{
  if !rewardAddress.MatchString(a)||a=="0x"+strings.Repeat("0",40)||seen[a]||!regexp.MustCompile("^[0-9a-f]{64}$").MatchString(c.CodeSHA256[a]){return ErrInvalid};seen[a]=true
 }
 var cl http.Client;if c.HTTP!=nil{cl=*c.HTTP};cl.Timeout=8*time.Second;cl.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse};cl.Jar=nil;c.client=&cl
 pins:=map[string]string{};for a,d:=range c.CodeSHA256{pins[a]=d};c.CodeSHA256=pins;c.SourceKey=append([]byte(nil),c.SourceKey...);c.EvidenceKey=append([]byte(nil),c.EvidenceKey...)
 h.rewards=&c;return nil
}
func(c *RewardConfig) rpc(ctx context.Context,method string,params []any,out any)error{
 raw,e:=json.Marshal(map[string]any{"jsonrpc":"2.0","id":1,"method":method,"params":params});if e!=nil{return e}
 req,e:=http.NewRequestWithContext(ctx,"POST",c.RPC,bytes.NewReader(raw));if e!=nil{return e};req.Header.Set("Content-Type","application/json")
 res,e:=c.client.Do(req);if e!=nil{return e};defer res.Body.Close();if res.StatusCode!=200||res.TLS==nil{return ErrInvalid}
 data,e:=io.ReadAll(io.LimitReader(res.Body,4*1024*1024+1));if e!=nil||len(data)>4*1024*1024{return ErrInvalid}
 var env struct{JSONRPC string `json:"jsonrpc"`;ID int `json:"id"`;Result json.RawMessage `json:"result"`;Error json.RawMessage `json:"error"`}
 if !json.Valid(data)||json.Unmarshal(data,&env)!=nil||env.JSONRPC!="2.0"||env.ID!=1||len(env.Result)==0||string(env.Result)=="null"||len(env.Error)>0{return ErrInvalid};return json.Unmarshal(env.Result,out)
}
type rewardBlock struct{Number,Hash string}
func(c *RewardConfig) block(ctx context.Context,tag string)(rewardBlock,error){
 var b rewardBlock;e:=c.rpc(ctx,"eth_getBlockByNumber",[]any{tag,false},&b);if e!=nil{return b,e}
 if !rewardQuantity.MatchString(b.Number)||!rewardHash.MatchString(b.Hash)||(tag!="finalized"&&b.Number!=tag){return b,ErrInvalid};return b,nil
}
func(c *RewardConfig) words(ctx context.Context,b rewardBlock,to,selector string,args ...string)([]string,error){
 data:="0x"+selector;for _,arg:=range args{if !rewardHash.MatchString(arg){return nil,ErrInvalid};data+=arg[2:]}
 var raw string;if e:=c.rpc(ctx,"eth_call",[]any{map[string]string{"to":to,"data":data},map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&raw);e!=nil{return nil,e}
 if len(raw)<66||!strings.HasPrefix(raw,"0x")||(len(raw)-2)%64!=0{return nil,ErrInvalid}
 out:=[]string{};for i:=2;i<len(raw);i+=64{v:="0x"+raw[i:i+64];if !rewardHash.MatchString(v){return nil,ErrInvalid};out=append(out,v)};return out,nil
}
func rewardUint(w string)*big.Int{n,_:=new(big.Int).SetString(w[2:],16);return n}
func rewardAddr(w string)string{if !rewardHash.MatchString(w)||w[2:26]!=strings.Repeat("0",24){return ""};return "0x"+w[26:]}
func(c *RewardConfig) one(ctx context.Context,b rewardBlock,to,sel string,args ...string)(string,error){
 v,e:=c.words(ctx,b,to,sel,args...);if e!=nil{return "",e};if len(v)!=1{return "",ErrInvalid};return v[0],nil
}
func rewardSelector(sig string)string{return storage.EventTopic(sig)[2:10]}
func(c *RewardConfig) snapshot(ctx context.Context)(rewardBlock,error){
 var chain string;if e:=c.rpc(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=c.ChainID{return rewardBlock{},ErrInvalid}
 g,e:=c.block(ctx,"0x0");if e!=nil||g.Hash!=c.GenesisHash{return rewardBlock{},ErrInvalid}
 b,e:=c.block(ctx,"finalized");if e!=nil{return b,e}
 if rewardUint(b.Number).Cmp(rewardUint(c.DeploymentBlock))<0{return b,ErrInvalid}
 for addr,digest:=range c.CodeSHA256{var code string;e=c.rpc(ctx,"eth_getCode",[]any{addr,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code);if e!=nil||!strings.HasPrefix(code,"0x")||len(code)<4{return b,ErrInvalid};raw,e:=hex.DecodeString(code[2:]);if e!=nil{return b,e};h:=sha256.Sum256(raw);if hex.EncodeToString(h[:])!=digest{return b,ErrInvalid}}
 for _,link:=range []struct{to,sel,want string}{{c.Registry,"5a6ac6df",c.Admission},{c.Pool,"bfe10928",c.Distributor},{c.Distributor,"029eabcb",c.Registry},{c.Distributor,"16f0115b",c.Pool},{c.Distributor,"cb5697f9",c.Campaigns},{c.Admission,"7b103999",c.Registry},{c.Admission,"bfe10928",c.Distributor},{c.Adapter,rewardSelector("verifier()"),c.Verifier},{c.Verifier,rewardSelector("admission()"),c.Admission},{c.Registry,rewardSelector("authorization()"),c.Authorization},{c.Pool,rewardSelector("authorization()"),c.Authorization},{c.Distributor,rewardSelector("authorization()"),c.Authorization},{c.Admission,rewardSelector("authorization()"),c.Authorization},{c.Authorization,rewardSelector("capabilityRegistry()"),c.Capabilities}}{
  w,e:=c.one(ctx,b,link.to,link.sel);if e!=nil||rewardAddr(w)!=link.want{return b,ErrInvalid}
 }
 h,e:=c.one(ctx,b,c.Admission,"61f061df");if e!=nil||h!=c.HistoryManifest{return b,ErrInvalid}
 p,e:=c.one(ctx,b,c.Admission,"6a585572",rewardApp);if e!=nil||rewardAddr(p)!=c.Adapter{return b,ErrInvalid}
 configured,e:=c.one(ctx,b,c.Admission,rewardSelector("shutterBudConfigured()"));if e!=nil||rewardUint(configured).Cmp(big.NewInt(1))!=0{return b,ErrInvalid}
 migration,e:=c.one(ctx,b,c.Admission,rewardSelector("migrationCommitment()"));if e!=nil||migration!=c.HistoryManifest{return b,ErrInvalid}
 ready,e:=c.one(ctx,b,c.Admission,"6defbf80");if e!=nil||rewardUint(ready).Cmp(big.NewInt(1))!=0{return b,ErrInvalid};return b,nil
}
func(c *RewardConfig) unchanged(ctx context.Context,b rewardBlock)error{now,e:=c.block(ctx,b.Number);if e!=nil||now.Hash!=b.Hash{return ErrInvalid};return nil}
type rewardLog struct{Address,BlockNumber,BlockHash,TransactionHash,LogIndex,Data string;Topics []string;Removed bool}
func(c *RewardConfig) logs(ctx context.Context,b rewardBlock,address string,topics []any)([]rewardLog,error){
 var logs []rewardLog;e:=c.rpc(ctx,"eth_getLogs",[]any{map[string]any{"address":address,"fromBlock":c.DeploymentBlock,"toBlock":b.Number,"topics":topics}},&logs)
 if e!=nil||len(logs)>1000{return nil,ErrInvalid}
 for _,l:=range logs{if l.Address!=address||l.Removed||!rewardHash.MatchString(l.BlockHash)||!rewardHash.MatchString(l.TransactionHash)||!rewardQuantity.MatchString(l.BlockNumber)||!rewardQuantity.MatchString(l.LogIndex)||rewardUint(l.BlockNumber).Cmp(rewardUint(b.Number))>0||rewardUint(l.BlockNumber).Cmp(rewardUint(c.DeploymentBlock))<0||len(l.Topics)==0{return nil,ErrInvalid};for _,t:=range l.Topics{if !rewardHash.MatchString(t){return nil,ErrInvalid}}}
 for _,l:=range logs{actual,e:=c.block(ctx,l.BlockNumber);if e!=nil||actual.Hash!=l.BlockHash{return nil,ErrInvalid}}
 return logs,nil
}
type RewardHistory struct{RootKind string `json:"rootKind"`;Publication string `json:"publication"`;RewardID string `json:"rewardId"`;Campaign string `json:"campaign"`;Beneficiary string `json:"beneficiary"`;Amount string `json:"amountKief"`;State string `json:"state"`;AccrualTx string `json:"accrualTx"`;PaymentTx string `json:"paymentTx,omitempty"`}
func(h *Handler) rewardHistory(ctx context.Context,subject,after,afterKind string,next,nextKind *string)([]RewardHistory,error){
 c:=h.rewards;rows,e:=h.db.QueryContext(ctx,"SELECT publication_id::text,root_kind,source_key FROM shutterbud.reward_requests WHERE subject=$1 AND (publication_id,root_kind)>($2::uuid,$3) ORDER BY publication_id,root_kind LIMIT 20",subject,after,afterKind);if e!=nil{return nil,e};defer rows.Close()
 sources:=map[string]string{};keys:=[]string{};for rows.Next(){var p,kind,k string;if e=rows.Scan(&p,&kind,&k);e!=nil{return nil,e};sources[k]=kind+":"+p;keys=append(keys,k);*next=p;*nextKind=kind};if e=rows.Err();e!=nil{return nil,e};rows.Close();if len(keys)<20{*next="";*nextKind=""}
 b,e:=c.snapshot(ctx);if e!=nil{return nil,e};out:=[]RewardHistory{};if len(keys)==0{return out,nil}
 logs,e:=c.logs(ctx,b,c.Adapter,[]any{submittedTopic,keys});if e!=nil{return nil,e};seen:=map[string]bool{}
 for _,l:=range logs{
  if len(l.Topics)!=4||l.Topics[0]!=submittedTopic||l.Data!="0x"||sources[l.Topics[1]]==""||seen[l.Topics[1]]{return nil,ErrInvalid};seen[l.Topics[1]]=true
  cid,rid:=l.Topics[2],l.Topics[3];r,e:=c.words(ctx,b,c.Distributor,"8d6f4b97",rid);if e!=nil||len(r)!=5||r[1]!=cid{return nil,ErrInvalid}
  contribution,e:=c.words(ctx,b,c.Registry,"1a416f95",cid);if e!=nil||len(contribution)!=8||contribution[0]!=rewardApp||rewardAddr(contribution[2])!=c.Adapter||contribution[3]!=r[2]||rewardUint(contribution[7]).Cmp(big.NewInt(1))!=0{return nil,ErrInvalid}
  beneficiary:=rewardAddr(r[2]);if beneficiary==""||beneficiary=="0x"+strings.Repeat("0",40)||rewardUint(r[3]).Sign()<=0{return nil,ErrInvalid}
  v:=RewardHistory{Publication:strings.SplitN(sources[l.Topics[1]],":",2)[1],RootKind:strings.SplitN(sources[l.Topics[1]],":",2)[0],RewardID:rid,Campaign:r[0],Beneficiary:beneficiary,Amount:rewardUint(r[3]).String(),AccrualTx:l.TransactionHash}
  validType:=false;for _,t:=range rewardTypes{if t==contribution[1]{validType=true}};if !validType{return nil,ErrInvalid}
  campaign,e:=c.words(ctx,b,c.Campaigns,"6a8b4a32",r[0]);if e!=nil||len(campaign)!=12||campaign[1]!=rewardApp||campaign[2]!=contribution[1]||rewardAddr(campaign[3])!=c.Admission||rewardAddr(campaign[4])!=c.Admission||rewardUint(campaign[11]).Cmp(big.NewInt(1))!=0{return nil,ErrInvalid}
  plan,e:=c.words(ctx,b,c.Admission,"56dab0e6",r[0]);if e!=nil||len(plan)!=4||plan[0]!=r[3]||plan[1]!=contribution[1]||plan[2]!=rewardApp||rewardUint(plan[3]).Cmp(big.NewInt(1))!=0{return nil,ErrInvalid}
  bound,e:=c.one(ctx,b,c.Campaigns,"bf163b7d",r[0]);if e!=nil||rewardAddr(bound)!=c.Admission{return nil,ErrInvalid}
  if rewardUint(r[4]).Cmp(big.NewInt(1))==0{v.State="reserved"}else if rewardUint(r[4]).Cmp(big.NewInt(2))==0{v.State="paid"}else{return nil,ErrInvalid}
  accrual,e:=c.logs(ctx,b,c.Distributor,[]any{accruedTopic,rid,r[0],cid});if e!=nil||len(accrual)!=1||accrual[0].TransactionHash!=l.TransactionHash||accrual[0].Data!=r[2]+r[3][2:]{return nil,ErrInvalid}
  if v.State=="paid"{release,e:=c.logs(ctx,b,c.Pool,[]any{releasedTopic,r[0],rid,r[2]});if e!=nil||len(release)!=1||release[0].Data!=r[3]{return nil,ErrInvalid};v.PaymentTx=release[0].TransactionHash}
  
  out=append(out,v)
 }
 if e=c.unchanged(ctx,b);e!=nil{return nil,e};return out,nil
}
type RewardCampaignView struct{Campaign,Sponsor,Type,Rate,MaxContribution,MaxAccount,Budget,Funded,Reserved,Accrued,Paid,Available,StartsAt,EndsAt string;Active,Approved,CanActivate,CanFund bool}
func(c *RewardConfig) campaignProjection(ctx context.Context,id string)(RewardCampaignView,error){
 v:=RewardCampaignView{Campaign:id};b,e:=c.snapshot(ctx);if e!=nil{return v,e}
 w,e:=c.words(ctx,b,c.Campaigns,"6a8b4a32",id);if e!=nil||len(w)!=12||w[1]!=rewardApp||rewardAddr(w[3])!=c.Admission||rewardAddr(w[4])!=c.Admission||rewardUint(w[11]).Cmp(big.NewInt(1))!=0{return v,ErrInvalid}
 v.Sponsor=rewardAddr(w[0]);for k,x:=range rewardTypes{if x==w[2]{v.Type=k}};if v.Sponsor==""||v.Type==""{return v,ErrInvalid}
 v.MaxContribution=rewardUint(w[5]).String();v.MaxAccount=rewardUint(w[6]).String();v.Budget=rewardUint(w[7]).String();v.StartsAt=rewardUint(w[8]).String();v.EndsAt=rewardUint(w[9]).String();v.Active=rewardUint(w[10]).Cmp(big.NewInt(1))==0
 binding,e:=c.one(ctx,b,c.Campaigns,"bf163b7d",id);if e!=nil||rewardAddr(binding)!=c.Admission{return v,ErrInvalid}
 plan,e:=c.words(ctx,b,c.Admission,"56dab0e6",id);if e!=nil||len(plan)!=4{return v,ErrInvalid}
 v.Approved=rewardUint(plan[3]).Cmp(big.NewInt(1))==0
 if v.Approved&&(plan[1]!=w[2]||plan[2]!=rewardApp){return v,ErrInvalid};v.Rate=rewardUint(plan[0]).String()
 funded,e:=c.one(ctx,b,c.Pool,"9f9b3d3b",id);if e!=nil{return v,e}
 reserved,e:=c.one(ctx,b,c.Pool,"92698814",id);if e!=nil{return v,e}
 accrued,e:=c.one(ctx,b,c.Distributor,"8ab042e3",id);if e!=nil{return v,e}
 f,r,a:=rewardUint(funded),rewardUint(reserved),rewardUint(accrued)
 if f.Cmp(r)<0||a.Cmp(r)<0||a.Cmp(rewardUint(w[7]))>0{return v,ErrInvalid}
 paid:=new(big.Int).Sub(a,r);sum:=new(big.Int).Add(f,paid);if sum.Cmp(rewardUint(w[7]))>0||(v.Active||f.Sign()>0||a.Sign()>0)&&sum.Cmp(rewardUint(w[7]))!=0{return v,ErrInvalid}
 v.Funded=f.String();v.Reserved=r.String();v.Accrued=a.String();v.Paid=paid.String();v.Available=new(big.Int).Sub(f,r).String()
 activate,e:=c.one(ctx,b,c.Admission,"a05fa200",id);if e!=nil{return v,e};v.CanActivate=rewardUint(activate).Cmp(big.NewInt(1))==0
 fund,e:=c.one(ctx,b,c.Admission,"fc08b7d9",id,w[0],w[7]);if e!=nil{return v,e};v.CanFund=rewardUint(fund).Cmp(big.NewInt(1))==0
 if e=c.unchanged(ctx,b);e!=nil{return v,e};return v,nil
}

type RewardLimits struct{Rates map[string]string;MaxContribution,MaxAccount,MaxBudget,MaxRollingMonth string;Paused bool}
func(c *RewardConfig) limits(ctx context.Context)(RewardLimits,error){
 b,e:=c.snapshot(ctx);v:=RewardLimits{Rates:map[string]string{}};if e!=nil{return v,e}
 for name,t:=range rewardTypes{w,e:=c.one(ctx,b,c.Admission,"61259aa8",t);if e!=nil||rewardUint(w).Sign()==0{return v,ErrInvalid};v.Rates[name]=rewardUint(w).String()}
 for _,q:=range []struct{sel string;out *string}{{"8d3d6576",&v.MaxContribution},{"79c1f6bf",&v.MaxAccount},{"3e27006b",&v.MaxBudget},{"f91ddb99",&v.MaxRollingMonth}}{w,e:=c.one(ctx,b,c.Admission,q.sel);if e!=nil{return v,e};*q.out=rewardUint(w).String()}
 p,e:=c.one(ctx,b,c.Admission,"5c975abb");if e!=nil{return v,e};v.Paused=rewardUint(p).Sign()!=0
 if e=c.unchanged(ctx,b);e!=nil{return v,e};return v,nil
}
