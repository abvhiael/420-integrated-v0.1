import assert from 'node:assert/strict';
import {chromium,webkit} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),out=resolve(root,'../../qualification/spades-pacing');
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const unexpected=[],results=[];
const server=createServer(async(req,res)=>{try{
 const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);
 if(path==='/favicon.ico'){res.writeHead(204);res.end();return;}
 if(req.method!=='GET'||!(/^\/core\/spades-[a-z0-9.-]+$/.test(path)||path==='/core/spades.css'||path.startsWith('/assets/games/spades/')||path==='/games/spades/play/'||path==='/games/spades/play/sw.js'||/^\/games\/spades\/play\/ai\/spades-[a-z-]+\.js$/.test(path))){unexpected.push(path);res.writeHead(403);res.end();return;}
 const p=path==='/games/spades/play/'?resolve(dist,'games/spades/play/index.html'):resolve(dist,'.'+path);if(!p.startsWith(dist+sep))throw Error('invalid path');
 const body=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream','Cache-Control':'no-store'});res.end(body);
 }catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
const board='[data-sp-tabletop][data-bound=true]',dialog='[data-sp-dialog]',save='bonggoggles.spades.local.v1',prefs='bonggoggles.spades.preferences.v1';
const btn=(p,a)=>p.locator('[data-sp-action="'+a+'"]');
const waitHuman=async p=>{await p.waitForFunction(b=>{const e=document.querySelector(b),notice=document.querySelector('[data-sp-save-status]')?.textContent??'';return /Local match paused|Saved game could not be opened/.test(notice)||e&&(e.dataset.spTurn==='0'||['hand-complete','match-complete'].includes(e.dataset.spPhase));},board,{timeout:30000});const notice=await p.locator('[data-sp-save-status]').textContent();assert.ok(!/Local match paused|Saved game could not be opened/.test(notice),notice);};
let browser,ctx,p,errors=[];
try{
 for(const [engine,level,reduced,width,height,seed] of [['chromium','easy',false,1440,900,0x5151],['chromium','medium',true,390,844,0x6161],['webkit','hard',true,390,844,0x7171]]){
  browser=await (engine==='webkit'?webkit:chromium).launch();
  ctx=await browser.newContext({viewport:{width,height},hasTouch:width<600,reducedMotion:reduced?'reduce':'no-preference',serviceWorkers:'block'});
  await ctx.addInitScript(({seed,prefs,level,reduced})=>{
   let x=seed;Object.defineProperty(crypto,'getRandomValues',{value(array){for(let i=0;i<array.length;i++){x^=x<<13;x^=x>>>17;x^=x<<5;x>>>=0;array[i]=x;}return array;}});
   localStorage.setItem(prefs,JSON.stringify({avatar:'player-default',sort:'suit',manual:null,reduced,difficulty:level}));
   window.pacingTrace=[];
   const sample=()=>{const h=document.querySelector('[data-sp-tabletop][data-bound=true]');if(!h)return;
    const cards=[...h.querySelectorAll('[data-sp-trick]')].filter(e=>e.querySelector('img.sp-card')).map(e=>({seat:Number(e.dataset.spTrick),card:e.querySelector('img.sp-card').alt}));
    const winner=h.querySelector('[data-sp-trick].sp-winner'),status=h.querySelector('[data-sp-status]')?.textContent??'',hold=h.dataset.spTrickHold==='true';
    const snapshot={phase:h.dataset.spPhase,turn:h.dataset.spTurn,hold,cards,winner:winner?Number(winner.dataset.spTrick):null,winnerName:winner?h.querySelector('[data-sp-seat="'+winner.dataset.spTrick+'"] strong')?.textContent:null,status,playDisabled:h.querySelector('[data-sp-action=play]')?.disabled,nextDisabled:h.querySelector('[data-sp-action=advance]')?.disabled,reviewOpen:h.querySelector('[data-sp-dialog]')?.open??false};
    const key=JSON.stringify(snapshot);if(window.pacingTrace.at(-1)?.key!==key)window.pacingTrace.push({key,time:performance.now(),...snapshot});
   };
   new MutationObserver(sample).observe(document,{childList:true,subtree:true,attributes:true,characterData:true});window.pacingSample=sample;
  },{seed,prefs,level,reduced});
  p=await ctx.newPage();errors=[];p.on('pageerror',e=>errors.push(e.message));
  await p.goto(origin+'/games/spades/play/');await p.locator(board).waitFor();await waitHuman(p);
  await btn(p,'bid').click();await p.locator('[data-sp-bid="3"]').click();await btn(p,'confirm-bid').click();await waitHuman(p);
  for(let i=0;i<13;i++){
   await p.locator('[data-sp-card].sp-legal').first().click();await btn(p,'play').click();await waitHuman(p);
  }
  await p.locator(dialog).waitFor();const final=await p.evaluate(async k=>(await import('/core/spades-local.js')).restoreSpadesLocal(localStorage.getItem(k)).match.project(0),save);
  assert.equal(final.lastReview.tricks.length,13);assert.equal(final.completedHands,1);
  const trace=await p.evaluate(()=>window.pacingTrace);
  const holds=[],intervals=[];let holdStart=null,previous=null,lastPlay=null;
  for(const t of trace){
   if(previous?.phase==='playing'&&t.cards.length===previous.cards.length+1&&t.cards.length>0){
    const actor=Number(previous.turn);
    if(previous.turn!==''&&actor!==0&&lastPlay!==null)intervals.push(t.time-lastPlay);
    lastPlay=t.time;
   }
   if(t.hold){
    assert.equal(t.cards.length,4,'four visible cards during completed trick');
    assert.ok(Number.isInteger(t.winner),'winner highlighted');
    assert.equal(t.status,t.winner===0?'You take the trick!':t.winnerName+' takes the trick!');
    assert.equal(t.playDisabled,true);assert.equal(t.nextDisabled,true);assert.equal(t.reviewOpen,false,'settlement must not cover held trick');
    if(!holdStart)holdStart=t;else assert.deepEqual(t.cards,holdStart.cards,'held cards must stay fixed');
   }else if(holdStart){
    assert.equal(t.cards.length,0,'completed trick cleared before next play');
    holds.push({ms:t.time-holdStart.time,winner:holdStart.winner});holdStart=null;lastPlay=t.time;
   }
   previous=t;
  }
  assert.equal(holds.length,13,'one visible hold for each completed trick');assert.ok(intervals.length>=13,'computer play intervals recorded');
  // DOM observation and render work can shift measured boundaries by a few milliseconds.
  assert.ok(holds.every(h=>h.ms>=995),JSON.stringify(holds));
  assert.ok(intervals.every(ms=>ms>=495),JSON.stringify(intervals));
  assert.deepEqual(holds.map(h=>h.winner),final.lastReview.tricks.map(t=>t.winner));assert.deepEqual(errors,[]);
  assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
  results.push({engine,level,reduced,width,height,holds,intervals,minHoldMs:Math.min(...holds.map(h=>h.ms)),minComputerPlayMs:Math.min(...intervals),status:'PASS'});
  await writeFile(resolve(out,engine+'-'+level+'-trace.json'),JSON.stringify(trace,null,2));
  await p.screenshot({path:resolve(out,engine+'-'+level+'-settlement.png')});
  await ctx.close();await browser.close();ctx=null;browser=null;p=null;
 }
 assert.deepEqual(unexpected,[]);await writeFile(resolve(out,'REPORT.json'),JSON.stringify({status:'PASS',results,unexpected},null,2)+'\n');
}catch(e){await writeFile(resolve(out,'REPORT.json'),JSON.stringify({status:'FAIL',results,unexpected,error:String(e),stack:e.stack,errors,diagnostic:p&&!p.isClosed()?await p.evaluate(()=>({notice:document.querySelector('[data-sp-save-status]')?.textContent,trace:window.pacingTrace})).catch(()=>null):null},null,2));throw e;}
finally{await ctx?.close();await browser?.close();await new Promise(r=>server.close(r));}
