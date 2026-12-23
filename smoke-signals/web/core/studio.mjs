import {el,link} from "./shell-components.mjs";
import {verifyEcosystemTransaction} from "./ecosystem.mjs";
import {walletFor,from420,show420,amount} from "./rewards.mjs";
const hash=/^0x[0-9a-f]{64}$/;const address=/^0x[0-9a-f]{40}$/;const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const quantity=/^0x(0|[1-9a-f][0-9a-f]*)$/;
function need(v){if(!v)throw Error("Commercial request rejected");}
export function validateStudioIntent(v,c){
 need(v&&v.ChainID===c.chainId&&v.From===c.wallet&&address.test(v.From)&&address.test(v.To)&&/^0x[0-9a-f]{8}(?:[0-9a-f]{64})*$/.test(v.Data)&&quantity.test(v.Value));
 need(Number.isSafeInteger(v.ExpiresAt)&&v.ExpiresAt>=0&&(!v.ExpiresAt||v.ExpiresAt>Math.floor(Date.now()/1000)));
 return Object.freeze({to:v.To,data:v.Data,value:v.Value});
}
export function validateDisputeIntent(v,c,payment,claim,remedy){
 const tx=validateStudioIntent(v,c);need(hash.test(payment)&&hash.test(claim)&&hash.test(remedy)&&v.Value==="0x0"&&v.ExpiresAt>Math.floor(Date.now()/1000)&&v.Data.length===10+6*64&&v.Data.startsWith("0x9a1a3815"));
 const words=v.Data.slice(10).match(/.{64}/g);need(words[2]==="981d7a5a1f7e2ff23e51aacb28e2009060c7aa65481c3b20be2398ec6577c4e4"&&words[3]===payment.slice(2)&&words[4]===claim.slice(2)&&words[5]===remedy.slice(2));
 return tx;
}
async function disputeAPI(method,body,query){
 const r=await fetch("/api/v1/ecosystem/dispute"+(query?"?"+new URLSearchParams(query):""),{method,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body?{"Content-Type":"application/json"}:{})},body:body?JSON.stringify(body):undefined});if(!r.ok)throw Error("Dispute unavailable");return r.json();
}
export function aggregateRewards(rows){
 let paid=0n,reserved=0n;for(const v of rows){if(v.state==="paid")paid+=amount(v.amountKief);else if(v.state==="reserved")reserved+=amount(v.amountKief);}
 return {paid:String(paid),reserved:String(reserved)};
}
async function api(path="",method="GET",body,signal){
 const r=await fetch("/api/v1/studio"+path,{method,signal,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});
 if(!r.ok)throw Error("Creator Studio request unavailable ("+r.status+")");return r.json();
}
function field(d,parent,label,type="text",value=""){const l=el(d,"label","",label+" "),i=el(d,type==="textarea"?"textarea":"input");if(type!=="textarea")i.type=type;else i.rows=5;i.value=value;l.append(i);parent.append(l,el(d,"div"));return i;}
function section(d,root,name){const v=el(d,"section","state-panel");v.append(el(d,"h2","",name));root.append(v);return v;}
function choice(d,root,label,values){const l=el(d,"label","",label+" "),s=el(d,"select");for(const value of values){const o=el(d,"option","",value);o.value=value;s.append(o);}l.append(s);root.append(l);return s;}
const display=n=>n==null?"Withheld (small cohort)":String(n);
export function mountStudio(root){
 const d=root.ownerDocument,area=el(d,"section","state-panel"),status=el(d,"p"),content=el(d,"div");area.append(status,content);root.append(area);
 let active=true,epoch=0,request=null;const premiumBodies=new Set();const clearPremium=()=>{for(const node of premiumBodies)node.remove();premiumBodies.clear();};
 const current=()=>active&&navigator.onLine&&d.visibilityState==="visible"&&root.contains(area);
 const fail=e=>{if(active)status.textContent="Request unavailable or rejected. No payment or access is assumed.";}
 const button=(label,run)=>{const b=el(d,"button","ss-button",label);b.type="button";b.onclick=async()=>{b.disabled=true;try{need(current());await run();}catch(e){fail(e);}finally{b.disabled=false;}};return b;};
 const send=async(c,v)=>{const tx=validateStudioIntent(v,c),wallet=await walletFor(c);need(wallet.account===v.From);validateStudioIntent(v,c);const id=await wallet.send(tx);if(active)status.textContent="Wallet submitted "+id+"; awaiting canonical confirmation. Refresh to reconcile.";};
 const mutate=async(path,method,body)=>{await api(path,method,body);await load();};
 const load=async()=>{const gen=++epoch;request?.abort();clearPremium();content.replaceChildren();if(!current())return;request=new AbortController();try{
  const v=await api("","GET",undefined,request.signal);if(!current()||gen!==epoch)return;
  status.textContent="Creator Studio · your publications and aggregated engagement. No impression tracking.";
  const dash=section(d,content,"Activity dashboard");
  for(const [label,value] of [["Published",v.Published],["Drafts",v.Drafts],["Scheduled",v.Scheduled],["Followers",display(v.Followers)],["Following",display(v.Following)],["Unique engaged audience",display(v.EngagedAudience)]])dash.append(el(d,"p","",label+": "+value));
  const report=el(d,"a","primary-link","Download privacy-safe analytics JSON");report.href="/api/v1/studio/export";report.download="smokesignals-analytics.json";dash.append(report);
  const performance=section(d,content,"Publication performance and schedule");
  performance.append(el(d,"p","","Recent 100 owned publications; engagement counts reflect currently visible public activity. Small cohorts withheld. No view estimates."));
  for(const p of v.Publications||[]){
   const card=el(d,"article","post-card");card.append(el(d,"strong","",p.State+" · "+p.Audience),el(d,"p","",p.ID),el(d,"p","","Likes "+display(p.Likes)+" · Reposts "+display(p.Reposts)+" · Reply authors "+display(p.Replies)+" · Quote authors "+display(p.Quotes)));
   if(p.ScheduledAt)card.append(el(d,"p","","Scheduled "+new Date(p.ScheduledAt).toLocaleString()));
   const cmd=(action,scheduledAt)=>mutate("/schedule","POST",{commandId:crypto.randomUUID(),action,id:p.ID,revision:p.Revision,...(scheduledAt?{scheduledAt}:{})});
   if(p.State==="draft"){const when=field(d,card,"Publish at local date and time","datetime-local");card.append(button("Schedule publication",()=>{need(when.value);const at=new Date(when.value);need(Number.isFinite(at.getTime())&&at.getTime()>Date.now());return cmd("schedule",at.toISOString());}),button("Publish now",()=>cmd("publish")));}
   if(p.State==="scheduled")card.append(button("Return to draft",()=>cmd("unschedule")));
   performance.append(card);
  }
  const eligibility=section(d,content,"Contribution eligibility and campaign earnings");for(const p of v.Eligibility||[])eligibility.append(el(d,"p","",p.Publication+" · "+p.State+" · "+new Date(p.RequestedAt).toLocaleString()));
  if(v.RewardAvailable){const totals=aggregateRewards(v.Rewards||[]);eligibility.append(el(d,"p","","Recent canonical rewards: reserved "+show420(totals.reserved)+" · paid "+show420(totals.paid)));for(const r of v.Rewards||[])eligibility.append(el(d,"p","",r.publication+" · "+r.state+" · "+show420(r.amountKief)+" · "+r.campaign));}else eligibility.append(el(d,"p","","Canonical reward authority unavailable; no zero balance inferred."));
  eligibility.append(link(d,"rewards","Manage reward and sponsored campaign participation",{cls:"primary-link"}));
  const c=await api("/commerce","GET",undefined,request.signal);if(!current()||gen!==epoch)return;
  const biz=section(d,content,"Business and advertiser account");
  biz.append(el(d,"p","","Commercial merchant authority belongs to 420Pay. Registration does not confer legal advertising approval. No app custody or automatic subscription debit."));
  if(c.business?.Merchant)biz.append(el(d,"p","",c.business.Label+" · "+c.business.Merchant+" · "+(c.business.Enabled?"Enabled":"Disabled")));
  if(c.business?.Enabled)biz.append(button("Disable business listing",()=>mutate("/disable-business","POST")));
  if(c.available){
   const merchant=field(d,biz,"Canonical merchant ID","text",c.business?.Merchant||"");const label=field(d,biz,"Business display label","text",c.business?.Label||"");
   biz.append(button("Register merchant with 420Wallet",async()=>{const v=await api("/merchant-intent","POST");need(hash.test(v.merchant));merchant.value=v.merchant;await send(c,v.intent);}),button("Verify and enable business",()=>mutate("/business","PUT",{merchant:merchant.value.trim(),label:label.value.trim()})));
  }else biz.append(el(d,"p","","Commercial settlement unavailable. Publishing and existing cancellation controls remain independent."));
  const offers=section(d,content,"Tips and optional subscriptions");
  offers.append(el(d,"p","","Tips are one-time. Paid subscriptions grant 30 days of subscriber access after canonical settlement. Renewal is a new voluntary purchase; cancellation never automatically refunds. Network gas is separate."));
  if(c.available&&c.business?.Enabled){const kind=choice(d,offers,"Offer type",["tip","subscription"]),title=field(d,offers,"Offer title"),price=field(d,offers,"Exact price in $420");offers.append(button("Create offer",()=>mutate("/offer","POST",{kind:kind.value,title:title.value.trim(),price:String(from420(price.value.trim()))})));}
  for(const x of c.offers||[]){const card=el(d,"article","post-card");card.append(el(d,"strong","",x.Title),el(d,"p","",x.Creator+" · "+x.Kind+" · "+show420(x.Price)+(x.Days?" / 30 days":" one time")+(x.Enabled?"":" · disabled")));
   if(x.Own&&x.Enabled)card.append(button("Disable offer",()=>mutate("/disable-offer","POST",{id:x.ID})));
   if(!x.Own&&x.Enabled&&c.available)card.append(button(x.Kind==="tip"?"Request tip invoice":"Request subscription invoice",()=>mutate("/order","POST",{offer:x.ID})));offers.append(card);}
  const premium=section(d,content,"Premium subscriber content");
  premium.append(el(d,"p","","Premium text is disclosed and retrieved only after current authorization. No public-feed body or preview is published."));
  const own=(c.offers||[]).filter(x=>x.Own&&x.Kind==="subscription"&&x.Enabled);
  if(c.available&&own.length){const id=choice(d,premium,"Subscription offer ID",own.map(x=>x.ID)),title=field(d,premium,"Premium title"),body=field(d,premium,"Private premium text","textarea");premium.append(button("Publish disclosed premium content",()=>mutate("/premium","POST",{offer:id.value,title:title.value.trim(),body:body.value}))); }
  for(const x of c.premium||[]){const card=el(d,"article","post-card");card.append(el(d,"strong","","Premium · "+x.Title),el(d,"p","","Subscription offer: "+x.Offer));
   if(x.Enabled||x.Own)card.append(button("Open premium content",async()=>{clearPremium();const generation=epoch,v=await api("/premium/"+x.ID);need(current()&&generation===epoch&&card.isConnected);const body=el(d,"p","",v.body);card.append(body);premiumBodies.add(body);}));
   if(x.Own&&x.Enabled)card.append(button("Withdraw content",()=>mutate("/withdraw-premium","POST",{id:x.ID})));premium.append(card);}
  const history=section(d,content,"Canonical commercial transactions");
  if(c.available){history.append(el(d,"p","","Recent "+c.historyLimit+" orders only · verified gross delivered "+show420(c.grossKief)+" · delivered refunds "+show420(c.refundDeliveredKief)+" · net delivered "+show420(c.netDeliveredKief)));if(c.historyComplete===false)history.append(el(d,"p","","Some transactions could not be verified. Totals exclude them; do not treat this as a complete settlement report."));
   for(const x of c.history||[]){const card=el(d,"article","post-card");card.append(el(d,"strong","",x.Role+" · "+x.Kind+" · "+x.State),el(d,"p","",show420(x.Amount)+" · "+x.ID));
    if(x.Transaction){card.append(el(d,"p","","Canonical transaction "+x.Transaction));card.append(button("Verify through Indexer and Explorer",async()=>{const result=await verifyEcosystemTransaction("payment",x.ID,x.Transaction);if(current())status.textContent=result;}));}if(x.AccessUntil)card.append(el(d,"p","","Term ends "+new Date(x.AccessUntil*1000).toLocaleString()));if(x.Cancelled)card.append(el(d,"p","","Cancelled / no renewal"));
    const intent=async action=>send(c,await api("/transaction-intent","POST",{order:x.ID,action}));
    if(x.Role==="seller"){if(x.State==="awaiting-invoice")card.append(button("Create exact 420Pay invoice",()=>intent("invoice")));if(x.State==="awaiting-payment"||x.State==="cancelled")card.append(button("Close canonical invoice",()=>intent("close")));if(x.State==="paid"||x.State==="expired"&&x.Payment)card.append(button("Fund full authorized refund using Wallet",()=>intent("refund")));}
    if(x.Role==="buyer"){if(x.State==="awaiting-payment"&&!x.Cancelled)card.append(button("Get fresh 420Pay quote and pay",()=>intent("checkout")));if(!x.Cancelled)card.append(button("Cancel / no renewal",()=>mutate("/cancel","POST",{order:x.ID})));}
    if(hash.test(x.Payment||"")){
     const caseId=field(d,card,"Canonical Arbitration case ID");
     card.append(button("Verify dispute case",async()=>{need(hash.test(caseId.value.trim()));const v=await disputeAPI("GET",undefined,{order:x.ID,case:caseId.value.trim()});need(v.Order===x.ID&&v.Payment===x.Payment&&v.Case===caseId.value.trim()&&["open","ruled","finalized"].includes(v.State)&&v.SettlementAuthority==="420Pay");if(current())status.textContent="Arbitration: "+v.State+" · round "+v.Round+" · 420Pay retains remedy and settlement authority.";}));
     if(x.State!=="refunded"){const claim=field(d,card,"Claim evidence commitment (0x + 64 hex digits)"),remedy=field(d,card,"Requested remedy commitment (0x + 64 hex digits)");card.append(button("Open eligible dispute with Wallet",async()=>{const a=claim.value.trim(),b=remedy.value.trim();need(hash.test(a)&&hash.test(b));const v=await disputeAPI("POST",{Order:x.ID,ClaimHash:a,RemedyHash:b});const tx=validateDisputeIntent(v,c,x.Payment,a,b),wallet=await walletFor(c);need(wallet.account===v.From);validateDisputeIntent(v,c,x.Payment,a,b);const submitted=await wallet.send(tx);if(current())status.textContent="Wallet submitted "+submitted+". Verify the canonical case ID after finality; no refund has been authorized.";}));}
    }
    history.append(card);
   }
  }else{history.append(el(d,"p","","Live settlement unavailable; no earnings inferred."));const id=field(d,history,"Your order ID");history.append(button("Cancel / no renewal",()=>{need(hash.test(id.value.trim()));return mutate("/cancel","POST",{order:id.value.trim()});}));}
  const collab=section(d,content,"Sponsor and creator collaboration");
  collab.append(el(d,"p","","Invitations bind an approved canonical campaign to a creator. Acceptance does not grant spending or reward authority."));
  if(c.available&&c.business?.Enabled){const kind=choice(d,collab,"Campaign type",["creator","sponsored"]),campaign=field(d,collab,"Canonical campaign ID"),creator=field(d,collab,"Creator handle");collab.append(button("Invite creator",()=>mutate("/collaboration","POST",{kind:kind.value,campaign:campaign.value.trim(),creator:creator.value.trim()})));}
  for(const x of c.collaborations||[]){const p=el(d,"article","post-card");p.append(el(d,"p","",x.Role+" · "+x.Other+" · "+x.Kind+" · "+x.State+" · "+x.Campaign));if(x.Role==="creator"&&x.State==="invited")for(const action of ["accepted","declined"])p.append(button(action==="accepted"?"Accept collaboration":"Decline collaboration",()=>mutate("/collaboration/respond","POST",{id:x.ID,action})));if(["accepted","invited"].includes(x.State))p.append(button("Withdraw collaboration",()=>mutate("/collaboration/respond","POST",{id:x.ID,action:"withdrawn"})));collab.append(p);}
 }catch(e){if(active&&gen===epoch)fail(e);}};
 const visibility=()=>{clearPremium();if(!current()){epoch++;request?.abort();content.replaceChildren();}else void load();};d.addEventListener("visibilitychange",visibility);window.addEventListener("offline",visibility);window.addEventListener("online",visibility);
 // A displayed body is never a durable cache. Reopen to recheck current state.
 const timer=setInterval(clearPremium,30000);area.prepend(button("Refresh Creator Studio",load));load();return()=>{active=false;epoch++;request?.abort();clearPremium();clearInterval(timer);d.removeEventListener("visibilitychange",visibility);window.removeEventListener("offline",visibility);window.removeEventListener("online",visibility);area.remove();};
}
