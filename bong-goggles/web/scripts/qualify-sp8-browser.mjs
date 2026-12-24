import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),out=resolve(root,'../../qualification/sp8-current');
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.ico':'image/x-icon','.svg':'image/svg+xml','.woff2':'font/woff2'};
const matchId='d73d34bb-3188-4a63-8f68-cb7bfb44a74d',roomId='08ab9a2c-5447-4364-9d29-7a5d0cf82850',subjects=['1','2','3','4'].map(x=>'00000000-0000-4000-8000-00000000000'+x);
const fixtureHand=['clubs-a','clubs-3','clubs-8','diamonds-2','diamonds-6','diamonds-q','hearts-5','hearts-9','hearts-k','spades-3','spades-7','spades-j','spades-a'];
const projection={id:matchId,roomId,revision:1,seat:0,seats:subjects.map((subject,seat)=>({subject,seat})),state:{matchId,version:0,phase:'bidding',dealer:3,handNumber:1,target:500,scores:[0,0],bags:[0,0],completedHands:0,active:{turn:0,bids:[null,null,null,null],hand:fixtureHand,handCounts:[13,13,13,13],legalBids:Array.from({length:14},(_,i)=>i)}}};
const requests=[],unexpected=[];
const server=createServer(async(req,res)=>{try{
 const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);
 if(path==='/favicon.ico'){res.writeHead(204);res.end();return;}
 if(path.startsWith('/social-api/')){
  requests.push({method:req.method,path});
  let data;if(req.method==='GET'&&path==='/social-api/v1/spades-matches/'+matchId)data={match:projection};
  if(req.method==='GET'&&path==='/social-api/v1/spades-matches/rooms/'+roomId+'/chat')data={subject:subjects[0],messages:[{sequence:1,sender:subjects[1],name:'Long player name for responsive qualification',body:'Responsive room chat: '+('long-unbroken-text-'.repeat(8)),reactions:{'👍':1}}]};
  if(!data){unexpected.push(req.method+' '+path);res.writeHead(404);res.end();return;}
  res.writeHead(200,{'Content-Type':'application/json','Cache-Control':'no-store'});res.end(JSON.stringify(data));return;
 }
 if(req.method!=='GET'){unexpected.push(req.method+' '+path);res.writeHead(405);res.end();return;}
 const file=path==='/games/spades/play/'?resolve(dist,'games/spades/play/index.html'):path==='/games/spades/online'?resolve(dist,'index.html'):resolve(dist,'.'+path);
 if(!file.startsWith(dist+sep))throw Error('invalid path');
 const body=await readFile(file);res.writeHead(200,{'Content-Type':mime[extname(file)]||'application/octet-stream','Cache-Control':'no-store','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'self'"});res.end(body);
}catch(e){res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port,board='[data-sp-tabletop][data-bound=true]',dialog='[data-sp-dialog]';
const engines={chromium,firefox,webkit},matrix=[
 ['chromium','desktop',1440,900,false],['firefox','desktop',1366,768,false],['webkit','desktop',1440,900,false],
 ['chromium','tablet-portrait',768,1024,true],['chromium','tablet-landscape',1024,768,true],
 ['webkit','tablet-portrait',820,1180,true],['webkit','tablet-landscape',1180,820,true],
 ['chromium','android-small',360,640,true],['chromium','android-large',412,915,true],
 ['webkit','ios-small',320,568,true],['webkit','ios-modern',390,844,true]
];
const selectedMatrix=matrix.filter(([engine,label])=>(!process.env.SP8_ENGINE||process.env.SP8_ENGINE===engine)&&(!process.env.SP8_DESKTOP_TABLET_ONLY||label==='desktop'||label.startsWith('tablet-')));
if(process.env.SP8_DESKTOP_TABLET_ONLY&&!process.env.SP8_ENGINE)assert.equal(selectedMatrix.length,7);
const results=[],failures=[],versions={};let browser,page,context;
const saveKey='bonggoggles.spades.local.v1',prefKey='bonggoggles.spades.preferences.v1';
const btn=(p,a)=>p.locator('[data-sp-action="'+a+'"]');
const waitHuman=p=>p.waitForFunction(b=>{const e=document.querySelector(b);return e&&(e.dataset.spTurn==='0'||['hand-complete','match-complete'].includes(e.dataset.spPhase));},board,{timeout:30000});
const click=(locator,touch)=>touch?locator.tap():locator.click();
const state=p=>p.evaluate(async k=>{const m=await import('/core/spades-local.js');return m.restoreSpadesLocal(localStorage.getItem(k)).match.project(0);},saveKey);
async function fit(p,label){
 const overflow=await p.evaluate(()=>({document:document.documentElement.scrollWidth-innerWidth,body:document.body.scrollWidth-innerWidth,regions:Array.from(document.querySelectorAll('.sp-tabletop,.sp-board,.sp-information,.sp-panel[open],.sp-hand,.sp-dialog[open],.sp-social,.sp-settlement')).filter(e=>e.getClientRects().length&&e.scrollWidth>e.clientWidth+2).map(e=>({class:e.className,extra:e.scrollWidth-e.clientWidth}))}));
 assert.ok(overflow.document<=1&&overflow.body<=1&&overflow.regions.length===0,label+' horizontal overflow '+JSON.stringify(overflow));
}
async function geometry(p,full=true){
 const result=await p.evaluate(({full})=>{
  const hand=Array.from(document.querySelectorAll('[data-sp-card]'));
  const rects=es=>es.map(e=>{const r=e.getBoundingClientRect();return {x:r.x,y:r.y,w:r.width,h:r.height,right:r.right,bottom:r.bottom};});
  const overlap=rs=>rs.some((r,i)=>rs.slice(i+1).some(q=>Math.min(r.right,q.right)-Math.max(r.x,q.x)>1&&Math.min(r.bottom,q.bottom)-Math.max(r.y,q.y)>1));
  const cards=rects(hand);
  const backs=Array.from(document.querySelectorAll('.sp-backs')).map(e=>rects(Array.from(e.querySelectorAll('img'))));
  const trick=rects(Array.from(document.querySelectorAll('.sp-trick')));
  const visible=Array.from(document.querySelectorAll('.sp-tabletop button:not(:disabled),.sp-tabletop summary,.sp-tabletop select,.sp-tabletop input:not([type=checkbox])')).filter(e=>e.getClientRects().length&&getComputedStyle(e).visibility==='visible'&&!e.closest('dialog:not([open])'));
  const small=visible.filter(e=>{const r=e.getBoundingClientRect();return r.width<43||r.height<43;}).map(e=>e.textContent?.slice(0,50)||e.getAttribute('aria-label'));
  const lum=c=>{const a=c.match(/[\d.]+/g).slice(0,3).map(Number).map(x=>{x/=255;return x<=.04045?x/12.92:((x+.055)/1.055)**2.4});return .2126*a[0]+.7152*a[1]+.0722*a[2];};
  const contrast=e=>{const s=getComputedStyle(e),a=lum(s.color),b=lum(s.backgroundColor);return (Math.max(a,b)+.05)/(Math.min(a,b)+.05);};
  return {count:hand.length,overlap:overlap(cards)||backs.some(overlap)||overlap(trick),small,within:cards.every(r=>r.x>=-1&&r.right<=innerWidth+1),minWidth:cards.length?Math.min(...cards.map(r=>r.w)):null,minHeight:cards.length?Math.min(...cards.map(r=>r.h)):null,indices:hand.every(b=>{const e=b.querySelector('.sp-card-index');return e&&e.textContent.length>=2&&parseFloat(getComputedStyle(e).fontSize)>=14&&contrast(e)>=4.5&&b.getAttribute('aria-label')&&b.hasAttribute('aria-pressed');}),contrast:contrast(document.querySelector('[data-sp-status]')),motion:hand.every(b=>getComputedStyle(b).animationName==='none'&&getComputedStyle(b).transitionDuration.split(',').every(x=>parseFloat(x)===0))};
 },{full});
 if(full)assert.equal(result.count,13);assert.equal(result.overlap,false,'overlapping cards');assert.equal(result.within,true);assert.equal(result.indices,true,'rank index, accessible name or contrast');assert.ok(result.contrast>=4.5,'status contrast');assert.equal(result.motion,true,'reduced motion');assert.deepEqual(result.small,[],'undersized enabled controls');return result;
}
async function open(engine,width,height,touch,local){
 context=await browser.newContext({viewport:{width,height},hasTouch:touch,...(touch?{isMobile:true,deviceScaleFactor:2}:{}),reducedMotion:'reduce',serviceWorkers:'block'});
 const errors=[],external=[];await context.route('**/*',r=>{if(new URL(r.request().url()).origin!==origin){external.push(r.request().url());return r.abort();}return r.continue();});
 if(local)await context.addInitScript(({saveKey,prefKey})=>{if(!localStorage.getItem(saveKey))localStorage.setItem(prefKey,JSON.stringify({avatar:'player-default',reduced:true,sort:'suit',manual:null,difficulty:'easy'}));},{saveKey,prefKey});
 page=await context.newPage();page.on('pageerror',e=>errors.push(e.message));await page.goto(origin+(local?'/games/spades/play/':'/games/spades/online?match='+matchId),{waitUntil:'domcontentloaded'});await page.locator(board).waitFor({timeout:30000});if(local)await waitHuman(page);
 await page.waitForFunction(()=>Array.from(document.querySelectorAll('.sp-hand img')).length===13&&Array.from(document.querySelectorAll('.sp-hand img')).every(i=>i.complete&&i.naturalWidth>0),null,{timeout:30000});
 return {p:page,errors,external};
}
async function panels(p,touch){
 const toggle=p.locator('[data-sp-info-toggle]'),aside=p.locator('#sp-information-panels'),score=p.locator('[data-sp-panel=scoreboard]');
 assert.equal(await toggle.getAttribute('aria-expanded'),'true');assert.equal(await aside.isVisible(),true);
 await click(score.locator('summary'),touch);assert.equal(await score.getAttribute('open'),null);
 await click(toggle,touch);assert.equal(await toggle.getAttribute('aria-expanded'),'false');assert.equal(await aside.isVisible(),false);
 await click(toggle,touch);assert.equal(await aside.isVisible(),true);assert.equal(await score.getAttribute('open'),null);
 await click(score.locator('summary'),touch);assert.notEqual(await score.getAttribute('open'),null);
}
async function localCase(engine,label,width,height,touch){
 const {p,errors,external}=await open(engine,width,height,touch,true);
 await fit(p,'initial hand');const dimensions=await geometry(p);
 const live=p.locator('[data-sp-status]');assert.equal(await live.getAttribute('role'),'status');assert.equal(await live.getAttribute('aria-live'),'polite');assert.equal(await live.getAttribute('aria-atomic'),'true');assert.equal(await live.textContent(),'Your turn to bid');
 assert.equal(await p.getByRole('group',{name:'Your hand',exact:true}).count(),1);
 await click(btn(p,'settings'),touch);const settings=p.locator(dialog);await settings.waitFor();const motion=settings.locator('[data-sp-motion]');await motion.uncheck();assert.equal(await p.locator(board).evaluate(e=>e.classList.contains('sp-reduced')),false);assert.equal(await p.locator('[data-sp-card]').first().evaluate(e=>getComputedStyle(e).animationName),'none');await motion.check();assert.equal(await p.locator(board).evaluate(e=>e.classList.contains('sp-reduced')),true);await click(settings.getByRole('button',{name:'Close',exact:true}),touch);
 await panels(p,touch);
 const cards=p.locator('[data-sp-card]');await cards.first().focus();await cards.first().press('ArrowRight');assert.equal(await cards.nth(1).evaluate(e=>e===document.activeElement),true);
 await cards.nth(1).press('End');assert.equal(await cards.last().evaluate(e=>e===document.activeElement),true);
 await cards.last().press('Home');assert.equal(await cards.first().evaluate(e=>e===document.activeElement),true);
 await cards.first().press('Enter');assert.equal(await cards.first().getAttribute('aria-pressed'),'true');assert.equal(await cards.first().evaluate(e=>e===document.activeElement),true);assert.match(await live.textContent(),/selected/);
 await btn(p,'sort').focus();await btn(p,'sort').press('Enter');assert.equal(await btn(p,'sort').evaluate(e=>e===document.activeElement),true);
 await btn(p,'rules').focus();await btn(p,'rules').press('Enter');await p.locator(dialog).waitFor();assert.equal(await p.locator(dialog).getAttribute('aria-labelledby'),'sp-dialog-title');await p.keyboard.press('Escape');await p.locator(dialog).waitFor({state:'hidden'});assert.equal(await btn(p,'rules').evaluate(e=>e===document.activeElement),true);
 await click(btn(p,'bid'),touch);const d=p.locator(dialog);await d.waitFor();await fit(p,'bid dialog');
 const bids=d.locator('[data-sp-bid]');assert.equal(await bids.count(),14);
 for(let i=0;i<14;i++){const b=bids.nth(i),r=await b.boundingBox();assert.ok(r&&r.width>=43&&r.height>=43,'bid target '+i);assert.ok(await b.getAttribute('aria-label'));}
 await click(bids.nth(3),touch);assert.equal(await bids.nth(3).getAttribute('aria-pressed'),'true');
 await p.screenshot({path:resolve(out,engine+'-'+label+'-bid.png'),fullPage:true});
 await click(btn(p,'confirm-bid'),touch);await waitHuman(p);assert.equal((await state(p)).active.bids[0],3);
 assert.equal(await cards.count(),13);await fit(p,'first play');await geometry(p);
 await p.screenshot({path:resolve(out,engine+'-'+label+'-hand.png'),fullPage:true});
 const score=p.locator('[data-sp-panel=scoreboard]');await click(score.locator('summary'),touch);assert.equal(await score.getAttribute('open'),null);
 for(let i=0;i<13;i++){
  const legal=p.locator('[data-sp-card].sp-legal').first();await legal.waitFor();await click(legal,touch);assert.equal(await legal.getAttribute('aria-pressed'),'true');assert.equal(await btn(p,'play').isEnabled(),true);await click(btn(p,'play'),touch);await waitHuman(p);assert.equal(await score.getAttribute('open'),null,'panel disclosure lost after update');
 }
 const final=await state(p);assert.ok(['hand-complete','match-complete'].includes(final.phase));assert.equal(final.lastReview.tricks.length,13);assert.match(await live.textContent(),/Hand complete|Match complete/);
 await d.waitFor();await fit(p,'settlement scores');await click(d.getByRole('button',{name:'Completed tricks',exact:true}),touch);assert.equal(await d.locator('[data-sp-review-trick]').count(),13);await fit(p,'settlement tricks');
 await click(d.getByRole('button',{name:'Original hands',exact:true}),touch);assert.equal(await d.locator('[data-sp-review-hand]').count(),4);await fit(p,'settlement hands');await p.waitForFunction(()=>Array.from(document.querySelectorAll('[data-sp-review-hand] img')).length===52&&Array.from(document.querySelectorAll('[data-sp-review-hand] img')).every(i=>i.complete&&i.naturalWidth>0));await p.screenshot({path:resolve(out,engine+'-'+label+'-review.png'),fullPage:true});
 assert.deepEqual(errors,[]);assert.deepEqual(external,[]);await context.close();page=null;
 return {dimensions,completedTricks:13,keyboard:true,touch,dialogs:true,disclosurePersistence:true};
}
async function onlineCase(engine,label,width,height,touch){
 const {p,errors,external}=await open(engine,width,height,touch,false);
 await p.locator('[data-sp-online-social]').getByText(/Responsive room chat/).waitFor({timeout:20000});
 await fit(p,'online table and social panel');const dimensions=await geometry(p);assert.equal(await p.locator('[data-sp-status]').textContent(),'Your turn to bid');await panels(p,touch);
 const social=p.locator('[data-sp-online-social]');const input=social.getByRole('textbox',{name:'Room message'});await input.fill('Unsent draft');assert.equal(await input.inputValue(),'Unsent draft');
 await p.screenshot({path:resolve(out,engine+'-'+label+'-online.png'),fullPage:true});
 assert.deepEqual(errors,[]);assert.deepEqual(external,[]);await context.close();page=null;return {dimensions,fixture:true,chatAndDraft:true};
}
try{
 for(const [engine,label,width,height,touch] of selectedMatrix){
  if(!browser||versions.active!==engine){await browser?.close();browser=await engines[engine].launch();versions[engine]=browser.version();versions.active=engine;}
  for(const [mode,fn] of [['local',localCase],['online',onlineCase]]){
   try{const result=await fn(engine,label,width,height,touch);results.push({engine,label,width,height,mode,status:'PASS',...result});console.log('SP8 PASS',engine,label,mode);}
   catch(e){failures.push({engine,label,width,height,mode,error:String(e),stack:e.stack});console.error('SP8 FAIL',engine,label,mode,String(e));if(page&&!page.isClosed())await page.screenshot({path:resolve(out,engine+'-'+label+'-'+mode+'-failure.png'),fullPage:true}).catch(()=>{});await context?.close().catch(()=>{});page=null;}
  }
 }
 delete versions.active;assert.deepEqual(unexpected,[]);assert.equal(failures.length,0,JSON.stringify(failures));assert.equal(results.length,selectedMatrix.length*2);
}finally{
 await browser?.close();await new Promise(r=>server.close(r));
 await writeFile(resolve(out,'browser-report.json'),JSON.stringify({source:process.env.SP8_SHA,versions,results,failures,unexpected,onlineFixtureRequests:requests.length,scope:'actual local gameplay; online published adapter with deterministic seat-local API fixtures, not live authentication or server gameplay'},null,2)+'\n');
}
