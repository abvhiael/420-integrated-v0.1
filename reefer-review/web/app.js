"use strict";

const state = {
  route: "latest",
  routeID: "",
  sessionToken: "",
  sessionSubject: "",
  sessionCapabilities: [],
  sessionExpiry: 0,
  sessionEpoch: 0,
  routeEpoch: 0,
  sessionTimer: null,
  source: "",
  topic: "",
  newsCursor: "",
  originalsCursor: "",
  editorialCursor: "",
  newsItems: [],
  originalItems: [],
  sources: [],
  topics: [],
};

const $ = (selector) => document.querySelector(selector);
const $$ = (selector) => Array.from(document.querySelectorAll(selector));

function setStatus(message, isError = false) {
  const node = $("#app-status");
  node.textContent = message || "";
  node.classList.toggle("error", Boolean(isError));
}

function authHeaders(extra = {}) {
  return state.sessionToken ? { Authorization: `Bearer ${state.sessionToken}`, ...extra } : { ...extra };
}

function clearSession() {
  state.sessionEpoch += 1;
  clearTimeout(state.sessionTimer);
  state.sessionTimer = null;
  state.sessionExpiry = 0;
  state.sessionToken = "";
  state.sessionSubject = "";
  state.sessionCapabilities = [];
  $("#session-state").textContent = "Not connected. Session credentials stay in memory and are never written to browser storage.";
  $("#session-connect").disabled = false;
  $("#session-scope").disabled = false;
  $("#session-profile").disabled = false;
  $("#session-disconnect").disabled = true;
  $("#editorial-list").replaceChildren();
  $("#moderation-list").replaceChildren();
  $("#moderation-history").replaceChildren();
  $("#moderation-cases").replaceChildren();
  $("#editorial-case-history").replaceChildren();
  $("#moderation-cases-more").hidden=true;
  $("#article-content").replaceChildren();
  clearEdit();
  $("#draft-form").reset();
  $("#draft-status").textContent = "";

  $("#news-admin-list").replaceChildren();
  $("#news-admin-status").textContent="Connect a verified moderator session.";
  resetNewsAdmin();
  updateSessionControls();
}

const walletSessionBase = "/v1/wallet/session/";
const reeferAudience = "420/service/reefer-review/v1";
const walletAddress = /^0x[0-9a-f]{40}$/;
const identityProfile = /^0x[0-9a-f]{64}$/;
const opaqueSession = /^[A-Za-z0-9_-]{43}$/;

async function gatewayJSON(path, method = "GET", body, token = "") {
  const headers = {Accept:"application/json"};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers.Authorization = `Bearer ${token}`;
  const response = await fetch(walletSessionBase + path, {
    method, headers, body: body === undefined ? undefined : JSON.stringify(body),
    credentials:"omit", cache:"no-store", redirect:"error",
  });
  if (!response.ok || !String(response.headers.get("content-type")).startsWith("application/json")) {
    throw new Error("Wallet session gateway unavailable or request denied");
  }
  return response.json();
}

function canonicalWalletGateway(provider) {
  return {
    async requestSession({audience, capabilities}) {
      const capability = capabilities?.[0];
      if (audience !== reeferAudience || capabilities.length !== 1 ||
          !["reefer.author","reefer.publisher","reefer.moderator"].includes(capability)) {
        throw new Error("Invalid requested scope");
      }
      const cfg = await gatewayJSON("config");
      if (cfg.protocol !== "reefer-wallet-session-v1" || cfg.origin !== location.origin ||
          cfg.network !== "local" || !Number.isSafeInteger(cfg.chain_id) || cfg.chain_id <= 0) {
        throw new Error("Unverified Wallet gateway configuration");
      }
      const profile = $("#session-profile").value.trim().toLowerCase();
      if (!identityProfile.test(profile) || /^0x0{64}$/.test(profile)) throw new Error("Enter your Identity420 profile ID");
      const accounts = await provider.request({method:"eth_requestAccounts"});
      const wallet = String(accounts?.[0] || "").toLowerCase();
      if (!walletAddress.test(wallet) || /^0x0{40}$/.test(wallet)) throw new Error("No Wallet account selected");
      const current = async () => {
        const values = await provider.request({method:"eth_accounts"});
        const chain = await provider.request({method:"eth_chainId"});
        if (String(values?.[0] || "").toLowerCase() !== wallet || Number(chain) !== cfg.chain_id) {
          throw new Error("Wallet account or network changed");
        }
      };
      await current();
      const code = await provider.request({method:"eth_getCode",params:[wallet,"latest"]});
      if (typeof code !== "string" || !/^0x(?:[0-9a-fA-F]{2})*$/.test(code)) throw new Error("Wallet type unavailable");
      const kind = code === "0x" ? "eoa" : "contract";
      const challenge = await gatewayJSON("begin","POST",{wallet,profile,kind,capability,chain_id:cfg.chain_id});
      const expiry = Date.parse(challenge.expires_at);
      if (!opaqueSession.test(challenge.id) || !Number.isFinite(expiry) ||
          expiry <= Date.now() || expiry > Date.now()+125000) throw new Error("Invalid Wallet challenge");
      const expected = [
        "ReeferReview application session", "Origin: "+cfg.origin, "Audience: "+reeferAudience,
        "Chain ID: "+cfg.chain_id, "Network: "+cfg.network, "Wallet: "+wallet,
        "Identity profile: "+profile, "Kind: "+kind, "Capability: "+capability,
        "Nonce: "+challenge.id, "Expires (Unix): "+Math.floor(expiry/1000),
        "Purpose: editorial application access only. No transaction, spending, contract execution or financial authority.",
      ].join("\n");
      if (challenge.message !== expected) throw new Error("Untrusted signing challenge");
      const bytes = new TextEncoder().encode(expected);
      const message = "0x"+Array.from(bytes,b=>b.toString(16).padStart(2,"0")).join("");
      await current();
      const signature = await provider.request({method:"personal_sign",params:[message,wallet]});
      await current();
      const grant = await gatewayJSON("complete","POST",{challenge_id:challenge.id,signature});
      try {
        await current();
        if (!opaqueSession.test(grant.token) || grant.subject !== profile || grant.wallet !== wallet ||
            !Array.isArray(grant.capabilities) || grant.capabilities.length !== 1 ||
            grant.capabilities[0] !== capability || !(Date.parse(grant.expires_at) > Date.now()) ||
            Date.parse(grant.expires_at) > Date.now()+905000) throw new Error("Invalid session grant");
        const status = await gatewayJSON("status","GET",undefined,grant.token);
        if (status.Subject !== profile || status.Wallet !== wallet || status.Audience !== reeferAudience ||
            status.ChainID !== cfg.chain_id || status.Network !== cfg.network ||
            status.IdentityActive !== true || status.Revoked !== false ||
            status.Capabilities?.[capability] !== true || Date.parse(status.ExpiresAt) !== Date.parse(grant.expires_at)) {
          throw new Error("Session status not verified");
        }
        await current();
        return grant;
      } catch (error) {
        if (opaqueSession.test(grant?.token || "")) {
          try { await gatewayJSON("logout","POST",undefined,grant.token); } catch {}
        }
        throw error;
      }
    },
    async endSession(token) {
      const result = await gatewayJSON("logout","POST",undefined,token);
      if (result.revoked !== true) throw new Error("Session revocation not confirmed");
    },
  };
}

