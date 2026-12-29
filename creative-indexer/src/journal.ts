import type {Pool,PoolClient} from 'pg';
import type {CanonicalEvent} from './types.js';

export async function creativeTransaction<T>(pool:Pool,work:(c:PoolClient)=>Promise<T>):Promise<T>{
 const c=await pool.connect();
 try{
  await c.query('BEGIN');
  await c.query("SET LOCAL lock_timeout='5s'; SET LOCAL statement_timeout='30s'");
  // All projections share the same provenance journal and block table.
  await c.query('SELECT pg_advisory_xact_lock(420,5)');
  const value=await work(c);await c.query('COMMIT');return value;
 }catch(e){await c.query('ROLLBACK');throw e}finally{c.release()}
}
export async function appendCreativeEvents(c:PoolClient,events:CanonicalEvent[],project:(c:PoolClient,e:CanonicalEvent)=>Promise<void>,finalized:boolean){
 const ordered=[...events].sort((a,b)=>a.blockNumber-b.blockNumber||a.logIndex-b.logIndex||a.eventKey.localeCompare(b.eventKey));
 for(const e of ordered){
  if(!Number.isSafeInteger(e.blockNumber)||e.blockNumber<0||!Number.isSafeInteger(e.logIndex)||e.logIndex<0||!e.eventKey||!e.blockHash||!e.txHash||!e.moduleKey||!e.eventType)throw Error('invalid canonical event');
  const args=[e.eventKey,e.blockNumber,e.blockHash,e.txHash,e.logIndex,e.moduleKey,e.eventType,JSON.stringify(e.payload)];
  const b=await c.query(`INSERT INTO indexed_blocks(block_number,block_hash,canonical,finalized)
   VALUES($1,$2,true,$3) ON CONFLICT(block_number) DO UPDATE SET finalized=indexed_blocks.finalized OR EXCLUDED.finalized
   WHERE indexed_blocks.block_hash=EXCLUDED.block_hash AND indexed_blocks.canonical RETURNING block_number`,[e.blockNumber,e.blockHash,finalized]);
  if(b.rowCount!==1)throw Error('indexed block provenance conflict; explicit canonical reconciliation required');
  const old=await c.query(`SELECT event_key FROM event_journal WHERE event_key=$1 AND block_number=$2 AND block_hash=$3
    AND tx_hash=$4 AND log_index=$5 AND module_key=$6 AND event_type=$7 AND payload=$8::jsonb`,args);
  if(old.rowCount===1)continue;
  const inserted=await c.query(`INSERT INTO event_journal(event_key,block_number,block_hash,tx_hash,log_index,module_key,event_type,payload)
    VALUES($1,$2,$3,$4,$5,$6,$7,$8::jsonb) ON CONFLICT DO NOTHING RETURNING event_key`,args);
  if(inserted.rowCount!==1)throw Error('event replay provenance or payload mismatch');
  await project(c,e);
 }
}
