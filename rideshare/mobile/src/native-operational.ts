import * as SecureStore from 'expo-secure-store';
import * as Crypto from 'expo-crypto';
import * as WebBrowser from 'expo-web-browser';
import {createOperationalSession} from './operational-session.mjs';
import {parseExternalLink} from './hardening-policy.mjs';
import {verifyNativeInstallation} from './native-installation';
import {eraseNativePrivateState} from './native-erasure';
import {createNativeRider} from './native-rider';
import {createNativeDriver} from './native-driver';
import {createNativeIntegrations} from './native-integrations';

const key='liftd.mobile.authority.v1';
const store={
 async read(){await verifyNativeInstallation();const v=await SecureStore.getItemAsync(key,{keychainService:key});if(!v)return null;try{return JSON.parse(v)}catch{await SecureStore.deleteItemAsync(key,{keychainService:key});throw Error('SESSION_STORE_CORRUPT')}},
 async write(v:unknown){await verifyNativeInstallation();await SecureStore.setItemAsync(key,JSON.stringify(v),{keychainService:key,keychainAccessible:SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY})},
 async clear(){await SecureStore.deleteItemAsync(key,{keychainService:key})}
};
const random=()=>Array.from(Crypto.getRandomBytes(32),b=>b.toString(16).padStart(2,'0')).join('');
export function createNativeOperational(approvedOrigin:string,permission:{request:()=>Promise<boolean>}){
 const base=new URL(approvedOrigin);
 if(base.protocol!=='https:'||!base.hostname.endsWith('.420integrated.org')||base.username||base.password||base.search||base.hash||base.pathname!=='/'||base.port)throw Error('UNAPPROVED_ENDPOINT');
 async function call(path:string,body:unknown,token?:string){
  const u=new URL('/v1/rideshare/mobile/'+path,base);const ctl=new AbortController(),timer=setTimeout(()=>ctl.abort(),8000);
  try{const res=await fetch(u.href,{method:'POST',redirect:'error',credentials:'omit',cache:'no-store',signal:ctl.signal,headers:{'content-type':'application/json',accept:'application/json',...(token?{authorization:'Bearer '+token}:{})},body:JSON.stringify(body)});if(!res.ok||res.headers.get('content-type')?.split(';')[0]!=='application/json')throw Error('MOBILE_AUTHORITY_UNAVAILABLE');const v=await res.text();if(v.length>8192)throw Error('RESPONSE_TOO_LARGE');return JSON.parse(v)}finally{clearTimeout(timer)}
 }
 const session=createOperationalSession({store,nonce:random,request:(body:any,token:string)=>call('session',body,token),revoke:(token:string)=>call('revoke',{},token),signIn:async()=>{
  await verifyNativeInstallation();const verifier=random()+random(),b64=await Crypto.digestStringAsync(Crypto.CryptoDigestAlgorithm.SHA256,verifier,{encoding:Crypto.CryptoEncoding.BASE64});
  const challenge=b64.replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'');
  const started=await call('start',{challenge}),url=new URL(started.authorizationUrl);
  if(url.origin!=='https://auth.420integrated.org'||url.pathname!=='/sso/authorize'||url.searchParams.get('app')!=='liftd'||url.searchParams.get('code_challenge')!==challenge||url.searchParams.get('state')!==started.state||url.searchParams.get('redirect_uri')!==new URL('/v1/rideshare/mobile/callback',base).href)throw Error('AUTHORIZATION_DENIED');
  const res=await WebBrowser.openAuthSessionAsync(url.href,'liftd-preview://callback');
  if(res.type!=='success'||!parseExternalLink(res.url))throw Error('AUTHORIZATION_DENIED');
  const cb=new URL(res.url);if(cb.searchParams.get('state')!==started.state)throw Error('AUTHORIZATION_DENIED');
  return (await call('exchange',{code:cb.searchParams.get('code'),state:started.state,verifier})).accessToken
 }});
 const accessToken=()=>session.accessToken();
 const recoveryKey='liftd.mobile.recovery.v1';const recovery={async read(){await verifyNativeInstallation();const v=await SecureStore.getItemAsync(recoveryKey,{keychainService:recoveryKey});if(!v)return null;try{return JSON.parse(v)}catch{await SecureStore.deleteItemAsync(recoveryKey,{keychainService:recoveryKey});throw Error('RECOVERY_STORE_CORRUPT')}},async write(v:unknown){await verifyNativeInstallation();await SecureStore.setItemAsync(recoveryKey,JSON.stringify(v),{keychainService:recoveryKey,keychainAccessible:SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY})}};
 const rider=createNativeRider({session,approvedOrigin,accessToken,recovery}),driver=createNativeDriver({session,approvedOrigin,accessToken}),integrations=createNativeIntegrations({session,approvedOrigin,accessToken,permission});
 function suspend(){session.suspend();rider.reset();driver.suspend();integrations.clear()}
 return Object.freeze({session,rider,driver,integrations,suspend,async logout(){suspend();try{return await session.logout()}finally{await eraseNativePrivateState()}}})
}
