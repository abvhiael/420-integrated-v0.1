import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
import {performance} from 'node:perf_hooks';
const latency=[];
const {DM62_BASE:base,DM62_COOKIE_NAME:name,DM62_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,5);
const browser=await chromium.launch({headless:true});
const out='../../qualification/dm-62';await mkdir(out,{recursive:true});
const api='/social-api/v1';
const lobby=base+'/games/rooms/dominoes';
const key=t=>t.low+':'+t.high;
async function open(i,width,height){
 const context=await browser.newContext({viewport:{width,height},ignoreHTTPSErrors:true});
 await context.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
 const page=await context.newPage();
 assert.equal((await page.request.get(base+api+'/me')).status(),200);
 return {context,page};
}
async function request(p,path,body){const response=body===undefined?await p.request.get(base+api+path):await p.request.post(base+api+path,{data:body});return response;}
async function read(p,id){const r=await request(p,'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session;}
async function poll(fn,timeout=20000){const deadline=Date.now()+timeout;while(Date.now()<deadline){if(await fn())return;await new Promise(r=>setTimeout(r,250));}throw Error('condition timed out');}
try{
 for(const n of [2,3,4])for(const mode of ['human','computer','mixed']){
  const human=mode==='human'?n:mode==='computer'?1:Math.max(1,n-1);
  const width=n===2?1366:n===3?768:390,height=n===2?768:n===3?1024:844;
  const peers=await Promise.all(Array.from({length:human},(_,i)=>open(i,width,height)));
  const outsider=await open(4,width,height);
  try{
   const host=peers[0].page;
   await host.goto(lobby);
   const form=host.locator('[data-classic-room-create]');
   await form.locator('[name=seatCount]').selectOption(String(n));
   await form.locator('[name=visibility]').selectOption('public');
   await form.locator('[name=dmTarget]').selectOption('250');
   await form.getByRole('button',{name:'Create room'}).click();
   await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
   const room=host.url().split('/').at(-1),roomPath='/classic-rooms/'+room;
   const created=await request(host,roomPath);assert.equal(created.status(),200);const initialRoom=(await created.json()).room;assert.equal(initialRoom.visibility,'public');assert.equal(initialRoom.seatCount,n);assert.equal(initialRoom.seats.length,n);
   for(let i=1;i<human;i++){
    const p=peers[i].page;
    // The room catalogue is a snapshot. Revisit it while publication catches up;
    // require actual discoverability and a clickable rendered room, never bypass it.
    const link=p.locator('a[href="/games/rooms/'+room+'"]');
    await poll(async()=>{
     await p.goto(lobby);
     try{await link.waitFor({state:'visible',timeout:2500});return true;}
     catch{return false;}
    },30000);
    await link.click();
    await p.waitForURL(base+'/games/rooms/'+room);
    const join=p.locator('[data-classic-room-action="join"][data-room-seat="'+i+'"]');
    try{await join.getByRole('button').click();}catch(error){const detail=await request(p,roomPath),me=await request(p,'/me');const r=detail.ok()?(await detail.json()).room:null;const identity=me.ok()?(await me.json()).profile?.subject:null;const diagnostic={seats:n,mode,seat:i,detailStatus:detail.status(),meStatus:me.status(),room:r?{visibility:r.visibility,status:r.status,revision:r.revision,seatCount:r.seatCount,seats:r.seats.map(s=>({index:s.index,controller:s.controller,isViewer:s.subject===identity}))}:null,joinControls:await p.locator('[data-classic-room-action="join"]').evaluateAll(xs=>xs.map(x=>x.dataset.roomSeat)),notices:await p.locator('.classic-room__notice').allTextContents()};await writeFile(out+'/join-failure-'+n+'-'+mode+'-'+i+'.json',JSON.stringify(diagnostic,null,2));console.error('DM JOIN FAILURE '+JSON.stringify(diagnostic));throw error;}
    await poll(async()=>{const r=await request(p,roomPath);return r.ok()&&(await r.json()).room.seats[i].controller==='human';});
   }
   for(let i=human;i<n;i++){
    await host.reload();
    const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');
    await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(i-1)%3]);
    await bot.getByRole('button').click();
    await poll(async()=>{const r=await request(host,roomPath);return r.ok()&&(await r.json()).room.seats[i].controller==='bot';});
   }
   await host.reload();
   await host.locator('[data-dm-room-start] button').click();
   await host.waitForURL(/\/games\/dominoes\/play\?session=/);
   const url=host.url(),id=new URL(url).searchParams.get('session');
   for(const peer of peers.slice(1))await peer.page.goto(url);
   const ready=async p=>{await p.locator('.dm-game').waitFor();await p.locator('.classic-room-chat [role=status]').filter({hasText:'Connected'}).waitFor();};
   await Promise.all(peers.map(x=>ready(x.page)));
   await outsider.page.goto(url);
   assert.equal((await request(outsider.page,'/classic-sessions/'+id)).status(),404);
   assert.equal((await request(outsider.page,roomPath+'/chat')).status(),404);
   assert.equal(await outsider.page.locator('.dm-game').count(),0);
   const checkViews=async()=>{
    const snapshots=await Promise.all(peers.map(x=>read(x.page,id)));
    if(!snapshots.every(x=>x.sequence===snapshots[0].sequence))return false;
    const seen=new Set();
    for(let i=0;i<human;i++){
     const s=snapshots[i],v=s.privateView;
     assert.equal(s.viewerSeat,i);assert.equal(s.seatCount,n);
     for(const forbidden of ['hands','seed','boneyard','engineState'])assert.ok(!Object.hasOwn(v,forbidden));
     assert.equal((v.hand??[]).length,v.handCounts[i]);
     assert.deepEqual(v.board,snapshots[0].privateView.board);
     for(const t of v.hand??[]){assert.ok(!seen.has(key(t)));seen.add(key(t));}
     const rack=await peers[i].page.locator('.dm-rack [data-tile]').evaluateAll(xs=>xs.map(x=>x.dataset.tile).sort());
     if(JSON.stringify(rack)!==JSON.stringify((v.hand??[]).map(key).sort()))return false;
    }return true;
   };
   await poll(checkViews);
   await poll(async()=>{const s=await read(host,id);return s.status==='active'&&s.turnSeat<human;});
   const before=await read(host,id),actor=peers[before.turnSeat].page;
   const move=await actor.evaluate(async s=>(await import('/core/dominoes-ui.js')).dominoesLegalView(s.privateView,s.viewerSeat)[0],await read(actor,id));
   assert.ok(move);
   const command={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};
   if(human>1){const wrong=await request(peers[(before.turnSeat+1)%human].page,'/classic-sessions/'+id+'/action',command);assert.ok([403,409,400].includes(wrong.status()));}
   let navigations=0;actor.on('framenavigated',f=>{if(f===actor.mainFrame())navigations++;});
   const mounted=await actor.locator('.dm-game').elementHandle();
   let sent,requestAt,commitAt,selectionMs=null;
   const capture=r=>{if(r.method()==='POST'&&r.url().endsWith('/classic-sessions/'+id+'/action')){sent=r.postDataJSON();requestAt=performance.now();}};
   actor.on('request',capture);
   const commit=async control=>{
    // Attach both handlers immediately: a failed click must not leave an unhandled response waiter.
    commitAt=performance.now();
    const [response]=await Promise.all([actor.waitForResponse(r=>r.url().endsWith('/classic-sessions/'+id+'/action')&&r.request().method()==='POST'),control.click()]);
    return response;
   };
   let response;
   if(move.kind==='place'){
    const tile=actor.locator('[data-tile="'+key(move.tile)+'"]');
    const end=actor.locator('[data-endpoint="'+move.endpoint+'"]');
    // Authoritative bot advancement can precede the next rendered poll. Wait for the actual legal control before timing.
    await poll(async()=>await tile.isVisible()&&await tile.isEnabled());
    const originalTile=await tile.elementHandle();
    const originalEnd=await end.elementHandle();
    const selectedAt=performance.now();
    await tile.click();
    await actor.locator('[data-tile="'+key(move.tile)+'"][aria-pressed=true]').waitFor();
    selectionMs=performance.now()-selectedAt;
    assert.ok(await originalTile.evaluate(e=>e.isConnected),'selection replaced tile node');
    assert.ok(await originalEnd.evaluate(e=>e.isConnected),'selection replaced placement node');
    assert.ok(await end.isEnabled(),'selected placement not enabled');
    response=await commit(end);
   }else{
    const control=actor.locator('[data-action="'+move.kind+'"]');
    // A visible control may still be disabled while the rendered state catches up
    // with authoritative bot advancement. Measure readiness separately from dispatch.
    const readinessStarted=performance.now();
    await poll(async()=>await control.isVisible()&&await control.isEnabled(),6000);
    console.log('DM9 CONTROL READY '+JSON.stringify({seats:n,mode,kind:move.kind,readinessMs:performance.now()-readinessStarted}));
    response=await commit(control);
   }
   const ackAt=performance.now();assert.equal(response.status(),200);
   const result=await response.json();assert.equal(result.acknowledgement.requestId,sent.requestId);assert.equal(result.acknowledgement.sequence,before.sequence+1);
   await poll(async()=> (await read(host,id)).sequence>=before.sequence+1);
   await poll(checkViews);
   const syncedAt=performance.now();
   const row={seats:n,mode,viewport:width+'x'+height,kind:move.kind,selectionMs,dispatchMs:requestAt-commitAt,ackMs:ackAt-commitAt,convergenceMs:syncedAt-commitAt};
   for(const [metric,limit] of Object.entries({dispatchMs:1000,ackMs:2500,convergenceMs:6000}))assert.ok(Number.isFinite(row[metric])&&row[metric]>=0&&row[metric]<=limit,JSON.stringify(row));
   if(selectionMs!==null)assert.ok(selectionMs<=1000,JSON.stringify(row));
   latency.push(row);console.log('DM9 LATENCY '+JSON.stringify(row));
   assert.equal(actor.url(),url);assert.equal(navigations,0);assert.ok(await mounted.evaluate(e=>e.isConnected));
   const retry=await request(actor,'/classic-sessions/'+id+'/action',sent);assert.equal(retry.status(),200);assert.equal((await retry.json()).acknowledgement.sequence,before.sequence+1);
   actor.off('request',capture);
   await actor.context().setOffline(true);
   await actor.waitForTimeout(2200);
   await actor.context().setOffline(false);
   await ready(actor);await poll(checkViews);
   const msg='DM62 '+n+' '+mode+' <script>literal</script>';
   await host.locator('.classic-room-chat textarea').fill(msg);
   await host.getByRole('button',{name:'Send',exact:true}).click();
   for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
   assert.equal((await request(outsider.page,roomPath+'/chat')).status(),404);
   for(let i=0;i<human;i++){
    const p=peers[i].page;assert.equal(await p.locator('.dm-player').count(),n);
    const layout=await p.evaluate(()=>({width:document.documentElement.scrollWidth,height:document.documentElement.scrollHeight,innerWidth,innerHeight,board:document.querySelector('.dm-board').getBoundingClientRect().toJSON()}));
    assert.ok(layout.width<=width+1,JSON.stringify(layout));assert.ok(layout.board.width>0&&layout.board.height>0);
    if(width>=1280)assert.ok(layout.height<=height+1&&layout.board.bottom<=height+1,JSON.stringify(layout));
    await p.screenshot({path:out+'/'+n+'-'+mode+'-'+i+'.png'});
   }
   if(n===2&&mode==='human'){
    // Browser close/reopen and authentication loss use the actual HTTP session.
    const original=await read(host,id),hostContext=host.context();
    await host.close();const reopened=await hostContext.newPage();await reopened.goto(url);await ready(reopened);
    assert.equal((await read(reopened,id)).viewerSeat,original.viewerSeat);
    await reopened.goto(base+'/account/games');await reopened.locator('[data-dm-my-games] a[href="/games/dominoes/play?session='+id+'"]').waitFor();
    await reopened.locator('[data-dm-my-games] a[href="/games/dominoes/play?session='+id+'"]').click();await ready(reopened);
    await hostContext.clearCookies();await poll(async()=>await reopened.locator('.dm-game').count()===0);
    await hostContext.addCookies([{name,value:cookies[4],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
    assert.equal((await request(reopened,'/classic-sessions/'+id)).status(),404);
    await reopened.waitForTimeout(2000);assert.equal(await reopened.locator('.dm-game').count(),0);
    await hostContext.addCookies([{name,value:cookies[0],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await ready(reopened);
    const now=await read(reopened,id),requestId=crypto.randomUUID();
    // Simulate response loss after a real committed command, retaining the exact browser recovery record.
    const me=await (await request(reopened,'/me')).json();
    const identity=await reopened.evaluate(async data=>(await import('/core/account-identity.js')).normalizeAccountIdentity(data),me);
    assert.ok(identity?.subject);
    const body={requestId,expectedSequence:now.sequence+1,action:'resign'};
    await reopened.evaluate(({actor,id,seat,body})=>localStorage.setItem('dm.pending.v1:'+actor+':'+id,JSON.stringify({actor,id,seat,body})),{actor:identity.subject,id,seat:now.viewerSeat,body});
    await reopened.close();const commandPage=await hostContext.newPage();
    assert.equal((await request(commandPage,'/classic-sessions/'+id+'/action',body)).status(),200);
    await commandPage.goto(url);await commandPage.getByRole('button',{name:'Request rematch'}).waitFor();
    await poll(async()=>await commandPage.evaluate(({actor,id})=>localStorage.getItem('dm.pending.v1:'+actor+':'+id)===null,{actor:identity.subject,id}));
    assert.equal((await read(commandPage,id)).sequence,body.expectedSequence);
    await commandPage.getByRole('button',{name:'Request rematch'}).click();await commandPage.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
    console.log('DM7 PASS reopen auth-loss account-switch reauth durable-retry history rematch');
   }
   console.log('DM62 PASS seats='+n+' mode='+mode+' viewport='+width+'x'+height);
  }catch(error){console.error('DM9 scenario failure seats='+n+' mode='+mode,error);throw error;}
  finally{await Promise.allSettled([...peers,outsider].map(x=>x.context.close()));}
 }
 assert.equal(latency.length,9);
 await writeFile(out+'/dm9-latency.json',JSON.stringify({environment:'isolated authenticated Chromium and PostgreSQL',clock:'Node monotonic performance.now; includes Playwright interaction overhead',limitsMs:{selectionMs:1000,dispatchMs:1000,ackMs:2500,convergenceMs:6000},samples:latency},null,2)+'\n');
}finally{await browser.close();}
