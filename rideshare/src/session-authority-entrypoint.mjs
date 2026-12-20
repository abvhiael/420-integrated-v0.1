import {lstatSync,readFileSync} from 'node:fs';
import {startSessionGrantAuthority} from './session-grant-authority.mjs';
const path=process.env.LIFTD_AUTHORITY_CONFIG_FILE;
if(!path||!/^\/run\/secrets\/[A-Za-z0-9_-]+$/.test(path))throw Error('AUTHORITY_MANAGED_CONFIG_REQUIRED');
const stat=lstatSync(path);
if(!stat.isFile()||(stat.mode&0o077)!==0||stat.size>262144)throw Error('AUTHORITY_CONFIG_PERMISSIONS');
let running;
try{running=await startSessionGrantAuthority(JSON.parse(readFileSync(path,'utf8')))}catch{throw Error('AUTHORITY_STARTUP_DENIED')}
let closing=false;
const stop=()=>{if(closing)return;closing=true;void running.stop().then(()=>process.exit(0),()=>process.exit(1))};
process.once('SIGINT',stop);process.once('SIGTERM',stop);
