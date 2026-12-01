import { AbiCoder, Interface, keccak256 } from 'ethers';
import type { Hex, IndexerLog } from './chain-source.js';

export const storageCustodyABI420=new Interface([
 'event StorageWindowReserved(bytes32 indexed settlementId,uint32 indexed windowIndex,bytes32 indexed obligationId,uint256 amount420)',
 'event StorageWindowPaid(bytes32 indexed settlementId,uint32 indexed windowIndex,bytes32 indexed proofId,uint256 amount420)',
 'event StorageWindowRefunded(bytes32 indexed settlementId,uint32 indexed windowIndex,uint256 amount420)',
 'event DepositRecorded(bytes32 indexed vaultId,address indexed asset,uint256 amount,uint256 balance)',
 'event ObligationCreated(bytes32 indexed obligationId,bytes32 indexed vaultId,address indexed beneficiary,address asset,uint256 amount)',
 'event ObligationReleased(bytes32 indexed obligationId)',
 'event ObligationCancelled(bytes32 indexed obligationId)',
 'event ObligationClaimed(bytes32 indexed obligationId,uint256 amount)',
 'event NativeDeposited(address indexed from,uint256 amount)',
 'event Withdrawal(bytes32 indexed operationId,address indexed asset,address indexed recipient,uint256 amount)',
 'event PayerSafetyControllerBound(bytes32 indexed obligationId,address indexed controller)'
]);
const zero='0x'+'00'.repeat(20);
const coder=AbiCoder.defaultAbiCoder();
const eq=(a:unknown,b:unknown)=>typeof a==='string'&&typeof b==='string'&&a.toLowerCase()===b.toLowerCase();
const hash=(domain:string,id:string,i:bigint)=>keccak256(coder.encode(['string','bytes32','uint32'],[domain,id,i]));
const op=(id:string,i:bigint,action:string)=>keccak256(coder.encode(['string','bytes32','uint32','bytes32'],['420/STORAGE/SETTLEMENT_OPERATION/V1',id,i,keccak256(new TextEncoder().encode(action))]));
function need(ok:unknown,message:string):asserts ok{if(!ok)throw Error('Resource: storage custody '+message);}
export function reconcileStorageReceipt420(logs:readonly IndexerLog[],pins:{settlement:Hex;accounting:Hex;escrow:Hex;vaultId:Hex}){
 const records=logs.flatMap(log=>{
  if(![pins.settlement,pins.accounting,pins.escrow].some(a=>eq(a,log.address)))return [];
  const event=storageCustodyABI420.getEvent(log.topics[0]??'0x');
  if(!event)return [];
  const args=storageCustodyABI420.decodeEventLog(event,log.data,log.topics);
  const canonical=storageCustodyABI420.encodeEventLog(event,args);
  need(!log.removed&&eq(canonical.data,log.data)&&canonical.topics.length===log.topics.length&&canonical.topics.every((x,i)=>eq(x,log.topics[i])),'malformed event');
  return [{log,name:event.name,args}];
 });
 const used=new Set<number>();
 type Record420=typeof records[number];
 function match(address:Hex,name:string,before:number,predicate:(r:Record420)=>boolean){
  const candidates=records.filter(r=>eq(r.log.address,address)&&r.name===name&&r.log.logIndex<before&&!used.has(r.log.logIndex)&&predicate(r));
  need(candidates.length===1,'missing or ambiguous '+name);
  used.add(candidates[0]!.log.logIndex);return candidates[0]!;
 }
 let funded=0n;
 for(const r of records.filter(r=>eq(r.log.address,pins.settlement))){
  const a=r.args,i=a.windowIndex as bigint,id=a.settlementId as string;
  if(!['StorageWindowReserved','StorageWindowPaid','StorageWindowRefunded'].includes(r.name))continue;
  const amount=a.amount420 as bigint;need(amount>0n,'zero window amount');
  const original=hash('420/STORAGE/SETTLEMENT_OBLIGATION/V1',id,i);
  const refund=r.name==='StorageWindowRefunded',key=refund?hash('420/STORAGE/REFUND/V1',id,i):original;
  if(r.name==='StorageWindowReserved'||refund){
   if(!refund){need(eq(a.obligationId,key),'wrong reservation identity');funded+=amount;}
   const created=match(pins.accounting,'ObligationCreated',r.log.logIndex,x=>eq(x.args.obligationId,key)&&eq(x.args.vaultId,pins.vaultId)&&eq(x.args.asset,zero)&&x.args.amount===amount);
   match(pins.escrow,'PayerSafetyControllerBound',r.log.logIndex,x=>eq(x.args.obligationId,key)&&eq(x.args.controller,pins.settlement));
   if(refund)match(pins.accounting,'ObligationCancelled',created.log.logIndex,x=>eq(x.args.obligationId,original));
  }
  if(r.name!=='StorageWindowReserved'){
   const claim=match(pins.accounting,'ObligationClaimed',r.log.logIndex,x=>eq(x.args.obligationId,key)&&x.args.amount===amount);
   match(pins.accounting,'ObligationReleased',claim.log.logIndex,x=>eq(x.args.obligationId,key));
   match(pins.escrow,'Withdrawal',r.log.logIndex,x=>eq(x.args.operationId,op(id,i,'CLAIM'))&&eq(x.args.asset,zero)&&x.args.amount===amount);
  }
 }
 if(funded>0n){
  const deposits=records.filter(r=>eq(r.log.address,pins.escrow)&&r.name==='NativeDeposited'&&eq(r.args.from,pins.settlement));
  const accounted=records.filter(r=>eq(r.log.address,pins.accounting)&&r.name==='DepositRecorded'&&eq(r.args.vaultId,pins.vaultId)&&eq(r.args.asset,zero));
  need(deposits.reduce((n,r)=>n+BigInt(r.args.amount),0n)===funded&&accounted.reduce((n,r)=>n+BigInt(r.args.amount),0n)===funded,'funding conservation');
 }
}
