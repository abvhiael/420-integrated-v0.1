// GO-8: read-only review and FF[4] SGF export from canonical journal actions.
import {replay,handicapPoints,classifyTerritory} from './go-engine.js';
const coords='ABCDEFGHJKLMNOPQRST', colors=['','Black','White'];
export const goReviewCoordinate=p=>coords[p%19]+(19-Math.floor(p/19));
const sgfPoint=p=>String.fromCharCode(97+p%19,97+Math.floor(p/19));
const resultCode=r=>r.reason==='score'?(r.winner? (r.winner===1?'B+':'W+')+Math.abs(r.scores[0]-r.scores[1])/2:'0'):r.reason==='resign'?(r.winner===1?'B+R':'W+R'):r.reason==='timeout'?(r.winner===1?'B+T':'W+T'):['no-result','journal-capacity'].includes(r.reason)?'Void':null;
const journalTypes=['place','pass','resign','dead','seki','accept','resume','noresult','confirm-start','confirm-end','confirm-place','confirm-pass','confirm-ko-pass','timeout'];
export function decodeGoReviewJournal(journal,count){
 if(typeof journal!=='string'||journal.length>10924||!Number.isSafeInteger(count)||count<0||count>4096)throw Error('Invalid review journal');
 const raw=atob(journal);if(btoa(raw)!==journal||raw.length!==count*2)throw Error('Invalid journal encoding');
 const out=[];for(let i=0;i<raw.length;i+=2){const n=raw.charCodeAt(i)*256+raw.charCodeAt(i+1),k=(n>>9)&15,p=n&511;if(n>>14||k>=journalTypes.length||p>361||[0,3,4,10,12].includes(k)!==(p>0))throw Error('Invalid review action');out.push({type:journalTypes[k],actor:1+((n>>13)&1),...(p?{point:p-1}:{})})}return out;
}
export function goReviewFrame(record,index){
 const {config,history,terminal,online}=record;
 if(!Array.isArray(history)||history.length>4096||!Number.isInteger(index)||index<0||index>history.length)throw Error('Invalid review cursor');
 const actions=history.slice(0,index);
 // Online timeouts use trusted server timing not the local clock model.
 const serverTimeout=online&&actions.at(-1)?.type==='timeout';
 if(serverTimeout&&(!terminal||index!==history.length||terminal.reason!=='timeout'))throw Error('Invalid timeout journal');
 const state=replay(config,serverTimeout?actions.slice(0,-1):actions);
 const prior=index?replay(config,history.slice(0,index-1)):null;
 const action=actions.at(-1),captured=[];
 if(prior&&action?.type==='place')for(let p=0;p<361;p++)if(prior.board[p]===3-action.actor&&!state.board[p])captured.push(p);
 const end=index===history.length&&terminal;
 if(end&&!serverTimeout&&(state.phase!=='finished'||state.reason!==terminal.reason||state.winner!==terminal.winner||state.scores.some((v,i)=>v!==terminal.scores[i])))throw Error('Result does not match journal');
 if(serverTimeout&&(state.phase!=='active'||state.turn!==action.actor||terminal.winner!==3-action.actor))throw Error('Invalid timeout result');
 const scoring=state.phase==='scoring'||state.phase==='finished'&&state.reason==='score';
 return {index,length:history.length,board:(state.phase==='confirmation'?state.confirmation:state.board).slice(),captures:state.captures.slice(),captured,action,phase:serverTimeout?'finished':state.phase,turn:state.turn,territory:scoring?classifyTerritory(state).cells:null,accepted:state.accepted.slice(),scores:serverTimeout?terminal.scores:scoring?classifyTerritory(state).scores:state.scores,reason:serverTimeout?terminal.reason:state.reason};
}
export function goReviewSGF(record){
 const {config,history,terminal}=record;goReviewFrame(record,history.length);
 let sgf='(;GM[1]FF[4]CA[UTF-8]AP[BongGoggles:GO-8]SZ[19]RU[Japanese]KM['+(config.komi??(config.handicap?1:13))/2+']';
 if(config.handicap){sgf+='HA['+config.handicap+']AB'+handicapPoints(config.handicap).map(p=>'['+sgfPoint(p)+']').join('')+'PL[W]'}
 const result=terminal&&resultCode(terminal);if(result)sgf+='RE['+result+']';
 // Japanese resumption can give the opponent of the requester the next turn.
 // Explicit colour properties preserve the actual journal order; hypothetical
 // confirmation is annotated, never exported as actual played stones.
 for(const a of history){const c=a.actor===1?'B':'W';if(a.type==='place'||a.type==='pass')sgf+=';'+c+'['+(a.type==='pass'?'':sgfPoint(a.point))+']';else sgf+=';C['+c+' '+a.type+(a.point===undefined?'':' '+goReviewCoordinate(a.point))+']'}
 return sgf+')\n';
}
export function openGoReview(host,record,win=window){
 const dialog=host.querySelector('[data-go-dialog]'),body=host.querySelector('[data-go-dialog-body]'),doc=host.ownerDocument;
 if(dialog.open)return;
 const snapshot=structuredClone(record);let cursor=snapshot.history.length,seq=0,disposed=false,pending=false,watchdog=null,canAnalyze=false,ready=false;
 const el=(tag,t)=>{const e=doc.createElement(tag);if(t!==undefined)e.textContent=t;return e};
 const status=el('p','Loading verified journal…');status.setAttribute('role','status');const board=el('div');board.className='go-review-board';board.setAttribute('role','img');board.setAttribute('aria-label','Review board');
 const cells=Array.from({length:361},()=>el('span'));board.append(...cells);
 const controls=el('div'),detail=el('p'),analysis=el('p');analysis.setAttribute('role','status');
 const btn=(label,fn)=>{const b=el('button',label);b.type='button';b.onclick=fn;controls.append(b);return b};
 let worker;
 try{worker=new win.Worker(new URL('./go-review-worker.js',import.meta.url),{type:'module'})}catch{status.textContent='Review worker unavailable';body.replaceChildren(status);dialog.showModal();return}
 const enable=()=>{nav[0].disabled=nav[1].disabled=pending||!ready||cursor===0;nav[2].disabled=nav[3].disabled=pending||!ready||cursor===snapshot.history.length;download.disabled=pending||!ready;suggest.disabled=pending||!canAnalyze};
 const fail=t=>{pending=false;ready=false;canAnalyze=false;win.clearTimeout(watchdog);worker.terminate();status.textContent=t;enable()};
 const send=(type,index=cursor)=>{if(disposed||pending)return;pending=true;enable();analysis.textContent='';watchdog=win.setTimeout(()=>fail('Review time limit reached. Close and reopen to retry.'),180000);try{worker.postMessage({id:++seq,type,index,record:snapshot})}catch{fail('Review worker unavailable')}};
 const nav=[btn('First',()=>send('frame',0)),btn('Previous',()=>send('frame',Math.max(0,cursor-1))),btn('Next',()=>send('frame',Math.min(snapshot.history.length,cursor+1))),btn('Final',()=>send('frame',snapshot.history.length))];
 const suggest=btn('AI analysis of this position',()=>send('analysis'));suggest.disabled=true;
 const download=btn('Export SGF',()=>send('sgf'));download.disabled=true;
 worker.onmessage=e=>{const m=e.data;if(disposed||!pending||m.id!==seq)return;win.clearTimeout(watchdog);pending=false;enable();if(m.error){status.textContent=m.error;return}
 if(m.sgf){const url=win.URL.createObjectURL(new win.Blob([m.sgf],{type:'application/x-go-sgf'}));const a=el('a');a.href=url;a.download='bonggoggles-go.sgf';a.click();win.setTimeout(()=>win.URL.revokeObjectURL(url),1000);return}
 if(m.analysis){analysis.textContent=m.analysis;return}
 const f=m.frame;cursor=f.index;ready=true;canAnalyze=!!snapshot.terminal&&f.phase==='active';cells.forEach((cell,i)=>{cell.dataset.stone=colors[f.board[i]]||'';cell.dataset.territory=String(f.territory?.[i]??0)});
 board.setAttribute('aria-label','Review position '+cursor+'; '+f.board.filter(x=>x===1).length+' Black stones, '+f.board.filter(x=>x===2).length+' White stones');
 status.textContent='Journal action '+cursor+' / '+f.length+' · '+f.phase+(f.action?' · '+colors[f.action.actor]+' '+f.action.type+(f.action.point===undefined?'':' '+goReviewCoordinate(f.action.point)):' · initial position');
 detail.textContent='Prisoners: Black '+f.captures[0]+' / White '+f.captures[1]+(f.captured.length?' · Captured at '+f.captured.map(goReviewCoordinate).join(', '):'')+(f.territory?' · Score Black '+f.scores[0]/2+' / White '+f.scores[1]/2:'');
 enable();
 };
 worker.onerror=()=>fail('Review worker failed. Close and reopen to retry.');
 const close=()=>{disposed=true;win.clearTimeout(watchdog);worker.terminate();dialog.removeEventListener('close',close)};dialog.addEventListener('close',close);
 host.querySelector('[data-go-dialog-title]').textContent='Read-only Go game review';body.replaceChildren(status,board,detail,controls,analysis);dialog.showModal();send('frame');
}
