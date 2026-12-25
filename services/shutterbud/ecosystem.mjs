const base="/api/v1/ecosystem";
const node=(tag,text)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;return n;};
export function initEcosystem(api,valid){
 const el=k=>document.getElementById("ecosystem-"+k),panel=el("panel"),status=el("status"),records=el("records");
 let active=false,epoch=0,busy=false,commandID="";
 const current=t=>active&&valid()&&t===epoch;
 function clear(){epoch++;active=false;busy=false;commandID="";panel.hidden=true;records.replaceChildren();el("release").replaceChildren();el("transaction").textContent="";status.textContent="";}
 async function act(fn){if(!active||!valid()||busy)return;busy=true;const t=epoch;try{await fn(t);}catch(e){if(current(t))status.textContent="Operation unavailable or denied ("+(e.status||"invalid")+")";}finally{if(current(t))busy=false;}}
 function button(parent,title,fn){const b=node("button",title);b.type="button";b.onclick=()=>void act(fn);parent.append(b);}
 async function write(t,action,fields){await api(base+"/shares","POST",{action,...fields});if(current(t)){await load(t);status.textContent="Reference updated.";}}
 async function load(t){
  const d=await api(base+"/shares");if(!current(t))return;
  const app=el("source-app"),previous=app.value;app.replaceChildren();for(const v of d.sources){const o=node("option",v);o.value=v;app.append(o);}if(d.sources.includes(previous))app.value=previous;
  el("export").disabled=!(d.smoke||d.search);el("import").disabled=!d.sources.length;
  for(const o of el("destination").options)o.disabled=o.value==="smoke-signals"?!d.smoke:!d.search;
  records.replaceChildren(node("h3","Public export grants"));
  for(const v of d.exports){const b=node("div");b.append(node("p",v.destination+" · "+v.id),node("p","Photograph "+v.post+" · "+(v.current?"active":"unavailable")));if(!v.revoked)button(b,"Revoke export",k=>write(k,"revoke-export",{id:v.id}));records.append(b);}
  records.append(node("h3","Saved source references"));
  for(const v of d.imports){const b=node("div");b.append(node("p",v.app+" · "+v.source+(v.revoked?" · revoked":"")));if(!v.revoked){button(b,"Verify source",async k=>{const z=await api(base+"/reference/"+v.id);if(current(k)){b.append(node("p",z.projection.Title),node("p",z.projection.Summary));const u=new URL(z.link);if(u.protocol==="https:"&&!u.username&&!u.password){const a=node("a","Open source");a.href=u.href;a.rel="noopener noreferrer";b.append(a);}}});button(b,"Remove reference",k=>write(k,"revoke-import",{id:v.id}));}records.append(b);}
  status.textContent="Sharing records refreshed.";
 }
 el("refresh").onclick=()=>void act(load);
 el("export").onclick=()=>void act(async t=>{if(!commandID)commandID=crypto.randomUUID();await write(t,"export",{id:commandID,post:el("post").value,app:el("destination").value,consent:el("export-consent").checked});commandID="";});
 el("import").onclick=()=>void act(async t=>{await write(t,"import",{id:crypto.randomUUID(),app:el("source-app").value,source:el("source").value,post:el("context-post").value,consent:el("import-consent").checked});});
 el("registration").onclick=()=>void act(async t=>{const v=await api(base);if(!current(t))return;el("release").replaceChildren(node("p","Canonical release "+v.Version+" · finalized block "+v.FinalizedBlock),node("p",v.ServiceID));if(v.AppStoreURL){const a=node("a","Open verified AppStore listing");a.href=v.AppStoreURL;a.rel="noopener noreferrer";el("release").append(a);}});
 el("verify").onclick=()=>void act(async t=>{const v=await api(base+"/transaction","POST",{hash:el("hash").value});if(current(t))el("transaction").textContent="Finalized canonical receipt: "+v.BlockNumber+" · Indexer "+(v.IndexerVerified?"verified":"unavailable or mismatched")+" · Explorer "+(v.ExplorerVerified?"verified":"unavailable or mismatched");});
 function start(){if(!valid())return;active=true;epoch++;panel.hidden=false;void act(load);}
 return {start,clear};
}