function activeGateway() {
  return window.ethereum && typeof window.ethereum.request === "function"
    ? canonicalWalletGateway(window.ethereum) : null;
}

async function connectWalletSession() {
  // The previous deployment seam is now backed by the canonical injected
  // Wallet provider; browser capability requests never determine authority.
  const gateway = activeGateway();
  window.ReeferReviewWalletSession = gateway;
  if (!gateway || typeof gateway.requestSession !== "function") {
    setStatus("A qualified 420 Wallet authentication gateway is not available in this deployment.", true);
    return;
  }
  const ticket = ++state.sessionEpoch;
  $("#session-connect").disabled = true;
  $("#session-scope").disabled = true;
  $("#session-profile").disabled = true;
  try {
    const requestedCapability = $("#session-scope").value;
    const session = await gateway.requestSession({
      audience: "420/service/reefer-review/v1",
      capabilities: [requestedCapability],
    });
    if (ticket !== state.sessionEpoch) {
      try { await gateway.endSession(session.token); } catch {}
      return;
    }
    state.sessionToken = session.token;
    state.sessionSubject = session.subject;
    state.sessionCapabilities = session.capabilities;
    state.sessionExpiry = Date.parse(session.expires_at);
    state.sessionTimer = setTimeout(()=>void disconnectWalletSession("Wallet session expired."),Math.max(0,state.sessionExpiry-Date.now()));
    $("#session-state").textContent = `Connected as ${state.sessionSubject}. Session is memory-only.`;
    $("#session-disconnect").disabled = false;
    setStatus("Verified ReeferReview session connected.");
    updateSessionControls();
    if (["editorial","moderation","article","news-admin"].includes(state.route)) refreshRoute();
  } catch (error) {
    if (ticket !== state.sessionEpoch) return;
    clearSession();
    setStatus(`Wallet session failed: ${error.message || "authentication unavailable"}`, true);
  }
}

async function disconnectWalletSession(message = "Signed out.") {
  const token = state.sessionToken;
  const gateway = window.ReeferReviewWalletSession;
  clearSession();
  const ticket = state.sessionEpoch;
  // Immediately clear restricted UI; confirm remote revocation separately.
  if(["editorial","moderation","article","news-admin"].includes(state.route)) refreshRoute();
  try {
    if (token) {
      if (!gateway || typeof gateway.endSession !== "function") throw new Error("No session gateway");
      await gateway.endSession(token);
    }
    if (ticket === state.sessionEpoch) setStatus(message);
  } catch {
    if (ticket === state.sessionEpoch) setStatus("Local session cleared; remote sign-out could not be confirmed.",true);
  }
}

async function getJSON(path, options = {}) {
  const epoch = state.sessionEpoch;
  const authenticated = Boolean(options.headers?.Authorization);
  const response = await fetch(path, {
    ...options,
    redirect: "error",
    credentials: "omit",
    signal: options.signal || AbortSignal.timeout(20000),
    cache: "no-store",
    headers: { Accept: "application/json", ...(options.headers || {}) },
  });
  let body;
  try { body = await response.json(); } catch { if(response.ok)throw new Error("Invalid service response");body={}; }
  if (authenticated && epoch !== state.sessionEpoch) throw new Error("Session changed");
  if (!response.ok) {
    if (authenticated && state.sessionToken && [401,503].includes(response.status)) {
      void disconnectWalletSession("Wallet session no longer verified.");
    }
    const message = ({401:"Wallet session required or expired",403:"Permission denied",404:"Not found or unavailable",409:"CONFLICT",429:"Too many requests; retry shortly",502:"Backend temporarily unavailable",503:"Service temporarily unavailable"})[response.status];
    const error = new Error(message || body?.error || "Request failed");
    error.status = response.status;
    throw error;
  }
  return body;
}

function safeDate(value) {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}
function formatDate(value) {
  const date = safeDate(value);
  if (!date) return "";
  return new Intl.DateTimeFormat(undefined, { year:"numeric", month:"short", day:"numeric", hour:"numeric", minute:"2-digit" }).format(date);
}
function textElement(tag, className, value) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  node.textContent = value || "";
  return node;
}
function emptyCard(message) { return textElement("p", "empty", message); }
function button(label, className = "") {
  const node = textElement("button", className, label);
  node.type = "button";
  return node;
}
function renderList(container, items, cardFactory, emptyMessage, append = false) {
  if (!append) container.replaceChildren();
  if (!items.length && !append) { container.append(emptyCard(emptyMessage)); return; }
  items.forEach((item) => container.append(cardFactory(item)));
}

