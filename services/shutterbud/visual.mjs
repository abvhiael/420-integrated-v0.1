import {selectCanonicalSource,canonicalDeliveryRequired} from "/canonical.mjs";
// SB-06 authenticated short-form media; drafts and byte offsets live on the server.
const root="/api/v1/visual/",el=id=>document.getElementById(id);
const uid=s=>typeof s==="string"&&/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(s);
function node(tag,text,cls){const n=document.createElement(tag);if(text!==undefined)n.textContent=text;if(cls)n.className=cls;return n;}
function button(label,fn){const b=node("button",label);b.type="button";b.addEventListener("click",fn);return b;}
async function hash(file){const b=await crypto.subtle.digest("SHA-256",await file.arrayBuffer());return Array.from(new Uint8Array(b),x=>x.toString(16).padStart(2,"0")).join("");}
export function initVisual(api,valid){
 const panel=el("visual-panel"),list=el("visual-list"),detail=el("visual-detail"),status=el("visual-status"),uploads=el("visual-uploads"),create=el("visual-create"),organize=el("visual-organize");
 let epoch=0,enabled=false,busy=false,mode="exposures",cursor="",selected=null,highlight=null,frame=0,story=0,timer=null,controller=null;
 const current=t=>enabled&&valid()&&t===epoch;
 const message=s=>{status.textContent=s;};
 const command=(action,fields={})=>api(root+"commands","POST",{action,...fields});
 function stopMedia(){if(timer!==null){clearTimeout(timer);timer=null;}for(const v of detail.querySelectorAll("video")){v.pause();v.removeAttribute("src");v.load();}detail.replaceChildren();}
 function resetDetail(){stopMedia();uploads.replaceChildren();selected=null;highlight=null;frame=0;story=0;el("visual-file").value="";el("visual-upload-id").value="";el("visual-alt").value="";el("visual-captions").value="";}
 function clear(){++epoch;enabled=false;busy=false;if(controller)controller.abort();controller=null;resetDetail();panel.hidden=true;list.replaceChildren();create.reset();organize.reset();cursor="";message("");}
 async function run(fn){if(!enabled||!valid()||busy)return;busy=true;const t=epoch;try{await fn(t);}catch(e){if(current(t)){message(e?.status===409?"Upload or media state changed. Refresh, then resume from the confirmed offset.":"Request not confirmed. Refresh or resume; completed chunks remain stored.");}}finally{if(current(t)){busy=false;controller=null;}}}
 async function load(t,reset){if(reset){cursor="";list.replaceChildren();}
  const rows=await api(root+mode+(cursor?"?after="+encodeURIComponent(cursor):""));if(!current(t))return;if(!Array.isArray(rows))throw Error();
  for(const item of rows){if(!uid(item.id))throw Error();const row=node("div",undefined,"network-row");row.append(node("span",item.title||("@"+item.owner+" · "+(item.caption||item.kind))),button("Open",()=>void run(k=>open(k,mode,item.id))));list.append(row);}
  if(reset&&!rows.length)list.append(node("p","No items."));if(rows.length)cursor=rows[rows.length-1].id;el("visual-more").disabled=rows.length<50;message("Loaded "+rows.length+" items.");
 }
 function start(){if(!valid())return;enabled=true;panel.hidden=false;mode=el("visual-mode").value;void run(t=>load(t,true));}
 async function open(t,kind,id){resetDetail();if(kind==="highlights"){const h=await api(root+"highlights/"+id);if(!current(t))return;highlight=h;renderHighlight();return;}
  const p=await api(root+"items/"+id);if(!current(t))return;selected=p;renderItem();
  if(p.state==="published"&&p.kind==="exposure"&&!p.owned){await command("view",{visual:p.id});}
  if(p.state==="draft"&&p.owned)await showUploads(t,p.id);
 }
 function media(p,base){if(!Array.isArray(p.frames)||!p.frames.length){detail.append(node("p","No completed media."));return;}frame=Math.min(frame,p.frames.length-1);const f=p.frames[frame];if(!Number.isInteger(f.slot)||f.slot<1||f.slot>10)throw Error();
  if(f.mime==="video/webm"){const v=node("video");v.controls=true;v.playsInline=true;v.preload="metadata";v.poster=base+"preview/"+f.slot;v.src=base+((canonicalDeliveryRequired()&&(navigator.connection?.saveData||["slow-2g","2g","3g"].includes(navigator.connection?.effectiveType)||innerWidth<480))?"low/":"media/")+f.slot;v.setAttribute("aria-label",f.alt);v.className="visual-video";const track=node("track");track.kind="captions";track.label="Captions";track.srclang="en";track.default=true;track.src=base+"captions/"+f.slot;v.append(track);detail.append(v,node("p",f.alt));if(canonicalDeliveryRequired()){const q=node("div",undefined,"actions");const switchQuality=quality=>{const at=v.currentTime;const playing=!v.paused;v.pause();v.src=base+quality+"/"+f.slot;v.addEventListener("loadedmetadata",()=>{v.currentTime=Math.min(at,v.duration||at);if(playing)v.play().catch(()=>{});},{once:true});};q.append(button("Data saver",()=>switchQuality("low")),button("Higher quality",()=>switchQuality("media")));detail.append(q);}}
  else{const img=node("img");img.className="publication-photo";img.alt=f.alt;img.src=base+"media/"+f.slot;detail.append(img);}
  if(p.frames.length>1){const nav=node("div",undefined,"actions");const redraw=()=>highlight?renderHighlight():renderItem();nav.append(button("Previous frame",()=>{frame=(frame+p.frames.length-1)%p.frames.length;redraw();}),node("span",(frame+1)+" / "+p.frames.length),button("Next frame",()=>{frame=(frame+1)%p.frames.length;redraw();}));detail.append(nav);}
 }
 function renderItem(){const p=selected;if(!p||!uid(p.id))return;stopMedia();if(p.owned&&p.state==="draft"){selectCanonicalSource("visual",p.id,p.frames[frame]?.slot||1);}detail.append(node("h3",p.kind==="exposure"?"Exposure":"Reel"),node("p","@"+p.owner+" · "+p.state),node("p",p.caption));if(p.sponsorship)detail.append(node("strong","Paid partnership: "+p.sponsorship));
  if(p.expiresAt){const end=Date.parse(p.expiresAt);if(!Number.isFinite(end)||end<=Date.now()){resetDetail();message("Exposure expired.");return;}detail.append(node("p","Expires "+new Date(end).toLocaleString()));timer=setTimeout(()=>{resetDetail();message("Exposure expired. Refresh to see remaining stories.");},Math.min(end-Date.now(),2147483647));}
  media(p,root+"items/"+p.id+"/");const actions=node("div",undefined,"actions");
  if(p.owned){if(p.state==="draft")actions.append(button("Publish visual",()=>void run(async t=>{await command("publish",{visual:p.id});if(current(t)){mode=p.kind==="exposure"?"exposures":"reels";el("visual-mode").value=mode;await load(t,true);if(current(t))await open(t,mode,p.id);}})));
   if(p.state==="published"&&p.kind==="exposure")actions.append(button("Viewers",()=>void run(async t=>{const rows=await api(root+"items/"+p.id+"/viewers");if(!current(t))return;const old=detail.querySelector(".visual-viewers");if(old)old.remove();const block=node("div",undefined,"visual-viewers");block.append(node("h4","Viewers"));for(const v of rows)block.append(node("p","@"+v.handle+" · "+new Date(v.viewedAt).toLocaleString()));if(!rows.length)block.append(node("p","No views yet."));detail.append(block);})));
   actions.append(button("Delete visual",()=>{if(confirm("Delete this visual and its highlight references?"))void run(async t=>{await command("delete",{visual:p.id});if(current(t)){resetDetail();await load(t,true);}});}));
  }detail.append(actions);
 }
 function renderHighlight(){const h=highlight;if(!h||!uid(h.id))return;stopMedia();detail.append(node("h3",h.title),node("p","Developed highlight · @"+h.owner),node("p","ID: "+h.id));const items=h.items||[];if(items.length){story=Math.min(story,items.length-1);const p=items[story];detail.append(node("p",p.caption));if(p.sponsorship)detail.append(node("strong","Paid partnership: "+p.sponsorship));media(p,root+"highlights/"+h.id+"/items/"+p.id+"/");const nav=node("div",undefined,"actions");nav.append(button("Previous story",()=>{story=(story+items.length-1)%items.length;frame=0;renderHighlight();}),node("span",(story+1)+" / "+items.length),button("Next story",()=>{story=(story+1)%items.length;frame=0;renderHighlight();}));detail.append(nav);if(h.owned)detail.append(button("Remove story from highlight",()=>void run(async t=>{await command("remove-highlight",{highlight:h.id,visual:p.id});if(current(t))await open(t,"highlights",h.id);})));}
  else detail.append(node("p","No visible stories."));
  if(h.owned)detail.append(button("Delete highlight",()=>{if(confirm("Remove this highlight? Expired stories without another highlight will be purged."))void run(async t=>{await command("delete-highlight",{highlight:h.id});if(current(t)){resetDetail();await load(t,true);}});}));
 }
 async function showUploads(t,id){const rows=await api(root+"items/"+id+"/uploads");if(!current(t))return;uploads.replaceChildren();for(const u of rows){const row=node("div",undefined,"network-row");row.append(node("span","Slot "+u.slot+" · "+u.received+" / "+u.total+" bytes · "+u.state));if(u.state==="pending")row.append(button("Resume upload",()=>{el("visual-upload-id").value=u.id;el("visual-slot").value=u.slot;el("visual-alt").value=u.alt;el("visual-captions").value=u.captions;message("Reselect the identical source file, then choose Upload / resume.");}));row.append(button("Remove slot",()=>void run(async k=>{await command("cancel-upload",{id:u.id});if(current(k))await open(k,"drafts",id);})));uploads.append(row);}}
 async function upload(t){const p=selected,file=el("visual-file").files[0];if(!p?.owned||p.state!=="draft"||!file){message("Open your draft and select the source file.");return;}const slot=Number(el("visual-slot").value),alt=el("visual-alt").value.trim(),captions=el("visual-captions").value;const mime=file.type;if(!Number.isInteger(slot)||slot<1||slot>10||!alt||!["image/png","image/jpeg","video/webm"].includes(mime)||file.size<1||file.size>(mime==="video/webm"?12582912:2097152)){message("Invalid file, slot or alternative text.");return;}
  const sha256=await hash(file);if(!current(t))return;let id=el("visual-upload-id").value.trim();
  if(!id){const rows=await api(root+"items/"+p.id+"/uploads");if(!current(t))return;const existing=rows.find(u=>u.slot===slot);if(existing){id=existing.id;}else{id=crypto.randomUUID();await command("upload",{id,visual:p.id,slot,mime,total:file.size,sha256,alt,captions});}}
  if(!uid(id)||!current(t))return;el("visual-upload-id").value=id;
  let u=await api(root+"uploads/"+id);if(!current(t))return;if(u.visual!==p.id||u.slot!==slot||u.sha256!==sha256||u.total!==file.size||u.mime!==mime||u.alt!==alt||u.captions!==captions){message("Source or metadata differs from stored upload; reselect identical file or remove the slot.");return;}
  controller=new AbortController();
  while(u.state==="pending"&&u.received<u.total){if(!current(t))return;const offset=u.received;const r=await fetch(root+"uploads/"+id,{method:"PUT",credentials:"same-origin",cache:"no-store",redirect:"error",signal:controller.signal,headers:{"Content-Type":"application/octet-stream","Upload-Offset":String(offset)},body:file.slice(offset,Math.min(offset+524288,file.size))});if(r.status!==200){const e=Error();e.status=r.status;throw e;}u=await r.json();if(!current(t))return;if(u.received<=offset||u.received>u.total)throw Error();message("Uploaded "+u.received+" / "+u.total+" bytes.");}
  if(controller.signal.aborted||!current(t))return;
  if(u.state==="pending"){message("Validating media and captions…");await api(root+"uploads/"+id+"/finish","POST");}
  if(current(t)){el("visual-upload-id").value="";await open(t,"drafts",p.id);message("Media ready.");}
 }
 el("visual-refresh").addEventListener("click",()=>void run(t=>{resetDetail();mode=el("visual-mode").value;return load(t,true);}));
 el("visual-more").addEventListener("click",()=>void run(t=>load(t,false)));
 create.addEventListener("submit",e=>{e.preventDefault();void run(async t=>{const v=create.elements,id=crypto.randomUUID();await command("create",{id,kind:v.kind.value,audience:v.audience.value,caption:v.caption.value});if(current(t)){mode="drafts";el("visual-mode").value=mode;await load(t,true);if(current(t))await open(t,mode,id);}});});
 el("visual-upload").addEventListener("click",()=>void run(upload));
 el("visual-pause-upload").addEventListener("click",()=>{if(controller){controller.abort();message("Upload paused; reselect the same file to resume.");}});
 organize.addEventListener("submit",e=>{e.preventDefault();void run(async t=>{const v=organize.elements;if(v.operation.value==="create"){const id=crypto.randomUUID();await command("create-highlight",{id,title:v.title.value,audience:v.audience.value});if(current(t)){mode="highlights";el("visual-mode").value=mode;await load(t,true);if(current(t))await open(t,mode,id);}}else{if(!selected?.owned||selected.kind!=="exposure"||selected.state!=="published"||!uid(v.highlight.value.trim())){message("Open your live Exposure and enter a highlight ID.");return;}await command("add-highlight",{highlight:v.highlight.value.trim(),visual:selected.id,position:Number(v.position.value)});if(current(t))message("Exposure retained in highlight.");}});});
 return {clear,start};
}
