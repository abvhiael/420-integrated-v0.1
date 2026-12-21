import * as Location from 'expo-location';
import * as Notifications from 'expo-notifications';
import {Platform,AppState} from 'react-native';
import {safePushEnvelope} from './integrated-consumers.mjs';
// Only a user-initiated foreground action can read a location. Never track in background.
export async function currentPickup(){
 if(AppState.currentState!=='active')throw Error('LOCATION_DENIED');
 const p=await Location.requestForegroundPermissionsAsync();if(!p.granted||AppState.currentState!=='active')throw Error('LOCATION_DENIED');
 const last=await Location.getCurrentPositionAsync({accuracy:Location.Accuracy.Balanced});
 if(AppState.currentState!=='active'||Date.now()-last.timestamp>30000||!Number.isFinite(last.coords.latitude)||!Number.isFinite(last.coords.longitude))throw Error('LOCATION_DENIED');
 return {label:'Current pickup location',source:'device',latitude:last.coords.latitude,longitude:last.coords.longitude,precision:'approximate'}
}
export const nativeNotificationPermission={async request(){
 if(AppState.currentState!=='active')return false;
 if(Platform.OS==='android')await Notifications.setNotificationChannelAsync('liftd-trip',{name:'LIFTd trip updates',importance:Notifications.AndroidImportance.DEFAULT,lockscreenVisibility:Notifications.AndroidNotificationVisibility.SECRET});
 const current=await Notifications.getPermissionsAsync();const result=current.granted?current:await Notifications.requestPermissionsAsync({ios:{allowAlert:true,allowBadge:false,allowSound:false}});
 return result.granted&&AppState.currentState==='active'
}};
// No remote registration is inferred from OS permission. Only allowlisted status hints;
// a hint does not navigate, restore a session or authorize a trip.
export function subscribeNativeNotificationHints(onHint:()=>void){
 const s=Notifications.addNotificationResponseReceivedListener(event=>{try{safePushEnvelope(event.notification.request.content.data);onHint()}catch{/* reject private/forged shape */}});
 return ()=>s.remove()
}
