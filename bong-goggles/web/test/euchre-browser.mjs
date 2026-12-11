import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
const root=resolve('bong-goggles/web/dist'),out=resolve('qualification/eu-5');
await mkdir(out,{recursive:true});
const types={'.js':'text/javascript','.css':'text/css','.json':'application/json','.png':'image/png','.webp':'image/webp','.html':'text/html','.svg':'image/svg+xml'};
const server=createServer(async(req,res)=>{try{const url=new URL(req.url,'http://localhost'),p=resolve(root,'.'+url.pathname),path=url.pathname.startsWith('/games/')?resolve(root,'index.html'):p;if(!path.startsWith(root+'/'))throw Error();const data=await readFile(path);res.writeHead(200,{'Content-Type':types[extname(path)]||'application/octet-stream','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'"});res.end(data);}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const url='http://127.0.0.1:'+server.address().port+'/games/euchre/play';
const browser=await chromium.launch({headless:true});
try{for(const [label,width,height,touch] of [['desktop',1280,720,false],['large',1920,1080,false],['tablet',768,1024,true],['mobile',390,844,true]]){
 const context=await browser.newContext({viewport:{width,height},hasTouch:touch,isMobile:touch,deviceScaleFactor:1});
 const page=await context.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto(url);await page.getByRole('button',{name:'Start local match'}).click({timeout:30000});
 const game=page.locator('.eu-game');await game.waitFor();await page.screenshot({path:out+'/'+label+'.png',fullPage:true});
 const dims=await page.evaluate(()=>({w:document.documentElement.scrollWidth,h:document.documentElement.scrollHeight,iw:innerWidth,ih:innerHeight,table:document.querySelector('.eu-table').getBoundingClientRect().bottom,avatar:document.querySelector('.eu-avatar').getBoundingClientRect().width}));assert.ok(dims.w<=dims.iw+1,JSON.stringify(dims));if(!touch){assert.ok(dims.h<=dims.ih+1,JSON.stringify(dims));assert.ok(dims.table<=dims.ih+1);assert.ok(dims.avatar>=40&&dims.avatar<=48);}
 const handle=await game.elementHandle();const initial=page.url();let actions=0;
 while(actions<(label==='desktop'?500:3)){
  if(await game.getAttribute('data-phase')==='finished')break;
  const control=game.locator('button[data-eu-action]:enabled').first();await control.waitFor({timeout:60000});if(await control.getAttribute('data-eu-action')==='rematch')break;
  const rev=await game.getAttribute('data-revision');if(touch)await control.tap();else await control.click();
  await page.waitForFunction(r=>document.querySelector('.eu-game')?.dataset.revision!==r,rev,{timeout:10000});actions++;assert.equal(page.url(),initial);assert.ok(await handle.evaluate(e=>e.isConnected));
 }
 assert.ok(actions>0);if(label==='desktop'){assert.equal(await game.getAttribute('data-phase'),'finished');await page.screenshot({path:out+'/completed-match.png'});await game.getByRole('button',{name:'Rematch'}).click();assert.notEqual(await game.getAttribute('data-phase'),'finished');}
 assert.deepEqual(errors,[]);console.log(label+' PASS '+actions+' actions '+JSON.stringify(dims));await context.close();
}}finally{await browser.close();await new Promise(r=>server.close(r));}
