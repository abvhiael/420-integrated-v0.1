import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
const base=process.env.BAC09_BASE,root=base+'/games/baccarat/online/',api=base+'/social-api/v1/baccarat-tables',name=process.env.BAC09_COOKIE_NAME,cookies=process.env.BAC09_COOKIES.split(','),ids=process.env.BAC09_SUBJECTS.split(',');
const browsers=[],contexts=[],errors=[];
async function open(engine,i,viewport){let b=await engine.launch({headless:true});browsers.push(b);const c=await b.newContext({viewport,ignoreHTTPSErrors:true});contexts.push(c);if(i!==null)await c.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);const p=await c.newPage();p.on('pageerror',e=>errors.push(e.message));p.on('requestfailed',r=>console.log('BAC09 request failure',new URL(r.url()).pathname,r.failure()?.errorText));return p;}
const ready=p=>p.getByText('Connected · server authoritative',{exact:true}).waitFor({timeout:30000});
const button=(p,name)=>p.getByRole('button',{name,exact:true});
async function read(p,id){const r=await p.request.get(api+'/'+id);assert.equal(r.status(),200);return (await r.json()).table;}
async function expectTable(p,id,code){
 const deadline=Date.now()+45000;let t;
 do {
  t=await read(p,id);
  const own=t.seats[t.seat];
  const conditions={ready:own?.ready===true,joined:t.seat>=0,open:t.phase==='OPEN',settled:t.phase==='SETTLED'&&t.last!==null,selected:own?.stakeMinor===100,avatar:own?.avatar===3,connected:own?.connected===true,disconnected:own?.connected===false,closed:t.phase==='CLOSED'};
  if(!(code in conditions))throw Error('Unknown condition '+code);
  if(conditions[code]===true)return t;
  await p.waitForTimeout(600);
 }while(Date.now()<deadline);
 throw Error('Timed out waiting for '+code+'; phase='+t?.phase+' revision='+t?.revision+' round='+t?.round);
}
async function create(p,visibility){await p.goto(root);await ready(p);await p.getByLabel('Visibility',{exact:true}).selectOption(visibility);await p.getByLabel('Seats',{exact:true}).selectOption('2');await p.getByLabel('Selection seconds').selectOption('30');await button(p,'Create table').click();await p.waitForURL(/\?table=/);await ready(p);return new URL(p.url()).searchParams.get('table');}
async function visit(p,id){await p.goto(root+'?table='+id);await ready(p);}
async function press(p,id,label,type){for(let i=0;i<5;i++){await ready(p);const b=button(p,label);await b.waitFor({timeout:30000});const response=p.waitForResponse(r=>r.url()===api+'/'+id+'/action'&&r.request().method()==='POST'&&r.request().postDataJSON()?.type===type,{timeout:30000});await b.click();const r=await response;if(r.status()===200)return (await r.json()).table;assert.equal(r.status(),409);await p.waitForTimeout(2100);}throw Error('action conflict '+type);}
try{
 const a=await open(chromium,0,{width:1440,height:900}),b=await open(firefox,1,{width:1024,height:768}),c=await open(webkit,2,{width:390,height:844}),guest=await open(chromium,null,{width:800,height:600});
 await guest.goto(root);await guest.getByRole('link',{name:'Sign in with 420ID'}).waitFor();
 let id=await create(a,'private');assert.equal((await c.request.get(api+'/'+id)).status(),404);
 await a.getByLabel('Friend',{exact:true}).selectOption(ids[2]);await press(a,id,'Invite friend','invite');await visit(c,id);await press(c,id,'Decline invitation','decline');await c.waitForURL(root);assert.equal((await c.request.get(api+'/'+id)).status(),404);
 await a.getByLabel('Friend',{exact:true}).selectOption(ids[1]);await press(a,id,'Invite friend','invite');await visit(b,id);await press(b,id,'Accept invitation','join');await expectTable(b,id,'joined');
 assert.equal((await c.request.get(api+'/'+id+'/chat?after=0')).status(),404);
 // Deliberately advance the table revision between the real UI's first avatar
 // POST and server processing. The server itself must return 409; no mocked
 // response, artificial state or financial command is used.
 const avatarPath=api+'/'+id+'/action',avatarAttempts=[];let advanced=false;
 const observeAvatar=async response=>{if(response.url()===avatarPath&&response.request().method()==='POST'&&response.request().postDataJSON()?.type==='avatar')avatarAttempts.push({status:response.status(),command:response.request().postDataJSON()});};
 a.on('response',observeAvatar);
 await a.route(avatarPath,async route=>{
  const req=route.request();
  if(!advanced&&req.method()==='POST'&&req.postDataJSON()?.type==='avatar'){
   advanced=true;
   const attempted=req.postDataJSON();let updated=false;
   for(let i=0;i<5;i++){
    const live=await read(b,id);
    if(live.revision>attempted.expectedRevision){updated=true;break;}
    const res=await b.request.post(avatarPath,{headers:{Origin:base,'Content-Type':'application/json'},data:{requestId:crypto.randomUUID(),expectedRevision:live.revision,type:'heartbeat'}});
    if(res.status()===200){updated=true;break;}assert.equal(res.status(),409);
   }
   assert.ok(updated,'failed to create real concurrent revision');
  }
  await route.continue();
 });
 await a.getByLabel('Avatar',{exact:true}).selectOption('3');
 await expectTable(a,id,'avatar');
 await a.getByText('Avatar confirmed.',{exact:true}).waitFor();
 await a.unroute(avatarPath);a.off('response',observeAvatar);
 assert.ok(advanced);assert.equal(avatarAttempts[0]?.status,409);assert.equal(avatarAttempts.at(-1)?.status,200);assert.ok(avatarAttempts.length>=2&&avatarAttempts.length<=3);
 assert.equal(new Set(avatarAttempts.map(x=>x.command.requestId)).size,avatarAttempts.length);
 assert.ok(avatarAttempts.at(-1).command.expectedRevision>avatarAttempts[0].command.expectedRevision);
 assert.ok(avatarAttempts.every(x=>x.command.type==='avatar'&&x.command.stakeMinor===3));
 console.log('BAC09_AVATAR_CONFLICT_PASS actual stale revision rejection and bounded fresh request recovery');
 await b.getByText(/Host.*Ready|Host.*Not ready/).waitFor();
 await a.getByLabel('Message',{exact:true}).fill('BAC09 literal <b>shared</b>');await button(a,'Send').click();await b.getByText('BAC09 literal <b>shared</b>',{exact:false}).waitFor({timeout:30000});
 await press(a,id,'Ready','ready');await press(b,id,'Ready','ready');await expectTable(b,id,'ready');await press(a,id,'Start synchronized round','start');await expectTable(b,id,'open');
 await a.getByRole('button',{name:'Player 1:1',exact:true}).click();await press(a,id,'Confirm selection','select');await b.getByRole('button',{name:'Banker 19:20',exact:true}).click();await press(b,id,'Confirm selection','select');await expectTable(b,id,'selected');
 const disconnected=await press(b,id,'Disconnect and return to lobby','disconnect');assert.equal(disconnected.seats[disconnected.seat].connected,false);await b.waitForURL(root);await visit(b,id);await expectTable(b,id,'connected');await expectTable(b,id,'selected');await expectTable(a,id,'settled');await expectTable(b,id,'settled');
 const x=await read(a,id),y=await read(b,id);assert.equal(x.phase,'SETTLED');assert.equal(y.phase,'SETTLED');assert.ok(x.last&&y.last);assert.deepEqual(x.last,y.last);assert.equal(x.seat,0);assert.equal(y.seat,1);assert.equal(x.seats[1].balanceMinor,undefined);assert.equal(y.seats[0].balanceMinor,undefined);
 for(const [p,t,sel] of [[a,x,'PLAYER'],[b,y,'BANKER']]){const expected=500000+(t.last.result.outcome===sel?(sel==='BANKER'?95:100):t.last.result.outcome==='TIE'?0:-100);assert.equal(t.seats[t.seat].balanceMinor,expected);await p.getByText(({PLAYER:'Player wins',BANKER:'Banker wins',TIE:'Tie'})[t.last.result.outcome],{exact:true}).waitFor({timeout:10000});}
 await press(b,id,'Leave table','leave');await b.waitForURL(root);assert.equal((await b.request.get(api+'/'+id+'/chat?after=0')).status(),404);await press(a,id,'Close table and return to lobby','close');await a.waitForURL(root);
 id=await create(a,'public');await visit(c,id);await press(c,id,'Join table','join');await press(a,id,'Ready','ready');await press(c,id,'Ready','ready');await press(a,id,'Start synchronized round','start');await visit(b,id);await b.getByText('Spectator — shared results only',{exact:true}).waitFor();assert.equal(await b.locator('#selection').isVisible(),false);assert.equal(await b.locator('#chat').isVisible(),false);assert.equal((await b.request.get(api+'/'+id+'/chat?after=0')).status(),404);await expectTable(c,id,'open');
 await c.getByRole('button',{name:'Tie 8:1',exact:true}).click();await press(c,id,'Confirm selection','select');
 await a.getByRole('button',{name:'Player 1:1',exact:true}).click();await press(a,id,'Confirm selection','select');
 const publicHost=await expectTable(a,id,'settled'),publicPlayer=await expectTable(c,id,'settled'),publicSpec=await expectTable(b,id,'settled');
 assert.deepEqual(publicHost.last,publicPlayer.last);assert.deepEqual(publicHost.last,publicSpec.last);
 assert.equal(publicSpec.seat,-1);assert.ok(publicSpec.seats.every(s=>!('balanceMinor' in s)&&!('stakeMinor' in s)&&!('selection' in s)));
 const sharedWinner=({PLAYER:'Player wins',BANKER:'Banker wins',TIE:'Tie'})[publicHost.last.result.outcome];
 for(const p of [a,b,c]){await p.getByText(sharedWinner,{exact:true}).waitFor({timeout:10000});assert.equal(await p.locator('#player-cards img').count(),publicHost.last.player.length);assert.equal(await p.locator('#banker-cards img').count(),publicHost.last.banker.length);}
 const expectedTie=500000+(publicHost.last.result.outcome==='TIE'?800:-100);assert.equal(publicPlayer.seats[publicPlayer.seat].balanceMinor,expectedTie);
 for(const p of [a,b,c])assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'horizontal overflow');
 await press(c,id,'Leave table','leave');await c.waitForURL(root);await press(a,id,'Close table and return to lobby','close');await a.waitForURL(root);

 assert.deepEqual(errors,[]);console.log('BAC09_BROWSER_PASS Chromium host, Firefox independent participant, WebKit mobile complete public round and decline; authentication, invitation, ready, shared settlement, independent balances, chat, reconnect, leave, spectator and responsive layout');
}catch(e){for(const [i,c] of contexts.entries())for(const p of c.pages()){try{console.error('BAC09 browser '+i+' '+new URL(p.url()).pathname+' '+(await p.locator('body').innerText({timeout:1000})).slice(0,1800))}catch{}}throw e;}finally{for(const b of browsers)await b.close();}
