const kinds=new Set(['opening-roll','opening-tie','roll','move','double','take','drop','pass','game-result','resigned','timed_out','cancelled']);
const seat=n=>n===0||n===1;
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
export function validateBackgammonHistory(r,id,after){
 const d=r?.data;
 if(r?.status!==200||d?.sessionId!==id||d.onChain!==false||d.wager!==false||d.rewards!==false||!integer(d.sequence,after,1000000)||d.next!==Math.min(after+50,d.sequence)||!Array.isArray(d.entries)||d.entries.length>6500)return null;
 let previous=after;
 for(const e of d.entries){
  if(!integer(e.sequence,after+1,d.next)||e.sequence<previous||!integer(e.game,1,30)||!kinds.has(e.kind)||!(seat(e.seat)||e.seat===-1))return null;
  previous=e.sequence;
  if(['opening-roll','opening-tie','roll'].includes(e.kind)&&(!Array.isArray(e.dice)||e.dice.length!==2||!e.dice.every(n=>integer(n,1,6))))return null;
  if(e.kind==='move'&&(!seat(e.seat)||!integer(e.move?.from,-1,23)||!(e.move?.to===-2||integer(e.move?.to,0,23))||!integer(e.move?.die,1,6)))return null;
  if(['double','take','drop'].includes(e.kind)&&![1,2,4,8,16,32,64].includes(e.cube))return null;
  if(e.kind==='game-result'&&(!seat(e.result?.winner)||!['normal','gammon','backgammon','drop'].includes(e.result.kind)||!integer(e.result.points,1,192)))return null;
 }
 return d;
}
export function describeBackgammonHistory(e){
 const who=e.seat===-1?'Both players':'Seat '+(e.seat+1);
 const point=n=>n===-1?'bar':n===-2?'off':String(n+1);
 let detail=e.kind;
 if(e.dice)detail=(e.kind==='opening-tie'?'Opening tie':e.kind==='opening-roll'?'Opening roll':'Roll')+' '+e.dice.join('–');
 if(e.kind==='move')detail=point(e.move.from)+' → '+point(e.move.to)+' ('+e.move.die+')'+(e.hit?' · hit':'')+(e.barEntry?' · bar entry':'')+(e.bearingOff?' · bear off':'');
 if(['double','take','drop'].includes(e.kind))detail=e.kind+' · cube '+e.cube;
 if(e.kind==='game-result')detail=e.result.kind+' · '+e.result.points+' point(s)';
 if(e.kind==='resigned')detail='Resigned match';
 if(e.kind==='timed_out')detail='Match timed out';
 if(e.kind==='cancelled')detail='Match cancelled';
 return 'Game '+e.game+' · '+who+' · '+detail;
}
export function mountBackgammonHistory(root,{client,id,actor,principal,win=window}){
 const doc=root.ownerDocument,section=doc.createElement('section'),heading=doc.createElement('h3'),status=doc.createElement('p'),list=doc.createElement('ol'),more=doc.createElement('button');
 section.setAttribute('aria-label','Move history');heading.textContent='Move history';status.setAttribute('role','status');more.type='button';more.textContent='Load more history';
 list.style.cssText='max-height:300px;overflow:auto;overflow-wrap:anywhere';section.append(heading,status,list,more);root.replaceChildren(section);
 let after=0,disposed=false,busy=false,timer,high=0;
 async function sync(){
  if(disposed||busy)return;busy=true;more.disabled=true;
  try{
   if(await principal()!==actor)throw Error('Identity changed');
   const page=validateBackgammonHistory(await client.request('/v1/classic-sessions/'+id+'/backgammon-history?after='+after),id,after);
   if(disposed)return;
   if(!page||await principal()!==actor)throw Error('History unavailable');
   if(disposed)return;
   for(const e of page.entries){const li=doc.createElement('li');li.textContent=describeBackgammonHistory(e);list.append(li);}
   after=page.next;high=page.sequence;status.textContent='Verified match history';more.hidden=after>=high;
  }catch{if(!disposed){list.replaceChildren();after=0;high=0;status.textContent='History unavailable — reconnecting';}}
  finally{busy=false;if(!disposed){more.disabled=false;win.clearTimeout(timer);timer=win.setTimeout(sync,after<high?100:5000);}}
 }
 more.addEventListener('click',sync);win.addEventListener('online',sync);void sync();
 return {destroy(){disposed=true;win.clearTimeout(timer);win.removeEventListener('online',sync);root.replaceChildren();}};
}
