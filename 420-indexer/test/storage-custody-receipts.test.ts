import test from 'node:test';
import assert from 'node:assert/strict';
import { AbiCoder, keccak256 } from 'ethers';
import { reconcileStorageReceipt420, storageCustodyABI420 } from '../src/storage-custody-receipts.js';
import type { Hex,IndexerLog } from '../src/chain-source.js';
const h=(n:number)=>('0x'+n.toString(16).padStart(64,'0')) as Hex;
const a=(n:number)=>('0x'+n.toString(16).padStart(40,'0')) as Hex;
const pins={settlement:a(1),accounting:a(2),escrow:a(3),vaultId:h(4)};
const id=h(5),recipient=a(6),amount=100n,zero=a(0);
const coder=AbiCoder.defaultAbiCoder();
const key=keccak256(coder.encode(['string','bytes32','uint32'],['420/STORAGE/SETTLEMENT_OBLIGATION/V1',id,0]));
const op=keccak256(coder.encode(['string','bytes32','uint32','bytes32'],['420/STORAGE/SETTLEMENT_OPERATION/V1',id,0,keccak256(new TextEncoder().encode('CLAIM'))]));
function log(address:Hex,name:string,args:unknown[],logIndex:number):IndexerLog{
 const e=storageCustodyABI420.encodeEventLog(storageCustodyABI420.getEvent(name)!,args);
 return {address,logIndex,blockNumber:1n,blockHash:h(10),transactionHash:h(11),transactionIndex:0,topics:e.topics as Hex[],data:e.data as Hex};
}
test('storage funding requires exact native deposit and protected obligation',()=>{
 const logs=[log(pins.accounting,'DepositRecorded',[pins.vaultId,zero,amount,amount],0),log(pins.escrow,'NativeDeposited',[pins.settlement,amount],1),log(pins.accounting,'ObligationCreated',[key,pins.vaultId,recipient,zero,amount],2),log(pins.escrow,'PayerSafetyControllerBound',[key,pins.settlement],3),log(pins.settlement,'StorageWindowReserved',[id,0,key,amount],4)];
 reconcileStorageReceipt420(logs,pins);
 for(let i=0;i<4;i++)assert.throws(()=>reconcileStorageReceipt420(logs.filter((_,j)=>i!==j),pins),/storage custody/);
});
test('storage payment requires exact release, claim and native withdrawal',()=>{
 const logs=[log(pins.accounting,'ObligationReleased',[key],0),log(pins.accounting,'ObligationClaimed',[key,amount],1),log(pins.escrow,'Withdrawal',[op,zero,recipient,amount],2),log(pins.settlement,'StorageWindowPaid',[id,0,h(9),amount],3)];
 reconcileStorageReceipt420(logs,pins);
 for(let i=0;i<3;i++)assert.throws(()=>reconcileStorageReceipt420(logs.filter((_,j)=>i!==j),pins),/storage custody/);
 assert.throws(()=>reconcileStorageReceipt420([...logs.slice(0,2),{...logs[2]!,address:a(99)},logs[3]!],pins),/storage custody/);
});
test('storage refund requires cancellation and exact replacement claim',()=>{
 const refund=keccak256(coder.encode(['string','bytes32','uint32'],['420/STORAGE/REFUND/V1',id,0]));
 const logs=[log(pins.accounting,'ObligationCancelled',[key],0),log(pins.accounting,'ObligationCreated',[refund,pins.vaultId,recipient,zero,amount],1),log(pins.escrow,'PayerSafetyControllerBound',[refund,pins.settlement],2),log(pins.accounting,'ObligationReleased',[refund],3),log(pins.accounting,'ObligationClaimed',[refund,amount],4),log(pins.escrow,'Withdrawal',[op,zero,recipient,amount],5),log(pins.settlement,'StorageWindowRefunded',[id,0,amount],6)];
 reconcileStorageReceipt420(logs,pins);
 for(let i=0;i<6;i++)assert.throws(()=>reconcileStorageReceipt420(logs.filter((_,j)=>i!==j),pins),/storage custody/);
});
