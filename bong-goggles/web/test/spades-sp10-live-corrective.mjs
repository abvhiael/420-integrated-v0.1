import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {resolve} from 'node:path';
import {chromium,webkit} from 'playwright';
import {SAVE_KEY,PREF_KEY} from '../core/spades-local.js';
const origin='https://bonggoggles.420integrated.org',out=resolve(import.meta.dirname,'../../../qualification/sp10-live');
const report={status:'FAIL',origin,assets:[],runtime:[],scenarios:[],errors:[],productionMultiplayer:false,network:[]};
await mkdir(out,{recursive:true});
const hash=b=>createHash('sha256').update(b).digest('hex');
const gitBlob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
const packageHashes=new Map((await readFile(resolve(out,'../sp10/original/package.sha256'),'utf8')).trim().split('\n').map(line=>{const m=/^([a-f0-9]{64})  \.\/(.+)$/.exec(line);assert.ok(m,'invalid retained package manifest entry');return [m[2],m[1]];}));
const beacon='https://static.cloudflareinsights.com/beacon.min.js/vce701823e78c4301a35b7e07294d87301792088814092';
const manifest=JSON.parse(await readFile(resolve(import.meta.dirname,'../core/spades-art.json')));
async function get(path){const r=await fetch(origin+path,{redirect:'error',cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,path);return Buffer.from(await r.arrayBuffer());}
const board='[data-sp-tabletop][data-bound=true]',dialog='[data-sp-dialog]',btn=(p,a)=>p.locator('[data-sp-action="'+a+'"]');
const state=p=>p.evaluate(async k=>{const m=await import('/core/spades-local.js');return m.restoreSpadesLocal(localStorage.getItem(k)).match.project(0);},SAVE_KEY);
const waitHuman=p=>p.waitForFunction(b=>{const e=document.querySelector(b);return e&&(e.dataset.spTurn==='0'||['hand-complete','match-complete'].includes(e.dataset.spPhase));},board,{timeout:60000});
async function fit(p){const o=await p.evaluate(()=>({page:document.documentElement.scrollWidth-innerWidth,body:document.body.scrollWidth-innerWidth,hand:[...document.querySelectorAll('[data-sp-card]')].map(e=>{const r=e.getBoundingClientRect();return {x:r.x,y:r.y,right:r.right,bottom:r.bottom,w:r.width,h:r.height};})}));assert.ok(o.page<=1&&o.body<=1,JSON.stringify(o));for(let i=0;i<o.hand.length;i++){const a=o.hand[i];assert.ok(a.x>=-1&&a.right<=await p.evaluate(()=>innerWidth)+1&&a.w>=43&&a.h>=43);for(const b of o.hand.slice(i+1))assert.ok(Math.min(a.right,b.right)-Math.max(a.x,b.x)<=1||Math.min(a.bottom,b.bottom)-Math.max(a.y,b.y)<=1,'hand overlap');}}
let browser;
try{
 const entries=Object.entries(manifest.assets);assert.equal(entries.length,166);
 for(let i=0;i<entries.length;i+=8)await Promise.all(entries.slice(i,i+8).map(async([name,pin])=>{const b=await get('/'+manifest.root+'/'+name);assert.equal(b.length,pin.bytes,name);assert.equal(gitBlob(b),pin.blob,name);report.assets.push({name,bytes:b.length,sha256:hash(b),blob:pin.blob});}));
 // JS default sort matches the manifest's bytewise ASCII filename order.
 const sorted=report.assets.slice().sort((a,b)=>a.name<b.name?-1:a.name>b.name?1:0);
 assert.equal(hash(sorted.map(a=>a.sha256+'  '+a.name+'\n').join('')),manifest.sha256ListSha256);
 const paths=['core/classics.js','core/games-ui.js','core/spades-art.json','core/spades-art.js','core/spades-tabletop.js','core/spades.css','core/spades-network.js','core/spades-social.js','core/spades-local.js','core/spades-local-ui.js','core/spades-local-entry.js','core/spades-local-sw.js','core/spades-ai.js','core/spades-ai-runtime.js','core/spades-ai-worker.js','core/spades-deck.js','core/spades-bidding.js','core/spades-trick.js','core/spades-score.js','core/spades-settlement.js','core/spades-match.js','games/spades/play/index.html','games/spades/play/sw.js',...['spades-ai-worker.js','spades-ai.js','spades-deck.js','spades-trick.js','spades-bidding.js','spades-score.js'].map(n=>'games/spades/play/ai/'+n)];
 for(const path of paths){const b=await get(path==='games/spades/play/index.html'?'/games/spades/play/':'/'+path);assert.equal(hash(b),packageHashes.get(path),path);report.runtime.push({path,sha256:hash(b)});}
 assert.equal(hash(await get('/runtime-config.json')),packageHashes.get('runtime-config.json'),'exact retained runtime configuration bytes');
 report.scenarios.push('166 exact approved PNGs, 29 exact live runtime/catalogue paths and retained runtime configuration');
 browser=await chromium.launch();
 let ctx=await browser.newContext({viewport:{width:1440,height:900}}),p=await ctx.newPage();p.on('pageerror',e=>report.errors.push(e.message));
 await p.goto(origin+'/games',{waitUntil:'domcontentloaded'});const link=p.getByRole('link',{name:'Play local Spades',exact:true});await link.waitFor({timeout:30000});const logo=p.locator('article').filter({has:link}).locator('img[src$="/spades-logo.png"]');assert.equal(await logo.count(),1);await logo.waitFor();await link.click();await p.locator(board).waitFor({timeout:30000});await p.screenshot({path:resolve(out,'catalogue.png')});await ctx.close();
 report.scenarios.push('canonical catalogue logo and actual playable local route');
 for(const [engine,level,width,height,touch] of [['chromium','easy',1440,900,false],['chromium','medium',390,844,true],['webkit','hard',390,844,true]]){
  if(engine==='webkit'){await browser.close();browser=await webkit.launch();}
  ctx=await browser.newContext({viewport:{width,height},hasTouch:touch,...(touch?{isMobile:true,deviceScaleFactor:2}:{}),reducedMotion:'reduce',serviceWorkers:'block'});
  await ctx.addInitScript(({SAVE_KEY,PREF_KEY,level})=>{if(!localStorage.getItem(SAVE_KEY))localStorage.setItem(PREF_KEY,JSON.stringify({avatar:'player-default',reduced:true,sort:'suit',manual:null,difficulty:level}));},{SAVE_KEY,PREF_KEY,level});
  const network={engine,level,analyticsBlocked:[],unexpectedBlocked:[],staticRequests:0};report.network.push(network);
  await ctx.route('**/*',async route=>{
   const r=route.request(),u=new URL(r.url());
   const path=decodeURIComponent(u.pathname).replace(/^\//,'').replace(/\/$/,'/index.html');
   if(r.url()===beacon&&r.method()==='GET'&&r.resourceType()==='script'){
    network.analyticsBlocked.push(r.url());await route.abort('blockedbyclient');return;
   }
   if(u.origin!==origin||!['GET','HEAD'].includes(r.method())||u.pathname.startsWith('/social-api/')||!packageHashes.has(path)){
    network.unexpectedBlocked.push({url:r.url(),method:r.method(),type:r.resourceType()});await route.abort('blockedbyclient');return;
   }
   network.staticRequests++;await route.continue();
  });
  await ctx.routeWebSocket('**/*',ws=>{network.unexpectedBlocked.push({url:ws.url(),type:'websocket'});ws.close();});
  p=await ctx.newPage();p.on('pageerror',e=>report.errors.push(e.message));
  await p.goto(origin+'/games/spades/play/',{waitUntil:'domcontentloaded'});await p.locator(board).waitFor({timeout:30000});await waitHuman(p);await fit(p);
  assert.match(await p.locator('[data-sp-mode]').textContent(),new RegExp(level));const initial=await state(p);assert.equal(initial.active.hand.length,13);
  const click=l=>touch?l.tap():l.click();await click(btn(p,'bid'));await p.locator(dialog).waitFor();await click(p.locator('[data-sp-bid="3"]'));await click(btn(p,'confirm-bid'));await waitHuman(p);assert.equal((await state(p)).active.bids[0],3);await fit(p);
  for(let i=0;i<13;i++){const legal=p.locator('[data-sp-card].sp-legal').first();await legal.waitFor({timeout:60000});await click(legal);await click(btn(p,'play'));await waitHuman(p);
   if(i===0){const before=await state(p);await p.reload();await p.locator(board).waitFor({timeout:30000});await waitHuman(p);assert.deepEqual(await state(p),before);await fit(p);}
  }
  const final=await state(p);assert.ok(['hand-complete','match-complete'].includes(final.phase));assert.equal(final.lastReview.tricks.length,13);assert.equal(final.completedHands,1);await p.locator(dialog).waitFor();await fit(p);
  await click(p.locator(dialog).getByRole('button',{name:'Completed tricks',exact:true}));assert.equal(await p.locator('[data-sp-review-trick]').count(),13);await p.screenshot({path:resolve(out,engine+'-'+level+'-review.png'),fullPage:true});
  await p.reload();await p.locator(board).waitFor({timeout:30000});assert.deepEqual(await state(p),final);assert.deepEqual(network.unexpectedBlocked,[],'wallet-free local route network independence: only exact blocked Cloudflare script is permissible');assert.ok(network.staticRequests>0,'static allowlist exercised');
  report.scenarios.push(engine+' '+level+' '+width+'x'+height+' complete 13-trick hand, live computer moves, exact mid-hand and settled refresh, no backend/wallet requests; external analytics blocked');await ctx.close();
 }
 ctx=await browser.newContext({viewport:{width:390,height:844},hasTouch:true,isMobile:true});p=await ctx.newPage();p.on('pageerror',e=>report.errors.push(e.message));await p.goto(origin+'/games/spades/rules');await p.getByText('Partnership Spades — canonical rules',{exact:true}).waitFor();assert.equal(await btn(p,'print').count(),1);assert.equal(await p.getByText('Tabletop preview',{exact:true}).count(),0);await p.goto(origin+'/games/spades/table');await p.getByRole('link',{name:'Play local Spades',exact:true}).waitFor();assert.equal(await p.locator(board).count(),0);
 await p.goto(origin+'/games/spades/online');await p.locator('[data-sp-online-readiness]').filter({hasText:'not available yet'}).waitFor({timeout:20000});assert.equal(await p.locator(board).count(),0);await p.screenshot({path:resolve(out,'online-gated.png')});report.scenarios.push('canonical printable rules; development preview inaccessible; authenticated production readiness fails closed');await ctx.close();
 assert.deepEqual(report.errors,[]);report.status='PASS';console.log('SP10 LIVE LOCAL PASS assets=166 runtime='+report.runtime.length+' difficulties=3 hands=3 tricks=39; authenticated production remains gated');
}finally{await browser?.close();await writeFile(resolve(out,'PUBLIC.json'),JSON.stringify(report,null,2)+'\n');}
