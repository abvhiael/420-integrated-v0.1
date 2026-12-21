import {lstatSync,readFileSync} from 'node:fs';
import {startPrivateEvidenceAuthority} from './private-evidence-authority.mjs';
const path=process.env.LIFTD_EVIDENCE_AUTHORITY_CONFIG_FILE;
if(!path||!/^\/run\/secrets\/[A-Za-z0-9_-]+$/.test(path))throw Error('EVIDENCE_AUTHORITY_MANAGED_CONFIG_REQUIRED');
const stat=lstatSync(path);
if(!stat.isFile()||(stat.mode&0o077)!==0||stat.size>262144)throw Error('EVIDENCE_AUTHORITY_CONFIG_PERMISSIONS');
let running;try{running=await startPrivateEvidenceAuthority(JSON.parse(readFileSync(path,'utf8')))}catch{throw Error('EVIDENCE_AUTHORITY_STARTUP_DENIED')}
let closing=false;
const stop=()=>{if(closing)return;closing=true;void running.stop().then(()=>process.exit(0),()=>process.exit(1))};
process.once('SIGTERM',stop);process.once('SIGINT',stop);
