import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const dist=resolve(import.meta.dirname,'../dist'),out=resolve(import.meta.dirname,'../qualification/hr5');
await mkdir(out,{recursive:true});
const server=createServer(async(req,res)=>{try{let p=resolve(dist,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname));if(!p.startsWith(dist+sep))throw Error();if(!extname(p))p=resolve(dist,'index.html');const data=await readFile(p);res.writeHead(200,{'Content-Type':{'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'}[extname(p)]||'application/octet-stream'});res.end(data)}catch{res.writeHead(404);res.end()}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;let browser;
try{browser=await chromium.launch();const report=[];
const page=await browser.newPage({viewport:{width:1440,height:900}});const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());
await page.goto(origin+'/games/hearts/play');await page.getByRole('button',{name:'Start local match'}).waitFor();await page.getByLabel('Target score').selectOption('50');await page.getByLabel('Seat 2').selectOption('easy');await page.getByLabel('Seat 4').selectOption('hard');await page.getByRole('button',{name:'Start local match'}).click();
const frame=page.locator('.hr-local-game');await frame.waitFor();assert.equal(await page.locator('.hr-hand [data-card]').count(),13);assert.equal(await page.locator('.hr-seat:not(.hr-local) img').count(),3);
for(let i=0;i<3;i++)await page.locator('.hr-hand [data-card]').nth(i).click();const t=Date.now();await page.getByRole('button',{name:'Pass selected cards'}).click();await page.waitForFunction(()=>Number(document.querySelector('.hr-local-game')?.dataset.revision)>=2);const elapsed=Date.now()-t;assert.ok(elapsed>=1400,'computer pacing '+elapsed);
await page.reload();await frame.waitFor();assert.ok(Number(await frame.getAttribute('data-revision'))>=2);
await page.screenshot({path:resolve(out,'desktop.png'),fullPage:true});
await page.setViewportSize({width:390,height:844});assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=391));await page.screenshot({path:resolve(out,'mobile.png'),fullPage:true});
await page.getByRole('button',{name:'Return to lobby'}).click();await page.getByRole('button',{name:'Start local match'}).waitFor();await page.getByRole('button',{name:'Resume saved match'}).click();await frame.waitFor();
await page.goto(origin+'/games/hearts/play?session=invalid');await page.getByText('Online Hearts is not available.').waitFor();assert.equal(await page.locator('.hr-hand').count(),0);
assert.deepEqual(errors,[]);report.push({mode:'computer',elapsed,recovery:true,desktop:true,mobile:true});
const hot=await browser.newPage();await hot.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());await hot.goto(origin+'/games/hearts/play');for(const n of [2,3,4])await hot.getByLabel('Seat '+n).selectOption('human');await hot.getByRole('button',{name:'Start local match'}).click();
for(let i=0;i<4;i++){await hot.getByRole('heading',{name:'Private handoff'}).waitFor();assert.equal(await hot.locator('[data-card]').count(),0);await hot.getByRole('button',{name:'Reveal hand'}).click();for(let j=0;j<3;j++)await hot.locator('.hr-hand [data-card]').nth(j).click();await hot.getByRole('button',{name:'Pass selected cards'}).click()}
await hot.waitForFunction(()=>document.querySelector('.hr-local-game')?.dataset.phase==='play');
for(let move=0;move<52;move++){const reveal=hot.getByRole('button',{name:'Reveal hand'});if(await reveal.count())await reveal.click();await hot.locator('.hr-hand button:not([disabled])').first().click()}
await hot.getByRole('heading',{name:'Round complete'}).waitFor();await hot.getByRole('button',{name:'Next round'}).click();await hot.getByRole('heading',{name:'Private handoff'}).waitFor();report.push({mode:'pass-and-play',round:true,privacy:true,nextRound:true});
await writeFile(resolve(out,'report.json'),JSON.stringify(report,null,2));console.log('HR-5 wallet-free browser scenarios passed');
}finally{await browser?.close();await new Promise(r=>server.close(r))}
