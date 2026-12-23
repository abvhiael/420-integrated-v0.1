import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,stat,writeFile,mkdir} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
import {createLocalMahjong,MJ_LOCAL_KEY} from '../core/mahjong-local.js';
import {RULESET_BLOB,seededWall,tile} from '../core/mahjong-wall.js';
const out=resolve(import.meta.dirname,'../../../qualification/mj10-groups');
await mkdir(out,{recursive:true});
const root=resolve(import.meta.dirname,'../dist'),live=process.env.MJ_GROUPS_LIVE==='1';
const csp=(await readFile(resolve(import.meta.dirname,'../_headers'),'utf8')).split('\n').find(l=>l.trim().startsWith('Content-Security-Policy:')).trim().slice('Content-Security-Policy:'.length).trim();
const types={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.svg':'image/svg+xml'};
let server,origin='https://bonggoggles.420integrated.org';
if(!live){
 server=createServer(async(req,res)=>{try{
  const path=new URL(req.url,'http://localhost').pathname;let f=resolve(root,'.'+path);
  assert.ok(f===root||f.startsWith(root+'/'));
  if(!extname(f)||!(await stat(f).catch(()=>null))?.isFile())f=resolve(root,'index.html');
  res.writeHead(200,{'Content-Type':types[extname(f)]??'application/octet-stream','Content-Security-Policy':csp,'Cache-Control':'no-store'});res.end(await readFile(f));
 }catch{res.writeHead(404);res.end();}});
 await new Promise(r=>server.listen(0,'127.0.0.1',r));origin='http://127.0.0.1:'+server.address().port;
}
import {readFileSync} from 'node:fs';
import {gunzipSync} from 'node:zlib';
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

// Generate a legal mid-hand journal with compact rivers on all four sides.
function riverFixture(){
 for(let seed=1;seed<=12;seed++){
  const s=createLocalMahjong({initialJournal:{schema:1,ruleset:RULESET_BLOB,dealer:0,walls:[seededWall(seed)],ops:[]}});
  for(let i=0;i<300&&s.snapshot().phase==='playing';i++){
   const v=s.view(),a=v.legalActions.find(x=>x.action==='pass')??v.legalActions.find(x=>x.action==='draw')??v.legalActions.find(x=>x.action==='discard');
   if(!a)break;s.apply(a.action==='discard'?{...a,tileId:a.tileIds[0]}:a);
   if(s.snapshot().phase==='playing'&&s.view().players.every(p=>p.discards.length>=7))return s.journal();
  }
 }
 throw Error('No legal compact discard river fixture');
}
function firstWinFixture(){
 const tr=JSON.parse(gunzipSync(readFileSync(resolve(import.meta.dirname,'../../../qualification/mj3-8/match-traces.json.gz')))).find(t=>t.name==='capped-self-draw');assert.ok(tr);
 const s=createLocalMahjong({initialJournal:{schema:1,ruleset:RULESET_BLOB,dealer:tr.dealer,walls:[tr.walls[0]],ops:[]}});
 const a=s.view().legalActions.find(x=>x.action==='discard');assert.ok(a);const id=a.tileIds.find(x=>x.startsWith('circle-1#'));assert.ok(id);s.apply({...a,tileId:id});
 while(s.snapshot().hand.window){const pass=s.view().legalActions.find(x=>x.action==='pass');assert.ok(pass);s.apply(pass);}
 s.apply(s.view().legalActions.find(x=>x.action==='draw'));
 const win=s.view().legalActions.find(x=>x.action==='mahjong');assert.ok(win);const saved=s.journal();s.apply(win);assert.equal(s.snapshot().phase,'between-hands');return {saved,choice:win,final:s.snapshot(),result:s.view().result};
}
import {groupWinningTiles,sortDeclaredMelds} from '../core/mahjong-winning-groups.js';
import {createHash} from 'node:crypto';
const browser=await chromium.launch({headless:true});
const report={status:'FAIL',origin,scenarios:[],analytics:[]};
try{
 if(live){
  const hash=b=>createHash('sha256').update(b).digest('hex');
  report.servedAssets=[];
  for(const path of ['core/mahjong.css','core/mahjong-tabletop.js','core/mahjong-winning-groups.js']){
   const expected=hash(await readFile(resolve(root,path))),res=await fetch(origin+'/'+path,{cache:'no-store',signal:AbortSignal.timeout(20000)});
   assert.equal(res.status,200,path);const actual=hash(Buffer.from(await res.arrayBuffer()));report.servedAssets.push({path,expected,actual});
   assert.equal(actual,expected,'canonical domain must serve exact qualified '+path);
  }
 }
 const river=riverFixture();
 for(const width of [1440,390,320]){
  const ctx=await browser.newContext({viewport:{width,height:900},hasTouch:width<600,storageState:{cookies:[],origins:[{origin,localStorage:[{name:MJ_LOCAL_KEY,value:JSON.stringify(river)}]}]}});
  const page=await ctx.newPage(),errors=[],external=[];
  page.on('pageerror',e=>errors.push(e.message));
  page.on('console',m=>{if(m.type()==='error'&&!(live&&/static\.cloudflareinsights\.com\/beacon\.min\.js/.test(m.text())))errors.push(m.text());});
  page.on('request',r=>{const u=new URL(r.url());if(u.origin===origin&&!u.pathname.startsWith('/social-api/'))return;if(live&&u.origin==='https://static.cloudflareinsights.com'&&u.pathname.startsWith('/beacon.min.js'))report.analytics.push(u.origin+u.pathname);else external.push(u.origin+u.pathname);});
  await page.goto(origin+'/games/mahjong/play?mode=human');await page.locator('[data-mj-reveal]').click();
  for(const dir of ['top','bottom','left','right']){
   const tiles=page.locator('.mj-discards-'+dir+' .mj-piece');assert.ok(await tiles.count()>=7,dir);
   const a=await tiles.nth(0).boundingBox(),b=await tiles.nth(1).boundingBox(),c=await tiles.nth(width>600?5:2).boundingBox(),d=await tiles.nth(width>600?6:3).boundingBox();
   assert.ok(Math.abs(a.y-b.y)<2&&Math.abs(a.y-c.y)<2&&b.x>a.x&&d.y>a.y,JSON.stringify({dir,width,a,b,c,d,reason:'row-major'}));
   assert.ok(a.width>=(width>600?30:12),dir+' readable tile width '+a.width);
  }
  const board=await page.locator('.mj-board').boundingBox();assert.ok(board.x>=-1&&board.x+board.width<=width+1,'board overflow');
  await page.screenshot({path:resolve(out,(live?'live':'local')+'-rivers-'+width+'.png'),caret:'initial'});
  assert.deepEqual(errors,[]);assert.deepEqual(external,[]);await ctx.close();report.scenarios.push({width,rivers:true});
 }
 const f=firstWinFixture(),terminal=terminalLocalFixture();
 for(const [name,fixture,width] of [['hand',f,1440],['terminal',terminal,390]]){
  const ctx=await browser.newContext({viewport:{width,height:900},hasTouch:width<600,storageState:{cookies:[],origins:[{origin,localStorage:[{name:MJ_LOCAL_KEY,value:JSON.stringify(fixture.saved)}]}]}});
  const page=await ctx.newPage(),errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.goto(origin+'/games/mahjong/play?mode=human');await page.locator('[data-mj-reveal]').click();await page.locator('[data-mj-action="mahjong"]:enabled').click();
  const choices=page.locator('[data-mj-choice]');if(await choices.count())await page.getByRole('button',{name:fixture.choice.label,exact:true}).click();
  const dialog=page.locator('[data-mj-result-dialog]');await dialog.waitFor({state:'visible'});
  const actual=createLocalMahjong({initialJournal:JSON.parse((await ctx.storageState()).origins.find(o=>o.origin===origin).localStorage.find(x=>x.name===MJ_LOCAL_KEY).value)});
  assert.deepEqual(actual.snapshot(),fixture.final);
  const r=actual.view().result;
  assert.equal(await dialog.locator('[data-mj-winning-tiles] img').count(),r.winningTiles.length);
  const expected=groupWinningTiles(r),groups=await dialog.locator('[data-mj-winning-group]').all();
  assert.equal(groups.length,expected.length);
  for(let i=0;i<groups.length;i++){
   assert.equal(await groups[i].getAttribute('data-mj-winning-group'),expected[i].kind);
   const images=await groups[i].locator('img').all();
   assert.deepEqual(await Promise.all(images.map(img=>img.getAttribute('src'))),expected[i].tiles.map(t=>'/assets/games/mahjong/tile-'+t.face+'.png'));
  }
  const declared=await dialog.locator('[data-mj-declared-group]').all();
  assert.deepEqual(await Promise.all(declared.map(g=>g.getAttribute('data-mj-declared-group'))),sortDeclaredMelds(r.melds).map(m=>m.kind));
  assert.equal(await dialog.locator('[data-mj-winning-tiles] .mj-last').count(),r.winningTiles.filter(t=>t.winning).length);
  assert.equal(await dialog.locator('.mj-meld-tiles img').count(),r.melds.reduce((n,m)=>n+m.tiles.length,0));
  assert.equal(await dialog.locator('.mj-bonuses img').count(),r.bonuses.length);
  for(const a of r.explanation.awards)await dialog.getByText(a.label+': '+a.faan+' faan',{exact:true}).waitFor();
  await dialog.getByText(r.explanation.summary,{exact:true}).waitFor();await dialog.getByRole('heading',{name:'Point transfers'}).waitFor();
  await page.screenshot({path:resolve(out,(live?'live':'local')+'-result-'+name+'.png'),caret:'initial'});
  await dialog.locator('[data-mj-result-close]').click();await dialog.waitFor({state:'hidden'});
  await page.locator('[data-mj-result-review]').click();await dialog.waitFor({state:'visible'});
  if(name==='hand'){await dialog.locator('[data-mj-result-next]').click();await dialog.waitFor({state:'hidden'});await page.locator('[data-mj-reveal]').waitFor();}
  else {assert.equal(await dialog.locator('[data-mj-result-next]').isVisible(),false);await dialog.locator('[data-mj-result-close]').click();await page.getByRole('heading',{name:'Final standings'}).waitFor();}
  assert.deepEqual(errors,[]);await ctx.close();report.scenarios.push({name,winningTiles:r.winningTiles.length,melds:r.melds.length,bonuses:r.bonuses.length,exactSettlement:true});
 }
 report.status='PASS';console.log('MJ VISUAL PASS compact rivers at 1440/390/320, full winning reveal, exact scoring, next hand and final standings');
}finally{await browser.close();server?.close();await writeFile(resolve(out,live?'LIVE.json':'LOCAL.json'),JSON.stringify(report,null,2)+'\n');}
