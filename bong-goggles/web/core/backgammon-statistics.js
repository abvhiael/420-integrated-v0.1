import {isSubjectID} from './account-social.js';
const groups=['human','easy','medium','hard'];
const counts=['completed','wins','losses','gammons','backgammons','matchPoints','pointsAgainst','pipSamples','pipTotal'];
const nonnegative=n=>Number.isSafeInteger(n)&&n>=0;
function validTotals(t){
 return t&&counts.every(k=>nonnegative(t[k]))&&t.completed===t.wins+t.losses&&t.pipTotal<=375*t.pipSamples&&(t.pipSamples===0?t.averagePips===null&&t.pipTotal===0:typeof t.averagePips==='number'&&Math.abs(t.averagePips-t.pipTotal/t.pipSamples)<1e-9);
}
export function normalizeBackgammonStatistics(r){
 const s=r?.data?.statistics;
 if(r?.status!==200||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||!s||!Array.isArray(s.matches)||s.matches.length>30||typeof s.more!=='boolean'||!validTotals(s.totals)||!s.byOpponent||!groups.every(k=>validTotals(s.byOpponent[k])))return null;
 if(s.matches.length!==s.totals.completed||counts.some(k=>groups.reduce((n,g)=>n+s.byOpponent[g][k],0)!==s.totals[k]))return null;
 const ids=new Set();
 for(const m of s.matches){
  if(!isSubjectID(m.id)||ids.has(m.id)||!['finished','resigned'].includes(m.status)||![0,1].includes(m.viewerSeat)||!groups.includes(m.opponent)||![0,1,3,5,7,9,11,15].includes(m.target)||!['win','loss'].includes(m.result)||!Array.isArray(m.scores)||m.scores.length!==2||!m.scores.every(nonnegative)||typeof m.updatedAt!=='string'||!Number.isFinite(Date.parse(m.updatedAt)))return null;
  ids.add(m.id);
 }
 for(const g of groups){const matches=s.matches.filter(m=>m.opponent===g),t=s.byOpponent[g];if(matches.length!==t.completed||matches.filter(m=>m.result==='win').length!==t.wins||matches.reduce((n,m)=>n+m.scores[m.viewerSeat],0)!==t.matchPoints||matches.reduce((n,m)=>n+m.scores[1-m.viewerSeat],0)!==t.pointsAgainst)return null;}
 return s;
}
export function renderBackgammonStatistics(root,s){
 const doc=root.ownerDocument,section=doc.createElement('section');
 const add=(parent,tag,value)=>{const e=doc.createElement(tag);e.textContent=value;parent.append(e);return e;};
 add(section,'h3','Backgammon statistics');
 add(section,'p','Verified authenticated matches — latest '+s.matches.length+(s.more?' of more than 30':'')+'. Anonymous practice is not included.');
 const metrics=t=>t.wins+' wins · '+t.losses+' losses · '+t.gammons+' gammons · '+t.backgammons+' backgammons · '+t.matchPoints+' points earned · '+t.pointsAgainst+' conceded · '+(t.averagePips===null?'No pip samples':'Average final-game pips '+t.averagePips.toFixed(1)+' ('+t.pipSamples+' games)');
 add(section,'p',metrics(s.totals));
 for(const g of groups)add(section,'p',(g==='human'?'Human opponents':'Computer — '+g)+': '+metrics(s.byOpponent[g]));
 add(section,'h3','Completed match history');
 if(!s.matches.length)add(section,'p','No completed authenticated matches.');
 for(const m of s.matches){
  const line=add(section,'p','');const a=add(line,'a',(m.result==='win'?'Win':'Loss')+' · '+(m.opponent==='human'?'Human':'Computer '+m.opponent)+' · '+(m.target?m.target+'-point match':'Single game')+' · '+m.scores[m.viewerSeat]+'–'+m.scores[1-m.viewerSeat]+' · '+m.status+' · '+m.updatedAt.slice(0,10));
  a.href='/games/backgammon/play?session='+m.id;
 }
 root.append(section);
}
