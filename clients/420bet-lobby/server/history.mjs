import {readFileSync} from 'node:fs';
import {normalizeAccount} from '../src/wallet.js';

const HASH = /^0x[0-9a-fA-F]{64}$/;
const GAME_KEY = /^[a-z][a-z0-9-]{0,49}$/;
const UINT = /^(0|[1-9][0-9]{0,77})$/;
const SQL = readFileSync(new URL('./history.sql', import.meta.url), 'utf8');
// Keccak-256 of the canonical Solidity event signatures.
const EVENT_TOPICS = [
  '0x9084ab27802e5932eb5e8d062721b31f8d59319d5fce3226c738c6b0b0eb1b82', // GameRegistered
  '0x397eb00375af18e641e9237216327df7813483faea4fbab54a1b7a4382857756', // WagerAccepted
  '0x75785c68f9ad0ab0f0662974c758205643bb83aab7c3e6c6e6355606f3f81a25', // WagerAcceptanceCompleted
  '0x12015d8c95b08441e11d3032b7882baa8cd6a40d365cbc2e7a4329023083e90c', // WagerSettled
  '0xbb48eed1542f05fe8929ee1cbfa91392030596ed8d7de31c22878cfc536237eb', // SettlementCompleted
];

function digest(value) {
  if (typeof value !== 'string' || !HASH.test(value) || /^0x0+$/.test(value)) throw Error('Invalid release hash');
  return value.toLowerCase();
}

function emitter(value) {
  const address = normalizeAccount(value);
  if (!address || /^0x0+$/.test(address)) throw Error('Invalid release emitter');
  return address;
}

function readRelease(release) {
  if (release?.schema !== '420bet-public-history-v1' || release.status !== 'PROMOTED'
      || !Number.isSafeInteger(release.chainId) || release.chainId < 1
      || typeof release.checkpoint?.number !== 'string' || !UINT.test(release.checkpoint.number)
      || !Array.isArray(release.versions) || !release.versions.length) throw Error('Invalid history release manifest');
  const versions = new Map();
  const versionsSeen = new Set();
  const games = new Map();
  const canonicalIds = new Map();
  for (const version of release.versions) {
    if (typeof version?.game !== 'string' || !GAME_KEY.test(version.game)) throw Error('Invalid history game');
    const binding = {
      game_id: digest(version.gameId), game_version_id: digest(version.gameVersionId),
      game_registry: emitter(version.gameRegistry), wager_registry: emitter(version.wagerRegistry),
      wager_router: emitter(version.wagerRouter), settlement_engine: emitter(version.settlementEngine),
    };
    if (versionsSeen.has(binding.game_version_id)
        || (games.has(version.game) && games.get(version.game) !== binding.game_id)
        || (canonicalIds.has(binding.game_id) && canonicalIds.get(binding.game_id) !== version.game)) {
      throw Error('Ambiguous immutable game binding');
    }
    games.set(version.game, binding.game_id);
    canonicalIds.set(binding.game_id, version.game);
    versionsSeen.add(binding.game_version_id);
    const bindings = versions.get(version.game) ?? [];
    bindings.push(binding);
    versions.set(version.game, bindings);
  }
  return {chainId:release.chainId, genesisHash:digest(release.genesisHash), versions,
    checkpoint:{number:release.checkpoint.number, hash:digest(release.checkpoint.hash)}};
}

export function createGameHistoryLookup({db, release} = {}) {
  const {chainId, genesisHash, checkpoint, versions} = readRelease(release);
  if (typeof db?.query !== 'function') throw Error('A read-only Indexer database is required');

  return async ({account, requestedChainId, gameId} = {}) => {
    const wallet = normalizeAccount(account);
    if (!wallet || requestedChainId !== chainId || typeof gameId !== 'string' || !GAME_KEY.test(gameId)) throw Error('History scope denied');
    const bindings = versions.get(gameId) ?? [];
    const {rows} = await db.query(SQL, [
      chainId, genesisHash, checkpoint.number, checkpoint.hash,
      '0x' + wallet.slice(2).padStart(64, '0'), JSON.stringify(bindings), ...EVENT_TOPICS,
    ]);
    const snapshot = rows[0];
    if (rows.length !== 1 || snapshot.genesis_hash !== genesisHash || snapshot.finalized_number !== checkpoint.number
        || snapshot.finalized_hash !== checkpoint.hash || !Array.isArray(snapshot.items) || snapshot.items.length > 100) {
      throw Error('Pinned Indexer checkpoint unavailable');
    }
    const approved = new Map(bindings.map(binding => [binding.game_version_id, binding]));
    return snapshot.items.map(item => {
      const binding = approved.get(item.game_version_id);
      if (!binding || binding.game_id !== item.game_id || binding.wager_registry !== item.emitter
          || !['accepted', 'settled'].includes(item.event) || !UINT.test(item.height)
          || BigInt(item.height) > BigInt(checkpoint.number) || !UINT.test(item.timestamp)
          || !Number.isSafeInteger(Number(item.timestamp)) || !Number.isSafeInteger(item.log_index) || item.log_index < 0) {
        throw Error('Invalid indexed wager provenance');
      }
      return {
        account: wallet, chainId, gameId,
        game: gameId + ' · ' + item.event, status: 'confirmed', timestamp: Number(item.timestamp),
        hash: digest(item.tx_hash), wagerId: digest(item.wager_id), gameVersionId: binding.game_version_id,
        event: item.event, emitter: item.emitter, logIndex: item.log_index,
        blockNumber: item.height, blockHash: digest(item.block_hash), genesisHash, checkpoint: {...checkpoint},
      };
    });
  };
}

export function createGameHistoryHandler(lookup) {
  return async (req, res) => {
    const send = (status, payload) => {
      res.writeHead(status, {'Content-Type':'application/json; charset=utf-8','Cache-Control':'no-store','X-Content-Type-Options':'nosniff'});
      res.end(JSON.stringify(payload));
    };
    if (req.method !== 'GET') return send(405, {error:'method not allowed'});
    let url;
    try { url = new URL(req.url, 'http://localhost'); } catch { return send(400, {error:'invalid request'}); }
    if (url.pathname !== '/api/420bet/player-history') return send(404, {error:'not found'});
    const names = [...url.searchParams.keys()];
    const chain = Number(url.searchParams.get('chainId'));
    if (names.length !== 3 || new Set(names).size !== 3 || names.some(key => !['account','chainId','gameId'].includes(key))
        || !Number.isSafeInteger(chain) || chain <= 0 || String(chain) !== url.searchParams.get('chainId')
        || !normalizeAccount(url.searchParams.get('account')) || !GAME_KEY.test(url.searchParams.get('gameId') ?? '')) {
      return send(400, {error:'invalid public history scope'});
    }
    try { send(200, await lookup({account:url.searchParams.get('account'), requestedChainId:chain, gameId:url.searchParams.get('gameId')})); }
    catch { send(503, {error:'verified game history unavailable'}); }
  };
}
