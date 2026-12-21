import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'../dist');
const mime={'.js':'text/javascript','.mjs':'text/javascript','.html':'text/html','.json':'application/json','.css':'text/css','.png':'image/png','.svg':'image/svg+xml','.webp':'image/webp','.jpg':'image/jpeg'};
let server,base=process.env.GO5_BASE;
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
const KEY='bonggoggles.go.local.v2';
const results=[];
const remainingOnly=process.env.GO5_REMAINING_ONLY==='1';
// Re-resolve across document replacement; preserve the exact move assertion.
const waitMove=async(page,n)=>page.locator('[data-go-move]').filter({hasText:new RegExp('^'+n+'$')}).waitFor({state:'visible',timeout:15000});
const read=page=>page.evaluate(key=>JSON.parse(localStorage.getItem(key)),KEY);
async function open(){const page=await browser.newPage();const errors=[];page.on('pageerror',e=>errors.push(String(e)));page.on('dialog',d=>d.accept());await page.context().route(/^https?:\/\//,r=>new URL(r.request().url()).origin===new URL(base).origin?r.continue():r.abort('blockedbyclient'));await page.goto(new URL('/games/go',base).href);await page.locator('[data-go-landing]').waitFor();await page.getByRole('link',{name:'New game / resume local match'}).click();await page.locator('[data-go-start]').waitFor();assert.equal(await page.locator('.go-chat input').isDisabled(),true);return {page,errors}}
async function config(page,{level='easy',human='1',handicap='0',time='0',best='1'}={}){for(const [k,v] of Object.entries({level,human,handicap,time,best}))await page.locator('[data-go-'+k+']').selectOption(v);await page.locator('[data-go-start]').click();await page.locator('[data-go-series]').filter({hasText:'Game 1 of'}).waitFor({state:'visible',timeout:15000}); }
async function finishResign(page){await page.locator('[data-go-action="resign"]').click();await page.locator('[data-go-rematch]').waitFor();assert.match(await page.locator('[data-go-turn]').textContent(),/wins · resign/);}
try{
 if(!remainingOnly){
 for(const [level,human,handicap] of [['easy','1','0'],['medium','2','2'],['hard','1','0']]){
  const {page,errors}=await open();await config(page,{level,human,handicap});await page.locator('[data-go-point][data-legal="true"]').first().waitFor();const before=Number(await page.locator('[data-go-move]').textContent());await page.locator('[data-go-point][data-legal="true"]').first().click();await waitMove(page,before+2);
  const saved=await read(page);assert.equal(saved.current.history.length,before+2);await page.reload();await waitMove(page,before+2);assert.equal((await read(page)).current.history.length,before+2);await finishResign(page);assert.equal((await read(page)).current.results[0].reason,'resign');assert.deepEqual(errors,[]);results.push({scenario:'human-colour-difficulty-resume',level,human,handicap});await page.close();
 }
 for(const best of ['1','3','5']){const {page,errors}=await open();await config(page,{best});for(let i=0;i<Math.floor(Number(best)/2)+1;i++){await finishResign(page);if(i<Math.floor(Number(best)/2)){await page.locator('[data-go-next]').click();await waitMove(page,0);await page.locator('[data-go-point][data-legal="true"]').first().waitFor()}}assert.match(await page.locator('[data-go-series]').textContent(),/Match: Computer/);assert.equal(await page.locator('[data-go-next]').isVisible(),false);await page.locator('[data-go-history]').click();assert.match(await page.locator('[data-go-dialog-title]').textContent(),/not authenticated online history/);await page.locator('[data-go-close]').click();await page.locator('[data-go-rematch]').click();await page.locator('[data-go-point][data-legal="true"]').first().waitFor();const s=await read(page);assert.equal(s.current.results.length,0);assert.equal(s.past[0].results.length,Math.floor(Number(best)/2)+1);assert.deepEqual(errors,[]);results.push({scenario:'best-of-rematch',best});await page.close()}
 // Restore an actual canonical journal with consecutive passes and verify
 // bilateral score confirmation on the real published UI.
 {const {page,errors}=await open();await config(page,{human:'1'});await page.evaluate(key=>{const s=JSON.parse(localStorage.getItem(key));s.current.history=[{type:'pass',actor:1},{type:'pass',actor:2}];localStorage.setItem(key,JSON.stringify(s))},KEY);await page.reload();await page.locator('[data-go-phase="accept"]').waitFor();await waitMove(page,3);await page.locator('[data-go-phase="accept"]').click();await page.locator('[data-go-rematch]').waitFor();assert.equal((await read(page)).current.results[0].reason,'score');assert.deepEqual(errors,[]);results.push({scenario:'bilateral-scoring'});await page.close()}
 {const {page,errors}=await open();await config(page,{time:'60000'});await page.evaluate(key=>{const s=JSON.parse(localStorage.getItem(key));s.current.anchor=Date.now()-61000;localStorage.setItem(key,JSON.stringify(s))},KEY);await page.reload();await page.locator('[data-go-rematch]').waitFor();assert.match(await page.locator('[data-go-turn]').textContent(),/White wins · timeout/);assert.equal((await read(page)).current.results[0].reason,'timeout');assert.deepEqual(errors,[]);results.push({scenario:'clock-expiry-refresh'});await page.close()}
 }
 // Observe a real worker request in flight, interrupt its delivery by
 // reloading synchronously after postMessage, then verify one reply only.
 {const {page,errors}=await open();await page.addInitScript(()=>{const send=Worker.prototype.postMessage;Worker.prototype.postMessage=function(data,...args){const result=send.call(this,data,...args);if(data?.type==='computer'&&sessionStorage.getItem('go5-interrupt')==='armed'){sessionStorage.setItem('go5-interrupt','fired');location.reload()}return result}});
 await page.reload();await config(page,{level:'hard'});await page.evaluate(()=>sessionStorage.setItem('go5-interrupt','armed'));await Promise.all([page.waitForEvent('framenavigated',{predicate:frame=>frame===page.mainFrame(),timeout:15000}),page.locator('[data-go-point][data-legal="true"]').first().click()]);await waitMove(page,2);assert.equal(await page.evaluate(()=>sessionStorage.getItem('go5-interrupt')),'fired');const s=await read(page);assert.equal(s.current.history.length,2);assert.deepEqual(errors,[]);results.push({scenario:'refresh-during-worker-request'});await page.close()}
 {const {page,errors}=await open();await config(page,{human:'random',handicap:'4'});const s=await read(page);assert.ok([1,2].includes(s.current.config.human));assert.equal(await page.locator('[data-go-point][data-stone="Black"]').count(),4);assert.deepEqual(errors,[]);results.push({scenario:'random-colour-handicap'});await page.close()}
 for(const result of results)console.log(JSON.stringify(result));assert.equal(results.length,remainingOnly?2:10);
}finally{await browser.close();if(server)await new Promise(ok=>server.close(ok))}
