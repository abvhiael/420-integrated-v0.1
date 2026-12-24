const path="/api/v1/darkroom";
const numeric=[
 ["cropX","Crop left (%)",0,99.99,.01,100],["cropY","Crop top (%)",0,99.99,.01,100],["cropWidth","Crop width (%)",.01,100,.01,100],["cropHeight","Crop height (%)",.01,100,.01,100],
 ["exposure","Exposure (EV)",-2,2,.01,100],["contrast","Contrast (%)",-100,100,1,1],["saturation","Saturation (%)",-100,100,1,1],["grain","Film grain (%)",0,100,1,1],["warmth","Warmth",-100,100,1,1],["tint","Tint",-100,100,1,1],["watermarkOpacity","Watermark opacity (%)",10,100,1,1]
];
export function defaultDarkroom(duration=0){return {cropX:0,cropY:0,cropWidth:10000,cropHeight:10000,rotation:0,exposure:0,contrast:0,saturation:0,grain:0,warmth:0,tint:0,monochrome:false,preset:"neutral",frame:"none",watermark:"",attribution:"",watermarkOpacity:75,watermarkPosition:"bottom-right",startMs:0,endMs:duration,coverMs:0};}
const uid=s=>typeof s==="string"&&/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(s);
const node=(tag,value)=>{const e=document.createElement(tag);if(value!==undefined)e.textContent=value;return e;};
function b64(s){return btoa(Array.from(new TextEncoder().encode(s),x=>String.fromCharCode(x)).join("")); }
export function initDarkroom(api,valid){
 const el=id=>document.getElementById("darkroom-"+id),panel=el("panel"),form=el("form"),status=el("status"),editor=el("editor"),preview=el("preview"),list=el("drafts"),downloads=el("downloads");
 for(const [name,label,min,max,step] of numeric){const l=node("label",label),i=node("input");i.type="number";i.name=name;i.min=String(min);i.max=String(max);i.step=String(step);i.required=true;l.append(i);el("numeric").append(l);}
 let live=false,epoch=0,busy=false,selected=null,rows=[],pendingID="",pendingFile=null;
 const current=t=>live&&valid()&&t===epoch;
 const message=s=>{status.textContent=s;};
 function disable(v){for(const id of ["import","refresh","save","reset","place","delete"])el(id).disabled=v;list.disabled=v;}
 function stopPreview(){for(const v of preview.querySelectorAll("video")){v.pause();v.removeAttribute("src");v.load();}preview.replaceChildren();}
 function clearEditor(){selected=null;editor.hidden=true;stopPreview();downloads.replaceChildren();form.reset();el("identity").textContent="";el("target").value="";el("alt").value="";el("confirm-delete").checked=false;}
 function clear(){epoch++;live=false;busy=false;pendingID="";pendingFile=null;rows=[];list.replaceChildren(node("option","Select a draft"));list.firstChild.value="";clearEditor();panel.hidden=true;el("file").value="";el("source-captions").value="";el("source-captions-label").hidden=true;message("");disable(false);}
 async function act(fn){if(!live||!valid()||busy)return;const t=epoch;busy=true;disable(true);try{await fn(t);}catch(e){if(current(t))message(e.status===409?"Draft changed or slot occupied. Refresh before retrying; saved original is unchanged.":"Operation not completed. Check media, bounds, captions and draft permissions; saved originals are unchanged.");}finally{if(current(t)){busy=false;disable(false);}}}
 function populate(r,video){
  form.reset();
  for(const [name,,,,,factor] of numeric)form.elements[name].value=String(r[name]/factor);
  for(const name of ["preset","frame","watermark","attribution","watermarkPosition","rotation"])form.elements[name].value=String(r[name]);
  form.elements.monochrome.checked=r.monochrome;
  for(const name of ["startMs","endMs","coverMs"]){form.elements[name].value=String(r[name]/1000);form.elements[name].max=String(selected.sourceDuration/1000);}
  el("image-controls").hidden=video;el("image-controls").disabled=video;el("video-controls").hidden=!video;el("video-controls").disabled=!video;
 }
 function render(d){
  if(!uid(d.id)||!Number.isSafeInteger(d.revision)||!d.recipe)throw Error();
  selected=d;editor.hidden=false;list.value=d.id;el("identity").textContent="Draft "+d.id+" · revision "+d.revision+" · original SHA-256 "+d.sourceSha256;el("confirm-delete").checked=false;
  const video=d.sourceMime==="video/webm";populate(d.recipe,video);stopPreview();
  if(video){const v=node("video");v.controls=true;v.preload="metadata";v.playsInline=true;v.setAttribute("aria-label","Saved trimmed video");v.src=path+"/"+d.id+"/preview";v.poster=path+"/"+d.id+"/cover";const track=node("track");track.kind="captions";track.label="Captions";track.srclang="en";track.src=path+"/"+d.id+"/captions";track.default=true;v.append(track);const cover=node("img");cover.className="darkroom-cover";cover.alt="Selected video cover";cover.src=path+"/"+d.id+"/cover";preview.append(v,node("p","Selected cover · "+(d.duration/1000).toFixed(3)+" seconds"),cover);el("target-kind").value="visual";
  }else{const img=node("img");img.alt="Saved photograph with current Darkroom recipe";img.src=path+"/"+d.id+"/preview";preview.append(img);}
  downloads.replaceChildren();for(const [label,name,ext] of [["Download original","source",d.sourceMime==="image/jpeg"?"jpg":video?"webm":"png"],["Export rendered media","export",video?"webm":"png"],...(video?[["Export selected cover","cover","png"],["Export trimmed captions","captions","vtt"]]:[])]){const a=node("a",label);a.href=path+"/"+d.id+"/"+name;a.download="darkroom-"+d.id+"-"+name+"."+ext;downloads.append(a);}
 }
 async function load(t,id){rows=await api(path);if(!current(t))return;list.replaceChildren(node("option","Select a draft"));list.firstChild.value="";for(const d of rows){if(!uid(d.id))throw Error();const o=node("option",(d.sourceMime==="video/webm"?"Video":"Photo")+" · "+new Date(d.updatedAt).toLocaleString()+" · "+d.id.slice(0,8));o.value=d.id;list.append(o);}
  if(id&&rows.some(x=>x.id===id)){const d=await api(path+"/"+id);if(current(t))render(d);}else clearEditor();
 }
 async function save(t,r){const d=selected;if(!d)return;message("Rendering from the preserved original…");const result=await api(path+"/"+d.id,"PUT",{revision:d.revision,recipe:r});if(!current(t))return;await load(t,result.id);if(current(t))message("Saved revision "+result.revision+". Original preserved.");}
 function recipe(){const d=selected,r=defaultDarkroom(d.sourceDuration);if(d.sourceMime==="video/webm"){for(const k of ["startMs","endMs","coverMs"]){if(!form.elements[k].value)throw Error();r[k]=Math.round(Number(form.elements[k].value)*1000);}return r;}
  for(const [name,,,,,factor] of numeric){if(!form.elements[name].value)throw Error();r[name]=Math.round(Number(form.elements[name].value)*factor);}
  for(const k of ["preset","frame","watermark","attribution","watermarkPosition"])r[k]=form.elements[k].value;r.rotation=Number(form.elements.rotation.value);r.monochrome=form.elements.monochrome.checked;return r;
 }
 el("file").onchange=()=>{const f=el("file").files[0];pendingFile=null;pendingID="";el("source-captions-label").hidden=f?.type!=="video/webm";};
 el("import").onclick=()=>void act(async t=>{const f=el("file").files[0];if(!f||!["image/png","image/jpeg","video/webm"].includes(f.type)||f.size<1||f.size>(f.type==="video/webm"?12582912:2097152))throw Error();const captions=f.type==="video/webm"?el("source-captions").value:"";if(f.type==="video/webm"&&!captions.startsWith("WEBVTT\n\n"))throw Error();
  if(pendingFile!==f){pendingFile=f;pendingID=crypto.randomUUID();}message("Validating and preserving original media…");const response=await fetch(path+"/"+pendingID+"/source",{method:"PUT",credentials:"same-origin",redirect:"error",cache:"no-store",headers:{"Content-Type":f.type,"X-Darkroom-Captions":b64(captions)},body:f});if(!response.ok){const e=Error();e.status=response.status;throw e;}const d=await response.json();if(!current(t))return;pendingFile=null;pendingID="";el("file").value="";el("source-captions").value="";el("source-captions-label").hidden=true;await load(t,d.id);if(current(t))message("Original preserved. Editing draft created.");});
 el("refresh").onclick=()=>void act(async t=>{await load(t,selected?.id);if(current(t))message("Saved drafts refreshed.");});
 list.onchange=()=>void act(async t=>{const id=list.value;if(!id){clearEditor();return;}const d=await api(path+"/"+id);if(current(t)){render(d);message("Saved draft recovered.");}});
 form.onsubmit=e=>{e.preventDefault();void act(t=>save(t,recipe()));};el("reset").onclick=()=>void act(t=>save(t,defaultDarkroom(selected.sourceDuration)));
 el("place").onclick=()=>void act(async t=>{const d=selected,target=el("target").value.trim(),kind=el("target-kind").value,slot=Number(el("slot").value),alt=el("alt").value.trim();if(!d||!uid(target)||!alt||!Number.isInteger(slot)||slot<1||slot>10)throw Error();let targetRevision=0;if(kind==="post"){const post=await api("/api/v1/publishing/posts/"+target);if(!current(t)||!post.owned||post.state!=="draft")throw Error();targetRevision=post.revision;}await api(path+"/"+d.id+"/place","POST",{revision:d.revision,target,kind,targetRevision,slot,alt});if(current(t))message("Placed in draft "+target+". Open the publication panel to complete its normal approval and publication workflow.");});
 el("delete").onclick=()=>void act(async t=>{if(!selected||!el("confirm-delete").checked)throw Error();const r=await fetch(path+"/"+selected.id,{method:"DELETE",credentials:"same-origin",redirect:"error",headers:{"If-Match":String(selected.revision)}});if(!r.ok){const e=Error();e.status=r.status;throw e;}if(current(t)){await load(t);if(current(t))message("Private editing draft deleted.");}});
 function start(){if(!valid())return;live=true;epoch++;panel.hidden=false;void act(async t=>{await load(t);if(current(t))message("Import an original or recover a saved draft.");});}
 return {clear,start};
}
