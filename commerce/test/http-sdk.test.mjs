import test from 'node:test';
import {request} from 'node:http';
import assert from 'node:assert/strict';
import { createCommerceSdk420 } from '../../packages/420-sdk/dist/index.js';
import { commerceServer } from '../src/http.mjs';
import { RequestAuth } from '../src/security.mjs';
import sharp from 'sharp';
import { setup,checkout,published,seller,buyer,attacker,b32 } from './fixtures.mjs';
async function running(t,{rateLimit=120}={}){
  const f=setup(),origin='https://commerce.example.invalid',auth=new RequestAuth(f.db,{origin,chainId:'420',now:f.now}),server=commerceServer(f.service,auth,{origin,now:f.now,rateLimit});
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));const baseUrl='http://127.0.0.1:'+server.address().port;
  t.after(async()=>{await new Promise(resolve=>server.close(resolve));f.close();});
  const sdk=wallet=>createCommerceSdk420({baseUrl,origin,chainId:'420',now:f.now,...wallet?{wallet}:{}});
  return {...f,origin,baseUrl,sdk};
}
test('SDK against real HTTP/SQLite: anonymous browsing and signed merchant catalogue mutations',async t=>{
  const f=await running(t),sdk=f.sdk(seller);const store=await sdk.createStore(b32(1),'sdk-store');
  await sdk.branding(store.store_id,{version:1,theme:'dark',description:'SDK description'});await sdk.updateStore(store.store_id,{version:1,status:'published',slug:'sdk-store'});
  const anonymous=f.sdk();assert.equal((await anonymous.storefronts()).items[0].slug,'sdk-store');assert.equal((await anonymous.storefront('sdk-store')).public_description,'SDK description');
  const product=await sdk.saveProduct(store.store_id,{sku:'DRAFT',description:'draft description',media:[],publishState:'draft'});assert.ok(product.metadata_hash);assert.equal((await anonymous.search()).items.length,0);
  assert.ok((await sdk.merchantStore(store.store_id)).products.length);
  await assert.rejects(()=>f.sdk(attacker).branding(store.store_id,{version:2,theme:'dark',description:'IDOR'}),e=>e.code==='forbidden'&&e.status===403);
  await assert.rejects(()=>anonymous.createStore(b32(1),'anonymous-store'),e=>e.code==='wallet_required');
});
test('SDK checkout resume and encrypted delivery round-trip through actual routes',async t=>{
  const f=await running(t),state=await checkout(f),sdk=f.sdk(buyer);assert.equal((await sdk.checkoutStatus(state.attempt.attemptId)).paid,false);f.orders.set(state.attempt.orderId,state.order);
  await sdk.saveDelivery(state.attempt.attemptId,{address:'Private address',contact:'Private contact'});assert.equal((await sdk.delivery(state.attempt.attemptId)).address,'Private address');await assert.rejects(()=>f.sdk(attacker).delivery(state.attempt.attemptId),e=>e.status===403);
  assert.equal((await f.sdk().product(state.product.product_id)).items[0].product_id,state.product.product_id);
});
test('HTTP denies unsigned/cross-origin writes, malformed JSON, duplicate/unknown query, oversize and unknown paths',async t=>{
  const f=await running(t);
  for(const [path,init,status] of [['/v1/merchant/storefronts',{method:'POST',headers:{Origin:f.origin,'Content-Type':'application/json'},body:'{}'},400],['/v1/storefronts?limit=2&limit=3',{},400],['/v1/search?sql=DROP',{},400],['/v1/health',{headers:{Origin:'https://evil.invalid'}},403],['/v1/auth/challenge',{method:'POST',headers:{'Content-Type':'application/json'},body:'not json'},400],['/v1/auth/challenge',{method:'POST',headers:{'Content-Type':'application/json'},body:'x'.repeat(65537)},413],['/v1/not-found',{},403],['/v1/storefronts',{method:'DELETE'},405]]){const response=await fetch(f.baseUrl+path,init);assert.equal(response.status,status,path);assert.equal(response.headers.get('x-content-type-options'),'nosniff');assert.equal(response.headers.get('cache-control'),'no-store');assert.equal((await response.text()).includes('Private'),false);}
});
test('HTTP rate limit enforced and resets without trusting forwarded headers',async t=>{
  const f=await running(t,{rateLimit:2});assert.equal((await fetch(f.baseUrl+'/v1/health')).status,200);assert.equal((await fetch(f.baseUrl+'/v1/health')).status,200);assert.equal((await fetch(f.baseUrl+'/v1/health',{headers:{'X-Forwarded-For':'10.0.0.9'}})).status,429);f.advance(60001);assert.equal((await fetch(f.baseUrl+'/v1/health')).status,200);
});
test('SDK detects wrong-chain challenges and never signs or sends a write',async t=>{
  const f=await running(t);let signed=false;const sdk=createCommerceSdk420({baseUrl:f.baseUrl,origin:f.origin,chainId:'421',now:f.now,wallet:{address:seller.address,signMessage:async()=>{signed=true;return '0x';}}});await assert.rejects(()=>sdk.createStore(b32(1),'test-store'),e=>e.code==='challenge_mismatch');assert.equal(signed,false);
});
test('public media cannot enumerate draft or unattached merchant objects',async t=>{
  const f=await running(t),{store}=await published(f);assert.throws(()=>f.service.publicMedia('a'.repeat(64)),e=>e.status===404);assert.equal((await fetch(f.baseUrl+'/v1/media/'+'a'.repeat(64))).status,404);assert.ok(store.store_id);
});
test('draft media preview is protected and narrow branding delegates can read their section versions',async t=>{
  const f=await running(t),sdk=f.sdk(seller),store=await sdk.createStore(b32(1),'private-media');
  const png=await sharp({create:{width:2,height:2,channels:3,background:'#000'}}).png().toBuffer(),media=await sdk.upload(store.store_id,png,'image/png');assert.equal((await sdk.merchantMedia(store.store_id,media.objectId)).contentType,'image/png');assert.equal((await fetch(f.baseUrl+'/v1/media/'+media.objectId)).status,404);
  await sdk.delegate(store.store_id,{wallet:attacker.address,scopes:['branding'],expiresAt:f.now()+10000});const editor=f.sdk(attacker);assert.equal((await editor.merchantSection(store.store_id,'branding')).version,1);await assert.rejects(()=>editor.merchantMedia(store.store_id,media.objectId),e=>e.status===403);await assert.rejects(()=>editor.merchantSection(store.store_id,'products'),e=>e.status===403);
});
test('browser signed GET with forbidden Origin omitted requires exact same-origin Fetch and Host, retains signature and tenant checks',async t=>{
  const f=await running(t),sdk=f.sdk(seller),store=await sdk.createStore(b32(1),'browser-get');
  const fetcher=async(url,init)=>{if(init?.method==='GET'){const headers=new Headers(init.headers);headers.delete('Origin');headers.set('Sec-Fetch-Site','same-origin');return fetch(url,{...init,headers});}return fetch(url,init);};
  const browser=createCommerceSdk420({baseUrl:f.baseUrl,origin:f.origin,chainId:'420',now:f.now,wallet:seller,fetcher});
  // Different proxy Host cannot claim same origin. The production reverse proxy must preserve configured Host.
  await assert.rejects(()=>browser.merchantBuilder(store.store_id),e=>e.code==='origin_mismatch');
  const good=async(url,init)=>{if(init?.method==='GET'){const headers=new Headers(init.headers);headers.delete('Origin');headers.set('Sec-Fetch-Site','same-origin');headers.set('Host',new URL(f.origin).host);return new Promise((resolve,reject)=>{const req=request(url,{method:'GET',headers:Object.fromEntries(headers)},res=>{const chunks=[];res.on('data',c=>chunks.push(c));res.on('end',()=>resolve(new Response(Buffer.concat(chunks),{status:res.statusCode})));});req.on('error',reject);req.end();});}return fetch(url,init);};
  assert.ok((await createCommerceSdk420({baseUrl:f.baseUrl,origin:f.origin,chainId:'420',now:f.now,wallet:seller,fetcher:good}).merchantBuilder(store.store_id)).permissions.includes('publish'));
  const cross=async(url,init)=>{if(init?.method==='GET'){const headers=new Headers(init.headers);headers.delete('Origin');headers.set('Sec-Fetch-Site','cross-site');headers.set('Host',new URL(f.origin).host);return fetch(url,{...init,headers});}return fetch(url,init);};
  await assert.rejects(()=>createCommerceSdk420({baseUrl:f.baseUrl,origin:f.origin,chainId:'420',now:f.now,wallet:seller,fetcher:cross}).merchantBuilder(store.store_id),e=>e.code==='origin_mismatch');
});