function topicButton(topic) {
  const node = button(topic, "topic-chip");
  node.addEventListener("click", () => {
    state.topic = topic;
    $("#topic-filter").value = topic;
    location.hash = "news";
  });
  return node;
}

function externalNewsCard(item) {
  const article = document.createElement("article");
  article.className = "story-card";
  article.dataset.kind = "external-news";
  const meta = document.createElement("div");
  meta.className = "meta";
  meta.append(textElement("span","badge","External news"), textElement("span","",item.source_name || item.source_id || "Source"));
  const date = formatDate(item.published_at || item.discovered_at);
  if (date) meta.append(textElement("time","",date));
  article.append(meta, textElement("h3","",item.title || "Untitled"));
  if (item.summary) article.append(textElement("p","",item.summary));
  if (Array.isArray(item.topics) && item.topics.length) {
    const topics = document.createElement("div");
    topics.className = "topics"; topics.setAttribute("aria-label","Topics");
    item.topics.forEach((topic) => topics.append(topicButton(topic)));
    article.append(topics);
  }
  const actions = document.createElement("div");
  actions.className = "actions";
  if (item.canonical_url) {
    const link = textElement("a","read-original","Read original ↗");
    link.href = item.canonical_url; link.target = "_blank"; link.rel = "noopener noreferrer external";
    link.referrerPolicy = "strict-origin-when-cross-origin";
    link.setAttribute("aria-label", `Read original article at ${item.source_name || "publisher"} (opens in a new tab)`);
    actions.append(link);
  }
  article.append(actions, textElement("small","attribution",item.attribution || `Source: ${item.source_name || item.source_id || "publisher"}`));
  return article;
}

function originalCard(item) {
  const article = document.createElement("article");
  article.className = "story-card";
  article.dataset.kind = "reefer-review-original";
  const meta = document.createElement("div"); meta.className = "meta";
  meta.append(textElement("span","badge","ReeferReview Original"));
  if (item.author) meta.append(textElement("span","",item.author));
  const date = formatDate(item.published_at || item.created_at);
  if (date) meta.append(textElement("time","",date));
  article.append(meta, textElement("h3","",item.title || "Untitled"));
  if (item.summary) article.append(textElement("p","",item.summary));
  const actions = document.createElement("div"); actions.className = "actions";
  const link = textElement("a","read-original","Read article");
  link.href = `#article/${encodeURIComponent(item.id)}`;
  actions.append(link); article.append(actions);
  article.append(textElement("small","attribution",`Published inside ReeferReview • revision ${item.revision || 1}`));
  return article;
}

function newsQuery(cursor = "", query = "") {
  const params = new URLSearchParams({ limit:"20" });
  if (cursor) params.set("cursor",cursor);
  if (state.source) params.set("source",state.source);
  if (state.topic) params.set("topic",state.topic);
  if (query) params.set("q",query);
  return params;
}

async function loadNews({append=false}={}) {
  try {
    setStatus("Loading cannabis news…");
    const page = await getJSON(`/v1/news?${newsQuery(append ? state.newsCursor : "").toString()}`);
    const items = Array.isArray(page.items) ? page.items : [];
    state.newsCursor = page.next_cursor || "";
    renderList($("#news-feed"),items,externalNewsCard,"No cannabis news matches these filters yet.",append);
    $("#news-more").hidden = !state.newsCursor;
    setStatus(items.length ? `Loaded ${items.length} cannabis news item${items.length===1?"":"s"}.` : "No matching cannabis news.");
  } catch (error) {
    if (!append) renderList($("#news-feed"),[],externalNewsCard,"Cannabis news is temporarily unavailable.");
    setStatus(`Cannabis news unavailable: ${error.message}`,true);
  }
}

async function loadOriginals({append=false}={}) {
  try {
    const params = new URLSearchParams({limit:"20"});
    if (append && state.originalsCursor) params.set("cursor",state.originalsCursor);
    const page = await getJSON(`/v1/publications?${params.toString()}`);
    const items = Array.isArray(page.items) ? page.items : [];
    state.originalsCursor = page.next_cursor || "";
    renderList($("#originals-feed"),items,originalCard,"No public ReeferReview Originals yet.",append);
    $("#originals-more").hidden = !state.originalsCursor;
    setStatus(items.length ? `Loaded ${items.length} ReeferReview Original${items.length===1?"":"s"}.` : "No public ReeferReview Originals yet.");
  } catch (error) {
    if (!append) renderList($("#originals-feed"),[],originalCard,"ReeferReview Originals are temporarily unavailable.");
    setStatus(`Originals unavailable: ${error.message}`,true);
  }
}

function latestTimestamp(entry) {
  const value = entry.kind === "news" ? (entry.item.published_at || entry.item.discovered_at) : (entry.item.published_at || entry.item.created_at);
  return safeDate(value)?.getTime() || 0;
}
async function loadLatest() {
  const [newsResult, originalsResult] = await Promise.allSettled([
    getJSON(`/v1/news?${newsQuery().toString()}`),
    getJSON("/v1/publications?limit=20"),
  ]);
  if (newsResult.status === "rejected" && originalsResult.status === "rejected") {
    renderList($("#latest-feed"), [], externalNewsCard, "Latest coverage is temporarily unavailable.");
    setStatus("Latest coverage unavailable: news and originals could not be loaded.", true);
    return;
  }
  const news = newsResult.status === "fulfilled" && Array.isArray(newsResult.value.items) ? newsResult.value.items : [];
  const originals = originalsResult.status === "fulfilled" && Array.isArray(originalsResult.value.items) ? originalsResult.value.items : [];
  const combined = [
    ...news.map((item) => ({kind:"news",item})),
    ...originals.map((item) => ({kind:"original",item})),
  ].sort((a,b) => latestTimestamp(b)-latestTimestamp(a)).slice(0,30);
  const container = $("#latest-feed"); container.replaceChildren();
  if (!combined.length) container.append(emptyCard("No coverage is available yet."));
  else combined.forEach((entry) => container.append(entry.kind === "news" ? externalNewsCard(entry.item) : originalCard(entry.item)));
  if (newsResult.status === "rejected") {
    setStatus("Cannabis news unavailable; showing ReeferReview Originals.", true);
  } else if (originalsResult.status === "rejected") {
    setStatus(combined.length ? `Loaded ${combined.length} news item(s). ReeferReview Originals are unavailable.` : "ReeferReview Originals are unavailable.",true);
  } else {
    setStatus(combined.length ? `Loaded ${combined.length} latest item(s).` : "No coverage is available yet.");
  }
}

