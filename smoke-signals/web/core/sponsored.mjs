import {verifyEcosystemTransaction} from "./ecosystem.mjs";
import {el} from "./shell-components.mjs";
import {walletFor,amount,show420} from "./rewards.mjs";
const hash=/^0x[0-9a-f]{64}$/;const addr=/^0x[0-9a-f]{40}$/;
function need(v){if(!v)throw Error("Sponsored authority rejected");}
function word(x){if(typeof x==="bigint"){need(x>=0n&&x<2n**256n);return x.toString(16).padStart(64,"0");}need(hash.test(x)||addr.test(x));return x.slice(2).padStart(64,"0");}
function intent(to,sel,args,value=0n){need(addr.test(to));return {to,data:"0x"+sel+args.map(word).join(""),value:"0x"+value.toString(16)};}
export function consentIntent(c,v,scope,enabled){
 need(typeof enabled==="boolean"&&addr.test(c.wallet));
 if(scope==="app")return intent(c.verifier,"27378e2e",[enabled?1n:0n]);
 need(v&&hash.test(v.creative.Policy||v.creative.policy));
 const policy=v.creative.Policy||v.creative.policy;
 if(scope==="global")return intent(c.consent,"7eb1f864",[c.wallet,enabled?1n:0n,policy]);
 need(scope==="campaign"&&hash.test(v.creative.id));return intent(c.consent,"0047a39b",[c.wallet,v.creative.id,enabled?1n:0n,policy]);
}
export function sponsorIntent(c,v,action){
 need(v.Sponsor===c.wallet&&hash.test(v.creative.id));const id=v.creative.id;
 if(action==="fund"){need(v.Approved&&!v.Closed&&(v.State==="1"||v.State==="3"));const missing=amount(v.Budget)-amount(v.Funded);need(missing>0n);return intent(c.treasury,"bc9d87f3",[id],missing);}
 if(action==="activate"){need(v.Approved&&!v.Closed&&v.Funded===v.Budget&&(v.State==="1"||v.State==="3"));return intent(c.campaigns,"59db6e85",[id]);}
 if(action==="pause"){need(v.State==="2");return intent(c.campaigns,"ed56531a",[id]);}
 if(action==="cancel"){need(v.State==="1"||v.State==="3");return intent(c.campaigns,"c4d252f5",[id]);}
 if(action==="close"){need(v.State==="2"||v.State==="3");return intent(c.campaigns,"39c79e0c",[id]);}
 need(action==="refund"&&v.Closed&&amount(v.Reserved)===0n&&amount(v.Funded)>amount(v.Paid)+amount(v.Refunded));return intent(c.treasury,"f4dab2f5",[id]);
}
export function claimSponsored(c,v){need(v.State==="reserved"&&v.Account===c.wallet&&hash.test(v.ID)&&amount(v.Amount)>0n);return intent(c.rewards,"96c144f0",[v.ID,c.wallet]);}
async function api(path="",method="GET",body,signal){const r=await fetch("/api/v1/sponsored"+path,{method,signal,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});if(!r.ok)throw Error("Sponsored service unavailable");return r.json();}
export function mountSponsored(root,management=false){
 const d=root.ownerDocument,area=el(d,"section","state-panel"),content=el(d,"div"),status=el(d,"p");area.append(status,content);root.append(area);let active=true,observing=false,busy=0,epoch=0,request=null,disposeObservation=()=>{};
 const current=()=>active&&d.visibilityState==="visible"&&navigator.onLine&&root.contains(area);
 const error=()=>{if(active)status.textContent="Sponsored operation unavailable. Ordinary social participation is unaffected.";};
 const button=(label,run)=>{const b=el(d,"button","ss-button",label);b.type="button";b.onclick=async()=>{b.disabled=true;busy++;try{need(current());await run();}catch{error();}finally{busy--;b.disabled=false;}};return b;};
 const send=async(c,tx)=>{const wallet=await walletFor(c);need(wallet.account===c.wallet);const hash=await wallet.send(tx);if(active)status.textContent="Wallet submitted; awaiting canonical confirmation: "+hash;};
 const opt=async(scope,enabled)=>{await api("/consent","PUT",{scope,enabled});};
 const load=async()=>{const generation=++epoch;request?.abort();disposeObservation();content.replaceChildren();if(!current()){area.hidden=true;return;}request=new AbortController();try{const c=await api("","GET",undefined,request.signal);if(!current()||generation!==epoch)return;if(!c.available){area.hidden=!management;status.textContent="Sponsored signals unavailable. No reward or advertising is assumed.";if(management)content.append(button("Withdraw app advertising consent",async()=>{await opt("all",false);status.textContent="App consent withdrawn.";}));return;}area.hidden=false;status.textContent="Voluntary sponsored signals · no purchase required.";
 if(management){content.append(el(d,"h2","","Sponsored attention preferences"),button(c.optedIn?"Withdraw app advertising consent":"Enable app advertising consent",async()=>{await opt("all",!c.optedIn);await load();}),button("Wallet app opt-in",()=>send(c,consentIntent(c,null,"app",true))),button("Revoke Wallet app consent",async()=>{await opt("all",false);await send(c,consentIntent(c,null,"app",false));}));}
 for(const v of c.items||[]){
  const card=el(d,"article","post-card");card.append(el(d,"strong","","Sponsored"),el(d,"p","","Voluntary paid attention · "+show420(v.Rate)+" per verified unit"));
  if(v.creative.title&&v.Eligible&&v.CanObserve){card.append(el(d,"h3","",v.creative.title),el(d,"p","",v.creative.body),el(d,"p","","Sponsor: "+v.creative.sponsorLabel));}
  if(management){
   card.append(el(d,"p","","Campaign "+v.creative.id),button(v.OptedIn?"Withdraw campaign app consent":"Enable campaign app consent",async()=>{await opt(v.creative.id,!v.OptedIn);await load();}),button("Wallet global consent",()=>send(c,consentIntent(c,v,"global",true))),button("Wallet campaign consent",()=>send(c,consentIntent(c,v,"campaign",true))),button("Revoke Wallet campaign consent",async()=>{await opt(v.creative.id,false);await send(c,consentIntent(c,v,"campaign",false));}),button("Revoke Wallet global consent",async()=>{await opt("all",false);await send(c,consentIntent(c,v,"global",false));}));
   if(v.Sponsor===c.wallet){card.append(el(d,"p","","Funded "+show420(v.Funded)+" · reserved "+show420(v.Reserved)+" · paid "+show420(v.Paid)+" · refunded "+show420(v.Refunded)));for(const action of ["fund","activate","pause","cancel","close","refund"])card.append(button("Sponsor: "+action,()=>send(c,sponsorIntent(c,v,action))));}
  }else if(v.CanObserve&&v.creative.title){
   card.append(button("Start voluntary 15-second viewing",async()=>{
    disposeObservation();need(current()&&card.isConnected);const start=await api("/start","POST",{campaign:v.creative.id});need(current()&&card.isConnected&&hash.test(start.engagement)&&start.minimumSeconds===15);observing=true;
    const finish=button("Confirm viewed sponsored signal",async()=>{need(current()&&valid&&performance.now()-began>=15000);const result=await api("/finish","POST",{campaign:v.creative.id,engagement:start.engagement});disposeObservation();if(active)status.textContent="Submitted for independent verification. No reward accrued yet. Reference: "+result.engagement;});finish.disabled=true;card.append(finish);
    let valid=true;const began=performance.now();let timer;const invalidate=()=>{valid=false;observing=false;clearTimeout(timer);finish.remove();observer.disconnect();d.removeEventListener("visibilitychange",visibility);};
    const visibility=()=>{if(d.visibilityState!=="visible")invalidate();};const observer=new IntersectionObserver(entries=>{if(entries.some(e=>!e.isIntersecting||e.intersectionRatio<0.5))invalidate();},{threshold:0.5});observer.observe(card);d.addEventListener("visibilitychange",visibility);timer=setTimeout(()=>{if(valid&&active)finish.disabled=false;},15000);disposeObservation=invalidate;
   }));
  }
  if(management||v.CanObserve&&v.creative.title)content.append(card);
 }
 if(management){content.append(el(d,"h2","","Canonical sponsored reward history"));for(const v of c.history||[]){const p=el(d,"p","",show420(v.Amount)+" · "+v.State+" · "+v.Tx);p.append(button("Verify receipt projections",async()=>{const result=await verifyEcosystemTransaction("attention",v.ID,v.Tx);if(active)status.textContent=result;}));if(v.State==="reserved")p.append(button("Claim using 420Wallet",()=>send(c,claimSponsored(c,v))));content.append(p);}}
 else if(!content.children.length)area.hidden=true;
 }catch{if(active&&generation===epoch){content.replaceChildren();area.hidden=!management;error();}}};
 const visibility=()=>{if(!current()){epoch++;request?.abort();disposeObservation();content.replaceChildren();area.hidden=true;}else void load();};
 d.addEventListener("visibilitychange",visibility);window.addEventListener("offline",visibility);window.addEventListener("online",visibility);
 const timer=setInterval(()=>{if(current()&&!observing&&!busy)void load();},30000);
 area.prepend(button("Refresh sponsored state",load));load();return()=>{active=false;epoch++;request?.abort();disposeObservation();clearInterval(timer);d.removeEventListener("visibilitychange",visibility);window.removeEventListener("offline",visibility);window.removeEventListener("online",visibility);area.remove();};
}
