const base="/api/v1/safety";
const node=(tag,s)=>{const n=document.createElement(tag);if(s!==undefined)n.textContent=s;return n;};
export function initSafety(api,valid){
 const el=k=>document.getElementById("safety-"+k),panel=el("panel"),status=el("status"),cases=el("cases"),queue=el("queue");
 let live=false,epoch=0,busy=false;
 const current=t=>live&&valid()&&epoch===t;
 function clear(){epoch++;live=false;busy=false;cases.replaceChildren();queue.replaceChildren();queue.hidden=true;el("trust-result").replaceChildren();el("detail").value="";el("target").value="";status.textContent="";panel.hidden=true;}
 async function act(fn){if(!live||!valid()||busy)return;busy=true;const t=epoch;try{await fn(t);}catch(e){if(current(t))status.textContent="Safety operation unavailable or denied ("+(e.status||"invalid request")+").";}finally{if(current(t))busy=false;}}
 function button(parent,title,fn){const b=node("button",title);b.type="button";b.onclick=()=>void act(fn);parent.append(b);}
 function field(parent,label,max){const l=node("label",label),i=node("textarea");i.maxLength=max;l.append(i);parent.append(l);return i;}
 async function write(t,action,fields){await api(base+"/commands","POST",{action,...fields});if(current(t)){await load(t);if(current(t))status.textContent="Safety record updated.";}}
 async function load(t){const d=await api(base);if(!current(t))return;cases.replaceChildren(node("h3","Your safety cases"));cases.append(node("p",d.adultVerified?"Independent adult admission active.":"Age-sensitive content is unavailable without independent adult admission."));for(const c of d.cases){const b=node("div");b.append(node("h4",c.kind+" · "+c.reason+" · "+c.state),node("p","Case "+c.id),node("p",c.decision||""));cases.append(b);
  if(c.owned&&c.state==="hidden"){const appeal=field(b,"Appeal explanation",1000);button(b,"Submit appeal",async k=>write(k,"appeal",{id:c.id,revision:c.revision,detail:appeal.value}));}
  if(d.canonicalAvailable&&c.reported&&!c.formalDispute&&["copyright","impersonation"].includes(c.reason)&&["hidden","appealed","upheld"].includes(c.state)){b.append(node("p","Canonical origin object: "+c.originObject));const ref=field(b,"Existing canonical arbitration case hash",66);button(b,"Link formal dispute",async k=>write(k,"link-dispute",{id:c.id,revision:c.revision,canonicalID:ref.value}));}
  if(c.formalDispute){button(b,"Read canonical dispute",async k=>{const v=await api(base+"/dispute/"+c.id);if(current(k))b.append(node("p","Canonical dispute "+v.state+" · "+(v.ruling?"final ruling "+v.ruling.outcome:"no final ruling")));});}
 }
 queue.replaceChildren();queue.hidden=!d.scope;if(d.scope){const rows=await api(base+"/queue");if(!current(t))return;queue.append(node("h3","Scoped moderator queue · "+d.scope));for(const c of rows){const b=node("div");b.append(node("h4",c.kind+" · "+c.reason+" · "+c.state),node("p","Target "+c.target),node("p",c.detail),node("p",c.appeal||""),node("p",c.duplicateDisplayName?"Duplicate display name detected; review evidence, not a finding of impersonation.":""));button(b,"Inspect reported metadata",async k=>{const v=await api(base+"/evidence/"+c.id);if(current(k))for(const [name,value] of Object.entries(v))b.append(node("p",name+": "+value));});const reason=field(b,"Decision explanation",500);for(const action of (c.state==="open"?["hide","dismiss"]:c.canResolve?["uphold","restore"]:[]))button(b,action,async k=>write(k,action,{id:c.id,revision:c.revision,decision:reason.value}));queue.append(b);}}
 status.textContent="Safety records refreshed.";
 }
 el("report").onclick=()=>void act(t=>write(t,"report",{id:crypto.randomUUID(),kind:el("kind").value,target:el("target").value,reason:el("reason").value,detail:el("detail").value}));
 el("label").onclick=()=>void act(t=>write(t,"label-sensitive",{kind:el("label-kind").value,target:el("label-target").value,sensitive:true}));
 el("refresh").onclick=()=>void act(t=>load(t));
 el("trust").onclick=()=>void act(async t=>{const handle=el("trust-handle").value;if(!/^[a-z0-9_]{3,32}$/.test(handle))throw Error();const d=await api(base+"/trust/"+handle);if(current(t)){el("trust-result").replaceChildren(node("p","Canonical trust metric "+d.trust.MetricID+" · "+d.trust.Total+" · "+d.trust.ActiveSignals+" active signals"),node("p",d.reputation.suppressed?"Creator reputation rating withheld for privacy.":"Derived creator reputation "+d.reputation.average+" / 5 · "+d.reputation.count+" reviews"));}});
 function start(){if(!valid())return;live=true;epoch++;panel.hidden=false;void act(t=>load(t));}
 return {start,clear};
}
