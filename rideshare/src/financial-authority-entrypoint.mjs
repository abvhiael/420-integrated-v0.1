import {lstatSync,readFileSync} from 'node:fs';
import {startFinancialAuthority} from './financial-authority.mjs';
const path=process.env.LIFTD_FINANCIAL_CONFIG_FILE;
if(!path||!/^\/run\/secrets\/[A-Za-z0-9_-]+$/.test(path))throw Error('FINANCIAL_MANAGED_CONFIG_REQUIRED');
const stat=lstatSync(path);if(!stat.isFile()||(stat.mode&0o077)!==0||stat.size>262144)throw Error('FINANCIAL_CONFIG_PERMISSIONS');
let service;try{service=await startFinancialAuthority(JSON.parse(readFileSync(path,'utf8')))}catch{throw Error('FINANCIAL_STARTUP_DENIED')}
let closing=false;const stop=()=>{if(closing)return;closing=true;void service.stop().then(()=>process.exit(0),()=>process.exit(1))};
process.once('SIGINT',stop);process.once('SIGTERM',stop);
