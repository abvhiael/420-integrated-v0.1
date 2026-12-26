import { hash, requireThat, bytes32, wallet, integer, Fault } from './security.mjs';

export const marketTopics = {
  ListingPublished: 'ListingRegistry420', ListingCancelled: 'ListingRegistry420',
  OrderCreated: 'OrderRegistry420', PaymentRecorded: 'OrderRegistry420', FulfillmentRecorded: 'OrderRegistry420', OrderCompleted: 'OrderRegistry420', OrderCancelled: 'OrderRegistry420', OrderDisputed: 'OrderRegistry420', RefundRecorded: 'OrderRegistry420',
};
const states = { PaymentRecorded: 'PAID', FulfillmentRecorded: 'FULFILLED', OrderCompleted: 'COMPLETED', OrderCancelled: 'CANCELLED', OrderDisputed: 'DISPUTED', RefundRecorded: 'REFUNDED' };
// Indexer lifecycleState is derived presentation, not immutable log identity.
// JSON object insertion order also has no bearing on log identity.
const stable=value=>Array.isArray(value)?value.map(stable):value&&typeof value==='object'?Object.fromEntries(Object.keys(value).sort().map(k=>[k,stable(value[k])])):value;
const immutable=e=>JSON.stringify(stable({...e,lifecycleState:null}));
const uint=(v,bits=256)=>{requireThat(typeof v==='string'&&/^(0|[1-9][0-9]{0,77})$/.test(v)&&BigInt(v)<2n**BigInt(bits),'event_fields');return v;};
const word=v=>requireThat(typeof v==='string'&&/^0x[0-9a-f]{64}$/.test(v),'event_fields');
const fieldsByEvent={
 ListingPublished:['listingId','revision','seller','itemClass','assetRef','metadataHash','policyId','saleMechanism','settlementAdapterId','quoteAsset','unitPrice','quantity','expiresAt','active'],
 ListingCancelled:['listingId','revision','seller'],
 OrderCreated:['orderId','listingId','listingRevision','buyer','seller','quantity','paymentAsset','totalAmount','settlementAdapterId'],
 PaymentRecorded:['orderId','paymentRef'],FulfillmentRecorded:['orderId','fulfillmentHash'],
 OrderCompleted:['orderId'],OrderCancelled:['orderId'],OrderDisputed:['orderId','disputeHash'],RefundRecorded:['orderId','paymentRef']
};
export class Projection {
  constructor(db, authority, { chainId, contracts, startHeight, startParentHash, now = Date.now }) {
    this.db = db; this.authority = authority; this.chainId = chainId; this.contracts = contracts; this.now = now;
    this.startHeight = startHeight; this.startParentHash = startParentHash; this.busy=false; this.outboxBusy=false;
    integer(startHeight, 1, Number.MAX_SAFE_INTEGER); bytes32(startParentHash);
    requireThat(!this.db.get('SELECT 1 FROM projection_checkpoints WHERE chain_id<>?',chainId),'projection_chain_mismatch',503);
    this.db.run('INSERT OR IGNORE INTO projection_checkpoints VALUES(?,\'v1\',NULL,?,?,?,1,?,0)', chainId, startParentHash, startHeight - 1, startHeight - 1, 0);
    const cp=this.db.get('SELECT * FROM projection_checkpoints WHERE chain_id=?',chainId),first=this.db.get('SELECT height,parent_hash FROM projection_blocks ORDER BY height LIMIT 1');
    requireThat(cp.stream_version==='v1'&&cp.schema_version===1&&(first?first.height===startHeight&&first.parent_hash===startParentHash:cp.height===startHeight-1&&cp.canonical_block_hash===startParentHash&&cp.finalized_height===startHeight-1),'projection_seed_mismatch',503);
  }
  health() {
    const row = this.db.get('SELECT * FROM projection_checkpoints WHERE chain_id=?', this.chainId);
    return { authoritative: false, chainId: this.chainId, blockHash: row.canonical_block_hash, height: row.height, finalizedHeight: row.finalized_height, updatedAt: row.updated_at, state: row.halted ? 'halted' : row.updated_at===0||this.now() - row.updated_at > 120000 ? 'stale' : 'ready' };
  }
  halt(code) {
    this.db.run('UPDATE projection_checkpoints SET halted=1 WHERE chain_id=?', this.chainId);
    this.db.audit('projection', null, code, this.chainId, this.now());
    throw new Fault(code, 503);
  }
  // Headers come from the canonical RPC authority, never an untrusted event field.
  // This consumes shared IndexerEventBatch420 envelopes, not eth_getLogs.
  async ingest(batch, headers) {
    requireThat(!this.busy,'projection_busy',503);this.busy=true;
    try{return await this.ingestBatch(batch,headers);}finally{this.busy=false;}
  }
  async ingestBatch(batch, headers) {
    requireThat(batch?.streamVersion === 'v1' && batch.authoritative === false && Array.isArray(batch.events) && batch.events.length <= 1000 && Array.isArray(headers) && headers.length > 0 && headers.length <= 256 && (batch.nextCursor === null || typeof batch.nextCursor === 'string' && batch.nextCursor.length <= 4096), 'invalid_batch');
    const verified = await this.authority.verifyBlocks(headers);
    if(verified !== true)return this.halt('unverified_blocks');
    if (this.health().state === 'halted') throw new Fault('projection_halted', 503);
    const cp = this.db.get('SELECT * FROM projection_checkpoints WHERE chain_id=?', this.chainId);
    let previous;
    for (const header of headers) {
      integer(header.height, 0, Number.MAX_SAFE_INTEGER); bytes32(header.hash); bytes32(header.parentHash); requireThat(typeof header.finalized === 'boolean', 'invalid_finality');
      if (previous && (header.height !== previous.height + 1 || header.parentHash !== previous.hash || (!previous.finalized&&header.finalized))) return this.halt('unknown_ancestry');
      const old = this.db.get('SELECT * FROM projection_blocks WHERE height=?', header.height);
      if (old && old.hash !== header.hash && (old.finalized || header.height <= cp.finalized_height)) return this.halt('finalized_mismatch');
      if(header.height<=cp.finalized_height&&!header.finalized)return this.halt('finality_regression');
      previous = header;
    }
    if(headers[0].finalized&&headers[0].height>cp.finalized_height+1)return this.halt('finality_gap');
    const first = headers[0], parent = this.db.get('SELECT * FROM projection_blocks WHERE height=?', first.height - 1);
    const expectedParent = first.height === this.startHeight ? this.startParentHash : first.height - 1 === cp.height ? cp.canonical_block_hash : parent?.hash;
    // Initial seeded checkpoint is also a valid ancestor; unknown ancestor halts.
    if (first.parentHash !== expectedParent || first.height > cp.height + 1) return this.halt('unknown_ancestry');
    const byHeight = new Map(headers.map(h => [h.height, h]));
    let prior=null;for (const event of batch.events) {this.validateEvent(event, byHeight);const p=event.provenance,pos=[Number(p.blockNumber),p.transactionIndex,p.logIndex];requireThat(!prior||pos[0]>prior[0]||pos[0]===prior[0]&&(pos[1]>prior[1]||pos[1]===prior[1]&&pos[2]>prior[2]),'event_order');prior=pos;}
    this.db.transaction(() => {
      const conflict = headers.find(h => { const old = this.db.get('SELECT hash FROM projection_blocks WHERE height=?', h.height); return old && old.hash !== h.hash; });
      if (conflict) {
        this.db.run("UPDATE projection_meta SET value=value+1 WHERE key='generation'");
        const generation=this.db.get("SELECT value FROM projection_meta WHERE key='generation'").value;
        const delivered=this.db.iterate('SELECT o.* FROM projection_outbox o JOIN event_inbox e ON e.event_id=o.event_id WHERE e.canonical=1 AND e.block_number>=? AND o.attempts>0 AND o.invalidated=0 AND o.operation=\'projection_changed\'',conflict.height);
        for(const row of delivered)this.db.run('INSERT OR IGNORE INTO projection_outbox(id,event_id,operation,payload_ref) VALUES(?,?,\'projection_retracted\',?)',hash(`retract:${generation}:${row.id}`),row.event_id,row.payload_ref);
        this.db.run('UPDATE event_inbox SET canonical=0 WHERE block_number>=? AND canonical=1', conflict.height);
        this.db.run('UPDATE projection_outbox SET invalidated=1 WHERE operation=\'projection_changed\' AND event_id IN (SELECT event_id FROM event_inbox WHERE canonical=0)');
        this.db.run('DELETE FROM projection_blocks WHERE height>=?', conflict.height);
      }
      for (const h of headers) this.db.run('INSERT INTO projection_blocks VALUES(?,?,?,?) ON CONFLICT(height) DO UPDATE SET finalized=MAX(finalized,excluded.finalized)', h.height, h.hash, h.parentHash, +h.finalized);
      const affected=new Set();
      for (const event of batch.events) {
        const p = event.provenance, payload = immutable(event), digest = hash(payload), old = this.db.get('SELECT payload_hash,payload,canonical FROM event_inbox WHERE event_id=?', event.id);
        requireThat(!old || hash(old.payload)===old.payload_hash&&immutable(JSON.parse(old.payload))===payload, 'event_payload_conflict', 409);
        const h = byHeight.get(Number(p.blockNumber));
        this.db.run('INSERT OR IGNORE INTO event_inbox VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,1)', event.id, p.chainId, Number(p.blockNumber), p.blockHash, p.transactionHash, p.transactionIndex, p.logIndex, wallet(p.contractAddress), event.topic, digest, payload, h.finalized ? 'finalized' : 'included', this.now());
        this.db.run("UPDATE event_inbox SET canonical=1,finality=CASE WHEN finality='finalized' OR ?=1 THEN 'finalized' ELSE 'included' END WHERE event_id=?", +h.finalized, event.id);
        if(!old||!old.canonical){affected.add(event.objectKey);const generation=this.db.get("SELECT value FROM projection_meta WHERE key='generation'").value;
          this.db.run('INSERT OR IGNORE INTO projection_outbox(id,event_id,operation,payload_ref) VALUES(?,?,?,?)', hash(`${generation}:${event.id}`), event.id, 'projection_changed', event.objectKey ?? event.id);}
      }
      this.db.run("UPDATE event_inbox SET finality='finalized' WHERE canonical=1 AND block_hash IN (SELECT hash FROM projection_blocks WHERE finalized=1)");
      if(conflict)this.rebuildRows();else{for(const key of affected)this.rebuildObject(key);for(const table of ['catalogue_projection','order_projection'])this.db.run('UPDATE '+table+' SET finalized=1 WHERE finalized=0 AND block_hash IN (SELECT hash FROM projection_blocks WHERE finalized=1)');}
      const last = headers.at(-1), finalized = this.db.get('SELECT MAX(height) AS n FROM projection_blocks WHERE finalized=1').n ?? cp.finalized_height;
      const head = this.db.get('SELECT height,hash FROM projection_blocks ORDER BY height DESC LIMIT 1');
      this.db.run('UPDATE projection_checkpoints SET cursor=?,canonical_block_hash=?,height=?,finalized_height=?,updated_at=? WHERE chain_id=?', batch.nextCursor, head.hash, head.height, finalized, batch.caughtUp===false?0:this.now(), this.chainId);
      requireThat(last.height <= head.height, 'checkpoint_failure');
    });
    return this.health();
  }
  validateEvent(event, headers) {
    requireThat(event.streamVersion === 'v1' && event.authoritative === false && event.source === 'protocol' && event.protocol === '420Market' && event.topic === `${event.protocol}.${event.eventName}` && Object.hasOwn(marketTopics, event.eventName), 'invalid_event');
    const p = event.provenance; requireThat(p?.chainId === this.chainId && /^[0-9]+$/.test(p.blockNumber), 'event_chain');
    integer(Number(p.blockNumber),0,Number.MAX_SAFE_INTEGER);requireThat(String(Number(p.blockNumber))===p.blockNumber,'event_block');
    bytes32(p.blockHash); bytes32(p.transactionHash); integer(p.transactionIndex,0,100000); integer(p.logIndex,0,100000);
    const h = headers.get(Number(p.blockNumber)); requireThat(h?.hash === p.blockHash, 'event_block');
    requireThat(wallet(p.contractAddress) === wallet(this.contracts[marketTopics[event.eventName]].address), 'unknown_emitter');
    requireThat(event.id === ['420evt','v1',this.chainId.toLowerCase(),p.blockHash.toLowerCase(),p.transactionHash.toLowerCase(),String(p.logIndex)].join(':'), 'event_identity');
    requireThat(event.fields && typeof event.fields === 'object' && JSON.stringify(event.fields).length <= 16000, 'event_fields');
    const keyField = event.eventName.startsWith('Listing') ? 'listingId' : 'orderId';
    const key = event.fields[keyField]; bytes32(key);
    requireThat(event.objectKey === `${keyField}:${key}`, 'event_object');
    const f=event.fields,expected=fieldsByEvent[event.eventName];
    requireThat(!Array.isArray(f)&&Object.keys(f).length===expected.length&&expected.every(k=>Object.hasOwn(f,k)),'event_fields');
    for(const k of expected){
      if(['seller','buyer','quoteAsset','paymentAsset'].includes(k))requireThat(wallet(f[k])===f[k],'event_fields');
      else if(['revision','listingRevision'].includes(k)){uint(f[k],32);requireThat(BigInt(f[k])>0n,'event_fields');}
      else if(k==='expiresAt')uint(f[k],64);
      else if(['unitPrice','quantity','totalAmount'].includes(k))uint(f[k]);
      else if(k==='active')requireThat(typeof f[k]==='boolean','event_fields');
      else {word(f[k]);if(['orderId','listingId','paymentRef','disputeHash','fulfillmentHash'].includes(k))bytes32(f[k]);}
    }
    if(event.eventName==='ListingPublished')requireThat(f.active&&BigInt(f.quantity)>0n,'listing_fields');
    if(event.eventName==='OrderCreated')requireThat(BigInt(f.quantity)>0n&&BigInt(f.totalAmount)>0n,'event_fields');
  }
  rebuildRows() {
    this.db.run('DELETE FROM catalogue_projection'); this.db.run('DELETE FROM order_projection');
    // Stream deterministic ordering; do not materialize the whole inbox in JS.
    for (const row of this.db.iterate('SELECT * FROM event_inbox WHERE canonical=1 ORDER BY block_number,tx_index,log_index'))this.applyRow(row);
  }
  rebuildObject(key){
    const listing=key.startsWith('listingId:');this.db.run(listing?'DELETE FROM catalogue_projection WHERE listing_id=?':'DELETE FROM order_projection WHERE order_id=?',key.slice(key.indexOf(':')+1));
    for(const row of this.db.iterate("SELECT * FROM event_inbox WHERE canonical=1 AND json_extract(payload,'$.objectKey')=? ORDER BY block_number,tx_index,log_index",key))this.applyRow(row);
  }
  applyRow(row){
      requireThat(hash(row.payload)===row.payload_hash, 'inbox_integrity', 503);
      const e = JSON.parse(row.payload), f = e.fields, name = e.eventName;
      const h=this.db.get('SELECT hash FROM projection_blocks WHERE height=?',row.block_number);requireThat(h&&row.block_hash===h.hash,'inbox_integrity',503);
      this.validateEvent(e,new Map([[row.block_number,h]]));
      if (name === 'ListingPublished') {
        const current=this.db.get('SELECT payload FROM catalogue_projection WHERE listing_id=?',f.listingId);if(current){const prior=JSON.parse(current.payload);requireThat(prior.seller===f.seller&&BigInt(f.revision)===BigInt(prior.revision)+1n,'listing_history_conflict',503);}
        this.db.run('INSERT INTO catalogue_projection VALUES(?,?,?,?,?) ON CONFLICT(listing_id) DO UPDATE SET payload=excluded.payload,block_hash=excluded.block_hash,block_number=excluded.block_number,finalized=excluded.finalized', f.listingId, JSON.stringify(f), row.block_hash, row.block_number, +(row.finality === 'finalized'));
      }
      else if (name === 'ListingCancelled') {
        const current = this.db.get('SELECT payload FROM catalogue_projection WHERE listing_id=?', f.listingId);
        requireThat(current,'listing_history_incomplete',503);const prior=JSON.parse(current.payload);requireThat(prior.revision===f.revision&&prior.seller===f.seller&&prior.active,'listing_history_conflict',503);
        this.db.run('UPDATE catalogue_projection SET payload=?,block_hash=?,block_number=?,finalized=? WHERE listing_id=?', JSON.stringify({ ...prior, active:false }), row.block_hash,row.block_number,+(row.finality === 'finalized'),f.listingId);
      } else {
        const current = this.db.get('SELECT payload FROM order_projection WHERE order_id=?', f.orderId);
        const prior=current?JSON.parse(current.payload):null;
        const allowed={CREATED:['PaymentRecorded','OrderCancelled'],PAID:['FulfillmentRecorded','OrderDisputed','RefundRecorded'],FULFILLED:['OrderCompleted','OrderDisputed','RefundRecorded'],DISPUTED:['RefundRecorded']};
        requireThat(name==='OrderCreated'?!prior:!prior||allowed[prior.status]?.includes(name),'order_history_conflict',503);
        const payload = name === 'OrderCreated' ? { ...f, status:'CREATED' } : prior ? { ...prior, ...f, status:states[name] } : null;
        requireThat(payload, 'order_history_incomplete', 503);
        this.db.run('INSERT INTO order_projection VALUES(?,?,?,?,?) ON CONFLICT(order_id) DO UPDATE SET payload=excluded.payload,block_hash=excluded.block_hash,block_number=excluded.block_number,finalized=excluded.finalized', f.orderId, JSON.stringify(payload),row.block_hash,row.block_number,+(row.finality === 'finalized'));
      }
  }
  async rebuild() {
    requireThat(!this.busy,'projection_busy',503);this.busy=true;
    try{
      const cp=this.db.get('SELECT * FROM projection_checkpoints WHERE chain_id=?',this.chainId);
      let parent=this.startParentHash,height=this.startHeight-1,finalized=height;
      for(;;){const headers=this.db.all('SELECT height,hash,parent_hash AS parentHash,finalized FROM projection_blocks WHERE height>? ORDER BY height LIMIT 256',height).map(h=>({...h,finalized:!!h.finalized}));if(!headers.length)break;
        for(const h of headers){requireThat(h.height===height+1&&h.parentHash===parent&&(!h.finalized||finalized===height),'rebuild_checkpoint',503);height=h.height;parent=h.hash;if(h.finalized)finalized=height;}
        requireThat(await this.authority.verifyBlocks(headers)===true,'rebuild_authority',503);
      }
      requireThat(height===cp.height&&parent===cp.canonical_block_hash&&finalized===cp.finalized_height,'rebuild_checkpoint',503);
      requireThat(!this.db.get('SELECT 1 FROM event_inbox e LEFT JOIN projection_blocks b ON b.height=e.block_number AND b.hash=e.block_hash WHERE e.canonical=1 AND (b.hash IS NULL OR e.chain_id<>? OR e.finality<>CASE WHEN b.finalized=1 THEN \'finalized\' ELSE \'included\' END) LIMIT 1',this.chainId),'rebuild_checkpoint',503);
      this.db.transaction(()=>{this.rebuildRows();this.db.run('UPDATE projection_checkpoints SET halted=0,updated_at=? WHERE chain_id=?',cp.updated_at,this.chainId);});return this.health();
    }finally{this.busy=false;}
  }
  async deliverOutbox(sink) {
    requireThat(this.health().state === 'ready','projection_unavailable',503);
    requireThat(!this.outboxBusy,'outbox_busy',503);
    this.outboxBusy=true;
    try {
    for (const row of this.db.all('SELECT * FROM projection_outbox WHERE delivered_at IS NULL AND invalidated=0 ORDER BY rowid LIMIT 100')) {
      if(this.db.run('UPDATE projection_outbox SET attempts=attempts+1 WHERE id=? AND invalidated=0 AND delivered_at IS NULL',row.id).changes!==1)continue;
      // Sink must deduplicate the stable key. A crash after send before commit is replayable.
      await sink({ idempotencyKey:row.id,eventId:row.event_id,operation:row.operation,objectId:row.payload_ref,authoritative:false });
      this.db.run('UPDATE projection_outbox SET delivered_at=? WHERE id=? AND invalidated=0 AND delivered_at IS NULL',this.now(),row.id);
    }
    } finally { this.outboxBusy=false; }
  }
}
