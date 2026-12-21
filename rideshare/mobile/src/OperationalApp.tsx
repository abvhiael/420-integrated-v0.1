import React,{useEffect,useMemo,useRef,useState} from 'react';
import {AppState,SafeAreaView,ScrollView,View,Text,Pressable,StyleSheet,Linking} from 'react-native';
import {createNativeOperational} from './native-operational';
import {nativeNotificationPermission,subscribeNativeNotificationHints,currentPickup} from './native-permissions';
import {parseExternalLink} from './hardening-policy.mjs';
import RiderScreen from './RiderScreen';
import DriverScreen from './DriverScreen';
import {theme} from './theme';
type Role='rider'|'driver';
export default function OperationalApp({origin}:{origin:string}){
 const app=useMemo(()=>createNativeOperational(origin,nativeNotificationPermission),[origin]);
 const [role,setRole]=useState<Role|null>(null),[busy,setBusy]=useState(false),[status,setStatus]=useState('Sign in through 420ID. No public rides or payment admission.');
 const [resumeRole,setResumeRole]=useState<Role|null>(null),epoch=useRef(0),authenticating=useRef(false),foreground=useRef(AppState.currentState==='active');
 const suspend=()=>{epoch.current++;app.suspend();setRole(null);setStatus('Session suspended. Revalidate before accessing trip services.');void app.session.recoverRole().then((v:any)=>setResumeRole(v)).catch(()=>setResumeRole(null))};
 useEffect(()=>{
  // Cold launch requires explicit user action. Stored credentials are never authority.
  void app.session.recoverRole().then((v:any)=>setResumeRole(v)).catch(()=>setResumeRole(null));
  const invalidated=app.session.subscribeInvalidation(()=>{setRole(null);app.rider.reset();app.driver.suspend();app.integrations.clear();setStatus('Session unavailable. Revalidate before accessing trip services.')});
  const state=AppState.addEventListener('change',next=>{foreground.current=next==='active';if(next!=='active'&&!authenticating.current)suspend()});
  const link=Linking.addEventListener('url',e=>{if(!authenticating.current||!parseExternalLink(e.url))return;/* only the pending OS browser session can consume the callback */});
  const notifications=subscribeNativeNotificationHints(()=>{if(foreground.current)setStatus('Trip update received. Refresh through your verified session.');});
  return()=>{state.remove();link.remove();notifications();invalidated();app.suspend();epoch.current++};
 },[app]);
 async function login(next:Role,resume=false){
  if(busy||!foreground.current)return;setBusy(true);authenticating.current=!resume;const e=++epoch.current;setRole(null);
  try{const s=await (resume?app.session.resume(next):app.session.signIn(next));if(e!==epoch.current||AppState.currentState!=='active'||s.role!==next){app.suspend();throw Error('SESSION_CHANGED')}setRole(next);setResumeRole(next);setStatus('Verified testnet session. Service authorization remains server-owned.')}
  catch{app.suspend();setStatus('Sign-in or session verification denied. No service is authorized.')}
  finally{authenticating.current=false;setBusy(false)}
 }
 async function logout(){setRole(null);setBusy(true);epoch.current++;try{const r=await app.logout();setResumeRole(null);setStatus(r.remoteRevoked?'Signed out. Local credentials erased.':'Local credentials erased. Remote revocation was not confirmed.')}catch{setStatus('Local erasure incomplete. Session blocked; retry sign-out.')}finally{setBusy(false)}}
 return <SafeAreaView style={styles.root}><ScrollView contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
  <Text accessibilityRole="header" style={styles.title}>LIFTd Testnet</Text><Text style={styles.notice}>CONTROLLED TESTNET — public ride and payment admission disabled</Text>
  <Text accessibilityLiveRegion="polite" style={styles.copy}>{status}</Text>
  {!role?<><Action label="Sign in as rider" enabled={!busy} onPress={()=>void login('rider')}/><Action label="Sign in as driver" enabled={!busy} onPress={()=>void login('driver')}/>{resumeRole?<Action label="Revalidate saved session" enabled={!busy} onPress={()=>void login(resumeRole,true)}/>:null}</>:<View key={role+epoch.current}>{role==='rider'?<RiderScreen journey={app.rider} integrations={app.integrations} currentPickup={currentPickup}/>:<DriverScreen journey={app.driver} integrations={app.integrations}/>}</View>}
  <Action label="Sign out and erase local credentials" enabled={!busy} onPress={()=>void logout()}/>
 </ScrollView></SafeAreaView>
}
function Action({label,enabled,onPress}:{label:string;enabled:boolean;onPress:()=>void}){return <Pressable accessibilityRole="button" accessibilityLabel={label} accessibilityState={{disabled:!enabled}} disabled={!enabled} onPress={onPress} style={[styles.button,!enabled&&{opacity:0.5}]}><Text style={styles.buttonText}>{label}</Text></Pressable>}
const styles=StyleSheet.create({root:{flex:1,backgroundColor:theme.cream},page:{padding:24,paddingTop:48,gap:16},title:{fontSize:36,fontWeight:'800',color:theme.forest},notice:{padding:12,backgroundColor:theme.mint,color:theme.ink,fontWeight:'700'},copy:{fontSize:17,color:theme.ink},button:{minHeight:52,padding:14,backgroundColor:theme.forest,borderRadius:8,justifyContent:'center'},buttonText:{color:theme.white,fontWeight:'700',textAlign:'center'}});
