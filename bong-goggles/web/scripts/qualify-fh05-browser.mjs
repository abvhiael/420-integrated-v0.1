import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const base=process.env.FH05_BASE,cookies=process.env.FH05_COOKIES.split(','),name=process.env.FH05_COOKIE_NAME;
const out=resolve(process.env.FH05_EVIDENCE||'../../qualification/fh05/browser');
await mkdir(out,{recursive:true});const browser=await chromium.launch();const errors=[];
const path='/core/five-hundred-online.html',action=(p,a)=>p.locator('button[data-action="'+a+'"]');
const contexts=[],pages=[];
async function wait(p,fn,arg){await p.waitForFunction(fn,arg,{timeout:30000});}
async function state(p,id){const r=await p.request.get(base+'/social-api/v1/classic-sessions/'+id);assert.equal(r.status(),200,await r.text());return (await r.json()).session;}
async function readRoom(p,id){const r=await p.request.get(base+'/social-api/v1/classic-rooms/'+id);assert.equal(r.status(),200);return (await r.json()).room;}
const idOf=(p,k)=>new URL(p.url()).searchParams.get(k);
async function choose(p,s,bidFirst=false){
 const v=s.privateView;
 if(v.phase==='bidding'){
  if(bidFirst){await p.locator('#fh-online-bid').selectOption('6-spades');await action(p,'bid').click();}else await action(p,'pass').click();
 }else if(v.phase==='kitty-discard'||v.phase==='nullo-discard'||v.phase==='nullo-exchange'){
  const n=v.phase==='kitty-discard'?6:1;for(const c of v.hand.slice(-n))await p.locator('[data-card="'+c+'"]').click();await action(p,'confirm').click();
 }else if(v.phase==='playing'){const c=v.legalCards[0];await p.locator('[data-card="'+c.card+'"]').click();if(c.nominate)await p.locator('#fh-online-nomination').selectOption(c.nominate);await action(p,'confirm').click();}
 else if(v.phase==='hand-complete')await action(p,'advance').click();else throw Error('unexpected phase '+v.phase);
}
try{
 for(let i=0;i<4;i++){const ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport:i===0?{width:1440,height:900}:{width:390,height:844}});contexts.push(ctx);await ctx.addCookies([{name,value:cookies[i],url:base,secure:true,httpOnly:true}]);const p=await ctx.newPage();pages.push(p);p.on('pageerror',e=>errors.push(e.message));}
 const host=pages[0];await host.goto(base+path);await action(host,'create').waitFor();await action(host,'create').click();await host.waitForURL('**?room=*');const room=idOf(host,'room');assert.ok(room);
 for(let i=1;i<4;i++){
  const p=pages[i];await p.goto(base+path+'?room='+room);
  await p.locator('[data-action="join"][data-seat="'+i+'"]').click();
  await wait(p,seat=>document.querySelector('[data-room-seat="'+seat+'"]')?.textContent.includes('You'),i);
 }
 await action(host,'start').waitFor({timeout:30000});await action(host,'start').click();await host.waitForURL('**?match=*');const id=idOf(host,'match');assert.ok(id);
 for(const p of pages.slice(1))await p.goto(base+path+'?match='+id);
 const all=async()=>Promise.all(pages.map(p=>state(p,id)));
 let views=await all();assert.equal(new Set(views.map(x=>x.viewerSeat)).size,4);
 const cards=views.flatMap(x=>x.privateView.hand);assert.equal(cards.length,40);assert.equal(new Set(cards).size,40);
 for(let i=0;i<4;i++){await wait(pages[i],seq=>Number(document.querySelector('[data-sequence]')?.dataset.sequence)===seq,1);assert.deepEqual(await pages[i].locator('[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card)),views[i].privateView.hand);}
 // Lose the response after the real server commits, then reload the browser
 // with the original exact request ID retained in sessionStorage.
 let s=views[0],actor=pages[s.turnSeat],lost=null,requests=[];
 await actor.route('**/social-api/v1/classic-sessions/'+id+'/action',async r=>{
  const body=r.request().postDataJSON();requests.push(body);
  if(!lost){const res=await r.fetch();assert.equal(res.status(),200);lost=body;await r.abort();}else await r.continue();
 });
 await choose(actor,views[s.turnSeat],true);
 for(let i=0;!lost&&i<100;i++)await new Promise(r=>setTimeout(r,50));assert.ok(lost,'server did not commit lost response');
 await actor.reload();
 await wait(actor,()=>Number(document.querySelector('[data-sequence]')?.dataset.sequence)>=2);
 assert.ok(lost);assert.ok(requests.length>=2);assert.deepEqual(requests[1],lost);
 views=await all();assert.ok(views.every(x=>x.sequence===2));await actor.unroute('**/social-api/v1/classic-sessions/'+id+'/action');
 // Play the remaining auction, six-card discard and two completed tricks
 // through distinct authenticated browser contexts.
 let moves=1,holdSeen=false;
 while(moves<18){
  views=await all();s=views[0];if(s.status!=='active')break;actor=pages[s.turnSeat];const v=views[s.turnSeat];
  await wait(actor,seq=>Number(document.querySelector('[data-sequence]')?.dataset.sequence)===seq&&!document.querySelector('[data-hold]'),s.sequence);
  await choose(actor,v);await wait(actor,seq=>Number(document.querySelector('[data-sequence]')?.dataset.sequence)>seq,s.sequence);
  moves++;
  if(await actor.locator('[data-hold]').count()){holdSeen=true;await actor.locator('[data-hold]').waitFor({state:'detached',timeout:5000});}
 }
 assert.ok(holdSeen);views=await all();assert.ok(views.every(x=>x.sequence===views[0].sequence));assert.ok(views.every(x=>JSON.stringify(x.privateView.scores)===JSON.stringify(views[0].privateView.scores)));
 const before=views[1];await pages[1].reload();await wait(pages[1],seq=>Number(document.querySelector('[data-sequence]')?.dataset.sequence)===seq,before.sequence);assert.deepEqual(await pages[1].locator('[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card)),before.privateView.hand);
 await host.screenshot({path:resolve(out,'desktop-recovered.jpg'),type:'jpeg',quality:75,fullPage:true});await pages[1].screenshot({path:resolve(out,'mobile-recovered.jpg'),type:'jpeg',quality:75,fullPage:true});
 assert.equal(await pages[1].evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
 assert.deepEqual(errors,[]);
 const result={authenticatedContexts:4,room,match:id,sequence:views[0].sequence,acceptedCommands:views[0].sequence-1,duplicateResponseLossRecovery:true,refreshRecovery:true,privateHands:true,completedTrickHold:true,errors};
 await writeFile(resolve(out,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');console.log('FH05 BROWSER PASS '+JSON.stringify(result));
}finally{await browser.close();}
