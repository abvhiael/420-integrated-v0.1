import test from 'node:test';
import assert from 'node:assert/strict';
import {createOperationalSession} from '../src/operational-session.mjs';
import {createRiderApi} from '../src/rider-api.mjs';
import {createRiderJourney} from '../src/rider-journey.mjs';
import {createDriverJourney} from '../src/driver-journey.mjs';
import {createMobileIntegratedConsumers} from '../src/integrated-consumers.mjs';
const token='a'.repeat(43);
function setup(){
 let data=null,role='rider',revoked=false,account='rider1',n=0,revokes=0,unavailable=false;
 const store={read:async()=>data,write:async v=>{data=v},clear:async()=>{data=null}};
 const s=createOperationalSession({store,signIn:async()=>token,revoke:async()=>{revokes++;if(unavailable)throw Error('OFFLINE')},nonce:()=>String(++n),clock:()=>100,request:async(body,t)=>{assert.equal(t,token);if(revoked)throw Error('REVOKED');return {active:true,role,subject:account,accountId:account,sessionId:'session1',deviceId:'device1',recoveryEpoch:0,expiresAt:130,nonce:body.nonce}}});
 return {s,data:()=>data,role:v=>{role=v},account:v=>{account=v},revoke:()=>{revoked=true},offline:()=>{unavailable=true},revokes:()=>revokes};
}
test('opaque session role is server granted, fresh on every action, invalidation and local erasure are explicit',async()=>{
 const x=setup();await assert.rejects(x.s.signIn('driver'));assert.equal(x.data(),null);await x.s.signIn('rider');assert.equal(await x.s.accessToken(),token);
 x.s.suspend();assert.equal(x.s.getStatus(),null);await assert.rejects(x.s.accessToken());await x.s.resume('rider');
 x.revoke();await assert.rejects(x.s.withFreshRole('rider',async()=>assert.fail('revoked action')));assert.equal(x.s.getStatus(),null);
 x.offline();assert.deepEqual(await x.s.logout(),{localErased:true,remoteRevoked:false});assert.equal(x.data(),null);assert.equal(x.revokes(),1)
});
test('role/account binding cannot be replaced on resume; background invalidates pending responses',async()=>{
 const x=setup();await x.s.signIn('rider');x.s.suspend();x.account('foreign');await assert.rejects(x.s.resume('rider'));assert.equal(x.data(),null);
 x.account('rider1');await x.s.signIn('rider');let release,entered;const ready=new Promise(r=>entered=r);const p=x.s.withFreshRole('rider',async()=>{entered();await new Promise(r=>release=r);return 'private'});await ready;x.s.suspend();release();await assert.rejects(p,/SESSION_CHANGED/);assert.equal(x.s.getStatus(),null);
});
test('actual HTTP consumer sends opaque bearer, canonical location lookup and CAS preferences without overwriting unrelated settings',async()=>{
 const calls=[];const api=createRiderApi({origin:'https://liftd.example/',accessToken:async()=>token,fetchImpl:async(u,o)=>{calls.push([u,o]);return Response.json(o.method==='GET'?{revision:4,preferences:{tripNotifications:true,contactMethod:'email'}}:o.method==='PUT'?{preferences:JSON.parse(o.body).preferences}:[])}});
 await api.lookup({subject:'rider1'},'address');const prefs=await api.savePreferences({accountId:'rider1'},{largeText:true});assert.equal(prefs.tripNotifications,true);assert.equal(JSON.parse(calls[2][1].body).expectedRevision,4);assert.equal(calls[0][1].headers.authorization,'Bearer '+token)
});
test('recovery reads only existing server trip and rejects a foreign trip or automatic booking',async()=>{
 const x=setup();await x.s.signIn('rider');let calls=0;const trip={id:'trip1',riderId:'rider1',driverId:null,vehicleId:null,routeRef:'route1',state:'REQUESTED',revision:0};
 const j=createRiderJourney({session:x.s,api:{readTrip:async()=>{calls++;return trip}},commandId:()=> 'command1',recovery:{read:async()=>({subject:'rider1',tripId:'trip1',pending:true}),write:async()=>{}}});
 assert.equal(await j.savedTrip(),'trip1');assert.equal((await j.recoverTrip('trip1')).state,'REQUESTED');assert.equal(calls,1);await assert.rejects(j.recoverTrip('foreign'),/TRIP_ACK_MISMATCH/);
});
