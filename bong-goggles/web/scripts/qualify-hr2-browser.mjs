import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const dist=resolve(import.meta.dirname,'../dist'),out=resolve(import.meta.dirname,'../qualification/hr2');
await mkdir(out,{recursive:true});
const server=createServer(async(req,res)=>{try{let p=resolve(dist,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname));if(!p.startsWith(dist+sep))throw Error();if(!extname(p))p=resolve(dist,'index.html');const type={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'}[extname(p)]||'application/octet-stream';res.writeHead(200,{'Content-Type':type});res.end(await readFile(p));}catch{res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;let browser;
try{browser=await chromium.launch();const reports=[];
for(const [width,height] of [[1440,900],[1280,720],[768,1024],[390,844],[320,640]]){
 const page=await browser.newPage({viewport:{width,height}});const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());
 await page.goto(origin+'/games/hearts/table');await page.locator('[data-hr-preview]').waitFor();
 await page.locator('.hr-preview img').evaluateAll(imgs=>Promise.all(imgs.map(i=>i.decode())));
 assert.equal(await page.locator('.hr-seat').count(),4);assert.equal(await page.locator('.hr-hand .hr-card').count(),12);assert.equal(await page.locator('.hr-trick .hr-card').count(),4);
 const m=await page.evaluate(()=>({width:document.documentElement.scrollWidth,broken:[...document.querySelectorAll('.hr-preview img')].filter(i=>!i.naturalWidth).length,wallpaper:getComputedStyle(document.querySelector('.hr-table')).backgroundImage,chat:!!document.querySelector('[aria-label="Room chat"]'),controls:document.querySelectorAll('.hr-preview button').length}));
 assert.ok(m.width<=width+1);assert.equal(m.broken,0);assert.ok(m.wallpaper.includes('hearts-wallpaper.png'));assert.ok(m.chat);assert.equal(m.controls,0);assert.deepEqual(errors,[]);
 await page.screenshot({path:resolve(out,width+'x'+height+'.png'),fullPage:true});reports.push({width,height,...m});await page.close();
}
await writeFile(resolve(out,'report.json'),JSON.stringify(reports,null,2));console.log('HR-2 five responsive route cases passed');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
