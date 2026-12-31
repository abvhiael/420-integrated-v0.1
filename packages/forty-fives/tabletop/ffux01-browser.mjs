import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile,stat} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {pathToFileURL} from 'node:url';
const evidence=resolve(process.env.FF_UX_EVIDENCE),out=resolve(process.env.FF_UX_PACKAGE);
const {chromium}=await import(pathToFileURL(resolve(process.env.FF_UX_PLAYWRIGHT,'node_modules/playwright/index.mjs')).href);
await mkdir(evidence,{recursive:true});
let server,origin=process.env.FF_UX_ORIGIN;
const live=!!origin;
if(!origin){
 const mime={'.html':'text/html','.js':'text/javascript','.mjs':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json'};
 server=createServer(async(req,res)=>{try{const u=new URL(req.url,'http://localhost');let p=resolve(out,'.'+decodeURIComponent(u.pathname));if(!p.startsWith(out+sep))throw Error('path');if(u.pathname==='/favicon.ico'){res.writeHead(204);res.end();return}if((await stat(p)).isDirectory())p=resolve(p,'index.html');const b=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(b)}catch{if(!res.headersSent)res.writeHead(404);res.end()}});
 await new Promise(r=>server.listen(0,'127.0.0.1',r));origin='http://127.0.0.1:'+server.address().port;
}
const browser=await chromium.launch({headless:true}),results=[];
async function step(p){const s=await p.locator('#stage').getAttribute('data-stage');if(s==='dealing')await p.clock.runFor(650);else if(s==='bot')await p.clock.runFor(500);else if(s==='hold')await p.clock.runFor(1000);else if(s==='human'){if(await p.locator('#rob').isVisible())await p.locator('#decline-rob').click();else await p.locator('#hand button:enabled').first().click()}else if(s==='hand-summary'||s==='game-summary')await p.locator('#summary-action').click();else assert.equal(s,'finished');return s;}
async function geometry(p,desktop){
 const g=await p.evaluate(()=>{const box=id=>{const r=document.getElementById(id).getBoundingClientRect();return {x:r.x,y:r.y,w:r.width,h:r.height,b:r.bottom}};return {viewport:[innerWidth,innerHeight],doc:[document.documentElement.scrollWidth,document.documentElement.scrollHeight],app:box('app'),stage:box('stage'),hand:box('hand'),info:box('info-panel'),chat:box('chat-panel'),rail:box('right-rail'),score:box('score'),card:document.querySelector('#hand button')?.getBoundingClientRect().width||0}});
 assert.ok(g.doc[0]<=g.viewport[0]+1,JSON.stringify(g));
 assert.ok(g.app.w>=g.viewport[0]-1,'full width '+JSON.stringify(g));
 if(desktop){assert.ok(g.doc[1]<=g.viewport[1]+1,'desktop overflow '+JSON.stringify(g));assert.ok(g.stage.h>=g.viewport[1]*.66,'table height '+JSON.stringify(g));assert.ok(g.hand.b<=g.viewport[1]&&g.hand.b<=g.stage.b+1,'hand visible '+JSON.stringify(g));assert.ok(g.stage.x<=12,'table must begin at left viewport edge '+JSON.stringify(g));assert.ok(g.stage.w>=g.viewport[0]*.72,'table must use remaining width '+JSON.stringify(g));assert.ok(g.rail.x>=g.stage.x+g.stage.w-1&&g.rail.x+g.rail.w>=g.viewport[0]-12,'right rail must be flush right '+JSON.stringify(g));assert.ok(g.info.x>=g.rail.x&&g.chat.x>=g.rail.x,'all information and chat in right rail '+JSON.stringify(g));}
 assert.ok(g.card>=43.5,'card touch size '+JSON.stringify(g));return g;
}
try{
 for(const [name,width,height,seats] of [['desktop',1920,900,4],['laptop',1280,720,10],['tablet',768,1024,4],['mobile',390,844,4],['landscape',844,390,4]]){
  const context=await browser.newContext({viewport:{width,height},reducedMotion:'reduce',hasTouch:name==='mobile'}),p=await context.newPage(),errors=[],missing=[],network=[];
  p.on('pageerror',e=>errors.push(String(e)));p.on('response',r=>{if(r.status()>=400&&r.url().startsWith(origin+'/')&&!r.url().endsWith('/favicon.ico'))missing.push(r.url())});p.on('request',r=>{if(!r.url().startsWith(origin+'/')&&!r.url().startsWith('https://static.cloudflareinsights.com/'))network.push(r.url())});
  await p.route('https://static.cloudflareinsights.com/**',r=>r.abort('blockedbyclient'));
  await p.addInitScript(()=>{const f=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){a[0]=42;return a}return f(a)}});
  await p.clock.install({time:new Date('2026-01-01T00:00:00Z')});await p.clock.pauseAt(new Date('2026-01-01T00:00:02Z'));
  assert.equal((await p.goto(origin+'/games/45s/play/',{waitUntil:'domcontentloaded'})).status(),200);
  await p.locator('select[name=seats]').selectOption(String(seats));await p.locator('select[name=preset]').selectOption('plain-tricks');await p.locator('select[name=finish]').selectOption('immediate');await p.getByRole('button',{name:'Start game',exact:true}).click();
  await p.locator('#game:visible').waitFor();await p.clock.runFor(650);
  const desktop=width>=1050&&height>=650;assert.equal(await p.locator('#opponents .seat').count(),seats-1);assert.equal(await p.locator('#hand button').count(),5);
  const g=await geometry(p,desktop);
  await p.getByRole('button',{name:'Rules',exact:true}).click();assert.ok(await p.locator('#rules').isVisible());assert.match(await p.locator('#rules-content').innerText(),/standard 52-card deck/);await p.locator('#rules button').click();
  for(const id of ['info-panel','rank-panel','chat-panel','trick-panel']){let panel=p.locator('#'+id);if(!desktop)await panel.locator('summary').click();assert.ok(await panel.evaluate(n=>n.open));}
  assert.match(await p.locator('#game-info').innerText(),/45 points/);assert.ok(await p.locator('#rank-content .ranking').count()>0);
  await p.locator('#chat-input').fill('Good luck!');await p.getByRole('button',{name:'Send',exact:true}).click();assert.match(await p.locator('#chat-log').innerText(),/You: Good luck!/);assert.match(await p.locator('#chat-log').innerText(),/Computer 1: Good luck to everyone!/);
  await p.locator('[data-chat="Nice trick!"]').click();assert.match(await p.locator('#chat-log').innerText(),/You: Nice trick!/);
  await p.locator('#chat-input').fill('<b>local message</b>');await p.getByRole('button',{name:'Send',exact:true}).click();assert.match(await p.locator('#chat-log').innerText(),/<b>local message<\/b>/);assert.equal(await p.locator('#chat-log b').count(),0);
  if(!desktop)for(const id of ['info-panel','rank-panel','chat-panel','trick-panel'])await p.locator('#'+id+' summary').click();
  let holds=0,finished=false,played=false;
  for(let n=0;n<(name==='desktop'?500:100);n++){const s=await p.locator('#stage').getAttribute('data-stage');if(s==='human'&&!await p.locator('#rob').isVisible())played=true;if(s==='hold'){holds++;if(holds===1){await geometry(p,desktop);await p.screenshot({path:resolve(evidence,(live?'live-':'candidate-')+name+'.png'),animations:'disabled',fullPage:!desktop});if(name!=='desktop')break}}if(s==='finished'){finished=true;break}await step(p)}
  assert.ok(played&&holds>0);assert.ok(await p.locator('#trick-content li').count()>0||finished);
  if(name==='desktop'){assert.ok(finished);await p.reload();await p.locator('#game:visible').waitFor();assert.equal(await p.locator('#stage').getAttribute('data-stage'),'finished')}
  assert.equal(await p.getByRole('link',{name:'Return to Games',exact:true}).getAttribute('href'),'/games');
  assert.deepEqual(errors,[]);assert.deepEqual(missing,[]);assert.deepEqual(network,[]);
  results.push({name,width,height,seats,geometry:g,fullViewport:desktop,rules:true,info:true,chat:true,computerReply:true,safeText:true,holds,finished,errors,missing,network});await context.close();
 }
 await writeFile(resolve(evidence,(live?'live':'candidate')+'-ux.json'),JSON.stringify({status:'passed',origin,live,results},null,2)+'\n');
 console.log('FFUX01_BROWSER_PASS '+JSON.stringify(results.map(x=>({name:x.name,holds:x.holds,finished:x.finished,chat:x.chat,fullViewport:x.fullViewport}))));
}finally{await browser.close();if(server)await new Promise(r=>server.close(r))}
