import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync,randomBytes} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {createDatabasePool} from '../../src/postgres-store.mjs';
import {createLiftdMessengerOwner,createMessengerWalletDirectory} from '../../src/messenger-transport-owner.mjs';
import {createMessengerCipher,createCanonicalMessengerProvider} from '../../src/canonical-messenger-provider.mjs';
import {digest} from '../../src/communication-proof.mjs';
import {canonical} from '../../src/canonical.mjs';
const hex=n=>'0x'+n.toString(16).padStart(64,'0'),addr=n=>'0x'+n.toString(16).padStart(40,'0');
test('actual PostgreSQL Messenger owner: encrypted journal, canonical executor boundary, retry, restart and scoped revocation',async()=>{
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});
 try{
  await pool.query(readFileSync(new URL('../../messenger-authority/schema.sql',import.meta.url),'utf8'));
  const k=generateKeyPairSync('ed25519'),privateKey=k.privateKey.export({type:'pkcs8',format:'pem'}),publicKey=k.publicKey.export({type:'spki',format:'pem'});
  const capabilityKey=randomBytes(32).toString('base64'),cipher=createMessengerCipher({keys:{v1:randomBytes(32).toString('base64')},activeKey:'v1',contextKey:randomBytes(32).toString('base64')});
  const tripId='trip_'+process.pid,conversationId=hex(process.pid),wallets={rider1:addr(1),driver1:addr(2),driver2:addr(3)};
  let state='ASSIGNED',driver='driver1',revision=1,revoked=false,executions=0,failAfterCommit=true,sequence=0;const committed=new Map();
  // Controlled chain/Identity adapters isolate actual durable owner behavior. Never used in production.
  const witness={conversationId:async()=>conversationId,membership:async g=>{assert.equal(g.conversationId,conversationId)},messageId:async(g,s)=>hex(s+1000),nextSequence:async()=>sequence+1,committed:async(g,s)=>committed.get(s)??hex(0),envelopeIntent:async(g,p)=>({target:addr(99),value:'0',controller:g.subjectWallet,sequence:p.sequence,envelopeHash:p.envelopeHash,storageRefHash:p.storageRefHash}),messages:async(g,rows)=>{for(const m of rows)assert.equal(committed.get(m.sequence),m.messageId)}};
  const config={pool,witness,privateKey,capabilityKey,clock:()=>100,resolveWallets:async ids=>Object.fromEntries(ids.map(id=>[id,wallets[id]])),
   resolveMembership:async g=>({approved:!revoked&&state==='ASSIGNED'&&g.tripId===tripId&&g.tripRevision===revision&&((g.subject==='rider1'&&g.recipient===driver)||(g.subject===driver&&g.recipient==='rider1')),binding:digest(canonical(g)),expiresAt:130}),
   executeWallet:async q=>{executions++;assert.equal(q.intent.controller,addr(1));assert.equal(q.scope.subject,'rider1');assert.equal(q.commandId.length,64);sequence=q.intent.sequence;committed.set(sequence,hex(sequence+1000));if(failAfterCommit){failAfterCommit=false;throw Error('interrupted response')}}};
  let owner=createLiftdMessengerOwner(config);const call=q=>owner.handle(q);const client=createCanonicalMessengerProvider({grantCall:call,readCall:call,sendCall:call,publicKey,cipher,witness,clock:()=>100});
  const g=(action,subject='rider1',recipient=driver)=>({tripId,tripRevision:revision,subject,recipient,accountId:subject,action,sessionId:'session1',deviceId:'device1',recoveryEpoch:1,tokenDigest:'a'.repeat(64),expiresAt:140});
  const send=await client.authorizeTrip(g('trip.message.send'));
  const p={grant:send,tripId,commandId:'msg1',sender:'rider1',text:'private message'};
  await assert.rejects(()=>client.send(p));owner=createLiftdMessengerOwner(config);
  assert.equal((await client.send(p)).messageId,hex(1001));assert.equal((await client.send(p)).messageId,hex(1001));assert.equal(executions,1);
  await assert.rejects(()=>client.send({...p,text:'changed'}));
  const stored=(await pool.query('SELECT envelope,status FROM liftd_messenger.messages WHERE conversation_id=$1',[conversationId])).rows;assert.equal(stored.length,1);assert.equal(stored[0].status,'committed');assert.ok(!JSON.stringify(stored).includes('private message'));
  const read=await client.authorizeTrip(g('trip.message.read','driver1','rider1'));assert.deepEqual((await client.read({grant:read,tripId})).messages,[{id:hex(1001),tripId,sender:'rider1',text:'private message'}]);
  driver='driver2';revision=2;await assert.rejects(()=>client.read({grant:read,tripId}));await assert.rejects(()=>client.send(p));
  state='CANCELLED';await assert.rejects(()=>client.authorizeTrip(g('trip.message.read')));state='COMPLETED';await assert.rejects(()=>client.authorizeTrip(g('trip.message.read')));
  state='ASSIGNED';revoked=true;await assert.rejects(()=>client.authorizeTrip(g('trip.message.read')));
 }finally{await pool.end()}
});