test('COM-6B signed SDK/HTTP dispute route never bypasses seller or Market authority',async t=>{
 const f=await running(t),state=await checkout(f),sdk=f.sdk(seller);
 state.order.status='2';f.orders.set(state.attempt.orderId,state.order);
 const prepared=await sdk.merchantRemedy(state.store.store_id,state.attempt.attemptId,'dispute',{disputeHash:b32(702)});
 assert.equal(prepared.proposal.intent.method,'disputeOrder');
 assert.equal(prepared.proposal.arbitrationCaseOpened,false);
 const pending=await sdk.merchantDisputes(state.store.store_id);
 assert.equal(pending.items[0].marketDisputed,false);
 await assert.rejects(()=>f.sdk(attacker).merchantDisputes(state.store.store_id),e=>e.code==='forbidden');
 await assert.rejects(()=>f.sdk(buyer).merchantRemedy(state.store.store_id,state.attempt.attemptId,'dispute',{disputeHash:b32(702)}),e=>e.code==='forbidden');
 state.order.status='6';state.order.disputeHash=b32(702);
 const final=await sdk.merchantDisputes(state.store.store_id);
 assert.equal(final.items[0].state,'MARKET_DISPUTE_FINALIZED');
 await assert.rejects(()=>sdk.arbitrationPrepare(state.store.store_id,state.attempt.attemptId,{remedyHash:b32(703)}),e=>e.code==='arbitration_unavailable');
});

