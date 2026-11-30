import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeCheckersState} from './checkers-protocol.js';
import {normalizeClassicRoom} from './classic-rooms.js';
const colors=['black','red'];
const transient=r=>[429,500,502,503,504].includes(r?.status);
class CheckersAccessError extends Error{constructor(status){super('Match access unavailable');this.status=status;}}
class CheckersConnectionError extends Error{}
function requireAccess(r){if([401,403,404].includes(r?.status))throw new CheckersAccessError(r.status);if(transient(r))throw new CheckersConnectionError(String(r.status));return r;}
const safe=r=>r?.status===200&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false;
export function normalizeCheckersSession(r,id){
 const s=r?.data?.session,v=normalizeCheckersState(s?.privateView);
 if(!safe(r)||!v||!isSubjectID(id)||s.id!==id||!isSubjectID(s.roomId)||s.gameId!=='checkers'||s.seatCount!==2||!colors[s.viewerSeat]||!Number.isSafeInteger(s.sequence)||s.sequence<1||!['active','finished','resigned','timed_out'].includes(s.status))return null;
 if((s.status==='active')!==(v.phase==='active')||s.turnSeat!==(v.turn===null?null:colors.indexOf(v.turn))||s.winnerSeat!==(v.winner===null?null:colors.indexOf(v.winner)))return null;
 const deadline=s.deadline==null?null:Date.parse(s.deadline);
 if(deadline!==null&&(!Number.isFinite(deadline)||s.status!=='active'))return null;
 return {id,roomId:s.roomId,sequence:s.sequence,seat:s.viewerSeat,view:v,deadline,reason:typeof s.finishedReason==='string'?s.finishedReason:''};
}
export function normalizeCheckersActions(r,s){
 if(!safe(r)||r.data.sequence!==s.sequence||!Array.isArray(r.data.actions)||r.data.actions.length>256)return null;
 const out=[];
 for(const a of r.data.actions){
 if(!a||!['move','move-offer-draw','accept-draw','resign'].includes(a.type)||s.view.phase!=='active')return null;
 if(a.type.startsWith('move')){
 if(Object.keys(a).length!==3||![a.from,a.to].every(i=>Number.isInteger(i)&&i>=0&&i<64)||s.view.turn!==colors[s.seat])return null;
 out.push({type:a.type,from:a.from,to:a.to});
 }else{if(Object.keys(a).length!==1)return null;out.push({type:a.type});}
 }
 return out;
}
export function normalizeCheckersPlayers(r,s){
 if(!safe(r)||r.data.sequence!==s.sequence||!Array.isArray(r.data.players)||r.data.players.length!==2)return null;
 const out={};
 for(let i=0;i<2;i++){
 const p=r.data.players[i];
 if(!p||p.seat!==i||typeof p.name!=='string'||!p.name.trim()||p.name.length>320)return null;
 if(p.kind==='human'&&!p.difficulty)out[colors[i]]={kind:'human',name:p.name};
 else if(p.kind==='bot'&&p.name==='Computer'&&['easy','medium','hard'].includes(p.difficulty))out[colors[i]]={kind:'computer',name:p.name,difficulty:p.difficulty[0].toUpperCase()+p.difficulty.slice(1)};
 else return null;
 }
 return out[colors[s.seat]].kind==='human'?out:null;
}
export function normalizeCheckersHistory(r,s){
 if(!safe(r)||r.data.sequence!==s.sequence||!Array.isArray(r.data.moves)||r.data.moves.length>8192||!['','resignation','agreement','threefold','quiet-limit','no-legal-moves','timed_out'].includes(r.data.reason))return null;
 const moves=r.data.moves;
 if(moves.some((m,i)=>!m||m.sequence!==i+2||![0,1].includes(m.seat)||!['move','move-offer-draw','resign','accept-draw'].includes(m.type)||(m.type.startsWith('move')?![m.from,m.to].every(x=>Number.isInteger(x)&&x>=0&&x<64&&((x>>3)+x%8)%2===1):m.from!==undefined||m.to!==undefined)))return null;
 if(moves.length!==s.view.revision||s.view.phase==='finished'!==Boolean(r.data.reason))return null;
 return {moves,reason:r.data.reason};
}
export class CheckersController{
 constructor({enabled=false,fetchImpl=fetch,onChange=()=>{},timeoutMs=12000}={}){this.client=createAccountSocialClient({enabled,fetchImpl:async(url,options)=>{
 const abort=new AbortController();let timer;
 try{return await Promise.race([fetchImpl(url,{...options,signal:abort.signal}),new Promise((_,reject)=>{timer=setTimeout(()=>{reject(new CheckersConnectionError('timeout'));abort.abort();},timeoutMs);})]);}finally{clearTimeout(timer);}
 }});this.onChange=onChange;this.generation=0;this.busy=false;this.actor=null;this.pending=null;this.highWater=null;this.identityFlight=null;this.state={status:'idle',session:null,actions:[],players:{},history:[]};}
 emit(p){this.state={...this.state,...p};this.onChange(this.state);}
 reset(){this.generation++;this.identityFlight=null;this.busy=false;this.actor=null;this.pending=null;this.highWater=null;this.emit({status:'idle',session:null,actions:[],players:{},history:[]});}
 async principal(){
 if(this.identityFlight)return this.identityFlight;
 const flight=(async()=>{
  const r=await this.client.request('/v1/me');
  if(r.status===401)return null;
  requireAccess(r);
  const profile=r.status===200?normalizeAccountIdentity(r.data):null;
  if(!profile)throw Error('Identity unavailable');
  return profile;
 })();
 this.identityFlight=flight;
 try{return await flight;}finally{if(this.identityFlight===flight)this.identityFlight=null;}
 }
 revoke(status='guest'){this.actor=null;this.pending=null;this.highWater=null;this.emit({status,session:null,actions:[],players:{},history:[]});}
 recover(id,error){
 if(error instanceof CheckersAccessError){this.revoke(error.status===401?'guest':'denied');return;}
 const same=this.actor&&this.state.session?.id===id;
 const failure=error instanceof CheckersConnectionError?error.message:'reconcile';
 // Keep the match route and last revision, never grant actions on cached identity.
 this.emit(same?{status:'recovering',failure,actions:[]}:{status:'recovering',failure,session:null,actions:[],players:{},history:[]});
 }
 async refresh(id){
 if(!this.client.enabled||this.busy||!isSubjectID(id))return;
 const gen=++this.generation;this.busy=true;
 try{
 const me=await this.principal();if(gen!==this.generation)return;
 if(!me){this.actor=null;this.pending=null;this.highWater=null;this.emit({status:'guest',session:null,actions:[],players:{},history:[]});return;}
 if(this.actor!==me.subject){this.actor=me.subject;this.pending=null;this.highWater=null;this.emit({status:'loading',session:null,actions:[],players:{},history:[]});}
 if(this.pending?.id===id){
  await this.submitPending(gen);
  if(gen!==this.generation||this.actor!==me.subject)return;
  if(this.pending){this.recover(id,new CheckersConnectionError('reconcile'));return;}
 }
 const s=normalizeCheckersSession(requireAccess(await this.client.request('/v1/classic-sessions/'+id)),id);
 if(!s)throw Error('Match unavailable');
 const old=this.state.session;
 if((this.highWater?.id===id&&s.sequence<this.highWater.sequence)||(old?.id===id&&(s.sequence<old.sequence||s.seat!==old.seat||old.view.phase==='finished'&&(s.view.phase!=='finished'||s.sequence!==old.sequence))))throw Error('Stale match');
 if(old?.id===id&&s.sequence===old.sequence&&JSON.stringify(s.view)!==JSON.stringify(old.view))throw Error('Conflicting match revision');
 const actions=normalizeCheckersActions(requireAccess(await this.client.request('/v1/classic-sessions/'+id+'/checkers-actions')),s);
 const players=normalizeCheckersPlayers(requireAccess(await this.client.request('/v1/classic-sessions/'+id+'/checkers-players')),s);
 if(!players)throw Error('Roster unavailable');
 const h=normalizeCheckersHistory(requireAccess(await this.client.request('/v1/classic-sessions/'+id+'/checkers-history')),s);
 if(!h)throw Error('History unavailable');
 const history=h.moves;s.reason=h.reason;
 const presence=await this.client.request('/v1/classic-rooms/'+s.roomId+'/presence',{method:'POST',body:{}});
 if([401,403,404].includes(presence.status))throw new CheckersAccessError(presence.status);
 if(safe(presence)&&presence.data.playable===false){
 const p=presence.data.presence,humans=colors.map((color,i)=>players[color].kind==='human'?i:null).filter(i=>i!==null);
 if(p?.roomId===s.roomId&&p.leaseSeconds===20&&Array.isArray(p.seats)&&p.seats.length===humans.length&&p.seats.every((v,i)=>v.seat===humans[i]&&typeof v.online==='boolean')){
 for(const v of p.seats)players[colors[v.seat]].connection=v.online?'connected':'disconnected';
 }
 }
 const confirmed=await this.principal();if(gen!==this.generation)return;
 if(confirmed?.subject!==me.subject){this.revoke(confirmed?'denied':'guest');return;}
 this.highWater={id,sequence:s.sequence};
 if(!actions)throw Error('Actions revision unavailable');
 const next={status:'ready',failure:null,session:s,actions,players,history};
 if(JSON.stringify(next)!==JSON.stringify(this.state))this.emit(next);
 }catch(error){if(gen===this.generation)this.recover(id,error);}
 finally{if(gen===this.generation)this.busy=false;}
 }
 async submitPending(gen){
 const p=this.pending;if(!p||p.actor!==this.actor||gen!==this.generation)return false;
 const principal=await this.principal();if(gen!==this.generation)return false;if(principal?.subject!==p.actor){this.revoke(principal?'denied':'guest');return false;}
 const r=await this.client.request('/v1/classic-sessions/'+p.id+'/action',{method:'POST',body:p.body});
 if(gen!==this.generation)return false;
 if([401,403,404].includes(r.status)){this.revoke(r.status===401?'guest':'denied');return false;}
 requireAccess(r);
 const next=normalizeCheckersSession(r,p.id),ack=r.data?.acknowledgement;
 if(next&&next.seat===p.seat&&ack?.requestId===p.body.requestId&&ack.sequence===p.body.expectedSequence&&next.sequence>=ack.sequence){
  this.pending=null;this.highWater={id:p.id,sequence:Math.max(next.sequence,this.highWater?.id===p.id?this.highWater.sequence:0)};return true;
 }
 // Only a definitive rejection resolves a pending command. Ambiguous failures
 // retain the exact original request, never a new UUID or rebased sequence.
 if([400,403,404,409,422].includes(r.status))this.pending=null;
 return false;
 }
 async act(action){
 const s=this.state.session,actor=this.actor;
 if(this.busy||this.pending||this.state.status!=='ready'||!s||!actor||!this.state.actions.some(a=>a.type===action.type&&a.from===action.from&&a.to===action.to))return false;
 const gen=++this.generation;this.busy=true;
 const move=action.type==='resign'?{action:'resign'}:{action:'move',move:{...action}};
 this.pending={id:s.id,actor,seat:s.seat,body:{requestId:globalThis.crypto.randomUUID(),expectedSequence:s.sequence+1,...move}};
 this.emit({status:'submitting',actions:[]});
 try{return await this.submitPending(gen);}
 catch(error){if(gen===this.generation)this.recover(s.id,error);return false;}
 finally{if(gen===this.generation){this.busy=false;await this.refresh(s.id);}}
 }
 async rematch(){
 const s=this.state.session,actor=this.actor;if(this.busy||this.state.status!=='ready'||s?.view.phase!=='finished')return null;
 const gen=++this.generation;this.busy=true;
 try{if((await this.principal())?.subject!==actor||gen!==this.generation)return null;
 const r=await this.client.request('/v1/classic-sessions/'+s.id+'/rematch',{method:'POST',body:{requestId:globalThis.crypto.randomUUID()}});
 const room=r.status===201&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false?normalizeClassicRoom(r.data.room,true):null;
 if(gen!==this.generation||room?.gameId!=='checkers'||room.host!==actor)return null;return room.id;
 }catch{return null;
 }finally{if(gen===this.generation)this.busy=false;}
 }
}
