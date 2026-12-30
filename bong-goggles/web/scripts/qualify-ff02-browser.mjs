import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,stat,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chromium,firefox,webkit} from 'playwright';
import {FF_ART,FF_RUNTIME_ASSETS} from '../core/forty-fives-art.js';
const dist=resolve(import.meta.dirname,'../dist');
const evidence=resolve(process.env.FF02_EVIDENCE||'ff02-browser-evidence');
const engine=process.env.FF02_ENGINE||'chromium';
const types={'.html':'text/html; charset=utf-8','.js':'text/javascript; charset=utf-8','.css':'text/css; charset=utf-8','.png':'image/png','.json':'application/json'};
await mkdir(evidence,{recursive:true});
const server=createServer(async(req,res)=>{try{const url=new URL(req.url,'http://127.0.0.1');if(url.pathname==='/favicon.ico'){res.writeHead(204);res.end();return}let p=resolve(dist,'.'+decodeURIComponent(url.pathname));if(p!==dist&&!p.startsWith(dist+sep))throw Error('outside dist');if((await stat(p)).isDirectory())p=resolve(p,'index.html');const b=await readFile(p);res.writeHead(200,{'content-type':types[extname(p)]||'application/octet-stream','cache-control':'no-store'});res.end(b)}catch{res.writeHead(404);res.end('not found')}});
await new Promise((r,j)=>{server.once('error',j);server.listen(0,'127.0.0.1',r)});
const origin='http://127.0.0.1:'+server.address().port;
const report={engine,views:[],runtime:FF_RUNTIME_ASSETS.length,corrective:FF_ART.correctedUi.length};
let browser;
try{
 const launcher={chromium,firefox,webkit}[engine];assert.ok(launcher,'unknown browser');
 browser=await launcher.launch({headless:true});
 const viewports=engine==='chromium'?[{width:1280,height:900},{width:768,height:900},{width:390,height:844}]:[{width:1280,height:900}];
 for(const viewport of viewports){
  const page=await browser.newPage({viewport});const errors=[];page.on('pageerror',e=>errors.push(String(e)));page.on('requestfailed',r=>errors.push(r.url()+': '+r.failure()?.errorText));page.on('response',r=>{if(r.url().startsWith(origin)&&r.status()>=400)errors.push(r.status()+' '+r.url())});
  await page.goto(origin+'/games/45s/artwork/',{waitUntil:'networkidle'});
  assert.equal(await page.locator('#deck img').count(),52);
  assert.equal(await page.locator('#corrective-ui img').count(),88);
  assert.equal(await page.locator('#button-samples button').count(),5);
  assert.ok((await page.locator('main').innerText()).includes('Gameplay remains locked'));
  const decoded=await page.locator('main img').evaluateAll(async images=>{await Promise.all(images.map(i=>i.decode()));return images.map(i=>({src:i.getAttribute('src'),width:i.naturalWidth,height:i.naturalHeight}))});
  assert.equal(decoded.length,145);assert.ok(decoded.every(i=>i.width>0&&i.height>0));
  const selection={backs:0,tables:0,avatars:0,frames:0};
  for(const b of FF_ART.backs){await page.locator('#back-choice').selectOption(b.id);assert.ok((await page.locator('#back').getAttribute('src')).endsWith(b.path));await page.locator('#back').evaluate(i=>i.decode());selection.backs++}
  const tableColors=new Set();for(const t of FF_ART.tables){await page.locator('#table-choice').selectOption(t.id);assert.equal(await page.locator('#stage').getAttribute('data-table'),t.id);const style=await page.locator('.ff-felt').evaluate(e=>({color:getComputedStyle(e).backgroundColor,mask:getComputedStyle(e).maskImage}));assert.ok(style.mask.includes('felt-mask.png'));tableColors.add(style.color);selection.tables++}assert.equal(tableColors.size,4);
  for(const [i,p] of FF_ART.avatars.entries()){await page.locator('#avatar-choice').selectOption(String(i));assert.ok((await page.locator('#avatar').getAttribute('src')).endsWith(p));await page.locator('#avatar').evaluate(x=>x.decode());selection.avatars++}
  for(const [i,p] of FF_ART.frames.entries()){await page.locator('#frame-choice').selectOption(String(i));assert.ok((await page.locator('#frame').getAttribute('src')).endsWith(p));await page.locator('#frame').evaluate(x=>x.decode());selection.frames++}
  const states=[];const disable=page.locator('#disable-buttons');
  const bg=async b=>b.evaluate(e=>getComputedStyle(e).backgroundImage);
  for(const [family,images] of Object.entries(FF_ART.buttonStates)){
   const b=page.locator('[data-family="'+family+'"]');
   await page.mouse.move(1,1);await b.evaluate(e=>e.blur());
   assert.ok((await bg(b)).includes(images.normal),family+' normal');
   await b.hover();assert.ok((await bg(b)).includes(images.hover),family+' hover');
   await page.mouse.down();assert.ok((await bg(b)).includes(images.pressed),family+' pressed');await page.mouse.up();
   await page.mouse.move(1,1);await disable.focus();for(let n=0;n<5;n++){await page.keyboard.press('Tab');if(await b.evaluate(e=>document.activeElement===e))break}
   assert.ok(await b.evaluate(e=>e.matches(':focus-visible')),family+' keyboard focus');
   assert.ok((await bg(b)).includes(images.focus),family+' focus');
   await disable.check();assert.ok(await b.isDisabled());assert.ok((await bg(b)).includes(images.disabled),family+' disabled');await disable.uncheck();
   states.push(family);
  }
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),true,'horizontal overflow');
  assert.deepEqual(errors,[]);
  await page.locator('#stage').screenshot({path:resolve(evidence,engine+'-'+viewport.width+'-stage.png')});
  await page.locator('#button-samples').screenshot({path:resolve(evidence,engine+'-'+viewport.width+'-buttons.png')});
  report.views.push({viewport,decodedImages:decoded.length,selection,states,errors});
  await page.close();
 }
 await writeFile(resolve(evidence,engine+'.json'),JSON.stringify(report,null,2)+'\n');
 console.log('FF02 BROWSER PASS '+engine+' '+JSON.stringify(report));
}finally{if(browser)await browser.close();await new Promise(r=>server.close(r))}
