import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
const base=process.env.FF09_BASE,name=process.env.FF09_COOKIE_NAME,cookies=process.env.FF09_COOKIES.split(',');
const root=base+'/games/45s/online/',api=base+'/social-api/v1',ff=api+'/forty-fives-matches';
const browser=await ({chromium,firefox,webkit}[process.env.FF10_BROWSER||'chromium']).launch({headless:true}),contexts=[],errors=[];
const wait=ms=>new Promise(r=>setTimeout(r,ms));
async function open(i){const c=await browser.newContext({viewport:{width:1366,height:850},ignoreHTTPSErrors:true});contexts.push(c);if(i!==null)await c.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);await c.route(/^https?:\/\//,r=>new URL(r.request().url()).origin===base?r.continue():r.abort('blockedbyclient'));const p=await c.newPage();p.on('pageerror',e=>errors.push(e.message));p.on('dialog',d=>d.accept());return p}
async function openAppearance(p){const details=p.locator('details').filter({has:p.getByText('Avatar, frame and table appearance',{exact:true})});await details.waitFor();if(!await details.evaluate(n=>n.open))await details.locator('summary').click();await p.getByLabel('Avatar',{exact:true}).waitFor({state:'visible'});}
const ready=p=>p.getByText('Connected · server authoritative',{exact:true}).waitFor({timeout:30000});
async function get(p,path){const r=await p.request.get(path);assert.equal(r.status(),200,path);return r.json()}
async function create(p,visibility){await p.goto(root);await ready(p);await p.getByLabel('Seats',{exact:true}).selectOption('2');await p.getByLabel('Visibility',{exact:true}).selectOption(visibility);await p.getByRole('button',{name:'Create room',exact:true}).click();await p.waitForURL(/\?room=/);await ready(p);return new URL(p.url()).searchParams.get('room')}
async function start(a,b,id){
 const path=ff+'/rooms/'+id+'/ready',current=await get(a,path);
 for(const p of [a,b]){
  await p.locator('[data-ff-room-revision="'+current.revision+'"]').waitFor({timeout:30000});
  const response=p.waitForResponse(r=>r.url()===path&&r.request().method()==='POST',{timeout:30000});
  await p.getByRole('button',{name:'Ready',exact:true}).click();
  const result=await response;assert.equal(result.status(),200,'ready consent HTTP '+result.status());const body=await result.json();assert.equal(body.revision,current.revision);assert.ok(body.ready.length>=1);
  await p.getByRole('button',{name:'Not ready',exact:true}).waitFor({timeout:30000});
 }
 const confirmed=await get(a,path);assert.equal(confirmed.revision,current.revision);assert.equal(confirmed.ready.length,2,'both participants consented to exact rules revision');
 console.log('FF09_BROWSER_READY_PASS revision='+current.revision);
 const response=a.waitForResponse(r=>r.url()===ff&&r.request().method()==='POST',{timeout:30000});
 await a.getByRole('button',{name:'Start synchronized match'}).click({timeout:30000});const started=await response;assert.equal(started.status(),201,'start HTTP '+started.status());
 await a.waitForURL(/\?match=/);await ready(a);await b.goto(a.url());await ready(b);return new URL(a.url()).searchParams.get('match')
}
async function read(p,id){return (await get(p,ff+'/'+id)).match}
async function move(p,id,a){const button=a.type==='decline'?p.getByRole('button',{name:'Decline robbing'}):p.getByRole('button',{name:new RegExp((a.type==='rob'?'Discard ':'Play ')+a.card+'$')});await button.waitFor({timeout:30000});const response=p.waitForResponse(r=>r.url()===ff+'/'+id+'/action'&&r.request().method()==='POST'&&r.request().postDataJSON()?.type===a.type&&r.request().postDataJSON()?.card===a.card,{timeout:30000});await button.click();const r=await response;assert.ok([200,409].includes(r.status()),'move status '+r.status());return r.status()}
try{
 const guest=await open(null);await guest.goto(root);await guest.getByRole('link',{name:'Sign in',exact:true}).waitFor({timeout:30000});
 const a=await open(0),b=await open(1),c=await open(2);let id=await create(a,'private');
 await a.getByRole('button',{name:'Invite friend'}).click();await a.getByRole('button',{name:'Cancel invitation'}).waitFor({timeout:30000});await b.goto(root);await ready(b);await b.locator('a[href="/games/45s/online/?room='+id+'"]').click();await b.getByRole('button',{name:'Accept invitation'}).click();await b.getByRole('button',{name:'Ready',exact:true}).waitFor({timeout:30000});assert.equal((await c.request.get(api+'/classic-rooms/'+id)).status(),404);
 await openAppearance(a);await a.getByLabel('Avatar',{exact:true}).selectOption('3');await a.waitForFunction(async()=>{const r=await fetch('/social-api/v1/forty-fives-matches/appearance');return r.ok&&(await r.json()).avatar===3});
 await openAppearance(a);await a.getByLabel('Frame',{exact:true}).selectOption('8');await a.waitForFunction(async()=>{const r=await fetch('/social-api/v1/forty-fives-matches/appearance');return r.ok&&(await r.json()).frame===8});
 await a.getByLabel('Frame',{exact:true}).waitFor({state:'visible'});console.log('FF09_BROWSER_APPEARANCE_PASS');await a.getByLabel('Rules preset',{exact:true}).selectOption('plain-tricks');await a.getByLabel('Turn limit',{exact:true}).selectOption('0');await a.getByLabel('Finish',{exact:true}).selectOption('immediate');await a.getByRole('button',{name:'Save rules (resets ready state)'}).click();await a.waitForFunction(async id=>{const r=await fetch('/social-api/v1/forty-fives-matches/rooms/'+id+'/ready');return r.ok&&(await r.json()).config.options.finish==='immediate'},id);
 await a.getByLabel('Message',{exact:true}).fill('FF09 room chat <b>literal</b>');await a.getByRole('button',{name:'Send',exact:true}).click();await b.getByText('FF09 room chat <b>literal</b>',{exact:false}).waitFor({timeout:30000});
 let match=await start(a,b,id);assert.equal((await c.request.get(ff+'/'+match)).status(),404);
 let actions=0,rob=0;
 for(const [width,height] of [[1440,900],[1280,720],[390,844],[844,390],[768,1024]]){
  await a.setViewportSize({width,height});
  await a.locator('.ff-table').waitFor();await a.locator('[data-ff-reference="rank"]').waitFor({timeout:30000});await a.getByLabel('Your hand',{exact:true}).locator('button').first().waitFor();assert.ok(await a.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'online layout '+width);
  const cardTargets=await a.getByLabel('Your hand',{exact:true}).locator('button').evaluateAll(bs=>bs.map(b=>{const r=b.getBoundingClientRect();return [r.width,r.height]}));
  assert.ok(cardTargets.length>0&&cardTargets.every(([w,h])=>w>=43.5&&h>=43.5),'online touch targets '+JSON.stringify(cardTargets));
  for(const kind of ['rank','tricks']){const p=a.locator('[data-ff-reference="'+kind+'"]');await p.waitFor();assert.equal(await p.evaluate(n=>n.open),width>=1050);if(width<1050){await p.locator('summary').click();assert.equal(await p.evaluate(n=>n.open),true);await p.locator('summary').click();}}
 }
 await a.setViewportSize({width:1366,height:850});console.log('FF10_ONLINE_LAYOUT_PASS');
 for(let i=0;i<150;i++){const [x,y]=await Promise.all([read(a,match),read(b,match)]);assert.equal(x.seat,0);assert.equal(y.seat,1);assert.equal(x.state.hand.some(k=>y.state.hand.includes(k)),false);assert.deepEqual(x.state.scores,y.state.scores);if(x.status==='complete'){assert.equal(y.status,'complete');break}
  const v=[x,y].find(x=>x.state.legalActions.length);if(!v){await wait(700);continue}const act=v.state.legalActions[0];if(act.type==='rob'||act.type==='decline')rob++;
  if(await move(v.seat===0?a:b,match,act)===200){actions++;if(actions===3){await b.context().setOffline(true);await b.getByText(/^Reconnecting —/).waitFor({timeout:30000});assert.equal(await b.getByLabel('Your hand',{exact:true}).count(),0,'private hand hidden during transport outage');assert.equal(await b.getByRole('link',{name:'Sign in',exact:true}).count(),0,'transport outage is not sign-out');await b.context().setOffline(false);await ready(b);assert.equal((await read(b,match)).seat,1);await b.getByLabel('Your hand',{exact:true}).waitFor();console.log('FF10_OFFLINE_RECOVERY_PASS');await b.reload();await ready(b);assert.equal((await read(b,match)).seat,1)}}if(i===149)throw Error('match did not finish');
 }
 assert.equal((await read(a,match)).status,'complete');assert.ok(actions>=18);
 await a.getByRole('button',{name:'Vote for rematch'}).click();await b.getByRole('button',{name:'Vote for rematch'}).click();await a.getByRole('link',{name:'Join new private rematch room'}).waitFor({timeout:30000});await b.getByRole('link',{name:'Join new private rematch room'}).waitFor({timeout:30000});assert.equal(await a.getByRole('link',{name:'Join new private rematch room'}).getAttribute('href'),await b.getByRole('link',{name:'Join new private rematch room'}).getAttribute('href'));
 await a.goto(root+'?view=history');await ready(a);await a.getByRole('heading',{name:'My Forty-Fives profile'}).waitFor();await a.getByText('Completed: 1',{exact:true}).waitFor();await a.getByRole('heading',{name:'First Forty-Five',exact:true}).waitFor();assert.equal((await get(c,ff+'/history')).stats.completed,0);
 id=await create(a,'public');await b.goto(root);await ready(b);await b.locator('a[href="/games/45s/online/?room='+id+'"]').click();await b.getByRole('button',{name:'Join this seat'}).click();await b.getByRole('button',{name:'Ready',exact:true}).waitFor({timeout:30000});match=await start(a,b,id);
 await c.goto(a.url());await ready(c);await c.getByText('Spectator — concealed hands remain private',{exact:true}).waitFor();assert.equal(await c.getByLabel('Your hand',{exact:true}).count(),0);assert.equal(await c.getByRole('button',{name:'Abandon match'}).count(),0);assert.equal(await c.getByRole('heading',{name:'Room chat'}).count(),0);const spec=await read(c,match);assert.equal(spec.seat,-1);assert.deepEqual(spec.state.hand,[]);assert.deepEqual(spec.state.legalActions,[]);
 async function abandon(p,seat,terminal){
  const response=p.waitForResponse(r=>r.url()===ff+'/'+match+'/action'&&r.request().method()==='POST'&&r.request().postDataJSON()?.type==='abandon'&&r.status()===200,{timeout:30000});
  await p.getByRole('button',{name:'Abandon match'}).click();const result=(await (await response).json()).match;
  assert.equal(result.seat,-1);assert.equal(result.state.presence[seat].substituted,true);assert.equal(result.status,terminal?'abandoned':'active');
 }
 await abandon(a,0,false);await b.getByText('Abandoned — computer substituted',{exact:true}).waitFor({timeout:30000});await c.getByText('Abandoned — computer substituted',{exact:true}).waitFor({timeout:30000});
 await abandon(b,1,true);await b.getByText('Match abandoned',{exact:true}).waitFor({timeout:30000});await c.getByText('Match abandoned',{exact:true}).waitFor({timeout:30000});console.log('FF09_BROWSER_ABANDONMENT_PASS both authoritative substitutions and terminal spectator notice');
 assert.deepEqual(errors,[]);console.log('FF09_BROWSER_PASS actual two-browser complete game; actions='+actions+' robDecisions='+rob+'; private invitations, public joins, profile art, chat, recovery, rematch, history, spectator and abandonment');
}catch(e){for(const [i,c] of contexts.entries()){for(const p of c.pages()){try{console.error('FF09 browser '+i+' '+new URL(p.url()).pathname+' status: '+(await p.locator('#ff-online').innerText({timeout:1000})).slice(0,1800))}catch{}}}throw e}finally{await browser.close()}
