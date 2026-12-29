import test from 'node:test';
import assert from 'node:assert/strict';
import {ALL_CLASSICS,CLASSIC_COLLECTIONS,CLASSIC_ROADMAP,classicGameById} from '../core/classics.js';
import {resolveRoute,routeAccess,navigationItems} from '../core/routes.js';
import {renderGameCatalogue,renderClassicGamePage,renderGamesHub,renderGamesRoute} from '../core/games-ui.js';
import {renderClassicsCatalogue} from '../core/classics-ui.js';
import {renderApplicationShell,navigateWithoutReload} from '../core/app-shell.js';

const numbered=['Cribbage','Labyrinth Cribbage','Chess','Word Salad','Checkers','Backgammon','Dominoes','Crazy Eights','Euchre','Rollin’ Stoned','Go Fish','Hearts','Go','Four-Player Mahjong','Spades','500 — Cinq Cent','Canasta','Tarabish','Forty-Fives (45s)','120s','Hola','Rook','Nines','Kaiser'];

test('BC-0.2 maintains the exact active 24-game order, category and public deep links',()=>{
 assert.equal(CLASSIC_ROADMAP.length,24);
 assert.deepEqual(CLASSIC_ROADMAP.map(x=>x.title),numbered);
 assert.deepEqual(CLASSIC_ROADMAP.map(x=>x.milestone),Array.from({length:25},(_,i)=>'BC-'+(i+1)).filter(x=>x!=='BC-21'));
 assert.equal(new Set(CLASSIC_ROADMAP.map(x=>x.id)).size,24);
 assert.equal(CLASSIC_ROADMAP.filter(x=>x.collection==='main').length,16);
 assert.equal(CLASSIC_ROADMAP.filter(x=>x.collection==='canadian').length,8);
 for(const game of CLASSIC_ROADMAP){
  assert.equal(game.href,'/games/'+game.id);
  assert.equal(classicGameById(game.id).title,game.title);
  const route=resolveRoute(game.href);
  assert.equal(route.id,'classic-game');
  assert.equal(route.gameId,game.id);
  assert.equal(route.label,game.title);
  assert.equal(routeAccess(route,{connected:false,supportedNetwork:false}).allowed,true);
 }
});
test('BC-0.2 public /games lists all games as clickable links without fake play buttons',()=>{
 const html=renderApplicationShell({pathname:'/games',walletView:{connected:false}});
 assert.match(html,/Main Classics/);
 assert.match(html,/Canadian Classics/);
 assert.match(html,/BongGoggles Games/);
 assert.match(html,/Wallet-linked game sessions/);
 assert.match(html,/420Wallet required for blockchain sessions only/);
 assert.doesNotMatch(html,/Games require 420Wallet/);
 for(const game of CLASSIC_ROADMAP){
  assert.ok(html.includes('href="/games/'+game.id+'" data-route="classic-game"'),game.id);
  assert.ok(html.includes('>'+game.title+'</a>'),game.title);
 }
 assert.equal((html.match(/class="games-catalogue__tile"/g)||[]).length,ALL_CLASSICS.length);
 assert.match(html,/Registry only — not yet playable/);
 assert.match(html,/Playable · 420ID/);
 assert.match(html,/Planned — not yet playable/);
 assert.doesNotMatch(html,/data-action="game-invite"/);
});
test('BC-0.2 catalogue game detail pages survive direct loads without fake start controls',()=>{
 for(const game of ALL_CLASSICS){
  const route=resolveRoute('/games/'+game.id);
  assert.equal(route.id,'classic-game');
  const html=renderApplicationShell({pathname:route.path,walletView:{connected:false,supportedNetwork:false}});
  assert.match(html,/← All Games/);
  assert.match(html,/Zero-wager game/);
  assert.match(html,/href="\/games" data-route="games"/);
  assert.match(html,/class="games-game-page__notice" role="status"/);
  assert.doesNotMatch(html,/<button[^>]*>Start game/);
  if(game.id==='checkers'){assert.match(html,/Start local game/);assert.match(html,/Online Gameplay not released/);}else assert.doesNotMatch(html,/data-ck-practice/);
  assert.doesNotMatch(html,/data-action="game-invite"/);
 }
 // BC-1.4 has a real private-session frontend, but no public Play activation.
 const cribbage=renderClassicGamePage('cribbage');
 assert.match(cribbage,/data-game-screen="intro"/);
 assert.match(cribbage,/board-cannabis-leaf\.png/);
 assert.doesNotMatch(cribbage,/leaf-board\.svg/);
 assert.match(cribbage,/BC-1\.5 · Authenticated rooms/);
 assert.match(cribbage,/not yet playable until real 420ID room activation/);
 assert.doesNotMatch(cribbage,/<button[^>]*>Start game/);
 assert.match(renderClassicGamePage('rollin-stoned'),/1, 2, 3 or 6 rows/);
 assert.equal(classicGameById('scrabble').status,'playable');
 const salad=renderClassicGamePage('scrabble');
 assert.match(salad,/Playable · 420ID/);
 assert.doesNotMatch(salad,/Planned — not yet playable|Play remains gated pending release qualification/i);
 for(const html of [renderGameCatalogue(),renderClassicsCatalogue()]){
  const tile=html.match(/<article\b[^>]*>(?:(?!<\/article>)[\s\S])*?Word Salad(?:(?!<\/article>)[\s\S])*?<\/article>/)?.[0];
  assert.ok(tile,'Word Salad catalogue tile');
  assert.match(tile,/Playable · 420ID/);
  assert.doesNotMatch(tile,/Planned — not yet playable|Play remains gated pending release qualification/i);
 }
 assert.match(renderClassicGamePage('cross-country-chaos'),/Play Cross-Country Chaos/);
 assert.match(renderClassicGamePage('cross-country-chaos'),/separate 420ID accounts/);
 assert.doesNotMatch(renderClassicGamePage('cross-country-chaos'),/pass-and-play/);
});
test('BC-0.2 preserves /classics, Cross-Country Chaos and previous unrelated entries',()=>{
 const group=CLASSIC_COLLECTIONS.find(x=>x.id==='originals');
 assert.equal(group.games[0].id,'cross-country-chaos');
 for(const id of ['rummy','asshole','potopoly','a-buds-life']){
  assert.ok(ALL_CLASSICS.some(x=>x.id===id),id);
 }
 const html=renderClassicsCatalogue();
 assert.match(html,/Classics & Canadian Classics/);
 assert.match(html,/Play Cross-Country Chaos/);
 assert.match(html,/href="\/classics\/cross-country-chaos" data-route="chaos-game"/);
 assert.match(html,/href="\/games\/cribbage" data-route="classic-game"/);
 assert.equal(resolveRoute('/classics').id,'classics');
 assert.equal(resolveRoute('/classics/cross-country-chaos').id,'chaos-game');
 assert.equal(resolveRoute('/account/games').id,'account-games');
 const accountView=renderApplicationShell({pathname:'/classics/cross-country-chaos'});
 assert.match(accountView,/420ID Account multiplayer/);
 assert.doesNotMatch(accountView,/data-chaos-start|Pass the device/);
});
test('BC-0.2 unknown and nested game slugs fail closed',()=>{
 for(const path of ['/games/unknown','/games/cribbage/move','/games/%2e%2e','/games/cribbage%2Fother']){
  assert.equal(resolveRoute(path).id,'not-found',path);
  assert.match(renderApplicationShell({pathname:path}),/Page not found/);
 }
 assert.equal(resolveRoute('/games/').id,'games');
 assert.equal(resolveRoute('/games/cribbage///').id,'classic-game');
 assert.equal(resolveRoute('/games').id,'games');
});
test('BC-0.2 Games link appears in desktop/mobile navigation; legacy account and messaging links remain',()=>{
 const html=renderApplicationShell({pathname:'/games/cribbage',walletView:null});
 const header=html.slice(0,html.indexOf('<div class="app-layout">'));
 assert.match(header,/href="\/games" data-route="games" aria-current="page"/);
 const mobile=html.slice(html.indexOf('app-nav--mobile'));
 for(const url of ['/games','/social','/messages','/notifications','/profile'])
  assert.ok(mobile.includes('href="'+url+'"'),url);
 assert.equal(navigationItems({connected:false}).find(x=>x.id==='games').access.allowed,true);
 const mainPage=renderGameCatalogue();
 assert.match(mainPage,/href="\/account\/games" data-route="account-games"/);
});
test('BC-0.2 same-origin game links work with existing no-reload navigation',()=>{
 const windowObject={location:{href:'https://bonggoggles.420integrated.org/games',origin:'https://bonggoggles.420integrated.org'},history:{pushState(_s,_n,uri){this.uri=uri;}}};
 const event={preventDefault(){this.prevented=true;},target:{closest(){return {href:'https://bonggoggles.420integrated.org/games/kaiser'};}}};
 let navigated=null;
 assert.equal(navigateWithoutReload(event,{windowObject,onNavigate:path=>{navigated=path;}}),true);
 assert.equal(navigated,'/games/kaiser');
 assert.equal(windowObject.history.uri,'/games/kaiser');
 assert.equal(event.prevented,true);
});
test('BC-0.2 wallet-based sessions remain separately protected and do not create fabricated projections',()=>{
 const guest=renderGamesHub();
 assert.match(guest,/Canadian Classics/);
 assert.match(guest,/420Wallet required for blockchain sessions only/);
 const wallet={connected:true,supportedNetwork:true};
 const user='0x'+'1'.repeat(40);
 assert.match(renderGamesRoute({walletView:wallet,viewer:user}),/Games service unavailable/);
 assert.match(renderGamesRoute({walletView:wallet,viewer:user}),/Main Classics/);
});

