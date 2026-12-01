import test from 'node:test';
import assert from 'node:assert/strict';
import {resolveRoute} from '../core/routes.js';
import {renderClassicGamePage} from '../core/games-ui.js';
import {backgammonSessionMatches} from '../core/backgammon-ui.js';
import {classicGameById} from '../core/classics.js';
test('Backgammon foundation is routed and remains unreleased',()=>{
 assert.equal(resolveRoute('/games/backgammon/play').gameId,'backgammon');
 assert.equal(resolveRoute('/games/rooms/backgammon').roomGameId,'backgammon');
 assert.equal(classicGameById('backgammon').status,'registry');
 assert.match(renderClassicGamePage('backgammon'),/Gameplay is not yet released/);
 const id='01234567-1234-4123-8123-0123456789ab';
 assert.equal(backgammonSessionMatches({id,gameId:'checkers'},id),false);
 assert.equal(backgammonSessionMatches({id,gameId:'backgammon'},id),true);
});

test('Backgammon preserves shared screens without exposing unqualified views',()=>{for(const screen of ['intro','rules','play','setup','table','results','history','rematch']){const html=renderClassicGamePage('backgammon',{screen,view:{gameId:'backgammon',verified:true,source:'qualified-account-games',phase:'active',players:[{name:'Injected player'},{name:'Other'}]}});assert.ok(html.includes('data-game-screen="'+screen+'"'));assert.match(html,/Zero-wager game/);assert.match(html,/class="games-game-page__notice" role="status"/);assert.doesNotMatch(html,/Injected player|data-game-action=/);}});
