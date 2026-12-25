import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {newFixtureMatch,fixtureDeck,legalCards} from '../core/five-hundred-engine.js';
const root=resolve(import.meta.dirname,'..'),dist=resolve(process.env.FH03_DIST||resolve(root,'dist')),out=resolve(process.env.FH03_EVIDENCE||resolve(root,'../../qualification/fh03/browser'));
await mkdir(out,{recursive:true});
const vectors=JSON.parse(await readFile(resolve(root,'../../packages/fivehundred/testdata/fh02-vectors.json'),'utf8')).cases;
const pick=id=>vectors.find(x=>x.id===id);
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon'};
const csp="default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'";
const fixtureHTML='<!doctype html><html lang="en-CA"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/core/five-hundred-table.css"></head><body><main id="fh-app"></main><script type="module" src="/__fh03-fixture.js"></script></body></html>';
const fixtureJS='import {mountFiveHundred} from "/core/five-hundred-table.js";import {newFixtureMatch,fixtureDeck} from "/core/five-hundred-engine.js";const id=new URL(location.href).searchParams.get("case");const v='+JSON.stringify(vectors)+' .find(x=>x.id===id);if(!v)throw Error("unknown fixture");const factory=()=>newFixtureMatch(v.seed,v.dealer,v.deck??fixtureDeck(v.seed));mountFiveHundred(document.querySelector("#fh-app"),{match:factory(),createMatch:factory});';
const server=createServer(async(req,res)=>{try{const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);let data;if(path==='/__fh03-fixture.html')data=fixtureHTML;else if(path==='/__fh03-fixture.js')data=fixtureJS;else{const p=resolve(dist,'.'+path);if(!p.startsWith(dist+sep))throw Error('path');data=await readFile(p);}res.writeHead(200,{'Content-Type':mime[extname(path)]||'application/octet-stream','Content-Security-Policy':csp,'Cache-Control':'no-store'});res.end(data);}catch{res.statusCode=404;res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port,results=[];
let browser;
const action=(p,a)=>p.locator('[data-action="'+a+'"]');
const click=(p,a)=>action(p,a).click();
const phase=(p,s)=>p.locator('.fh-shell[data-phase="'+s+'"]').waitFor();
async function open(width,height,id){const p=await browser.newPage({viewport:{width,height},hasTouch:width<=600,reducedMotion:'reduce'}),errors=[];p.on('pageerror',e=>errors.push(e.message));p.on('response',r=>{if(r.status()>=400)errors.push('HTTP '+r.status()+' '+r.url());});p.on('console',m=>{if(m.type()==='error')errors.push(m.text());});await p.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():(errors.push('external '+r.request().url()),r.abort()));await p.addInitScript(()=>{const timings=[];let start=null;const monitor=new MutationObserver(()=>{const marker=document.querySelector('[data-hold]');if(marker&&start===null){const cards=[...document.querySelectorAll('[data-played]')];const visible=cards.every(x=>{const r=x.getBoundingClientRect();return r.width>0&&r.height>0&&getComputedStyle(x).visibility==='visible';});start={at:performance.now(),cards:cards.length,visible};}else if(!marker&&start!==null){timings.push({...start,end:performance.now(),duration:performance.now()-start.at});start=null;}});monitor.observe(document,{childList:true,subtree:true});window.__fh03Timings=timings;});await p.goto(origin+(id?'/__fh03-fixture.html?case='+id:'/core/five-hundred-table.html'));await phase(p,'bidding');return {p,errors};}
async function layout(p,width){assert.equal(await p.locator('[data-seat]').count(),4);assert.equal(await p.locator('[data-trick-seat]').count(),4);assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'horizontal overflow');for(const e of await p.locator('.fh-header,.fh-board,.fh-side,.fh-bottom,.fh-player,.fh-card').all()){const box=await e.boundingBox();assert.ok(box&&box.x>=-1&&box.x+box.width<=width+1,'out of bounds '+JSON.stringify(box));}assert.equal(await p.locator('img').evaluateAll(async imgs=>{await Promise.all(imgs.map(i=>i.decode()));return imgs.every(i=>i.complete&&i.naturalWidth>0);}),true);}
async function screenshot(p,name){await p.screenshot({path:resolve(out,name+'.jpg'),type:'jpeg',quality:72,fullPage:true,animations:'disabled'});}
async function options(p,width){
 await click(p,'settings');await p.locator('#fh-language').selectOption('fr');await p.locator('#fh-table').selectOption('green');await p.locator('#fh-back').selectOption('alternate');await p.locator('#fh-motion').selectOption('off');await p.locator('#fh-name-0').fill('<Alice>');await p.locator('input[name="avatar-0"][value="6"]').check({force:true});await p.locator('#fh-settings button[type=submit]').click();assert.equal(await p.locator('html').getAttribute('lang'),'fr-CA');assert.ok(await p.locator('.fh-felt-green').count());assert.ok(await p.locator('.fh-no-motion').count());assert.match(await p.locator('[data-seat="0"]').textContent(),/<Alice>/);assert.ok((await p.locator('[data-seat="0"] .fh-avatar').getAttribute('src')).endsWith('avatar-07.png'));assert.ok((await p.locator('[data-seat="0"] .fh-back').getAttribute('src')).endsWith('card-back-alternate.png'));
 await click(p,'rules');assert.equal(await p.locator('dialog[open] .fh-score-table tbody tr').count(),6);assert.match(await p.locator('dialog').textContent(),/Nullo/);assert.equal(await p.locator('dialog .fh-score-table tbody tr').last().locator('td').textContent(),'500');await p.emulateMedia({media:'print'});assert.equal(await p.locator('.fh-main').isVisible(),false);assert.equal(await p.locator('dialog').isVisible(),true);await p.emulateMedia({media:'screen'});await screenshot(p,width+'-rules-fr');await p.keyboard.press('Escape');assert.equal(await p.locator('dialog[open]').count(),0);
 await click(p,'settings');await p.locator('#fh-language').selectOption('en');await p.locator('#fh-table').selectOption('red');await p.locator('#fh-settings button[type=submit]').click();assert.equal(await p.locator('html').getAttribute('lang'),'en-CA');assert.ok(await p.locator('.fh-felt-red').count());await click(p,'rules');assert.match(await p.locator('dialog').textContent(),/Black joker/);await click(p,'close');await layout(p,width);
}
async function replay(p,width,v,{settings=false}={}){
 const m=newFixtureMatch(v.seed,v.dealer,v.deck??fixtureDeck(v.seed));let s=m.snapshot(),commands=0,holds=0,nominations=0,privacy=0;const durations=[];const phases=new Set(),captured=new Set();
 for(let step=0;step<6000;step++){
  await phase(p,s.phase);phases.add(s.phase);
  assert.deepEqual(await p.locator('[data-score]').allTextContents(),s.scores.map(String));
  assert.equal(await p.locator('[data-card]').count(),0,'private hand rendered before reveal');privacy++;
  if(!captured.has(s.phase)){await layout(p,width);await screenshot(p,width+'-'+v.id+'-'+s.phase);captured.add(s.phase);}
  if(s.phase==='match-complete'||s.phase==='hand-complete'&&!v.match){assert.match(await p.locator('.fh-settlement').textContent(),new RegExp('\\+'+s.lastSettlement.points));break;}
  if(s.phase==='hand-complete'){await click(p,'advance');s=m.apply({kind:'advance',version:s.version,seat:s.turn});commands++;continue;}
  await click(p,'reveal');const visible=await p.locator('[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card));assert.deepEqual(visible,s.hands[s.turn]);
  let c={version:s.version,seat:s.turn};
  if(s.phase==='bidding'){
   if(settings&&commands===0){await click(p,'sort');assert.equal(await p.locator('[data-card]').count(),10);await click(p,'arrange');const before=await p.locator('[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card));await p.locator('[data-card]').first().click();await click(p,'right');const after=await p.locator('[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card));assert.equal(after[1],before[0]);await click(p,'arrange');await click(p,'hide');assert.equal(await p.locator('[data-card]').count(),0);await click(p,'reveal');}
   c.kind='bid';c.contract=v.allPass&&s.dealNumber===1?'pass':v.auction&&s.dealNumber===1?v.auction[s.auction.length]:s.auction.length===0?v.contract:'pass';
   if(c.contract==='pass')await click(p,'pass');else{await p.locator('#fh-bid-choice').selectOption(c.contract);await click(p,'bid');}
  }else if(s.phase==='kitty-discard'||s.phase==='nullo-discard'){const n=s.phase==='kitty-discard'?6:1;c.kind='discard';c.cards=s.hands[s.turn].slice(-n);assert.equal(await action(p,'confirm').isDisabled(),true);for(const card of c.cards)await p.locator('[data-card="'+card+'"]').click();await layout(p,width);await click(p,'confirm');}
  else if(s.phase==='nullo-exchange'){c.kind='exchange';c.card=s.hands[s.turn].at(-1);await p.locator('[data-card="'+c.card+'"]').click();await click(p,'confirm');}
  else if(s.phase==='playing'){const choices=legalCards(s);const choice=choices.find(x=>x.nominate)||(v.policy==='last'?choices.at(-1):choices[0]);c.kind='play';Object.assign(c,choice);const enabled=await p.locator('[data-card]:not(:disabled)').evaluateAll(xs=>xs.map(x=>x.dataset.card));assert.deepEqual(new Set(enabled),new Set(choices.map(x=>x.card)));await p.locator('[data-card="'+choice.card+'"]').click();if(choice.nominate){assert.equal(await action(p,'confirm').isDisabled(),true);await p.locator('#fh-nomination').selectOption(choice.nominate);nominations++;}await click(p,'confirm');}
  else assert.fail('unknown phase '+s.phase);
  const before=s;s=m.apply(c);commands++;
  if(c.kind==='play'&&s.history.length>before.history.length){await p.locator('[data-hold]').waitFor();assert.equal(await p.locator('[data-played]').count(),s.inactive>=0?3:4);assert.match(await p.locator('[data-status]').textContent(),/wins the trick/);assert.equal(await p.locator('[data-action="reveal"]').count(),0);if(holds===0)await screenshot(p,width+'-'+v.id+'-completed-trick');await p.locator('[data-hold]').waitFor({state:'detached',timeout:4000});const timing=await p.evaluate(i=>window.__fh03Timings[i],holds);assert.ok(timing&&timing.visible&&timing.cards===(s.inactive>=0?3:4),'missing or invisible DOM trick timing');assert.ok(timing.duration>=1000,'completed trick DOM visibility '+timing.duration+'ms');durations.push(timing.duration);holds++;}
  if(!captured.has(s.phase))await layout(p,width);
 }
 assert.equal(s.phase,v.match?'match-complete':'hand-complete');
 if(v.expectedScores)assert.deepEqual(s.scores,v.expectedScores);
 if(v.expectSuccess!==undefined)assert.equal(s.lastSettlement.success,v.expectSuccess);
 if(s.phase==='match-complete'){await click(p,'review');assert.equal(await p.locator('[data-played]').count(),s.history.at(-1).plays.length);await click(p,'new');await phase(p,'bidding');assert.deepEqual(await p.locator('[data-score]').allTextContents(),['0','0']);}
 return {id:v.id,commands,holds,nominations,privacy,durations,phases:[...phases],scores:s.scores};
}
try{browser=await chromium.launch();for(const [w,h] of [[1440,900],[768,1024],[390,844],[320,640]]){
 const start=await open(w,h);await layout(start.p,w);assert.equal(await start.p.locator('[data-card]').count(),0);await screenshot(start.p,w+'-secure-boot');if(w!==1440)await options(start.p,w);assert.deepEqual(start.errors,[]);await start.p.close();
 const ordinary=await open(w,h,'contract-10-no-trump');const a=await replay(ordinary.p,w,pick('contract-10-no-trump'),{settings:w!==1440});assert.deepEqual(ordinary.errors,[]);await ordinary.p.close();
 const nullo=await open(w,h,'nullo-success');const b=await replay(nullo.p,w,pick('nullo-success'));assert.deepEqual(nullo.errors,[]);await nullo.p.close();
 const phases=new Set([...a.phases,...b.phases]);assert.equal(phases.size,7);results.push({width:w,height:h,ordinary:a,nullo:b,phases:[...phases],settings:w===1440?'retained from original run':true,privacy:true,artwork:true,overflow:false,errors:[]});console.log(JSON.stringify(results.at(-1)));
 }
 const extra=await open(390,844,'contract-6-spades');const a=await replay(extra.p,390,pick('contract-6-spades'));assert.deepEqual(extra.errors,[]);await extra.p.close();results.push({case:'all-pass',...a});
 const fail=await open(390,844,'nullo-failure');const b=await replay(fail.p,390,pick('nullo-failure'));assert.deepEqual(fail.errors,[]);await fail.p.close();results.push({case:'nullo-failure',...b});
 const {p,errors}=await open(390,844);assert.equal(await p.evaluate(async()=>{const x=await import('/core/five-hundred-table.js');return x.previewAllowed('bonggoggles.420integrated.org')||x.previewAllowed('example.com');}),false);assert.deepEqual(errors,[]);await p.close();
 await writeFile(resolve(out,'BROWSER.json'),JSON.stringify({browser:'Chromium',results},null,2)+'\n');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
