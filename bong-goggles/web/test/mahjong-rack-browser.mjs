import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,stat,writeFile,mkdir} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
import {createLocalMahjong,MJ_LOCAL_KEY} from '../core/mahjong-local.js';
import {RULESET_BLOB,seededWall,tile} from '../core/mahjong-wall.js';
const out=resolve(import.meta.dirname,'../../../qualification/mj10-rack');
await mkdir(out,{recursive:true});
const root=resolve(import.meta.dirname,'../dist'),live=process.env.MJ_RACK_LIVE==='1';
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
let journal,initial;
for(let seed=1;seed<=100;seed++){
 const j={schema:1,ruleset:RULESET_BLOB,dealer:0,walls:[seededWall(seed)],ops:[]},s=createLocalMahjong({initialJournal:j});
 if(s.view().legalActions.some(a=>a.action==='discard')&&s.view().hand.length>=13){journal=j;initial=s;break;}
}
assert.ok(journal);
const browser=await chromium.launch({headless:true});
const report={status:'FAIL',origin,scenarios:[],analytics:[],errors:[]};
try{
 for(const width of [1440,390]){
  const ctx=await browser.newContext({viewport:{width,height:900},hasTouch:width===390,storageState:{cookies:[],origins:[{origin,localStorage:[{name:MJ_LOCAL_KEY,value:JSON.stringify(journal)}]}]}});
  const page=await ctx.newPage();const errors=[],external=[];
  page.on('pageerror',e=>errors.push(e.message));
  page.on('request',r=>{const u=new URL(r.url());if(u.origin===origin&&!u.pathname.startsWith('/social-api/'))return;if(live&&u.origin==='https://static.cloudflareinsights.com'&&u.pathname.startsWith('/beacon.min.js'))report.analytics.push(u.origin+u.pathname);else external.push(u.origin+u.pathname);});
  await page.goto(origin+'/games/mahjong/play?mode=human');
  const rack=page.locator('.mj-rack [data-mj-tile]'),sort=page.locator('[data-mj-rack-sort]');
  await page.locator('[data-mj-reveal]').waitFor();assert.equal(await rack.count(),0);assert.equal(await sort.count(),0);
  await page.locator('[data-mj-reveal]').click();await sort.waitFor();
  const readIds=async()=>{const all=await rack.all();return Promise.all(all.map(n=>n.getAttribute('data-mj-tile')));};
  const saved=async()=>JSON.parse((await ctx.storageState()).origins.find(o=>o.origin===origin).localStorage.find(x=>x.name===MJ_LOCAL_KEY).value);
  const before=await readIds();assert.deepEqual(before,initial.view().hand.map(t=>t.id));
  await rack.nth(0).click();await page.locator('[data-mj-rack-right]').click();
  assert.deepEqual(await readIds(),[before[1],before[0],...before.slice(2)]);
  await page.locator('[data-mj-rack-left]').click();assert.deepEqual(await readIds(),before);
  if(width===1440){await rack.first().dragTo(rack.last());assert.deepEqual(await readIds(),[...before.slice(1),before[0]]);await rack.last().focus();await page.keyboard.press('Alt+ArrowLeft');assert.equal((await readIds()).at(-2),before[0]);}
  await sort.click();
  const ordered=await readIds(),faces=['wan','bamboo','circle'].flatMap(s=>Array.from({length:9},(_,i)=>s+'-'+(i+1))).concat(['wind-east','wind-south','wind-west','wind-north','dragon-red','dragon-green','dragon-white']);
  assert.deepEqual(ordered.map(id=>faces.indexOf(tile(id).face)),ordered.map(id=>faces.indexOf(tile(id).face)).sort((a,b)=>a-b));
  assert.deepEqual(ordered.slice().sort(),before.slice().sort());assert.deepEqual(await saved(),journal);
  const chosen=ordered[0];await rack.first().click();if(await rack.first().getAttribute('aria-pressed')!=='true')await rack.first().click();
  await page.locator('[data-mj-action="discard"]:enabled').click();
  await page.locator('[data-mj-reveal]').waitFor();assert.equal(await rack.count(),0);assert.equal(await sort.count(),0);
  const after=await saved();assert.equal(after.ops.length,1);assert.equal(after.ops[0].command.id,chosen);assert.equal(after.ops[0].command.type,'discard');
  await page.locator('[data-mj-reveal]').click();assert.ok(await rack.count()>0);assert.ok(!(await readIds()).includes(chosen));assert.deepEqual(errors,[]);assert.deepEqual(external,[]);
  report.scenarios.push({width,manual:true,sort:true,drag:width===1440,keyboard:width===1440,privacy:true,discardIdentity:true});await page.screenshot({path:resolve(out,(live?'live-':'local-')+width+'.png'),caret:'initial'});await ctx.close();
 }
 report.status='PASS';console.log('MJ RACK PASS desktop drag and keyboard; mobile selected movement; sort; unchanged journal and private handoff');
}finally{await browser.close();server?.close();await writeFile(resolve(out,live?'LIVE.json':'LOCAL.json'),JSON.stringify(report,null,2)+'\n');}
