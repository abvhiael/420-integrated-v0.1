package org.integrated420.smokesignals

import android.Manifest
import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.content.pm.PackageManager
import android.content.res.ColorStateList
import android.graphics.Color
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.MediaStore
import android.view.View
import android.view.WindowManager
import android.webkit.*
import android.widget.*
import androidx.core.content.FileProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import com.google.firebase.messaging.FirebaseMessaging
import org.json.JSONObject
import java.io.File
import java.util.UUID
import java.util.concurrent.Executors

class MainActivity:Activity(){
 internal lateinit var web:WebView
 internal lateinit var vault:Vault
 private lateinit var status:TextView
 private lateinit var chrome:LinearLayout
 private val executor=Executors.newSingleThreadExecutor()
 private var epoch=0
 private var appForeground=false
 private var verifiedForDisplay=false
 private var lastPushRenew=0L
 private var started=false
 private var subject:String?=null
 private var activeCookie:String?=null
 private var destination="$ORIGIN/index.html#/home"
 private var chooser:ValueCallback<Array<Uri>>?=null
 private var capture:Uri?=null
 private var captureFile:File?=null
 private var opening=false
 private var authBusy=false
 private val charcoal=Color.rgb(25,26,22)
 private val cream=Color.rgb(234,220,197)
 private val sage=Color.rgb(182,199,126)
 override fun onCreate(savedInstanceState:Bundle?){
  super.onCreate(savedInstanceState)
  window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
  vault=Vault(this)
  File(cacheDir,"capture").deleteRecursively()
  chrome=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL;setBackgroundColor(charcoal)}
  val top=LinearLayout(this).apply{gravity=android.view.Gravity.CENTER_VERTICAL;setPadding(8,4,8,4)}
  val logo=ImageView(this).apply{setImageResource(R.drawable.ss_logo);contentDescription="SmokeSignals";adjustViewBounds=true}
  top.addView(logo,LinearLayout.LayoutParams(64,64))
  status=TextView(this).apply{setTextColor(cream);text="SmokeSignals — connecting";accessibilityLiveRegion=View.ACCESSIBILITY_LIVE_REGION_POLITE}
  top.addView(status,LinearLayout.LayoutParams(0,-2,1f));chrome.addView(top)
  val nav=LinearLayout(this).apply{orientation=LinearLayout.HORIZONTAL}
  for((label,path) in listOf("Home" to "/index.html#/home","Explore" to "/index.html#/explore","Compose" to "/signals.html#/new","Alerts" to "/index.html#/alerts","Account" to "/account.html#/me")){
   nav.addView(Button(this).apply{text=label;isAllCaps=false;minHeight=48;minimumWidth=0;setPadding(2,0,2,0);setTextColor(cream);backgroundTintList=ColorStateList.valueOf(Color.rgb(37,38,31));setOnClickListener{navigate(ORIGIN+path)}},LinearLayout.LayoutParams(0,-2,1f))
  }
  chrome.addView(nav)
  val row=LinearLayout(this)
  for((label,fn) in listOf<Pair<String,()->Unit>>("Sign in" to {signIn()},"Share" to {share()},"Wallet" to {external("https://auth.420integrated.org/wallet-setup")},"More" to {more()})){
   row.addView(Button(this).apply{text=label;isAllCaps=false;minHeight=48;minimumWidth=0;setOnClickListener{fn()}},LinearLayout.LayoutParams(0,-2,1f))
  }
  chrome.addView(row)
  web=WebView(this).apply{
   setBackgroundColor(charcoal);visibility=View.INVISIBLE
   settings.javaScriptEnabled=true;settings.domStorageEnabled=false;settings.allowFileAccess=false;settings.allowContentAccess=false
   @Suppress("DEPRECATION") settings.allowFileAccessFromFileURLs=false
   @Suppress("DEPRECATION") settings.allowUniversalAccessFromFileURLs=false
   settings.mixedContentMode=WebSettings.MIXED_CONTENT_NEVER_ALLOW;settings.cacheMode=WebSettings.LOAD_NO_CACHE
   settings.setSupportMultipleWindows(false);settings.javaScriptCanOpenWindowsAutomatically=false;settings.safeBrowsingEnabled=true
   isSaveEnabled=false
   webViewClient=object:WebViewClient(){
    override fun shouldOverrideUrlLoading(v:WebView,req:WebResourceRequest):Boolean{
     if(!req.isForMainFrame)return true
     val raw=req.url.toString()
     if(raw=="$ORIGIN/420id-api/auth/start"){if(req.hasGesture())signIn();return true}
     if(appPage(raw)){destination=raw;return false}
     if(req.hasGesture()&&raw.startsWith("https://"))external(raw)
     return true
    }
    override fun onPageFinished(v:WebView,url:String){if(appForeground&&verifiedForDisplay&&appPage(url)&&!opening){destination=url;web.visibility=View.VISIBLE}}
    override fun onReceivedError(v:WebView,req:WebResourceRequest,error:WebResourceError){if(req.isForMainFrame){web.visibility=View.INVISIBLE;status.text="Offline or unavailable — reconnect to recover"}}
    override fun onReceivedSslError(v:WebView,h:SslErrorHandler,e:android.net.http.SslError){h.cancel();web.visibility=View.INVISIBLE;status.text="Secure connection unavailable"}
    override fun onReceivedHttpError(v:WebView,req:WebResourceRequest,error:WebResourceResponse){if(req.isForMainFrame){web.visibility=View.INVISIBLE;status.text="Service unavailable — retry"}}
   }
   webChromeClient=object:WebChromeClient(){
    override fun onPermissionRequest(request:PermissionRequest){request.deny()}
    override fun onShowFileChooser(view:WebView,callback:ValueCallback<Array<Uri>>,params:FileChooserParams):Boolean{
     if(!appForeground||subject==null||!appPage(view.url?:"")){callback.onReceiveValue(null);return true}
     chooser?.onReceiveValue(null);chooser=callback
     AlertDialog.Builder(this@MainActivity).setTitle("Attach media").setItems(arrayOf("Choose image or video","Take photo")){_,which->if(which==0)chooseFile() else takePhoto()}.setOnCancelListener{finishChoice(null)}.show();return true
    }
   }
  }
  CookieManager.getInstance().setAcceptThirdPartyCookies(web,false)
  if(WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER)){
   WebViewCompat.addWebMessageListener(web,"SmokeNative",setOf(ORIGIN)){_,message,source,isMain,reply->
    if(!isMain||source.toString()!=ORIGIN||!appPage(web.url?:""))return@addWebMessageListener
    val input=runCatching{JSONObject(message.data?:error("invalid bridge"))}.getOrNull()?:return@addWebMessageListener
    val response=runCatching{bridge(input)}.getOrElse{JSONObject().put("id",input.optString("id")).put("ok",false)}
    reply.postMessage(response.toString())
   }
  }
  chrome.addView(web,LinearLayout.LayoutParams(-1,0,1f));setContentView(chrome)
  ViewCompat.setOnApplyWindowInsetsListener(chrome){v,i->val bars=i.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.ime());v.setPadding(bars.left,bars.top,bars.right,bars.bottom);i}
  opening=true
  CookieManager.getInstance().removeAllCookies{
   started=true;opening=false
   val cookie=runCatching{vault.get("session")}.getOrNull()
   if(cookie!=null&&token.matches(cookie)){CookieManager.getInstance().setCookie(ORIGIN,"$COOKIE=$cookie; Path=/; Secure; HttpOnly; SameSite=Lax"){revalidate()}}
   else revalidate()
   receive(intent?.dataString)
  }
 }
 private fun navigate(raw:String){if(!appPage(raw))return;destination=raw;if(appForeground&&verifiedForDisplay&&!opening)web.loadUrl(raw)}
 private fun external(raw:String){
  val u=runCatching{java.net.URI(raw)}.getOrNull()?:return
  if(u.scheme!="https"||u.host.isNullOrEmpty()||u.rawUserInfo!=null)return
  runCatching{startActivity(Intent(Intent.ACTION_VIEW,Uri.parse(raw)).addCategory(Intent.CATEGORY_BROWSABLE))}.onFailure{status.text="No trusted browser available"}
 }
 private fun signIn(){
  if(authBusy)return
  runCatching{val flow=LoginFlow.create();vault.put("flow",flow.json());external(flow.url())}.onFailure{status.text="Protected sign-in unavailable"}
 }
 private fun receive(raw:String?){
  if(raw==null)return
  if(appPage(raw)){navigate(raw);return}
  if(!raw.startsWith("$SCHEME://"))return
  val flow=LoginFlow.decode(vault.get("flow"))?:return
  val code=flow.code(raw)?:return
  vault.remove("flow");authBusy=true;opening=true;web.visibility=View.INVISIBLE
  val prior=activeCookie
  executor.execute{
   val result=runCatching{NativeHTTP.redeem(code,flow.verifier)}
   runOnUiThread{
    authBusy=false;opening=false
    result.onSuccess{cookie->
     if(prior!=cookie){vault.remove("pending");vault.remove("draft");vault.remove("push");vault.remove("installation")}
     vault.put("session",cookie);CookieManager.getInstance().setCookie(ORIGIN,"$COOKIE=$cookie; Path=/; Secure; HttpOnly; SameSite=Lax"){destination="$ORIGIN/account.html#/me";revalidate()}
    }.onFailure{status.text="Sign-in could not be completed. Start a new sign-in.";revalidate()}
   }
  }
 }
 override fun onNewIntent(intent:Intent){super.onNewIntent(intent);setIntent(intent);if(started)receive(intent.dataString)}
 private fun cookie():String?=CookieManager.getInstance().getCookie(ORIGIN)?.split(";")?.map{it.trim()}?.singleOrNull{it.startsWith("$COOKIE=")}?.substringAfter("=")?.takeIf{token.matches(it)}
 private fun revalidate(){
  if(!appForeground||!started||opening||authBusy)return
  val ticket=++epoch;verifiedForDisplay=false;web.visibility=View.INVISIBLE;subject=null
  val c=cookie()
  if(c==null){activeCookie=null;vault.remove("session");vault.remove("pending");vault.remove("draft");vault.remove("push");status.text="Guest browsing · wallet optional";verifiedForDisplay=true;web.loadUrl(destination);return}
  status.text="Checking 420ID session"
  executor.execute{
   val checked=runCatching{NativeHTTP.subject(c)}
   runOnUiThread{
    if(!appForeground||ticket!=epoch)return@runOnUiThread
    checked.onSuccess{s->
     if(s==null){eraseLocal();status.text="Session expired · sign in";verifiedForDisplay=true;web.loadUrl("$ORIGIN/account.html#/me")}
     else {activeCookie=c;subject=s;vault.put("session",c);status.text="Signed in · wallet optional";verifiedForDisplay=true;web.loadUrl(destination);renewPush(c)}
    }.onFailure{status.text="Offline · private data hidden. Retry when connected."}
   }
  }
 }
 private fun eraseLocal(){
  subject=null;activeCookie=null;vault.remove("session");vault.remove("flow");vault.remove("pending");vault.remove("draft");vault.remove("push")
  CookieManager.getInstance().setCookie(ORIGIN,"$COOKIE=; Path=/; Secure; HttpOnly; Max-Age=0");CookieManager.getInstance().flush()
 }
 private fun bridge(j:JSONObject):JSONObject{
  require(appForeground&&!opening&&j.keys().asSequence().toSet() in setOf(setOf("id","op"),setOf("id","op","value")))
  val id=j.getString("id");require(uuid.matches(id));val op=j.getString("op")
  val current=subject?:error("session not verified");require(cookie()==activeCookie&&activeCookie!=null)
  val out=JSONObject().put("id",id).put("ok",true)
  val key=if(op.startsWith("draft-"))"draft" else "pending"
  when(op){
   "pending-get","draft-get"->{val raw=vault.get(key);if(raw!=null){val saved=JSONObject(raw);if(saved.optString("subject")==current&&saved.optLong("expires")>System.currentTimeMillis())out.put("value",saved.getString("value")) else vault.remove(key)}}
   "pending-set","draft-set"->{val v=j.getString("value");require(v.toByteArray().size<=24000);vault.put(key,JSONObject().put("subject",current).put("expires",System.currentTimeMillis()+24*3600000L).put("value",v).toString())}
   "pending-clear","draft-clear"->vault.remove(key)
   else->error("unsupported bridge")
  };return out
 }
 private fun share(){
  val raw=web.url?:return
  val id=shareID(raw)
  if(id==null){if(raw=="$ORIGIN/"||raw=="$ORIGIN/index.html#/home")shareText("$ORIGIN/") else status.text="Only public signal links can be shared";return}
  val ticket=epoch;executor.execute{val ok=runCatching{NativeHTTP.publiclyShareable(id)}.getOrDefault(false);runOnUiThread{if(appForeground&&ticket==epoch){if(ok)shareText("$ORIGIN/signals.html#/signal/$id") else status.text="Public sharing could not be verified"}}}
 }
 private fun shareText(value:String){startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT,value),"Share SmokeSignals"))}
 private fun more(){AlertDialog.Builder(this).setTitle("SmokeSignals").setItems(arrayOf("Reconnect","Enable push notifications","Disable push notifications","Sign out")){_,i->when(i){0->revalidate();1->enablePush();2->disablePush();3->signOut()}}.show()}
 private fun signOut(){
  val c=cookie();val push=vault.get("push");verifiedForDisplay=false;web.visibility=View.INVISIBLE;++epoch
  executor.execute{if(c!=null){if(push!=null)runCatching{register(c,"unregister",push)};runCatching{NativeHTTP.request("/420id-api/auth/logout","POST",c)}};runOnUiThread{eraseLocal();status.text="Signed out locally";destination="$ORIGIN/account.html#/me";verifiedForDisplay=true;web.loadUrl(destination)}}
 }
 private fun installation():String=vault.get("installation")?:UUID.randomUUID().toString().also{vault.put("installation",it)}
 private fun register(c:String,op:String,t:String):Boolean{
  val v=NativeHTTP.request("/api/v1/mobile/push","POST",c,JSONObject().put("operation",op).put("platform","android").put("installation",installation()).put("token",t))
  return v.status==200&&v.body?.optString("status")== (if(op=="register")"registered" else "unregistered")
 }
 private fun renewPush(c:String){
  val t=vault.get("push")?:return
  if(!getSystemService(android.app.NotificationManager::class.java).areNotificationsEnabled()){disablePush();return}
  val now=System.currentTimeMillis();if(now-lastPushRenew<3600000L)return;lastPushRenew=now
  executor.execute{if(!runCatching{register(c,"register",t)}.getOrDefault(false))runOnUiThread{if(activeCookie==c)status.text="Push renewal unavailable"}}
 }
 private fun enablePush(){
  if(subject==null||cookie()==null){status.text="Sign in first";return}
  if(Build.VERSION.SDK_INT>=33&&checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS)!=PackageManager.PERMISSION_GRANTED){requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS),501);return}
  if(!runCatching{PushProvider.configured(this)}.getOrDefault(false)){status.text="Notification provider not configured";return}
  val c=cookie()?:return;val ticket=epoch
  FirebaseMessaging.getInstance().token.addOnSuccessListener{t->executor.execute{val ok=runCatching{register(c,"register",t)}.getOrDefault(false);runOnUiThread{if(ticket==epoch&&appForeground){if(ok)vault.put("push",t);status.text=if(ok)"Push registered" else "Push registration unavailable"}}}}.addOnFailureListener{status.text="Push provider unavailable"}
 }
 private fun disablePush(){
  val c=cookie();val t=vault.get("push");vault.remove("push");getSystemService(android.app.NotificationManager::class.java).cancelAll()
  executor.execute{val ok=c!=null&&t!=null&&runCatching{register(c,"unregister",t)}.getOrDefault(false);if(runCatching{PushProvider.configured(this)}.getOrDefault(false))FirebaseMessaging.getInstance().deleteToken();runOnUiThread{status.text=if(ok)"Push unregistered" else "Push disabled locally; remote removal unconfirmed"}}
 }
 override fun onRequestPermissionsResult(requestCode:Int,permissions:Array<out String>,results:IntArray){super.onRequestPermissionsResult(requestCode,permissions,results);if(requestCode==501&&results.firstOrNull()==PackageManager.PERMISSION_GRANTED)enablePush()}
 private fun chooseFile(){try{val i=Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*").putExtra(Intent.EXTRA_MIME_TYPES,arrayOf("image/png","image/jpeg","image/gif","video/mp4"));startActivityForResult(i,502)}catch(_:Exception){finishChoice(null)}}
 private fun takePhoto(){try{val dir=File(cacheDir,"capture");dir.mkdirs();val f=File.createTempFile("photo-",".jpg",dir);captureFile=f;val u=FileProvider.getUriForFile(this,"$SCHEME.capture",f);capture=u;val i=Intent(MediaStore.ACTION_IMAGE_CAPTURE).putExtra(MediaStore.EXTRA_OUTPUT,u).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION);i.clipData=android.content.ClipData.newRawUri("capture",u);startActivityForResult(i,503)}catch(_:Exception){finishChoice(null)}}
 private fun finishChoice(uri:Uri?){val valid=uri?.takeIf{it.scheme=="content"&&runCatching{val type=contentResolver.getType(it);val length=contentResolver.openAssetFileDescriptor(it,"r")?.use{f->f.length}?:-1;type in setOf("image/png","image/jpeg","image/gif","video/mp4")&&length in 1..12582912}.getOrDefault(false)};chooser?.onReceiveValue(valid?.let{arrayOf(it)});chooser=null;capture?.let{revokeUriPermission(it,Intent.FLAG_GRANT_WRITE_URI_PERMISSION)};capture=null}
 @Deprecated("Platform callback") override fun onActivityResult(requestCode:Int,resultCode:Int,data:Intent?){super.onActivityResult(requestCode,resultCode,data);if(requestCode==502||requestCode==503)finishChoice(if(resultCode==RESULT_OK){if(requestCode==503)capture else data?.data}else null)}
 override fun onResume(){super.onResume();appForeground=true;if(::web.isInitialized){web.onResume();revalidate()}}
 override fun onPause(){appForeground=false;verifiedForDisplay=false;++epoch;subject=null;if(::web.isInitialized){web.visibility=View.INVISIBLE;web.onPause()};super.onPause()}
 override fun onDestroy(){finishChoice(null);executor.shutdownNow();web.destroy();super.onDestroy()}
 @Deprecated("Platform callback") override fun onBackPressed(){if(web.canGoBack())web.goBack() else super.onBackPressed()}
}
