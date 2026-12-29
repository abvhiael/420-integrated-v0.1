import test from 'node:test';import assert from 'node:assert/strict';
import {CreativeIndexerStore} from '../src/store.js';import {CatalogProjectionStore420} from '../src/catalog-store.js';import {StreamingSettlementProjectionStore420} from '../src/streaming-settlement-store.js';import {reconcileCreative420} from '../src/reconcile.js';import type {CanonicalEvent} from '../src/types.js';
const hash=(n:string)=>'0x'+n.repeat(64);
test('R15 canonical journal rejects conflicting replay and atomically reconstructs fork',async()=>{
 const base=new CreativeIndexerStore(),catalog=new CatalogProjectionStore420(),streaming=new StreamingSettlementProjectionStore420();
 try{await base.applySchema();await catalog.applySchema();await streaming.applySchema();await streaming.reset();await catalog.reset();await base.reset();
 const e:CanonicalEvent={eventKey:'creator:1',blockNumber:1,blockHash:hash('1'),txHash:hash('2'),logIndex:0,moduleKey:'CREATOR_PROFILE',eventType:'CREATOR_CREATED',payload:{creatorId:1,account:'0xcreator',label:'Creator'}};
 await base.ingest([e,e]);assert.equal((await base.pool.query('SELECT count(*)::int AS count FROM event_journal')).rows[0].count,1);
 await assert.rejects(base.ingest([{...e,blockHash:hash('3')}]));
 await assert.rejects(base.ingest([{...e,payload:{...e.payload,label:'altered'}}]));
 const replacement={...e,eventKey:'creator:2',blockHash:hash('4'),payload:{...e.payload,creatorId:2,label:'Replacement'}};
 const batch={complete:true as const,checkpoint:{chainId:'420',height:1,hash:hash('4')},events:[replacement]};
 await reconcileCreative420(base.pool,{base,catalog,streaming},{load:async()=>batch,verify:async()=>true});
 assert.equal((await base.pool.query('SELECT creator_id FROM creator_profiles')).rows[0].creator_id,'2');
 await assert.rejects(reconcileCreative420(base.pool,{base,catalog,streaming},{load:async()=>({...batch,events:[]}),verify:async()=>false}));
 assert.equal((await base.pool.query('SELECT count(*)::int AS count FROM creator_profiles')).rows[0].count,1);
 await reconcileCreative420(base.pool,{base,catalog,streaming},{load:async()=>({...batch,events:[]}),verify:async()=>true});
 assert.equal((await base.pool.query('SELECT count(*)::int AS count FROM creator_profiles')).rows[0].count,0);
 }finally{await Promise.all([base.close(),catalog.close(),streaming.close()])}
});
