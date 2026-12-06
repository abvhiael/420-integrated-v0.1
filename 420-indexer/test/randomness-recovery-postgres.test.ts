import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { Interface, id, keccak256 } from 'ethers';
import { createBetRandomnessIndexer420, type BetRandomnessIndexerPins420 } from '../src/bet-randomness-provenance.js';
import type { ChainSource420, Hex, IndexerBlock, IndexerLog, LogFilter420 } from '../src/chain-source.js';
import { reduceProtocolLifecycle420 } from '../src/lifecycle-reducer.js';
import { PostgresSql420 } from '../src/postgres.js';
import { ProtocolDecoderRegistry420 } from '../src/protocol-decoder.js';
import { bindRandomnessDescriptors420, randomnessDescriptors420, RANDOMNESS_REGISTRY_ADDRESS_420, type RandomnessReleaseDescriptor420 } from '../src/randomness-descriptors.js';
import { SqlCheckpointStore420 } from '../src/recovery-store.js';

const h = (n: number): Hex => `0x${n.toString(16).padStart(64, '0')}`;
const a = (n: number): Hex => `0x${n.toString(16).padStart(40, '0')}`;
const router = a(100);
const bet = a(101);
const protocol = a(0x434);
const registry = RANDOMNESS_REGISTRY_ADDRESS_420;
const code = new Map<Hex, Hex>([[router, '0x6001'], [bet, '0x6002'], [registry, '0x6003'], [protocol, '0x6004']]);
const runtime = (address: Hex) => keccak256(code.get(address)!) as Hex;

const manifest = JSON.parse(await readFile(new URL('../descriptors/randomness-v1.json', import.meta.url), 'utf8')) as RandomnessReleaseDescriptor420;
const descriptors = bindRandomnessDescriptors420(randomnessDescriptors420(manifest), router);
const events = new Interface(manifest.contracts.flatMap(contract => contract.events.map(event =>
  'event ' + event.name + '(' + event.inputs.map(input =>
    input.type + (input.indexed ? ' indexed ' : ' ') + input.name).join(',') + ')')));

const abi = new Interface([
  'function resolveActive(bytes32) view returns(address,uint32)',
  'function randomnessRouter() view returns(address)',
  'function randomnessRegistry() view returns(address)',
  'function canonicalRouter() view returns(address)',
  'function canonicalRegistry() view returns(address)'
]);
const persistent = h(401), fallback = h(402), expired = h(403);
const primaryRoute = h(404), fallbackRoute = h(405), profile = h(406);

class RandomnessChain implements ChainSource420 {
  readonly sourceId = 'randomness-5.7-postgres-fixture';
  head = 2n;
  forkAt = 99;
  mixedHash = false;

  hash(height: number): Hex {
    return h(height + 100 + (height >= this.forkAt ? this.forkAt * 1000 : 0));
  }

  async chainId() { return 420n; }
  async blockNumber() { return this.head; }
  async getBlockByNumber(number: bigint): Promise<IndexerBlock | null> {
    if (number < 0n || number > this.head) return null;
    return { number, hash: this.hash(Number(number)), parentHash: number ? this.hash(Number(number) - 1) : h(0), timestamp: 1000n * (number + 1n) };
  }
  async getBlockByHash(hash: Hex) {
    for (let n = 0n; n <= this.head; n++) if (this.hash(Number(n)) === hash) return this.getBlockByNumber(n);
    return null;
  }
  async getTransactionByHash() { return null; }
  async getTransactionReceipt() { return null; }
  async getCode(address: Hex) { return code.get(address) ?? '0x' as Hex; }
  async call(request: { to: Hex; data: Hex }) {
    const decoded = abi.parseTransaction({ data: request.data })!;
    if (request.to === protocol) {
      assert.equal(decoded.name, 'resolveActive');
      assert.equal(decoded.args[0], id('420/service/randomness/v1'));
      return abi.encodeFunctionResult(decoded.name, [router, 1]) as Hex;
    }
    const bindings: Record<string, [Hex, Hex]> = {
      randomnessRouter: [registry, router], randomnessRegistry: [router, registry],
      canonicalRouter: [bet, router], canonicalRegistry: [bet, registry]
    };
    const [target, value] = bindings[decoded.name]!;
    assert.equal(request.to, target);
    return abi.encodeFunctionResult(decoded.name, [value]) as Hex;
  }

  private logs(height: number): IndexerLog[] {
    type Row = [Hex, string, unknown[]];
    const request = (key: Hex, isPersistent: boolean): Row[] => [
      [registry, 'RandomnessRequested', [key, h(450), 3000]],
      [router, 'RandomnessRequestCreated', [
        key, a(17), profile, 1, h(451), h(452), primaryRoute,
        isPersistent ? h(0) : fallbackRoute, 3100, 3900, 2, isPersistent ? 0 : 1
      ]],
      ...(isPersistent ? [[router, 'PersistentRandomnessRequested', [key]] as Row] : [])
    ];
    const resolution = (key: Hex, route: Hex, value: Hex, proof: Hex): Row[] => [
      [registry, 'RandomnessFulfilled', [key, route, value, proof, (height + 1) * 1000]],
      [router, 'RandomnessResolved', [key, route, value, proof]]
    ];
    const rows: Record<number, Row[]> = {
      1: [[registry, 'RandomnessRouterBound', [router]]],
      2: [...request(persistent, true), ...request(fallback, false), ...request(expired, false)],
      3: [[router, 'RandomnessFallbackActivated', [fallback, fallbackRoute]]],
      4: resolution(fallback, fallbackRoute, h(470), h(471)),
      5: [[router, 'RandomnessRequestVoided', [expired]]],
      7: resolution(persistent, primaryRoute, h(this.forkAt <= height ? 490 : 480), h(this.forkAt <= height ? 491 : 481))
    };
    return (rows[height] ?? []).map(([address, event, args], index) => {
      const encoded = events.encodeEventLog(events.getEvent(event)!, args);
      return {
        address, blockNumber: BigInt(height), blockHash: this.mixedHash && height === 7 ? h(9999) : this.hash(height),
        transactionHash: h(900 + height), transactionIndex: 0, logIndex: index,
        topics: encoded.topics as Hex[], data: encoded.data as Hex
      };
    });
  }

