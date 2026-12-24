export const APP="0xf853af19b836ea756f48746e8dd6478f9cacfef8962e6e3f975320097cee1791";
export const TYPES=Object.freeze({PHOTO:"0xcb195860f35c5db7f09620793288eafb2ff0bd6b81f8f65bd99841a5abdd3a68",CAROUSEL:"0x73645cdb5f80c3c69c3e16fcbc536853fe176eabf9abb2b560c2108a87845cc5",REEL:"0xf297088d72a0bd46a1d32388bc42e7a63881978727b77c58dd8c95e78cc3d00f"});
const hash=/^0x[0-9a-f]{64}$/;const address=/^0x[0-9a-f]{40}$/;const quantity=/^0x(0|[1-9a-f][0-9a-f]*)$/;
function need(v){if(!v)throw Error("Unverified reward request");}
export function amount(v){need(typeof v==="string"&&/^(0|[1-9][0-9]*)$/.test(v)&&v.length<=78);const n=BigInt(v);need(n<2n**256n);return n;}
export function from420(v){need(typeof v==="string"&&/^(0|[1-9][0-9]*)(\.[0-9]{1,18})?$/.test(v)&&v.length<=79);const [w,f=""]=v.split(".");return amount(String(BigInt(w)*10n**18n+BigInt(f.padEnd(18,"0"))));}
export function show420(k){const v=amount(k);const f=String(v%10n**18n).padStart(18,"0").replace(/0+$/,"");return String(v/10n**18n)+(f?"."+f:"")+" $420";}
function word(v){if(typeof v==="bigint"){need(v>=0n&&v<2n**256n);return v.toString(16).padStart(64,"0");}need(typeof v==="string"&&(hash.test(v)||address.test(v)));return v.slice(2).padStart(64,"0");}
function tx(to,selector,args,value=0n){need(address.test(to)&&to!=="0x"+"0".repeat(40));return Object.freeze({to,data:"0x"+selector+args.map(word).join(""),value:"0x"+value.toString(16)});}
export function planCampaign(config,limits,plan){
 need(config.available===true&&limits.Paused===false&&Object.hasOwn(TYPES,plan.type));
 const rate=amount(limits.Rates[plan.type]),account=from420(plan.account),budget=from420(plan.budget);
 need(rate>0n&&rate<=amount(limits.MaxContribution)&&account>=rate&&account<=amount(limits.MaxAccount)&&budget>=account&&budget<=amount(limits.MaxBudget));
 need(Number.isSafeInteger(plan.startsAt)&&Number.isSafeInteger(plan.endsAt)&&plan.startsAt>=0&&plan.endsAt-plan.startsAt>=604800&&plan.endsAt-plan.startsAt<=2592000);
 return tx(config.campaignRegistry,"7cf74791",[APP,TYPES[plan.type],config.admission,rate,account,budget,BigInt(plan.startsAt),BigInt(plan.endsAt)]);
}
export function planFund(config,view,account){
 need(view.CanFund===true&&view.Approved===true&&view.Active===false&&view.Sponsor===account&&hash.test(view.Campaign)&&Object.hasOwn(TYPES,view.Type)&&amount(view.Funded)===0n&&amount(view.Accrued)===0n&&amount(view.Budget)>0n);
 return tx(config.pool,"bf14c119",[view.Campaign],amount(view.Budget));
}
export function planActivation(config,view,account,active){
 need(view.Sponsor===account&&hash.test(view.Campaign)&&typeof active==="boolean"&&(!active||view.Approved===true&&view.CanActivate===true));
 return tx(config.campaignRegistry,"6485d678",[view.Campaign,active?1n:0n]);
}
export function planClaim(config,reward,account){
 need(reward.State!=="paid"&&reward.state==="reserved"&&reward.beneficiary===account&&hash.test(reward.rewardId)&&amount(reward.amountKief)>0n);
 return tx(config.distributor,"96c144f0",[reward.rewardId,account]);
}
export function planConsent(config,enabled){need(typeof enabled==="boolean");return tx(config.admission,"19700678",[APP,enabled?1n:0n]);}

