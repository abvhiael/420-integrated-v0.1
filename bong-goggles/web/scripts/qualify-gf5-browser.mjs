import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,stat,mkdir} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {GF_NAMES,GF_PREFIX,GF_SUITS,GF_RANKS,goFishCard,goFishAsset} from '../core/go-fish-art.js';
const dist=resolve(import.meta.dirname,'../dist'),evidence=resolve(import.meta.dirname,'../qualification/gf5');
await mkdir(evidence,{recursive:true});
const types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json','.svg':'image/svg+xml','.webp':'image/webp'};
const server=createServer(async(req,res)=>{try{const u=new URL(req.url,'http://localhost');let file=resolve(dist,'.'+decodeURIComponent(u.pathname));if(!file.startsWith(dist+sep)&&file!==dist)throw Error('invalid path');if(!extname(file))file=resolve(dist,'index.html');const data=await readFile(file);res.writeHead(200,{'Content-Type':types[extname(file)]||'application/octet-stream','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: https:; connect-src 'self' https:; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'"});res.end(data);}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser;const reports=[];
try{
 browser=await chromium.launch({headless:true});
 for(const [name,width,height,level,count] of [['desktop',1440,900,'easy',2],['desktop-small',1280,720,'medium',3],['tablet',768,1024,'hard',4],['mobile',390,844,'medium',2],['mobile-small',320,640,'hard',3]]){
 const page=await browser.newPage({viewport:{width,height},reducedMotion:name==='mobile-small'?'reduce':'no-preference'});
 const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());
 await page.goto(origin+'/games/go-fish/play');await page.getByRole('heading',{name:'Start Go Fish'}).waitFor();await page.getByLabel('Players',{exact:true}).selectOption(String(count));
 for(let i=2;i<=count;i++)await page.getByLabel('Seat '+i,{exact:true}).selectOption(level);
 await page.getByRole('button',{name:'Start local match'}).click();await page.locator('.gf-shell').waitFor();
 const initial=await page.evaluate(()=>performance.timeOrigin);let moves=0;const start=Date.now();
 assert.equal(await page.locator('.gf-seat').count(),count);assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
 await page.screenshot({path:resolve(evidence,name+'.png'),fullPage:true});
 while(await page.locator('[data-phase=active]').count()){
  assert.ok(Date.now()-start<480000,'match exceeded time budget '+name);
  const frame=page.locator('.gf-local-frame'),rev=await frame.getAttribute('data-revision');
  if(await frame.getAttribute('data-turn')==='0'){
   const cards=page.locator('.gf-card-button:not(:disabled)'),targets=page.locator('.gf-seat:not(.gf-south) .gf-button:not(:disabled)');
   await cards.first().waitFor();await cards.nth(moves%await cards.count()).click();
   await targets.nth(moves%await targets.count()).click();await page.getByRole('button',{name:'Ask for rank',exact:true}).click();moves++;
  }
  await page.waitForFunction(old=>document.querySelector('.gf-local-frame')?.dataset.revision!==old,rev,{timeout:15000});
  assert.equal(await page.evaluate(()=>performance.timeOrigin),initial);
  assert.equal(new URL(page.url()).pathname,'/games/go-fish/play');
 }
 assert.equal(await page.locator('[data-phase=complete]').count(),1);assert.ok(await page.getByText('Final standings').isVisible());assert.deepEqual(errors,[]);
 const terminal=await page.locator('.gf-local-frame').getAttribute('data-revision');await page.reload();await page.locator('[data-phase=complete]').waitFor();assert.equal(await page.locator('.gf-local-frame').getAttribute('data-revision'),terminal);
 await page.getByRole('button',{name:'Rematch',exact:true}).click();await page.locator('[data-phase=active]').waitFor();await page.getByRole('button',{name:'Return to lobby'}).click();await page.getByRole('button',{name:'Resume saved match'}).click();await page.locator('[data-phase=active]').waitFor();
 reports.push({name,width,height,level,count,moves,terminal});await page.close();
 }
 const page=await browser.newPage();await page.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());await page.goto(origin+'/games/go-fish/play');await page.getByLabel('Seat 2',{exact:true}).selectOption('human');await page.getByRole('button',{name:'Start local match'}).click();await page.getByRole('heading',{name:'Private handoff'}).waitFor();assert.equal(await page.locator('.gf-card-button').count(),0);await page.getByRole('button',{name:'Reveal hand'}).click();assert.ok(await page.locator('.gf-card-button').count()>0);await page.reload();await page.getByRole('heading',{name:'Private handoff'}).waitFor();assert.equal(await page.locator('.gf-card-button').count(),0);await page.close();
 console.log(JSON.stringify(reports));await import('node:fs/promises').then(fs=>fs.writeFile(resolve(evidence,'report.json'),JSON.stringify(reports,null,2)));
}finally{await browser?.close();await new Promise(r=>server.close(r))}
