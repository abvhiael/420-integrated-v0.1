import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
import {performance} from 'node:perf_hooks';
const latency=[];
const {EU8_BASE:base,EU8_COOKIE_NAME:name,EU8_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,5);
const browser=await chromium.launch({headless:true});
const out='../../qualification/eu-8';await mkdir(out,{recursive:true});
const api='/social-api/v1';
const lobby=base+'/games/rooms/euchre';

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
 for(const n of [4]){
  const width=n===2?1366:n===3?768:390,height=n===2?768:n===3?1024:844;
  const peers=await Promise.all(Array.from({length:n},(_,i)=>open(i,width,height)));
  const outsider=await open(4,width,height);
  try{
   const host=peers[0].page;
   await host.goto(lobby);
   const form=host.locator('[data-classic-room-create]');
   await form.locator('[name=seatCount]').selectOption('4');
   await form.locator('[name=visibility]').selectOption('public');
   // Trigger an ordinary shell update while the draft is populated.
   const originalForm=await form.elementHandle();
   assert.ok(originalForm);
   await host.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));
   // Use direct DOM evaluation and locator waits, not waitForFunction's
   // string-evaluation polling, which violates the production CSP.
   await poll(async()=>!(await originalForm.evaluate(el=>el.isConnected)),15000);
   await form.locator('[name=seatCount]').waitFor({state:'visible'});
   assert.equal(await form.locator('[name=seatCount]').inputValue(),'4');
   assert.equal(await form.locator('[name=visibility]').inputValue(),'public');
   const [created]=await Promise.all([host.waitForResponse(r=>r.request().method()==='POST'&&new URL(r.url()).pathname===api+'/classic-rooms'),form.getByRole('button',{name:'Create room'}).click()]);
   assert.equal(created.request().postDataJSON().seatCount,4,'submitted player count');
   assert.equal(created.request().postDataJSON().visibility,'public');
   await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
   const room=host.url().split('/').at(-1),roomPath='/classic-rooms/'+room;
   const initial=await request(host,roomPath);assert.equal(initial.status(),200);
   const initialRoom=(await initial.json()).room;
   assert.equal(initialRoom.id,room);assert.equal(initialRoom.seatCount,4,'authoritative created room seat count');assert.equal(initialRoom.seats.length,4);
   console.log('EU8 CREATE seats='+n+' verified');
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
     console.log('EU8 JOIN seats='+n+' seat='+i+' verified');
    }catch(error){
     const me=await request(p,'/me'),detail=await request(p,roomPath);
     const identity=me.ok()?(await me.json()).profile?.subject:null;
     const room=detail.ok()?(await detail.json()).room:null;
     const diagnostic={players:n,seat:i,route:new URL(p.url()).pathname,meStatus:me.status(),detailStatus:detail.status(),room:room?{id:room.id,gameId:room.gameId,revision:room.revision,status:room.status,visibility:room.visibility,seatCount:room.seatCount,seats:room.seats.map(s=>({index:s.index,controller:s.controller,isViewer:identity!==null&&s.subject===identity}))}:null,notices:await p.locator('.classic-room__notice').allTextContents(),joinControls:await p.locator('[data-classic-room-action="join"]').evaluateAll(xs=>xs.map(x=>x.dataset.roomSeat)),responses:observations};
     await writeFile(out+'/join-failure-'+n+'-'+i+'.json',JSON.stringify(diagnostic,null,2));
     console.error('EU8 JOIN FAILURE '+JSON.stringify(diagnostic));
     throw error;
    }finally{p.off('response',observe);}

   }
   for(let i=n;i<4;i++){
    await host.reload();
    const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');
    await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(i-n)%3]);
    await bot.getByRole('button').click();
    await poll(async()=>{const r=await request(host,roomPath);return r.ok()&&(await r.json()).room.seats[i].controller==='bot';});
   }
   const roomState=(await (await request(host,roomPath)).json()).room;
   assert.deepEqual(roomState.seats.map(s=>s.team),[0,1,0,1]);
   await host.reload();await host.locator('[data-eu-room-start] button').click();
   await host.waitForURL(/\/games\/euchre\/play\?session=/);
   const url=host.url(),id=new URL(url).searchParams.get('session');
   for(const peer of peers.slice(1))await peer.page.goto(url);
   const ready=async p=>{await p.locator('.eu-game').waitFor();await p.locator('.classic-room-chat [role=status]').filter({hasText:'Connected'}).waitFor();};
   await Promise.all(peers.map(x=>ready(x.page)));
   await outsider.page.goto(url);
   assert.equal((await request(outsider.page,'/classic-sessions/'+id)).status(),404);
   assert.equal((await request(outsider.page,roomPath+'/chat')).status(),404);
   assert.equal(await outsider.page.locator('.eu-game').count(),0);
   const checkViews=async()=>{
    const snapshots=await Promise.all(peers.map(x=>read(x.page,id)));
    if(!snapshots.every(s=>s.sequence===snapshots[0].sequence))return false;
    const seen=new Set();
    for(let i=0;i<n;i++){
     const s=snapshots[i],v=s.privateView;
     assert.equal(s.viewerSeat,i);assert.equal(s.seatCount,4);
     for(const k of ['hands','kitty','seed','engineState','journal','shuffle'])assert.ok(!Object.hasOwn(v,k));
     assert.equal(v.hand.length,v.handCounts[i]);
     assert.deepEqual(v.teams,[0,1,0,1]);
     assert.equal(v.trump,snapshots[0].privateView.trump);assert.deepEqual(v.scores,snapshots[0].privateView.scores);
     for(const card of v.hand){assert.ok(!seen.has(card));seen.add(card);}
     const shown=await peers[i].page.locator('.eu-hand button[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card).sort());
     if(s.status==='active'&&JSON.stringify(shown)!==JSON.stringify([...v.hand].sort()))return false;
    }return true;
   };
   await poll(checkViews);
   await poll(async()=>{const s=await read(host,id);return s.status==='active'&&s.turnSeat<n;},60000);
   const before=await read(host,id),actor=peers[before.turnSeat].page;
   const v=(await read(actor,id)).privateView;
   const move=v.legal.find(m=>m.type==='call'&&m.alone)||v.legal[0];
   assert.ok(move);
   const wrong={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};
   assert.ok([400,403,404,409].includes((await request(n>1?peers[(before.turnSeat+1)%n].page:outsider.page,'/classic-sessions/'+id+'/action',wrong)).status()));
   let nav=0;actor.on('framenavigated',f=>{if(f===actor.mainFrame())nav++;});
   const mounted=await actor.locator('.eu-game').elementHandle();
   if(move.alone)await actor.locator('[data-eu-alone]').check();
   const control=actor.locator('button[data-eu-action="'+move.type+'"]'+(move.card?'[data-card="'+move.card+'"]':'')+(move.suit?'[data-suit="'+move.suit+'"]':''));
   await poll(async()=>await control.isVisible()&&await control.isEnabled(),30000);
   const [response]=await Promise.all([actor.waitForResponse(r=>r.url().endsWith('/classic-sessions/'+id+'/action')&&r.request().method()==='POST'),control.click()]);
   assert.equal(response.status(),200);
   const sent=response.request().postDataJSON(),ack=(await response.json()).acknowledgement;
   assert.equal(ack.requestId,sent.requestId);assert.equal(ack.sequence,before.sequence+1);
   await poll(checkViews);assert.equal(actor.url(),url);assert.equal(nav,0);assert.ok(await mounted.evaluate(e=>e.isConnected));
   const retry=await request(actor,'/classic-sessions/'+id+'/action',sent);
   assert.equal(retry.status(),200);assert.equal((await retry.json()).acknowledgement.sequence,ack.sequence);
   await actor.context().setOffline(true);await actor.waitForTimeout(2200);await actor.context().setOffline(false);
   await ready(actor);await poll(checkViews);
   const msg='EU8 '+n+' <script>literal</script>';
   await host.locator('.classic-room-chat textarea').fill(msg);await host.getByRole('button',{name:'Send',exact:true}).click();
   for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
   for(let i=0;i<n;i++)await peers[i].page.screenshot({path:out+'/'+n+'-'+i+'.png'});
   await host.goto(base+'/account/games');const link=host.locator('[data-eu-my-games] a[href="/games/euchre/play?session='+id+'"]');await link.waitFor();await link.click();await ready(host);
   await peers[0].context.clearCookies();await poll(async()=>await host.locator('.eu-game').count()===0);
   await peers[0].context.addCookies([{name,value:cookies[0],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await ready(host);

   // All four peers are human: state is stable between deliberate submissions.
   const endpoint='/classic-sessions/'+id;
   const reject=async(p,body)=>{
    const prior=await read(host,id);
    const r=await request(p,endpoint+'/action',body);
    assert.ok([400,401,403,404,409,413,422].includes(r.status()),'unexpected rejection '+r.status());
    assert.equal((await read(host,id)).sequence,prior.sequence);
   };
   const inspect=async()=>{
    const snapshots=await Promise.all(peers.map(x=>read(x.page,id)));
    for(let i=0;i<4;i++){
     const p=peers[i].page,v=snapshots[i].privateView;
     const hidden=snapshots.flatMap((s,j)=>i===j?[]:s.privateView.hand).filter(c=>c!==v.upcard);
     const raw=JSON.stringify(snapshots[i]);
     for(const c of hidden)assert.ok(!raw.includes(JSON.stringify(c)),'opponent card in response');
     const html=await p.content();
     const stores=await p.evaluate(()=>JSON.stringify({local:Object.entries(localStorage),session:Object.entries(sessionStorage)}));
     for(const c of hidden){
      assert.ok(!html.includes('data-card="'+c+'"'),'opponent card in HTML');
      assert.ok(!stores.includes(c),'opponent card in storage');
     }
     const events=await request(p,endpoint+'/events?after=0');
     assert.equal(events.status(),200);
     const eventRaw=await events.text();
     for(const c of hidden)assert.ok(!eventRaw.includes(JSON.stringify(c)),'opponent card in events');
     for(const k of ['engineState','kitty','seed','hands','journal'])assert.ok(!eventRaw.includes('"'+k+'"'));
    }
   };
   await inspect();
   let discardSeen=false,playSeen=false,scoringSeen=false;
   for(let step=0;step<30;step++){
    const before=await read(host,id);
    if(before.status!=='active'||before.privateView.phase==='hand-over'){scoringSeen=true;break;}
    const p=peers[before.turnSeat].page,v=(await read(p,id)).privateView;
    const move=v.legal.find(m=>m.type==='call')||v.legal[0];
    const body={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};
    if(v.phase==='discard'||v.phase==='play'){
     await reject(p,{...body,move:{...move,card:'forged:card'}});
     const enemy=(await read(peers[(before.turnSeat+1)%4].page,id)).privateView.hand.find(c=>!v.hand.includes(c));
     if(enemy)await reject(p,{...body,move:{...move,card:enemy}});
     discardSeen ||= v.phase==='discard';playSeen ||= v.phase==='play';
    }
    await reject(outsider.page,body);
    await reject(p,{...body,expectedSequence:before.sequence+2});
    await reject(p,{...body,move:{...move,revision:move.revision+1}});
    await new Promise(r=>setTimeout(r,1000));
    let r=await request(p,endpoint+'/action',body);
    assert.equal(r.status(),200);
    const accepted=await read(host,id);
    r=await request(p,endpoint+'/action',body);
    assert.equal(r.status(),200);
    assert.equal((await read(host,id)).sequence,accepted.sequence);
    await reject(p,{...body,requestId:crypto.randomUUID()});
    await poll(checkViews);
    if(v.phase==='discard'||accepted.privateView.phase==='hand-over')await inspect();
   }
   assert.ok(discardSeen&&playSeen&&scoringSeen);
   console.log('EU8 PASS authenticated network storage HTML events replay and scoring');
  }finally{await Promise.allSettled([...peers,outsider].map(x=>x.context.close()));}
 }
}finally{await browser.close();}
