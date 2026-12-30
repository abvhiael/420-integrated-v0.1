import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {pathToFileURL} from 'node:url';
import {buildRestrictedFortyFives} from './build-internal.mjs';
import * as E from '../engine.mjs';
const out=resolve(process.env.FF07_CANDIDATE),evidence=resolve(process.env.FF07_EVIDENCE);
await mkdir(evidence,{recursive:true});
const manifest=await buildRestrictedFortyFives(out);
assert.equal(manifest.assets,453);assert.equal(manifest.publicActivation,false);
const {chromium,firefox,webkit}=await import(pathToFileURL(resolve(process.env.FF07_PLAYWRIGHT,'node_modules/playwright/index.mjs')).href);
const mime={'.html':'text/html','.mjs':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{try{const u=new URL(req.url,'http://localhost');if(u.pathname==='/favicon.ico'){res.writeHead(204);res.end();return;}const p=resolve(out,'.'+decodeURIComponent(u.pathname)+(u.pathname.endsWith('/')?'index.html':''));if(!p.startsWith(out+sep)){res.writeHead(403);res.end();return;}const data=await readFile(p);if(res.destroyed)return;res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(data);}catch{if(res.destroyed)return;if(!res.headersSent)res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const url='http://127.0.0.1:'+server.address().port+'/games/45s/play/',key='bonggoggles:45s:match:v1';
let seed;for(let i=0;i<1000;i++){let s=E.createGame({seed:i,seats:2});s=E.dispatch(s,E.legalActions(s)[0]);if(s.phase==='rob'&&s.active===0){seed=i;break;}}assert.notEqual(seed,undefined);
const results=[];
async function run(name,engine,viewport){
 const b=await engine.launch({headless:true});try{
 const context=await b.newContext({viewport});const errors=[],failed=[];let page;
 await context.addInitScript(seed=>{const old=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){a[0]=seed;return a;}return old(a);};},seed);
 async function open(){page=await context.newPage();page.on('pageerror',e=>errors.push(String(e)));page.on('response',r=>{if(r.status()>=400)failed.push(r.url());});await page.clock.install();await page.goto(url);}
 await open();await page.locator('input[name=avatar]').last().waitFor();await page.locator('select[name=seats]').selectOption('2');await page.locator('input[name=avatar][value="19"]').check();await page.locator('input[name=table][value=plum]').check();await page.locator('input[name=remember]').check();await page.getByRole('button',{name:'Start game'}).click();
 const stage=()=>page.locator('#stage').getAttribute('data-stage');
 const saved=()=>page.evaluate(k=>JSON.parse(localStorage.getItem(k)),key);
 let reloads=0,closedTabs=0;
 async function recover(close=false){
  const old=await saved(),before=await stage(),cards=await page.locator('#hand button').evaluateAll(bs=>bs.map(x=>x.dataset.card));
  if(close){await page.close();await open();closedTabs++;}else{await page.reload();reloads++;}
  await page.locator('#game:visible').waitFor();
  assert.equal(await stage(),before);assert.deepEqual((await saved()).replay,old.replay);
  assert.deepEqual(await page.locator('#hand button').evaluateAll(bs=>bs.map(x=>x.dataset.card)),cards);
  assert.equal(await page.locator('#stage').getAttribute('data-table'),'plum');
 }
 assert.equal(await stage(),'dealing');await recover();await page.clock.runFor(650);
 assert.equal(await stage(),'human');assert.equal(await page.locator('#rob').isVisible(),true);await recover(true);
 await page.locator('#hand button:enabled').first().click();await page.locator('#confirm-rob').click();
 let checkedHold=false,checkedBot=false,checkedHand=false,checkedGame=false,steps=0;
 while(steps++<350){
  const s=await stage();
  if(s==='bot'){if(!checkedBot){await recover(true);checkedBot=true;}await page.clock.runFor(500);}
  else if(s==='human'){if(await page.locator('#rob').isVisible())await page.locator('#decline-rob').click();else await page.locator('#hand button:enabled').first().click();}
  else if(s==='hold'){if(!checkedHold){await recover();assert.equal(await page.locator('#trick .played').count(),2);checkedHold=true;}await page.clock.runFor(1000);}
  else if(s==='dealing')await page.clock.runFor(650);
  else if(s==='hand-summary'){if(!checkedHand){await recover();checkedHand=true;}await page.locator('#summary-action').click();}
  else if(s==='game-summary'){await recover(true);checkedGame=true;await page.locator('#summary-action').click();await recover();break;}
  else assert.fail(s);
 }
 assert.ok(checkedHold&&checkedBot&&checkedHand&&checkedGame);
 await page.screenshot({path:resolve(evidence,name+'-recovered.png'),animations:'disabled'});
 const final=await saved();assert.equal(final.stage,'finished');
 await page.evaluate(k=>localStorage.setItem(k,'{invalid'),key);await page.reload();await page.locator('#setup-error').waitFor();
 assert.match(await page.locator('#setup-error').textContent(),/could not be recovered/);assert.equal(await page.evaluate(k=>localStorage.getItem(k),key),'{invalid');
 await page.getByRole('button',{name:'Discard invalid save'}).click();assert.equal(await page.evaluate(k=>localStorage.getItem(k),key),null);
 assert.equal(await page.locator('input[name=avatar][value="19"]').isChecked(),true);
 assert.deepEqual(errors,[]);assert.deepEqual(failed,[]);results.push({name,reloads,closedTabs,checkedHold,checkedBot,checkedHand,checkedGame,corruptRetained:true,settingsRetained:true,errors,failed});
 }finally{await b.close();}
}
try{await run('chromium-desktop',chromium,{width:1440,height:900});await run('chromium-mobile',chromium,{width:390,height:844});await run('firefox',firefox,{width:1280,height:800});await run('webkit',webkit,{width:1280,height:800});console.log(JSON.stringify({assets:manifest.assets,publishedFiles:manifest.files.length,publicActivation:false,results}));}finally{await new Promise(r=>server.close(r));}
