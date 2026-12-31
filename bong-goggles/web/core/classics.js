import {FF_LOCAL_ENABLED,FF_ONLINE_ENABLED} from './forty-fives-release.js';
import {RUMMY_LOCAL_ENABLED} from './rummy-release.js';
import {TB_LOCAL_ENABLED,TB_LOCAL_ONLY} from './tarabish-release.js';
const item=(id,title,players,status='planned',description='')=>Object.freeze({id,title,players,status,description});
export const CLASSIC_COLLECTIONS=Object.freeze([
 Object.freeze({id:'main',title:'Main Classics',games:Object.freeze([
  item('cribbage','Cribbage','2 or 4','registry','Canonical two-player session registry only; interactive ruleset not enabled.'),
  item('labyrinth-cribbage','Labyrinth Cribbage','2–4','playable','325 points; six-card hands; partnerships default; developer-authorized release.'),
  item('chess','Chess','2','playable','Orthodox chess; 420ID, human or computer opponents.'),
  item('scrabble','Word Salad','2–4','playable','Six board sizes, cannabis vocabulary bonuses and original premium squares.'),
  item('checkers','Checkers','2','registry','Standard North American Checkers; custom artwork and authenticated room foundation; gameplay not released.'),
  item('backgammon','Backgammon','2','registry','Standard two-player Backgammon; dedicated foundation, gameplay not released.'),
  item('dominoes','Dominoes','2–4','registry','Canonical two-player session registry only.'),
  item('crazy-eights','Crazy Eights','2–4'),
  item('euchre','Euchre','4'),
  item('rollin-stoned','Rollin’ Stoned','2–4','planned','Five-dice scoring: 1, 2, 3 or 6 rows.'),
  item('go-fish','Go Fish','2–4','playable','Wallet-free play.'),
  item('hearts','Hearts','4','planned','Standard four-player Hearts; local gameplay preview.'),
  item('go','Go','2','playable','Traditional 19×19 Japanese Go; wallet-free computer play, authenticated online play when enabled.'),
  item('mahjong','Four-Player Mahjong','4','playable','Three computer opponents (Easy, Medium, Hard) or four human seats; no wallet or account required.'),
  item('spades','Spades','4','playable','Play against three computer opponents (Easy, Medium, Hard). Wallet-free local matches are automatically saved.'),
  item('canasta','Canasta','2–4','local','Classic Canasta for two, three or four local seats; computer opponents, saved matches, no account or wallet.'),
  item('rummy','Rummy','2–4',RUMMY_LOCAL_ENABLED?'local':'planned',RUMMY_LOCAL_ENABLED?'Classic and Joker Rummy for two to four players, computer opponents, saved matches; no account or wallet. Online multiplayer deferred.':''),
  item('baccarat','Baccarat','2–8','planned','Traditional baccarat card comparison; zero-wager play.'),
  item('parcheesi','Parcheesi','2–4','planned','Race pawns around the board and return them home.'),
  item('battleship','Battleship','2','planned','Hidden fleets, grid coordinates and tactical deduction.'),
  item('othello','Othello','2','planned','Reversi-style disc placement and flipping.'),
  item('clue','Clue','2–6','planned','A cannabis-themed murder mystery: solve the suspect, location and evidence.'),
  item('risk','Risk','2–6','planned','Territory conquest, alliances and strategic battles.')
 ])}),
 Object.freeze({id:'canadian',title:'Canadian Classics',games:Object.freeze([
  item('500','500 — Cinq Cent','4','playable','Québécois partnership 500: local computer or four-seat play, no wallet required.'),
  item('tarabish','Tarabish','4',TB_LOCAL_ENABLED?'local':'planned',TB_LOCAL_ENABLED?(TB_LOCAL_ONLY?'Cape Breton partnership Tarabish; play with three computer players. No account, wallet or wagers. Online multiplayer deferred.':'Cape Breton partnership Tarabish; local computer opponents or four-seat online tables. Local: no account; online: existing 420ID. No wallet or wagers.'):'Cape Breton partnership card tradition.'),
  item('45s','Forty-Fives (45s)','2, 3, 4, 5, 6, 8 or 10',FF_LOCAL_ENABLED?'local':'planned',FF_LOCAL_ENABLED?(FF_ONLINE_ENABLED?'Maritime trick-taking with computer opponents, house rules, saved matches and authenticated online tables. Local: no account; online: 420ID. No wallet or wagers.':'Maritime trick-taking with computer opponents, house rules and saved matches. No account or wallet. Online multiplayer deferred.'):'Maritime trick-taking tradition; selectable local rules planned.'),
  item('120s','120s','4','planned','Newfoundland tradition; variant rules to be specified.'),
  item('hola','Hola','2 or 4','planned','Ukrainian-Canadian Prairie card tradition.'),
  item('rook','Rook','4','planned','Traditional numbered-deck partnership game.'),
  item('nines','Nines','3–4','planned','Also called Le Neuf; regional trick-taking game.'),
  item('kaiser','Kaiser','4', 'planned','Saskatchewan partnership trick-taking.')
 ])}),
 Object.freeze({id:'originals',title:'BongGoggles Games',games:Object.freeze([
  item('cross-country-chaos','Cross-Country Chaos','2–4','account','Three regional races, one champion. Separate 420ID accounts.'),
  item('asshole','Asshole','4','planned','Four-player climbing/shedding game with President and Asshole exchanges.'),
  item('potopoly','Potopoly','2–6','local','Original property and trading board game. Classic or Quick Hit, two to six local seats, computer opponents and saved matches; no account or wallet.'),
  item('a-buds-life',"A Bud's Life",'2–6','planned','An original cannabis-themed life journey board game.')
 ])})
]);
export const ALL_CLASSICS=Object.freeze(CLASSIC_COLLECTIONS.flatMap(c=>c.games));

