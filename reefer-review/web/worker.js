// Public news preview is deliberately independent of the integrated backend.
// Every API route is explicitly classified; unrecognized API routes cannot
// fall through to assets. Only reviewed configured origins receive requests.
const security = {
  "Cache-Control": "no-store",
  "X-Content-Type-Options": "nosniff",
  "X-Frame-Options": "DENY",
  "Referrer-Policy": "no-referrer",
  "Permissions-Policy": "camera=(), microphone=(), geolocation=()",
  "Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'; base-uri 'none'",
  "Cross-Origin-Resource-Policy": "same-origin",
};
const id = "[A-Za-z0-9_-]{1,160}";
const publication = new RegExp("^/v1/publications/"+id+"(?:/(publish|moderate|tombstone|revisions|moderation|cases))?$");
const newsItem = new RegExp("^/v1/news/"+id+"$");
const share = new RegExp("^/v1/ecosystem-shares/"+id+"$");
const decision = new RegExp("^/v1/moderation/cases/"+id+"$");
function classify(path) {
  if (path === "/v1/news" || path === "/v1/news/sources" || path === "/v1/news/topics" || newsItem.test(path))
    return {methods:["GET","HEAD"],public:true,news:true};
  if (["/livez","/readyz","/healthz"].includes(path)) return {methods:["GET","HEAD"],public:true,health:true};
  if (path === "/v1/publications") return {methods:["GET","HEAD","POST"],anonymous:["GET","HEAD"],writeLimit:1<<20};
  if (path === "/v1/editorial/publications" || path === "/v1/moderation/cases")
    return {methods:["GET"]};
  const match=publication.exec(path);
  if (match) {
    if (!match[1]) return {methods:["GET","HEAD","PUT"],anonymous:["GET","HEAD"],writeLimit:1<<20};
    if (["revisions","moderation"].includes(match[1])) return {methods:["GET"]};
    if (match[1]==="cases") return {methods:["GET","POST"],writeLimit:64<<10};
    return {methods:["POST"],writeLimit:64<<10,optionalBody:["publish","tombstone"].includes(match[1])};
  }
  if (share.test(path)) return {methods:["GET","HEAD"],public:true};
  if (decision.test(path)) return {methods:["POST"],writeLimit:64<<10};
  if (path==="/v1/admin/news/sources") return {methods:["GET","POST","PUT"],writeLimit:64<<10};
  if (path==="/v1/admin/news/health") return {methods:["GET"]};
  if (path==="/v1/wallet/session/config") return {methods:["GET"],public:true};
  if (path==="/v1/wallet/session/begin"||path==="/v1/wallet/session/complete")
    return {methods:["POST"],anonymous:["POST"],writeLimit:16<<10,walletProof:true};
  if (path==="/v1/wallet/session/status") return {methods:["GET"]};
  if (path==="/v1/wallet/session/logout") return {methods:["POST"],optionalBody:true,writeLimit:16<<10};
  return null;
}
function origin(raw) {
  if(typeof raw!=="string"||!raw)return null;
  try{const u=new URL(raw);return u.protocol==="https:"&&u.origin===raw&&!u.username&&!u.password?u:null;}catch{return null;}
}
function error(status,code,extra={}) {
  return new Response(JSON.stringify({error:code}),{status,headers:{...security,"Content-Type":"application/json; charset=utf-8",...extra}});
}
function safeBearer(value) {return /^Bearer [A-Za-z0-9._~+/-]{1,4096}={0,2}$/.test(value);}
function validSecret(s){return typeof s==="string"&&/^[A-Za-z0-9._~-]{32,256}$/.test(s);}
async function boundedBody(request,limit,optional) {
  const length=request.headers.get("content-length");
  if(length!==null&&(!/^\d+$/.test(length)||Number(length)>limit))return {failure:413};
  if(request.headers.has("content-encoding"))return {failure:415};
  if(!request.body)return optional?{}:{failure:400};
  if(!/^application\/json(?:\s*;\s*charset=utf-8)?$/i.test(request.headers.get("content-type")||""))return {failure:415};
  const reader=request.body.getReader(),parts=[];let n=0;
  try{for(;;){const {done,value}=await reader.read();if(done)break;n+=value.byteLength;if(n>limit){await reader.cancel();return {failure:413};}parts.push(value);}}
  catch{return {failure:400};}finally{reader.releaseLock();}
  if(!n)return optional?{}:{failure:400};
  const body=new Uint8Array(n);let offset=0;for(const part of parts){body.set(part,offset);offset+=part.byteLength;}
  return {body};
}
export default {
 async fetch(request,env) {
  const incoming=new URL(request.url),path=incoming.pathname;
  const api=path==="/v1"||path.startsWith("/v1/")||["/livez","/readyz","/healthz"].includes(path);
  if(!api)return env.ASSETS.fetch(request);
  const route=classify(path);
  if(!route)return error(404,"ROUTE_NOT_FOUND");
  if(!route.methods.includes(request.method))return error(405,"METHOD_NOT_ALLOWED",{Allow:route.methods.join(", ")});
  const mode=env.REEFER_ROUTING_MODE;
  if(mode!=="news-preview"&&mode!=="integrated")return error(503,"ROUTING_NOT_CONFIGURED");
  if(mode==="news-preview"&&!route.news&&!route.health)return error(503,"INTEGRATED_BACKEND_DISABLED");
  const upstream=origin(mode==="news-preview"?env.REEFER_NEWS_ORIGIN:env.REEFER_API_ORIGIN);
  const frontend=origin(env.REEFER_PUBLIC_ORIGIN);
  if(!upstream||upstream.origin===incoming.origin)return error(503,"UPSTREAM_NOT_CONFIGURED");
  if(mode==="integrated"&&(!frontend||incoming.origin!==frontend.origin||!validSecret(env.REEFER_EDGE_TOKEN)))return error(503,"INTEGRATED_ROUTING_NOT_CONFIGURED");
  if(incoming.protocol!=="https:")return error(403,"HTTPS_REQUIRED");
  const providedOrigin=request.headers.get("origin"),site=request.headers.get("sec-fetch-site");
  const mutation=request.method!=="GET"&&request.method!=="HEAD";
  if(mode==="integrated"&&((providedOrigin&&providedOrigin!==frontend.origin)||(site&&site!=="same-origin"&&site!=="none")||(mutation&&providedOrigin!==frontend.origin)))
    return error(403,"ORIGIN_DENIED");
  const headers=new Headers({Accept:"application/json"});
  if(mode==="integrated"&&!route.public) {
    const token=request.headers.get("authorization");
    if(token&&(!safeBearer(token)||route.walletProof))return error(401,"INVALID_SESSION");
    if(!token&&!route.anonymous?.includes(request.method))return error(401,"SESSION_REQUIRED");
    if(token)headers.set("Authorization",token);
  }
  if(mode==="integrated"){
    headers.set("X-Reefer-Edge-Token",env.REEFER_EDGE_TOKEN);
    if(providedOrigin)headers.set("Origin",providedOrigin);
    if(site)headers.set("Sec-Fetch-Site",site);
  }
  let body;
  if(mutation){
    const result=await boundedBody(request,route.writeLimit||0,!!route.optionalBody);
    if(result.failure)return error(result.failure,"INVALID_REQUEST_BODY");
    body=result.body;
    if(body)headers.set("Content-Type","application/json");
  }else if(route.public){
    for(const key of ["if-none-match","if-modified-since"]){const value=request.headers.get(key);if(value)headers.set(key,value);}
  }
  if(incoming.search.length>8192)return error(414,"QUERY_TOO_LONG");
  const target=new URL(upstream.origin);target.pathname=path;target.search=incoming.search;
  // The Go read handlers accept GET only. HEAD is represented without a body.
  const method=request.method==="HEAD"?"GET":request.method;
  try{
    const response=await fetch(target,{method,headers,body,redirect:"manual",signal:AbortSignal.timeout(15000)});
    if(response.status>=300&&response.status<400&&response.status!==304)return error(502,"UPSTREAM_REDIRECT");
    const responseHeaders=new Headers(security);
    const type=response.headers.get("content-type")||"";
    if(response.status!==204&&response.status!==304&&!/^application\/json(?:\s*;|$)/i.test(type)){
      // No upstream HTML (including proxy errors) is delivered as application content.
      if(response.status>=400&&response.status<500)return error(response.status,"UPSTREAM_REQUEST_DENIED");
      return error(502,"UPSTREAM_INVALID_RESPONSE");
    }
    if(type)responseHeaders.set("Content-Type",type);
    if(route.public)for(const key of ["etag","last-modified"]){const value=response.headers.get(key);if(value)responseHeaders.set(key,value);}
    const retry=response.headers.get("retry-after");if(retry&&/^\d{1,8}$/.test(retry))responseHeaders.set("Retry-After",retry);
    return new Response(request.method==="HEAD"||[204,304].includes(response.status)?null:response.body,{status:response.status,headers:responseHeaders});
  }catch{return error(502,"UPSTREAM_UNAVAILABLE");}
 }
};
