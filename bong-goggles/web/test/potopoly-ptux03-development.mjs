import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {BOARD,RULES,applyCommand,restoreGame} from '../core/potopoly-engine.js';
import {newEnvelope,restoreEnvelope,managementOptions,LOCAL_KEY} from '../core/potopoly-local.js';
import {developmentMenu,CARD_ACKNOWLEDGEMENT} from '../core/potopoly-local-ui.js';

assert.equal(CARD_ACKNOWLEDGEMENT,'manual');
const out=process.env.PTUX_EVIDENCE,origin=process.env.PTUX_ORIGIN??'https://bonggoggles.420integrated.org';assert.ok(out);await mkdir(out,{recursive:true});
const manifest=new Map((await readFile(resolve(out,'package.sha256'),'utf8')).trim().split('\n').map(l=>{const m=/^([a-f0-9]{64})  \.\/(.+)$/.exec(l);assert.ok(m,l);return [m[2],m[1]];}));
const runtime=[];
for(const path of ['core/potopoly-local-ui.js','core/potopoly-table.css']){
 const r=await fetch(origin+'/'+path,{cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200);const sha256=createHash('sha256').update(Buffer.from(await r.arrayBuffer())).digest('hex');assert.equal(sha256,manifest.get(path));runtime.push({path,sha256});
}
const seats=[{name:'Human',token:0,level:null},{name:'Computer',token:1,level:'Medium'}];
const group=BOARD.filter(b=>b.group==='brown'),spaces=group.map(b=>b.index);
assert.deepEqual(spaces,[21,22,23]);assert.equal(RULES.maxDevelopment,4);
function fixture(tag){const e=newEnvelope({mode:'Classic',seats},{seed:420,matchId:'ptux03-development-'+tag,preferences:{sound:false,motion:'reduce',speed:'step'}});for(const b of group.slice(0,2))e.state.assets[b.index]={owner:0,level:0,mortgaged:false};return restoreEnvelope(e);}
function command(s,kind,fields={}){return {kind,actor:s.turn,seq:s.seq,matchId:s.matchId,...fields};}
function model(s,k){return developmentMenu(s,0).flatMap(g=>g.properties).find(p=>p.space===k);}
const partial=fixture('model').state;assert.equal(developmentMenu(partial,0)[0].full,false);assert.match(model(partial,21).buildReason,/complete colour set/);
const complete=structuredClone(partial);complete.assets[23]={owner:0,level:0,mortgaged:false};
assert.equal(developmentMenu(complete,0)[0].full,true);assert.ok(spaces.every(k=>model(complete,k).build));
const mort=structuredClone(complete);mort.assets[21].mortgaged=true;assert.ok(spaces.every(k=>!model(mort,k).build&&/mortgages/.test(model(mort,k).buildReason)));
const funds=structuredClone(complete);funds.players[0].cash=49;assert.ok(spaces.every(k=>!model(funds,k).build&&/Insufficient cash/.test(model(funds,k).buildReason)));
const offturn=structuredClone(complete);offturn.turn=1;assert.ok(spaces.every(k=>!model(offturn,k).build&&/your turn/.test(model(offturn,k).buildReason)));
const built=applyCommand(complete,command(complete,'develop',{space:21}));assert.equal(model(built,21).build,false);assert.match(model(built,21).buildReason,/Build evenly/);assert.ok(model(built,22).build&&model(built,23).build&&model(built,21).sell);
// Verify every complete colour group and all four canonical improvement levels.
let canonicalChecks=0;
for(const g of new Set(BOARD.filter(b=>b.kind==='property').map(b=>b.group))){
 const props=BOARD.filter(b=>b.group===g);
 for(const level of [0,1,2,3,4]){
  const e=newEnvelope({mode:'Classic',seats},{seed:420,matchId:'verify-'+g+'-'+level});e.state.players[0].cash=100000;
  for(const b of props)e.state.assets[b.index]={owner:0,level,mortgaged:false};
  const st=restoreGame(e.state);
  for(const b of props){const p=model(st,b.index);assert.equal(p.build,level<4);assert.equal(p.sell,level>0);assert.equal(p.cost,b.development);assert.equal(p.sellValue,Math.floor(b.development/2));
   if(p.build){const next=applyCommand(st,command(st,'develop',{space:b.index}));assert.equal(next.assets[b.index].level,level+1);assert.equal(next.players[0].cash,st.players[0].cash-b.development);}
   if(p.sell){const next=applyCommand(st,command(st,'sell-development',{space:b.index}));assert.equal(next.assets[b.index].level,level-1);assert.equal(next.players[0].cash,st.players[0].cash+p.sellValue);}
   canonicalChecks++;
  }
 }
}
const browser=await chromium.launch({headless:true}),scenarios=[];
try{
 for(const cfg of [{width:1440,height:900},{width:390,height:844}]){
  const p=await browser.newPage({viewport:cfg,reducedMotion:'reduce'}),errors=[],failures=[],social=[];
  p.on('pageerror',e=>errors.push(e.message));p.on('response',r=>{if(r.status()>=400&&/potopoly/.test(r.url()))failures.push(r.url());});p.on('request',r=>{if(r.url().includes('/social-api/'))social.push(r.url());});await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
  const initial=fixture(String(cfg.width));
  await p.addInitScript(({key,save})=>{if(!sessionStorage.getItem('ptux03-dev-fixture')){localStorage.setItem(key,save);sessionStorage.setItem('ptux03-dev-fixture','1');}const random=crypto.getRandomValues.bind(crypto),dice=[0,1];crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1&&dice.length){a[0]=dice.shift();return a;}return random(a);};},{key:LOCAL_KEY,save:JSON.stringify(initial)});
  const saved=()=>p.evaluate(key=>JSON.parse(localStorage.getItem(key)),LOCAL_KEY);
  const resume=async()=>{await p.waitForFunction(()=>!!document.querySelector('#pt-resume')&&!document.querySelector('#pt-resume').disabled,null,{timeout:60000});await p.locator('#pt-resume').click();};
  const block=()=>p.locator('#pt-development [data-group="brown"][data-seat="0"]');
  const row=k=>block().locator('[data-space="'+k+'"].pt-development-property');
  const build=k=>row(k).locator('button[data-kind="develop"]');
  const sale=k=>row(k).locator('button[data-kind="sell-development"]');
  await p.goto(origin+'/games/potopoly/');await resume();
  assert.match(await p.locator('#pt-development-title').textContent(),/Build Grow Rooms/);
  assert.equal(await block().getAttribute('data-complete'),'false');assert.match(await block().textContent(),/Missing: Stoner Street Café/);assert.equal(await build(21).isDisabled(),true);
  await p.locator('#pt-actions button[data-kind="roll"]').click();
  await p.locator('#pt-actions button[data-kind="buy"]').waitFor({state:'visible',timeout:10000});
  const landed=await saved();assert.equal(landed.state.players[0].position,23);assert.deepEqual(landed.state.dice,[1,2]);assert.equal(landed.state.phase,'buy');
  const bought=applyCommand(landed.state,command(landed.state,'buy'));
  await p.locator('#pt-actions button[data-kind="buy"]').click();
  await p.waitForFunction(()=>document.querySelector('#pt-development [data-group="brown"][data-seat="0"]').dataset.complete==='true'&&!!document.querySelector('#pt-development button[data-kind="develop"][data-space="21"]:enabled'),null,{timeout:10000});
  assert.deepEqual((await saved()).state,bought);assert.match(await block().textContent(),/3\/3 · Complete set/);
  assert.match(await build(21).textContent(),/Build Grow Room 1 — \$50/);assert.ok(await build(22).isEnabled()&&await build(23).isEnabled());
  const counts=[];
  for(const k of [21,22,23,21,22,23,21,22,23,21]){
   const before=(await saved()).state,expected=applyCommand(before,command(before,'develop',{space:k}));
   await build(k).click();await p.waitForFunction(({k,level})=>document.querySelector('#pt-development .pt-development-property[data-space="'+k+'"]')?.dataset.level===String(level)&&document.querySelector('#pt-token-canvas')?.dataset.moving==='false'&&JSON.parse(document.querySelector('#pt-token-canvas').dataset.properties).some(x=>x.space===k&&x.level===level),{k,level:expected.assets[k].level},{timeout:10000});assert.deepEqual((await saved()).state,expected);
   if(k===21){const level=expected.assets[k].level;counts.push(level);const text=await row(k).textContent();assert.match(text,level===4?/Cannabis Complex/:new RegExp(level+' Grow Room'));if(level<4){assert.equal(await build(21).isDisabled(),true);assert.match(text,/Build evenly/);}else assert.match(text,/Cannabis Complex built/);}
  }
  assert.deepEqual(counts,[1,2,3,4]);assert.equal(await sale(21).isEnabled(),true);
  const beforeSell=(await saved()).state,afterSell=applyCommand(beforeSell,command(beforeSell,'sell-development',{space:21}));
  await sale(21).click();await p.waitForFunction(()=>document.querySelector('#pt-development .pt-development-property[data-space="21"]')?.dataset.level==='3'&&JSON.parse(document.querySelector('#pt-token-canvas').dataset.improvements).some(x=>x.space===21&&x.badge==='3'),null,{timeout:10000});assert.deepEqual((await saved()).state,afterSell);
  assert.match(await build(21).textContent(),/Upgrade to Cannabis Complex — \$50/);
  await p.reload();await resume();assert.deepEqual((await saved()).state,afterSell);assert.equal(await row(21).getAttribute('data-level'),'3');assert.ok(await build(21).isEnabled());
  assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));assert.deepEqual(errors,[]);assert.deepEqual(failures,[]);assert.deepEqual(social,[]);
  const evidence={cfg,completeSetUnlocked:true,counts,saleRestoredLevel:3,exactCosts:true,reloadPreserved:true,disabledIncomplete:true,evenBuildEnforced:true};scenarios.push(evidence);console.log('PTUX03 human development PASS',JSON.stringify(evidence));await p.close();
 }
 await writeFile(resolve(out,'DEVELOPMENT-BROWSER.json'),JSON.stringify({status:'PASS',origin,runtime,canonicalChecks,scenarios,productionMultiplayer:false},null,2)+'\n');
}finally{await browser.close();}
