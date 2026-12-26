import { DatabaseSync, backup } from 'node:sqlite';
import { mkdirSync, realpathSync, existsSync, statSync, chmodSync, openSync, closeSync, rmSync, lstatSync } from 'node:fs';
import { dirname, basename, resolve, join } from 'node:path';
import { encryptDelivery, decryptDelivery } from './security.mjs';

// The dedicated SQLite lock is held for the entire service/maintenance lifetime.
// The OS releases the transaction on abrupt exit; never delete the lock file.
export function acquireWriter(input) {
  if(typeof input!=='string'||!input||input===':memory:') throw new Error('persistent database path required');
  const absolute=resolve(input);
  mkdirSync(dirname(absolute),{recursive:true,mode:0o700});
  const path=existsSync(absolute)?realpathSync(absolute):join(realpathSync(dirname(absolute)),basename(absolute));
  if(existsSync(path)&&(!statSync(path).isFile()||statSync(path).nlink!==1)) throw new Error('invalid database file');
  const lockPath=path+'.writer-lock.sqlite';
  try { const info=lstatSync(lockPath); if(!info.isFile()||info.nlink!==1) throw new Error('invalid writer lock'); }
  catch(error) { if(error.code!=='ENOENT') throw error; }
  const lock=new DatabaseSync(lockPath);
  try { chmodSync(lockPath,0o600); lock.exec('PRAGMA busy_timeout=0; BEGIN IMMEDIATE'); }
  catch { lock.close(); throw new Error('commerce writer unavailable'); }
  let released=false;
  return {path,release(){if(!released){released=true;try{lock.exec('ROLLBACK');}finally{lock.close();}}}};
}
function checkKey(key) {
  if(!Buffer.isBuffer(key)||key.length!==32) throw new Error('invalid delivery key');
}
export function validateDeliveryKey(db,key) {
  checkKey(key);
  for(const row of db.iterate('SELECT order_id,store_id,encrypted_payload FROM customer_delivery')) {
    try { decryptDelivery(key,row.order_id,row.store_id,Buffer.from(row.encrypted_payload)); }
    catch { throw new Error('delivery key validation failed'); }
  }
}
// Offline only: caller owns the same writer lock as the service.
export function rotateDeliveryKey(db,oldKey,newKey) {
  checkKey(oldKey);checkKey(newKey);
  if(oldKey.equals(newKey)) throw new Error('replacement key must differ');
  return db.transaction(()=>{
    let count=0;
    // Do not modify a table while iterating its SQLite cursor.
    const rows=db.all('SELECT order_id,store_id,encrypted_payload FROM customer_delivery');
    for(const row of rows) {
      let value;
      try { value=decryptDelivery(oldKey,row.order_id,row.store_id,Buffer.from(row.encrypted_payload)); }
      catch { throw new Error('delivery key validation failed'); }
      db.run('UPDATE customer_delivery SET encrypted_payload=? WHERE order_id=?',encryptDelivery(newKey,row.order_id,row.store_id,value),row.order_id);
      count++;
    }
    return count;
  });
}
export function purgePrivateData(db,now) {
  return db.transaction(()=>{
    const removed=db.run('DELETE FROM customer_delivery WHERE purge_after<=?',now).changes;
    db.run('DELETE FROM auth_nonces WHERE expires_at<=?',now);
    if(removed)db.audit('retention',null,'delivery_purge',String(removed),now);
    return removed;
  });
}
function verifySnapshot(file) {
  const db=new DatabaseSync(file,{readOnly:true});
  try {
    if(db.prepare('PRAGMA integrity_check').all().some(row=>row.integrity_check!=='ok')||db.prepare('PRAGMA foreign_key_check').all().length)throw new Error('snapshot integrity failed');
    const versions=db.prepare('SELECT version FROM migrations ORDER BY version').all().map(row=>row.version);
    if(!versions.length||versions.length>10||versions.some((v,i)=>v!==i+1))throw new Error('snapshot schema invalid');
    return versions.length;
  } finally { db.close(); }
}
// Backup/restore to a new file only; neither overwrites an existing database.
// SQLite's backup API includes committed WAL contents, unlike copying the file.
export async function copySnapshot(source,destination) {
  if(!existsSync(source))throw new Error('source database missing');
  const writer=acquireWriter(source);
  let target,created=false,input;
  try {
    target=acquireWriter(destination);
    if([target.path,target.path+'-wal',target.path+'-shm',target.path+'-journal'].some(existsSync))throw new Error('snapshot destination already exists');
    verifySnapshot(writer.path);
    const fd=openSync(target.path,'wx',0o600);created=true;closeSync(fd);
    input=new DatabaseSync(writer.path,{readOnly:true});
    await backup(input,target.path);
    chmodSync(target.path,0o600);
    const version=verifySnapshot(target.path);
    return {version};
  } catch(error) {
    if(created)for(const suffix of ['','-wal','-shm','-journal'])rmSync(target.path+suffix,{force:true});
    throw error;
  } finally {try{input?.close();}finally{try{target?.release();}finally{writer.release();}}}
}
