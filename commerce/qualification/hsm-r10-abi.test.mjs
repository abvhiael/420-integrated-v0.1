import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';
import {Interface} from 'ethers';
import {descriptorsFromArtifact420} from '../../420-indexer/dist/src/abi-manifest.js';
import {ProtocolDecoderRegistry420} from '../../420-indexer/dist/src/protocol-decoder.js';
import {protocolObjectKey420} from '../../420-indexer/dist/src/lifecycle-reducer.js';
import {indexerEventEnvelope420} from '../../420-indexer/dist/src/event-stream.js';
import {marketTopics} from '../src/projection.mjs';
import {fixedPrice} from '../src/authority.mjs';
import {setup,b32,address,seller,buyer,batch,header} from '../test/fixtures.mjs';

test('HSM-R10 compiled Market ABI -> real Indexer decoder/envelope -> finalized Commerce projection and rebuild',async t=>{
 const f=setup();t.after(()=>f.close());
 const descriptors=[],interfaces={};
 for(const name of new Set(Object.values(marketTopics))){
   const artifact=JSON.parse(readFileSync(join(process.env.HSM_R10_ABI_DIR,name+'.sol',name+'.json'),'utf8'));
   interfaces[name]=new Interface(artifact.abi);
   descriptors.push(...descriptorsFromArtifact420('420Market',{name,address:f.contracts[name].address},{contractName:name,abi:artifact.abi}).filter(d=>marketTopics[d.eventName]===name));
 }
 assert.deepEqual(descriptors.map(d=>d.eventName).sort(),Object.keys(marketTopics).sort());
 const decoder=new ProtocolDecoderRegistry420(descriptors),events=[];
 const add=(eventName,args)=>{
   const name=marketTopics[eventName],iface=interfaces[name],encoded=iface.encodeEventLog(iface.getEvent(eventName),args);
   const log={address:f.contracts[name].address,topics:encoded.topics,data:encoded.data,blockNumber:1n,blockHash:b32(100),transactionHash:b32(200),transactionIndex:0,logIndex:events.length};
   const decoded=decoder.decode(log);assert.ok(decoded,eventName);
   const fields=JSON.parse(JSON.stringify(decoded.fields,(_,v)=>typeof v==='bigint'?v.toString():v));
   events.push(indexerEventEnvelope420({...decoded,chainId:'420',blockNumber:'1',objectKey:protocolObjectKey420(decoded),lifecycleState:null,fields}));
 };
 add('ListingPublished',[b32(2),1,seller.address,b32(12),b32(13),b32(3),b32(40),fixedPrice,b32(41),address(100),100,10,0,true]);
 const created=n=>add('OrderCreated',[b32(n),b32(2),1,buyer.address,seller.address,1,address(100),100,b32(41)]);
 created(50);add('PaymentRecorded',[b32(50),b32(60)]);add('FulfillmentRecorded',[b32(50),b32(61)]);add('OrderCompleted',[b32(50)]);
 created(51);add('OrderCancelled',[b32(51)]);
 created(52);add('PaymentRecorded',[b32(52),b32(62)]);add('OrderDisputed',[b32(52),b32(63)]);add('RefundRecorded',[b32(52),b32(64)]);
 add('ListingCancelled',[b32(2),1,seller.address]);
 await f.projection.ingest(batch(events),[header(1,b32(100),b32(99),true)]);
 const rows=f.db.all('SELECT * FROM order_projection ORDER BY order_id');
 assert.deepEqual(rows.map(r=>JSON.parse(r.payload).status),['COMPLETED','CANCELLED','REFUNDED']);
 assert.ok(rows.every(r=>r.finalized===1));
 const catalogue=f.db.all('SELECT * FROM catalogue_projection');assert.equal(JSON.parse(catalogue[0].payload).active,false);
 await f.projection.rebuild();assert.deepEqual(f.db.all('SELECT * FROM order_projection ORDER BY order_id'),rows);assert.deepEqual(f.db.all('SELECT * FROM catalogue_projection'),catalogue);
});