async function loadArticle(id) {
  const ticket=state.routeEpoch,session=state.sessionEpoch;
  const container=$("#article-content"); container.replaceChildren(textElement("h2","","Loading article…"));container.firstChild.id="article-title";
  try {
    const data=await getJSON(`/v1/publications/${encodeURIComponent(id)}`,{headers:authHeaders()});
    const p=data.publication || {};
    if(ticket!==state.routeEpoch||session!==state.sessionEpoch)return;
    container.replaceChildren();
    const heading=textElement("h2","",p.title || "Article");heading.id="article-title";
    container.append(textElement("p","eyebrow","ReeferReview Original"),heading);
    const meta=document.createElement("div"); meta.className="article-meta";
    meta.append(textElement("span","",p.author || ""),textElement("span","revision-label",`Revision ${p.revision || 1}`));
    const date=formatDate(p.published_at || p.updated_at);
    if (date) meta.append(textElement("time","",date));
    meta.append(textElement("span","badge",p.visibility || ""));
    container.append(meta);
    if (p.summary) container.append(textElement("p","section-note",p.summary));
    container.append(textElement("div","article-body",data.body || ""));
    if(state.sessionSubject && p.status==="PUBLISHED") container.append(caseSubmission(p,"REPORT"));
    setStatus(`Loaded “${p.title || "article"}”.`);
  } catch(error) {
    if(ticket!==state.routeEpoch||session!==state.sessionEpoch)return;
    const heading=textElement("h2","","Article unavailable");heading.id="article-title";container.replaceChildren(heading,emptyCard("This article is unavailable to the current reader."));
    setStatus(`Article unavailable: ${error.message}`,true);
  }
}

async function loadSourcesAndTopics() {
  const [sourcesResult,topicsResult]=await Promise.allSettled([getJSON("/v1/news/sources"),getJSON("/v1/news/topics")]);
  if (sourcesResult.status==="fulfilled") {
    state.sources=Array.isArray(sourcesResult.value.sources)?sourcesResult.value.sources:[];
    const select=$("#source-filter"); select.querySelectorAll("option:not(:first-child)").forEach((o)=>o.remove());
    state.sources.forEach((source)=>{const o=document.createElement("option");o.value=source.id;o.textContent=source.name;select.append(o);});
  }
  if (topicsResult.status==="fulfilled") {
    state.topics=Array.isArray(topicsResult.value.topics)?topicsResult.value.topics:[];
    const select=$("#topic-filter"); select.querySelectorAll("option:not(:first-child)").forEach((o)=>o.remove());
    state.topics.forEach((topic)=>{const o=document.createElement("option");o.value=topic;o.textContent=topic;select.append(o);});
    renderTopics();
  }
}
function renderTopics() {
  const container=$("#topic-list"); container.replaceChildren();
  if (!state.topics.length) {container.append(emptyCard("No topics are available yet."));return;}
  state.topics.forEach((topic)=>container.append(topicButton(topic)));
}

let searchTicket=0;
async function searchPages(path,query,news){
 const items=[],seen=new Set();let cursor="";
 // Bounded paging instead of silently limiting search to the first page.
 for(let page=0;page<20;page++){
  const params=news?newsQuery(cursor,query):new URLSearchParams({limit:"100"});
  if(cursor)params.set("cursor",cursor);
  const result=await getJSON(path+"?"+params);
  if(!Array.isArray(result.items))throw new Error("Invalid search response");
  items.push(...result.items);cursor=result.next_cursor||"";
  if(!cursor)return {items,limited:false};
  if(seen.has(cursor))throw new Error("Search pagination unavailable");
  seen.add(cursor);
 }
 return {items,limited:true};
}
async function runSearch(query) {
 const q=query.trim(),container=$("#search-results"),ticket=++searchTicket,route=state.routeEpoch;
 container.replaceChildren();
 if(q.length<2){container.append(emptyCard("Enter at least two characters to search."));return;}
 setStatus("Searching coverage…");
 const [newsResult,originalsResult]=await Promise.allSettled([searchPages("/v1/news",q,true),searchPages("/v1/publications",q,false)]);
 if(ticket!==searchTicket||route!==state.routeEpoch)return;
 const lower=q.toLowerCase();
 const news=newsResult.status==="fulfilled"?newsResult.value.items:[];
 const originals=originalsResult.status==="fulfilled"?originalsResult.value.items.filter(i=>[i.title,i.summary,i.author].join(" ").toLowerCase().includes(lower)):[];
 const failed=[newsResult.status==="rejected"?"Cannabis news":"",originalsResult.status==="rejected"?"Originals":""].filter(Boolean);
 const limited=[newsResult,originalsResult].some(x=>x.status==="fulfilled"&&x.value.limited);
 const combined=[...news.map(item=>({kind:"news",item})),...originals.map(item=>({kind:"original",item}))].sort((a,b)=>latestTimestamp(b)-latestTimestamp(a));
 if(!combined.length)container.append(emptyCard(failed.length?"Search incomplete; some coverage is unavailable.":`No results for “${q}”.`));
 else combined.forEach(x=>container.append(x.kind==="news"?externalNewsCard(x.item):originalCard(x.item)));
 setStatus(`${combined.length} result(s) for “${q}”.${failed.length?" Unavailable: "+failed.join(", ")+".":""}${limited?" Results limited; refine your query.":""}`,failed.length>0);
}

