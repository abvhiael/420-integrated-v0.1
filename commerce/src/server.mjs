import { Database } from './database.mjs';
import { acquireWriter, validateDeliveryKey, purgePrivateData } from './recovery.mjs';
import { RequestAuth } from './security.mjs';
import { RpcAuthority } from './authority.mjs';
import { Projection } from './projection.mjs';
import { ProjectionWorker } from './worker.mjs';
import { CommerceService } from './service.mjs';
import { commerceServer } from './http.mjs';
import {ExternalProjections} from './external-projections.mjs';
import {CommerceAdmission,SharedServices} from './shared-services.mjs';
import {readDeployment,installDeploymentBoundary} from './deployment.mjs';

process.umask(0o077);
let writer,db,authority,server,timer,activeTick,stopped=false;
function log(event,extra={}){console.log(JSON.stringify({event,...extra}));}
function release(){try{authority?.rpc.destroy();}finally{try{db?.close();}finally{writer?.release();}}}
try {
  const {config,port,host,path,deliveryKey,proxyToken}=readDeployment();
  writer=acquireWriter(path);db=new Database(writer.path);authority=new RpcAuthority(config);
  purgePrivateData(db,Date.now());validateDeliveryKey(db,deliveryKey);
  const projection=new Projection(db,authority,{...config,contracts:config.contracts}),worker=new ProjectionWorker(projection,authority,config);
  const externalProjections=new ExternalProjections(projection,config);
  const admission=new CommerceAdmission(config,{credential:process.env.COMMERCE_COMPLIANCE_TOKEN??''});
  const sharedServices=new SharedServices(config,{notificationsCredential:process.env.COMMERCE_NOTIFICATIONS_TOKEN??''});
  const service=new CommerceService(db,authority,projection,{chainId:config.chainId,deliveryKey,externalProjections,admission,sharedServices});
  service.reconcileTaxonomy(config.globalTaxonomy??[]);
  const auth=new RequestAuth(db,{origin:config.origin,chainId:config.chainId,verifyContractSignature:(...args)=>authority.verifyContractSignature(...args)});
  server=commerceServer(service,auth,{origin:config.origin});
  installDeploymentBoundary(server,projection,proxyToken);
  const tick=async()=>{
    try{service.purge();}catch{log('commerce_retention_unavailable');}
    try{await worker.syncOnce();}catch{log('commerce_projection_unavailable',{state:projection.health().state});}
    if(!stopped)timer=setTimeout(()=>{activeTick=tick();},10000);
  };
  await authority.snapshot();
  try{await worker.syncOnce();}catch{log('commerce_indexer_startup_degraded',{state:projection.health().state});}
  await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,host,()=>{server.removeListener('error',reject);resolve();});});
  log('commerce_listening',{environment:config.environment,chainId:config.chainId,projection:projection.health().state});
  timer=setTimeout(()=>{activeTick=tick();},10000);
  const shutdown=()=>{
    if(stopped)return;stopped=true;clearTimeout(timer);
    const deadline=setTimeout(()=>{log('commerce_shutdown_deadline');process.exit(1);},15000);deadline.unref();
    server.close(async()=>{try{await activeTick;release();clearTimeout(deadline);log('commerce_stopped');process.exitCode=0;}catch{log('commerce_shutdown_failed');process.exitCode=1;}});
  };
  process.once('SIGTERM',shutdown);process.once('SIGINT',shutdown);
}catch {
  // Never emit manifest contents, credentials, filesystem paths or upstream exception text.
  log('commerce_startup_failed');try{release();}catch{}process.exitCode=1;
}
