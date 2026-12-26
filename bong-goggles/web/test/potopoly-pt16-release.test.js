import test from 'node:test';
import assert from 'node:assert/strict';
import {renderGameCatalogue} from '../core/games-ui.js';
import {CLASSIC_COLLECTIONS} from '../core/classics.js';
import {readFile} from 'node:fs/promises';
test('PT16 catalogue exposes actual wallet-free local and availability routes',async()=>{
 const g=CLASSIC_COLLECTIONS.find(c=>c.id==='originals').games.find(g=>g.id==='potopoly');
 assert.equal(g.status,'local');assert.equal(g.players,'2–6');
 const html=renderGameCatalogue();
 assert.ok(html.includes('href="/games/potopoly/">Play local Potopoly (no account or wallet)'));
 assert.ok(html.includes('href="/games/potopoly/online/">Online availability (420ID)'));
 const local=await readFile(new URL('../core/potopoly-table.html',import.meta.url),'utf8');
 assert.ok(local.includes('No account, wallet, wager or real money'));assert.ok(!local.includes('noindex,nofollow'));
 const online=await readFile(new URL('../core/potopoly-online.html',import.meta.url),'utf8');
 assert.ok(online.includes('separately activated, authenticated service'));
});
