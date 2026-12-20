import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync,randomBytes,sign} from 'node:crypto';
import {createAuthenticator,samePrincipal} from '../src/auth.mjs';
import {createIdentityOwner,IDENTITY_STATUS_ENDPOINT,ownerTokenDigest} from '../src/identity-owner.mjs';
import {createRegistryAuthority} from '../src/registry-authority.mjs';
import {PROTOCOL_REGISTRY} from '../src/contract-discovery.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
const uuid='12345678-1234-4234-8234-123456789012',session='12345678-1234-4234-8234-123456789013';
const token=randomBytes(32).toString('base64url'),secret=randomBytes(32).toString('base64url');
const status={active:true,app:'liftd',subject:uuid,sessionId:session,sourceBinding:'a'.repeat(64),recoveryEpoch:1,expiresAt:500};
const root=issuer=>{const pair=generateKeyPairSync('rsa',{modulusLength:2048});return{pair,trust:{issuer,audience:'liftd-api',keys:{v1:pair.publicKey.export({type:'spki',format:'pem'})}}}};
const identity=root('identity'),grants=root('session');
const b64=x=>Buffer.from(JSON.stringify(x)).toString('base64url');
const jwt=claims=>{const body=b64({typ:'JWT',alg:'RS256',kid:'v1'})+'.'+b64(claims);return body+'.'+sign('RSA-SHA256',Buffer.from(body),grants.pair.privateKey).toString('base64url')};
const json=x=>new Response(JSON.stringify(x),{headers:{'content-type':'application/json'}});
const permission={action:'account.preferences',resource:'account:'+uuid};
test('actual 420ID scoped bearer digest, independent signed roles, expiry, recovery, rotation and revocation',async()=>{
 let ownerState={...status},now=100,grantPatch={},afterGrant=()=>{},checks=0;
 const owner=createIdentityOwner({secret},{clock:()=>now,transport:async(url,opts)=>{
  assert.equal(url,IDENTITY_STATUS_ENDPOINT);assert.equal(opts.redirect,'error');
  assert.equal(opts.headers.authorization,'Basic '+Buffer.from('liftd:'+secret).toString('base64'));
  const {tokenDigest}=JSON.parse(opts.body);
  assert.notEqual(tokenDigest,token);
  return json(tokenDigest===ownerTokenDigest(token)?ownerState:{active:false});
 }});
 const resolveSession=async q=>{
  const response=jwt({iss:'session',aud:'liftd-api',sub:q.subject,iat:now,nbf:now,exp:now+25,jti:'grant',purpose:'liftd_session_status',
   accountId:q.accountId,sessionId:q.sessionId,deviceId:q.deviceId,recoveryEpoch:q.recoveryEpoch,nonce:q.nonce,tokenDigest:q.tokenDigest,
   active:true,deviceActive:true,tokenActive:true,grants:[{role:'rider',actions:['account.preferences'],resource:permission.resource,expiresAt:now+25,revoked:false}],...grantPatch});
  afterGrant();return response;
 };
 const auth=createAuthenticator({identity:identity.trust,sessionAuthority:grants.trust,ownerIdentity:owner,requireAdmission:async()=>{checks++},resolveSession,clock:()=>now});
 const p=await auth.authorize(token,permission);assert.equal(p.subject,uuid);assert.equal(p.accountId,uuid);assert.equal(p.sessionId,session);assert.equal(checks,1);
 assert.equal(await owner.ready(),true);
 await assert.rejects(()=>auth.authorize(randomBytes(32).toString('base64url'),permission));
 await assert.rejects(()=>auth.authorize(ownerTokenDigest(token),permission));
 for(const patch of [{accountId:'foreign'},{sessionId:'foreign'},{deviceId:'foreign'},{recoveryEpoch:2},{tokenActive:false},{grants:[]},{exp:100}]){
  grantPatch=patch;await assert.rejects(()=>auth.authorize(token,permission));
 }
 grantPatch={};for(const patch of [{active:false},{sourceBinding:'b'.repeat(64)},{recoveryEpoch:2},{sessionId:'12345678-1234-4234-8234-123456789014'},{expiresAt:100}]){
  ownerState={...status};afterGrant=()=>{ownerState=patch.active===false?{active:false}:{...status,...patch}};
  await assert.rejects(()=>auth.authorize(token,permission));
 }
 ownerState={...status};afterGrant=()=>{};await assert.rejects(()=>auth.authorize(token,{action:'account.preferences',resource:'account:other'}));
 assert.equal(samePrincipal(p,{...p,sessionId:'other'}),false);
});
const h=n=>'0x'+BigInt(n).toString(16).padStart(64,'0'),a=n=>'0x'+BigInt(n).toString(16).padStart(40,'0');
const code='0x6000',codeHash=keccak256Hex(Buffer.from(code.slice(2),'hex')),w=x=>x.slice(2).padStart(64,'0'),abi=(...args)=>'0x'+args.map(w).join('');
const selector=s=>keccak256Hex(new TextEncoder().encode(s)).slice(0,10);
export function registryFixture(){
 const c={rpcEndpoint:'https://rpc.example/',chainId:420,registryCodeHash:codeHash,serviceId:h(1),service:a(1),serviceCodeHash:codeHash,serviceVersion:1,
 capabilityRegistry:a(2),capabilityRegistryCodeHash:codeHash,principal:a(3),componentId:h(4),capabilityId:h(5),scopeHash:h(6),factory:a(7),factoryCodeHash:codeHash,entryPoint:a(8),entryPointCodeHash:codeHash};
 const binding={payer:a(9),controller:a(10),authorizationEpoch:1,factoryOwner:a(10),recoveryAuthority:a(11),salt:h(12)},controls={};
 const transport=async(url,opts)=>{
  assert.equal(url,c.rpcEndpoint);assert.equal(opts.redirect,'error');const q=JSON.parse(opts.body);let result;
  if(q.method==='eth_chainId')result=controls.wrongChain?'0x1a5':'0x1a4';
  else if(q.method==='eth_getBlockByNumber')result={number:'0x1',hash:q.params[0]!=='latest'&&controls.reorg?h(99):h(98)};
  else if(q.method==='eth_getCode')result=controls.badCode?'0x6001':code;
  else if(q.method==='eth_call'){
   const {to,data}=q.params[0],s=data.slice(0,10);assert.equal(q.params[1],'0x1');
   if(to===PROTOCOL_REGISTRY&&s===selector('getService(bytes32)'))result=abi(c.service,c.serviceCodeHash,h(2),h(c.serviceVersion),h(1),h(controls.inactive?0:1));
   else if(to===PROTOCOL_REGISTRY&&s===selector('resolveActive(bytes32)'))result=abi(c.service,h(1));
   else if(to===PROTOCOL_REGISTRY&&s===selector('resolve(bytes32)'))result=abi(controls.wrongCap?a(98):c.capabilityRegistry);
   else if(to===PROTOCOL_REGISTRY&&s===selector('isActive(bytes32)'))result=h(1);
   else if(to===PROTOCOL_REGISTRY&&s===selector('runtimeCodeHash(bytes32)'))result=c.capabilityRegistryCodeHash;
   else if(s===selector('isAuthorized(address,bytes32,bytes32,bytes32,uint256)')){assert.equal(data,selector('isAuthorized(address,bytes32,bytes32,bytes32,uint256)')+[c.principal,c.componentId,c.capabilityId,c.scopeHash,h(0)].map(w).join(''));result=h(controls.revoked?0:1)}
   else if(s===selector('getAddress(address,address,bytes32)'))result=abi(controls.wrongPayer?a(98):binding.payer);
   else if(s===selector('owner()'))result=abi(controls.wrongOwner?a(98):binding.controller);
   else if(s===selector('authorizationEpoch()'))result=h(controls.epoch??binding.authorizationEpoch);
   else if(s===selector('capabilityRegistry()'))result=abi(c.capabilityRegistry);
   else if(s===selector('entryPoint()'))result=abi(c.entryPoint);
   else throw Error('unexpected RPC '+s);
  }else throw Error('unexpected RPC');
  return json({jsonrpc:'2.0',id:q.id,result});
 };
 return {config:c,binding,controls,transport,registry:createRegistryAuthority(c,{transport})};
}
test('canonical Registry code identity, active service, scoped capability, chain and Wallet binding fail closed',async()=>{
 const x=registryFixture();assert.equal(await x.registry.ready(),true);assert.equal(await x.registry.wallet(x.binding),true);
 for(const key of ['wrongChain','reorg','badCode','inactive','wrongCap','revoked']){
  x.controls[key]=true;assert.equal(await x.registry.ready(),false);await assert.rejects(()=>x.registry.wallet(x.binding));delete x.controls[key];
 }
 for(const key of ['wrongPayer','wrongOwner','epoch']){
  x.controls[key]=key==='epoch'?2:true;await assert.rejects(()=>x.registry.wallet(x.binding));delete x.controls[key];
 }
 await assert.rejects(()=>x.registry.wallet({...x.binding,controller:a(99)}));
});
