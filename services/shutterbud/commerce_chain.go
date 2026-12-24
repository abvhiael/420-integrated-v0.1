package shutterbud

import(
 "context"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 "encoding/hex"
 "fmt"
 "math/big"
 "net/http"
 "regexp"
 "strings"
 "time"
)
const commerceZero="0x0000000000000000000000000000000000000000000000000000000000000000"
const currency420="0x3432300000000000000000000000000000000000000000000000000000000000"
const paySetTopic="0x87d741fc83b0293ee8848e75d68b992c2494f6ca4189a16118aee528e0c383bf"
const paySplitTopic="0x3b1d407fd4ae755237e2509c65bda377bd6f30bcd68231b9b1a3adf3ec96458a"
type CommerceConfig struct{
 RPC,ChainID,GenesisHash,DeploymentBlock,ApprovalManifest,GenesisConfigHash string
 Registry,Merchant,Invoice,Quote,Router,Payment,Settlement,Refund string
 CodeSHA256 map[string]string
 MaxPriceKief string
 Identity *sql.DB `json:"-"`
 chain *RewardConfig
}
func commerceAmount(s string)(*big.Int,error){
 if !regexp.MustCompile("^[1-9][0-9]{0,77}$").MatchString(s){return nil,ErrInvalid}
 n,ok:=new(big.Int).SetString(s,10);if !ok||n.BitLen()>256{return nil,ErrInvalid};return n,nil
}
func commerceRandom()(string,error){var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};return "0x"+hex.EncodeToString(b[:]),nil}
func commerceNum(n *big.Int)string{return fmt.Sprintf("0x%064x",n)}
func commerceInt(n int64)string{return commerceNum(big.NewInt(n))}
func commerceData(sel string,args ...string)string{out:="0x"+sel;for _,a:=range args{out+=a[2:]};return out}
type CommerceIntent struct{ChainID,From,To,Data,Value string;ExpiresAt int64}
func(c *CommerceConfig) intent(from,to,selector string,value *big.Int,expires int64,args ...string)CommerceIntent{
 return CommerceIntent{ChainID:c.ChainID,From:from,To:to,Data:commerceData(selector,args...),Value:"0x"+value.Text(16),ExpiresAt:expires}
}
func(h *Handler) ConfigureCommerce(c CommerceConfig)error{return h.ConfigureCommerceWithRoots(c,nil)}
func(h *Handler) ConfigureCommerceWithRoots(c CommerceConfig,roots *x509.CertPool)error{
 if h==nil||h.commerce!=nil||c.Identity==nil||!rewardEndpoint(c.RPC)||!rewardQuantity.MatchString(c.ChainID)||c.ChainID=="0x0"||!rewardQuantity.MatchString(c.DeploymentBlock)||!rewardHash.MatchString(c.GenesisHash)||!rewardHash.MatchString(c.ApprovalManifest)||!rewardHash.MatchString(c.GenesisConfigHash){return ErrInvalid}
 if _,e:=commerceAmount(c.MaxPriceKief);e!=nil{return e}
 seen:=map[string]bool{};if len(c.CodeSHA256)!=8{return ErrInvalid}
 for _,a:=range []string{c.Registry,c.Merchant,c.Invoice,c.Quote,c.Router,c.Payment,c.Settlement,c.Refund}{if !rewardAddress.MatchString(a)||a=="0x"+strings.Repeat("0",40)||seen[a]||!regexp.MustCompile("^[0-9a-f]{64}$").MatchString(c.CodeSHA256[a]){return ErrInvalid};seen[a]=true}
 c.chain=&RewardConfig{RPC:c.RPC,ChainID:c.ChainID,GenesisHash:c.GenesisHash,DeploymentBlock:c.DeploymentBlock,client:&http.Client{Timeout:8*time.Second,Transport:&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 pins:=map[string]string{};for a,d:=range c.CodeSHA256{pins[a]=d};c.CodeSHA256=pins
 h.commerce=&c;return nil
}
type commerceBlock struct{rewardBlock;Time int64}
func(c *CommerceConfig) snapshot(ctx context.Context,tag string)(commerceBlock,error){
 r:=c.chain;var chain string;if e:=r.rpc(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=c.ChainID{return commerceBlock{},ErrInvalid}
 genesis,e:=r.block(ctx,"0x0");if e!=nil||genesis.Hash!=c.GenesisHash{return commerceBlock{},ErrInvalid}
 var raw struct{Number,Hash,Timestamp string};if e=r.rpc(ctx,"eth_getBlockByNumber",[]any{tag,false},&raw);e!=nil||!rewardQuantity.MatchString(raw.Number)||!rewardQuantity.MatchString(raw.Timestamp)||!rewardHash.MatchString(raw.Hash){return commerceBlock{},ErrInvalid}
 n:=rewardUint(raw.Timestamp);if !n.IsInt64()||n.Sign()<=0||rewardUint(raw.Number).Cmp(rewardUint(c.DeploymentBlock))<0{return commerceBlock{},ErrInvalid}
 b:=commerceBlock{rewardBlock{Number:raw.Number,Hash:raw.Hash},n.Int64()}
 // Require a fresh operational chain, not a permanently stale finality feed.
 if tag=="latest"&&(b.Time<time.Now().Unix()-300||b.Time>time.Now().Unix()+60){return b,ErrInvalid}
 for a,digest:=range c.CodeSHA256{
  var code string;if e=r.rpc(ctx,"eth_getCode",[]any{a,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code);e!=nil||!strings.HasPrefix(code,"0x"){return b,ErrInvalid}
  raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0{return b,ErrInvalid};sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=digest{return b,ErrInvalid}
 }
 for _,a:=range []string{c.Merchant,c.Invoice,c.Quote,c.Router,c.Payment,c.Settlement,c.Refund}{
  w,e:=r.one(ctx,b.rewardBlock,a,"7b103999");if e!=nil||rewardAddr(w)!=c.Registry{return b,ErrInvalid}
  w,e=r.one(ctx,b.rewardBlock,a,"dcaaadcb");if e!=nil||w!=c.GenesisConfigHash{return b,ErrInvalid}
  id,e:=r.one(ctx,b.rewardBlock,a,"d97e60f6");if e!=nil{return b,e}
  component,e:=r.words(ctx,b.rewardBlock,c.Registry,"791c260f",id)
  if e!=nil||len(component)!=7||component[0]!=id||rewardAddr(component[1])!=a||component[2]==commerceZero||component[3]!=commerceInt(1)||component[6]!=commerceInt(2){return b,ErrInvalid}
 }
 for _,v:=range []struct{To,Sel,Want string}{{c.Router,"f73c7a46",c.Settlement},{c.Settlement,"ff781bbf",c.Router},{c.Refund,"f13dfb0b",c.Payment}}{
  w,e:=r.one(ctx,b.rewardBlock,v.To,v.Sel);if e!=nil||rewardAddr(w)!=v.Want{return b,ErrInvalid}
 }
 return b,nil
}
func(c *CommerceConfig) wallet(ctx context.Context,subject string)(string,error){
 chain:=rewardUint(c.ChainID);if !chain.IsInt64(){return "",ErrInvalid}
 tx,e:=c.Identity.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return "",e};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,`SELECT w.wallet_address,w.kind FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='shutterbud' AND s.subject_id=$1 AND a.status='active' AND w.unlinked_at IS NULL AND w.chain_id=$2 LIMIT 2`,subject,chain.Int64());if e!=nil{return "",e}
 var wallet,kind string;count:=0;for rows.Next(){if e=rows.Scan(&wallet,&kind);e!=nil{rows.Close();return "",e};count++};e=rows.Err();rows.Close()
 if e!=nil||count!=1||!rewardAddress.MatchString(wallet)||(kind!="eoa"&&kind!="contract"){return "",ErrInvalid};if e=tx.Commit();e!=nil{return "",e};return wallet,nil
}
func(c *CommerceConfig) merchant(ctx context.Context,b commerceBlock,id,owner string)error{
 w,e:=c.chain.words(ctx,b.rewardBlock,c.Merchant,"20003022",id);if e!=nil||len(w)!=6||rewardAddr(w[0])!=owner||!sponsoredTrue(w[4])||rewardUint(w[3]).Sign()<=0{return ErrInvalid}
 p,e:=c.chain.words(ctx,b.rewardBlock,c.Merchant,"10a76edb",id);if e!=nil||len(p)!=3||rewardAddr(p[0])!=owner||rewardUint(p[1]).Sign()<=0||p[2]!=commerceZero{return ErrInvalid};return nil
}
type StudioOrder struct{ID,Offer,Buyer,Seller,Payer,Payee,Merchant,Amount string;Days int;Created time.Time;Expires,RefundUntil int64;Cancelled bool}
type CommerceState struct{ID,Offer,Kind,Amount,Role,State,Payment,Transaction,RefundDelivered string;PaidAt,AccessUntil int64;Cancelled bool}
func(c *CommerceConfig) invoice(ctx context.Context,b commerceBlock,o StudioOrder)(bool,error){
 w,e:=c.chain.words(ctx,b.rewardBlock,c.Invoice,"cb802c8b",o.ID);if e!=nil||len(w)!=15{return false,ErrInvalid}
 if w[1]==commerceZero{return false,nil}
 asset,e:=c.chain.one(ctx,b.rewardBlock,c.Quote,"e7eceeea");if e!=nil{return false,e}
 a,e:=commerceAmount(o.Amount);if e!=nil{return false,e}
 expect:=[]string{o.Merchant,sponsoredWord(o.Payee),commerceZero,currency420,commerceNum(a),commerceInt(o.Expires),commerceInt(o.RefundUntil),commerceZero,commerceInt(1),commerceZero,commerceZero,asset,commerceZero,commerceZero,commerceInt(1)}
 for i,v:=range expect{if w[i]!=v{return false,ErrInvalid}};return true,nil
}
func(c *CommerceConfig) state(ctx context.Context,b commerceBlock,o StudioOrder)(CommerceState,error){
 role:="";kind:="tip";if o.Days>0{kind="subscription"}
 v:=CommerceState{ID:o.ID,Offer:o.Offer,Kind:kind,Amount:o.Amount,Role:role,State:"awaiting-invoice",Cancelled:o.Cancelled,RefundDelivered:"0"}
 exists,e:=c.invoice(ctx,b,o);if e!=nil{return v,e};if !exists{if o.Cancelled{v.State="cancelled"}else if b.Time>=o.Expires{v.State="expired"};return v,nil}
 id,e:=c.chain.one(ctx,b.rewardBlock,c.Payment,"4ae4f1c6",o.ID);if e!=nil{return v,e}
 if id==commerceZero{
  closed,e:=c.chain.one(ctx,b.rewardBlock,c.Invoice,"40aa1f40",o.ID);if e!=nil{return v,e}
  v.State="awaiting-payment";if o.Cancelled||sponsoredTrue(closed){v.State="cancelled"}else if b.Time>=o.Expires{v.State="expired"};return v,nil
 }
 w,e:=c.chain.words(ctx,b.rewardBlock,c.Payment,"e66eefc8",id);if e!=nil||len(w)!=13{return v,ErrInvalid}
 a,e:=commerceAmount(o.Amount);if e!=nil{return v,e}
 if w[0]!=o.ID||rewardAddr(w[1])!=o.Payer||rewardAddr(w[2])!=o.Payee||w[3]!=commerceZero||w[4]!=commerceNum(a)||w[5]!=commerceZero||w[6]!=commerceNum(a)||w[7]==commerceZero||w[8]==commerceZero||w[9]==commerceZero||w[10]!=commerceZero{return v,ErrInvalid}
 status:=rewardUint(w[12]).Int64();if status!=5&&status!=6&&status!=7{return v,ErrInvalid}
 // Check the actual canonical single-recipient delivery and settled registry
 // event in the same finalized transaction. Ledger rows alone are insufficient.
 logs,e:=c.chain.logs(ctx,b.rewardBlock,c.Payment,[]any{paySetTopic,id,o.ID});if e!=nil{return v,e}
 var settled *rewardLog;for i:=range logs{l:=&logs[i];if len(l.Topics)!=3||l.Topics[0]!=paySetTopic||l.Topics[1]!=id||l.Topics[2]!=o.ID{return v,ErrInvalid};if l.Data==commerceInt(5){if settled!=nil{return v,ErrInvalid};settled=l}}
 if settled==nil{return v,ErrInvalid}
 split,e:=c.chain.logs(ctx,b.rewardBlock,c.Settlement,[]any{paySplitTopic,id});if e!=nil||len(split)!=1{return v,ErrInvalid}
 l:=split[0];if len(l.Topics)!=3||l.Topics[0]!=paySplitTopic||l.Topics[1]!=id||rewardAddr(l.Topics[2])!=o.Payee||l.TransactionHash!=settled.TransactionHash||l.BlockHash!=settled.BlockHash||l.Data!=commerceNum(a)+commerceInt(10000)[2:]{return v,ErrInvalid}
 var block struct{Hash,Number,Timestamp string};if e=c.chain.rpc(ctx,"eth_getBlockByNumber",[]any{settled.BlockNumber,false},&block);e!=nil||block.Hash!=settled.BlockHash||block.Number!=settled.BlockNumber||!rewardQuantity.MatchString(block.Timestamp)||!rewardUint(block.Timestamp).IsInt64(){return v,ErrInvalid}
 at:=rewardUint(block.Timestamp).Int64();if at<o.Created.Unix()-60||at>o.Expires||at>b.Time{return v,ErrInvalid}
 delivered,e:=c.chain.one(ctx,b.rewardBlock,c.Refund,"843f3a6f",id);if e!=nil||rewardUint(delivered).Cmp(rewardUint(w[11]))>0||rewardUint(w[11]).Cmp(a)>0{return v,ErrInvalid}
 v.Payment=id;v.Transaction=settled.TransactionHash;v.PaidAt=at;v.RefundDelivered=rewardUint(delivered).String();v.State="paid"
 if o.Days>0{v.AccessUntil=at+int64(o.Days)*86400;if b.Time>=v.AccessUntil||time.Now().Unix()>=v.AccessUntil{v.State="expired"}}
 if status==6||status==7||w[11]!=commerceZero{
  v.State="refund-authorized";if rewardUint(delivered).Cmp(rewardUint(w[11]))==0{v.State="partially-refunded";if rewardUint(delivered).Cmp(a)==0{v.State="refunded"}}
 }
 return v,nil
}
func(c *CommerceConfig) invoiceIntent(ctx context.Context,b commerceBlock,o StudioOrder)(CommerceIntent,error){
 if o.Cancelled||b.Time>=o.Expires||c.merchant(ctx,b,o.Merchant,o.Payee)!=nil{return CommerceIntent{},ErrInvalid}
 exists,e:=c.invoice(ctx,b,o);if e!=nil||exists{return CommerceIntent{},ErrInvalid}
 a,e:=commerceAmount(o.Amount);if e!=nil{return CommerceIntent{},e};asset,e:=c.chain.one(ctx,b.rewardBlock,c.Quote,"e7eceeea");if e!=nil||asset==commerceZero{return CommerceIntent{},ErrInvalid}
 return c.intent(o.Payee,c.Invoice,"0219a633",big.NewInt(0),o.Expires,o.ID,o.Merchant,sponsoredWord(o.Payee),commerceZero,currency420,commerceNum(a),commerceInt(o.Expires),commerceInt(o.RefundUntil),commerceZero,commerceInt(1),commerceZero,commerceZero,asset,commerceZero,commerceZero,commerceInt(1)),nil
}
func(c *CommerceConfig) checkoutIntent(ctx context.Context,b commerceBlock,o StudioOrder)(CommerceIntent,error){
 if o.Cancelled||b.Time>=o.Expires||c.merchant(ctx,b,o.Merchant,o.Payee)!=nil{return CommerceIntent{},ErrInvalid}
 v,e:=c.state(ctx,b,o);if e!=nil||v.State!="awaiting-payment"{return CommerceIntent{},ErrInvalid}
 nonce,e:=commerceRandom();if e!=nil{return CommerceIntent{},e}
 q,e:=c.chain.words(ctx,b.rewardBlock,c.Quote,"aa45e467",o.ID,sponsoredWord(o.Payer),nonce,commerceInt(b.Time))
 a,e2:=commerceAmount(o.Amount);if e!=nil||e2!=nil||len(q)!=5||q[0]==commerceZero||rewardAddr(q[1])!=o.Payee||rewardAddr(q[2])!=o.Payee||q[3]!=commerceNum(a)||!rewardUint(q[4]).IsInt64(){return CommerceIntent{},ErrInvalid}
 expires:=rewardUint(q[4]).Int64();if expires<=time.Now().Unix()||expires>b.Time+42||expires>o.Expires{return CommerceIntent{},ErrInvalid}
 return c.intent(o.Payer,c.Router,"fdec5340",a,expires,o.ID,nonce,commerceInt(b.Time),q[0]),nil
}
