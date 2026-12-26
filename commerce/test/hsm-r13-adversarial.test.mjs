import test from 'node:test';
import assert from 'node:assert/strict';
import {connect} from 'node:net';
import {once} from 'node:events';
import {RequestAuth,signingMessage,hash} from '../src/security.mjs';
import {commerceServer} from '../src/http.mjs';
import {setup,checkout,published,seller,buyer,attacker,address,b32} from './fixtures.mjs';
const origin='https://commerce.example.invalid';
async function running(t,options={}){
  const f=setup(),auth=new RequestAuth(f.db,{origin,chainId:'420',now:f.now}),server=commerceServer(f.service,auth,{origin,now:f.now,...options});
  await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://127.0.0.1:'+server.address().port;
  t.after(async()=>{await new Promise(r=>{server.close(r);server.closeAllConnections();});f.close();});
  return {...f,auth,server,base};
}
async function signed(f,signer,method,path,body,overrides={}){
  const raw=body===null?Buffer.alloc(0):Buffer.from(JSON.stringify(body)),c=f.auth.challenge(signer.address);
  const signature=await signer.signMessage(signingMessage({...c,method,path,bodyHash:hash(raw),...overrides}));
  return {method,headers:{origin,'content-type':'application/json','x-commerce-wallet':signer.address,'x-commerce-nonce':c.nonce,'x-commerce-signature':signature},...(body===null?{}:{body:raw})};
}
test('R13 EIP-1271 adapter must return boolean true; asynchronous replay and expiry remain exclusive',async t=>{
  const f=setup();t.after(()=>f.close());let result={verified:false},release;
  const a=new RequestAuth(f.db,{origin,chainId:'420',now:f.now,verifyContractSignature:async()=>result});
  const c=a.challenge(address(500)),headers={'x-commerce-wallet':c.address,'x-commerce-nonce':c.nonce,'x-commerce-signature':'0x1234'};
  for(const invalid of [{verified:false},'false',1,null]){result=invalid;await assert.rejects(()=>a.authenticate(headers,'POST','/v1/carts',Buffer.alloc(0),origin),e=>e.code==='invalid_signature');}
  assert.equal(f.db.get('SELECT used FROM auth_nonces WHERE nonce=?',c.nonce).used,0);
  result=new Promise(r=>{release=r;});const requests=Array.from({length:8},()=>a.authenticate(headers,'POST','/v1/carts',Buffer.alloc(0),origin));release(true);
  const settled=await Promise.allSettled(requests);assert.equal(settled.filter(x=>x.status==='fulfilled').length,1);assert.equal(settled.filter(x=>x.status==='rejected'&&x.reason.code==='nonce_replay').length,7);
  const later=a.challenge(address(500));result=new Promise(r=>{release=r;});const pending=a.authenticate({...headers,'x-commerce-nonce':later.nonce},'POST','/v1/carts',Buffer.alloc(0),origin);f.advance(120000);release(true);await assert.rejects(()=>pending,e=>e.code==='nonce_replay');
  assert.throws(()=>a.authenticate({...headers,'x-commerce-nonce':"invalid'nonce"},'POST','/v1/carts',Buffer.alloc(0),origin),e=>e.code==='invalid_nonce');
});
test('R13 signed HTTP impersonation, request replay, injected administrative fields and cross-tenant private data fail closed',async t=>{
  const f=await running(t),state=await checkout(f),{store,attempt,order,cart}=state;
  f.orders.set(attempt.orderId,order);
  const path='/v1/checkout/'+attempt.attemptId+'/delivery',data={address:'Synthetic private street',contact:'Synthetic private contact'};
  const req=await signed(f,buyer,'PUT',path,data);assert.equal((await fetch(f.base+path,req)).status,200);
  assert.equal((await fetch(f.base+path,req)).status,401);
  const denied=await fetch(f.base+path,await signed(f,attacker,'GET',path,null));assert.equal(denied.status,403);assert.equal((await denied.text()).includes(data.address),false);
  const mismatched=await signed(f,buyer,'GET',path,null,{chainId:'421'});assert.equal((await fetch(f.base+path,mismatched)).status,401);
  const fake=await signed(f,attacker,'GET',path,null);fake.headers['x-commerce-wallet']=buyer.address;assert.equal((await fetch(f.base+path,fake)).status,401);
  const cartPath='/v1/carts/'+cart.cart_id;const cartDenied=await fetch(f.base+cartPath,await signed(f,attacker,'GET',cartPath,null));assert.ok([403,404].includes(cartDenied.status));
  const brand='/v1/merchant/storefronts/'+store.store_id+'/branding';
  for(const payload of [{version:1,theme:'dark',description:'safe',admin:true},{version:1,theme:'dark',description:'<script>window.compromised=true</script>'}]){
    const response=await fetch(f.base+brand,await signed(f,seller,'POST',brand,payload));assert.equal(response.status,400);assert.equal((await response.text()).includes('window.compromised'),false);
  }
  const impersonated=await fetch(f.base+brand,await signed(f,attacker,'POST',brand,{version:1,theme:'dark',description:'attempt'}));assert.equal(impersonated.status,403);
  const injection=await fetch(f.base+'/v1/search?query='+encodeURIComponent("' OR 1=1 --"));assert.equal(injection.status,200);assert.equal((await injection.json()).data.items.length,0);
  assert.equal(f.db.get('SELECT COUNT(*) AS n FROM stores').n,1);assert.equal(f.db.get('SELECT COUNT(*) AS n FROM checkout_attempts').n,1);
  assert.equal(JSON.stringify(f.db.all('SELECT * FROM audit_log')).includes(data.address),false);
  assert.equal(Buffer.from(f.db.get('SELECT encrypted_payload FROM customer_delivery').encrypted_payload).includes(Buffer.from(data.address)),false);
});
test('R13 absolute body deadline releases stalled connection and health remains available',async t=>{
  const f=await running(t,{bodyTimeoutMs:200});
  const socket=connect({host:'127.0.0.1',port:f.server.address().port});
  t.after(()=>socket.destroy());await once(socket,'connect');
  const closed=new Promise(resolve=>socket.once('close',resolve));socket.on('error',()=>{});
  socket.write('POST /v1/auth/challenge HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{');
  let timer;try{await Promise.race([closed,new Promise((_,reject)=>{timer=setTimeout(()=>reject(new Error('body admission deadline not enforced')),3000);})]);}finally{clearTimeout(timer);}
  assert.equal(f.db.get('SELECT COUNT(*) AS n FROM auth_nonces').n,0);
  assert.equal((await fetch(f.base+'/v1/health')).status,200);
});
test('R13 fragmented bounded upload body is assembled exactly; oversized chunked body never reaches challenge handler',async t=>{
  const f=await running(t);
  const good=JSON.stringify({wallet:buyer.address});
  const source=new ReadableStream({start(controller){for(const c of good)controller.enqueue(Buffer.from(c));controller.close();}});
  const response=await fetch(f.base+'/v1/auth/challenge',{method:'POST',headers:{'Content-Type':'application/json'},body:source,duplex:'half'});assert.equal(response.status,200);assert.equal((await response.json()).data.address,buyer.address.toLowerCase());
  const oversized=new ReadableStream({start(controller){for(let i=0;i<17;i++)controller.enqueue(Buffer.alloc(4096,65));controller.close();}});
  const blocked=await fetch(f.base+'/v1/auth/challenge',{method:'POST',headers:{'Content-Type':'application/json'},body:oversized,duplex:'half'});assert.equal(blocked.status,413);
  assert.equal(f.db.get('SELECT COUNT(*) AS n FROM auth_nonces').n,1);
});
