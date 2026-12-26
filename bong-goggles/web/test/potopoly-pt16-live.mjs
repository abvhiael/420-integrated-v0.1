import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {readFile,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
const evidence=new URL('../../../qualification/pt16-live/',import.meta.url),report=JSON.parse(await readFile(new URL('PACKAGE.json',evidence)));
const origin=process.env.PT16_ORIGIN??'https://bonggoggles.420integrated.org';
const sha=b=>createHash('sha256').update(b).digest('hex');
const browser=await chromium.launch({headless:true}),scenarios=[],assets=[],runtime=[];
try{
 if(!process.env.PT16_ORIGIN){
  for(const x of [...report.assets.map(a=>({...a,path:'assets/games/potopoly/'+a.name})),...report.runtime]){
   const u=origin+'/'+x.path;
   const r=await fetch(u,{cache:'no-store',redirect:'follow',signal:AbortSignal.timeout(30000)});
   assert.equal(r.status,200,u);assert.equal(new URL(r.url).origin,origin);let bytes=Buffer.from(await r.arrayBuffer());
   if(x.path.endsWith('.html')&&sha(bytes)!==x.sha256){
    // Pages may inject its project-owned analytics beacon into HTML. Remove only the recognized injected script.
    const html=bytes.toString('utf8').replace(/<script\s+defer\s+src="https:\/\/static\.cloudflareinsights\.com\/beacon\.min\.js[^"]*"[^>]*><\/script>/g,'');
    bytes=Buffer.from(html);
   }
   assert.equal(sha(bytes),x.sha256,x.path);(x.path.startsWith('assets/')?assets:runtime).push(x.path);
  }
 }
 for(const viewport of [{width:1440,height:900},{width:390,height:844}]){
  const p=await browser.newPage({viewport,reducedMotion:'reduce'}),errors=[],missing=[],socialRequests=[];
  p.on('pageerror',e=>errors.push(e.message));
  p.on('response',r=>{if(r.status()>=400&&/\/assets\/games\/potopoly\/|\/core\/potopoly-/.test(r.url()))missing.push(r.url());});
  p.on('requestfailed',r=>{if(/\/assets\/games\/potopoly\/|\/core\/potopoly-/.test(r.url()))missing.push(r.url());});
  p.on('request',r=>{if(r.url().includes('/social-api/'))socialRequests.push(r.url());});
  await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
  await p.addInitScript(()=>{let seq=[197,0,1,123],seed=279;const real=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){if(seq.length)a[0]=seq.shift();else{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;a[0]=seed>>>0;}return a;}return real(a);};});
  p.on('dialog',d=>d.accept());
  await p.goto(origin+'/games/potopoly/');
  await p.waitForFunction(()=>!document.querySelector('#pt-start').disabled,null,{timeout:60000});
  await p.locator('#pt-count').selectOption('2');
  await p.getByLabel('Player 2 controller').selectOption('Human');
  await p.locator('#pt-speed').selectOption('step');
  await p.locator('#pt-start').click();
  const roll=p.locator('#pt-actions button[data-kind="roll"]');await roll.click();
  await p.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.faces==='1,2'&&document.querySelector('#pt-dice-canvas').dataset.rolling==='false');
  const buy=p.locator('#pt-actions button[data-kind="buy"]');await buy.click();
  const before=await p.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1')).state);
  assert.equal(before.seq,2);assert.equal(before.assets[3].owner,0);
  await p.reload();await p.waitForFunction(()=>!document.querySelector('#pt-resume').disabled,null,{timeout:60000});await p.locator('#pt-resume').click();
  assert.deepEqual(await p.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1')).state),before);
  await p.locator('#pt-rules').click();assert.ok(await p.locator('#pt-rule-dialog').evaluate(e=>e.open));await p.locator('#pt-close').click();
  assert.deepEqual(errors,[]);assert.deepEqual(missing,[]);assert.deepEqual(socialRequests,[]);
  assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));
  scenarios.push({viewport,commands:before.seq,property:3,recovery:true,rules:true,walletFree:true,errors,missing,socialRequests});await p.close();
 }
 const result={status:'PASS',origin,assets,runtime,scenarios,productionMultiplayer:false};
 await writeFile(new URL(process.env.PT16_ORIGIN?'STAGED-BROWSER.json':'PUBLIC.json',evidence),JSON.stringify(result,null,2)+'\n');
 console.log('PT16 live/package PASS',assets.length,runtime.length,scenarios.length);
}finally{await browser.close();}
