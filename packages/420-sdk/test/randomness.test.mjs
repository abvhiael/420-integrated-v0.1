import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { encodeRandomnessRequest420, encodeRandomnessFulfillment420, readRandomnessResult420 } from '../dist/index.js';

const word = (n) => '0x' + n.toString(16).padStart(64, '0');
const router = '0x' + '11'.repeat(20);
const blockHash = word(123);
const requestId = word(4);

test('both request builders and dynamic proof encoding agree with the Solidity ABI', () => {
  const input = { profileId: word(1), domain: word(2), purpose: word(3), deadline: (1n << 64n) - 1n };
  if (process.env.RANDOM_AUDIT_FORGE_ABI === '1') {
    const calldata = (...args) => execFileSync('cast', ['calldata', ...args], { encoding: 'utf8' }).trim();
    for (const persistent of [false, true]) {
      const name = persistent ? 'requestPersistentRandomness' : 'requestRandomness';
      assert.equal(encodeRandomnessRequest420({ ...input, persistent }),
        calldata(name + '(bytes32,bytes32,bytes32,uint64)', input.profileId, input.domain, input.purpose, String(input.deadline)));
    }
    for (const proof of ['0x', '0xaabbcc', '0x' + 'ab'.repeat(160)]) {
      assert.equal(encodeRandomnessFulfillment420({ requestId, providerRandomness: word(0), proof }),
        calldata('fulfillRandomness(bytes32,bytes32,bytes)', requestId, word(0), proof));
    }
  }
  assert.equal(encodeRandomnessRequest420(input), '0x153ca878' + [1n, 2n, 3n, input.deadline].map(n => word(n).slice(2)).join(''));
  assert.throws(() => encodeRandomnessRequest420({ ...input, deadline: 1n << 64n }), /uint64/);
  assert.throws(() => encodeRandomnessFulfillment420({ requestId, providerRandomness: word(0), proof: '0xabc' }), /whole hex/);
});

test('pending and void results are distinct from fulfilled zero and reads are block-pinned', async () => {
  let status = 1;
  const calls = [];
  const input = { router, blockHash, requestId, rpc: async (request) => {
    assert.equal(request.method, 'eth_call');
    assert.deepEqual(request.params[1], { blockHash, requireCanonical: true });
    assert.equal(request.params[0].to, router);
    calls.push(request.params[0].data);
    return request.params[0].data.startsWith('0x52ad0d5e') ? word(status) : word(0) + word(9).slice(2);
  }};
  assert.deepEqual(await readRandomnessResult420(input), { status: 'REQUESTED', blockHash, result: null });
  status = 4;
  assert.deepEqual(await readRandomnessResult420(input), { status: 'VOIDED', blockHash, result: null });
  assert.equal(calls.length, 2);
  status = 3;
  assert.deepEqual(await readRandomnessResult420(input), {
    status: 'FULFILLED', blockHash, result: { randomness: word(0), proofHash: word(9) }
  });
  assert.equal(calls.at(-1), '0x39a926c4' + requestId.slice(2));
  status = 5;
  await assert.rejects(readRandomnessResult420(input), /unknown Randomness status/);
});
