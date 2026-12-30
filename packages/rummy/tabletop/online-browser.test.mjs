import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const engine=process.env.RUM09_BROWSER||'chromium';const chromium=createRequire(new URL('../../../bong-goggles/web/package.json',import.meta.url))('playwright')[engine];
import {keyboard,responsive,fullscreenCheck,motionCheck} from './browser-accessibility.test-helpers.mjs';
import {observation,decide} from '../ai.mjs';
import {cardLabel} from './model.mjs';
const {RUM08_URL:origin,RUM08_COOKIE_NAME:name,RUM08_HOST:host,RUM08_PEER:peer,RUM08_OUTSIDER:outsider}=process.env;
assert.ok(origin&&name&&host&&peer&&outsider);
const browser=await chromium.launch(),contexts=[],receipts=[],access={engine};
async function open(value,viewport){const c=await browser.newContext({ignoreHTTPSErrors:true,viewport});contexts.push(c);await c.addCookies([{name,value,url:origin,secure:true,httpOnly:true}]);const p=await c.newPage(),errors=[],external=[];p.on('pageerror',e=>errors.push(e.message));p.on('request',r=>{if(!r.url().startsWith(origin))external.push(r.url())});await p.goto(origin+'/tabletop/online.html');await p.getByRole('heading',{name:'Discover Rummy rooms'}).waitFor();return {c,p,errors,external}}
const btn=(x,n)=>x.p.getByRole('button',{name:n,exact:true});
async function api(x,path){const r=await x.c.request.get(origin+'/social-api'+path);assert.equal(r.status(),200);return r.json()}
async function sync(x){await btn(x,'Synchronize').click()}
async function state(x,id){return (await api(x,'/v1/rummy-matches/'+id)).match}
async function matchView(x,id){await x.p.getByRole('heading',{name:'Your private hand'}).waitFor();const m=await state(x,id);assert.equal(await x.p.locator('.online-cards button').count(),m.state.hand.length);assert.equal(m.state.revealedHands,null);for(const k of ['stock','hands','discard','commandLedger','disconnectedUntil'])assert.ok(!(k in m.state));return m}
async function layout(x,viewport){await x.p.setViewportSize(viewport);assert.ok(await x.p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));receipts.push({viewport,overflow:false})}
try{
 const a=await open(host,{width:1440,height:900}),b=await open(peer,{width:390,height:844}),o=await open(outsider,{width:820,height:1180});
 await a.p.getByLabel('Visibility').selectOption('private');await btn(a,'Create room').click();await a.p.getByRole('heading',{name:'Rummy lobby'}).waitFor();
 const list=(await api(a,'/v1/classic-rooms')).rooms;const r=list.find(x=>x.gameId==='rummy'&&x.visibility==='private');assert.ok(r);
 await btn(a,'Invite friend').click();await b.p.getByRole('button',{name:'Open room '+r.id.slice(0,8)}).waitFor();assert.equal((await o.c.request.get(origin+'/social-api/v1/classic-rooms/'+r.id)).status(),404);
 await btn(b,'Open room '+r.id.slice(0,8)).click();await btn(b,'Accept invitation').click();await btn(a,'Ready with selected avatar').waitFor();await a.p.getByLabel('Variant').selectOption('joker');await a.p.getByLabel('Match target').selectOption('hands:1');await btn(a,'Apply configuration').click();await sync(b);
 await btn(a,'Options').click();assert.equal(await a.p.locator('.online-picker button').count(),25);if(process.env.RUM09_BROWSER){for(let j=1;j<=25;j++){const aButton=btn(a,'Avatar '+j);await keyboard(aButton);assert.equal(await aButton.getAttribute('aria-pressed'),'true')}for(let j=0;j<6;j++){await a.p.getByLabel('Card back').selectOption(String(j));assert.equal(await a.p.getByLabel('Card back').inputValue(),String(j))}for(const c of ['green','red','brown','orange']){await a.p.getByLabel('Felt colour').selectOption(c);assert.equal(await a.p.getByLabel('Felt colour').inputValue(),c)}}await btn(a,'Avatar 25').click();assert.equal(await a.p.getByLabel('Card back').locator('option').count(),6);assert.equal(await a.p.getByLabel('Felt colour').locator('option').count(),4);await a.p.getByLabel('Card back').selectOption('5');await a.p.getByLabel('Felt colour').selectOption('orange');await btn(a,'Options').click();
 await btn(b,'Options').click();await btn(b,'Avatar 24').click();await btn(b,'Options').click();
 await btn(a,'Ready with selected avatar').click();await btn(b,'Ready with selected avatar').click();await sync(a);await btn(a,'Start match').click();await a.p.getByRole('heading',{name:'Your private hand'}).waitFor();await sync(b);
 const id=(await api(a,'/v1/rummy-matches')).matches[0].id,am=await matchView(a,id),bm=await matchView(b,id);assert.notEqual(am.seat,bm.seat);assert.deepEqual(am.seats.map(s=>s.avatar),['avatar-25','avatar-24']);assert.deepEqual(am.seats,bm.seats);assert.equal(am.state.hand.filter(v=>bm.state.hand.includes(v)).length,0);
 assert.equal((await o.c.request.get(origin+'/social-api/v1/rummy-matches/'+id)).status(),404);
 for(const viewport of [{width:1440,height:900},{width:820,height:1180},{width:390,height:844}])await layout(a,viewport);
 if(process.env.RUM09_BROWSER){access.layouts=await responsive(a.p);access.fullscreen=await fullscreenCheck(a.p);await motionCheck(a.p);access.reducedMotion=true;assert.equal(await a.p.locator('.online-table').getAttribute('data-table'),'orange');assert.ok((await a.p.getByRole('img',{name:'Concealed opponent cards'}).first().getAttribute('src')).endsWith('card-back-option-05.png'))}
 const active=am.seat===am.state.turn?a:b,other=active===a?b:a,prev=await state(active,id);let calls=[],lost=false;
 await active.p.route('**/social-api/v1/rummy-matches/'+id+'/action',async route=>{const payload=route.request().postDataJSON();calls.push(payload);if(!lost){lost=true;const result=await route.fetch();assert.equal(result.status(),200);await route.abort()}else await route.continue()});
 await btn(active,'DRAW STOCK').click();await active.p.getByRole('heading',{name:'Private hand hidden'}).waitFor();await active.p.getByRole('heading',{name:'Your private hand'}).waitFor({timeout:20000});const drawn=await state(active,id);assert.equal(drawn.state.revision,prev.state.revision+1);assert.equal(calls.length,2);assert.deepEqual(calls[0],calls[1]);await active.p.unroute('**/social-api/v1/rummy-matches/'+id+'/action');
 await btn(active,'Disconnect').click();await btn(active,'Reconnect').waitFor();const disconnected=await state(active,id);assert.equal(disconnected.state.connected[disconnected.seat],false);assert.equal(disconnected.state.deadlineMs,drawn.state.deadlineMs);
 await btn(active,'Reconnect').click();await btn(active,'Disconnect').waitFor();const connected=await state(active,id);assert.equal(connected.state.connected[connected.seat],true);assert.equal(connected.state.deadlineMs,drawn.state.deadlineMs);assert.equal(connected.seat,drawn.seat);
 await active.c.setOffline(true);await active.p.getByRole('heading',{name:'Private hand hidden'}).waitFor();await active.c.setOffline(false);await active.p.getByRole('heading',{name:'Your private hand'}).waitFor({timeout:20000});await matchView(active,id);
 await a.p.getByLabel('Room message').fill('RUM08 test message');await btn(a,'Send message').click();await b.p.getByText(/RUM08 test message/).waitFor({timeout:20000});await btn(b,'Block account').waitFor();
 await active.p.getByRole('button',{name:/^DISCARD ·/}).first().click();await other.p.getByRole('button',{name:'DRAW STOCK',exact:true}).waitFor({timeout:20000});
 if(process.env.RUM09_BROWSER){let m=await state(a,id),moves=0;const label=x=>x.type.replaceAll('_',' ')+(x.cardId?' · '+cardLabel(x.cardId):x.cards?' · '+x.cards.map(c=>cardLabel(c.id)+(c.as?' as '+cardLabel(c.as):'')).join(', '):'')+(x.meldId?' · '+x.meldId:'');
 while(m.state.status==='active'&&moves<450){const x=m.state.turn===am.seat?a:b;const current=await state(x,id);const action=decide(observation(current.state),'medium',current.state.revision).action;assert.ok(action);const target=btn(x,label(action));await target.waitFor({timeout:20000});await keyboard(target);await x.p.waitForFunction(rev=>document.querySelector('.online-table')?.textContent.includes('revision '+rev+' ')||document.querySelector('.online-table')?.textContent.includes('revision '+rev+'Turn:'),current.state.revision+1,{timeout:20000}).catch(async()=>{await x.p.getByText(new RegExp('revision '+(current.state.revision+1)+'
 for(const x of [a,b,o]){assert.deepEqual(x.errors,[]);assert.deepEqual(x.external,[])}
 await mkdir(process.env.RUMMY_TABLETOP_EVIDENCE,{recursive:true});await writeFile(resolve(process.env.RUMMY_TABLETOP_EVIDENCE,'online-browser.json'),JSON.stringify({receipts,access,privateIsolation:true,identicalRetry:true,deadlineContinuity:true,avatars:25,backs:6,felt:4,abandonment:!process.env.RUM09_BROWSER,chat:true},null,2)+'\n');
 console.log('RUM08 AUTHENTICATED BROWSER RESPONSIVE AND RECOVERY PASS');
}finally{for(const c of contexts)await c.close();await browser.close()}
)).waitFor({timeout:20000})});m=await state(x,id);assert.ok(m.state.revision>current.state.revision);moves++}
 assert.equal(m.state.status,'complete');access.completedMoves=moves;await a.p.getByText(/Winner seats:/).waitFor({timeout:20000});await btn(a,'Match history').click();await a.p.getByRole('heading',{name:'Verified match history'}).waitFor();}else{active.p.once('dialog',d=>d.accept());await btn(active,'Leave match').click();await active.p.getByText(/Abandonment:/).waitFor();await btn(active,'Match history').click();await active.p.getByRole('heading',{name:'Verified match history'}).waitFor();assert.equal((await state(active,id)).state.status,'abandoned');}
 for(const x of [a,b,o]){assert.deepEqual(x.errors,[]);assert.deepEqual(x.external,[])}
 await mkdir(process.env.RUMMY_TABLETOP_EVIDENCE,{recursive:true});await writeFile(resolve(process.env.RUMMY_TABLETOP_EVIDENCE,'online-browser.json'),JSON.stringify({receipts,privateIsolation:true,identicalRetry:true,deadlineContinuity:true,avatars:25,backs:6,felt:4,abandonment:true,chat:true},null,2)+'\n');
 console.log('RUM08 AUTHENTICATED BROWSER RESPONSIVE AND RECOVERY PASS');
}finally{for(const c of contexts)await c.close();await browser.close()}
