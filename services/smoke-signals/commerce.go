package smokesignals

import(
 "context"
 "database/sql"
 "math/big"
 "net/http"
 "strings"
)
const orderColumns="id,offer_id::text,buyer,seller,payer,payee,merchant,amount::text,term_days,created_at,expires_at,refund_until,cancelled"
func scanOrder(r interface{Scan(...any)error})(StudioOrder,error){var o StudioOrder;e:=r.Scan(&o.ID,&o.Offer,&o.Buyer,&o.Seller,&o.Payer,&o.Payee,&o.Merchant,&o.Amount,&o.Days,&o.Created,&o.Expires,&o.RefundUntil,&o.Cancelled);return o,e}
type StudioBusiness struct{Merchant,Label string;Enabled bool}
type StudioOffer struct{ID,Creator,Title,Kind,Price string;Days int;Enabled,Own bool}
type StudioPremium struct{ID,Offer,Title string;Enabled,Own bool}
type StudioCollaboration struct{ID,Campaign,Kind,State,Other,Role string}
func studioText(s string,max int,multiline bool)bool{return strings.TrimSpace(s)!=""&&cleanText(s,max,multiline)}
func(h *Handler) studioOrder(ctx context.Context,subject,id string)(StudioOrder,error){
 return scanOrder(h.db.QueryRowContext(ctx,"SELECT "+orderColumns+" FROM smoke_signals.studio_orders WHERE id=$1 AND (buyer=$2 OR seller=$2)",id,subject))
}
func(h *Handler) studioBusiness(ctx context.Context,subject string)(StudioBusiness,error){
 var v StudioBusiness;e:=h.db.QueryRowContext(ctx,"SELECT merchant,label,enabled FROM smoke_signals.studio_business WHERE subject=$1",subject).Scan(&v.Merchant,&v.Label,&v.Enabled);return v,e
}
func(h *Handler) studioOffers(ctx context.Context,subject string)([]StudioOffer,error){
 rows,e:=h.db.QueryContext(ctx,`SELECT o.id::text,p.handle,o.title,o.kind,o.price::text,o.days,o.enabled,o.creator=$1
 FROM smoke_signals.studio_offers o JOIN smoke_signals.profiles p ON p.subject=o.creator JOIN smoke_signals.studio_business b ON b.subject=o.creator
 WHERE o.creator=$1 OR (o.enabled AND b.enabled AND p.public AND p.status='active' AND smoke_signals.safety_visible('account',o.creator,$1) AND NOT smoke_signals.is_blocked(o.creator,$1))
 ORDER BY (o.creator=$1) DESC,o.id LIMIT 100`,subject);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StudioOffer{};for rows.Next(){var o StudioOffer;if e=rows.Scan(&o.ID,&o.Creator,&o.Title,&o.Kind,&o.Price,&o.Days,&o.Enabled,&o.Own);e!=nil{return nil,e};out=append(out,o)};return out,rows.Err()
}
func(h *Handler) studioPremiumCatalog(ctx context.Context,subject string)([]StudioPremium,error){
 rows,e:=h.db.QueryContext(ctx,`SELECT x.id::text,x.offer_id::text,x.title,x.enabled,o.creator=$1
 FROM smoke_signals.studio_premium x JOIN smoke_signals.studio_offers o ON o.id=x.offer_id JOIN smoke_signals.profiles p ON p.subject=o.creator
 WHERE o.creator=$1 OR (x.enabled AND p.public AND p.status='active' AND smoke_signals.safety_visible('account',o.creator,$1) AND NOT smoke_signals.is_blocked(o.creator,$1))
 ORDER BY (o.creator=$1) DESC,x.created_at DESC,x.id LIMIT 100`,subject);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StudioPremium{};for rows.Next(){var x StudioPremium;if e=rows.Scan(&x.ID,&x.Offer,&x.Title,&x.Enabled,&x.Own);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(h *Handler) studioCollaborations(ctx context.Context,subject string)([]StudioCollaboration,error){
 rows,e:=h.db.QueryContext(ctx,`SELECT x.id::text,x.campaign,x.kind,x.state,p.handle,CASE WHEN x.sponsor=$1 THEN 'sponsor' ELSE 'creator' END
 FROM smoke_signals.studio_collaborations x JOIN smoke_signals.profiles p ON p.subject=CASE WHEN x.sponsor=$1 THEN x.creator ELSE x.sponsor END
 WHERE (x.sponsor=$1 OR x.creator=$1) AND p.status='active' AND NOT smoke_signals.is_blocked(p.subject,$1) ORDER BY x.created_at DESC LIMIT 100`,subject);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StudioCollaboration{};for rows.Next(){var x StudioCollaboration;if e=rows.Scan(&x.ID,&x.Campaign,&x.Kind,&x.State,&x.Other,&x.Role);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(h *Handler) studioHistory(ctx context.Context,subject string,b commerceBlock)([]CommerceState,error){
 rows,e:=h.db.QueryContext(ctx,"SELECT "+orderColumns+" FROM smoke_signals.studio_orders WHERE buyer=$1 OR seller=$1 ORDER BY created_at DESC LIMIT 100",subject);if e!=nil{return nil,e}
 orders:=[]StudioOrder{};for rows.Next(){o,e:=scanOrder(rows);if e!=nil{rows.Close();return nil,e};orders=append(orders,o)};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 out:=[]CommerceState{};for _,o:=range orders{v,e:=h.commerce.state(ctx,b,o);if e!=nil{v=CommerceState{ID:o.ID,Offer:o.Offer,Amount:o.Amount,State:"unverified",Cancelled:o.Cancelled,RefundDelivered:"0"};if o.Days==30{v.Kind="subscription"}else{v.Kind="tip"}};v.Role="buyer";if o.Seller==subject{v.Role="seller"};out=append(out,v)}
 if e=h.commerce.chain.unchanged(ctx,b.rewardBlock);e!=nil{return nil,e};return out,nil
}
func(h *Handler) createStudioOrder(ctx context.Context,subject,offer string)(StudioOrder,error){
 c:=h.commerce;var o StudioOrder;o.Buyer=subject;o.Offer=offer
 b,e:=c.snapshot(ctx,"latest");if e!=nil{return o,e}
 var enabled bool;e=h.db.QueryRowContext(ctx,`SELECT o.creator,o.price::text,o.days,b.merchant,o.enabled AND b.enabled AND p.public AND p.status='active' AND smoke_signals.safety_visible('account',o.creator,$2) AND NOT smoke_signals.is_blocked(o.creator,$2)
 FROM smoke_signals.studio_offers o JOIN smoke_signals.studio_business b ON b.subject=o.creator JOIN smoke_signals.profiles p ON p.subject=o.creator WHERE o.id=$1`,offer,subject).Scan(&o.Seller,&o.Amount,&o.Days,&o.Merchant,&enabled)
 if e!=nil||!enabled||o.Seller==subject{return o,ErrSignalForbidden}
 o.Payer,e=c.wallet(ctx,subject);if e!=nil{return o,e};o.Payee,e=c.wallet(ctx,o.Seller);if e!=nil||o.Payer==o.Payee{return o,ErrSignalForbidden}
 if e=c.merchant(ctx,b,o.Merchant,o.Payee);e!=nil{return o,e}
 price,e:=commerceAmount(o.Amount);max,_:=commerceAmount(c.MaxPriceKief);if e!=nil||price.Cmp(max)>0{return o,ErrInvalid}
 o.ID,e=commerceRandom();if e!=nil{return o,e};o.Expires=b.Time+86400;o.RefundUntil=o.Expires+30*86400
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return o,e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return o,e};status,e:=lockAuthor(ctx,tx,subject);if e!=nil||status!="active"{return o,ErrSignalForbidden}
 var n int;e=tx.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.studio_orders WHERE buyer=$1 AND created_at>clock_timestamp()-interval '24 hours'",subject).Scan(&n);if e!=nil||n>=5{return o,ErrSignalForbidden}
 e=tx.QueryRowContext(ctx,`SELECT count(*) FROM smoke_signals.studio_orders WHERE buyer=$1 AND offer_id=$2 AND expires_at>$3 AND NOT cancelled`,subject,offer,b.Time).Scan(&n);if e!=nil||n>0{return o,ErrSignalConflict}
 var current bool;e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM smoke_signals.studio_offers o JOIN smoke_signals.studio_business b ON b.subject=o.creator JOIN smoke_signals.profiles p ON p.subject=o.creator WHERE o.id=$1 AND o.creator=$2 AND o.price=$3 AND o.days=$4 AND b.merchant=$5 AND o.enabled AND b.enabled AND p.public AND p.status='active' AND smoke_signals.safety_visible('account',o.creator,$6) AND NOT smoke_signals.safety_restricted(o.creator) AND NOT smoke_signals.is_blocked(o.creator,$6))`,o.Offer,o.Seller,o.Amount,o.Days,o.Merchant,subject).Scan(&current);if e!=nil||!current{return o,ErrSignalForbidden}
 e=tx.QueryRowContext(ctx,`INSERT INTO smoke_signals.studio_orders(id,offer_id,buyer,seller,payer,payee,merchant,amount,term_days,expires_at,refund_until) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING created_at`,o.ID,o.Offer,o.Buyer,o.Seller,o.Payer,o.Payee,o.Merchant,o.Amount,o.Days,o.Expires,o.RefundUntil).Scan(&o.Created);if e!=nil{return o,e}
 if e=c.chain.unchanged(ctx,b.rewardBlock);e!=nil{return o,e};return o,tx.Commit()
}
// Premium content is served only through this method. Both finalized payment
// and current refund/identity state must agree; no cached entitlement grants.
func(h *Handler) premiumBody(ctx context.Context,subject,id string)(string,error){
 var owner,offer,body string;var allowed bool
 e:=h.db.QueryRowContext(ctx,`SELECT o.creator,o.id::text,x.body,x.enabled AND p.status='active' AND p.public AND smoke_signals.safety_visible('account',o.creator,$2) AND NOT smoke_signals.is_blocked(o.creator,$2)
 FROM smoke_signals.studio_premium x JOIN smoke_signals.studio_offers o ON o.id=x.offer_id JOIN smoke_signals.profiles p ON p.subject=o.creator WHERE x.id=$1`,id,subject).Scan(&owner,&offer,&body,&allowed)
 if e!=nil{return "",ErrSignalForbidden};if subject==owner{return body,nil};if !allowed||h.commerce==nil{return "",ErrSignalForbidden}
 c:=h.commerce;wallet,e:=c.wallet(ctx,subject);if e!=nil{return "",ErrSignalForbidden}
 final,e:=c.snapshot(ctx,"finalized");if e!=nil{return "",e};latest,e:=c.snapshot(ctx,"latest");if e!=nil{return "",e}
 rows,e:=h.db.QueryContext(ctx,"SELECT "+orderColumns+" FROM smoke_signals.studio_orders WHERE buyer=$1 AND offer_id=$2 AND payer=$3 AND term_days=30 AND created_at>clock_timestamp()-interval '32 days' ORDER BY created_at DESC LIMIT 160",subject,offer,wallet);if e!=nil{return "",e}
 orders:=[]StudioOrder{};for rows.Next(){o,e:=scanOrder(rows);if e!=nil{rows.Close();return "",e};orders=append(orders,o)};e=rows.Err();rows.Close();if e!=nil{return "",e}
 for _,o:=range orders{
  v,e:=c.state(ctx,final,o);if e!=nil{continue};if v.State!="paid"||v.AccessUntil<=latest.Time{continue}
  current,e:=c.state(ctx,latest,o);if e!=nil{continue};if current.State!="paid"||current.Payment!=v.Payment||current.AccessUntil!=v.AccessUntil{continue}
  if c.chain.unchanged(ctx,final.rewardBlock)!=nil||c.chain.unchanged(ctx,latest.rewardBlock)!=nil{return "",ErrInvalid}
  // Recheck current app visibility and current linked Wallet after RPC work.
  var nowAllowed bool;e=h.db.QueryRowContext(ctx,`SELECT x.enabled AND p.status='active' AND p.public AND smoke_signals.safety_visible('account',o.creator,$2) AND NOT smoke_signals.is_blocked(o.creator,$2) FROM smoke_signals.studio_premium x JOIN smoke_signals.studio_offers o ON o.id=x.offer_id JOIN smoke_signals.profiles p ON p.subject=o.creator WHERE x.id=$1`,id,subject).Scan(&nowAllowed);if e!=nil||!nowAllowed{return "",ErrSignalForbidden}
  w,e:=c.wallet(ctx,subject);if e!=nil||w!=wallet||activeNoticeSubject(ctx,h.db,subject)!=nil{return "",ErrSignalForbidden}
  return body,nil
 };return "",ErrSignalForbidden
}
func(h *Handler) campaignSponsor(ctx context.Context,kind,id,wallet string)bool{
 c:=h.commerce;if c==nil{return false}
 if kind=="creator"&&h.rewards!=nil&&h.rewards.ChainID==c.ChainID&&h.rewards.GenesisHash==c.GenesisHash{
  v,e:=h.rewards.campaignProjection(ctx,id);return e==nil&&v.Approved&&v.Sponsor==wallet
 }
 if kind=="sponsored"&&h.sponsored!=nil&&h.sponsored.ChainID==c.ChainID&&h.sponsored.GenesisHash==c.GenesisHash{
  s:=h.sponsored;b,e:=s.snapshot(ctx,true);if e!=nil{return false};v,e:=s.view(ctx,b,id);return e==nil&&v.Approved&&!v.Closed&&v.Sponsor==wallet&&s.chain.unchanged(ctx,b)==nil
 };return false
}
func(h *Handler) serveCommerce(w http.ResponseWriter,r *http.Request,path,subject string){
 ctx:=r.Context();c:=h.commerce
 if path=="studio/commerce"&&r.Method=="GET"{
  offers,e:=h.studioOffers(ctx,subject);if e!=nil{deny(w,503);return};premium,e:=h.studioPremiumCatalog(ctx,subject);if e!=nil{deny(w,503);return};collab,e:=h.studioCollaborations(ctx,subject);if e!=nil{deny(w,503);return}
  business,e:=h.studioBusiness(ctx,subject);if e!=nil&&e!=sql.ErrNoRows{deny(w,503);return}
  out:=map[string]any{"available":false,"offers":offers,"premium":premium,"collaborations":collab,"business":business}
  if c!=nil{wallet,e:=c.wallet(ctx,subject);if e==nil{b,e:=c.snapshot(ctx,"finalized");if e==nil{
   history,e:=h.studioHistory(ctx,subject,b);if e==nil{out["available"]=true;out["wallet"]=wallet;out["chainId"]=c.ChainID;out["history"]=history;out["historyLimit"]=100
    gross,refunds:=new(big.Int),new(big.Int);complete:=true;for _,v:=range history{if v.State=="unverified"{complete=false};if v.Role=="seller"&&v.Payment!=""{n,_:=commerceAmount(v.Amount);gross.Add(gross,n);n,_=new(big.Int).SetString(v.RefundDelivered,10);refunds.Add(refunds,n)}}
    out["historyComplete"]=complete;out["grossKief"]=gross.String();out["refundDeliveredKief"]=refunds.String();out["netDeliveredKief"]=new(big.Int).Sub(gross,refunds).String()
   }
  }}}
  reply(w,200,out);return
 }
 if strings.HasPrefix(path,"studio/premium/")&&r.Method=="GET"{
  id:=strings.TrimPrefix(path,"studio/premium/");if !uuidRE.MatchString(id){deny(w,400);return};body,e:=h.premiumBody(ctx,subject,id);if e!=nil{signalError(w,e);return};reply(w,200,map[string]string{"disclosure":"Premium subscriber content","body":body});return
 }
 // Local cancellation/withdrawal must work even during Pay outages.
 if path=="studio/cancel"&&r.Method=="POST"{
  var in struct{Order string};if !strict(r,&in)||!rewardHash.MatchString(in.Order){deny(w,400);return}
  res,e:=h.db.ExecContext(ctx,"UPDATE smoke_signals.studio_orders SET cancelled=true WHERE id=$1 AND buyer=$2",in.Order,subject);if e!=nil{deny(w,503);return};n,e:=res.RowsAffected();if e!=nil||n!=1{deny(w,403);return};reply(w,200,map[string]string{"state":"cancelled-no-renewal","note":"Already settled access lasts until its term ends unless canonically refunded. Exported or third-party Wallet transactions are not cancelled by this setting."});return
 }
 if path=="studio/disable-offer"&&r.Method=="POST"{
  var in struct{ID string};if !strict(r,&in)||!uuidRE.MatchString(in.ID){deny(w,400);return};res,e:=h.db.ExecContext(ctx,"UPDATE smoke_signals.studio_offers SET enabled=false WHERE id=$1 AND creator=$2",in.ID,subject);if e!=nil{deny(w,503);return};n,_:=res.RowsAffected();if n!=1{deny(w,403);return};reply(w,200,map[string]bool{"updated":true});return
 }
 if path=="studio/withdraw-premium"&&r.Method=="POST"{
  var in struct{ID string};if !strict(r,&in)||!uuidRE.MatchString(in.ID){deny(w,400);return};res,e:=h.db.ExecContext(ctx,"UPDATE smoke_signals.studio_premium SET enabled=false WHERE id=$1 AND offer_id IN(SELECT id FROM smoke_signals.studio_offers WHERE creator=$2)",in.ID,subject);if e!=nil{deny(w,503);return};n,_:=res.RowsAffected();if n!=1{deny(w,403);return};reply(w,200,map[string]bool{"updated":true});return
 }
 if path=="studio/disable-business"&&r.Method=="POST"{
  if _,e:=h.db.ExecContext(ctx,"UPDATE smoke_signals.studio_business SET enabled=false WHERE subject=$1",subject);e!=nil{deny(w,503);return};reply(w,200,map[string]bool{"updated":true});return
 }
 if path=="studio/collaboration/respond"&&r.Method=="POST"{
  var in struct{ID,Action string};if !strict(r,&in)||!uuidRE.MatchString(in.ID)||(in.Action!="accepted"&&in.Action!="declined"&&in.Action!="withdrawn"){deny(w,400);return}
  res,e:=h.db.ExecContext(ctx,`UPDATE smoke_signals.studio_collaborations x SET state=$3 WHERE id=$1 AND ((creator=$2 AND state='invited' AND $3 IN ('accepted','declined')) OR ((sponsor=$2 OR creator=$2) AND state IN ('invited','accepted') AND $3='withdrawn')) AND EXISTS(SELECT 1 FROM smoke_signals.profiles p WHERE p.subject=$2 AND p.status='active') AND ($3<>'accepted' OR (NOT smoke_signals.is_blocked(x.sponsor,x.creator) AND EXISTS(SELECT 1 FROM smoke_signals.profiles p WHERE p.subject=x.sponsor AND p.status='active')))`,in.ID,subject,in.Action);if e!=nil{deny(w,503);return};n,_:=res.RowsAffected();if n!=1{deny(w,403);return};reply(w,200,map[string]bool{"updated":true});return
 }
 if c==nil{deny(w,503);return}
 if r.Method!="POST"&&r.Method!="PUT"{deny(w,405);return}
 wallet,e:=c.wallet(ctx,subject);if e!=nil{deny(w,403);return}
 if path=="studio/order"&&r.Method=="POST"{
  var in struct{Offer string};if !strict(r,&in)||!uuidRE.MatchString(in.Offer){deny(w,400);return};o,e:=h.createStudioOrder(ctx,subject,in.Offer);if e!=nil{signalError(w,e);return};reply(w,200,map[string]any{"order":o.ID,"amountKief":o.Amount,"expiresAt":o.Expires,"state":"awaiting-invoice"});return
 }
 b,e:=c.snapshot(ctx,"latest");if e!=nil{deny(w,503);return}
 if path=="studio/merchant-intent"&&r.Method=="POST"{
  id,e:=commerceRandom();if e!=nil{deny(w,503);return};v:=c.intent(wallet,c.Merchant,"e5b2c983",big.NewInt(0),0,id,sponsoredWord(wallet),sponsoredWord(wallet));reply(w,200,map[string]any{"merchant":id,"intent":v});return
 }
 if path=="studio/business"&&r.Method=="PUT"{
  var in struct{Merchant,Label string};if !strict(r,&in)||!rewardHash.MatchString(in.Merchant)||!studioText(in.Label,80,false){deny(w,400);return}
  if c.merchant(ctx,b,in.Merchant,wallet)!=nil{deny(w,403);return}
  res,e:=h.db.ExecContext(ctx,`INSERT INTO smoke_signals.studio_business(subject,merchant,label) VALUES($1,$2,$3) ON CONFLICT(subject) DO UPDATE SET label=EXCLUDED.label,enabled=true WHERE studio_business.merchant=EXCLUDED.merchant`,subject,in.Merchant,in.Label);if e!=nil{deny(w,409);return};n,_:=res.RowsAffected();if n!=1{deny(w,409);return};reply(w,200,map[string]bool{"updated":true});return
 }
 if path=="studio/offer"&&r.Method=="POST"{
  var in struct{Kind,Title,Price string};if !strict(r,&in)||!studioText(in.Title,100,false)||(in.Kind!="tip"&&in.Kind!="subscription"){deny(w,400);return}
  amount,e:=commerceAmount(in.Price);max,_:=commerceAmount(c.MaxPriceKief);if e!=nil||amount.Cmp(max)>0{deny(w,400);return}
  business,e:=h.studioBusiness(ctx,subject);if e!=nil||!business.Enabled||c.merchant(ctx,b,business.Merchant,wallet)!=nil{deny(w,403);return};id,e:=newSignalID();if e!=nil{deny(w,503);return};days:=0;if in.Kind=="subscription"{days=30}
  if _,e=h.db.ExecContext(ctx,"INSERT INTO smoke_signals.studio_offers(id,creator,kind,title,price,days) VALUES($1,$2,$3,$4,$5,$6)",id,subject,in.Kind,in.Title,in.Price,days);e!=nil{deny(w,503);return};reply(w,200,map[string]string{"id":id});return
 }
 if path=="studio/premium"&&r.Method=="POST"{
  var in struct{Offer,Title,Body string};if !strictRich(r,&in)||!uuidRE.MatchString(in.Offer)||!studioText(in.Title,100,false)||!studioText(in.Body,20000,true){deny(w,400);return};id,e:=newSignalID();if e!=nil{deny(w,503);return}
  res,e:=h.db.ExecContext(ctx,`INSERT INTO smoke_signals.studio_premium(id,offer_id,title,body) SELECT $1,id,$3,$4 FROM smoke_signals.studio_offers WHERE id=$2 AND creator=$5 AND kind='subscription' AND enabled`,id,in.Offer,in.Title,in.Body,subject);if e!=nil{deny(w,503);return};n,_:=res.RowsAffected();if n!=1{deny(w,403);return};reply(w,200,map[string]string{"id":id});return
 }
 if path=="studio/collaboration"&&r.Method=="POST"{
  var in struct{Creator,Campaign,Kind string};if !strict(r,&in)||!handleRE.MatchString(in.Creator)||!rewardHash.MatchString(in.Campaign)||(in.Kind!="creator"&&in.Kind!="sponsored"){deny(w,400);return}
  business,e:=h.studioBusiness(ctx,subject);if e!=nil||!business.Enabled||c.merchant(ctx,b,business.Merchant,wallet)!=nil||!h.campaignSponsor(ctx,in.Kind,in.Campaign,wallet){deny(w,403);return}
  id,e:=newSignalID();if e!=nil{deny(w,503);return};res,e:=h.db.ExecContext(ctx,`INSERT INTO smoke_signals.studio_collaborations(id,sponsor,creator,campaign,kind,state) SELECT $1,$2,p.subject,$3,$4,'invited' FROM smoke_signals.profiles p WHERE p.handle=$5 AND p.subject<>$2 AND p.status='active' AND p.public AND NOT smoke_signals.is_blocked(p.subject,$2) ON CONFLICT DO NOTHING`,id,subject,in.Campaign,in.Kind,in.Creator);if e!=nil{deny(w,503);return};n,_:=res.RowsAffected();if n!=1{deny(w,409);return};reply(w,200,map[string]string{"id":id,"state":"invited"});return
 }
 if path=="studio/transaction-intent"&&r.Method=="POST"{
  var in struct{Order,Action string};if !strict(r,&in)||!rewardHash.MatchString(in.Order){deny(w,400);return};o,e:=h.studioOrder(ctx,subject,in.Order);if e!=nil{deny(w,403);return}
  var v CommerceIntent
  switch in.Action{
  case "invoice":
   if subject!=o.Seller||wallet!=o.Payee{deny(w,403);return};v,e=c.invoiceIntent(ctx,b,o)
  case "checkout":
   if subject!=o.Buyer||wallet!=o.Payer{deny(w,403);return};seller,e2:=c.wallet(ctx,o.Seller);if e2!=nil||seller!=o.Payee{deny(w,403);return};var open bool
   if h.db.QueryRowContext(ctx,`SELECT p.status='active' AND NOT smoke_signals.safety_restricted($1) AND NOT smoke_signals.safety_restricted($2) AND NOT smoke_signals.is_blocked($1,$2) FROM smoke_signals.profiles p WHERE p.subject=$1`,o.Seller,o.Buyer).Scan(&open)!=nil||!open{deny(w,403);return};v,e=c.checkoutIntent(ctx,b,o)
  case "close":
   if subject!=o.Seller||wallet!=o.Payee{deny(w,403);return};exists,e2:=c.invoice(ctx,b,o);if e2!=nil||!exists{deny(w,403);return};v=c.intent(wallet,c.Invoice,"39c79e0c",big.NewInt(0),0,o.ID)
  case "refund":
   if subject!=o.Seller||wallet!=o.Payee||b.Time>o.RefundUntil||c.merchant(ctx,b,o.Merchant,o.Payee)!=nil{deny(w,403);return};s,e2:=c.state(ctx,b,o);if e2!=nil||s.Payment==""||(s.State!="paid"&&s.State!="expired"){deny(w,403);return};id,e2:=commerceRandom();if e2!=nil{deny(w,503);return};amount,e2:=commerceAmount(o.Amount);if e2!=nil{deny(w,503);return};v=c.intent(wallet,c.Refund,"38e67eeb",amount,o.RefundUntil,id,s.Payment,commerceNum(amount),commerceZero)
  default:deny(w,400);return
  }
  if e!=nil||c.chain.unchanged(ctx,b.rewardBlock)!=nil{deny(w,403);return};reply(w,200,v);return
 }
 deny(w,405)
}
