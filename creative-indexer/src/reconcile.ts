import type {Pool} from 'pg';
import type {CanonicalEvent} from './types.js';
import {creativeTransaction,appendCreativeEvents} from './journal.js';
import {CreativeIndexerStore} from './store.js';
import {CatalogProjectionStore420} from './catalog-store.js';
import {StreamingSettlementProjectionStore420} from './streaming-settlement-store.js';

export interface CreativeCheckpoint {chainId:string; height:number; hash:string}
export interface VerifiedCreativeBatch {
 checkpoint:CreativeCheckpoint;
 // The source must enumerate the entire configured canonical history, including empty history.
 complete:true;
 events:CanonicalEvent[];
}
export interface CreativeCanonicalSource {
 load():Promise<VerifiedCreativeBatch>;
 verify(batch:VerifiedCreativeBatch):Promise<boolean>;
}
const catalogKinds=new Set(['RELEASE_CREATED','RELEASE_METADATA_UPDATED','RELEASE_TRACK_ADDED','RELEASE_TRACK_REMOVED','RELEASE_PUBLISHED','RELEASE_WITHDRAWN','CREATOR_PRESENTATION_UPDATED','RELEASE_PRESENTATION_UPDATED']);
const streamingKinds=new Set(['SETTLEMENT_EPOCH_COMMITTED','SETTLEMENT_EPOCH_FINALIZED','RECORDING_REVENUE_ALLOCATED','RECORDING_REVENUE_ALLOCATION_PROPOSED','ALLOCATION_ATTEMPT_ABANDONED','SETTLEMENT_ALLOCATION_PLAN_SELECTED','SETTLEMENT_ALLOCATED','STREAMING_ROYALTY_ROUTED']);
const baseKinds=new Set(['MODULE_REGISTERED','CREATOR_CREATED','WORK_REGISTERED','RECORDING_REGISTERED','RIGHTS_VERSION_SET','CREDIT_ACCEPTED','LICENSE_ISSUED','RIGHTS_TRANSFER_ACCEPTED','ROYALTY_SETTLED']);
/** Explicit full-history reconciliation. Never silently overwrites a competing block.
 * Rebuild and checkpoint publication share one transaction; any missing dependency,
 * changed source or rejected projection rolls back the entire previous view.
 */
export async function reconcileCreative420(pool:Pool,stores:{base:CreativeIndexerStore;catalog:CatalogProjectionStore420;streaming:StreamingSettlementProjectionStore420},source:CreativeCanonicalSource){
 const batch=structuredClone(await source.load()),cp=batch.checkpoint;
 if(batch.complete!==true||!/^[1-9][0-9]*$/.test(cp?.chainId)||!Number.isSafeInteger(cp.height)||cp.height<0||!/^0x[0-9a-f]{64}$/.test(cp.hash)||batch.events.length>100000||batch.events.some(e=>e.blockNumber>cp.height||!/^0x[0-9a-f]{64}$/.test(e.blockHash)||!/^0x[0-9a-f]{64}$/.test(e.txHash))||!await source.verify(batch))throw Error('unverified complete Creative history');
 return creativeTransaction(pool,async c=>{
  await c.query(`CREATE TABLE IF NOT EXISTS creative_canonical_checkpoint(singleton BOOLEAN PRIMARY KEY CHECK(singleton),chain_id TEXT NOT NULL,height BIGINT NOT NULL,hash TEXT NOT NULL)`);
  const prior=await c.query('SELECT chain_id FROM creative_canonical_checkpoint WHERE singleton=true');
  if(prior.rowCount&&prior.rows[0].chain_id!==cp.chainId)throw Error('Creative chain identity changed');
  // These are derived tables only. No canonical contract or financial records are mutated.
  await c.query(`TRUNCATE streaming_allocation_proposals, streaming_allocation_attempts, streaming_recording_allocations, streaming_settlements,
    release_presentations_current, release_presentation_revisions, creator_presentations_current, creator_presentation_revisions,
    catalog_release_tracks,catalog_releases,projection_meta,settlements,royalty_balances,royalty_pools,rights_transfers,licenses,
    contributor_credits,rights_shares,rights_versions,recordings,works,creator_profiles,protocol_modules,event_journal,indexed_blocks`);
  await appendCreativeEvents(c,batch.events,async(db,e)=>{
   if(catalogKinds.has(e.eventType))return stores.catalog.projectCanonicalEvent(db,e);
   if(streamingKinds.has(e.eventType))return stores.streaming.projectCanonicalEvent(db,e);
   if(baseKinds.has(e.eventType))return stores.base.projectCanonicalEvent(db,e);
   throw Error('unsupported native Creative event: '+e.eventType);
  },true);
  if(!await source.verify(batch))throw Error('Creative checkpoint changed during reconciliation');
  await c.query(`INSERT INTO creative_canonical_checkpoint(singleton,chain_id,height,hash) VALUES(true,$1,$2,$3)
   ON CONFLICT(singleton) DO UPDATE SET height=excluded.height,hash=excluded.hash`,[cp.chainId,cp.height,cp.hash]);
  return cp;
 });
}