function canReview(){return state.sessionCapabilities.includes("reefer.moderator")||state.sessionCapabilities.includes("reefer.publisher");}
function canWrite(item){return state.sessionCapabilities.includes("reefer.publisher")||(state.sessionCapabilities.includes("reefer.author")&&item.author===state.sessionSubject);}
function editorialCard(item, moderation=false) {
  const article=document.createElement("article"); article.className="story-card";
  const meta=document.createElement("div"); meta.className="meta";
  meta.append(textElement("span","badge",item.status||""),textElement("span","",item.author||""),textElement("span","revision-label",`Revision ${item.revision||1}`));
  article.append(meta,textElement("h3","",item.title||"Untitled"));
  if(item.summary) article.append(textElement("p","",item.summary));
  const actions=document.createElement("div"); actions.className="editorial-actions";
  const read=textElement("a","read-original","Read"); read.href=`#article/${encodeURIComponent(item.id)}`; actions.append(read);
  if(!moderation) {
    if(canWrite(item)&&(item.status==="DRAFT"||item.status==="PUBLISHED")) {
      const edit=button("Edit","secondary"); edit.addEventListener("click",()=>selectForEdit(item.id)); actions.append(edit);
    }
    if(canWrite(item)&&item.status==="DRAFT") {
      const publish=button("Publish"); publish.addEventListener("click",()=>publishPublication(item.id,item.revision)); actions.append(publish);
    }
    if(canWrite(item)&&item.status!=="TOMBSTONED") {
      const tombstone=button("Tombstone","secondary"); tombstone.addEventListener("click",()=>tombstonePublication(item.id)); actions.append(tombstone);
    }
    const revisions=button("Revisions","secondary"); revisions.addEventListener("click",()=>showRevisions(item.id)); actions.append(revisions);
    const cases=button("Case history","secondary");cases.addEventListener("click",()=>showOwnCases(item.id));actions.append(cases);
    if(item.status==="HIDDEN"&&item.author===state.sessionSubject&&canWrite(item)) article.append(caseSubmission(item,"APPEAL"));
  } else if(canReview()) {
    const reason=document.createElement("input"); reason.className="reason-field"; reason.placeholder="Moderation reason"; reason.setAttribute("aria-label",`Moderation reason for ${item.title}`);
    article.append(reason);
    if(item.status==="PUBLISHED") {
      const hide=button("Hide"); hide.addEventListener("click",()=>moderatePublication(item.id,"HIDE",reason.value)); actions.append(hide);
    }
    if(item.status==="HIDDEN") {
      const restore=button("Restore"); restore.addEventListener("click",()=>moderatePublication(item.id,"RESTORE",reason.value)); actions.append(restore);
    }
    const history=button("History","secondary"); history.addEventListener("click",()=>showModerationHistory(item.id)); actions.append(history);
  }
  article.append(actions); return article;
}

async function loadEditorial({moderation=false,append=false}={}) {
  const container=moderation?$("#moderation-list"):$("#editorial-list");
  if(!state.sessionSubject || (moderation&&!canReview())) {renderList(container,[],editorialCard,"Connect a verified Wallet session with the required scope first.");if(moderation)$("#moderation-cases").replaceChildren();return;}
  try {
    const params=new URLSearchParams({limit:"40"});
    if(append&&state.editorialCursor) params.set("cursor",state.editorialCursor);
    const page=await getJSON(`/v1/editorial/publications?${params.toString()}`,{headers:authHeaders()});
    const items=Array.isArray(page.items)?page.items:[];
    state.editorialCursor=page.next_cursor||"";
    renderList(container,items,(item)=>editorialCard(item,moderation),"No editorial records are available.",append);
    if(!moderation) $("#editorial-more").hidden=!state.editorialCursor;
    if(moderation) void loadModerationCases();
    setStatus(`Loaded ${items.length} editorial record${items.length===1?"":"s"}.`);
  } catch(error) {
    renderList(container,[],editorialCard,"Editorial workspace is unavailable to this actor.");
    setStatus(`Editorial workspace unavailable: ${error.message}`,true);
  }
}

async function selectForEdit(id) {
  try {
    const data=await getJSON(`/v1/publications/${encodeURIComponent(id)}`,{headers:authHeaders()});
    const p=data.publication;
    $("#edit-id").value=p.id; $("#edit-id").dataset.revision=String(p.revision); $("#edit-title").value=p.title||""; $("#edit-summary").value=p.summary||"";
    $("#edit-body").value=data.body||""; $("#edit-visibility").value=p.visibility||"PUBLIC";
    $("#edit-title").focus(); setStatus(`Editing “${p.title}” revision ${p.revision||1}.`);
  } catch(error) { setStatus(`Cannot edit: ${error.message}`,true); }
}
function clearEdit() {
  $("#edit-id").value=""; delete $("#edit-id").dataset.revision; $("#edit-title").value=""; $("#edit-summary").value=""; $("#edit-body").value=""; $("#edit-visibility").value="PUBLIC";
}
async function publishPublication(id,revision) {
  try {
    await getJSON(`/v1/publications/${encodeURIComponent(id)}/publish`,{method:"POST",headers:authHeaders({"Content-Type":"application/json"}),body:JSON.stringify({expected_revision:revision})});
    setStatus("Publication published."); state.editorialCursor=""; loadEditorial();
  } catch(error) { setStatus(`Publish failed: ${error.message}`,true); }
}
async function tombstonePublication(id) {
  const reason="Tombstoned from editorial workspace";
  try {
    await getJSON(`/v1/publications/${encodeURIComponent(id)}/tombstone`,{
      method:"POST",headers:authHeaders({"Content-Type":"application/json"}),body:JSON.stringify({reason})
    });
    setStatus("Publication tombstoned."); state.editorialCursor=""; loadEditorial();
  } catch(error) { setStatus(`Tombstone failed: ${error.message}`,true); }
}
async function showRevisions(id) {
  try {
    const data=await getJSON(`/v1/publications/${encodeURIComponent(id)}/revisions`,{headers:authHeaders()});
    const rows=Array.isArray(data.items)?data.items:[];
    setStatus(rows.map((r)=>`r${r.number} • ${r.editor} • ${formatDate(r.created_at)} • ${r.body_digest}`).join(" | ")||"No revision history.");
  } catch(error) { setStatus(`Revision history unavailable: ${error.message}`,true); }
}
async function moderatePublication(id,action,reason) {
  try {
    await getJSON(`/v1/publications/${encodeURIComponent(id)}/moderate`,{
      method:"POST",headers:authHeaders({"Content-Type":"application/json"}),body:JSON.stringify({action,reason})
    });
    setStatus(`${action} completed.`); loadEditorial({moderation:true});
  } catch(error) { setStatus(`Moderation failed: ${error.message}`,true); }
}
async function showModerationHistory(id) {
  const container=$("#moderation-history"); container.replaceChildren();
  try {
    const data=await getJSON(`/v1/publications/${encodeURIComponent(id)}/moderation`,{headers:authHeaders()});
    const rows=Array.isArray(data.items)?data.items:[];
    if(!rows.length) {container.append(emptyCard("No moderation events."));return;}
    rows.forEach((event)=>{
      const row=document.createElement("div"); row.className="history-row";
      row.append(textElement("strong","",`${event.action}: ${event.from_status} → ${event.to_status}`));
      row.append(textElement("small","",`${event.actor} • ${formatDate(event.created_at)}`));
      if(event.reason) row.append(textElement("p","",event.reason));
      container.append(row);
    });
  } catch(error) { container.append(emptyCard(`History unavailable: ${error.message}`)); }
}


