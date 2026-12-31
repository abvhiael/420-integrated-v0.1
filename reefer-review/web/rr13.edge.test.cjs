// Execute the actual Worker module, with controlled upstream transport only.
const {test}=require("node:test");
const assert=require("node:assert/strict");
const fs=require("node:fs");
const path=require("node:path");
const worker=import("data:text/javascript;base64,"+fs.readFileSync(path.join(__dirname,"worker.js")).toString("base64")).then(x=>x.default);
const front="https://reefer.example";
const upstream="https://api.reefer.example";
const secret="edge-fixture-token-not-for-deployment-123456789";
const env={REEFER_ROUTING_MODE:"integrated",REEFER_PUBLIC_ORIGIN:front,REEFER_API_ORIGIN:upstream,REEFER_EDGE_TOKEN:secret,ASSETS:{fetch:async()=>new Response("static asset")}};
const preview={...env,REEFER_ROUTING_MODE:"news-preview",REEFER_NEWS_ORIGIN:"https://news.reefer.example"};
function request(route,method="GET",headers={},body){return new Request(front+route,{method,headers,body});}
test("explicit route and method matrix, isolated news preview, no asset fallback",async()=>{
 const w=await worker;
 const calls=[];const original=global.fetch;
 global.fetch=async(target,opts)=>{calls.push([target.href,opts]);return Response.json({ok:true});};
 try{
  for(const p of ["/","/app.js","/styles.css"]){assert.equal(await (await w.fetch(request(p),env)).text(),"static asset");}
  for(const p of ["/v1","/v1/unknown","/v1/internal/reefer-review/mail/publish","/v1/publications/a/missing","/v1/publications/%2f","/v1/wallet/session/unknown"]){assert.equal((await w.fetch(request(p),env)).status,404,p);}
  assert.equal((await w.fetch(request("/v1/news","POST"),preview)).status,405);
  for(const p of ["/v1/publications","/v1/editorial/publications","/v1/moderation/cases","/v1/wallet/session/config","/v1/admin/news/sources","/v1/ecosystem-shares/pub_123"]){assert.equal((await w.fetch(request(p),preview)).status,503,p);}
  assert.equal((await w.fetch(request("/v1/news?limit=3","GET",{authorization:"Bearer secret",cookie:"secret","if-none-match":"test","x-reefer-edge-token":"fake"}),preview)).status,200);
  assert.equal(calls[0][0],"https://news.reefer.example/v1/news?limit=3");
  assert.equal(calls[0][1].headers.get("if-none-match"),"test");
  for(const k of ["authorization","cookie","x-reefer-edge-token"])assert.equal(calls[0][1].headers.has(k),false,k);
  for(const p of ["/v1/news","/v1/news/news_123","/v1/news/topics","/v1/news/sources","/v1/publications","/v1/publications/pub_123","/v1/ecosystem-shares/pub_123","/readyz","/livez","/healthz","/v1/wallet/session/config"]){assert.equal((await w.fetch(request(p),env)).status,200,p);}
  for(const p of ["/v1/editorial/publications","/v1/admin/news/health","/v1/admin/news/sources","/v1/publications/pub_123/revisions","/v1/publications/pub_123/moderation","/v1/publications/pub_123/cases","/v1/moderation/cases","/v1/wallet/session/status"]){assert.equal((await w.fetch(request(p),env)).status,401,p);assert.equal((await w.fetch(request(p,"GET",{authorization:"Bearer valid"}),env)).status,200,p);}
  const body=JSON.stringify({example:"fixture"}),headers={origin:front,authorization:"Bearer valid","content-type":"application/json",cookie:"never forward","x-reefer-edge-token":"fake","x-forwarded-for":"fake"};
  for(const [method,p] of [["POST","/v1/publications"],["PUT","/v1/publications/pub_123"],["POST","/v1/publications/pub_123/publish"],["POST","/v1/publications/pub_123/tombstone"],["POST","/v1/publications/pub_123/moderate"],["POST","/v1/publications/pub_123/cases"],["POST","/v1/moderation/cases/case_123"],["POST","/v1/admin/news/sources"],["PUT","/v1/admin/news/sources"],["POST","/v1/wallet/session/logout"]]){
   assert.equal((await w.fetch(request(p,method,headers,body),env)).status,200,p);
   const [,opts]=calls.at(-1);assert.equal(opts.headers.get("authorization"),"Bearer valid");assert.equal(opts.headers.get("x-reefer-edge-token"),secret);assert.equal(opts.headers.get("origin"),front);assert.equal(opts.headers.has("cookie"),false);assert.equal(opts.headers.has("x-forwarded-for"),false);assert.equal(opts.redirect,"manual");
  }
  for(const p of ["/v1/wallet/session/begin","/v1/wallet/session/complete"]){assert.equal((await w.fetch(request(p,"POST",{origin:front,"content-type":"application/json"},body),env)).status,200,p);assert.equal((await w.fetch(request(p,"POST",headers,body),env)).status,401,p);}
  const result=await w.fetch(request("/v1/news","HEAD"),env);assert.equal(result.status,200);assert.equal(await result.text(),"");assert.equal(calls.at(-1)[1].method,"GET");
 }finally{global.fetch=original;}
});
test("fails closed on origin, configuration, size, encoding and upstream responses",async()=>{
 const w=await worker,original=global.fetch;let calls=0,response=()=>Response.json({ok:true});
 global.fetch=async()=>{calls++;return response();};
 try{
  for(const e of [{...env,REEFER_ROUTING_MODE:"invalid"},{...env,REEFER_API_ORIGIN:"http://api.example"},{...env,REEFER_API_ORIGIN:front},{...env,REEFER_API_ORIGIN:upstream+"/path"},{...env,REEFER_PUBLIC_ORIGIN:"https://other.example"},{...env,REEFER_EDGE_TOKEN:"short"}])assert.equal((await w.fetch(request("/readyz"),e)).status,503);
  const headers={origin:front,authorization:"Bearer valid","content-type":"application/json"};
  for(const h of [{...headers,origin:"https://other.example"},{authorization:"Bearer valid","content-type":"application/json"},{...headers,"sec-fetch-site":"cross-site"}])assert.equal((await w.fetch(request("/v1/publications","POST",h,"{}"),env)).status,403);
  assert.equal((await w.fetch(request("/v1/publications","POST",{...headers,authorization:"Bearer one, Bearer two"},"{}"),env)).status,401);
  assert.equal((await w.fetch(request("/v1/publications","POST",{...headers,"content-type":"text/plain"},"{}"),env)).status,415);
  assert.equal((await w.fetch(request("/v1/publications","POST",{...headers,"content-encoding":"gzip"},"{}"),env)).status,415);
  assert.equal((await w.fetch(request("/v1/publications","POST",headers,"x".repeat((1<<20)+1)),env)).status,413);
  assert.equal((await w.fetch(request("/v1/admin/news/sources","PUT",headers,"x".repeat(8193)),env)).status,413);
  assert.equal(calls,0);
  response=()=>new Response(null,{status:302,headers:{location:"https://other.example"}});
  assert.equal((await w.fetch(request("/v1/news"),env)).status,502);
  response=()=>new Response("<html>error</html>",{status:200,headers:{"content-type":"text/html"}});
  assert.equal((await w.fetch(request("/v1/news"),env)).status,502);
  response=()=>new Response(null,{status:304,headers:{etag:"test"}});
  const cached=await w.fetch(request("/v1/news"),env);assert.equal(cached.status,304);assert.equal(cached.headers.get("etag"),"test");
  response=()=>Response.json({ok:true},{headers:{"set-cookie":"secret","access-control-allow-origin":"*","location":"https://other.example","etag":"private"}});
  const secure=await w.fetch(request("/v1/publications/pub_1","GET",{authorization:"Bearer valid"}),env);
  for(const k of ["set-cookie","access-control-allow-origin","location","etag"])assert.equal(secure.headers.has(k),false);
  assert.equal(secure.headers.get("cache-control"),"no-store");
  assert.equal(secure.headers.get("x-content-type-options"),"nosniff");
  response=()=>{throw Error("upstream unavailable");};
  assert.equal((await w.fetch(request("/v1/news"),env)).status,502);
 }finally{global.fetch=original;}
});
