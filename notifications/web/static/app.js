const state={cursor:"",items:[],source:"",severity:"",view:""};
const feed=document.getElementById("feed");const statusEl=document.getElementById("status");const unreadBadge=document.getElementById("unread-badge");const loadMore=document.getElementById("load-more");
function text(v){return String(v??"")}
function canonicality(item){return text(item.canonicality||item.finality||"finalized").toLowerCase()}
function severity(item){return text(item.severity||"info").toLowerCase()}
function source(item){return text(item.provenance?.SourceID||item.provenance?.sourceID||item.source||"unknown")}
function matches(item){if(state.source&&source(item)!==state.source)return false;if(state.severity&&severity(item)!==state.severity)return false;if(state.view==="read"&&!item.Read&&!item.read)return false;if(state.view==="unread"&&(item.Read||item.read))return false;if(["finalized","retracted","superseded"].includes(state.view)&&canonicality(item)!==state.view)return false;return true}
function safeLink(raw){try{const url=new URL(raw);if(url.protocol==='https:'&&!url.username&&!url.password&&url.pathname.endsWith('/appstore-launch.html'))return url.href}catch{}return ""}
function render(){feed.replaceChildren();const visible=state.items.filter(matches);let unread=0;for(const item of state.items){if(!(item.Read||item.read))unread++}unreadBadge.textContent=String(unread);for(const item of visible){const card=document.createElement("article");card.className="notification "+((item.Read||item.read)?"":"unread");const head=document.createElement("div");head.className="notification-header";const title=document.createElement("h2");title.textContent=text(item.Title||item.title||"notification");const chips=document.createElement("div");chips.className="chips";for(const [value,cls] of [[severity(item),severity(item)],[source(item),""],[canonicality(item),canonicality(item)]]){const span=document.createElement("span");span.className="chip "+cls;span.textContent=value;chips.append(span)}head.append(title,chips);card.append(head);const body=document.createElement("p");body.textContent=text(item.Body||item.body);card.append(body);const prov=document.createElement("p");prov.className="provenance";const p=item.Provenance||item.provenance||{};prov.textContent=`chain ${text(p.ChainID||p.chainID||"?")} · block ${text(p.BlockNumber||p.blockNumber||"?")} · tx ${text(p.TransactionHash||p.transactionHash||"?")}`;card.append(prov);const actions=document.createElement("div");actions.className="actions";const origin=safeLink(p.OriginURL||p.originURL);if(origin){const a=document.createElement("a");a.href=origin;a.rel="noopener noreferrer";a.textContent="view provenance";actions.append(a)}const handoff=safeLink(item.HandoffURL||item.handoffUrl||item.handoffURL);if(handoff){const a=document.createElement("a");a.href=handoff;a.rel="noopener noreferrer";a.textContent="open in 420Wallet";actions.append(a)}const mark=document.createElement("button");mark.type="button";mark.textContent=(item.Read||item.read)?"mark unread":"mark read";mark.addEventListener("click",()=>setRead(item.ID||item.id,!(item.Read||item.read)));actions.append(mark);card.append(actions);feed.append(card)}if(!visible.length){const empty=document.createElement("p");empty.className="subtle";empty.textContent="no notifications match these filters";feed.append(empty)}}
let accessToken="";
async function getJSON(url,options={}){
  if(!accessToken)throw new Error("open your private inbox first");
  const r=await fetch(url,{...options,credentials:"omit",cache:"no-store",headers:{...options.headers,Authorization:"Bearer "+accessToken}});
  if(!r.ok)throw new Error(`request failed (${r.status})`);
  return r.json();
}
async function load(reset=true){statusEl.textContent="loading notifications…";try{if(reset){state.cursor="";state.items=[]}const q=new URLSearchParams({limit:"50"});if(state.cursor)q.set("cursor",state.cursor);const page=await getJSON(`/v1/notifications?${q}`);const incoming=page.Items||page.items||[];state.items.push(...incoming);state.cursor=page.NextCursor||page.nextCursor||"";loadMore.hidden=!state.cursor;populateSources();render();statusEl.textContent=page.ingestReady?"":"Indexer unavailable. Showing retained notifications."}catch(err){statusEl.textContent=`notification service degraded: ${err.message}. canonical protocol state remains available through Wallet, Explorer, and RPC.`}}
async function setRead(id,read){if(!id)return;try{await getJSON(`/v1/notifications/${encodeURIComponent(id)}/read`,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({read})});await load()}catch(err){statusEl.textContent=`could not update read state: ${err.message}`}}
function populateSources(){const select=document.getElementById("source-filter");const current=select.value;const values=[...new Set(state.items.map(source))].sort();select.replaceChildren(new Option("all",""));for(const v of values)select.append(new Option(v,v));select.value=current}
document.getElementById("refresh").addEventListener("click",()=>load(true));loadMore.addEventListener("click",()=>load(false));
document.getElementById("source-filter").addEventListener("change",e=>{state.source=e.target.value;render()});document.getElementById("severity-filter").addEventListener("change",e=>{state.severity=e.target.value;render()});document.getElementById("state-filter").addEventListener("change",e=>{state.view=e.target.value;render()});
const preferences=document.getElementById("preferences-form");
const session=document.getElementById("session-form");
const tokenInput=document.getElementById("access-token");
const inApp=document.getElementById("channel-in-app");
preferences.querySelector("button").disabled=true;
session.addEventListener("submit",async event=>{
  event.preventDefault();
  const submit=session.querySelector("button");
  submit.disabled=true;
  accessToken=tokenInput.value;
  tokenInput.value="";
  try{
    const prefs=await getJSON("/v1/notification-preferences");
    inApp.checked=prefs.enabled;
    preferences.querySelector("button").disabled=false;
    session.hidden=true;
    await load();
  }catch(err){
    accessToken="";
    statusEl.textContent=`could not open private inbox: ${err.message}`;
  }finally{submit.disabled=false}
});
preferences.addEventListener("submit",async event=>{
  event.preventDefault();
  try{
    await getJSON("/v1/notification-preferences",{method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify({enabled:inApp.checked})});
    statusEl.textContent="preferences saved";
  }catch(err){statusEl.textContent=`could not save preferences: ${err.message}`}
});
