import {tokenHashHex420, tokenReadCall420} from './token-sdk.js';
import {MAX_CREATIVE_BYTES, validateCreativePng} from './cannaseur-png.js';

const HASH = /^0x[0-9a-f]{64}$/i;
const ADDRESS = /^0x[0-9a-f]{40}$/i;
const QUANTITY = /^0x[0-9a-f]{1,16}$/i;
const CAMPAIGNS = '0x000000000000000000000000000000000000043b';

function check(condition, message) {
  if (!condition) throw new Error(message);
}
function isHash(value) {
  return typeof value === 'string' && HASH.test(value) && BigInt(value) !== 0n;
}
function isAddress(value) {
  return typeof value === 'string' && ADDRESS.test(value) && BigInt(value) !== 0n;
}
export function creativeRelease(config) {
  const release = config?.cannaseurCreative;
  if (release?.enabled !== true) return null;
  const chainId = config.network?.chainId;
  check(typeof chainId === 'string' && QUANTITY.test(chainId) && BigInt(chainId) > 0n &&
    isHash(release.genesisHash) && isHash(release.campaignCodeHash) &&
    isAddress(release.consentAddress) && isHash(release.consentCodeHash), 'Creative release pins are incomplete');
  return Object.freeze({
    chainId: BigInt(chainId),
    genesisHash: release.genesisHash.toLowerCase(),
    campaignCodeHash: release.campaignCodeHash.toLowerCase(),
    consentAddress: release.consentAddress.toLowerCase(),
    consentCodeHash: release.consentCodeHash.toLowerCase()
  });
}

function words(value, count) {
  check(typeof value === 'string' && /^0x[0-9a-f]+$/i.test(value) &&
    value.length === 2 + 64 * count, 'Invalid campaign response');
  return value.slice(2).toLowerCase().match(/.{64}/g);
}

// These are the only provider calls in the creative path. No signer is accepted.
export async function verifyCreativeAccess({provider, release, campaignId, account, now=Date.now}) {
  check(release && provider && isHash(campaignId), 'Creative delivery unavailable');
  const read = (method, params=[]) => provider.request({method,params});
  const session = async () => {
    const [chain,accounts] = await Promise.all([read('eth_chainId'),read('eth_accounts')]);
    check(typeof chain === 'string' && QUANTITY.test(chain) && BigInt(chain) === release.chainId,
      'Switch to the approved network');
    const active=accounts?.[0];
    check(isAddress(active) && (!account || active.toLowerCase() === account), 'Wallet account unavailable or changed');
    return active.toLowerCase();
  };

  const active = await session();
  const [genesis, head] = await Promise.all([
    read('eth_getBlockByNumber',['0x0',false]),
    read('eth_getBlockByNumber',['latest',false])
  ]);
  check(genesis?.hash?.toLowerCase() === release.genesisHash &&
    isHash(head?.hash) && QUANTITY.test(head?.timestamp), 'Canonical campaign checkpoint unavailable');
  const time = BigInt(head.timestamp);
  const wall = BigInt(Math.floor(now()/1000));
  check(time <= wall+15n && time >= wall-90n, 'Campaign checkpoint is stale');
  const block = {blockHash:head.hash,requireCanonical:true};
  const readCall = (to, signature, types, values) =>
    read('eth_call',[{to,data:tokenReadCall420(signature,types,values)},block]);
  const [campaignCode, consentCode, campaignResult, optedIn] = await Promise.all([
    read('eth_getCode',[CAMPAIGNS,block]),
    read('eth_getCode',[release.consentAddress,block]),
    readCall(CAMPAIGNS,'campaign(bytes32)',['bytes32'],[campaignId]),
    readCall(release.consentAddress,'isOptedIn(address,bytes32)',['address','bytes32'],[active,campaignId])
  ]);
  check(tokenHashHex420(campaignCode) === release.campaignCodeHash &&
    tokenHashHex420(consentCode) === release.consentCodeHash, 'Campaign contracts do not match the approved release');
  const campaign = words(campaignResult,10);
  const hash = '0x'+campaign[2];
  check(isHash(hash) && campaign[0] !== '0'.repeat(64) && BigInt('0x'+campaign[9]) === 2n &&
    BigInt('0x'+campaign[7]) <= time && time <= BigInt('0x'+campaign[8]), 'Campaign is unavailable');
  check(words(optedIn,1)[0] === '1'.padStart(64,'0'), 'Campaign opt-in required');
  check(await session() === active, 'Wallet account changed');
  return {account:active,hash};
}

export async function fetchVerifiedCreative(hash, {base,fetchImpl=fetch,signal}={}) {
  check(isHash(hash), 'Creative commitment unavailable');
  const url = new URL('./cannaseur-media/'+hash.slice(2).toLowerCase()+'.png',base);
  check(url.origin === new URL(base).origin, 'Invalid creative origin');
  const response = await fetchImpl(url,{
    credentials:'omit',redirect:'error',mode:'same-origin',referrerPolicy:'no-referrer',cache:'no-store',signal
  });
  check(response.ok && !response.redirected && response.url === url.href &&
    response.headers.get('content-type') === 'image/png' && response.body, 'Creative unavailable');
  const declared = response.headers.get('content-length');
  check(declared === null || (/^\d+$/.test(declared) && Number(declared) <= MAX_CREATIVE_BYTES), 'Creative too large');
  const reader = response.body.getReader();
  const bounded = new Uint8Array(MAX_CREATIVE_BYTES);
  let size = 0;
  try {
    for (;;) {
      const {value,done} = await reader.read();
      if (done) break;
      check(size+value.length <= bounded.length, 'Creative too large');
      bounded.set(value,size);
      size += value.length;
    }
  } catch(error) {
    await reader.cancel().catch(()=>{});
    throw error;
  } finally {
    reader.releaseLock();
  }
  const bytes = bounded.subarray(0,size);
  const digest = Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)),
    byte=>byte.toString(16).padStart(2,'0')).join('');
  check('0x'+digest === hash.toLowerCase(), 'Creative commitment mismatch');
  validateCreativePng(bytes);
  return new Blob([bytes],{type:'image/png'});
}
