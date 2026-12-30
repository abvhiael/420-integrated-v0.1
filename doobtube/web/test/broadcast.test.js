import test from 'node:test';
import assert from 'node:assert/strict';
import {validateBroadcast,validateGrant,liveClipPath} from '../core/broadcast.js';
const id='10000000-0000-4000-8000-000000000001',wallet='0x'+'a'.repeat(40);
const now=Date.now(),v={id,controller:wallet,stream_ref:'0x'+'b'.repeat(64),status:'LIVE',protocol:'webm-clip-v1',sequence:1,title:'Fixture',expires_at:new Date(now+300000).toISOString()};
test('DT11 exact session, public clip and scoped grant validation',()=>{
 assert.equal(validateBroadcast(v,wallet,id),v);
 assert.equal(liveClipPath(v),'/native/media/v1/broadcast-viewers/'+id+'/1');
 assert.throws(()=>validateBroadcast(v,'0x'+'c'.repeat(40),id));
 assert.throws(()=>liveClipPath({...v,status:'CLOSED'}));
 const g={session:v,credential:'x'.repeat(43),expires_at:new Date(now+60000).toISOString()};
 assert.equal(validateGrant(g,wallet,id,now).credential,g.credential);
 assert.throws(()=>validateGrant({...g,expires_at:new Date(now-1).toISOString()},wallet,id,now));
 assert.throws(()=>validateGrant({...g,expires_at:new Date(now+92000).toISOString()},wallet,id,now));
});
