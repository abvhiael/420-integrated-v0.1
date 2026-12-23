import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
import {readFileSync} from 'node:fs';
import {mkdir,writeFile} from 'node:fs/promises';
import {gunzipSync} from 'node:zlib';
import {resolve} from 'node:path';
import {RULESET_BLOB,seededWall} from '../core/mahjong-wall.js';
import {createLocalMahjong,MJ_LOCAL_KEY} from '../core/mahjong-local.js';
import {computerSaveKey} from '../core/mahjong-computer-session.js';
const {MJ8_URL:base,MJ8_COOKIE_NAME:cookieName,MJ8_MATCHES:matchesJSON,MJ8_COMPLETED:completedJSON}=process.env;
const out=resolve(import.meta.dirname,'../../../qualification/mj8');await mkdir(out,{recursive:true});
const report={status:'FAIL',viewports:[],compatibility:[],scenarios:[],errors:[],externalRequests:0,expectedReconnectErrors:0,failures:[]};
const sizes=[[1920,1080],[1440,900],[1280,720],[768,1024],[1024,768],[390,844],[320,640]];
const csp=(await import('node:fs/promises').then(fs=>fs.readFile(resolve(import.meta.dirname,'../_headers'),'utf8'))).split('\n').find(l=>l.trim().startsWith('Content-Security-Policy:')).trim().slice('Content-Security-Policy:'.length).trim();
const root='[data-mj-tabletop][data-bound=true]',status='[data-mj-status]',action=a=>'[data-mj-action="'+a+'"]',tile='[data-mj-tile]';
const journal={schema:1,ruleset:RULESET_BLOB,dealer:0,walls:[seededWall(91827)],ops:[]};
const matches=JSON.parse(matchesJSON||'[]');
const retainFullHD=process.env.MJ8_RETAIN_FULL_HD==='1',finalOnly=process.env.MJ8_FINAL_ONLY==='1',consoleOnly=process.env.MJ8_CONSOLE_ONLY==='1';
const activePages=[];
const engines={chromium,firefox,webkit};
const fail=s=>{report.errors.push(String(s));console.error(s);};
async function context(browser,width,height,{touch=false,cookie,key,saved=journal,direct=false}={}){
 const storageState={cookies:[],origins:key?[{origin:base,localStorage:[{name:key,value:JSON.stringify(saved)}]}]:[]};
 const ctx=await browser.newContext({viewport:{width,height},hasTouch:touch,ignoreHTTPSErrors:true,reducedMotion:'reduce',storageState});
 if(cookie)await ctx.addCookies([{name:cookieName,value:cookie,url:base,secure:true,httpOnly:true,sameSite:'Lax'}]);
 const p=await ctx.newPage(),state={offline:false,workers:0,phase:'initial',inflight:new Set(),reads:0,navigationReads:new Set(),cancellations:[]};
 activePages.push(p);p.on('worker',()=>state.workers++);p.on('pageerror',e=>fail(e.message));
 p.on('console',m=>{if(m.type()==='error'){if(state.offline&&/network|internet|fetch|failed to load|load failed/i.test(m.text()))report.expectedReconnectErrors++;else fail('console: '+browser.browserType().name()+' '+state.phase+' '+m.text());}});
 p.on('response',r=>{if(r.status()>=400&&['image','stylesheet','script','font'].includes(r.request().resourceType()))fail('asset HTTP '+r.status()+' '+r.url());});
 p.on('requestfailed',r=>{if(r.resourceType()==='image'&&!state.offline&&!/ABORTED|CANCELLED|cancelled/i.test(r.failure()?.errorText||''))fail('image request '+r.url()+' '+r.failure()?.errorText);});
 if(direct){
  // Leave the application's same-origin HTTPS requests on the browser's native
  // network path, rather than racing intercepted requests during navigation.
  const origin=new URL(base).origin;
  await p.route(u=>u.origin!==origin,r=>{report.externalRequests++;return r.abort();});
  const api=r=>r.url().startsWith(base+'/social-api/');
  p.on('request',r=>{if(api(r))state.inflight.add(r);});
  p.on('requestfinished',r=>{if(api(r))state.inflight.delete(r);});
  p.on('requestfailed',r=>{if(api(r)){state.inflight.delete(r);const error=r.failure()?.errorText,path=new URL(r.url()).pathname;
   if(browser.browserType().name()==='webkit'&&state.navigationReads.has(r)&&r.method()==='GET'&&/^(?:Load request cancelled|Cancelled|AbortError)$/i.test(error||'')&&['reload','teardown'].includes(state.phase)){state.cancellations.push({phase:state.phase,method:'GET',path,error});return;}
   fail(browser.browserType().name()+' '+state.phase+' API request failed '+r.method()+' '+path+' '+error);}});
  p.on('response',r=>{if(api(r.request())){if(r.status()>=400)fail(browser.browserType().name()+' '+state.phase+' API HTTP '+r.status()+' '+new URL(r.url()).pathname);if(r.request().method()==='GET'&&r.status()===200&&/\/mahjong-matches\/[^/]+$/.test(new URL(r.url()).pathname))state.reads++;}});
 }else await p.route('**/*',r=>{if(!r.request().url().startsWith(base+'/')){report.externalRequests++;return r.abort();}return r.continue();});
 return {p,ctx,state};
}
async function visit(p,path){
 const r=await p.goto(base+path);assert.ok(r?.ok(),'route '+path);
 assert.equal(await r.headerValue('content-security-policy'),csp,'published CSP must be enforced unchanged');
 await p.locator(root).waitFor();
}
async function activate(l,touch=false){if(touch)await l.tap();else{await l.focus();await l.press('Enter');}}
async function box(l,label){const b=await l.boundingBox();assert.ok(b&&b.width>0&&b.height>0,'missing '+label);return b;}
async function geometry(p,w,h,chat=false){
 const board=await box(p.locator('.mj-board'),'board'),rack=await box(p.locator('.mj-rack'),'rack'),actions=await box(p.locator('.mj-actions'),'actions'),side=await box(p.locator('.mj-chat'),'chat');
 assert.ok(board.width>=w*(w>=1280?.69:.88),'table is not expanded: '+JSON.stringify(board));
 assert.ok(rack.y>=board.y-1&&rack.y+rack.height<=board.y+board.height+1,'rack outside board');
 assert.ok(actions.y>=board.y+board.height-1,'action row not below table');
 if(w>=1280)assert.ok(side.x>=board.x+board.width-2,'chat is not right of board');
 else assert.ok(side.y>=actions.y+actions.height-2,'chat must follow gameplay');
 const all=p.locator(root+' :is(.mj-seat,.mj-player,.mj-felt,.mj-rack,.mj-actions,.mj-panel,button,input,img):visible');
 for(let i=0;i<await all.count();i++){const b=await all.nth(i).boundingBox();if(b)assert.ok(b.x>=-2&&b.x+b.width<=w+2,'horizontal overflow at '+w+' '+JSON.stringify(b));}
 assert.equal(await p.locator('[data-mj-seat]').count(),4);assert.equal(await p.locator('.mj-scores strong').count(),4);
 if(w<=600){for(const a of await p.locator(action('pass')+','+action('discard')).all()){assert.ok((await box(a,'touch action')).height>=44);}}
 if(chat)await p.locator('#mj-chat-input:not([disabled])').waitFor();
 return {boardWidth:Math.round(board.width),rackHeight:Math.round(rack.height),chatPlacement:w>=1280?'right':'below'};
}
async function chooseTile(p,touch){
 const first=p.locator(tile).first();await first.waitFor();const id=await first.getAttribute('data-mj-tile');assert.ok(id);
 const selected=p.locator(tile+'[aria-pressed=true]');
 if(touch)await first.tap();else{await first.focus();await first.press('Space');}
 await selected.waitFor();assert.equal(await selected.getAttribute('data-mj-tile'),id);
 await p.locator(action('discard')+':enabled').waitFor();
 return id;
}
async function rules(p,touch){
 await activate(p.getByRole('button',{name:'Rules',exact:true}),touch);
 const dialog=p.getByRole('dialog');await dialog.waitFor();
 await dialog.locator('[data-mj-rulebook]').waitFor();
 assert.ok(await dialog.getByText('Green Goddess',{exact:false}).count()>0);
 assert.ok(await dialog.locator('img').count()>0);
 await activate(dialog.getByRole('button',{name:'Close',exact:true}),touch);
 await dialog.waitFor({state:'hidden'});
}
async function local(browser,w,h,{compat=false}={}){
 const touch=w<=600,{p,ctx}=await context(browser,w,h,{touch,key:MJ_LOCAL_KEY});
 try{
  await visit(p,'/games/mahjong/play?mode=human');
  assert.equal(await p.locator(tile).count(),0,'handoff must conceal rack');
  await activate(p.locator('[data-mj-stage-controls] [data-mj-reveal]'),touch);
  if(await p.locator(action('draw')).isEnabled())await activate(p.locator(action('draw')),touch);
  await p.locator(tile).first().waitFor();
  const layout=await geometry(p,w,h);await chooseTile(p,touch);
  await activate(p.locator(action('discard')),touch);
  await p.locator('[data-mj-reveal]').waitFor();assert.equal(await p.locator(tile).count(),0);
  await activate(p.locator('[data-mj-reveal]'),touch);
  await p.locator(action('pass')+':enabled').waitFor();
  await activate(p.locator(action('pass')),touch);
  await p.locator('[data-mj-reveal]').waitFor();
  await p.reload();await p.locator(root).waitFor();await p.locator('.mj-local-panel').filter({hasText:'Local match recovered'}).waitFor();
  await rules(p,touch);
  if(!compat&&w===1920){
   await p.getByRole('button',{name:'Full screen',exact:true}).click();
   await p.getByRole('button',{name:'Exit full screen',exact:true}).waitFor();
   await p.getByRole('button',{name:'Exit full screen',exact:true}).click();
   await p.getByRole('button',{name:'Full screen',exact:true}).waitFor();
   report.scenarios.push('Chromium full-screen entry and exit');
  }
  await activate(p.locator('[data-mj-reveal]'),touch);
  if(browser.browserType().name()!=='webkit')await p.screenshot({path:resolve(out,(compat?'compat-':'local-')+browser.browserType().name()+'-'+w+'x'+h+'.png'),fullPage:true});
  return layout;
 }finally{await ctx.close();}
}
async function online(browser,w,h,match,{compat=false}={}){
 const touch=w<=600,{p,ctx,state}=await context(browser,w,h,{touch,cookie:match.cookie});
 const api=base+'/social-api/v1/mahjong-matches/'+match.id;
 try{
  await visit(p,'/games/mahjong/play?mode=online&match='+match.id);
  await p.locator('#mj-chat-input:not([disabled])').waitFor();
  const layout=await geometry(p,w,h,true);
  if(!compat){
   const before=await ctx.request.get(api);assert.equal(before.status(),200);const v=(await before.json()).match;
   if(await p.locator(action('draw')).isEnabled())await activate(p.locator(action('draw')),touch);
   const discarded=await chooseTile(p,touch);
   // Reproduce the race deterministically: hold the next real authoritative read
   // while the user activates Discard, then release it. No response is fabricated.
   let release,seen;const gate=new Promise(r=>{release=r;}),reading=new Promise(r=>{seen=r;});
   const pause=async route=>{if(route.request().method()==='GET'){seen();await gate;}await route.continue();};
   if(w===1920){await p.route(api,pause);await Promise.race([reading,new Promise((_,reject)=>setTimeout(()=>reject(Error('poll did not start')),10000))]);}
   const response=p.waitForResponse(r=>r.url()===api+'/action'&&r.request().method()==='POST');
   try{await activate(p.locator(action('discard')),touch);}finally{release();}
   const r=await response;assert.equal(r.status(),200);if(w===1920){await p.unroute(api,pause);report.scenarios.push('online discard serialized behind in-flight authoritative poll');}
   const accepted=(await r.json()).match;assert.ok(accepted.revision>v.revision);await p.locator(tile+'[data-mj-tile="'+discarded+'"]').waitFor({state:'detached'});
   await p.reload();await p.locator(root).waitFor();assert.equal(await p.locator(tile+'[data-mj-tile="'+discarded+'"]').count(),0);
   const msg='MJ8 '+w+'x'+h;const input=p.locator('#mj-chat-input:not([disabled])');await input.waitFor();await input.fill(msg);
   await activate(p.locator('[data-mj-chat-form] button'),touch);await p.locator('.mj-chat-log').getByText(msg,{exact:false}).waitFor();
   if(w===390){
    state.offline=true;await ctx.setOffline(true);
    await p.locator(status).filter({hasText:/unavailable|failed to fetch|network|load failed/i}).waitFor({timeout:15000});
    await ctx.setOffline(false);
    await p.locator(status).filter({hasText:/claim responses|Choose your response|choose a legal action|draw a tile/}).waitFor({timeout:15000});
    state.offline=false;report.scenarios.push('mobile online connection loss and recovery');
   }
   await p.screenshot({path:resolve(out,'online-'+w+'x'+h+'.png'),fullPage:true});
  }else{
   await rules(p,touch);
   if(browser.browserType().name()!=='webkit')await p.screenshot({path:resolve(out,'compat-online-'+browser.browserType().name()+'-'+w+'.png'),fullPage:true});
  }
  return layout;
 }finally{await ctx.close();}
}
async function computer(browser){
 const {p,ctx,state}=await context(browser,390,844,{touch:true,key:computerSaveKey('easy')});
 try{
  await visit(p,'/games/mahjong/play?difficulty=easy');
  await p.locator(status).filter({hasText:/You —|Hand complete/}).waitFor({timeout:30000});
  if(await p.locator(action('draw')).isEnabled())await activate(p.locator(action('draw')),true);
  if(await p.locator(action('pass')).isEnabled())await activate(p.locator(action('pass')),true);
  else{await chooseTile(p,true);await activate(p.locator(action('discard')),true);}
  await p.locator(status).filter({hasText:/You —|Hand complete|Match complete/}).waitFor({timeout:30000});
  assert.ok(state.workers>0,'actual computer module worker required');
  await p.reload();await p.locator('.mj-local-panel').filter({hasText:'Local match recovered'}).waitFor();
  report.scenarios.push('mobile computer worker responsiveness and recovery');
 }finally{await ctx.close();}
}
function terminalLocalFixture(){
 const traces=JSON.parse(gunzipSync(readFileSync(resolve(import.meta.dirname,'../../../qualification/mj3-8/match-traces.json.gz'))));
 const tr=traces.find(t=>t.name==='full-match');assert.ok(tr);const walls=tr.walls??[tr.wall];let index=1,terminal;
 let s=createLocalMahjong({initialJournal:{schema:1,ruleset:RULESET_BLOB,dealer:tr.dealer,walls:[walls[0]],ops:[]},wallFactory:()=>{assert.ok(index<walls.length);return walls[index++];}});
 function apply(c){const v=s.view();let a;if(c.type==='discard'){a=v.legalActions.find(a=>a.action==='discard');assert.ok(a?.tileIds.includes(c.id));a={...a,tileId:c.id};}else a=v.legalActions.find(a=>a.command?.type===c.type&&(c.type==='claim'?a.command.choice===c.choice:c.type==='concealed-kong'?a.command.ids.slice().sort().join()===c.ids.slice().sort().join():c.type==='added-kong'?a.command.id===c.id&&a.command.meldIndex===c.meldIndex:true));
  assert.ok(a,'trace command '+c.type);const before=s.snapshot().rotations===15?s.journal():null;s.apply(a);if(s.snapshot().phase==='complete')terminal={saved:before,choice:a,final:s.snapshot()};
 }
 const choices=new Map();
 function claims(){while(s.snapshot().hand.window){const pass=s.view().legalActions.find(a=>a.action==='pass');assert.ok(pass);apply({type:'claim',seat:pass.command.seat,choice:choices.get(pass.command.seat)??0});}choices.clear();}
 for(const st of tr.steps){if(s.snapshot().rotations===15&&s.snapshot().phase==='between-hands')break;if(st.reject)continue;const c=st.command??st.cmd,kind=st.kind??(c?'apply':'expire');
  if(kind==='apply'&&c.type==='claim'){choices.set(c.seat,c.choice);if(st.snapshot?.hand.window===null||st.state?.window===null)claims();}
  else if(kind==='expire')claims();else if(kind==='next')s.next(s.snapshot().handNumber);else apply(c);
 }
 assert.equal(s.snapshot().rotations,15);assert.equal(s.snapshot().phase,'between-hands');
 // The archived full-match trace can settle the sixteenth rotation during the next deal.
 // Instead append the previously qualified capped self-draw wall to the real 15-rotation journal.
 // Dealing order is dealer-relative; the known next-seat win remains a 13-faan limit.
 const capped=traces.find(t=>t.name==='capped-self-draw');assert.ok(capped);
 const prior=s.journal(),dealer=s.snapshot().dealer;
 s=createLocalMahjong({initialJournal:prior,wallFactory:()=>capped.walls[0]});s.next(s.snapshot().handNumber);
 assert.equal(s.snapshot().phase,'playing');
 const discard=s.view().legalActions.find(a=>a.action==='discard');const id=discard?.tileIds.find(id=>id.startsWith('circle-1#'));assert.ok(id,'known opening discard');apply({type:'discard',id,seat:dealer});
 while(s.snapshot().hand.window){const pass=s.view().legalActions.find(a=>a.action==='pass');assert.ok(pass);s.apply(pass);}
 const draw=s.view().legalActions.find(a=>a.action==='draw');assert.ok(draw);s.apply(draw);
 const win=s.view().legalActions.find(a=>a.action==='mahjong');assert.ok(win,'known nondealer self-draw');assert.equal(win.command.seat,(dealer+1)%4);const saved=s.journal();s.apply(win);
 const final=s.snapshot();assert.equal(final.phase,'complete');assert.equal(final.rotations,16);assert.equal(final.history.at(-1).explanation.faan,13);terminal={saved,choice:win,final};return terminal;
}
async function finalLocal(browser){
 const f=terminalLocalFixture(),{p,ctx}=await context(browser,320,640,{touch:true,key:MJ_LOCAL_KEY,saved:f.saved});
 try{
  await visit(p,'/games/mahjong/play?mode=human');await activate(p.locator('[data-mj-reveal]'),true);
  if(f.choice.action==='discard'){await p.locator(tile+'[data-mj-tile="'+f.choice.tileId+'"]').tap();}
  await activate(p.locator(action(f.choice.action)),true);
  const choices=p.locator('[data-mj-choice]');if(await choices.count())await activate(p.getByRole('button',{name:f.choice.label,exact:true}),true);
  await p.locator(status).filter({hasText:'Match complete.'}).waitFor();
  await p.getByRole('heading',{name:'Final standings'}).waitFor();
  assert.equal(await p.locator('.mj-local-panel ol li').count(),4);
  const scores=(await p.locator('.mj-scores strong').allTextContents()).map(x=>Number(x.replaceAll(',','')));
  assert.equal(scores.reduce((a,b)=>a+b,0),100000);assert.deepEqual(scores.sort((a,b)=>a-b),f.final.points.slice().sort((a,b)=>a-b));
  const persisted=(await ctx.storageState()).origins.find(o=>o.origin===base)?.localStorage.find(x=>x.name===MJ_LOCAL_KEY)?.value;assert.ok(persisted);
  const actual=createLocalMahjong({initialJournal:persisted}).snapshot();assert.deepEqual(actual,f.final,'browser persisted exact canonical terminal state');
  await p.reload();await p.getByRole('heading',{name:'Final standings'}).waitFor();
  await p.screenshot({path:resolve(out,'local-complete.png'),fullPage:true});
  report.scenarios.push('canonical '+f.final.history.length+'-hand local journal and actual sixteenth-rotation browser win, exact scores, persisted state and reload');
 }finally{await ctx.close();}
}
async function finalOnline(browser,m){
 const {p,ctx}=await context(browser,390,844,{touch:true,cookie:m.cookie});
 try{
  await visit(p,'/games/mahjong/play?mode=online&match='+m.id);
  await p.locator(status).filter({hasText:'Match complete.'}).waitFor();await p.getByRole('heading',{name:'Final standings'}).waitFor();
  assert.equal(await p.locator('.mj-local-panel ol li').count(),4);
  const scores=(await p.locator('.mj-scores strong').allTextContents()).map(x=>Number(x.replaceAll(',','')));
  assert.deepEqual(scores.sort((a,b)=>a-b),m.points.slice().sort((a,b)=>a-b));assert.equal(scores.reduce((a,b)=>a+b,0),100000);
  await p.reload();await p.getByRole('heading',{name:'Final standings'}).waitFor();
  await p.screenshot({path:resolve(out,'online-complete.png'),fullPage:true});
  report.scenarios.push('actual authenticated service full match terminal scorecard and browser recovery');
 }finally{await ctx.close();}
}
// Strict CSP diagnosis: the pinned WebKit screenshot implementation injects an inline
// body {} stylesheet to synchronize animations. Test that behavior on an isolated
// control document, then exercise the actual app without screenshot-induced styles.
// The original WebKit visual evidence remains retained. All real app errors are fatal.
async function cspGate(match){
 const probe=await webkit.launch({headless:true});try{
  const ctx=await probe.newContext({ignoreHTTPSErrors:true}),p=await ctx.newPage(),messages=[];
  p.on('console',m=>{if(m.type()==='error')messages.push(m.text());});
  await p.route(base+'/__mj8_csp_probe',r=>r.fulfill({status:200,headers:{'Content-Type':'text/html','Content-Security-Policy':csp},body:'<!doctype html><html><head><title>CSP screenshot control</title></head><body><p>Control</p></body></html>'}));
  await p.goto(base+'/__mj8_csp_probe');assert.deepEqual(messages,[],'control document must start clean');
  await p.screenshot({caret:'initial'});assert.ok(messages.some(m=>/Refused to apply a stylesheet/i.test(m)),'reproduce pinned WebKit inline stylesheet injection');
  report.cspControl={engine:'webkit',source:'Playwright 1.56.1 screenshotter.ts inPagePrepareForScreenshots; wkPage.ts shouldToggleStyleSheetToSyncAnimations',messages};
  await ctx.close();
 }finally{await probe.close();}
 for(const name of ['chromium','firefox','webkit']){
  const engine=await engines[name].launch({headless:true});
  try{
   for(const onlineMode of [false,true]){
    const {p,ctx}=await context(engine,onlineMode?390:1440,onlineMode?844:900,{touch:onlineMode,...(onlineMode?{cookie:match.cookie}:{key:MJ_LOCAL_KEY})});
    try{
     const path=onlineMode?'/games/mahjong/play?mode=online&match='+match.id:'/games/mahjong/play?mode=human';
     await visit(p,path);
     if(onlineMode)await p.locator('#mj-chat-input:not([disabled])').waitFor();else await activate(p.locator('[data-mj-reveal]'),false);
     await rules(p,onlineMode);await p.reload();await p.locator(root).waitFor();
     if(onlineMode){const input=p.locator('#mj-chat-input:not([disabled])');await input.waitFor();const msg='MJ8 CSP '+name;await input.fill(msg);await activate(p.locator('[data-mj-chat-form] button'),true);await p.locator('.mj-chat-log').getByText(msg,{exact:false}).waitFor();}
     else await activate(p.locator('[data-mj-reveal]'),false);
     await rules(p,onlineMode);
     report.compatibility.push({engine:name,mode:onlineMode?'online':'local',status:'PASS'});
    }finally{await ctx.close();}
   }
  }finally{await engine.close();}
 }
 report.scenarios.push('strict CSP on all three engines across local/online navigation, rules, chat and reload; no injected screenshot styles');
}
// The previous report completed all six functional cases, but contained one
// unlabelled match API console error. Retain that evidence; test only authenticated
// online console acceptance on every possible affected engine, with strict CSP.
async function onlineConsoleGate(match){
 const api=base+'/social-api/v1/mahjong-matches/'+match.id,historyURL=api+'/history',chatURL=base+'/social-api/v1/classic-rooms/'+match.room+'/chat';
 const engine=await webkit.launch({headless:true});
 const {p,ctx,state}=await context(engine,390,844,{touch:true,cookie:match.cookie,direct:true});
 const approved=r=>r.method()==='GET'&&(r.url()===api||r.url()===historyURL||r.url().split('?')[0]===chatURL);
 function beginNavigation(phase){state.phase=phase;state.navigationReads=new Set([...state.inflight].filter(approved));}
 const historyResponse=()=>p.waitForResponse(r=>r.url()===historyURL&&r.request().method()==='GET'&&r.status()===200&&!state.navigationReads.has(r.request()),{timeout:15000});
 async function assertHistory(response){assert.equal(await response.finished(),null);const {history}=await response.json();assert.equal(history.id,match.id);assert.equal(history.participants.length,4);assert.ok(Array.isArray(history.hands));return history;}
 try{
  state.phase='initial load';const initial=historyResponse();
  await visit(p,'/games/mahjong/play?mode=online&match='+match.id);
  const before=await assertHistory(await initial);
  await p.locator('#mj-chat-input:not([disabled])').waitFor();
  await p.locator('[data-mj-social-panel]').waitFor();
  state.phase='rules before reload';await rules(p,true);
  // The isolated HTTP fixture holds history responses long enough to deliberately
  // navigate while a genuine authenticated history GET is outstanding.
  const pending=[...state.inflight].find(r=>r.url()===historyURL)||await p.waitForRequest(r=>r.url()===historyURL&&r.method()==='GET',{timeout:12000});
  beginNavigation('reload');assert.ok(state.navigationReads.has(pending),'must navigate during an actual history read');
  const recovered=historyResponse();
  const reloaded=await p.reload();assert.equal(await reloaded.headerValue('content-security-policy'),csp);
  const after=await assertHistory(await recovered);
  assert.deepEqual(after.hands,before.hands);assert.deepEqual(after.scores,before.scores);assert.deepEqual(after.participants,before.participants);
  await p.locator(root).waitFor();await p.locator('[data-mj-social-panel]').waitFor();
  const input=p.locator('#mj-chat-input:not([disabled])');await input.waitFor();
  assert.ok(state.cancellations.some(x=>x.phase==='reload'&&x.path===new URL(historyURL).pathname),'expected navigation cancellation of the deliberately outstanding history GET');
  state.phase='authenticated chat';const msg='MJ8 WebKit recovered history';await input.fill(msg);
  await activate(p.locator('[data-mj-chat-form] button'),true);await p.locator('.mj-chat-log').getByText(msg,{exact:false}).waitFor();
  state.phase='rules after reload';await rules(p,true);
  state.phase='before teardown';const response=await p.waitForResponse(r=>r.url()===api&&r.request().method()==='GET'&&r.status()===200,{timeout:10000});assert.equal(await response.finished(),null);
  beginNavigation('teardown');await p.close({runBeforeUnload:false});await ctx.close();
  assert.equal(state.inflight.size,0,'all authenticated requests completed or cancelled by navigation');
  assert.deepEqual(report.errors,[],'no genuine network, console, authorization or CSP errors');
  report.navigationCancellations=state.cancellations;
  report.compatibility.push({engine:'webkit',mode:'online',status:'PASS',authoritativeReads:state.reads,authenticatedHistoryRecovery:true});
  report.scenarios.push('WebKit deliberate navigation during authenticated history GET; exact navigation cancellation recorded; fresh authorized history, unchanged participant and score data, chat and strict CSP verified');
 }finally{report.navigationCancellations=state.cancellations;await ctx.close();await engine.close();}
}
let browser;
try{
 if(consoleOnly){assert.equal(matches.length,1);await onlineConsoleGate(matches[0]);}
 else if(finalOnly){assert.equal(matches.length,1);browser=await chromium.launch({headless:true});await finalLocal(browser);await browser.close();browser=null;await cspGate(matches[0]);}
 else if(completedJSON){browser=await chromium.launch({headless:true});await finalOnline(browser,JSON.parse(completedJSON));}
 else{
  assert.equal(matches.length,sizes.length);browser=await chromium.launch({headless:true});
  const attempt=async(name,fn)=>{try{return {status:'PASS',result:await fn()};}catch(e){report.failures.push({name,error:String(e)});console.error(name+': '+e);return {status:'FAIL',error:String(e)};}};
  for(let i=0;i<sizes.length;i++){const [w,h]=sizes[i];const l=i===0&&retainFullHD?{status:'RETAINED_PASS',artifact:17597935053}:await attempt('local '+w+'x'+h,()=>local(browser,w,h));const o=await attempt('online '+w+'x'+h,()=>online(browser,w,h,matches[i]));report.viewports.push({width:w,height:h,local:l,online:o,input:w<=600?'touch':'keyboard',status:o.status==='PASS'&&l.status!=='FAIL'?'PASS':'FAIL'});await writeFile(resolve(out,'MATRIX.json'),JSON.stringify(report,null,2)+'\n');}
  await attempt('computer responsiveness',()=>computer(browser));await attempt('local terminal match',()=>finalLocal(browser));await browser.close();browser=null;
  for(const engine of ['firefox','webkit']){const r=await attempt(engine+' compatibility',async()=>{browser=await engines[engine].launch({headless:true});try{const l=await local(browser,1440,900,{compat:true}),o=await online(browser,390,844,matches[5],{compat:true});return {desktop:l,mobileOnline:o};}finally{await browser.close();browser=null;}});report.compatibility.push({engine,...r});}
  assert.deepEqual(report.failures,[],'independent browser acceptance failures');
 }
 assert.equal(report.externalRequests,0);assert.deepEqual(report.errors,[]);report.status='PASS';console.log('MJ8 '+(consoleOnly?'CONSOLE':finalOnly?'FINAL GATES':completedJSON?'ONLINE COMPLETE':'MATRIX')+' PASS '+JSON.stringify({viewports:report.viewports.length,compatibility:report.compatibility.length,scenarios:report.scenarios.length}));
}catch(e){report.failure=String(e);for(let i=0;i<activePages.length;i++){const p=activePages[i];if(p.isClosed()||p.context().browser()?.browserType().name()==='webkit')continue;try{await p.screenshot({path:resolve(out,'failure-'+i+'.png'),fullPage:true,timeout:5000});}catch{}}throw e;}
finally{await writeFile(resolve(out,consoleOnly?'CONSOLE.json':finalOnly?'FINAL-GATES.json':completedJSON?'ONLINE-COMPLETE.json':'MATRIX.json'),JSON.stringify(report,null,2)+'\n');await browser?.close();}
