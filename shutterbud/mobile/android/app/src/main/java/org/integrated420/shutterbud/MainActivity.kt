package org.integrated420.shutterbud

import android.Manifest
import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.BitmapFactory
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
import com.google.firebase.messaging.FirebaseMessaging
import org.json.JSONObject
import java.io.File
import java.io.ByteArrayOutputStream
import java.util.UUID
import java.util.concurrent.Executors

class MainActivity:Activity(){
 internal lateinit var web:WebView
 internal lateinit var vault:Vault
 private lateinit var root:LinearLayout
 private lateinit var status:TextView
 private val executor=Executors.newSingleThreadExecutor()
 private var active=false
 private var subject:String?=null
 private var verifiedCookie:String?=null
 private var generation=0
 private var authBusy=false
 private var visualID:String?=null
 private var capture:File?=null
 private var player:VideoView?=null
 private var playback:File?=null
 private var dialog:AlertDialog?=null
 private var pendingLink:String?=null
 private var permissionRequested=false
 override fun onCreate(state:Bundle?){
  super.onCreate(state);window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
  vault=Vault(this);cacheDir.listFiles()?.filter{it.name.startsWith("playback-")&&it.name.endsWith(".webm")}?.forEach{it.delete()}
  root=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL}
  val title=TextView(this).apply{text="ShutterBud";textSize=24f;setPadding(16,12,16,8);accessibilityHeading(true)}
  root.addView(title);status=TextView(this).apply{text="Checking account";setPadding(16,0,16,8);accessibilityLiveRegion=View.ACCESSIBILITY_LIVE_REGION_POLITE};root.addView(status)
  fun row(vararg items:Pair<String,()->Unit>){val sc=HorizontalScrollView(this);val line=LinearLayout(this);for((label,action) in items){line.addView(Button(this).apply{text=label;isAllCaps=false;minHeight=48;setOnClickListener{action()}})};sc.addView(line);root.addView(sc)}
  row("Sign in" to {signIn()},"Reconnect" to {validate()},"Account" to {showAccount()},"Sign out" to {signOut()})
  row("Photo library" to {pick()},"Camera" to {takePhoto()},"Transfer" to {transferStatus()},"Reels" to {reels()})
  row("Share" to {share()},"Wallet" to {external("https://wallet.420integrated.org/")},"Notifications" to {notifications()})
  web=WebView(this).apply{
   visibility=View.INVISIBLE;settings.javaScriptEnabled=true;settings.domStorageEnabled=false;settings.allowFileAccess=false;settings.allowContentAccess=false
   @Suppress("DEPRECATION") settings.allowFileAccessFromFileURLs=false
   @Suppress("DEPRECATION") settings.allowUniversalAccessFromFileURLs=false
   settings.mixedContentMode=WebSettings.MIXED_CONTENT_NEVER_ALLOW;settings.cacheMode=WebSettings.LOAD_NO_CACHE
   settings.setSupportMultipleWindows(false);settings.javaScriptCanOpenWindowsAutomatically=false;settings.safeBrowsingEnabled=true;isSaveEnabled=false
   webViewClient=object:WebViewClient(){
    override fun shouldOverrideUrlLoading(v:WebView,r:WebResourceRequest):Boolean{
     if(!r.isForMainFrame)return true
     val raw=r.url.toString()
     if(raw=="$ORIGIN/420id-api/auth/start"){if(r.hasGesture())signIn();return true}
     if(appPage(raw))return false
     if(r.hasGesture()&&raw=="https://auth.420integrated.org/wallet-setup")external(raw)
     return true
    }
    override fun onPageFinished(v:WebView,url:String){if(active&&subject!=null&&appPage(url))web.visibility=View.VISIBLE}
    override fun onReceivedSslError(v:WebView,h:SslErrorHandler,e:android.net.http.SslError){h.cancel();web.visibility=View.INVISIBLE;status.text="Secure connection unavailable"}
    override fun onReceivedError(v:WebView,r:WebResourceRequest,e:WebResourceError){if(r.isForMainFrame){web.visibility=View.INVISIBLE;status.text="Account service unavailable"}}
   }
   webChromeClient=object:WebChromeClient(){override fun onPermissionRequest(r:PermissionRequest){r.deny()}}
  }
  CookieManager.getInstance().setAcceptThirdPartyCookies(web,false);root.addView(web,LinearLayout.LayoutParams(-1,0,1f))
  setContentView(root);ViewCompat.setOnApplyWindowInsetsListener(root){v,i->val b=i.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.ime());v.setPadding(b.left,b.top,b.right,b.bottom);i}
  capture=state?.getString("capture")?.let{File(cacheDir,"capture/$it")};receive(intent?.dataString)
 }
 private fun TextView.accessibilityHeading(v:Boolean){ViewCompat.setAccessibilityHeading(this,v)}
 override fun onSaveInstanceState(out:Bundle){capture?.let{out.putString("capture",it.name)};super.onSaveInstanceState(out)}
 override fun onNewIntent(intent:Intent){super.onNewIntent(intent);setIntent(intent);receive(intent.dataString)}
 override fun onResume(){super.onResume();active=true;if(!authBusy)validate()}
 override fun onPause(){active=false;++generation;subject=null;verifiedCookie=null;visualID=null;web.visibility=View.INVISIBLE;stopPlayback();dialog?.dismiss();dialog=null;super.onPause()}
 override fun onDestroy(){stopPlayback();web.destroy();executor.shutdownNow();super.onDestroy()}
 private fun external(raw:String){val u=Uri.parse(raw);if(u.scheme!="https"||u.host !in setOf(HOST,"auth.420integrated.org","wallet.420integrated.org"))return;runCatching{startActivity(Intent(Intent.ACTION_VIEW,u).addCategory(Intent.CATEGORY_BROWSABLE))}.onFailure{status.text="Trusted browser unavailable"}}
 private fun signIn(){if(authBusy)return;runCatching{val flow=LoginFlow.create();vault.put("flow",flow.json());external(flow.url())}.onFailure{status.text="Sign-in unavailable"}}
 private fun receive(raw:String?){
  if(raw==null)return
  if(appPage(raw)){pendingLink=shareID(raw);if(active)validate();return}
  val flow=LoginFlow.decode(vault.get("flow"))?:return;val code=flow.code(raw)?:return
  vault.remove("flow");authBusy=true;++generation;web.visibility=View.INVISIBLE
  executor.execute{val result=runCatching{NativeHTTP.redeem(code,flow.verifier)}
   runOnUiThread{authBusy=false;result.onSuccess{c->if(vault.get("session")!=c){TransferStore.clear(this);vault.remove("push");vault.remove("installation")};vault.put("session",c)}.onFailure{status.text="Sign-in failed; start again"};if(active)validate()}
  }
 }
 private fun validate(){
  if(!active||authBusy)return
  val g=++generation;subject=null;verifiedCookie=null;web.visibility=View.INVISIBLE
  val c=vault.get("session")
  if(c==null||!token.matches(c)){status.text="Sign in with 420ID — wallet optional";CookieManager.getInstance().removeAllCookies(null);return}
  status.text="Checking 420ID session"
  executor.execute{val result=runCatching{NativeHTTP.subject(c)}
   runOnUiThread{
    if(!active||g!=generation)return@runOnUiThread
    result.onSuccess{s->if(s==null){erase();status.text="Session expired — sign in"}else{
     subject=s;verifiedCookie=c;status.text="Signed in — wallet optional"
     CookieManager.getInstance().removeAllCookies{if(active&&g==generation)CookieManager.getInstance().setCookie(ORIGIN,"$COOKIE=$c; Path=/; Secure; HttpOnly; SameSite=Lax"){if(active&&g==generation)showAccount()}}
     val t=vault.get("transfer");if(t!=null&&runCatching{Transfer.decode(t).subject==s}.getOrDefault(false))TransferStore.resume(this)
     val id=pendingLink;pendingLink=null;if(id!=null)openVisual(id)
     if(vault.get("push")!=null)renewPush()
    }}.onFailure{status.text="Offline — private content hidden"}
   }
  }
 }
 private fun showAccount(){if(active&&subject!=null)web.loadUrl("$ORIGIN/account")else status.text="Sign in first"}
 private fun erase(){subject=null;verifiedCookie=null;TransferStore.clear(this);vault.clear();CookieManager.getInstance().removeAllCookies(null);web.loadUrl("about:blank");web.visibility=View.INVISIBLE;stopPlayback()}
 private fun signOut(){
  val c=vault.get("session");val push=vault.get("push");val install=vault.get("installation");++generation;erase();status.text="Signed out locally"
  if(c!=null)executor.execute{if(push!=null&&install!=null)runCatching{pushChange(c,install,push,"unregister")};runCatching{NativeHTTP.request("/420id-api/auth/logout","POST",c)}}
 }
 private fun pick(){if(subject==null){status.text="Sign in first";return};if(vault.get("transfer")!=null){transferStatus();return};startActivityForResult(Intent(Intent.ACTION_OPEN_DOCUMENT).setType("*/*").addCategory(Intent.CATEGORY_OPENABLE).putExtra(Intent.EXTRA_MIME_TYPES,arrayOf("image/jpeg","image/png","video/webm")),11)}
 private fun takePhoto(){
  if(subject==null){status.text="Sign in first";return};if(vault.get("transfer")!=null){transferStatus();return}
  val dir=File(cacheDir,"capture").apply{mkdirs()};dir.listFiles()?.forEach{it.delete()}
  val file=File(dir,UUID.randomUUID().toString()+".jpg");capture=file
  val uri=FileProvider.getUriForFile(this,"$SCHEME.capture",file)
  runCatching{startActivityForResult(Intent(MediaStore.ACTION_IMAGE_CAPTURE).putExtra(MediaStore.EXTRA_OUTPUT,uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION),12)}.onFailure{capture=null;file.delete();status.text="Camera unavailable"}
 }
 private fun bounded(uri:Uri,limit:Int):ByteArray=contentResolver.openInputStream(uri)!!.use{input->val out=ByteArrayOutputStream();val b=ByteArray(65536);while(true){val n=input.read(b);if(n<0)break;out.write(b,0,n);require(out.size()<=limit)};out.toByteArray()}
 override fun onActivityResult(code:Int,result:Int,data:Intent?){
  super.onActivityResult(code,result,data)
  if(code !in 11..12)return
  val file=if(code==12)capture else null;if(code==12)capture=null
  if(result!=RESULT_OK){file?.delete();return}
  val c=vault.get("session")?:run{file?.delete();return}
  executor.execute{
   val outcome=runCatching{
    val s=NativeHTTP.subject(c)?:error("session")
    val mime=if(file!=null)"image/jpeg" else contentResolver.getType(data?.data?:error("file"))?:error("type")
    require(mime in setOf("image/png","image/jpeg","video/webm"))
    val raw=if(file!=null){
     val opts=BitmapFactory.Options().apply{inJustDecodeBounds=true};BitmapFactory.decodeFile(file.path,opts)
     require(opts.outWidth>0&&opts.outHeight>0);var sample=1;while(maxOf(opts.outWidth,opts.outHeight)/sample>1600)sample*=2
     val bitmap=BitmapFactory.decodeFile(file.path,BitmapFactory.Options().apply{inSampleSize=sample})?:error("photo")
     try{ByteArrayOutputStream().also{check(bitmap.compress(Bitmap.CompressFormat.JPEG,80,it))}.toByteArray()}finally{bitmap.recycle()}
    }else bounded(data!!.data!!,if(mime=="video/webm")12582912 else 2097152)
    require(raw.isNotEmpty()&&raw.size<=if(mime=="video/webm")12582912 else 2097152);Triple(s,mime,raw)
   };file?.delete()
   runOnUiThread{if(!active||vault.get("session")!=c)return@runOnUiThread;outcome.onSuccess{(s,mime,raw)->describe(s,mime,raw)}.onFailure{status.text="Unsupported, oversized or unavailable media"}}
  }
 }
 private fun describe(s:String,mime:String,raw:ByteArray){
  val fields=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL;setPadding(24,8,24,8)}
  val alt=EditText(this).apply{hint="Alternative text (required)"};fields.addView(alt)
  val captions=EditText(this).apply{hint="WebVTT captions (required for video)"};if(mime=="video/webm")fields.addView(captions)
  dialog=AlertDialog.Builder(this).setTitle("Create private draft").setView(fields).setNegativeButton("Cancel",null).setPositiveButton("Upload"){_,_->runCatching{require(vault.get("session")!=null&&subject==s);val t=Transfer.create(s,mime,alt.text.toString().trim(),captions.text.toString(),raw);TransferStore.enqueue(this,t,raw);status.text="Private draft queued; transfer continues in background"}.onFailure{status.text="Draft not queued — check alt text, captions and session"}}.show()
 }
 private fun transferStatus(){val current=vault.get("transfer");if(current==null){status.text="No pending transfer — see private drafts in Account";return}
  dialog=AlertDialog.Builder(this).setTitle("Pending private media").setMessage("Resume from verified server offset or discard local copy. Server drafts can be removed in Account.").setPositiveButton("Resume"){_,_->TransferStore.resume(this);status.text="Transfer scheduled"}.setNegativeButton("Discard local"){_,_->TransferStore.clear(this);status.text="Local media removed"}.setNeutralButton("Close",null).show()
 }
 private fun withSession(action:(String)->Unit){val c=verifiedCookie;if(!active||c==null||subject==null){status.text="Sign in first";return};val s=subject;val g=generation;executor.execute{val ok=runCatching{check(NativeHTTP.subject(c)==s);action(c)};if(ok.isFailure)runOnUiThread{if(active&&g==generation)status.text="Requested operation unavailable"}}}
 private fun reels(){withSession{c->val a=NativeHTTP.request(VISUAL+"reels",cookie=c).requireOK().array();val ids=(0 until a.length()).map{a.getJSONObject(it).getString("id")};val labels=(0 until a.length()).map{a.getJSONObject(it).optString("caption").ifBlank{"Reel "+(it+1)}};runOnUiThread{if(active&&verifiedCookie==c){dialog=AlertDialog.Builder(this).setTitle("Reels").setItems(labels.toTypedArray()){_,i->openVisual(ids[i])}.setNegativeButton("Close",null).show()}}}}
 private fun openVisual(id:String){if(!uuid.matches(id))return;withSession{c->
  val j=NativeHTTP.request(VISUAL+"items/$id",cookie=c).requireOK().json();val f=j.getJSONArray("frames");require(f.length()>0);val slot=f.getJSONObject(0).getInt("slot")
  val mime=f.getJSONObject(0).getString("mime")
  if(mime!="video/webm"){runOnUiThread{if(active&&verifiedCookie==c){visualID=id;status.text=j.optString("caption").ifBlank{"Photo exposure — open Account to view"}}};return@withSession}
  val file=File(cacheDir,"playback-"+UUID.randomUUID()+".webm")
  val conn=java.net.URL(ORIGIN+VISUAL+"items/$id/media/$slot").openConnection() as javax.net.ssl.HttpsURLConnection
  try{conn.instanceFollowRedirects=false;conn.connectTimeout=10000;conn.readTimeout=30000;conn.setRequestProperty("Cookie","$COOKIE=$c");check(conn.responseCode==200&&conn.contentType?.substringBefore(';')=="video/webm");conn.inputStream.use{input->file.outputStream().use{out->val buf=ByteArray(65536);var n=0;while(true){val k=input.read(buf);if(k<0)break;n+=k;require(n<=12582912);out.write(buf,0,k)}}}}finally{conn.disconnect()}
  runOnUiThread{if(active&&verifiedCookie==c){stopPlayback();playback=file;visualID=id;val video=VideoView(this).apply{setVideoURI(Uri.fromFile(file));contentDescription=f.getJSONObject(0).getString("alt");setMediaController(MediaController(this@MainActivity));setOnErrorListener{_,_,_->status.text="Video playback unavailable";true}};player=video;dialog=AlertDialog.Builder(this).setTitle(j.optString("caption").ifBlank{"Reel"}).setView(video).setPositiveButton("Close",null).create().also{it.setOnDismissListener{stopPlayback()};it.show()};video.start()}else file.delete()}
 }}
 private fun stopPlayback(){player?.stopPlayback();player=null;playback?.delete();playback=null}
 private fun share(){val id=visualID;if(id==null){status.text="Open a public visual before sharing";return};withSession{c->val ok=NativeHTTP.publicVisual(id,c);runOnUiThread{if(active&&verifiedCookie==c){if(ok)startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT,"$ORIGIN/account#visual/$id"),"Share ShutterBud"))else status.text="Only verified public visuals can be shared"}}}}
 private fun pushChange(c:String,i:String,t:String,operation:String){NativeHTTP.post("/api/v1/mobile/push",c,JSONObject().put("operation",operation).put("platform","android").put("installation",i).put("token",t)).requireOK()}
 private fun renewPush(){val c=verifiedCookie?:return;val t=vault.get("push")?:return;val i=vault.get("installation")?:return;if(!getSystemService(android.app.NotificationManager::class.java).areNotificationsEnabled()){executor.execute{runCatching{pushChange(c,i,t,"unregister")};vault.remove("push")};return};executor.execute{runCatching{pushChange(c,i,t,"register")}}}
 private fun notifications(){
  if(subject==null){status.text="Sign in first";return}
  dialog=AlertDialog.Builder(this).setTitle("Push notifications").setItems(arrayOf("Enable","Disable")){_,n->if(n==0){if(Build.VERSION.SDK_INT>=33&&checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS)!=PackageManager.PERMISSION_GRANTED){permissionRequested=true;requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS),31)}else enablePush()}else{val c=verifiedCookie;val t=vault.get("push");val i=vault.get("installation");vault.remove("push");if(c!=null&&t!=null&&i!=null)executor.execute{runCatching{pushChange(c,i,t,"unregister")}};status.text="Push disabled locally"}}.show()
 }
 override fun onRequestPermissionsResult(requestCode:Int,permissions:Array<out String>,grantResults:IntArray){super.onRequestPermissionsResult(requestCode,permissions,grantResults);if(requestCode==31&&permissionRequested){permissionRequested=false;if(grantResults.firstOrNull()==PackageManager.PERMISSION_GRANTED)enablePush()else status.text="Notification permission denied"}}
 private fun enablePush(){
  val c=vault.get("session")?:return
  if(!PushProvider.configured(this)){status.text="Push provider not provisioned";return}
  FirebaseMessaging.getInstance().token.addOnSuccessListener{t->executor.execute{val ok=runCatching{check(NativeHTTP.subject(c)!=null);val i=vault.get("installation")?:UUID.randomUUID().toString().also{vault.put("installation",it)};pushChange(c,i,t,"register");check(vault.get("session")==c);vault.put("push",t)};runOnUiThread{status.text=if(ok.isSuccess)"Push enabled" else "Push unavailable or account consent required"}}}.addOnFailureListener{status.text="Push provider unavailable"}
 }
}
