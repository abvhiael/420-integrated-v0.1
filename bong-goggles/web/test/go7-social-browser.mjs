import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const {GO7_BASE:base,GO7_COOKIE_NAME:name,GO7_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);const cookies=raw.split(',');assert.equal(cookies.length,3);
const browser=await chromium.launch({headless:true});
const api=base+'/social-api/v1',lobby=base+'/games/rooms/go';
const contexts=[];

async function open(i){const c=await browser.newContext({viewport:{width:1366,height:850},ignoreHTTPSErrors:true});contexts.push(c);await c.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await c.route(/^https?:\/\//,r=>new URL(r.request().url()).origin===base?r.continue():r.abort('blockedbyclient'));const p=await c.newPage();p.on('dialog',d=>d.accept());assert.equal((await p.request.get(api+'/me')).status(),200);return p}
async function read(p,id){const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session}
const waitMove=(p,n)=>p.locator('[data-go-move]').filter({hasText:new RegExp('^'+n+'$')}).waitFor({state:'visible',timeout:30000});
const ready=p=>p.locator('[data-go-online-status]').filter({hasText:'Authenticated ·'}).waitFor({timeout:30000});
async function roomRead(p,id){const r=await p.request.get(api+'/classic-rooms/'+id);assert.equal(r.status(),200);return (await r.json()).room}
async function create(p,visibility,handicap=''){await p.goto(lobby);const f=p.locator('[data-classic-room-create]');await f.waitFor({timeout:30000});await f.locator('[name=visibility]').selectOption(visibility);await f.locator('[name=goFormat]').selectOption(handicap);await f.getByRole('button',{name:'Create room'}).click();await p.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);return p.url().split('/').at(-1)}
async function roomAction(p,id,action,seat=1){const f=p.locator('[data-classic-room-action="'+action+'"][data-room-seat="'+seat+'"]');const response=p.waitForResponse(r=>r.request().method()==='POST'&&r.url()===api+'/classic-rooms/'+id+'/change');await f.locator('button').click();assert.equal((await response).status(),200);return roomRead(p,id)}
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
async function history(p){await p.goto(base+'/account/games');await p.locator('[data-go-stats]').waitFor({timeout:30000});return p.locator('[data-go-my-games]')}
const stats=(p,txt)=>p.locator('[data-go-stats]').filter({hasText:txt}).waitFor({timeout:30000});
const matchLink=(p,id,label)=>p.locator('[data-go-match="'+id+'"]').getByRole('link',{name:label});
try{
 const a=await open(0),b=await open(1),outsider=await open(2);
 await history(a);const challenge=a.locator('[data-go-challenge]');await challenge.waitFor();await challenge.getByRole('button',{name:'Send Go challenge'}).click();await a.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);const room=a.url().split('/').at(-1);assert.equal((await roomRead(a,room)).visibility,'private');
 await b.goto(base+'/notifications');const notices=b.locator('[data-go-notifications]');await notices.getByRole('link',{name:'Go invitation · White'}).click();await b.waitForURL(base+'/games/rooms/'+room);assert.equal((await roomAction(b,room,'accept')).status,'ready');
 assert.equal((await outsider.request.get(api+'/classic-rooms/'+room)).status(),404);
 const id=await start(a,'untimed');await b.goto(a.url());await ready(b);
 await a.locator('[data-go-presence="White"]').filter({hasText:/^Online$/}).waitFor({timeout:30000});await b.locator('[data-go-presence="Black"]').filter({hasText:/^Online$/}).waitFor({timeout:30000});
 const text='<script>GO7 literal chat</script>';const chat=a.locator('.classic-room-chat');await chat.locator('textarea').fill(text);await chat.getByRole('button',{name:'Send'}).click();const messages=b.locator('[aria-label="Room messages"]');await messages.getByText(text,{exact:false}).waitFor({timeout:30000});assert.equal(await messages.locator('script').count(),0);assert.equal(await messages.getByText(text,{exact:false}).count(),1);
 await act(a,id,'[data-go-point="180"]',0);await waitMove(b,1);
 await b.context().setOffline(true);await b.locator('[data-go-online-status]').filter({hasText:'Offline'}).waitFor({timeout:15000});await b.context().setOffline(false);await ready(b);await waitMove(b,1);
 await history(b);await matchLink(b,id,'Resume Go').click();await ready(b);await waitMove(b,1);await b.locator('[aria-label="Room messages"]').getByText(text,{exact:false}).waitFor({timeout:30000});
 await act(b,id,'[data-go-point="181"]',1);await act(a,id,'[data-go-action="resign"]',2);await waitMove(b,3);
 await history(a);await stats(a,'1 completed · 0 wins · 1 losses · 0 draws · 0 no-results');await history(b);await stats(b,'1 completed · 1 wins · 0 losses · 0 draws · 0 no-results');assert.match(await b.locator('[data-go-match="'+id+'"]').textContent(),/Won · resign/);
 console.log(JSON.stringify({scenario:'chat-presence-my-games-resume',chat:'literal and durable',presence:'both online',reconnect:'PASS',results:'verified'}));
 await a.locator('[data-go-rematch="'+id+'"]').click();await a.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);const rematch=a.url().split('/').at(-1);let r=await roomRead(a,rematch);assert.equal(r.goRematch,true);assert.equal(r.seats[0].controller,'invited');assert.equal(r.seats[1].controller,'human');
 await b.goto(base+'/notifications');await b.locator('[data-go-notifications]').getByRole('link',{name:'Go invitation · Black'}).click();await b.waitForURL(base+'/games/rooms/'+rematch);assert.equal((await roomAction(b,rematch,'accept',0)).status,'ready');
 const next=await start(a,'untimed');await b.goto(a.url());await ready(b);assert.equal((await read(a,next)).viewerSeat,1);assert.equal((await read(b,next)).viewerSeat,0);
 await act(b,next,'[data-go-point="180"]',0);await act(a,next,'[data-go-action="resign"]',1);await waitMove(b,2);
 await history(b);await stats(b,'2 completed · 2 wins · 0 losses · 0 draws · 0 no-results');await b.goto(base+'/notifications');await b.locator('[data-go-notifications]').getByRole('link',{name:'Go result · Won · resign'}).first().waitFor({timeout:30000});
 console.log(JSON.stringify({scenario:'challenge-notifications-colour-rematch',firstWhite:1,nextBlack:0,resultCount:2}));
 const publicRoom=await create(a,'public');await b.goto(base+'/games/rooms/'+publicRoom);assert.equal((await roomAction(b,publicRoom,'join')).status,'ready');const publicID=await start(a,'untimed');await outsider.goto(base+'/games/rooms/'+publicRoom);await outsider.locator('[data-go-spectator]').waitFor({timeout:30000});
 assert.equal(await outsider.locator('[data-go-room-start],[data-classic-room-action],a[href="/games/go/play?session='+publicID+'"]').count(),0);assert.equal((await outsider.request.get(api+'/classic-sessions/'+publicID)).status(),404);assert.equal((await outsider.request.get(api+'/classic-rooms/'+publicRoom+'/chat')).status(),404);assert.equal((await outsider.request.post(api+'/classic-rooms/'+publicRoom+'/presence',{data:{}})).status(),404);
 await act(a,publicID,'[data-go-action="resign"]',0);console.log(JSON.stringify({scenario:'public-spectator-private-isolation',lobby:'read-only',privateState:'denied',chat:'denied',presence:'denied'}));
}finally{await browser.close()}
