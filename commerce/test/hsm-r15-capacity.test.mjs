import test from 'node:test';
import assert from 'node:assert/strict';
import {Wallet} from 'ethers';
import {setup,published,b32,address,seller} from './fixtures.mjs';
import {fixedPrice} from '../src/authority.mjs';

test('HSM-R15 concurrent independent buyers and merchants preserve tenant identity and noncustodial reservation boundaries',async t=>{
 const f=setup();t.after(()=>f.close());
 const actors=[seller,...Array.from({length:3},()=>Wallet.createRandom())],merchants=new Map(actors.map((a,i)=>[b32(1000+i),a.address.toLowerCase()]));
 f.source.merchant=async id=>({controller:merchants.get(id),active:merchants.has(id),status:1,payoutVersion:1});
 const stores=await Promise.all(actors.map(async (a,i)=>{
  const id=b32(1000+i),slug='r15-store-'+i;
  const store=await f.service.createStore(a.address,{merchantId:id,slug});
  await f.service.updateStore(a.address,store.store_id,{version:1,slug,status:'published'});
  const sku='R15-'+i,description='Synthetic product '+i;
  const draft=await f.service.product(a.address,store.store_id,{sku,description,media:[],publishState:'draft'});
  const listingId=b32(2000+i),listing={seller:a.address.toLowerCase(),metadataHash:draft.metadata_hash,revision:'1',active:true,quantity:'10',available:'10',unitPrice:'100',quoteAsset:address(100),expiresAt:'0',policyActive:true,adapterActive:true,reporterActive:true,saleMechanism:fixedPrice,policyId:b32(40),settlementAdapterId:b32(41)};
  f.listings.set(listingId,listing);
  await f.service.product(a.address,store.store_id,{id:draft.product_id,version:1,sku,description,media:[],publishState:'published',listingId,revision:1});
  return {store,listingId,listing,actor:a};
 }));
 const customers=Array.from({length:24},()=>Wallet.createRandom());
 const carts=customers.map((a,i)=>{const s=stores[i%stores.length];return {actor:a,s,cart:f.service.cart(a.address,{storeId:s.store.store_id,lines:[{listingId:s.listingId,revision:1,quantity:'2'}]})};});
 const key='r15-independent-checkout';
 const start=performance.now();
 const result=await Promise.all(carts.map(async ({actor,cart})=>f.service.prepare(actor.address,{cartId:cart.cart_id,cartVersion:1,idempotencyKey:key})));
 assert.equal(new Set(result.map(x=>x.attempts[0].orderId)).size,24);
 for(const [i,x] of result.entries()){assert.equal(x.paid,false);assert.equal(x.attempts[0].reserved,false);assert.equal(x.attempts[0].paymentAllowed,false);assert.equal(x.attempts[0].buyer,carts[i].actor.address.toLowerCase());}
 const retried=await Promise.all(carts.map(async ({actor,cart})=>f.service.prepare(actor.address,{cartId:cart.cart_id,cartVersion:1,idempotencyKey:key})));
 assert.deepEqual(retried,result);
 assert.equal(f.db.get('SELECT COUNT(*) AS n FROM checkout_attempts').n,24);
 assert.equal(f.db.get('SELECT COUNT(*) AS n FROM stores').n,4);
 await Promise.all(carts.map(async ({actor,cart},i)=>{const other=carts[(i+1)%carts.length].actor;await assert.rejects(()=>f.service.prepare(other.address,{cartId:cart.cart_id,cartVersion:1,idempotencyKey:key}),e=>e.code==='cart_unavailable');}));
 await Promise.all(stores.map(async (s,i)=>{const other=stores[(i+1)%stores.length].actor;await assert.rejects(()=>f.service.branding(other.address,s.store.store_id,{version:1,theme:'default',description:'cross tenant'}),e=>e.code==='forbidden');}));
 // More requested units than canonical inventory is permissible only as
 // non-reserving local intents. The canonical EVM tests own actual reservations.
 for(const s of stores){assert.equal(s.listing.available,'10');s.listing.available='0';}
 await Promise.all(carts.map(async ({actor},i)=>{await assert.rejects(()=>f.service.resumeCustomerOrder(actor.address,result[i].attempts[0].attemptId),e=>e.code==='listing_unavailable');}));
 assert.equal(f.db.get('SELECT COUNT(*) AS n FROM checkout_attempts').n,24);
 t.diagnostic(JSON.stringify({buyers:24,merchants:4,prepareRequests:48,uniqueOrders:24,reservedLocally:0,elapsedMs:performance.now()-start,scope:'local service and SQLite with synthetic canonical authority; actual EVM reservation conservation qualified separately'}));
});
