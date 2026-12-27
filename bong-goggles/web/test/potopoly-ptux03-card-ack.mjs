import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {CARDS,shuffleDecks,applyCommand} from '../core/potopoly-engine.js';
import {newEnvelope,restoreEnvelope,LOCAL_KEY} from '../core/potopoly-local.js';
import {CARD_ACKNOWLEDGEMENT} from '../core/potopoly-local-ui.js';
assert.equal(CARD_ACKNOWLEDGEMENT,'manual');
const origin=process.env.PTUX_ORIGIN??'https://bonggoggles.420integrated.org',out=process.env.PTUX_EVIDENCE;assert.ok(out);await mkdir(out,{recursive:true});
const manifest=new Map((await readFile(resolve(out,'package.sha256'),'utf8')).trim().split('\n').map(l=>{const m=/^([a-f0-9]{64})  \.\/(.+)$/.exec(l);assert.ok(m,l);return [m[2],m[1]];}));
const path='core/potopoly-local-ui.js',r=await fetch(origin+'/'+path,{cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200);const hash=createHash('sha256').update(Buffer.from(await r.arrayBuffer())).digest('hex');assert.equal(hash,manifest.get(path));
const browser=await chromium.launch({headless:true}),scenarios=[];
const configs=[{speed:'normal',id:33,width:1440,height:900,computer:true,reduced:false,reload:true},{speed:'fast',id:1,width:390,height:844,computer:true,reduced:false},{speed:'step',id:33,width:390,height:844,computer:true,reduced:true},{speed:'step',id:1,width:1440,height:900,computer:false,reduced:false}];
try{
 for(const cfg of configs){
  const deck=cfg.id===33?1:0,seed=Array.from({length:10000},(_,i)=>i+1).find(s=>shuffleDecks(s)[deck][0]===cfg.id);
  assert.ok(seed);
  const e=newEnvelope({mode:'Classic',seats:[{name:cfg.computer?'Computer':'Human',token:0,level:cfg.computer?'Medium':null},{name:'Opponent',token:1,level:cfg.computer?null:'Medium'}]},{seed,matchId:'manual-'+cfg.speed+'-'+cfg.computer,preferences:{sound:false,motion:cfg.reduced?'reduce':'system',speed:cfg.speed}});
  if(cfg.id===1)e.state.players[0].position=32;
  e.state=applyCommand(e.state,{matchId:e.state.matchId,actor:0,seq:0,kind:'roll',d1:1,d2:cfg.id===33?3:1});e.stats.commands=1;
  const fixture=restoreEnvelope(e);assert.equal(fixture.state.phase,'card');assert.equal(fixture.state.deck,cfg.id===33?'high-risk':'good-karma');
  const p=await browser.newPage({viewport:{width:cfg.width,height:cfg.height},reducedMotion:cfg.reduced?'reduce':'no-preference'}),errors=[],failures=[];
  p.on('pageerror',x=>errors.push(x.message));p.on('response',x=>{if(x.status()>=400&&/potopoly/.test(x.url()))failures.push(x.url());});await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
  await p.addInitScript(({key,save})=>{if(!sessionStorage.getItem('ptux03-manual-fixture')){localStorage.setItem(key,save);sessionStorage.setItem('ptux03-manual-fixture','1');}},{key:LOCAL_KEY,save:JSON.stringify(fixture)});
  const saved=()=>p.evaluate(key=>JSON.parse(localStorage.getItem(key)),LOCAL_KEY);
  const resume=async()=>{await p.waitForFunction(()=>!!document.querySelector('#pt-resume')&&!document.querySelector('#pt-resume').disabled,null,{timeout:60000});await p.locator('#pt-resume').click();};
  const card=async()=>{await p.waitForFunction(()=>{const d=document.querySelector('#pt-card-dialog'),a=document.querySelector('#pt-card-art');return d.open&&d.dataset.acknowledgement==='manual'&&a.complete&&a.naturalWidth>0;},null,{timeout:20000});assert.equal(await p.locator('#pt-card-title').textContent(),CARDS[cfg.id-1].title);assert.equal(await p.locator('#pt-card-continue').textContent(),'OK');assert.equal(await p.locator('#pt-card-continue').isEnabled(),true);assert.equal(await p.locator('#pt-card-dialog').getAttribute('data-controller'),cfg.computer?'computer':'human');return await p.locator('#pt-card-art').evaluate(a=>({width:a.naturalWidth,height:a.naturalHeight,visible:a.getBoundingClientRect().width>0}));};
  await p.goto(origin+'/games/potopoly/');await resume();
  if(cfg.speed==='step'&&cfg.computer)await p.locator('#pt-step').click();else if(!cfg.computer)await p.locator('#pt-actions button[data-kind="draw-card"]').click();
  const artwork=await card(),held=await saved();assert.equal(held.reveal,cfg.id);assert.equal(held.state.seq,2);assert.equal(held.state.lastCard,cfg.id);assert.ok(artwork.visible);
  if(cfg.id===33){assert.equal(held.state.pot,50);assert.deepEqual(held.state.potBills,[0,0,2,0,0,0]);}else assert.equal(held.state.players[0].cash,1542);
  const start=Date.now();await p.keyboard.press('Escape');await p.waitForTimeout(2200);const heldMs=Date.now()-start;assert.ok(heldMs>=2000);
  assert.equal(await p.locator('#pt-card-dialog').evaluate(d=>d.open),true,'card must remain modal beyond previous 1500ms timer');assert.deepEqual(await saved(),held,'no command or acknowledgement before OK');
  assert.equal(await p.locator('#pt-step').isDisabled(),true);
  if(cfg.reload){await p.reload();await resume();await card();assert.deepEqual(await saved(),held,'pending reveal restored without replay');await p.waitForTimeout(1700);assert.equal(await p.locator('#pt-card-dialog').evaluate(d=>d.open),true);assert.deepEqual(await saved(),held);}
  await p.locator('#pt-card-continue').click();await p.waitForFunction(key=>!document.querySelector('#pt-card-dialog').open&&JSON.parse(localStorage.getItem(key)).reveal===0,LOCAL_KEY,{timeout:15000});
  if(cfg.speed==='step'){assert.equal((await saved()).state.seq,2);if(cfg.computer)assert.equal(await p.locator('#pt-step').isEnabled(),true);}else await p.waitForFunction(key=>JSON.parse(localStorage.getItem(key)).state.seq>2,LOCAL_KEY,{timeout:15000});
  assert.deepEqual(errors,[]);assert.deepEqual(failures,[]);
  const summary={cfg,heldMs,artwork,sequenceHeld:true,escapeBlocked:true,reloadRestored:!!cfg.reload,explicitOK:true,resumed:true};scenarios.push(summary);console.log('PTUX03 manual acknowledgement PASS',JSON.stringify(summary));await p.close();
 }
 await writeFile(resolve(out,'CARD-BROWSER.json'),JSON.stringify({status:'PASS',origin,runtime:[{path,sha256:hash}],scenarios,productionMultiplayer:false},null,2)+'\n');
}finally{await browser.close();}
