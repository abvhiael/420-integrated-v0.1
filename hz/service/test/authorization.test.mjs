import test from "node:test";
import assert from "node:assert/strict";
import {createHmac} from "node:crypto";
import {createAuthorization420,bindCanonicalAuthorization420,sessionDigest420,transactionDigest420,encodeOwnerSession420,playbackMaterial420} from "../src/authorization.mjs";
import {walletMessage420} from "../src/canonical-readers.mjs";
import {authorizationMaterial,authorizationDigest,composeProductionDomains420} from "../src/domains.mjs";
import {createHost420,routeTable} from "../src/host.mjs";
import {ComputeMarketGenerationProvider420,DeterministicDevelopmentComputeClient420} from "../../generate/src/compute-adapter.js";
const hex=(n,c)=>"0x"+c.repeat(n),account=hex(40,"4"),other=hex(40,"5"),profileId=hex(64,"6"),credentialId=hex(64,"7"),credentialType=hex(64,"8");
const config={production:true,mode:"production",chainId:420,networkId:"qualification",serviceId:hex(64,"9"),registry:hex(40,"1"),commitment:hex(64,"a"),dependencies:{},host:"127.0.0.1",port:0};
function fixture({identityPolicies={}}={}){
 let now=Date.now(),epoch=1,valid=true,identityValid=true;
 const sign=(message)=>"0x"+createHmac("sha256","qualification-only signing fixture").update(message).digest("hex").repeat(2)+"1b";
 const proof=(materialDigest,override={},c=config)=>{
  const p={account,initialOwner:hex(40,"b"),recoveryAuthority:hex(40,"c"),salt:hex(64,"d"),epoch,expiresAt:now+60000,...override};return {...p,signature:sign(walletMessage420(c,p,materialDigest))};
 };
 const readers={wallet:{verifyOwnerAuthorization:async(p,m)=>{const message=walletMessage420(config,p,m);return valid&&p.epoch===epoch&&p.expiresAt>now&&p.account===account&&p.signature===sign(message)?{actorRef:p.account,authorized:true,audience:config.serviceId,materialDigest:m,authorizationRef:"hzwallet:"+message.slice(2),expiresAt:p.expiresAt,sourceCheckpoint:hex(64,"e")}:null}},identity:{credentialPredicate:async r=>({predicateSatisfied:identityValid&&r.account===account&&r.profileId===profileId&&r.credentialId===credentialId&&r.credentialType===credentialType&&r.minimumTrust===2,finality:"FINALIZED",sourceCheckpoint:hex(64,"f")})}};
 const a=createAuthorization420(config,readers,{identityPolicies,listenerKey:Buffer.alloc(32,1),clock:()=>now});
 const input=(domain="workspace",operation="create",resourceRef=account,payload={title:"draft"},extra={})=>({schemaVersion:1,requestId:"r",domain,operation,resourceRef,payload,actorRef:account,idempotencyKey:"id",chainId:420,networkId:config.networkId,...extra});
 const request=(i,override={},c=config,identity=null)=>{
  const material=authorizationMaterial(i,c),md=authorizationDigest(i,c),p=proof(sessionDigest420(c,md,i.domain+":"+i.operation,identity),override,c);
  return {...material,materialDigest:md,token:encodeOwnerSession420(p,identity)};
 };
 const playback=(req,override={})=>{const m=playbackMaterial420(config,req);return encodeOwnerSession420(proof(sessionDigest420(config,m.materialDigest,m.action),override))};
 return {a,readers,input,request,proof,playback,expire:()=>{now+=61000},revoke:()=>{epoch++},rejectSignature:()=>{valid=false},revokeIdentity:()=>{identityValid=false}};
}
test("R08 every enabled route uses exact owner-signed material and rejects forged, expired, revoked, wrong-account/network/audience and elevated roles",async()=>{
 const f=fixture();
 for(const [d,o] of routeTable){
  const i=f.input(d,o,"resource",{}),r=f.request(i),actor=await f.a.authenticate(r);
  assert.equal(actor.actorRef,account);assert.equal(actor.role,"OWNER");assert.equal(await f.a.assertActor(actor,{domain:d,operation:o,materialDigest:r.materialDigest}),true);
  await assert.rejects(f.a.assertActor({...actor},{domain:d,operation:o,materialDigest:r.materialDigest}),/FORBIDDEN/);
  await assert.rejects(f.a.authenticate({...r,resourceRef:"different"}),/FORBIDDEN/);
  await assert.rejects(f.a.authenticate({...r,payload:{forged:true}}),/FORBIDDEN/);
  await assert.rejects(f.a.authenticate({...r,capabilityRef:"unverified-grant"}),/FORBIDDEN/);
 }
 const i=f.input(),r=f.request(i);
 for(const c of [{...config,chainId:421},{...config,networkId:"other"},{...config,serviceId:hex(64,"1")}])await assert.rejects(f.a.authenticate({...f.request(i,{},c),chainId:config.chainId,networkId:config.networkId,audience:config.serviceId}),/FORBIDDEN/);
 await assert.rejects(f.a.authenticate(f.request(i,{account:other})),/FORBIDDEN/);
 const raw=JSON.parse(Buffer.from(r.token,"base64url"));raw.role="ADMIN";await assert.rejects(f.a.authenticate({...r,token:Buffer.from(JSON.stringify(raw)).toString("base64url")}),/FORBIDDEN/);
 const a=await f.a.authenticate(r);f.revoke();await assert.rejects(f.a.assertActor(a,{domain:i.domain,operation:i.operation,materialDigest:r.materialDigest}),/FORBIDDEN/);
 await assert.rejects(f.a.authenticate(r),/FORBIDDEN/);
 const fresh=f.request(i);f.expire();await assert.rejects(f.a.authenticate(fresh),/FORBIDDEN/);
 const forged=f.request(i);f.rejectSignature();await assert.rejects(f.a.authenticate(forged),/FORBIDDEN/);
});
test("R08 identity policy uses server-selected credential type/trust and revocation, never caller elevation or ballot uniqueness",async()=>{
 const f=fixture({identityPolicies:{"awards:vote":{credentialType,minimumTrust:2}}}),i=f.input("awards","vote","ballot",{targetId:"song"}),identity={profileId,credentialId};
 await assert.rejects(f.a.authenticate(f.request(i)),/FORBIDDEN/);
 const r=f.request(i,{},config,identity),a=await f.a.authenticate(r);
 assert.equal(f.a.verifyAwardAction({context:a.awardContext,action:"vote",audience:"420hz-awards"}),true);
 assert.equal(f.a.verifyAwardAction({context:{...a.awardContext},action:"vote",audience:"420hz-awards"}),false);
 assert.equal(f.a.verifyAwardAction({context:a.awardContext,action:"finalize",audience:"420hz-awards"}),false);
 await assert.rejects(f.a.authenticate(f.request(i,{},config,{...identity,minimumTrust:1})),/FORBIDDEN/);
 await assert.rejects(f.a.authenticate(f.request(f.input(),{},config,identity)),/FORBIDDEN/);
 f.revokeIdentity();await assert.rejects(f.a.assertActor(a,{domain:i.domain,operation:i.operation,materialDigest:r.materialDigest}),/FORBIDDEN/);
 const c=await f.a.authenticate(f.request(f.input("community","follow","creator",{enabled:true})));
 assert.equal(f.a.verifyCommunitySession({session:c.communitySession,actor:account,scope:"420hz:community:write",audience:"420hz"}),true);
 assert.equal(f.a.verifyCommunitySession({session:{...c.communitySession},actor:account,scope:"420hz:community:write",audience:"420hz"}),false);
});
test("R08 playback signatures bind method, exact session path and range; listener identity is stable and revocable",async()=>{
 const f=fixture(),open={method:"POST",path:"/playback/1/2",range:null},media={method:"GET",path:"/session/"+"a".repeat(64)+"/media",range:"bytes=0-100"};
 const x=await f.a.authenticatePlayback(f.playback(open),open),y=await f.a.authenticatePlayback(f.playback(media),media);
 assert.equal(x.listenerCommitment,y.listenerCommitment);assert.match(x.listenerCommitment,/^[0-9a-f]{64}$/);assert.ok(!JSON.stringify(x).includes(account));
 await assert.rejects(f.a.authenticatePlayback(f.playback(open),{...open,path:"/playback/1/3"}),/FORBIDDEN/);
 await assert.rejects(f.a.authenticatePlayback(f.playback(media),{...media,range:"bytes=101-200"}),/FORBIDDEN/);
 await assert.rejects(f.a.authenticatePlayback(f.playback(open),{...open,path:open.path+"?role=admin"}),/FORBIDDEN/);
 const token=f.playback(media);f.revoke();await assert.rejects(f.a.authenticatePlayback(token,media),/FORBIDDEN/);
});
test("R08 actual production binding rejects injected authorization callbacks and requires independent exact transaction owner proof",async()=>{
 const f=fixture(),i=f.input("generation","submit","job",{}),ctx={actorRef:account,domain:i.domain,operation:i.operation,resourceRef:i.resourceRef,materialDigest:authorizationDigest(i,config)},plan={chainId:"420",operationId:"op:1",action:"SUBMIT_MUSIC_GENERATION",input:{amount:"42"}};
 let requested=0,alter=false;
 const transport={requestTransactionAuthorization:async x=>{requested++;const authorizationRef="wallet:approved";return {authorizationRef,proof:f.proof(transactionDigest420(config,ctx,alter?{...x.plan,input:{amount:"42000"}}:x.plan,authorizationRef))}}};
 const provider=new ComputeMarketGenerationProvider420({computeClient:new DeterministicDevelopmentComputeClient420(),authorizeIntent:async()=>"untrusted",chainId:"420",computeGraphHash:"dev:compute-graph:v1"});
 const bindings={authenticate:async()=>({authorized:true}),playback:{authenticate:async()=>({listenerCommitment:"forged"})},authorities:{wallet:{verifySession:()=>true,verifyCommunitySession:()=>true},identity:{verifyEligibility:()=>({eligible:true})},awardAuthorize:()=>true},walletTransport:transport,domainDependencies:{resolveGenerationProvider:async()=>provider}};
 const b=bindCanonicalAuthorization420(config,bindings,f.readers,{HZ_STATE_KEY:"1".repeat(64)});
 await assert.rejects(b.authenticate({...f.request(i),token:"forged"}),/FORBIDDEN/);
 assert.equal(b.authorities.identity.verifyEligibility({}).eligible,false);assert.equal(b.authorities.awardAuthorize({context:{account,approved:true},action:"vote",audience:"420hz-awards"}),false);
 const p=await b.domainDependencies.resolveGenerationProvider({operation:"submit"},ctx);
 assert.notEqual(p,provider);assert.equal(await p.authorizeIntent(plan),"wallet:approved");assert.equal(requested,1);
 alter=true;await assert.rejects(p.authorizeIntent(plan),/FORBIDDEN/);
 await assert.rejects(p.authorizeIntent({...plan,chainId:"421"}),/FORBIDDEN/);
 assert.equal(requested,2);assert.equal(await provider.authorizeIntent(plan),"untrusted");
 assert.throws(()=>bindCanonicalAuthorization420(config,{...bindings,walletTransport:{}},f.readers,{HZ_STATE_KEY:"1".repeat(64)}),/AUTHORITY_REQUIRED/);
});
test("R08 actual HTTP dispatch rejects altered envelopes and forged roles before route execution",async()=>{
 const f=fixture(),yes=()=>true;let dispatched=0;
 const domains={};for(const [d,o] of routeTable){domains[d]??={};domains[d][o]=async({actor})=>{dispatched++;return {status:"OK",source:"420hz:test",sourceVersion:"1",data:{actor:actor?.actorRef??null}}}};
 const authorities={wallet:{verifySession:f.a.verifySession,verifyCommunitySession:f.a.verifyCommunitySession},creative:{verifyAuthorization:yes},provider:{verifyResult:yes},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{},chartRecording:()=>null,chartCreator:()=>null,awardDomain:{},awardSource:()=>null,awardAuthorize:f.a.verifyAwardAction,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:yes},checkpoint:{verifyFinalized:yes},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}};
 const host=await createHost420(config,{mode:"production",authorities,registry:{resolve:async x=>({...x,ref:x.ref??"hz",active:true})},checkDependencies:async()=>true,authenticate:f.a.authenticate,composeDomains:async()=>domains,playback:{authenticate:f.a.authenticatePlayback,resolvePublished:yes,loadSource:yes,openAttestation:yes,closeAttestation:yes,terminateAttestation:yes},workers:Object.fromEntries(["generationReconcile","playbackReconcile","projectionReconcile","retentionSweep"].map(x=>[x,async()=>{}])),close:async()=>{}});
 const root="http://127.0.0.1:"+(await host.start()).port,i=f.input(),token=f.request(i).token;
 const send=(input,bearer=token)=>fetch(root+"/v1/"+input.domain+"/"+input.operation,{method:"POST",headers:{"content-type":"application/json",...(bearer?{authorization:"Bearer "+bearer}:{})},body:JSON.stringify(input)});
 try{
  assert.equal((await send({...i,role:"ADMIN"})).status,400);assert.equal((await send({...i,actorRef:other})).status,403);assert.equal((await send({...i,payload:{title:"forged"}})).status,403);
  assert.equal((await send(i,"forged")).status,403);assert.equal((await send(i,null)).status,401);assert.equal(dispatched,0);
  const ok=await send(i);assert.equal(ok.status,200);assert.equal((await ok.json()).data.actor,account);assert.equal(dispatched,1);
  f.revoke();assert.equal((await send(i)).status,403);assert.equal(dispatched,1);
  const publicRead=f.input("charts","discover","catalog",{});delete publicRead.actorRef;
  assert.equal((await send(publicRead,null)).status,200);
  assert.equal((await fetch(root+"/playback/1/2",{method:"POST",headers:{authorization:"Bearer "+token}})).status,403);
 }finally{await host.stop()}
});
test("R08 actor is rechecked before replay/transaction work and after waiting for a lock",async()=>{
 const f=fixture(),i=f.input(),r=f.request(i),actor=await f.a.authenticate(r);let entered=0,executed=0;
 const runtime={async withTransaction(ctx,work){entered++;f.revoke();return work({workspace:{createProject:()=>{executed++}}})}};
 const domains=composeProductionDomains420({config,runtime,assertActor:f.a.assertActor});
 await assert.rejects(domains.workspace.create({input:i,actor}),/FORBIDDEN/);assert.equal(entered,1);assert.equal(executed,0);
 await assert.rejects(domains.workspace.create({input:i,actor}),/FORBIDDEN/);assert.equal(entered,1);
});
