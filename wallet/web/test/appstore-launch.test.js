import test from 'node:test';
import assert from 'node:assert/strict';
import { parseAppStoreLaunch, resolveAppStoreLaunch } from '../core/appstore-launch.js';
import { keccak256Hex } from '../core/keccak.js';

const h = byte => '0x' + byte.repeat(64);
const code = '0x6000';
const digest = keccak256Hex(Uint8Array.of(0x60, 0x00));
const word = value => BigInt(value).toString(16).padStart(64, '0');
const destination = 'https://apps.example.org/launch';
const serviceId = h('a');
const fragment = '#' + new URLSearchParams({
  chainId: '420', serviceId, version: '3', destination, checkpoint: '100', blockHash: h('c'),
});
const config = { network: { chainId: '0x1a4' }, appstoreLaunch: {
  schema: '420-appstore-launch-v1', chainId: 420, genesisHash: h('b'), registryRuntimeHash: digest,
  registryAddress: '0x0000000000000000000000000000000000000434',
  releases: [{ serviceId, version: 3, origin: 'https://apps.example.org', url: destination }],
} };
const request = parseAppStoreLaunch(fragment);
const checksum = new TextEncoder();
const signature = name => keccak256Hex(checksum.encode(name)).slice(0, 10);

function fixture(options = {}) {
  const calls = [];
  const blocks = {
    '0x0': { number: '0x0', hash: options.genesis ?? h('b') },
    '0x64': { number: '0x64', hash: options.checkpoint ?? h('c') },
    finalized: { number: options.finalized ?? '0x65', hash: h('d') },
    latest: { number: '0xa0', hash: h('e') },
  };
  const rpc = async (method, params) => {
    calls.push(method);
    switch (method) {
      case 'eth_chainId': return options.chain ?? '0x1a4';
      case 'eth_getBlockByNumber': return blocks[params[0]];
      case 'eth_getCode':
        assert.deepEqual(params[1], { blockHash: h('e'), requireCanonical: true });
        return code;
      case 'eth_call': {
        assert.deepEqual(params[1], { blockHash: h('e'), requireCanonical: true });
        const data = params[0].data;
        if (data === signature('getService(bytes32)') + serviceId.slice(2)) {
          return '0x' + word(42) + digest.slice(2) + word(12) + word(options.version ?? 3) + word(1) + word(options.active ?? 1);
        }
        assert.equal(data, signature('getRegistrationProfile(bytes32,uint32)') + serviceId.slice(2) + word(3));
        return '0x' + word(2) + word(1).repeat(3);
      }
      default: assert.fail('Unexpected RPC method ' + method);
    }
  };
  return { rpc, calls };
}

test('independently resolves Registry identity and returns a navigation-only destination', async () => {
  const { rpc, calls } = fixture();
  assert.deepEqual(await resolveAppStoreLaunch(request, config, rpc), {
    url: destination, origin: 'https://apps.example.org', version: 3,
  });
  assert.deepEqual(new Set(calls), new Set(['eth_chainId', 'eth_getBlockByNumber', 'eth_getCode', 'eth_call']));
});

for (const [name, overrides, expected] of [
  ['deprecation', { active: 0 }, /inactive or deprecated/],
  ['supersession', { version: 4 }, /superseded/],
  ['wrong network', { chain: '0x1' }, /wrong network/],
  ['wrong genesis', { genesis: h('f') }, /wrong network genesis/],
  ['stale catalogue', { finalized: '0x89' }, /stale or replaced/],
  ['replaced checkpoint', { checkpoint: h('f') }, /stale or replaced/],
]) {
  test(name + ' blocks Wallet continuation', async () => {
    await assert.rejects(resolveAppStoreLaunch(request, config, fixture(overrides).rpc), expected);
  });
}

test('Wallet release rejects altered destination including a same-origin path', async () => {
  for (const url of ['https://evil.example.org/launch', 'https://apps.example.org/another']) {
    await assert.rejects(resolveAppStoreLaunch({ ...request, destination: url }, config, fixture().rpc), /destination differs/);
  }
});

test('missing handler policy and authority-bearing or duplicated fields are rejected', async () => {
  await assert.rejects(resolveAppStoreLaunch(request, {}, fixture().rpc), /handler is not configured/);
  for (const parameter of ['signature=x', 'grant=true', 'spend=true', 'confirm=true', 'autoConfirm=true', 'version=3', 'action=sign']) {
    assert.throws(() => parseAppStoreLaunch(fragment + '&' + parameter), /unsupported or repeated/);
  }
});
