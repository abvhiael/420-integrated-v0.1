// Approved authority transport: verify signed minimum-disclosure receipts
// against independently configured Ed25519 public keys, exact method, chain,
// network, service, role, claim and expiry. No private keys enter 420Hz.
import {createPublicKey,verify} from "node:crypto";
import {canonicalJson420,digest420} from "../../generate/src/schema.js";
const reject=()=>{throw Object.assign(Error("AWARD_AUTHORITY_UNVERIFIED"),{status:503,code:"DEPENDENCY_MISMATCH"})};
const roleFor=(method,claim)=>{
 if(method==="authorize")return "governance";
 if(method==="source")return "creative";
 if(method==="support")return "community";
 if(method==="abuse")return "abuse";
 if(method==="eligibility")return claim.mode==="JURY_ONE_MEMBER_ONE_VOTE"?"jury":"identity";
 if(["observePayment","submitPayment"].includes(method))return "pay";
 if(["funding","reserve"].includes(method)&&["TREASURY","GRANTS","PAY"].includes(claim.sourceKind))return claim.sourceKind.toLowerCase();
 reject();
};
export const awardMethods420=Object.freeze(["authorize","source","support","abuse","eligibility","funding","reserve","observePayment","submitPayment"]);
export const awardRoles420=Object.freeze(["governance","creative","community","abuse","jury","identity","treasury","grants","pay"]);
export function createAwardAuthority420(config,transport,publicKeys,{clock=Date.now,nativeReader=null}={}){
 if(!publicKeys||Object.keys(publicKeys).length!==awardRoles420.length||!transport)reject();
 const keys=new Map();
 for(const role of awardRoles420){let key;try{key=createPublicKey(publicKeys[role])}catch{reject()}if(key.asymmetricKeyType!=="ed25519")reject();keys.set(role,key)}
 for(const m of awardMethods420)if(typeof transport[m]!=="function")reject();
 return Object.freeze(Object.fromEntries(awardMethods420.map(method=>[method,async claim=>{
  const role=roleFor(method,claim),request={schemaVersion:1,method,role,chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId,claim:structuredClone(claim)};
  const signed=await transport[method](Object.freeze(request)),p=signed?.payload;
  if(!p||p.schemaVersion!==1||p.method!==method||p.role!==role||p.chainId!==config.chainId||p.networkId!==config.networkId||p.serviceId!==config.serviceId||p.claimCommitment!==digest420(claim)||p.finality!=="FINALIZED"||!/^0x[0-9a-f]{64}$/.test(p.sourceCheckpoint??"")||/^0x0+$/.test(p.sourceCheckpoint)||!Number.isSafeInteger(p.issuedAt)||p.issuedAt<claim.at||p.issuedAt>clock()+1000||!Number.isSafeInteger(p.expiresAt)||p.expiresAt<=clock()||p.expiresAt>claim.at+120000||!p.decision||typeof p.decision!=="object"||Array.isArray(p.decision)||typeof signed.signature!=="string"||! /^[A-Za-z0-9_-]{86}$/.test(signed.signature))reject();
  const signature=Buffer.from(signed.signature,"base64url");if(signature.length!==64||signature.toString("base64url")!==signed.signature||!verify(null,Buffer.from(canonicalJson420(p)),keys.get(role),signature))reject();
  const decision=structuredClone(p.decision);
  if(nativeReader)await nativeReader.verify(method,claim,decision,p.sourceCheckpoint);
  return Object.freeze({...decision,claimCommitment:p.claimCommitment,sourceCheckpoint:p.sourceCheckpoint,expiresAt:p.expiresAt,finality:p.finality,verified:true});
 }]))); 
}
