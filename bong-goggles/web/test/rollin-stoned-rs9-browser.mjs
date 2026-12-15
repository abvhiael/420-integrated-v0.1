import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
const {RS9_BASE:base,RS9_COOKIE_NAME:name,RS9_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,60);
const browser=await chromium.launch({headless:true});
const out='../../qualification/rs9';await mkdir(out,{recursive:true});
const api=base+'/social-api/v1',lobby=base+'/games/rooms/rollin-stoned';
let scenario=0;
async function open(i,width,height){const context=await browser.newContext({viewport:{width,height},ignoreHTTPSErrors:true});await context.addCookies([{name,value:cookies[scenario*5+i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);const page=await context.newPage();assert.equal((await page.request.get(api+'/me')).status(),200);return {context,page};}
async function read(p,id){const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session;}
async function poll(fn,timeout=30000){const end=Date.now()+timeout;while(Date.now()<end){if(await fn())return;await new Promise(r=>setTimeout(r,250));}throw Error('condition timed out');}
try{
for(const n of [2,3,4])for(const variant of ['classic','double','triple','deluxe']){
 scenario=([2,3,4].indexOf(n)*4)+['classic','double','triple','deluxe'].indexOf(variant);
 const human=variant==='classic'?n:variant==='double'?1:n-1;
 const width=n===2?1366:n===3?768:390,height=n===2?768:n===3?1024:844;
 const peers=await Promise.all(Array.from({length:human},(_,i)=>open(i,width,height)));const outsider=await open(4,width,height);
 try{
 const host=peers[0].page;await host.goto(lobby);
 const form=host.locator('[data-classic-room-create]');
 try{await form.waitFor({state:'visible',timeout:15000});}catch(error){const diagnostic=await host.evaluate(()=>({path:location.pathname,heading:document.querySelector('main')?.innerText?.slice(0,2000),state:document.querySelector('#app')?.dataset.state??null}));await writeFile(out+'/lobby-failure-'+n+'-'+variant+'.json',JSON.stringify(diagnostic,null,2));await host.screenshot({path:out+'/lobby-failure-'+n+'-'+variant+'.png'});console.error('RS9 LOBBY FAILURE '+JSON.stringify(diagnostic));throw error;}
 await form.locator('[name=seatCount]').selectOption(String(n));await form.locator('[name=visibility]').selectOption('public');await form.locator('[name=rsFormat]').selectOption(variant);
 await form.getByRole('button',{name:'Create room'}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
 const room=host.url().split('/').at(-1),roomPath=api+'/classic-rooms/'+room;
 const roomRead=async p=>{const r=await p.request.get(roomPath);assert.equal(r.status(),200);return (await r.json()).room;};
 assert.equal((await roomRead(host)).variantId,variant);
 for(let i=1;i<human;i++){const p=peers[i].page;const link=p.locator('a[href="/games/rooms/'+room+'"]');await poll(async()=>{await p.goto(lobby);try{await link.waitFor({timeout:2500});return true;}catch{return false;}});await link.click();await p.waitForURL(base+'/games/rooms/'+room);const changed=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await p.locator('[data-classic-room-action="join"][data-room-seat="'+i+'"] button').click();const joined=await changed;assert.equal(joined.status(),200,'join seat '+i+' rejected');await poll(async()=> (await roomRead(p)).seats[i].controller==='human');}
 for(let i=human;i<n;i++){await host.reload();const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(i-1)%3]);const changed=host.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await bot.getByRole('button').click();const response=await changed;const submitted=response.request().postDataJSON();assert.equal(submitted.action,'bot');assert.equal(submitted.seat,i);if(response.status()!==200){const current=await roomRead(host);throw Error('RS9 bot assignment rejected: '+JSON.stringify({status:response.status(),seat:i,revision:current.revision,submittedRevision:submitted.expectedRevision,controller:current.seats[i].controller}));}await poll(async()=> (await roomRead(host)).seats[i].controller==='bot');}
 await host.reload();await host.locator('[data-rs-room-start] button').click();await host.waitForURL(/\/games\/rollin-stoned\/play\?session=/);
 const url=host.url(),id=new URL(url).searchParams.get('session');for(const peer of peers.slice(1))await peer.page.goto(url);
 const ready=async p=>{await p.locator('.rs-live-board').waitFor();await p.locator('.classic-room-chat [role=status]').filter({hasText:'Connected'}).waitFor();};
 await Promise.all(peers.map(x=>ready(x.page)));await outsider.page.goto(url);assert.equal((await outsider.page.request.get(api+'/classic-sessions/'+id)).status(),404);assert.equal(await outsider.page.locator('.rs-live-board').count(),0);
 const before=await read(host,id);assert.equal(before.turnSeat,0);assert.equal(before.privateView.variant,variant);
 for(let i=0;i<human;i++){const s=await read(peers[i].page,id);assert.equal(s.viewerSeat,i);assert.equal(s.seatCount,n);assert.ok(!Object.hasOwn(s.privateView,'seed'));}
 const command={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move:{type:'roll',revision:before.privateView.revision}};
 if(human>1){const r=await peers[1].page.request.post(api+'/classic-sessions/'+id+'/action',{data:command});assert.ok([400,403,409].includes(r.status()));}
 // Actual API attacks from authenticated and unauthorized Chromium contexts.
 const endpoint=api+'/classic-sessions/'+id+'/action';
 const deny=async(p,body)=>assert.ok([400,401,403,404,409,413,422].includes((await p.request.post(endpoint,{data:body})).status()));
 await deny(outsider.page,command);
 await deny(host,{...command,move:{...command.move,values:[6,6,6,6,6]}});
 await deny(host,{...command,move:{type:'score',revision:before.privateView.revision,column:0,category:'chance',score:999}});
 await deny(host,{...command,move:{type:'hold',revision:before.privateView.revision,index:5,held:true}});
 await deny(host,{...command,expectedSequence:before.sequence+2});
 assert.equal((await read(host,id)).sequence,before.sequence);
 let sent;host.on('request',r=>{if(r.method()==='POST'&&r.url().endsWith('/action'))sent=r.postDataJSON();});
 const action=async selector=>{const [r]=await Promise.all([host.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/classic-sessions/'+id+'/action')),host.locator(selector).first().click()]);assert.equal(r.status(),200);const data=await r.json();assert.equal(data.acknowledgement.requestId,sent.requestId);return data;};
 // Lose the browser acknowledgement after the real server commits the roll.
 let lost=null;
 await host.route('**/classic-sessions/'+id+'/action',async route=>{const response=await route.fetch();assert.equal(response.status(),200);lost=await response.json();await route.abort('failed');},{times:1});
 await host.locator('[data-rs-action="roll"]').click();
 await poll(()=>lost!==null);
 const rolled=lost;
 await poll(async()=>{const s=await read(host,id);return s.sequence===rolled.session.sequence;});
 await ready(host);
 await host.locator('.rs-live-board[data-revision="'+rolled.session.privateView.revision+'"] [data-rs-action="hold"][data-index="0"]:enabled').waitFor({state:'visible'});
 assert.equal(await host.locator('[data-rs-action=hold]').first().isEnabled(),true);
 assert.deepEqual((await read(host,id)).privateView.dice,rolled.session.privateView.dice);
 assert.equal(rolled.session.privateView.rolls,1);assert.equal(rolled.session.sequence,before.sequence+1);assert.ok(rolled.session.privateView.dice.every(d=>d>=1&&d<=6));
 const retry=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:sent});assert.equal(retry.status(),200);assert.equal((await retry.json()).acknowledgement.sequence,rolled.session.sequence);
 await action('[data-rs-action="hold"][data-index="0"]');
 const held=await read(host,id);
 await host.context().setOffline(true);await host.waitForTimeout(1800);await host.context().setOffline(false);await ready(host);
 assert.deepEqual((await read(host,id)).privateView.held,held.privateView.held);
 const rerolled=await action('[data-rs-action="roll"]');assert.equal(rerolled.session.privateView.rolls,2);assert.equal(rerolled.session.privateView.dice[0],held.privateView.dice[0]);
 const stale={requestId:crypto.randomUUID(),expectedSequence:held.sequence+1,action:'move',move:{type:'roll',revision:held.privateView.revision}};
 assert.ok([400,403,409].includes((await host.request.post(api+'/classic-sessions/'+id+'/action',{data:stale})).status()));
 // Lose the scoring acknowledgement; recovery must not score twice.
 let lostScore=null,scoreCommand=null;
 await host.route('**/classic-sessions/'+id+'/action',async route=>{scoreCommand=route.request().postDataJSON();const response=await route.fetch();assert.equal(response.status(),200);lostScore=await response.json();await route.abort('failed');},{times:1});
 await host.locator('[data-rs-action="score"]').first().click();
 await poll(()=>lostScore!==null);
 await ready(host);
 const scored=await read(host,id);
 assert.deepEqual(scored.privateView.cards[0],lostScore.session.privateView.cards[0]);
 const duplicates=await Promise.all([1,2].map(()=>host.request.post(api+'/classic-sessions/'+id+'/action',{data:scoreCommand})));
 for(const duplicate of duplicates){assert.equal(duplicate.status(),200);assert.equal((await duplicate.json()).acknowledgement.sequence,scoreCommand.expectedSequence);}
 assert.deepEqual((await read(host,id)).privateView.cards[0],scored.privateView.cards[0]);
 const conflict=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{...scoreCommand,move:{type:'roll',revision:scoreCommand.move.revision}}});
 assert.ok([400,403,409].includes(conflict.status()));
 assert.equal(host.url(),url);
 await poll(async()=>{const s=await read(host,id);return s.privateView.cards[0].some(c=>c.cells.some(v=>v!==null));});
 await host.reload();await ready(host);assert.equal((await read(host,id)).viewerSeat,0);
 // Remove the authentication cookie and verify the projection is withdrawn.
 await host.context().clearCookies();
 await poll(async()=> (await host.request.get(api+'/classic-sessions/'+id)).status()===401);
 await host.locator('.rs-live-board').waitFor({state:'detached'});
 // Simulate a different authenticated principal in the same browser.
 await host.context().addCookies([{name,value:cookies[scenario*5+4],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
 assert.equal((await host.request.get(api+'/classic-sessions/'+id)).status(),404);
 await host.reload();assert.equal(await host.locator('.rs-live-board').count(),0);
 await host.context().addCookies([{name,value:cookies[scenario*5],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
 await host.reload();await ready(host);assert.equal((await read(host,id)).viewerSeat,0);
 const recovered=await open(0,width,height);
 try{
  const page=recovered.page;
  await page.goto(base+'/account/games');
  const select=page.getByLabel('Rollin’ Stoned variant');
  await select.waitFor();
  await select.selectOption(variant);
  const resume=page.locator('[data-rs-my-games] a[href="/games/rollin-stoned/play?session='+id+'"]');
  try{
   await resume.waitFor({state:'visible'});
   assert.equal(await select.inputValue(),variant);
   await resume.click();
   await ready(page);
   assert.equal((await read(page,id)).viewerSeat,0);
  }catch(error){
   const diagnostic=await page.evaluate(()=>({path:location.pathname,variant:document.querySelector('[aria-label="Rollin’ Stoned variant"]')?.value??null,historyMounted:!!document.querySelector('[data-rs-my-games]'),resumeLinks:document.querySelectorAll('[data-rs-my-games] a').length})).catch(()=>null);
   console.error('RS9 MY GAMES RECOVERY FAILURE '+JSON.stringify({n,variant,diagnostic}));
   await writeFile(out+'/my-games-failure-'+n+'-'+variant+'.json',JSON.stringify({n,variant,diagnostic},null,2));
   throw error;
  }
 }finally{await recovered.context.close();}
 const history=await host.request.get(api+'/classic-sessions/history-rollin-stoned');assert.equal(history.status(),200);const hist=(await history.json()).history;assert.equal(hist.matches.find(m=>m.id===id).variantId,variant);assert.equal(Object.keys(hist.variants).length,4);
 const other=await outsider.page.request.get(api+'/classic-sessions/history-rollin-stoned');assert.equal(other.status(),200);assert.ok(!(await other.json()).history.matches.some(m=>m.id===id));
 const msg='RS9 '+n+' '+variant+' <script>literal</script>';await host.locator('.classic-room-chat textarea').fill(msg);await host.getByRole('button',{name:'Send',exact:true}).click();
 for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
 assert.equal((await outsider.page.request.get(roomPath+'/chat')).status(),404);
 for(let i=0;i<human;i++)await peers[i].page.screenshot({path:out+'/'+n+'-'+variant+'-'+i+'.png'});
 // Release the host's active-room quota through the real session API.
 const final=await read(host,id);
 const ended=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{requestId:crypto.randomUUID(),expectedSequence:final.sequence+1,action:'resign'}});
 assert.equal(ended.status(),200);assert.equal((await ended.json()).session.status,'resigned');
 assert.equal((await roomRead(host)).status,'completed');
 const rematchPath=api+'/classic-sessions/'+id+'/rematch',rematchRequest={requestId:crypto.randomUUID()};
 assert.equal((await outsider.page.request.post(rematchPath,{data:rematchRequest})).status(),404);
 const rematches=await Promise.all([host.request.post(rematchPath,{data:rematchRequest}),host.request.post(rematchPath,{data:rematchRequest})]);for(const r of rematches)assert.equal(r.status(),201);const created=rematches[0];assert.equal((await rematches[1].json()).room.id,(await created.json()).room.id);
 const nextRoom=(await created.json()).room;assert.notEqual(nextRoom.id,room);assert.equal(nextRoom.variantId,variant);
 const repeated=await host.request.post(rematchPath,{data:rematchRequest});assert.equal(repeated.status(),201);assert.equal((await repeated.json()).room.id,nextRoom.id);
 const distinct=await host.request.post(rematchPath,{data:{requestId:crypto.randomUUID()}});assert.equal(distinct.status(),409);
 assert.equal((await read(host,id)).status,'resigned');
 console.log('RS9 BROWSER PASS seats='+n+' variant='+variant+' humans='+human);
 }catch(error){
  // Capture only bounded, non-secret diagnostic state. Never log cookies,
  // request IDs, private projections, or authenticated response bodies.
  const diagnostic=await peers[0].page.evaluate(()=>({path:location.pathname,board:document.querySelector('.rs-live-board')?.dataset.revision??null,phase:document.querySelector('.rs-live-board')?.dataset.phase??null,holdEnabled:!!document.querySelector('[data-rs-action="hold"]:enabled'),rollEnabled:!!document.querySelector('[data-rs-action="roll"]:enabled'),status:document.querySelector('.rs-live-status')?.textContent?.slice(0,160)??null})).catch(()=>null);
  await writeFile(out+'/scenario-failure-'+n+'-'+variant+'.json',JSON.stringify({n,variant,diagnostic},null,2));
  console.error('Scenario failure '+JSON.stringify({n,variant,diagnostic}));
  throw error;
 }finally{await Promise.all([...peers,outsider].map(x=>x.context.close()));}
}
}finally{await browser.close();}
