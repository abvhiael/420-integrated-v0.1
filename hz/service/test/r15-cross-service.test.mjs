import test from "node:test";
import assert from "node:assert/strict";
import {generateKeyPairSync,verify} from "node:crypto";
import {recordCrossServiceFacts420,buildCrossServiceSnapshot420,stageCrossServiceSnapshot420,signCrossServiceView420} from "../src/cross-service-runtime.mjs";
import {createIndexerProjectionReader420} from "../src/indexer-projection-reader.mjs";
const H=n=>"0x"+n.repeat(64), config={chainId:420,networkId:"qualification",serviceId:"hz:qualification"};
test("R15 source facts, public identity, separate commitments, tombstones",()=>{
 const p={projectId:"project",ownerRef:"alice",status:"ACTIVE",takes:new Map()};
 const state={jobs:new Map([["job",{jobId:"job",actor:"alice",projectId:"project",state:"SUCCEEDED",updatedAt:100}]]),workspace:{projects:new Map([["project",p]])},awardDomain:{nominations:new Map(),results:new Map(),categories:new Map()},prizes:{records:new Map()},charts:{events:new Map()},crossService:{facts:new Map(),snapshots:new Map(),deliveries:new Map()}};
 const batch={height:4,checkpoint:H("1"),asOf:500,records:[],events:[],catalog:[{releaseId:"9007199254740993",recordingId:"9007199254740995",creatorId:"3",publisherId:"3",position:0,publishedAt:100,recordingMetadataHash:H("2"),releaseMetadataHash:H("3"),source:{transactionHash:H("4"),blockHash:H("5"),height:2,logIndex:"0",address:"0x"+"a".repeat(40)}}]};
 recordCrossServiceFacts420(state);const build=()=>buildCrossServiceSnapshot420({config,state,batch,community:{activity:[]},now:1000});
 let s=stageCrossServiceSnapshot420(state,build(),"1");assert.equal(s.views.public.catalog[0].recordingId,"9007199254740995");assert.equal(s.views.notifications[0].objectId,"job");
 const {privateKey,publicKey}=generateKeyPairSync("ed25519"),signed=signCrossServiceView420(s,"public",privateKey);const raw=Buffer.from(signed.payload,"base64url");assert(verify(null,raw,publicKey,Buffer.from(signed.signature,"base64url")));assert(!raw.toString().includes("alice"));
 const pv=s.roleVersions.public.sequence;
 state.jobs.get("job").updatedAt=200;recordCrossServiceFacts420(state);assert.equal(stageCrossServiceSnapshot420(state,build(),"2").sequence,s.sequence);
 p.status="DELETED";recordCrossServiceFacts420(state);s=stageCrossServiceSnapshot420(state,build(),"3");assert.equal(s.views.notifications.length,0);assert.equal(s.roleVersions.public.sequence,pv);assert(!JSON.stringify([...state.crossService.facts.values()]).includes("alice"));
 batch.catalog=[];batch.checkpoint=H("6");s=stageCrossServiceSnapshot420(state,build(),"4");assert.equal(s.views.public.catalog.length,0);assert.equal(s.roleVersions.public.sequence,"2");
});
test("R15 Indexer reader rejects wrong block, incomplete log and unsuccessful receipt",async()=>{
 const l={height:4,blockHash:H("1"),transactionHash:H("2"),index:"0",address:"0x"+"a".repeat(40),data:"0x1234",topics:[H("3")]};
 const indexed={chainId:420,blockNumber:4,blockHash:l.blockHash,transactionHash:l.transactionHash,logIndex:0,address:l.address,data:l.data,topics:l.topics};let bad=false;
 const fetcher=async url=>{const path=new URL(url).pathname;let obj=path==="/v1/health"?{canonicalAuthority:false,health:{chainId:420,state:"HEALTHY",finalizedHeight:4}}:path==="/v1/blocks/0"?{chainId:420,number:0,hash:H("0")}:path.endsWith("/logs")?{canonicalAuthority:false,data:bad?[]:[indexed]}:path.startsWith("/v1/receipts/")?{canonicalAuthority:false,data:{...indexed,status:1}}:{chainId:420,number:4,hash:l.blockHash,finality:"FINALIZED"};return new Response(JSON.stringify(obj),{headers:{"content-type":"application/json"}})};
 const reader=createIndexerProjectionReader420({origin:"https://indexer.example",chainId:420,genesisHash:H("0"),fetcher});
 await reader.checkpoint({height:4,hash:l.blockHash});await reader.batch().log(l);await assert.rejects(reader.checkpoint({height:4,hash:H("9")}));bad=true;await assert.rejects(reader.batch().log(l));
});

test("R15 community, chart, award and verified prize retain exact canonical identities",()=>{
 const recordingId="9007199254740995",checkpoint=H("1");
 const result={id:"award-result",state:"FINALIZED",categoryId:"category",seasonId:"season",ballotId:"ballot",resultCommitment:"a".repeat(64),winnerTargetIds:[recordingId],finalizedAt:300};
 const prize={id:"prize",resultId:result.id,resultCommitment:result.resultCommitment,status:"SETTLED",sourceKind:"TREASURY",currency:"CAD",totalMinor:100,settledMinor:100,beneficiaryRef:"private-beneficiary"};
 const state={awardDomain:{results:new Map([[result.id,result]]),categories:new Map([["category",{targetType:"RECORDING"}]])},prizes:{records:new Map([[prize.id,prize]])},charts:{events:new Map([["canonical-chart-input:input",{checkpoint}],["canonical-chart-snapshot:chart",{snapshotId:"chart",inputCommitment:"input",family:"recording",window:"daily",windowEnd:500,resultCommitment:"b".repeat(64)}]])},crossService:{facts:new Map()}};
 const batch={height:4,checkpoint,asOf:500,records:[],events:[{id:"play",checkpoint,public:true,signal:"QUALIFIED_PLAY",recordingId}],catalog:[{releaseId:"9007199254740993",recordingId,creatorId:"3",publisherId:"3",position:0,publishedAt:100,recordingMetadataHash:H("2"),releaseMetadataHash:H("3"),source:{transactionHash:H("4"),blockHash:H("5"),height:2,logIndex:"0",address:"0x"+"a".repeat(40)}}]};
 const community={activity:[{type:"SHARE",sourceId:"share",sourceRevision:1,recordingId}]};
 const build=confirmedPrizes=>buildCrossServiceSnapshot420({config,state,batch,community,confirmedPrizes}).views.public;
 assert(!build(new Set()).explorer.some(x=>x.id==="prize"));
 const view=build(new Set(["prize"]));
 assert.equal(view.search.find(x=>x.id===result.id).winnerTargetIds[0],recordingId);
 assert.equal(view.explorer.find(x=>x.id===prize.id).resultId,result.id);
 assert.equal(view.explorer.find(x=>x.id==="chart").resultCommitment,"b".repeat(64));
 assert.equal(view.activities[0].recordingId,recordingId);assert.equal(view.analytics.playback.qualifiedPlays,1);assert(!JSON.stringify(view).includes("private-beneficiary"));
 batch.catalog=[];batch.events=[];assert(!build(new Set(["prize"])).explorer.some(x=>x.id===result.id||x.id===prize.id));assert.equal(result.winnerTargetIds[0],recordingId);
});
