import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'../dist');
const mime={'.js':'text/javascript','.mjs':'text/javascript','.html':'text/html','.json':'application/json','.css':'text/css','.png':'image/png','.svg':'image/svg+xml','.webp':'image/webp','.jpg':'image/jpeg'};
let server,base=process.env.GO4_BASE;
if(!base){
 const headers=await readFile(resolve(root,'_headers'),'utf8');
 const csp=headers.match(/^\s*Content-Security-Policy:\s*(.+)$/m)?.[1];assert.ok(csp,'missing published CSP');
 const config=JSON.parse(await readFile(resolve(root,'runtime-config.json'),'utf8'));
 server=createServer(async(req,res)=>{try{
  const p=decodeURIComponent(new URL(req.url,'http://localhost').pathname);
  if(p==='/runtime-config.json'){res.writeHead(200,{'Content-Type':'application/json','Cache-Control':'no-store','Content-Security-Policy':csp});res.end(JSON.stringify({...config,appOrigin:base}));return}
  const file=resolve(root,'.'+(p==='/'||p.startsWith('/games/')?'/index.html':p));if(!file.startsWith(root+sep)){res.writeHead(403);res.end();return}
  const data=await readFile(file);res.writeHead(200,{'Content-Type':mime[extname(file)]||'application/octet-stream','Cache-Control':'no-store','Content-Security-Policy':csp,'X-Content-Type-Options':'nosniff'});res.end(data)
 }catch{res.writeHead(404);res.end('Not found')}});
 await new Promise((ok,bad)=>{server.once('error',bad);server.listen(0,'127.0.0.1',ok)});
 base='http://127.0.0.1:'+server.address().port;
}
const browser=await chromium.launch({headless:true,args:['--no-sandbox']});
try{
 for(const level of ['easy','medium','hard'])for(const human of ['1','2']){
  const page=await browser.newPage();const errors=[];const workers=[];
  await page.context().route(/^https?:\/\//,r=>new URL(r.request().url()).origin===new URL(base).origin?r.continue():r.abort('blockedbyclient'));
  const cdp=await page.context().newCDPSession(page);await cdp.send('Performance.enable');
  page.on('pageerror',e=>errors.push(String(e)));page.on('worker',w=>workers.push(w.url()));
  await page.goto(new URL('/games/go/table?practice=1',base).href);
  await page.locator('[data-go-level]').selectOption(level);
  await page.locator('[data-go-human]').selectOption(human);
  await page.evaluate(()=>{window.go4Gaps=[];let last=performance.now();window.go4Timer=setInterval(()=>{const now=performance.now();window.go4Gaps.push(now-last);last=now},20)});
  const start=Date.now();await page.locator('[data-go-start]').click();
  if(human==='2'){await page.waitForFunction(()=>Number(document.querySelector('[data-go-move]').textContent)===1,{},{timeout:10000});assert.ok(Date.now()-start>=1400,'computer first move pacing')}
  await page.locator('[data-go-point][data-legal="true"]').first().waitFor();
  const before=Number(await page.locator('[data-go-move]').textContent());const placed=Date.now();
  await page.locator('[data-go-point][data-legal="true"]').first().click();
  await page.waitForFunction(n=>Number(document.querySelector('[data-go-move]').textContent)===n+2,before,{timeout:10000});
  assert.ok(Date.now()-placed>=1400,'reply pacing');
  assert.ok(workers.some(u=>u.includes('go-bot-worker.js')),'dedicated worker missing');
  const maxGap=await page.evaluate(()=>{clearInterval(window.go4Timer);return Math.max(...window.go4Gaps)});
  assert.ok(maxGap<200,'main-thread timer gap '+maxGap);assert.deepEqual(errors,[]);
  const heap=await cdp.send('Runtime.getHeapUsage');
  console.log(JSON.stringify({level,human,replyMs:Date.now()-placed,maxGap,rendererJSHeapBytes:heap.usedSize,rendererJSHeapCapacityBytes:heap.totalSize}));
  await page.close();
 }
}finally{await browser.close();if(server)await new Promise(ok=>server.close(ok))}
