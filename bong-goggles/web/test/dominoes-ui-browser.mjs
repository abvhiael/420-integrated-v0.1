import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile,mkdir} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
import {chromium} from 'playwright';
const root=resolve(import.meta.dirname,'..','dist'),evidence=resolve(import.meta.dirname,'../../../qualification/dm-5');
await mkdir(evidence,{recursive:true});
const harness='<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><meta http-equiv="Content-Security-Policy" content="default-src \'self\'; script-src \'self\'; style-src \'self\'; img-src \'self\'; connect-src \'self\'"><link rel="stylesheet" href="/core/dominoes.css"><div id="app"></div><script type="module" src="/dm-harness.js"></script>';
const script=`
import {bindDominoes,preserveDominoes} from '/core/dominoes-runtime.js';
import {renderApplicationShell} from '/core/app-shell.js';
import {mountDominoesTable} from '/core/dominoes-ui.js';
const root=document.querySelector('#app');
root.innerHTML=renderApplicationShell({pathname:'/games/dominoes/play',bootstrapState:'ready',appOrigin:location.origin});
bindDominoes(root);
window.dmPreserve=()=>preserveDominoes(root);
window.fixture=(view,roomChat)=>{const host=root.querySelector('[data-dm-local]')??root;host.replaceChildren();return mountDominoesTable(host,{view,seat:0,submit:async()=>{window.actions=(window.actions||0)+1;return view;},roomChat});};
`;
const server=createServer(async(req,res)=>{
 try{
 const path=new URL(req.url,'http://localhost').pathname;
 if(path==='/games/dominoes/play'){res.setHeader('Content-Type','text/html');res.end(harness);return;}
 if(path==='/dm-harness.js'){res.setHeader('Content-Type','text/javascript');res.end(script);return;}
 const file=resolve(root,'.'+path);if(!file.startsWith(root+'/')){res.writeHead(403).end();return;}
 res.setHeader('Content-Type',({'.js':'text/javascript','.css':'text/css','.png':'image/png'})[extname(file)]??'application/octet-stream');res.end(await readFile(file));
 }catch{res.writeHead(404).end();}
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
let browser;
try{
 browser=await chromium.launch();
 for(const [width,height] of [[1366,768],[768,1024],[390,844]]){
  const page=await browser.newPage({viewport:{width,height}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  const url='http://127.0.0.1:'+server.address().port+'/games/dominoes/play';
  await page.goto(url);
  await page.getByRole('button',{name:'Start local match'}).click();
  assert.equal(await page.locator('[data-tile]').count(),0);
  await page.getByRole('button',{name:'Reveal my hand'}).click();
  const nav=await page.evaluate(()=>performance.timeOrigin);
  assert.equal(await page.evaluate(()=>window.dmPreserve()),true);
  const tile=page.locator('[data-tile]:enabled').first();await tile.click();
  assert.equal(await page.locator('[data-tile][aria-pressed=true]').count(),1);
  const end=page.locator('[data-endpoint][data-legal=true]:enabled').first();await end.click();
  await page.getByRole('button',{name:'Reveal my hand'}).waitFor();
  assert.equal(await page.locator('[data-tile]').count(),0);
  await page.getByRole('button',{name:'Reveal my hand'}).click();
  assert.equal(await page.locator('[data-placement]').count(),1);
  assert.equal(page.url(),url);assert.equal(await page.evaluate(()=>performance.timeOrigin),nav);
  const layout=await page.evaluate(async()=>{
   await Promise.all([...document.images].map(i=>i.decode()));
   const box=s=>document.querySelector(s).getBoundingClientRect();
   return {overflow:document.documentElement.scrollWidth>innerWidth,vertical:document.documentElement.scrollHeight>innerHeight+2,avatar:box('.dm-avatar').width,boardBottom:box('.dm-board').bottom,controlsBottom:box('.dm-controls').bottom,chatX:box('.dm-chat').x,stageRight:box('.dm-stage').right,logo:Math.abs(box('.dm-logo').x+box('.dm-logo').width/2-innerWidth/2),wallpaper:getComputedStyle(document.querySelector('.dm-game')).backgroundImage};
  });
  assert.equal(layout.overflow,false);assert.equal(layout.avatar,44);assert.ok(layout.logo<3);assert.match(layout.wallpaper,/bonggoggles-dominoes-wallpaper/);
  console.log('DM-5 viewport geometry',width,JSON.stringify(layout));
  if(width>=900){assert.equal(layout.vertical,false);assert.ok(layout.controlsBottom<=height);assert.ok(layout.chatX>=layout.stageRight);}
  await page.screenshot({path:resolve(evidence,'gameplay-'+width+'.png'),fullPage:true});
  // Valid four-arm spinner journal, all directions and matching preview.
  const fixture=await page.evaluate(()=>{
   const tiles=[{low:5,high:5},{low:2,high:5},{low:3,high:5},{low:4,high:5},{low:1,high:5}];
   const board=tiles.map((tile,i)=>({tile,id:'p'+(i+1),endpoint:i===0?'opening':'p1:s'+(i-1),reversed:i!==0}));
   const endpoints=tiles.slice(1).map((tile,i)=>({id:'p'+(i+2)+':b',pip:tile.low,contribution:tile.low}));
   const view={config:{variant:'all-fives',seatCount:2,target:100,partnerships:false},round:2,phase:'playing',turn:0,board,endpoints,hand:[{low:0,high:2},{low:0,high:3}],handCounts:[2,1],boneyardCount:0,scores:[10,5]};
   window.fixture(view);
   return {placements:document.querySelectorAll('[data-placement]').length,rotations:[...document.querySelectorAll('[data-placement]')].map(p=>Number(p.dataset.rotation))};
  });
  assert.equal(fixture.placements,5);assert.equal(new Set(fixture.rotations.slice(1)).size,4);
  await page.locator('[data-tile="0:2"]').click();
  assert.equal(await page.locator('.dm-preview').count(),1);
  assert.equal(await page.locator('[data-endpoint="p2:b"]').isEnabled(),true);
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false);
  await page.screenshot({path:resolve(evidence,'spinner-'+width+'.png'),fullPage:true});
  assert.deepEqual(errors,[]);await page.close();
  console.log('DM-5 browser',width,JSON.stringify({layout,fixture}));
 }
 // Exercise the actual shared chat mount and identity transition with an
 // isolated transport fixture; real authenticated service is DM-6.
 const page=await browser.newPage({viewport:{width:1366,height:768}});
 await page.goto('http://127.0.0.1:'+server.address().port+'/games/dominoes/play');
 await page.evaluate(()=>{
  const actor='11111111-1111-4111-8111-111111111111',room='22222222-2222-4222-8222-222222222222';
  window.chatActor=actor;window.chatRequests=[];
  const client={enabled:true,request:async(path,options)=>{window.chatRequests.push(path);return {status:200,data:{onChain:false,wager:false,rewards:false,playable:false,chat:{roomId:room,hasMore:false,messages:[{sequence:1,sender:actor,requestId:'33333333-3333-4333-8333-333333333333',displayName:'Player',body:'Private room message',createdAt:new Date().toISOString()}]}}};}};
  const view={config:{variant:'draw',seatCount:2,target:100,partnerships:false},round:2,phase:'playing',turn:0,board:[],endpoints:[],hand:[{low:1,high:2}],handCounts:[1,1],boneyardCount:26,scores:[0,0]};
  window.fixture(view,{client,roomId:room,actor,principal:async()=>window.chatActor});
 });
 await page.getByText('Private room message').waitFor();
 await page.evaluate(()=>{window.chatActor='44444444-4444-4444-8444-444444444444';window.dispatchEvent(new Event('online'));});
 await page.getByText('Room chat access changed').waitFor();
 assert.equal(await page.getByText('Private room message').count(),0);
 assert.equal(await page.evaluate(()=>window.chatRequests.length),1);
 await page.close();console.log('DM-5 room-chat identity isolation passed');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
