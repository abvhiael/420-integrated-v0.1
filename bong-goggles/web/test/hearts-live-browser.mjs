import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
const {HR6_BASE:base,HR6_COOKIE_NAME:name,HR6_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);
const cookies=raw.split(',');assert.equal(cookies.length,60);
const browser=await chromium.launch({headless:true});
const out='../../qualification/hr6';await mkdir(out,{recursive:true});
const api=base+'/social-api/v1',lobby=base+'/games/rooms/hearts';
let scenario=0;
async function open(i,width,height){const context=await browser.newContext({viewport:{width,height},ignoreHTTPSErrors:true});await context.addCookies([{name,value:cookies[scenario*5+i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);const page=await context.newPage();assert.equal((await page.request.get(api+'/me')).status(),200);return {context,page};}
async function read(p,id){const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session;}
async function poll(fn,timeout=30000){const end=Date.now()+timeout;while(Date.now()<end){if(await fn())return;await new Promise(r=>setTimeout(r,250));}throw Error('condition timed out');}
try{
const selected=[4];
for(const n of selected){const variant='standard';
 scenario=0;
 const human=n===2?1:2;
 const width=n===2?1366:n===3?768:390,height=n===2?768:n===3?1024:844;
 const peers=await Promise.all(Array.from({length:human},(_,i)=>open(i,width,height)));const outsider=await open(4,width,height);
 try{
 const host=peers[0].page;await host.goto(lobby);
 const form=host.locator('[data-classic-room-create]');
 try{await form.waitFor({state:'visible',timeout:15000});}catch(error){const diagnostic=await host.evaluate(()=>({path:location.pathname,heading:document.querySelector('main')?.innerText?.slice(0,2000),state:document.querySelector('#app')?.dataset.state??null}));await writeFile(out+'/lobby-failure-'+n+'-'+variant+'.json',JSON.stringify(diagnostic,null,2));await host.screenshot({path:out+'/lobby-failure-'+n+'-'+variant+'.png'});console.error('HR6 LOBBY FAILURE '+JSON.stringify(diagnostic));throw error;}
 await form.locator('[name=seatCount]').selectOption(String(n));await form.locator('[name=visibility]').selectOption('public');
 await form.getByRole('button',{name:'Create room'}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
 const room=host.url().split('/').at(-1),roomPath=api+'/classic-rooms/'+room;
 const roomRead=async p=>{const r=await p.request.get(roomPath);assert.equal(r.status(),200);return (await r.json()).room;};
 assert.equal((await roomRead(host)).seatCount,4);
 for(let i=1;i<human;i++){const p=peers[i].page;const link=p.locator('a[href="/games/rooms/'+room+'"]');await poll(async()=>{await p.goto(lobby);try{await link.waitFor({timeout:2500});return true;}catch{return false;}});await link.click();await p.waitForURL(base+'/games/rooms/'+room);const changed=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await p.locator('[data-classic-room-action="join"][data-room-seat="'+i+'"] button').click();const joined=await changed;assert.equal(joined.status(),200,'join seat '+i+' rejected');await poll(async()=> (await roomRead(p)).seats[i].controller==='human');}
 for(let i=human;i<n;i++){await host.reload();const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][(n+i-3)%3]);const changed=host.waitForResponse(r=>r.request().method()==='POST'&&r.url()===roomPath+'/change');await bot.getByRole('button').click();const response=await changed;const submitted=response.request().postDataJSON();assert.equal(submitted.action,'bot');assert.equal(submitted.seat,i);if(response.status()!==200){const current=await roomRead(host);throw Error('HR6 bot assignment rejected: '+JSON.stringify({status:response.status(),seat:i,revision:current.revision,submittedRevision:submitted.expectedRevision,controller:current.seats[i].controller}));}await poll(async()=> (await roomRead(host)).seats[i].controller==='bot');}
 await host.reload();await host.locator('[data-hr-room-start] button').click();await host.waitForURL(/\/games\/hearts\/play\?session=/);
 const url=host.url(),id=new URL(url).searchParams.get('session');for(const peer of peers.slice(1))await peer.page.goto(url);
 const ready=async p=>{await p.locator('.hr-network-frame').waitFor({timeout:20000});await p.locator('.hr-network-chat .classic-room-chat textarea').waitFor();};
 await Promise.all(peers.map(x=>ready(x.page)));
 await outsider.page.goto(url);assert.equal((await outsider.page.request.get(api+'/classic-sessions/'+id)).status(),404);
 assert.equal(await outsider.page.locator('.hr-network-frame').count(),0);
 const before=await read(host,id);assert.equal(before.privateView.target,100);
 for(let i=0;i<human;i++){const s=await read(peers[i].page,id);assert.equal(s.viewerSeat,i);assert.equal((s.privateView.hand??[]).length,s.privateView.sizes[i]);for(const k of ['seed','hands','passes','deck'])assert.ok(!Object.hasOwn(s.privateView,k));}
 const wrong={requestId:crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move:{type:'play',revision:before.privateView.revision,card:'invalid'}};
 assert.ok([400,403,409].includes((await host.request.post(api+'/classic-sessions/'+id+'/action',{data:wrong})).status()));
 const msg='HR6 '+n+' <script>literal</script>';await host.locator('.hr-network-chat textarea').fill(msg);await host.locator('.hr-network-chat').getByRole('button',{name:'Send',exact:true}).click();
 for(const peer of peers){await peer.page.locator('.classic-room-chat li').filter({hasText:msg}).waitFor();assert.equal(await peer.page.locator('.classic-room-chat li script').count(),0);}
 assert.equal((await outsider.page.request.get(roomPath+'/chat')).status(),404);
 let last=null,actions=0,observed=null;const end=Date.now()+20*60*1000;
 while(Date.now()<end){
 const s=await read(host,id);observed={sequence:s.sequence,turn:s.turnSeat,phase:s.privateView.phase,round:s.privateView.round,actions};if(s.status!=='active'){assert.equal(s.status,'finished');assert.ok(s.privateView.scores.some(n=>n>=100));last=s;break;}
 if(s.turnSeat>=human){await host.waitForTimeout(500);continue;}
 const p=peers[s.turnSeat].page,own=await read(p,id),v=own.privateView;if(own.sequence!==s.sequence)continue;
 await poll(async()=>Number(await p.locator('.hr-network-frame').getAttribute('data-revision',{timeout:2500}))===v.revision);
 if(v.phase==='pass'){for(let j=0;j<3;j++)await p.locator('.hr-hand [data-card]').nth(j).click();}
 const response=p.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/classic-sessions/'+id+'/action'));
 if(v.phase==='pass')await p.getByRole('button',{name:'Pass selected cards'}).click();
 else if(v.phase==='between-rounds')await p.getByRole('button',{name:'Next round'}).click();
 else await p.locator('.hr-hand button:not([disabled])').first().click();
 const result=await response;assert.equal(result.status(),200);const body=result.request().postDataJSON(),data=await result.json();assert.equal(data.acknowledgement.requestId,body.requestId);actions++;
 if(actions===1){const repeat=await p.request.post(api+'/classic-sessions/'+id+'/action',{data:body});assert.equal(repeat.status(),200);assert.equal((await repeat.json()).acknowledgement.sequence,data.acknowledgement.sequence);await p.reload();await ready(p);}
 }
 assert.ok(last&&actions>0,'complete mixed match required: '+JSON.stringify(observed));
 for(let i=0;i<human;i++){await poll(async()=>await peers[i].page.locator('.hr-network-frame').getAttribute('data-phase')==='finished');await peers[i].page.screenshot({path:out+'/'+n+'-'+i+'.png',fullPage:true});}
 await host.goto(base+'/account/games');await host.locator('[data-hr-my-games] a[href="/games/hearts/play?session='+id+'"]').waitFor();
 await host.locator('[data-hr-my-games] a[href="/games/hearts/play?session='+id+'"]').click();await ready(host);await host.getByRole('button',{name:'Rematch',exact:true}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
 console.log('HR6 BROWSER PASS seats='+n+' variant='+variant+' humans='+human);
 }catch(error){await peers[0].page.screenshot({path:out+'/failure-'+n+'.png',fullPage:true}).catch(()=>{});throw error;}finally{await Promise.all([...peers,outsider].map(x=>x.context.close()));}
}
}finally{await browser.close();}
