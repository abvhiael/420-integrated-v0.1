import {readFileSync,writeFileSync,mkdirSync,lstatSync,realpathSync,existsSync} from 'node:fs';
import {resolve,dirname,join,isAbsolute} from 'node:path';
import {timingSafeEqual} from 'node:crypto';
import {hash,requireThat} from './security.mjs';

const hex=v=>typeof v==='string'&&/^[a-fA-F0-9]{64}$/.test(v);
const network=v=>typeof v==='string'&&/^[1-9][0-9]{0,19}$/.test(v);
const safeOrigin=(value,local)=>{
  const u=new URL(value);
  requireThat(u.origin===value&&!u.username&&!u.password&&(local?u.hostname==='127.0.0.1'&&['http:','https:'].includes(u.protocol):u.protocol==='https:'),'invalid_deployment_origin',503);
  return u.origin;
};
export function readDeployment(env=process.env){
  const environment=env.COMMERCE_DEPLOYMENT_ENV,chainId=env.COMMERCE_EXPECTED_CHAIN_ID,mode=env.COMMERCE_LISTEN_MODE;
  requireThat(['local','testnet'].includes(environment)&&network(chainId),'deployment_environment_required',503);
  const local=environment==='local';
  requireThat(mode===(local?'loopback':'render'),'invalid_listener_mode',503);
  const manifest=readFileSync(env.COMMERCE_MANIFEST_FILE);
  requireThat(/^[a-f0-9]{64}$/.test(env.COMMERCE_MANIFEST_SHA256??'')&&hash(manifest)===env.COMMERCE_MANIFEST_SHA256,'unapproved_manifest',503);
  const config=JSON.parse(manifest);
  requireThat(config.environment===environment&&config.chainId===chainId&&config.origin===safeOrigin(env.COMMERCE_PUBLIC_ORIGIN,local),'deployment_manifest_mismatch',503);
  requireThat(hex(env.COMMERCE_DELIVERY_KEY_HEX),'missing_delivery_key',503);
  const proxyToken=env.COMMERCE_PROXY_TOKEN??'';
  requireThat((local&&!proxyToken||hex(proxyToken))&&(!proxyToken||proxyToken.toLowerCase()!==env.COMMERCE_DELIVERY_KEY_HEX.toLowerCase())&&(local||proxyToken),'invalid_proxy_credential',503);
  const port=Number(env.PORT??8080);
  requireThat(/^[1-9][0-9]{0,4}$/.test(String(env.PORT??8080))&&port<=65535,'invalid_port',503);
  const root=env.COMMERCE_STORAGE_ROOT;
  requireThat(typeof root==='string'&&isAbsolute(root)&&resolve(root)===root&&root!==dirname(root)&&(local||root.startsWith('/var/data/')),'invalid_persistent_storage',503);
  if(!local){
    const mounts=readFileSync('/proc/self/mountinfo','utf8').split('\n');
    requireThat(mounts.some(line=>line.split(' ')[4]==='/var/data'),'persistent_disk_not_mounted',503);
  }
  const path=join(root,environment+'-'+chainId+'.sqlite');
  requireThat(env.COMMERCE_DB_FILE===path,'database_network_path_mismatch',503);
  // Never silently create a replacement volume if the configured mount is absent.
  requireThat(existsSync(dirname(root))&&realpathSync(dirname(root))===dirname(root),'storage_parent_unavailable',503);
  if(!existsSync(root))mkdirSync(root,{mode:0o700});
  const dir=lstatSync(root);
  requireThat(dir.isDirectory()&&!dir.isSymbolicLink()&&realpathSync(root)===root&&(dir.mode&0o077)===0,'private_storage_required',503);
  const marker=join(root,'deployment-identity.json'),identity=JSON.stringify({environment,chainId,origin:config.origin})+'\n';
  if(!existsSync(marker)){
    requireThat(!existsSync(path),'unbound_existing_database',503);
    try{writeFileSync(marker,identity,{flag:'wx',mode:0o600});}catch(error){if(error.code!=='EEXIST')throw error;}
  }
  const markerInfo=lstatSync(marker);
  requireThat(markerInfo.isFile()&&markerInfo.nlink===1&&(markerInfo.mode&0o077)===0&&readFileSync(marker,'utf8')===identity,'storage_network_mismatch',503);
  for(const suffix of ['','-wal','-shm','-journal','.writer-lock.sqlite']){
    const candidate=path+suffix;
    try{const info=lstatSync(candidate);requireThat(info.isFile()&&info.nlink===1&&(info.mode&0o077)===0,'unsafe_database_file',503);}
    catch(error){if(error.code!=='ENOENT')throw error;}
  }
  return {config,port,host:local?'127.0.0.1':'0.0.0.0',path,deliveryKey:Buffer.from(env.COMMERCE_DELIVERY_KEY_HEX,'hex'),proxyToken};
}
export function installDeploymentBoundary(server,projection,proxyToken){
  const handler=server.listeners('request')[0];
  server.removeListener('request',handler);
  const authorized=value=>!proxyToken||hex(value)&&timingSafeEqual(Buffer.from(value),Buffer.from(proxyToken));
  server.on('request',(req,res)=>{
    const send=(status,state)=>{res.writeHead(status,{'Content-Type':'application/json','Cache-Control':'no-store','X-Content-Type-Options':'nosniff',...(!req.complete?{Connection:'close'}:{})});res.end(JSON.stringify({status:state}));};
    if(req.method==='GET'&&req.url==='/healthz')return send(200,'alive');
    // No API traffic reaches the application unless the trusted proxy credential matches.
    if(!authorized(req.headers['x-commerce-proxy-token']))return send(403,'forbidden');
    delete req.headers['x-commerce-proxy-token'];
    if(req.method==='GET'&&req.url==='/readyz'){
      try{const state=projection.health().state;return send(state==='ready'?200:503,state);}
      catch{return send(503,'unavailable');}
    }
    return handler(req,res);
  });
}
