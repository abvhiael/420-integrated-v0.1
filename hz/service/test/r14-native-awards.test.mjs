import test,{before,after} from "node:test";
import assert from "node:assert/strict";
import {readFile} from "node:fs/promises";
import {generateKeyPairSync,sign,createHash,randomBytes,randomUUID} from "node:crypto";
import {JsonRpcProvider,ContractFactory,keccak256,toUtf8Bytes,ZeroAddress,ZeroHash} from "ethers";
import pg from "pg";
import {createAwardNativeReader420} from "../src/award-native.mjs";
import {createAwardAuthority420,awardMethods420,awardRoles420} from "../src/award-authority.mjs";
import {canonicalJson420,digest420} from "../../generate/src/schema.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {createPostgresDomainRuntime420,migrateRuntime420} from "../src/postgres-runtime.mjs";
import {composeProductionDomains420,authorizationDigest} from "../src/domains.mjs";
const H=s=>keccak256(toUtf8Bytes(s)),D=s=>"0x"+digest420(s),lower=s=>s.toLowerCase();
const zero=ZeroHash,none=ZeroAddress;
let provider,admin,payer,beneficiary,merchant,gov,payerRef,beneficiaryRef,merchantRef,registry,identity,caps,treasuryAuth,policy,budgets,disb,treasuryRouter,vaultAuth,vaultRegistry,accounting,vaultRouter,vault,executor,grantAuth,programs,applications,awards,milestones,grantRouter,invoices,payments,merchants,payRouter,settlement,quotes,guard;
let config,options,reader,keys,publicKeys,clockMs,checkpoint,appClock=null;
const rpc=(method,params)=>provider.send(method,params),A=async c=>lower(await c.getAddress()),send=async p=>(await p).wait();
const hashCode=async c=>keccak256(await rpc("eth_getCode",[await A(c),"latest"]));
const ids={issuer:H("identity issuer"),jury:H("jury issuer"),identityMeta:H("identity verifier enrolment"),juryMeta:H("jury verifier enrolment"),budget:H("award budget"),vault:H("award vault"),civic:H("award civic authorization"),program:H("award grant program"),merchant:H("award merchant"),assetPolicy:H("native 420 asset policy")};
const now=()=>clockMs;
async function finalize(){await rpc("anvil_mine",["0x80","0x1"]);const [b,l]=await Promise.all([rpc("eth_getBlockByNumber",["finalized",false]),rpc("eth_getBlockByNumber",["latest",false])]);checkpoint=b.hash;clockMs=Number(BigInt(l.timestamp))*1000;return checkpoint}
async function deploy(name,args=[],file=name+".sol"){const a=JSON.parse(await readFile(new URL("../../../contracts/out/"+file+"/"+name+".json",import.meta.url),"utf8")),c=await new ContractFactory(a.abi,a.bytecode.object,admin).deploy(...args);await c.waitForDeployment();return c}
async function publish(name,c){const id=H("420/service/"+name+"/v1"),commitment=H("interface:"+name);await send(registry.publishRegisteredService(id,await A(c),H("metadata:"+name),1,true,3,H("manifest:"+name),H("dependencies:"+name),commitment));return {ref:await A(c),codeHash:await hashCode(c),version:1,commitment}}
async function component(id,c){await send(registry.registerComponent(id,await A(c),[1,0,0],2))}
async function nativeFixture(){
 assert.equal(process.env.HZ_NATIVE_QUALIFICATION,"isolated-anvil-only");
 provider=new JsonRpcProvider("http://127.0.0.1:8545",31337,{staticNetwork:true,cacheTimeout:-1});assert.equal(Number((await provider.getNetwork()).chainId),31337);
 [admin,payer,beneficiary,merchant]=await Promise.all([0,1,2,3].map(i=>provider.getSigner(i)));
 [gov,payerRef,beneficiaryRef,merchantRef]=await Promise.all([admin,payer,beneficiary,merchant].map(A));
 registry=await deploy("ProtocolRegistry",[gov]);identity=await deploy("Identity420",[gov]);
 const services={identity:await publish("identity",identity)};
 await send(identity.setIssuerTrust(ids.issuer,gov,ids.identityMeta,2,true));await send(identity.setIssuerTrust(ids.jury,gov,ids.juryMeta,3,true));
 caps=await deploy("CapabilityRegistry420");const treasuryComponent=H("420/TREASURY/COMPONENT/V1"),vaultComponent=H("420/COMPONENT/VAULT/V1");
 await send(caps.registerProtocolComponent(treasuryComponent,gov));await send(caps.registerProtocolComponent(vaultComponent,gov));
 treasuryAuth=await deploy("TreasuryAuthorization420",[await A(caps)]);policy=await deploy("TreasuryPolicyRegistry420",[gov]);budgets=await deploy("TreasuryBudgetRegistry420",[gov,await A(policy)]);disb=await deploy("TreasuryDisbursementRegistry420",[gov,await A(treasuryAuth),await A(policy),await A(budgets)]);await send(budgets.setController(await A(disb)));
 treasuryRouter=await deploy("TreasuryRouter420",[await A(budgets),await A(disb)]);services.treasury=await publish("treasury",treasuryRouter);
 vaultAuth=await deploy("VaultAuthorization420",[await A(caps)]);const vaultPolicies=await deploy("VaultPolicyRegistry420",[gov]);vaultRegistry=await deploy("VaultRegistry420",[await A(vaultAuth),await A(vaultPolicies)]);accounting=await deploy("VaultAccounting420",[await A(vaultRegistry)]);vaultRouter=await deploy("VaultRouter420",[await A(vaultRegistry),await A(accounting),await A(vaultAuth)]);await publish("vault",vaultRouter);
 const policies=["AUTHORIZATION","ASSET","RELEASE","ACCOUNTING"].map(s=>[H("award policy:"+s),H("420/VAULT/POLICY/"+s+"/V1")]);
 for(const [p,t] of policies)await send(vaultPolicies.setPolicy(p,t,p,zero,true));
 vault=await deploy("AssetVault420",[ids.vault,await A(vaultRegistry),await A(vaultAuth),await A(accounting),gov]);
 await send(vaultRegistry.registerVault(ids.vault,await A(vault),H("420/VAULT/TYPE/TREASURY/V1"),...policies.map(x=>x[0]),zero,zero,zero));
 await send(policy.setAssetPolicy(none,true,1000000,1000000,3600));await send(budgets.createBudget(ids.budget,ids.vault,H("420/TREASURY/BUDGET/DEVELOPMENT/V1"),none,1000,1,2n**63n,ids.civic,H("budget metadata")));
 await send(vault.depositNative({value:1000n}));executor=await deploy("TreasuryReleaseExecutor420",[await A(registry),gov]);
 grantAuth=await deploy("GrantAuthorization420",[await A(caps)]);programs=await deploy("GrantProgramRegistry420",[gov]);applications=await deploy("GrantApplicationRegistry420",[await A(grantAuth),await A(programs)]);awards=await deploy("GrantAwardRegistry420",[gov,await A(programs),await A(applications)]);await send(programs.bindAwardRegistry(await A(awards)));milestones=await deploy("GrantMilestoneRegistry420",[gov,await A(grantAuth),await A(programs),await A(awards),await A(disb)]);grantRouter=await deploy("GrantRouter420",[await A(programs),await A(awards),await A(milestones)]);services.grants=await publish("grants",grantRouter);
 await send(programs.createProgram(ids.program,H("420/GRANTS/PROGRAM/DEVELOPMENT/V1"),ids.budget,ids.civic,500,500,1,2n**63n,H("program metadata")));
 // Actual Pay residents, actual canonical Registry, local foundational Genesis
 // safety/asset/governance fixtures as in the retained Pay native checkout tests.
 const env=await deploy("GenesisMockEnvironment420",[],"GenesisMocks420.sol");
 for(const [name,getter] of [["GOVERNANCE_AUTHORITY","governance"],["PAUSE_REGISTRY","pause"],["CANONICAL_ASSET_REGISTRY","assets"],["SYSTEM_SAFETY","safety"],["CHAIN_CONTEXT","chain"],["ASSET_CAPABILITIES","capabilities"],["SETTLEMENT_HEALTH","health"],["REPLAY_PROTECTION","replay"]])await send(registry.registerComponent(H("420/APP/"+name),await env[getter](),[1,0,0],2));
 await send(env.setSettlementAsset(none,H("asset-native"),true));
 const cfg=H("isolated award native pay"),common=[gov,await A(registry),cfg];
 invoices=await deploy("InvoiceRegistry420",common);merchants=await deploy("MerchantRegistry420",common);payments=await deploy("PaymentRegistry420",common);payRouter=await deploy("PaymentRouter420",common);settlement=await deploy("SettlementRouter420",common);quotes=await deploy("CanonicalPayQuote420",[...common,ids.assetPolicy]);
 for(const x of [invoices,merchants,payments,payRouter,settlement,quotes])await component(await x.componentId(),x);
 services.pay=await publish("pay",payRouter);
 await send(payRouter.setSettlementRouter(await A(settlement)));await send(settlement.setPaymentRouter(await A(payRouter)));
 guard=await deploy("AwardPrizeInvoiceGuard420",[gov,await A(invoices),await A(merchants)]);await send(invoices.setInvoiceGuard(await A(guard),true));
 await send(merchants.connect(merchant).register(ids.merchant,zero,zero,beneficiaryRef));
 keys=Object.fromEntries(awardRoles420.map(r=>[r,generateKeyPairSync("ed25519")]));publicKeys=Object.fromEntries(awardRoles420.map(r=>[r,keys[r].publicKey.export({type:"spki",format:"pem"})]));
 const fingerprint=r=>createHash("sha256").update(keys[r].publicKey.export({format:"der",type:"spki"})).digest("hex");
 config={production:true,chainId:31337,networkId:"isolated-awards",serviceId:D("420hz isolated"),registry:await A(registry)};
 options={rpc:{url:"http://127.0.0.1:8545",genesisHash:(await rpc("eth_getBlockByNumber",["0x0",false])).hash,registryCodeHash:await hashCode(registry)},services,issuers:{identity:{issuerId:ids.issuer,controller:gov,metadataHash:ids.identityMeta,minimumTrust:2,publicKeySha256:fingerprint("identity")},jury:{issuerId:ids.jury,controller:gov,metadataHash:ids.juryMeta,minimumTrust:3,publicKeySha256:fingerprint("jury")}},executor:{ref:await A(executor),codeHash:await hashCode(executor)},payGuard:{ref:await A(guard),codeHash:await hashCode(guard)},memberKey:randomBytes(32),unitScale:"1"};
 await finalize();reader=createAwardNativeReader420(config,options,{clock:now,fetcher:(url,init)=>{assert.equal(new URL(url).origin,"http://127.0.0.1:8545");return fetch(url,init)}});
}
before(nativeFixture,{timeout:180000});
after(async()=>{if(provider)await provider.destroy()});
function signedTransport(decide){
 return createAwardAuthority420(config,Object.fromEntries(awardMethods420.map(method=>[method,async req=>{
  const decision=await decide(method,req.claim);const p={schemaVersion:1,method,role:req.role,chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId,claimCommitment:digest420(req.claim),finality:"FINALIZED",sourceCheckpoint:checkpoint,issuedAt:req.claim.at,expiresAt:req.claim.at+60000,decision};
  // Decisions in this isolated fixture are signed with throwaway keys. Native
  // enrollment, state and transfer facts are independently checked by reader.
  return {payload:p,signature:sign(null,Buffer.from(canonicalJson420(p)),keys[req.role].privateKey).toString("base64url")};
 }])),publicKeys,{clock:()=>appClock??now(),nativeReader:reader});
}
const material=(c)=>({audience:"420hz-awards",requestCommitment:digest420("request"),at:now(),...c});
test("R14 native Identity issuer enrollment, current revocation and frozen jury membership", {timeout:120000},async()=>{
 const member=H("private jury member"),other=H("other member"),leaf=D(["420hz-jury-member-v1",member]),sibling=D(["420hz-jury-member-v1",other]),root=D(["420hz-jury-node-v1",...[leaf,sibling].sort()]);
 let reply={eligible:true,revoked:false,ballotScoped:true,issuerId:ids.issuer,voterKey:"approved-verifier-ballot-nullifier"};
 const a=signedTransport(async()=>({...reply})),claim={mode:"IDENTITY_UNIQUE_ONE_VOTE",actor:payerRef,ballotId:"b",policyCommitment:digest420("policy"),proofRef:"minimum-disclosure-proof"};
 const first=await a.eligibility(material(claim));assert.equal(first.voterKey,reply.voterKey);assert.equal(first.issuerId,undefined);
 assert.equal((await a.eligibility(material({...claim,actor:beneficiaryRef}))).voterKey,first.voterKey);
 reply.issuerId=ids.jury;await assert.rejects(a.eligibility(material(claim)),/AWARD_NATIVE_EVIDENCE_UNVERIFIED/);reply.issuerId=ids.issuer;
 await send(identity.setIssuerTrust(ids.issuer,gov,ids.identityMeta,2,false));
 // Prior finalized enrollment remains visible; latest revocation still denies.
 await assert.rejects(a.eligibility(material(claim)),/AWARD_NATIVE_EVIDENCE_UNVERIFIED/);
 await send(identity.setIssuerTrust(ids.issuer,gov,ids.identityMeta,2,true));await finalize();
 reply={eligible:true,revoked:false,ballotScoped:true,issuerId:ids.jury,jurySnapshotRef:root,memberCommitment:member,membershipPath:[sibling],voterKey:"untrusted-external-key"};
 const j={...claim,mode:"JURY_ONE_MEMBER_ONE_VOTE",jurySnapshotRef:root};
 const v=await a.eligibility(material(j));assert.notEqual(v.voterKey,reply.voterKey);assert.equal(v.memberCommitment,undefined);assert.equal(v.membershipPath,undefined);
 assert.equal((await a.eligibility(material({...j,actor:beneficiaryRef}))).voterKey,v.voterKey);
 assert.notEqual((await a.eligibility(material({...j,ballotId:"b2"}))).voterKey,v.voterKey);
 reply.membershipPath=[H("forged member")];await assert.rejects(a.eligibility(material(j)),/AWARD_NATIVE_EVIDENCE_UNVERIFIED/);
 console.log("R14 actual Identity enrollment/revocation, signed minimum-disclosure conclusion and frozen jury membership verified; no unique-human proof scheme fabricated");
});
const yes=()=>true,denied=()=>{throw Error("outside native awards qualification")};
function dependencies(awardAuthority){
 const privateStorage={get:denied,put:denied,delete:denied,has:()=>false};
 const creativeKernel=Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied]));
 return {awardAuthority,privateStorage,creativeKernel,checkReady:async()=>true,resolveGenerationProvider:denied,preparePublication:denied,resolveChartCheckpoint:denied};
}
function surfaces(){return createProductionSurfaces420({wallet:{verifySession:yes,verifyCommunitySession:yes},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:()=>null,recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:()=>false}),awardSource:()=>null,awardAuthorize:()=>false,abuse:{verifyAction:()=>false},playback:{verifyQualifiedPlay:()=>false},checkpoint:{verifyFinalized:()=>false},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}})}
const rule={nominationMode:"OPEN_SUBMISSION",selfNomination:"DISALLOWED",maxNominationsPerNominator:4,voterEligibility:"WALLET_ONE_ACCOUNT_ONE_VOTE",quorumMode:"MIN_VALID_VOTES",quorumValue:1,winnerMode:"PLURALITY",winnerValue:0,tieMode:"CO_WINNERS",allowAbstain:true};
async function reserveNative(c,t){
 const amount=BigInt(t.amountMinor),purpose="0x"+t.transferKey,latest=await rpc("eth_getBlockByNumber",["latest",false]),ts=BigInt(latest.timestamp);
 if(c.sourceKind==="PAY"){
  const inv=purpose;
  await send(guard.approvePrize(inv,"0x"+c.resultCommitment,"0x"+c.scheduleCommitment,ids.merchant,merchantRef,payerRef,t.beneficiaryRef,amount));
  await assert.rejects(guard.connect(beneficiary).reservePrize(inv));
  await send(guard.connect(payer).reservePrize(inv));await assert.rejects(guard.connect(payer).reservePrize(inv));
  await send(invoices.connect(merchant).createInvoice(inv,{merchantId:ids.merchant,merchant:merchantRef,metadataHash:zero,currency:"0x343230",amount,expiresAt:ts+10000n,refundUntil:ts+20000n,mode:0,acceptance:1,partialPayments:false,quoteMaxSlippageBps:0,acceptedAssetsHash:ids.assetPolicy,settlementPlanHash:zero,tipPolicyHash:zero,active:true}));
  return {transferKey:t.transferKey,invoiceId:inv};
 }
 const b=await budgets.budget(ids.budget),id=await disb.canonicalId(ids.budget,t.beneficiaryRef,amount,b.validFrom,b.validUntil,ids.civic,purpose);
 let existing=null;try{existing=await disb.disbursement(id)}catch{}
 if(existing?.exists){assert.equal(c.sourceKind,"TREASURY");assert.equal(existing.purposeHash,purpose);return {transferKey:t.transferKey,disbursementId:id}}
 await send(disb.schedule(id,ids.budget,t.beneficiaryRef,amount,b.validFrom,b.validUntil,ids.civic,purpose));
 await send(caps.createGrant(H("treasury:"+t.transferKey),await A(executor),H("420/TREASURY/COMPONENT/V1"),H("420/TREASURY/ACTION/EXECUTE_DISBURSEMENT/V1"),await treasuryAuth.scopeForDisbursement(id),amount,0,0,0,0));
 if(c.sourceKind==="TREASURY")await send(caps.createGrant(H("vault shared exact beneficiary route"),await A(executor),H("420/COMPONENT/VAULT/V1"),H("420/VAULT/ACTION/WITHDRAW/V1"),await vaultAuth.scopeForRoute(ids.vault,none,t.beneficiaryRef,H("420/VAULT/ACTION/WITHDRAW/V1")),101,0,0,0,0));
 if(c.sourceKind==="TREASURY")return {transferKey:t.transferKey,disbursementId:id};
 const content=H("grant application:"+t.transferKey),app=await applications.canonicalId(ids.program,t.beneficiaryRef,1,content);
 await send(applications.connect(beneficiary).submit(app,ids.program,t.beneficiaryRef,1,amount,content));
 const terms=H("grant terms:"+t.transferKey),award=await awards.canonicalId(app,t.beneficiaryRef,amount,terms);await send(awards.createAward(award,app,t.beneficiaryRef,amount,terms));
 const mid=await milestones.canonicalId(award,1,amount,purpose);await send(milestones.createMilestone(mid,award,1,amount,purpose));await send(milestones.connect(beneficiary).submitClaim(mid,H("claim:"+t.transferKey)));await send(milestones.approve(mid,id));
 return {transferKey:t.transferKey,disbursementId:id,milestoneId:mid};
}
async function submitNative(c){
 const b=c.nativeBinding,amount=BigInt(c.amountMinor);
 if(c.sourceKind==="PAY"){
  const block=await rpc("eth_getBlockByNumber",["latest",false]),at=BigInt(block.timestamp),nonce=BigInt("0x"+c.transferKey),q=await quotes.quoteNative(b.invoiceId,payerRef,nonce,at);
  await assert.rejects(payRouter.connect(beneficiary).payNativeInvoice(b.invoiceId,nonce,at,q.quoteId,{value:amount}));
  const receipt=await send(payRouter.connect(payer).payNativeInvoice(b.invoiceId,nonce,at,q.quoteId,{value:amount}));
  const paymentId=await payments.checkoutPaymentForInvoice(b.invoiceId);assert.notEqual(paymentId,zero);
  await assert.rejects(payRouter.connect(payer).payNativeInvoice(b.invoiceId,nonce,at,q.quoteId,{value:amount}));
  return {paymentRef:paymentId,transactionHash:receipt.hash};
 }
 const [,commitment]=await executor.preview(b.disbursementId);await assert.rejects(executor.connect(beneficiary).execute(b.disbursementId,commitment));
 const receipt=await send(executor.execute(b.disbursementId,commitment));
 if(c.sourceKind==="GRANTS")await send(milestones.finalizePaid(b.milestoneId));
 await assert.rejects(executor.execute(b.disbursementId,commitment));
 return {paymentRef:b.disbursementId,transactionHash:receipt.hash};
}
test("R14 native Treasury, Grants and Pay funded prize lifecycle, receipt substitution and PostgreSQL replay recovery",{timeout:180000},async()=>{
 const plans=new Map(),confirmed=new Map(),counts=new Map();let loseOnce=true,lostReservation=true,forgeReceipt=false,lastClaim;
 const clean=c=>Object.fromEntries(Object.entries(c).filter(([k])=>!["audience","at","requestCommitment"].includes(k)));
 const authority=signedTransport(async(method,c)=>{
  if(method==="authorize")return {allowed:c.actor===gov||["nominate","vote"].includes(c.action),curatorAuthorized:false};
  if(method==="source")return {item:{id:c.targetId,owner:merchantRef,beneficiaryRef,status:"PUBLISHED",visibility:"PUBLIC",rightsBlocked:false,publishedAt:1,disclosure:"HUMAN",hasEligiblePublishedRecording:true}};
  if(method==="abuse")return {allowed:true};
  if(method==="funding")return c.action==="SETTLE"?{allowed:true}:{funding:{authorized:true,kind:c.sourceKind,currency:c.currency,availableMinor:1000}};
  if(method==="reserve"){
   let b=plans.get(c.reservationKey);if(!b){b=[];for(const t of c.transfers.filter(x=>x.amountMinor>0))b.push(await reserveNative(c,t));await finalize();if(c.sourceKind==="TREASURY"&&lostReservation){lostReservation=false;throw Error("lost native reservation response")}plans.set(c.reservationKey,b)}
   return {reserved:true,atomicIdempotency:true,reservationRef:"reservation-"+c.reservationKey,nativeBindings:b};
  }
  if(method==="observePayment"){
   lastClaim=clean(c);const r=confirmed.get(c.transferKey);return r?{status:"CONFIRMED",transferCommitment:digest420(clean(c)),...r,...(forgeReceipt?{transactionHash:H("forged receipt")}:{})}:{status:"ABSENT",transferCommitment:digest420(clean(c))};
  }
  if(method==="submitPayment"){
   assert.ok(!confirmed.has(c.transferKey));const r=await submitNative(c);confirmed.set(c.transferKey,r);counts.set(c.sourceKind,(counts.get(c.sourceKind)??0)+1);await finalize();
   if(loseOnce){loseOnce=false;throw Error("lost native transport response")}
   return {status:"ACCEPTED",atomicIdempotency:true,transferCommitment:digest420(clean(c))};
  }
  denied();
 });
 // A request's signed expiry is based on native chain time. The application
 // lifecycle clock is a separate deterministic server clock for season windows.
 let appNow=now(),appConfig={...config},key=randomBytes(32),pool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:5}),pool2=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:5});
 // Local Anvil advances finality by 128 blocks. The deterministic lifecycle
 // clock and independently observed chain clock are kept separate.
 const s=surfaces(),deps=dependencies(authority);
 try{
  await migrateRuntime420({pool,config:appConfig,key});
  const runtime=p=>createPostgresDomainRuntime420({pool:p,config:appConfig,key,dependencies:deps,awardClock:()=>{appClock=appNow;return appNow}});
  const r1=runtime(pool),r2=runtime(pool2);
  const call=(r,actor,operation,resourceRef,payload={},idempotencyKey=randomUUID())=>{
   const input={domain:"awards",operation,resourceRef,payload,...(actor?{actorRef:actor,idempotencyKey}:{})};
   const session=actor?{actorRef:actor,authorized:true,audience:appConfig.serviceId,expiresAt:Date.now()+60000,authorizationRef:"isolated-owner-proof",materialDigest:authorizationDigest(input,appConfig),awardContext:{account:actor}}:null;
   return composeProductionDomains420({config:appConfig,runtime:r,surfaces:s}).awards[operation]({input,actor:session}).then(x=>x.data);
  };
  const manage=(command,id,args={},r=r1,actor=gov)=>call(r,actor,"manage",id,{command,arguments:args});
  const change=(type,id,to)=>manage("change",id,{type,to});
  const settle=(id,r=r2,actor=gov)=>call(r,actor,"settlePrize",id,{});
  await manage("program","program",{name:"Native awards"});await change("program","program","ACTIVE");await manage("policy","policy",{version:1,rules:rule});
  const start=appNow+1000;
  await manage("season","season",{programId:"program",policyId:"policy",nominationStart:start,nominationEnd:start+1000,votingStart:start+2000,votingEnd:start+3000});
  const cases=[["treasury","TREASURY",ids.budget,101],["grants","GRANTS",ids.program,77],["pay","PAY",payerRef,53]];
  for(const [cat,sourceKind,sourceRef,amountMinor] of cases){await manage("category",cat,{seasonId:"season",policyId:"policy",key:cat,targetType:"RECORDING",definitionCommitment:D(cat),version:1});await manage("schedule","schedule-"+cat,{seasonId:"season",categoryId:cat,sourceKind,sourceRef,currency:"420",amountMinor});await change("category",cat,"ACTIVE")}
  await change("season","season","SCHEDULED");appNow=start;await change("season","season","NOMINATIONS_OPEN");
  for(const [cat] of cases){const n=await call(r1,payerRef,"nominate",cat,{targetId:"song-"+cat});await manage("curate",n.id)}
  appNow=start+1001;await change("season","season","NOMINATIONS_CLOSED");for(const [cat] of cases)await manage("freeze","ballot-"+cat,{categoryId:cat});await change("season","season","BALLOT_FROZEN");
  appNow=start+2000;for(const [cat] of cases)await change("ballot","ballot-"+cat,"OPEN");await change("season","season","VOTING_OPEN");
  for(const [cat] of cases)await call(r1,payerRef,"vote","ballot-"+cat,{targetId:"song-"+cat});
  appNow=start+3001;for(const [cat] of cases)await change("ballot","ballot-"+cat,"CLOSED");await change("season","season","VOTING_CLOSED");for(const [cat] of cases)await manage("finalize","ballot-"+cat,{resultId:"result-"+cat});await change("season","season","FINALIZED");
  for(const [cat] of cases)await manage("plan","plan-"+cat,{scheduleId:"schedule-"+cat,resultId:"result-"+cat});
  await assert.rejects(settle("plan-treasury",r2,payerRef),/FORBIDDEN/);
  await assert.rejects(settle("plan-treasury"),/lost native reservation response/);
  assert.equal((await budgets.budget(ids.budget)).committed,101n);
  assert.equal((await settle("plan-treasury",runtime(pool2))).status,"RESERVED");assert.equal((await budgets.budget(ids.budget)).committed,101n);
  for(const [cat] of cases.slice(1))assert.equal((await settle("plan-"+cat)).status,"RESERVED");
  assert.equal(counts.size,0);
  const before=BigInt(await rpc("eth_getBalance",[beneficiaryRef,"latest"]));
  await send(caps.revokeGrant(H("vault shared exact beneficiary route")));await finalize();
  await assert.rejects(settle("plan-treasury"),/AWARD_NATIVE_EVIDENCE_UNVERIFIED/);assert.equal(counts.size,0);
  await send(caps.createGrant(H("vault restored exact beneficiary route"),await A(executor),H("420/COMPONENT/VAULT/V1"),H("420/VAULT/ACTION/WITHDRAW/V1"),await vaultAuth.scopeForRoute(ids.vault,none,beneficiaryRef,H("420/VAULT/ACTION/WITHDRAW/V1")),101,0,0,0,0));await finalize();
  await assert.rejects(settle("plan-treasury"),/lost native transport response/);
  forgeReceipt=true;await assert.rejects(settle("plan-treasury",runtime(pool2)),/AWARD_NATIVE_EVIDENCE_UNVERIFIED/);forgeReceipt=false;
  assert.equal((await settle("plan-treasury",runtime(pool2))).settledMinor,101);assert.equal(counts.get("TREASURY"),1);
  for(const [cat,, ,amount] of cases.slice(1))assert.equal((await settle("plan-"+cat)).settledMinor,amount);
  for(const [cat,kind,,amount] of cases){assert.equal((await settle("plan-"+cat,runtime(pool2))).settledMinor,amount);assert.equal(counts.get(kind),1)}
  const b=await budgets.budget(ids.budget);assert.equal(b.committed,178n);assert.equal(b.executed,178n);assert.equal(await rpc("eth_getBalance",[await A(vault),"latest"]),"0x336");
  // The beneficiary itself signs Grants claims and spends gas before the
  // measured interval; all prize execution transactions use other signers.
  assert.equal(BigInt(await rpc("eth_getBalance",[beneficiaryRef,"latest"]))-before,231n);
  assert.equal((await programs.program(ids.program)).awarded,77n);
  // A merchant owning two IDs must not substitute the other payout identity.
  const decoy=H("other merchant identity"),inv=H("guard substitution"),ts=BigInt((await rpc("eth_getBlockByNumber",["latest",false])).timestamp);
  await send(merchants.connect(merchant).register(decoy,zero,zero,payerRef));
  await send(guard.approvePrize(inv,H("guard test result"),H("guard test schedule"),ids.merchant,merchantRef,payerRef,beneficiaryRef,9));
  await send(guard.connect(payer).reservePrize(inv));
  await send(invoices.connect(merchant).createInvoice(inv,{merchantId:decoy,merchant:merchantRef,metadataHash:zero,currency:"0x343230",amount:9,expiresAt:ts+10000n,refundUntil:ts+20000n,mode:0,acceptance:1,partialPayments:false,quoteMaxSlippageBps:0,acceptedAssetsHash:ids.assetPolicy,settlementPlanHash:zero,tipPolicyHash:zero,active:true}));
  await assert.rejects(quotes.quoteNative(inv,payerRef,BigInt(inv),BigInt((await rpc("eth_getBlockByNumber",["latest",false])).timestamp)));
  assert.equal(await payments.checkoutPaymentForInvoice(inv),zero);await send(guard.connect(payer).cancelPrize(inv));assert.equal(await invoices.closed(inv),true);
  const accounting=await call(runtime(pool2),null,"read","plan-pay",{kind:"prize"});assert.equal(accounting.status,"SETTLED");assert.ok(!JSON.stringify(accounting).includes(payerRef));
  await assert.rejects(authority.observePayment({...material({...lastClaim,amountMinor:lastClaim.amountMinor+1}),at:appNow}),/AWARD_NATIVE_EVIDENCE_UNVERIFIED/);
  console.log("R14 actual native Treasury Vault release, Grants milestone payment and guarded Pay checkout; PostgreSQL restart, lost-response recovery, unauthorized execution, receipt substitution, single payout and conservation verified; lost reservation recovery, stable native IDs, deterministic Pay nonce and merchant substitution rejection verified");
 }finally{await pool2.end();await pool.end()}
});
