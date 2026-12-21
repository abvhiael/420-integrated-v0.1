import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const {GO6_BASE:base,GO6_COOKIE_NAME:name,GO6_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);const cookies=raw.split(',');assert.equal(cookies.length,3);
const browser=await chromium.launch({headless:true});
const api=base+'/social-api/v1',lobby=base+'/games/rooms/go';
const contexts=[];
const mixedOnly=process.env.GO6_MIXED_ONLY==='1';
const remainingOnly=mixedOnly||process.env.GO6_REMAINING_ONLY==='1';
async function open(i){const c=await browser.newContext({viewport:{width:1366,height:850},ignoreHTTPSErrors:true});contexts.push(c);await c.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await c.route(/^https?:\/\//,r=>new URL(r.request().url()).origin===base?r.continue():r.abort('blockedbyclient'));const p=await c.newPage();p.on('dialog',d=>d.accept());assert.equal((await p.request.get(api+'/me')).status(),200);return p}
async function read(p,id){const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session}
const waitMove=(p,n)=>p.locator('[data-go-move]').filter({hasText:new RegExp('^'+n+'$')}).waitFor({state:'visible',timeout:30000});
const ready=p=>p.locator('[data-go-online-status]').filter({hasText:'Authenticated ·'}).waitFor({timeout:30000});
async function roomRead(p,id){const r=await p.request.get(api+'/classic-rooms/'+id);assert.equal(r.status(),200);return (await r.json()).room}
async function create(p,visibility,handicap=''){await p.goto(lobby);const f=p.locator('[data-classic-room-create]');await f.waitFor({timeout:30000});await f.locator('[name=visibility]').selectOption(visibility);await f.locator('[name=goFormat]').selectOption(handicap);await f.getByRole('button',{name:'Create room'}).click();await p.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);return p.url().split('/').at(-1)}
async function roomAction(p,id,action){const f=p.locator('[data-classic-room-action="'+action+'"][data-room-seat="1"]');const response=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===api+'/classic-rooms/'+id+'/change');await f.locator('button').click();assert.equal((await response).status(),200);return roomRead(p,id)}
async function start(p,profile,{verifyRefresh=false}={}){
 await p.reload();const f=p.locator('[data-go-room-start]'),select=f.locator('[name=clockProfile]');await select.selectOption(profile);
 // Deliberately let the real 5s presence polling replace the ready-room form.
 if(verifyRefresh){const prior=await f.elementHandle();await prior.waitForElementState('hidden',{timeout:20000});}
 await f.waitFor({state:'visible',timeout:15000});assert.equal(await select.inputValue(),profile,'clock selection lost during room refresh');
 const response=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===api+'/classic-sessions',{timeout:30000});
 await f.locator('button').click();const r=await response;assert.equal(r.status(),201);assert.equal(r.request().postDataJSON().clockProfile,profile,'submitted clock differs from chosen clock');
 const data=await r.json();assert.equal(data.session.privateView.timing?.profile??'untimed',profile,'authoritative genesis differs from chosen clock');
 await p.waitForURL(/\/games\/go\/play\?session=/);await ready(p);return new URL(p.url()).searchParams.get('session')
}
async function act(p,id,selector,n){await waitMove(p,n);const response=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===api+'/classic-sessions/'+id+'/action',{timeout:30000});await p.locator(selector).click();const r=await response;assert.equal(r.status(),200);const body=r.request().postDataJSON(),data=await r.json();assert.equal(data.acknowledgement.requestId,body.requestId);assert.equal(data.acknowledgement.sequence,body.expectedSequence);await waitMove(p,n+1);return body}
try{
 const a=await open(0),b=await open(1),outsider=await open(2);let x,y;
 if(!remainingOnly){
 // Public discovery, join, real UI placements, capture, bilateral scoring.
 const room=await create(a,'public');await b.goto(lobby);await b.locator('a[href="/games/rooms/'+room+'"]').first().click();await b.waitForURL(base+'/games/rooms/'+room);assert.equal((await roomAction(b,room,'join')).status,'ready');
 const id=await start(a,'untimed');await b.goto(a.url());await ready(b);x=await read(a,id);y=await read(b,id);assert.equal(x.viewerSeat,0);assert.equal(y.viewerSeat,1);assert.equal(x.privateView.komi,13);assert.equal(x.deadline,null);
 const forbidden={requestId:crypto.randomUUID(),expectedSequence:2,action:'move',move:{type:'place',point:90}};assert.equal((await outsider.request.get(api+'/classic-sessions/'+id)).status(),404);assert.equal((await outsider.request.post(api+'/classic-sessions/'+id+'/action',{data:forbidden})).status(),404);
 const first=await act(a,id,'[data-go-point="1"]',0);const repeat=await a.request.post(api+'/classic-sessions/'+id+'/action',{data:first});assert.equal(repeat.status(),200);assert.equal((await repeat.json()).session.sequence,2);
 await b.reload();await ready(b);await waitMove(b,1);
 await act(b,id,'[data-go-point="0"]',1);await act(a,id,'[data-go-point="19"]',2);await waitMove(b,3);assert.equal(await b.locator('[data-go-point="0"]').getAttribute('data-stone'),'');assert.equal(await b.locator('[data-go-captured="Black"]').textContent(),'1');
 await act(b,id,'[data-go-action="pass"]',3);await act(a,id,'[data-go-action="pass"]',4);await waitMove(b,5);assert.match(await b.locator('[data-go-turn]').textContent(),/Scoring/);
 await act(a,id,'[data-go-online-action="accept"]',5);await act(b,id,'[data-go-online-action="accept"]',6);await waitMove(a,7);x=await read(a,id);y=await read(b,id);assert.equal(x.status,'finished');assert.equal(x.privateView.reason,'score');assert.deepEqual(x.privateView.scores,y.privateView.scores);assert.equal(x.winnerSeat,y.winnerSeat);console.log(JSON.stringify({scenario:'public-human-match',actions:7,captures:x.privateView.captures,scores:x.privateView.scores,duplicate:'idempotent',spectator:'rejected'}));
 }
 if(!mixedOnly){
 // Private invitation and immutable handicap/clock genesis.
 const privateRoom=await create(a,'private','handicap-2');assert.equal((await outsider.request.get(api+'/classic-rooms/'+privateRoom)).status(),404);
 const invite=a.locator('[data-classic-room-action="invite"][data-room-seat="1"]');await invite.locator('select[name=target]').selectOption({index:0});await roomAction(a,privateRoom,'invite');await b.goto(base+'/games/rooms/'+privateRoom);assert.equal((await roomAction(b,privateRoom,'accept')).status,'ready');
 const privateId=await start(a,'10+5x30',{verifyRefresh:true});await b.goto(a.url());await ready(b);x=await read(b,privateId);assert.equal(x.turnSeat,1);assert.equal(x.privateView.handicap,2);assert.equal(x.privateView.komi,1);assert.deepEqual(x.privateView.timing.periods,[5,5]);assert.ok(x.deadline);
 await act(b,privateId,'[data-go-point="180"]',0);await a.reload();await ready(a);await waitMove(a,1);await act(a,privateId,'[data-go-action="resign"]',1);await waitMove(b,2);assert.equal((await read(b,privateId)).privateView.reason,'resign');console.log(JSON.stringify({scenario:'private-invited-handicap-byo-yomi',seat:1,periods:[5,5],refresh:'PASS',clockDraft:'survived room refresh',submittedClock:'10+5x30'}));
 }
 // Mixed match: actual scheduler replies, followed by authoritative resignation.
 const mixed=await create(a,'public');const bot=a.locator('[data-classic-room-action="bot"][data-room-seat="1"]');await bot.locator('[name=difficulty]').selectOption('medium');assert.equal((await roomAction(a,mixed,'bot')).status,'ready');const mixedId=await start(a,'5+0');
 await act(a,mixedId,'[data-go-point="180"]',0);await waitMove(a,2);x=await read(a,mixedId);assert.equal(x.turnSeat,0);assert.ok(x.deadline);assert.equal(x.privateView.board.filter(v=>v===2).length,1);await act(a,mixedId,'[data-go-action="resign"]',2);assert.equal((await read(a,mixedId)).status,'finished');console.log(JSON.stringify({scenario:'mixed-human-medium-bot',actions:3,clock:'PASS',submittedClock:'5+0'}));
}finally{await browser.close()}
