import {walletFor,amount,show420} from "./rewards.mjs";
const hash=/^0x[0-9a-f]{64}$/;const addr=/^0x[0-9a-f]{40}$/;
function need(v){if(!v)throw Error("Sponsored authority rejected");}
function word(x){if(typeof x==="bigint"){need(x>=0n&&x<2n**256n);return x.toString(16).padStart(64,"0");}need(hash.test(x)||addr.test(x));return x.slice(2).padStart(64,"0");}
function intent(to,sel,args,value=0n){need(addr.test(to));return {to,data:"0x"+sel+args.map(word).join(""),value:"0x"+value.toString(16)};}
export function consentIntent(c,v,scope,enabled){
 need(c.available===true&&typeof enabled==="boolean"&&addr.test(c.wallet));
 if(scope==="app")return intent(c.verifier,"27378e2e",[enabled?1n:0n]);
 need(v&&hash.test(v.creative.Policy||v.creative.policy));
 const policy=v.creative.Policy||v.creative.policy;
 if(scope==="global")return intent(c.consent,"7eb1f864",[c.wallet,enabled?1n:0n,policy]);
 need(scope==="campaign"&&hash.test(v.creative.id));return intent(c.consent,"0047a39b",[c.wallet,v.creative.id,enabled?1n:0n,policy]);
}
export function sponsorIntent(c,v,action){
 need(c.available===true&&v.Sponsor===c.wallet&&hash.test(v.creative.id));const id=v.creative.id;
 if(action==="fund"){need(v.Approved&&!v.Closed&&(v.State==="1"||v.State==="3"));const missing=amount(v.Budget)-amount(v.Funded);need(missing>0n);return intent(c.treasury,"bc9d87f3",[id],missing);}
 if(action==="activate"){need(v.Approved&&!v.Closed&&v.Funded===v.Budget&&(v.State==="1"||v.State==="3"));return intent(c.campaigns,"59db6e85",[id]);}
 if(action==="pause"){need(v.State==="2");return intent(c.campaigns,"ed56531a",[id]);}
 if(action==="cancel"){need(v.State==="1"||v.State==="3");return intent(c.campaigns,"c4d252f5",[id]);}
 if(action==="close"){need(v.State==="2"||v.State==="3");return intent(c.campaigns,"39c79e0c",[id]);}
 need(action==="refund"&&v.Closed&&amount(v.Reserved)===0n&&amount(v.Funded)>amount(v.Paid)+amount(v.Refunded));return intent(c.treasury,"f4dab2f5",[id]);
}
export function claimSponsored(c,v){need(c.available===true&&v.State==="reserved"&&v.Account===c.wallet&&hash.test(v.ID)&&amount(v.Amount)>0n);return intent(c.rewards,"96c144f0",[v.ID,c.wallet]);}