// Cases are never injected as markup and are cleared with the session.
function caseSubmission(item,kind){
 const box=document.createElement("div");box.className="case-submission";
 const reason=document.createElement("textarea");reason.rows=2;reason.maxLength=2000;reason.setAttribute("aria-label",kind==="REPORT"?"Report reason":"Appeal reason");
 const send=button(kind==="REPORT"?"Report article":"Appeal hide decision","secondary");
 send.addEventListener("click",async()=>{
  if(!reason.value.trim()){setStatus("Enter a reason.",true);return;}
  send.disabled=true;
  try{
   const req={kind,reason:reason.value,expected_revision:item.revision};
   if(kind==="APPEAL"){
    const data=await getJSON(`/v1/publications/${encodeURIComponent(item.id)}/moderation`,{headers:authHeaders()});
    const event=data.items?.[0];if(event?.action!=="HIDE")throw new Error("Current hide decision is no longer available");req.target_event_id=event.id;
   }
   const result=await getJSON(`/v1/publications/${encodeURIComponent(item.id)}/cases`,{method:"POST",headers:authHeaders({"Content-Type":"application/json"}),body:JSON.stringify(req)});
   reason.value="";setStatus(`${kind==="REPORT"?"Report":"Appeal"} submitted: ${result.data.status}.`);
   if(kind==="APPEAL")void showOwnCases(item.id);
  }catch(e){setStatus(`Case submission failed: ${e.message}`,true);}finally{send.disabled=false;}
 });
 box.append(textElement("p","",kind==="REPORT"?"Report this publication":"Appeal the current hide decision"),reason,send);
 if(kind==="REPORT"){const history=document.createElement("div");history.className="case-history";const view=button("My reports","secondary");view.addEventListener("click",()=>showOwnCases(item.id,history));box.append(view,history);}
 return box;
}
function moderationCaseCard(c,review=false){
 const row=document.createElement("article");row.className="story-card";row.dataset.caseId=c.id;
 row.append(textElement("h3","",`${c.kind} · ${c.status}`),textElement("p","",`Publication ${c.publication_id} · Revision ${c.revision}`),textElement("p","",c.reason));
 if(review)row.append(textElement("small","",`Submitted by ${c.submitter}`));
 if(c.status==="RESOLVED")row.append(textElement("p","",`${c.decision}: ${c.decision_reason}`),textElement("small","",`Reviewed by ${c.reviewer} · ${formatDate(c.resolved_at)}`));
 if(review&&c.status==="OPEN"&&c.submitter!==state.sessionSubject){
  const reason=document.createElement("textarea");reason.rows=2;reason.maxLength=2000;reason.setAttribute("aria-label","Decision reason");
  row.append(reason);
  for(const decision of c.kind==="APPEAL"?["UPHOLD","RESTORE"]:["REVIEWED","DISMISS"]){
   const btn=button(decision,"secondary");btn.addEventListener("click",async()=>{
    if(!reason.value.trim()){setStatus("Enter a decision reason.",true);return;}
    btn.disabled=true;
    try{await getJSON(`/v1/moderation/cases/${encodeURIComponent(c.id)}`,{method:"POST",headers:authHeaders({"Content-Type":"application/json"}),body:JSON.stringify({decision,reason:reason.value})});setStatus("Case decision recorded.");void loadEditorial({moderation:true});}
    catch(e){setStatus(`Case decision failed: ${e.message}`,true);}finally{btn.disabled=false;}
   });row.append(btn);
  }
 }return row;
}
let moderationCaseCursor="";
async function loadModerationCases(append=false){
 const container=$("#moderation-cases"),more=$("#moderation-cases-more");
 if(!canReview()){container.replaceChildren();more.hidden=true;return;}
 try{
  const params=new URLSearchParams({limit:"40"});if(append&&moderationCaseCursor)params.set("cursor",moderationCaseCursor);
  const page=await getJSON(`/v1/moderation/cases?${params}`,{headers:authHeaders()});
  moderationCaseCursor=page.next_cursor||"";renderList(container,page.items||[],c=>moderationCaseCard(c,true),"No reports or appeals.",append);more.hidden=!moderationCaseCursor;
 }catch(e){container.replaceChildren(emptyCard("Moderation cases unavailable."));more.hidden=true;}
}
async function showOwnCases(id,container=$("#editorial-case-history")){
 try{const page=await getJSON(`/v1/publications/${encodeURIComponent(id)}/cases?limit=100`,{headers:authHeaders()});renderList(container,page.items||[],c=>moderationCaseCard(c),"No submitted reports or appeals.");}
 catch(e){container.replaceChildren(emptyCard("Case history unavailable."));}
}

