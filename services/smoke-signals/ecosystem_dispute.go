package smokesignals
import("context";"net/http";"net/url";"math/big";"time")
type DisputeIntentRequest struct{Order,ClaimHash,RemedyHash string}
type DisputeCaseView struct{Case,Order,Payment,State string;Round uint8;AppealDeadline uint64;FinalizedHash string;SettlementAuthority string}
func(h *Handler) disputeContext(ctx context.Context,subject,order string)(StudioOrder,CommerceState,rewardBlock,string,error){
 var o StudioOrder;var v CommerceState;var b rewardBlock;c:=h.ecosystemRegistry;pay:=h.commerce
 if c==nil||pay==nil||c.ArbitrationCaseRegistry==""||c.ChainID!=pay.ChainID||c.GenesisHash!=pay.GenesisHash||c.Services["pay"].Implementation!=pay.Router||!rewardHash.MatchString(order){return o,v,b,"",ErrSignalForbidden}
 var e error;o,e=h.studioOrder(ctx,subject,order);if e!=nil{return o,v,b,"",ErrSignalForbidden}
 wallet,e:=pay.wallet(ctx,subject);if e!=nil||wallet!=o.Payer&&wallet!=o.Payee||subject==o.Buyer&&wallet!=o.Payer||subject==o.Seller&&wallet!=o.Payee{return o,v,b,"",ErrSignalForbidden}
 p,e:=pay.snapshot(ctx,"finalized");if e!=nil{return o,v,b,"",e};b,e=c.snapshot(ctx);if e!=nil||b.Hash!=p.Hash||b.Number!=p.Number{return o,v,b,"",ErrInvalid}
 v,e=pay.state(ctx,p,o);if e!=nil||!rewardHash.MatchString(v.Payment)||v.Payment==commerceZero{return o,v,b,"",ErrSignalForbidden}
 for _,name:=range []string{"pay","arbitration"}{if _,e=c.resolve(ctx,b,c.Services[name]);e!=nil{return o,v,b,"",e}}
 ar:=c.Services["arbitration"].Implementation;cases,e:=c.chain.one(ctx,b,ar,"b5cbc49b");if e!=nil||rewardAddr(cases)!=c.ArbitrationCaseRegistry{return o,v,b,"",ErrInvalid}
 if e=c.code(ctx,b,c.ArbitrationCaseRegistry,c.ArbitrationCaseCodeSHA256);e!=nil{return o,v,b,"",e}
 return o,v,b,wallet,nil
}
func(h *Handler) serveEcosystemDispute(w http.ResponseWriter,r *http.Request){
 ctx,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel();subject,e:=h.viewer(r);if e!=nil||subject==""{deny(w,401);return}
 if e=activeNoticeSubject(ctx,h.db,subject);e!=nil{deny(w,403);return}
 c:=h.ecosystemRegistry;if c==nil||h.commerce==nil{deny(w,503);return}
 if r.Method=="POST"{
  var restricted bool;if e=h.db.QueryRowContext(ctx,"SELECT smoke_signals.safety_restricted($1)",subject).Scan(&restricted);e!=nil{deny(w,503);return};if restricted{deny(w,403);return}
  if r.Header.Get("Origin")!=Origin||r.URL.RawQuery!=""{deny(w,403);return};var in DisputeIntentRequest;if !strict(r,&in)||!rewardHash.MatchString(in.ClaimHash)||!rewardHash.MatchString(in.RemedyHash)||in.ClaimHash==commerceZero||in.RemedyHash==commerceZero{deny(w,400);return}
  o,p,b,wallet,e:=h.disputeContext(ctx,subject,in.Order);if e!=nil{signalError(w,e);return}
  if p.State=="refunded"{deny(w,403);return}
  policy,e:=c.chain.words(ctx,b,c.Services["arbitration"].Implementation,"a3f685f9",c.PayDisputeDomain);if e!=nil||len(policy)!=7||policy[5]!=commerceInt(1)||policy[6]!=commerceInt(1){deny(w,503);return}
  other:=o.Payee;if wallet==o.Payee{other=o.Payer}
  if other==wallet||c.chain.unchanged(ctx,b)!=nil{deny(w,503);return}
  // Intent only. Wallet executes with explicit user approval. Canonical Pay alone
  // controls refunds, remedies and payment state; this endpoint cannot execute.
  intent:=h.commerce.intent(wallet,c.ArbitrationCaseRegistry,"9a1a3815",big.NewInt(0),time.Now().Unix()+120,c.PayDisputeDomain,sponsoredWord(other),payPaymentComponent,p.Payment,in.ClaimHash,in.RemedyHash)
  reply(w,200,intent);return
 }
 if r.Method!="GET"{deny(w,405);return};q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil||len(q)!=2||len(q["order"])!=1||len(q["case"])!=1||!rewardHash.MatchString(q.Get("case")){deny(w,400);return}
 o,p,b,_,e:=h.disputeContext(ctx,subject,q.Get("order"));if e!=nil{signalError(w,e);return}
 id:=q.Get("case");v,e:=c.chain.words(ctx,b,c.Services["arbitration"].Implementation,"487e19d5",id)
 if e!=nil||len(v)!=18||v[17]!=commerceInt(1)||v[2]!=c.PayDisputeDomain||v[3]!=payPaymentComponent||v[4]!=p.Payment{deny(w,403);return}
 a,z:=rewardAddr(v[0]),rewardAddr(v[1]);if !(a==o.Payer&&z==o.Payee||a==o.Payee&&z==o.Payer){deny(w,403);return}
 state:=rewardUint(v[16]);round:=rewardUint(v[15]);deadline:=rewardUint(v[13]);if !state.IsUint64()||state.Uint64()<1||state.Uint64()>3||!round.IsUint64()||round.Uint64()>255||!deadline.IsUint64()||c.chain.unchanged(ctx,b)!=nil{deny(w,503);return}
 reply(w,200,DisputeCaseView{Case:id,Order:o.ID,Payment:p.Payment,State:[]string{"","open","ruled","finalized"}[state.Uint64()],Round:uint8(round.Uint64()),AppealDeadline:deadline.Uint64(),FinalizedHash:b.Hash,SettlementAuthority:"420Pay"})
}
