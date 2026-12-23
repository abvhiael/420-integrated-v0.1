import {richPreview} from "./rich.mjs";
// SS-06: bounded conditional refresh of authoritative, same-origin HTTP reads.
const ORIGIN="https://smokesignals.420integrated.org";
export const liveFeedOrigin=()=>location.origin===ORIGIN;
const el=(tag,cls,text)=>{const n=document.createElement(tag);if(cls)n.className=cls;if(text!==undefined)n.textContent=text;return n;};
const link=(label,url,cls)=>{const a=el("a",cls,label);a.href=url;return a;};
const button=(label,fn)=>{const b=el("button","ss-button",label);b.type="button";b.addEventListener("click",fn);return b;};
const explore=q=>"#/explore?q="+encodeURIComponent(q);
const url=(mode,params={})=>"/api/v1/feed/"+mode+(Object.keys(params).length?"?"+new URLSearchParams(params):"");
async function request(path,signal,body){
 const r=await fetch(path,{signal,method:body===undefined?"GET":"PUT",credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json",...(body===undefined?{}:{"Content-Type":"application/json"})},body:body===undefined?undefined:JSON.stringify(body)});
 if(!r.ok||!r.headers.get("content-type")?.startsWith("application/json"))throw Error("Feed unavailable ("+r.status+")");return r.json();
}
function card(item){
 const s=item.signal,a=el("article","post-card live-signal");a.dataset.signalId=s.id;
 if(item.kind!=="organic"||s.sponsored===true)return el("p","muted","Unapproved placement withheld.");
 if(item.repostedBy)a.append(el("p","post-meta","Reposted by @"+item.repostedBy));
 const head=el("div","post-head"),who=el("div","post-who");who.append(link(s.displayName,"#/explore?q="+encodeURIComponent("@"+s.handle)),el("span","post-meta","@"+s.handle+" · "+new Date(s.publishedAt).toLocaleString()));head.append(el("span","avatar",(s.displayName||s.handle).slice(0,1).toUpperCase()),who,link("Open","signals.html#/signal/"+s.id,"post-open"));a.append(head);
 const body=el("div","post-body");if(s.contentWarning)body.append(el("p","post-meta","Content warning: "+s.contentWarning));for(const p of s.parts){body.append(el("p","live-text",p.text));const tags=el("div","post-tags");for(const t of p.hashtags||[])tags.append(link("#"+t,explore("#"+t),"inline-tag"));body.append(tags);}
 if(s.quoteId)body.append(link("Quoted signal","signals.html#/signal/"+s.quoteId));if(s.parentId)body.append(link("Parent signal","signals.html#/signal/"+s.parentId+"/"+s.parentPart));a.append(body);a.append(link("Report","#/safety?kind=publication&target="+encodeURIComponent(s.id)));richPreview(a,s);return a;
}
export function mountFeed(root,route,rail,status){
 let pending=false,dead=false,controller=new AbortController(),timer=null,loading=false,pages=1,next="",accountNext="",last="",active=false,mode=route.feed||"latest",query="",accountMode=false;
 const view=el("section","live-feed"),controls=el("div","live-controls"),results=el("div","live-results"),info=el("p","muted"),more=button("Load more",()=>void refresh(true)),extra=el("section","live-extra");more.hidden=true;
 const prefs=el("section","live-preferences"),prefLabel=el("label","","Personalized recommendations"),opt=el("input");opt.type="checkbox";opt.id="feed-personalized";prefLabel.prepend(opt);
 const interests=el("input");interests.id="feed-interests";interests.maxLength=600;interests.placeholder="garden, music, culture";const label=el("label","","Interest hashtags (comma separated)");label.htmlFor=interests.id;
 const save=button("Save preferences",async()=>{try{save.disabled=true;const p=await request(url("preferences"),controller.signal,{personalized:opt.checked,interests:interests.value.split(",").map(x=>x.trim()).filter(Boolean)});if(dead)return;opt.checked=p.personalized;interests.value=p.interests.join(", ");pages=1;await refresh();}catch(e){if(!dead)info.textContent=e.message;}finally{save.disabled=false;}});
 prefs.append(prefLabel,label,interests,save);prefs.hidden=true;
 const select=el("select");select.setAttribute("aria-label","Trending time window");for(const v of ["24h","7d"]){const o=el("option","",v);o.value=v;select.append(o);}select.addEventListener("change",()=>void refresh());
 if(route.page==="explore"){
  const q=route.query||"";if(q.startsWith("#")&&q.length>1){mode="topic";query=q.slice(1);}else if(q.startsWith("@")&&q.length>1){mode="profile";query=q.slice(1);}else if(q){mode="search";query=q;}else mode="latest";
  const tabs=el("div","feed-tabs");tabs.append(button("Signals",()=>{accountMode=false;pages=1;void refresh();}),button("Accounts",()=>{accountMode=true;pages=1;void refresh();}));controls.append(tabs,el("p","muted",q?"Results for "+q:"Explore public signals and accounts"));
 }
 controls.append(button("Refresh feed",()=>void refresh()),link("Write a signal","signals.html#/new","primary-link"));view.append(controls,prefs,info,results,more,extra);root.append(view);rail.replaceChildren();
 function clear(){results.replaceChildren();extra.replaceChildren();rail.replaceChildren();more.hidden=true;last="";}
 function current(){return !dead&&!document.hidden&&navigator.onLine&&root.contains(view);}
 async function refresh(increment=false){
  if(!current())return;if(loading){pending=true;return;}loading=true;more.disabled=true;const desired=Math.min(5,pages+(increment?1:0));const signal=controller.signal;
  try{
   const sess=await request("/420id-api/auth/session",signal);if(!current())return;
   if(sess.authenticated===true&&(sess.app!=="smoke-signals"||sess.financialAuthority!==false||!Array.isArray(sess.permissions)||sess.permissions.length))throw Error("Unverified session");
   active=sess.authenticated===true;
   if(mode==="following"&&!active&&!accountMode){clear();info.textContent="Sign in for your Following feed, or browse Latest.";results.append(link("Sign in","account.html#/me"),link("Latest","#/home?feed=latest"));return;}
   const chosen=accountMode?(route.query?"accounts":"suggested"):mode;
   const requestedAccountMode=accountMode;
   let items=[],cursor="";
   for(let i=0;i<desired;i++){
    const params={limit:"20"};if(accountMode&&route.query)params.q=route.query.replace(/^[@#]/,"");else if(!accountMode&&query)params.q=query;if(cursor)params.cursor=cursor;
    const page=await request(url(chosen,params),signal);if(!current()||requestedAccountMode!==accountMode)return;items.push(...(requestedAccountMode?page.accounts:page.items));cursor=page.next||"";if(!cursor)break;
   }
   const [topics,suggested]=await Promise.all([request(url(route.page==="explore"&&route.query.startsWith("#")?"hashtags":"trending",{window:select.value,...(route.page==="explore"&&route.query.startsWith("#")?{q:route.query.slice(1)}:{})}),signal),request(url("suggested",{limit:"5"}),signal)]);if(!current()||requestedAccountMode!==accountMode)return;
   if(active&&!prefs.dataset.loaded){const p=await request(url("preferences"),signal);if(!current())return;opt.checked=p.personalized;interests.value=p.interests.join(", ");prefs.dataset.loaded="yes";prefs.hidden=false;}else if(!active){prefs.hidden=true;delete prefs.dataset.loaded;}
   const fingerprint=JSON.stringify([items,topics,suggested,accountMode]);if(fingerprint!==last){
    results.replaceChildren();for(const item of items)results.append(accountMode?link(item.displayName+" · @"+item.handle,"social.html#/member/"+item.handle,"back-link"):card(item));if(!items.length)results.append(el("p","muted","No visible results."));
    const t=el("section","trending");t.append(el("h2","trend-heading","Trending topics"),select);for(const topic of topics.topics)t.append(link("#"+topic.tag+" · "+topic.authors,explore("#"+topic.tag),"trend-chip"));if(!topics.topics.length)t.append(el("p","muted","No eligible trends."));if(topics.limited)t.append(el("p","muted","Bounded recent sample."));
    const s=el("section","side-panel");s.append(el("h2","","Suggested accounts"));for(const a of suggested.accounts)s.append(link("@"+a.handle,"social.html#/member/"+a.handle,"back-link"));if(!suggested.accounts.length)s.append(el("p","muted","No suggestions."));
    const sponsored=el("section","side-panel");sponsored.append(el("h2","","Sponsored placements"),el("p","muted","Voluntary placements appear separately when opted in."),link("Manage sponsored consent","#/rewards","back-link"));rail.replaceChildren(t,s,sponsored);extra.replaceChildren();if(route.page==="explore"){const list=el("div","post-tags");for(const topic of topics.topics)list.append(link("#"+topic.tag,explore("#"+topic.tag),"inline-tag"));extra.append(list);}
    last=fingerprint;
   }
   pages=desired;next=cursor;more.hidden=!next||pages>=5;info.textContent="Live feed · updates every 5 seconds while visible";status.textContent="Connected · repository acceptance runtime";
  }catch(e){if(current()){clear();info.textContent=e.message;status.textContent="Feed disconnected · content hidden";}}finally{loading=false;more.disabled=false;if(pending){pending=false;void refresh();}}
 }
 function visibility(){if(document.hidden||!navigator.onLine){controller.abort();controller=new AbortController();clear();info.textContent="Feed hidden until reconnection.";}else void refresh();}
 document.addEventListener("visibilitychange",visibility);window.addEventListener("offline",visibility);window.addEventListener("online",visibility);
 timer=setInterval(()=>void refresh(),5000);void refresh();
 return ()=>{dead=true;clearInterval(timer);controller.abort();document.removeEventListener("visibilitychange",visibility);window.removeEventListener("offline",visibility);window.removeEventListener("online",visibility);rail.replaceChildren();};
}
