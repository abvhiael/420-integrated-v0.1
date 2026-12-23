import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,stat,mkdir} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {GF_NAMES,GF_PREFIX,GF_SUITS,GF_RANKS,goFishCard,goFishAsset} from '../core/go-fish-art.js';
const dist=resolve(import.meta.dirname,'../dist'),evidence=resolve(import.meta.dirname,'../qualification/gf2');
await mkdir(evidence,{recursive:true});
const types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.png':'image/png','.json':'application/json','.svg':'image/svg+xml','.webp':'image/webp'};
const server=createServer(async(req,res)=>{try{const u=new URL(req.url,'http://localhost');let file=resolve(dist,'.'+decodeURIComponent(u.pathname));if(!file.startsWith(dist+sep)&&file!==dist)throw Error('invalid path');if(!extname(file))file=resolve(dist,'index.html');const data=await readFile(file);res.writeHead(200,{'Content-Type':types[extname(file)]||'application/octet-stream','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: https:; connect-src 'self' https:; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'"});res.end(data);}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser;
try{
 browser=await chromium.launch({headless:true});
 assert.equal(GF_NAMES.length,91);assert.equal(new Set(GF_NAMES).size,91);assert.throws(()=>goFishAsset('../secret'));assert.throws(()=>goFishCard('invalid','ace'));
 for(const suit of GF_SUITS)for(const rank of GF_RANKS)assert.ok(GF_NAMES.includes(goFishCard(suit,rank).split('/').pop()));
 const reports=[];
 for(const [name,width,height] of [['desktop',1440,900],['desktop-small',1280,720],['tablet',768,1024],['mobile',390,844],['mobile-small',320,640]]){
 const page=await browser.newPage({viewport:{width,height}});const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.route('**/*',route=>route.request().url().startsWith(origin+'/')?route.continue():route.abort());
 for(const [route,selector] of [['/games','.gf-catalogue-logo[src="/assets/games/go-fish/go-fish-logo.png"]'],['/games/go-fish','.gf-catalogue-logo'],['/games/go-fish/play','.gf-catalogue-logo']]){
 await page.goto(origin+route);const logo=page.locator(selector);await logo.waitFor();const m=await logo.evaluate(async i=>{await i.decode();const b=i.getBoundingClientRect();return {w:b.width,h:b.height,nw:i.naturalWidth,nh:i.naturalHeight,right:b.right,left:b.left};});assert.ok(m.w>0&&m.h>0&&Math.abs(m.w/m.h-m.nw/m.nh)<0.05&&m.left>=-1&&m.right<=width+1,route+' logo geometry');await page.screenshot({path:resolve(evidence,name+'-logo-'+route.split('/').filter(Boolean).join('-')+'.png'),fullPage:true});}
 await page.goto(origin+'/games/go-fish/table');await page.locator('[data-gf-preview]').waitFor();await page.locator('.gf-shell').waitFor();
 for(const count of [2,3,4]){
 await page.getByLabel('Preview player count').selectOption(String(count));await page.locator('.gf-seat').first().waitFor();assert.equal(await page.locator('.gf-seat').count(),count);
 await page.locator('.gf-shell img').evaluateAll(imgs=>Promise.all(imgs.map(i=>i.decode())));
 const logo=await page.locator('.gf-table-logo').evaluate(i=>{const b=i.getBoundingClientRect();return {w:b.width,h:b.height,nw:i.naturalWidth,nh:i.naturalHeight};});assert.ok(logo.w>0&&logo.h>0&&Math.abs(logo.w/logo.h-logo.nw/logo.nh)<0.05,'tabletop logo aspect ratio');
 const metrics=await page.evaluate(()=>{const box=e=>{const b=e.getBoundingClientRect();return {x:b.x,y:b.y,w:b.width,h:b.height,right:b.right,bottom:b.bottom}};const els=[...document.querySelectorAll('.gf-seat,.gf-pond,.gf-chat')];return {pageW:document.documentElement.scrollWidth,pageH:document.documentElement.scrollHeight,boxes:els.map(box),broken:[...document.querySelectorAll('.gf-shell img')].filter(i=>!i.complete||!i.naturalWidth).length,controls:[...document.querySelectorAll('.gf-shell button')].map(e=>{const b=box(e),parent=box(e.closest('.gf-seat,.gf-pond,.gf-controls,.gf-chat'));return {b,parent}}),chat:box(document.querySelector('.gf-chat')),play:box(document.querySelector('.gf-play')),fallbacks:document.querySelectorAll('.gf-fallback').length};});
 assert.equal(metrics.broken,0);assert.equal(metrics.fallbacks,0);assert.ok(metrics.pageW<=width+1,name+' horizontal overflow');if(width>=1000){assert.ok(metrics.pageH<=height+1,name+' desktop vertical overflow '+metrics.pageH);assert.ok(metrics.chat.x>=metrics.play.right,name+' chat placement');}
 for(let i=0;i<metrics.boxes.length;i++)for(let j=i+1;j<metrics.boxes.length;j++){const a=metrics.boxes[i],b=metrics.boxes[j];assert.ok(a.right<=b.x+1||b.right<=a.x+1||a.bottom<=b.y+1||b.bottom<=a.y+1,name+' overlapping regions '+i+'/'+j);}
 for(const {b,parent} of metrics.controls)assert.ok(b.x>=parent.x-1&&b.right<=parent.right+1&&b.y>=parent.y-1&&b.bottom<=parent.bottom+1,name+' control overflow');
 assert.equal(await page.locator('.gf-south .gf-card').count(),count===2?7:5);assert.equal(await page.locator('.gf-seat:not(.gf-south) .gf-card-button').count(),0);assert.ok(await page.getByRole('heading',{name:'The Pond'}).isVisible());
 await page.screenshot({path:resolve(evidence,name+'-'+count+'.png'),fullPage:true});reports.push({name,width,height,count,metrics});
 }
 assert.deepEqual(errors,[]);await page.close();
 }
 const page=await browser.newPage();await page.route('**/*',route=>route.request().url().startsWith(origin+'/')?route.continue():route.abort());await page.goto(origin+'/games/go-fish/table');await page.locator('.gf-shell').waitFor();
 const loaded=await page.evaluate(async names=>Promise.all(names.map(async name=>{const i=new Image();i.src='/assets/games/go-fish/'+name;await i.decode();return {name,width:i.naturalWidth,height:i.naturalHeight};})),GF_NAMES);assert.equal(loaded.length,91);
 await page.route('**/avatar-blaze.png',r=>r.abort());await page.getByLabel('Preview player count').selectOption('2');await page.locator('.gf-fallback').first().waitFor();await page.close();
 const {writeFile}=await import('node:fs/promises');await writeFile(resolve(evidence,'report.json'),JSON.stringify({reports,loaded,fallback:true},null,2));console.log('GF-2 browser qualification: 15 layout cases, 91 assets, failure fallback passed');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
