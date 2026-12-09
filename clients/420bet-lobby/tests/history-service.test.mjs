import test, {after, before} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {PGlite} from '@electric-sql/pglite';
import {createGameHistoryLookup,createGameHistoryHandler} from '../server/history.mjs';

const address = digit => '0x' + digit.repeat(40);
const hash = digit => '0x' + digit.repeat(64);
const word = value => typeof value === 'number' ? value.toString(16).padStart(64, '0') : value.slice(2).padStart(64, '0');
const data = (...values) => '0x' + values.map(word).join('');
const account = address('a'), keeper = address('b'), gameRegistry = address('1');
const wagerRegistry = address('2'), wagerRouter = address('3'), settlementEngine = address('4');
const genesis = hash('1'), base = hash('2'), acceptedBlock = hash('3'), settledBlock = hash('4'), pinned = hash('5');
const acceptTx = hash('6'), settleTx = hash('7'), registrationTx = hash('8');
const diceWager = hash('9'), kenoWager = hash('a'), vault = hash('b');
const game = (game, gameId, gameVersionId) => ({game, gameId, gameVersionId, gameRegistry, wagerRegistry, wagerRouter, settlementEngine});
const dice = game('dice',hash('c'),hash('d')), keno = game('keno',hash('e'),hash('f'));
const release = {schema:'420bet-public-history-v1',status:'PROMOTED',chainId:420,genesisHash:genesis,
 checkpoint:{number:'4',hash:pinned},versions:[dice,keno]};
const scope = {account,requestedChainId:420,gameId:'dice'};
const topics = {
 registered:'0x9084ab27802e5932eb5e8d062721b31f8d59319d5fce3226c738c6b0b0eb1b82',
 accepted:'0x397eb00375af18e641e9237216327df7813483faea4fbab54a1b7a4382857756',
 routed:'0x75785c68f9ad0ab0f0662974c758205643bb83aab7c3e6c6e6355606f3f81a25',
 settled:'0x12015d8c95b08441e11d3032b7882baa8cd6a40d365cbc2e7a4329023083e90c',
 completed:'0xbb48eed1542f05fe8929ee1cbfa91392030596ed8d7de31c22878cfc536237eb',
};
let db;
const lookup = (connection = db, config = release) => createGameHistoryLookup({db:connection,release:config});

async function log(connection, block, blockHash, tx, index, emitter, keys, bytes) {
 await connection.query('insert into idx_logs values (420,$1,$2,$3,0,$4,$5,$6,$7)',
   [block,blockHash,tx,index,emitter,JSON.stringify(keys),bytes]);
}

before(async () => {
 db = new PGlite();
 for (const name of ['001-core-projections.sql','007-durable-recovery.sql','008-finalized-recovery.sql']) {
  await db.exec(readFileSync(new URL('../../../420-indexer/sql/'+name,import.meta.url),'utf8'));
 }
 const blocks = [genesis,base,acceptedBlock,settledBlock,pinned,hash('0')];
 for (const [number,blockHash] of blocks.entries()) {
  const parent = blocks[number-1] ?? hash('0');
  await db.query('insert into idx_blocks values (420,$1,$2,$3,$4)',[number,blockHash,parent,100+number]);
  await db.query('insert into idx_canonical_history values (420,$1,$2,$3)',[number,blockHash,parent]);
 }
 await db.query('insert into idx_checkpoints values (420,5,$1,$2,4,$2)',[blocks[5],pinned]);
 for (const [tx,number,blockHash,from,to] of [
  [registrationTx,1,base,keeper,gameRegistry],
  [acceptTx,2,acceptedBlock,account,wagerRouter],
  [settleTx,3,settledBlock,keeper,settlementEngine],
 ]) {
  await db.query("insert into idx_transactions values (420,$1,$2,$3,0,$4,$5,0,'0x')",[tx,number,blockHash,from,to]);
  await db.query('insert into idx_receipts values (420,$1,$2,$3,0,1,null)',[tx,number,blockHash]);
 }
 for (const [index,binding,wager] of [[0,dice,diceWager],[2,keno,kenoWager]]) {
  const {gameId,gameVersionId} = binding;
  await log(db,1,base,registrationTx,index,gameRegistry,[topics.registered,gameId,gameVersionId,hash('8')],data(hash('9')));
  const identity = [wager,data(account),gameVersionId];
  await log(db,2,acceptedBlock,acceptTx,index,wagerRegistry,[topics.accepted,...identity],data(hash('8'),vault,address('5'),10,20,hash('7'),102,120));
  await log(db,2,acceptedBlock,acceptTx,index+1,wagerRouter,[topics.routed,...identity],data(vault,10,20,10,1));
  await log(db,3,settledBlock,settleTx,index,wagerRegistry,[topics.settled,wager],data(3,20,103));
  await log(db,3,settledBlock,settleTx,index+1,settlementEngine,[topics.completed,wager],data(3,20,10));
 }
});
after(async () => { await db?.close(); });

async function isolated(check) {
 await db.transaction(async tx => {
  await check(tx);
  await tx.rollback();
 });
}

