import { Database } from './database.mjs';
import { acquireWriter, copySnapshot, rotateDeliveryKey, validateDeliveryKey, purgePrivateData } from './recovery.mjs';
import { existsSync } from 'node:fs';
process.umask(0o077);
const [command,destination]=process.argv.slice(2),source=process.env.COMMERCE_DB_FILE;
function key(name){const value=process.env[name];if(!/^[a-fA-F0-9]{64}$/.test(value??''))throw new Error('invalid key');return Buffer.from(value,'hex');}
try {
  if(!source||!existsSync(source))throw new Error('database missing');
  if(command==='backup'||command==='restore') {
    if(!destination)throw new Error('destination required');
    console.log(JSON.stringify({operation:command,...await copySnapshot(source,destination)}));
  } else if(command==='rotate-key'||command==='purge') {
    const writer=acquireWriter(source);let db;
    try {
      db=new Database(writer.path);
      if(command==='rotate-key'){
        const oldKey=key('COMMERCE_DELIVERY_KEY_HEX'),newKey=key('COMMERCE_NEW_DELIVERY_KEY_HEX');
        validateDeliveryKey(db,oldKey);
        console.log(JSON.stringify({operation:command,rotated:rotateDeliveryKey(db,oldKey,newKey)}));
      }else console.log(JSON.stringify({operation:command,purged:purgePrivateData(db,Date.now())}));
    }finally{try{db?.close();}finally{writer.release();}}
  } else throw new Error('unsupported maintenance operation');
} catch { console.error('commerce maintenance failed'); process.exitCode=1; }