test('BC-2.1 canonical Labyrinth title, URL and legacy deep links',()=>{
 assert.equal(classicGameById('labyrinth-cribbage')?.title,'Labyrinth Cribbage');
 assert.equal(resolveRoute('/games/labyrinth-cribbage').gameId,'labyrinth-cribbage');
 assert.equal(resolveRoute('/games/russian-cribbage').gameId,'labyrinth-cribbage');
 assert.equal(classicGameById('russian-cribbage')?.title,'Labyrinth Cribbage');
 assert.equal(CLASSIC_ROADMAP[1].href,'/games/labyrinth-cribbage');
});

// The catalogue must use each approved, published game logo, never a source sheet.
test('Catalogue games use their own approved catalogue artwork without changing links or availability',()=>{
 const expected={
  "cribbage": "cribbage/cribbage-logo.png",
  "labyrinth-cribbage": "labyrinth-cribbage/labyrinth-cribbage-logo.png",
  "chess": "chess/chess-logo.webp",
  "scrabble": "word-salad/logo/word-salad-logo.png",
  "checkers": "checkers/checkers-logo.png",
  "backgammon": "backgammon/bonggoggles-backgammon-logo.png",
  "dominoes": "dominoes/dominoes-logo-primary.png",
  "crazy-eights": "crazy-eights/logos/crazy-eights-logo.png",
  "euchre": "euchre/logos/euchre-logo.png",
  "rollin-stoned": "rollin-stoned/logos/rollin-stoned-logo.png",
  "go-fish": "go-fish/go-fish-logo.png",
  "hearts": "hearts/hearts-logo.png",
  "go": "go/go-logo.png",
  "mahjong": "mahjong/mahjong-logo.png",
  "spades": "spades/spades-logo.png",
  "500": "500/500-logo.png",
  "canasta": "canasta/canasta-logo.png",
  "rummy": "rummy/rummy-logo.png",
  "tarabish": "tarabish/tarabish-logo.png",
  "potopoly": "potopoly/potopoly-logo.png",
  "cross-country-chaos": "cross-country-chaos/cross-country-chaos-logo.png"
};
 const tiles=renderGameCatalogue().match(/<article class="games-catalogue__tile">[\s\S]*?<\/article>/g);
 for(const game of ALL_CLASSICS){
  const link=game.id==='potopoly'?'href="/games/potopoly/"':'href="/games/'+game.id+'" data-route="classic-game"';
  const tile=tiles.find(x=>x.includes(link));
  assert.ok(tile,game.id);
  const logos=[...tile.matchAll(/<img class="gf-catalogue-logo" src="([^"]+)"/g)].map(x=>x[1]);
  assert.deepEqual(logos,Object.hasOwn(expected,game.id)?['/assets/games/'+expected[game.id]]:[],game.id);
 }
});

