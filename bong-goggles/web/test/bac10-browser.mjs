import assert from 'node:assert/strict';
import {chromium,firefox,webkit} from 'playwright';
const base=process.env.BAC10_BASE,root=base+'/games/baccarat/online/',api=base+'/social-api/v1/baccarat-tables',name=process.env.BAC10_COOKIE_NAME,cookies=process.env.BAC10_COOKIES.split(',');
const browsers=[],contexts=[],errors=[];
async function open(engine,i,viewport){const browser=await engine.launch({headless:true});browsers.push(browser);const c=await browser.newContext({viewport,ignoreHTTPSErrors:true});contexts.push(c);if(i!==null)await c.addCookies([{name,value:cookies[i],url:base+'/',httpOnly:true,secure:true,sameSite:'Lax'}]);const p=await c.newPage();p.on('pageerror',e=>errors.push(e.message));return p;}
const button=(p,name)=>p.getByRole('button',{name,exact:true});
const ready=p=>p.getByText('Connected · server authoritative',{exact:true}).waitFor({timeout:30000});
async function read(p,id){const r=await p.request.get(api+'/'+id);assert.equal(r.status(),200);return (await r.json()).table;}
async function poll(p,id,fn,label){const end=Date.now()+35000;let t;do{t=await read(p,id);if(fn(t)===true)return t;await p.waitForTimeout(650);}while(Date.now()<end);throw Error('Timed out '+label+' phase='+t.phase+' revision='+t.revision);}
async function press(p,id,label,type){for(let i=0;i<5;i++){await ready(p);const b=button(p,label);await b.waitFor({timeout:30000});const pending=p.waitForResponse(r=>r.url()===api+'/'+id+'/action'&&r.request().method()==='POST'&&r.request().postDataJSON()?.type===type,{timeout:30000});await b.click();const res=await pending;if(res.status()===200)return (await res.json()).table;assert.equal(res.status(),409);await p.waitForTimeout(2100);}throw Error('Command conflict '+type);}
async function create(p,rounds){await p.goto(root);await ready(p);await p.getByLabel('Visibility',{exact:true}).selectOption('public');await p.getByLabel('Seats',{exact:true}).selectOption('2');await p.getByLabel('Selection seconds',{exact:true}).selectOption('10');await p.getByLabel('Competition',{exact:true}).selectOption(String(rounds));await button(p,'Create table').click();await p.waitForURL(/\?table=/);await ready(p);return new URL(p.url()).searchParams.get('table');}
async function visit(p,id){await p.goto(root+'?table='+id);await ready(p);}
async function history(p,count){await button(p,'History and statistics').click();await p.getByRole('dialog',{name:'Baccarat history'}).getByText(count+' settled rounds loaded.',{exact:true}).waitFor({timeout:15000});const d=p.getByRole('dialog',{name:'Baccarat history'});for(const name of ['Bead Plate','Big Road','Big Eye Boy','Small Road','Cockroach Pig'])await d.getByRole('heading',{name,exact:true}).waitFor();return d;}
try{
 const local=await open(chromium,null,{width:1440,height:900});await local.goto(base+'/games/baccarat/');await local.emulateMedia({reducedMotion:'reduce'});
 await button(local,'Practice (no stake)').click();await button(local,'Next round').waitFor({timeout:30000});
 let d=await history(local,1);await button(d,'Replay round 1').click();assert.ok(await d.locator('.bac-replay-cards img').count()>=4);await button(d,'Close history').click();await local.reload();d=await history(local,1);await button(d,'Replay round 1').click();assert.ok(await d.locator('.bac-replay-cards img').count()>=4);await button(d,'Close history').click();
 console.log('BAC10_LOCAL_BROWSER_PASS persistent history, all five roads, replay');
 const a=await open(chromium,0,{width:1440,height:900}),b=await open(firefox,1,{width:1024,height:768}),c=await open(webkit,2,{width:390,height:844});
 let id=await create(a,2);await visit(b,id);await press(b,id,'Join table','join');
 for(const p of [a,b])await p.getByText('0 / 2 completed rounds · Waiting for all seats',{exact:true}).waitFor({timeout:15000});
 assert.equal((await read(a,id)).tournament.startingBalanceMinor,500000);assert.equal((await read(b,id)).tournament.standings[0].balanceMinor,500000);assert.equal(await a.locator('#reset').isVisible(),false);
 // Allow adequate selection and browser recovery time without waiting for a
 // human: use the real ten-second server deadlines, no fixture outcome writes.
 for(let round=1;round<=2;round++){
  await press(a,id,'Ready','ready');await press(b,id,'Ready','ready');
  await press(a,id,'Start synchronized round','start');
  await poll(b,id,t=>t.phase==='OPEN'&&t.round===round,'round open');
  // Abstain in both rounds to demonstrate equal final rank independent of RNG.
  const x=await poll(a,id,t=>t.phase==='SETTLED'&&t.round===round,'settlement');
  const y=await poll(b,id,t=>t.phase==='SETTLED'&&t.round===round,'peer settlement');assert.deepEqual(x.last,y.last);
  assert.equal(x.tournament.completedRounds,round);assert.equal(x.tournament.complete,round===2);
 }
 for(const p of [a,b]){
  await p.getByRole('heading',{name:'Final tournament results'}).waitFor({timeout:15000});await p.getByText('2 / 2 completed rounds · Final — equal balances share rank',{exact:true}).waitFor();
  assert.equal(await p.locator('#standings li').count(),2);assert.ok((await p.locator('#standings').innerText()).split('\n').filter(Boolean).every(s=>s.includes('Rank 1')&&s.includes('5,000.00 chips')));
  assert.equal(await p.locator('#start').isVisible(),false);
 }
 await visit(c,id);await c.getByRole('heading',{name:'Final tournament results'}).waitFor();assert.equal(await c.locator('#account').isVisible(),false);assert.ok(!(await c.locator('#standings').innerText()).includes('chips'));
 d=await history(c,2);await button(d,'Replay round 2').click();assert.ok(await d.locator('.bac-replay-cards img').count()>=4);assert.equal(await d.getByText(/Your selection:/).count(),0);await button(d,'Close history').click();
 d=await history(a,2);await button(d,'Replay round 2').click();await d.getByText(/Your selection: Abstain/).waitFor();await button(d,'Close history').click();
 await b.reload();await ready(b);await b.getByRole('heading',{name:'Final tournament results'}).waitFor();
 for(const p of [a,b,c])assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'active layout overflow');
 await press(a,id,'Close table and return to lobby','close');await a.waitForURL(root);await ready(a);await button(a,'Saved sessions').click();await button(a,'Open tournament '+id.slice(0,8)).click();await ready(a);await a.getByRole('heading',{name:'Final tournament results'}).waitFor();d=await history(a,2);await button(d,'Close history').click();
 console.log('BAC10_TOURNAMENT_BROWSER_PASS complete two-round competition, equal ranks, persistent result and closed-session replay, spectator privacy');
 const regular=await create(a,0);assert.equal((await read(a,regular)).tournament,undefined);d=await history(a,0);await button(d,'Close history').click();
 assert.deepEqual(errors,[]);console.log('BAC10_BROWSER_PASS local and authenticated cross-engine history and fixed-round tournament');
}catch(e){for(const [i,c] of contexts.entries())for(const p of c.pages())try{console.error('BAC10 browser '+i+' '+new URL(p.url()).pathname+' '+(await p.locator('body').innerText({timeout:1000})).slice(0,1800))}catch{}throw e;}finally{for(const b of browsers)await b.close();}
