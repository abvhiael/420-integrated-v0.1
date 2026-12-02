import {chromium} from 'playwright';import {createServer} from 'node:http';import {readFile} from 'node:fs/promises';import {resolve} from 'node:path';import assert from 'node:assert/strict';
const root=resolve(import.meta.dirname,'..');
const server=createServer(async(req,res)=>{try{if(req.url==='/'){res.setHeader('Content-Type','text/html');res.end('<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><main id="board"></main>');return;}if(!/^\/(core\/backgammon-(interactive|board|gameplay)\.js|assets\/games\/backgammon\/[a-z0-9-]+\.png)$/.test(req.url)){res.writeHead(404).end();return;}res.setHeader('Content-Type',req.url.endsWith('.js')?'text/javascript':'image/png');res.end(await readFile(root+req.url));}catch{res.writeHead(500).end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));let browser;
try{browser=await chromium.launch({headless:true});for(const width of [1366,768,390])for(const seat of [0,1]){
 const page=await browser.newPage({viewport:{width,height:900}});const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.goto('http://127.0.0.1:'+server.address().port);
 await page.evaluate(async seat=>{const {mountBackgammonGameplay}=await import('/core/backgammon-gameplay.js');const points=Array(24).fill(0),from=seat?18:5,to=seat?19:4;points[5]=15;points[18]=-15;window.v={position:{points,bar:[0,0],off:[0,0]},dice:[1,2],phase:'move',turn:seat,cube:{value:1,owner:-1,offer:-1},crawford:false,game:1,target:5,rollNumber:1,scores:[0,0],results:[]};window.a={type:'move',move:{from,to,die:1}};window.sent=[];window.ctrl=mountBackgammonGameplay(document.querySelector('#board'),{view:v,legal:[a],seat,sequence:1,submitAction:(a,s)=>{sent.push([a,s]);}});},seat);
 assert.equal(await page.locator('.bg-gameplay__player').count(),2);
 assert.match(await page.locator('.bg-gameplay__match').innerText(),/Match to 5/);
 const from=seat?18:5,to=seat?19:4;
 await page.locator('[data-bg-control="'+from+'"]').click();assert.equal(await page.locator('[data-bg-hit="'+to+'"]').count(),1);
 await page.locator('[data-bg-control="'+to+'"]').click();await page.waitForFunction(()=>sent.length===1);assert.deepEqual(await page.evaluate(()=>sent),[[{type:'move',move:{from,to,die:1}},1]]);
 assert.ok(await page.locator('[data-bg-control="'+from+'"]').isDisabled());
 assert.equal(await page.evaluate(()=>ctrl.update({view:v,legal:[a],sequence:1})),false);
 await page.evaluate(()=>{const m=a.move;v.position.points[m.from]-=v.turn===0?1:-1;v.position.points[m.to]+=v.turn===0?1:-1;v.phase='roll';v.dice=[0,0];ctrl.update({view:v,legal:[{type:'roll'},{type:'double'}],sequence:2});});
 await page.locator('[data-bg-command="roll"]').focus();await page.keyboard.press('Enter');await page.waitForFunction(()=>sent.length===2);assert.deepEqual(await page.evaluate(()=>sent[1]),[{type:'roll'},2]);
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);assert.deepEqual(errors,[]);
 await page.screenshot({path:'backgammon-frontend-gameplay-'+width+'-seat'+seat+'.png'});await page.close();
}}finally{await browser?.close();await new Promise(r=>server.close(r));}
