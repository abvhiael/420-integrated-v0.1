// BC-2.4 real-Chromium source-art, responsive layout and route smoke.
// Browser fixture is local and unauthenticated; it is NOT live 420ID acceptance.
import assert from 'node:assert/strict';
import {readFile,mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {publishLabyrinthWallpaper,wallpaperPath,verifyWallpaper} from '../scripts/labyrinth-wallpaper.mjs';
import {createServer} from 'node:http';
import {resolve,dirname,extname,sep} from 'node:path';
import {fileURLToPath} from 'node:url';
import {chromium} from 'playwright';

const root=resolve(dirname(fileURLToPath(import.meta.url)),'..');
const published=await mkdtemp(resolve(tmpdir(),'labyrinth-wallpaper-'));
await publishLabyrinthWallpaper(root,published);
const types={'.js':'text/javascript','.mjs':'text/javascript','.json':'application/json',
 '.css':'text/css','.html':'text/html','.png':'image/png','.webp':'image/webp','.svg':'image/svg+xml'};
const handler=async(req,res)=>{
 const url=new URL(req.url,'http://localhost');
 if(url.pathname==='/runtime-config.json'){
  const config=JSON.parse(await readFile(resolve(root,'runtime-config.example.json'),'utf8'));
  config.appOrigin='http://127.0.0.1:'+res.socket.localPort;
  config.environment='staging';
  config.features={...config.features,accountSocial:false,accountGames:false,
   classicRooms:false,classicCommunications:false};
  res.writeHead(200,{'Content-Type':'application/json','Cache-Control':'no-store'});
  res.end(JSON.stringify(config));return;
 }
 let name=decodeURIComponent(url.pathname);
 if(name==='/'||name==='/games'||name.startsWith('/games/')||
    name.startsWith('/classics/'))name='/index.html';
 if(name.includes('..')||name.includes('\\0')){res.writeHead(403);res.end();return}
 const full=resolve(root,'.'+name);
 if(!full.startsWith(root+sep)){res.writeHead(403);res.end();return}
 try{
  const bytes=await readFile(name==='/'+wallpaperPath?resolve(published,wallpaperPath):full);
  res.writeHead(200,{'Content-Type':types[extname(full)]||'application/octet-stream',
   'Cache-Control':'no-store'});res.end(bytes);
 }catch{res.writeHead(404);res.end('Not found')}
};
const server=createServer((req,res)=>void handler(req,res).catch(()=>{
 if(!res.headersSent)res.writeHead(500);res.end('Fixture error')
}));
let browser;
try{
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
 const origin='http://127.0.0.1:'+server.address().port;
 browser=await chromium.launch({headless:true,args:['--no-sandbox']});
 for(const viewport of [{width:1366,height:850},{width:390,height:844}]){
  const context=await browser.newContext({viewport,isMobile:viewport.width<500,hasTouch:viewport.width<500});
  const page=await context.newPage();const errors=[];
  page.on('pageerror',error=>errors.push(error.message));
  await page.goto(origin+'/games/labyrinth-cribbage',{waitUntil:'domcontentloaded'});
  // The bootstrap shell contains <main> before async configuration and module loading finish.
  // Wait for the actual route content, with a finite timeout; retain every assertion below.
  await page.locator('main').getByRole('heading',{name:/Labyrinth Cribbage/i}).first().waitFor({state:'visible',timeout:30000});
  await page.locator('main img[src="/assets/games/labyrinth-cribbage/labyrinth.png"]').first().waitFor({state:'visible',timeout:30000});
  // This route must be a real application page, never an empty/404 fallback.
  assert.match(await page.locator('main').innerText(),/Labyrinth Cribbage/i);
  const board=page.locator('img[src="/assets/games/labyrinth-cribbage/labyrinth.png"]').first();
  assert.equal(await board.count(),1,'original board must be rendered on catalogue route');
  await board.evaluate(image=>image.decode());
  assert.deepEqual(await board.evaluate(image=>({width:image.naturalWidth,height:image.naturalHeight})),
   {width:1254,height:1254});
  // The application replaces the route DOM while the peg atlas/configuration
  // settles. Wait for the live image and its own parent to satisfy the same
  // geometric invariant, rather than sampling a detached element.
  // Capture the actual passing geometry in the same browser task that checks it.
  // The old wait followed by a separate locator evaluation allowed a route
  // replacement between the two calls, sampling a different image/layout.
  const geometry=await page.waitForFunction(()=>{
   const image=document.querySelector('.lab-board-art img[src="/assets/games/labyrinth-cribbage/labyrinth.png"]');
   if(!image?.isConnected||!image.complete||image.naturalWidth!==1254)return false;
   const rect=image.getBoundingClientRect(),parent=image.closest('.lab-board-art').getBoundingClientRect();
   const metrics={width:rect.width,height:rect.height,container:parent.width,containerHeight:parent.height,
    viewport:window.innerWidth,document:document.documentElement.scrollWidth};
   return metrics.width>0&&Math.abs(metrics.width-metrics.container)<2&&
    Math.abs(metrics.height-metrics.containerHeight)<2&&Math.abs(metrics.width-metrics.height)<2&&
    metrics.document<=metrics.viewport+2?metrics:false;
  },null,{timeout:10000}).catch(async error=>{
   console.error('Labyrinth preview geometry diagnostics',await page.locator('.lab-board-art').evaluateAll(arts=>arts.map(art=>{
    const img=art.querySelector('img'),r=img?.getBoundingClientRect(),p=art.getBoundingClientRect();
    return {image:r?.toJSON(),parent:p.toJSON(),imageStyle:img?getComputedStyle(img).cssText:null,viewport:innerWidth,document:document.documentElement.scrollWidth};
   })));throw error;
  });
  const metrics=await geometry.jsonValue();await geometry.dispose();
  assert.ok(Math.abs(metrics.width-metrics.height)<2&&Math.abs(metrics.height-metrics.containerHeight)<2,
   'board and parent must be square and share both dimensions');
  console.log('Labyrinth responsive preview',JSON.stringify({viewport,...metrics}));
  assert.ok(metrics.width>0&&Math.abs(metrics.width-metrics.container)<2,
   'board image must occupy the responsive square');
  assert.ok(metrics.document<=metrics.viewport+2,
   'Labyrinth preview must not cause horizontal overflow');
  await page.locator('.lab-board-art .lab-peg-overlay').first().waitFor({timeout:10000});
  assert.equal(await page.locator('.lab-board-art .lab-peg-overlay circle').count(),4,'two resting pegs per colour');
  // Verify the actual user-approved numbered atlas in Chromium: score 0 and
  // finish 325 must remain pixel-aligned at both desktop and mobile widths.
  const pegGeometry=await page.evaluate(async()=>{
   const {validateLabyrinthPegAtlas,renderLabyrinthPegOverlay}=await import('/core/labyrinth-peg-overlay.js');
   const atlas=await(await fetch('/core/labyrinth-peg-map.json')).json();
   if(!validateLabyrinthPegAtlas(atlas))throw Error('physical atlas rejected in browser');
   const art=document.querySelector('.lab-board-art');
   art.querySelector('.lab-peg-overlay')?.remove();
   art.insertAdjacentHTML('beforeend',renderLabyrinthPegOverlay({
    scores:[0,325],teams:[0,1]
   },atlas));
   const image=art.querySelector('img'),svg=art.querySelector('svg');
   const imageRect=image.getBoundingClientRect();
   const pegs=[...svg.querySelectorAll('circle')].map(circle=>{
    const x=Number(circle.getAttribute('cx')),y=Number(circle.getAttribute('cy'));
    const actual=new DOMPoint(x,y).matrixTransform(svg.getScreenCTM());
    const expected={x:imageRect.left+x*imageRect.width/1254,
     y:imageRect.top+y*imageRect.height/1254};
    return {score:circle.dataset.pegScore,
     error:Math.hypot(actual.x-expected.x,actual.y-expected.y)};
   });
   svg.remove();
   return pegs;
  });
  assert.deepEqual(pegGeometry.map(p=>p.score),['0','325']);
  assert.ok(pegGeometry.every(p=>p.error<2),
   'peg circles must scale with 1254px board, not viewport coordinates');
  assert.equal(await page.locator('[data-lab-art-missing]:visible').count(),0);
  assert.equal(await page.locator('.labyrinth-setup button:not([disabled])').count(),0);
  assert.deepEqual(errors,[]);
  await context.close();
 }
 // Exercise the real browser-loaded, signed-seat adapter (not just a static board).
 // Fixture response models the qualified account-games transport boundary;
 // it cannot substitute for deployed two-account authorization acceptance.
 const authenticated=await browser.newContext({viewport:{width:1280,height:800}});
 const tab=await authenticated.newPage();
 await tab.goto(origin+'/games/labyrinth-cribbage',{waitUntil:'domcontentloaded'});
 const sessionJourney=await tab.evaluate(async()=>{
  const {LabyrinthSessionController,LABYRINTH_RULES_HASH}=await import('/core/labyrinth-session.js');
  const {LABYRINTH_RULES_VERSION,LABYRINTH_MANIFEST_SHA,
    renderLabyrinthTable}=await import('/core/labyrinth-cribbage-ui.js');
  const subject='30000000-3333-4333-8333-333333333333';
  const id='10000000-1111-4111-8111-111111111111';
  const roomId='20000000-2222-4222-8222-222222222222';
  const hand=[0,1,2,3,4,5,6,7,8];
  let authorized=true,revision=1,actions=0;
  const snapshot=()=>({onChain:false,wager:false,rewards:false,
   session:{id,roomId,gameId:'labyrinth-cribbage',seatCount:2,status:'active',
    rulesVersion:LABYRINTH_RULES_VERSION,rulesHash:LABYRINTH_RULES_HASH,
    sequence:revision,turnSeat:revision===1?0:1,deadline:null,
    winnerSeat:null,updatedAt:'2026-11-23T18:00:00Z',viewerSeat:0,
    privateView:{gameId:'labyrinth-cribbage',variant:'labyrinth-2p',round:1,
     phase:'discard',dealer:1,turn:revision===1?0:1,seat:0,
     scores:[0,0],hand:revision===1?hand:hand.slice(3),
     cardCounts:[revision===1?9:6,9],cribCount:revision===1?0:3,
     discarded:[revision>1,false],starter:-1,pegCount:0,
     pegPile:[],pegged:[[],[]],saidGo:[false,false],lastShow:[],
     lastAwards:[],losers:[],winner:null}}});
  const reply=(body,status=200)=>new Response(JSON.stringify(body),{
   status,headers:{'Content-Type':'application/json'}});
  const mock=async(url,options={})=>{
   const p=new URL(url,location.origin).pathname.replace(/^\/social-api(?=\/v1\/)/,'');
   if(!authorized)return reply({error:'not_authorized'},403);
   if(p==='/v1/me')return reply({walletRequired:false,profile:{subject}});
   if(p==='/v1/classic-sessions')return reply({onChain:false,wager:false,
    rewards:false,sessions:[{id,roomId,gameId:'labyrinth-cribbage',
     rulesVersion:LABYRINTH_RULES_VERSION,rulesHash:LABYRINTH_RULES_HASH,
     sequence:revision,status:'active'}]});
   if(p==='/v1/classic-sessions/'+id+'/action'){
    const body=JSON.parse(options.body||'{}');
    if(options.method!=='POST'||body.expectedSequence!==2||revision!==1||
       JSON.stringify(body.move)!==JSON.stringify({type:'discard',cards:[0,1,2]}))
      return reply({error:'conflict'},409);
    actions++;revision=2;return reply(snapshot());
   }
   if(p==='/v1/classic-sessions/'+id)return reply(snapshot());
   return reply({error:'missing'},404);
  };
  const controller=new LabyrinthSessionController({enabled:true,fetchImpl:mock});
  await controller.open(id);
  if(controller.state.status!=='ready'||controller.state.view.hand.length!==9)
   throw Error('authenticated browser table did not open');
  controller.select([0,1,2]);
  await controller.open(id,{quiet:true});
  if(controller.state.selection.join(',')!=='0,1,2')
   throw Error('refresh bounced back to menu or dropped selection');
  if(!renderLabyrinthTable({view:controller.state.view,selection:controller.state.selection})
      .includes('Send 3 cards to crib'))throw Error('private browser hand did not render');
  await controller.act({type:'discard',cards:[0,1,2]});
  if(actions!==1||controller.state.view.sequence!==2||
     controller.state.view.hand.length!==6||controller.state.status!=='ready')
   throw Error('server-confirmed browser discard or uninterrupted table failed');
  // Independent controller = browser cold reload, not in-memory resume.
  const cold=new LabyrinthSessionController({enabled:true,fetchImpl:mock});
  await cold.list();
  if(cold.state.recoverable.length!==1||cold.state.recoverable[0].id!==id)
   throw Error('My Games missing authenticated match after cold restart');
  await cold.open(id);
  if(cold.state.status!=='ready'||cold.state.view.sequence!==2)
   throw Error('cold resume did not recover canonical match');
  authorized=false;
  await cold.open(id,{quiet:true});
  if(cold.state.view!==null||cold.state.status==='ready')
   throw Error('revoked browser session leaked private cards');
  authorized=true;
  await cold.open(id,{quiet:true});
  if(cold.state.status!=='ready'||cold.state.view.hand.length!==6)
   throw Error('browser reconnect did not restore authenticated match');
  controller.invalidate();cold.invalidate();
  return {actions,revision,oldCardsHidden:!cold.state.view};
 });
 assert.deepEqual(sessionJourney,{actions:1,revision:2,oldCardsHidden:true});
 await authenticated.close();

 // Full application journey through real route handlers and DOM bindings.
 // The HTTP fixture supplies authoritative wire responses; no controller or
 // history methods are called directly by this test.
 const journey=await browser.newContext({viewport:{width:1366,height:850}});
 const page=await journey.newPage();
 const actor='30000000-3333-4333-8333-333333333333',roomId='20000000-2222-4222-8222-222222222222',match='10000000-1111-4111-8111-111111111111';
 const other='40000000-4444-4444-8444-444444444444';
 const hash='9eed3af244d95dd1757b2ce82c1f66d85581a9b0656e0f36eba825cf8ddbc791';
 let room=null,started=false,creates=0,starts=0;
 const envelope={onChain:false,wager:false,rewards:false};
 const summary={id:match,roomId,gameId:'labyrinth-cribbage',seatCount:2,status:'active',rulesVersion:'v2.0',rulesHash:hash,sequence:2,turnSeat:0,deadline:null,winnerSeat:null,updatedAt:'2026-11-28T18:00:00Z'};
 const snapshot={...envelope,session:{...summary,viewerSeat:0,privateView:{gameId:'labyrinth-cribbage',variant:'labyrinth-2p',round:1,phase:'discard',dealer:1,turn:0,seat:0,scores:[0,0],hand:[0,1,2,3,4,5,6,7,8],cardCounts:[9,6],cribCount:3,discarded:[false,true],starter:-1,pegCount:0,pegPile:[],pegged:[[],[]],saidGo:[false,false],lastShow:[],lastAwards:[],losers:[],winner:null}}};
 await page.route('**/runtime-config.json',async route=>{
  const config=JSON.parse(await readFile(resolve(root,'runtime-config.example.json'),'utf8'));
  config.appOrigin=origin;config.environment='staging';
  config.features={...config.features,accountSocial:true,accountGames:true,classicRooms:true,classicCommunications:false};
  await route.fulfill({json:config});
 });
 await page.route('**/social-api/**',async route=>{
  const request=route.request(),path=new URL(request.url()).pathname.replace(/^\/social-api/,'');
  const reply=(json,status=200)=>route.fulfill({status,json});
  const body=request.method()==='POST'?request.postDataJSON():null;
  const roomEnvelope={...envelope,playable:false};
  if(path==='/v1/me')return reply({walletRequired:false,profile:{subject:actor,displayName:'Labyrinth fixture'}});
  if(path==='/v1/classic-rooms/friends')return reply({...envelope,friends:[]});
  if(path==='/v1/classic-rooms'&&body){
   creates++;assert.equal(body.gameId,'labyrinth-cribbage');assert.equal(body.seatCount,2);
   room={id:roomId,host:actor,gameId:'labyrinth-cribbage',visibility:'private',seatCount:2,status:'open',revision:1,variantId:'labyrinth-2p',seats:[{index:0,team:0,controller:'human',subject:actor},{index:1,team:1,controller:'empty'}],invites:[]};
   return reply({...roomEnvelope,room},201);
  }
  if(path==='/v1/classic-rooms')return reply({...roomEnvelope,rooms:room?[room]:[]});
  if(path==='/v1/classic-rooms/'+roomId+'/change'){
   assert.equal(body.action,'bot');assert.equal(body.seat,1);
   room={...room,status:'ready',revision:2,seats:[room.seats[0],{index:1,team:1,controller:'bot',difficulty:'medium'}]};
   return reply({...roomEnvelope,room});
  }
  if(path==='/v1/classic-rooms/'+roomId)return reply({...roomEnvelope,room});
  if(path==='/v1/classic-sessions'&&body){
   starts++;assert.equal(body.roomId,roomId);assert.equal(room.gameId,'labyrinth-cribbage');
   started=true;room={...room,status:'in_game',revision:3};return reply(snapshot,201);
  }
  if(path==='/v1/classic-sessions')return reply({...envelope,sessions:[{...summary,id:other,gameId:'cribbage'},...(started?[summary]:[])]});
  if(path==='/v1/classic-sessions/'+match)return reply(snapshot);
  return reply({error:'not_fixture_endpoint'},404);
 });
 await page.goto(origin+'/games',{waitUntil:'domcontentloaded'});
 await page.locator('main a[href="/games/labyrinth-cribbage"]').first().click({timeout:30000});
 await page.getByRole('link',{name:'Play in a room',exact:true}).click();
 await page.waitForURL('**/games/rooms/labyrinth-cribbage');
 const game=page.locator('form[data-classic-room-create] select[name=gameId]');
 await game.waitFor({timeout:30000});
 assert.equal(await game.inputValue(),'labyrinth-cribbage');
 assert.deepEqual(await game.locator('option').evaluateAll(options=>options.map(o=>o.value)),['labyrinth-cribbage']);
 await page.reload({waitUntil:'domcontentloaded'});
 await game.waitFor({timeout:30000});assert.equal(await game.inputValue(),'labyrinth-cribbage');
 await page.getByRole('button',{name:'Create room',exact:true}).click();
 await page.waitForURL('**/games/rooms/'+roomId);
 await page.getByRole('button',{name:'Set computer seat',exact:true}).click({timeout:30000});
 await page.getByRole('button',{name:'Start Labyrinth Cribbage',exact:true}).click({timeout:30000});
 await page.waitForURL('**/games/labyrinth-cribbage/play?session='+match);
 const liveBoard=page.locator('main .labyrinth-game img[src="/assets/games/labyrinth-cribbage/labyrinth.png"]');
 await liveBoard.waitFor({timeout:30000});
 const response=await page.request.get(origin+'/'+wallpaperPath);
 assert.equal(response.status(),200);
 assert.equal(response.headers()['content-type'],'image/png');
 const publishedBytes=await response.body();
 assert.deepEqual(publishedBytes,await readFile(resolve(root,wallpaperPath)));
 const expectedWallpaper=verifyWallpaper(publishedBytes);
 const wallpaper=await page.locator('.app-shell').evaluate(async shell=>{
  const css=getComputedStyle(shell),url=css.backgroundImage;
  const img=new Image();img.src='/assets/games/labyrinth-cribbage/labyrinth-wallpaper.png';await img.decode();
  return {url,size:css.backgroundSize,width:img.naturalWidth,height:img.naturalHeight};
 });
 assert.match(wallpaper.url,/labyrinth-wallpaper\.png/);
 assert.equal(wallpaper.size,'cover');
 assert.deepEqual({width:wallpaper.width,height:wallpaper.height},expectedWallpaper);

 await page.waitForFunction(()=>{
  const img=document.querySelector('main .lab-table .lab-board-art img');
  if(!img?.isConnected||!img.complete||!img.naturalWidth)return false;
  const {width,height}=img.getBoundingClientRect();
  const controls=document.querySelector('.lab-table-main');
  if(!controls)return false;
  const a=controls.getBoundingClientRect(),b=img.getBoundingClientRect();
  return width>=Math.min(1000,innerHeight-235)&&Math.abs(width-height)<2&&a.right<=b.left+2&&b.bottom<=innerHeight+2&&a.bottom<=innerHeight+2;
 },{},{timeout:10000}).catch(async error=>{
  console.error('Expanded board layout diagnostics',await liveBoard.evaluate(img=>{
   const sizes=[];for(let el=img;el;el=el.parentElement){const css=getComputedStyle(el);sizes.push({tag:el.tagName,className:el.className,width:el.getBoundingClientRect().width,height:el.getBoundingClientRect().height,grid:css.gridTemplateColumns,maxWidth:css.maxWidth});}return sizes;
  }));throw error;
 });
 const boardSize=await liveBoard.evaluate(img=>({width:img.getBoundingClientRect().width,height:img.getBoundingClientRect().height,viewport:innerWidth}));
 assert.ok(boardSize.width>=Math.min(1000,850-235)&&Math.abs(boardSize.width-boardSize.height)<2,'desktop board maximizes usable viewport height');
 const simultaneous=await page.locator('.lab-table').evaluate(table=>{const board=table.querySelector('.lab-board-art').getBoundingClientRect(),hand=table.querySelector('[aria-label="Your private hand"]').getBoundingClientRect(),count=table.querySelector('[aria-label="Public pegging count"]').getBoundingClientRect();return [board,hand,count].every(r=>r.top>=0&&r.bottom<=innerHeight+2&&r.left>=0&&r.right<=innerWidth+2)&&hand.right<=board.left+2;});
 assert.ok(simultaneous,'hand, count, actions and full board must fit on one desktop screen');
 assert.ok(boardSize.width<=boardSize.viewport,'expanded board must fit viewport');
 await page.getByText('Send 3 cards to crib',{exact:true}).waitFor({timeout:30000});
 assert.equal(await page.locator('.cribbage-app').count(),0);
 assert.equal(creates,1);assert.equal(starts,1);
 await page.goto(origin+'/games/rooms/'+roomId,{waitUntil:'domcontentloaded'});
 await page.getByRole('link',{name:'Resume your private Labyrinth table'}).click({timeout:30000});
 await page.waitForURL('**/games/labyrinth-cribbage/play?session='+match);
 await liveBoard.waitFor({timeout:30000});
 await page.goto(origin+'/games/labyrinth-cribbage/history',{waitUntil:'domcontentloaded'});
 const recovery=page.locator('nav[aria-label="My Labyrinth games"] a');
 await recovery.first().waitFor({timeout:30000});
 assert.equal(await recovery.count(),1);assert.equal(await recovery.first().getAttribute('href'),'/games/labyrinth-cribbage/play?session='+match);
 await recovery.first().click();await page.waitForURL('**/games/labyrinth-cribbage/play?session='+match);
 await liveBoard.waitFor({timeout:30000});assert.equal(await page.locator('.cribbage-app').count(),0);
 // A real DOM modal driven by the verified transport, never a client score calculation.
 const scored=await page.evaluate(async()=>{
  const {renderLabyrinthShowSplash}=await import('/core/labyrinth-cribbage-ui.js');
  const {normalizeLabyrinthSession,LABYRINTH_RULES_HASH}=await import('/core/labyrinth-session.js');
  const wire={status:200,data:{onChain:false,wager:false,rewards:false,session:{id:'10000000-1111-4111-8111-111111111111',roomId:'20000000-2222-4222-8222-222222222222',gameId:'labyrinth-cribbage',seatCount:2,status:'active',rulesVersion:'v2.0',rulesHash:LABYRINTH_RULES_HASH,sequence:50,turnSeat:0,deadline:null,winnerSeat:null,updatedAt:'2026-11-23T18:00:00Z',viewerSeat:0,privateView:{gameId:'labyrinth-cribbage',variant:'labyrinth-2p',round:2,phase:'discard',dealer:0,turn:0,seat:0,scores:[14,28],hand:[0,1,2,3,4,5,6,7,8],cardCounts:[9,9],cribCount:0,discarded:[false,false],starter:-1,pegCount:0,pegPile:[],pegged:[[],[]],saidGo:[false,false],lastAwards:[],losers:[],winner:null,lastShow:[0,1,1].map((seat,i)=>({seat,isCrib:i===2,cards:[10,11,12,13,14,15],starter:30,score:{fifteens:2,pairs:0,runs:0,flush:0,nobs:0,total:2}}))}}}};
  const view=normalizeLabyrinthSession(wire)?.view;
  return [0,1,2].map(i=>renderLabyrinthShowSplash(view,i));
 });
 for(const [i,markup] of scored.entries()){
  assert.ok(markup);
  await page.evaluate(html=>{document.body.insertAdjacentHTML('beforeend',html);const d=document.body.lastElementChild;d.querySelector('button').addEventListener('click',()=>{d.close();d.remove()});d.showModal()},markup);
  const dialog=page.locator('dialog.lab-show-dialog');
  assert.equal(await dialog.locator('h2').textContent(),['Your hand','Player 2 hand · Dealer','Crib'][i]);
  await dialog.getByRole('button').click();assert.equal(await dialog.count(),0);
 }
 await page.goto(origin+'/games',{waitUntil:'domcontentloaded'});
 await page.waitForFunction(()=>!!document.querySelector('.app-shell')&&!document.querySelector('.labyrinth-game'));
 assert.doesNotMatch(await page.locator('.app-shell').evaluate(el=>getComputedStyle(el).backgroundImage),/labyrinth-wallpaper/,'Labyrinth scenery must not leak to other games');
 await journey.close();
 console.log('Labyrinth catalogue → locked game selection → create → bot → start → original board → room resume → My Games PASS');

 console.log('BC-2.4 Chromium approved board/mobile + signed-transport fixture move, cold resume, revocation and reconnect PASS');
}finally{
 if(browser)await browser.close();
 await new Promise(resolve=>server.close(resolve));
 await rm(published,{recursive:true,force:true});
}
