import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chromium} from 'playwright';
import {paths} from '../scripts/checkers-art.mjs';
const root=resolve(import.meta.dirname,'..','dist');
const types={'.html':'text/html','.css':'text/css','.js':'text/javascript','.json':'application/json','.webp':'image/webp','.png':'image/png','.svg':'image/svg+xml'};
const server=createServer(async(req,res)=>{
 try{
  const p=new URL(req.url,'http://localhost').pathname;
  if(p==='/ck-test'){res.writeHead(200,{'Content-Type':'text/html','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'"});res.end('<!doctype html><html lang="en"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/checkers.css"><section class="ck-foundation"><div class="ck-board-host" id="host"></div></section></html>');return;}
  const file=resolve(root,'.'+(p==='/'||p.startsWith('/games/')?'/index.html':p));
  if(!file.startsWith(root+sep))throw Error('path');
  res.writeHead(200,{'Content-Type':types[extname(file)]??'application/octet-stream'});res.end(await readFile(file));
 }catch{if(!res.headersSent)res.writeHead(404);res.end();}
});
let browser;
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 const origin='http://127.0.0.1:'+server.address().port;
 browser=await chromium.launch({headless:true,args:['--no-sandbox']});
 for(const width of [320,390,768,1366,1920]){
  const page=await browser.newPage({viewport:{width,height:900},hasTouch:width<500});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));page.on('console',m=>{if(m.type()==='error')errors.push(m.text());});
  await page.goto(origin+'/ck-test');
  await page.evaluate(async()=>{
   const m=await import('/core/checkers-board.js');window.ck=m;
   window.makeState=(pieces,patch={})=>({...m.checkersPreviewState(),board:Array.from({length:64},(_,i)=>pieces[i]??''),...patch});
   window.start=makeState({17:'b',21:'B',26:'r',44:'r',62:'R'});
   window.calls=[];window.board=m.mountCheckersBoard(document.querySelector('#host'),{state:start,viewer:'black',orientation:'red',actions:m.checkersVisualActions(start),onMove:async(move,revision)=>calls.push({move,revision})});
  });
  assert.equal(await page.locator('[data-ck-square]').count(),32);
  assert.deepEqual(await page.locator('[data-ck-piece-square]').evaluateAll(nodes=>[...new Set(nodes.map(n=>n.dataset.piece))].sort()),['B','R','b','r']);
  const geometry=await page.evaluate(async()=>{
   const {SQUARES,BOARD_SIZE}=await import('/core/checkers-art.js');
   const svg=document.querySelector('.ck-board-svg'),b=svg.getBoundingClientRect();
   return {width:b.width,viewport:innerWidth,errors:[...svg.querySelectorAll('[data-ck-square]')].map(n=>{const s=SQUARES[Number(n.dataset.ckSquare)],r=n.getBoundingClientRect();return Math.max(Math.abs(r.x+r.width/2-(b.x+b.width*s.x/BOARD_SIZE[0])),Math.abs(r.y+r.height/2-(b.y+b.height*s.y/BOARD_SIZE[1])));})};
  });
  assert.ok(geometry.width<=width);assert.ok(geometry.errors.every(e=>e<1));
  assert.match(await page.locator('.ck-foundation').evaluate(n=>getComputedStyle(n).backgroundImage),/checkers-wallpaper.webp/);
  if(width===1366){
   for(const path of paths){const response=await page.request.get(origin+'/'+path);assert.equal(response.status(),200,path);assert.match(response.headers()['content-type'],/image\/webp/);const bytes=await response.body();assert.equal(bytes.subarray(0,4).toString(),'RIFF');}
  }
  await page.evaluate(async()=>{for(const n of document.querySelectorAll('svg image')){const image=new Image();image.src=n.getAttribute('href');await image.decode();if(!image.naturalWidth)throw Error('art failed');}});
  assert.equal(await page.locator('[data-ck-capture="17"]').count(),1);
  await page.locator('[data-ck-square="17"]').click();
  assert.equal(await page.locator('[data-ck-selected="17"]').count(),1);
  assert.match(await page.locator('[data-ck-piece-square="17"]').getAttribute('href'),/black-selected.webp/);
  assert.equal(await page.locator('[data-ck-target="35"]').count(),1);
  await page.locator('[data-ck-square="35"]').click();
  assert.deepEqual(await page.evaluate(()=>calls),[{move:{type:'move',from:17,to:35},revision:0}]);
  assert.equal(await page.locator('[data-ck-piece-square="17"]').count(),1);
  const animation=await page.evaluate(()=>{
   const next=makeState({35:'b',21:'B',44:'r',62:'R'},{revision:1,continuation:35});
   board.setState(next,ck.checkersVisualActions(next));
   return {move:document.querySelector('[data-ck-piece-square="35"]').getAnimations().length,removed:document.querySelector('[data-ck-removed="26"]')?.getAnimations().length};
  });
  assert.ok(animation.move>0);assert.ok(animation.removed>0);
  await page.locator('[data-ck-removed="26"]').waitFor({state:'detached'});
  assert.equal(await page.locator('[data-ck-last]').count(),2);
  assert.equal(await page.locator('[data-ck-target="53"]').count(),1);
  assert.equal(await page.evaluate(()=>board.setState(start)),false);
  await page.locator('.ck-flip').click();
  assert.equal(await page.locator('[data-ck-square]').first().getAttribute('data-ck-square'),'62');
  const rotated=await page.evaluate(async()=>{
   const {SQUARES,BOARD_SIZE}=await import('/core/checkers-art.js'),svg=document.querySelector('.ck-board-svg'),b=svg.getBoundingClientRect();
   return [...svg.querySelectorAll('[data-ck-square]')].map(n=>{const s=SQUARES[Number(n.dataset.ckSquare)],r=n.getBoundingClientRect();return Math.max(Math.abs(r.x+r.width/2-(b.x+b.width*(1-s.x/BOARD_SIZE[0]))),Math.abs(r.y+r.height/2-(b.y+b.height*(1-s.y/BOARD_SIZE[1]))));});
  });
  assert.ok(rotated.every(e=>e<1));
  await page.evaluate(()=>{
   board.dispose();const s=makeState({42:'b',51:'r',1:'R'});window.board=ck.mountCheckersBoard(document.querySelector('#host'),{state:s,viewer:'black',actions:ck.checkersVisualActions(s),onMove:async()=>{}});
   board.setState(makeState({60:'B',1:'R'},{revision:1,turn:'red'}),[]);
  });
  assert.match(await page.locator('[data-ck-piece-square="60"]').getAttribute('href'),/black-king.webp/);
  assert.equal(await page.locator('[data-ck-promotion="60"]').count(),1);
  await page.locator('[data-ck-promotion="60"]').waitFor({state:'detached'});
  await page.emulateMedia({reducedMotion:'reduce'});
  await page.evaluate(()=>{board.dispose();const s=makeState({10:'r',62:'B'},{turn:'red'});window.board=ck.mountCheckersBoard(document.querySelector('#host'),{state:s,viewer:'red',actions:ck.checkersVisualActions(s)});board.setState(makeState({1:'R',62:'B'},{revision:1,turn:'black'}));});
  assert.equal(await page.locator('[data-ck-promotion]').count(),0);
  assert.match(await page.locator('[data-ck-piece-square="1"]').getAttribute('href'),/red-king.webp/);
  assert.deepEqual(errors,[]);
  await page.screenshot({path:'checkers-'+width+'.png',fullPage:true});await page.close();
 }
 const page=await browser.newPage({viewport:{width:1366,height:900}});
 await page.route(/^https:\/\//,r=>r.abort());
 await page.goto(origin+'/games/checkers');
 // CK-5.1 replaces the automatic artwork preview with a local setup on this route.
 // Exercise the actual application bootstrap and user-initiated tabletop.
 const setup=page.locator('[data-ck-practice] [data-ck-setup]');
 await setup.waitFor({timeout:15000});
 assert.match(await page.locator('.ck-foundation').innerText(),/Online Gameplay not released/);
 assert.equal(await page.locator('[data-ck-local-board] .ck-board-svg').count(),0);
 await setup.locator('[name=mode]').selectOption('local');
 await setup.locator('[name=color]').selectOption('black');
 await setup.getByRole('button',{name:'Start local game',exact:true}).click();
 const table=page.locator('[data-ck-local-board]');
 await table.locator('.ck-board-svg').waitFor({timeout:15000});
 assert.equal(await table.locator('[data-ck-piece-square]').count(),24);
 assert.equal(await table.locator('[data-ck-piece-square][data-piece="B"],[data-ck-piece-square][data-piece="R"]').count(),0);
 assert.equal(await table.locator('[data-ck-square]').count(),32);
 await table.locator('[data-ck-square="17"]').click();
 await table.locator('[data-ck-square="24"]').click();
 await page.locator('[data-ck-practice-status]').getByText('red to move',{exact:true}).waitFor();
 assert.equal(await table.locator('[data-ck-piece-square="24"]').getAttribute('data-piece'),'b');
 assert.match(await page.locator('.ck-foundation').innerText(),/Online Gameplay not released/);
 await page.close();
 console.log('CK-4.1 Chromium artwork, responsive geometry, rotation, capture, promotion, reduced motion and gated route verified');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
