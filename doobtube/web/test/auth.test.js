import test from 'node:test';import assert from 'node:assert/strict';
import {SessionClient,validateSession,AUTH_ORIGIN} from '../core/auth.js';
import {MediaService} from '../core/service.js';
const network={chainId:420,network:'testnet'},account='0x'+'a'.repeat(40),subject='23456789-1234-4234-8234-123456789abc';
const session={account:subject,wallet:account,walletVerified:true,financialAuthority:false,...network,expiresAt:Math.floor(Date.now()/1000)+600};
function response(data){return {ok:true,headers:{get:()=> 'application/json'},text:async()=>JSON.stringify(data)};}
test('account and wallet authority cannot be conflated',()=>{
 assert.equal(validateSession(session,network).wallet,account);
 for(const x of [{financialAuthority:true},{chainId:421},{network:'mainnet'},{account:'foreign'},{expiresAt:1},{walletVerified:false}])assert.throws(()=>validateSession({...session,...x},network));
 assert.throws(()=>new SessionClient({expected:network,origin:'https://other.example'}));
});
test('wallet signing challenge exact origin and network, stale proof rejected',async()=>{
 let changed=false,signs=0,verified=0;
 const provider={async request({method,params}){if(method==='eth_accounts')return [changed?'0x'+'b'.repeat(40):account];if(method==='eth_chainId')return '0x1a4';if(method==='eth_getCode')return '0x';if(method==='personal_sign'){signs++;assert.equal(params[1],account);changed=true;return '0x'+'1'.repeat(130);}}};
 const message='DoobTube application session\nOrigin: '+AUTH_ORIGIN+'\nApplication: doobtube\nAccount: '+subject+'\nChain ID: 420\nNetwork: testnet\nWallet: '+account+'\nKind: eoa\nNonce: example\nExpires (Unix): 1\nPurpose: prove control for DoobTube application API access only. No transaction, spending, contract execution or financial authority.';
 const client=new SessionClient({expected:network,origin:AUTH_ORIGIN,fetchImpl:async(path,o)=>{assert.equal(o.credentials,'same-origin');assert.equal(o.redirect,'error');if(path.endsWith('challenge'))return response({message,expiresAt:Math.floor(Date.now()/1000)+100});if(path.endsWith('verify')){verified++;return response(session);}throw Error('unexpected');}});
 await assert.rejects(()=>client.prove(provider,{account,chainId:'0x1a4'}),/Wallet changed/);
 assert.equal(signs,1);assert.equal(verified,0);assert.equal(client.value,null);
});
test('late account response cannot restore invalidated session',async()=>{
 let release;const client=new SessionClient({expected:network,origin:AUTH_ORIGIN,fetchImpl:()=>new Promise(r=>release=r)});
 const pending=client.refresh();client.invalidate();release(response(session));await assert.rejects(pending,/Session changed/);assert.equal(client.value,null);
});

test('optional profile is display-only and cannot substitute another wallet',async()=>{
 const id='0x'+'a'.repeat(64),result={profileId:id,wallet:account,chainId:420,displayOnly:true,finalizedBlockHash:'0x'+'b'.repeat(64)};
 let current=result;
 const client=new SessionClient({expected:network,origin:AUTH_ORIGIN,fetchImpl:async()=>response(current)});
 client.value=validateSession(session,network);
 assert.equal((await client.profile(id)).displayOnly,true);
 current={...result,wallet:'0x'+'b'.repeat(40)};await assert.rejects(()=>client.profile(id),/Untrusted/);
 current={...result,displayOnly:false};await assert.rejects(()=>client.profile(id),/Untrusted/);
});
