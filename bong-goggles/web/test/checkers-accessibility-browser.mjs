import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chromium} from 'playwright';
const root=resolve(import.meta.dirname,'..','dist');
const server=createServer(async(req,res)=>{
 try{
 const p=new URL(req.url,'http://localhost').pathname;
 if(p==='/'){res.writeHead(200,{'Content-Type':'text/html'});return res.end('<!doctype html><html lang="en"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/checkers.css"><main class="ck-foundation"><div class="ck-board-host" id="board"></div></main>');}
 const f=resolve(root,'.'+p);if(!f.startsWith(root+sep))throw Error('path');
 const data=await readFile(f);res.writeHead(200,{'Content-Type':({'.js':'text/javascript','.css':'text/css','.webp':'image/webp'})[extname(f)]??'application/octet-stream'});res.end(data);
 }catch{res.writeHead(404);res.end();}
});
let browser;
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 browser=await chromium.launch({headless:true,args:['--no-sandbox']});
 for(const [width,mode,orientation] of [[320,'touch','black'],[390,'touch','red'],[768,'keyboard','black'],[1366,'mouse','red'],[1920,'drag','black']]){
 const page=await browser.newPage({viewport:{width,height:1000},hasTouch:mode==='touch',reducedMotion:'reduce'});
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto('http://127.0.0.1:'+server.address().port);
 await page.evaluate(async orientation=>{
 const m=await import('/core/checkers-board.js');
 const initial={...m.checkersPreviewState(),board:Array.from({length:64},(_,i)=>i===17?'B':i===26?'r':i===62?'R':'')};
 window.initial=initial;window.moves=[];window.actions=[{type:'move',from:17,to:35}];
 window.board=m.mountCheckersBoard(document.querySelector('#board'),{state:initial,viewer:'black',orientation,actions:window.actions,onMove:async a=>{moves.push(a);board.setState({...initial,revision:1,turn:'red',board:initial.board.map((p,i)=>i===17||i===26?'':i===35?'B':p)},[]);}});
 },orientation);
 const from=page.locator('[data-ck-square="17"]'),to=page.locator('[data-ck-square="35"]');
 assert.match(await from.getAttribute('aria-label'),/black king.*mandatory capture/);
 assert.equal(await page.locator('.ck-king-mark').count(),2);
 assert.equal(await page.locator('[data-ck-square][tabindex="0"]').count(),1);
 assert.ok(await page.locator('.ck-board-svg').evaluate(n=>n.getBoundingClientRect().right<=innerWidth));
 assert.equal(await page.getByRole('button',{name:/submit move/i}).count(),0);
 if(mode==='drag'){
  const a=await from.boundingBox(),b=await to.boundingBox();
  await page.mouse.move(a.x+a.width/2,a.y+a.height/2);await page.mouse.down();await page.mouse.move(b.x+b.width/2,b.y+b.height/2,{steps:8});await page.mouse.up();
 }else if(mode==='keyboard'){
  await from.focus();await page.keyboard.press('ArrowDown');assert.notEqual(await page.evaluate(()=>document.activeElement.getAttribute('data-ck-square')),'17');
  await from.focus();await page.keyboard.press('Enter');assert.equal(await from.getAttribute('aria-pressed'),'true');
  await page.keyboard.press('Escape');assert.equal(await from.getAttribute('aria-pressed'),'false');
  await page.keyboard.press('Space');assert.equal(await page.locator('.ck-selected-mark').count(),1);
  await to.focus();await page.keyboard.press('Enter');
 }else{
  await from[mode==='touch'?'tap':'click']();assert.equal(await from.getAttribute('aria-pressed'),'true');
  assert.equal(await page.locator('.ck-selected-mark').count(),1);
  await to[mode==='touch'?'tap':'click']();
 }
 await page.locator('[data-ck-piece-square="35"]').waitFor();
 assert.deepEqual(await page.evaluate(()=>moves),[{type:'move',from:17,to:35}]);
 assert.equal(await page.locator('[data-ck-piece-square="26"]').count(),0);
 assert.equal(await page.locator('[data-ck-removed]').count(),0);
 assert.equal(await page.locator('.ck-board-svg').evaluate(n=>n.getAnimations({subtree:true}).length),0);
 await page.getByRole('button',{name:'Rotate board'}).click();
 assert.equal(await page.locator('[data-ck-piece-square="35"]').count(),1);
 assert.deepEqual(errors,[]);
 await page.screenshot({path:'ck43-'+width+'-'+mode+'.png',fullPage:true});
 await page.close();
 }
 console.log('CK-4.3 real Chromium: mouse, touch, keyboard, drag, five viewport widths, both orientations, non-colour cues, reduced motion and authoritative direct move');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
