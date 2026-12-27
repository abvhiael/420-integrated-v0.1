import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {RULES,BOARD,CARDS,newGame,shuffleDecks,applyCommand} from '../core/potopoly-engine.js';

import {newEnvelope,LOCAL_KEY} from '../core/potopoly-local.js';
import {COMPUTER_CARD_REVEAL_MS} from '../core/potopoly-local-ui.js';
const origin=process.env.PTUX_ORIGIN??'https://bonggoggles.420integrated.org';
const out=process.env.PTUX_EVIDENCE;assert.ok(out,'PTUX_EVIDENCE required');
await mkdir(out,{recursive:true});
const manifest=new Map((await readFile(resolve(out,'package.sha256'),'utf8')).trim().split('\n').map(l=>{const m=/^([a-f0-9]{64})  \.\/(.+)$/.exec(l);assert.ok(m,l);return [m[2],m[1]];}));
const patch=JSON.parse(await readFile(resolve(out,'PATCH.json'),'utf8'));
const sha=b=>createHash('sha256').update(b).digest('hex');
async function verifyAsset(path){
 const requestPath=path.endsWith('/index.html')?path.slice(0,-10):path;
 const r=await fetch(origin+'/'+requestPath,{cache:'no-store',redirect:'follow',signal:AbortSignal.timeout(30000)});
 assert.equal(r.status,200,path);assert.equal(new URL(r.url).origin,origin,path);
 let bytes=Buffer.from(await r.arrayBuffer());
 if(path.endsWith('.html')&&sha(bytes)!==manifest.get(path))bytes=Buffer.from(bytes.toString('utf8').replace(/<script\s+defer\s+src="https:\/\/static\.cloudflareinsights\.com\/beacon\.min\.js[^"]*"[^>]*><\/script>/g,''));
 assert.equal(sha(bytes),manifest.get(path),path);return {path,sha256:sha(bytes)};
}
assert.equal(COMPUTER_CARD_REVEAL_MS,1500);assert.equal(RULES.start,20);assert.equal(RULES.harvest,20);assert.equal(RULES.chill,0);
const seed=Array.from({length:10000},(_,i)=>i+1).find(s=>shuffleDecks(s)[1][0]===33);
assert.ok(seed,'deterministic High Risk payment seed');assert.equal(newGame(2,seed).players[0].position,20);
const runtime=[];for(const item of patch.changed)runtime.push(await verifyAsset(item.path));
const browser=await chromium.launch({headless:true}),scenarios=[];
try{
 for(const config of [{width:1440,height:900,quality:'full',seats:6,mode:'Classic',reduced:false},{width:390,height:844,quality:'low',seats:2,mode:'Quick Hit',reduced:false},{width:390,height:844,quality:'low',seats:2,mode:'Classic',reduced:true}]){
  const p=await browser.newPage({viewport:{width:config.width,height:config.height},reducedMotion:config.reduced?'reduce':'no-preference'});
  const errors=[],failures=[],cancelled=[],socialRequests=[];let phase='load';
  const relevant=u=>/\/assets\/games\/potopoly\/|\/core\/potopoly-|\/games\/potopoly\//.test(u);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('response',r=>{if(r.status()>=400&&relevant(r.url()))failures.push({status:r.status(),url:r.url(),phase});});
  p.on('requestfailed',r=>{if(!relevant(r.url()))return;const v={url:r.url(),type:r.resourceType(),reason:r.failure()?.errorText,phase};if(v.type==='image'&&v.reason==='net::ERR_ABORTED'&&phase!=='load')cancelled.push(v);else failures.push(v);});
  p.on('request',r=>{if(r.url().includes('/social-api/'))socialRequests.push(r.url());});
  await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
  await p.addInitScript(({seed})=>{
   const seq=[seed,0,2,123],original=crypto.getRandomValues.bind(crypto);
   crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1&&seq.length){a[0]=seq.shift();return a;}return original(a);};
   window.__ptux={tokens:[],flights:[],pile:[]};
   const alphaBounds=new WeakMap();
   function visibleBounds(img){if(alphaBounds.has(img))return alphaBounds.get(img);const ctx=img.getContext('2d'),rgba=ctx.getImageData(0,0,img.width,img.height).data;let l=img.width,r=-1,t=img.height,b=-1;for(let y=0;y<img.height;y++)for(let x=0;x<img.width;x++){if(rgba[(y*img.width+x)*4+3]>=32){l=Math.min(l,x);r=Math.max(r,x);t=Math.min(t,y);b=Math.max(b,y);}}const v={w:Math.max(0,r-l+1),h:Math.max(0,b-t+1)};alphaBounds.set(img,v);return v;}
   const draw=CanvasRenderingContext2D.prototype.drawImage;
   CanvasRenderingContext2D.prototype.drawImage=function(img,...args){
    const list=this.canvas.id==='pt-token-canvas'?window.__ptux.tokens:this.canvas.id==='pt-flight-canvas'?window.__ptux.flights:this.canvas.id==='pt-cash-canvas'?window.__ptux.pile:null;
    if(list&&args.length===4){const m=this.getTransform(),scale=this.canvas.width/(this.canvas.id==='pt-cash-canvas'?640:1254),v=list===window.__ptux.tokens?{w:img.width,h:img.height}:visibleBounds(img);list.push({x:args[0],y:args[1],w:args[2],h:args[3],visibleW:args[2]*v.w/img.width,visibleH:args[3]*v.h/img.height,tx:m.e/scale,ty:m.f/scale,progress:Number(this.canvas.dataset.progress||0),sourceWidth:img.width,sourceHeight:img.height});if(list.length>2000)list.shift();}
    return draw.call(this,img,...args);
   };
  },{seed});
  p.on('dialog',d=>d.accept());
  await p.goto(origin+'/games/potopoly/');
  try{await p.waitForFunction(()=>!document.querySelector('#pt-start')?.disabled&&!!document.querySelector('#pt-start'),null,{timeout:60000});}
  catch(e){console.error('PT-UX01 initialization diagnostics',JSON.stringify({errors,failures,status:await p.locator('#pt-status').textContent(),url:p.url()}));throw e;}
  phase='setup';await p.locator('#pt-count').selectOption(String(config.seats));await p.locator('#pt-mode').selectOption(config.mode);await p.locator('#pt-speed').selectOption('step');
  await p.locator('#pt-motion').selectOption(config.reduced?'reduce':'system');
  phase='start';await p.locator('#pt-start').click();
  await p.locator('#pt-render-quality').selectOption(config.quality);
  const state=()=>p.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1')).state);
  const initial=await state();assert.ok(initial.players.every(x=>x.position===20&&x.cash===1500));assert.equal(initial.pot,0);assert.equal(initial.decks[1][0],33);
  const initialRender=await p.evaluate(()=>{const c=document.querySelector('#pt-token-canvas'),r=c.getBoundingClientRect();return {size:Number(c.dataset.tokenSize),positions:c.dataset.positions,layout:JSON.parse(c.dataset.tokenLayout),boardWidth:r.width,canvasWidth:c.width,draws:window.__ptux.tokens.filter(x=>x.w===96&&x.h===96).length};});
  assert.equal(initialRender.size,96);assert.equal(initialRender.layout.length,config.seats);assert.ok(initialRender.layout.every(x=>x.space===20&&x.size===96));assert.equal(new Set(initialRender.layout.map(x=>x.x+','+x.y)).size,config.seats);assert.ok(initialRender.draws>=config.seats);assert.equal(initialRender.canvasWidth,config.quality==='low'?627:1254);
  assert.ok(initialRender.boardWidth*96/1254>=24,'visible token size');
  phase='roll';await p.locator('#pt-actions button[data-kind="roll"]').click();
  const drawButton=p.locator('#pt-actions button[data-kind="draw-card"]');await drawButton.waitFor({state:'visible',timeout:15000});
  await p.waitForFunction(()=>!document.querySelector('#pt-actions button[data-kind="draw-card"]')?.disabled&&document.querySelector('#pt-token-canvas').dataset.moving==='false',null,{timeout:15000});
  const landed=await state();assert.equal(landed.players[0].position,24);assert.equal(landed.deck,'high-risk');assert.deepEqual(landed.dice,[1,3]);assert.equal(landed.pot,0);
  const trace=await p.locator('#pt-token-canvas').getAttribute('data-trace');
  if(!config.reduced)assert.equal(trace,'21,22,23,24');
  phase='payment';await drawButton.click();
  let midflight=null;
  if(!config.reduced){
   await p.waitForFunction(()=>{const c=document.querySelector('#pt-flight-canvas');return c.dataset.active==='true'&&c.dataset.event==='high-risk'&&Number(c.dataset.progress)>.20&&Number(c.dataset.progress)<.85;},null,{timeout:10000});
   midflight=await p.evaluate(()=>{const c=document.querySelector('#pt-flight-canvas'),d=c.dataset,r=c.getBoundingClientRect(),draws=window.__ptux.flights;return {active:d.active,event:d.event,amount:Number(d.amount),from:Number(d.from),target:d.target,direction:d.direction,progress:Number(d.progress),width:r.width,backing:c.width,visible:r.top>=-2&&r.bottom<=innerHeight+2,draws:draws.length,pixels:c.getContext('2d').getImageData(0,0,c.width,c.height).data.some((v,i)=>i%4===3&&v>0)};});
   assert.equal(midflight.event,'high-risk');assert.equal(midflight.amount,50);assert.equal(midflight.from,24);assert.equal(midflight.target,'center');assert.equal(midflight.direction,'in');assert.ok(midflight.pixels&&midflight.draws>0&&midflight.visible,'actual moving banknote pixels must be visible on board');
   assert.equal(midflight.backing,config.quality==='low'?627:1254);
  }
  await p.waitForFunction(()=>document.querySelector('#pt-card-dialog').open,null,{timeout:15000});
  const paid=await state();assert.equal(paid.seq,2);assert.equal(paid.lastCard,33);assert.equal(paid.players[0].cash,1450);assert.equal(paid.pot,50);assert.deepEqual(paid.potBills,[0,0,2,0,0,0]);assert.equal(paid.ledger.length,1);assert.equal(paid.ledger[0].reason,'high-risk');assert.equal(paid.ledger[0].amount,50);
  const flightDraws=await p.evaluate(()=>window.__ptux.flights);
  const pileDraws=await p.evaluate(()=>window.__ptux.pile);const pileCSS=await p.locator('#pt-cash-canvas').evaluate(c=>({width:c.getBoundingClientRect().width,height:c.getBoundingClientRect().height}));const pileMetrics=pileDraws.map(x=>({width:x.w,height:x.h,visibleWidth:x.visibleW,visibleHeight:x.visibleH,screenWidth:x.visibleW*pileCSS.width/640,screenHeight:x.visibleH*pileCSS.height/180}));const largest=pileMetrics.reduce((best,x)=>!best||x.visibleWidth>best.visibleWidth?x:best,null);console.log('PTUX02 actual accumulated banknote',JSON.stringify({config,pileCSS,largest}));assert.ok(largest&&largest.width>=170&&largest.height>=84&&largest.visibleWidth>=165&&largest.visibleHeight>=80&&largest.screenWidth>=48,'recognizable actual accumulated note pixels');
  if(config.reduced){assert.equal(flightDraws.length,0);assert.equal(await p.locator('#pt-cash-canvas').getAttribute('data-animations'),'0');}
  else {
   assert.ok(flightDraws.length>=8);assert.ok(flightDraws.every(x=>x.visibleW>=190&&x.visibleH>=80),'larger actual flying note pixels');assert.ok(flightDraws.some(x=>x.visibleW*midflight.width/1254>=55),'recognizable screen-sized flying cash');assert.ok(flightDraws.some(x=>x.progress<.15&&Math.hypot(x.tx-BOARD[24].x,x.ty-BOARD[24].y)<150),'notes depart paying tile');
   assert.ok(flightDraws.some(x=>x.progress>.8&&Math.abs(x.ty-RULES.boardSize/2)<150&&Math.abs(x.tx-RULES.boardSize/2)<350),'notes arrive in central cash pile');
   assert.equal(await p.locator('#pt-cash-canvas').getAttribute('data-animations'),'1');
  }
  assert.equal(await p.locator('#pt-cash-total').textContent(),'$50');
  assert.equal(await p.locator('#pt-cash-canvas').getAttribute('data-inventory'),'0,0,2,0,0,0');
  await p.locator('#pt-card-continue').click();phase='reload';await p.reload();await p.waitForFunction(()=>!document.querySelector('#pt-resume')?.disabled&&!!document.querySelector('#pt-resume'),null,{timeout:60000});phase='resume';await p.locator('#pt-resume').click();
  assert.deepEqual(await state(),paid,'resume preserves exact paid state and positions');
  assert.equal(await p.locator('#pt-cash-canvas').getAttribute('data-animations'),'0','no historical payment replay');assert.equal(await p.locator('#pt-token-canvas').getAttribute('data-positions'),[24,...Array(config.seats-1).fill(20)].join(','));
  phase='rules';await p.locator('#pt-rules').click();assert.ok((await p.locator('#pt-rule-dialog').textContent()).includes('on Harvest Day'));await p.locator('#pt-close').click();
  for(const item of new Set(cancelled.map(v=>v.url))){const path=new URL(item).pathname.slice(1);assert.ok(manifest.has(path),'unmanifested cancelled asset');await verifyAsset(path);await p.evaluate(async src=>{const image=new Image();image.src=src;await image.decode();if(!image.naturalWidth)throw Error('decode '+src);},item);}
  assert.deepEqual(errors,[]);assert.deepEqual(failures,[]);assert.deepEqual(socialRequests,[]);assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));
  const summary={config,initialRender,trace,midflight,flightDraws:flightDraws.length,flightWidth:Math.max(0,...flightDraws.map(x=>x.w)),pileWidth:Math.max(...pileDraws.map(x=>x.w)),pileMetrics:largest,flightVisibleWidth:Math.max(0,...flightDraws.map(x=>x.visibleW)),paid:paid.pot,paymentLedger:paid.ledger,restored:true,missing:failures,errors,socialRequests,cancelled:cancelled.length};
  scenarios.push(summary);console.log('PT-UX02 currency scenario PASS',JSON.stringify(summary));await p.close();
 }
 const cardScenarios=[];
 for(const cfg of [{speed:'normal',deck:'high-risk',width:1440,height:900},{speed:'fast',deck:'good-karma',width:390,height:844},{speed:'step',deck:'high-risk',width:390,height:844}]){
  const id=cfg.deck==='high-risk'?33:1,deckIndex=id===33?1:0,fixtureSeed=Array.from({length:10000},(_,i)=>i+1).find(s=>shuffleDecks(s)[deckIndex][0]===id);
  assert.ok(fixtureSeed);
  const e=newEnvelope({mode:'Classic',seats:[{name:'Computer',token:0,level:'Medium'},{name:'Human',token:1,level:null}]},{seed:fixtureSeed,matchId:'ptux02-'+cfg.speed,preferences:{sound:false,motion:'system',speed:cfg.speed}});
  if(id===1)e.state.players[0].position=32;
  e.state=applyCommand(e.state,{matchId:e.state.matchId,actor:0,seq:0,kind:'roll',d1:1,d2:id===33?3:1});e.stats.commands=1;
  assert.equal(e.state.phase,'card');assert.equal(e.state.deck,cfg.deck);
  const p=await browser.newPage({viewport:{width:cfg.width,height:cfg.height}}),errors=[],failures=[];
  p.on('pageerror',x=>errors.push(x.message));p.on('response',r=>{if(r.status()>=400&&/potopoly/.test(r.url()))failures.push(r.url());});
  await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
  await p.addInitScript(({key,save})=>{
   localStorage.setItem(key,save);
   window.__cardDwell={start:null,end:null,seq:null,closedSeq:null,id:null,image:null};
   document.addEventListener('DOMContentLoaded',()=>{
    const d=document.querySelector('#pt-card-dialog'),art=document.querySelector('#pt-card-art'),record=window.__cardDwell;
    new MutationObserver(()=>{
     if(d.open&&d.dataset.revealReady==='true'&&record.start===null){record.start=performance.now();record.seq=JSON.parse(localStorage.getItem(key)).state.seq;record.id=Number(d.dataset.cardId);record.image={width:art.naturalWidth,height:art.naturalHeight,visible:art.getBoundingClientRect().width>0};}
     if(!d.open&&record.start!==null&&record.end===null){record.end=performance.now();record.closedSeq=JSON.parse(localStorage.getItem(key)).state.seq;}
    }).observe(d,{attributes:true,attributeFilter:['open','data-reveal-ready']});
   });
  },{key:LOCAL_KEY,save:JSON.stringify(e)});
  await p.goto(origin+'/games/potopoly/');await p.waitForFunction(()=>!document.querySelector('#pt-resume')?.disabled&&!!document.querySelector('#pt-resume'),null,{timeout:60000});await p.locator('#pt-resume').click();
  if(cfg.speed==='step')await p.locator('#pt-step').click();
  try{await p.waitForFunction(()=>window.__cardDwell.start!==null,null,{timeout:20000});}catch(e){console.error('PTUX02 card startup diagnostics',JSON.stringify({cfg,errors,failures,status:await p.locator('#pt-status').textContent(),state:await p.evaluate(key=>JSON.parse(localStorage.getItem(key)),LOCAL_KEY)}));throw e;}
  assert.equal(await p.locator('#pt-card-title').textContent(),CARDS[id-1].title);
  assert.equal(await p.locator('#pt-card-dialog').getAttribute('data-controller'),'computer');
  assert.equal(await p.locator('#pt-card-continue').isDisabled(),true);
  await p.keyboard.press('Escape');
  assert.equal(await p.locator('#pt-card-dialog').evaluate(d=>d.open),true,'cannot dismiss computer card prematurely');
  await p.waitForFunction(()=>window.__cardDwell.end!==null,null,{timeout:10000});
  const dwell=await p.evaluate(()=>window.__cardDwell);
  assert.equal(dwell.id,id);assert.ok(dwell.image.width>0&&dwell.image.height>0&&dwell.image.visible);assert.equal(dwell.seq,2);assert.equal(dwell.closedSeq,2);
  assert.ok(dwell.end-dwell.start>=1490,'computer card display at least 1500ms (10ms observer tolerance)');
  if(cfg.speed==='step'){assert.equal(await p.locator('#pt-step').isDisabled(),false);assert.equal(await p.evaluate(key=>JSON.parse(localStorage.getItem(key)).state.seq,LOCAL_KEY),2);}
  assert.deepEqual(errors,[]);assert.deepEqual(failures,[]);
  cardScenarios.push({cfg,id,visibleMs:dwell.end-dwell.start,artwork:dwell.image,sequenceHeld:true});console.log('PTUX02 computer card PASS',JSON.stringify(cardScenarios.at(-1)));await p.close();
 }
 await writeFile(resolve(out,'BROWSER.json'),JSON.stringify({status:'PASS',origin,runtime,scenarios,cardScenarios,productionMultiplayer:false},null,2)+'\n');
}finally{await browser.close();}
