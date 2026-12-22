package org.integrated420.doobr
import android.content.Context
import com.google.firebase.FirebaseApp
import com.google.firebase.FirebaseOptions
import com.google.firebase.messaging.FirebaseMessaging
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
internal object PushProvider {
 @Volatile var receiver:((Map<String,String>)->Unit)?=null
 @Volatile var rotated:(()->Unit)?=null
 fun configured(context:Context):Boolean {
  if(listOf(BuildConfig.DOOBR_FCM_PROJECT,BuildConfig.DOOBR_FCM_APP,BuildConfig.DOOBR_FCM_SENDER,BuildConfig.DOOBR_FCM_API_KEY).any{it.isEmpty()})return false
  if(FirebaseApp.getApps(context).isEmpty())FirebaseApp.initializeApp(context,FirebaseOptions.Builder()
   .setProjectId(BuildConfig.DOOBR_FCM_PROJECT).setApplicationId(BuildConfig.DOOBR_FCM_APP)
   .setGcmSenderId(BuildConfig.DOOBR_FCM_SENDER).setApiKey(BuildConfig.DOOBR_FCM_API_KEY).build())
  FirebaseMessaging.getInstance().isAutoInitEnabled=false
  return true
 }
}
class NativePushService:FirebaseMessagingService(){
 override fun onMessageReceived(message:RemoteMessage){
  // Data-only opaque hints; no OS-displayed private notification payload.
  if(message.notification!=null)return
  val data=message.data
  if(data.keys!=setOf("event","opaque_ref")||!opaque(data["opaque_ref"]?:""))return
  if(data["event"]=="SESSION_REVOKED"){Vault(applicationContext).clear()}
  PushProvider.receiver?.invoke(data)
 }
 override fun onNewToken(token:String){PushProvider.rotated?.invoke()}
}
