// GO-5: browser-only record. Only confirmed canonical journal actions persist.
// A best-of series ends at a majority or its game limit; draws consume a game.
export const GO_LOCAL_KEY='bonggoggles.go.local.v2';
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const requireValue=(ok,message)=>{if(!ok)throw Error(message)};
export function validateGoSetup(c){
 requireValue(c&&['easy','medium','hard'].includes(c.level)&&[1,2].includes(c.human)&&integer(c.seed,0,4294967295)&&[0,2,3,4,5,6,7,8,9].includes(c.handicap)&&[0,60000,300000,600000,1200000,1800000].includes(c.clock)&&[1,3,5].includes(c.bestOf),'Invalid local Go setup');
 return {level:c.level,human:c.human,seed:c.seed,handicap:c.handicap,clock:c.clock,bestOf:c.bestOf};
}
export function gameConfig(c){return {handicap:c.handicap,clock:c.clock}}
export function seriesScore(series){
 let human=0,computer=0,draws=0;for(const r of series.results){if(r.winner===series.config.human)human++;else if(r.winner===3-series.config.human)computer++;else draws++}
 const over=Math.max(human,computer)>series.config.bestOf/2||series.results.length===series.config.bestOf;
 return {human,computer,draws,over,winner:!over?null:human===computer?'Draw':human>computer?'You':'Computer'};
}
export function newGoSeries(config,id){requireValue(typeof id==='string'&&id.length<=80&&id.length>0,'Invalid match ID');return {id,config:validateGoSetup(config),round:1,history:[],anchor:null,results:[]}}
export function validateGoSeries(s){
 const c=validateGoSetup(s?.config);requireValue(typeof s.id==='string'&&s.id.length>0&&s.id.length<=80&&integer(s.round,1,c.bestOf)&&Array.isArray(s.history)&&s.history.length<=4096&&(s.anchor===null||integer(s.anchor,0,Number.MAX_SAFE_INTEGER))&&Array.isArray(s.results)&&s.results.length<=s.round&&s.results.length>=s.round-1,'Invalid local Go record');
 for(const [i,r] of s.results.entries())requireValue(r.round===i+1&&integer(r.winner,0,2)&&['score','resign','timeout','no-result','journal-capacity'].includes(r.reason)&&Array.isArray(r.scores)&&r.scores.length===2&&r.scores.every(n=>integer(n,-100,20000))&&Array.isArray(r.history)&&r.history.length<=4096,'Invalid saved result');
 requireValue(!seriesScore({...s,config:c,results:s.results.slice(0,s.round-1)}).over,'Invalid round after series completion');
 return {...s,config:c};
}
export function recordGoView(series,v){
 let s={...series,history:v.history,anchor:v.anchor};if(v.phase!=='finished'&&series.results.length===series.round)throw Error('Saved result does not match current journal');if(v.phase==='finished'){
 const result={round:s.round,winner:v.winner,reason:v.reason,scores:v.scores,history:v.history};
 s.results=[...s.results.slice(0,s.round-1),result];
 }return validateGoSeries(s)
}
export function nextGoRound(s){requireValue(s.results.length===s.round&&!seriesScore(s).over,'Series complete or round active');return {...s,round:s.round+1,history:[],anchor:null}}
export function clockRemaining(remaining,turn,phase,anchor,now){
 const r=remaining.slice();if(phase==='active'&&anchor!==null&&turn>=1&&turn<=2&&r[turn-1]>0)r[turn-1]=Math.max(0,r[turn-1]-Math.max(0,now-anchor));return r;
}
export function readGoStore(storage){const raw=storage.getItem(GO_LOCAL_KEY);if(raw===null)return {version:2,current:null,past:[]};const data=JSON.parse(raw);requireValue(data?.version===2&&Array.isArray(data.past)&&data.past.length<=10,'Invalid local Go storage');return {version:2,current:data.current===null?null:validateGoSeries(data.current),past:data.past.map(validateGoSeries)}}
export function saveGoStore(storage,store){storage.setItem(GO_LOCAL_KEY,JSON.stringify(store))}
