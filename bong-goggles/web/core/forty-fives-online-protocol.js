// FF-09: strict browser-side projection boundary; no local game authority.
export const FF_SEATS=Object.freeze([2,3,4,5,6,8,10]);
export const FF_TIMERS=Object.freeze([0,15,30,60,120,300]);
export const FF_ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export const FF_CARD=/^(A|[2-9]|10|J|Q|K)[CDHS]$/;
const integer=(v,min,max)=>Number.isSafeInteger(v)&&v>=min&&v<=max;
const objects=(v,keys)=>v&&typeof v==='object'&&!Array.isArray(v)&&Object.keys(v).every(k=>keys.includes(k));
export const ffTeam=(n,i)=>n>=4&&n%2===0?i%2:i;
export function ffConfig(n,config){
 const o=config?.options;
 return FF_SEATS.includes(n)&&objects(config,['preset','options','turnSeconds'])&&['atlantic','plain-tricks','historic-majority','net-difference'].includes(config.preset)&&FF_TIMERS.includes(config.turnSeconds)&&objects(o,['scoring','finish','robbing','renege','voluntaryTrump','aceHigh','doubleSweep','dealPackets'])&&['trick-bonus','tricks','majority','difference'].includes(o.scoring)&&['hand-threshold','immediate','exact'].includes(o.finish)&&['robbing','renege','voluntaryTrump','aceHigh','doubleSweep'].every(k=>typeof o[k]==='boolean')&&['3,2','2,3'].includes(Array.isArray(o.dealPackets)?o.dealPackets.join(','):'')&&(!['majority','difference'].includes(o.scoring)||new Set(Array.from({length:n},(_,i)=>ffTeam(n,i))).size===2)&&(o.finish!=='immediate'||o.scoring==='tricks'&&!o.doubleSweep);
}
const stateKeys=['profile','phase','engineRevision','active','dealer','handNo','trump','turned','hand','handCounts','current','tricks','scores','winners','teams','ledger','legalActions','deadlineMs','presence','mayRob'];
export function ffAcceptMatch(m,{id,viewer,previous}={}){
 if(!objects(m,['id','roomId','revision','acceptedRevision','seat','status','config','seats','state'])||!FF_ID.test(m.id)||!FF_ID.test(m.roomId)||id&&m.id!==id||!integer(m.revision,1,100000)||previous&&(previous.id!==m.id||previous.roomId!==m.roomId||m.revision<previous.revision)||!['active','complete','abandoned'].includes(m.status)||!Array.isArray(m.seats)||!FF_SEATS.includes(m.seats.length))return false;
 const n=m.seats.length,v=m.state,seat=m.seat,teams=Array.from({length:n},(_,i)=>ffTeam(n,i)),sides=Math.max(...teams)+1;
 if(!integer(seat,-1,n-1)||!ffConfig(n,m.config)||!m.seats.every((p,i)=>objects(p,['seat','subject','difficulty','team'])&&p.seat===i&&p.team===teams[i]&&(p.subject?FF_ID.test(p.subject)&&!p.difficulty:['easy','medium','hard'].includes(p.difficulty))))return false;
 if(seat>=0&&(!viewer||m.seats[seat].subject!==viewer)||seat<0&&m.seats.some(p=>p.subject===viewer))return false;
 if(!objects(v,stateKeys)||v.profile!=='45s-atlantic-v1'||!['setup','deal','dealing','rob','trick','hand-settlement','complete'].includes(v.phase)||!integer(v.engineRevision,0,20000)||!integer(v.dealer,0,n-1)||!integer(v.handNo,0,10000)||v.active!==null&&!integer(v.active,0,n-1)||v.trump!==null&&!['C','D','H','S'].includes(v.trump)||v.turned!==null&&!FF_CARD.test(v.turned)||!integer(v.deadlineMs,0,Number.MAX_SAFE_INTEGER))return false;
 if(!Array.isArray(v.hand)||v.hand.length>5||!v.hand.every(c=>FF_CARD.test(c))||new Set(v.hand).size!==v.hand.length||!Array.isArray(v.handCounts)||v.handCounts.length!==n||!v.handCounts.every(c=>integer(c,0,5))||seat>=0&&v.handCounts[seat]!==v.hand.length||seat<0&&v.hand.length!==0)return false;
 const plays=a=>Array.isArray(a)&&a.length<=n&&a.every(p=>objects(p,['seat','card'])&&integer(p.seat,0,n-1)&&FF_CARD.test(p.card))&&new Set(a.map(p=>p.seat)).size===a.length;
 if(!plays(v.current)||!Array.isArray(v.tricks)||v.tricks.length>5||!v.tricks.every(t=>objects(t,['plays','winner'])&&plays(t.plays)&&t.plays.length===n&&integer(t.winner,0,n-1)))return false;
 if(!Array.isArray(v.teams)||v.teams.length!==n||!v.teams.every((t,i)=>t===teams[i])||!Array.isArray(v.scores)||v.scores.length!==sides||!v.scores.every(Number.isSafeInteger)||!Array.isArray(v.winners)||!v.winners.every(x=>integer(x,0,sides-1))||!Array.isArray(v.ledger)||v.ledger.length>10000||!v.ledger.every(x=>objects(x,['key','hand','award','credited'])&&typeof x.key==='string'&&integer(x.hand,0,10000)&&[x.award,x.credited].every(y=>Array.isArray(y)&&y.length===sides&&y.every(Number.isSafeInteger))))return false;
 if(!Array.isArray(v.presence)||v.presence.length!==n||!v.presence.every((p,i)=>objects(p,['seat','connected','substituted'])&&p.seat===i&&typeof p.connected==='boolean'&&typeof p.substituted==='boolean'))return false;
 if(!Array.isArray(v.legalActions)||v.legalActions.length>6||!v.legalActions.every(a=>objects(a,['type','seat','revision','card'])&&a.seat===seat&&a.revision===v.engineRevision&&(['play','rob'].includes(a.type)?v.hand.includes(a.card):a.type==='decline'&&!a.card)))return false;
 if((seat<0||v.active!==seat||m.status!=='active')&&v.legalActions.length!==0||v.phase==='dealing'&&(v.active!==null||v.deadlineMs!==0||v.mayRob)||v.phase==='rob'&&(seat<0||v.active!==seat||v.mayRob!==true))return false;
 return true;
}
export function ffCommand(match,type,card,requestId){
 if(!match||match.status!=='active'||match.seat<0||!FF_ID.test(requestId))throw Error('No active player authority');
 const move=['play','rob','decline'].includes(type);
 if(move&&!match.state.legalActions.some(a=>a.type===type&&(a.card??'')===(card??''))||!move&&!['heartbeat','disconnect','reconnect','abandon'].includes(type)||!['play','rob'].includes(type)&&card)throw Error('Action unavailable');
 return {version:1,requestId,expectedRevision:match.revision,type,...(card?{card}:{})};
}

