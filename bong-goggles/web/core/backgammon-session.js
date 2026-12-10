import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {validateBackgammonBoard} from './backgammon-interactive.js';
const safe=r=>r?.status===200&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false;
const access=r=>{if([401,403,404].includes(r?.status)){const e=Error('Match access revoked');e.status=r.status;throw e;}return r;};
export function normalizeBackgammonSession(r,id){
 const s=r?.data?.session;
 if(!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='backgammon'||s.seatCount!==2||![0,1].includes(s.viewerSeat)||!['active','finished','resigned','timed_out'].includes(s.status))return null;
 try{const p=validateBackgammonBoard(s.privateView,[],s.viewerSeat,s.sequence);return {id,roomId:s.roomId,seat:p.seat,sequence:p.sequence,view:p.view,status:s.status,winnerSeat:s.winnerSeat??null};}catch{return null;}
}
export class BackgammonController{
 constructor({enabled=false,fetchImpl=fetch,onChange=()=>{},storage=globalThis.localStorage}={}){this.client=createAccountSocialClient({enabled,fetchImpl});this.onChange=onChange;this.storage=storage;this.confirmed=null;this.scope=null;this.generation=0;this.busy=false;this.reading=false;this.actor=null;this.pending=null;this.state={status:'idle',session:null,actions:[],players:[]};}
 key(actor,id){return 'bg.pending.v1:'+actor+':'+id;}
 save(p){if(!this.storage)throw Error('Durable action storage unavailable');this.storage.setItem(this.key(p.actor,p.id),JSON.stringify(p));this.pending=p;}
 restore(actor,id){const raw=this.storage?.getItem(this.key(actor,id));if(!raw)return null;const p=JSON.parse(raw);if(p.actor!==actor||p.id!==id||![0,1].includes(p.seat)||!isSubjectID(p.body?.requestId)||!Number.isSafeInteger(p.body.expectedSequence)||p.body.expectedSequence<2||!['move','resign','cancel'].includes(p.body.action))throw Error('Invalid durable command');return p;}
 discard(){const p=this.pending;if(p)this.storage?.removeItem(this.key(p.actor,p.id));this.pending=null;}
 emit(p){this.state={...this.state,...p};this.onChange(this.state);}
 reset(){this.generation++;this.busy=false;this.reading=false;this.scope=null;this.actor=null;this.pending=null;this.emit({status:'idle',session:null,actions:[],players:[]});}
 async principal(){const r=await this.client.request('/v1/me');access(r);const p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Identity unavailable');return p.subject;}
 fail(e){if([401,403,404].includes(e.status)){this.actor=null;this.pending=null;this.emit({status:e.status===401?'guest':'denied',session:null,actions:[],players:[]});}else this.emit({status:'recovering',actions:[]});}
 async submit(g){const p=this.pending;if(!p||p.actor!==this.actor)return false;const r=access(await this.client.request('/v1/classic-sessions/'+p.id+'/action',{method:'POST',body:p.body}));if(g!==this.generation)return false;if(await this.principal()!==p.actor)throw Object.assign(Error('Identity changed'),{status:403});if(g!==this.generation)return false;const s=normalizeBackgammonSession(r,p.id),a=r.data?.acknowledgement;if(s&&s.seat===p.seat&&a?.requestId===p.body.requestId&&a.sequence===p.body.expectedSequence&&s.sequence>=a.sequence){this.confirmed=p.body.requestId;this.discard();return true;}if([400,409,422].includes(r.status))this.discard();return false;}
 async refresh(id){
 if(!this.client.enabled||this.busy||!isSubjectID(id))return;
 const g=++this.generation;this.busy=true;this.reading=!this.pending&&this.state.status==='ready'&&this.scope===id;
 try{const actor=await this.principal();if(g!==this.generation)return;
 if(this.actor!==actor||this.scope!==id){this.reading=false;this.pending=null;this.confirmed=null;this.scope=id;this.actor=actor;this.emit({status:'loading',session:null,actions:[],players:[]});this.pending=this.restore(actor,id);}
 if(this.pending){this.reading=false;if(this.pending.id!==id||this.pending.actor!==actor)throw Error('Pending command scope mismatch');await this.submit(g);if(g!==this.generation)return;if(this.pending)throw Error('Awaiting acknowledgement');}
 const path='/v1/classic-sessions/'+id,s=normalizeBackgammonSession(access(await this.client.request(path)),id);
 if(g!==this.generation)return;if(!s)throw Error('Invalid session');
 const old=this.state.session;if(old&&(s.sequence<old.sequence||s.seat!==old.seat||s.sequence===old.sequence&&JSON.stringify(s.view)!==JSON.stringify(old.view)))throw Error('Stale session');
 const [ar,pr]=(await Promise.all([this.client.request(path+'/backgammon-actions'),this.client.request(path+'/backgammon-players')])).map(access);
 if(g!==this.generation)return;if(!safe(ar)||!safe(pr)||ar.data.sequence!==s.sequence||pr.data.sequence!==s.sequence)throw Error('Revision changed');
 const actions=validateBackgammonBoard(s.view,ar.data.actions,s.seat,s.sequence).legal;
 const players=pr.data.players;if(!Array.isArray(players)||players.length!==2||players.some((p,i)=>p.seat!==i||typeof p.name!=='string'||!p.name.trim()||!['human','bot'].includes(p.kind))||players[s.seat].kind!=='human')throw Error('Invalid roster');
 const roster=players.map(p=>({...p,kind:p.kind==='bot'?'computer':'human',connection:'unknown'}));
 const beat=access(await this.client.request('/v1/classic-rooms/'+s.roomId+'/presence',{method:'POST',body:{}}));
 const presence=beat.data?.presence,humans=players.filter(p=>p.kind==='human').map(p=>p.seat);
 if(g!==this.generation)return;if(!safe(beat)||beat.data.playable!==false||presence?.roomId!==s.roomId||presence.leaseSeconds!==20||!Array.isArray(presence.seats)||presence.seats.length!==humans.length||!presence.seats.every((p,i)=>p.seat===humans[i]&&typeof p.online==='boolean'))throw Error('Invalid presence');
 for(const p of presence.seats)roster[p.seat].connection=p.online?'connected':'disconnected';
 if(await this.principal()!==actor)throw Object.assign(Error('Identity changed'),{status:403});
 if(g!==this.generation)return;this.emit({status:'ready',session:s,actions,players:roster});
 }catch(e){if(g===this.generation)this.fail(e);}finally{if(g===this.generation){this.busy=false;this.reading=false;}}
 }
 async rematch(){
 const s=this.state.session,actor=this.actor;if((this.busy&&!this.reading)||this.pending||this.state.status!=='ready'||!s||s.status==='active'||!actor)return null;
 const g=++this.generation;this.busy=true;this.reading=false;
 try{
 if(await this.principal()!==actor||g!==this.generation)return null;
 const key='bg.rematch.v1:'+actor+':'+s.id;
 const requestId=this.storage?.getItem(key)||globalThis.crypto.randomUUID();if(!isSubjectID(requestId))throw Error('Invalid rematch request');
 this.storage?.setItem(key,requestId);
 const r=access(await this.client.request('/v1/classic-sessions/'+s.id+'/rematch',{method:'POST',body:{requestId}}));
 const room=r.status===201&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false&&r.data?.playable===false?normalizeClassicRoom(r.data.room,true):null;
 if(await this.principal()!==actor||g!==this.generation||room?.gameId!=='backgammon'||room.host!==actor||room.variantId!==(s.view.target?'match-'+s.view.target:'single'))return null;
 return room.id;
 }catch(e){if(g===this.generation)this.fail(e);return null;}finally{if(g===this.generation)this.busy=false;}
 }
 async act(action,sequence,kind='move'){const s=this.state.session;if((this.busy&&!this.reading)||this.pending||this.state.status!=='ready'||!s||sequence!==s.sequence||s.status!=='active'||!['move','resign','cancel'].includes(kind)||kind==='move'&&!this.state.actions.some(a=>JSON.stringify(a)===JSON.stringify(action)))throw Error('Action unavailable');
 const requestId=globalThis.crypto.randomUUID();this.save({id:s.id,seat:s.seat,actor:this.actor,body:{requestId,expectedSequence:s.sequence+1,action:kind,...(kind==='move'?{move:action}:{})}});const g=++this.generation;this.reading=false;this.busy=true;this.emit({status:'submitting',actions:[]});
 try{if(await this.principal()!==this.actor||g!==this.generation)throw Object.assign(Error('Identity changed'),{status:403});await this.submit(g);}catch(e){if(g===this.generation)this.fail(e);}finally{if(g===this.generation){this.busy=false;await this.refresh(s.id);}}
 if(this.confirmed!==requestId||this.pending||this.state.status!=='ready'||this.state.session?.sequence<=sequence)throw Error('Action not confirmed');
 }
}
