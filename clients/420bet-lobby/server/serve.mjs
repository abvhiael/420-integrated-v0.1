import {readFileSync} from 'node:fs';
import {createServer} from 'node:http';
import pg from 'pg';
import {createGameHistoryLookup, createGameHistoryHandler} from './history.mjs';

const {BET_HISTORY_RELEASE_MANIFEST, BET_HISTORY_INDEXER_DATABASE_URL} = process.env;
if (!BET_HISTORY_RELEASE_MANIFEST || !BET_HISTORY_INDEXER_DATABASE_URL) {
  throw Error('Set the promoted history manifest and read-only Indexer database URL');
}
const release = JSON.parse(readFileSync(BET_HISTORY_RELEASE_MANIFEST, 'utf8'));
const db = new pg.Pool({
  connectionString: BET_HISTORY_INDEXER_DATABASE_URL,
  options: '-c default_transaction_read_only=on',
  statement_timeout: 5000,
  connectionTimeoutMillis: 3000,
});
const lookup = createGameHistoryLookup({release, db});
const port = Number(process.env.BET_HISTORY_PORT || 8787);
if (!Number.isSafeInteger(port) || port < 1 || port > 65535) throw Error('Invalid history port');
createServer(createGameHistoryHandler(lookup)).listen(port, process.env.BET_HISTORY_HOST || '127.0.0.1',
  () => console.log('420Bet public wager history service listening on ' + port));
