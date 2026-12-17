import test from 'node:test';
import assert from 'node:assert/strict';
import {classicGameById} from '../core/classics.js';
import {renderGameCatalogue,renderClassicGamePage} from '../core/games-ui.js';
test('GF-10 public Go Fish catalogue exposes wallet-free local play and conditional online play',()=>{
 assert.equal(classicGameById('go-fish').status,'playable');
 const tile=renderGameCatalogue().match(/<article[^>]*>(?:(?!<\/article>)[\s\S])*?href="\/games\/go-fish"(?:(?!<\/article>)[\s\S])*?<\/article>/)?.[0];
 assert.ok(tile);assert.match(tile,/Playable · no wallet/);assert.match(tile,/href="\/games\/go-fish\/play"/);assert.doesNotMatch(tile,/Planned/);
 assert.match(renderClassicGamePage('go-fish'),/without an account or wallet/);
 assert.doesNotMatch(renderClassicGamePage('go-fish'),/href="\/games\/rooms\/go-fish"/);
 assert.match(renderClassicGamePage('go-fish',{goFishEnabled:true}),/href="\/games\/rooms\/go-fish"/);
});
