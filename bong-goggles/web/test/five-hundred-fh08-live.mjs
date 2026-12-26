import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
const origin='https://bonggoggles.420integrated.org',out=resolve(import.meta.dirname,'../../../qualification/fh08-live'),dist=resolve(import.meta.dirname,'../dist');
await mkdir(out,{recursive:true});const report={status:'FAIL',assets:[],runtime:[],scenarios:[],errors:[],productionMultiplayer:false};
const sha=b=>createHash('sha256').update(b).digest('hex'),blob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
async function get(path){const r=await fetch(origin+path,{redirect:'error',cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,path);return Buffer.from(await r.arrayBuffer());}
const manifest=JSON.parse(await readFile(resolve(dist,'core/five-hundred-art.json')));
const act=(p,a)=>p.locator('[data-action="'+a+'"]'),shell=p=>p.locator('.fh-shell');
let browser;
async function play(width,height){
 const ctx=await browser.newContext({viewport:{width,height},hasTouch:width<600,reducedMotion:'reduce',serviceWorkers:'block'}),p=await ctx.newPage(),unexpected=[],errors=[];
 p.on('pageerror',e=>errors.push(e.message));p.on('response',r=>{if(r.status()>=400)errors.push('HTTP '+r.status()+' '+r.url());});
 await p.route('**/*',r=>{const u=new URL(r.request().url());if(u.origin===origin&&!u.pathname.startsWith('/social-api/'))return r.continue();if(u.hostname==='static.cloudflareinsights.com'&&u.pathname.startsWith('/beacon.min.js'))return r.abort();unexpected.push(u.origin+u.pathname);return r.abort();});
 await p.goto(origin+'/core/five-hundred-table.html',{waitUntil:'domcontentloaded'});await shell(p).waitFor();assert.equal(await shell(p).getAttribute('data-mode'),'single');
 await act(p,'rules').click();await p.locator('dialog[open]').waitFor();assert.equal(await act(p,'print').count(),1);await act(p,'close').click();
 await p.screenshot({path:resolve(out,width+'-initial.jpg'),type:'jpeg',quality:70,fullPage:true});
 let human=0;const phases=new Set();for(let i=0;i<100;i++){
  await p.waitForFunction(()=>{const e=document.querySelector('.fh-shell');return e&&!document.querySelector('[data-hold]')&&(e.dataset.turn==='0'||['hand-complete','match-complete'].includes(e.dataset.phase));},null,{timeout:30000});
  const phase=await shell(p).getAttribute('data-phase');phases.add(phase);if(['hand-complete','match-complete'].includes(phase))break;
  assert.equal(await p.locator('[data-card]').count(),0);await act(p,'reveal').click();assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
  if(phase==='bidding'){const option=p.locator('#fh-bid-choice option:not([disabled])[value="6-spades"]');if(await option.count()){await p.locator('#fh-bid-choice').selectOption('6-spades');await act(p,'bid').click();}else await act(p,'pass').click();}
  else if(['kitty-discard','nullo-exchange','nullo-discard'].includes(phase)){const count=phase==='kitty-discard'?6:1;const cards=await p.locator('[data-card]:enabled').evaluateAll(x=>x.slice(0,6).map(b=>b.dataset.card));assert.ok(cards.length>=count);for(const c of cards.slice(0,count))await p.locator('[data-card="'+c+'"]').click();await act(p,'confirm').click();}
  else if(phase==='playing'){await p.locator('[data-card].fh-legal:enabled').first().click();const nom=p.locator('#fh-nomination');if(await nom.count()){const val=await nom.locator('option[value]:not([value=""])').first().getAttribute('value');await nom.selectOption(val);}await act(p,'confirm').click();}
  else throw Error('unexpected phase '+phase);human++;
 }
 assert.ok(['hand-complete','match-complete'].includes(await shell(p).getAttribute('data-phase')),'live hand completed');assert.ok(human>0);assert.deepEqual(errors,[]);assert.deepEqual(unexpected,[]);
 const version=Number(await shell(p).getAttribute('data-version'));assert.ok(version>0);await p.screenshot({path:resolve(out,width+'-settled.jpg'),type:'jpeg',quality:70,fullPage:true});report.scenarios.push({width,height,humanCommands:human,version,phases:[...phases],walletFree:true,backendRequests:0,errors});await ctx.close();
}
try{
 const entries=Object.entries(manifest.assets).filter(([,v])=>v.runtime);assert.equal(entries.length,127);
 for(let i=0;i<entries.length;i+=8)await Promise.all(entries.slice(i,i+8).map(async([name,pin])=>{const b=await get('/'+manifest.root+'/'+name);assert.equal(b.length,pin.bytes,name);assert.equal(blob(b),pin.blob,name);assert.equal(sha(b),sha(await readFile(resolve(dist,manifest.root,name))),name);report.assets.push({name,bytes:b.length,sha256:sha(b),blob:pin.blob});}));
 for(const path of ['core/classics.js','core/games-ui.js','core/five-hundred-art.js','core/five-hundred-art.json','core/five-hundred-rules.json','core/five-hundred-engine.js','core/five-hundred-ai.js','core/five-hundred-table.js','core/five-hundred-entry.js','core/five-hundred-table.html','core/five-hundred-table.css','core/five-hundred-online.js','core/five-hundred-online.html','core/five-hundred-online.css','core/five-hundred-social.js','runtime-config.json']){const b=await get('/'+path);assert.equal(sha(b),sha(await readFile(resolve(dist,path))),path);report.runtime.push({path,sha256:sha(b)});}
 browser=await chromium.launch();const p=await browser.newPage({viewport:{width:1440,height:900}});p.on('pageerror',e=>report.errors.push(e.message));await p.goto(origin+'/games',{waitUntil:'domcontentloaded'});const link=p.getByRole('link',{name:'Play local 500 (no account or wallet)',exact:true});await link.waitFor({timeout:30000});assert.equal(await p.locator('article').filter({has:link}).locator('img[src$="/500-logo.png"]').count(),1);await link.click();await shell(p).waitFor();await p.screenshot({path:resolve(out,'catalogue.jpg'),type:'jpeg',quality:70,fullPage:true});await p.goto(origin+'/core/five-hundred-online.html');await p.getByText('Online 500 is not available yet. Local play is available.',{exact:true}).waitFor({timeout:20000});assert.equal(await shell(p).count(),0);await p.screenshot({path:resolve(out,'online-gated.jpg'),type:'jpeg',quality:70,fullPage:true});await p.close();report.catalogue=true;report.onlineFailClosed=true;
 await Promise.all([play(1440,900),play(390,844)]);assert.deepEqual(report.errors,[]);report.status='PASS';console.log('FH08 LIVE LOCAL PASS assets='+report.assets.length+' runtime='+report.runtime.length+' hands='+report.scenarios.length+' onlineFailClosed=true');
}finally{await browser?.close();await writeFile(resolve(out,'PUBLIC.json'),JSON.stringify(report,null,2)+'\n');}