test('Catalogue housekeeping: three groups, additions planned, retired routes removed',()=>{
 const expected={main:['cribbage','labyrinth-cribbage','chess','scrabble','checkers','backgammon','dominoes','crazy-eights','euchre','rollin-stoned','go-fish','hearts','go','mahjong','spades','canasta','rummy','baccarat','parcheesi','battleship','othello','clue','risk'],canadian:['500','tarabish','45s','120s','hola','rook','nines','kaiser'],originals:['cross-country-chaos','asshole','potopoly','a-buds-life']};
 assert.deepEqual(Object.fromEntries(CLASSIC_COLLECTIONS.map(g=>[g.id,g.games.map(x=>x.id)])),expected);
 const html=renderGameCatalogue();
 const sections=[...html.matchAll(/<section class="games-catalogue__section" id="([^"]+)"[\s\S]*?<\/section>/g)];
 assert.deepEqual(sections.map(x=>x[1]),['main-classics','canadian-classics','other-games']);
 for(const [i,g] of Object.keys(expected).entries()){
  const links=[...sections[i][0].matchAll(/href="\/games\/([^"/]+)" data-route="classic-game"/g)].map(x=>x[1]);
  assert.deepEqual(links,expected[g].filter(id=>id!=='potopoly'));
 }
 for(const id of ['rummy','baccarat','parcheesi','battleship','othello','clue','risk','a-buds-life']){
  assert.equal(classicGameById(id).status,'planned');
  const route=resolveRoute('/games/'+id);
  assert.equal(route.id,'classic-game');assert.equal(route.requiresSession,false);
  const tile=html.match(/<article class="games-catalogue__tile">[\s\S]*?<\/article>/g).find(x=>x.includes('href="/games/'+id+'"'));
  assert.match(tile,/Planned — not yet playable/);assert.doesNotMatch(tile,/href="[^"]*\/play/);
 }
 assert.equal(classicGameById('potopoly').status,'local');assert.match(html,/Local play · no wallet/);assert.ok(html.includes('href="/games/potopoly/"'));
 for(const id of ['deux-cents','five-dice-one','five-dice-six']){assert.equal(classicGameById(id),null);assert.equal(resolveRoute('/games/'+id).id,'not-found');assert.ok(!html.includes('/games/'+id));}
 assert.equal(CLASSIC_ROADMAP.find(x=>x.id==='500').milestone,'BC-16');
 assert.equal(CLASSIC_ROADMAP.find(x=>x.id==='hola').milestone,'BC-22');
 assert.match(renderClassicGamePage('rollin-stoned'),/1, 2, 3 or 6 rows/);
 });

