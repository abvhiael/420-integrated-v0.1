import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile} from 'node:fs/promises';
const {GF9_BASE:base,GF9_COOKIE_NAME:name,GF9_COOKIES:raw}=process.env;
const cookies=raw.split(','),out='../../qualification/gf9-lifecycle',api=base+'/social-api/v1';
await mkdir(out,{recursive:true});const browser=await chromium.launch({headless:true}),metrics={local:[],online:[],rematches:[]};
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const read=async(p,id)=>{const r=await p.request.get(api+'/classic-sessions/'+id);assert.equal(r.status(),200);return (await r.json()).session;};
try{
 const context=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1366,height:768}}),page=await context.newPage(),errors=[];
 page.on('pageerror',e=>errors.push(e.message));
 await page.addInitScript(()=>{window.gfTiming=[];const native=window.setTimeout;window.setTimeout=function(cb,delay,...args){if(delay===1500&&typeof cb==='function'){const started=performance.now();return native.call(this,(...a)=>{window.gfTiming.push(performance.now()-started);cb(...a)},delay,...args);}return native.call(this,cb,delay,...args)};});
 await page.goto(base+'/games/go-fish/play');await page.getByLabel('Players',{exact:true}).selectOption('4');for(let i=1;i<4;i++)await page.getByLabel('Seat '+(i+1),{exact:true}).selectOption(['easy','medium','hard'][i-1]);await page.getByRole('button',{name:'Start local match'}).click();await page.locator('.gf-shell').waitFor();
 const cdp=await context.newCDPSession(page);await cdp.send('HeapProfiler.collectGarbage');const baseline=await cdp.send('Runtime.getHeapUsage');const started=Date.now();let actions=0;
 while(Date.now()-started<180000||actions<40){
  const frame=page.locator('.gf-local-frame'),phase=await frame.getAttribute('data-phase');
  if(phase!=='active'){await page.getByRole('button',{name:/^(Rematch|Next game)$/}).click();continue;}
  const turn=Number(await frame.getAttribute('data-turn')),revision=await frame.getAttribute('data-revision');
  if(turn===0){await page.locator('.gf-card-button:not([disabled])').first().click();await page.locator('.gf-seat:not(.gf-south) .gf-button:not([disabled])').first().click();await page.getByRole('button',{name:'Ask for rank',exact:true}).click();}else{for(let k=0;k<100;k++){if(await frame.getAttribute('data-revision')!==revision)break;await sleep(100);}assert.notEqual(await frame.getAttribute('data-revision'),revision,'bot stalled');}
  actions++;
 }
 const timing=await page.evaluate(()=>window.gfTiming);assert.ok(timing.length>=20);for(const ms of timing)assert.ok(ms>=1490&&ms<2500,'local bot pacing '+ms);assert.equal(errors.length,0,errors.join('\n'));assert.equal(await page.evaluate(()=>performance.getEntriesByType('navigation').length),1);await cdp.send('HeapProfiler.collectGarbage');const retained=await cdp.send('Runtime.getHeapUsage');assert.ok(retained.usedSize<baseline.usedSize+32*1024*1024,'browser heap growth');metrics.local={actions,elapsedMs:Date.now()-started,pacingMs:timing,baselineHeap:baseline.usedSize,retainedHeap:retained.usedSize};await page.screenshot({path:out+'/local-endurance.png'});await context.close();
 for(const n of [2,3,4]){
  const ctx=await browser.newContext({ignoreHTTPSErrors:true}),host=await ctx.newPage();await ctx.addCookies([{name,value:cookies[(n-2)*5],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);
  await host.goto(base+'/games/rooms/go-fish');const form=host.locator('[data-classic-room-create]');await form.waitFor();await form.locator('[name=seatCount]').selectOption(String(n));await form.locator('[name=visibility]').selectOption('public');await form.locator('[name=gfFormat]').selectOption('best-of-1');await form.getByRole('button',{name:'Create room'}).click();await host.waitForURL(/\/games\/rooms\/[0-9a-f-]{36}$/);
  for(let i=1;i<n;i++){await host.reload();const bot=host.locator('[data-classic-room-action="bot"][data-room-seat="'+i+'"]');await bot.locator('select[name=difficulty]').selectOption(['easy','medium','hard'][i-1]);const changed=host.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/change'));await bot.getByRole('button').click();assert.equal((await changed).status(),200);}
  let room=host.url().split('/').at(-1);
  for(let cycle=0;cycle<4;cycle++){
   const started=Date.now();await host.goto(base+'/games/rooms/'+room);await host.locator('[data-gf-room-start] button').click();await host.waitForURL(/\/games\/go-fish\/play\?session=/);const id=new URL(host.url()).searchParams.get('session');await host.locator('.gf-shell').waitFor();
   let state=await read(host,id);
   if(cycle===0){let bots=0;for(let i=0;i<60&&bots<4;i++){if(state.status!=='active')break;if(state.turnSeat===0){const v=state.privateView,[rank,suit]=v.hand[0].split(':'),target=v.sizes.findIndex((count,j)=>j!==0&&count>0);const r=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{requestId:crypto.randomUUID(),expectedSequence:state.sequence+1,action:'move',move:{type:'ask',revision:v.revision,rank,target}}});assert.equal(r.status(),200);state=(await r.json()).session;}else{const prior=state.sequence;const t=Date.now();for(let k=0;k<60&&state.sequence===prior;k++){await sleep(100);state=await read(host,id);}assert.equal(state.sequence,prior+1);const elapsed=Date.now()-t;assert.ok(elapsed<3500,'online bot stalled');metrics.online.push({n,elapsedMs:elapsed});bots++;}}assert.ok(bots>=4);}
   let ended;for(let i=0;i<20;i++){state=await read(host,id);const r=await host.request.post(api+'/classic-sessions/'+id+'/action',{data:{requestId:crypto.randomUUID(),expectedSequence:state.sequence+1,action:'resign'}});if(r.status()===200){ended=(await r.json()).session;break;}assert.equal(r.status(),409);}assert.equal(ended?.status,'resigned');
   if(cycle<3){const req={requestId:crypto.randomUUID()},path=api+'/classic-sessions/'+id+'/rematch';const r=await host.request.post(path,{data:req});assert.equal(r.status(),201);const next=(await r.json()).room;assert.notEqual(next.id,room);const dup=await host.request.post(path,{data:req});assert.equal(dup.status(),201);assert.equal((await dup.json()).room.id,next.id);room=next.id;}
   metrics.rematches.push({n,cycle,elapsedMs:Date.now()-started});
  }
  await ctx.close();console.log('GF9 LIFECYCLE PASS seats='+n);
 }
}finally{await browser.close();await writeFile(out+'/lifecycle.json',JSON.stringify(metrics,null,2));}
