import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile,stat} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
import {createRequire} from 'node:module';
import {isCloudflareBeacon,verifyLockedRummyPage} from './rum11-lock-check.mjs';
import {buildRestrictedRummyCandidate,verifyLocalFiles} from '../../../bong-goggles/web/scripts/rummy-local-publish.mjs';
const req=createRequire(new URL('../../../bong-goggles/web/package.json',import.meta.url));
const {chromium}=req('playwright');
const web=resolve(import.meta.dirname,'../../../bong-goggles/web');
const out=resolve(process.env.RUM11_CANDIDATE),evidence=resolve(process.env.RUM11_EVIDENCE);
await mkdir(evidence,{recursive:true});
const live=process.env.RUM11_LIVE_ORIGIN;const candidate=live?{art:JSON.parse(await readFile(resolve(web,'core/rummy-art.json'))).assets,files:JSON.parse(await readFile(resolve(out,'games/rummy/local-manifest.json'))).files}:await buildRestrictedRummyCandidate(web,out,{env:{RUMMY_INTERNAL_TABLETOP:'1'}});
if(live)candidate.art=Object.entries(candidate.art).filter(([,v])=>v.role==='runtime');
assert.equal(candidate.art.length,203);assert.equal((await verifyLocalFiles(web,out)).size,17);
const server=createServer(async(req,res)=>{try{
 const p=new URL(req.url,'http://127.0.0.1').pathname;
 if(p==='/favicon.ico'){res.writeHead(204);return res.end()}
 let path=resolve(out,'.'+decodeURIComponent(p));if(!path.startsWith(out+'/'))throw Error('path');
 if((await stat(path)).isDirectory())path=resolve(path,'index.html');
 const b=await readFile(path),ext=extname(path);
 res.writeHead(200,{'Content-Type':({'.html':'text/html','.mjs':'text/javascript','.js':'text/javascript','.css':'text/css','.json':'application/json','.png':'image/png'})[ext]??'application/octet-stream','Cache-Control':'no-store','X-Content-Type-Options':'nosniff'});res.end(b);
 }catch{res.writeHead(404);res.end('Not found')}});
