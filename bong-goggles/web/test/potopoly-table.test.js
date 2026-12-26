import test from 'node:test';import assert from 'node:assert/strict';
import {renderGameCatalogue,renderClassicGamePage} from '../core/games-ui.js';
import {classicGameById,CLASSIC_COLLECTIONS} from '../core/classics.js';
import {resolveRoute} from '../core/routes.js';
import {ROOM_LIMITS} from '../core/classic-rooms.js';
import {PT_LOGO,PT_TOKENS,potopolyAsset} from '../core/potopoly-art.js';
import {createPreviewSeats,previewActions} from '../core/potopoly-table.js';
test('Potopoly catalogue and direct navigation remain presentation-only',()=>{
 assert.equal(classicGameById('potopoly').status,'planned');
 assert.ok(CLASSIC_COLLECTIONS.find(x=>x.id==='originals').games.some(x=>x.id==='potopoly'));
 const tile=renderGameCatalogue().match(/<article[^>]*>(?:(?!<\/article>)[\s\S])*?href="\/games\/potopoly\/"(?:(?!<\/article>)[\s\S])*?<\/article>/)?.[0];
 assert.ok(tile?.includes(PT_LOGO));assert.match(tile,/Planned — not yet playable/);assert.doesNotMatch(tile,/potopoly\/play|data-route="classic-game"/);
 for(const screen of ['intro','table','rules','play','setup','results','history','rematch']){
  const path='/games/potopoly'+(screen==='intro'?'':'/'+screen);
  assert.equal(resolveRoute(path).gameId,'potopoly');
  const html=renderClassicGamePage('potopoly',{screen});
  assert.match(html,/preview only/);assert.doesNotMatch(html,/href="\/games\/potopoly\/play|Start game/);
 }
 assert.equal(Object.hasOwn(ROOM_LIMITS,'potopoly'),false);
 assert.equal(resolveRoute('/games/rooms/potopoly').id,'not-found');
});
test('Preview seat and action inventories are bounded and allowlisted',()=>{
 for(let n=2;n<=6;n++){const s=createPreviewSeats(n);assert.equal(s.length,n);assert.equal(new Set(s.map(x=>x.token)).size,n);assert.ok(s.every(x=>PT_TOKENS[x.token]));}
 for(const n of [0,1,7,2.5,'4',null])assert.throws(()=>createPreviewSeats(n));
 assert.equal(previewActions.length,10);for(const [id] of previewActions)assert.ok(potopolyAsset('ui/buttons/button-'+id+'.png'));
});
