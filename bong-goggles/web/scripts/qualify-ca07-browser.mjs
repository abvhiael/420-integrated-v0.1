import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
import {createServer} from 'node:http';
import {readFile,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {createLocal,exportLocal,SAVE_KEY,OPTIONS_KEY,transition} from '../core/canasta-local.js';
import {configs,largeCaptureMatch,mixedMeldMatch,shuffleInputs} from '../test/canasta-local-fixtures.js';
const root=resolve(import.meta.dirname,'..','dist'),src=resolve(root,'..');
const vectors=JSON.parse(await readFile(resolve(src,'../../packages/canasta/testdata/match-lifecycle-vectors.json'),'utf8')).filter(v=>v.replay);
const headers=Object.fromEntries((await readFile(resolve(root,'_headers'),'utf8')).split('\n\n')[0].split('\n').slice(1).filter(l=>l.includes(':')).map(l=>{const i=l.indexOf(':');return [l.slice(0,i).trim(),l.slice(i+1).trim()]}));
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const server=createServer(async(req,res)=>{try{const p=new URL(req.url,'http://localhost').pathname,f=resolve(root,'.'+p);if(!f.startsWith(root+sep))throw Error('path');if(p==='/favicon.ico'){res.writeHead(204);res.end();return}const data=await readFile(f);res.writeHead(200,{...headers,'Content-Type':mime[extname(f)]||'application/octet-stream'});res.end(data)}catch{res.writeHead(404);res.end()}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;const route='/core/canasta-table.html';let browser;const results=[];
const phase=p=>p.locator('#ca-game').getAttribute('data-phase');
const action=(p,k)=>p.locator('#ca-controls button[data-action="'+k+'"]');
const snap=p=>p.evaluate(k=>JSON.parse(localStorage.getItem(k)),SAVE_KEY);
async function settled(p,version){await p.waitForFunction(v=>{const g=document.querySelector('#ca-game');return g.dataset.busy==='false'&&Number(g.dataset.version)===v},version,{timeout:30000})}
async function reveal(p){const pass=p.locator('#ca-pass[open]');if(await pass.count()){assert.equal(await p.locator('#ca-hand [data-card]').count(),0,'unrevealed hand present');assert.equal(await p.locator('#ca-hand').getAttribute('data-active-card'),null,'private card identity absent from DOM');await p.locator('#ca-reveal').click()}}
async function importMatch(p,m){await p.locator('#ca-import-file').setInputFiles({name:'canasta-test.json',mimeType:'application/json',buffer:Buffer.from(exportLocal(m))});await p.locator('#ca-game').waitFor({state:'visible'});await settled(p,m.state.version);await reveal(p)}
async function imageCheck(p){await p.waitForFunction(()=>[...document.querySelectorAll('img')].filter(i=>i.getClientRects().length&&i.getAttribute('src')).every(i=>i.complete&&i.naturalWidth>0));assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2),'horizontal viewport overflow')}
async function open(p,options={speed:'instant',motion:'reduce'}){const errors=[],outside=[];p.on('pageerror',e=>errors.push(e.message));p.on('console',m=>{if(m.type()==='error')errors.push(m.text())});p.on('request',r=>{if(!r.url().startsWith(origin)&&!r.url().startsWith('blob:'))outside.push(r.url())});p.on('dialog',d=>d.accept());await p.addInitScript(({key,options})=>{if(!localStorage.getItem(key))localStorage.setItem(key,JSON.stringify(options));window.caTestEntropy=[];const real=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1&&window.caTestEntropy.length){a[0]=window.caTestEntropy.shift();return a}return real(a)}},{key:OPTIONS_KEY,options});await p.goto(origin+route);await p.locator('#ca-start').waitFor();return {errors,outside}}
async function finish(p,diagnostics,name,more={}){await imageCheck(p);assert.deepEqual(diagnostics.errors,[],name+' browser errors');assert.deepEqual(diagnostics.outside,[],name+' unexpected external requests');results.push({name,errors:0,externalRequests:0,...more});console.log(name+' PASS '+JSON.stringify(more));await p.close()}
async function execute(p,x){const c=x.command;await reveal(p);if(c.type==='next'){await p.evaluate(q=>{window.caTestEntropy=q},shuffleInputs(x.nextDeck));const b=action(p,'next');if(await b.isEnabled())await b.click();else await action(p,'next-local').click()}else if(c.type==='out'||c.type==='ask'){await action(p,c.type).click();await p.locator('#ca-exit-discard').selectOption(c.discard??'');await p.locator('#ca-concealed').setChecked(c.concealed===true);await p.locator('#ca-exit-submit').click()}else if(c.type==='draw')await action(p,'draw').click();else throw Error('unsupported full-match fixture action '+c.type);await settled(p,c.version+1);const a=await snap(p);assert.equal(a.state.version,c.version+1);if(x.expect.phase)assert.equal(a.state.phase,x.expect.phase);if(x.expect.scores)assert.deepEqual(a.state.scores,x.expect.scores);if(x.expect.winners)assert.deepEqual(a.state.winners,x.expect.winners);if(x.expect.handCount)assert.equal(a.state.hands[c.seat].length,x.expect.handCount);if(x.expect.dealer!==undefined)assert.equal(a.state.dealer,x.expect.dealer)}

