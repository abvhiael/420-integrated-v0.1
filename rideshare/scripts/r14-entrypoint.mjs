import {loadR14Runtime} from '../src/r14-managed-config.mjs';
import {verifyRuntimePolicy} from '../src/r14-database-policy.mjs';
import {createDatabasePool} from '../src/postgres-store.mjs';
import {startApplicationRuntime} from '../src/application-runtime.mjs';
import {createAdmittedRuntime} from '../src/admitted-runtime.mjs';
let pool,app,timer,closing=false,inflight;
async function stop(code){
 if(closing)return;closing=true;clearInterval(timer);
 try{await inflight;await app?.stop();await pool?.end()}catch{code=1}
 process.exit(code)
}
try{
 const {config,options}=loadR14Runtime();
 const database=new URL(config.databaseUrl).pathname.slice(1);
 pool=createDatabasePool(options);
 const ready=()=>verifyRuntimePolicy(pool,database);
 await ready();
 if(process.argv.length===3&&process.argv[2]==='--readiness-only'){
  // No domain endpoints or worker execution in this explicitly non-operational mode.
  app=createAdmittedRuntime({config,pool,readiness:ready,host:'127.0.0.1',port:8080});
  await app.start();
 }else if(process.argv.length===2){
  app=await startApplicationRuntime(config,{host:'127.0.0.1',port:8080});
  timer=setInterval(()=>{if(inflight||closing)return;inflight=ready().catch(()=>{console.error('R14_DATABASE_AUTHORITY_LOST');setImmediate(()=>void stop(1))}).finally(()=>{inflight=undefined})},10000);
 }else throw Error('R14_ENTRYPOINT_ARGUMENT_DENIED');
 process.once('SIGTERM',()=>void stop(0));process.once('SIGINT',()=>void stop(0));
}catch{console.error('R14_STARTUP_DENIED');await stop(1)}