export function initSponsored(api,valid){
 const area=document.getElementById("sponsored-panel"),content=document.getElementById("sponsored-content"),status=document.getElementById("sponsored-status");
 let active=false,epoch=0,busy=false,stopObservation=()=>{};
 const base="/api/v1/sponsored",node=(tag,text)=>{const e=document.createElement(tag);if(text!==undefined)e.textContent=text;return e;};
 const current=t=>active&&valid()&&epoch===t;
 const foreground=t=>current(t)&&document.visibilityState==="visible"&&document.hasFocus()&&navigator.onLine;
 function clear(){epoch++;active=false;busy=false;stopObservation();content.replaceChildren();area.hidden=true;status.textContent="";}
 const error=t=>{if(current(t))status.textContent="Sponsored operation unavailable or denied. No reward is assumed.";};
 const button=(parent,label,run)=>{const b=node("button",label);b.type="button";b.onclick=async()=>{if(busy||!active||!valid())return;const t=epoch;busy=true;b.disabled=true;try{await run(t);}catch{error(t);}finally{busy=false;if(b.isConnected)b.disabled=false;}};parent.append(b);return b;};
 async function send(t,c,intent){need(current(t));const wallet=await walletFor({...c,admission:c.verifier,distributor:c.rewards,campaignRegistry:c.campaigns,pool:c.treasury,extraPinnedTargets:[c.consent]});need(wallet.account===c.wallet&&current(t));const id=await wallet.send(intent);if(current(t))status.textContent="Wallet submitted "+id+". Awaiting finalized canonical confirmation.";}
 const opt=(scope,enabled)=>api(base+"/consent","PUT",{scope,enabled});
 async function load(t){
  stopObservation();stopObservation=()=>{};const c=await api(base);if(!current(t))return;content.replaceChildren();
  if(!c.available){status.textContent="Sponsored attention inactive. Ordinary social use remains available.";button(content,"Withdraw local advertising consent",async k=>{await opt("all",false);if(current(k))await load(k);});return;}
  status.textContent="Optional sponsored viewing. No purchase or click-through required. Independent review and canonical settlement are required.";
  button(content,c.optedIn?"Withdraw local advertising consent":"Enable local advertising consent",async k=>{await opt("all",!c.optedIn);if(current(k))await load(k);});
  button(content,"Wallet app opt-in",k=>send(k,c,consentIntent(c,null,"app",true)));
  button(content,"Revoke Wallet app consent",async k=>{await opt("all",false);await send(k,c,consentIntent(c,null,"app",false));if(current(k))await load(k);});
  for(const v of c.items||[]){
   const card=node("article");card.className="sponsored-card";card.append(node("strong","Sponsored"),node("p",v.creative.kind+" · "+show420(v.Rate)+" per independently verified unit"),node("p","Campaign "+v.creative.id));
   button(card,v.OptedIn?"Withdraw local campaign consent":"Enable local campaign consent",async k=>{await opt(v.creative.id,!v.OptedIn);if(current(k))await load(k);});
   for(const [label,scope,enabled] of [["Wallet global consent","global",true],["Wallet campaign consent","campaign",true],["Revoke Wallet global consent","global",false],["Revoke Wallet campaign consent","campaign",false]])button(card,label,async k=>{if(!enabled)await opt(scope==="global"?"all":v.creative.id,false);await send(k,c,consentIntent(c,v,scope,enabled));if(current(k))await load(k);});
   if(v.Sponsor===c.wallet){
    card.append(node("p","Campaign financial totals (no audience identities): funded "+show420(v.Funded)+" · reserved "+show420(v.Reserved)+" · paid "+show420(v.Paid)+" · refunded "+show420(v.Refunded)));
    for(const action of ["fund","activate","pause","cancel","close","refund"])button(card,"Sponsor: "+action,k=>send(k,c,sponsorIntent(c,v,action)));
   }
   if(v.CanObserve&&v.Eligible&&v.creative.title&&Array.isArray(v.creative.frames)&&v.creative.frames.length){
    card.append(node("h3",v.creative.title),node("p",v.creative.body),node("p","Sponsor: "+v.creative.sponsorLabel));
    const stage=node("div"),counter=node("p");stage.className="sponsored-stage";card.append(stage,counter);
    let slot=0,media=null,ready=false,lastTime=0,observing=false,engagement="",timer=null,seen=new Set(),first=0,alive=true,inFlight=false;
    let visible=false;const observer=new IntersectionObserver(entries=>{visible=entries.some(e=>e.isIntersecting&&e.intersectionRatio>=0.5);if(observing&&!visible)cancel();},{threshold:0.5});observer.observe(stage);
    const render=()=>{ready=false;stage.replaceChildren();const f=v.creative.frames[slot];need(hash.test(f.digest));const path=base+"/media/"+v.creative.id+"/"+slot+"/";
     if(f.mime==="image/png"){media=node("img");media.alt=f.alt;media.onload=()=>{ready=true;};media.onerror=()=>cancel();media.src=path+"asset";}
     else{need(f.mime==="video/webm");media=node("video");media.controls=true;media.playsInline=true;media.preload="metadata";media.loop=true;media.setAttribute("aria-label",f.alt);media.onplaying=()=>{ready=true;};media.onseeking=()=>{if(observing)cancel();};media.onerror=()=>cancel();media.src=path+"asset";if(f.captions){const track=node("track");track.kind="captions";track.label="Captions";track.srclang="en";track.src=path+"captions";track.default=true;media.append(track);}}
     stage.append(media);counter.textContent="Frame "+(slot+1)+" of "+v.creative.frames.length;
    };
    const finish=node("button","Confirm viewed sponsored publication");finish.type="button";finish.disabled=true;finish.hidden=true;card.append(finish);
    const cancel=()=>{if(!observing)return;observing=false;clearInterval(timer);finish.hidden=true;finish.disabled=true;const old=engagement;engagement="";if(old)void api(base+"/cancel","POST",{campaign:v.creative.id,engagement:old}).catch(()=>{});if(current(t))status.textContent="Viewing cancelled. Start a new voluntary observation.";};
    const invalidate=()=>{if(observing&&!foreground(t))cancel();};document.addEventListener("visibilitychange",invalidate);window.addEventListener("blur",invalidate);window.addEventListener("offline",invalidate);
    const dispose=()=>{cancel();alive=false;observer.disconnect();document.removeEventListener("visibilitychange",invalidate);window.removeEventListener("blur",invalidate);window.removeEventListener("offline",invalidate);if(media?.tagName==="VIDEO"){media.pause();media.removeAttribute("src");media.load();}};
    const previous=stopObservation;stopObservation=()=>{previous();dispose();};
    const sample=async()=>{if(inFlight||!observing)return;if(!foreground(t)||!visible||!ready){cancel();return;}if(media.tagName==="VIDEO"){const cur=media.currentTime;if(media.paused||media.seeking||cur===lastTime||cur===0){cancel();return;}lastTime=cur;}
     inFlight=true;try{await api(base+"/sample","POST",{campaign:v.creative.id,engagement,slot});if(!observing)return;seen.add(slot);finish.disabled=performance.now()-first<17000||seen.size!==v.creative.frames.length;}catch{cancel();}finally{inFlight=false;}};
    if(v.creative.frames.length>1)for(const [label,dir] of [["Previous frame",-1],["Next frame",1]])button(card,label,async()=>{if(!alive)return;slot=(slot+dir+v.creative.frames.length)%v.creative.frames.length;render();});
    button(card,"Start voluntary viewing",async k=>{need(alive&&foreground(k)&&visible&&ready&&!observing);if(media.tagName==="VIDEO")need(!media.paused&&!media.seeking);const result=await api(base+"/start","POST",{campaign:v.creative.id});need(hash.test(result.engagement)&&result.minimumSeconds===15&&foreground(k));engagement=result.engagement;observing=true;seen=new Set();first=performance.now();lastTime=-1;finish.hidden=false;finish.disabled=true;await sample();timer=setInterval(()=>void sample(),2000);});
    finish.onclick=async()=>{if(finish.disabled||!observing||!foreground(t)||!visible||inFlight)return;finish.disabled=true;try{const result=await api(base+"/finish","POST",{campaign:v.creative.id,engagement});observing=false;clearInterval(timer);engagement="";finish.hidden=true;status.textContent="Independent review required; no reward accrued. Reference "+result.engagement;}catch{cancel();error(t);}};
    render();
   }
   content.append(card);
  }
  content.append(node("h3","Finalized sponsored entitlements"));
  for(const v of c.history||[]){const line=node("p",show420(v.Amount)+" · "+v.State+" · "+v.Tx);if(v.paymentTx)line.append(node("span"," · payment "+v.paymentTx));if(v.State==="reserved")button(line,"Claim using 420Wallet",async k=>{const fresh=await api(base);need(fresh.available&&current(k));const reward=fresh.history.find(x=>x.ID===v.ID);need(reward);await send(k,fresh,claimSponsored(fresh,reward));});content.append(line);}
 }
 document.getElementById("sponsored-refresh").onclick=async()=>{if(!active||busy)return;const t=++epoch;busy=true;try{await load(t);}catch{error(t);}finally{busy=false;}};
 function start(){if(!valid())return;active=true;area.hidden=false;const t=++epoch;busy=true;void load(t).catch(()=>error(t)).finally(()=>{if(current(t))busy=false;});}
 return {start,clear};
}
