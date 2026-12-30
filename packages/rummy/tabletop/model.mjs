import {LEVELS,observation,legalChoice,viableActions} from '../ai.mjs';
import {Authority,VERSION,transcript,secureShuffle,assertConservation} from '../engine.mjs';
import {RUMMY_AVATARS,RUMMY_BACKS,RUMMY_TABLES,rummyAvatarPath,rummyBackPath,rummyTablePath,rummyCardPath,rummyArt} from './art.js';
export const TABLES=Object.freeze(['green','red','brown','orange']);
export const PREF_KEY='bonggoggles.rummy.cosmetics.v1';
export const defaults=()=>({avatar:'avatar-01',back:0,table:'green'});
export const avatarId=i=>'avatar-'+String(i+1).padStart(2,'0');
export const validAvatar=id=>typeof id==='string'&&/^avatar-(0[1-9]|1[0-9]|2[0-5])$/.test(id);
export function validPreferences(p){return p&&validAvatar(p.avatar)&&Number.isInteger(p.back)&&p.back>=0&&p.back<RUMMY_BACKS.length&&TABLES.includes(p.table)}
export function readPreferences(storage,seat=0){try{const p=JSON.parse(storage.getItem(PREF_KEY+':'+seat));return validPreferences(p)?{avatar:p.avatar,back:p.back,table:p.table}:defaults()}catch{return defaults()}}
export function savePreferences(storage,seat,p){if(!validPreferences(p))throw Error('Invalid cosmetic preference');try{storage.setItem(PREF_KEY+':'+seat,JSON.stringify({avatar:p.avatar,back:p.back,table:p.table}));return true}catch{return false}}
export function avatarPath(id){if(!validAvatar(id))throw Error('Invalid avatar');return rummyAvatarPath(Number(id.slice(7)))}
export const backPath=rummyBackPath,tablePath=rummyTablePath;
export function cardPath(id){if(id==='joker-red'||id==='joker-black')return rummyArt(id+'.png');if(typeof id!=='string')throw Error('Invalid card');const [s,r,...extra]=id.split('-');if(extra.length)throw Error('Invalid card');return rummyCardPath(s,r)}
const ranks=['a','2','3','4','5','6','7','8','9','10','j','q','k'],suits=['clubs','diamonds','hearts','spades'];
export function cardLabel(id){if(id.startsWith('joker-'))return id.endsWith('red')?'Red joker':'Black joker';const [s,r]=id.split('-');return ({a:'Ace',j:'Jack',q:'Queen',k:'King'}[r]??r)+' of '+s}
function values(id){if(id.startsWith('joker-'))return [13,id.endsWith('red')?4:5];const [s,r]=id.split('-');return [ranks.indexOf(r),suits.indexOf(s)]}
export function sortCards(cards,mode){if(!['rank','suit'].includes(mode))throw Error('Invalid sort');return [...cards].sort((a,b)=>{const x=values(a),y=values(b);return mode==='rank'?x[0]-y[0]||x[1]-y[1]:x[1]-y[1]||x[0]-y[0]})}
export function moveCard(order,id,target){if(!order.includes(id)||!order.includes(target))throw Error('Invalid hand reorder');const a=[...order],at=a.indexOf(target);a.splice(a.indexOf(id),1);a.splice(at,0,id);return a}
export function reconcileOrder(order,hand){return [...order.filter(id=>hand.includes(id)),...hand.filter(id=>!order.includes(id))]}
export function matchingActions(actions,type,selected,meldId){const set=new Set(selected);return actions.filter(a=>a.type===type&&(meldId===undefined||a.meldId===meldId)&&(type==='DISCARD'?set.size===1&&set.has(a.cardId):a.cards&&a.cards.length===set.size&&a.cards.every(c=>set.has(c.id))))}
export function metadata(seats){return seats.map((s,seat)=>({seat,username:s.username,avatar:s.avatar,level:s.level??'human'}))}
export function validatedMetadata(seats,n){if(!Array.isArray(seats)||seats.length!==n)throw Error('Invalid player count');return seats.map(s=>{const username=typeof s.username==='string'?s.username.trim():'';if(!username||Array.from(username).length>32||!validAvatar(s.avatar)||s.confirmed!==true)throw Error('Confirm every player name and avatar');const level=s.level??'human';if(level!=='human'&&!LEVELS.includes(level))throw Error('Invalid computer level');return {username,avatar:s.avatar,level}})}
// Only the local trusted controller owns an Authority. The UI consumes seat projections.
export class LocalTable {
 #authority;#serial=0;#viewer=null;#players;#history=[];
 constructor(config,seats,{authorityFactory=(settings)=>new Authority(settings),id=globalThis.crypto.randomUUID(),restore=null}={}){if(restore){this.#restore(restore);return}const used=new Set(seats.filter(s=>(s.level??'human')==='human').map(s=>s.avatar));const assigned=seats.map((s,i)=>{if((s.level??'human')==='human')return s;const avatar=Array.from({length:25},(_,j)=>avatarId(j)).find(a=>!used.has(a));used.add(avatar);return {username:'Computer '+(i+1)+' ('+s.level+')',avatar,confirmed:true,level:s.level}});this.#players=validatedMetadata(assigned,config.playerCount);if(!this.#players.some(s=>s.level==='human'))throw Error('At least one human seat required');this.#authority=authorityFactory({matchId:id,variant:config.variant,mode:'local',playerCount:config.playerCount,config:config.match,avatars:this.#players.map(s=>s.avatar)});this.#authority.start(this.#id());this.#resetHistory();}
 static restore(data){return new LocalTable(null,null,{restore:data})}
 snapshot(){return {players:this.players,transcript:transcript(this.#authority.privateState())}}
 #restore(data){
 const t=data.transcript;if(!t||t.settings?.mode!=='local'||!Array.isArray(t.records)||!t.records.length||t.records.length>100000)throw Error('Invalid local transcript');
 const players=validatedMetadata(data.players.map((s,i)=>{if(s.seat!==i)throw Error('Invalid seat');return {...s,confirmed:true}}),t.settings.playerCount);
 if(!players.some(s=>s.level==='human')||JSON.stringify(players.map(s=>s.avatar))!==JSON.stringify(t.settings.avatars))throw Error('Invalid player metadata');
 this.#players=players;let replaying=true,permutation=null;this.#authority=new Authority(t.settings,{testShuffle:tail=>{if(!replaying)return secureShuffle(tail);if(!Array.isArray(permutation))throw Error('Missing recycle permutation');return [...permutation]}});
 let last=0;
 for(const r of t.records){
 const p=this.public(),e=r.envelope,seq=Number(e?.commandId?.slice(6));if(!/^table-[1-9]\d*$/.test(e?.commandId??'')||!Number.isSafeInteger(seq)||seq<=last||r.revision!==p.revision+1||e.expectedRevision!==p.revision||e.version!==VERSION||r.nowMs!==0)throw Error('Invalid command sequence');
 if(!['START','NEXT_HAND','DRAW_STOCK','DRAW_DISCARD','MELD','LAY_OFF','DISCARD'].includes(e.type))throw Error('Invalid local command');
 if(e.type==='START'||e.type==='NEXT_HAND'){if(r.actor!==null)throw Error('Invalid host command')}else{const v=this.#authority.seatState(r.actor);if(!legalChoice(viableActions(v),{type:e.type,...e.payload}))throw Error('Invalid saved move')}
 permutation=r.recyclePermutation;const receipt=this.#authority.apply(r.actor,e,r.nowMs);if(receipt.revision!==r.revision)throw Error('Invalid replay revision');last=seq;
 if(e.type==='START'||e.type==='NEXT_HAND')this.#resetHistory();else this.#observe(p,r.actor,e.type,e.payload);
 }
 replaying=false;this.#serial=last;assertConservation(this.#authority.privateState());
 if(!['active','hand_complete','complete'].includes(this.public().status))throw Error('Invalid saved match status');
 if(this.public().status==='active'&&!viableActions(this.#authority.seatState(this.public().turn)).length)throw Error('Saved turn has no legal continuation');
 // Re-encode the entire transcript: rejects malformed fields, fake recycle
 // permutations, noncanonical commands and duplicate/reordered records.
 const canonical=x=>JSON.stringify(x===null||typeof x!=='object'?x:Array.isArray(x)?x.map(v=>JSON.parse(canonical(v))):Object.fromEntries(Object.keys(x).sort().map(k=>[k,JSON.parse(canonical(x[k]))])));
 if(canonical(transcript(this.#authority.privateState()))!==canonical(t))throw Error('Noncanonical transcript');
 }
 #id(){return 'table-'+(++this.#serial)}
#resetHistory(){const p=this.public();this.#history=p.discardTop?[{kind:'reveal',seat:p.dealer,cards:[p.discardTop]}]:[]}
 get players(){return metadata(this.#players)}
 get singleHumanSeat(){const seats=this.#players.map((s,i)=>s.level==='human'?i:-1).filter(i=>i>=0);return seats.length===1?seats[0]:null}
 get viewer(){return this.public().status==='active'?(this.singleHumanSeat??this.#viewer):null}
 public(){return this.#authority.publicState()}
 handoff(){this.#viewer=null}
 reveal(seat){const p=this.public();if(p.status!=='active'||seat!==p.turn||this.#players[seat].level!=='human')throw Error('Only the active player may reveal their hand');this.#viewer=seat;return this.view()}
 view(){const viewer=this.viewer;if(viewer===null)return null;const v=this.#authority.seatState(viewer);return {...v,legalActions:v.turn===viewer?viableActions(v):[]}}
 computerObservation(){const p=this.public();if(p.status!=='active'||this.#players[p.turn].level==='human')return null;return observation(this.#authority.seatState(p.turn),this.#history)}
 computerCommand(action,revision){const p=this.public(),o=this.computerObservation();if(!o||p.revision!==revision||!legalChoice(viableActions(o),action))throw Error('Stale or illegal computer move');return this.#apply(p.turn,action)}
 command(action){const p=this.public(),viewer=this.viewer;if(viewer===null||p.turn!==viewer||p.status!=='active')throw Error('Not your turn');if(!legalChoice(this.view().legalActions,action))throw Error('ILLEGAL_ACTION');return this.#apply(viewer,action)}
 #apply(actor,action){const p=this.public();const {type,...payload}=action;if(!['DRAW_STOCK','DRAW_DISCARD','MELD','LAY_OFF','DISCARD'].includes(type))throw Error('Invalid tabletop command');const r=this.#authority.apply(actor,{version:VERSION,matchId:p.matchId,commandId:this.#id(),expectedRevision:p.revision,type,payload});this.#observe(p,actor,type,payload);const next=this.public();if(next.turn!==this.#viewer||next.status!=='active')this.handoff();return r}
 #observe(p,actor,type,payload){const next=this.public();if(next.recycles>p.recycles)this.#history.push({kind:'recycle',seat:actor,cards:[]});if(type==='DRAW_DISCARD')this.#history.push({kind:'take',seat:actor,cards:[p.discardTop]});if(type==='DISCARD')this.#history.push({kind:'discard',seat:actor,cards:[payload.cardId]});if(type==='MELD'||type==='LAY_OFF')this.#history.push({kind:'meld',seat:actor,cards:payload.cards.map(c=>c.id)});}
 next(){if(this.public().status!=='hand_complete')throw Error('Hand not complete');this.#authority.nextHand(this.#id());this.#resetHistory();this.handoff()}
}
export const INVENTORY=Object.freeze({avatars:RUMMY_AVATARS.length,backs:RUMMY_BACKS.length,tables:RUMMY_TABLES.length});
