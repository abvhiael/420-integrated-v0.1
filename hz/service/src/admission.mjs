import {createHmac} from "node:crypto";
const fail=()=>{throw Object.assign(Error("ADMISSION_UNAVAILABLE"),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
const defaults=Object.freeze({global:2400,peer:600,actor:360});
export function createAdmission420({pool,namespace,key,limits=defaults}){
 if(!pool?.connect||!Buffer.isBuffer(key)||key.length!==32||! /^[0-9a-f]{64}$/.test(namespace)||Object.keys(defaults).some(k=>!Number.isSafeInteger(limits[k])||limits[k]<1||limits[k]>100000))fail();
 const subject=(scope,id)=>createHmac("sha256",key).update(JSON.stringify(["420hz-admission-v1",namespace,scope,id])).digest("hex");
 async function consume(scope,id){
  if(!Object.hasOwn(defaults,scope)||typeof id!=="string"||!id.length||id.length>128)fail();
  const c=await pool.connect();let discard=false;
  try{
   await c.query("BEGIN");await c.query("SET LOCAL lock_timeout='2000ms'; SET LOCAL statement_timeout='3000ms'");
   await c.query("SELECT pg_advisory_xact_lock(hashtextextended($1,17))",[namespace]);
   const bucket=(await c.query("SELECT floor(extract(epoch FROM clock_timestamp())/60)::bigint AS bucket")).rows[0].bucket;
   await c.query("DELETE FROM hz_runtime_admission WHERE namespace=$1 AND bucket<$2::bigint-1",[namespace,bucket]);
   async function increment(s,i){
    const x=await c.query("INSERT INTO hz_runtime_admission(namespace,bucket,scope,subject,hits) VALUES($1,$2,$3,$4,1) ON CONFLICT(namespace,bucket,scope,subject) DO UPDATE SET hits=hz_runtime_admission.hits+1 WHERE hz_runtime_admission.hits<$5 RETURNING hits",[namespace,bucket,s,subject(s,i),limits[s]]);
    return x.rowCount===1;
   }
   const allowed=scope==="peer"?(await increment("global","all"))&&await increment("peer",id):await increment("actor",id);
   await c.query("COMMIT");return allowed;
  }catch{try{await c.query("ROLLBACK")}catch{discard=true}fail()}
  finally{c.release(discard)}
 }
 return Object.freeze({peer:id=>consume("peer",id),actor:id=>consume("actor",id),async ready(){try{await pool.query("SELECT subject FROM hz_runtime_admission WHERE namespace=$1 LIMIT 0",[namespace]);return true}catch{return false}}});
}
