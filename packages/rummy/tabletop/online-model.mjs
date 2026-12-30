// RUM-08: restricted acceptance client. The server owns every online move.
export const VERSION='1.0.0';
const ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const card=/^(?:joker-(?:red|black)|(?:clubs|diamonds|hearts|spades)-(?:a|[2-9]|10|j|q|k))$/;
export const isID=v=>typeof v==='string'&&ID.test(v);
const avatar=v=>typeof v==='string'&&/^avatar-(0[1-9]|1[0-9]|2[0-5])$/.test(v);
const integer=(v,min,max)=>Number.isSafeInteger(v)&&v>=min&&v<=max;
const types=new Set(['DRAW_STOCK','DRAW_DISCARD','MELD','LAY_OFF','DISCARD','NEXT_HAND','LEAVE','DISCONNECT','RECONNECT']);
const terminal=new Set(['complete','abandoned']);
const stateKeys=new Set('version matchId variant mode playerCount config status revision handNumber dealer turn phase melds scores settlementHistory settlement deadlineMs connected avatars turnsCompleted recycles matchWinners abandonment handCounts stockCount discardTop discardCount revealedHands seat hand drawnDiscard legalActions'.split(' '));
const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).every(k=>keys.has(k));
export class HTTPError extends Error{constructor(status){super('Account service: HTTP '+status);this.status=status}}
export async function request(path,{method='GET',body,fetchImpl=globalThis.fetch,signal}={}){
 if(!(/^\/v1\/(?:me|classic-rooms(?:\/[a-z0-9/-]+)?|rummy-matches(?:\/[a-z0-9/-]+)?|relationships\/[a-z0-9/-]+)(?:\?after=\d+)?$/.test(path))||path.includes('..'))throw Error('Invalid Rummy route');
 const r=await fetchImpl('/social-api'+path,{method,credentials:'same-origin',cache:'no-store',redirect:'error',signal,headers:{Accept:'application/json',...(body===undefined?{}:{'Content-Type':'application/json'})},body:body===undefined?undefined:JSON.stringify(body)});
 if(!r.ok)throw new HTTPError(r.status);
 if(!r.headers.get('content-type')?.startsWith('application/json'))throw Error('Unverified account response');
 return r.json();
}
export function validateMatch(m,actor,id,previous){
 const s=m?.state,n=s?.playerCount;
 if(!isID(actor)||!isID(id)||m?.id!==id||!isID(m.roomId)||!integer(n,2,4)||!integer(m.seat,0,n-1)||!Array.isArray(m.seats)||m.seats.length!==n||m.seats[m.seat]?.subject!==actor||!exact(s,stateKeys)||s.matchId!==id||s.mode!=='online'||s.version!==VERSION||s.seat!==m.seat||!integer(s.revision,1,100000)||!['active','hand_complete','complete','abandoned'].includes(s.status)||!['classic','joker'].includes(s.variant)||(['active','abandoned'].includes(s.status)&&s.revealedHands!=null)||!Array.isArray(s.hand)||s.hand.length>54||s.hand.some(c=>typeof c!=='string'||!card.test(c))||new Set(s.hand).size!==s.hand.length||!Array.isArray(s.handCounts)||s.handCounts.length!==n||s.handCounts.some(c=>!integer(c,0,54))||s.handCounts[m.seat]!==s.hand.length||!Array.isArray(s.scores)||s.scores.length!==n||s.scores.some(c=>!integer(c,0,1000000))||!Array.isArray(s.connected)||s.connected.length!==n||s.connected.some(c=>typeof c!=='boolean')||!Array.isArray(s.avatars)||s.avatars.length!==n||!Array.isArray(s.legalActions)||s.legalActions.some(a=>!types.has(a?.type))||s.turn!=null&&!integer(s.turn,0,n-1)||s.deadlineMs!=null&&!integer(s.deadlineMs,0,Number.MAX_SAFE_INTEGER)||s.discardTop!=null&&!card.test(s.discardTop))throw Error('Invalid private seat projection');
 if(m.seats.some((p,i)=>p.seat!==i||!avatar(p.avatar)||p.avatar!==s.avatars[i]||(!isID(p.subject)&&!['easy','medium','hard'].includes(p.difficulty))||(!!p.subject===!!p.difficulty)))throw Error('Invalid immutable roster');
 if(previous){if(previous.id!==id||previous.seat!==m.seat||previous.roomId!==m.roomId||JSON.stringify(previous.seats)!==JSON.stringify(m.seats))throw Error('Seat identity changed');if(s.revision<previous.state.revision)return null;if(terminal.has(previous.state.status)&&s.status!==previous.state.status)throw Error('Terminal match changed')}
 return m;
}
export function actionPayload(a){if(!types.has(a?.type))throw Error('Unknown Rummy action');const {type,...p}=a;return p}
export class OnlineRummy {
 constructor({api=request,uuid=()=>globalThis.crypto.randomUUID()}={}){this.api=api;this.uuid=uuid;this.actor=null;this.match=null;this.pending=null;this.generation=0;this.busy=false;this.visible=false}
 clear(){this.generation++;this.actor=null;this.match=null;this.pending=null;this.visible=false}
 async identity(){const v=await this.api('/v1/me');if(v.walletRequired!==false||!isID(v.profile?.subject))throw Error('Unverified 420ID account');return v.profile}
 async connect(){this.clear();const g=this.generation;const p=await this.identity();if(g!==this.generation)throw Error('Session changed');this.actor=p.subject;return p}
 async verified(path,opts={},actor=this.actor){if(!actor||this.actor!==actor)throw Error('No verified account');const g=this.generation;try{if((await this.identity()).subject!==actor)throw Error('Account changed');const data=await this.api(path,opts);if(g!==this.generation||this.actor!==actor||(await this.identity()).subject!==actor)throw Error('Account changed');return data}catch(e){this.visible=false;if([401,403].includes(e.status)||e.message==='Account changed')this.clear();throw e}}
 async open(id){if(!isID(id))throw Error('Invalid match ID');if(this.busy||this.pending)throw Error('Resolve interrupted action first');this.generation++;this.match=null;this.visible=false;return this.sync(id)}
 async sync(id=this.match?.id){if(!isID(id)||this.busy)return this.match;this.busy=true;try{const v=await this.verified('/v1/rummy-matches/'+id);const m=validateMatch(v.match,this.actor,id,this.match);if(!m)throw Error('Stale match projection');this.match=m;this.visible=true;return this.match}catch(e){this.visible=false;throw e}finally{this.busy=false}}
 async act(a){if(!this.visible||!this.match||this.pending||this.busy)throw Error('Synchronize before acting');const s=this.match.state;if(terminal.has(s.status))throw Error('Match ended');const control=['LEAVE','NEXT_HAND','DISCONNECT','RECONNECT'].includes(a?.type);
 if(!control&&!s.legalActions.some(x=>JSON.stringify(x)===JSON.stringify(a)))throw Error('Action is not in the authoritative legal list');
 if(a.type==='NEXT_HAND'&&(this.match.seat!==0||s.status!=='hand_complete'))throw Error('Only host may advance a completed hand');
 if(a.type==='RECONNECT'&&s.connected[this.match.seat]||a.type==='DISCONNECT'&&!s.connected[this.match.seat])throw Error('Presence already matches requested state');
 this.pending={id:this.match.id,actor:this.actor,body:{version:VERSION,requestId:this.uuid(),expectedRevision:s.revision,type:a.type,payload:actionPayload(a)}};return this.retry()}
 async retry(){if(!this.pending||this.busy)throw Error('No recoverable action');const p=this.pending;this.busy=true;this.visible=false;
 try{const v=await this.verified('/v1/rummy-matches/'+p.id+'/action',{method:'POST',body:p.body},p.actor);const m=validateMatch(v.match,p.actor,p.id,this.match);if(m)this.match=m;if(!integer(v.match.acceptedRevision,p.body.expectedRevision+1,v.match.state.revision))throw Error('Unverified action receipt');this.pending=null;this.visible=true;return this.match}
 catch(e){if([400,401,403,404,409].includes(e.status))this.pending=null;throw e}finally{this.busy=false}}
}
