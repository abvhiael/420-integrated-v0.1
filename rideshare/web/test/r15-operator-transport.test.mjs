import test from 'node:test';
import assert from 'node:assert/strict';
import {createOperatorTransport} from '../operator-console.mjs';
test('operator transport accepts opaque canonical credentials, preserves legacy compatibility and rejects invalid sessions and paths',async()=>{
 const operator={status:'authenticated',subject:'operator_a',roles:['operator']};
 let token=Buffer.alloc(32,8).toString('base64url'),calls=0;
 const fetchImpl=async(u,opts)=>{calls++;assert.equal(u.origin,'https://liftd.example');assert.equal(opts.credentials,'omit');assert.equal(opts.redirect,'error');assert.equal(opts.headers.authorization,'Bearer '+token);return {ok:true,json:async()=>({observed:true})}};
 const call=createOperatorTransport(operator,{getAccessToken:async()=>token},{origin:'https://liftd.example',fetchImpl});
 assert.deepEqual(await call('trip_a'),{observed:true});token='a.b.c';await call('trip_a','/incidents');
 token='invalid';await assert.rejects(()=>call('trip_a'));await assert.rejects(()=>call('../trip'));
 await assert.rejects(()=>call('trip_a','/unknown'));assert.equal(calls,2);
 const rider=createOperatorTransport({...operator,roles:['rider']},{getAccessToken:async()=>token},{origin:'https://liftd.example',fetchImpl});
 await assert.rejects(()=>rider('trip_a'));assert.equal(calls,2);
});
