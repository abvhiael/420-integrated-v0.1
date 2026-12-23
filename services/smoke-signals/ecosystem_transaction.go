package smokesignals

import(
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/indexer/model"
)

type EcosystemTransaction struct{
 Hash,BlockHash,BlockNumber,ChainID,Kind,Record string
 CanonicalReceipt,IndexerVerified,ExplorerVerified bool
}
func(c *EcosystemRegistryConfig) projectionJSON(ctx context.Context,origin,path string,out any)bool{
 if origin==""{return false}
 req,e:=http.NewRequestWithContext(ctx,"GET",origin+path,nil);if e!=nil{return false}
 req.Header.Set("Accept","application/json")
 resp,e:=c.chain.client.Do(req);if e!=nil{return false};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.TLS==nil||!strings.HasPrefix(resp.Header.Get("Content-Type"),"application/json"){return false}
 raw,e:=io.ReadAll(io.LimitReader(resp.Body,1048577));return e==nil&&len(raw)<=1048576&&json.Unmarshal(raw,out)==nil
}
func(c *EcosystemRegistryConfig) verifyTransaction(ctx context.Context,b rewardBlock,hash string)(EcosystemTransaction,error){
 v:=EcosystemTransaction{Hash:hash,ChainID:c.ChainID}
 var receipt struct{TransactionHash,BlockHash,BlockNumber,Status,TransactionIndex string}
 if !rewardHash.MatchString(hash)||c.chain.rpc(ctx,"eth_getTransactionReceipt",[]any{hash},&receipt)!=nil||receipt.TransactionHash!=hash||!rewardHash.MatchString(receipt.BlockHash)||!rewardQuantity.MatchString(receipt.BlockNumber)||!rewardQuantity.MatchString(receipt.TransactionIndex)||receipt.Status!="0x1"{return v,ErrInvalid}
 height,chain,index:=rewardUint(receipt.BlockNumber),rewardUint(c.ChainID),rewardUint(receipt.TransactionIndex)
 if !height.IsUint64()||!chain.IsUint64()||!index.IsUint64()||height.Cmp(rewardUint(b.Number))>0{return v,ErrInvalid}
 canonical,e:=c.chain.block(ctx,receipt.BlockNumber);if e!=nil||canonical.Hash!=receipt.BlockHash{return v,ErrInvalid}
 v.BlockHash,v.BlockNumber,v.CanonicalReceipt=receipt.BlockHash,receipt.BlockNumber,true
 matches:=func(r model.ReceiptRecord)bool{return r.ChainID==chain.Uint64()&&r.TransactionHash==hash&&r.BlockHash==v.BlockHash&&r.BlockNumber==height.Uint64()&&r.TransactionIndex==index.Uint64()&&r.Status==1}
 var indexed struct{Data model.ReceiptRecord;CanonicalAuthority *bool}
 v.IndexerVerified=c.projectionJSON(ctx,c.IndexerOrigin,"/v1/receipts/"+hash,&indexed)&&indexed.CanonicalAuthority!=nil&&!*indexed.CanonicalAuthority&&matches(indexed.Data)
 var explored struct{Receipt model.ReceiptRecord;Transaction model.TransactionRecord;Finality string}
 v.ExplorerVerified=c.projectionJSON(ctx,c.ExplorerOrigin,"/v1/transactions/"+hash,&explored)&&matches(explored.Receipt)&&explored.Transaction.Hash==hash&&explored.Transaction.ChainID==chain.Uint64()&&explored.Transaction.BlockHash==v.BlockHash&&explored.Transaction.BlockNumber==height.Uint64()&&strings.EqualFold(explored.Finality,"finalized")
 if c.chain.unchanged(ctx,b)!=nil||c.chain.unchanged(ctx,canonical)!=nil{return EcosystemTransaction{},ErrInvalid}
 return v,nil
}
func(h *Handler) serveEcosystemTransaction(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"{deny(w,405);return}
 ctx,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel()
 subject,e:=h.auth.Current(ctx,r);if e!=nil||subject==""{deny(w,401);return};if activeNoticeSubject(ctx,h.db,subject)!=nil{deny(w,403);return}
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil||len(q)!=2||len(q["kind"])!=1||len(q["record"])!=1||!rewardHash.MatchString(q.Get("record")){deny(w,400);return}
 c:=h.ecosystemRegistry;if c==nil{deny(w,503);return}
 kind,id,hash:=q.Get("kind"),q.Get("record"),""
 switch kind{
 case "payment":
  p:=h.commerce;if p==nil||p.ChainID!=c.ChainID||p.GenesisHash!=c.GenesisHash{deny(w,503);return}
  o,e:=h.studioOrder(ctx,subject,id);if e!=nil{deny(w,403);return}
  wallet,e:=p.wallet(ctx,subject);if e!=nil||subject==o.Buyer&&wallet!=o.Payer||subject==o.Seller&&wallet!=o.Payee{deny(w,403);return}
  b,e:=p.snapshot(ctx,"finalized");if e!=nil{deny(w,503);return};v,e:=p.state(ctx,b,o);if e!=nil{deny(w,503);return};hash=v.Transaction
 case "reward":
  p:=h.rewards;if p==nil||p.ChainID!=c.ChainID||p.GenesisHash!=c.GenesisHash{deny(w,503);return};history,e:=h.rewardHistory(ctx,subject);if e!=nil{deny(w,503);return};for _,v:=range history{if v.RewardID==id{hash=v.PaymentTx;if hash==""{hash=v.AccrualTx}}}
 case "attention":
  p:=h.sponsored;if p==nil||p.ChainID!=c.ChainID||p.GenesisHash!=c.GenesisHash{deny(w,503);return};wallet,e:=p.wallet(ctx,subject);if e!=nil{deny(w,403);return};b,e:=p.snapshot(ctx,true);if e!=nil{deny(w,503);return};history,e:=p.history(ctx,b,wallet);if e!=nil{deny(w,503);return};for _,v:=range history{if v.ID==id{hash=v.Tx}}
 default:deny(w,400);return
 }
 if !rewardHash.MatchString(hash){deny(w,403);return}
 b,e:=c.snapshot(ctx);if e!=nil{deny(w,503);return};v,e:=c.verifyTransaction(ctx,b,hash);if e!=nil{deny(w,503);return};v.Kind,v.Record=kind,id;reply(w,200,v)
}