export const FF_ACHIEVEMENTS=Object.freeze([
 ['First Forty-Five','Win your first completed game.',6],
 ['The Big Five','Win all five tricks in a single hand.',8],
 ['Heart of the Maritimes','Win the highest-trump bonus with the Ace of Hearts.',4],
 ['Highway Robbery','Rob the turned trump and subsequently win a trick with it.',2],
 ['Holding Your Own','Legally renege and later win with the protected trump.',3],
 ['Kitchen Party','Complete a six-player partnership game.',0],
 ['Across the Table','Win ten partnership games.',5],
 ['Maritime Master','Win 100 completed games.',8],
 ['Come From Behind','Win after trailing by at least 30 points.',7],
 ['Old Salt','Complete 500 games.',9]
].map(([name,description,frame])=>Object.freeze({name,description,frame})));
export function ffAcceptHistory(x){
 const s=x?.stats,keys=['completed','wins','losses','ties','abandoned','partnershipWins','tricks'];
 if(!s||!keys.every(k=>Number.isSafeInteger(s[k])&&s[k]>=0)||s.completed!==s.wins+s.losses+s.ties||s.partnershipWins>s.wins||!Array.isArray(s.achievements)||new Set(s.achievements).size!==s.achievements.length||!s.achievements.every(a=>FF_ACHIEVEMENTS.some(x=>x.name===a)))return false;
 return Array.isArray(x.history)&&x.history.length<=50&&x.history.every(r=>FF_ID.test(r.id)&&FF_SEATS.includes(r.players)&&['win','loss','tie','abandoned','substituted'].includes(r.outcome)&&typeof r.partnership==='boolean'&&Number.isFinite(Date.parse(r.completedAt))&&Number.isSafeInteger(r.hands)&&r.hands>=0&&Number.isSafeInteger(r.tricks)&&r.tricks>=0&&Array.isArray(r.scores)&&r.scores.length===(r.partnership?2:r.players)&&r.scores.every(Number.isSafeInteger));
}
export function ffAcceptRematch(r,n){
 return !!r&&integer(r.eligible,1,n)&&integer(r.yes,0,r.eligible)&&typeof r.voted==='boolean'&&typeof r.vote==='boolean'&&(!r.roomId||FF_ID.test(r.roomId)&&r.yes===r.eligible);
}

export function ffAcceptAppearance(a){return objects(a,['avatar','frame'])&&integer(a.avatar,0,19)&&integer(a.frame,0,9)}
