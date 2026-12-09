import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
import {runtimeNames,tileNames,prefix} from '../scripts/dominoes-art-publish.mjs';
const root=resolve(import.meta.dirname,'..','dist');
const evidence=resolve(root,'../../../qualification');
await mkdir(evidence,{recursive:true});
const src=n=>'/'+prefix+n;
const img=(n,cls='')=>'<img class="'+cls+'" src="'+src(n)+'" alt="'+n+'">';
const html='<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><style>*{box-sizing:border-box}body{margin:0;background:#102016;color:#edcf86;font:14px system-ui}main{background:center/cover url('+src('bonggoggles-dominoes-wallpaper.png')+');min-height:100vh;padding:12px;display:grid;gap:12px;justify-items:center} .logo{width:min(300px,75vw);height:90px;object-fit:contain}.board{display:flex;flex-wrap:wrap;justify-content:center;gap:4px;width:100%;max-width:820px;background:#102016bb;padding:12px;border:1px solid #c9a35d;border-radius:12px}.tile{width:clamp(25px,5vw,50px);height:auto;object-fit:contain}.avatars img{width:44px;height:44px;border-radius:50%}.buttons img{width:min(110px,25vw);height:40px;object-fit:contain}.rack{width:min(500px,90vw)}section{display:flex;flex-wrap:wrap;justify-content:center;gap:8px}aside{display:grid;grid-template-columns:repeat(auto-fit,minmax(100px,1fr));gap:8px;padding:12px}figure{margin:0;background:#172c20;padding:5px;text-align:center;overflow-wrap:anywhere}figure img{width:100%;height:80px;object-fit:contain}h2{text-align:center}</style><main>'+img('dominoes-logo-primary.png','logo')+'<section class="avatars">'+runtimeNames.filter(n=>n.includes('-avatar-')).slice(0,4).map(n=>img(n)).join('')+'</section><div class="board">'+tileNames.map(n=>img(n,'tile')).join('')+'</div>'+img('dominoes-tile-rack.png','rack')+'<section class="buttons">'+['play','draw','pass'].map(n=>img('dominoes-button-'+n+'.png')).join('')+'</section></main><h2>Published artwork inventory</h2><aside>'+runtimeNames.map(n=>'<figure>'+img(n)+'<figcaption>'+n+'</figcaption></figure>').join('')+'</aside>';
const server=createServer(async(req,res)=>{
 try{
 if(req.url==='/'){res.setHeader('Content-Type','text/html');res.end(html);return;}
 const name=req.url.slice(1);
 if(!runtimeNames.some(n=>prefix+n===name)){res.writeHead(404).end();return;}
 res.setHeader('Content-Type','image/png');res.end(await readFile(resolve(root,name)));
 }catch{res.writeHead(500).end();}
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
let browser;
try{
 browser=await chromium.launch({headless:true});
 for(const [width,height] of [[1366,768],[768,1024],[390,844]]){
  const page=await browser.newPage({viewport:{width,height}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));page.on('response',r=>{if(r.status()>=400)errors.push(r.url()+': '+r.status());});
  await page.goto('http://127.0.0.1:'+server.address().port,{waitUntil:'networkidle'});
  const result=await page.evaluate(async()=>{
   const images=[...document.images];await Promise.all(images.map(i=>i.decode()));
   return {count:images.length,unique:new Set(images.map(i=>i.src)).size,broken:images.filter(i=>!i.complete||i.naturalWidth===0).length,overflow:document.documentElement.scrollWidth>innerWidth,tiles:document.querySelectorAll('.board img').length};
  });
  assert.equal(result.unique,79);assert.equal(result.broken,0);assert.equal(result.tiles,28);assert.equal(result.overflow,false);assert.deepEqual(errors,[]);
  await page.screenshot({path:resolve(evidence,'dominoes-art-'+width+'.png'),fullPage:true});
  console.log('DM-2 Chromium artwork',width,JSON.stringify(result));await page.close();
 }
}finally{await browser?.close();await new Promise(r=>server.close(r));}
