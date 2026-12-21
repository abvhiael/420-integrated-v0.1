import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const {GO8_BASE:base,GO8_COOKIE_NAME:name,GO8_COOKIES:raw}=process.env;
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
 const make=async()=>{const room=await create(a,'public');await b.goto(base+'/games/rooms/'+room);assert.equal((await roomAction(b,room,'join')).status,'ready');const id=await start(a,'untimed');await b.goto(a.url());await ready(b);return id};
 const id=await make();
 await act(a,id,'[data-go-action="pass"]',0);await act(b,id,'[data-go-action="pass"]',1);await waitMove(a,2);
 await a.locator('.go-scoring-summary').filter({hasText:'Provisional score: Black 0 / White 6.5'}).waitFor({timeout:30000});
 assert.equal(await a.locator('[data-go-point][data-territory="7"]').count(),361);
 assert.equal((await a.request.get(api+'/classic-sessions/'+id+'/go-review')).status(),404);
 await act(a,id,'[data-go-online-action="accept"]',2);await waitMove(b,3);
 await a.locator('.go-scoring-summary').filter({hasText:'Black accepted / White pending'}).waitFor();
 await a.reload();await ready(a);await waitMove(a,3);
 await a.locator('.go-scoring-summary').filter({hasText:'Black accepted / White pending'}).waitFor();
 await act(b,id,'[data-go-online-action="accept"]',3);await waitMove(a,4);
 await a.locator('.go-scoring-summary').filter({hasText:'Final score: Black 0 / White 6.5'}).waitFor();
 const before=await read(a,id);assert.equal(before.status,'finished');assert.equal(before.winnerSeat,1);
 assert.equal((await outsider.request.get(api+'/classic-sessions/'+id+'/go-review')).status(),404);
 await a.locator('[data-go-action="review"]').click();const dialog=a.locator('[data-go-dialog]');
 await dialog.getByText('Journal action 4 / 4',{exact:false}).waitFor({timeout:30000});
 await dialog.getByRole('button',{name:'First',exact:true}).click();await dialog.getByText('Journal action 0 / 4',{exact:false}).waitFor();
 await dialog.getByRole('button',{name:'Next',exact:true}).click();await dialog.getByText('Journal action 1 / 4',{exact:false}).waitFor();
 await dialog.getByRole('button',{name:'Previous',exact:true}).click();await dialog.getByText('Journal action 0 / 4',{exact:false}).waitFor();
 await dialog.getByRole('button',{name:'AI analysis of this position'}).click();await dialog.getByText('Computer suggestion',{exact:false}).waitFor({timeout:30000});
 await dialog.getByRole('button',{name:'Final',exact:true}).click();await dialog.getByText('Journal action 4 / 4',{exact:false}).waitFor();
 const downloadPromise=a.waitForEvent('download');await dialog.getByRole('button',{name:'Export SGF'}).click();const d=await downloadPromise;assert.equal(d.suggestedFilename(),'bonggoggles-go.sgf');
 let sgf='';for await(const chunk of await d.createReadStream())sgf+=chunk.toString();
 assert.ok(sgf.includes('FF[4]')&&sgf.includes('RE[W+6.5]')&&sgf.includes(';B[];W[]'));
 await dialog.getByRole('button',{name:'Close',exact:true}).click();assert.equal((await read(a,id)).sequence,before.sequence);
 console.log(JSON.stringify({scenario:'scoring-agreement-restart-review-export',score:'0/6.5',neutral:361,replay:'all controls',analysis:'heuristic',sgf:'verified',immutable:true,outsider:'denied'}));
 const next=await make();await act(a,next,'[data-go-point="1"]',0);await act(b,next,'[data-go-point="0"]',1);await act(a,next,'[data-go-point="19"]',2);await act(b,next,'[data-go-action="resign"]',3);await waitMove(a,4);
 await a.locator('[data-go-action="review"]').click();await dialog.getByText('Journal action 4 / 4',{exact:false}).waitFor({timeout:30000});
 await dialog.getByRole('button',{name:'Previous',exact:true}).click();await dialog.getByText('Journal action 3 / 4',{exact:false}).waitFor();await dialog.getByText('Captured at A19',{exact:false}).waitFor();
 assert.equal(await dialog.locator('.go-review-board span[data-stone="Black"]').count(),2);await dialog.getByRole('button',{name:'Close',exact:true}).click();
 console.log(JSON.stringify({scenario:'captured-coordinate-deterministic-replay',captured:'A19',black:2}));
}finally{await browser.close()}
