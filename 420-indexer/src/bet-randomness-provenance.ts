import { AbiCoder, id, keccak256, Interface } from 'ethers';
import type { ChainSource420, Hex } from './chain-source.js';
import type { DecodedProtocolEvent420 } from './protocol-decoder.js';
import { ProtocolDecoderRegistry420 } from './protocol-decoder.js';
import { bindBetRandomnessProvenance420, bindRandomnessDescriptors420, randomnessDescriptors420, RANDOMNESS_REGISTRY_ADDRESS_420, type RandomnessReleaseDescriptor420 } from './randomness-descriptors.js';
import { ProtocolProjection420 } from './protocol-projections.js';
import type { TransactionalSql420 } from './core-projections.js';

const eq = (a: unknown,b: unknown) => typeof a === 'string' && typeof b === 'string' && a.toLowerCase() === b.toLowerCase();
const requireMatch = (ok: unknown, message: string) => { if (!ok) throw Error('Bet randomness provenance: '+message); };
const DOMAIN = id('420.RANDOM.DOMAIN.BET.V1');
export interface WagerRandomnessProvenance420 { wagerId: string; requestId: string; purpose: string; profileId: string; routeId?: string; randomness?: string; proofHash?: string; root?: string; }
export function reconcileBetRandomness420(events: readonly DecodedProtocolEvent420[], bet: Hex, canonical: Hex): WagerRandomnessProvenance420[] {
  const byWager = new Map<string,WagerRandomnessProvenance420>();
  const byRequest = new Map<string,string>();
  const profiles = new Map<string,string>();
  const requests = new Map<string,DecodedProtocolEvent420>();
  const results = new Map<string,DecodedProtocolEvent420>();
  const registryResults = new Map<string,DecodedProtocolEvent420>();
  const ordered = [...events].sort((a,b)=>a.blockNumber<b.blockNumber?-1:a.blockNumber>b.blockNumber?1:a.transactionIndex-b.transactionIndex||a.logIndex-b.logIndex);
  let bound = false;
  for (const e of ordered) {
    const f=e.fields;
    const key=String(f.requestId);
    if(e.protocol==='420Randomness'&&eq(e.contractAddress,canonical)){
      if(e.eventName==='RandomnessRequestCreated'){requireMatch(!requests.has(key),'duplicate canonical request');requests.set(key,e);}
      if(e.eventName==='RandomnessResolved'){requireMatch(!results.has(key),'duplicate canonical result');results.set(key,e);}
    }
    if(e.protocol==='420Randomness'&&eq(e.contractAddress,RANDOMNESS_REGISTRY_ADDRESS_420)&&e.eventName==='RandomnessFulfilled'){
      requireMatch(!registryResults.has(key),'duplicate registry result');registryResults.set(key,e);
    }
    if(e.protocol!=='420BetRandomness'||!eq(e.contractAddress,bet))continue;
    if(e.eventName==='CanonicalAuthorityBound'){
      requireMatch(!bound&&eq(f.router,canonical)&&eq(f.registry,RANDOMNESS_REGISTRY_ADDRESS_420),'authority mismatch');bound=true;
    } else if(e.eventName==='CanonicalProfileBound'){
      const p=String(f.bettingProfile);requireMatch(bound&&!profiles.has(p),'profile conflict');profiles.set(p,String(f.randomnessProfile));
    } else if(e.eventName==='CanonicalWagerRequestBound'){
      const wager=String(f.wagerId),q=requests.get(key);
      requireMatch(bound&&q&&eq(q.fields.requester,bet)&&eq(q.fields.domain,DOMAIN)&&eq(q.fields.purpose,f.purpose)&&eq(q.transactionHash,e.transactionHash)&&!byRequest.has(key)&&!byWager.has(wager),'request substitution');
      byRequest.set(key,wager);byWager.set(wager,{wagerId:wager,requestId:key,purpose:String(f.purpose),profileId:String(q!.fields.profileId)});
    } else if(e.eventName==='RandomnessRequested'){
      const row=byWager.get(String(f.wagerId));requireMatch(row&&eq(profiles.get(String(f.profileId)),row.profileId),'profile mismatch');
    } else if(e.eventName==='RandomnessFulfilled'){
      const row=byWager.get(String(f.wagerId)),q=row&&requests.get(row.requestId),r=row&&results.get(row.requestId),rr=row&&registryResults.get(row.requestId);
      requireMatch(row&&q&&r&&rr&&!row.root&&String(f.source)==='1'&&eq(profiles.get(String(f.profileId)),row.profileId)&&eq(q.fields.primaryRoute,r.fields.routeId)&&eq(rr.fields.routeId,r.fields.routeId)&&eq(rr.fields.randomness,r.fields.randomness)&&eq(rr.fields.proofHash,r.fields.proofHash)&&eq(f.proofHash,r.fields.proofHash)&&eq(f.entropyHash,keccak256(AbiCoder.defaultAbiCoder().encode(['bytes32'],[r.fields.randomness]))),'unverified or conflicting result');
      Object.assign(row!,{routeId:String(r!.fields.routeId),randomness:String(r!.fields.randomness),proofHash:String(r!.fields.proofHash),root:String(f.root)});
    }
  }
  return [...byWager.values()];
}
const ABI=new Interface(['function resolveActive(bytes32) view returns(address,uint32)','function randomnessRouter() view returns(address)','function randomnessRegistry() view returns(address)','function canonicalRouter() view returns(address)','function canonicalRegistry() view returns(address)']);
export async function createBetRandomnessProjection420(source: ChainSource420,db:TransactionalSql420,manifest:RandomnessReleaseDescriptor420,bet:Hex,expected:{bet:Hex;router:Hex;registry:Hex;protocolRegistry:Hex}) {
  const height=await source.blockNumber();
  const protocolRegistry='0x0000000000000000000000000000000000000434' as Hex;
  const call=async(a:Hex,n:string,args:unknown[]=[])=>ABI.decodeFunctionResult(n,await source.call({to:a,data:ABI.encodeFunctionData(n,args) as Hex},height));
  const [router,version]=await call(protocolRegistry,'resolveActive',[id('420/service/randomness/v1')]);
  const canonical=String(router).toLowerCase() as Hex;
  requireMatch(version===1n,'service version');
  for(const [a,h] of [[bet,expected.bet],[canonical,expected.router],[RANDOMNESS_REGISTRY_ADDRESS_420,expected.registry],[protocolRegistry,expected.protocolRegistry]] as const){
    const code=await source.getCode(a,height);requireMatch(code!=='0x'&&eq(keccak256(code),h),'runtime identity '+a);
  }
  requireMatch(eq((await call(RANDOMNESS_REGISTRY_ADDRESS_420,'randomnessRouter'))[0],canonical)&&eq((await call(canonical,'randomnessRegistry'))[0],RANDOMNESS_REGISTRY_ADDRESS_420)&&eq((await call(bet,'canonicalRouter'))[0],canonical)&&eq((await call(bet,'canonicalRegistry'))[0],RANDOMNESS_REGISTRY_ADDRESS_420),'reciprocal binding');
  return new ProtocolProjection420(db,new ProtocolDecoderRegistry420([...bindRandomnessDescriptors420(randomnessDescriptors420(manifest),canonical),...bindBetRandomnessProvenance420(bet,canonical)]),{bet,canonical});
}
