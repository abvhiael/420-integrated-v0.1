import test from "node:test";
import assert from "node:assert/strict";
import {generateKeyPairSync,sign,randomUUID,randomBytes} from "node:crypto";
import pg from "pg";
import {canonicalJson420,digest420} from "../../generate/src/schema.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {createAwardAuthority420,awardRoles420,awardMethods420} from "../src/award-authority.mjs";
import {createPostgresDomainRuntime420,migrateRuntime420,runtimeNamespace} from "../src/postgres-runtime.mjs";
import {composeProductionDomains420,authorizationDigest} from "../src/domains.mjs";

const yes=()=>true,denied=()=>{throw Error("outside HZ-R14 scope")};
const H=x=>"0x"+digest420(x);
function signedAuthority(config,clock){
 const keys=Object.fromEntries(awardRoles420.map(r=>[r,generateKeyPairSync("ed25519")]));
 const publicKeys=Object.fromEntries(awardRoles420.map(r=>[r,keys[r].publicKey.export({type:"spki",format:"pem"})]));
 const state={fault:null,reservations:new Map(),payments:new Map(),submits:0,loseOnce:true,support:3,privateTarget:null,blocked:new Set()};
 const transfer=c=>Object.fromEntries(Object.entries(c).filter(([k])=>!["audience","at","requestCommitment"].includes(k)));
 const decide=(method,c)=>{
  if(method==="authorize")return {allowed:["nominate","vote"].includes(c.action)||c.actor==="admin",curatorAuthorized:c.actor==="curator"};
  if(method==="source")return {item:{id:c.targetId,owner:"owner-"+c.targetId,beneficiaryRef:"beneficiary-"+c.targetId,status:c.targetType==="RECORDING"?"PUBLISHED":"ACTIVE",visibility:state.privateTarget===c.targetId?"PRIVATE":"PUBLIC",rightsBlocked:false,publishedAt:100,disclosure:"HUMAN",hasEligiblePublishedRecording:true}};
  if(method==="support")return {count:state.support,publicOnly:true,distinct:true};
  if(method==="abuse")return {allowed:!state.blocked.has(c.actor),invalidate:c.reasonCommitment==="verified-objective-reason"};
  if(method==="eligibility")return {eligible:c.proofRef!=="denied",revoked:c.proofRef==="revoked",ballotScoped:true,voterKey:"key-"+c.proofRef,...(c.jurySnapshotRef?{jurySnapshotRef:c.jurySnapshotRef}:{})};
  if(method==="funding")return c.action==="SETTLE"?{allowed:!state.blocked.has(c.beneficiaryRef)}:{funding:{authorized:true,kind:c.sourceKind,currency:c.currency,availableMinor:10000}};
  if(method==="reserve"){
   const claim=transfer(c),old=state.reservations.get(c.reservationKey),commitment=digest420(claim);
   if(old&&old.commitment!==commitment)throw Error("reservation collision");
   const reservationRef="reserve-"+c.reservationKey;state.reservations.set(c.reservationKey,{commitment,reservationRef});return {reserved:true,atomicIdempotency:true,reservationRef};
  }
  const exact=transfer(c),commitment=digest420(exact),prior=state.payments.get(c.transferKey);
  if(prior&&prior.commitment!==commitment)throw Error("transfer collision");
  if(method==="observePayment")return prior?{status:"CONFIRMED",transferCommitment:commitment,paymentRef:prior.paymentRef}:{status:"ABSENT",transferCommitment:commitment};
  if(method==="submitPayment"){
   if(!prior){state.submits++;state.payments.set(c.transferKey,{commitment,paymentRef:"pay-"+c.transferKey,amountMinor:c.amountMinor,sourceKind:c.sourceKind,beneficiaryRef:c.beneficiaryRef})}
   if(state.loseOnce){state.loseOnce=false;throw Error("simulated lost canonical response")}
   return {status:"ACCEPTED",atomicIdempotency:true,transferCommitment:commitment};
  }
  denied();
 };
 const transport=Object.fromEntries(awardMethods420.map(method=>[method,async req=>{
  const c=req.claim,decision=decide(method,c),p={schemaVersion:1,method,role:req.role,chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId,claimCommitment:digest420(c),finality:"FINALIZED",sourceCheckpoint:H("finalized-"+req.role),issuedAt:c.at,expiresAt:c.at+60000,decision};
  if(state.fault==="claim")p.claimCommitment=digest420("wrong");
  if(state.fault==="expiry")p.expiresAt=clock()-1;
  if(state.fault==="chain")p.chainId++;
  if(state.fault==="jury"&&method==="eligibility")p.decision.jurySnapshotRef="wrong";
  const signature=sign(null,Buffer.from(canonicalJson420(p)),keys[state.fault==="signature"?"governance":req.role].privateKey).toString("base64url");
  return {payload:p,signature};
 }]));
 return {state,transport,publicKeys,authority:createAwardAuthority420(config,transport,publicKeys,{clock})};
}
function deps(awardAuthority){
 const privateStorage={get:denied,put:denied,delete:denied,has:()=>false};
 const creativeKernel=Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied]));
 return {awardAuthority,privateStorage,creativeKernel,checkReady:async()=>true,resolveGenerationProvider:denied,preparePublication:denied,resolveChartCheckpoint:denied};
}
function surfaces(){return createProductionSurfaces420({wallet:{verifySession:yes,verifyCommunitySession:yes},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:()=>null,recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:()=>false}),awardSource:()=>null,awardAuthorize:()=>false,abuse:{verifyAction:()=>false},playback:{verifyQualifiedPlay:()=>false},checkpoint:{verifyFinalized:()=>false},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}})}
const rule={nominationMode:"OPEN_SUBMISSION",selfNomination:"DISALLOWED",maxNominationsPerNominator:4,voterEligibility:"WALLET_ONE_ACCOUNT_ONE_VOTE",quorumMode:"MIN_VALID_VOTES",quorumValue:1,winnerMode:"PLURALITY",winnerValue:0,tieMode:"CO_WINNERS",allowAbstain:true};
test("R14 exact signed role/claim/network/expiry authority receipts fail closed",async()=>{
 let now=100;const config={chainId:31337,networkId:"qual",serviceId:"hz:fixture"},f=signedAuthority(config,()=>now);
 const claim={at:now,mode:"IDENTITY_UNIQUE_ONE_VOTE",ballotId:"b",proofRef:"proof",policyCommitment:"p",audience:"420hz-awards",actor:"a"};
 assert.equal((await f.authority.eligibility(claim)).voterKey,"key-proof");
 for(const fault of ["claim","expiry","chain","signature"]){f.state.fault=fault;await assert.rejects(f.authority.eligibility(claim),/AWARD_AUTHORITY_UNVERIFIED/)}
 f.state.fault=null;
 assert.throws(()=>createAwardAuthority420(config,f.transport,{}),/AWARD_AUTHORITY_UNVERIFIED/);
});
test("R14 PostgreSQL lifecycle, signed identity/jury/community receipts, concurrent replay, runoff, privacy and prize recovery",{timeout:120000},async()=>{
 let now=1000;const config={production:true,chainId:31337,networkId:"qualification",serviceId:"hz:"+randomUUID()},key=randomBytes(32),clock=()=>now;
 const f=signedAuthority(config,clock),dependencies=deps(f.authority),s=surfaces();
 const pool=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:5}),pool2=new pg.Pool({connectionString:process.env.HZ_TEST_DATABASE_URL,max:5});
 try{
  await migrateRuntime420({pool,config,key});
  const runtime=p=>createPostgresDomainRuntime420({pool:p,config,key,dependencies,awardClock:clock});
  const r1=runtime(pool),r2=runtime(pool2);
  const call=(r,actor,operation,resourceRef,payload={},idempotencyKey=randomUUID())=>{
   const input={domain:"awards",operation,resourceRef,payload,...(actor?{actorRef:actor,idempotencyKey}:{})};
   const session=actor?{actorRef:actor,authorized:true,audience:config.serviceId,expiresAt:Date.now()+60000,authorizationRef:"wallet-proof",materialDigest:authorizationDigest(input,config),awardContext:{account:actor}}:null;
   return composeProductionDomains420({config,runtime:r,surfaces:s}).awards[operation]({input,actor:session}).then(x=>x.data);
  };
  const manage=(command,id,args={},r=r1,actor="admin")=>call(r,actor,"manage",id,{command,arguments:args});
  const change=(type,id,to,r=r1)=>manage("change",id,{type,to},r);
  const nominate=(cat,target,actor="alice",r=r1)=>call(r,actor,"nominate",cat,{targetId:target});
  const vote=(b,target,actor,proof,r=r1)=>call(r,actor,"vote",b,{targetId:target,...(proof?{proof}:{})});
  const read=(kind,id,r=r2)=>call(r,null,"read",id,{kind});
  const settle=(id,r=r2)=>call(r,"admin","settlePrize",id,{});
  await assert.rejects(manage("program","bad",{name:"Bad"},r1,"alice"),/FORBIDDEN/);
  await manage("program","program",{name:"Awards"});await change("program","program","ACTIVE");
  const categories=[
   ["identity",{...rule,nominationMode:"COMMUNITY_THRESHOLD",thresholdType:"PUBLIC_FAVORITES",thresholdValue:2,voterEligibility:"IDENTITY_UNIQUE_ONE_VOTE"},"TREASURY",101],
   ["jury",{...rule,nominationMode:"CURATED_SUBMISSION",voterEligibility:"JURY_ONE_MEMBER_ONE_VOTE",jurySnapshotRef:"jury-frozen",tieMode:"RUNOFF_REQUIRED",runoffDurationMs:100},"GRANTS",7],
   ["wallet",{...rule,quorumValue:3},null,0],
   ["pay",{...rule,tieMode:"NO_WINNER"},"PAY",9]
  ];
  for(const [cat,rules] of categories)await manage("policy","policy-"+cat,{version:1,rules});
  await manage("season","season",{programId:"program",policyId:"policy-wallet",nominationStart:1100,nominationEnd:1200,votingStart:1300,votingEnd:1400});
  for(const [cat,,sourceKind,amountMinor] of categories){
   await manage("category",cat,{seasonId:"season",policyId:"policy-"+cat,key:cat,targetType:"RECORDING",definitionCommitment:H(cat),version:1});
   await manage("schedule","schedule-"+cat,{seasonId:"season",categoryId:cat,currency:"420",amountMinor,...(sourceKind?{sourceKind,sourceRef:"funding-"+cat}:{})});
   await change("category",cat,"ACTIVE");
  }
  await assert.rejects(manage("schedule","duplicate",{seasonId:"season",categoryId:"wallet",currency:"420",amountMinor:0}),/SCHEDULE_EXISTS/);
  await change("season","season","SCHEDULED");assert.equal((await read("catalog","catalog")).seasons.length,1);
  await assert.rejects(change("season","season","NOMINATIONS_OPEN"),/AWARD_TRANSITION_NOT_READY/);
  now=1100;await change("season","season","NOMINATIONS_OPEN");
  f.state.support=1;await assert.rejects(nominate("identity","song-a"),/THRESHOLD_NOT_MET/);f.state.support=3;
  f.state.privateTarget="song-a";await assert.rejects(nominate("identity","song-a"),/SOURCE_NOT_ELIGIBLE/);f.state.privateTarget=null;
  await assert.rejects(nominate("jury","song-a"),/CURATOR_REQUIRED/);
  for(const [cat] of categories){
   for(const target of ["song-a","song-b"]){const n=await nominate(cat,target,cat==="jury"?"curator":"alice");await manage("curate",n.id)}
  }
  now=1200;await assert.rejects(change("season","season","NOMINATIONS_CLOSED"),/AWARD_TRANSITION_NOT_READY/);
  now=1201;await change("season","season","NOMINATIONS_CLOSED");
  for(const [cat] of categories)await manage("freeze","ballot-"+cat,{categoryId:cat});
  await assert.rejects(manage("freeze","duplicate-ballot",{categoryId:"identity"}),/BALLOT_EXISTS/);
  await change("season","season","BALLOT_FROZEN");
  now=1300;for(const [cat] of categories)await change("ballot","ballot-"+cat,"OPEN");
  await change("season","season","VOTING_OPEN");
  await assert.rejects(vote("ballot-identity","song-a","alice","revoked"),/ELIGIBILITY_INVALID/);
  f.state.fault="jury";await assert.rejects(vote("ballot-jury","song-a","alice","juror-a"),/ELIGIBILITY_INVALID/);f.state.fault=null;
  f.state.blocked.add("blocked");await assert.rejects(vote("ballot-wallet","song-a","blocked"),/VOTE_ABUSE/);f.state.blocked.clear();
  const concurrent=await Promise.allSettled([vote("ballot-identity","song-a","alice","shared",r1),vote("ballot-identity","song-a","alias-wallet","shared",r2)]);
  assert.equal(concurrent.filter(x=>x.status==="fulfilled").length,1);assert.match(concurrent.find(x=>x.status==="rejected").reason.message,/VOTE_REPLAY/);
  await vote("ballot-identity","song-b","bob","distinct");
  await vote("ballot-jury","song-a","juror-a","member-a");await vote("ballot-jury","song-b","juror-b","member-b");
  await assert.rejects(vote("ballot-jury","song-b","juror-alias","member-a"),/VOTE_REPLAY/);
  await vote("ballot-wallet","song-a","alice");
  await vote("ballot-pay","song-a","alice");await vote("ballot-pay","song-b","bob");
  const invalid=await vote("ballot-pay","song-b","carol");await manage("invalidateVote",invalid.id,{reasonCommitment:"verified-objective-reason"});
  await assert.rejects(vote("ballot-pay","song-a","carol"),/VOTE_REPLAY/);
  now=1400;await assert.rejects(change("ballot","ballot-identity","CLOSED"),/AWARD_TRANSITION_NOT_READY/);
  now=1401;for(const [cat] of categories)await change("ballot","ballot-"+cat,"CLOSED");
  await change("season","season","VOTING_CLOSED");
  const results={};for(const [cat] of categories)results[cat]=await manage("finalize","ballot-"+cat,{resultId:"result-"+cat});
  assert.deepEqual(results.identity.winnerTargetIds,["song-a","song-b"]);assert.equal(results.identity.tally.validVotes,2);
  assert.equal(results.jury.tally.outcome,"RUNOFF_REQUIRED");assert.deepEqual(results.jury.tally.runoffTargets,["song-a","song-b"]);
  assert.equal(results.wallet.tally.outcome,"NO_QUORUM");assert.equal(results.pay.tally.outcome,"NO_WINNER");assert.equal(results.pay.tally.invalidated,1);
  await assert.rejects(change("season","season","FINALIZED"),/AWARD_TRANSITION_NOT_READY/);
  await assert.rejects(manage("plan","bad-plan",{scheduleId:"schedule-jury",resultId:"result-jury"}),/RUNOFF_REQUIRED/);
  await manage("runoff","runoff-jury",{resultId:"result-jury",votingStart:1500});
  assert.deepEqual((await read("ballot","runoff-jury")).targets.sort(),["song-a","song-b"]);
  now=1500;await change("ballot","runoff-jury","OPEN");await vote("runoff-jury","song-a","juror-a","member-a");await vote("runoff-jury","song-a","juror-b","member-b");
  now=1601;await change("ballot","runoff-jury","CLOSED");const runoff=await manage("finalize","runoff-jury",{resultId:"result-runoff"});
  assert.deepEqual(runoff.winnerTargetIds,["song-a"]);await change("season","season","FINALIZED");await change("season","season","ARCHIVED");
  await manage("badge","badge-a",{resultId:"result-identity",targetId:"song-a"});await assert.rejects(manage("badge","badge-duplicate",{resultId:"result-identity",targetId:"song-a"}),/BADGE_EXISTS/);
  await assert.rejects(manage("finalize","ballot-identity",{resultId:"second-result"}),/NOT_FINALIZABLE/);
  for(const [cat] of categories){const resultId=cat==="jury"?"result-runoff":"result-"+cat;await manage("plan","plan-"+cat,{scheduleId:"schedule-"+cat,resultId})}
  await assert.rejects(manage("plan","duplicate-plan",{scheduleId:"schedule-identity",resultId:"result-identity"}),/PRIZE_PLAN_EXISTS/);
  assert.equal((await settle("plan-wallet")).status,"ZERO_PRIZE");assert.equal((await settle("plan-pay")).status,"NO_WINNER");assert.equal(f.state.submits,0);
  assert.equal((await settle("plan-identity")).status,"RESERVED");assert.equal(f.state.submits,0);
  await assert.rejects(settle("plan-identity"),/lost canonical response/);assert.equal(f.state.submits,1);
  const accounting=await settle("plan-identity",r1);assert.equal(accounting.status,"SETTLED");assert.equal(accounting.settledMinor,101);assert.equal(f.state.submits,2);
  assert.deepEqual([...f.state.payments.values()].filter(x=>x.sourceKind==="TREASURY").map(x=>x.amountMinor).sort((a,b)=>a-b),[50,51]);
  await settle("plan-identity");assert.equal(f.state.submits,2);
  assert.equal((await settle("plan-jury")).status,"RESERVED");assert.equal((await settle("plan-jury")).settledMinor,7);assert.equal(f.state.submits,3);
  const restarted=runtime(pool2),archive=await read("archive","catalog",restarted);
  assert.equal(archive.length,1);assert.equal(archive[0].results.length,5);assert.equal(archive[0].badges.length,1);
  assert.deepEqual(await read("result","result-identity",restarted),results.identity);
  const pub=JSON.stringify([archive,await read("season","season"),await read("prize","plan-identity")]);
  for(const privateValue of ["alias-wallet","key-shared","member-a","nominatorRef","voterEligibilityRef","beneficiary-song","funding-identity","transferKey","proofRef"])assert.ok(!pub.includes(privateValue),privateValue);
  const ns=runtimeNamespace(config),db=await pool.query("SELECT payload FROM hz_runtime_record WHERE namespace=$1",[ns]);
  assert.ok(db.rowCount>0);for(const row of db.rows){assert.equal(row.payload.includes(Buffer.from("key-shared")),false);assert.equal(row.payload.includes(Buffer.from("beneficiary-song")),false)}
  console.log("R14 actual PostgreSQL persistent lifecycle, signed role proofs, concurrent unique voter rejection, deterministic runoff, immutable history, zero/funded prizes and lost-response recovery verified");
 }finally{await pool2.end();await pool.end()}
});
