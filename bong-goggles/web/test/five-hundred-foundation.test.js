import test from 'node:test';import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {classicGameById,CLASSIC_ROADMAP} from '../core/classics.js';
import {renderApplicationShell} from '../core/app-shell.js';
import {renderGameCatalogue,renderClassicGamePage} from '../core/games-ui.js';
import {FH_LOGO,FH_AVATARS,FH_ART_NAMES,fiveHundredCard,fiveHundredJoker,fiveHundredAsset} from '../core/five-hundred-art.js';
const rules=JSON.parse(await readFile(new URL('../core/five-hundred-rules.json',import.meta.url)));
test('FH-01 canonical Canadian deck, contracts and scores',()=>{
 assert.equal(rules.id,'canadian-500');assert.equal(rules.players,4);
 assert.deepEqual(rules.teams,[[0,2],[1,3]]);
 assert.equal(rules.suits.length*rules.rankHighToLow.length+rules.jokerHighToLow.length,46);
 assert.equal(rules.hand*rules.players+rules.kitty,rules.cards);
 assert.deepEqual(rules.jokerHighToLow,['black','red']);
 assert.equal(rules.deal.reduce((s,d)=>s+d.perSeat,0),10);
 assert.equal(rules.deal.reduce((s,d)=>s+d.kitty,0),6);
 assert.equal(rules.auction.turns,4);assert.equal(rules.auction.nullo.points,500);
 const points=Array.from({length:5},(_,n)=>rules.auction.base.map(p=>p+100*n));
 assert.deepEqual(points,[[40,60,80,100,120],[140,160,180,200,220],[240,260,280,300,320],[340,360,380,400,420],[440,460,480,500,520]]);
 assert.equal(rules.scoring.target,1000);assert.equal(rules.scoring.failure,'other-team');assert.equal(rules.scoring.overtricks,0);
 const cards=rules.suits.flatMap(s=>rules.rankHighToLow.map(r=>fiveHundredCard(s,r))).concat(rules.jokerHighToLow.map(fiveHundredJoker));
 assert.equal(new Set(cards).size,46);assert.ok(cards.every(p=>FH_ART_NAMES.includes(p.split('/500/')[1])));
 assert.equal(FH_AVATARS.length,7);
});
test('FH-08 catalogue and direct screens expose wallet-free local play',()=>{
 const game=classicGameById('500');assert.equal(game.status,'playable');assert.equal(game.players,'4');
 assert.equal(CLASSIC_ROADMAP.find(g=>g.id==='500').milestone,'BC-16');
 const html=renderGameCatalogue();const tile=html.match(/<article[^>]*>(?:(?!<\/article>)[\s\S])*?href="\/games\/500"(?:(?!<\/article>)[\s\S])*?<\/article>/)?.[0];
 assert.ok(tile);assert.ok(tile.includes(FH_LOGO));assert.match(tile,/Local play · no wallet/);assert.doesNotMatch(tile,/\/games\/500\/play/);
 for(const screen of ['intro','table','play','rules','setup','results','history','rematch']){
  const page=renderClassicGamePage('500',{screen});assert.ok(page.includes('data-game-screen="'+screen+'"'));assert.match(page,/aria-label="420ID game account"/);assert.match(page,/without an account or wallet/i);assert.match(page,/href="\/core\/five-hundred-table.html"/);assert.doesNotMatch(page,/Ruleset not yet published|New game — not yet available/);assert.doesNotMatch(page,/<button[^>]*>Start game|href="\/games\/500\/(?:play|setup|table|results|history|rematch)(?:["/]|$)/);
 }
 for(const screen of ['intro','table','play','rules','setup','results','history','rematch']){
  const path='/games/500'+(screen==='intro'?'':'/'+screen);
  const html=renderApplicationShell({pathname:path,walletView:{connected:false}});
  assert.ok(html.includes('data-game-screen="'+screen+'"'),path);assert.match(html,/href="\/core\/five-hundred-table.html"/);
  assert.doesNotMatch(html,/href="\/games\/500\/(?:play|setup|table|results|history|rematch)(?:["/]|$)/);
 }
 assert.throws(()=>fiveHundredAsset('../other.png'));assert.throws(()=>fiveHundredAsset('reference/score-example.png'));assert.throws(()=>fiveHundredCard('spades','bogus'));assert.throws(()=>fiveHundredJoker('green'));
});
