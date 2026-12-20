import test from 'node:test';
import assert from 'node:assert/strict';
import {offerControls} from '../driver-availability-view.mjs';
import {createDriverAvailabilityController} from '../driver-availability-controller.mjs';
import {createOperatorMonitors} from '../../src/operator-monitors.mjs';
const session={status:'authenticated',subject:'driver_1',roles:['driver']};
const item={offerId:'trip_1',tripId:'trip_1',driverId:'driver_1',vehicleId:'vehicle_1',revision:1,expiresAt:130,status:'PENDING'};
const availability={driverId:'driver_1',vehicleId:'vehicle_1',revision:1,online:true,expiresAt:110};
test('browser offer controls reflect actual expiry and permit rejection while unavailable',()=>{
 const view={current:availability,busy:false,disconnected:false};
 assert.deepEqual(offerControls(item,view,100),{accept:true,reject:true});
 assert.deepEqual(offerControls(item,view,110),{accept:false,reject:true});
 assert.deepEqual(offerControls(item,{...view,current:{...availability,online:false}},100),{accept:false,reject:true});
 for(const next of [{...view,busy:true},{...view,disconnected:true}])assert.deepEqual(offerControls(item,next,100),{accept:false,reject:false});
 assert.deepEqual(offerControls(item,view,130),{accept:false,reject:false});
});
test('stale online projection cannot send acceptance but rejection remains available',async()=>{
 let now=100,requests=0,items=[item];const controller=createDriverAvailabilityController({session,clock:()=>now,nonce:()=> 'key_1',api:{readAvailability:async()=>availability,readOffers:async()=>items,respondOffer:async(_id,body)=>{requests++;assert.equal(body.decision,'reject');items=[]}}});
 await controller.refresh();now=110;await assert.rejects(()=>controller.respond(item,'accept'),{code:'AVAILABILITY_EXPIRED'});assert.equal(requests,0);
 await controller.respond(item,'reject');assert.equal(requests,1);assert.equal(controller.snapshot().offers.length,0);
});
test('operator monitor distinguishes unarrived expiration from arrived and active accepted leases',async()=>{
 let state='ASSIGNED',lease={state:'ACCEPTED',expires_at:130};
 const adapters=createOperatorMonitors({pool:{query:async()=>({rows:[lease]})},tripStore:{get:async()=>({id:'trip_1',state})},eligibilityAdapter:{project:async()=>{}},clock:()=>140});
 assert.deepEqual(await adapters.dispatch.read('trip_1'),{status:'CLOSED'});
 state='ARRIVED';assert.deepEqual(await adapters.dispatch.read('trip_1'),{status:'ARRIVED'});
 state='IN_PROGRESS';assert.deepEqual(await adapters.dispatch.read('trip_1'),{status:'ACCEPTED'});
 lease={...lease,state:'CLOSED'};state='CANCELLED';assert.deepEqual(await adapters.dispatch.read('trip_1'),{status:'CLOSED'});
});
