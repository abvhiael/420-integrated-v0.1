import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const dist=resolve(import.meta.dirname,'../dist'),out=resolve(import.meta.dirname,'../qualification/hr5-rematch');
await mkdir(out,{recursive:true});
const server=createServer(async(req,res)=>{try{let p=resolve(dist,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname));if(!p.startsWith(dist+sep))throw Error();if(!extname(p))p=resolve(dist,'index.html');const data=await readFile(p);res.writeHead(200,{'Content-Type':{'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json'}[extname(p)]||'application/octet-stream'});res.end(data)}catch{res.writeHead(404);res.end()}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;let browser;
try{
 browser=await chromium.launch();
 const page=await browser.newPage({viewport:{width:1440,height:900}});
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());
 await page.goto(origin+'/games/hearts/play');
 await page.getByRole('button',{name:'Start local match'}).waitFor();
 await page.evaluate(async()=>{
  const {createMatch,applyAction,legalCards}=await import('/core/hearts-engine.js');
  const config={players:4,target:50,seed:42,dealer:3},levels=['human','easy','medium','hard'],journal=[];
  let s=createMatch(config);
  function step(seat,action){action={...action,revision:s.revision};s=applyAction(s,seat,action);journal.push({seat,action})}
  // Prepare a valid near-terminal save by executing the actual engine, not fabricated scores.
  while(s.phase!=='complete'){
   if(s.phase==='pass'){for(let i=0;i<4;i++)step(i,{type:'pass',cards:s.hands[i].slice(0,3)})}
   else if(s.phase==='play')step(s.turn,{type:'play',card:legalCards(s,s.turn)[0]});
   else step(0,{type:'next-round',seed:42+s.round});
   if(journal.length>10000)throw Error('Fixture failed to terminate');
  }
  journal.pop();localStorage.setItem('bonggoggles.hearts.local.v1',JSON.stringify({version:1,config,levels:['human','human','human','human'],journal}));
 });
 await page.reload();
 const frame=page.locator('.hr-local-game');await frame.waitFor();
 const old=await page.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.hearts.local.v1')));
 await page.getByRole('button',{name:'Reveal hand'}).click();
 assert.equal(await page.locator('.hr-hand button:not([disabled])').count(),1);
 await page.locator('.hr-hand button:not([disabled])').click();
 await page.getByRole('button',{name:'Rematch',exact:true}).waitFor();
 assert.equal(await frame.getAttribute('data-phase'),'complete');
 await page.screenshot({path:resolve(out,'completed.png')});
 await page.getByRole('button',{name:'Rematch',exact:true}).click();
 await page.getByRole('heading',{name:'Private handoff'}).waitFor();
 assert.equal(await frame.getAttribute('data-phase'),'pass');
 assert.equal(await frame.getAttribute('data-revision'),'0');
 assert.equal(await page.locator('[data-card]').count(),0);
 const fresh=await page.evaluate(()=>JSON.parse(localStorage.getItem('bonggoggles.hearts.local.v1')));
 assert.deepEqual(fresh.levels,old.levels);assert.equal(fresh.config.target,old.config.target);
 assert.equal(fresh.config.dealer,(old.config.dealer+1)%4);assert.deepEqual(fresh.journal,[]);
 await page.getByRole('button',{name:'Reveal hand'}).click();
 assert.equal(await page.locator('.hr-hand [data-card]').count(),13);
 for(let i=0;i<3;i++)await page.locator('.hr-hand [data-card]').nth(i).click();
 await page.getByRole('button',{name:'Pass selected cards'}).click();
 assert.equal(await frame.getAttribute('data-revision'),'1');
 await page.reload();await page.getByRole('heading',{name:'Private handoff'}).waitFor();
 assert.equal(await frame.getAttribute('data-revision'),'1');assert.equal(await page.locator('[data-card]').count(),0);
 await page.screenshot({path:resolve(out,'rematch.png')});
 assert.deepEqual(errors,[]);
 await writeFile(resolve(out,'report.json'),JSON.stringify({terminalAction:true,rematch:true,resetRevision:true,resetJournal:true,rotatedDealer:true,retainedConfiguration:true,newPass:true,reloadRecovery:true,privateHandoff:true},null,2));
 console.log('HR-5 focused end-to-end rematch passed');
}finally{await browser?.close();await new Promise(r=>server.close(r))}
