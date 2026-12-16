import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
const {GF7_BASE:base,GF7_COOKIE_NAME:name,GF7_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,60);
const browser=await chromium.launch({headless:true});
const out='../../qualification/gf7';await mkdir(out,{recursive:true});
const api=base+'/social-api/v1',lobby=base+'/games/rooms/go-fish';
let scenario=0;
async function open(i,width,height){const context=await browser.newContext({viewport:{width,height},ignoreHTTPSErrors:true});await context.addCookies([{name,value:cookies[scenario*5+i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);const page=await context.newPage();assert.equal((await page.request.get(api+'/me')).status(),200);return {context,page};}
async function read(p,id){const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session;}
async function poll(fn,timeout=30000){const end=Date.now()+timeout;while(Date.now()<end){if(await fn())return;await new Promise(r=>setTimeout(r,250));}throw Error('condition timed out');}
try{
const selected=[2,3,4];
for(const n of selected){const variant=['best-of-1','best-of-3','best-of-5'][[2,3,4].indexOf(n)];
 scenario=[2,3,4].indexOf(n);
 const human=n===2?1:2;
 const width=n===2?1366:n===3?768:390,height=n===2?768:n===3?1024:844;
 const peers=await Promise.all(Array.from({length:human},(_,i)=>open(i,width,height)));const outsider=await open(4,width,height);
 try{
 const host=peers[0].page;await host.goto(lobby);
 const form=host.locator('[data-classic-room-create]');
 try{await form.waitFor({state:'visible',timeout:15000});}catch(error){const diagnostic=await host.evaluate(()=>({path:location.pathname,heading:document.querySelector('main')?.innerText?.slice(0,2000),state:document.querySelector('#app')?.dataset.state??null}));await writeFile(out+'/lobby-failure-'+n+'-'+variant+'.json',JSON.stringify(diagnostic,null,2));await host.screenshot({path:out+'/lobby-failure-'+n+'-'+variant+'.png'});console.error('GF7 LOBBY FAILURE '+JSON.stringify(diagnostic));throw error;}
 await form.locator('[name=seatCount]').selectOption(String(n));await form.locator('[name=visibility]').selectOption('public');await form.locator('[name=gfFormat]').selectOption(variant);
 await form.getByRole('button',{name:'Create room'}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
 const room=host.url().split('/').at(-1),roomPath=api+'/classic-rooms/'+room;
 const roomRead=async p=>{const r=await p.request.get(roomPath);assert.equal(r.status(),200);return (await r.json()).room;};
 assert.equal((await roomRead(host)).variantId,variant);
 for(let i=1;i<human;i++){const p=peers[i].page;const link=p.locator('a[href="/games/rooms/'+room+'"]');await poll(async()=>{await p.goto(lobby);try{await link.waitFor({timeout:2500});return true;}catch{return false;}});await link.click();await p.waitForURL(base+'/games/rooms/'+room);const changed=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await p.locator('[data-classic-room-action="join"][data-room-seat="'+i+'"] button').click();const joined=await changed;assert.equal(joined.status(),200,'join seat '+i+' rejected');await poll(async()=> (await roomRead(p)).seats[i].controller==='human');}
 for(let i=human;i<n;i++){await host.reload();const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(n+i-3)%3]);const changed=host.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await bot.getByRole('button').click();const response=await changed;const submitted=response.request().postDataJSON();assert.equal(submitted.action,'bot');assert.equal(submitted.seat,i);if(response.status()!==200){const current=await roomRead(host);throw Error('GF7 bot assignment rejected: '+JSON.stringify({status:response.status(),seat:i,revision:current.revision,submittedRevision:submitted.expectedRevision,controller:current.seats[i].controller}));}await poll(async()=> (await roomRead(host)).seats[i].controller==='bot');}
 await host.reload();await host.locator('[data-gf-room-start] button').click();await host.waitForURL(/\/games\/go-fish\/play\?session=/);
 const url=host.url(),id=new URL(url).searchParams.get('session');for(const peer of peers.slice(1))await peer.page.goto(url);
 const ready=async p=>{await p.locator('.gf-local-frame').waitFor({timeout:20000});await p.locator('.gf-network-chat .classic-room-chat textarea').waitFor();};
 await Promise.all(peers.map(x=>ready(x.page)));
 await outsider.page.goto(url);assert.equal((await outsider.page.request.get(api+'/classic-sessions/'+id)).status(),404);
 assert.equal(await outsider.page.locator('.gf-local-frame').count(),0);
 const before=await read(host,id);assert.equal(before.privateView.variant,variant);
 for(let i=0;i<human;i++){const s=await read(peers[i].page,id);assert.equal(s.viewerSeat,i);assert.equal(s.privateView.hand.length,s.privateView.sizes[i]);for(const k of ['seed','hands','pond','deck'])assert.ok(!Object.hasOwn(s.privateView,k));}
 const wrong={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move:{type:'ask',revision:before.privateView.revision,target:1,rank:'invalid'}};
 assert.ok([400,403,409].includes((await host.request.post(api+'/classic-sessions/'+id+'/action',{data:wrong})).status()));
 const msg='GF7 '+n+' <script>literal</script>';await host.locator('.gf-network-chat textarea').fill(msg);await host.locator('.gf-network-chat').getByRole('button',{name:'Send',exact:true}).click();
 for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
 assert.equal((await outsider.page.request.get(roomPath+'/chat')).status(),404);

 // First human turn: lose the response after a real commit, then reload.
 assert.equal(before.turnSeat,0);
 const v=before.privateView,card=v.hand[0],[rank,suit]=card.split(':');
 const target=v.sizes.findIndex((count,i)=>i!==0&&count>0);assert.ok(target>=0);
 await host.getByRole('button',{name:'Select '+rank+' of '+suit,exact:true}).click();
 await host.getByRole('button',{name:new RegExp('Ask Player '+(target+1)+' ·')}).click();
 let lost=null,command=null;
 await host.route('**/classic-sessions/'+id+'/action',async route=>{
  command=route.request().postDataJSON();const response=await route.fetch();assert.equal(response.status(),200);lost=await response.json();await route.abort('failed');
 },{times:1});
 await host.getByRole('button',{name:'Ask for rank',exact:true}).click();
 await poll(()=>lost!==null);
 await host.reload();await ready(host);
 const duplicate=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:command});assert.equal(duplicate.status(),200);assert.equal((await duplicate.json()).acknowledgement.sequence,command.expectedSequence);
 const stale={...command,requestId:crypto.randomUUID()};
 assert.ok([400,403,409].includes((await host.request.post(api+'/classic-sessions/'+id+'/action',{data:stale})).status()));
 const conflicting={...command,move:{...command.move,rank:'invalid'}};
 assert.ok([400,403,409].includes((await host.request.post(api+'/classic-sessions/'+id+'/action',{data:conflicting})).status()));
 const tab=await host.context().newPage();await tab.goto(url);await ready(tab);
 await host.context().setOffline(true);await host.waitForTimeout(2000);await host.context().setOffline(false);await ready(host);await ready(tab);
 const recovered=await read(host,id);assert.ok(recovered.sequence>=lost.session.sequence);
 await poll(async()=>Number(await tab.locator('.gf-local-frame').getAttribute('data-revision'))>=lost.session.privateView.revision);
 await tab.close();
 // Remove authentication, then restore it; no private board survives revocation.
 await host.context().clearCookies();await host.locator('.gf-local-frame').waitFor({state:'detached',timeout:20000});
 assert.equal((await host.request.get(api+'/classic-sessions/'+id)).status(),401);
 await host.context().addCookies([{name,value:cookies[scenario*5+4],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await host.reload();
 assert.equal((await host.request.get(api+'/classic-sessions/'+id)).status(),404);
 await host.context().addCookies([{name,value:cookies[scenario*5],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await host.reload();await ready(host);
 await host.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();
 await host.goto(base+'/account/games');const resume=host.locator('[data-gf-my-games] a[href="/games/go-fish/play?session='+id+'"]');await resume.waitFor();await resume.click();await ready(host);
 await host.screenshot({path:out+'/'+n+'-recovered.png',fullPage:true});
 // Explicit resignation is authoritative, not inferred from a connection loss.
 let ended;for(let attempt=0;attempt<20;attempt++){const final=await read(host,id);const r=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{requestId:crypto.randomUUID(),expectedSequence:final.sequence+1,action:'resign'}});if(r.status()===200){ended=(await r.json()).session;break;}assert.equal(r.status(),409);}
 assert.equal(ended?.status,'resigned');
 const rematchPath=api+'/classic-sessions/'+id+'/rematch',rematchRequest={requestId:crypto.randomUUID()};
 assert.equal((await outsider.page.request.post(rematchPath,{data:rematchRequest})).status(),404);
 const created=await host.request.post(rematchPath,{data:rematchRequest});assert.equal(created.status(),201);const nextRoom=(await created.json()).room;assert.equal(nextRoom.variantId,variant);assert.notEqual(nextRoom.id,room);
 const repeated=await host.request.post(rematchPath,{data:rematchRequest});assert.equal(repeated.status(),201);assert.equal((await repeated.json()).room.id,nextRoom.id);
 assert.equal((await read(host,id)).status,'resigned');

 console.log('GF7 BROWSER PASS seats='+n+' variant='+variant+' humans='+human);
 }catch(error){await peers[0].page.screenshot({path:out+'/failure-'+n+'.png',fullPage:true}).catch(()=>{});throw error;}finally{await Promise.all([...peers,outsider].map(x=>x.context.close()));}
}
}finally{await browser.close();}