// Stable historical milestone identifiers: retired BC-21 is never reassigned.
const ROADMAP_IDS=Object.freeze([["cribbage","BC-1"],["labyrinth-cribbage","BC-2"],["chess","BC-3"],["scrabble","BC-4"],["checkers","BC-5"],["backgammon","BC-6"],["dominoes","BC-7"],["crazy-eights","BC-8"],["euchre","BC-9"],["rollin-stoned","BC-10"],["go-fish","BC-11"],["hearts","BC-12"],["go","BC-13"],["mahjong","BC-14"],["spades","BC-15"],["500","BC-16"],["canasta","BC-17"],["tarabish","BC-18"],["45s","BC-19"],["120s","BC-20"],["hola","BC-22"],["rook","BC-23"],["nines","BC-24"],["kaiser","BC-25"]]);
const BY_ID=new Map(ALL_CLASSICS.map(game=>[game.id,game]));
const COLLECTION_BY_ID=new Map(CLASSIC_COLLECTIONS.flatMap(c=>c.games.map(game=>[game.id,c.id])));
if(BY_ID.size!==ALL_CLASSICS.length||ROADMAP_IDS.length!==24||
   new Set(ROADMAP_IDS.map(([id])=>id)).size!==24||ROADMAP_IDS.some(([id])=>!BY_ID.has(id)))
 throw new Error('Invalid BongGoggles Classics catalogue');
export const CLASSIC_ROADMAP=Object.freeze(ROADMAP_IDS.map(([id,milestone])=>
 Object.freeze({...BY_ID.get(id),milestone,collection:COLLECTION_BY_ID.get(id),href:'/games/'+id})));
export function classicGameById(id){return typeof id==='string'?BY_ID.get(({'russian-cribbage':'labyrinth-cribbage',yahtzee:'rollin-stoned'})[id]??id)??null:null;}

export function effectiveClassicGame(game,backgammonEnabled=false){
 return game.id==='backgammon'&&backgammonEnabled===true?Object.freeze({...game,status:'playable',description:'Two-player Backgammon; authenticated human and computer opponents, single games and point matches.'}):game;
}