test('COM-6C signed SDK/HTTP notifications require merchant controller, opt-in and carry no execution authority',async t=>{
 const f=await running(t),{store}=await checkout(f),owner=f.sdk(seller);
 assert.equal((await owner.merchantNotificationPreferences(store.store_id)).enabled,false);
 const consent=await owner.setMerchantNotificationPreferences(store.store_id,true);
 assert.equal(consent.enabled,true);assert.equal(consent.externalDelivery,'NOT_CONFIGURED');
 assert.deepEqual((await owner.merchantNotifications(store.store_id)).items,[]);
 await assert.rejects(()=>f.sdk(attacker).merchantNotifications(store.store_id),e=>e.code==='forbidden');
 await assert.rejects(()=>f.sdk(attacker).setMerchantNotificationPreferences(store.store_id,false),e=>e.code==='forbidden');
 await assert.rejects(()=>f.sdk(buyer).merchantNotificationPreferences(store.store_id),e=>e.code==='forbidden');
 const stopped=await owner.setMerchantNotificationPreferences(store.store_id,false);
 assert.equal(stopped.enabled,false);assert.equal((await owner.merchantNotifications(store.store_id)).authoritative,false);
});

test('COM-7 security headers and strict numeric pagination reject ambiguous inputs',async t=>{
 const f=await running(t),anonymous=f.sdk();
 const healthy=await fetch(f.baseUrl+'/v1/health');
 assert.equal(healthy.headers.get('x-frame-options'),'DENY');
 assert.match(healthy.headers.get('permissions-policy'),/geolocation=\(\)/);
 assert.equal(healthy.headers.get('strict-transport-security'),'max-age=31536000');
 for(const value of ['','+1','01','1e2','-1','NaN','Infinity','1.5']){
  const res=await fetch(f.baseUrl+'/v1/storefronts?limit='+value);
  assert.equal(res.status,400,'rejected limit '+value);
  const offsetRes=await fetch(f.baseUrl+'/v1/storefronts?offset='+value);
  assert.equal(offsetRes.status,400,'rejected offset '+value);
 }
 assert.ok((await anonymous.storefronts()).items);
});

