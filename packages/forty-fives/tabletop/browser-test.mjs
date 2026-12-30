import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {pathToFileURL} from 'node:url';
import {buildRestrictedFortyFives} from './build-internal.mjs';
import * as E from '../engine.mjs';
const out=resolve(process.env.FF06_CANDIDATE),evidence=resolve(process.env.FF06_EVIDENCE);
await mkdir(evidence,{recursive:true});
const manifest=await buildRestrictedFortyFives(out);
assert.equal(manifest.assets,453);assert.equal(manifest.publicActivation,false);
const {chromium,firefox,webkit}=await import(pathToFileURL(resolve(process.env.FF06_PLAYWRIGHT,'node_modules/playwright/index.mjs')).href);
const mime={'.html':'text/html','.mjs':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{
 try{
  const url=new URL(req.url,'http://127.0.0.1'),p=resolve(out,'.'+decodeURIComponent(url.pathname)+(url.pathname.endsWith('/')?'index.html':''));
  if(!p.startsWith(out+sep)){res.writeHead(403);res.end();return;}
  const b=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(b);
 }catch{res.writeHead(404);res.end();}
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port,url=origin+'/games/45s/play/';
let seed;
for(let i=0;i<10000;i++){let s=E.createGame({seed:i,seats:2});s=E.dispatch(s,E.legalActions(s)[0]);if(s.phase==='rob'&&s.active===0){seed=i;break;}}
assert.notEqual(seed,undefined);
const results=[];
async function imageCheck(page){const bad=await page.locator('img:visible').evaluateAll(async imgs=>{await Promise.all(imgs.map(i=>i.decode().catch(()=>{})));return imgs.filter(i=>!i.complete||i.naturalWidth===0).map(i=>i.src);});assert.deepEqual(bad,[]);}
async function sizeCheck(page){assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'horizontal overflow');}
async function advance(page,n){await page.clock.runFor(n);}
async function run(name,engine,viewport,full){
 const browser=await engine.launch({headless:true});
 try{
  const page=await browser.newPage({viewport});const errors=[],failed=[];
  page.on('pageerror',e=>errors.push(String(e)));page.on('response',r=>{if(r.status()>=400)failed.push(r.url());});
  await page.addInitScript(s=>{const original=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){a[0]=s;return a;}return original(a);};},seed);
  await page.clock.install();await page.goto(url);
  await page.locator('input[name=avatar]').last().waitFor();
  assert.equal(await page.locator('input[name=avatar]').count(),20);assert.equal(await page.locator('input[name=frame]').count(),10);
  assert.equal(await page.locator('input[name=back]').count(),4);assert.equal(await page.locator('input[name=table]').count(),4);
  assert.equal(await page.locator('select[name=seats] option').count(),7);
  assert.equal(await page.locator('a:has-text("Return to Games")').getAttribute('href'),'/games');
  await page.locator('select[name=seats]').selectOption('2');await page.locator('select[name=difficulty]').selectOption('expert');
  await page.locator('input[name=avatar][value="19"]').check();await page.locator('input[name=frame][value="9"]').check();
  await page.locator('input[name=back][value=heritage-tartan]').check();await page.locator('input[name=table][value=navy]').check();
  await page.locator('input[name=remember]').check();await imageCheck(page);await sizeCheck(page);
  await page.screenshot({path:resolve(evidence,name+'-setup.png'),fullPage:true,animations:'disabled'});
  await page.getByRole('button',{name:'Start game'}).click();
  assert.equal(await page.locator('#stage').getAttribute('data-stage'),'dealing');
  await advance(page,650);
  assert.equal(await page.locator('#stage').getAttribute('data-stage'),'human');
  assert.equal(await page.locator('#rob').isVisible(),true);
  assert.equal(await page.locator('#confirm-rob').isDisabled(),true);
  await page.locator('#hand button:enabled').first().click();
  assert.equal(await page.locator('#confirm-rob').isEnabled(),true);
  const before=await page.locator('#hand button').count();await advance(page,2000);assert.equal(await page.locator('#rob').isVisible(),true);
  await page.locator('#confirm-rob').click();assert.equal(await page.locator('#hand button').count(),before);
  assert.equal(await page.locator('#stage').getAttribute('data-table'),'navy');
  assert.ok((await page.locator('#opponents img[alt="Card back"]').first().getAttribute('src')).endsWith('heritage-tartan.png'));
  await imageCheck(page);await sizeCheck(page);
  await page.getByRole('button',{name:'Rules & Rankings'}).click();assert.equal(await page.locator('#rules').isVisible(),true);assert.equal(await page.locator('#rules-content .ranking').count(),4);
  const held=await page.locator('#stage').getAttribute('data-stage');await advance(page,2500);assert.equal(await page.locator('#stage').getAttribute('data-stage'),held);
  await page.locator('#rules button').click();
  let steps=0,holds=0,hands=0,finished=false,declines=0;
  while(steps++<(full?500:40)){
   const stage=await page.locator('#stage').getAttribute('data-stage');
   if(stage==='human'){
    if(await page.locator('#rob').isVisible()){await page.locator('#decline-rob').click();declines++;}
    else await page.locator('#hand button:enabled').first().click();
   }else if(stage==='bot')await advance(page,500);
   else if(stage==='hold'){
    assert.equal(await page.locator('#trick .played').count(),2);
    assert.match(await page.locator('#announcement').textContent(),/wins? trick/);
    if(!holds)await page.screenshot({path:resolve(evidence,name+'-trick.png'),animations:'disabled'});
    holds++;await advance(page,1000);
   }else if(stage==='dealing')await advance(page,650);
   else if(stage==='hand-summary'){
    hands++;await advance(page,2000);assert.equal(await page.locator('#summary').isVisible(),true);
    await page.locator('#summary-action').click();
   }else if(stage==='game-summary'){
    await advance(page,2000);assert.equal(await page.locator('#summary').isVisible(),true);
    await page.screenshot({path:resolve(evidence,name+'-result.png'),animations:'disabled'});
    await page.locator('#summary-action').click();assert.equal(await page.locator('#stage').getAttribute('data-stage'),'finished');
    await page.locator('#history-open').click();assert.ok(await page.locator('#history-content h3').count()>0);await page.locator('#history button').click();
    await page.locator('#summary-action').click();assert.equal(await page.locator('#stage').getAttribute('data-stage'),'dealing');finished=true;break;
   }else assert.fail('unknown stage '+stage);
  }
  assert.ok(holds>0);if(full)assert.ok(finished,'full game completion');
  if(name==='chromium-desktop'){
   page.on('dialog',d=>d.accept());
   for(const n of [3,4,5,6,8,10]){
    await page.locator('#setup-return').click();await page.locator('select[name=seats]').selectOption(String(n));await page.getByRole('button',{name:'Start game'}).click();
    assert.equal(await page.locator('#opponents .seat').count(),n-1);assert.equal(await page.locator('#opponents img[alt="Card back"]').count(),5*(n-1));assert.equal(await page.locator('#hand button').count(),5);
    await imageCheck(page);await sizeCheck(page);
   }
   await page.screenshot({path:resolve(evidence,name+'-ten-seats.png'),animations:'disabled'});
  }
  await page.reload();await page.locator('input[name=avatar]').last().waitFor();assert.equal(await page.locator('input[name=avatar][value="19"]').isChecked(),true);assert.equal(await page.locator('input[name=back][value=heritage-tartan]').isChecked(),true);
  assert.deepEqual(errors,[]);assert.deepEqual(failed,[]);results.push({name,viewport,holds,hands,declines,finished,errors,failed});
 }finally{await browser.close();}
}
try{
 await run('chromium-desktop',chromium,{width:1440,height:900},true);
 await run('chromium-mobile',chromium,{width:390,height:844},true);
 await run('firefox-desktop',firefox,{width:1280,height:800},false);
 await run('webkit-desktop',webkit,{width:1280,height:800},false);
 console.log(JSON.stringify({assets:manifest.assets,publishedFiles:manifest.files.length,publicActivation:false,results}));
}finally{await new Promise(r=>server.close(r));}