test('PT-10 legacy Classics catalogue identifies Potopoly local play',()=>{
 const tile=renderClassicsCatalogue().match(/<article class="ccc-game-tile"><h3>Potopoly<\/h3>[\s\S]*?<\/article>/)?.[0];assert.ok(tile);assert.match(tile,/Local play · no wallet/);assert.match(tile,/href="\/games\/potopoly"/);assert.doesNotMatch(tile,/Planned — not yet playable|Playable · 420ID/);
});

test('TB-01 Tarabish catalogue and direct launch remain planned and disabled',()=>{
 const game=classicGameById('tarabish');
 assert.equal(game.status,'planned');
 assert.equal(CLASSIC_ROADMAP.find(x=>x.id==='tarabish').collection,'canadian');
 const tile=renderGameCatalogue().match(/<article class="games-catalogue__tile">[\s\S]*?<\/article>/g).find(x=>x.includes('href="/games/tarabish"'));
 assert.ok(tile);
 assert.match(tile,/\/assets\/games\/tarabish\/tarabish-logo\.png/);
 assert.match(tile,/Planned — not yet playable/);
 assert.doesNotMatch(tile,/href="\/games\/tarabish\/(?:play|online)/);
 const html=renderClassicGamePage('tarabish',{screen:'play'});
 assert.match(html,/rules engine, computer opponents and online multiplayer are not released/);
 assert.match(html,/<button type="button" disabled aria-disabled="true"[^>]*>Play<\/button>/);
 assert.match(html,/<button type="button" disabled aria-disabled="true"[^>]*>Resume game<\/button>/);
 assert.doesNotMatch(html,/data-action="game-invite"/);
});
