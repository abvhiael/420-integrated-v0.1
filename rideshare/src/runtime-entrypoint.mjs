import {readFileSync,lstatSync} from 'node:fs';
import {startApplicationRuntime} from './application-runtime.mjs';
const path=process.env.LIFTD_DEPLOY_CONFIG_FILE;
if(!path||!/^\/run\/secrets\/[A-Za-z0-9_-]+$/.test(path))throw Error('DEPLOY_MANAGED_CONFIG_REQUIRED');
const stat=lstatSync(path);
if(!stat.isFile()||(stat.mode&0o077)!==0||stat.size>262144)throw Error('DEPLOY_MANAGED_CONFIG_PERMISSIONS');
let app;
try{
 const config=JSON.parse(readFileSync(path,'utf8'));
 app=await startApplicationRuntime(config,{host:'127.0.0.1',port:8080});
}catch{throw Error('LIFTD_APPLICATION_STARTUP_DENIED')}
let closing=false;
const shutdown=()=>{if(closing)return;closing=true;void app.stop().then(()=>process.exit(0),()=>process.exit(1))};
process.once('SIGTERM',shutdown);
process.once('SIGINT',shutdown);