export async function walletFor(config){
 let wallet=null;const listener=e=>{const p=e.detail?.provider;if(e.detail?.info?.name==="420 Wallet"&&p?.is420Wallet===true)wallet=p;};
 window.addEventListener("eip6963:announceProvider",listener);window.dispatchEvent(new Event("eip6963:requestProvider"));window.removeEventListener("eip6963:announceProvider",listener);wallet=wallet||window.ethereum;
 need(config.available===true&&wallet?.is420Wallet===true&&typeof wallet.request==="function"&&quantity.test(config.chainId));
 const accounts=await wallet.request({method:"eth_requestAccounts"});need(Array.isArray(accounts)&&accounts.length===1);
 const account=String(accounts[0]).toLowerCase();need(address.test(account)&&await wallet.request({method:"eth_chainId"})===config.chainId);
 const network=async()=>{const b=await wallet.request({method:"eth_getBlockByNumber",params:["0x0",false]});need(hash.test(config.genesisHash)&&b?.hash?.toLowerCase()===config.genesisHash);};await network();
 return {account,async send(intent){
 const current=await wallet.request({method:"eth_accounts"});need(current.length===1&&String(current[0]).toLowerCase()===account&&await wallet.request({method:"eth_chainId"})===config.chainId);
 await network();need([config.admission,config.distributor,config.campaignRegistry,config.pool,...(config.extraPinnedTargets||[])].includes(intent.to));const code=await wallet.request({method:"eth_getCode",params:[intent.to,"latest"]});need(typeof code==="string"&&/^0x(?:[a-fA-F0-9]{2})+$/.test(code));const bytes=Uint8Array.from(code.slice(2).match(/../g).map(x=>parseInt(x,16)));const digest=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",bytes)),x=>x.toString(16).padStart(2,"0")).join("");need(config.codeSHA256?.[intent.to]===digest);
 const id=await wallet.request({method:"eth_sendTransaction",params:[{...intent,from:account,chainId:config.chainId}]});need(hash.test(String(id).toLowerCase()));return String(id).toLowerCase();
 }};
}
export function initRewards(api,valid){
 const panel=document.getElementById("creator-rewards"),status=document.getElementById("creator-rewards-status"),content=document.getElementById("creator-rewards-content");
 let epoch=0,enabled=false,busy=false;
 const current=t=>enabled&&valid()&&epoch===t;
 const node=(tag,txt)=>{const e=document.createElement(tag);if(txt!==undefined)e.textContent=txt;return e;};
 const input=(parent,label,max=66)=>{const l=node("label",label),i=node("input");i.maxLength=max;l.append(i);parent.append(l);return i;};
 const button=(parent,label,run)=>{const b=node("button",label);b.type="button";b.addEventListener("click",()=>void act(run));parent.append(b);return b;};
 function clear(){epoch++;enabled=false;busy=false;panel.hidden=true;content.replaceChildren();status.textContent="";}
 async function act(fn){if(!enabled||!valid()||busy)return;busy=true;const t=epoch;try{await fn(t);}catch{if(current(t))status.textContent="Request rejected or canonical authority unavailable. No reward or payout is assumed.";}finally{if(current(t))busy=false;}}
 const path="/api/v1/rewards";
 const submitted=async(t,config,intent,w)=>{if(!current(t))return;const id=await w.send(intent);if(current(t))status.textContent="Wallet submitted "+id+". Awaiting finalized canonical state; refresh to reconcile.";};
 async function load(t,after="",kind=""){
  const query=after?"?"+new URLSearchParams({after,kind}):"";
  const data=await api(path+query);if(!current(t))return;content.replaceChildren();
  if(!data.available){status.textContent="Creator rewards inactive. Ordinary ShutterBud participation remains available.";return;}
  status.textContent="Finalized creator rewards. No app-held balance or signing key.";
  content.append(node("p","Voluntary creator review. Canonical beneficiary, reward amounts and commitments are public on chain. Withdrawal stops new reviews; earned claims remain."));
  if(data.canRequest||data.consent)button(content,data.consent?"Withdraw application review consent":"Enable application review consent",async k=>{await api(path+"/consent","PUT",{enabled:!data.consent});if(current(k))await load(k);});
  for(const opt of [true,false])button(content,opt?"Opt in using 420Wallet":"Revoke on-chain creator consent",async k=>{
   if(!opt)await api(path+"/consent","PUT",{enabled:false});
   const fresh=await api(path);if(!current(k))return;const w=await walletFor(fresh);await submitted(k,fresh,planConsent(fresh,opt),w);
  });
  if(data.canRequest){const root=node("select");for(const [v,l] of [["post","Photo or carousel"],["visual","Reel"]]){const o=node("option",l);o.value=v;root.append(o);}content.append(root);
   const publication=input(content,"Original publication UUID",36);button(content,"Request independent creator review",async k=>{const v=await api(path+"/request","POST",{rootKind:root.value,publication:publication.value.trim()});if(current(k))status.textContent=v.kind+" review requested. No reward accrued. Source "+v.source;});
  }
  content.append(node("h3","Finalized entitlements"));
  if(!(data.history||[]).length)content.append(node("p","No finalized entitlements on this page."));
  for(const v of data.history||[]){const item=node("article");item.className="experience-row";item.append(node("p",show420(v.amountKief)+" · "+v.state),node("p","Accrual: "+v.accrualTx));if(v.paymentTx)item.append(node("p","Payment: "+v.paymentTx));
   if(v.state==="reserved")button(item,"Claim using 420Wallet",async k=>{const fresh=await api(path+query);if(!current(k))return;const reward=fresh.history.find(x=>x.rewardId===v.rewardId);need(reward);const w=await walletFor(fresh);await submitted(k,fresh,planClaim(fresh,reward,w.account),w);});content.append(item);}
  if(data.next)button(content,"Next entitlement page",k=>load(k,data.next,data.nextKind));
  if(after)button(content,"First entitlement page",k=>load(k));
  content.append(node("h3","Creator sponsorship"),node("p","Create an inactive campaign, obtain independent canonical approval, and fund the exact budget. Creator campaign funding is not refundable."));
  const type=node("select");for(const k of Object.keys(TYPES)){const o=node("option",k);o.value=k;type.append(o);}content.append(type);
  const account=input(content,"Per-account cap (420)"),budget=input(content,"Campaign budget (420)"),start=input(content,"Start UTC Unix seconds"),end=input(content,"End UTC Unix seconds");
  button(content,"Create inactive campaign using 420Wallet",async k=>{const fresh=await api(path),limits=await api(path+"/limits");if(!current(k))return;const w=await walletFor(fresh);await submitted(k,fresh,planCampaign(fresh,limits,{type:type.value,account:account.value,budget:budget.value,startsAt:Number(start.value),endsAt:Number(end.value)}),w);});
  const campaign=input(content,"Campaign ID"),summary=node("div");content.append(summary);
  const inspect=async()=>{need(hash.test(campaign.value.trim()));const v=await api(path+"/campaign","POST",{campaign:campaign.value.trim()});summary.replaceChildren(node("p",v.Type+" · "+(v.Approved?"Approved":"Unapproved")));for(const k of ["Budget","Funded","Reserved","Accrued","Paid","Available"])summary.append(node("p",k+": "+show420(v[k])));return v;};
  button(content,"Inspect canonical campaign",inspect);
  for(const [label,fn] of [["Fund exact approved budget",planFund],["Activate campaign",(c,v,a)=>planActivation(c,v,a,true)],["Deactivate campaign",(c,v,a)=>planActivation(c,v,a,false)]])button(content,label,async k=>{const fresh=await api(path),v=await inspect();if(!current(k))return;const w=await walletFor(fresh);await submitted(k,fresh,fn(fresh,v,w.account),w);});
 }
 document.getElementById("creator-rewards-refresh").addEventListener("click",()=>void act(t=>load(t)));
 function start(){if(!valid())return;enabled=true;panel.hidden=false;void act(t=>load(t));}
 return {start,clear};
}
