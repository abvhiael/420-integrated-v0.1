import fs from "node:fs";
import path from "node:path";

const root=path.resolve(import.meta.dirname,"..");
const read=(p)=>fs.readFileSync(path.join(root,p),"utf8");
const errors=[];
const required=["index.html","styles.css","app.js","api-client.js","state.js","wallet-login.js","messenger-panel.js","messenger-crypto.js","runtime-config.json","package.json","shell.js","puffbuddies-logo.webp","puffbuddies-favicon.png"];
for(const f of required) if(!fs.existsSync(path.join(root,f))) errors.push(`missing ${f}`);

const webp=fs.readFileSync(path.join(root,"puffbuddies-logo.webp"));
if(webp.length<20||webp.toString("ascii",0,4)!=="RIFF"||webp.toString("ascii",8,12)!=="WEBP"||webp.readUInt32LE(4)+8!==webp.length)errors.push("invalid or truncated brand WebP");
const png=fs.readFileSync(path.join(root,"puffbuddies-favicon.png"));
let offset=8,ended=false;
if(png.subarray(0,8).toString("hex")!=="89504e470d0a1a0a")errors.push("invalid favicon PNG");
while(offset+12<=png.length){const size=png.readUInt32BE(offset),type=png.toString("ascii",offset+4,offset+8);offset+=size+12;if(offset>png.length)break;if(type==="IEND"){ended=size===0&&offset===png.length;break}}
if(!ended)errors.push("truncated favicon PNG");
const html=read("index.html");
for(const token of [
  'id="entry"','id="profile"','id="discovery"','id="matches"','id="notifications"',
  'id="safety"','id="settings"','id="premium"','Skip to main content',
  'role="status"','aria-live="polite"','Block','Report','Unmatch','Request deletion'
]) if(!html.includes(token)) errors.push(`web MVP surface missing: ${token}`);

for(const pattern of [
  /name=["']walletAddress["']/i,/name=["']exactAddress["']/i,/name=["']latitude["']/i,
  /name=["']longitude["']/i,/name=["']gps["']/i,/name=["']wallet_address["']/i
]){
  if(pattern.test(html)) errors.push(`forbidden public client field: ${pattern}`);
}

if(html.includes('id="session-token"')) errors.push("manual token entry prohibited");
const js=[read("app.js"),read("api-client.js"),read("state.js"),read("wallet-login.js"),read("shell.js")].join("\n");
for(const forbidden of ["localStorage","sessionStorage","indexedDB","document.cookie"]){
  if(js.includes(forbidden)) errors.push(`persistent browser authority forbidden: ${forbidden}`);
}
for(const forbidden of ["forceMatch","forceUnblock","blockOverride","adminMatch","wallet_balance","token_balance","desirability_score"]){
  if(js.includes(forbidden)) errors.push(`forbidden client authority: ${forbidden}`);
}

const cfg=JSON.parse(read("runtime-config.json"));
if(cfg.deploymentStatus!=="repository-qualified-not-deployed") errors.push("web runtime must not claim live deployment");
if(typeof cfg.apiBase!=="string" || !cfg.apiBase.startsWith("/") || cfg.apiBase.includes("://")) errors.push("same-origin API base required");
if(cfg.cacheMode!=="memory-only") errors.push("client cache must remain memory-only");
if(cfg.authorityMode!=="server-revalidated") errors.push("server-revalidated authority mode required");

const pkg=JSON.parse(read("package.json"));
for(const script of ["check","test","build","qualify"]) if(!pkg.scripts?.[script]) errors.push(`package script missing: ${script}`);

if(errors.length){console.error(errors.join("\n"));process.exit(1)}
console.log("PB-11 web static checks: PASS");
