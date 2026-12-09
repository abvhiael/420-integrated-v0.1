import test from 'node:test';
import assert from 'node:assert/strict';
import { id, AbiCoder, keccak256 } from 'ethers';
import type { Hex } from '../src/chain-source.js';
import type { DecodedProtocolEvent420 } from '../src/protocol-decoder.js';
import { reconcileBetRandomness420 } from '../src/bet-randomness-provenance.js';
import { RANDOMNESS_REGISTRY_ADDRESS_420 as registry } from '../src/randomness-descriptors.js';
const bet='0x3333333333333333333333333333333333333333' as Hex;
const canonical='0x1111111111111111111111111111111111111111' as Hex;
const w=(n:string)=>('0x'+n.padStart(64,'0')) as Hex;
const request=w('01'),wager=w('02'),purpose=w('03'),profile=w('04'),betProfile=w('05'),route=w('06'),randomness=w('07'),proof=w('08');
const tx=w('10');
function fixture():DecodedProtocolEvent420[]{
 const rows:DecodedProtocolEvent420[]=[];
 function add(contractAddress:Hex,eventName:string,fields:DecodedProtocolEvent420['fields'],transactionHash=tx){
 rows.push({protocol:contractAddress===bet?'420BetRandomness':'420Randomness',contractAddress,eventName,fields,transactionHash,blockHash:w('20'),blockNumber:1n,transactionIndex:0,logIndex:rows.length});
 }
 add(bet,'CanonicalAuthorityBound',{router:canonical,registry});
 add(bet,'CanonicalProfileBound',{bettingProfile:betProfile,randomnessProfile:profile});
 add(registry,'RandomnessRequested',{requestId:request});
 add(canonical,'RandomnessRequestCreated',{requestId:request,requester:bet,domain:id('420.RANDOM.DOMAIN.BET.V1'),purpose,profileId:profile,primaryRoute:route,fallbackRoute:w('00'),fallbackPolicy:0n,securityTier:2n});
 add(canonical,'PersistentRandomnessRequested',{requestId:request});
 add(bet,'CanonicalWagerRequestBound',{requestId:request,wagerId:wager,purpose});
 add(bet,'RandomnessRequested',{wagerId:wager,profileId:betProfile});
 add(registry,'RandomnessFulfilled',{requestId:request,routeId:route,randomness,proofHash:proof},w('11'));
 add(canonical,'RandomnessResolved',{requestId:request,routeId:route,randomness,proofHash:proof},w('11'));
 add(bet,'RandomnessFulfilled',{wagerId:wager,profileId:betProfile,source:1n,root:w('09'),proofHash:proof,entropyHash:keccak256(AbiCoder.defaultAbiCoder().encode(['bytes32'],[randomness]))},w('12'));
 return rows;
}
test('canonical request and verified result survive deterministic replay',()=>{
 const rows=fixture();
 assert.equal(reconcileBetRandomness420(rows,bet,canonical)[0].proofHash,proof);
 assert.deepEqual(reconcileBetRandomness420([...rows].reverse(),bet,canonical),reconcileBetRandomness420(rows,bet,canonical));
 assert.equal(reconcileBetRandomness420(rows.slice(0,7),bet,canonical)[0].root,undefined);
});
for(const [label,index,field,value] of [
 ['foreign requester',3,'requester',canonical],['foreign domain',3,'domain',w('ff')],['wrong purpose',5,'purpose',w('ff')],['weak security',3,'securityTier',1n],['fallback route',3,'fallbackRoute',route],['fallback policy',3,'fallbackPolicy',1n],['wrong profile',6,'profileId',w('ff')],['wrong route',8,'routeId',w('ff')],['forged proof',9,'proofHash',w('ff')],['forged entropy',9,'entropyHash',w('ff')],['fallback fulfillment',9,'source',2n]
] as const)test('reject '+label,()=>{const rows=fixture();rows[index].fields={...rows[index].fields,[field]:value};assert.throws(()=>reconcileBetRandomness420(rows,bet,canonical),/provenance/);});
for(const index of [0,1,2,3,4,5,6,7,8])test('reject missing event '+index,()=>{const rows=fixture();rows.splice(index,1);assert.throws(()=>reconcileBetRandomness420(rows,bet,canonical),/provenance/);});
test('reject replay and cross-transaction substitution',()=>{const rows=fixture();assert.throws(()=>reconcileBetRandomness420([...rows,{...rows[9],logIndex:10}],bet,canonical),/provenance/);rows[5].transactionHash=w('ff');assert.throws(()=>reconcileBetRandomness420(rows,bet,canonical),/provenance/);});
