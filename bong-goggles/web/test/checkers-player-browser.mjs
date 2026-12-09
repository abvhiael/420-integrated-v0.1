import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {chromium} from 'playwright';
import {checkersPreviewState} from '../core/checkers-board.js';
const root=resolve(import.meta.dirname,'..','dist');
const id='40000000-4444-4444-8444-444444444444',roomId='50000000-5555-4555-8555-555555555555',actor='60000000-6666-4666-8666-666666666666';
const env=data=>({onChain:false,wager:false,rewards:false,...data});
const types={'.css':'text/css','.js':'text/javascript','.webp':'image/webp','.png':'image/png'};
const server=createServer(async(req,res)=>{
 try{
 const p=new URL(req.url,'http://localhost').pathname;
 if(p==='/games/checkers/play'){res.writeHead(200,{'Content-Type':'text/html'});res.end('<!doctype html><html lang="en"><meta name="viewport" content="width=device-width,initial-scale=1"><link rel="stylesheet" href="/checkers.css"><main class="ck-foundation"><div class="ck-art-preview"><div data-ck-preview></div></div></main></html>');return;}
 const file=resolve(root,'.'+p);if(!file.startsWith(root+sep))throw Error('path');
 const data=await readFile(file);res.writeHead(200,{'Content-Type':types[extname(file)]??'application/octet-stream'});res.end(data);
 }catch{res.writeHead(404);res.end();}
});
let browser;
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 const origin='http://127.0.0.1:'+server.address().port;
 browser=await chromium.launch({headless:true,args:['--no-sandbox']});
 for(const width of [390,768,1366]){
 const page=await browser.newPage({viewport:{width,height:900},hasTouch:width<500});
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 let view={...checkersPreviewState(),board:Array.from({length:64},(_,i)=>i===17?'b':i===26?'r':i===62?'R':'')},sequence=1,history=[],reason='',online=true,authorized=true,bot=false,rematches=0,incoming=false,difficulty='hard',submitted=[],commands=new Map(),retryCount=0,loseNextAck=true,outage=false;
 const snapshot=()=>({id,roomId,gameId:'checkers',seatCount:2,viewerSeat:0,sequence,status:view.phase==='active'?'active':'finished',turnSeat:view.turn===null?null:['black','red'].indexOf(view.turn),winnerSeat:view.winner===null?null:['black','red'].indexOf(view.winner),privateView:view});
 await page.route('**/social-api/**',async route=>{
 const p=new URL(route.request().url()).pathname,method=route.request().method();
 const send=(data,status=200)=>route.fulfill({status,contentType:'application/json',body:JSON.stringify(data)});
 if(!authorized)return send({},401);
 if(outage)return send({},503);
 if(p.endsWith('/v1/me'))return send({walletRequired:false,profile:{subject:actor,displayName:'Black player'}});
 if(p.endsWith('/checkers-actions'))return send(env({sequence,actions:view.phase==='finished'?[]:view.turn==='black'?[{type:'move',from:17,to:35},{type:'move-offer-draw',from:17,to:35},{type:'resign'},...(incoming?[{type:'accept-draw'}]:[])]:[{type:'resign'}]}));
 if(p.endsWith('/checkers-players'))return send(env({sequence,players:[{seat:0,kind:'human',name:'Black player'},(bot?{seat:1,kind:'bot',name:'Computer',difficulty}:{seat:1,kind:'human',name:'Red opponent'})]}));
 if(p.endsWith('/checkers-history'))return send(env({sequence,moves:history,reason}));
 if(p.endsWith('/presence'))return send(env({playable:false,presence:{roomId,leaseSeconds:20,seats:[{seat:0,online:true},...(bot?[]:[{seat:1,online}])]}}));
 if(p.endsWith('/rematch')&&method==='POST'){
 assert.equal(view.phase,'finished');assert.match(route.request().postDataJSON().requestId,/^[0-9a-f-]{36}$/);rematches++;
 return send(env({playable:false,room:{id:roomId,host:actor,gameId:'checkers',seatCount:2,visibility:'private',status:'ready',revision:2,seats:[{index:0,controller:'human',subject:actor,team:0},{index:1,controller:'bot',difficulty:'hard',team:1}],invites:[]}}),201);
 }
 if(p.endsWith('/action')&&method==='POST'){
 const body=route.request().postDataJSON();
 assert.match(body.requestId,/^[0-9a-f-]{36}$/);
 const prior=commands.get(body.requestId);
 if(prior){
  assert.deepEqual(body,prior.body,'Retries must preserve the entire command');
  retryCount++;
  return send(env({session:snapshot(),acknowledgement:{requestId:body.requestId,sequence:prior.sequence}}));
 }
 assert.equal(body.expectedSequence,sequence+1);
 assert.ok(['move','resign'].includes(body.action));
 if(body.action==='resign')assert.equal('move' in body,false);
 const m=body.action==='resign'?{type:'resign'}:body.move;
 assert.ok(m);if(body.action==='move')assert.notEqual(m.type,'resign');
 submitted.push(m.type);sequence++;history.push({sequence,seat:0,...m});
 commands.set(body.requestId,{body,sequence});
 if(m.type==='resign'){view={...view,revision:view.revision+1,phase:'finished',turn:null,winner:'red'};reason='resignation';}
 else if(m.type==='accept-draw'){assert.ok(incoming);view={...view,revision:view.revision+1,phase:'finished',turn:null,winner:null};reason='agreement';}
 else{assert.ok(['move','move-offer-draw'].includes(m.type));incoming=false;view={...view,revision:view.revision+1,turn:'red',board:view.board.map((p,i)=>i===17||i===26?'':i===35?'b':p)};}
 // Simulate a committed mutation whose response is lost. The next POST
 // must replay the same command without applying it a second time.
 if(loseNextAck){loseNextAck=false;return send({},503);}
 return send(env({session:snapshot(),acknowledgement:{requestId:body.requestId,sequence:body.expectedSequence}}));
 }
 if(p.endsWith('/'+id))return send(env({session:snapshot()}));
 return send({},404);
 });
 await page.goto(origin+'/games/checkers/play?session='+id);
 await page.evaluate(async()=>{const m=await import('/core/checkers-runtime.js');window.ck=m.createCheckersRuntime({enabled:true});ck.bind(document.querySelector('main'));ck.refresh();});
 await page.getByText('Red opponent',{exact:true}).waitFor();
 assert.match(await page.locator('[data-ck-color=red]').innerText(),/Connected/);
 assert.ok(await page.locator('.ck-board-svg').evaluate(n=>n.getBoundingClientRect().width<=innerWidth));
 await page.getByRole('button',{name:'Offer draw with next completed move'}).click();
 await page.locator('[data-ck-square="17"]').click();await page.locator('[data-ck-square="35"]').click();
 await page.locator('[data-ck-piece-square="35"]').waitFor();
 await page.getByText('Red opponent',{exact:true}).waitFor();
 assert.match(await page.locator('[data-ck-color=red]').innerText(),/To move/);
 outage=true;await page.evaluate(()=>ck.refresh());
 await page.getByText(/Connection interrupted/).waitFor();
 assert.equal(await page.locator('[data-ck-piece-square="35"]').count(),1);
 assert.equal(await page.getByRole('button',{name:'Resign',exact:true}).isDisabled(),true);
 assert.ok(page.url().endsWith('/games/checkers/play?session='+id));
 outage=false;await page.getByText('Authenticated match',{exact:true}).waitFor({timeout:20000});
 assert.equal(retryCount,1);assert.equal(sequence,2);assert.equal(history.length,1);assert.deepEqual(submitted,['move-offer-draw']);
 await page.getByText('Move history',{exact:true}).click();
 assert.match(await page.locator('[data-ck-history]').innerText(),/offers draw/);
 online=false;await page.evaluate(()=>ck.refresh());
 await page.locator('[data-ck-color=red]').getByText(/Disconnected/).waitFor({timeout:15000});
 page.once('dialog',d=>d.dismiss());await page.getByRole('button',{name:'Resign',exact:true}).click();assert.notEqual(submitted.at(-1),'resign');assert.equal(view.phase,'active');
 page.once('dialog',d=>d.accept());await page.getByRole('button',{name:'Resign',exact:true}).click();
 await page.getByRole('button',{name:'Request rematch'}).waitFor();
 outage=true;await page.evaluate(()=>ck.refresh());await page.getByText(/Connection interrupted/).waitFor();
 assert.match(await page.locator('[data-ck-controls]').innerText(),/red wins/);
 assert.equal(await page.getByRole('button',{name:'Request rematch'}).isDisabled(),true);
 outage=false;await page.getByText('Authenticated match',{exact:true}).waitFor({timeout:20000});
 await page.screenshot({path:'checkers-players-'+width+'.png',fullPage:true});
 authorized=false;await page.evaluate(()=>ck.refresh());
 await page.getByText('Sign in with 420ID to view this match.').waitFor({timeout:15000});
 assert.equal(await page.locator('[data-ck-color]').count(),0);
 // Fresh authenticated fixture: opponent offers draw, viewer can accept or decline by playing.
 authorized=true;bot=true;incoming=true;commands.clear();sequence=2;reason='';history=[{sequence:2,seat:1,type:'move-offer-draw',from:44,to:37}];
 view={...checkersPreviewState(),revision:1,board:Array.from({length:64},(_,i)=>i===17?'b':i===26?'r':i===37?'R':'')};
 await page.reload();await page.evaluate(async()=>{const m=await import('/core/checkers-runtime.js');window.ck=m.createCheckersRuntime({enabled:true});ck.bind(document.querySelector('main'));ck.refresh();});
 await page.getByRole('button',{name:'Accept draw'}).waitFor();assert.match(await page.locator('[data-ck-color=red]').innerText(),/Computer.*Hard/s);
 for(const level of ['easy','medium','hard']){
  difficulty=level;await page.evaluate(()=>ck.refresh());
  await page.locator('[data-ck-color=red]').getByText(new RegExp(level,'i')).waitFor({timeout:15000});
 }
 await page.getByRole('button',{name:'Decline draw — continue playing'}).click();await page.getByText('Playing your next move declines the offer.').waitFor();
 await page.locator('[data-ck-square="17"]').click();await page.locator('[data-ck-square="35"]').click();
 await page.locator('[data-ck-piece-square="35"]').waitFor();
 assert.equal(submitted.at(-1),'move');assert.equal(incoming,false);
 assert.equal(await page.getByRole('button',{name:'Accept draw'}).count(),0);
 assert.equal(view.phase,'active');assert.equal(view.turn,'red');
 // Separate incoming offer: acceptance, not rejection, terminates the match.
 incoming=true;commands.clear();sequence=2;reason='';history=[{sequence:2,seat:1,type:'move-offer-draw',from:44,to:37}];
 view={...checkersPreviewState(),revision:1,board:Array.from({length:64},(_,i)=>i===17?'b':i===26?'r':i===37?'R':'')};
 await page.reload();await page.evaluate(async()=>{const m=await import('/core/checkers-runtime.js');window.ck=m.createCheckersRuntime({enabled:true});ck.bind(document.querySelector('main'));ck.refresh();});
 await page.getByRole('button',{name:'Accept draw'}).click();await page.getByRole('button',{name:'Request rematch'}).waitFor();
 assert.equal(submitted.at(-1),'accept-draw');assert.equal(reason,'agreement');
 await page.getByRole('button',{name:'Request rematch'}).click();await page.waitForURL('**/games/rooms/'+roomId);assert.equal(rematches,1);
 assert.deepEqual(errors,[]);
 await page.close();
 }
 console.log('CK-4.2 Chromium authenticated transport fixtures: desktop, tablet, mobile, presence, all three computer difficulties, draw offer, rejection by confirmed move, acceptance, capture, history, resignation, rematch and account revocation');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
