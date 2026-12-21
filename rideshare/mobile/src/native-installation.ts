import * as Application from 'expo-application';
import * as SecureStore from 'expo-secure-store';
import {eraseNativePrivateState} from './native-erasure';
const key='liftd.mobile.installation.v1';
let running:Promise<void>|null=null;
// iOS Keychain entries may survive reinstall. Bind credential use to the OS
// installation timestamp, not an advertising ID or a self-asserted device ID.
export function verifyNativeInstallation(){
 if(!running)running=(async()=>{
  const t=await Application.getInstallationTimeAsync();const marker=String(t.getTime());
  if(!/^\d{12,16}$/.test(marker))throw Error('INSTALLATION_UNAVAILABLE');
  const previous=await SecureStore.getItemAsync(key,{keychainService:key});
  if(previous!==marker){await eraseNativePrivateState();await SecureStore.setItemAsync(key,marker,{keychainService:key,keychainAccessible:SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY})}
 })().catch(e=>{running=null;throw e});
 return running
}
