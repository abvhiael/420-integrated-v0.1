import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const {BG73_BASE:base,BG73_SESSION:session,BG73_ROOM:room,BG73_COOKIE_NAME:name,BG73_COOKIE_A:a,BG73_COOKIE_B:b,BG73_COOKIE_OUTSIDER:outsider}=process.env;
const width=Number(process.env.BG73_WIDTH);
const height=width===1920?1080:width===1366?768:width===1280?720:900;
assert.ok(base?.startsWith('https://')&&session&&room&&name&&a&&b&&outsider&&[1920,1366,1280,768,390].includes(width));
const url=base+'/games/backgammon/play?session='+session;
const api='/social-api/v1/classic-sessions/'+session;
const browser=await chromium.launch({headless:true});
try{
 const errors=[];
 async function open(value){
  const context=await browser.newContext({viewport:{width,height},ignoreHTTPSErrors:true});
  await context.addCookies([{name,value,url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
  const page=await context.newPage();page.on('pageerror',e=>errors.push(e.message));
  await page.goto(url);
  const cookies=await context.cookies(base);assert.ok(cookies.some(c=>c.name===name&&c.value===value&&c.secure&&c.httpOnly&&c.path==='/'),'secure host-only fixture session cookie missing');
  const identity=await page.request.get(base+'/social-api/v1/me');assert.equal(identity.status(),200,'real fixture session authentication failed');
  return {context,page};
 }
 const A=await open(a),B=await open(b),C=await open(outsider);
 const ready=async p=>{await p.locator('[data-bg-status]').filter({hasText:'Authenticated Backgammon match'}).waitFor();await p.locator('.bg-gameplay__player').last().waitFor();await p.locator('.classic-room-chat [role=status]').filter({hasText:'Connected'}).waitFor();};
 const read=p=>p.evaluate(async path=>{const r=await fetch(path);if(!r.ok)throw Error('read '+r.status);return (await r.json()).session;},api);
 await Promise.all([ready(A.page),ready(B.page)]);
 const assertLayout=async p=>{
  await p.locator('.bg-top img').evaluate(img=>img.decode());
  await p.evaluate(async()=>{const bg=getComputedStyle(document.querySelector('[data-bg-live]')).backgroundImage;const src=bg.startsWith('url(')?bg.slice(4,-1).replace(/^['"]|['"]$/g,''):null;if(!src)throw Error('Wallpaper missing');const img=new Image();img.src=src;await img.decode();if(!img.naturalWidth)throw Error('Wallpaper unavailable');});
  const layout=await p.evaluate(()=>{window.scrollTo(0,0);const rect=s=>{const r=document.querySelector(s).getBoundingClientRect();return {left:r.left,right:r.right,top:r.top,bottom:r.bottom,width:r.width,height:r.height}};return {logo:rect('.bg-top img'),board:rect('[data-bg-interactive] svg'),controls:rect('[aria-label="Board actions"]'),chat:rect('[data-bg-chat]'),stage:rect('.bg-stage'),avatars:[...document.querySelectorAll('.bg-gameplay__player img')].map(x=>({width:x.getBoundingClientRect().width,height:x.getBoundingClientRect().height,loaded:x.complete&&x.naturalWidth>0})),rails:document.querySelectorAll('.app-rail,.app-sidebar').length,scrollWidth:document.documentElement.scrollWidth,scrollHeight:document.documentElement.scrollHeight,innerWidth,innerHeight};});
  assert.equal(layout.rails,0);assert.ok(layout.avatars.every(x=>x.loaded&&x.width>=40&&x.width<=48&&x.height>=40&&x.height<=48),JSON.stringify(layout));assert.ok(layout.logo.width>0&&layout.logo.top>=0&&layout.logo.bottom<=layout.innerHeight,JSON.stringify(layout));assert.ok(layout.scrollWidth<=layout.innerWidth,JSON.stringify(layout));
  if(width>=1280){assert.ok(layout.chat.left>=layout.stage.right-1&&Math.abs(layout.chat.top-layout.stage.top)<=2,JSON.stringify(layout));assert.ok(layout.board.height>=200&&layout.board.top>=0&&layout.board.bottom<=height+1&&layout.controls.bottom<=height+1&&layout.scrollHeight<=height+1,JSON.stringify(layout));}
  console.log('Backgammon viewport acceptance '+width+'x'+height+' '+JSON.stringify(layout));
 };
 await Promise.all([assertLayout(A.page),assertLayout(B.page)]);
 const history=p=>p.locator('[data-bg-move-history]');
 await Promise.all([history(A.page).getByText(/Opening roll/).waitFor(),history(B.page).getByText(/Opening roll/).waitFor()]);
 assert.deepEqual(await history(A.page).locator('li').allTextContents(),await history(B.page).locator('li').allTextContents());
 await C.page.locator('[data-bg-status]').filter({hasText:'Match access denied'}).waitFor();
 assert.equal(await C.page.locator('[data-bg-interactive],.classic-room-chat,[data-bg-move-history]').count(),0);
 assert.equal((await C.page.request.get(base+'/social-api/v1/classic-rooms/'+room+'/chat')).status(),404);
 const before=await read(A.page);assert.deepEqual((await read(B.page)).privateView,before.privateView);
 const actor=before.turnSeat===0?A:B,other=actor===A?B:A;
 const legal=await actor.page.evaluate(async path=>(await (await fetch(path+'/backgammon-actions')).json()).actions,api);
 const move=legal.find(x=>x.type==='move');assert.ok(move);
 let requestId,committed=false;
 const mounted=await actor.page.locator('[data-bg-live]').elementHandle();
 const chatMounted=await actor.page.locator('[data-bg-chat]').elementHandle();
 let navigations=0;actor.page.on('framenavigated',frame=>{if(frame===actor.page.mainFrame())navigations++;});
 // Drop only the response after the real handler commits. Reload before
 // permitting any successful retry; the persistent original ID must survive.
 await actor.page.route('**'+api+'/action',async route=>{
  const body=route.request().postDataJSON();
  if(!requestId){requestId=body.requestId;const response=await route.fetch();assert.equal(response.status(),200);committed=true;}
  assert.equal(body.requestId,requestId);await route.abort('failed');
 });
 await actor.page.locator('[data-bg-checker-hit="'+move.move.from+'"]').last().click();
 await actor.page.locator('[data-bg-checker-hit="'+move.move.from+'"][data-bg-selected="true"]').last().waitFor();
 const target=actor.page.locator('[data-bg-checker-hit="'+move.move.to+'"]').last();
 if(await target.count())await target.click();else await actor.page.locator('[data-bg-hit="'+move.move.to+'"][data-bg-target="destination"]').click();
 const die=actor.page.locator('[data-bg-die="'+move.move.die+'"]');
 if(await die.count())await die.click();
 await actor.page.waitForFunction(()=>Object.keys(localStorage).some(k=>k.startsWith('bg.pending.v1:')));
 await actor.page.waitForTimeout(300);
 for(let i=0;i<100&&!committed;i++)await actor.page.waitForTimeout(50);
 assert.ok(committed);
 assert.equal(actor.page.url(),url);assert.equal(navigations,0);
 assert.equal(await mounted.evaluate(el=>el.isConnected&&el===document.querySelector('[data-bg-live]')),true);
 assert.equal(await chatMounted.evaluate(el=>el.isConnected&&el===document.querySelector('[data-bg-chat]')),true);
 assert.equal((await read(other.page)).sequence,before.sequence+1);
 // Close the entire browser context, preserving only genuine browser storage.
 const state=await actor.context.storageState();
 await actor.context.close();
 actor.context=await browser.newContext({viewport:{width,height},ignoreHTTPSErrors:true,storageState:state});
 actor.page=await actor.context.newPage();actor.page.on('pageerror',e=>errors.push(e.message));
 await actor.page.goto(base+'/account/games');
 await actor.page.locator('a[href="/games/backgammon/play?session='+session+'"]').click();
 await ready(actor.page);
 await actor.page.waitForFunction(()=>!Object.keys(localStorage).some(k=>k.startsWith('bg.pending.v1:')));
 // Test a durable command copied into another session's storage namespace.
 // Use the real controller, actual stored command and authenticated backend.
 const isolation=await actor.page.evaluate(async ({state,session})=>{
  const {BackgammonController}=await import('/core/backgammon-session.js');
  const entries=state.origins.flatMap(o=>o.localStorage).filter(e=>e.name.startsWith('bg.pending.v1:'));
  const original=entries.find(e=>JSON.parse(e.value).id===session);
  if(!original)throw Error('original pending command missing from retained storage');
  const pending=JSON.parse(original.value);
  const other=crypto.randomUUID();
  const c=new BackgammonController({enabled:true,fetchImpl:(url,init)=>{
   if(init?.method==='POST'&&String(url).includes('/action'))posts.push(String(url));
   return fetch(url,init);
  }});
  const posts=[];
  // A valid account with an unrelated session must not replay the original.
  localStorage.setItem(original.name,original.value);
  await c.refresh(other);
  const untouched=localStorage.getItem(original.name)===original.value;
  const wrongKey=c.key(pending.actor,other);
  localStorage.setItem(wrongKey,original.value);
  c.reset();await c.refresh(other);
  const rejected=c.state.status==='recovering'&&c.state.session===null&&c.pending===null;
  localStorage.removeItem(wrongKey);localStorage.removeItem(original.name);
  c.reset();
  return {untouched,rejected,posts};
 },{state,session});
 assert.equal(isolation.untouched,true,'unrelated session consumed original pending command');
 assert.equal(isolation.rejected,true,'mismatched stored session accepted');
 assert.deepEqual(isolation.posts,[],'cross-session command reached action endpoint');
 console.log('BG74 cross-session negative-path: mismatched durable command rejected before submission; original retained');
 await history(actor.page).getByText(/ → /).first().waitFor();
 await history(other.page).getByText(/ → /).first().waitFor();
 assert.deepEqual(await history(actor.page).locator('li').allTextContents(),await history(other.page).locator('li').allTextContents());
 const after=await read(actor.page);assert.equal(after.sequence,before.sequence+1);
 assert.deepEqual(after.privateView,(await read(other.page)).privateView);
 // Complete the current turn through real UI controls, then test a normal roll.
 let actionsExecuted=0,rolled=false;
 for(let n=0;n<6&&!rolled;n++){
  const snapshot=await read(A.page),peer=snapshot.turnSeat===0?A:B;
  await ready(peer.page);
  const actions=await peer.page.evaluate(async path=>(await (await fetch(path+'/backgammon-actions')).json()).actions,api);
  const action=actions.find(x=>x.type==='roll')??actions.find(x=>x.type==='move'||x.type==='pass');
  assert.ok(action,'Expected a legal move, pass or roll');
  const game=await peer.page.locator('[data-bg-live]').elementHandle(),chat=await peer.page.locator('[data-bg-chat]').elementHandle();
  let navigation=0;const watch=frame=>{if(frame===peer.page.mainFrame())navigation++;};peer.page.on('framenavigated',watch);
  if(action.type==='move'){
   await peer.page.locator('[data-bg-checker-hit="'+action.move.from+'"]').last().click();
   await peer.page.locator('[data-bg-checker-hit="'+action.move.from+'"][data-bg-selected="true"]').last().waitFor();
   const target=peer.page.locator('[data-bg-checker-hit="'+action.move.to+'"]').last();
   if(await target.count())await target.click();else await peer.page.locator('[data-bg-hit="'+action.move.to+'"][data-bg-target="destination"]').click();
   const die=peer.page.locator('[data-bg-die="'+action.move.die+'"]');if(await die.count())await die.click();
  }else if(action.type==='roll'){
   const page=peer.page,button=page.locator('[data-bg-command="roll"]');
   await button.waitFor();
   let releasePoll,markHeld,rollPosts=0;
   const held=new Promise(resolve=>{markHeld=resolve;}),gate=new Promise(resolve=>{releasePoll=resolve;});
   let heldOnce=false;
   const pollPattern='**'+api, actionPattern='**'+api+'/action';
   const pollHandler=async route=>{if(!heldOnce&&route.request().method()==='GET'){heldOnce=true;const response=await route.fetch();markHeld();await gate;await route.fulfill({response});}else await route.continue();};
   const actionHandler=async route=>{rollPosts++;await route.continue();};
   await page.route(pollPattern,pollHandler);await page.route(actionPattern,actionHandler);
   try{
    await page.evaluate(()=>dispatchEvent(new Event('online')));
    await Promise.race([held,new Promise((_,reject)=>setTimeout(()=>reject(Error('Background poll did not reach held session read')),10000))]);
    await page.evaluate(()=>{const root=document.querySelector('[data-bg-interactive]');window.__rollTiming={};const t=window.__rollTiming;root.addEventListener('click',e=>{if(e.target.closest('[data-bg-command="roll"]')){t.click=performance.now();const observer=new MutationObserver(()=>{const pending=document.querySelector('[data-bg-command="roll"][aria-busy="true"]');if(pending&&!t.feedback){t.feedback=performance.now();observer.disconnect();}});observer.observe(root.parentElement,{childList:true,subtree:true,attributes:true});}},{capture:true,once:true});});
    const ack=page.waitForResponse(response=>response.url().endsWith(api+'/action')&&response.request().method()==='POST'&&response.status()===200,{timeout:10000});
    const start=performance.now();await button.click();
    await page.waitForFunction(()=>window.__rollTiming?.feedback!==undefined,{},{timeout:1000});
    const feedback=await page.evaluate(()=>window.__rollTiming.feedback-window.__rollTiming.click);
    assert.ok(feedback<=100,'Roll feedback exceeded 100ms: '+feedback);
    const response=await ack,ackMs=performance.now()-start;
    const result=await response.json();assert.equal(result.acknowledgement.sequence,snapshot.sequence+1);
    await page.waitForFunction(()=>document.querySelector('[data-bg-interactive] svg [data-die]')!==null,{},{timeout:10000});
    await ready(page);
    const settledMs=performance.now()-start;
    assert.equal(rollPosts,1);assert.ok(ackMs<=5000,'Roll acknowledgement exceeded 5s: '+ackMs);
    assert.ok(settledMs<=10000,'Roll rendering exceeded 10s: '+settledMs);
    console.log('BG roll responsiveness '+JSON.stringify({width,height,feedbackMs:feedback,ackMs,settledMs,rollPosts,pollHeld:true}));
   }finally{releasePoll();await page.unroute(pollPattern,pollHandler);await page.unroute(actionPattern,actionHandler);}
  }else await peer.page.locator('[data-bg-command="'+action.type+'"]').click();
  await peer.page.waitForFunction(async ({api,seq})=>{const r=await fetch(api);return r.ok&&(await r.json()).session.sequence===seq+1;},{api,seq:snapshot.sequence});
  await ready(peer.page);assert.equal(peer.page.url(),url);assert.equal(navigation,0);
  assert.equal(await game.evaluate(el=>el.isConnected&&el===document.querySelector('[data-bg-live]')),true);
  assert.equal(await chat.evaluate(el=>el.isConnected&&el===document.querySelector('[data-bg-chat]')),true);
  peer.page.off('framenavigated',watch);actionsExecuted++;rolled=action.type==='roll';
 }
 assert.ok(rolled,'No independent normal dice roll executed');
 const postRoll=await read(A.page);assert.equal(postRoll.sequence,after.sequence+actionsExecuted);
 console.log('Normal dice roll and checker actions preserve URL and mounted game/chat: '+width+'; sequence '+postRoll.sequence);
 const message='BG75B literal <script>window.__bgInjected=true</script> <img src=x onerror=window.__bgInjected=true> '+width;
 let messageID,chatCommitted=false,allowChatRetry=false;
 await A.page.route('**/classic-rooms/'+room+'/chat?*',async route=>{
  if(route.request().method()!=='POST'){await route.continue();return;}
  const payload=route.request().postDataJSON();
  if(!messageID){messageID=payload.requestId;const r=await route.fetch();assert.equal(r.status(),200);chatCommitted=true;await route.abort('failed');return;}
  assert.equal(payload.requestId,messageID);if(!allowChatRetry){await route.abort('failed');return;}await route.continue();
 });
 await A.page.locator('.classic-room-chat textarea').fill(message);
 await A.page.getByRole('button',{name:'Send',exact:true}).click();
 await A.page.locator('.classic-room-chat [role=status]').filter({hasText:'reconnecting'}).waitFor();assert.ok(chatCommitted);
 allowChatRetry=true;
 await A.page.evaluate(()=>dispatchEvent(new Event('online')));
 await A.page.locator('.classic-room-chat li').filter({hasText:message}).waitFor();
 await B.page.locator('.classic-room-chat li').filter({hasText:message}).waitFor();
 await B.page.reload();await ready(B.page);
 assert.equal(await B.page.locator('.classic-room-chat li').filter({hasText:message}).count(),1);
 for(const {page} of [A,B]){
  assert.equal(await page.locator('.classic-room-chat li script,.classic-room-chat li img').count(),0);
  assert.equal(await page.evaluate(()=>window.__bgInjected===undefined),true);
 }
 console.log('BG75B real Backgammon chat renders hostile markup as inert literal text');
 for(const {page} of [A,B]){
  assert.equal(await page.locator('.bg-gameplay__player').count(),2);
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
 }
 await assertLayout(A.page);await assertLayout(B.page);
 await A.page.screenshot({path:'backgammon-live-'+width+'-a.png'});
 await B.page.screenshot({path:'backgammon-live-'+width+'-b.png'});
 await A.context.clearCookies();await A.page.evaluate(()=>dispatchEvent(new Event('online')));
 await A.page.locator('[data-bg-status]').filter({hasText:'Sign in with 420ID'}).waitFor();
 assert.equal(await A.page.locator('[data-bg-interactive],.classic-room-chat').count(),0);
 // Reauthenticate with the original real fixture credential after revocation.
 await A.context.addCookies([{name,value:a,url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
 await A.page.evaluate(()=>dispatchEvent(new Event('online')));await ready(A.page);
 assert.equal((await read(A.page)).sequence,postRoll.sequence);
 // Switch to a different authenticated principal in the same browser.
 await A.context.clearCookies();await A.context.addCookies([{name,value:outsider,url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
 await A.page.evaluate(()=>dispatchEvent(new Event('online')));
 await A.page.locator('[data-bg-status]').filter({hasText:'Match access denied'}).waitFor();
 assert.equal(await A.page.locator('[data-bg-interactive],.classic-room-chat').count(),0);
 // BG-8.1: use the real authenticated controls, not simulated outcomes.
 assert.equal(await A.page.getByRole('button',{name:'Resign match',exact:true}).count(),0);
 await B.page.getByRole('button',{name:'Resign match',exact:true}).waitFor();
 B.page.once('dialog',d=>d.dismiss());
 await B.page.getByRole('button',{name:'Resign match',exact:true}).click();
 assert.equal((await read(B.page)).status,'active');
 // Force the background-read race: lifecycle commands must supersede a read-only poll.
 let releaseResignPoll,markResignPoll,heldResign=false;
 const resignGate=new Promise(resolve=>{releaseResignPoll=resolve;});
 const resignHeld=new Promise(resolve=>{markResignPoll=resolve;});
 const resignPollPattern='**'+api;
 let finishResignPoll;
 const resignDrained=new Promise(resolve=>{finishResignPoll=resolve;});
 const resignPollHandler=async route=>{
  if(heldResign||route.request().method()!=='GET'){await route.continue();return;}
  heldResign=true;
  try{
   const response=await route.fetch();markResignPoll();await resignGate;
   try{await route.fulfill({response});}
   catch(error){
    // A superseding lifecycle command or navigation may cancel the held GET.
    // Only tolerate Playwright's already-handled route; acceptance still requires
    // the real mutation acknowledgement and authoritative state below.
    if(!String(error?.message).includes('Route is already handled!'))throw error;
    console.log('BG81 resign: superseded GET already handled');
   }
  }finally{finishResignPoll();}
 };
 await B.page.route(resignPollPattern,resignPollHandler);
 try{
  await B.page.evaluate(()=>dispatchEvent(new Event('online')));
  await Promise.race([resignHeld,new Promise((_,reject)=>setTimeout(()=>reject(Error('Lifecycle poll not held')),10000))]);
  const ack=B.page.waitForResponse(r=>r.url().endsWith(api+'/action')&&r.request().method()==='POST',{timeout:10000});
  B.page.once('dialog',d=>d.accept());
  await B.page.getByRole('button',{name:'Resign match',exact:true}).click();
  const response=await ack;assert.equal(response.status(),200,'Resignation POST rejected');
  const result=await response.json();assert.equal(result.session.status,'resigned');assert.equal(result.acknowledgement.sequence,postRoll.sequence+1);
  await B.page.getByRole('button',{name:'Request rematch',exact:true}).waitFor();
 }finally{releaseResignPoll();if(heldResign)await resignDrained;await B.page.unroute(resignPollPattern,resignPollHandler);}
 await history(B.page).getByText(/Resigned match/).waitFor();
 const ended=await read(B.page);
 assert.equal(ended.status,'resigned');
 assert.equal(ended.winnerSeat,0);
 assert.equal(await B.page.getByRole('button',{name:'Resign match',exact:true}).count(),0);
 // Rematch must also supersede a read-only poll, without replaying a mutation.
 let releaseRematchPoll,markRematchPoll,heldRematch=false;
 const rematchGate=new Promise(resolve=>{releaseRematchPoll=resolve;});
 const rematchHeld=new Promise(resolve=>{markRematchPoll=resolve;});
 let finishRematchPoll;
 const rematchDrained=new Promise(resolve=>{finishRematchPoll=resolve;});
 const rematchPollHandler=async route=>{
  if(heldRematch||route.request().method()!=='GET'){await route.continue();return;}
  heldRematch=true;
  try{
   const response=await route.fetch();markRematchPoll();await rematchGate;
   try{await route.fulfill({response});}
   catch(error){
    // A superseding lifecycle command or navigation may cancel the held GET.
    // Only tolerate Playwright's already-handled route; acceptance still requires
    // the real mutation acknowledgement and authoritative state below.
    if(!String(error?.message).includes('Route is already handled!'))throw error;
    console.log('BG81 rematch: superseded GET already handled');
   }
  }finally{finishRematchPoll();}
 };
 await B.page.route(resignPollPattern,rematchPollHandler);
 try{
  await B.page.evaluate(()=>dispatchEvent(new Event('online')));
  await Promise.race([rematchHeld,new Promise((_,reject)=>setTimeout(()=>reject(Error('Rematch poll not held')),10000))]);
  const ack=B.page.waitForResponse(r=>r.url().endsWith(api+'/rematch')&&r.request().method()==='POST',{timeout:10000});
  await B.page.getByRole('button',{name:'Request rematch',exact:true}).click();
  assert.equal((await ack).status(),201,'Rematch POST rejected');
  await B.page.waitForURL('**/games/rooms/*');
 }finally{releaseRematchPoll();if(heldRematch)await rematchDrained;await B.page.unroute(resignPollPattern,rematchPollHandler);}
 const nextRoom=B.page.url().split('/').at(-1);
 assert.notEqual(nextRoom,room);
 const next=await B.page.request.get(base+'/social-api/v1/classic-rooms/'+nextRoom);
 assert.equal(next.status(),200);
 const lobby=(await next.json()).room;
 assert.equal(lobby.gameId,'backgammon');
 assert.equal(lobby.variantId,ended.privateView.target?'match-'+ended.privateView.target:'single');
 assert.equal(ended.sequence,postRoll.sequence+1);
 console.log('BG81 authenticated browser resignation, cancellation and consent rematch passed at '+width);
 assert.deepEqual(errors,[]);
 console.log('Live authenticated browser peers, durable original action, one chat record and revocation verified at '+width);
}finally{await browser.close();}
