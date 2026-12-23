import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {writeFile,mkdir} from 'node:fs/promises';
import {gunzipSync} from 'node:zlib';
import {createHash} from 'node:crypto';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
import {RULESET_BLOB,seededWall,tile} from '../core/mahjong-wall.js';
import {createLocalMahjong,MJ_LOCAL_KEY} from '../core/mahjong-local.js';
import {computerSaveKey} from '../core/mahjong-computer-session.js';
const origin='https://bonggoggles.420integrated.org',out=resolve(import.meta.dirname,'../../../qualification/mj10-live');
const art=JSON.parse(readFileSync(resolve(import.meta.dirname,'../core/mahjong-art.json')));
await mkdir(out,{recursive:true});
const report={status:'FAIL',origin,assets:[],scenarios:[],errors:[],productionMultiplayer:false};
const hash=b=>createHash('sha256').update(b).digest('hex');
async function get(path){const r=await fetch(origin+path,{redirect:'error',cache:'no-store',signal:AbortSignal.timeout(20000)});assert.equal(r.status,200,path);return Buffer.from(await r.arrayBuffer());}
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

const browser=await chromium.launch({headless:true});
try{
 // Verify every exact published artwork file, not a screenshot approximation.
 const entries=Object.entries(art.assets);assert.equal(entries.length,218);
 for(let i=0;i<entries.length;i+=8)await Promise.all(entries.slice(i,i+8).map(async([n,a])=>{const bytes=await get('/'+art.root+'/'+n);assert.equal(bytes.length,a.bytes,n);assert.equal(hash(bytes),a.sha256,n);report.assets.push(n);}));
 const inventory=seededWall(91827);assert.equal(inventory.length,148);assert.equal(new Set(inventory).size,148);assert.equal(new Set(inventory.map(x=>tile(x).face)).size,46);
 // Match the live served gameplay modules to the immutable package.
 for(const n of ['classics.js','mahjong-local-ui.js','mahjong-release.js','mahjong-network.js','mahjong-wall.js','mahjong-hand.js','mahjong-score.js','mahjong-match.js','mahjong-computer.js','mahjong-rules.js','mahjong.css']){
  assert.equal(hash(await get('/core/'+n)),hash(readFileSync(resolve(import.meta.dirname,'../core',n))),n);
 }
 report.scenarios.push('218 exact production PNGs; 46 faces, 148 physical tiles; live module identity');
 const desktop=await browser.newContext({viewport:{width:1440,height:900}}),p=await desktop.newPage();
 p.on('pageerror',e=>report.errors.push(e.message));
 await p.goto(origin+'/games',{waitUntil:'domcontentloaded'});const link=p.getByRole('link',{name:'Play local Mahjong',exact:true});await link.waitFor({timeout:30000});
 const logo=p.locator('article').filter({has:link}).locator('img[src$="/mahjong-logo.png"]');assert.equal(await logo.count(),1);await logo.waitFor();
 await link.click();await p.locator('[data-mj-tabletop][data-bound=true]').waitFor();
 await p.screenshot({path:resolve(out,'catalogue-play.png'),caret:'initial'});await desktop.close();
 for(const [difficulty,width,height] of [['easy',1440,900],['medium',390,844],['hard',1440,900]]){
  const ctx=await browser.newContext({viewport:{width,height},hasTouch:width===390});const p=await ctx.newPage();
  const unexpected=[];p.on('pageerror',e=>report.errors.push(e.message));p.on('console',m=>{if(m.type()==='error')report.errors.push(m.text());});p.on('request',r=>{if(new URL(r.url()).origin!==origin||new URL(r.url()).pathname.startsWith('/social-api/'))unexpected.push(r.url());});
  await p.goto(origin+'/games/mahjong/play?difficulty='+difficulty);const table=p.locator('[data-mj-tabletop][data-bound=true]');await table.waitFor();
  await p.locator('[data-mj-mode]').filter({hasText:'Local human vs three computers'}).waitFor();
  await p.getByText('Three '+difficulty+' computer opponents.',{exact:false}).waitFor();
  const initial=await ctx.storageState();const saved=()=>ctx.storageState().then(s=>s.origins.find(o=>o.origin===origin)?.localStorage.find(x=>x.name===computerSaveKey(difficulty))?.value);
  const raw=await saved();assert.ok(raw);assert.equal(JSON.parse(raw).walls[0].length,148);
  const discard=p.locator('[data-mj-action="discard"]'),draw=p.locator('[data-mj-action="draw"]:enabled'),pass=p.locator('[data-mj-action="pass"]:enabled');
  // Wait for computer turns, then use actual enabled human actions.
  const limit=Date.now()+30000;let played=false;
  while(Date.now()<limit&&!played){
   if(await draw.count()){await draw.click();played=true;}
   else if(await pass.count()){await pass.click();played=true;}
   else if(await p.locator('[data-mj-tile]').count()&&!(await p.locator('[data-mj-computer-thinking]').count())){await p.locator('[data-mj-tile]').first().click();if(await discard.isEnabled()){await discard.click();played=true;}}
   if(!played)await new Promise(r=>setTimeout(r,100));
  }
  assert.ok(played,'human action '+difficulty);
  const until=Date.now()+10000;while(await saved()===raw&&Date.now()<until)await new Promise(r=>setTimeout(r,100));
  assert.notEqual(await saved(),raw,'persisted progress '+difficulty);
  await p.reload();await table.waitFor();await p.locator('[data-mj-mode]').filter({hasText:'Local human vs three computers'}).waitFor();
  assert.equal(await p.locator('[data-mj-fullscreen]').count(),1);
  // Fullscreen API is used only on desktop; mobile already fills the viewport.
  if(width>600){await p.locator('[data-mj-fullscreen]').click();await p.locator('.mj-tabletop:fullscreen').waitFor();await p.locator('[data-mj-fullscreen]').click();}
  await p.screenshot({path:resolve(out,difficulty+'.png'),caret:'initial'});
  assert.deepEqual(unexpected,[],'local route must remain independent of wallet and backend');
  report.scenarios.push('wallet-free '+difficulty+' '+width+'x'+height+', actual action, persistence and refresh');
  await ctx.close();
 }
 const f=terminalLocalFixture(),ctx=await browser.newContext({viewport:{width:390,height:844},hasTouch:true,storageState:{cookies:[],origins:[{origin,localStorage:[{name:MJ_LOCAL_KEY,value:JSON.stringify(f.saved)}]}]}});
 const q=await ctx.newPage();q.on('pageerror',e=>report.errors.push(e.message));q.on('console',m=>{if(m.type()==='error')report.errors.push(m.text());});
 await q.goto(origin+'/games/mahjong/play?mode=human');await q.locator('[data-mj-reveal]').tap();await q.locator('[data-mj-action="mahjong"]:enabled').tap();
 const choices=q.locator('[data-mj-choice]');if(await choices.count())await q.getByRole('button',{name:f.choice.label,exact:true}).tap();
 await q.getByRole('heading',{name:'Final standings'}).waitFor();assert.equal(await q.locator('.mj-local-panel ol li').count(),4);
 const saved=(await ctx.storageState()).origins.find(o=>o.origin===origin).localStorage.find(x=>x.name===MJ_LOCAL_KEY).value;
 assert.deepEqual(createLocalMahjong({initialJournal:saved}).snapshot(),f.final);
 await q.reload();await q.getByRole('heading',{name:'Final standings'}).waitFor();await q.screenshot({path:resolve(out,'local-complete.png'),caret:'initial'});
 report.scenarios.push('retained 15-rotation canonical journal; live final winning action, exact complete 16 rotations, settlement and refresh');
 await q.goto(origin+'/games/mahjong/rules');await q.locator('[data-mj-rulebook]').waitFor();await q.getByText('Green Goddess',{exact:true}).waitFor();await q.getByText('Thirteen Orphans',{exact:true}).waitFor();await q.locator('[data-mj-print]').waitFor();await q.screenshot({path:resolve(out,'rules.png'),caret:'initial'});
 report.scenarios.push('live illustrated rules, printable control and special-hand catalogue');
 await q.goto(origin+'/games/mahjong/play?mode=online');await q.locator('[data-mj-online-readiness]').filter({hasText:'not available yet'}).waitFor({timeout:12000});assert.equal(await q.locator('[data-mj-tabletop]').count(),0);
 report.scenarios.push('live online gate fails closed while production DB is unavailable');
 await ctx.close();assert.deepEqual(report.errors,[]);report.status='PASS';console.log('MJ10 LIVE LOCAL PASS assets=218 faces=46 tiles=148 difficulties=3 terminalRotations=16');
}finally{await browser.close();await writeFile(resolve(out,'PUBLIC.json'),JSON.stringify(report,null,2)+'\n');}
