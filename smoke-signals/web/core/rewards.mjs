import {verifyEcosystemTransaction} from "./ecosystem.mjs";
import {el} from "./shell-components.mjs";
export const APP="0x6e2d19e7248e8bb566e3ed3ee0c502f60b6f8ce1f98f0e9733086ba82d6c1d3c";
export const TYPES=Object.freeze({POST:"0xf9030907ad149519fc6be5a4384c1772d03e58e9a436d1fcb4c53437aacb152b",THREAD:"0x758b54b31e0d509e65bf847c1607a9b89a4eaa479747c964eebb29d46766f5ea",ARTICLE:"0x5854ac4d97f07f3511b47c10c5b9db15e7d96ac2dac7e13ca8b27133ad3de859",MEDIA:"0xf072e5ee21844dcdad2598ff3d47872d51df3eb138ef3bcea9fdb09e1edfd5a3"});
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
async function api(path,method="GET",body){const response=await fetch("/api/v1/rewards"+path,{method,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});if(!response.ok)throw Error("Reward authority unavailable ("+response.status+")");return response.json();}
export async function walletFor(config){
 let wallet=null;const listener=e=>{const p=e.detail?.provider;if(e.detail?.info?.name==="420 Wallet"&&p?.is420Wallet===true)wallet=p;};
 window.addEventListener("eip6963:announceProvider",listener);window.dispatchEvent(new Event("eip6963:requestProvider"));window.removeEventListener("eip6963:announceProvider",listener);wallet=wallet||window.ethereum;
 need(wallet?.is420Wallet===true&&typeof wallet.request==="function"&&quantity.test(config.chainId));
 const accounts=await wallet.request({method:"eth_requestAccounts"});need(Array.isArray(accounts)&&accounts.length===1);
 const account=String(accounts[0]).toLowerCase();need(address.test(account)&&await wallet.request({method:"eth_chainId"})===config.chainId);
 return {account,async send(intent){
  const current=await wallet.request({method:"eth_accounts"});need(current.length===1&&String(current[0]).toLowerCase()===account&&await wallet.request({method:"eth_chainId"})===config.chainId);
  const id=await wallet.request({method:"eth_sendTransaction",params:[{...intent,from:account,chainId:config.chainId}]});need(hash.test(String(id).toLowerCase()));return String(id).toLowerCase();
 }};
}
function txLink(doc,config,id,label){need(hash.test(id));const u=new URL(config.explorer);need(u.protocol==="https:"&&!u.username&&!u.password&&!u.search&&!u.hash);const a=el(doc,"a","",label);a.href=config.explorer+"/tx/"+id;a.rel="noopener noreferrer";return a;}
function button(doc,label,run,onError){const b=el(doc,"button","ss-button",label);b.type="button";b.onclick=async()=>{b.disabled=true;try{await run();}catch{onError();}finally{b.disabled=false;}};return b;}
function input(doc,parent,label,type="text"){const l=el(doc,"label","",label+" "),i=el(doc,"input");i.type=type;l.append(i);parent.append(l,el(doc,"div"));return i;}
export function mountRewards(root){
 const doc=root.ownerDocument,area=el(doc,"section","state-panel"),status=el(doc,"p","","Loading finalized reward history…"),content=el(doc,"div");area.append(status,content);root.append(area);let active=true,epoch=0;
 const err=()=>{if(active)status.textContent="The operation was rejected or the canonical service is unavailable. No local payout is assumed.";};
 const confirmTx=async(config,w,intent)=>{const id=await w.send(intent);if(active){status.replaceChildren(doc.createTextNode("Wallet submitted; awaiting canonical finality. "),txLink(doc,config,id,"Transaction"));}};
 const load=async()=>{const gen=++epoch;try{
  const data=await api("");if(!active||gen!==epoch)return;content.replaceChildren();
  if(!data.available){status.textContent="Creator rewards are inactive. Ordinary SmokeSignals participation remains available.";return;}
  status.textContent="Finalized on-chain reward history. Wallet approval required for transactions.";
  content.append(el(doc,"h2","","Creator consent"),el(doc,"p","","Opt-in is voluntary. Canonical beneficiary address, reward amount and commitments are publicly visible on chain. Earned claims survive withdrawal."));
  content.append(button(doc,data.consent?"Withdraw app consent":"Enable app review consent",async()=>{await api("/consent","PUT",{enabled:!data.consent});await load();},err));
  for(const enabled of [true,false])content.append(button(doc,enabled?"Opt in using 420Wallet":"Revoke on-chain consent",async()=>{if(!enabled)await api("/consent","PUT",{enabled:false});const w=await walletFor(data);await confirmTx(data,w,planConsent(data,enabled));},err));
  const id=input(doc,content,"Original publication UUID");id.maxLength=36;
  content.append(button(doc,"Request independent creator review",async()=>{const v=await api("/request","POST",{publication:id.value.trim()});status.textContent="Review requested ("+v.kind+"). Source: "+v.source+". No reward has accrued.";},err));
  content.append(el(doc,"h2","","Reward notification preferences"));
  for(const channel of ["email","push"]){const enabled=data.noticePreferences?.[channel]===true;content.append(button(doc,(enabled?"Disable ":"Enable ")+channel+" reward notices",async()=>{await api("/notice-preferences","PUT",{channel,enabled:!enabled});await load();},err));}
  content.append(el(doc,"h2","","Finalized rewards"));
  for(const v of data.history||[]){const item=el(doc,"article","post-card");item.append(el(doc,"p","",show420(v.amountKief)+" · "+v.state),txLink(doc,data,v.accrualTx,"Accrual transaction"));if(v.paymentTx)item.append(txLink(doc,data,v.paymentTx,"Paid transaction"));item.append(button(doc,"Verify receipt projections",async()=>{const result=await verifyEcosystemTransaction("reward",v.rewardId,v.paymentTx||v.accrualTx);if(active)status.textContent=result;},err));
   if(v.state==="reserved")item.append(button(doc,"Claim using 420Wallet",async()=>{const fresh=await api("");const reward=fresh.history.find(x=>x.rewardId===v.rewardId);need(reward);const w=await walletFor(fresh);await confirmTx(fresh,w,planClaim(fresh,reward,w.account));},err));content.append(item);
  }
  content.append(el(doc,"h2","","Sponsor campaign"),el(doc,"p","","Creation requires separate canonical approval. Fund the full approved budget from the sponsor Wallet. Creator RewardPool deposits are not refundable."));
  const type=el(doc,"select");for(const t of Object.keys(TYPES)){const o=el(doc,"option","",t);o.value=t;type.append(o);}content.append(type);
  const account=input(doc,content,"Per-account cap ($420)"),budget=input(doc,content,"Campaign budget ($420)"),start=input(doc,content,"Start (UTC Unix seconds)"),end=input(doc,content,"End (UTC Unix seconds)");
  content.append(button(doc,"Create inactive campaign using 420Wallet",async()=>{const limits=await api("/limits");const w=await walletFor(data);const intent=planCampaign(data,limits,{type:type.value,account:account.value,budget:budget.value,startsAt:Number(start.value),endsAt:Number(end.value)});await confirmTx(data,w,intent);},err));
  const campaign=input(doc,content,"Canonical campaign ID"),summary=el(doc,"div");campaign.maxLength=66;content.append(summary);
  const inspect=async()=>{need(hash.test(campaign.value.trim()));const view=await api("/campaign","POST",{campaign:campaign.value.trim()});summary.replaceChildren(el(doc,"p","",view.Type+" · "+(view.Active?"Active":"Inactive")+" · "+(view.Approved?"Approved":"Not approved")));for(const k of ["Budget","Funded","Reserved","Accrued","Paid","Available"])summary.append(el(doc,"p","",k+": "+show420(view[k])));return view;};
  content.append(button(doc,"Inspect canonical campaign",inspect,err),button(doc,"Fund exact budget using sponsor Wallet",async()=>{const view=await inspect(),w=await walletFor(data);await confirmTx(data,w,planFund(data,view,w.account));},err),button(doc,"Activate using sponsor Wallet",async()=>{const view=await inspect(),w=await walletFor(data);await confirmTx(data,w,planActivation(data,view,w.account,true));},err),button(doc,"Deactivate using sponsor Wallet",async()=>{const view=await inspect(),w=await walletFor(data);await confirmTx(data,w,planActivation(data,view,w.account,false));},err));
 }catch{if(active&&gen===epoch){content.replaceChildren();err();}}};
 area.prepend(button(doc,"Refresh finalized state",load,err));load();return()=>{active=false;epoch++;area.remove();};
}
export function mountRewardNotices(root){
 const doc=root.ownerDocument,area=el(doc,"section","state-panel");root.append(area);let active=true;
 const load=async()=>{try{const data=await api("");if(!active)return;area.replaceChildren();if(!data.available)return;area.append(el(doc,"h2","","Canonical reward notices"));
  for(const v of data.history||[]){if(v.read)continue;const item=el(doc,"p","",v.state==="paid"?"Your canonical reward payment is finalized.":"Your canonical creator reward is reserved.");item.append(txLink(doc,data,v.paymentTx||v.accrualTx," View transaction"),button(doc,"Mark read",async()=>{await api("/notice-read","POST",{rewardId:v.rewardId,state:v.state});await load();},()=>{}));area.append(item);}
 }catch{if(active)area.replaceChildren();}};load();return()=>{active=false;area.remove();};
}
