import test from 'node:test';
import assert from 'node:assert/strict';
import type { Hex, IndexerLog } from '../src/chain-source.js';
import { ProtocolDecoderRegistry420, GENESIS_PROTOCOLS_420 } from '../src/protocol-decoder.js';
import { ProtocolProjection420 } from '../src/protocol-projections.js';
import type { SqlExecutor420, TransactionalSql420 } from '../src/core-projections.js';
import { id } from 'ethers';

const h=(n:number):Hex=>`0x${n.toString(16).padStart(64,'0')}`;
const marker=Buffer.from('R15 private payload canary').toString('hex');
test('private Messenger payload is not a public protocol projection',async()=>{
  assert.ok(!GENESIS_PROTOCOLS_420.some(p=>String(p)==='420Messenger'));
  const writes:unknown[]=[];
  const db:TransactionalSql420={
    async query(sql:string,params?:readonly unknown[]){writes.push([sql,params]);return undefined;},
    async transaction<T>(work:(tx:SqlExecutor420)=>Promise<T>){return work(this);}
  };
  const publicTopic=h(1);
  const registry=new ProtocolDecoderRegistry420([{protocol:'420Registry',eventName:'Registered',topic0:publicTopic,fields:[{name:'objectId',kind:'bytes32',indexed:true}]}]);
  const projection=new ProtocolProjection420(db,registry);
  const base:IndexerLog={address:h(10),blockHash:h(20),blockNumber:1n,transactionHash:h(30),transactionIndex:0,logIndex:0,topics:[],data:'0x'};
  const privateLog:IndexerLog={...base,topics:[id('PrivateMessage(bytes)') as Hex],data:('0x'+marker) as Hex};
  assert.equal(registry.decode(privateLog),null);
  assert.equal(await projection.applyLogs(420n,[privateLog,{...base,logIndex:1,topics:[publicTopic,h(2)]}]),1);
  assert.equal(writes.length,1);
  assert.ok(!JSON.stringify(writes).includes(marker));
  assert.ok(JSON.stringify(writes).includes('420Registry'));
});
