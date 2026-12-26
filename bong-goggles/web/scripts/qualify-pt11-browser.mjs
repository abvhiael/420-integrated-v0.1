import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {resolve} from 'node:path';
import {chromium} from 'playwright';
const {origin,users,csp,spki}=JSON.parse(readFileSync(0,'utf8')),base='/social-api/v1/potopoly-rooms',route=origin+'/games/potopoly/online/';
const build=readFileSync(resolve(import.meta.dirname,'build.mjs'),'utf8');
assert.ok(build.includes("await cp(resolve(root,'core/potopoly-online.html'),resolve(out,'games/potopoly/online/index.html'));"));
assert.match(spki,/^[A-Za-z0-9+/]{43}=$/);assert.equal(new URL(origin).hostname,'127.0.0.1');
const browser=await chromium.launch({args:['--ignore-certificate-errors-spki-list='+spki]}),clients=[],errors=[],outside=[],results=[];
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const wait=async(fn,label,ms=15000)=>{const end=Date.now()+ms;while(Date.now()<end){const x=await fn();if(x)return x;await sleep(100);}throw Error('Timed out: '+label);};
function observe(page){page.on('pageerror',e=>errors.push(e.message));page.on('request',r=>{if(!r.url().startsWith(origin+'/'))outside.push(r.url());});}
async function client(i,viewport){
 const ctx=await browser.newContext({ignoreHTTPSErrors:false,viewport});
 if(i>=0)await ctx.addCookies([{name:users[i].name,value:users[i].value,url:origin,secure:true,httpOnly:true,sameSite:'Lax'}]);
 const page=await ctx.newPage();observe(page);
 const c={i,ctx,page,viewport};clients.push(c);return c;
}
async function open(c,id=''){
 const res=await c.page.goto(route+(id?'?room='+id:''));assert.equal(res.status(),200);assert.equal(res.headers()['content-security-policy'],csp);
 await c.page.waitForFunction(()=>document.querySelector('#pt-online-status').textContent.includes('Connected'),null,{timeout:20000});
 if(id)await c.page.locator('#pt-room-content h2').waitFor();
}
async function view(c,id){const res=await c.ctx.request.get(origin+base+'/'+id);assert.equal(res.status(),200);return (await res.json()).room;}
async function waitRevision(c,id,rev){
 await c.page.waitForFunction(n=>{const p=document.querySelector('#pt-room-content > p');return p&&p.textContent.endsWith('revision '+n);},rev,{timeout:15000});return view(c,id);
}
// Capture the outbound request before clicking. Never read a page-network
// response body from CDP: the real UI consumes it and the browser may evict
// it. Use status plus the independently fetched committed room revision.
async function emitted(c,locator,path,statusCode,expectedIntent){
 for(let k=0;k<8;k++){
  const emitted=c.page.waitForRequest(r=>r.method()==='POST'&&r.url()===origin+path,{timeout:2000}).catch(e=>{if(e.name==='TimeoutError')return null;throw e;});
  await locator.click();const req=await emitted;if(!req)continue;
  const payload=req.postDataJSON();if(expectedIntent)assert.deepEqual(payload.intent,expectedIntent,'outgoing intent');
  const res=await req.response();assert.ok(res,'No HTTP response for emitted '+path);
  assert.equal(res.status(),statusCode,'HTTP status for '+path+' / '+JSON.stringify(payload));
  return payload;
 }
 throw Error('UI action not emitted: '+path);
}
async function act(c,id,locator,expectedIntent){
 const before=await view(c,id);await waitRevision(c,id,before.revision);
 const sent=await emitted(c,locator,base+'/'+id+'/change',200,expectedIntent);
 assert.equal(sent.expectedRevision,before.revision);assert.match(sent.requestId,/^[0-9a-f-]{36}$/);
 const next=await waitRevision(c,id,before.revision+1);
 assert.equal(next.revision,before.revision+1);
 return next;
}
const btn=(c,name)=>c.page.getByRole('button',{name,exact:true});
const row=(c,i)=>c.page.locator('#pt-room-content > ol > li').nth(i);
async function create(c,count,visibility='public',mode='Classic'){
 await open(c);await c.page.locator('#pt-online-count').selectOption(String(count));await c.page.locator('#pt-online-visibility').selectOption(visibility);await c.page.locator('#pt-online-mode').selectOption(mode);
 const sent=await emitted(c,btn(c,'Create room'),base,201);
 assert.deepEqual(sent,{visibility,mode,count});
 await c.page.waitForFunction(()=>new URL(location.href).searchParams.has('room'));
 const id=new URL(c.page.url()).searchParams.get('room'),r=await waitRevision(c,id,1);
 assert.equal(r.id,id);assert.equal(r.seats.length,count);assert.equal(r.mode,mode);assert.equal(r.visibility,visibility);
 return r;
}
try{
 const sizes=[{width:1440,height:900},{width:768,height:1024},{width:390,height:844},{width:320,height:640}];
 for(let i=0;i<8;i++)await client(i,sizes[i%4]);
 const host=clients[0];let r=await create(host,8),id=r.id;
 for(let i=1;i<8;i++){const c=clients[i];await open(c,id);r=await act(c,id,row(c,i).getByRole('button',{name:'Join',exact:true}));}
 for(let i=0;i<8;i++){const c=clients[i];await waitRevision(c,id,r.revision);r=await act(c,id,btn(c,'Ready'));}
 await waitRevision(host,id,r.revision);r=await act(host,id,btn(host,'Start match'));console.log('PT11 eight seats joined and ready; revision '+r.revision);assert.equal(r.status,'active');assert.equal(r.actor,0);
 const original=r.state;for(const c of clients){const v=await waitRevision(c,id,r.revision);assert.equal(v.seat,c.i);assert.deepEqual(v.state,original);assert.equal(v.state.players.length,8);assert.ok(!('decks' in v.state)&&!('releaseOwners' in v.state)&&!('payments' in v.state));assert.equal(await c.page.locator('#pt-online-players li').count(),8);assert.equal(await c.page.locator('#pt-online-table').isVisible(),true);await c.page.waitForFunction(()=>document.querySelector('#pt-online-board').complete&&document.querySelector('#pt-online-board').naturalWidth>0);const pixels=await c.page.locator('#pt-online-canvas').evaluate(e=>e.getContext('2d').getImageData(0,0,e.width,e.height).data.some((v,i)=>i%4===3&&v));assert.ok(pixels);assert.equal(await c.page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2),true,'viewport overflow '+JSON.stringify(c.viewport));if(c.i!==0)assert.equal(await c.page.locator('#pt-online-actions button').count(),0);}
 // Human-to-human cash settlement through the real UI, with all clients observing.
 // IDs select the actual control, while a separate accessible-name assertion
 // qualifies the public UI contract. Option text cannot change the locator.
 const fields=[["Opponent","pt-trade-opponent"],["Offer cash","pt-trade-offer-cash"],["Request cash","pt-trade-request-cash"],["Offer properties","pt-trade-offer-properties"],["Request properties","pt-trade-request-properties"],["Offer release cards","pt-trade-offer-cards"],["Request release cards (if held)","pt-trade-request-cards"]];
 for(const [name,id] of fields){const control=host.page.locator('#'+id);await control.waitFor({timeout:5000});assert.equal(await control.count(),1);assert.equal(await control.getAttribute('aria-label'),name);assert.equal(await host.page.getByLabel(name,{exact:true}).count(),1);assert.equal(await control.evaluate(e=>e.labels.length===1&&e.labels[0].htmlFor===e.id),true);}
 for(const id of ['offer-properties','request-properties','offer-cards','request-cards'])assert.deepEqual(await host.page.locator('#pt-trade-'+id).evaluate(e=>[...e.selectedOptions].map(o=>o.value)),[],'no default selection: '+id);
 const cards=host.page.locator('#pt-trade-request-cards');await cards.selectOption(['5']);assert.deepEqual(await cards.evaluate(e=>[...e.selectedOptions].map(o=>o.value)),['5']);await cards.selectOption([]);
 await host.page.locator('#pt-trade-opponent').selectOption('1');await host.page.locator('#pt-trade-offer-cash').fill('50');r=await act(host,id,btn(host,'Propose trade'),{kind:'offer-trade',other:1,giveCash:50,takeCash:0,give:[],take:[],giveCards:[],takeCards:[]});assert.equal(r.actor,1);await waitRevision(clients[1],id,r.revision);r=await act(clients[1],id,btn(clients[1],'Accept trade'));assert.equal(r.state.players[0].cash,1450);assert.equal(r.state.players[1].cash,1550);console.log('PT11 eight-client trade committed; revision '+r.revision);
 for(const c of clients){const v=await waitRevision(c,id,r.revision);assert.deepEqual(v.state,r.state);}
 // Reconnect in a fresh page/context using the same authenticated identity.
 const returning=clients[7];await returning.page.close();returning.page=await returning.ctx.newPage();observe(returning.page);await open(returning,id);assert.deepEqual((await view(returning,id)).state,r.state);console.log('PT11 reconnect verified; revision '+r.revision);
 const rejected=await host.ctx.request.post(origin+base+'/'+id+'/change',{headers:{Origin:origin,'Content-Type':'application/json'},data:{requestId:crypto.randomUUID(),expectedRevision:r.revision,action:'act',intent:{kind:'roll',d1:6,d2:6}}});assert.equal(rejected.status(),400);assert.equal((await view(host,id)).revision,r.revision);
 // Roll through the actual browser. Drive only canonical presented actions
 // until a property auction appears, then bid and pass across distinct clients.
 let auction=false,commands=0;
 for(let i=0;i<45;i++){const c=clients[r.actor];await waitRevision(c,id,r.revision);if(r.state.phase==='buy'){r=await act(c,id,c.page.getByRole('button',{name:/Send to auction/}));auction=true;break;}const acting=await view(c,id),next=acting.actions[0]??acting.management[0];assert.ok(next,'legal action missing');r=await act(c,id,btn(c,next.label));commands++;}
 assert.ok(auction,'property auction not reached');console.log('PT11 browser auction reached; revision '+r.revision);const bidder=clients[r.actor];await waitRevision(bidder,id,r.revision);const bid=bidder.page.locator('#pt-online-bid');assert.equal(await bid.getAttribute('aria-label'),'Bid');const amount=Number(await bid.inputValue());r=await act(bidder,id,btn(bidder,'Place bid'),{kind:'bid',amount});assert.equal(r.state.auction.bid,amount);
 const pass=clients[r.actor];await waitRevision(pass,id,r.revision);r=await act(pass,id,btn(pass,'Pass auction'));for(const c of clients){const v=await waitRevision(c,id,r.revision);assert.deepEqual(v.state,r.state);}
 results.push({scenario:'eight-human public room',clients:8,viewports:sizes,trade:true,accessibleTradeControls:8,cashOnlyPayload:true,releaseCardSelectionOptIn:true,auction:true,reconnect:true,serverDice:true,commandsBeforeAuction:commands,revision:r.revision});
 const outsider=await client(8,sizes[0]);const unauth=await client(-1,sizes[3]);assert.equal((await outsider.ctx.request.get(origin+base+'/'+id)).status(),404);assert.equal((await unauth.ctx.request.get(origin+base)).status(),401);
 // Separate private-room UI: invitation and visibility use genuine subject
 // identities and mutual-follow fixture relationships, no fabricated API data.
 r=await create(host,3,'private','Quick Hit');const privateID=r.id;assert.equal((await outsider.ctx.request.get(origin+base+'/'+privateID)).status(),404);assert.equal((await clients[1].ctx.request.get(origin+base+'/'+privateID)).status(),404);
 await host.page.locator('#pt-seat-invite-1').fill(users[1].id);r=await act(host,privateID,row(host,1).getByRole('button',{name:'Invite friend',exact:true}));await open(clients[1],privateID);r=await act(clients[1],privateID,row(clients[1],1).getByRole('button',{name:'Join',exact:true}));
 await waitRevision(host,privateID,r.revision);await host.page.locator('#pt-seat-difficulty-2').selectOption('Hard');r=await act(host,privateID,row(host,2).getByRole('button',{name:'Add computer',exact:true}));assert.equal(r.seats[2].level,'Hard');r=await act(host,privateID,btn(host,'Ready'));await waitRevision(clients[1],privateID,r.revision);r=await act(clients[1],privateID,btn(clients[1],'Ready'));await waitRevision(host,privateID,r.revision);r=await act(host,privateID,btn(host,'Start match'));assert.equal(r.status,'active');assert.equal(r.mode,'Quick Hit');assert.equal((await outsider.ctx.request.get(origin+base+'/'+privateID)).status(),404);results.push({scenario:'private mixed room',humanClients:2,computerSeats:1,invitation:true,outsiderExcluded:true,revision:r.revision});
 assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);const result={status:'PASS',results,browserErrors:0,externalRequests:0,auth:'fixture broker sessions through actual TLS HTTP handler',backendTestsRepeated:0,tls:'fixture SPKI pin plus Node certificate trust; no global bypass'};console.log(JSON.stringify(result));writeFileSync(resolve(process.env.PT11_EVIDENCE,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');
}finally{await browser.close();}
