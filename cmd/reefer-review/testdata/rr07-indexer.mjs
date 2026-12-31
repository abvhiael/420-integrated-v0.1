// Test-only SQL row source; use the unmodified production Indexer HTTP router,
// public API adapter, operational status and block DTO/query service.
import { readFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
const [dist, statePath] = process.argv.slice(2);
const load = name => import(pathToFileURL(resolve(dist, 'src', name + '.js')).href);
const {createIndexerHttpServer420} = await load('http-transport');
const {IndexerPublicApiAdapter420} = await load('api-surface');
const {IndexerQueryService420} = await load('query-service');
const word = v => '0x' + v.repeat(64);
const db = {async query(sql, params = []) {
  const s = JSON.parse(await readFile(statePath, 'utf8'));
  if (s.unavailable) throw new Error('local fixture unavailable');
  if (sql === 'select 1') return {rows:[{ok:1}]};
  if (params[0] !== '420') return {rows:[]};
  const timestamp = String(Math.floor(Date.now()/1000)-(s.stale?3600:0));
  const row = (n, hash) => ({chain_id:'420',block_number:String(n),block_hash:hash,parent_hash:word('d'),block_timestamp:timestamp});
  if (sql.includes('order by block_number desc') && sql.includes('idx_blocks')) return {rows:[row(s.head,s.head===42?s.block_hash:word('c'))]};
  if (sql.includes('idx_blocks where chain_id = $1 and block_number = $2')) {
    const n = Number(params[1]);
    return {rows:n===0?[row(0,s.genesis)]:n===42&&s.head>=42?[row(42,s.block_hash)]:[]};
  }
  throw new Error('unqualified fixture SQL');
}};
const server = createIndexerHttpServer420(new IndexerPublicApiAdapter420(new IndexerQueryService420(db),{mode:'finalized'}));
server.listen(0,'127.0.0.1',()=>console.log('http://127.0.0.1:'+server.address().port));
