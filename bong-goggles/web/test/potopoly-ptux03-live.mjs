import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {BOARD,RULES,newGame,shuffleDecks,applyCommand} from '../core/potopoly-engine.js';
import {newEnvelope,restoreEnvelope,LOCAL_KEY} from '../core/potopoly-local.js';
import {improvementView,improvementSlot,boardView,IMPROVEMENT_WIDTH,IMPROVEMENT_HEIGHT,IMPROVEMENT_BADGE} from '../core/potopoly-board.js';

const origin=process.env.PTUX_ORIGIN??'https://bonggoggles.420integrated.org';
const out=process.env.PTUX_EVIDENCE;assert.ok(out);await mkdir(out,{recursive:true});
const manifest=new Map((await readFile(resolve(out,'package.sha256'),'utf8')).trim().split('\n').map(l=>{const m=/^([a-f0-9]{64})  \.\/(.+)$/.exec(l);assert.ok(m,l);return [m[2],m[1]];}));
const patch=JSON.parse(await readFile(resolve(out,'PATCH.json'),'utf8'));
const sha=b=>createHash('sha256').update(b).digest('hex');
async function verifyAsset(path){
 const r=await fetch(origin+'/'+path,{cache:'no-store',signal:AbortSignal.timeout(30000)});
 assert.equal(r.status,200,path);assert.equal(new URL(r.url).origin,origin,path);
 const bytes=Buffer.from(await r.arrayBuffer());assert.equal(sha(bytes),manifest.get(path),path);return {path,sha256:sha(bytes)};
}
assert.equal(RULES.maxDevelopment,4);
const runtime=[];for(const x of patch.changed)runtime.push(await verifyAsset(x.path));
for(const path of ['assets/games/potopoly/buildings/grow-room.png','assets/games/potopoly/buildings/cannabis-complex.png'])runtime.push(await verifyAsset(path));
const seed=Array.from({length:10000},(_,i)=>i+1).find(s=>shuffleDecks(s)[1][0]===33);
assert.ok(seed);
const seats=[{name:'Player 1',token:0,level:null},{name:'Player 2',token:1,level:null}];
const configs=[{width:1440,height:900,quality:'full',reduced:false},{width:390,height:844,quality:'low',reduced:false},{width:390,height:844,quality:'low',reduced:true}];
const browser=await chromium.launch({headless:true}),scenarios=[];
const snapshots=async p=>p.evaluate(key=>JSON.parse(localStorage.getItem(key)),LOCAL_KEY);
const waitReady=p=>p.waitForFunction(()=>!!document.querySelector('#pt-start')&&!document.querySelector('#pt-start').disabled,null,{timeout:60000});
async function setup(config,fixture){
 const p=await browser.newPage({viewport:{width:config.width,height:config.height},reducedMotion:config.reduced?'reduce':'no-preference'}),errors=[],failures=[],social=[];
 p.on('pageerror',e=>errors.push(e.message));p.on('response',r=>{if(r.status()>=400&&/potopoly/.test(r.url()))failures.push(r.url());});p.on('request',r=>{if(r.url().includes('/social-api/'))social.push(r.url());});
 await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
 await p.addInitScript(({seed,key,fixture})=>{
  if(fixture)localStorage.setItem(key,fixture);
  const seq=[seed,0,2,123],original=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1&&seq.length){a[0]=seq.shift();return a;}return original(a);};
  window.__ptux03={buildings:[],badges:[]};
  const proto=CanvasRenderingContext2D.prototype,clear=proto.clearRect,draw=proto.drawImage,fill=proto.fillText;
  const alpha=new WeakMap();
  function visibleBounds(img){if(alpha.has(img))return alpha.get(img);const rgba=img.getContext('2d').getImageData(0,0,img.width,img.height).data;let l=img.width,r=-1,t=img.height,b=-1;for(let y=0;y<img.height;y++)for(let x=0;x<img.width;x++){if(rgba[(y*img.width+x)*4+3]>=32){l=Math.min(l,x);r=Math.max(r,x);t=Math.min(t,y);b=Math.max(b,y);}}const v={w:Math.max(0,r-l+1),h:Math.max(0,b-t+1)};alpha.set(img,v);return v;}
  proto.clearRect=function(...args){if(this.canvas.id==='pt-token-canvas'){window.__ptux03.buildings=[];window.__ptux03.badges=[];}return clear.apply(this,args);};
  proto.drawImage=function(img,...args){if(this.canvas.id==='pt-token-canvas'&&args.length===4&&img.width===256){const m=this.getTransform(),scale=this.canvas.width/1254,v=visibleBounds(img);window.__ptux03.buildings.push({x:m.e/scale,y:m.f/scale,w:args[2],h:args[3],visibleW:args[2]*v.w/img.width,visibleH:args[3]*v.h/img.height,texture:[img.width,img.height]});}return draw.call(this,img,...args);};
  proto.fillText=function(t,x,y,...args){if(this.canvas.id==='pt-token-canvas'&&this.font.includes('31px')){const m=this.getTransform(),scale=this.canvas.width/1254;window.__ptux03.badges.push({label:String(t),x:m.e/scale,y:m.f/scale,font:this.font,localX:x,localY:y});}return fill.call(this,t,x,y,...args);};
 },{seed,key:LOCAL_KEY,fixture:fixture?JSON.stringify(fixture):null});
 p.on('dialog',d=>d.accept());await p.goto(origin+'/games/potopoly/');
 try{await waitReady(p);}catch(e){console.error('PTUX03 initialization',JSON.stringify({errors,failures,status:await p.locator('#pt-status').textContent()}));throw e;}
 return {p,errors,failures,social};
}
async function diceMetrics(p){
 return p.evaluate(()=>{
  const d=document.querySelector('#pt-dice-canvas'),c=document.querySelector('#pt-cash-canvas'),f=document.querySelector('#pt-flight-canvas'),board=document.querySelector('.pt-board');
  const b=board.getBoundingClientRect(),r=d.getBoundingClientRect(),cr=c.getBoundingClientRect(),rgba=d.getContext('2d').getImageData(0,0,d.width,d.height).data;
  let pixels=0,opaque=0;for(let i=3;i<rgba.length;i+=4){if(rgba[i])pixels++;if(rgba[i]>200)opaque++;}
  const z=x=>Number(getComputedStyle(x).zIndex),overlap=Math.max(0,Math.min(r.right,cr.right)-Math.max(r.left,cr.left))*Math.max(0,Math.min(r.bottom,cr.bottom)-Math.max(r.top,cr.top));
  return {idle:d.dataset.idle,faces:d.dataset.faces??null,rolling:d.dataset.rolling,pixels,opaque,z:[z(d),z(c),z(f)],centerX:(r.x+r.width/2-b.x)/b.width,centerY:(r.y+r.height/2-b.y)/b.height,boardWidth:b.width,width:r.width,overlap,sameParent:d.parentElement===c.parentElement&&d.parentElement===f.parentElement,flight:f.dataset.active};
 });
}
function assertDice(x,{faces=null,idle=false}={}){
 assert.equal(x.idle,String(idle));assert.equal(x.faces,faces);assert.equal(x.rolling,'false');
 assert.ok(x.pixels>500&&x.opaque>400,'actual painted dice pixels');
 assert.ok(x.sameParent&&x.z[0]>x.z[1]&&x.z[0]>x.z[2],'dice foreground above cash and flight');
 assert.ok(Math.abs(x.centerX-.5)<.02&&Math.abs(x.centerY-.5)<.02,'central dice region');
 assert.ok(x.width/x.boardWidth>.62&&x.overlap>0,'dice canvas overlaps central jackpot');
}
async function improvements(p,expected){
 const actual=await p.evaluate(()=>({markers:JSON.parse(document.querySelector('#pt-token-canvas').dataset.improvements||'[]'),...window.__ptux03,boardWidth:document.querySelector('#pt-token-canvas').getBoundingClientRect().width}));
 assert.equal(actual.markers.length,expected.length);
 assert.equal(actual.buildings.length,expected.length,'one actual building sprite per improved property');
 assert.equal(actual.badges.length,expected.length,'one actual badge per improved property');
 for(const m of expected){const match=actual.markers.find(x=>x.space===m.space);assert.deepEqual(match,m);const b=actual.buildings.find(x=>Math.abs(x.x-m.x)<.1&&Math.abs(x.y-m.y)<.1),badge=actual.badges.find(x=>Math.abs(x.x-m.x)<.1&&Math.abs(x.y-m.y)<.1);assert.ok(b&&badge,m.space);assert.equal(badge.label,m.badge);assert.ok(b.visibleW>=65&&b.visibleH>=43&&b.visibleW*actual.boardWidth/1254>=19,'recognizable actual artwork pixels');assert.equal(b.texture[0],256);assert.equal(m.width,88);assert.equal(m.height,88);assert.ok(badge.font.includes('31px'));assert.equal(badge.localX,24);assert.equal(badge.localY,25);assert.equal(m.kind==='complex',m.level===4);if(m.level===4)assert.ok(b.texture[1]<200);else assert.ok(b.texture[1]>200);}
 return actual;
}
function expectedMarkers(e){return boardView(e.state,e.seats).properties.map(improvementView).filter(Boolean);}
try{
 for(const config of configs){
  const {p,errors,failures,social}=await setup(config);
  await p.locator('#pt-count').selectOption('2');await p.locator('#pt-speed').selectOption('step');await p.locator('#pt-motion').selectOption(config.reduced?'reduce':'system');await p.locator('#pt-start').click();await p.locator('#pt-render-quality').selectOption(config.quality);
  const idle=await diceMetrics(p);assertDice(idle,{idle:true});
  assert.deepEqual((await snapshots(p)).state.dice,[0,0]);
  await p.locator('#pt-actions button[data-kind="roll"]').click();
  let rolling=null;if(!config.reduced&&config.quality==='full'){await p.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.rolling==='true',null,{timeout:4000});rolling=await diceMetrics(p);assert.ok(rolling.pixels>500&&rolling.rolling==='true');}
  const draw=p.locator('#pt-actions button[data-kind="draw-card"]');await draw.waitFor({state:'visible',timeout:15000});await p.waitForFunction(()=>!document.querySelector('#pt-actions button[data-kind="draw-card"]')?.disabled&&document.querySelector('#pt-token-canvas').dataset.moving==='false',null,{timeout:15000});
  const landed=await snapshots(p);assert.deepEqual(landed.state.dice,[1,3]);assert.equal(landed.state.players[0].position,24);
  const settled=await diceMetrics(p);assertDice(settled,{faces:'1,3'});
  await draw.click();
  let flight=null;if(!config.reduced){await p.waitForFunction(()=>{const c=document.querySelector('#pt-flight-canvas');return c.dataset.active==='true'&&Number(c.dataset.progress)>.25&&Number(c.dataset.progress)<.85;},null,{timeout:10000});flight=await diceMetrics(p);assertDice(flight,{faces:'1,3'});assert.equal(flight.flight,'true');}
  await p.waitForFunction(()=>document.querySelector('#pt-card-dialog').open,null,{timeout:15000});const paid=await snapshots(p);assert.equal(paid.state.pot,50);assert.equal(paid.state.lastCard,33);assert.deepEqual(paid.state.potBills,[0,0,2,0,0,0]);
  await p.locator('#pt-card-continue').click();const cash=await diceMetrics(p);assertDice(cash,{faces:'1,3'});
  await p.reload();await waitReady(p);await p.locator('#pt-resume').click();const restored=await diceMetrics(p);assertDice(restored,{faces:'1,3'});assert.deepEqual((await snapshots(p)).state,paid.state);
  assert.deepEqual(errors,[]);assert.deepEqual(failures,[]);assert.deepEqual(social,[]);await p.close();
  const dice={config,idle,rolling,settled,flight,cash,restored};console.log('PTUX03 dice PASS',JSON.stringify(dice));
  // A saved fixture supplies valid group ownership and different committed levels on
  // all four sides; actual UI commands below exercise legal build and sale transitions.
  const e=newEnvelope({mode:'Classic',seats},{seed,matchId:'ptux03-improvements-'+config.quality+'-'+config.reduced,preferences:{sound:false,motion:config.reduced?'reduce':'system',speed:'step'}});
  for(const [space,level,owner] of [[21,0,0],[22,0,0],[23,0,0],[7,1,1],[8,2,1],[9,2,1],[18,3,1],[19,4,1],[36,2,1],[37,3,1],[38,3,1]])e.state.assets[space]={owner,level,mortgaged:false};
  const fixture=restoreEnvelope(e),x=await setup(config,fixture),b=x.p;
  await b.locator('#pt-resume').click();await b.locator('#pt-render-quality').selectOption(config.quality);
  const initial=await improvements(b,expectedMarkers(fixture));const counts=[];
  for(const space of [21,22,23,21,22,23,21,22,23,21]){
   const before=await snapshots(b),command={kind:'develop',space,actor:0,matchId:before.state.matchId,seq:before.state.seq},expected=applyCommand(before.state,command);
   const button=b.locator('#pt-management button[data-kind="develop"]').filter({hasText:'Develop '+BOARD[space].name+' ('});
   await button.click();
   await b.waitForFunction(({space,level})=>JSON.parse(document.querySelector('#pt-token-canvas').dataset.properties||'[]').some(x=>x.space===space&&x.level===level),{space,level:expected.assets[space].level});
   const after=await snapshots(b);assert.deepEqual(after.state,expected);
   const actual=await improvements(b,expectedMarkers(after));
   if(space===21){const marker=actual.markers.find(m=>m.space===21);counts.push({level:marker.level,badge:marker.badge,kind:marker.kind,art:actual.buildings.find(a=>a.x===marker.x&&a.y===marker.y)});await b.locator('#pt-property-select').selectOption('21');const info=await b.locator('#pt-property-info').textContent();assert.ok(info.includes(marker.level===4?'Cannabis Complex':marker.level+' Grow Room'));}
  }
  assert.deepEqual(counts.map(x=>x.badge),['1','2','3','C']);assert.deepEqual(counts.map(x=>x.kind),['grow','grow','grow','complex']);
  const before=await snapshots(b),sell={kind:'sell-development',space:21,actor:0,matchId:before.state.matchId,seq:before.state.seq},expected=applyCommand(before.state,sell);
  await b.locator('#pt-management button[data-kind="sell-development"]').filter({hasText:'Sell improvement at '+BOARD[21].name+' ('}).click();
  await b.waitForFunction(()=>JSON.parse(document.querySelector('#pt-token-canvas').dataset.improvements||'[]').some(x=>x.space===21&&x.badge==='3'));
  assert.deepEqual((await snapshots(b)).state,expected);const sold=await improvements(b,expectedMarkers(await snapshots(b)));
  assert.deepEqual(x.errors,[]);assert.deepEqual(x.failures,[]);assert.deepEqual(x.social,[]);assert.ok(await b.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));
  const development={initialMarkers:initial.markers,counts,sold:sold.markers.find(x=>x.space===21),boardWidth:sold.boardWidth};
  console.log('PTUX03 improvements PASS',JSON.stringify({config,development}));scenarios.push({dice,development,errors:[],missing:[],socialRequests:[]});await b.close();
 }
 await writeFile(resolve(out,'BROWSER.json'),JSON.stringify({status:'PASS',origin,runtime,scenarios,productionMultiplayer:false},null,2)+'\n');
}finally{await browser.close();}
