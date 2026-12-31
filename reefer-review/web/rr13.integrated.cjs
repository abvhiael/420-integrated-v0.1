// Exact Worker implementation, real local TLS upstream and integrated Go
// handlers; only dependency providers are the previously qualified fixtures.
const assert=require("node:assert/strict");
const fs=require("node:fs");const path=require("node:path");
(async()=>{
 const worker=(await import("data:text/javascript;base64,"+fs.readFileSync(path.join(__dirname,"worker.js")).toString("base64"))).default;
 const front="https://reefer.example",backend=process.env.RR13_URL,edge=process.env.RR13_EDGE_TOKEN;
 const env={REEFER_ROUTING_MODE:"integrated",REEFER_PUBLIC_ORIGIN:front,REEFER_API_ORIGIN:backend,REEFER_EDGE_TOKEN:edge,ASSETS:{fetch:()=>new Response("static")}};
 async function call(route,method="GET",token="",data=undefined,expected=200){
  const headers={};if(token)headers.Authorization="Bearer "+token;
  if(method!=="GET"&&method!=="HEAD")headers.Origin=front;
  if(data!==undefined)headers["Content-Type"]="application/json";
  const resp=await worker.fetch(new Request(front+route,{method,headers,body:data===undefined?undefined:JSON.stringify(data)}),env);
  const raw=await resp.text();assert.equal(resp.status,expected,method+" "+route+" "+raw.slice(0,300));
  assert.equal(resp.headers.get("cache-control"),"no-store");
  return raw?JSON.parse(raw):{};
 }
 assert.equal((await fetch(backend+"/v1/publications")).status,403);
 assert.equal((await fetch(backend+"/livez")).status,200);
 await call("/livez");await call("/readyz");await call("/healthz");
 await call("/v1/news?limit=10");await call("/v1/news/sources");await call("/v1/news/topics");
 await call("/v1/publications","GET");await call("/v1/editorial/publications","GET","",undefined,401);
 await call("/v1/admin/news/sources","GET","author",undefined,403);
 const config=await call("/v1/wallet/session/config");assert.equal(config.origin,front);
 const profile="0x"+"1".repeat(64),wallet="0x"+"1".repeat(40);
 const challenge=await call("/v1/wallet/session/begin","POST","",{wallet,profile,kind:"eoa",capability:"reefer.author",chain_id:420});
 const grant=await call("/v1/wallet/session/complete","POST","",{challenge_id:challenge.id,signature:"rr12-local-wallet-fixture"});
 const author=grant.token;
 const status=await call("/v1/wallet/session/status","GET",author);assert.equal(status.Subject,profile);
 const draft=(await call("/v1/publications","POST",author,{idempotency_key:"rr13-edge",title:"Edge lifecycle",body:"Local edge test",visibility:"PRIVATE"})).data;
 const p="/v1/publications/"+draft.id;
 await call(p,"GET","",undefined,404);await call(p,"GET",author);
 await call(p,"PUT",author,{expected_revision:1,title:"Edge revised",body:"Local revised",visibility:"PUBLIC"});
 await call(p+"/publish","POST",author,{expected_revision:2});
 await call(p,"GET");await call("/v1/ecosystem-shares/"+draft.id);
 await call("/v1/editorial/publications","GET",author);await call(p+"/revisions","GET",author);
 const report=(await call(p+"/cases","POST","other",{kind:"REPORT",reason:"Local fixture report",expected_revision:2})).data;
 await call("/v1/moderation/cases","GET","moderator");
 await call("/v1/moderation/cases/"+report.id,"POST","moderator",{decision:"REVIEWED",reason:"Fixture reviewed"});
 await call(p+"/moderate","POST","moderator",{action:"HIDE",reason:"Fixture hide"});
 await call(p,"GET","",undefined,404);
 await call(p+"/moderation","GET",author);await call(p+"/moderate","POST","moderator",{action:"RESTORE",reason:"Fixture restored"});
 const source={id:"rr13-source",name:"Fixture source",feed_url:"https://publisher.example/rss",home_url:"https://publisher.example",enabled:false,category:"canada",language:"en",poll_interval_minutes:60,allow_excerpt:false,allow_image:false,attribution:"Fixture publisher"};
 await call("/v1/admin/news/sources","POST","moderator",{source});source.name="Updated fixture source";
 await call("/v1/admin/news/sources","PUT","moderator",{source});
 const registry=await call("/v1/admin/news/sources","GET","moderator");assert.equal(registry.sources[0].name,source.name);
 await call("/v1/admin/news/health","GET","moderator");
 await call(p+"/tombstone","POST",author,{reason:"Fixture withdrawn"});
 await call("/v1/ecosystem-shares/"+draft.id,"GET","",undefined,404);
 await call("/v1/wallet/session/logout","POST",author);
 await call("/v1/wallet/session/status","GET",author,undefined,401);
 console.log("PASS RR13 actual Worker-to-integrated-runtime TLS routing: news, health, Wallet, editorial, restricted read, moderation, cases, admin, share, logout");
})().catch(e=>{console.error(e);process.exitCode=1;});
