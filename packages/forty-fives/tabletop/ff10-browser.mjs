import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {pathToFileURL} from 'node:url';
import {performance} from 'node:perf_hooks';
import {buildRestrictedFortyFives} from './build-internal.mjs';
const engine=process.env.FF10_BROWSER||'chromium',count=Number(process.env.FF10_GAME_COUNT||34);
const out=resolve(process.env.FF10_CANDIDATE),evidence=resolve(process.env.FF10_EVIDENCE);
await mkdir(evidence,{recursive:true});
const manifest=await buildRestrictedFortyFives(out);assert.equal(manifest.assets,453);assert.equal(manifest.publicActivation,false);
const pw=await import(pathToFileURL(resolve(process.env.FF10_PLAYWRIGHT,'node_modules/playwright/index.mjs')).href);
const mime={'.html':'text/html','.mjs':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{try{const u=new URL(req.url,'http://127.0.0.1'),p=resolve(out,'.'+decodeURIComponent(u.pathname)+(u.pathname.endsWith('/')?'index.html':''));if(!p.startsWith(out+sep)){res.writeHead(403);res.end();return}if(u.pathname==='/favicon.ico'){res.writeHead(204);res.end();return}const b=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(b)}catch{if(!res.headersSent)res.writeHead(404);res.end()}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const url='http://127.0.0.1:'+server.address().port+'/games/45s/play/',browser=await pw[engine].launch({headless:true}),errors=[],missing=[],results=[],latencies=[];
const key='bonggoggles:45s:match:v1';
async function pageFor(context,seed){const p=await context.newPage();p.on('pageerror',e=>errors.push(String(e)));p.on('response',r=>{if(r.status()>=400)missing.push(r.url())});await p.addInitScript(seed=>{const original=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){const n=Number(sessionStorage.getItem('ff10-seed')||seed)+1;sessionStorage.setItem('ff10-seed',String(n));a[0]=n>>>0;return a}return original(a)}},seed);await p.clock.install({time:new Date('2026-01-01T00:00:00Z')});await p.clock.pauseAt(new Date('2026-01-01T00:00:02Z'));await p.goto(url);return p}
async function size(p){assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'horizontal overflow')}
async function images(p){const bad=await p.locator('img:visible').evaluateAll(async a=>{await Promise.all(a.map(i=>i.decode().catch(()=>{})));return a.filter(i=>!i.naturalWidth).map(i=>i.src)});assert.deepEqual(bad,[])}
async function setup(p,n){await p.locator('select[name=seats]').selectOption(String(n));await p.locator('select[name=difficulty]').selectOption('easy');await p.locator('select[name=preset]').selectOption('plain-tricks');await p.locator('select[name=finish]').selectOption('immediate');await p.getByRole('button',{name:'Start game'}).click()}
async function step(p,keyboard=false,touch=false){const start=performance.now(),stage=await p.locator('#stage').getAttribute('data-stage');if(stage==='bot')await p.clock.runFor(500);else if(stage==='dealing')await p.clock.runFor(650);else if(stage==='hold')await p.clock.runFor(1000);else if(stage==='human'){const b=await p.locator('#rob').isVisible()?p.locator('#decline-rob'):p.locator('#hand button:enabled').first();if(keyboard){await b.focus();assert.ok(await b.evaluate(n=>n===document.activeElement));await p.keyboard.press('Enter')}else if(touch)await b.tap();else await b.click()}else if(stage==='hand-summary'||stage==='game-summary')await p.locator('#summary-action').click();else if(stage!=='finished')assert.fail('unknown stage '+stage);latencies.push(performance.now()-start);return stage}
async function until(p,stage,max=1500){for(let i=0;i<max;i++){if(await p.locator('#stage').getAttribute('data-stage')===stage)return;await step(p)}assert.fail('deadlock waiting for '+stage)}
const layouts=[['widescreen',1600,900,1],['laptop',1280,720,1],['portrait',390,844,2],['landscape',844,390,2],['tablet',768,1024,2],['highdpi',1440,900,3]];
try{
 for(const [name,width,height,deviceScaleFactor] of layouts){
  const touch=engine==='chromium'&&['portrait','landscape','tablet'].includes(name),ctx=await browser.newContext({viewport:{width,height},deviceScaleFactor,hasTouch:touch,reducedMotion:'reduce'});
  const p=await pageFor(ctx,100000+width+height);await size(p);await images(p);await setup(p,10);await size(p);await images(p);
  assert.equal(await p.locator('#opponents .seat').count(),9);assert.equal(await p.locator('#hand button').count(),5);
  const boxes=await p.locator('#hand button').evaluateAll(a=>a.map(b=>{const r=b.getBoundingClientRect();return [r.width,r.height]}));assert.ok(boxes.every(([w,h])=>w>=43.5&&h>=43.5),'touch target '+JSON.stringify(boxes));
  for(const id of ['rank-panel','trick-panel']){const d=p.locator('#'+id);assert.equal(await d.evaluate(n=>n.open),width>=1050);if(width<1050){const s=d.locator('summary');await s.focus();await p.keyboard.press('Enter');assert.equal(await d.evaluate(n=>n.open),true);await p.keyboard.press('Enter');assert.equal(await d.evaluate(n=>n.open),false)}}
  assert.ok(await p.locator('#score').isVisible());assert.equal(await p.locator('#hand button').first().evaluate(n=>getComputedStyle(n).animationName),'none');
  let interacted=false;for(let i=0;i<100;i++){const stage=await p.locator('#stage').getAttribute('data-stage');if(stage==='human'&&!interacted){await step(p,!touch,touch);interacted=true;continue}if(stage==='hold'&&interacted)break;await step(p)}
  assert.ok(interacted);assert.equal(await p.locator('#stage').getAttribute('data-stage'),'hold');await size(p);await images(p);assert.ok(await p.locator('#trick-content li').count()>0);
  const contrast=await p.evaluate(()=>{function lum(s){const a=s.match(/[\d.]+/g).slice(0,3).map(Number).map(x=>{x/=255;return x<=.04045?x/12.92:((x+.055)/1.055)**2.4});return .2126*a[0]+.7152*a[1]+.0722*a[2]}const s=getComputedStyle(document.querySelector('.score span')),a=lum(s.color),b=lum(s.backgroundColor);return (Math.max(a,b)+.05)/(Math.min(a,b)+.05)});assert.ok(contrast>=4.5,'score contrast');
  await p.screenshot({path:resolve(evidence,engine+'-'+name+'.png'),animations:'disabled',fullPage:true});results.push({name,width,height,deviceScaleFactor,touch,contrast,history:true,keyboard:!touch});await ctx.close()
 }
 const ctx=await browser.newContext({viewport:{width:1280,height:800},reducedMotion:'reduce'}),p=await pageFor(ctx,200000+10000*['chromium','firefox','webkit'].indexOf(engine));let cdp=null,baseline=null,final=null,reloads=0;
 if(engine==='chromium'){cdp=await ctx.newCDPSession(p);await cdp.send('Performance.enable')}
 const metrics=async()=>{await cdp.send('HeapProfiler.collectGarbage');const {metrics}=await cdp.send('Performance.getMetrics'),dom=await cdp.send('Memory.getDOMCounters');return {...Object.fromEntries(metrics.filter(x=>['JSHeapUsedSize','LayoutCount','LayoutDuration','RecalcStyleDuration','ScriptDuration'].includes(x.name)).map(x=>[x.name,x.value])),...dom}}
 await setup(p,2);
 const seeds=new Set();
 for(let g=0;g<count;g++){
  if(g%10===0){await until(p,'hold');await p.reload();await p.locator('#game:visible').waitFor();assert.equal(await p.locator('#stage').getAttribute('data-stage'),'hold');reloads++}
  await until(p,'finished');const save=await p.evaluate(k=>JSON.parse(localStorage.getItem(k)),key);assert.equal(save.stage,'finished');assert.ok(save.replay.actions.length>0);seeds.add(save.replay.config.seed);if(cdp&&g===0)baseline=await metrics();if(cdp&&g===count-1)final=await metrics();
  if(g+1<count){await p.locator('#summary-action').click();await p.locator('#stage[data-stage=dealing]').waitFor()}
  if((g+1)%10===0)console.log('FF10 browser games',engine,g+1)
 }
 assert.equal(seeds.size,count,'distinct seeded matches');if(cdp){assert.ok(final.JSHeapUsedSize<=baseline.JSHeapUsedSize+25*1024*1024,'heap growth');assert.ok(final.nodes<=baseline.nodes+1000,'DOM growth')}
 await ctx.close();assert.deepEqual(errors,[]);assert.deepEqual(missing,[]);
 latencies.sort((a,b)=>a-b);const report={engine,completeGames:count,saveReloads:reloads,assets:manifest.assets,layouts:results,heapBaseline:baseline,heapFinal:final,stepLatencyP95Ms:latencies[Math.floor(latencies.length*.95)],stepSamples:latencies.length};
 await writeFile(resolve(evidence,engine+'.json'),JSON.stringify(report,null,2)+'\n');console.log('FF10_BROWSER_PASS '+JSON.stringify(report));
}finally{await browser.close();await new Promise(r=>server.close(r))}