test('COM-7 bounded HTTP burst rejects overload without leaking internal error bodies',async t=>{
 const f=await running(t);
 const requests=Array.from({length:150},()=>fetch(f.baseUrl+'/v1/health'));
 const responses=await Promise.all(requests);
 const codes=responses.map(r=>r.status);
 assert.ok(codes.every(code=>code===200||code===429),'bounded successful or rate-limited outcomes');
 assert.ok(codes.includes(429),'rate/concurrency guard must apply during burst');
 for(const response of responses){
  const body=await response.text();
  assert.equal(body.includes('stack'),false);
  assert.equal(body.includes('COMMERCE_DELIVERY_KEY'),false);
 }
 f.advance(60001);
 assert.equal((await fetch(f.baseUrl+'/v1/health')).status,200);
});

test('HSM-R06 signed buyer dispute through HTTP and SDK; seller observes same request; isolation and resume',async t=>{
 const f=await running(t),{store,attempt,order}=await checkout(f);
 order.status='2';f.orders.set(attempt.orderId,order);
 const b=f.sdk(buyer),m=f.sdk(seller);
 assert.equal((await b.buyerDisputeAttempts()).items[0].attemptId,attempt.attemptId);
 assert.equal((await f.sdk(attacker).buyerDisputeAttempts()).items.length,0);
 const prepared=await b.buyerDisputePrepare(attempt.attemptId,{disputeHash:b32(801)});
 assert.equal(prepared.requester,buyer.address.toLowerCase());
 assert.equal(prepared.intent.method,'disputeOrder');assert.equal(prepared.executed,false);
 assert.equal((await m.merchantDisputes(store.store_id)).items[0].requestId,prepared.requestId);
 await assert.rejects(()=>f.sdk(attacker).buyerDisputeStatus(attempt.attemptId),e=>e.code==='forbidden');
 await assert.rejects(()=>m.buyerDisputePrepare(attempt.attemptId,{disputeHash:b32(801)}),e=>e.code==='forbidden');
 await assert.rejects(()=>m.merchantRemedy(store.store_id,attempt.attemptId,'dispute',{disputeHash:b32(802)}),e=>e.code==='dispute_conflict');
 order.status='6';order.disputeHash=b32(801);
 const state=await b.buyerDisputeStatus(attempt.attemptId);assert.equal(state.dispute.marketDisputed,true);
 await assert.rejects(()=>b.buyerArbitration(attempt.attemptId,'prepare',{remedyHash:b32(803)}),e=>e.code==='arbitration_unavailable');
});

test('HSM-R07 signed HTTP/SDK rejects unauthorized rotation, stale versions and grants only reviewed canonical plans',async t=>{
  const f=await running(t);
  const make=wallet=>createCommerceSdk420({baseUrl:f.baseUrl,origin:f.origin,chainId:'420',now:f.now,wallet,host:{network:{chainIdDecimal:'420'},contract:name=>({address:f.contracts[name].address,version:'1',verified:true})}});
  const sdk=make(seller),incoming=make(attacker),merchantId=b32(1);
  const control=await sdk.merchantControl(merchantId);assert.equal(control.generation,'0');
  await assert.rejects(()=>incoming.merchantControl(merchantId),e=>e.status===403);
  const change={method:'proposeController',generation:'0',successor:attacker.address};
  assert.equal((await sdk.merchantControlPlan(merchantId,change)).intent.method,'proposeController');
  f.setPending(attacker.address);
  assert.equal((await incoming.merchantControlPlan(merchantId,{method:'acceptController',generation:'0',previous:seller.address})).intent.method,'acceptController');
  const payout={method:'schedulePayoutChecked',generation:'0',payout:attacker.address,planHash:b32(0),activatesAt:Math.floor(f.now()/1000)+3600,payoutVersion:1};
  assert.equal((await sdk.merchantControlPlan(merchantId,payout)).intent.method,payout.method);
  await assert.rejects(()=>incoming.merchantControlPlan(merchantId,payout),e=>e.status===403);
  await assert.rejects(()=>sdk.merchantControlPlan(merchantId,{...payout,payoutVersion:2}),e=>e.code==='stale_payout');
});

