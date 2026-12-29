import {Authority,VERSION} from '../engine.mjs';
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
export function metadata(seats){return seats.map((s,seat)=>({seat,username:s.username,avatar:s.avatar}))}
export function validatedMetadata(seats,n){if(!Array.isArray(seats)||seats.length!==n)throw Error('Invalid player count');return seats.map(s=>{const username=typeof s.username==='string'?s.username.trim():'';if(!username||Array.from(username).length>32||!validAvatar(s.avatar)||s.confirmed!==true)throw Error('Confirm every player name and avatar');return {username,avatar:s.avatar}})}
// Only the local trusted controller owns an Authority. The UI consumes seat projections.
export class LocalTable {
 #authority;#serial=0;#viewer=null;#players;
 constructor(config,seats,{authorityFactory=(settings)=>new Authority(settings),id=globalThis.crypto.randomUUID()}={}){this.#players=validatedMetadata(seats,config.playerCount);this.#authority=authorityFactory({matchId:id,variant:config.variant,mode:'local',playerCount:config.playerCount,config:config.match,avatars:this.#players.map(s=>s.avatar)});this.#authority.start(this.#id());}
 #id(){return 'table-'+(++this.#serial)}
 get players(){return metadata(this.#players)}
 get viewer(){return this.#viewer}
 public(){return this.#authority.publicState()}
 handoff(){this.#viewer=null}
 reveal(seat){const p=this.public();if(p.status!=='active'||seat!==p.turn)throw Error('Only the active player may reveal their hand');this.#viewer=seat;return this.view()}
 view(){return this.#viewer===null?null:this.#authority.seatState(this.#viewer)}
 command(action){const p=this.public();if(this.#viewer===null||p.turn!==this.#viewer)throw Error('Reveal the active hand first');const {type,...payload}=action;if(!['DRAW_STOCK','DRAW_DISCARD','MELD','LAY_OFF','DISCARD'].includes(type))throw Error('Invalid tabletop command');const r=this.#authority.apply(this.#viewer,{version:VERSION,matchId:p.matchId,commandId:this.#id(),expectedRevision:p.revision,type,payload});const next=this.public();if(next.turn!==this.#viewer||next.status!=='active')this.handoff();return r}
 next(){if(this.public().status!=='hand_complete')throw Error('Hand not complete');this.#authority.nextHand(this.#id());this.handoff()}
}
export const INVENTORY=Object.freeze({avatars:RUMMY_AVATARS.length,backs:RUMMY_BACKS.length,tables:RUMMY_TABLES.length});
