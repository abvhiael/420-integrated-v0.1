import { keccak256Hex } from './keccak.js';
import { decodeGenesisServiceRecord420 } from './genesis-wallet-integration420.js';

const REGISTRY = '0x0000000000000000000000000000000000000434';
const hash = /^0x[0-9a-f]{64}$/;
const quantity = /^0x(?:0|[1-9a-f][0-9a-f]*)$/;
const encoder = new TextEncoder();
const selector = signature => keccak256Hex(encoder.encode(signature)).slice(0, 10);
const getService = selector('getService(bytes32)');
const getProfile = selector('getRegistrationProfile(bytes32,uint32)');
const fields = ['chainId', 'serviceId', 'version', 'destination', 'checkpoint', 'blockHash'];

function require(value, message) {
  if (!value) throw new Error(message);
}

function httpsURL(raw) {
  const url = new URL(raw);
  require(url.protocol === 'https:' && url.href === raw && !url.username && !url.password &&
    !raw.includes('?') && !raw.includes('#') && url.hostname.includes('.') &&
    !url.hostname.endsWith('.local') && !url.hostname.endsWith('.localhost'), 'Invalid launch destination.');
  return url;
}

export function parseAppStoreLaunch(fragment) {
  require(typeof fragment === 'string' && fragment.length <= 4096, 'Invalid AppStore launch link.');
  const query = new URLSearchParams(fragment.replace(/^#/, ''));
  require([...query.keys()].length === fields.length && fields.every(key => query.getAll(key).length === 1),
    'AppStore launch contains unsupported or repeated fields.');
  const context = Object.fromEntries(query);
  require(/^[1-9][0-9]{0,19}$/.test(context.chainId) && /^[1-9][0-9]{0,19}$/.test(context.checkpoint) &&
    /^[1-9][0-9]{0,9}$/.test(context.version) && Number(context.version) <= 0xffffffff &&
    hash.test(context.serviceId) && hash.test(context.blockHash), 'Invalid AppStore launch context.');
  return Object.freeze({ ...context, version: Number(context.version), checkpoint: BigInt(context.checkpoint),
    destination: httpsURL(context.destination).href });
}

function runtimeHash(code) {
  require(typeof code === 'string' && /^0x(?:[a-fA-F0-9]{2})+$/.test(code), 'Registry or application runtime is missing.');
  return keccak256Hex(Uint8Array.from(code.slice(2).match(/../g), byte => parseInt(byte, 16)));
}

function header(block) {
  require(block && hash.test(block.hash) && quantity.test(block.number), 'Wallet RPC block is unavailable.');
  return block;
}

export async function resolveAppStoreLaunch(context, config, rpc) {
  const pins = config?.appstoreLaunch;
  require(pins?.schema === '420-appstore-launch-v1' && pins.registryAddress === REGISTRY &&
    hash.test(pins.genesisHash) && hash.test(pins.registryRuntimeHash) && Array.isArray(pins.releases),
  'Wallet launch handler is not configured.');
  const selectedChain = BigInt(config.network.chainId);
  require(selectedChain === 420n && selectedChain === BigInt(pins.chainId) &&
    selectedChain === BigInt(context.chainId), 'AppStore launch is for the wrong network.');
  const chain = await rpc('eth_chainId', []);
  require(quantity.test(chain) && BigInt(chain) === selectedChain, 'Wallet RPC is on the wrong network.');

  const [genesis, checkpoint, finalized, head] = await Promise.all([
    rpc('eth_getBlockByNumber', ['0x0', false]),
    rpc('eth_getBlockByNumber', ['0x' + context.checkpoint.toString(16), false]),
    rpc('eth_getBlockByNumber', ['finalized', false]),
    rpc('eth_getBlockByNumber', ['latest', false]),
  ]).then(blocks => blocks.map(header));
  require(genesis.number === '0x0' && genesis.hash === pins.genesisHash, 'Wallet RPC has the wrong network genesis.');
  const maxLag = pins.maxFinalizedLag ?? 32;
  require(Number.isSafeInteger(maxLag) && maxLag >= 0 && maxLag <= 256, 'Invalid Wallet catalogue freshness policy.');
  const finalizedHeight = BigInt(finalized.number);
  require(BigInt(checkpoint.number) === context.checkpoint && checkpoint.hash === context.blockHash &&
    context.checkpoint <= finalizedHeight && finalizedHeight <= BigInt(head.number) &&
    finalizedHeight - context.checkpoint <= BigInt(maxLag) &&
    (context.checkpoint !== finalizedHeight || checkpoint.hash === finalized.hash),
  'AppStore catalogue is stale or replaced. Refresh AppStore and open it again.');

  const block = { blockHash: head.hash, requireCanonical: true };
  require(runtimeHash(await rpc('eth_getCode', [REGISTRY, block])) === pins.registryRuntimeHash,
    'Wallet Registry runtime does not match the release.');
  const call = data => rpc('eth_call', [{ to: REGISTRY, data }, block]);
  const service = decodeGenesisServiceRecord420(await call(getService + context.serviceId.slice(2)));
  require(service.active, 'Application is inactive or deprecated.');
  require(service.version === context.version, 'Application version has been superseded. Refresh AppStore.');
  const profile = await call(getProfile + context.serviceId.slice(2) + service.version.toString(16).padStart(64, '0'));
  require(typeof profile === 'string' && /^0x[0-9a-fA-F]{256}$/.test(profile) &&
    BigInt(profile.slice(0, 66)) === 2n, 'Registry service is outside the application catalogue.');
  require(runtimeHash(await rpc('eth_getCode', [service.implementation, block])) === service.codeHash,
    'Application runtime does not match the Registry.');

  const approved = pins.releases.filter(release => release.serviceId === context.serviceId);
  require(approved.length === 1 && approved[0].version === service.version,
    'Application release is unavailable in this Wallet.');
  const destination = httpsURL(approved[0].url);
  require(destination.origin === approved[0].origin && destination.href === context.destination,
    'AppStore launch destination differs from the Wallet release.');
  return Object.freeze({ url: destination.href, origin: destination.origin, version: service.version });
}
