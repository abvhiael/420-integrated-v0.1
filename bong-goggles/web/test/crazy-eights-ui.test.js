import assert from 'node:assert/strict';
import {test} from 'node:test';
import {renderClassicGamePage} from '../core/games-ui.js';
import {resolveRoute} from '../core/routes.js';
import {DECK,createRound} from '../core/crazy-eights-engine.js';
import {CE_ART,CE_ART_BYTES,CE_AVATARS,ceArtUrl} from '../core/crazy-eights-art.js';
import {renderCrazyEightsCard,renderCrazyEightsTable,crazyEightsView} from '../core/crazy-eights-ui.js';
test('CE-3 exact manifest and all 52 unique card identities',()=>{
 assert.equal(Object.keys(CE_ART).length,28);assert.equal(CE_AVATARS.length,14);
 assert.equal(Object.values(CE_ART).reduce((n,a)=>n+a.bytes,0),CE_ART_BYTES);
 assert.throws(()=>ceArtUrl('../unknown.png'));assert.throws(()=>renderCrazyEightsCard('joker'));
 const rendered=DECK.map(renderCrazyEightsCard);assert.equal(new Set(rendered).size,52);
 for(const [i,card] of DECK.entries()){const [rank,suit]=card.split(':');assert.ok(rendered[i].includes('aria-label="'+rank+' of '+suit+'"'));assert.ok(rendered[i].includes('suits/suit-'+suit+'.png'));}
});
test('CE-3 tabletop consumes seat-local data, provides layout and legal controls',()=>{
 const state=createRound({players:4,seed:12});const view=crazyEightsView(state,state.turn);
 assert.equal(view.hand.length,5);assert.deepEqual(view.handCounts,[5,5,5,5]);assert.ok(!('stock' in view));assert.ok(!('rng' in view));assert.ok(!('hands' in view));
 const html=renderCrazyEightsTable({...view,players:[{name:'<script>'}]});
 for(const cls of ['ce-logo','ce-avatar','ce-piles','ce-hand','ce-suits','ce-chat'])assert.ok(html.includes(cls));
 assert.ok(!html.includes('<script>'));assert.equal((html.match(/class="ce-avatar"/g)||[]).length,4);
 assert.equal((html.match(/data-ce-action="choose-suit"/g)||[]).length,4);
 for(const card of state.hands.flatMap((h,i)=>i===state.turn?[]:h))assert.ok(!html.includes('data-card="'+card+'"'));
});
test('CE-3 planned title exposes a routed tabletop preview without releasing gameplay',()=>{
 const route=resolveRoute('/games/crazy-eights/table');
 assert.equal(route.gameId,'crazy-eights');assert.equal(route.screen,'table');
 assert.match(renderClassicGamePage('crazy-eights'),/Preview tabletop/);
 const html=renderClassicGamePage('crazy-eights',{screen:'table'});
 assert.match(html,/Tabletop preview/);assert.match(html,/ce-chat/);
 assert.equal((html.match(/data-ce-action=/g)||[]).length,(html.match(/ disabled/g)||[]).length);
});

test('CE-3 preview preserves shared screen identity and navigation',()=>{
 const html=renderClassicGamePage('crazy-eights',{screen:'table'});
 assert.match(html,/data-game-screen="table"/);assert.match(html,/aria-current="page">Game table<\/a>/);assert.match(html,/href="\/games" data-route="games"/);assert.match(html,/not yet playable/);
 for(const screen of ['rules','play','setup','table','results','history','rematch'])assert.ok(html.includes('/games/crazy-eights/'+screen+'"'));
});
