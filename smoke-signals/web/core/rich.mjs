// All URLs are same-origin, built only from server-issued UUIDs.
const ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const el=(tag,text,cls)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;if(cls)n.className=cls;return n;};
const button=(text,fn)=>{const b=el("button",text);b.type="button";b.addEventListener("click",fn);return b;};
const path=(id,action)=>"/api/v1/rich/uploads/"+id+"/"+action;
async function api(p,method="GET",body){
 const r=await fetch("/api/v1/rich/"+p,{method,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});
 if(!r.ok||!r.headers.get("content-type")?.startsWith("application/json"))throw Error("Media request unavailable ("+r.status+")");return r.json();
}
function field(box,id,label,type,value=""){
 const l=el("label",label),n=el(type==="textarea"?"textarea":"input");l.htmlFor=id;n.id=id;
 if(type!=="textarea")n.type=type;n.value=value;box.append(l,n);return n;
}
export function richPreview(parent,s){
 if(!s.hasRich&&!s.contentWarning)return;
 const section=el("section",undefined,"rich-preview");if(s.contentWarning)section.append(el("p","Content warning: "+s.contentWarning,"signal-meta"));
 const a=el("a","Open media, article or poll");a.href="signals.html#/signal/"+s.id;section.append(a);parent.append(section);
}
function gallery(box,v){
 const grid=el("div",undefined,"rich-gallery");
 for(const a of v.attachments){
 if(!a.ready||!ID.test(a.id))continue;
 const fig=el("figure"),caption=el("figcaption",a.alt);
 const image=el("img");image.src=path(a.id,"thumbnail");image.alt=a.alt;image.loading="lazy";image.decoding="async";
 if(a.mime==="video/mp4"||a.mime==="video/webm"){
 const playbackStatus=el("p","","signal-meta");playbackStatus.setAttribute("role","status");
 const play=button("Load video",()=>{
 const video=el("video");video.controls=true;video.preload="metadata";video.playsInline=true;video.setAttribute("aria-label",a.alt);video.poster=path(a.id,"thumbnail");
 const source=el("source");source.type=a.mime;source.src=path(a.id,"content");video.append(source);
 playbackStatus.textContent="Loading video…";play.disabled=true;
 const fail=()=>{if(!video.isConnected)return;video.pause();video.replaceWith(image);video.removeAttribute("src");source.removeAttribute("src");video.load();play.disabled=false;play.hidden=false;playbackStatus.textContent="Video could not be decoded or retrieved. Retry, or use a browser supporting "+a.mime+".";};
 source.addEventListener("error",fail,{once:true});video.addEventListener("error",fail,{once:true});
 video.addEventListener("loadedmetadata",()=>{playbackStatus.textContent="";play.hidden=true;},{once:true});
 image.replaceWith(video);video.load();
 });fig.append(image,play,playbackStatus);
 }else{
 const open=button(a.mime==="image/gif"?"Play GIF":"Show full image",()=>{image.src=path(a.id,"content");open.remove();});fig.append(image,open);
 }fig.append(caption);grid.append(fig);
 }box.append(grid);
}
function body(box,v,canVote,vote){
 if(v.title){const article=el("article",undefined,"rich-article");article.append(el("h2",v.title),el("p",v.article,"signal-text"));box.append(article);}
 gallery(box,v);
 if(v.pollOptions.length){
 const poll=el("section",undefined,"rich-poll");poll.append(el("h2","Poll"),el("p",v.pollOpen?"Voting open":"Voting closed or not yet published"));
 v.pollOptions.forEach((option,i)=>{
 const row=el("div",undefined,"rich-poll-row");row.append(el("span",option+" · "+(v.pollCounts[i]||0)+" votes"+(v.myVote===i?" · Your vote":"")));
 if(v.pollOpen&&canVote&&v.myVote===undefined)row.append(button("Vote: "+option,()=>vote(i)));poll.append(row);
 });box.append(poll);
 }
}
export async function mountRich(root,s,options){
 const {owner,current,perform,render,message}=options;
 if(!s.hasRich&&!(s.mine&&owner&&s.state==="draft"))return;
 const v=await api(s.id);if(!current())return;
 const box=el("section",undefined,"rich-content");box.append(el("h2","Media, article and poll"));
 const vote=i=>perform(async()=>{await api(s.id+"/vote","POST",{choice:i});if(current())await render();});
 const revealed=el("div");
 const reveal=()=>{body(revealed,v,owner,vote);};
 if(v.warning){box.append(el("p","Content warning: "+v.warning));const b=button("Reveal sensitive content",()=>{if(!current())return;if(revealed.childNodes.length){revealed.replaceChildren();b.textContent="Reveal sensitive content";}else{reveal();b.textContent="Hide sensitive content";}});box.append(b);}else reveal();
 box.append(revealed);
 if(s.mine&&owner&&s.state==="draft"){
 const editor=el("section",undefined,"rich-editor");
 editor.append(el("h3","Edit article, poll and content warning"));
 const title=field(editor,"article-title","Article title","text",v.title),article=field(editor,"article-body","Article body (up to 30,000 characters)","textarea",v.article),warning=field(editor,"content-warning","Content warning (optional)","text",v.warning);
 title.maxLength=160;article.rows=8;warning.maxLength=200;
 const optionsFields=[];for(let i=0;i<4;i++){const n=field(editor,"poll-option-"+i,"Poll option "+(i+1),"text",v.pollOptions[i]||"");n.maxLength=120;optionsFields.push(n);}
 const duration=field(editor,"poll-duration","Poll duration in minutes (1–10080)","number",v.pollSeconds?String(v.pollSeconds/60):"60");duration.min="1";duration.max="10080";duration.step="1";
 editor.append(button("Save article and poll",()=>{const opts=optionsFields.map(n=>n.value.trim()).filter(Boolean);const payload={revision:s.revision,title:title.value,article:article.value,warning:warning.value,pollOptions:opts,pollSeconds:opts.length?Number(duration.value)*60:0};perform(async()=>{await api(s.id,"PUT",payload);if(current())await render();});}));
 editor.append(el("h3","Upload media"),el("p","Up to four files. PNG/JPEG/GIF up to 8 MiB; MP4 up to 12 MiB and 30 seconds. Choose the same file and description to resume an interrupted upload."));
 const file=field(editor,"media-file","Media file","file");file.accept="image/png,image/jpeg,image/gif,video/mp4";
 const alt=field(editor,"media-alt","Alt text / video description","text");alt.maxLength=500;
 const progress=el("p","","signal-meta");progress.setAttribute("role","status");editor.append(progress);
 const upload=button("Upload or resume",()=>{
 const selected=file.files?.[0],description=alt.value.trim();if(!selected||!description){message("Choose a file and enter alt text.");return;}
 perform(async()=>{
 if(selected.size<1||selected.size>(selected.type==="video/mp4"?12:8)*1024*1024||!["image/png","image/jpeg","image/gif","video/mp4"].includes(selected.type))throw Error("Unsupported media format or size");
 const hash=Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",await selected.arrayBuffer())),b=>b.toString(16).padStart(2,"0")).join("");if(!current())return;
 const prior=v.attachments.find(a=>!a.ready&&a.size===selected.size&&a.mime===selected.type&&a.alt===description&&a.sha256===hash);
 const id=prior?.id||crypto.randomUUID();await api(s.id+"/uploads","POST",{id,mime:selected.type,size:selected.size,sha256:hash,alt:description});
 let offset=prior?.offset||0;
 while(offset<selected.size&&current()){
 const chunk=selected.slice(offset,offset+256*1024);const r=await fetch(path(id,"chunk")+"?offset="+offset,{method:"PUT",credentials:"same-origin",cache:"no-store",redirect:"error",headers:{"Content-Type":"application/octet-stream"},body:chunk});
 if(!r.ok)throw Error("Upload interrupted ("+r.status+"); refresh to resume.");
 const result=await r.json();if(!Number.isInteger(result.offset)||result.offset<=offset||result.offset>selected.size)throw Error("Invalid upload receipt");offset=result.offset;progress.textContent=offset+" / "+selected.size+" bytes received";
 }
 if(!current())return;progress.textContent="Verifying and sanitizing media…";await api("uploads/"+id+"/finish","POST");if(current())await render();
 });
 });editor.append(upload);
 for(const a of v.attachments){const row=el("div",undefined,"rich-upload-row");row.append(el("span",a.alt+" · "+(a.ready?"Verified":a.offset+" / "+a.size+" bytes")));if(ID.test(a.id))row.append(button("Remove upload: "+a.alt,()=>perform(async()=>{await api("uploads/"+a.id+"/remove","DELETE");if(current())await render();})));editor.append(row);}
 box.append(editor);
 }
 root.append(box);
}
