import {lstatSync,readFileSync} from 'node:fs';
import {startSafetyAuthority} from './safety-authority-owner.mjs';
const path=process.env.LIFTD_SAFETY_AUTHORITY_CONFIG_FILE;
if(!path||!/^\/run\/secrets\/[A-Za-z0-9_-]+$/.test(path))throw Error('SAFETY_MANAGED_CONFIG_REQUIRED');
const st=lstatSync(path);if(!st.isFile()||(st.mode&0o077)!==0||st.size>262144)throw Error('SAFETY_CONFIG_PERMISSIONS');
let service;try{service=await startSafetyAuthority(JSON.parse(readFileSync(path,'utf8')))}catch{throw Error('SAFETY_STARTUP_DENIED')}
let closing=false;const stop=()=>{if(closing)return;closing=true;void service.stop().then(()=>process.exit(0),()=>process.exit(1))};
process.once('SIGTERM',stop);process.once('SIGINT',stop);
