import {isSubjectID} from './account-social.js';
const integer=(v,min,max)=>Number.isSafeInteger(v)&&v>=min&&v<=max;
const outcomes=['PLAYER','BANKER','TIE'],ranks=['A','2','3','4','5','6','7','8','9','10','J','Q','K'],suits=['C','D','H','S'];
const keys=(x,allowed)=>x&&typeof x==='object'&&!Array.isArray(x)&&Object.keys(x).every(k=>allowed.includes(k));
const card=c=>keys(c,['rank','suit'])&&ranks.includes(c.rank)&&suits.includes(c.suit);
const points=cs=>cs.reduce((n,c)=>n+Math.min(ranks.indexOf(c.rank)+1,10)%10,0)%10;
export function normalizeTable(t,viewer){
 if(!keys(t,['id','host','visibility','capacity','revision','round','phase','deadlineMs','serverTimeMs','seats','seat','generation','remaining','last','walletRequired','invited','settledAtMs'])||!isSubjectID(t.id)||!isSubjectID(t.host)||!['public','private'].includes(t.visibility)||t.walletRequired!==false||typeof t.invited!=='boolean'||!integer(t.capacity,1,7)||!integer(t.revision,1,Number.MAX_SAFE_INTEGER)||!integer(t.round,0,Number.MAX_SAFE_INTEGER)||!['LOBBY','OPEN','SETTLED','CLOSED'].includes(t.phase)||!integer(t.serverTimeMs,1,Number.MAX_SAFE_INTEGER)||!integer(t.deadlineMs,0,Number.MAX_SAFE_INTEGER)||!integer(t.generation,1,Number.MAX_SAFE_INTEGER)||!integer(t.remaining,0,416)||!integer(t.seat,-1,t.capacity-1)||!Array.isArray(t.seats)||t.seats.length<1||t.seats.length>t.capacity)return null;
 if((t.phase==='OPEN')!==(t.deadlineMs>0)||t.seat!==t.seats.findIndex(s=>s?.subject===viewer)||!t.seats.some(s=>s?.subject===t.host)||new Set(t.seats.map(s=>s?.subject)).size!==t.seats.length)return null;
 for(let i=0;i<t.seats.length;i++){const s=t.seats[i],own=i===t.seat;
 if(!keys(s,own?['seat','subject','connected','ready','avatar','displayName','balanceMinor','stakeMinor','selection']:['seat','subject','connected','ready','avatar','displayName'])||s.seat!==i||!isSubjectID(s.subject)||typeof s.connected!=='boolean'||typeof s.ready!=='boolean'||!integer(s.avatar,1,25)||typeof s.displayName!=='string'||s.displayName.length>320)return null;
 if(own&&(!integer(s.balanceMinor,0,9000000000000)||!integer(s.stakeMinor,0,s.balanceMinor)||s.stakeMinor%100!==0||!(s.stakeMinor?outcomes.includes(s.selection):s.selection==='')))return null;}
 if(t.last!==null){const l=t.last,r=l?.result;if(!keys(l,['player','banker','result'])||!keys(r,['playerTotal','bankerTotal','outcome','natural','cardsDealt'])||!Array.isArray(l.player)||!Array.isArray(l.banker)||![l.player,l.banker].every(h=>h.length>=2&&h.length<=3&&h.every(card))||r.playerTotal!==points(l.player)||r.bankerTotal!==points(l.banker)||r.cardsDealt!==l.player.length+l.banker.length||typeof r.natural!=='boolean'||r.outcome!==(r.playerTotal===r.bankerTotal?'TIE':r.playerTotal>r.bankerTotal?'PLAYER':'BANKER'))return null;}
 if(t.phase==='SETTLED'&&!t.last||t.phase==='OPEN'&&t.last||t.phase==='LOBBY'&&(t.last||t.round!==0))return null;
 if(t.settledAtMs!==undefined&&!integer(t.settledAtMs,0,t.serverTimeMs))return null;
 return t;
}
export const chips=n=>(n/100).toLocaleString('en-CA',{minimumFractionDigits:2,maximumFractionDigits:2});
export function normalizeFriends(a){return Array.isArray(a)&&a.length<=100&&a.every(x=>isSubjectID(x?.subject)&&typeof x.displayName==='string'&&x.displayName.length<=320)?a:[];}