const engine=process.env.CA07_ENGINE||'chromium',engines={chromium,firefox,webkit};
if(!engines[engine])throw Error('Unknown browser '+engine);
async function accessibleHand(p,touch=false){
 const hand=p.locator('#ca-hand'),buttons=hand.locator('[data-card]');assert.ok(await buttons.count()>1);
 const first=buttons.first(),second=buttons.nth(1),id=await second.getAttribute('data-card');
 assert.equal(await hand.locator('[tabindex="0"]').count(),1,'one hand tab stop');await first.focus();await p.keyboard.press('ArrowRight');
 assert.equal(await p.evaluate(()=>document.activeElement.dataset.card),id);await p.keyboard.press('Space');
 assert.equal(await second.getAttribute('aria-pressed'),'true');assert.equal(await p.evaluate(()=>document.activeElement.dataset.card),id,'selection redraw retains focus');
 if(touch){await second.tap();assert.equal(await second.getAttribute('aria-pressed'),'false')}else{await p.keyboard.press('Space');assert.equal(await second.getAttribute('aria-pressed'),'false')}
 assert.match(await second.getAttribute('aria-label'),/points/);assert.ok(await second.locator('.ca-card-indicator').textContent());
 await p.keyboard.press('End');assert.equal(await p.evaluate(()=>document.activeElement.dataset.card),await buttons.last().getAttribute('data-card'));
 await p.keyboard.press('Home');assert.equal(await p.evaluate(()=>document.activeElement.dataset.card),await first.getAttribute('data-card'));
 await p.locator('#ca-expand').click();assert.equal(await p.locator('#ca-expand').getAttribute('aria-expanded'),'true');assert.ok(await hand.evaluate(e=>e.classList.contains('expanded')));await p.locator('#ca-expand').click();
 const scores=p.locator('[data-tool="scores"]');await scores.click();assert.equal(await p.getByRole('dialog',{name:'Scores'}).count(),1);assert.ok(await p.locator('#ca-dialog .ca-score-scroll').count());await p.keyboard.press('Escape');await p.waitForFunction(()=>!document.querySelector('#ca-dialog').open);assert.equal(await scores.evaluate(e=>document.activeElement===e),true);
}
try{
 browser=await engines[engine].launch();
if(engine==='chromium'){
for(const [idx,v] of vectors.entries()){const viewport=[{width:1440,height:900},{width:768,height:1024},{width:390,height:844}][idx],p=await browser.newPage({viewport,reducedMotion:'reduce',hasTouch:idx>0}),d=await open(p);let m=createLocal(configs(v.players),{deck:v.deck,dealer:v.dealer});await importMatch(p,m);assert.equal(await p.locator('#ca-players .ca-player').count(),v.players);assert.equal(await p.locator('#ca-hand [data-card]').count(),m.state.hands[0].length);await imageCheck(p);await accessibleHand(p,idx>0);
for(const [j,x] of v.steps.entries()){await execute(p,x);if(j===1&&idx===0){const natural=p.locator('.ca-meld[data-kind="natural"]').first();assert.match(await natural.textContent(),/\+500/);await natural.locator('button').click();assert.ok(await natural.locator('.ca-smallcards img').count()>=7);await natural.locator('button').click()}if(j===0){await p.locator('#ca-back').click();await p.reload();await p.locator('#ca-resume:not([disabled])').click();await settled(p,1);await reveal(p);assert.equal((await snap(p)).state.version,1)}}
assert.equal(await phase(p),'match');assert.deepEqual((await snap(p)).state.scores,v.steps.at(-1).expect.scores);await p.locator('[data-tool="scores"]').click();assert.match(await p.locator('#ca-dialog-content').textContent(),/Total/);await p.locator('#ca-close').click();await p.locator('[data-tool="history"]').click();assert.match(await p.locator('#ca-dialog-content').textContent(),/Winner:/);await p.locator('#ca-close').click();const completed=(await snap(p)).id;await p.locator('#ca-rematch').click();await settled(p,0);assert.notEqual((await snap(p)).id,completed);assert.deepEqual((await snap(p)).state.scores,Array(v.players).fill(0));await reveal(p);await finish(p,d,'complete-'+v.players+'-player-match',{commands:v.steps.length,terminalScores:v.steps.at(-1).expect.scores,viewport})}

 // Large captured hand: exact canonical fixture, all cards remain available at each size.
 const f=largeCaptureMatch();for(const viewport of [{width:1440,height:900},{width:768,height:1024},{width:320,height:640},{width:740,height:390}]){
 const p=await browser.newPage({viewport,hasTouch:viewport.width<1000,reducedMotion:'reduce'}),d=await open(p);await importMatch(p,f.after);
 const hand=p.locator('#ca-hand');assert.ok(await hand.locator('[data-card]').count()>=50);assert.ok(await hand.evaluate(e=>e.scrollWidth>e.clientWidth));await accessibleHand(p,viewport.width<1000);
 assert.equal(await hand.locator('[data-card]').count(),f.after.state.hands[0].length);
 await p.locator('#ca-expand').click();assert.ok(await hand.evaluate(e=>e.scrollHeight>e.clientHeight));await p.locator('#ca-expand').click();
 const controls=p.locator('#ca-controls');await controls.scrollIntoViewIfNeeded();assert.equal(await controls.evaluate(e=>getComputedStyle(e).position),'sticky');
 assert.ok(await controls.locator('button:visible').first().evaluate(e=>e.getBoundingClientRect().height>=44));
 assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));await finish(p,d,'large-hand-'+viewport.width+'x'+viewport.height,{viewport,handCards:f.after.state.hands[0].length,keyboard:true,touch:viewport.width<1000});
 }
 // Mixed canasta expansion, forced colours and enlarged text.
 {const p=await browser.newPage({viewport:{width:390,height:844},hasTouch:true,reducedMotion:'reduce',forcedColors:'active'}),d=await open(p),f=mixedMeldMatch();await importMatch(p,f.match);
 for(const id of f.command.melds[0].cards)await p.locator('[data-card="'+id+'"]').tap();
 for(const select of await p.locator('#ca-wilds select').all())await select.selectOption('k');
 await action(p,'meld').tap();await settled(p,f.match.state.version+1);const stack=p.locator('.ca-meld[data-kind="mixed"]');assert.match(await stack.textContent(),/mixed.*300/i);
 await stack.locator('button').tap();assert.equal(await stack.locator('.ca-smallcards img').count(),7);assert.equal(await stack.locator('button').getAttribute('aria-expanded'),'true');await stack.locator('button').tap();assert.equal(await stack.locator('.ca-smallcards img').count(),0);
 assert.equal(await p.evaluate(()=>matchMedia('(forced-colors: active)').matches),true);assert.equal(await p.evaluate(()=>matchMedia('(prefers-reduced-motion: reduce)').matches),true);
 await p.evaluate(()=>document.documentElement.style.fontSize='200%');await p.locator('[data-tool="scores"]').click();assert.equal(await p.getByRole('dialog',{name:'Scores'}).count(),1);await p.locator('#ca-close').click();
 await finish(p,d,'forced-colours-text-scaling',{forcedColors:true,textScale:200,expandedCards:7});}
 }else{
 const p=await browser.newPage({viewport:{width:390,height:844},reducedMotion:'reduce'}),d=await open(p),f=largeCaptureMatch();await importMatch(p,f.after);await accessibleHand(p);
 assert.ok(await p.locator('#ca-hand [data-card]').count()>=50);assert.ok(await p.locator('#ca-hand').evaluate(e=>e.scrollWidth>e.clientWidth));await finish(p,d,engine+'-responsive-accessibility-smoke',{keyboard:true,largeHand:true,viewport:{width:390,height:844}});
 }
 if(process.env.CA07_EVIDENCE)await writeFile(resolve(process.env.CA07_EVIDENCE,'BROWSER-'+engine+'.json'),JSON.stringify(results,null,2)+'\n');
 console.log('CA07 '+engine.toUpperCase()+' RESPONSIVE ACCESSIBILITY PASS '+results.length+' scenarios');
}finally{await browser?.close();await new Promise(r=>server.close(r))}