function parseRoute() {
  const raw=location.hash.replace(/^#/,"")||"latest";
  const [route,...rest]=raw.split("/");
  if(route==="article"&&rest[0]) {try{return {route:"article",id:decodeURIComponent(rest[0])};}catch{return {route:"article",id:"invalid-article"};}}
  const allowed=["latest","news","originals","topics","search","editorial","moderation","news-admin"];
  return {route:allowed.includes(route)?route:"latest",id:""};
}
function newsAdminHeaders(extra={}) { return authHeaders(extra); }
let editingNewsSource = "";

async function loadNewsAdmin() {
  const status = $("#news-admin-status"), list = $("#news-admin-list");
  list.replaceChildren();
  if (!canAdmin()) { status.textContent="Connect a verified moderator session to manage sources."; return; }
  const epoch=state.sessionEpoch;
  try {
    const response = await getJSON("/v1/admin/news/sources",{headers:newsAdminHeaders()});
    let healthUnavailable=false;
    const healthResponse = await getJSON("/v1/admin/news/health",{headers:newsAdminHeaders()}).catch(()=>{healthUnavailable=true;return {health:[]};});
    if(epoch!==state.sessionEpoch||!canAdmin())return;
    const healthByID=new Map((Array.isArray(healthResponse.health)?healthResponse.health:[]).map((h)=>[h.source_id,h]));
    const sources = Array.isArray(response.sources) ? response.sources : [];
    status.textContent = `${sources.length} configured publisher sources. Disabled sources are not fetched.${healthUnavailable?" Feed health is temporarily unavailable.":""}`;
    for (const source of sources) {
      const item = document.createElement("article");
      item.className="news-admin-source";
      item.append(textElement("strong","",source.name),textElement("p","",`${source.id} · ${source.category} · ${source.enabled ? "Enabled" : "Disabled"} · every ${source.poll_interval_minutes} min`));
      const health=healthByID.get(source.id);
      if (health) item.append(textElement("p","",`Last success: ${health.last_success || "Never"} · failures: ${health.consecutive_failures || 0} · ${health.last_error || "No reported error"}`));
      const button=document.createElement("button");button.type="button";button.textContent="Edit source";
      button.addEventListener("click",()=>{
        editingNewsSource=source.id;
        $("#news-admin-id").value=source.id;
        $("#news-admin-id").readOnly=true;
        $("#news-admin-name").value=source.name;
        $("#news-admin-feed").value=source.feed_url;
        $("#news-admin-home").value=source.home_url;
        $("#news-admin-category").value=source.category;
        $("#news-admin-interval").value=source.poll_interval_minutes;
        $("#news-admin-attribution").value=source.attribution;
        $("#news-admin-enabled").checked=Boolean(source.enabled);
        $("#news-admin-form").scrollIntoView({block:"nearest"});
      });
      item.append(button);list.append(item);
    }
  } catch (error) { if(epoch===state.sessionEpoch)status.textContent=`Source management unavailable: ${error.message}`; }
}

function resetNewsAdmin() {
  editingNewsSource="";
  $("#news-admin-form").reset();
  $("#news-admin-id").readOnly=false;
}
$("#news-admin-refresh").addEventListener("click",loadNewsAdmin);
$("#news-admin-new").addEventListener("click",resetNewsAdmin);
$("#news-admin-form").addEventListener("submit",async(e)=>{
  e.preventDefault();
  const status=$("#news-admin-status");
  if (!canAdmin()) {status.textContent="Verified moderator session required.";return;}
  const id=$("#news-admin-id").value.trim();
  const source={
    id,name:$("#news-admin-name").value.trim(),feed_url:$("#news-admin-feed").value.trim(),
    home_url:$("#news-admin-home").value.trim(),enabled:editingNewsSource ? $("#news-admin-enabled").checked : false,
    category:$("#news-admin-category").value,language:"en",
    poll_interval_minutes:Number($("#news-admin-interval").value),
    allow_excerpt:false,allow_image:false,attribution:$("#news-admin-attribution").value.trim()
  };
  try {
    await getJSON("/v1/admin/news/sources",{method:editingNewsSource?"PUT":"POST",
      headers:newsAdminHeaders({"Content-Type":"application/json"}),body:JSON.stringify({source})});
    status.textContent=`Source ${id} saved. ${source.enabled?"Enabled":"Disabled"}.`;
    resetNewsAdmin();await loadNewsAdmin();await loadSourcesAndTopics();
  } catch (error) {status.textContent=`Source save rejected: ${error.message}`;}
});

function showRoute(route,id="") {
  state.routeEpoch++;state.route=route; state.routeID=id;
  $("#filter-bar").hidden=!["latest","news","search"].includes(route);
  $$(".view").forEach((view)=>{view.hidden=view.dataset.view!==route;});
  $$("[data-route]").forEach((link)=>{if(link.dataset.route===route)link.setAttribute("aria-current","page");else link.removeAttribute("aria-current");});
  if(route==="latest") loadLatest();
  if(route==="news") loadNews();
  if(route==="originals") loadOriginals();
  if(route==="article") loadArticle(id);
  if(route==="topics") renderTopics();
  if(route==="search") $("#search-query").focus();
  if(route==="editorial") {state.editorialCursor="";loadEditorial();}
  if(route==="moderation") {state.editorialCursor="";loadEditorial({moderation:true});}
  if(route==="news-admin") loadNewsAdmin();
}
function refreshRoute(){if(location.hash==="#main-content")return;const parsed=parseRoute();showRoute(parsed.route,parsed.id);}
function canAdmin(){return state.sessionCapabilities.includes("reefer.moderator");}
function updateSessionControls(){
 const writer=state.sessionCapabilities.some(x=>["reefer.author","reefer.publisher"].includes(x));
 for(const form of ["#draft-form","#edit-form"])for(const input of $(form).querySelectorAll("input,textarea,select,button"))input.disabled=!writer;
 for(const input of $("#news-admin-form").querySelectorAll("input,textarea,select,button"))input.disabled=!canAdmin();
}
$(".skip-link").addEventListener("click",e=>{e.preventDefault();$("#main-content").focus();$("#main-content").scrollIntoView({block:"start"});});
async function loadServiceHealth(){
 const el=$("#service-health");
 try{const data=await getJSON("/healthz");el.textContent=data.status==="degraded"?"Service degraded — some background integrations may be delayed.":data.status==="ready"?"Service available.":data.status==="alive"?"Service running.":"Service status unavailable.";}catch{el.textContent="Service temporarily unavailable. Retry or refresh when connectivity returns.";}
}

$("#session-connect").addEventListener("click", connectWalletSession);
$("#session-disconnect").addEventListener("click", ()=>void disconnectWalletSession());
if (window.ethereum && typeof window.ethereum.on === "function") {
  for (const event of ["accountsChanged","chainChanged","disconnect"]) {
    window.ethereum.on(event,()=>void disconnectWalletSession("Wallet changed. Reconnect to continue."));
  }
}
$$("[data-news-section]").forEach((button)=>button.addEventListener("click",()=>{state.topic=button.dataset.newsSection;state.newsCursor="";const filter=$("#topic-filter");filter.value=state.topic; if(filter.value!==state.topic) filter.value=""; $$("[data-news-section]").forEach((b)=>b.setAttribute("aria-pressed",String(b===button)));location.hash="news";refreshRoute();}));
$("#source-filter").addEventListener("change",(e)=>{state.source=e.target.value;state.newsCursor="";refreshRoute();});
$("#topic-filter").addEventListener("change",(e)=>{state.topic=e.target.value;state.newsCursor="";refreshRoute();});
$("#clear-filters").addEventListener("click",()=>{state.source="";state.topic="";$("#source-filter").value="";$("#topic-filter").value="";state.newsCursor="";refreshRoute();});
$("#news-more").addEventListener("click",()=>loadNews({append:true}));
$("#originals-more").addEventListener("click",()=>loadOriginals({append:true}));
$("#editorial-more").addEventListener("click",()=>loadEditorial({append:true}));
$("#editorial-refresh").addEventListener("click",()=>{state.editorialCursor="";loadEditorial();});
$("#moderation-cases-more").addEventListener("click",()=>loadModerationCases(true));
$("#moderation-refresh").addEventListener("click",()=>{state.editorialCursor="";loadEditorial({moderation:true});});
$("#edit-clear").addEventListener("click",clearEdit);
$$("[data-refresh]").forEach((node)=>node.addEventListener("click",()=>{
  if(node.dataset.refresh==="latest")loadLatest();
  if(node.dataset.refresh==="news"){state.newsCursor="";loadNews();}
  if(node.dataset.refresh==="originals"){state.originalsCursor="";loadOriginals();}
}));
$("#search-form").addEventListener("submit",(e)=>{e.preventDefault();runSearch($("#search-query").value);});

$("#draft-form").addEventListener("submit",async(e)=>{
  e.preventDefault();
  if(!state.sessionSubject){setStatus("Connect a verified Wallet session first.",true);return;}
  try {
    const result=await getJSON("/v1/publications",{
      method:"POST",headers:authHeaders({"Content-Type":"application/json"}),
      body:JSON.stringify({
        idempotency_key:crypto.randomUUID(),title:$("#draft-title").value,summary:$("#draft-summary").value,
        body:$("#draft-body").value,visibility:$("#visibility").value
      })
    });
    $("#draft-status").textContent=JSON.stringify(result,null,2);
    e.target.reset(); state.editorialCursor=""; loadEditorial();
  } catch(error){$("#draft-status").textContent=`Draft creation failed: ${error.message}`;}
});
$("#edit-form").addEventListener("submit",async(e)=>{
  e.preventDefault();
  const id=$("#edit-id").value;
  if(!state.sessionSubject||!id){setStatus("Connect a verified Wallet session and select a publication to edit.",true);return;}
  try {
    await getJSON(`/v1/publications/${encodeURIComponent(id)}`,{
      method:"PUT",headers:authHeaders({"Content-Type":"application/json"}),
      body:JSON.stringify({expected_revision:Number($("#edit-id").dataset.revision),title:$("#edit-title").value,summary:$("#edit-summary").value,body:$("#edit-body").value,visibility:$("#edit-visibility").value})
    });
    setStatus("Revision saved."); clearEdit(); state.editorialCursor=""; loadEditorial();
  } catch(error){setStatus(error.message==="CONFLICT"?"Revision conflict. Your unsaved text is retained; reload the publication before retrying.":`Revision failed: ${error.message}`,true);}
});

async function refreshWalletSession() {
  const token = state.sessionToken;
  const ticket = state.sessionEpoch;
  if (!token) return;
  try {
    const claims = await gatewayJSON("status","GET",undefined,token);
    if (ticket !== state.sessionEpoch) return;
    if (!claims.IdentityActive || claims.Revoked || claims.Subject !== state.sessionSubject ||
        claims.Audience !== reeferAudience || !(Date.parse(claims.ExpiresAt) > Date.now())) {
      throw new Error("Session invalid");
    }
  } catch {
    if (ticket === state.sessionEpoch) await disconnectWalletSession("Wallet session no longer verified.");
  }
}
document.addEventListener("visibilitychange",()=>{if(document.visibilityState==="visible")void refreshWalletSession();});
window.addEventListener("hashchange",refreshRoute);
document.addEventListener("DOMContentLoaded",()=>{updateSessionControls();refreshRoute();void loadSourcesAndTopics();void loadServiceHealth();});
$("#health-refresh").addEventListener("click",loadServiceHealth);
window.addEventListener("online",()=>{void loadServiceHealth();refreshRoute();});
window.addEventListener("offline",()=>{$("#service-health").textContent="You are offline. Reconnect to refresh coverage.";});
