import {constants,openSync,fstatSync,readFileSync,closeSync} from 'node:fs';
import {createHash,timingSafeEqual} from 'node:crypto';
import {validateDeploymentConfig} from './deployment-security.mjs';
const deny=code=>{throw Object.assign(Error(code),{code})};
const pin=v=>typeof v==='string'&&/^[a-f0-9]{64}$/.test(v)&&!/^0+$/.test(v);
export const sha256=b=>createHash('sha256').update(b).digest('hex');
// Read exactly the same opened inode that was checked. No symlink or permissive
// fallback, no credential-bearing environment variable, no secret in errors.
export function readPinnedFile(path,expected,{max=262144}={}){
 if(!pin(expected))deny('R14_MANAGED_DIGEST_REQUIRED');
 let fd;
 try{
  fd=openSync(path,constants.O_RDONLY|constants.O_NOFOLLOW|constants.O_NONBLOCK);
  const s=fstatSync(fd);
  if(!s.isFile()||s.uid!==process.getuid()||![0o400,0o600].includes(s.mode&0o777)||s.size<1||s.size>max)deny('R14_MANAGED_FILE_DENIED');
  const bytes=readFileSync(fd);
  if(bytes.length!==s.size||!timingSafeEqual(Buffer.from(sha256(bytes),'hex'),Buffer.from(expected,'hex')))deny('R14_MANAGED_DIGEST_MISMATCH');
  return bytes;
 }catch(e){deny(e?.code?.startsWith('R14_')?e.code:'R14_MANAGED_FILE_DENIED')}
 finally{if(fd!==undefined)closeSync(fd)}
}
export function strictDatabaseOptions(databaseUrl,role,ca){
 try{
  const u=new URL(databaseUrl);
  if(!['postgres:','postgresql:'].includes(u.protocol)||!u.hostname||!u.password||decodeURIComponent(u.username)!==role||
   !/^liftd_(runtime|migrator)$/.test(role)||u.hash||!/^\/[a-z][a-z0-9_]{1,62}$/.test(u.pathname)||
   [...u.searchParams].length!==1||u.searchParams.get('sslmode')!=='verify-full'||
   typeof ca!=='string'||!ca.includes('-----BEGIN CERTIFICATE-----'))deny('R14_DATABASE_CONFIG_DENIED');
  u.searchParams.delete('sslmode');
  return {connectionString:u.href,ssl:{rejectUnauthorized:true,ca},enableChannelBinding:true,statement_timeout:10000,idle_in_transaction_session_timeout:15000};
 }catch{deny('R14_DATABASE_CONFIG_DENIED')}
}
function readJson(path,expected){
 try{return JSON.parse(readPinnedFile(path,expected).toString('utf8'))}catch(e){deny(e?.code?.startsWith('R14_')?e.code:'R14_MANAGED_JSON_DENIED')}
}
export function loadR14Runtime(env=process.env){
 if(env.LIFTD_DEPLOY_CONFIG_FILE!=='/run/secrets/liftd-runtime-config'||!/^[a-f0-9]{40}$/.test(env.LIFTD_RELEASE_SHA??'')||/^0+$/.test(env.LIFTD_RELEASE_SHA))deny('R14_RELEASE_UNPINNED');
 const config=readJson(env.LIFTD_DEPLOY_CONFIG_FILE,env.LIFTD_CONFIG_SHA256);
 try{validateDeploymentConfig(config)}catch{deny('R14_RUNTIME_CONFIG_DENIED')}
 if(config.environment!=='testnet'||config.releaseSha!==env.LIFTD_RELEASE_SHA||config.databaseRole!=='liftd_runtime'||config.tlsMode!=='trusted-terminator')deny('R14_RUNTIME_CONFIG_DENIED');
 const ca=readPinnedFile('/run/secrets/liftd-db-ca',env.LIFTD_DB_CA_SHA256,{max:65536}).toString('utf8');
 if(config.databaseCa!==undefined&&config.databaseCa!==ca)deny('R14_DATABASE_CA_MISMATCH');
 const options=strictDatabaseOptions(config.databaseUrl,config.databaseRole,ca);
 return {config:{...config,databaseCa:ca},options,configurationDigest:env.LIFTD_CONFIG_SHA256};
}
export function loadR14Migrator(env=process.env){
 if(env.LIFTD_MIGRATOR_CONFIG_FILE!=='/run/secrets/liftd-migrator-config')deny('R14_MIGRATOR_CONFIG_DENIED');
 const config=readJson(env.LIFTD_MIGRATOR_CONFIG_FILE,env.LIFTD_MIGRATOR_SHA256);
 if(Object.keys(config).sort().join(',')!=='database,databaseUrl,environment,releaseSha'||config.environment!=='testnet'||
  !/^liftd_[a-z0-9_]+$/.test(config.database)||!/^[a-f0-9]{40}$/.test(config.releaseSha)||config.releaseSha!==env.LIFTD_RELEASE_SHA||
  new URL(config.databaseUrl).pathname!=='/'+config.database)deny('R14_MIGRATOR_CONFIG_DENIED');
 const ca=readPinnedFile('/run/secrets/liftd-db-ca',env.LIFTD_DB_CA_SHA256,{max:65536}).toString('utf8');
 return {database:config.database,options:strictDatabaseOptions(config.databaseUrl,'liftd_migrator',ca)};
}
