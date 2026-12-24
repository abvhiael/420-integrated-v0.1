import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),out=resolve(root,'../../qualification/sp4-current');
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.ico':'image/x-icon'};
const requests=[],unexpected=[],results=[];
const server=createServer(async(req,res)=>{try{
 const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);requests.push(path);
 if(path==='/favicon.ico'){res.writeHead(204);res.end();return;}
 if(req.method!=='GET'||!(/^\/core\/spades-[a-z0-9.-]+$/.test(path)||path==='/core/spades.css'||path.startsWith('/assets/games/spades/')||path==='/games/spades/play/'||path==='/games/spades/play/sw.js'||path==='/games'||path==='/games/spades')){unexpected.push(path);res.writeHead(403);res.end();return;}
 let p=path==='/games/spades/play/'?resolve(dist,'games/spades/play/index.html'):path==='/games'||path==='/games/spades'?resolve(dist,'index.html'):resolve(dist,'.'+path);
 if(!p.startsWith(dist+sep))throw Error('invalid path');
 const body=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream','Cache-Control':'no-store','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'self'"});res.end(body);
}catch(e){res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser,page,context;
const saveKey='bonggoggles.spades.local.v1',prefKey='bonggoggles.spades.preferences.v1';
const board='[data-sp-tabletop][data-bound=true]';
const dialog='[data-sp-dialog]';
const btn=(p,a)=>p.locator('[data-sp-action="'+a+'"]');
const raw=p=>p.evaluate(k=>localStorage.getItem(k),saveKey);
const pref=p=>p.evaluate(k=>JSON.parse(localStorage.getItem(k)),prefKey);
const cards=p=>p.locator('[data-sp-card]').evaluateAll(es=>es.map(e=>e.dataset.spCard));
const phase=p=>p.locator(board).getAttribute('data-sp-phase');
const waitHuman=async p=>p.waitForFunction(b=>{const e=document.querySelector(b);return e&&(e.dataset.spTurn==='0'||['hand-complete','match-complete'].includes(e.dataset.spPhase));},board,{timeout:30000});
async function ready(p){await p.locator(board).waitFor({timeout:30000});await waitHuman(p);}
async function fit(p){assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);}
async function readState(p){return p.evaluate(async k=>{const m=await import('/core/spades-local.js');return m.restoreSpadesLocal(localStorage.getItem(k)).match.project(0);},saveKey);}
async function offlineReload(p,label){
 const before=await raw(p),v=await readState(p),order=await cards(p);await p.reload({waitUntil:'domcontentloaded'});await ready(p);
 assert.equal(await raw(p),before,label+' journal changed');assert.deepEqual(await readState(p),v,label+' state changed');assert.deepEqual(await cards(p),order,label+' order changed');await fit(p);results.push({scenario:label,phase:v.phase,hand:v.handNumber,version:v.version,status:'PASS'});
}
async function open(width,height,seed){
 context=await browser.newContext({viewport:{width,height},hasTouch:width<=600,reducedMotion:'reduce',serviceWorkers:'allow'});
 // Deterministic entropy in qualification context only; production uses secure entropy.
 // Preserve the generator across reloads in sessionStorage, so subsequent deals are distinct.
 await context.addInitScript(({seed,saveKey,prefKey})=>{
  let x=Number(sessionStorage.getItem('sp4-qualification-entropy'))||seed;
  Object.defineProperty(crypto,'getRandomValues',{value(array){for(let i=0;i<array.length;i++){x^=x<<13;x^=x>>>17;x^=x<<5;x>>>=0;array[i]=x;}sessionStorage.setItem('sp4-qualification-entropy',String(x));return array;}});
 },{seed,saveKey,prefKey});
 page=await context.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto(origin+'/games/spades/play/');await ready(page);await fit(page);
 await page.waitForFunction(()=>navigator.serviceWorker.controller&&document.querySelector('[data-sp-offline-status]')?.textContent.includes('Offline assets ready'),null,{timeout:90000});
 await context.setOffline(true);return {p:page,errors};
}
async function settingsAndOrder(p){
 const before=await raw(p);await btn(p,'settings').click();await p.locator('[data-sp-motion]').check();await p.locator('[data-sp-avatar="greenbuddy"]').click();
 await p.locator('[data-sp-sort]').selectOption('rank');await p.locator(dialog).getByRole('button',{name:'Close',exact:true}).click();
 const rank=['2','3','4','5','6','7','8','9','10','j','q','k','a'];let h=await cards(p);assert.equal(h.length,13);assert.deepEqual(h.map(c=>rank.indexOf(c.split('-')[1])),h.map(c=>rank.indexOf(c.split('-')[1])).sort((a,b)=>a-b));
 await btn(p,'sort').click();h=await cards(p);const suits=['clubs','diamonds','hearts','spades'];const key=c=>suits.indexOf(c.split('-')[0])*13+rank.indexOf(c.split('-')[1]);assert.deepEqual(h.map(key),h.map(key).sort((a,b)=>a-b));
 await p.locator('[data-sp-card]').first().click();await btn(p,'move-right').click();const expected=[h[1],h[0],...h.slice(2)];assert.deepEqual(await cards(p),expected);assert.equal(await raw(p),before);
 assert.equal((await pref(p)).sort,'manual');assert.equal((await pref(p)).avatar,'greenbuddy');assert.equal((await pref(p)).reduced,true);
 await offlineReload(p,'offline bidding refresh and settings / manual order '+(await p.viewportSize()).width);
 await btn(p,'settings').click();assert.equal(await p.locator('[data-sp-motion]').isChecked(),true);assert.equal(await p.locator('[data-sp-sort]').inputValue(),'manual');assert.equal(await p.locator('[data-sp-avatar="greenbuddy"]').getAttribute('aria-pressed'),'true');await p.locator(dialog).getByRole('button',{name:'Close',exact:true}).click();
}
async function doBid(p){await btn(p,'bid').click();await p.locator('[data-sp-bid="3"]').click();await btn(p,'confirm-bid').click();await waitHuman(p);}
async function doPlay(p){const legal=p.locator('[data-sp-card].sp-legal');assert.ok(await legal.count());await legal.first().click();await btn(p,'play').click();await waitHuman(p);}
async function review(p){const d=p.locator(dialog);await d.waitFor();await d.getByRole('button',{name:'Original hands',exact:true}).click();await p.waitForFunction(()=>{const imgs=[...document.querySelectorAll('[data-sp-review-hand] img')];return imgs.length===52&&imgs.every(i=>i.complete&&i.naturalWidth>0);},null,{timeout:20000});await fit(p);assert.equal(await d.locator('[data-sp-review-hand]').count(),4);}
try{
 browser=await chromium.launch();
 const {p,errors}=await open(1440,900,0x53142);const staticCount=requests.length;
 await settingsAndOrder(p);await doBid(p);
 let mid=false;for(let i=0;i<13&&await phase(p)==='playing';i++){
  const v=await readState(p);if(!mid&&v.active.current.length>0){await offlineReload(p,'offline mid-trick refresh');mid=true;}
  await doPlay(p);
 }
 assert.ok(mid,'must exercise a mid-trick recovery');assert.equal(await phase(p),'hand-complete');
 const first=await readState(p);assert.equal(first.lastReview.tricks.length,13);await review(p);await p.screenshot({path:resolve(out,'desktop-settlement.png')});await offlineReload(p,'offline hand-settlement refresh');assert.equal(await p.locator(dialog).isVisible(),true);await review(p);await p.locator(dialog).getByRole('button',{name:'Close',exact:true}).click();
 // Continue the same match entirely through the real UI, without a backend.
 // The first hand is already completed; wait for the human turn after each saved bot action.
 const full=await p.evaluate(async({board,saveKey})=>{
  const sleep=ms=>new Promise(r=>setTimeout(r,ms)),end=Date.now()+180000;
  let moves=0;
  const action=a=>document.querySelector('[data-sp-action="'+a+'"]');
  while(Date.now()<end&&moves<3500){
   const host=document.querySelector(board);if(!host)throw Error('Local table disappeared');
   const phase=host.dataset.spPhase,turn=host.dataset.spTurn;
   if(phase==='match-complete'){const m=await import('/core/spades-local.js');const v=m.restoreSpadesLocal(localStorage.getItem(saveKey)).match.project(0);return {moves,summary:v.summary,version:v.version};}
   if(phase==='hand-complete'){const d=document.querySelector('[data-sp-dialog]');if(d.open)d.close();action('advance').click();moves++;}
   else if(turn==='0'&&phase==='bidding'&&!action('bid').disabled){action('bid').click();document.querySelector('[data-sp-bid="3"]').click();action('confirm-bid').click();moves++;}
   else if(turn==='0'&&phase==='playing'){const c=document.querySelector('[data-sp-card].sp-legal');if(c){c.click();if(!action('play').disabled){action('play').click();moves++;}}}
   await sleep(8);
  }
  throw Error('Full local match did not complete within bounded browser qualification');
 },{board,saveKey});
 assert.ok(full.summary.completedHands>=2);assert.ok(full.summary.winnerTeam===0||full.summary.winnerTeam===1);assert.ok(Math.max(...full.summary.scores)>=500);assert.notEqual(...full.summary.scores);
 await offlineReload(p,'offline match-completion refresh');assert.equal(await p.locator('[data-sp-match-result]').count(),1);await p.screenshot({path:resolve(out,'desktop-match-complete.png')});
 results.push({scenario:'complete actual offline match',status:'PASS',hands:full.summary.completedHands,scores:full.summary.scores,winnerTeam:full.summary.winnerTeam,version:full.version});
 assert.deepEqual(errors,[]);assert.equal(requests.length,staticCount,'offline play reached network server');await context.close();page=null;
 for(const [width,height] of [[390,844],[320,640]]){
  const {p,errors}=await open(width,height,0x7531+width);await settingsAndOrder(p);await doBid(p);await fit(p);await p.screenshot({path:resolve(out,width+'x'+height+'-playing.png')});assert.deepEqual(errors,[]);await context.close();page=null;
 }
 assert.deepEqual(unexpected,[]);await writeFile(resolve(out,'browser-report.json'),JSON.stringify({commit:process.env.SP4_SHA,chromium:browser.version(),results,unexpectedBackendRequests:unexpected},null,2)+'\n');
}catch(e){await writeFile(resolve(out,'partial-browser-report.json'),JSON.stringify({results,unexpected,error:String(e),stack:e.stack},null,2));if(page&&!page.isClosed())await page.screenshot({path:resolve(out,'failure.png'),fullPage:true}).catch(()=>{});throw e;}finally{await browser?.close();await new Promise(r=>server.close(r));}
