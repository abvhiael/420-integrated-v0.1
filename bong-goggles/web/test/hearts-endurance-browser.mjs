import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
const {HR9_BASE:base,HR9_COOKIE_NAME:name,HR9_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const focused=process.env.HR9_SCOPE==='remaining';
const cookies=raw.split(','),out='../../qualification/hr9-browser',api=base+'/social-api/v1';
assert.equal(cookies.length,15);
await mkdir(out,{recursive:true});const browser=await chromium.launch({headless:true}),metrics={local:null,online:[],rematches:[]};
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const read=async(p,id)=>{const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session;};
async function poll(fn,timeout=20000){const end=Date.now()+timeout;while(Date.now()<end){if(await fn())return;await sleep(100);}throw Error('condition timed out');}
try{
 if(!focused){
 const context=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1366,height:768}}),page=await context.newPage(),errors=[];
 page.on('pageerror',e=>errors.push(e.message));
 await page.addInitScript(()=>{window.hrTiming=[];const native=window.setTimeout;window.setTimeout=function(cb,delay,...args){if(delay===1500&&typeof cb==='function'){const started=performance.now();return native.call(this,(...a)=>{window.hrTiming.push(performance.now()-started);cb(...a)},delay,...args);}return native.call(this,cb,delay,...args)};});
 await page.goto(base+'/games/hearts/play');await page.getByLabel('Target score',{exact:true}).selectOption('50');for(let i=1;i<4;i++)await page.getByLabel('Seat '+(i+1),{exact:true}).selectOption(['easy','medium','hard'][i-1]);await page.getByRole('button',{name:'Start local match'}).click();await page.locator('.hr-local-game').waitFor();
 const cdp=await context.newCDPSession(page);await cdp.send('HeapProfiler.collectGarbage');const baseline=await cdp.send('Runtime.getHeapUsage');const started=Date.now();let actions=0;
 while(Date.now()-started<180000||actions<40){
  const frame=page.locator('.hr-local-game'),phase=await frame.getAttribute('data-phase'),revision=await frame.getAttribute('data-revision');
  if(phase==='finished'){await page.getByRole('button',{name:'Rematch',exact:true}).click();continue;}
  if(phase==='between-rounds'){await page.getByRole('button',{name:'Next round',exact:true}).click();continue;}
  const turn=Number(await frame.getAttribute('data-turn'));
  if(turn===0){if(phase==='pass'){for(let j=0;j<3;j++)await page.locator('.hr-hand [data-card]').nth(j).click();await page.getByRole('button',{name:'Pass selected cards'}).click();}else await page.locator('.hr-hand button:not([disabled])').first().click();}
  else await poll(async()=>await frame.getAttribute('data-revision')!==revision,15000);
  assert.notEqual(await frame.getAttribute('data-revision'),revision,'local move stalled');actions++;
 }
 const timing=await page.evaluate(()=>window.hrTiming);assert.ok(timing.length>=20);for(const ms of timing)assert.ok(ms>=1490&&ms<2500,'local pacing '+ms);assert.equal(errors.length,0,errors.join('\n'));assert.equal(await page.evaluate(()=>performance.getEntriesByType('navigation').length),1);await cdp.send('HeapProfiler.collectGarbage');const retained=await cdp.send('Runtime.getHeapUsage');assert.ok(retained.usedSize<baseline.usedSize+32*1024*1024,'browser heap growth');metrics.local={actions,elapsedMs:Date.now()-started,pacingMs:timing,baselineHeap:baseline.usedSize,retainedHeap:retained.usedSize};await page.screenshot({path:out+'/local-endurance.png'});await context.close();console.log('HR9 LOCAL PASS actions='+actions);
 }
 for(const [scenario,humans] of (focused?[[1,2],[2,3]]:[[0,1],[1,2],[2,3]])){
  const peers=[];for(let i=0;i<humans;i++){const ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport:scenario===0?{width:1366,height:768}:scenario===1?{width:768,height:1024}:{width:390,height:844}});await ctx.addCookies([{name,value:cookies[scenario*5+i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);peers.push({ctx,page:await ctx.newPage()});}
  const host=peers[0].page;const ids=new Set();const errors=[];for(const p of peers)p.page.on('pageerror',e=>errors.push(e.message));
  try{
  await host.goto(base+'/games/rooms/hearts');const form=host.locator('[data-classic-room-create]');await form.waitFor();await form.locator('[name=seatCount]').selectOption('4');await form.locator('[name=visibility]').selectOption('public');await form.getByRole('button',{name:'Create room'}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
  let room=host.url().split('/').at(-1);
  async function joinPeers(invited=false){
   const roomPath=api+'/classic-rooms/'+room;
   const roomRead=async p=>{const response=await p.request.get(roomPath);assert.equal(response.status(),200);return (await response.json()).room;};
   for(let i=1;i<humans;i++){
    const p=peers[i].page;await p.goto(base+'/games/rooms/'+room);
    const before=await roomRead(p);assert.equal(before.seats[i].controller,invited?'invited':'empty','expected seat controller');
    if(invited)assert.equal(before.visibility,'private');
    const action=invited?'accept':'join';
    const button=p.locator('[data-classic-room-action="'+action+'"][data-room-seat="'+i+'"] button');
    await button.waitFor({state:'visible',timeout:15000});
    const [response]=await Promise.all([p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change'),button.click()]);
    assert.equal(response.status(),200,action+' seat '+i);
    assert.equal(response.request().postDataJSON().action,action);
    await poll(async()=> (await roomRead(p)).seats[i].controller==='human');
   }
   const ready=await roomRead(host);
   if(invited)assert.equal(ready.status,'ready','rematch must be ready after invitation acceptance');
  }
  await joinPeers();
  for(let i=humans;i<4;i++){await host.reload();const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(i+scenario-1)%3]);const changed=host.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/change'));await bot.getByRole('button').click();assert.equal((await changed).status(),200);}
  for(let cycle=0;cycle<4;cycle++){
   const started=Date.now();await host.goto(base+'/games/rooms/'+room);await host.locator('[data-hr-room-start] button').click();await host.waitForURL(/\/games\/hearts\/play\?session=/);
   const id=new URL(host.url()).searchParams.get('session');assert.ok(!ids.has(id));ids.add(id);for(const peer of peers.slice(1))await peer.page.goto(host.url());await Promise.all(peers.map(p=>p.page.locator('.hr-network-frame').waitFor()));
   if(cycle===0){let bots=0;for(let j=0;j<60&&bots<4;j++){
    let state=await read(host,id);assert.equal(state.status,'active');
    if(state.turnSeat<humans){const p=peers[state.turnSeat].page,v=(await read(p,id)).privateView;await poll(async()=>Number(await p.locator('.hr-network-frame').getAttribute('data-revision'))===v.revision);
     if(v.phase==='pass'){for(let k=0;k<3;k++)await p.locator('.hr-hand [data-card]').nth(k).click();}const response=p.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/action'));if(v.phase==='pass')await p.getByRole('button',{name:'Pass selected cards'}).click();else if(v.phase==='between-rounds')await p.getByRole('button',{name:'Next round'}).click();else await p.locator('.hr-hand button:not([disabled])').first().click();assert.equal((await response).status(),200);
    }else{const prior=state.sequence,t=Date.now();await poll(async()=>{state=await read(host,id);return state.sequence>prior;},10000);assert.equal(state.sequence,prior+1);const elapsed=Date.now()-t;assert.ok(elapsed<3500,'online bot stalled');metrics.online.push({humans,elapsedMs:elapsed});bots++;}
   }assert.ok(bots>=4);await host.screenshot({path:out+'/online-'+humans+'.png'});}
   let ended;for(let i=0;i<20;i++){const state=await read(host,id);const result=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{requestId:crypto.randomUUID(),expectedSequence:state.sequence+1,action:'resign'}});if(result.status()===200){ended=(await result.json()).session;break;}assert.equal(result.status(),409);}assert.equal(ended?.status,'resigned');
   if(cycle<3){const req={requestId:crypto.randomUUID()},path=api+'/classic-sessions/'+id+'/rematch';const result=await host.request.post(path,{data:req});assert.equal(result.status(),201);const next=(await result.json()).room;assert.notEqual(next.id,room);const dup=await host.request.post(path,{data:req});assert.equal(dup.status(),201);assert.equal((await dup.json()).room.id,next.id);room=next.id;await joinPeers(true);}
   metrics.rematches.push({humans,cycle,elapsedMs:Date.now()-started});
  }
  assert.equal(ids.size,4);assert.equal(errors.length,0,errors.join('\n'));console.log('HR9 LIFECYCLE PASS humans='+humans);
  }catch(error){await host.screenshot({path:out+'/failure-'+humans+'.png',fullPage:true}).catch(()=>{});throw error;}finally{await Promise.all(peers.map(p=>p.ctx.close()));}
 }
}finally{await browser.close();await writeFile(out+'/lifecycle.json',JSON.stringify(metrics,null,2));}
