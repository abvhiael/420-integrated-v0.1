package org.integrated420.smokesignals
import android.content.Context
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Intent
import android.net.Uri
import com.google.firebase.FirebaseApp
import com.google.firebase.FirebaseOptions
import com.google.firebase.messaging.FirebaseMessaging
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
internal object PushProvider{
 fun configured(c:Context):Boolean{
  if(listOf(BuildConfig.SS_FCM_PROJECT,BuildConfig.SS_FCM_APP,BuildConfig.SS_FCM_SENDER,BuildConfig.SS_FCM_API_KEY).any{it.isEmpty()})return false
  if(FirebaseApp.getApps(c).isEmpty())FirebaseApp.initializeApp(c,FirebaseOptions.Builder().setProjectId(BuildConfig.SS_FCM_PROJECT).setApplicationId(BuildConfig.SS_FCM_APP).setGcmSenderId(BuildConfig.SS_FCM_SENDER).setApiKey(BuildConfig.SS_FCM_API_KEY).build())
  FirebaseMessaging.getInstance().isAutoInitEnabled=false;return true
 }
}
class NativePushService:FirebaseMessagingService(){
 override fun onMessageReceived(message:RemoteMessage){
  // Only a generic private-update hint; never display sender, message or wallet data.
  if(message.notification!=null||!validHint(message.data))return
  val v=Vault(this);if(v.get("push")==null||v.get("session")==null)return
  val mgr=getSystemService(NotificationManager::class.java);if(!mgr.areNotificationsEnabled())return
  mgr.createNotificationChannel(NotificationChannel("private_updates","SmokeSignals updates",NotificationManager.IMPORTANCE_DEFAULT))
  val i=Intent(this,MainActivity::class.java).setAction(Intent.ACTION_VIEW).setData(Uri.parse("$ORIGIN/index.html#/alerts"))
  val pi=PendingIntent.getActivity(this,1,i,PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
  runCatching{mgr.notify(1,Notification.Builder(this,"private_updates").setSmallIcon(android.R.drawable.ic_dialog_info).setContentTitle("SmokeSignals").setContentText("Open to check for updates").setVisibility(Notification.VISIBILITY_PRIVATE).setContentIntent(pi).setAutoCancel(true).build())}
 }
 override fun onNewToken(token:String){runCatching{Vault(this).remove("push")}}
}