  async getLogs(filter: LogFilter420) {
    const selected: IndexerLog[] = [];
    for (let n = filter.fromBlock; n <= filter.toBlock; n++) selected.push(...this.logs(Number(n)));
    return [...selected, ...selected];
  }
}

const url = process.env.INDEXER_PG_URL;
test('canonical Randomness lifecycles survive PostgreSQL restart, duplicates and bounded forks', {
  skip: !url, timeout: 30_000
}, async t => {
  const admin = new PostgresSql420({ connectionString: url });
  const schema = 'randomness_57_' + process.pid;
  await admin.query('create schema ' + schema);
  let db = new PostgresSql420({ connectionString: url, options: '-c search_path=' + schema });
  t.after(async () => {
    await db.close();
    await admin.query('drop schema ' + schema + ' cascade');
    await admin.close();
  });
  for (const name of ['001-core-projections.sql', '003-genesis-projections.sql', '007-durable-recovery.sql', '008-finalized-recovery.sql']) {
    await db.query(await readFile(new URL('../sql/' + name, import.meta.url), 'utf8'));
  }
  const source = new RandomnessChain();
  const pins: BetRandomnessIndexerPins420 = {
    chainId: 420n, genesisHash: source.hash(0), deploymentBlock: 1n, deploymentBlockHash: source.hash(1),
    bettingRouter: bet, canonicalRouter: router,
    runtimeHashes: { bet: runtime(bet), router: runtime(router), registry: runtime(registry), protocolRegistry: runtime(protocol) }
  };
  const start = () => createBetRandomnessIndexer420(source, db, manifest, pins, { finality: { mode: 'head' }, maxReorgDepth: 2 });
  const checkpoint = () => new SqlCheckpointStore420(db, 420n).load();
  const decoder = new ProtocolDecoderRegistry420(descriptors);
  const rows = async () => (await db.query(
    "select * from idx_protocol_events where chain_id=420 order by block_number,tx_index,log_index"
  ) as { rows: Record<string, unknown>[] }).rows;
  const lifecycle = async () => new Map(reduceProtocolLifecycle420((await rows()).flatMap(row => {
    const event = descriptors.find(item => item.eventName === row.event_name && item.contractAddress === row.contract_address);
    if (!event) return [];
    return [{
      protocol: '420Randomness', eventName: event.eventName, contractAddress: event.contractAddress!,
      blockNumber: BigInt(String(row.block_number)), blockHash: row.block_hash as Hex,
      transactionHash: row.tx_hash as Hex, transactionIndex: Number(row.tx_index), logIndex: Number(row.log_index),
      fields: row.fields as NonNullable<ReturnType<typeof decoder.decode>>['fields']
    }];
  })).map(snapshot => [snapshot.objectKey, snapshot]));

  assert.equal((await (await start()).runOnce()).processed, 2);
  assert.equal((await rows()).length, 8, 'RPC duplicate logs must persist once');
  assert.equal((await lifecycle()).get('requestId:' + persistent)?.state, 'PENDING');
  await db.close();
  db = new PostgresSql420({ connectionString: url, options: '-c search_path=' + schema });
  assert.equal((await (await start()).runOnce()).processed, 0, 'restart idempotency');
  assert.equal((await checkpoint())?.blockHash, source.hash(2));

  source.head = 8n;
  source.mixedHash = true;
  await assert.rejects((await start()).runOnce(), /mixed canonical block bundle/);
  assert.equal((await checkpoint())?.blockNumber, 6n);
  assert.equal((await lifecycle()).get('requestId:' + fallback)?.state, 'COMPLETED');
  assert.equal((await lifecycle()).get('requestId:' + expired)?.state, 'EXPIRED');
  assert.equal((await lifecycle()).get('requestId:' + persistent)?.state, 'PENDING');
  source.mixedHash = false;
  assert.equal((await (await start()).runOnce()).processed, 2);
  assert.equal((await lifecycle()).get('requestId:' + persistent)?.fields.proofHash, h(481));
  const oldForkHash = source.hash(7);

  source.forkAt = 7;
  const recovered = await (await start()).runOnce();
  assert.equal(recovered.recoveredReorgDepth, 2);
  const canonicalRows = await rows();
  assert.equal(canonicalRows.length, 14);
  assert.ok(canonicalRows.every(row => row.block_hash === source.hash(Number(row.block_number))));
  assert.ok(canonicalRows.every(row => row.block_hash !== oldForkHash));
  assert.equal((await lifecycle()).get('requestId:' + persistent)?.fields.proofHash, h(491));
  assert.equal((await (await start()).runOnce()).processed, 0);
  source.forkAt = 4;
  await assert.rejects((await start()).runOnce(), /reorg exceeds configured max depth 2/);
  assert.deepEqual(await rows(), canonicalRows);
  assert.equal((await checkpoint())?.blockNumber, 8n);
});
