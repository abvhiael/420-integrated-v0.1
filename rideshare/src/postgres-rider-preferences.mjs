import { validatePreferences } from './rider-preferences.mjs';
// PostgreSQL executes UPSERT conflicts atomically; no read/then-write race.
export function createPostgresRiderPreferenceStore(pool) {
  if(!pool || typeof pool.query !== 'function'||typeof pool.connect !== 'function')throw Error('DATABASE_UNAVAILABLE');
  const tx=async(accountId,guard,work)=>{
    const db=await pool.connect();try{
      await db.query('BEGIN');
      await db.query("SET LOCAL lock_timeout='3s'");
      await db.query("SELECT pg_advisory_xact_lock(hashtextextended($1,0))",['liftd:preferences:'+accountId]);
      await guard();const result=await work(db);await guard();await db.query('COMMIT');return result;
    }catch(e){try{await db.query('ROLLBACK')}catch{}throw e}finally{db.release()}
  };
  return Object.freeze({
    async read(accountId) {
      const {rows} = await pool.query(
        'SELECT revision, preferences FROM liftd.rider_preferences WHERE account_id=$1',
        [accountId]);
      if(!rows.length)return null;
      const revision=Number(rows[0].revision);
      if(!Number.isSafeInteger(revision)||revision<1)throw Error('INVALID_STORED_REVISION');
      return {revision,preferences:validatePreferences(rows[0].preferences)};
    },
    async compareAndSwap(accountId,expectedRevision,preferences,guard=async()=>{}) {
      const valid=validatePreferences(preferences);
      return tx(accountId,guard,async db=>{const {rowCount}=expectedRevision===0
        ? await db.query(
          "INSERT INTO liftd.rider_preferences(account_id,revision,preferences) VALUES($1,1,$2::jsonb) ON CONFLICT(account_id) DO NOTHING",
          [accountId,JSON.stringify(valid)])
        : await db.query(
          "UPDATE liftd.rider_preferences SET revision=revision+1,preferences=$3::jsonb,updated_at=now() WHERE account_id=$1 AND revision=$2::bigint",
          [accountId,expectedRevision,JSON.stringify(valid)]);
      return rowCount===1;});
    },
    async delete(accountId,guard=async()=>{}){
      // Preserve revision tombstone to reject stale replay after privacy erasure.
      await tx(accountId,guard,db=>db.query(
        `INSERT INTO liftd.rider_preferences(account_id,revision,preferences)
         VALUES($1,1,'{}'::jsonb)
         ON CONFLICT(account_id) DO UPDATE
           SET revision=liftd.rider_preferences.revision+1,
               preferences='{}'::jsonb,updated_at=now()`,
        [accountId]));
    }
  });
}
