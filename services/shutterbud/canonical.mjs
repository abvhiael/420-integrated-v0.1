// SB-07: journal inspection and explicitly authorized Media operations.
const root="/api/v1/canonical-media/",el=id=>document.getElementById(id);
const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
function node(tag,text){const n=document.createElement(tag);if(text!==undefined)n.textContent=text;return n;}
function btn(label,fn){const b=node("button",label);b.type="button";b.addEventListener("click",fn);return b;}
let canonicalRequired=false;
export function canonicalDeliveryRequired(){return canonicalRequired;}
export function selectCanonicalSource(kind,id,slot=1){
 if(!uuid.test(id))return;el("canonical-kind").value=kind;el("canonical-source").value=id;el("canonical-slot").value=String(slot);
}
export function initCanonical(api,valid){
 const panel=el("canonical-panel"),state=el("canonical-status"),items=el("canonical-items"),token=el("canonical-session");
 let epoch=0,busy=false,enabled=false,controller=null,cursor="";
 const current=t=>enabled&&valid()&&epoch===t;
 const message=s=>{state.textContent=s;};
 function clear(){epoch++;enabled=false;busy=false;canonicalRequired=false;cursor="";if(controller)controller.abort();controller=null;token.value="";items.replaceChildren();panel.hidden=true;el("canonical-source").value="";message("");}
 async function run(fn){if(!enabled||!valid()||busy)return;busy=true;const t=epoch;controller=new AbortController();try{await fn(t,controller.signal)}catch(e){if(current(t))message(e.status===409?"The journal or canonical placement is not ready. Refresh and retry the same operation.":e.status===403?"Media authorization was denied. Obtain a current ShutterBud-scoped Media session.":"The operation could not be confirmed. Refresh the journal; do not create replacement commitments to retry.")}finally{if(current(t)){busy=false;controller=null;}}}
 async function fetchAction(path,signal,bearer){const headers={};if(bearer){const value=token.value.trim();if(!value||/\s/.test(value)){const e=Error();e.status=403;throw e;}headers.Authorization="Bearer "+value;}
  const r=await fetch(root+path,{method:"POST",headers,credentials:"same-origin",redirect:"error",cache:"no-store",signal});if(!r.ok){const e=Error();e.status=r.status;throw e;}return r.json();}
 async function refresh(t,append=false){if(!append)cursor="";const result=await api(root+"status"+(cursor?"?after="+encodeURIComponent(cursor):""));if(!current(t))return;canonicalRequired=result.required===true;panel.hidden=!canonicalRequired;if(!append)items.replaceChildren();if(!canonicalRequired)return;
  if(!Array.isArray(result.items))throw Error();
  for(const j of result.items){if(!uuid.test(j.id))throw Error();const row=node("div");row.className="canonical-journal";row.append(node("strong",j.kind+" · "+j.rendition+" · slot "+j.slot+" · "+j.stage+(j.withdrawn?" · withdrawn":"")),node("p","Source "+j.source),node("p","Asset "+j.id+" · "+j.size+" bytes"),node("p","SHA-256 "+j.sha256));if(j.parent)row.append(node("p","Derivative of "+j.parent));
   const actions=node("div");actions.className="actions";let action=j.withdrawn?(!["STAGED","DELETED"].includes(j.stage)?"retire":""):({STAGED:"prepare",PREPARED:"ingest",UPLOADED:"confirm"}[j.stage]||"");
   if(action)actions.append(btn(action[0].toUpperCase()+action.slice(1),()=>void run(async(k,signal)=>{await fetchAction(j.id+"/"+action,signal,true);if(current(k))await refresh(k);})));
   row.append(actions);items.append(row);
  }
  if(result.items.length)cursor=result.items[result.items.length-1].id;el("canonical-more").disabled=result.items.length<100;
  if(!append&&!result.items.length)items.append(node("p","No staged renditions."));
  message("Canonical storage required. Confirm every rendition before publishing.");
 }
 function start(){if(!valid())return;enabled=true;void run(t=>refresh(t));}
 el("canonical-refresh").addEventListener("click",()=>void run(t=>refresh(t)));
 el("canonical-more").addEventListener("click",()=>void run(t=>refresh(t,true)));
 el("canonical-stage").addEventListener("click",()=>void run(async(t,signal)=>{
  const kind=el("canonical-kind").value,id=el("canonical-source").value.trim(),slot=Number(el("canonical-slot").value);
  if(!["post","visual"].includes(kind)||!uuid.test(id)||!Number.isInteger(slot)||slot<1||slot>10){message("Select a valid draft ID and frame slot.");return;}
  await fetchAction(kind+"/"+id+"/"+slot+"/stage",signal,false);if(current(t))await refresh(t);
 }));
 el("canonical-clear-session").addEventListener("click",()=>{token.value="";});
 return {clear,start};
}
