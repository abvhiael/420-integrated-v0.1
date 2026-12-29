// Canonical chart input, read only. Never accepts a caller-supplied play,
// rank, listener or indexer aggregate. All source reads share one finalized block.
import {createHash,createHmac} from "node:crypto";
import {keccak256} from "./registry.mjs";
import {digest420} from "../../generate/src/schema.js";
import {calldata420,word420,words420,quantity420,isHash420,isAddress420} from "./creative-publication-reader.mjs";
const fail=(code="CHART_SOURCE_UNAVAILABLE")=>{throw Object.assign(Error(code),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
const digest=x=>createHash("sha256").update(JSON.stringify(x)).digest("hex");
const topic=s=>keccak256(Buffer.from(s));
const closedTopic=topic("PlaybackSessionClosed(bytes32,uint64)"),publishedTopic=topic("ReleasePublished(uint256,uint64)");
const id=w=>BigInt("0x"+w).toString();
const num=w=>{const n=Number(BigInt("0x"+w));if(!Number.isSafeInteger(n)||n<0)fail();return n};
const ms=w=>{const n=num(w)*1000;if(!Number.isSafeInteger(n))fail();return n};
const q=n=>"0x"+BigInt(n).toString(16);
const text=(x,n=128)=>typeof x==="string"&&x.length>0&&x.length<=n;
const compare=(a,b)=>a<b?-1:a>b?1:0;
export function createCanonicalChartSource420({config,modules,rpc,snapshot,listenerKey,attestorRef,authority,startBlock=0,maxBlocks=200000,maxLogs=25000}){
 if(!Buffer.isBuffer(listenerKey)||listenerKey.length!==32||listenerKey.every(x=>x===0)||!isAddress420(attestorRef)||typeof authority?.publicRecording!=="function"||typeof authority?.qualifySession!=="function"||!Number.isSafeInteger(startBlock)||startBlock<0||!Number.isSafeInteger(maxBlocks)||maxBlocks<1||!Number.isSafeInteger(maxLogs)||maxLogs<1)fail();
 const address=k=>{const a=modules[k]?.address;if(!isAddress420(a))fail();return a};
 const view=async(s,k,sig,args="")=>words420(await rpc("eth_call",[{to:address(k),data:calldata420(sig,args)},s.block]));
 const listenerFor=account=>"0x"+createHmac("sha256",listenerKey).update(JSON.stringify(["420hz-listener-v1",config.chainId,config.networkId,config.serviceId,account])).digest("hex");
 const scoreToken=listener=>createHmac("sha256",listenerKey).update(JSON.stringify(["420hz-chart-listener-v1",config.chainId,config.networkId,listener])).digest("hex");
 async function blockAt(n){const b=await rpc("eth_getBlockByNumber",[q(n),false]);if(!b||!isHash420(b.hash)||quantity420(b.number)!==BigInt(n))fail();return b}
 async function logs(s,k,event,tip,indexed=null){
  // No truncation or incomplete source pages are publishable. Deployment
  // boundary is independently checked below, not accepted as a cursor assertion.
  const out=[],seen=new Set(),blocks=new Map();
  for(let from=startBlock;from<=tip;from+=1000){
   const to=Math.min(tip,from+999),page=await rpc("eth_getLogs",[{address:address(k),topics:[event],fromBlock:q(from),toBlock:q(to)}]);
   if(!Array.isArray(page)||out.length+page.length>maxLogs)fail("CHART_SOURCE_CAPACITY");
   for(const l of page){
    if(l.address!==address(k)||l.removed!==false||l.topics?.length!==2||l.topics[0]!==event||!isHash420(l.topics[1])||!isHash420(l.blockHash)||!isHash420(l.transactionHash)||!/^0x[0-9a-f]{64}$/.test(l.data))fail();
    const height=Number(quantity420(l.blockNumber)),ix=quantity420(l.logIndex);
    if(!Number.isSafeInteger(height)||height<from||height>to)fail();
    const key=l.blockHash+":"+ix;
    if(seen.has(key))fail("CHART_DUPLICATE_SOURCE_LOG");seen.add(key);
    if(!blocks.has(height))blocks.set(height,await blockAt(height));
    const b=blocks.get(height);if(b.hash!==l.blockHash)fail("CHART_REORGANIZED");
    const at=Number(quantity420(b.timestamp))*1000;if(!Number.isSafeInteger(at))fail();
    // Check the exact successful transaction receipt, not just an index entry.
    const receipt=await rpc("eth_getTransactionReceipt",[l.transactionHash]);
    if(receipt?.status!=="0x1"||receipt.blockHash!==l.blockHash||receipt.blockNumber!==l.blockNumber||receipt.transactionHash!==l.transactionHash||!receipt.logs?.some(x=>x.address===l.address&&x.logIndex===l.logIndex&&x.data===l.data&&JSON.stringify(x.topics)===JSON.stringify(l.topics)))fail();
    if(indexed)await indexed.log({...l,height,index:ix.toString()});
    out.push({...l,at,height,index:ix.toString()});
   }
  }
  return out.sort((a,b)=>a.height-b.height||compare(BigInt(a.index),BigInt(b.index)));
 }
 async function load({checkpoint=null,delivery,indexed=null}={}){
  if(typeof delivery!=="function")fail("CHART_DELIVERY_AUTHORITY_REQUIRED");
  const s=await snapshot(),tipBlock=await rpc("eth_getBlockByHash",[s.sourceCheckpoint,false]),final=await rpc("eth_getBlockByNumber",["finalized",false]);
  if(!tipBlock||tipBlock.hash!==s.sourceCheckpoint||final?.hash!==s.sourceCheckpoint||checkpoint!==null&&checkpoint!==s.sourceCheckpoint)fail("STALE_CHART_CHECKPOINT");
  const tip=Number(quantity420(tipBlock.number)),asOf=Number(quantity420(tipBlock.timestamp))*1000;
  if(!Number.isSafeInteger(tip)||!Number.isSafeInteger(asOf)||tip<startBlock||tip-startBlock+1>maxBlocks)fail("CHART_SOURCE_CAPACITY");
  if(startBlock>0){
   // Both contracts must not exist before the configured common scan origin.
   const prior=await blockAt(startBlock-1);
   for(const k of ["catalog","playback"])if(await rpc("eth_getCode",[address(k),{blockHash:prior.hash,requireCanonical:true}])!=="0x")fail("CHART_SCAN_ORIGIN");
  }
  if(indexed)await indexed.checkpoint({height:tip,hash:s.sourceCheckpoint});
  const [releases,closes]=await Promise.all([logs(s,"catalog",publishedTopic,tip,indexed),logs(s,"playback",closedTopic,tip,indexed)]);
  const catalog=[];
  const recordings=new Map(),creators=new Map(),releaseTracks=new Map(),profiles=new Map();
  async function profile(cid){
   if(profiles.has(cid))return profiles.get(cid);
   const w=await view(s,"profiles","profile(uint256)",word420(cid));
   if(w.length!==6||!/^0{24}[0-9a-f]{40}$/.test(w[0]))fail();
   const account="0x"+w[0].slice(24);if(!isAddress420(account))fail();
   const p={id:cid,account,status:num(w[5])===0?"ACTIVE":"INACTIVE",metadataHash:"0x"+w[1]};
   profiles.set(cid,p);return p;
  }
  // Enumerate all published releases, including those now withdrawn. The current
  // finalized catalog/recording/profile state determines eligibility.
  for(const l of releases){
   const rid=id(l.topics[1].slice(2)),w=await view(s,"catalog","release(uint256)",word420(rid));
   if(w.length!==8||ms(w[5])!==ms(l.data.slice(2))||ms(w[5])!==l.at)fail();
   if(num(w[7])!==1)continue;
   const publisher=await profile(id(w[0]));if(publisher.status!=="ACTIVE")continue;
   const count=await view(s,"catalog","trackCount(uint256)",word420(rid));if(count.length!==1||num(count[0])>100)fail();
   for(let i=0;i<num(count[0]);i++){
    const t=await view(s,"catalog","trackAt(uint256,uint256)",word420(rid)+word420(i));if(t.length!==1)fail();
    const recordingId=id(t[0]),rw=await view(s,"recordings","recording(uint256)",word420(recordingId));
    if(rw.length!==17)fail();
    if(num(rw[13])!==1||num(rw[12])===4)continue;
    const creator=await profile(id(rw[16]));if(creator.status!=="ACTIVE")continue;
    const permitted=await view(s,"catalog","isTrackDistributionAuthorized(uint256,uint256)",word420(rid)+word420(recordingId));
    if(permitted.length!==1||![word420(0),word420(1)].includes(permitted[0]))fail();if(permitted[0]!==word420(1))continue;
    // The operator's approved public metadata/visibility source must bind the
    // exact canonical identities, metadata commitments and finalized checkpoint.
    const request={recordingId,creatorId:creator.id,releaseId:rid,recordingMetadataHash:"0x"+rw[4],creatorMetadataHash:creator.metadataHash,releaseMetadataHash:"0x"+w[1],checkpoint:s.sourceCheckpoint};
    const p=await authority.publicRecording(request);
    if(!p||Object.entries(request).some(([k,v])=>p[k]!==v)||!["PUBLIC","PRIVATE","UNLISTED","UNAVAILABLE"].includes(p.visibility)||typeof p.rightsBlocked!=="boolean"||typeof p.creatorPublic!=="boolean")fail("CHART_VISIBILITY_UNVERIFIED");
    if(p.visibility!=="PUBLIC"||p.rightsBlocked||!p.creatorPublic)continue;
    // A degraded or missing source must never appear as an eligible recording.
    // The policy adapter explicitly marks unavailable media; unexpected RPC
    // errors fail the entire reconstruction rather than silently undercount.
    const res=await view(s,"resolver","resolvePublished(uint256,uint256)",word420(rid)+word420(recordingId));
    if(res.length!==10||id(res[0])!==recordingId||num(res[9])!==1||res.slice(3,8).some(x=>/^0+$/.test(x)))continue;
    const item={id:recordingId,creatorId:creator.id,status:"PUBLISHED",visibility:"PUBLIC",publishedAt:l.at,metadataHash:request.recordingMetadataHash};
    if(p.metadata&&"0x"+digest420(p.metadata)===request.recordingMetadataHash)for(const k of ["genre","mood","disclosure","category"])if(text(p.metadata[k]))item[k]=p.metadata[k];
    const previous=recordings.get(recordingId);
    if(!previous||item.publishedAt<previous.publishedAt||item.publishedAt===previous.publishedAt&&compare(rid,previous.releaseId)<0)recordings.set(recordingId,{...item,releaseId:rid});
    creators.set(creator.id,{id:creator.id,status:"ACTIVE",visibility:"PUBLIC"});
    releaseTracks.set(JSON.stringify([rid,recordingId]),{creator,publisher,recordingId});
    const committedText=(value,expected,keys)=>{if(!value||typeof value!=="object"||"0x"+digest420(value)!==expected)return null;for(const k of keys)if(text(value[k],256))return value[k];return null};
    const recordingTitle=committedText(p.metadata,request.recordingMetadataHash,["title","name"]),artistName=committedText(p.creatorMetadata,request.creatorMetadataHash,["displayName","name"]),releaseTitle=committedText(p.releaseMetadata,request.releaseMetadataHash,["title","name"]);
    if(indexed)catalog.push({releaseId:rid,recordingId,creatorId:creator.id,publisherId:publisher.id,position:i,publishedAt:l.at,recordingMetadataHash:request.recordingMetadataHash,releaseMetadataHash:request.releaseMetadataHash,disclosure:item.disclosure??null,...(recordingTitle?{recordingTitle}:{}),...(artistName?{artistName}:{}),...(releaseTitle?{releaseTitle}:{}),source:{transactionHash:l.transactionHash,blockHash:l.blockHash,height:l.height,logIndex:l.index,address:l.address}});
   }
  }
  const events=[],seenSessions=new Set();
  for(const l of closes){
   const sessionId=l.topics[1];if(seenSessions.has(sessionId))fail("CHART_DUPLICATE_SESSION");seenSessions.add(sessionId);
   const qualified=num(l.data.slice(2));if(qualified===0)continue;
   const w=await view(s,"playback","sessions(bytes32)",sessionId.slice(2));
   if(w.length!==10||w[9]!==word420(1)||num(w[7])!==qualified||qualified<Math.min(num(w[6]),30000)||qualified>num(w[6])||l.at<ms(w[5])+qualified||l.at>=ms(w[5])+7200000||num(w[8])!==Math.floor(l.at/86400000)+1)fail("CHART_INVALID_SESSION");
   const attestor="0x"+w[0].slice(24),listener="0x"+w[1],recordingId=id(w[3]),releaseId=id(w[2]),target=releaseTracks.get(JSON.stringify([releaseId,recordingId]));
   if(attestor!==attestorRef||!isHash420(listener)||/^0x0+$/.test(listener)||!target)continue;
   const evidence=delivery(sessionId);
   if(!evidence)continue; // no authenticated complete server delivery, no credit
   if(evidence.sessionId!==sessionId||evidence.listener!==listener||evidence.release!==releaseId||evidence.recording!==recordingId||evidence.durationMs!==num(w[6])||qualified!==evidence.durationMs||!Number.isSafeInteger(evidence.deliveredBytes)||evidence.deliveredBytes<=0||evidence.deliveredBytes!==evidence.totalBytes)fail("CHART_DELIVERY_MISMATCH");
   const historical={block:{blockHash:l.blockHash,requireCanonical:true}};
   const resolution=await view(historical,"resolver","resolvePublished(uint256,uint256)",word420(releaseId)+word420(recordingId));
   if(resolution.length!==10||id(resolution[0])!==recordingId||id(resolution[1])!==evidence.revision||resolution[4]!==evidence.sha256||"0x"+resolution[6]!==evidence.sourceRef||num(resolution[8])!==qualified||![1,2].includes(num(resolution[9]))||keccak256(Buffer.from(resolution.join(""),"hex"))!=="0x"+w[4])fail("CHART_DELIVERY_MISMATCH");
   if(num(resolution[9])!==1)continue;
   const allowed=await view(s,"playback","attestors(address)",word420(attestor));if(allowed.length!==1||![word420(0),word420(1)].includes(allowed[0]))fail();if(allowed[0]!==word420(1))continue;
   // Canonical owner self-play excluded before the external anti-abuse decision.
   if(listener===listenerFor(target.creator.account)||listener===listenerFor(target.publisher.account))continue;
   const historicOwner=async profileId=>{const p=await view(historical,"profiles","profile(uint256)",word420(profileId));if(p.length!==6||!/^0{24}[0-9a-f]{40}$/.test(p[0]))fail();return "0x"+p[0].slice(24)};
   if(listener===listenerFor(await historicOwner(target.creator.id))||listener===listenerFor(await historicOwner(target.publisher.id)))continue;
   const claim={sessionId,recordingId,releaseId,creatorId:target.creator.id,listenerCommitment:listener,transactionHash:l.transactionHash,blockHash:l.blockHash,qualifiedMs:qualified,at:l.at,checkpoint:s.sourceCheckpoint,deliveryCommitment:digest(evidence)};
   const verdict=await authority.qualifySession(claim);
   if(!verdict||verdict.claimCommitment!==digest(claim)||verdict.checkpoint!==s.sourceCheckpoint||!text(verdict.policyRef)||!["ALLOW","DENY"].includes(verdict.decision)||typeof verdict.publicAtEvent!=="boolean"||typeof verdict.authenticatedListener!=="boolean"||typeof verdict.abuseExcluded!=="boolean")fail("CHART_ABUSE_UNVERIFIED");
   if(verdict.decision!=="ALLOW"||!verdict.publicAtEvent||!verdict.authenticatedListener||!verdict.abuseExcluded)continue;
   events.push({id:sessionId,recordingId,signal:"QUALIFIED_PLAY",at:l.at,listenerToken:scoreToken(listener),checkpoint:s.sourceCheckpoint,public:true,fixture:false,policyRef:verdict.policyRef,sourceEventCommitment:digest(claim)});
  }
  // No reorg or checkpoint advance may silently mix source epochs.
  const after=await rpc("eth_getBlockByNumber",["finalized",false]);if(after?.hash!==s.sourceCheckpoint)fail("STALE_CHART_CHECKPOINT");
  const records=[...recordings.values()].sort((a,b)=>compare(a.id,b.id)),artists=[...creators.values()].sort((a,b)=>compare(a.id,b.id));
  events.sort((a,b)=>compare(a.id,b.id));
  if(indexed){await indexed.checkpoint({height:tip,hash:s.sourceCheckpoint});catalog.sort((a,b)=>compare(a.releaseId,b.releaseId)||a.position-b.position);}
  return {policyVersion:"2",checkpoint:s.sourceCheckpoint,asOf,records,artists,events,inputCommitment:digest(["2",s.sourceCheckpoint,asOf,records,artists,events]),...(indexed?{height:tip,catalog}: {})};
 }
 return Object.freeze({load});
}
