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
  const p=await browser.newPage({viewport,reducedMotion:'reduce'}),errors=[],missing=[],socialRequests=[],cancelled=[],httpFailures=[],pending=new Set(),recovered=[];
  let phase='initial-navigation';
  const relevant=u=>/\/assets\/games\/potopoly\/|\/core\/potopoly-/.test(u);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('request',r=>{if(relevant(r.url()))pending.add(r);});
  p.on('requestfinished',r=>pending.delete(r));
  p.on('response',r=>{if(r.status()>=400&&relevant(r.url()))httpFailures.push({url:r.url(),status:r.status(),phase});});
  p.on('requestfailed',r=>{
   pending.delete(r);
   if(!relevant(r.url()))return;
   const failure={url:r.url(),type:r.resourceType(),reason:r.failure()?.errorText,phase};
   if(failure.type==='image'&&failure.reason==='net::ERR_ABORTED'&&['resize-setup','start','roll','buy','reload','resume'].includes(phase))cancelled.push(failure);
   else missing.push(failure);
  });
  // Wait for the currently mounted visible/setup images to decode before
  // deliberately replacing their DOM or reloading. No arbitrary sleep.
  async function settleImages(selector){
   await p.locator(selector).evaluateAll(async imgs=>{await Promise.all(imgs.filter(x=>x.getAttribute('src')).map(async img=>{await img.decode();if(!img.naturalWidth)throw Error('Image did not decode: '+img.src);}));});
   await p.waitForFunction(()=>[...document.querySelectorAll('#pt-setup-seats img[src],#pt-players img[src]')].every(i=>i.complete&&i.naturalWidth>0));
  }
  p.on('request',r=>{if(r.url().includes('/social-api/'))socialRequests.push(r.url());});
  await p.route('https://static.cloudflareinsights.com/**',r=>r.abort());
  await p.addInitScript(()=>{let seq=[197,0,1,123],seed=279;const real=crypto.getRandomValues.bind(crypto);crypto.getRandomValues=a=>{if(a instanceof Uint32Array&&a.length===1){if(seq.length)a[0]=seq.shift();else{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;a[0]=seed>>>0;}return a;}return real(a);};});
  p.on('dialog',d=>d.accept());
  await p.goto(origin+'/games/potopoly/');
  await p.waitForFunction(()=>!document.querySelector('#pt-start').disabled,null,{timeout:60000});
  await settleImages('#pt-setup-seats img');
  phase='resize-setup';await p.locator('#pt-count').selectOption('2');
  await settleImages('#pt-setup-seats img');
  await p.getByLabel('Player 2 controller').selectOption('Human');
  await p.locator('#pt-speed').selectOption('step');
  phase='start';await p.locator('#pt-start').click();
  await settleImages('#pt-players img');
  const roll=p.locator('#pt-actions button[data-kind="roll"]');phase='roll';await roll.click();
  await p.waitForFunction(()=>document.querySelector('#pt-dice-canvas').dataset.faces==='1,2'&&document.querySelector('#pt-dice-canvas').dataset.rolling==='false');
  const buy=p.locator('#pt-actions button[data-kind="buy"]');phase='buy';await buy.click();
  const before=await p.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1')).state);
  assert.equal(before.seq,2);assert.equal(before.assets[23].owner,0);
  await settleImages('#pt-players img');
  phase='reload';await p.reload();await p.waitForFunction(()=>!document.querySelector('#pt-resume').disabled,null,{timeout:60000});
  await settleImages('#pt-setup-seats img');phase='resume';await p.locator('#pt-resume').click();await settleImages('#pt-players img');
  assert.deepEqual(await p.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.potopoly.local.v1')).state),before);
  await p.locator('#pt-rules').click();assert.ok(await p.locator('#pt-rule-dialog').evaluate(e=>e.open));await p.locator('#pt-close').click();
  phase='settled';
  // A cancelled image is not silently ignored: require exact manifest bytes,
  // HTTP 200 and successful browser decode independently for every URL.
  // Genuine HTTP errors, script failures and non-lifecycle aborts still fail.
  for(const u of new Set(cancelled.map(x=>x.url))){
   const name=new URL(u).pathname.replace('/assets/games/potopoly/',''),asset=report.assets.find(x=>x.name===name);
   assert.ok(asset,'aborted unmanifested image '+u);
   const r=await p.request.get(u,{failOnStatusCode:true});assert.equal(r.status(),200);assert.equal(sha(await r.body()),asset.sha256,u);
   await p.evaluate(async u=>{const image=new Image();image.src=u;await image.decode();if(!image.naturalWidth)throw Error('Failed image decode '+u);},u);
   recovered.push({url:u,sha256:asset.sha256,decoded:true});
  }
  assert.deepEqual(errors,[]);assert.deepEqual(httpFailures,[]);assert.deepEqual(missing,[]);assert.deepEqual(socialRequests,[]);
  console.log('PT16 image lifecycle',JSON.stringify({viewport,cancelled,recovered,httpFailures,missing}));
  assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2));
  scenarios.push({viewport,commands:before.seq,property:23,recovery:true,rules:true,walletFree:true,errors,missing,socialRequests,cancelled,recovered,httpFailures});await p.close();
 }
 const result={status:'PASS',origin,assets,runtime,scenarios,productionMultiplayer:false};
 await writeFile(new URL(process.env.PT16_ORIGIN?'STAGED-BROWSER.json':'PUBLIC.json',evidence),JSON.stringify(result,null,2)+'\n');
 console.log('PT16 live/package PASS',assets.length,runtime.length,scenarios.length);
}finally{await browser.close();}
