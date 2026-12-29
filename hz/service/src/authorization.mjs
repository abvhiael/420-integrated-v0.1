// Repository-owned HTTP authorization; canonical Wallet ERC-1271 owner proof
// over an exact, short-lived operation. No claims from a bearer are trusted.
import {createHmac} from "node:crypto";
import {digest420} from "../../generate/src/schema.js";
import {routeTable,presentationRoutes} from "./host.mjs";
import {authorizationMaterial} from "./domains.mjs";
import {ComputeMarketGenerationProvider420} from "../../generate/src/compute-adapter.js";
const deny=()=>{throw Object.assign(Error("FORBIDDEN"),{status:403,code:"FORBIDDEN"})};
const need=(o,k)=>{if(typeof o?.[k]!=="function")throw Error("AUTHORITY_REQUIRED:"+k);return o[k].bind(o)};
const addr=x=>typeof x==="string"&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const hash=x=>typeof x==="string"&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const digest=x=>typeof x==="string"&&/^[0-9a-f]{64}$/.test(x);
const ref=x=>typeof x==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(x);
const exact=(o,ks)=>o&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===ks.length&&ks.every(k=>Object.hasOwn(o,k));
const proofFields=["account","initialOwner","recoveryAuthority","salt","epoch","expiresAt","signature"];
const actions=new Set([...routeTable,...presentationRoutes].map(([d,o])=>d+":"+o));
const communityMutations=new Set(routeTable.filter(([d,o,p,m])=>d==="community"&&m).map(([d,o])=>d+":"+o));
const playbackActions=new Set(["playback:open","playback:media","playback:finish","playback:terminate"]);
export const sessionDigest420=(config,materialDigest,action,identity=null)=>digest420(["420hz-http-owner-session-v1",config.chainId,config.networkId,config.serviceId,action,materialDigest,identity]);
export const transactionDigest420=(config,ctx,plan,authorizationRef)=>digest420(["420hz-canonical-transaction-v1",config.chainId,config.networkId,config.serviceId,ctx.actorRef,ctx.domain,ctx.operation,ctx.resourceRef,ctx.materialDigest,authorizationRef,plan]);
export const encodeOwnerSession420=(proof,identity=null)=>Buffer.from(JSON.stringify({version:1,proof,identity})).toString("base64url");
export function playbackMaterial420(config,request){
 if(!request||typeof request.path!=="string"||typeof request.method!=="string"||request.path.length>200||request.range!==null&&typeof request.range!=="string")deny();
 const open=/^\/playback\/[1-9]\d{0,77}\/[1-9]\d{0,77}$/.test(request.path),m=/^\/session\/[0-9a-f]{64}\/(media|finish|terminate)$/.exec(request.path);
 const operation=open&&request.method==="POST"?"open":m&&((m[1]==="media"&&request.method==="GET")||(m[1]!=="media"&&request.method==="POST"))?m[1]:null;
 if(!operation||operation!=="media"&&request.range!==null||request.range!==null&&!/^bytes=\d{1,12}-\d{0,12}$/.test(request.range))deny();
 return {action:"playback:"+operation,materialDigest:digest420(["420hz-playback-request-v1",config.chainId,config.networkId,config.serviceId,request.method,request.path,request.range])};
}
function decode(token){
 if(typeof token!=="string"||! /^[A-Za-z0-9_-]{1,2048}$/.test(token))deny();
 let v;try{const bytes=Buffer.from(token,"base64url");if(bytes.toString("base64url")!==token)deny();v=JSON.parse(bytes.toString("utf8"))}catch{deny()}
 if(!exact(v,["version","proof","identity"])||v.version!==1||!exact(v.proof,proofFields)||!addr(v.proof.account)||!addr(v.proof.initialOwner)||!addr(v.proof.recoveryAuthority)||!hash(v.proof.salt)||!Number.isSafeInteger(v.proof.epoch)||v.proof.epoch<1||!Number.isSafeInteger(v.proof.expiresAt)||!/^0x[0-9a-f]{130}$/.test(v.proof.signature))deny();
 if(v.identity!==null&&(!exact(v.identity,["profileId","credentialId"])||!hash(v.identity.profileId)||!hash(v.identity.credentialId)))deny();
 return v;
}
export function createAuthorization420(config,readers,{identityPolicies={},listenerKey,clock=Date.now}={}){
 const verify=need(readers.wallet,"verifyOwnerAuthorization"),credential=need(readers.identity,"credentialPredicate");
 if(!Buffer.isBuffer(listenerKey)||listenerKey.length!==32||listenerKey.every(x=>x===0))throw Error("AUTHORITY_REQUIRED:listenerKey");
 const policies=new Map();
 for(const [action,p] of Object.entries(identityPolicies)){
  if(!actions.has(action)&&!playbackActions.has(action)||!exact(p,["credentialType","minimumTrust"])||!hash(p.credentialType)||!Number.isInteger(p.minimumTrust)||p.minimumTrust<1||p.minimumTrust>4)throw Error("INVALID_IDENTITY_POLICY");
  policies.set(action,Object.freeze({...p}));
 }
 const actors=new WeakMap(),community=new WeakMap(),awards=new WeakMap();
 const fresh=entry=>entry&&entry.expiresAt>clock()&&entry.expiresAt<=clock()+300000;
 async function verifyEntry(entry){
  if(!fresh(entry))deny();
  const expected=sessionDigest420(config,entry.materialDigest,entry.action,entry.identity);
  const a=await verify(entry.proof,expected);
  if(!a||a.authorized!==true||a.actorRef!==entry.proof.account||a.audience!==config.serviceId||a.materialDigest!==expected||a.expiresAt!==entry.expiresAt||!ref(a.authorizationRef)||!hash(a.sourceCheckpoint)||!fresh(entry))deny();
  const policy=policies.get(entry.action);
  if(policy){
   if(!entry.identity)deny();
   const result=await credential({account:a.actorRef,...entry.identity,...policy});
   if(result?.predicateSatisfied!==true||result.finality!=="FINALIZED"||!hash(result.sourceCheckpoint)||!fresh(entry))deny();
  }else if(entry.identity!==null)deny(); // no caller-selected trust level or role
  return a;
 }
 async function authenticateMaterial(token,action,materialDigest,resourceRef=null){
  if(!actions.has(action)&&!playbackActions.has(action)||!digest(materialDigest))deny();
  const decoded=decode(token),entry={...decoded,action,materialDigest,expiresAt:decoded.proof.expiresAt};
  const a=await verifyEntry(entry);
  const actor={actorRef:a.actorRef,authorized:true,audience:config.serviceId,chainId:config.chainId,networkId:config.networkId,authorizationRef:a.authorizationRef,materialDigest,expiresAt:a.expiresAt,role:"OWNER",resourceRef,sourceCheckpoint:a.sourceCheckpoint};
  if(communityMutations.has(action)){
   actor.communitySession=Object.freeze({accountRef:a.actorRef,verified:true,scope:"420hz:community:write",domain:"420hz",expiresAt:a.expiresAt});community.set(actor.communitySession,entry);
  }
  if(["awards:nominate","awards:vote","awards:manage","awards:settlePrize"].includes(action)){
   actor.awardContext=Object.freeze({account:a.actorRef,action:action.split(":")[1],role:"OWNER",approved:true});awards.set(actor.awardContext,entry);
  }
  const result=Object.freeze(actor);actors.set(result,entry);return result;
 }
 return Object.freeze({
  async authenticate(req){
   if(req.chainId!==config.chainId||req.networkId!==config.networkId||req.audience!==config.serviceId||req.capabilityRef!==null)deny();
   const action=req.domain+":"+req.operation;
   if(!ref(req.resourceRef)||digest420(authorizationMaterial(req,config))!==req.materialDigest)deny();
   return authenticateMaterial(req.token,action,req.materialDigest,req.resourceRef);
  },
  async assertActor(actor,{domain,operation,materialDigest}){
   const entry=actors.get(actor);
   if(!fresh(entry)||entry.action!==domain+":"+operation||entry.materialDigest!==materialDigest)deny();
   await verifyEntry(entry);return true;
  },
  async authenticatePlayback(token,request){
   const {action,materialDigest}=playbackMaterial420(config,request),actor=await authenticateMaterial(token,action,materialDigest);
   return Object.freeze({listenerCommitment:createHmac("sha256",listenerKey).update(JSON.stringify(["420hz-listener-v1",config.chainId,config.networkId,config.serviceId,actor.actorRef])).digest("hex")});
  },
  verifyCommunitySession({session,actor,scope,audience}){const e=community.get(session);return Boolean(fresh(e)&&e.proof.account===actor&&scope==="420hz:community:write"&&audience==="420hz"&&communityMutations.has(e.action))},
  verifyAwardAction({context,action,audience}){const e=awards.get(context);return Boolean(fresh(e)&&e.proof.account===context.account&&e.action==="awards:"+action&&["nominate","vote","manage","settlePrize"].includes(action)&&audience==="420hz-awards")},
  // The legacy synchronous guard cannot issue async canonical proof. It accepts
  // only the exact repository-issued receipt, never an assertion or raw token.
  verifySession({actor,scope,resource,proof,expiry,audience}){const e=actors.get(proof);return Boolean(fresh(e)&&proof.actorRef===actor&&e.action===scope&&proof.expiresAt===expiry&&audience==="420hz"&&resource===proof.resourceRef)},
  async authorizeTransaction(ctx,plan,request){
   if(!ctx||!addr(ctx.actorRef)||ctx.domain!=="generation"||!["submit","cancel"].includes(ctx.operation)||!digest(ctx.materialDigest)||!plan||String(plan.chainId)!==String(config.chainId)||!ref(plan.operationId))deny();
   const planDigest=digest420(plan);
   // The approved wallet transport returns an owner signature over the exact
   // typed plan and reference, not an unverified authorization assertion.
   const signed=await request(Object.freeze({actorRef:ctx.actorRef,audience:config.serviceId,chainId:config.chainId,networkId:config.networkId,operation:ctx.operation,resourceRef:ctx.resourceRef,materialDigest:ctx.materialDigest,plan:structuredClone(plan)}));
   if(!exact(signed,["authorizationRef","proof"])||!ref(signed.authorizationRef)||!exact(signed.proof,proofFields)||signed.proof.account!==ctx.actorRef)deny();
   if(digest420(plan)!==planDigest)deny();
   const expected=transactionDigest420(config,ctx,plan,signed.authorizationRef),a=await verify(signed.proof,expected);
   if(!a||a.authorized!==true||a.actorRef!==ctx.actorRef||a.audience!==config.serviceId||a.materialDigest!==expected||a.expiresAt!==signed.proof.expiresAt||a.expiresAt<=clock())deny();
   return signed.authorizationRef;
  }
 });
}
export function bindCanonicalAuthorization420(config,bindings,readers,env){
 if(!config.production)return bindings;
 const key=env.HZ_STATE_KEY;
 if(typeof key!=="string"||!digest(key)||/^0+$/.test(key))throw Error("AUTHORITY_REQUIRED:HZ_STATE_KEY");
 const authorization=createAuthorization420(config,readers,{identityPolicies:bindings.identityPolicies??{},listenerKey:Buffer.from(key,"hex")});
 const previous=bindings.authorities,authorizeAward=need(previous,"awardAuthorize"),deps=bindings.domainDependencies,resolve=need(deps,"resolveGenerationProvider"),request=need(bindings.walletTransport,"requestTransactionAuthorization");
 return Object.freeze({...bindings,authenticate:authorization.authenticate,assertActor:authorization.assertActor,
  authorities:Object.freeze({...previous,wallet:Object.freeze({verifySession:authorization.verifySession,verifyCommunitySession:authorization.verifyCommunitySession}),awardAuthorize:x=>authorization.verifyAwardAction(x)&&authorizeAward(x)===true,
   // A credential predicate is not unique-person ballot proof. Fail closed
   // until HZ-R14 supplies the approved ballot-scoped canonical verifier.
   identity:Object.freeze({verifyEligibility:()=>Object.freeze({eligible:false})})}),
  playback:Object.freeze({...bindings.playback,authenticate:authorization.authenticatePlayback}),
  domainDependencies:Object.freeze({...deps,async resolveGenerationProvider(req,ctx){
   const provider=await resolve(req,ctx);
   if(!(provider instanceof ComputeMarketGenerationProvider420))throw Error("CANONICAL_COMPUTE_PROVIDER_REQUIRED");
   // The durable R07 adapter clones and hydrates this instance; replace its
   // authorization callback without mutating any shared provider instance.
   return Object.assign(Object.create(Object.getPrototypeOf(provider)),provider,{authorizeIntent:plan=>authorization.authorizeTransaction(ctx,plan,request)});
  }})
 });
}
