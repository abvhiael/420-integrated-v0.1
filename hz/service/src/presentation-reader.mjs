// Read-only website presentation. Canonical Creative reads are restricted to
// currently eligible public catalogue tracks; royalties require the authenticated
// creator controller. No private metadata, wallet addresses or media locators.
import {word420 as W,words420,calldata420,hash420 as K,isAddress420} from "./creative-publication-reader.mjs";
const fail=(status=503,code="DEPENDENCY_UNAVAILABLE")=>{throw Object.assign(Error(code),{status,code})};
const id=x=>typeof x==="string"&&/^[1-9][0-9]{0,77}$/.test(x)&&BigInt(x)<2n**256n;
const decimal=x=>BigInt("0x"+x).toString();
const num=x=>{const n=Number(BigInt("0x"+x));if(!Number.isSafeInteger(n)||n<0)fail();return n};
const asset=(type,value)=>K(Buffer.from(W(type)+W(value),"hex")).slice(2);
const exact=(p,keys)=>{if(!p||Object.keys(p).some(k=>!keys.includes(k)))fail(400,"INVALID_ARGUMENT")};
export function createPresentationReader420({modules,rpc,snapshot}){
 async function view(s,key,signature,args="",count=null){
  const to=modules[key]?.address;if(!isAddress420(to))fail();
  const w=words420(await rpc("eth_call",[{to,data:calldata420(signature,args)},s.block]));
  if(count!==null&&w.length!==count)fail();return w;
 }
 async function split(s,type,value){
  const key=asset(type,value),[v,final,h]=await Promise.all([view(s,"rights","rightsVersion(bytes32)",key,1),view(s,"rights","isFinalized(bytes32)",key,1),view(s,"rights","currentHolders(bytes32)",key)]);
  if(![W(0),W(1)].includes(final[0])||h.length<2||h[0]!==W(32)||num(h[1])>64||h.length!==2+num(h[1]))fail();
  const holders=await Promise.all(h.slice(2).map(async w=>({creatorId:decimal(w),bps:num((await view(s,"rights","currentShare(bytes32,uint256)",key+w,1))[0])})));
  if(holders.some(x=>x.bps>10000)||new Set(holders.map(x=>x.creatorId)).size!==holders.length||final[0]===W(1)&&holders.reduce((a,b)=>a+b.bps,0)!==10000)fail();
  return {assetType:type===1?"WORK":"RECORDING",assetId:value,version:num(v[0]),finalized:final[0]===W(1),holders};
 }
 async function current(checkpoint){const s=await snapshot();if(s.sourceCheckpoint!==checkpoint)fail(409,"STALE_STATE");return s}
 async function finish(s){if((await snapshot()).sourceCheckpoint!==s.sourceCheckpoint)fail(409,"STALE_STATE")}
 return Object.freeze({
  async detail(track,checkpoint){
   const s=await current(checkpoint),rw=await view(s,"recordings","recording(uint256)",W(track.recordingId),17);
   if(rw[13]!==W(1)||decimal(rw[16])!==track.creatorId||"0x"+rw[4]!==track.recordingMetadataHash)fail(409,"STALE_STATE");
   const workId=decimal(rw[0]),w=await view(s,"works","work(uint256)",W(workId),13),p=await view(s,"profiles","profile(uint256)",W(track.creatorId),6);
   if(p[5]!==W(0)||w[10]!==W(1))fail(409,"STALE_STATE");
   const [workRights,recordingRights]=await Promise.all([split(s,1,workId),split(s,2,track.recordingId)]);
   await finish(s);
   return {track,work:{id:workId,version:num(w[2]),metadataHash:"0x"+w[4],creatorId:decimal(w[12])},artist:{id:track.creatorId,metadataHash:"0x"+p[1],identityType:num(p[4])},recording:{id:track.recordingId,recordingClass:num(rw[10]),rightsStatus:num(rw[12]),royaltyScheduleVersion:num(rw[14]),provenanceHash:"0x"+rw[5]},rights:[workRights,recordingRights]};
  },
  async offer(track,offerId,checkpoint){
   if(!id(offerId))fail(400,"INVALID_ARGUMENT");
   const s=await current(checkpoint),w=await view(s,"licenses","offer(uint256)",W(offerId),10);
   if(decimal(w[0])!==track.recordingId||w[9]!==W(1))fail(404,"NOT_FOUND");
   const block=await rpc("eth_getBlockByHash",[s.sourceCheckpoint,false]);if(block?.hash!==s.sourceCheckpoint)fail();
   const [active,share]=await Promise.all([view(s,"profiles","isActive(uint256)",w[1],1),view(s,"rights","currentShare(bytes32,uint256)",asset(2,track.recordingId)+w[1],1)]);
   const ts=Number(BigInt(block.timestamp));if(!Number.isSafeInteger(ts))fail();
   await finish(s);
   return {offerId,recordingId:track.recordingId,licensorId:decimal(w[1]),permissionMask:decimal(w[2]),priceAtomic:decimal(w[3]),effectiveFrom:num(w[4]),expiresAt:num(w[5]),maxIssuances:num(w[6]),issuedCount:num(w[7]),termsHash:"0x"+w[8],available:active[0]===W(1)&&num(share[0])>0&&ts>=num(w[4])&&(num(w[5])===0||ts<num(w[5]))&&(num(w[6])===0||num(w[7])<num(w[6]))};
  },
  async royalties(actor,creatorId,p){
   exact(p,["assetType","assetId"]);if(!id(creatorId)||!id(p.assetId)||!["WORK","RECORDING"].includes(p.assetType)||!isAddress420(actor))fail(400,"INVALID_ARGUMENT");
   const s=await snapshot(),allowed=await view(s,"profiles","isAuthorized(uint256,address)",W(creatorId)+actor.slice(2).padStart(64,"0"),1);
   if(allowed[0]!==W(1))fail(403,"FORBIDDEN");
   const type=p.assetType==="WORK"?1:2,key=asset(type,p.assetId);
   // A valid asset is required; historical holders can retain accrued royalties
   // after a transfer, so current share alone must not deny their balance.
   await view(s,type===1?"works":"recordings",type===1?"work(uint256)":"recording(uint256)",W(p.assetId),type===1?13:17);
   const [pending,share,version]=await Promise.all([view(s,"vault","pending(bytes32,uint256)",key+W(creatorId),1),view(s,"rights","currentShare(bytes32,uint256)",key+W(creatorId),1),view(s,"rights","rightsVersion(bytes32)",key,1)]);
   await finish(s);return {sourceCheckpoint:s.sourceCheckpoint,data:{creatorId,assetType:p.assetType,assetId:p.assetId,claimableAtomic:decimal(pending[0]),shareBps:num(share[0]),rightsVersion:num(version[0]),asset:"420_NATIVE"}};
  }
 });
}
export function createWebPresentation420(runtime,reader){
 return async({operation,resourceRef,payload,actor})=>{
  if(operation==="royalties")return reader.royalties(actor?.actorRef,resourceRef,payload);
  const current=await runtime.readPublicPresentation(),cp=current.checkpoint.hash;
  if(operation==="catalog"){
   exact(payload,["query","creatorId","releaseId","disclosure","page","checkpoint","commitment"]);
   if(resourceRef!=="catalog"||payload.checkpoint!==undefined&&payload.checkpoint!==cp||payload.commitment!==undefined&&payload.commitment!==current.commitment||(payload.page??1)>1&&(!payload.checkpoint||!payload.commitment))fail(409,"STALE_STATE");
   const page=payload.page??1,q=payload.query??"",creator=payload.creatorId??"",release=payload.releaseId??"",disclosure=payload.disclosure??"";
   if(!Number.isSafeInteger(page)||page<1||page>10000||typeof q!=="string"||q.length>128||creator&&!id(creator)||release&&!id(release)||!["","HUMAN","AI_ASSISTED","AI_GENERATED","AI_DERIVATIVE"].includes(disclosure))fail(400,"INVALID_ARGUMENT");
   const rows=current.catalog.filter(t=>(!creator||t.creatorId===creator)&&(!release||t.releaseId===release)&&(!disclosure||t.disclosure===disclosure)&&(!q||[t.releaseId,t.recordingId,t.creatorId,t.publisherId,t.disclosure,t.recordingTitle,t.artistName,t.releaseTitle].some(v=>String(v??"").toLowerCase().includes(q.toLowerCase()))));
   const size=20;return {sourceCheckpoint:cp,data:{commitment:current.commitment,items:rows.slice((page-1)*size,page*size),page,pageSize:size,total:rows.length,hasNext:page*size<rows.length}};
  }
  exact(payload,operation==="offer"?["releaseId","offerId","checkpoint"]:["releaseId","checkpoint"]);
  if(!id(resourceRef)||!id(payload.releaseId)||payload.checkpoint!==cp)fail(409,"STALE_STATE");
  const track=current.catalog.find(t=>t.recordingId===resourceRef&&t.releaseId===payload.releaseId);if(!track)fail(404,"NOT_FOUND");
  const data=operation==="detail"?await reader.detail(track,cp):operation==="offer"?await reader.offer(track,payload.offerId,cp):fail(404,"NOT_FOUND");
  const fresh=await runtime.readPublicPresentation();if(fresh.checkpoint.hash!==cp||fresh.commitment!==current.commitment)fail(409,"STALE_STATE");
  return {sourceCheckpoint:cp,data};
 };
}
