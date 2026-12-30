import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import {writeFile} from 'node:fs/promises';
const {chromium}=createRequire(new URL('../../../bong-goggles/web/package.json',import.meta.url))('playwright');
const {RUM10_URL:origin,RUM10_COOKIE:name,RUM10_HOST:host,RUM10_PEER:peer,RUM10_OUTSIDER:outsider,RUM10_ROOM:room,RUM10_PEER_ID:peerId,RUM10_EVIDENCE:out}=process.env;
assert.ok(origin&&name&&host&&peer&&outsider&&room&&peerId&&out);
const browser=await chromium.launch(),contexts=[],errors=[],external=[],dialogs=[];
const endpoint=origin+'/social-api/v1/classic-rooms/'+room+'/chat';
const payload='<img src=x onerror="window.__rum10XSS=1"><svg onload="window.__rum10XSS=2"></svg><script>window.__rum10XSS=3</script> &lt;script&gt;';
async function open(value,ui=true){
 const c=await browser.newContext({ignoreHTTPSErrors:true});contexts.push(c);await c.addCookies([{name,value,url:origin,secure:true,httpOnly:true}]);
 if(!ui)return {c};
 const p=await c.newPage();p.on('pageerror',e=>errors.push(e.message));p.on('dialog',async d=>{dialogs.push(d.message());await d.dismiss()});
 p.on('request',r=>{if(!r.url().startsWith(origin))external.push(r.url())});await p.goto(origin+'/tabletop/online.html');
 await p.getByRole('heading',{name:'Discover Rummy rooms'}).waitFor();
 await p.getByRole('button',{name:'Open room '+room.slice(0,8),exact:true}).click();await p.getByRole('heading',{name:'Room presence and chat'}).waitFor();return {c,p};
}
try{
 const a=await open(host),b=await open(peer),o=await open(outsider,false);
 const textbox=a.p.getByRole('textbox',{name:'Room message',exact:true});await textbox.fill(payload);await a.p.getByRole('button',{name:'Send message',exact:true}).click();
 const log=b.p.getByRole('log',{name:'Room messages',exact:true});await log.getByText(payload,{exact:false}).waitFor({timeout:20000});
 assert.ok((await log.textContent()).includes(payload));assert.equal(await log.locator('script,img,svg,iframe,object,[onload],[onerror]').count(),0);
 assert.equal(await b.p.evaluate(()=>window.__rum10XSS),undefined);
 const read=await b.c.request.get(endpoint+'?after=0');assert.equal(read.status(),200);const data=await read.json();assert.equal(data.chat.messages.length,1);assert.equal(data.chat.messages[0].body,payload);
 assert.equal((await o.c.request.get(endpoint)).status(),404);
 const malformed=await b.c.request.post(endpoint,{data:{requestId:'<script>window.__rum10XSS=4</script>',body:payload}});assert.equal(malformed.status(),400);assert.ok(!(await malformed.text()).includes('<script>'));
 const reflected=await b.c.request.get(endpoint+'?after='+encodeURIComponent('<img src=x onerror=alert(1)>'));assert.equal(reflected.status(),400);assert.ok(!(await reflected.text()).includes('<img'));
 const block=await b.c.request.put(origin+'/social-api/v1/relationships/block/'+data.chat.messages[0].sender,{data:{}});assert.equal(block.status(),200);
 assert.equal((await a.c.request.get(endpoint)).status(),404);assert.equal((await b.c.request.post(endpoint,{data:{requestId:crypto.randomUUID(),body:'blocked'}})).status(),404);
 assert.deepEqual(errors,[]);assert.deepEqual(dialogs,[]);assert.deepEqual(external,[]);
 await writeFile(out+'/browser-xss.json',JSON.stringify({storedLiteral:true,reflectedRejected:true,outsiderDenied:true,blockedReadWriteDenied:true,scriptExecution:false,markupNodes:0,errors,dialogs,external},null,2)+'\n');
 console.log('RUM10 BROWSER STORED REFLECTED XSS AND MODERATION PASS');
}finally{for(const c of contexts)await c.close();await browser.close()}