test('HSM-R08 signed cart and history endpoints recover buyer scope and deny another Wallet',async t=>{
 const f=await running(t),{store,attempt,cart,order}=await checkout(f),sdk=f.sdk(buyer);
 assert.equal((await sdk.customerCarts()).items[0].prepared,true);
 assert.equal((await sdk.customerCart(cart.cart_id)).cart_id,cart.cart_id);
 assert.equal((await sdk.customerOrders(0,1)).items[0].attemptId,attempt.attemptId);
 assert.equal((await f.sdk(attacker).customerOrders()).items.length,0);
 await assert.rejects(()=>f.sdk(attacker).customerCart(cart.cart_id),e=>e.status===404);
 assert.equal((await sdk.resumeCustomerOrder(attempt.attemptId)).orderId,attempt.orderId);
 await assert.rejects(()=>f.sdk(attacker).resumeCustomerOrder(attempt.attemptId),e=>e.status===404);
 f.orders.set(attempt.orderId,order);assert.equal((await sdk.customerOrderAction(attempt.attemptId,'cancelOrder')).intent.method,'cancelOrder');
 await assert.rejects(()=>f.sdk(attacker).customerOrderAction(attempt.attemptId,'cancelOrder'),e=>e.status===404);
 await assert.rejects(()=>f.sdk().customerOrders(),e=>e.code==='wallet_required');
 assert.equal((await f.sdk().search({storeId:store.store_id,sort:'name-desc'})).items.length,1);
});

test('HSM-R09 signed merchant paging and seller action/delivery endpoints',async t=>{
 const f=await running(t),{store,attempt,order}=await checkout(f),sdk=f.sdk(seller);f.orders.set(attempt.orderId,order);
 const first=await sdk.merchantOperations(store.store_id,0,1);assert.equal(first.items.length,1);assert.equal(first.offset,0);
 assert.equal((await sdk.merchantOperations(store.store_id,1,1)).items.length,0);
 assert.equal((await sdk.merchantOrderAction(store.store_id,attempt.attemptId,{action:'cancelOrder'})).intent.method,'cancelOrder');
 await f.sdk(buyer).saveDelivery(attempt.attemptId,{address:'private',contact:'private'});
 assert.equal((await sdk.merchantOrderDelivery(store.store_id,attempt.attemptId)).address,'private');
 await assert.rejects(()=>f.sdk(attacker).merchantOrderAction(store.store_id,attempt.attemptId,{action:'cancelOrder'}),e=>e.status===403);
 await assert.rejects(()=>f.sdk(attacker).merchantOrderDelivery(store.store_id,attempt.attemptId),e=>e.status===403);
});

test('HSM-R10 public search handles encoded spaces, unicode and reserved punctuation without path normalization',async t=>{
 const f=await running(t);await published(f);const sdk=f.sdk();assert.equal((await sdk.search({query:'A product'})).items.length,1);assert.equal((await sdk.search({query:'café & tea'})).items.length,0);assert.equal((await sdk.search({query:"' OR 1=1 --"})).items.length,0);assert.equal((await sdk.search()).state,'degraded');assert.equal((await sdk.search()).externalSearch.status,'NOT_CONFIGURED');for(const path of ['/v1/%73earch','/v1/search?query=%ZZ','/v1/search?query=%00','/v1/search?query=a&query=b'])assert.equal((await fetch(f.baseUrl+path)).status,400,path);
});

