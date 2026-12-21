import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const {GO9_BASE:base,GO9_COOKIE_NAME:name,GO9_COOKIES:raw}=process.env;
assert.ok(base?.startsWith('https://')&&name&&raw);const cookies=raw.split(',');assert.equal(cookies.length,3);
const browser=await chromium.launch({headless:true});
const api=base+'/social-api/v1',lobby=base+'/games/rooms/go';
const contexts=[];

async function open(i,viewport={width:1366,height:850}){const c=await browser.newContext({viewport,ignoreHTTPSErrors:true,reducedMotion:'reduce'});contexts.push(c);await c.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await c.route(/^https?:\/\//,r=>new URL(r.request().url()).origin===base?r.continue():r.abort('blockedbyclient'));const p=await c.newPage();p.on('dialog',d=>d.accept());assert.equal((await p.request.get(api+'/me')).status(),200);return p}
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
 const a=await open(0),b=await open(1,{width:390,height:844});
 const room=await create(a,'public');await b.goto(base+'/games/rooms/'+room);assert.equal((await roomAction(b,room,'join')).status,'ready');
 const id=await start(a,'untimed');await b.goto(a.url());await ready(b);
 for(const p of [a,b]){assert.equal(await p.locator('[data-go-point]').count(),361);assert.equal(await p.locator('[data-go-point][tabindex="0"]').count(),1)}
 const centre=a.locator('[data-go-point="180"]');await centre.focus();await a.keyboard.press('ArrowRight');await a.locator('[data-go-point="181"]:focus').waitFor({state:'visible'});
 const response=a.waitForResponse(r=>r.request().method()==='POST'&&r.url()===api+'/classic-sessions/'+id+'/action');
 await a.keyboard.press('Enter');assert.equal((await response).status(),200);await waitMove(b,1);
 await act(b,id,'[data-go-point="182"]',1);
 await act(a,id,'[data-go-action="pass"]',2);await act(b,id,'[data-go-action="pass"]',3);await waitMove(a,4);
 for(const p of [a,b]){await p.locator('.go-scoring-summary[role="status"]').filter({hasText:'Provisional score'}).waitFor();assert.match(await p.locator('[data-go-point="0"]').getAttribute('aria-label'),/neutral/);assert.equal(await p.locator('[data-go-point="0"]').getAttribute('aria-disabled'),'true')}
 await act(a,id,'[data-go-online-action="accept"]',4);await act(b,id,'[data-go-online-action="accept"]',5);await waitMove(a,6);
 for(const p of [a,b]){
  await p.locator('[data-go-action="review"]').click();const d=p.getByRole('dialog',{name:'Read-only Go game review'});await d.getByText('Journal action 6 / 6',{exact:false}).waitFor({timeout:30000});
  await d.getByRole('button',{name:'First',exact:true}).click();await d.getByText('Journal action 0 / 6',{exact:false}).waitFor();
  await d.getByRole('button',{name:'Next',exact:true}).click();await d.getByText('Journal action 1 / 6',{exact:false}).waitFor();
  await d.getByRole('button',{name:'Final',exact:true}).click();await d.getByText('Journal action 6 / 6',{exact:false}).waitFor();
  const bounds=await d.boundingBox(),v=p.viewportSize();assert.ok(bounds.width<=v.width&&bounds.height<=v.height);
  await p.keyboard.press('Escape');await d.waitFor({state:'hidden'});
  assert.equal((await read(p,id)).sequence,7);
  console.log(JSON.stringify({scenario:p===a?'desktop-keyboard-review':'mobile-scoring-review',width:v.width,points:361,keyboard:true,scoreLabels:true,dialog:true,immutable:true}));
 }
}finally{await browser.close()}