test('shared router and keeper settlement are attributed by immutable game, player and wager ID', async () => {
 let queries = 0;
 const confirmed = await lookup({query(...args){queries++;return db.query(...args);}})(scope);
 assert.equal(queries, 1);
 assert.deepEqual(confirmed.map(row => [row.wagerId,row.event,row.hash]), [
  [diceWager,'settled',settleTx],[diceWager,'accepted',acceptTx],
 ]);
 assert(confirmed.every(row => row.account === account && row.gameVersionId === dice.gameVersionId));
 assert(confirmed.every(row => row.genesisHash === genesis && row.checkpoint.hash === pinned));
 assert.deepEqual((await lookup()({...scope,gameId:'keno'})).map(row=>row.wagerId),[kenoWager,kenoWager]);
 assert.deepEqual(await lookup()({...scope,account:keeper}),[]);
 assert.deepEqual(await lookup()({...scope,gameId:'practice'}),[]);
});

test('rejects wrong genesis, wrong chain and unapproved or ambiguous releases', async () => {
 await assert.rejects(lookup(db,{...release,genesisHash:base})(scope),/checkpoint/);
 await assert.rejects(lookup()({...scope,requestedChainId:1}),/scope/);
 assert.throws(()=>lookup(db,{...release,status:'EXAMPLE'}),/manifest/);
 assert.throws(()=>lookup(db,{...release,versions:[dice,{...keno,gameVersionId:dice.gameVersionId}]}),/immutable/);
 assert.deepEqual(await lookup(db,{...release,versions:[{...dice,gameId:keno.gameId}]})(scope),[]);
 assert.deepEqual(await lookup(db,{...release,versions:[{...dice,wagerRouter:address('9')}]})(scope),[]);
});

test('mixed or replaced finalized checkpoints fail closed while an honest pin below finality succeeds', async () => {
 for (const [column,value] of [['finalized_hash',base],['finalized_number','3'],['block_hash',base]]) {
  await isolated(async tx => {
   await tx.query(`update idx_checkpoints set ${column} = $1 where chain_id = 420`,[value]);
   await assert.rejects(lookup(tx)(scope),/checkpoint/);
  });
 }
 await isolated(async tx => {
  // A fresh reader must decline the old published hash even if all upstream current tables agree.
  await tx.query('update idx_blocks set block_hash=$1 where block_number=4',[hash('6')]);
  await tx.query('update idx_canonical_history set block_hash=$1 where block_number=4',[hash('6')]);
  await tx.query('update idx_checkpoints set finalized_hash=$1',[hash('6')]);
  await assert.rejects(lookup(tx)(scope),/checkpoint/);
 });
 const prior = await lookup(db,{...release,checkpoint:{number:'2',hash:acceptedBlock}})(scope);
 assert.deepEqual(prior.map(row=>row.event),['accepted']);
});

test('reorg above the published pin cannot move the returned history', async () => {
 const before = await lookup()(scope);
 await isolated(async tx => {
  const replacement = hash('b');
  await tx.query('update idx_blocks set block_hash=$1 where block_number=5',[replacement]);
  await tx.query('update idx_canonical_history set block_hash=$1 where block_number=5',[replacement]);
  await tx.query('update idx_checkpoints set block_hash=$1',[replacement]);
  assert.deepEqual(await lookup(tx)(scope),before);
 });
});

test('success, canonical receipt position and approved terminal emitter are required', async () => {
 await isolated(async tx => {
  await tx.query('update idx_receipts set status=0 where tx_hash=$1',[acceptTx]);
  assert.deepEqual(await lookup(tx)(scope),[]);
 });
 await isolated(async tx => {
  await tx.query('update idx_receipts set block_hash=$1 where tx_hash=$2',[base,settleTx]);
  assert.deepEqual((await lookup(tx)(scope)).map(row=>row.event),['accepted']);
 });
 await isolated(async tx => {
  await tx.query('update idx_logs set address=$1 where address=$2',[address('6'),settlementEngine]);
  assert.deepEqual((await lookup(tx)(scope)).map(row=>row.event),['accepted']);
 });
 await isolated(async tx => {
  await tx.query('update idx_logs set data=$1 where address=$2 and tx_hash=$3',[data(3,99,10),settlementEngine,settleTx]);
  assert.deepEqual((await lookup(tx)(scope)).map(row=>row.event),['accepted']);
 });
});

test('HTTP handler accepts one public scope and does not expose private fields', async () => {
 const handler = createGameHistoryHandler(lookup());
 async function request(method, suffix = '') {
  const res = {writeHead(status,headers){this.status=status;this.headers=headers;},end(text){this.body=JSON.parse(text);}};
  await handler({method,url:'/api/420bet/player-history?account='+account+'&chainId=420&gameId=dice'+suffix},res);
  return res;
 }
 assert.equal((await request('POST')).status,405);
 assert.equal((await request('GET','&gameId=keno')).status,400);
 assert.equal((await request('GET','&session=private')).status,400);
 const result = await request('GET');
 assert.equal(result.status,200);
 assert.equal(result.headers['Cache-Control'],'no-store');
 assert.equal(result.body[0].gameId,'dice');
 assert.equal('data' in result.body[0],false);
 assert.equal('from' in result.body[0],false);
});
