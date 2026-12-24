const base="/api/v1/communities";
const kinds=[["grow-roll","Grow Rolls"],["strain-gallery","Strain Galleries"],["artist-showcase","Independent artist showcases"],["challenge","Photography challenges"],["film-roll","Themed Film Rolls"],["event","Community events"],["joint-project","Joint photographic projects"],["featured-creators","Featured creators"]];
const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const node=(tag,s)=>{const n=document.createElement(tag);if(s!==undefined)n.textContent=s;return n;};
export function initCommunities(api,valid){
 const el=id=>document.getElementById(id),panel=el("communities-panel"),status=el("communities-status"),directory=el("community-directory"),detail=el("community-detail");
 let live=false,epoch=0,busy=false,selected="";
 const current=t=>live&&valid()&&epoch===t;
 const mod=g=>["owner","moderator"].includes(g.role);
 function row(parent,title){const n=node("div");n.className="community-card";if(title)n.append(node("h3",title));parent.append(n);return n;}
 function input(parent,label,max=80,type="text"){const l=node("label",label),n=node("input");n.type=type;n.maxLength=max;l.append(n);parent.append(l);return n;}
 function check(parent,label){const l=node("label"),n=node("input");n.type="checkbox";l.append(n,node("span",label));parent.append(l);return n;}
 function button(parent,label,fn){const b=node("button",label);b.type="button";b.onclick=()=>void act(fn);parent.append(b);return b;}
 async function act(fn){if(!live||!valid()||busy)return;busy=true;const t=epoch;try{await fn(t);}catch(e){if(current(t)){status.textContent="Community operation unavailable or denied ("+(e.status||"invalid request")+"). Refresh permissions before retrying.";}}finally{if(current(t))busy=false;}}
 async function write(t,community,action,fields={}){await api(base+"/commands","POST",{action,community,...fields});if(current(t)){await load(t,community);if(current(t))status.textContent="Community updated."}}
 function clear(){live=false;epoch++;busy=false;selected="";directory.replaceChildren();detail.replaceChildren();status.textContent="";panel.hidden=true;el("community-title").value="";el("community-description").value="";}
 async function load(t,id=selected){const groups=await api(base);if(!current(t))return;directory.replaceChildren();detail.replaceChildren();selected="";for(const g of groups){
  const b=row(directory,g.title);b.append(node("p",g.access+" · "+(g.role||g.membership||"not joined")));
  if(g.visible)button(b,"Open "+g.title,async k=>load(k,g.id));
  if(!g.role&&g.membership!=="pending")button(b,g.access==="restricted"?"Request membership":"Join community",async k=>write(k,g.id,"join"));
  if(g.membership==="pending"||(g.role&&g.role!=="owner"))button(b,g.membership==="pending"?"Cancel request":"Leave community",async k=>write(k,g.id,"leave"));
 }
 if(id&&groups.some(x=>x.id===id&&x.visible)){const g=await api(base+"/"+id);if(!current(t))return;selected=id;render(t,g);}
 status.textContent="Communities refreshed.";
 }
 function render(t,g){
 const d=row(detail,g.title);d.append(node("p",g.description),node("p",g.access+" · "+(g.role||"public visitor")));
 if(mod(g)){
  const m=row(d,"Membership and moderation");
  for(const person of g.members){const b=row(m,person.handle+" · "+person.role+" · "+person.state);
   for(const action of (person.role==="owner"?[]:person.state==="pending"?["approve","ban"]:person.state==="banned"?["unban"]:person.state==="active"?(person.role==="moderator"?(g.role==="owner"?["demote","ban"]:[]):g.role==="owner"?["promote","ban"]:["ban"]):[]))button(b,action,async k=>write(k,g.id,action,{handle:person.handle}));}
  for(const x of g.moderation||[])button(m,"Restore hidden publication "+x.post,async k=>write(k,g.id,"restore-entry",{collection:x.collection,post:x.post}));
  if(g.role==="owner"){const confirm=check(m,"Confirm permanent community closure");button(m,"Close community",async k=>{if(!confirm.checked)throw Error();await write(k,g.id,"close");});}
  const c=row(d,"Create a collection or event"),title=input(c,"Collection name"),desc=input(c,"Description",1000),l=node("label","Collection type"),sel=node("select");
  for(const [value,label] of kinds){const o=node("option",label);o.value=value;sel.append(o);}l.append(sel);c.append(l);
  const start=input(c,"Start (local time)",80,"datetime-local"),end=input(c,"End (local time)",80,"datetime-local");
  button(c,"Create collection",async k=>{const timed=["challenge","event"].includes(sel.value);await write(k,g.id,"create-collection",{collection:crypto.randomUUID(),kind:sel.value,title:title.value,description:desc.value,...(timed?{startsAt:new Date(start.value).toISOString(),endsAt:new Date(end.value).toISOString()}: {})});});
 }
 for(const c of g.collections){const b=row(d,c.title+" · "+(kinds.find(x=>x[0]===c.kind)?.[1]||c.kind));b.append(node("p",c.description));
  if(c.startsAt)b.append(node("p",new Date(c.startsAt).toLocaleString()+" – "+new Date(c.endsAt).toLocaleString()));
  if(g.role&&c.kind==="event")button(b,c.rsvp?"Cancel RSVP":"RSVP to event",async k=>write(k,g.id,c.rsvp?"cancel-rsvp":"rsvp",{collection:c.id}));
  if(mod(g)){const confirm=check(b,"Confirm collection closure");button(b,"Close collection",async k=>{if(!confirm.checked)throw Error();await write(k,g.id,"close-collection",{collection:c.id});});}
  for(const e of c.entries){const card=row(b,e.owner);card.append(node("p",e.caption));for(const img of e.images){const im=node("img");im.alt=img.alt;im.loading="lazy";im.src="/api/v1/publishing/posts/"+e.id+"/image/"+img.slot;im.onerror=()=>im.remove();card.append(im);}
   if(e.owned)button(card,"Withdraw contribution",async k=>write(k,g.id,"withdraw-entry",{collection:c.id,post:e.id}));
   if(mod(g))button(card,"Hide contribution",async k=>write(k,g.id,"hide-entry",{collection:c.id,post:e.id}));
   if(e.rewardReview&&g.role)button(card,"Request original-work review",async k=>{await api(base+"/reward","POST",{community:g.id,post:e.id});if(current(k))status.textContent="Original-work review requested. Sharing never creates a second entitlement.";});
  }
  if(g.role){const post=input(b,"Your published photograph or carousel UUID",36);const consent=check(b,g.access==="restricted"?"Share this private publication with approved members only":"Share this public publication");button(b,"Contribute publication",async k=>{if(!uuid.test(post.value)||!consent.checked)throw Error();await write(k,g.id,"contribute",{collection:c.id,post:post.value,consent:true});});}
 }
 for(const x of g.ownHidden||[])button(d,"Withdraw my hidden publication "+x.post,async k=>write(k,g.id,"withdraw-entry",{collection:x.collection,post:x.post}));
 const a=row(d,"Ecosystem activity");a.append(node("p","Only explicitly shared, verified finalized public transactions are shown. No private activity or additional reward entitlement is imported."));
 for(const x of g.activity){const b=row(a,x.hash);if(x.owned)button(b,"Withdraw reference",async k=>write(k,g.id,"withdraw-activity",{hash:x.hash}));if(mod(g))button(b,"Hide reference",async k=>write(k,g.id,"hide-activity",{hash:x.hash}));}
 if(g.role){const hash=input(a,"Finalized public transaction hash",66);const consent=check(a,"I authorize sharing this public transaction reference with this community");button(a,"Share ecosystem reference",async k=>{if(!consent.checked||!/^0x[0-9a-f]{64}$/.test(hash.value))throw Error();await write(k,g.id,"share-activity",{hash:hash.value,consent:true});});}
 }
 el("community-create").onclick=()=>void act(t=>write(t,crypto.randomUUID(),"create",{title:el("community-title").value,description:el("community-description").value,access:el("community-access").value}));
 el("community-refresh").onclick=()=>void act(t=>load(t));
 function start(){if(!valid())return;live=true;epoch++;panel.hidden=false;void act(t=>load(t));}
 return {clear,start};
}
