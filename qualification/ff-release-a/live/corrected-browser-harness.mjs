import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,writeFile,mkdir,stat} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {pathToFileURL} from 'node:url';
const web=resolve(import.meta.dirname,'..'),out=resolve(web,'dist'),evidence=resolve(process.env.FF_A_EVIDENCE);
const {chromium}=await import(pathToFileURL(resolve(process.env.FF_A_PLAYWRIGHT,'node_modules/playwright/index.mjs')).href);
await mkdir(evidence,{recursive:true});
let server,origin=process.env.FF_A_ORIGIN;
const live=Boolean(origin);
if(!origin){
 const headers=(await readFile(resolve(out,'_headers'),'utf8')).split('\n').filter(l=>l.startsWith('  ')&&l.includes(':')).map(l=>l.trim().split(/: (.*)/s).slice(0,2));
 const security=Object.fromEntries(headers);
 const mime={'.html':'text/html','.js':'text/javascript','.mjs':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon'};
 server=createServer(async(req,res)=>{try{
  const u=new URL(req.url,'http://localhost');let p=resolve(out,'.'+decodeURIComponent(u.pathname));
  if(!p.startsWith(out+sep)&&p!==out){res.writeHead(403);res.end();return;}
  if(u.pathname==='/favicon.ico'){res.writeHead(204);res.end();return;}
  try{if((await stat(p)).isDirectory())p=resolve(p,'index.html');}catch{}
  let data;try{data=await readFile(p);}catch(e){if(extname(u.pathname))throw e;p=resolve(out,'index.html');data=await readFile(p);}
  if(!res.destroyed){res.writeHead(200,{...security,'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(data);}
 }catch{if(!res.destroyed){if(!res.headersSent)res.writeHead(404);res.end();}}});
 await new Promise(r=>server.listen(0,'127.0.0.1',r));origin='http://127.0.0.1:'+server.address().port;
}
const browser=await chromium.launch({headless:true}),results=[];
const key='bonggoggles:45s:match:v1';
async function checkImages(page){const bad=await page.locator('img:visible').evaluateAll(async a=>{await Promise.all(a.map(i=>i.decode().catch(()=>{})));return a.filter(i=>!i.naturalWidth).map(i=>i.src);});assert.deepEqual(bad,[]);}
async function checkSize(page){assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'horizontal overflow');}
try{
 for(const [name,width,height] of [['desktop',1440,900],['tablet',768,1024],['mobile',390,844]]){
  const context=await browser.newContext({viewport:{width,height}}),page=await context.newPage(),errors=[],failures=[],external=[],violations=[];
  page.on('pageerror',e=>console.error('catalogue browser:',String(e)));page.on('response',r=>{if(r.status()>=400)console.error('browser HTTP:',r.status(),r.url())});
  assert.equal((await page.goto(origin+'/games',{waitUntil:'domcontentloaded'})).status(),200);
  const link=page.locator('#canadian-classics a[href="/games/45s/play/"]');
  try{try{await link.waitFor({timeout:10000});}catch{await page.reload({waitUntil:'domcontentloaded'});await link.waitFor({timeout:15000});}}catch(e){console.error('catalogue diagnostic:',await page.locator('body').innerText());await page.screenshot({path:resolve(evidence,name+'-catalogue-failure.png')});throw e;}assert.match(await link.textContent(),/Forty-Fives/);
  const tile=link.locator('xpath=ancestor::article');assert.match(await tile.textContent(),/Local play · no wallet/);assert.equal(await tile.locator('a[href*="online"],a[href*="/rooms"]').count(),0);
  assert.equal(await tile.locator('img[src="/assets/games/45s/logo.png"]').count(),1);
  assert.equal((await page.goto(origin+'/games/45s',{waitUntil:'domcontentloaded'})).status(),200);await page.locator('a[href="/games/45s/play/"]').waitFor();assert.match(await page.locator('body').textContent(),/Online multiplayer is not yet available/);
  await page.goto(origin+'/games/45s/online/',{waitUntil:'domcontentloaded'});assert.match(await page.locator('main').textContent(),/Online multiplayer is not yet available/);assert.equal(await page.locator('form').count(),0);
  await page.addInitScript(()=>{globalThis.__ffCSP=[];document.addEventListener('securitypolicyviolation',e=>globalThis.__ffCSP.push(e.violatedDirective+':'+e.blockedURI));const original=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){a[0]=42;return a;}return original(a);};});
  page.on('pageerror',e=>errors.push(String(e)));page.on('response',r=>{if(r.status()>=400)failures.push(r.url())});const telemetry=[]; const isBeacon=u=>{const x=new URL(u);return x.origin==='https://static.cloudflareinsights.com'&&x.pathname.startsWith('/beacon.min.js/');};
await page.route('https://static.cloudflareinsights.com/beacon.min.js/**',r=>r.abort('blockedbyclient'));
page.on('request',r=>{if(isBeacon(r.url()))telemetry.push(r.url());else if(!r.url().startsWith(origin+'/'))external.push(r.url());});
  await page.clock.install();await page.goto(origin+'/games/45s/play/',{waitUntil:'domcontentloaded'});
  await page.locator('input[name=avatar]').last().waitFor();await checkSize(page);await checkImages(page);
  assert.equal(await page.locator('input[name=avatar]').count(),20);assert.equal(await page.locator('input[name=frame]').count(),10);assert.equal(await page.locator('input[name=back]').count(),4);assert.equal(await page.locator('input[name=table]').count(),4);
  assert.equal(await page.locator('select[name=seats] option').count(),7);
  assert.equal(await page.locator('a:has-text("Return to Games")').getAttribute('href'),'/games');
  await page.locator('input[name=avatar][value="19"]').check();await page.locator('input[name=frame][value="9"]').check();await page.locator('input[name=back][value=heritage-tartan]').check();await page.locator('input[name=table][value=navy]').check();
  await page.locator('select[name=seats]').selectOption(name==='desktop'?'2':'10');await page.locator('select[name=difficulty]').selectOption('expert');await page.getByRole('button',{name:'Start game'}).click();
  await page.clock.runFor(650);await checkSize(page);await checkImages(page);
  assert.equal(await page.locator('#opponents .seat').count(),name==='desktop'?1:9);
  assert.equal(await page.locator('#hand button').count(),5);assert.equal(await page.locator('#stage').getAttribute('data-table'),'navy');
  let holds=0,finished=false,steps=0,history=0;
  while(steps++<(name==='desktop'?450:80)){
   const stage=await page.locator('#stage').getAttribute('data-stage');
   if(stage==='bot')await page.clock.runFor(500);
   else if(stage==='dealing')await page.clock.runFor(650);
   else if(stage==='human'){if(await page.locator('#rob').isVisible())await page.locator('#decline-rob').click();else await page.locator('#hand button:enabled').first().click();}
   else if(stage==='hold'){assert.equal(await page.locator('#trick .played').count(),name==='desktop'?2:10);holds++;if(holds===1){await checkSize(page);await checkImages(page);await page.screenshot({path:resolve(evidence,name+'-trick.png'),animations:'disabled'});}await page.clock.runFor(1000);if(name!=='desktop')break;}
   else if(stage==='hand-summary'){history++;await page.locator('#summary-action').click();}
   else if(stage==='game-summary'){await page.locator('#summary-action').click();finished=true;break;}
   else assert.fail(stage);
  }
  assert.ok(holds>0);if(name==='desktop'){assert.ok(finished);const saved=await page.evaluate(k=>JSON.parse(localStorage.getItem(k)),key);assert.equal(saved.stage,'finished');await page.reload();await page.locator('#game:visible').waitFor();assert.equal(await page.locator('#stage').getAttribute('data-stage'),'finished');}
  assert.deepEqual(errors,[]);assert.deepEqual(failures,[]);assert.deepEqual(external,[]);const csp=await page.evaluate(()=>globalThis.__ffCSP);const blockedAnalytics=csp.filter(v=>v.startsWith('script-src-elem:')&&isBeacon(v.slice('script-src-elem:'.length)));assert.deepEqual(csp.filter(v=>!blockedAnalytics.includes(v)),[]);
  await page.locator('a:has-text("Return to Games")').click();await page.locator('#canadian-classics a[href="/games/45s/play/"]').waitFor();
  results.push({name,width,height,holds,history,finished,returnToGames:true,noWallet:true,onlineLocked:true,errors,failures,external,telemetryBlocked:telemetry,cspBlockedAnalytics:blockedAnalytics});
  await context.close();
 }
 await writeFile(resolve(evidence,live?'live-browser.json':'candidate-browser.json'),JSON.stringify({origin,live,results},null,2)+'\n');console.log(JSON.stringify({origin,live,results}));
}finally{await browser.close();if(server)await new Promise(r=>server.close(r));}
