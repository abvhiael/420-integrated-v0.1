import React,{useState} from 'react';
import {View,Text,Pressable,AppState,Linking,StyleSheet} from 'react-native';
import * as SecureStore from 'expo-secure-store';
import * as Application from 'expo-application';
import * as Location from 'expo-location';
import * as Notifications from 'expo-notifications';
import {createOperationalSession} from './operational-session.mjs';
import {createRiderApi} from './rider-api.mjs';
import {createRiderJourney} from './rider-journey.mjs';
import {parseExternalLink} from './hardening-policy.mjs';
import {safePushEnvelope} from './integrated-consumers.mjs';
import {theme} from './theme';
const key='liftd.r13.qualification';
const requireCheck=(value:unknown)=>{if(!value)throw Error('QUALIFICATION_ASSERTION')};
// Synthetic data, isolated from operational keychain service and release admission.
export default function NativeQualification(){
 const [status,setStatus]=useState('Not run'),[busy,setBusy]=useState(false);
 async function run(){
  if(busy)return;setBusy(true);setStatus('Running native checks');
  const store={async read(){const v=await SecureStore.getItemAsync(key,{keychainService:key});return v?JSON.parse(v):null},async write(v:unknown){await SecureStore.setItemAsync(key,JSON.stringify(v),{keychainService:key,keychainAccessible:SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY})},async clear(){await SecureStore.deleteItemAsync(key,{keychainService:key})}};
  let stage='secure_store_clear';
  try{
   await store.clear();stage='installation_binding';const install=await Application.getInstallationTimeAsync();requireCheck(Number.isFinite(install.getTime()));
   const token='a'.repeat(43);let revoked=false,n=0;
   const session=createOperationalSession({store,signIn:async()=>token,revoke:async()=>{revoked=true},nonce:()=>String(++n),clock:()=>100,request:async(body:any,value:string)=>{requireCheck(value===token);if(revoked)throw Error('REVOKED');return {active:true,role:'rider',subject:'synthetic_rider',accountId:'synthetic_rider',sessionId:'synthetic_session',deviceId:'synthetic_device',recoveryEpoch:0,expiresAt:130,nonce:body.nonce}}});
   stage='secure_store_roundtrip';await session.signIn('rider');requireCheck((await store.read()).token===token);session.suspend();requireCheck(session.getStatus()===null);await session.resume('rider');
   stage='authenticated_trip_recovery';let called=0;const api=createRiderApi({origin:'https://fixture.invalid/',accessToken:session.accessToken,fetchImpl:async(_url:any,options:any)=>{called++;requireCheck(options.headers.authorization==='Bearer '+token);return {ok:true,headers:{get:()=> 'application/json'},text:async()=>JSON.stringify({id:'synthetic_trip',riderId:'synthetic_rider',driverId:null,vehicleId:null,routeRef:'synthetic_route',state:'REQUESTED',revision:0})} as any}});
   const rider=createRiderJourney({session,api,commandId:()=> 'synthetic_command'});requireCheck((await rider.recoverTrip('synthetic_trip')).state==='REQUESTED');requireCheck(called===1);
   stage='suspended_session_denial';session.suspend();let denied=false;try{await rider.recoverTrip('synthetic_trip')}catch{denied=true}requireCheck(denied&&called===1);rider.reset();
   stage='secure_logout';await session.resume('rider');const erased=await session.logout();requireCheck(erased.localErased&&erased.remoteRevoked&&await store.read()===null);
   stage='native_permission_query';const loc=await Location.getForegroundPermissionsAsync(),push=await Notifications.getPermissionsAsync();requireCheck(typeof loc.granted==='boolean'&&typeof push.granted==='boolean');requireCheck(AppState.currentState==='active');
   stage='link_and_notification_policy';requireCheck(!parseExternalLink('liftd-preview://trip?role=driver'));requireCheck(!parseExternalLink('liftd-preview://callback?code=code&state=a&token=secret'));requireCheck(safePushEnvelope({type:'liftd.trip.status',tripId:'synthetic_trip',state:'REQUESTED',revision:0}).revision===0);
   setStatus('Native credential and recovery checks passed')
  }catch{setStatus('Native credential and recovery checks failed: '+stage)}finally{await store.clear().catch(()=>{});setBusy(false)}
 }
 return <View style={styles.root}><Pressable accessibilityRole="button" accessibilityLabel="Run native qualification checks" disabled={busy} onPress={()=>void run()} style={styles.button}><Text style={styles.label}>Run native qualification checks</Text></Pressable><Text accessibilityLiveRegion="polite" style={styles.result}>{status}</Text></View>
}
const styles=StyleSheet.create({root:{gap:8},button:{minHeight:52,padding:12,backgroundColor:theme.forest,borderRadius:8},label:{color:theme.white,fontWeight:'700'},result:{color:theme.ink,fontWeight:'700',backgroundColor:theme.white,padding:8}});
