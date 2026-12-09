import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chromium} from 'playwright';
const root=resolve(import.meta.dirname,'..');
const types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.json':'application/json','.png':'image/png','.svg':'image/svg+xml','.webp':'image/webp'};
const server=createServer(async(req,res)=>{try{
 let p=new URL(req.url,'http://localhost').pathname;
 if(p==='/runtime-config.json'){
  const cfg=JSON.parse(await readFile(resolve(root,'runtime-config.example.json'),'utf8'));
  cfg.environment='staging';cfg.appOrigin='http://127.0.0.1:'+server.address().port;
  res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(cfg));return;
 }
 if(p==='/'||p.startsWith('/games'))p='/index.html';
 const file=resolve(root,'.'+p);
 if(!file.startsWith(root+sep)){res.writeHead(403);res.end();return;}
 res.writeHead(200,{'Content-Type':types[extname(file)]??'application/octet-stream'});res.end(await readFile(file));
 }catch{if(!res.headersSent)res.writeHead(404);res.end();}
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
let browser;
try{
 browser=await chromium.launch({headless:true});
 const origin='http://127.0.0.1:'+server.address().port;
 for(const width of [1366,768,390]){
  const ctx=await browser.newContext({viewport:{width,height:900}});
  await ctx.route(/^https:\/\//,r=>r.abort());
  const page=await ctx.newPage(),errors=[];
  page.on('pageerror',e=>errors.push(e.message));
  await page.goto(origin+'/games/backgammon');
  await page.locator('[data-game-id="backgammon"]').waitFor();
  for(const screen of ['rules','play','setup','table','results','history','rematch','intro']){
   const target='/games/backgammon'+(screen==='intro'?'':'/'+screen);
   await page.locator('.games-screen__nav a[href="'+target+'"]').click();
   await page.locator('[data-game-screen="'+screen+'"]').waitFor();
   assert.equal(new URL(page.url()).pathname,target);
   assert.equal(await page.locator('.games-screen__nav a[aria-current="page"]').count(),1);
   assert.equal(await page.locator('[data-game-action]').count(),0);
   assert.match(await page.locator('.games-game-page__notice').innerText(),/not yet released/);
  }
  await page.reload();
  await page.locator('[data-game-screen="intro"]').waitFor();
  await page.screenshot({path:'backgammon-frontend-'+width+'.png',fullPage:true});
  assert.deepEqual(errors,[]);
  await ctx.close();
 }
}finally{await browser?.close();await new Promise(r=>server.close(r));}
