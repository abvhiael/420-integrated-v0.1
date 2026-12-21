import {writeOperationalCode} from './privacy-telemetry.mjs';
import {bearerPattern} from './auth.mjs';
import {createServer} from 'node:http';
import {createDatabasePool} from './postgres-store.mjs';
import {createApplication} from './application-composition.mjs';
import {runInRequest} from './runtime-provider.mjs';
import {validateDeploymentConfig} from './deployment-security.mjs';

const fail=code=>{throw Object.assign(new Error(code),{code})};
const integer=(v,min,max)=>Number.isSafeInteger(v)&&v>=min&&v<=max;
const json=(res,status,body,extra={})=>{
 if(res.headersSent||res.destroyed)return;
 res.writeHead(status,{'content-type':'application/json','cache-control':'no-store','x-content-type-options':'nosniff','connection':'close',...extra});
 res.end(JSON.stringify(body));
};
/** Internal-only HTTP adapter. Never trusts Host, forwarded identity, or forwarded client IP. */
export function createApplicationRuntime({config,application,host='127.0.0.1',port=8080,dispatchIntervalMs=5000}){
 const attestation=validateDeploymentConfig(config),limits=config.limits;
 if(!['127.0.0.1','::1'].includes(host))fail('DEPLOY_BIND_DENIED');
 if(!integer(port,0,65535)||!integer(config.application?.ratePerMinute,1,600)||!integer(config.application?.maxConcurrent,1,32)||
  typeof application?.handle!=='function'||typeof application?.ready!=='function'||!integer(dispatchIntervalMs,20,60000))fail('APPLICATION_CONFIGURATION_REQUIRED');
 const maxBytes=Math.min(limits.requestBytes,8192),rate=config.application.ratePerMinute,maxActive=config.application.maxConcurrent;
 let active=0,windowStart=performance.now(),used=0,listening=false;
 const sockets=new Set();
 let dispatchHealthy=true,privacyHealthy=true,stopping=false,inflight=null,timer=null;
 const hasWorker=typeof application.runDispatchExpiry==='function';
 async function sweep(){const results=await Promise.allSettled([application.runDispatchExpiry(),...(application.runPrivacyRetention?[application.runPrivacyRetention()]:[])]);dispatchHealthy=results[0].status==='fulfilled'&&results[0].value?.busy!==true;privacyHealthy=!results[1]||results[1].status==='fulfilled';if(!dispatchHealthy)writeOperationalCode('LIFTD_DISPATCH_EXPIRY_INCOMPLETE');if(!privacyHealthy)writeOperationalCode('LIFTD_PRIVACY_RETENTION_INCOMPLETE')}
 const schedule=()=>{if(hasWorker&&!stopping)timer=setTimeout(()=>{inflight=sweep().finally(()=>{inflight=null;schedule()})},dispatchIntervalMs)};
 const server=createServer({maxHeaderSize:40960,connectionsCheckingInterval:1000},async(req,res)=>{
  const send=(status,body,headers)=>json(res,status,body,headers);
  if(!req.url?.startsWith('/')||req.url.startsWith('//')||req.url.length>2048||req.url.includes('\\')||req.url.includes('#'))return send(400,{error:'INVALID_REQUEST'});
  const singleton=new Set(['authorization','origin','content-type','content-length','idempotency-key','transfer-encoding']);
  const seen=new Set();
  for(let i=0;i<req.rawHeaders.length;i+=2){
   const key=req.rawHeaders[i].toLowerCase();
   if(singleton.has(key)&&seen.has(key))return send(400,{error:'INVALID_REQUEST'});
   seen.add(key);
  }
  const origin=req.headers.origin;
  const travel=config.application?.communications?.travelOrigin,travelAllowed=['https://travel.420integrated.org','https://420travel.420integrated.org'].includes(travel)&&origin===travel&&/^\/v1\/rideshare\/trips\/[A-Za-z0-9_-]+\/travel-handoff\/[A-Za-z0-9_-]+$/.test(req.url)&&(req.method==='GET'||req.method==='OPTIONS'&&req.headers['access-control-request-method']==='GET');
  if(origin!==undefined&&(req.url.startsWith('/v1/rideshare/internal/')||origin!==attestation.origin&&!travelAllowed))return send(403,{error:'ORIGIN_DENIED'});
  const cors=origin?{'access-control-allow-origin':origin,'vary':'Origin'}:{};
  if(req.url==='/internal/live'&&req.method==='GET')return send(200,{live:true});
  const now=performance.now();if(now-windowStart>=60000){windowStart=now;used=0}
  if(active>=maxActive||used>=rate)return send(429,{error:'RATE_LIMITED'},{'retry-after':'60',...cors});
  used++;active++;
  const controller=new AbortController();
  const timer=setTimeout(()=>{controller.abort();send(504,{error:'REQUEST_TIMEOUT'},cors);req.pause()},limits.timeoutMs);
  const abort=()=>controller.abort();
  req.once('aborted',abort);res.once('close',abort);
  try{
   await runInRequest(controller.signal,async()=>{
    if(req.url==='/internal/ready'&&req.method==='GET'){
     const state=await application.ready();
     if(!controller.signal.aborted)send(state?.ready===true&&dispatchHealthy&&privacyHealthy?200:503,state?.ready===true&&dispatchHealthy&&privacyHealthy?{ready:true,releaseSha:attestation.releaseSha}:{ready:false});
     return;
    }
    if(!req.url.startsWith('/v1/rideshare/'))return send(404,{error:'NOT_FOUND'},cors);
    if(req.method==='OPTIONS'){
     if(!origin||!['GET','POST','PUT','DELETE'].includes(req.headers['access-control-request-method']))return send(403,{error:'ORIGIN_DENIED'},cors);
     res.writeHead(204,{...cors,'access-control-allow-methods':travelAllowed?'GET':'GET,POST,PUT,DELETE','access-control-allow-headers':'authorization,content-type,idempotency-key','cache-control':'no-store','connection':'close'});res.end();return;
    }
    if(!['GET','POST','PUT','DELETE'].includes(req.method))return send(405,{error:'METHOD_NOT_ALLOWED'},cors);
    const length=req.headers['content-length'];
    if((length!==undefined&&(!/^\d+$/.test(length)||Number(length)>maxBytes))||
       (req.headers['content-encoding']!==undefined&&req.headers['content-encoding']!=='identity'))return send(413,{error:'REQUEST_TOO_LARGE'},cors);
    if(['GET','DELETE'].includes(req.method)&&(req.headers['transfer-encoding']||Number(length)>0))return send(400,{error:'INVALID_REQUEST'},cors);
    const authorization=req.headers.authorization;
    const mobileSignIn=attestation.environment==='testnet'&&!!config.application?.mobileSso&&(/^\/v1\/rideshare\/mobile\/(start|exchange)$/.test(req.url)&&req.method==='POST'||/^\/v1\/rideshare\/mobile\/callback\?/.test(req.url)&&req.method==='GET');
    if(!mobileSignIn&&(typeof authorization!=='string'||authorization.length>32775||!bearerPattern.test(authorization)))return send(401,{error:'BEARER_REQUIRED'},cors);
    const chunks=[];let total=0;
    if(['POST','PUT'].includes(req.method)){
     // Read at most the configured budget even for chunked bodies; timeout aborts the iterator.
     const body=await new Promise((resolve,reject)=>{
      const finish=()=>{cleanup();resolve(Buffer.concat(chunks))};
      const error=()=>{cleanup();reject(Error('REQUEST_ABORTED'))};
      const data=chunk=>{total+=chunk.length;if(total>maxBytes){req.pause();cleanup();reject(Object.assign(Error('REQUEST_TOO_LARGE'),{tooLarge:true}));return}chunks.push(chunk)};
      const cleanup=()=>{req.off('data',data);req.off('end',finish);req.off('error',error);controller.signal.removeEventListener('abort',error)};
      if(controller.signal.aborted)return error();
      req.on('data',data);req.once('end',finish);req.once('error',error);controller.signal.addEventListener('abort',error,{once:true});
     });
     chunks.length=0;chunks.push(body);
    }
    controller.signal.throwIfAborted();
    const headers=new Headers(typeof authorization==='string'?{authorization}:{});
    for(const h of ['content-type','idempotency-key','origin','cookie'])if(typeof req.headers[h]==='string')headers.set(h,req.headers[h]);
    const request=new Request(attestation.origin+req.url,{method:req.method,headers,signal:controller.signal,...(['POST','PUT'].includes(req.method)?{body:chunks[0]}:{})});
    const response=await application.handle(request);
    const body=await response.text();
    if(controller.signal.aborted||res.destroyed||res.headersSent)return;
    const location=response.headers.get('location');
    if(response.status===303&&mobileSignIn&&location?.match(/^liftd-preview:\/\/callback\?code=[A-Za-z0-9_-]{43}&state=[A-Za-z0-9_-]{43}$/)){res.writeHead(303,{location,'cache-control':'no-store','referrer-policy':'no-referrer','connection':'close'});res.end();return}
    res.writeHead(response.status,{'content-type':'application/json','cache-control':'no-store','x-content-type-options':'nosniff','connection':'close',...cors});
    res.end(body);
   });
  }catch(e){if(!controller.signal.aborted)send(e?.tooLarge?413:503,{error:e?.tooLarge?'REQUEST_TOO_LARGE':'SERVICE_UNAVAILABLE'},cors)}
  finally{clearTimeout(timer);active--;req.off('aborted',abort);res.off('close',abort)}
 });
 server.on('connection',socket=>{sockets.add(socket);socket.once('close',()=>sockets.delete(socket))});
 server.requestTimeout=limits.timeoutMs;server.headersTimeout=Math.min(limits.timeoutMs,15000);
 server.timeout=limits.timeoutMs+1000;server.maxRequestsPerSocket=1;server.maxConnections=maxActive*4;
 return Object.freeze({
  async start(){if(listening)fail('DEPLOY_ALREADY_STARTED');stopping=false;if(hasWorker){await sweep();if(!dispatchHealthy)fail('DISPATCH_EXPIRY_UNAVAILABLE');if(!privacyHealthy)fail('PRIVACY_RETENTION_UNAVAILABLE');}await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,host,()=>{server.off('error',reject);resolve()})});listening=true;schedule();return server.address()},
  async stop(){stopping=true;clearTimeout(timer);if(!listening)return;await new Promise((resolve,reject)=>{server.close(e=>e?reject(e):resolve());server.closeIdleConnections();for(const s of sockets)s.destroy()});await inflight;listening=false}
 });
}
export async function startApplicationRuntime(config,{host='127.0.0.1',port=8080}={}){
 validateDeploymentConfig(config);
 if(!config.application?.identityOwner||!config.application?.registryAuthority||!config.application?.canonicalFinancialOwner||!config.application?.communications||!config.application?.disputes||!config.application?.safetyOperations||!config.application?.privacyOperations)fail('CANONICAL_OWNER_CONFIGURATION_REQUIRED');
 if(config.tlsMode!=='trusted-terminator')fail('ISOLATED_TERMINATOR_REQUIRED');
 const url=new URL(config.databaseUrl);
 // pg's URL ssl options can override the explicit TLS policy. Strip only the validated sslmode.
 if([...url.searchParams.keys()].some(k=>k!=='sslmode'))fail('DEPLOY_DATABASE_OPTIONS_DENIED');
 url.searchParams.delete('sslmode');
 const pool=createDatabasePool({connectionString:url.href,ssl:{rejectUnauthorized:true,...(config.databaseCa?{ca:config.databaseCa}:{})},
  enableChannelBinding:true,statement_timeout:Math.min(config.limits.timeoutMs,10000),idle_in_transaction_session_timeout:Math.min(config.limits.timeoutMs,15000)});
 try{
  const application=createApplication({config,pool});
  const runtime=createApplicationRuntime({config,application,host,port});
  if((await application.ready()).ready!==true)fail('APPLICATION_DEPENDENCIES_UNAVAILABLE');
  await application.reconcilePrivacyRestore();
  await runtime.start();
  return Object.freeze({runtime,async stop(){await runtime.stop();await pool.end()}});
 }catch(e){await pool.end();throw e}
}
