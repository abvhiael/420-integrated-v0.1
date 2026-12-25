const item=(id,title,players,status='planned',description='')=>Object.freeze({id,title,players,status,description});
export const CLASSIC_COLLECTIONS=Object.freeze([
 Object.freeze({id:'canadian',title:'Canadian Classics',games:Object.freeze([
  item('kaiser','Kaiser','4', 'planned','Saskatchewan partnership trick-taking.'),
  item('tarabish','Tarabish','4','planned','Cape Breton partnership card tradition.'),
  item('45s','Forty-Fives (45s)','2–4','planned','Maritime trick-taking tradition; selectable local rules planned.'),
  item('120s','120s','4','planned','Newfoundland tradition; variant rules to be specified.'),
  item('deux-cents','Deux Cents (200)','4','planned','Quebec and New Brunswick partnership card game.'),
  item('hola','Hola','2 or 4','planned','Ukrainian-Canadian Prairie card tradition.'),
  item('rook','Rook','4','planned','Traditional numbered-deck partnership game.'),
  item('nines','Nines','3–4','planned','Also called Le Neuf; regional trick-taking game.'),
  item('cross-country-chaos','Cross-Country Chaos','2–4','account','Three regional races, one champion. Separate 420ID accounts.')
 ])}),
 Object.freeze({id:'cards',title:'Card Games',games:Object.freeze([
  item('cribbage','Cribbage','2 or 4','registry','Canonical two-player session registry only; interactive ruleset not enabled.'),
  item('labyrinth-cribbage','Labyrinth Cribbage','2–4','playable','325 points; six-card hands; partnerships default; developer-authorized release.'),
  item('crazy-eights','Crazy Eights','2–4'),
  item('euchre','Euchre','4'),
  item('go-fish','Go Fish','2–4','playable','Wallet-free play.'),
  item('hearts','Hearts','4','planned','Standard four-player Hearts; local gameplay preview.'),
  item('spades','Spades','4','playable','Play against three computer opponents (Easy, Medium, Hard). Wallet-free local matches are automatically saved.'),
  item('500','500','3–4'),
  item('canasta','Canasta','2–4'),
  item('rummy','Rummy','2–4'),
  item('asshole','Asshole','4','planned','Four-player climbing/shedding game with President and Asshole exchanges.')
 ])}),
 Object.freeze({id:'board',title:'Boards & Tiles',games:Object.freeze([
  item('chess','Chess','2','playable','Orthodox chess; 420ID, human or computer opponents.'),
  item('scrabble','Word Salad','2–4','playable','Six board sizes, cannabis vocabulary bonuses and original premium squares.'),
  item('checkers','Checkers','2','registry','Standard North American Checkers; custom artwork and authenticated room foundation; gameplay not released.'),
  item('backgammon','Backgammon','2','registry','Standard two-player Backgammon; dedicated foundation, gameplay not released.'),
  item('dominoes','Dominoes','2–4','registry','Canonical two-player session registry only.'),
  item('go','Go','2','playable','Traditional 19×19 Japanese Go; wallet-free computer play, authenticated online play when enabled.'),
  item('mahjong','Four-Player Mahjong','4','playable','Three computer opponents (Easy, Medium, Hard) or four human seats; no wallet or account required.')
 ])}),
 Object.freeze({id:'dice',title:'Dice Games',games:Object.freeze([
  item('rollin-stoned','Rollin’ Stoned','2–4','planned','Five-dice scoring: 1, 2, 3 or 6 rows.'),
  item('five-dice-one','Five-Dice Scoring — Single Row','2–4','planned','Single-column scorecard.'),
  item('five-dice-six','Five-Dice Scoring — Six Rows','2–4','planned','Six-row variation; scoring to be agreed before implementation.')
 ])})
]);
export const ALL_CLASSICS=Object.freeze(CLASSIC_COLLECTIONS.flatMap(c=>c.games));

const ROADMAP_IDS=Object.freeze(["cribbage","labyrinth-cribbage","chess","scrabble","checkers","backgammon","dominoes","crazy-eights","euchre","rollin-stoned","go-fish","hearts","go","mahjong","spades","500","canasta","tarabish","45s","120s","deux-cents","hola","rook","nines","kaiser"]);
const BY_ID=new Map(ALL_CLASSICS.map(game=>[game.id,game]));
if(BY_ID.size!==ALL_CLASSICS.length||ROADMAP_IDS.length!==25||
   new Set(ROADMAP_IDS).size!==25||ROADMAP_IDS.some(id=>!BY_ID.has(id)))
 throw new Error('Invalid BongGoggles Classics catalogue');
export const CLASSIC_ROADMAP=Object.freeze(ROADMAP_IDS.map((id,index)=>
 Object.freeze({...BY_ID.get(id),milestone:'BC-'+(index+1),
 collection:index<17?'main':'canadian',href:'/games/'+id})));
export function classicGameById(id){return typeof id==='string'?BY_ID.get(({'russian-cribbage':'labyrinth-cribbage',yahtzee:'rollin-stoned'})[id]??id)??null:null;}

export function effectiveClassicGame(game,backgammonEnabled=false){
 return game.id==='backgammon'&&backgammonEnabled===true?Object.freeze({...game,status:'playable',description:'Two-player Backgammon; authenticated human and computer opponents, single games and point matches.'}):game;
}
