import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chooseComputerCommand} from '../core/five-hundred-ai.js';
const root=resolve(import.meta.dirname,'..'),dist=resolve(process.env.FH04_DIST||resolve(root,'dist')),out=resolve(process.env.FH04_EVIDENCE||resolve(root,'../../qualification/fh04/browser'));
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'};
const html='<!doctype html><html lang="en-CA"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/core/five-hundred-table.css"></head><body><main id="fh-app"></main><script type="module" src="/__fh04.js"></script></body></html>';
const fixture=String.raw`import {mountFiveHundred} from '/core/five-hundred-table.js';
import {newFixtureMatch} from '/core/five-hundred-engine.js';
const query=new URL(location.href).searchParams,level=query.get('level'),seed=Number(query.get('seed'));
let x=seed*101;const rng=()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)/4294967296;};
const m=newFixtureMatch(seed,seed%4),events=[];
const wrapped={snapshot:()=>m.snapshot(),project:seat=>m.project(seat),apply:c=>{const before=m.snapshot();const after=m.apply(c);events.push({seat:c.seat,kind:c.kind,version:c.version,phase:before.phase,after:after.phase,turn:after.turn,at:performance.now(),completed:after.history.length>before.history.length&&after.dealNumber===before.dealNumber});return after;}};
window.fh04Test={view:()=>{const s=m.snapshot();return {phase:s.phase,turn:s.turn,version:s.version,scores:s.scores,winner:s.winner,historyLength:s.history.length,human:m.project(0)};},events};
mountFiveHundred(document.querySelector('#fh-app'),{match:wrapped,mode:'single',difficulty:level,computerRng:rng});
`;
const server=createServer(async(req,res)=>{try{const path=decodeURIComponent(new URL(req.url,'http://localhost').pathname);let data;if(path==='/__fh04.html')data=html;else if(path==='/__fh04.js')data=fixture;else{const p=resolve(dist,'.'+path);if(!p.startsWith(dist+sep))throw Error('path');data=await readFile(p);}res.writeHead(200,{'Content-Type':mime[extname(path)]||'application/octet-stream','Content-Security-Policy':"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'",'Cache-Control':'no-store'});res.end(data);}catch{res.statusCode=404;res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port;
let browser;const results=[];
const action=(p,a)=>p.locator('[data-action="'+a+'"]');
async function open(width,height,path){
 const p=await browser.newPage({viewport:{width,height},hasTouch:width<=600,reducedMotion:'reduce'}),errors=[];
 p.on('pageerror',e=>errors.push(e.message));p.on('response',r=>{if(r.status()>=400)errors.push('HTTP '+r.status()+' '+r.url());});p.on('console',m=>{if(m.type()==='error')errors.push(m.text());});
 await p.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():(errors.push('external '+r.request().url()),r.abort()));
 await p.addInitScript(()=>{window.fh04DOM={holds:[],turns:[],leaks:[]};let held=null,bot=null;
 new MutationObserver(()=>{const shell=document.querySelector('.fh-shell');if(!shell)return;const now=performance.now(),hold=!!document.querySelector('[data-hold]'),version=Number(shell.dataset.version),seat=Number(shell.dataset.turn),isBot=!!document.querySelector('[data-bot-turn]');
 if(hold&&held===null)held=now;else if(!hold&&held!==null){window.fh04DOM.holds.push(now-held);held=null;}
 if(bot&&(!isBot||bot.version!==version)){if(version>bot.version)window.fh04DOM.turns.push({version:bot.version,seat:bot.seat,duration:now-bot.at});bot=null;}
 if(isBot&&!bot)bot={version,seat,at:now};
 if(shell.dataset.mode==='single'&&seat>0&&document.querySelector('[data-card]'))window.fh04DOM.leaks.push(version);
 }).observe(document,{subtree:true,childList:true});
 });
 await p.goto(origin+path);await p.locator('.fh-shell').waitFor();return {p,errors};
}
async function replay(level,seed,width,height){
 const {p,errors}=await open(width,height,'/__fh04.html?level='+level+'&seed='+seed);
 let human=0,steps=0;const phases=new Set();await p.screenshot({path:resolve(out,level+'-initial.jpg'),type:'jpeg',quality:70,fullPage:true});
 for(;steps<3000;steps++){
  await p.waitForFunction(()=>{const x=document.querySelector('.fh-shell');return x&&!document.querySelector('[data-hold]')&&(x.dataset.turn==='0'||['hand-complete','match-complete'].includes(x.dataset.phase));},{},{timeout:30000});
  const s=await p.evaluate(()=>window.fh04Test.view());phases.add(s.phase);
  assert.equal(await p.locator('.fh-shell').getAttribute('data-version'),String(s.version));
  if(s.phase==='match-complete'){assert.ok(s.scores[s.winner]>=1000);break;}
  if(s.phase==='hand-complete'){await action(p,'advance').click();continue;}
  assert.equal(s.turn,0);
  assert.equal(await p.locator('[data-card]').count(),0);await action(p,'reveal').click();
  assert.deepEqual(await p.locator('[data-card]').evaluateAll(xs=>xs.map(x=>x.dataset.card)),s.human.hand);
  assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
  const c=chooseComputerCommand(s.human,'hard',()=>.5);
  if(c.kind==='bid'){if(c.contract==='pass')await action(p,'pass').click();else{await p.locator('#fh-bid-choice').selectOption(c.contract);await action(p,'bid').click();}}
  else if(c.kind==='discard'||c.kind==='exchange'){for(const card of c.cards??[c.card])await p.locator('[data-card="'+card+'"]').click();await action(p,'confirm').click();}
  else if(c.kind==='play'){await p.locator('[data-card="'+c.card+'"]').click();if(c.nominate)await p.locator('#fh-nomination').selectOption(c.nominate);await action(p,'confirm').click();}
  else assert.fail('unexpected human action '+c.kind);human++;
 }
 const s=await p.evaluate(()=>window.fh04Test.view());assert.equal(s.phase,'match-complete',level);
 const {events,dom}=await p.evaluate(()=>({events:window.fh04Test.events,dom:window.fh04DOM}));
 const botEvents=events.filter(x=>x.seat>0&&x.kind!=='advance');assert.ok(botEvents.length>0&&human>0);
 assert.equal(dom.leaks.length,0);assert.equal(dom.turns.length,botEvents.length);assert.ok(dom.turns.every(x=>x.duration>=500),JSON.stringify(dom.turns.filter(x=>x.duration<500)));
 const holds=events.filter(x=>x.completed).length;assert.equal(dom.holds.length,holds);assert.ok(dom.holds.every(x=>x>=1000));
 assert.deepEqual(errors,[]);await p.screenshot({path:resolve(out,level+'-complete.jpg'),type:'jpeg',quality:70,fullPage:true});
 const result={level,seed,width,height,humanCommands:human,computerCommands:botEvents.length,commands:events.length,scores:s.scores,winner:s.winner,holds,minHold:Math.min(...dom.holds),minComputerDelay:Math.min(...dom.turns.map(x=>x.duration)),privacyLeaks:dom.leaks.length,phases:[...new Set(events.map(x=>x.phase)),'match-complete']};
 await p.close();console.log(JSON.stringify(result));return result;
}
try{
 browser=await chromium.launch();
 const boot=await open(390,844,'/core/five-hundred-table.html');await action(boot.p,'settings').click();assert.equal(await boot.p.locator('#fh-mode').inputValue(),'single');assert.equal(await boot.p.locator('#fh-difficulty').inputValue(),'medium');await boot.p.locator('#fh-mode').selectOption('human');boot.p.on('dialog',d=>d.accept());await boot.p.locator('#fh-settings button[type=submit]').click();assert.equal(await boot.p.locator('.fh-shell').getAttribute('data-mode'),'human');await action(boot.p,'settings').click();await boot.p.locator('#fh-mode').selectOption('single');await boot.p.locator('#fh-difficulty').selectOption('hard');await boot.p.locator('#fh-settings button[type=submit]').click();assert.equal(await boot.p.locator('.fh-shell').getAttribute('data-difficulty'),'hard');assert.deepEqual(boot.errors,[]);await boot.p.close();
 // Parallel browser contexts: same real scheduler, never accelerate the 500/1000 ms clocks.
 results.push(...await Promise.all([replay('easy',29,1440,900),replay('medium',29,768,1024),replay('hard',16,390,844)]));
 await writeFile(resolve(out,'BROWSER.json'),JSON.stringify({browser:'Chromium',results,modeAndDifficultySelection:true},null,2)+'\n');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
