package org.integrated420.doobr
import android.Manifest
import android.app.Activity
import android.app.KeyguardManager
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.text.InputType
import android.view.WindowManager
import android.widget.*
import com.google.firebase.messaging.FirebaseMessaging
import java.util.concurrent.Executors

class MainActivity:Activity(){
 private lateinit var session:MobileSession
 private lateinit var token:EditText
 private lateinit var csrf:EditText
 private lateinit var reference:EditText
 private lateinit var status:TextView
 private lateinit var permissionStatus:TextView
 private val executor=Executors.newSingleThreadExecutor()
 private val handler=Handler(Looper.getMainLooper())
 private var active=false
 private var busy=false
 private var nextRefresh=0L
 private var providerToken:String?=null
 private var lastLocation=false
 private var lastPush=false
 private var trackingConsent=false // never set true until independently approved route integration
 private val tick=object:Runnable{override fun run(){if(active){session.expire();update();if(session.active()&&System.currentTimeMillis()>=nextRefresh)reconnect();handler.postDelayed(this,1000)}}}
 override fun onCreate(savedInstanceState:Bundle?){
  super.onCreate(savedInstanceState)
  window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
  session=MobileSession(Vault(this),NativeTransport(BuildConfig.DOOBR_ORIGIN,DeviceKey))
  val layout=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL;setPadding(24,24,24,24)}
  fun text(s:String)=TextView(this).apply{text=s;layout.addView(this)}
  fun button(s:String,fn:()->Unit)=Button(this).apply{text=s;setOnClickListener{fn()};layout.addView(this)}
  fun input(label:String,secret:Boolean):EditText{
   text(label);return EditText(this).apply{hint=label;isSaveEnabled=false;setSingleLine();inputType=if(secret)InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD else InputType.TYPE_CLASS_TEXT;layout.addView(this)}
  }
  text("DOOBr native workspace — regulated operations disabled")
  status=text("Disconnected");status.accessibilityLiveRegion=android.view.View.ACCESSIBILITY_LIVE_REGION_POLITE
  permissionStatus=text("Location stopped")
  button("Prepare device key"){runCatching{val digest=sha(DeviceKey.publicKey());status.text="Device key digest: "+digest}.onFailure{status.text="Protected device key unavailable; configure device screen lock"}}
  button("Unlock device key"){val km=getSystemService(KeyguardManager::class.java);@Suppress("DEPRECATION") val intent=km.createConfirmDeviceCredentialIntent("Unlock DOOBr device key","Confirm device credentials");if(intent!=null)startActivityForResult(intent,130) else status.text="Secure device lock required"}
  token=input("Canonical Identity credential",true);csrf=input("Private ingress CSRF context",true)
  button("Connect session"){
   val c=runCatching{Credentials(token.text.toString(),csrf.text.toString())}.getOrNull();token.text.clear();csrf.text.clear()
   if(c==null){status.text="Invalid session handoff";return@button}
   runCatching{session.install(c);reconnect()}.onFailure{status.text="Secure storage unavailable"}
  }
  button("Reconnect"){session.restore();reconnect()}
  reference=input("Server-issued opaque reference",false)
  button("Queue status refresh"){val ref=reference.text.toString();reference.text.clear();runCatching{session.enqueue("REFRESH_STATUS",ref);update()}.onFailure{status.text="Queue denied; authenticated session and opaque UUID required"}}
  button("Request foreground location"){requestPermissions(arrayOf(Manifest.permission.ACCESS_COARSE_LOCATION,Manifest.permission.ACCESS_FINE_LOCATION),110)}
  button("Stop location"){stopLocation();update()}
  button("Request notifications"){if(Build.VERSION.SDK_INT>=33)requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS),120) else update()}
  button("Register notifications"){
   if(!session.active()||!pushAllowed()||!runCatching{PushProvider.configured(this)}.getOrDefault(false)){status.text="Notification registration unavailable";return@button}
   FirebaseMessaging.getInstance().token.addOnSuccessListener{pt->if(active&&session.active()){providerToken=pt;executor.execute{val ok=session.notification(true,pt);runOnUiThread{if(active)status.text=if(ok)"Notifications registered" else "Notification registration denied"}}}}.addOnFailureListener{status.text="Notification provider unavailable"}
  }
  button("Unregister notifications"){
   val pt=providerToken?:return@button
   executor.execute{val ok=session.notification(false,pt);runOnUiThread{if(ok){providerToken=null;FirebaseMessaging.getInstance().deleteToken()};status.text=if(ok)"Notifications unregistered" else "Registration removal unverified"}}
  }
  button("Disconnect session"){disconnect()}
  button("Rotate device key"){disconnect();runCatching{DeviceKey.rotate()}.onFailure{status.text="Device key rotation unavailable"}}
  setContentView(ScrollView(this).apply{isFillViewport=true;addView(layout)})
 }
 private fun pushAllowed()=(Build.VERSION.SDK_INT<33||checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS)==PackageManager.PERMISSION_GRANTED)&&getSystemService(android.app.NotificationManager::class.java).areNotificationsEnabled()
 private fun locationAllowed()=checkSelfPermission(Manifest.permission.ACCESS_COARSE_LOCATION)==PackageManager.PERMISSION_GRANTED||checkSelfPermission(Manifest.permission.ACCESS_FINE_LOCATION)==PackageManager.PERMISSION_GRANTED
 private fun stopLocation(){trackingConsent=false}
 private fun update(){
  val loc=locationAllowed();val push=pushAllowed()
  if((lastLocation&&!loc)||(lastPush&&!push)){stopLocation();session.permissionLost();providerToken=null}
  lastLocation=loc;lastPush=push
  permissionStatus.text="Location stopped; foreground permission: "+if(loc)"granted" else "denied"
  status.text=session.status+" | queued: "+session.pendingCount()
 }
 private fun reconnect(){if(!active||busy)return;busy=true;nextRefresh=System.currentTimeMillis()+30000;status.text="Checking canonical session";executor.execute{session.reconnect();runOnUiThread{busy=false;if(active)update()}}}
 private fun disconnect(){stopLocation();session.revoke();providerToken=null;token.text.clear();csrf.text.clear();reference.text.clear();if(runCatching{PushProvider.configured(this)}.getOrDefault(false))FirebaseMessaging.getInstance().deleteToken();update()}
 override fun onStart(){super.onStart();active=true;session.foreground(true);session.restore();PushProvider.receiver={data->runOnUiThread{if(session.hint(data)&&active){stopLocation();update();if(session.active())reconnect()}}};PushProvider.rotated={runOnUiThread{providerToken=null;status.text="Notification token changed; register again"}};handler.post(tick);reconnect()}
 override fun onStop(){active=false;handler.removeCallbacks(tick);stopLocation();session.foreground(false);token.text.clear();csrf.text.clear();reference.text.clear();PushProvider.receiver=null;PushProvider.rotated=null;super.onStop()}
 override fun onDestroy(){executor.shutdownNow();super.onDestroy()}
 override fun onRequestPermissionsResult(requestCode:Int,permissions:Array<out String>,grantResults:IntArray){
  super.onRequestPermissionsResult(requestCode,permissions,grantResults)
  if(grantResults.isEmpty()||grantResults.none{it==PackageManager.PERMISSION_GRANTED}){stopLocation();session.permissionLost()}
  update()
 }
}
