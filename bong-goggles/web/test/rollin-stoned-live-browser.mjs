import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
const {RS6_BASE:base,RS6_COOKIE_NAME:name,RS6_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,60);
const browser=await chromium.launch({headless:true});
const out='../../qualification/rs6';await mkdir(out,{recursive:true});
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
 try{await form.waitFor({state:'visible',timeout:15000});}catch(error){const diagnostic=await host.evaluate(()=>({path:location.pathname,heading:document.querySelector('main')?.innerText?.slice(0,2000),state:document.querySelector('#app')?.dataset.state??null}));await writeFile(out+'/lobby-failure-'+n+'-'+variant+'.json',JSON.stringify(diagnostic,null,2));await host.screenshot({path:out+'/lobby-failure-'+n+'-'+variant+'.png'});console.error('RS6 LOBBY FAILURE '+JSON.stringify(diagnostic));throw error;}
 await form.locator('[name=seatCount]').selectOption(String(n));await form.locator('[name=visibility]').selectOption('public');await form.locator('[name=rsFormat]').selectOption(variant);
 await form.getByRole('button',{name:'Create room'}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
 const room=host.url().split('/').at(-1),roomPath=api+'/classic-rooms/'+room;
 const roomRead=async p=>{const r=await p.request.get(roomPath);assert.equal(r.status(),200);return (await r.json()).room;};
 assert.equal((await roomRead(host)).variantId,variant);
 for(let i=1;i<human;i++){const p=peers[i].page;const link=p.locator('a[href="/games/rooms/'+room+'"]');await poll(async()=>{await p.goto(lobby);try{await link.waitFor({timeout:2500});return true;}catch{return false;}});await link.click();await p.waitForURL(base+'/games/rooms/'+room);const changed=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await p.locator('[data-classic-room-action="join"][data-room-seat="'+i+'"] button').click();const joined=await changed;assert.equal(joined.status(),200,'join seat '+i+' rejected');await poll(async()=> (await roomRead(p)).seats[i].controller==='human');}
 for(let i=human;i<n;i++){await host.reload();const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(i-1)%3]);const changed=host.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await bot.getByRole('button').click();const response=await changed;const submitted=response.request().postDataJSON();assert.equal(submitted.action,'bot');assert.equal(submitted.seat,i);if(response.status()!==200){const current=await roomRead(host);throw Error('RS6 bot assignment rejected: '+JSON.stringify({status:response.status(),seat:i,revision:current.revision,submittedRevision:submitted.expectedRevision,controller:current.seats[i].controller}));}await poll(async()=> (await roomRead(host)).seats[i].controller==='bot');}
 await host.reload();await host.locator('[data-rs-room-start] button').click();await host.waitForURL(/\/games\/rollin-stoned\/play\?session=/);
 const url=host.url(),id=new URL(url).searchParams.get('session');for(const peer of peers.slice(1))await peer.page.goto(url);
 const ready=async p=>{await p.locator('.rs-live-board').waitFor();await p.locator('.classic-room-chat [role=status]').filter({hasText:'Connected'}).waitFor();const chat=p.locator('.rs-room-chat .classic-room-chat');assert.equal(await chat.count(),1);assert.ok(await chat.isVisible());assert.ok(await chat.locator('textarea').isVisible());assert.ok(await chat.getByRole('button',{name:'Send',exact:true}).isVisible());const g=await p.evaluate(()=>{const r=s=>document.querySelector(s).getBoundingClientRect();const c=r('.rs-room-chat'),a=r('.rs-live-play'),b=r('.rs-live-score');return {top:c.top,bottom:c.bottom,left:c.left,right:c.right,tableBottom:Math.max(a.bottom,b.bottom),tableLeft:Math.min(a.left,b.left),tableRight:Math.max(a.right,b.right),width:innerWidth,height:innerHeight};});assert.ok(g.top>=g.tableBottom-1&&g.left<=g.tableLeft+1&&g.right>=g.tableRight-1&&g.left>=-1&&g.right<=g.width+1,JSON.stringify(g));if(g.width>=1200)assert.ok(g.bottom<=g.height+2,JSON.stringify(g));};
 await Promise.all(peers.map(x=>ready(x.page)));await outsider.page.goto(url);assert.equal((await outsider.page.request.get(api+'/classic-sessions/'+id)).status(),404);assert.equal(await outsider.page.locator('.rs-live-board,.rs-room-chat').count(),0);
 const before=await read(host,id);assert.equal(before.turnSeat,0);assert.equal(before.privateView.variant,variant);
 for(let i=0;i<human;i++){const s=await read(peers[i].page,id);assert.equal(s.viewerSeat,i);assert.equal(s.seatCount,n);assert.ok(!Object.hasOwn(s.privateView,'seed'));}
 const command={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move:{type:'roll',revision:before.privateView.revision}};
 if(human>1){const r=await peers[1].page.request.post(api+'/classic-sessions/'+id+'/action',{data:command});assert.ok([400,403,409].includes(r.status()));}
 let sent;host.on('request',r=>{if(r.method()==='POST'&&r.url().endsWith('/action'))sent=r.postDataJSON();});
 const action=async selector=>{const [r]=await Promise.all([host.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/classic-sessions/'+id+'/action')),host.locator(selector).first().click()]);assert.equal(r.status(),200);const data=await r.json();assert.equal(data.acknowledgement.requestId,sent.requestId);return data;};
 // Deliberately overlap an authenticated polling read with the human roll.
 let releaseRead,enteredRead;const entered=new Promise(r=>enteredRead=r),release=new Promise(r=>releaseRead=r);
 await host.route('**/classic-sessions/'+id,async route=>{if(route.request().method()!=='GET')return route.continue();enteredRead();await release;await route.continue();},{times:1});
 await Promise.race([entered,new Promise((_,reject)=>{const timer=setTimeout(()=>reject(Error('poll interception not reached')),15000);timer.unref();})]);const rolling=action('[data-rs-action="roll"]');await host.waitForTimeout(150);releaseRead();const rolled=await rolling;assert.equal(rolled.session.privateView.rolls,1);assert.equal(rolled.session.sequence,before.sequence+1);assert.ok(rolled.session.privateView.dice.every(d=>d>=1&&d<=6));
 const retry=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:sent});assert.equal(retry.status(),200);assert.equal((await retry.json()).acknowledgement.sequence,rolled.session.sequence);
 await action('[data-rs-action="hold"][data-index="0"]');await action('[data-rs-action="score"]');assert.equal(host.url(),url);
 await poll(async()=>{const s=await read(host,id);return s.privateView.cards[0].some(c=>c.cells.some(v=>v!==null));});
 if(human===1){
  // Observe real persisted bot turns and compare every visible roll/hold to
  // the authenticated server projection; no browser-generated outcomes.
  await ready(host);await host.screenshot({path:out+'/chat-bot-active-'+n+'-'+variant+'.png',fullPage:true});
  const scored=await read(host,id);let prev=scored,rolls=0,holds=0,scoring=0;
  const deadline=Date.now()+180000;
  while(Date.now()<deadline&&prev.turnSeat!==0&&prev.status==='active'){
   await host.waitForTimeout(200);const next=await read(host,id);if(next.sequence===prev.sequence)continue;
   assert.equal(next.sequence,prev.sequence+1,'bot committed more than one action between observations');
   const dt=Date.parse(next.updatedAt)-Date.parse(prev.updatedAt),a=prev.privateView,b=next.privateView;
   if(b.rolls>a.rolls){assert.ok(dt>=(a.rolls===0?3750:2250)-50,'roll pacing '+dt);rolls++;}
   else if(b.rolls===0&&a.rolls>0){assert.ok(dt>=1200,'score pacing '+dt);scoring++;}
   else if(b.held.some((v,i)=>v!==a.held[i])){assert.ok(dt>=1200,'hold pacing '+dt);holds++;}
   await poll(async()=>Number(await host.locator('.rs-live-board').getAttribute('data-revision',{timeout:2500}))>=next.privateView.revision);
   const board=host.locator('.rs-live-board'),rev=Number(await board.getAttribute('data-revision')),dice=[],held=[];for(const die of await board.locator('.rs-live-die').all()){dice.push(await die.getAttribute('aria-label'));held.push(await die.getAttribute('aria-pressed')==='true');}const visible={rev:Number(await board.getAttribute('data-revision'))===rev?rev:-1,dice,held};
   if(visible.rev===b.revision){assert.deepEqual(visible.held,b.held);if(b.rolls)assert.deepEqual(visible.dice,b.dice.map((d,i)=>'Die '+(i+1)+', '+d));}
   prev=next;
  }
  assert.equal(prev.turnSeat,0);assert.ok(rolls>0&&scoring>0);console.log('RS8 ONLINE PACING PASS seats='+n+' rolls='+rolls+' holds='+holds+' scores='+scoring);
 }
 await host.reload();await ready(host);assert.equal((await read(host,id)).viewerSeat,0);
 const msg='RS6 '+n+' '+variant+' <script>literal</script>';await host.locator('.classic-room-chat textarea').fill(msg);await host.getByRole('button',{name:'Send',exact:true}).click();
 for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
 assert.equal((await outsider.page.request.get(roomPath+'/chat')).status(),404);
 for(let i=0;i<human;i++){await ready(peers[i].page);await peers[i].page.screenshot({path:out+'/'+n+'-'+variant+'-'+i+'.png',fullPage:true});}
 // Release the host's active-room quota through the real session API.
 const final=await read(host,id);
 const ended=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{requestId:crypto.randomUUID(),expectedSequence:final.sequence+1,action:'resign'}});
 assert.equal(ended.status(),200);assert.equal((await ended.json()).session.status,'resigned');
 assert.equal((await roomRead(host)).status,'completed');
 console.log('RS6 BROWSER PASS seats='+n+' variant='+variant+' humans='+human);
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
