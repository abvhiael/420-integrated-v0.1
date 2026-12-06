import type { RpcRequest420 } from './index.js';

type Hex420 = `0x${string}`;
type RandomnessRpc420 = (request: RpcRequest420) => Promise<unknown>;

const SELECTORS = {
  request: '0x153ca878',
  requestPersistent: '0xd94fb554',
  fulfill: '0x60fe2236',
  result: '0x39a926c4',
  status: '0x52ad0d5e'
} as const;

const STATES = ['NONE', 'REQUESTED', 'FALLBACK_ACTIVE', 'FULFILLED', 'VOIDED'] as const;

function bytes32(value: string, field: string): string {
  if (!/^0x[0-9a-f]{64}$/i.test(value)) throw new Error(field + ' must be bytes32');
  return value.slice(2).toLowerCase();
}

function uintWord(value: bigint): string {
  return value.toString(16).padStart(64, '0');
}

export function encodeRandomnessRequest420(input: {
  profileId: Hex420;
  domain: Hex420;
  purpose: Hex420;
  deadline: bigint;
  persistent?: boolean;
}): Hex420 {
  if (input.deadline <= 0n || input.deadline >= 1n << 64n) throw new Error('deadline must be a positive uint64');
  const selector = input.persistent ? SELECTORS.requestPersistent : SELECTORS.request;
  return `${selector}${bytes32(input.profileId, 'profileId')}${bytes32(input.domain, 'domain')}${bytes32(input.purpose, 'purpose')}${uintWord(input.deadline)}`;
}

export function encodeRandomnessFulfillment420(input: {
  requestId: Hex420;
  providerRandomness: Hex420;
  proof: Hex420;
}): Hex420 {
  if (!/^0x(?:[0-9a-f]{2})*$/i.test(input.proof)) throw new Error('proof must be whole hex bytes');
  const proof = input.proof.slice(2).toLowerCase();
  return `${SELECTORS.fulfill}${bytes32(input.requestId, 'requestId')}${bytes32(input.providerRandomness, 'providerRandomness')}${uintWord(96n)}${uintWord(BigInt(proof.length / 2))}${proof.padEnd(Math.ceil(proof.length / 64) * 64, '0')}`;
}

/** Read both status and result from the same canonical block on a caller-verified router. */
export async function readRandomnessResult420(input: {
  rpc: RandomnessRpc420;
  router: Hex420;
  requestId: Hex420;
  blockHash: Hex420;
}) {
  if (!/^0x[0-9a-f]{40}$/i.test(input.router) || BigInt(input.router) === 0n) throw new Error('router address is invalid');
  const requestId = bytes32(input.requestId, 'requestId');
  const blockHash: Hex420 = `0x${bytes32(input.blockHash, 'blockHash')}`;
  const call = (selector: Hex420) => input.rpc({
    method: 'eth_call',
    params: [{ to: input.router, data: selector + requestId }, { blockHash, requireCanonical: true }]
  });
  const statusWord = await call(SELECTORS.status);
  if (typeof statusWord !== 'string' || !/^0x[0-9a-f]{64}$/i.test(statusWord)) throw new Error('invalid Randomness status return');
  const status = STATES[Number(BigInt(statusWord))];
  if (!status) throw new Error('unknown Randomness status');
  if (status !== 'FULFILLED') return { status, blockHash, result: null };
  const data = await call(SELECTORS.result);
  if (typeof data !== 'string' || !/^0x[0-9a-f]{128}$/i.test(data)) throw new Error('invalid Randomness result return');
  return {
    status,
    blockHash,
    result: {
      randomness: `0x${data.slice(2, 66).toLowerCase()}` as Hex420,
      proofHash: `0x${data.slice(66).toLowerCase()}` as Hex420
    }
  };
}
