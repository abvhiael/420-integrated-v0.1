import {createHmac,randomBytes,timingSafeEqual} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {createCommunicationProofSigner,digest} from './communication-proof.mjs';
import {membershipFields,membershipScope} from './communication-membership.mjs';
import {messengerEnvelopeHash} from './canonical-messenger-witness.mjs';
const fail=(code='MESSENGER_OWNER_DENIED',status=403)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const addr=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const hex=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x);
const zero='0x'+'0'.repeat(64);
const scope=g=>Object.fromEntries(membershipFields.map(k=>[k,g[k]]));
const secret=x=>{const b=Buffer.from(x??'','base64');if(b.length!==32||b.toString('base64')!==x)fail('OWNER_CONFIGURATION_REQUIRED',503);return b};
export function createMessengerWalletDirectory(pool,chainId){return async subjects=>{
 const rows=(await pool.query("SELECT s.subject_id::text AS subject,w.wallet_address AS wallet FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='liftd' AND s.subject_id::text=ANY($1::text[]) AND a.status='active' AND w.chain_id=$2 AND w.unlinked_at IS NULL AND w.kind='contract'",[subjects,chainId])).rows;
 const out={};for(const subject of subjects){const matches=rows.filter(r=>r.subject===subject);if(matches.length!==1||!addr(matches[0].wallet))fail();out[subject]=matches[0].wallet}return out;
}}
export function createLiftdMessengerOwner({pool,witness,resolveMembership,resolveWallets,executeWallet,privateKey,capabilityKey,clock=()=>Math.floor(Date.now()/1000)}){
 const sign=createCommunicationProofSigner(privateKey,'420Messenger',clock),key=secret(capabilityKey);
 const mac=g=>createHmac('sha256',key).update(canonical(g)).digest('base64url');
 async function current(g){
  const s=membershipScope(scope(g)),p=await resolveMembership(s);
  if(p?.approved!==true||p.binding!==digest(canonical(s))||!Number.isSafeInteger(p.expiresAt)||p.expiresAt<=clock()||g.expiresAt<=clock())fail();
  const w=await resolveWallets([g.subject,g.recipient]);if(w[g.subject]!==g.subjectWallet||w[g.recipient]!==g.recipientWallet)fail();await witness.membership(g);
 }
 async function grant(s){
  membershipScope(s);const p=await resolveMembership(s);if(p?.approved!==true||p.binding!==digest(canonical(s))||!Number.isSafeInteger(p.expiresAt))fail();
  const w=await resolveWallets([s.subject,s.recipient]),g={...s,expiresAt:Math.min(s.expiresAt,p.expiresAt),subjectWallet:w[s.subject],recipientWallet:w[s.recipient]};
  if(!addr(g.subjectWallet)||!addr(g.recipientWallet)||g.subjectWallet===g.recipientWallet||g.expiresAt<=clock())fail();
  g.conversationId=await witness.conversationId(g);if(!hex(g.conversationId))fail();await current(g);return {...g,capability:mac(g)};
 }
 async function checked(g,action){
  record(g,[...membershipFields,'subjectWallet','recipientWallet','conversationId','capability']);const {capability,...bare}=g;
  if(typeof capability!=='string'||capability.length!==43||!timingSafeEqual(Buffer.from(mac(bare)),Buffer.from(capability))||g.action!==action)fail();await current(g);return bare;
 }
 function envelope(g,e,cmd){
  record(e,['version','tripId','conversationId','sender','recipient','commandId','keyId','iv','ciphertext','tag']);
  if(e.version!==1||e.tripId!==g.tripId||e.conversationId!==g.conversationId||e.sender!==g.subject||e.recipient!==g.recipient||e.commandId!==cmd||!id(e.keyId))fail();
  for(const [k,min,max] of [['iv',16,16],['tag',22,22],['ciphertext',2,6000]])if(typeof e[k]!=='string'||e[k].length<min||e[k].length>max||!/^[A-Za-z0-9_-]+$/.test(e[k])||Buffer.from(e[k],'base64url').toString('base64url')!==e[k])fail();
 }
 function project(row){return {messageId:row.message_id,sequence:Number(row.sequence),senderWallet:row.sender_wallet,envelopeHash:row.envelope_hash,storageRefHash:row.storage_ref_hash,envelope:row.envelope,status:'ACCEPTED'}}
 async function send(p){
  record(p,['grant','commandId','envelope']);const g=await checked(p.grant,'trip.message.send');if(!id(p.commandId))fail();envelope(g,p.envelope,p.commandId);
  const eh=messengerEnvelopeHash(p.envelope),db=await pool.connect();let row;
  try{await db.query('BEGIN');await db.query("SET LOCAL lock_timeout='3s'");await db.query('SELECT pg_advisory_xact_lock(hashtext($1))',[g.conversationId+g.subjectWallet]);
   row=(await db.query('SELECT * FROM liftd_messenger.messages WHERE conversation_id=$1 AND sender_wallet=$2 AND command_id=$3',[g.conversationId,g.subjectWallet,p.commandId])).rows[0];
   if(row&&row.envelope_hash!==eh)fail('COMMAND_CONFLICT',409);
   if(!row){const pending=(await db.query("SELECT 1 FROM liftd_messenger.messages WHERE conversation_id=$1 AND sender_wallet=$2 AND status='pending'",[g.conversationId,g.subjectWallet])).rows[0];if(pending)fail('PENDING_COMMAND',409);
    await current(g);const seq=await witness.nextSequence(g),ref='0x'+randomBytes(32).toString('hex');
    row=(await db.query("INSERT INTO liftd_messenger.messages(conversation_id,sender_wallet,command_id,sequence,envelope_hash,storage_ref_hash,envelope,status) VALUES($1,$2,$3,$4,$5,$6,$7,'pending') RETURNING *",[g.conversationId,g.subjectWallet,p.commandId,seq,eh,ref,p.envelope])).rows[0];
   }await db.query('COMMIT');
  }catch(e){await db.query('ROLLBACK').catch(()=>{});throw e}finally{db.release()}
  await current(g);
  if(row.status==='pending'){
   const seq=Number(row.sequence),expected=await witness.messageId(g,seq,eh);
   let committed=await witness.committed(g,seq);
   if(committed===zero){const intent=await witness.envelopeIntent(g,{sequence:seq,envelopeHash:eh,storageRefHash:row.storage_ref_hash});await current(g);
    await executeWallet({commandId:digest(canonical({domain:'liftd-messenger',conversationId:g.conversationId,sender:g.subjectWallet,commandId:p.commandId})),intent,scope:scope(g)});
    committed=await witness.committed(g,seq);
   }
   if(committed!==expected)fail('MESSENGER_FINALITY_REQUIRED',503);
   const result=project({...row,message_id:committed});await witness.messages(g,[result]);await current(g);
   await pool.query("UPDATE liftd_messenger.messages SET status='committed',message_id=$2 WHERE row_id=$1 AND (message_id IS NULL OR message_id=$2)",[row.row_id,committed]);row={...row,message_id:committed};
  }
  const result=project(row);await witness.messages(g,[result]);await current(g);return result;
 }
 async function read(p){record(p,['grant','cursor','limit']);const g=await checked(p.grant,'trip.message.read');
  if(!Number.isSafeInteger(p.limit)||p.limit<1||p.limit>5||p.cursor!==null&&(typeof p.cursor!=='string'||!/^\d{1,18}$/.test(p.cursor)))fail();
  const rows=(await pool.query("SELECT * FROM liftd_messenger.messages WHERE conversation_id=$1 AND status='committed' AND sender_wallet=ANY($2::text[]) AND ($3::bigint IS NULL OR row_id<$3) ORDER BY row_id DESC LIMIT $4",[g.conversationId,[g.subjectWallet,g.recipientWallet],p.cursor,p.limit+1])).rows;
  const messages=rows.slice(0,p.limit).reverse().map(project);await witness.messages(g,messages);await current(g);return {messages,nextCursor:rows.length>p.limit?String(rows[p.limit-1].row_id):null};
 }
 return Object.freeze({async handle(req){record(req,['schema','operation','nonce','payload']);if(req.schema!=='liftd-communication/v1'||!id(req.nonce)||!['grant','read','send'].includes(req.operation))fail();const result=await ({grant,read,send}[req.operation])(req.payload);return sign(req,result)}});
}