if(!live)await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin=live??('http://127.0.0.1:'+server.address().port);
const browser=await chromium.launch({headless:true});const results=[],errors=[],outside=[],analytics=[];
const b=(p,name)=>p.getByRole('button',{name,exact:true});
const click=async(p,name)=>b(p,name).click();
const latest=async p=>p.evaluate(()=>[0,1].map(i=>{try{return JSON.parse(JSON.parse(localStorage.getItem('bonggoggles.rummy.local.v1:'+i)).payload)}catch{return null}}).filter(Boolean).sort((a,b)=>b.generation-a.generation)[0]);
async function waitTurn(p){await p.waitForFunction(()=>document.querySelector('.hand-zone')&&!document.querySelector('.ai-turn')||document.querySelector('.summary'),{},{timeout:60000})}
async function openHand(p){assert.equal(await b(p,'Reveal hand').count(),0)}
async function selectAction(p){
 return p.evaluate(async()=>{const {LocalTable}=await import('/games/rummy/play/model.mjs'),{practiceHint}=await import('/games/rummy/play/local.mjs');const save=[0,1].map(i=>{try{return JSON.parse(JSON.parse(localStorage.getItem('bonggoggles.rummy.local.v1:'+i)).payload)}catch{return null}}).filter(Boolean).sort((a,b)=>b.generation-a.generation)[0];const t=LocalTable.restore(save.game),state=t.public();if(state.status!=='active')return null;const v=t.reveal(state.turn),h=practiceHint(v);return h?.action??v.legalActions[0]})
}
async function playAction(p,a){
 if(a.type==='DRAW_STOCK'){await click(p,'Draw');return}
 if(a.type==='DRAW_DISCARD'){await click(p,'Draw discard');return}
 const ids=a.cards?.map(c=>c.id)??[a.cardId];for(const id of ids)await p.locator('[data-card="'+id+'"]').click();
 if(a.type==='DISCARD')await click(p,'Discard');else if(a.type==='MELD')await click(p,'Meld');else {const target=b(p,'Lay off on '+a.meldId);if(!await target.isVisible())await p.getByRole('button',{name:/Show melds/}).click();await target.click();}
 const dialog=p.getByRole('dialog');if(await dialog.isVisible()){
  // Any offered assignment matches the same selected physical cards and is legal.
  await dialog.getByRole('button').filter({hasText:/ — /}).first().click();
 }
}
try{
 for(const [device,n,w,h,variant] of [['desktop',2,1280,800,'classic'],['tablet',3,820,1100,'joker'],['mobile',4,390,844,'classic']]){
  if(process.env.RUM11_DEVICE&&process.env.RUM11_DEVICE!==device)continue;
  const ctx=await browser.newContext({viewport:{width:w,height:h},hasTouch:device!=='desktop'});
  await ctx.route('**/*',r=>{if(!r.request().url().startsWith(origin+'/')){const u=new URL(r.request().url());if(live&&isCloudflareBeacon(u.href,origin)){analytics.push(u.origin+u.pathname);return r.abort()}outside.push(r.request().url());return r.abort()}return r.continue()});
  const attach=p=>{p.on('pageerror',e=>errors.push(e.message));p.on('response',r=>{if(r.status()>=400)errors.push(r.status()+' '+r.url())});};
  let p=await ctx.newPage();attach(p);await p.goto(origin+'/games/rummy/play/');await p.getByRole('heading',{name:'New game'}).waitFor();
  await click(p,'Single player');await p.getByLabel('Players',{exact:true}).selectOption(String(n));await p.getByLabel('Variant',{exact:true}).selectOption(variant);await p.getByLabel('Match length',{exact:true}).selectOption('1');
  for(let i=2;i<=n;i++)await p.getByLabel('Seat '+i+' controller',{exact:true}).selectOption(['easy','medium','hard'][i-2]);
  await click(p,'Choose avatar for seat 1');let dialog=p.getByRole('dialog');
  assert.equal(await dialog.locator('.avatars .swatch').count(),25);assert.equal(await dialog.locator('.backs .swatch').count(),6);assert.equal(await dialog.locator('.tables .swatch').count(),4);
  if(device==='desktop'){for(const name of [...Array.from({length:25},(_,i)=>'Avatar '+(i+1)),...Array.from({length:6},(_,i)=>'Back '+(i+1)),'Green','Red','Brown','Orange']){await b(dialog,name).click();assert.equal(await b(dialog,name).getAttribute('aria-pressed'),'true')}}
  await b(dialog,'Avatar 25').click();await b(dialog,'Back 6').click();await b(dialog,'Orange').click();await b(dialog,'Close').click();
  await click(p,'Options');await p.getByLabel('Computer pacing',{exact:true}).selectOption('250');await b(p.getByRole('dialog'),'Close').click();
  await click(p,'Rules');assert.match(await p.getByRole('dialog').textContent(),/rummy/i);assert.ok(await b(p,'Print rules').isVisible());await b(p.getByRole('dialog'),'Close').click();
  await click(p,'Start game');await waitTurn(p);await openHand(p);
  assert.equal(await p.locator('.player-panel').count(),n);
  // Reopen actual page on the same candidate origin with browser-local storage.
  const before=await latest(p),hand=await p.locator('.hand-card').evaluateAll(a=>a.map(x=>x.dataset.card));
  assert.ok(hand.length>0);await click(p,'Save game');await p.close();p=await ctx.newPage();attach(p);await p.goto(origin+'/games/rummy/play/');
  await click(p,'Resume saved game');assert.ok(await p.locator('.hand-card').count()>0);await waitTurn(p);await openHand(p);
  assert.deepEqual(await p.locator('.hand-card').evaluateAll(a=>a.map(x=>x.dataset.card)),hand);
  assert.equal((await latest(p)).game.transcript.records.length,before.game.transcript.records.length);
  assert.equal(await p.locator('.board').getAttribute('data-table'),'orange');
  assert.ok((await p.locator('.pile img').first().getAttribute('src')).endsWith('card-back-option-05.png'));
  await p.waitForFunction(()=>Array.from(document.images).every(i=>i.complete&&i.naturalWidth>0));
  let turns=0,computerTurns=0;while(!(await p.getByRole('heading',{name:'Match complete'}).isVisible())){
   assert.ok(++turns<=700,device+' command limit');await waitTurn(p);if(await p.getByRole('heading',{name:'Match complete'}).isVisible())break;
   await openHand(p);const a=await selectAction(p);assert.ok(a);await playAction(p,a);if(await p.locator('.ai-turn').isVisible()){computerTurns++;assert.ok(await p.locator('.hand-card').count()>0);assert(await b(p,'Draw').isDisabled());assert(await b(p,'Discard').isDisabled());assert.equal(await b(p,'Reveal hand').count(),0)}
  }
  const final=await latest(p);assert.ok(final.game.transcript.records.length>1);
  const scoring=await p.evaluate(async()=>{const {LocalTable}=await import('/games/rummy/play/model.mjs');const s=[0,1].map(i=>{try{return JSON.parse(JSON.parse(localStorage.getItem('bonggoggles.rummy.local.v1:'+i)).payload)}catch{return null}}).filter(Boolean).sort((a,b)=>b.generation-a.generation)[0];const t=LocalTable.restore(s.game),v=t.public();return {status:v.status,scores:v.scores,settlement:v.settlement,players:t.players.map(p=>p.level)}});assert.equal(scoring.status,'complete');assert.equal(scoring.scores.length,n);assert.deepEqual(scoring.scores,scoring.settlement.awards);
  await click(p,'History & statistics');assert.equal(await p.locator('.history-record').count(),1);await b(p.getByRole('dialog'),'Close').click();
  await p.reload();await click(p,'Resume saved game');assert.ok(await p.getByRole('heading',{name:'Match complete'}).isVisible());
  const completed=await latest(p);assert.equal(completed.game.transcript.records.length,final.game.transcript.records.length);
  // Persist completed gameplay evidence before the independent lock check.
  const matchReceipt={device,players:n,viewport:[w,h],variant,commands:final.game.transcript.records.length,resume:true,complete:true,rules:true,options:{avatars:25,backs:6,tables:4},continuousHand:true,computerTurns,scoring,errors:[...errors],outside:[...outside]};
  await writeFile(resolve(evidence,'match-before-lock-'+device+'.json'),JSON.stringify(matchReceipt,null,2)+'\n');
  const lock=await ctx.newPage();attach(lock);
  await verifyLockedRummyPage(lock,{origin,sourceHtml:await readFile(resolve(web,'scripts/rummy-online-locked.html')),report:x=>console.log('RUM11_LOCK_DIAGNOSTIC',JSON.stringify(x))});
  results.push({device,players:n,viewport:[w,h],variant,commands:final.game.transcript.records.length,resume:true,complete:true,rules:true,options:{avatars:25,backs:6,tables:4},multiplayerLocked:true,continuousHand:true,computerTurns,scoring});await ctx.close();
 }
 assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);
 await writeFile(resolve(evidence,process.env.RUM11_DEVICE?'live-browser-'+process.env.RUM11_DEVICE+'.json':'candidate-browser.json'),JSON.stringify({scope:live?'canonical production origin':'isolated loopback candidate',artCount:candidate.art.length,results,errors,outside,analytics,files:candidate.files},null,2)+'\n');
 console.log('RUM11 WALLET-FREE MATCHES PASS');
}finally{await browser.close();if(!live)await new Promise(r=>server.close(r))}
