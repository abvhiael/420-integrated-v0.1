// Canonical CA-01 profile. CA-02 engines consume this immutable version.
const data={
  "id": "classic-canasta",
  "version": "1.0.0",
  "source": "https://www.pagat.com/rummy/canasta.html",
  "defaultPlayers": 4,
  "deck": {
    "packs": 2,
    "suits": [
      "clubs",
      "diamonds",
      "hearts",
      "spades"
    ],
    "ranks": [
      "a",
      "2",
      "3",
      "4",
      "5",
      "6",
      "7",
      "8",
      "9",
      "10",
      "j",
      "q",
      "k"
    ],
    "jokersPerPack": 2,
    "total": 108,
    "idFormat": "pack:suit:rank or pack:joker:index",
    "firstDealer": "secure random",
    "dealerRotation": "clockwise",
    "deal": "one at a time starting left of dealer"
  },
  "profiles": {
    "2": {
      "hand": 15,
      "draw": 2,
      "discard": 1,
      "canastasToGoOut": 2,
      "target": 5000,
      "teams": "individual"
    },
    "3": {
      "hand": 13,
      "draw": 2,
      "discard": 1,
      "canastasToGoOut": 1,
      "target": 7500,
      "teams": "temporary partnership, individual totals"
    },
    "4": {
      "hand": 11,
      "draw": 1,
      "discard": 1,
      "canastasToGoOut": 1,
      "target": 5000,
      "teams": "opposite seats 0+2 and 1+3"
    }
  },
  "points": {
    "2": 20,
    "3": 5,
    "4": 5,
    "5": 5,
    "6": 5,
    "7": 5,
    "8": 10,
    "9": 10,
    "10": 10,
    "a": 20,
    "j": 10,
    "q": 10,
    "k": 10,
    "joker": 50
  },
  "opening": [
    {
      "min": null,
      "max": -1,
      "points": 15
    },
    {
      "min": 0,
      "max": 1499,
      "points": 50
    },
    {
      "min": 1500,
      "max": 2999,
      "points": 90
    },
    {
      "min": 3000,
      "max": null,
      "points": 120
    }
  ],
  "meld": {
    "naturalRanks": [
      "4",
      "5",
      "6",
      "7",
      "8",
      "9",
      "10",
      "j",
      "q",
      "k",
      "a"
    ],
    "wildRanks": [
      "2",
      "joker"
    ],
    "minCards": 3,
    "minNatural": 2,
    "maxWild": 3,
    "canastaSize": 7,
    "onePerRankPerSide": true,
    "extendCompleted": true,
    "allowSequences": false,
    "allowWildOnly": false
  },
  "bonuses": {
    "natural": 500,
    "mixed": 300,
    "out": 100,
    "concealedExtra": 100,
    "redThree": 100,
    "allRedThrees": 800
  },
  "policies": {
    "initialDiscard": "Turn cards until natural or black three; buried initial red threes or wilds freeze globally; initial black three blocks while on top.",
    "redThree": "Expose all dealt/drawn red threes and replace recursively from stock; captured red threes exposed without replacement. No opening count or ordinary card value.",
    "blackThree": "Blocks while top only; may meld three or four natural black threes solely when going out.",
    "opening": "Sum only cards actually melded from hand and qualifying top discard; no bonus or buried card. Concealed stock-draw exit can waive minimum only if all exit requirements satisfied.",
    "capture": "Top must be natural. Frozen if unopened or pile contains wild or initial red three; requires two natural matches from hand. Unfrozen allows natural pair, natural+wild, or legal existing meld extension. Validate before transferring remainder; reject one-card hand taking one-card pile. Preserve wild cap.",
    "turn": "Draw stock or capture; optional melds; discard one unless legal go-out by melding all cards. Retain at least one card after discard unless allowed to go out.",
    "permission": "Optional only immediately after drawing/capture before additional melds. Must be able to go out. Yes requires exit, no forbids exit this turn; no partner means unavailable.",
    "concealed": "Player has not previously melded, does not extend partner melds, creates own complete canasta and exits; red threes do not disqualify. Capture permitted but normal opening threshold applies.",
    "stockExhaustion": "No reshuffle. When stock empty, capture mandatory if unfrozen and top matches existing legal meld, otherwise may capture if eligible or end by choosing empty stock. In draw-two profiles accept one available non-red card as full draw; if only red threes drawn and no replacement, expose and end without meld/discard.",
    "threePlayer": "First successful capture identifies solo seat and other two become partners; if go-out before capture, exiting seat is solo; if stock ends before either, score separately. Before partnership each plays alone. On formation combine equal rank melds, but reject capture if merged wild cap would be exceeded; for go-out before capture, any excess wild conflict resolved by keeping existing individual melds separately for settlement (digital rule). Partner who opens first uses own total; if either already opened combined side is open. Each partner gets full shared meld and canasta bonuses less combined unplayed cards, plus own red-three bonuses; only solo can go out before formation; after formation award going-out bonus to both partners if either exits.",
    "scoring": "Meld face value plus each canasta bonus once, going-out and red-three bonuses, minus unplayed face value. Red-three bonus sign negative if relevant side never melded; all four = ±800. Red threes not separately counted as cards. Negative cumulative scores allowed.",
    "termination": "After settlement, if any total reaches target, highest total wins; equal highest totals at or above target declared joint winners (digital tie). No further actions after terminal state.",
    "digital": "Atomic rejection, no physical table penalties; no wallet, wagers or rewards. Trusted secure shuffle only, unique card IDs, conceal other hands and stock order."
  }
};
const freeze=x=>{if(x&&typeof x==='object'){Object.values(x).forEach(freeze);Object.freeze(x);}return x;};
export const CANASTA_RULES=freeze(data);
export const canastaOpeningMinimum=score=>{if(!Number.isSafeInteger(score))throw new TypeError('Invalid score');return CANASTA_RULES.opening.find(r=>(r.min===null||score>=r.min)&&(r.max===null||score<=r.max)).points;};
export function canastaDeck(){const d=CANASTA_RULES.deck;return Array.from({length:d.packs},(_,p)=>[...d.suits.flatMap(s=>d.ranks.map(r=>({id:p+':'+s+':'+r,suit:s,rank:r,art:s+'-'+r+'.png'}))),...Array.from({length:d.jokersPerPack},(_,j)=>({id:p+':joker:'+j,suit:null,rank:'joker',art:j?'joker-botanical.png':'joker-jester.png'}))]).flat();}
export function canastaRulesHTML(){const r=CANASTA_RULES;return '<article class="canasta-rules"><h2>Classic Canasta '+r.version+'</h2><p>Two standard packs plus four jokers; '+r.deck.total+' physical cards.</p><table><thead><tr><th>Players</th><th>Deal</th><th>Draw</th><th>Canastas to exit</th><th>Target</th></tr></thead><tbody>'+Object.entries(r.profiles).map(([n,p])=>'<tr><td>'+n+'</td><td>'+p.hand+'</td><td>'+p.draw+'</td><td>'+p.canastasToGoOut+'</td><td>'+p.target+'</td></tr>').join('')+'</tbody></table><h3>Opening minimum</h3><ul>'+r.opening.map(x=>'<li>'+ (x.min===null?'Negative':x.max===null?x.min+' or higher':x.min+'–'+x.max)+': '+x.points+'</li>').join('')+'</ul><h3>Card points</h3><p>'+Object.entries(r.points).map(([k,v])=>k.toUpperCase()+': '+v).join(' · ')+'</p><h3>Bonuses</h3><p>'+Object.entries(r.bonuses).map(([k,v])=>k+': '+v).join(' · ')+'</p><h3>Melds</h3><p>At least '+r.meld.minCards+' cards, '+r.meld.minNatural+' natural cards and at most '+r.meld.maxWild+' wild cards. Seven cards make a canasta. No sequences or wild-only melds.</p>'+Object.entries(r.policies).map(([k,v])=>'<h3>'+k+'</h3><p>'+v+'</p>').join('')+'<p><a href="'+r.source+'">Classic rules reference</a></p></article>';}
export function renderCanastaFoundation(screen='intro'){const nav='<nav><a href="/games" data-route="games">All games</a> · <a href="/games/canasta" data-route="classic-game">Canasta overview</a> · <a href="/games/canasta/rules" data-route="classic-game">Rules</a> · <a href="/games/canasta/rules-print.html">Printable rules</a></nav>';const status='<p role="status">Planned — not yet playable. Gameplay and authenticated history are not released.</p>';return '<section class="games-game-page" data-game-screen="'+(['intro','play','rules','history','table','setup','results','rematch'].includes(screen)?screen:'intro')+'">'+nav+'<img class="gf-catalogue-logo" src="/assets/games/canasta/canasta-logo.png" alt="Canasta"><h1>Canasta</h1>'+status+(screen==='rules'?canastaRulesHTML():screen==='intro'?'<p>Classic Canasta for two, three or four players. Wallet-free local play is planned.</p><details><summary>Rules</summary>'+canastaRulesHTML()+'</details>':'')+'</section>';}
