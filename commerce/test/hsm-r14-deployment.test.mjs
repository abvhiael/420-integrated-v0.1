import test from 'node:test';
import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {spawn,spawnSync} from 'node:child_process';
import {mkdtempSync,mkdirSync,readFileSync,writeFileSync,rmSync,existsSync,statSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join,resolve} from 'node:path';
import {once} from 'node:events';
import {createHash,randomBytes} from 'node:crypto';
import {DatabaseSync} from 'node:sqlite';
import {createRequire} from 'node:module';
const {proxy}=await import(new URL('../../.hsm-deploy/pages/functions/v1/[[path]].js',import.meta.url));
const root=resolve(import.meta.dirname,'../..'),pkg=join(root,'.hsm-deploy/backend');
const require=createRequire(join(pkg,'commerce/package.json'));
const {Interface,keccak256,Wallet}=require('ethers');
const {RpcAuthority,ABIS,payComponents}=await import(join(pkg,'commerce/src/authority.mjs'));
const {authorityLinks,canonicalVersionResult}=await import(join(pkg,'commerce/src/authority-spec.mjs'));
const {signingMessage,hash}=await import(join(pkg,'commerce/src/security.mjs'));
const {readDeployment}=await import(join(pkg,'commerce/src/deployment.mjs'));
const b32=n=>'0x'+n.toString(16).padStart(64,'0'),address=n=>'0x'+n.toString(16).padStart(40,'0'),NOW=Date.now();
const registryABI=['function component(bytes32) view returns(tuple(bytes32 componentId,address implementation,bytes32 runtimeCodeHash,tuple(uint16 major,uint16 minor,uint16 patch) version,uint8 lifecycle))','function isActive(bytes32) view returns(bool)'];
function fixture(){
  const code='0x60006000',codeHash=keccak256(code);
  const config={chainId:'420',environment:'local',rpcUrl:'http://127.0.0.1:8545',registry:{address:address(10),codeHash},contracts:Object.fromEntries(Object.keys(ABIS).map((name,i)=>[name,{address:address(i+20),codeHash,versionResult:canonicalVersionResult(name),verified:true,...payComponents[name]?{componentId:payComponents[name],registryVersion:[1,0,0]}:{}}]))};
  const calls=[];let wrong=null;
  const wiring=authorityLinks;
  const rpc={send:async(method,args)=>{
    calls.push({method,args});if(wrong==='outage')throw new Error('rpc unavailable');
    if(method==='eth_chainId')return wrong==='chain'?'0x1':'0x1a4';
    if(method==='eth_getBlockByNumber')return wrong==='finality'?null:{hash:b32(100),parentHash:b32(99),number:'0x1',timestamp:'0x'+Math.floor((Date.now()-(wrong==='stale'?121000:0))/1000).toString(16)};
    if(method==='eth_getCode')return wrong==='code'?'0x6001':code;
    const [request]=args;
    const version=new Interface(['function protocolVersion() view returns(uint32)']);if(request.data===version.encodeFunctionData('protocolVersion'))return wrong==='version'?version.encodeFunctionResult('protocolVersion',[99]):canonicalVersionResult(request.to===config.registry.address?'Registry':Object.keys(config.contracts).find(name=>config.contracts[name].address===request.to));
    if(request.to===config.registry.address){const iface=new Interface(registryABI),parsed=iface.parseTransaction({data:request.data}),binding=Object.values(config.contracts).find(c=>c.componentId===parsed.args[0]);return iface.encodeFunctionResult(parsed.name,parsed.name==='isActive'?[wrong!=='registryActive']:[[parsed.args[0],wrong==='registryAddress'?address(999):binding.address,codeHash,[1,0,0],2]]);}
    const name=Object.keys(config.contracts).find(name=>config.contracts[name].address===request.to);
    for(const [owner,getter,target] of wiring){if(owner!==name)continue;const link=new Interface(['function '+getter+'() view returns(address)']);if(request.data===link.encodeFunctionData(getter))return link.encodeFunctionResult(getter,[wrong==='wiring'||wrong===getter?address(999):target==='Registry'?config.registry.address:config.contracts[target].address]);}
    const iface=new Interface(ABIS[name]),parsed=iface.parseTransaction({data:request.data});
    if(parsed.name==='deploymentChainId')return iface.encodeFunctionResult(parsed.name,[wrong==='adapterChain'?1:420]);
    if(parsed.name==='merchants')return iface.encodeFunctionResult(parsed.name,[address(100),b32(4),b32(5),1,true,1]);
    throw new Error('unhandled RPC '+name+'.'+parsed.name);
  }};
  return {config,calls,rpc,setWrong:value=>wrong=value,authority:new RpcAuthority(config,{rpc,now:()=>NOW})};
}
const digest=b=>createHash('sha256').update(b).digest('hex');
async function listen(handler){const server=createServer(handler);await new Promise(r=>server.listen(0,'127.0.0.1',r));return {server,origin:'http://127.0.0.1:'+server.address().port};}
const close=server=>new Promise(r=>server.close(r));
async function freePort(){const x=await listen((_q,r)=>r.end());const port=x.server.address().port;await close(x.server);return port;}
function configFor(dir,f,port,front,rpc,indexer){
 const manifest={...f.config,origin:front,rpcUrl:rpc,indexerUrl:indexer,startHeight:1,startParentHash:b32(99)};
 const file=join(dir,'approved.json'),bytes=JSON.stringify(manifest);writeFileSync(file,bytes,{mode:0o600});
 const storage=join(dir,'storage');
 return {manifest,env:{...process.env,COMMERCE_DEPLOYMENT_ENV:'local',COMMERCE_LISTEN_MODE:'loopback',COMMERCE_EXPECTED_CHAIN_ID:'420',COMMERCE_PUBLIC_ORIGIN:front,COMMERCE_MANIFEST_FILE:file,COMMERCE_MANIFEST_SHA256:digest(bytes),COMMERCE_STORAGE_ROOT:storage,COMMERCE_DB_FILE:join(storage,'local-420.sqlite'),COMMERCE_DELIVERY_KEY_HEX:randomBytes(32).toString('hex'),COMMERCE_PROXY_TOKEN:randomBytes(32).toString('hex'),PORT:String(port),COMMERCE_COMPLIANCE_TOKEN:'',COMMERCE_NOTIFICATIONS_TOKEN:''}};
}
async function start(env){
 const child=spawn(process.execPath,[join(pkg,'commerce/src/server.mjs')],{env,cwd:pkg,stdio:['ignore','pipe','pipe']});let output='';
 child.stdout.on('data',x=>output+=x);child.stderr.on('data',x=>output+=x);
 const exited=once(child,'exit');
 const stop=async()=>{if(child.exitCode===null&&child.signalCode===null)child.kill('SIGTERM');return exited;};
 const deadline=Date.now()+15000;
 try{while(Date.now()<deadline){
   if(child.exitCode!==null||child.signalCode!==null)throw Error('service startup failed: '+output);
   if(output.includes('commerce_listening'))return {child,stop,output:()=>output};
   await new Promise(r=>setTimeout(r,50));
 }throw Error('service startup deadline: '+output);}
 catch(e){child.kill('SIGKILL');await exited;throw e;}
}
async function badStart(env){
 const child=spawn(process.execPath,[join(pkg,'commerce/src/server.mjs')],{env,cwd:pkg,stdio:['ignore','pipe','pipe']});let output='';
 child.stdout.on('data',x=>output+=x);child.stderr.on('data',x=>output+=x);
 const [code]=await once(child,'exit');assert.equal(code,1);assert.match(output,/commerce_startup_failed/);assert.doesNotMatch(output,/commerce_listening/);return output;
}
test('R14 packaged backend real process, approved edge, signed same-origin GET, restart and SQLite retention', {timeout:60000},async t=>{
 const dir=mkdtempSync(join(tmpdir(),'hsm-r14-'));t.after(()=>rmSync(dir,{recursive:true,force:true}));
 const f=fixture();let outage=false;
 const rpc=await listen(async(q,r)=>{let chunks=[];for await(const c of q)chunks.push(c);const req=JSON.parse(Buffer.concat(chunks));try{const result=await f.rpc.send(req.method,req.params??[]);r.setHeader('content-type','application/json');r.end(JSON.stringify({jsonrpc:'2.0',id:req.id,result}));}catch{r.end(JSON.stringify({jsonrpc:'2.0',id:req.id,error:{code:-32000,message:'fixture rejected'}}));}});
 t.after(()=>close(rpc.server));
 const indexer=await listen((q,r)=>{r.setHeader('content-type','application/json');if(outage){r.statusCode=503;r.end('{}');return;}const data=q.url.startsWith('/v1/status')?{chainId:'420',indexedHead:'1',indexedHeadHash:b32(100),authoritative:false}:{items:[],nextCursor:null};r.end(JSON.stringify({apiVersion:'v1',data}));});t.after(()=>close(indexer.server));
 const front='http://127.0.0.1:8765',port=await freePort(),backend='http://127.0.0.1:'+port,{env}=configFor(dir,f,port,front,rpc.origin,indexer.origin);
 const edge={COMMERCE_DEPLOYMENT_ENV:'local',COMMERCE_PUBLIC_ORIGIN:front,COMMERCE_BACKEND_ORIGIN:backend,COMMERCE_PROXY_TOKEN:env.COMMERCE_PROXY_TOKEN};
 const route=(path,init={})=>proxy(new Request(front+path,init),edge);
 let child=await start(env);t.after(async()=>{if(child.child.exitCode===null&&child.child.signalCode===null)await child.stop();});
 assert.equal((await fetch(backend+'/healthz')).status,200);
 assert.equal((await fetch(backend+'/readyz')).status,403);
 assert.equal((await fetch(backend+'/readyz',{headers:{'x-commerce-proxy-token':env.COMMERCE_PROXY_TOKEN}})).status,200);
 assert.equal((await fetch(backend+'/v1/health')).status,403);
 assert.equal((await fetch(backend+'/v1/health',{headers:{'x-commerce-proxy-token':'é'.repeat(64)}})).status,403);
 assert.equal((await fetch(backend+'/healthz')).status,200);
 const health=await route('/v1/health');assert.equal(health.status,200);assert.equal((await health.json()).data.state,'ready');
 const buyer=Wallet.createRandom(),challenge=await route('/v1/auth/challenge',{method:'POST',headers:{Origin:front,'Content-Type':'application/json','x-commerce-proxy-token':'untrusted'},body:JSON.stringify({wallet:buyer.address})});assert.equal(challenge.status,200);
 const c=(await challenge.json()).data,path='/v1/checkout/history';
 const raw=Buffer.alloc(0),signature=await buyer.signMessage(signingMessage({...c,method:'GET',path,bodyHash:hash(raw)}));
 const headers={'Sec-Fetch-Site':'same-origin','x-commerce-wallet':buyer.address,'x-commerce-nonce':c.nonce,'x-commerce-signature':signature};
 const signed=await route(path,{headers});assert.equal(signed.status,200);assert.equal((await signed.json()).data.items.length,0);
 assert.equal((await route(path,{headers})).status,401);
 assert.equal((await route('/v1/health',{headers:{Origin:'https://attacker.invalid'}})).status,403);
 assert.equal((await proxy(new Request('http://127.0.0.1:9999/v1/health'),edge)).status,403);
 assert.equal((await proxy(new Request(front+'/v1/health'),{...edge,COMMERCE_DEPLOYMENT_ENV:'preview'})).status,503);
 assert.equal((await proxy(new Request(front+'/v1/health'),edge,async()=>new Response(null,{status:302,headers:{location:'https://attacker.invalid'}}))).status,502);
 assert.deepEqual(await child.stop(),[0,null]);
 assert.equal(statSync(env.COMMERCE_DB_FILE).mode&0o077,0);
 const db=new DatabaseSync(env.COMMERCE_DB_FILE,{readOnly:true});assert.equal(db.prepare('SELECT used FROM auth_nonces WHERE nonce=?').get(c.nonce).used,1);assert.equal(db.prepare('PRAGMA integrity_check').get().integrity_check,'ok');db.close();
 outage=true;child=await start(env);assert.match(child.output(),/commerce_indexer_startup_degraded/);
 assert.equal((await fetch(backend+'/healthz')).status,200);
 assert.equal((await fetch(backend+'/readyz',{headers:{'x-commerce-proxy-token':env.COMMERCE_PROXY_TOKEN}})).status,503);
 assert.equal((await (await route('/v1/health')).json()).data.state,'stale');
 assert.deepEqual(await child.stop(),[0,null]);
 outage=false;child=await start(env);assert.equal((await (await route('/v1/health')).json()).data.state,'ready');
 assert.equal((await route(path,{headers})).status,401);
 assert.deepEqual(await child.stop(),[0,null]);
 const backup=join(dir,'backup.sqlite'),restored=join(dir,'restored.sqlite');
 const maintenance=(source,command,dest)=>spawnSync(process.execPath,[join(pkg,'commerce/src/recovery-cli.mjs'),command,dest],{env:{...env,COMMERCE_DB_FILE:source},encoding:'utf8'});
 assert.equal(maintenance(env.COMMERCE_DB_FILE,'backup',backup).status,0);
 assert.equal(maintenance(backup,'restore',restored).status,0);
 const snapshot=new DatabaseSync(restored,{readOnly:true});assert.equal(snapshot.prepare('SELECT used FROM auth_nonces WHERE nonce=?').get(c.nonce).used,1);assert.equal(snapshot.prepare('PRAGMA integrity_check').get().integrity_check,'ok');snapshot.close();
});
test('R14 startup rejects wrong digest, network/profile, missing key, wrong listener and unavailable storage without leaking secret',{timeout:45000},async t=>{
 const dir=mkdtempSync(join(tmpdir(),'hsm-r14-invalid-'));t.after(()=>rmSync(dir,{recursive:true,force:true}));
 const f=fixture(),{env}=configFor(dir,f,await freePort(),'http://127.0.0.1:8765','http://127.0.0.1:1','http://127.0.0.1:1');
 for(const patch of [{COMMERCE_MANIFEST_SHA256:'0'.repeat(64)},{COMMERCE_EXPECTED_CHAIN_ID:'421'},{COMMERCE_DEPLOYMENT_ENV:'mainnet'},{COMMERCE_DELIVERY_KEY_HEX:''},{COMMERCE_LISTEN_MODE:'render'},{COMMERCE_STORAGE_ROOT:join(dir,'absent','volume'),COMMERCE_DB_FILE:join(dir,'absent','volume','local-420.sqlite')},{COMMERCE_PROXY_TOKEN:env.COMMERCE_DELIVERY_KEY_HEX}]){
   const output=await badStart({...env,...patch});assert.equal(output.includes(env.COMMERCE_DELIVERY_KEY_HEX),false);assert.equal(output.includes(env.COMMERCE_PROXY_TOKEN),false);
 }
 assert.equal(existsSync(env.COMMERCE_DB_FILE),false);
 const d=readDeployment(env);assert.equal(d.host,'127.0.0.1');assert.equal(d.path,env.COMMERCE_DB_FILE);
 writeFileSync(join(env.COMMERCE_STORAGE_ROOT,'deployment-identity.json'),JSON.stringify({environment:'testnet',chainId:'421',origin:'https://wrong.invalid'})+'\n',{mode:0o600});
 assert.throws(()=>readDeployment(env),e=>e.code==='storage_network_mismatch');
});
test('R14 manifest pair and public build validation reject backend secret fields and wrong network',{timeout:15000},t=>{
 const dir=mkdtempSync(join(tmpdir(),'hsm-r14-manifest-'));t.after(()=>rmSync(dir,{recursive:true,force:true}));
 const f=fixture(),front='http://127.0.0.1:8765',a={...f.config,origin:front},b={schema:'420-commerce-web-v1',environment:'local',chainId:'420',origin:front,apiUrl:front,registry:a.registry,contracts:a.contracts};
 const ap=join(dir,'backend.json'),bp=join(dir,'web.json');writeFileSync(ap,JSON.stringify(a));writeFileSync(bp,JSON.stringify(b));
 const env={...process.env,COMMERCE_DEPLOYMENT_ENV:'local',COMMERCE_EXPECTED_CHAIN_ID:'420',COMMERCE_PUBLIC_ORIGIN:front,COMMERCE_MANIFEST_SHA256:digest(readFileSync(ap)),COMMERCE_WEB_MANIFEST:bp,COMMERCE_WEB_MANIFEST_SHA256:digest(readFileSync(bp))};
 const exec=(script,args=[],e=env)=>spawnSync(process.execPath,[join(root,'commerce/deploy',script),...args],{env:e,encoding:'utf8'});
 assert.equal(exec('verify-manifest-pair.mjs',[ap,bp]).status,0);
 assert.equal(exec('validate-web-manifest.mjs').status,0);
 assert.notEqual(exec('validate-web-manifest.mjs',[],{...env,COMMERCE_DEPLOYMENT_ENV:'preview'}).status,0);
 assert.notEqual(exec('verify-manifest-pair.mjs',[ap,bp],{...env,COMMERCE_EXPECTED_CHAIN_ID:'421'}).status,0);
 writeFileSync(bp,JSON.stringify({...b,rpcUrl:'https://private.invalid'}));assert.notEqual(exec('validate-web-manifest.mjs',[],{...env,COMMERCE_WEB_MANIFEST_SHA256:digest(readFileSync(bp))}).status,0);
});