// R11 signed transport uses the real Commerce HTTP/SQLite/SDK boundary.
import {SharedServices} from '../src/shared-services.mjs';
import {hash} from '../src/security.mjs';
import {batch,header,address} from './fixtures.mjs';
test('HSM-R11 explicit external consent, scoped signed delivery and controller generation',async t=>{
 const f=await running(t),{store,attempt}=await checkout(f),owner=f.sdk(seller),requests=[];
 await f.projection.ingest(batch([]),[header(1,b32(100),b32(99),true)]);
 const route={storeId:store.store_id,controller:seller.address.toLowerCase(),generation:'0',subject:'subject-1',subscriptionId:'sub-1',recipient:'opaque-destination',policyVersion:'policy-1'};
 f.service.sharedServices=new SharedServices({environment:'local',chainId:'420',sharedServices:{notifications:{verified:true,chainId:'420',apiVersion:'private-delivery-v1',origin:'https://notifications.example.invalid',routes:[route]}}},{notificationsCredential:'n'.repeat(64),fetcher:async(url,options)=>{const req=JSON.parse(options.body);requests.push({url,req,options});return new Response(JSON.stringify({deliveryId:'receipt-1',idempotencyKey:req.idempotencyKey,status:'pending',version:1}));}});
 const e={eventName:'OrderCreated',fields:{orderId:attempt.orderId},provenance:{transactionHash:b32(200),logIndex:0}},eventId='420evt:v1:420:'+b32(100)+':'+b32(200)+':0',payload=JSON.stringify(e);
 f.db.run('INSERT INTO event_inbox VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,1)',eventId,'420',1,b32(100),b32(200),0,0,address(23),'420Market.OrderCreated',hash(payload),payload,'finalized',f.now());
 const n=hash(eventId);await owner.setMerchantNotificationPreferences(store.store_id,true);await owner.merchantNotifications(store.store_id);
 await assert.rejects(()=>owner.deliverMerchantNotification(store.store_id,n),e=>e.code==='notification_delivery_denied');assert.equal(requests.length,0);
 const consent=await owner.setMerchantNotificationPreferences(store.store_id,true,true);assert.equal(consent.externalEnabled,true);assert.equal(requests.length,0);
 await assert.rejects(()=>f.sdk(attacker).deliverMerchantNotification(store.store_id,n),e=>e.code==='forbidden');
 const a=await owner.deliverMerchantNotification(store.store_id,n),b=await owner.deliverMerchantNotification(store.store_id,n);assert.equal(a.status,'pending');assert.equal(a.authoritative,false);assert.deepEqual(a,b);assert.equal(requests.length,2);assert.equal(requests[0].req.idempotencyKey,requests[1].req.idempotencyKey);assert.equal(requests[0].req.event.schema,'420commerce-notification-v1');assert.equal(JSON.stringify(requests[0].req).includes(attempt.orderId),false);assert.equal(requests[0].options.redirect,'error');
 f.db.run('UPDATE event_inbox SET canonical=0 WHERE event_id=?',eventId);await assert.rejects(()=>owner.deliverMerchantNotification(store.store_id,n),e=>e.code==='notification_delivery_denied');f.db.run('UPDATE event_inbox SET canonical=1 WHERE event_id=?',eventId);
 await owner.setMerchantNotificationPreferences(store.store_id,false);await assert.rejects(()=>owner.deliverMerchantNotification(store.store_id,n),e=>e.code==='notification_delivery_denied');assert.equal(requests.length,2);
 await owner.setMerchantNotificationPreferences(store.store_id,true,true);f.setController(attacker.address);f.setController(seller.address);assert.equal((await owner.merchantNotificationPreferences(store.store_id)).enabled,false);await assert.rejects(()=>owner.deliverMerchantNotification(store.store_id,n),e=>e.code==='external_delivery_not_configured');assert.equal(requests.length,2);
});
