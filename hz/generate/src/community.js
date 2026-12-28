// HZ-GCA-8: deterministic app-owned community coordinator; no Wallet or Creative authority is inferred.
import { randomUUID,createHash } from "node:crypto";
const digest=v=>createHash("sha256").update(JSON.stringify(v)).digest("hex");
const requireId = (value) => {
  if (typeof value !== "string" || !/^[a-zA-Z0-9][a-zA-Z0-9:_-]{0,127}$/.test(value)) throw new Error("INVALID_REFERENCE");
  return value;
};
const authorized = (session, account) => {
  if (!session || session.verified !== true || session.scope !== "420hz:community:write" ||
      session.accountRef !== account || !session.domain || session.expiresAt <= Date.now()) throw new Error("UNAUTHORIZED");
  return account;
};
const assertVisibility = v => { if (!["PRIVATE","UNLISTED","PUBLIC"].includes(v)) throw new Error("INVALID_VISIBILITY"); };
export class CommunityStore420 {
  constructor({ source, now = () => Date.now(), production = false, verifySession = null, moderation = null } = {}) {
    if (!source || typeof source.creator !== "function" || typeof source.recording !== "function") throw new Error("SOURCE_REQUIRED");
    if (production && typeof verifySession !== "function") throw new Error("SESSION_VERIFIER_REQUIRED");
    this.production = production; this.verifySession = verifySession;
    this.source = source; this.moderation=moderation; this.now = now; this.follows = new Map(); this.favorites = new Map();
    this.playlists = new Map(); this.shares = new Map(); this.blocks = new Set();
    this.mutes = new Set(); this.reports = new Map(); this.preferences = new Map(); this.sequence = 0;
  }
  actor(session) { const actor = authorized(session, requireId(session?.accountRef));
    if (this.production && this.verifySession({session,actor,scope:"420hz:community:write",audience:"420hz",at:this.now()}) !== true) throw new Error("SESSION_UNVERIFIED");
    return actor; }
  // Source identities are resolved by the approved Creative read adapter, never
  // by a caller-supplied actor or display name.
  accountOf(x){const a=x?.accountRef??x?.ownerRef??x?.creatorAccountRef;return a?requireId(a):null}
  blocked(a,b){return !!a&&!!b&&(this.blocks.has(JSON.stringify([a,b]))||this.blocks.has(JSON.stringify([b,a])))}
  muted(a,b){return !!a&&!!b&&this.mutes.has(JSON.stringify([a,b]))}
  enforcement(type,id){
    const active=[...this.reports.values()].filter(r=>r.targetType===type&&r.targetId===id).map(r=>(r.decisions??[]).at(-1)?.action);
    return ["HIDE","SUSPEND","LOCK"].find(x=>active.includes(x))??null;
  }
  allowed(type,id,{viewer=null,owner=null,interaction=false,presentation=false}={}){
    if(this.blocked(viewer,owner)||presentation&&this.muted(viewer,owner))return false;
    const action=this.enforcement(type,id),account=owner?this.enforcement("ACCOUNT",owner):null;
    if(action==="HIDE"||account==="HIDE"||interaction&&[action,account,viewer?this.enforcement("ACCOUNT",viewer):null].some(x=>["HIDE","LOCK","SUSPEND"].includes(x)))return false;
    if(this.production&&this.moderation?.allowCommunityEvent&&this.moderation.allowCommunityEvent({objectId:id,targetType:type,creatorId:type==="CREATOR"?id:null,recipientAccount:viewer,ownerAccount:owner,type:interaction?"COMMUNITY_INTERACTION":"COMMUNITY_ACTIVITY",audience:"420hz-community"})!==true)return false;
    return true;
  }
  creator(id,viewer=null,interaction=false,presentation=false) { const x = this.source.creator(requireId(id)); if (this.moderation?.strictSources&&(!x||!this.accountOf(x)))throw Error("SOURCE_UNAVAILABLE"); if (!x || x.status !== "ACTIVE" || x.visibility !== "PUBLIC"||!this.allowed("CREATOR",id,{viewer,owner:this.accountOf(x)??id,interaction,presentation})) throw new Error("SOURCE_UNAVAILABLE"); return x; }
  recording(id, allowUnlisted = false, viewer=null, interaction=false, presentation=false) {
    const x = this.source.recording(requireId(id));
    if(x?.creatorId){const creator=this.source.creator(x.creatorId);if(!creator||creator.status!=="ACTIVE"||creator.visibility!=="PUBLIC"||this.accountOf(x)&&this.accountOf(creator)&&this.accountOf(x)!==this.accountOf(creator))throw Error("SOURCE_UNAVAILABLE")}
    if(this.moderation?.strictSources&&(!x||!this.accountOf(x)&&!(x.creatorId&&this.accountOf(this.source.creator(x.creatorId)))))throw Error("SOURCE_UNAVAILABLE");
    if (!x || x.status !== "ACTIVE" || !["PUBLIC", ...(allowUnlisted ? ["UNLISTED"] : [])].includes(x.visibility) || x.rightsBlocked || !this.allowed("RECORDING",id,{viewer,owner:this.accountOf(x)??(x.creatorId?this.accountOf(this.source.creator(x.creatorId)):null),interaction,presentation}) || x.creatorId&&!this.allowed("CREATOR",x.creatorId,{viewer,owner:this.accountOf(this.source.creator(x.creatorId)),interaction,presentation})) throw new Error("SOURCE_UNAVAILABLE");
    return x;
  }
  relation(map, session, id, enabled, kind) {
    const actor = this.actor(session); requireId(id);
    if(typeof enabled!=="boolean")throw Error("INVALID_ARGUMENT");
    if(enabled){if(!this.allowed("ACCOUNT",actor,{viewer:actor,owner:actor,interaction:true}))throw Error("FORBIDDEN");if (kind === "follow") this.creator(id,actor,true); else this.recording(id, true,actor,true);}
    const key = JSON.stringify([actor,id]);
    const previous = map.get(key); if (previous?.enabled === enabled) return {...previous};
    const record = {actor,id,enabled,revision:(previous?.revision || 0)+1,kind};
    map.set(key,record); return {...record};
  }
  follow(session, creatorId, enabled = true) { return this.relation(this.follows,session,creatorId,enabled,"follow"); }
  favorite(session, recordingId, enabled = true) { return this.relation(this.favorites,session,recordingId,enabled,"favorite"); }
  createPlaylist(session, {title,visibility = "PRIVATE",id = randomUUID()} = {}) {
    const owner = this.actor(session); requireId(id); assertVisibility(visibility);
    if(!this.allowed("ACCOUNT",owner,{viewer:owner,owner,interaction:true}))throw Error("FORBIDDEN");
    if (typeof title !== "string" || !title.trim() || title.length > 120) throw new Error("INVALID_TITLE");
    if (this.playlists.has(id)) throw new Error("PLAYLIST_EXISTS");
    const p = {id,owner,title,visibility,revision:1,deleted:false,items:[]};
    this.playlists.set(id,p); return structuredClone(p);
  }
  owned(session,id,{cleanup=false}={}) {
    const actor=this.actor(session),p=this.playlists.get(requireId(id));
    if (!p || p.deleted) throw new Error("NOT_FOUND");
    if (p.owner !== actor) throw new Error("FORBIDDEN");
    if(!cleanup&&!this.allowed("PLAYLIST",id,{viewer:actor,owner:actor,interaction:true}))throw Error("FORBIDDEN");
    return p;
  }
  updatePlaylist(session,id,revision,patch) {
    const p=this.owned(session,id);
    if (p.revision !== revision) throw new Error("STALE_REVISION");
    if (!patch || Object.keys(patch).some(k=>!["title","visibility"].includes(k))) throw new Error("INVALID_PATCH");
    if (patch.visibility !== undefined) assertVisibility(patch.visibility);
    if (patch.title !== undefined && (typeof patch.title !== "string" || !patch.title.trim() || patch.title.length > 120)) throw new Error("INVALID_TITLE");
    Object.assign(p,patch);p.revision++; return structuredClone(p);
  }
  addItem(session,id,recordingId,itemId) {
    const p=this.owned(session,id);this.recording(recordingId,true,p.owner,true);requireId(itemId);
    const old=p.items.find(i=>i.id===itemId);
    if (old) { if (old.recordingId!==recordingId) throw new Error("IDEMPOTENCY_CONFLICT"); return structuredClone(p); }
    if (p.items.some(i=>i.recordingId===recordingId)) throw new Error("DUPLICATE_RECORDING");
    p.items.push({id:itemId,recordingId});p.revision++;return structuredClone(p);
  }
  removeItem(session,id,itemId) {
    const p=this.owned(session,id,{cleanup:true});const before=p.items.length;
    p.items=p.items.filter(i=>i.id!==requireId(itemId));if(before!==p.items.length)p.revision++;
    return structuredClone(p);
  }
  deletePlaylist(session,id) {const p=this.owned(session,id,{cleanup:true});p.deleted=true;p.items=[];p.revision++;return {id,deleted:true};}
  readPlaylist(id,{viewer,viaDirectLink=false}={}) {
    const p=this.playlists.get(requireId(id));
    if (!p || p.deleted || (p.visibility==="PRIVATE" && p.owner!==viewer) || (p.visibility==="UNLISTED" && !viaDirectLink && p.owner!==viewer)||!this.allowed("PLAYLIST",id,{viewer,owner:p.owner,presentation:viewer!==p.owner})) throw new Error("NOT_FOUND");
    const copy=structuredClone(p);
    copy.items=copy.items.filter(i=>{try {this.recording(i.recordingId,(p.visibility==="UNLISTED"&&viaDirectLink)||viewer===p.owner,viewer,false,viewer!==p.owner);return true;}catch{return false;}});
    return copy;
  }
  discovery(viewer=null) {return [...this.playlists.values()].filter(p=>!p.deleted && p.visibility==="PUBLIC").flatMap(p=>{try{return [this.readPlaylist(p.id,{viewer})];}catch{return [];}});}
  reorder(session,id,revision,ids){const p=this.owned(session,id);if(p.revision!==revision)throw Error("STALE_REVISION");if(!Array.isArray(ids)||ids.length!==p.items.length||new Set(ids).size!==ids.length||ids.some(x=>!p.items.some(i=>i.id===x)))throw Error("INVALID_ARGUMENT");p.items=ids.map(x=>p.items.find(i=>i.id===x));p.revision++;return structuredClone(p)}
  preference(session,{follows=false,favorites=false,playlists=false}={}) {
    const actor=this.actor(session);if([follows,favorites,playlists].some(v=>typeof v!=="boolean"))throw Error("INVALID_ARGUMENT");const p={follows,favorites,playlists};this.preferences.set(actor,p);return {...p};
  }
  notificationEligible(account,kind) {return this.preferences.get(account)?.[kind]===true;}
  share(session,recordingId,shareId) {
    const actor=this.actor(session);if(!this.allowed("ACCOUNT",actor,{viewer:actor,owner:actor,interaction:true}))throw Error("FORBIDDEN");this.recording(recordingId,true,actor,true);requireId(shareId);
    const old=this.shares.get(shareId);
    if(old) {if(old.actor!==actor||old.recordingId!==recordingId)throw new Error("IDEMPOTENCY_CONFLICT");return {...old};}
    const value={id:shareId,actor,recordingId};this.shares.set(shareId,value);return {...value};
  }
  block(session,target,enabled=true) {const actor=this.actor(session);requireId(target);if(actor===target)throw new Error("SELF_BLOCK");if(enabled&&this.moderation?.strictSources&&!this.source.account(target))throw Error("NOT_FOUND");const key=JSON.stringify([actor,target]);enabled?this.blocks.add(key):this.blocks.delete(key);return {actor,target,enabled};}
  mute(session,target,enabled=true) {const actor=this.actor(session);requireId(target);if(actor===target)throw Error("SELF_MUTE");if(enabled&&this.moderation?.strictSources&&!this.source.account(target))throw Error("NOT_FOUND");const key=JSON.stringify([actor,target]);enabled?this.mutes.add(key):this.mutes.delete(key);return {actor,target,enabled};}
  report(session,{targetType,targetId,reason,id}) {
    const actor=this.actor(session);requireId(targetId);requireId(id);
    if(!["CREATOR","RECORDING","PLAYLIST","ACCOUNT"].includes(targetType)||typeof reason!=="string"||reason.length<3||reason.length>1000)throw new Error("INVALID_REPORT");
    const existing=this.reports.get(id);
    if(existing) {if(existing.actor!==actor||existing.targetType!==targetType||existing.targetId!==targetId||existing.reason!==reason)throw new Error("IDEMPOTENCY_CONFLICT");return this.caseView(existing,actor);}
    const target=this.target(targetType,targetId);if(this.production&&(!target||this.moderation?.strictSources&&!target.owner))throw Error("NOT_FOUND");
    if(this.production){if(targetType==="PLAYLIST")this.readPlaylist(targetId,{viewer:actor,viaDirectLink:true});else if(targetType==="CREATOR")this.creator(targetId,actor);else if(targetType==="RECORDING")this.recording(targetId,true,actor);else if(!this.allowed("ACCOUNT",targetId,{viewer:actor,owner:targetId}))throw Error("NOT_FOUND")}
    if([...this.reports.values()].filter(r=>r.actor===actor&&r.submittedAt>this.now()-86400000).length>=20)throw Error("QUOTA_EXCEEDED");
    const report={id,actor,targetType,targetId,reason,status:"OPEN",subjectRef:target?.owner??null,submittedAt:this.now(),version:1,decisions:[],appeals:[]};this.reports.set(id,report);return this.caseView(report,actor);
  }
  target(type,id){
    if(type==="PLAYLIST"){const p=this.playlists.get(id);return p&&!p.deleted?{owner:p.owner}:null}
    if(type==="ACCOUNT"){const a=this.source.account?.(id);return a?{owner:id}:this.production?null:{owner:id}}
    const x=type==="CREATOR"?this.source.creator(id):this.source.recording(id);
    return x&&x.status==="ACTIVE"?{owner:this.accountOf(x)??(x.creatorId?this.accountOf(this.source.creator(x.creatorId)):null)}:null;
  }
  // Moderator privileges come only from the operator's verified policy
  // authority; a Wallet owner, reporter or target cannot self-authorize.
  decision(session,id,{action,reason,version,appealId=null}){
    const actor=this.actor(session),r=this.reports.get(requireId(id));
    if(!r)throw Error("NOT_FOUND");
    if(r.version!==version)throw Error("STALE_REVISION");
    if(!["HIDE","LOCK","SUSPEND","RESTORE","DISMISS"].includes(action)||typeof reason!=="string"||reason.trim().length<3||reason.length>1000||action==="SUSPEND"&&r.targetType!=="ACCOUNT"||action==="RESTORE"&&appealId===null||action==="DISMISS"&&appealId!==null)throw Error("INVALID_ARGUMENT");
    const review=appealId!==null,appeal=review?(r.appeals??[]).find(a=>a.id===appealId):null,prior=(r.decisions??[]).at(-1);
    if(actor===r.actor||actor===r.subjectRef||review&&(!appeal||appeal.status!=="OPEN"||actor===prior?.actor)||!review&&r.status!=="OPEN"||review&&r.status!=="APPEALED")throw Error("FORBIDDEN");
    const policy=this.moderation?.authorizeCommunityDecision?.({actor,reportId:r.id,targetType:r.targetType,targetId:r.targetId,subjectRef:r.subjectRef,action,appealId,version,reason,audience:"420hz-community",scope:review?"appeal:review":"moderation:decide"});
    if(!policy||policy.authorized!==true||policy.audience!=="420hz-community"||policy.scope!==(review?"appeal:review":"moderation:decide")||policy.actorRef!==actor||policy.reportId!==r.id||policy.targetType!==r.targetType||policy.targetId!==r.targetId||policy.action!==action||policy.reasonCommitment!==digest(reason)||policy.version!==version||policy.appealId!==appealId||typeof policy.policyRef!=="string"||!Number.isSafeInteger(policy.appealWindowMs)||policy.appealWindowMs<0||policy.appealWindowMs>2592000000||!Number.isSafeInteger(policy.expiresAt)||policy.expiresAt<=this.now())throw Error("FORBIDDEN");
    const at=this.now(),d={id:randomUUID(),actor,action,reason,at,sequence:++this.sequence,policyRef:policy.policyRef,appealId,appealUntil:at+policy.appealWindowMs};
    (r.decisions??=[]).push(d);if(appeal){appeal.status="RESOLVED";appeal.decisionId=d.id}r.status=action==="RESTORE"?"RESTORED":action==="DISMISS"?"DISMISSED":"DECIDED";r.version++;return this.caseView(r,actor,true);
  }
  appeal(session,id,{reason,version,decisionId}){
    const actor=this.actor(session),r=this.reports.get(requireId(id));if(!r||r.subjectRef!==actor)throw Error("NOT_FOUND");
    if(r.version!==version)throw Error("STALE_REVISION");
    const d=(r.decisions??[]).at(-1);
    if(r.status!=="DECIDED"||!d||d.appealId!==null||d.id!==decisionId||d.appealUntil<=this.now()||(r.appeals??[]).some(a=>a.decisionId===d.id)||typeof reason!=="string"||reason.trim().length<3||reason.length>1000)throw Error("FORBIDDEN");
    (r.appeals??=[]).push({id:randomUUID(),decisionId,actor,reason,at:this.now(),status:"OPEN"});r.status="APPEALED";r.version++;return this.caseView(r,actor);
  }
  caseView(r,viewer,moderator=false){
    if(!r||!moderator&&r.actor!==viewer&&r.subjectRef!==viewer)throw Error("NOT_FOUND");
    const copy=structuredClone(r);
    // A subject can appeal without seeing reporter identity or private allegation.
    if(!moderator&&viewer!==r.actor){delete copy.actor;delete copy.reason}
    if(!moderator&&viewer===r.actor&&viewer!==r.subjectRef){delete copy.subjectRef;copy.appeals=(copy.appeals??[]).map(({id,status})=>({id,status}))}
    if(!moderator)copy.decisions=(copy.decisions??[]).map(({actor,policyRef,...d})=>d);
    return copy;
  }
  readCase(id,viewer){requireId(viewer);return this.caseView(this.reports.get(requireId(id)),viewer)}
  reviewCase(id,viewer){requireId(viewer);const r=this.reports.get(requireId(id));if(!r||viewer===r.actor||viewer===r.subjectRef)throw Error("NOT_FOUND");const grant=this.moderation?.authorizeCommunityReview?.({actor:viewer,reportId:r.id,targetType:r.targetType,targetId:r.targetId,version:r.version,audience:"420hz-community",scope:"moderation:read"});if(!grant||grant.authorized!==true||grant.actorRef!==viewer||grant.reportId!==id||grant.targetId!==r.targetId||grant.targetType!==r.targetType||grant.version!==r.version||grant.scope!=="moderation:read"||grant.audience!=="420hz-community"||!Number.isSafeInteger(grant.expiresAt)||grant.expiresAt<=this.now())throw Error("FORBIDDEN");return this.caseView(r,viewer,true)}
  readShare(id,viewer=null){
    const s=this.shares.get(requireId(id));if(!s||this.blocked(viewer,s.actor)||this.muted(viewer,s.actor)||!this.allowed("ACCOUNT",s.actor,{viewer,owner:s.actor,presentation:true}))throw Error("NOT_FOUND");
    try{this.recording(s.recordingId,true,viewer,false,true)}catch{throw Error("NOT_FOUND")}
    return {id:s.id,recordingId:s.recordingId};
  }
  notifications(viewer){requireId(viewer);const followed=new Set([...this.follows.values()].filter(v=>v.actor===viewer&&v.enabled).map(v=>v.id));const events=this.activity(viewer).filter(x=>x.type==="FOLLOW"?this.notificationEligible(viewer,"follows")&&followed.has(x.creatorId):x.type==="PLAYLIST"?this.notificationEligible(viewer,"playlists")&&this.playlists.get(x.id)?.owner===viewer:false);if(this.notificationEligible(viewer,"favorites"))for(const f of this.favorites.values())if(f.actor===viewer&&f.enabled)try{this.recording(f.id,true,viewer,false,true);events.push({type:"FAVORITE",id:digest([viewer,f.id]),recordingId:f.id,revision:f.revision,visibility:"PRIVATE"})}catch{}return events}
  // Only live, eligible source records may be exported. The callback is
  // evaluated against a freshly loaded, transactionally consistent snapshot.
  projection(viewer=null){
    const activity=this.activity(viewer).map(x=>({...x,sourceId:x.type==="FOLLOW"?digest([x.type,x.id]):x.id,sourceRevision:x.revision??1,visibility:"PUBLIC"}));
    return {activity,playlists:this.discovery(viewer),notifications:viewer?this.notifications(viewer):[]};
  }
  projectionAllowed({objectId,creatorId,recordingId,recipientAccount,visibility,sourceRevision,type}){
    if(visibility!=="PUBLIC"||!["FOLLOW_ACTIVITY","COMMUNITY_ACTIVITY"].includes(type)||!Number.isSafeInteger(sourceRevision))return false;
    const event=this.projection(recipientAccount??null).activity.find(x=>x.sourceId===objectId&&x.sourceRevision===sourceRevision&&(creatorId??null)===(x.creatorId??null)&&(recordingId??null)===(x.recordingId??null));
    if(!event)return false;
    if(recipientAccount&&!this.notifications(recipientAccount).some(n=>n.type===event.type&&n.id===event.id&&n.revision===event.revision))return false
    return true;
  }
  accountState(viewer){
    requireId(viewer);
    const visible=(v,kind)=>{try{kind==="follow"?this.creator(v.id,viewer):this.recording(v.id,true,viewer);return true}catch{return false}};
    return {follows:[...this.follows.values()].filter(v=>v.actor===viewer&&v.enabled&&visible(v,"follow")),favorites:[...this.favorites.values()].filter(v=>v.actor===viewer&&v.enabled&&visible(v,"favorite")),playlists:[...this.playlists.values()].filter(p=>p.owner===viewer&&!p.deleted&&this.allowed("PLAYLIST",p.id,{viewer,owner:viewer})).map(({id,title,visibility,revision})=>({id,title,visibility,revision})),blocks:[...this.blocks].map(x=>JSON.parse(x)).filter(([a])=>a===viewer).map(([,b])=>b),mutes:[...this.mutes].map(x=>JSON.parse(x)).filter(([a])=>a===viewer).map(([,b])=>b),preferences:structuredClone(this.preferences.get(viewer)??{follows:false,favorites:false,playlists:false}),reports:[...this.reports.values()].filter(r=>r.actor===viewer||r.subjectRef===viewer).map(r=>({id:r.id,status:r.status,version:r.version,targetType:r.targetType,targetId:r.targetId}))};
  }
  activity(viewer=null) {
    // Rebuild from live source state. Never expose favorites or unlisted shares.
    const out=[];
    for(const v of this.follows.values()) if(v.enabled) {try {const creator=this.creator(v.id,viewer,false,true);if(!this.blocked(v.actor,this.accountOf(creator)??v.id)&&this.allowed("ACCOUNT",v.actor,{viewer,owner:v.actor,presentation:true}))out.push({type:"FOLLOW",id:JSON.stringify([v.actor,v.id]),revision:v.revision,creatorId:v.id});}catch{}}
    for(const p of this.discovery(viewer))out.push({type:"PLAYLIST",id:p.id,revision:p.revision});
    for(const s of this.shares.values())try{const x=this.recording(s.recordingId,false,viewer,false,true);if(this.allowed("ACCOUNT",s.actor,{viewer,owner:s.actor,presentation:true})&&!this.blocked(s.actor,this.accountOf(x)))out.push({type:"SHARE",id:s.id,recordingId:s.recordingId})}catch{}
    return out;
  }
}