test('R14 monitor refuses stale, halted, wrong-network, oversized and unavailable health responses',async()=>{
 const {probeHealth}=await import('../deploy/monitor.mjs');
 const env={COMMERCE_PUBLIC_ORIGIN:'https://commerce.example.invalid',COMMERCE_EXPECTED_CHAIN_ID:'420'},clock=Date.now();
 const healthy={chainId:'420',authoritative:false,state:'ready',updatedAt:clock};
 const probe=(data,status=200)=>probeHealth(env,async(url,init)=>{assert.equal(url.href,env.COMMERCE_PUBLIC_ORIGIN+'/v1/health');assert.equal(init.redirect,'error');return new Response(JSON.stringify({data}),{status});},()=>clock);
 assert.equal(await probe(healthy),true);
 for(const data of [{...healthy,state:'halted'},{...healthy,state:'stale'},{...healthy,chainId:'421'},{...healthy,authoritative:true},{...healthy,updatedAt:clock-120001},{...healthy,updatedAt:clock+5001},{...healthy,extra:'x'.repeat(17000)}])assert.equal(await probe(data),false);
 assert.equal(await probe(healthy,503),false);
 assert.equal(await probeHealth(env,async()=>{throw Error('offline');}),false);
});
test('R14 packaged Pages routing and public/backend manifest templates are separated',()=>{
 const pages=join(root,'.hsm-deploy/pages');
 assert.deepEqual(JSON.parse(readFileSync(join(pages,'dist/_routes.json'))),{version:1,include:['/v1/*'],exclude:[]});
 assert.ok(existsSync(join(pages,'functions/v1/[[path]].js')));
 assert.match(readFileSync(join(pages,'wrangler.toml'),'utf8'),/pages_build_output_dir = ".\/dist"/);
 for(const environment of ['local','testnet']){
   const backend=JSON.parse(readFileSync(join(root,'commerce/deploy','backend-'+environment+'.template.json')));
   const web=JSON.parse(readFileSync(join(root,'commerce/deploy','web-'+environment+'.template.json')));
   assert.equal(backend.environment,environment);assert.equal(web.environment,environment);
   assert.equal(backend.chainId,null);assert.equal(web.chainId,null);
   assert.equal(Object.hasOwn(web,'rpcUrl'),false);assert.equal(Object.hasOwn(web,'indexerUrl'),false);
   assert.ok(Object.values(backend.contracts).every(b=>b.verified===false&&b.address===null));
 }
});
