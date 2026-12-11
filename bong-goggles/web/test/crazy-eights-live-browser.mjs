import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
import {performance} from 'node:perf_hooks';
const latency=[];
const {CE5_BASE:base,CE5_COOKIE_NAME:name,CE5_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,5);
const browser=await chromium.launch({headless:true});
const out='../../qualification/ce-5';await mkdir(out,{recursive:true});
const api='/social-api/v1';
const lobby=base+'/games/rooms/crazy-eights';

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
 for(const n of [2,3,4]){
  const width=n===2?1366:n===3?768:390,height=n===2?768:n===3?1024:844;
  const peers=await Promise.all(Array.from({length:n},(_,i)=>open(i,width,height)));
  const outsider=await open(4,width,height);
  try{
   const host=peers[0].page;
   await host.goto(lobby);
   const form=host.locator('[data-classic-room-create]');
   await form.locator('[name=seatCount]').selectOption(String(n));
   await form.locator('[name=visibility]').selectOption('public');
   // Trigger an ordinary shell update while the draft is populated.
   const originalForm=await form.elementHandle();
   assert.ok(originalForm);
   await host.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));
   // Use direct DOM evaluation and locator waits, not waitForFunction's
   // string-evaluation polling, which violates the production CSP.
   await poll(async()=>!(await originalForm.evaluate(el=>el.isConnected)),15000);
   await form.locator('[name=seatCount]').waitFor({state:'visible'});
   assert.equal(await form.locator('[name=seatCount]').inputValue(),String(n));
   assert.equal(await form.locator('[name=visibility]').inputValue(),'public');
   const [created]=await Promise.all([host.waitForResponse(r=>r.request().method()==='POST'&&new URL(r.url()).pathname===api+'/classic-rooms'),form.getByRole('button',{name:'Create room'}).click()]);
   assert.equal(created.request().postDataJSON().seatCount,n,'submitted player count');
   assert.equal(created.request().postDataJSON().visibility,'public');
   await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
   const room=host.url().split('/').at(-1),roomPath='/classic-rooms/'+room;
   const initial=await request(host,roomPath);assert.equal(initial.status(),200);
   const initialRoom=(await initial.json()).room;
   assert.equal(initialRoom.id,room);assert.equal(initialRoom.seatCount,n,'authoritative created room seat count');assert.equal(initialRoom.seats.length,n);
   console.log('CE5 CREATE seats='+n+' verified');
   for(let i=1;i<n;i++){
    const p=peers[i].page,link=p.locator('a[href="/games/rooms/'+room+'"]');
    await poll(async()=>{await p.goto(lobby);try{await link.waitFor({timeout:2500});return true;}catch{return false;}},30000);
    const observations=[];
    const observe=async response=>{
     if(response.request().method()!=='GET'||!response.url().includes('/social-api/v1/'))return;
     const path=new URL(response.url()).pathname;
     if(!['/social-api/v1/me','/social-api/v1/classic-rooms','/social-api/v1/classic-rooms/friends','/social-api/v1'+roomPath].includes(path))return;
     const entry={path,status:response.status()};
     if(path.endsWith(roomPath)){try{const data=await response.json();const r=data.room;entry.room=r?{id:r.id,gameId:r.gameId,revision:r.revision,status:r.status,visibility:r.visibility,seats:r.seats.map(s=>({index:s.index,controller:s.controller}))}:null;}catch{entry.invalidJSON=true;}}
     if(observations.length<40)observations.push(entry);
    };
    p.on('response',observe);
    try{
     await link.click();
     const join=p.locator('[data-classic-room-action="join"][data-room-seat="'+i+'"] button');
     await join.click();
     const viewer=(await (await request(p,'/me')).json()).profile.subject;
     await poll(async()=>{const r=await request(p,roomPath);if(!r.ok())return false;const seat=(await r.json()).room.seats[i];return seat.controller==='human'&&seat.subject===viewer;});
     console.log('CE5 JOIN seats='+n+' seat='+i+' verified');
    }catch(error){
     const me=await request(p,'/me'),detail=await request(p,roomPath);
     const identity=me.ok()?(await me.json()).profile?.subject:null;
     const room=detail.ok()?(await detail.json()).room:null;
     const diagnostic={players:n,seat:i,route:new URL(p.url()).pathname,meStatus:me.status(),detailStatus:detail.status(),room:room?{id:room.id,gameId:room.gameId,revision:room.revision,status:room.status,visibility:room.visibility,seatCount:room.seatCount,seats:room.seats.map(s=>({index:s.index,controller:s.controller,isViewer:identity!==null&&s.subject===identity}))}:null,notices:await p.locator('.classic-room__notice').allTextContents(),joinControls:await p.locator('[data-classic-room-action="join"]').evaluateAll(xs=>xs.map(x=>x.dataset.roomSeat)),responses:observations};
     await writeFile(out+'/join-failure-'+n+'-'+i+'.json',JSON.stringify(diagnostic,null,2));
     console.error('CE5 JOIN FAILURE '+JSON.stringify(diagnostic));
     throw error;
    }finally{p.off('response',observe);}

   }
   await host.reload();await host.locator('[data-ce-room-start] button').click();
   await host.waitForURL(/\/games\/crazy-eights\/play\?session=/);
   const url=host.url(),id=new URL(url).searchParams.get('session');
   for(const peer of peers.slice(1))await peer.page.goto(url);
   const ready=async p=>{await p.locator('.ce-game').waitFor();await p.locator('.classic-room-chat [role=status]').filter({hasText:'Connected'}).waitFor();};
   await Promise.all(peers.map(x=>ready(x.page)));
   await outsider.page.goto(url);
   assert.equal((await request(outsider.page,'/classic-sessions/'+id)).status(),404);
   assert.equal((await request(outsider.page,roomPath+'/chat')).status(),404);
   assert.equal(await outsider.page.locator('.ce-game').count(),0);
   const checkViews=async()=>{
    const snapshots=await Promise.all(peers.map(x=>read(x.page,id)));
    if(!snapshots.every(s=>s.sequence===snapshots[0].sequence))return false;
    const seen=new Set();
    for(let i=0;i<n;i++){
     const s=snapshots[i],v=s.privateView;
     assert.equal(s.viewerSeat,i);assert.equal(s.seatCount,n);
     for(const k of ['hands','stock','seed','engineState','shuffle'])assert.ok(!Object.hasOwn(v,k));
     assert.equal(v.hand.length,v.handCounts[i]);
     assert.equal(v.handCounts.reduce((a,b)=>a+b,0)+v.stockCount+v.discardCount,52);
     assert.equal(v.topDiscard,snapshots[0].privateView.topDiscard);
     for(const card of v.hand){assert.ok(!seen.has(card));seen.add(card);}
     const shown=await peers[i].page.locator('.ce-hand button[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card).sort());
     if(s.status==='active'&&JSON.stringify(shown)!==JSON.stringify([...v.hand].sort()))return false;
    }return true;
   };
   await poll(checkViews);
   const before=await read(host,id),actor=peers[before.turnSeat].page;
   const v=(await read(actor,id)).privateView;
   const move=v.legal.length?{type:'play',card:v.legal[0]}:{type:v.pendingDraw||v.stockCount||v.recyclable?'draw':'pass'};
   const wrong={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};
   assert.ok([400,403,409].includes((await request(peers[(before.turnSeat+1)%n].page,'/classic-sessions/'+id+'/action',wrong)).status()));
   let nav=0;actor.on('framenavigated',f=>{if(f===actor.mainFrame())nav++;});
   const mounted=await actor.locator('.ce-game').elementHandle();
   const control=actor.locator('button[data-ce-action="'+move.type+'"]'+(move.card?'[data-card="'+move.card+'"]':''));
   await poll(async()=>await control.isVisible()&&await control.isEnabled());
   const [response]=await Promise.all([actor.waitForResponse(r=>r.url().endsWith('/classic-sessions/'+id+'/action')&&r.request().method()==='POST'),control.click()]);
   assert.equal(response.status(),200);
   const sent=response.request().postDataJSON(),ack=(await response.json()).acknowledgement;
   assert.equal(ack.requestId,sent.requestId);assert.equal(ack.sequence,before.sequence+1);
   await poll(checkViews);assert.equal(actor.url(),url);assert.equal(nav,0);assert.ok(await mounted.evaluate(e=>e.isConnected));
   const retry=await request(actor,'/classic-sessions/'+id+'/action',sent);
   assert.equal(retry.status(),200);assert.equal((await retry.json()).acknowledgement.sequence,ack.sequence);
   await actor.context().setOffline(true);await actor.waitForTimeout(2200);await actor.context().setOffline(false);
   await ready(actor);await poll(checkViews);
   const msg='CE5 '+n+' <script>literal</script>';
   await host.locator('.classic-room-chat textarea').fill(msg);await host.getByRole('button',{name:'Send',exact:true}).click();
   for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
   for(let i=0;i<n;i++)await peers[i].page.screenshot({path:out+'/'+n+'-'+i+'.png'});
   await host.goto(base+'/account/games');const link=host.locator('[data-ce-my-games] a[href="/games/crazy-eights/play?session='+id+'"]');await link.waitFor();await link.click();await ready(host);
   await peers[0].context.clearCookies();await poll(async()=>await host.locator('.ce-game').count()===0);
   await peers[0].context.addCookies([{name,value:cookies[0],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await ready(host);
   // End through actual authoritative actions, then request a new lobby.
   for(let step=0;step<500;step++){
    const s=await read(host,id);if(s.status!=='active')break;
    const p=peers[s.turnSeat].page,w=(await read(p,id)).privateView;
    const m=w.phase==='choose-suit'?{type:'choose-suit',suit:'hearts'}:w.legal.length?{type:'play',card:w.legal[0]}:{type:w.pendingDraw||w.stockCount||w.recyclable?'draw':'pass'};
    // Pace the synthetic full-round completion; respect server throttling without altering limits.
    await new Promise(resolve=>setTimeout(resolve,1000));
    const body={requestId:crypto.randomUUID(),expectedSequence:s.sequence+1,action:'move',move:m};
    let rr=await request(p,'/classic-sessions/'+id+'/action',body);
    for(let attempt=0;rr.status()===429&&attempt<3;attempt++){
     const retryAfter=rr.headers()['retry-after'];
     const seconds=Number(retryAfter);
     const delay=retryAfter&&Number.isFinite(seconds)?Math.max(1000,seconds*1000):retryAfter&&Number.isFinite(Date.parse(retryAfter))?Math.max(1000,Date.parse(retryAfter)-Date.now()):60000;
     assert.ok(delay<=120000,'rate-limit recovery exceeds test deadline');
     console.log('Crazy Eights synthetic match throttled; respecting retry delay '+delay+'ms');
     await new Promise(resolve=>setTimeout(resolve,delay));
     rr=await request(p,'/classic-sessions/'+id+'/action',body);
    }
    assert.equal(rr.status(),200);
    const committed=await rr.json();
    assert.equal(committed.acknowledgement.requestId,body.requestId);
    assert.equal(committed.acknowledgement.sequence,body.expectedSequence);
   }
   assert.notEqual((await read(host,id)).status,'active');
   await host.getByRole('button',{name:'Rematch',exact:true}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
   assert.notEqual(host.url(),base+'/games/rooms/'+room);
   console.log('CE5 PASS seats='+n+' viewport='+width+'x'+height+' isolation retry reconnect chat history rematch');
  }finally{await Promise.allSettled([...peers,outsider].map(x=>x.context.close()));}
 }
}finally{await browser.close();}
