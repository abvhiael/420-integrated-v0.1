package org.fourtwenty.puffbuddies

import android.app.Activity
import android.app.AlertDialog
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.BitmapFactory
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.text.InputFilter
import android.view.View
import android.view.WindowManager
import android.widget.*
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.util.concurrent.Executors

internal fun obj(vararg fields:Pair<String,Any?>)=JSONObject().apply{for((k,v) in fields)put(k,v?:JSONObject.NULL)}
internal fun JSONArray.objects():List<JSONObject> = (0 until length()).mapNotNull{optJSONObject(it)}
internal fun JSONArray.strings():List<String> = (0 until length()).mapNotNull{optString(it).takeIf{v->v.isNotEmpty()}}
internal fun JSONObject.array(key:String):JSONArray=optJSONArray(key)?:JSONArray()

class MainActivity: Activity() {
    private lateinit var root:LinearLayout
    private lateinit var content:LinearLayout
    private lateinit var scroll:ScrollView
    private lateinit var status:TextView
    private lateinit var store:PuffBuddiesSecureSessionStore
    private lateinit var messenger:NativeMessenger
    private var api:PuffBuddiesApi?=null
    private var linkHost=""
    private val worker=Executors.newSingleThreadExecutor()
    private var epoch=0L
    private var generation=0L
    private var foreground=false
    private var signed=false
    private var eligible=false
    private var state=""
    private var actor=""
    private var route="entry"
    private var wanted="entry"
    private var challenge:WalletChallenge?=null
    private var pendingPhoto:Uri?=null
    private var dialog:AlertDialog?=null
    private var busy=false
    private var proof:NativeProof?=null
    private var transactionPending:Pair<NativeProof,JSONObject>?=null
    private var networkLost=false
    private var networkCallback:android.net.ConnectivityManager.NetworkCallback?=null
    private var conversation:JSONObject?=null
    private var recipient:JSONObject?=null
    private val labels=linkedMapOf("entry" to "Home","profile" to "Profile","discovery" to "Discover","matches" to "Matches","messages" to "Messages","notifications" to "Activity","safety" to "Safety","settings" to "Settings","premium" to "Membership")
    private val green=Color.rgb(40,92,67)
    private val ink=Color.rgb(29,48,39)
    private val paper=Color.rgb(244,246,240)
    private val muted=Color.rgb(81,100,89)
    private fun dp(v:Int)=(v*resources.displayMetrics.density).toInt()
    private fun now()=System.currentTimeMillis()/1000
    override fun onCreate(savedInstanceState:Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        window.statusBarColor=green;window.navigationBarColor=green
        store=PuffBuddiesSecureSessionStore(this);messenger=NativeMessenger(this,store)
        val meta=packageManager.getApplicationInfo(packageName,PackageManager.GET_META_DATA).metaData
        linkHost=meta?.getString("puffbuddies.linkHost")?:""
        val base=meta?.getString("puffbuddies.apiBase")?:""
        api=runCatching{PuffBuddiesApi(base)}.getOrNull()
        root=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL;setBackgroundColor(paper)}
        setContentView(root)
        wanted=link(intent)?:"entry"
        scaffold("entry");label(content,"Connecting securely…")
        val cm=getSystemService(android.net.ConnectivityManager::class.java)
        networkCallback=object:android.net.ConnectivityManager.NetworkCallback(){
            override fun onLost(network:android.net.Network){runOnUiThread{if(cm.activeNetwork==null){networkLost=true;if(foreground){epoch++;busy=false;signed=false;eligible=false;recipient=null;conversation=null;proof=null;transactionPending=null;content.removeAllViews();scaffold("entry");showStatus("Offline. Private views cleared; reconnect to revalidate.")}}}}
            override fun onAvailable(network:android.net.Network){runOnUiThread{if(networkLost){networkLost=false;if(foreground)resumeSession()}}}
        }
        runCatching{cm.registerDefaultNetworkCallback(networkCallback!!)}
    }
    private fun link(i:Intent?):String?=if(i?.action==Intent.ACTION_VIEW)PuffBuddiesAuthorityPolicy.routeLink(i.dataString?:"",linkHost)else null
    override fun onNewIntent(intent:Intent){super.onNewIntent(intent);setIntent(intent);link(intent)?.let{wanted=it;if(foreground)resumeSession()}}
    private fun allowed(r:String):Boolean {
        if(r=="entry")return true
        if(!signed)return false
        if(r in setOf("settings","notifications","safety"))return true
        if(!eligible)return false
        if(r=="profile")return state in setOf("PROFILE_INCOMPLETE","ACTIVE","DEACTIVATED")
        return state=="ACTIVE"&&r in setOf("discovery","matches","messages","premium")
    }
    private fun section(title:String):LinearLayout {
        val p=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL;setPadding(dp(14),dp(12),dp(14),dp(12));background=GradientDrawable().apply{setColor(Color.WHITE);cornerRadius=dp(14).toFloat();setStroke(dp(1),Color.rgb(213,223,212))}}
        content.addView(p,LinearLayout.LayoutParams(-1,-2).apply{bottomMargin=dp(12)})
        if(title.isNotBlank())label(p,title,20,true)
        return p
    }
    private fun label(parent:LinearLayout,text:String,size:Int=16,bold:Boolean=false):TextView {
        val t=TextView(this).apply{this.text=text;textSize=size.toFloat();setTextColor(if(size<16)muted else ink);setPadding(0,dp(4),0,dp(5));if(bold)setTypeface(null,Typeface.BOLD)}
        parent.addView(t,LinearLayout.LayoutParams(-1,-2));return t
    }
    private fun button(parent:LinearLayout,title:String,action:()->Unit):Button {
        val b=Button(this).apply{text=title;isAllCaps=false;minHeight=dp(48);setTextColor(Color.WHITE);backgroundTintList=android.content.res.ColorStateList.valueOf(green);setOnClickListener{if(!busy)action()}}
        parent.addView(b,LinearLayout.LayoutParams(-1,-2).apply{topMargin=dp(4)});return b
    }
    private fun edit(parent:LinearLayout,title:String,value:String="",max:Int=500,multi:Boolean=false,secret:Boolean=false):EditText {
        label(parent,title,14,true)
        val e=EditText(this).apply{contentDescription=title;hint=title;setText(value);filters=arrayOf(InputFilter.LengthFilter(max));inputType=if(secret)InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD else InputType.TYPE_CLASS_TEXT or (if(multi)InputType.TYPE_TEXT_FLAG_MULTI_LINE else InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);if(multi)minLines=2;setTextColor(ink);setSaveEnabled(false);setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO)}
        parent.addView(e,LinearLayout.LayoutParams(-1,-2));return e
    }
    private fun select(parent:LinearLayout,title:String,values:List<String>,selected:String=""):Spinner{
        label(parent,title,14,true)
        return Spinner(this).apply{contentDescription=title;adapter=ArrayAdapter(this@MainActivity,android.R.layout.simple_spinner_dropdown_item,values);setSelection(values.indexOf(selected).coerceAtLeast(0));parent.addView(this,LinearLayout.LayoutParams(-1,dp(48)))}
    }
    private fun selected(s:Spinner)=s.selectedItem.toString()
    private fun showStatus(message:String){status.text=message}
    private fun scaffold(r:String){
        dialog?.dismiss();dialog=null;root.removeAllViews()
        val top=LinearLayout(this).apply{orientation=LinearLayout.HORIZONTAL;gravity=android.view.Gravity.CENTER_VERTICAL;setPadding(dp(14),dp(8),dp(14),dp(8));setBackgroundColor(green)}
        val logo=ImageView(this).apply{setImageResource(R.drawable.puffbuddies_logo);contentDescription="PuffBuddies"}
        top.addView(logo,LinearLayout.LayoutParams(dp(44),dp(44)))
        top.addView(TextView(this).apply{text="  PuffBuddies";textSize=24f;setTextColor(Color.WHITE);setTypeface(null,Typeface.BOLD)},LinearLayout.LayoutParams(0,-2,1f))
        root.addView(top)
        val nav=LinearLayout(this).apply{orientation=LinearLayout.HORIZONTAL;setPadding(dp(6),0,dp(6),0)}
        val hs=HorizontalScrollView(this).apply{contentDescription="PuffBuddies navigation";isHorizontalScrollBarEnabled=true;addView(nav)}
        for((key,name) in labels)if(allowed(key)){
            nav.addView(Button(this).apply{text=name;isAllCaps=false;minHeight=dp(48);setTextColor(if(key==r)Color.WHITE else green);backgroundTintList=android.content.res.ColorStateList.valueOf(if(key==r)green else Color.WHITE);contentDescription="Navigate "+name;setOnClickListener{navigate(key)}},LinearLayout.LayoutParams(-2,-2))
        }
        root.addView(hs)
        status=TextView(this).apply{setTextColor(muted);textSize=14f;setPadding(dp(12),dp(6),dp(12),dp(6));accessibilityLiveRegion=View.ACCESSIBILITY_LIVE_REGION_POLITE}
        root.addView(status)
        scroll=ScrollView(this).apply{contentDescription="PuffBuddies content";isFillViewport=true}
        content=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL;setPadding(dp(12),dp(8),dp(12),dp(22))}
        scroll.addView(content);root.addView(scroll,LinearLayout.LayoutParams(-1,0,1f))
        label(content,labels[r]?:labels.getValue("entry"),26,true)
    }
    private fun navigate(r:String){
        if(!foreground)return
        wanted=r
        epoch++;busy=false;recipient=null
        if(r!="messages"){conversation=null;proof=null;transactionPending=null}
        route=if(allowed(r))r else "entry"
        scaffold(route)
        when(route){
            "entry"->entry()
            "profile"->loadProfile()
            "discovery"->discover()
            "matches"->matches()
            "messages"->messages()
            "notifications"->notices()
            "safety"->label(section("Your boundaries"),"Choose a person from Discover or Matches to block or report. Unmatch is available for current mutual connections.")
            "settings"->settings()
            "premium"->premium()
        }
    }
    private fun errorMessage(e:Throwable):String=when((e as? PbApiException)?.status){
        401->"Session expired. Sign in again."
        403->"This action is not currently available to your account."
        409->"Your account or authorization changed. Refresh before retrying."
        410->"This content is no longer available."
        429->"Too many requests. Try again shortly."
        503->"A required service is unavailable. Try again later."
        else->"Connection or request unavailable. Reconnect and try again."
    }
    private fun invalidate(clearSession:Boolean){
        epoch++;busy=false;conversation=null;recipient=null;proof=null;transactionPending=null;pendingPhoto=null;challenge=null;generation=0
        signed=false;eligible=false;state="";actor=""
        if(clearSession)runCatching{store.clear()}
        route="entry";wanted="entry";scaffold("entry");entry()
    }
    private fun applyGeneration(data:JSONObject){
        if(!data.has("authorityGeneration"))return
        val next=data.getLong("authorityGeneration")
        require(next>=generation)
        if(next>generation){generation=next;recipient=null}
    }
    private fun <T> runTask(auth:Boolean=true,work:(PuffBuddiesApi,String?)->T,done:(T)->Unit,abandoned:((PuffBuddiesApi,T)->Unit)?=null){
        if(busy||!foreground)return
        val a=api?:run{showStatus("No approved HTTPS API is configured for this build.");return}
        val ticket=epoch;busy=true;showStatus("Working…")
        worker.submit{
            try{
                val token=if(auth)store.load()?:throw PbApiException(401)else null
                val result=work(a,token)
                runOnUiThread{
                    if(!foreground||ticket!=epoch){if(abandoned!=null&&!worker.isShutdown)worker.submit{runCatching{abandoned(a,result)}};return@runOnUiThread}
                    busy=false;showStatus("")
                    try{done(result)}catch(e:Exception){invalidate(false);showStatus(errorMessage(e))}
                }
            }catch(e:Exception){runOnUiThread{
                if(!foreground||ticket!=epoch)return@runOnUiThread
                busy=false
                if(e is PbApiException&&e.status==401)invalidate(true)
                else {
                    conversation=null;recipient=null;proof=null;transactionPending=null;pendingPhoto=null
                    scaffold(if(allowed(route))route else "entry");button(content,"Refresh current screen"){resumeSession()}
                }
                showStatus(errorMessage(e))
            }}
        }
    }
    private fun request(path:String,method:String="GET",body:JSONObject?=null,done:(JSONObject)->Unit){
        runTask(work={a,t->a.request(path,method,body,t)},done={data->
            val before=generation;applyGeneration(data)
            if(generation>before&&path in setOf("/profile/media/read","/profile/preview","/messenger/context","/messenger/entry")&&before>0){resumeSession();return@runTask}
            done(data)
        })
    }
    private data class Resume(val session:JSONObject?,val eligibility:JSONObject?)
    private fun resumeSession(){
        epoch++;busy=false;dialog?.dismiss();dialog=null;recipient=null;conversation=null
        signed=false;eligible=false;state="";actor="";generation=0;scaffold("entry")
        if(api==null){entry();return}
        runTask(auth=false,work={a,_->
            val token=try{store.load()}catch(_:Exception){runCatching{store.clear()};null}
            if(token==null)Resume(null,null)else{
                var s=a.request("/session",token=token)
                val e=if(s.optString("state") in setOf("DELETE_REQUESTED","DELETION_IN_PROGRESS","DELETION_COMPLETE","RETAINED_EVIDENCE_ONLY"))null else a.request("/eligibility",token=token)
                if(e!=null)s=a.request("/session",token=token)
                Resume(s,e)
            }
        },done={result->
            val s=result.session
            if(s==null){signed=false;proof=null;transactionPending=null;pendingPhoto=null;route="entry";scaffold("entry");entry()}
            else{
                actor=s.getString("profileId");require(actor.matches(Regex("^pb-[0-9a-f]{48}$")));signed=true;state=s.getString("state")
                result.eligibility?.let{applyGeneration(it)};applyGeneration(s)
                eligible=result.eligibility?.optString("state")=="ELIGIBLE"
                val next=when{allowed(wanted)&&wanted!="entry"->wanted;!eligible->"entry";state=="ACTIVE"->"discovery";allowed("profile")->"profile";else->"entry"}
                val upload=pendingPhoto;pendingPhoto=null
                val savedProof=proof;val savedTx=transactionPending
                if(savedTx!=null&&savedTx.first.actor==actor&&state=="ACTIVE"&&eligible){
                    route="messages";wanted="messages";scaffold(route);request("/messenger/context","POST",savedTx.first.scope.apiScope()){ctx->require(messenger.sameContext(savedTx.first.context,ctx));transactionScreen(savedTx.first,savedTx.second)}
                }else if(savedProof!=null&&savedProof.actor==actor&&state=="ACTIVE"&&eligible){
                    route="messages";wanted="messages";scaffold(route);resumeProof(savedProof)
                }else{proof=null;transactionPending=null;if(upload!=null&&next=="profile"){route="profile";wanted=route;scaffold(route);uploadPhoto(upload)}else navigate(next)}
            }
        })
    }
    private fun entry(){
        val p=section("Good company starts here")
        label(p,"Dating and friendship for verified adults 18+. Basic matching, messaging, privacy and safety are free.")
        if(api==null){label(p,"This installable build has no configured API. An approved HTTPS endpoint is required.");return}
        if(signed){
            label(p,if(eligible)"Adult eligibility verified." else "Adult eligibility is not established. Complete verification with the approved Identity authority.")
            button(p,"Check eligibility and session"){resumeSession()}
            button(p,"Sign out"){signOut(false)}
            return
        }
        val pending=challenge
        if(pending!=null&&pending.expires>now()){
            label(p,"Sign this exact application message with your Wallet. No transaction or spending approval is requested.")
            label(p,pending.message,14)
            button(p,"Copy Wallet challenge"){copy("Wallet challenge",pending.message)}
            val signature=edit(p,"Wallet message signature","",4098,secret=true)
            button(p,"Complete Wallet sign-in"){
                val value=signature.text.toString().trim();signature.text.clear()
                if(!value.matches(Regex("^0x(?:[0-9a-fA-F]{2}){1,2048}$"))||pending.expires<=now()){challenge=null;navigate("entry");showStatus("Invalid or expired Wallet proof. Request a new challenge.");return@button}
                challenge=null
                runTask(auth=false,work={a,_->a.request("/native-auth/complete","POST",obj("challengeId" to pending.id,"signature" to value))},done={result->
                    val token=result.getString("token");require(result.getLong("expiresAt")>now());store.save(token);wanted="entry";resumeSession()
                },abandoned={a,result->result.optString("token").takeIf{it.matches(Regex("^[0-9a-f]{64}$"))}?.let{a.request("/native-auth/sign-out","POST",obj(),it)}})
            }
            button(p,"Request new challenge"){challenge=null;navigate("entry")}
        }else{
            challenge=null
            val address=edit(p,"Wallet signing address","",42)
            val kind=select(p,"Wallet type",listOf("eoa","contract"))
            label(p,"Use a compatible Wallet message signer. Automatic native Wallet signing handoff is not yet available.",14)
            button(p,"Request Wallet challenge"){
                val a=address.text.toString().trim().lowercase();val k=selected(kind)
                if(!a.matches(Regex("^0x[0-9a-f]{40}$"))||a=="0x"+"0".repeat(40)){showStatus("Enter a valid Wallet signing address.");return@button}
                runTask(auth=false,work={client,_->
                    val cfg=client.request("/native-auth/config");require(cfg.getBoolean("walletProofRequired")&&cfg.getInt("adultFloor")==18)
                    val chain=cfg.getLong("chainId")
                    WalletChallenge.parse(client.request("/native-auth/challenge","POST",obj("address" to a,"kind" to k,"chainId" to chain)),a,k,chain)
                },done={challenge=it;navigate("entry")})
            }
        }
        button(p,"Open PuffBuddies web"){openWeb()}
    }
    private fun copy(title:String,value:String){
        val clip=ClipData.newPlainText(title,value)
        clip.description.extras=android.os.PersistableBundle().apply{putBoolean("android.content.extra.IS_SENSITIVE",true)}
        (getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(clip)
        showStatus("Copied for explicit Wallet approval.")
    }
    private fun openWeb(){
        // Fixed, injected verified link origin only. No bearer, signature,
        // profile ID or private context is appended to an external URL.
        if(!linkHost.matches(Regex("^[a-z0-9.-]+$"))||linkHost=="invalid.example"){showStatus("Approved application-link host is not configured.");return}
        runCatching{startActivity(Intent(Intent.ACTION_VIEW,Uri.parse("https://"+linkHost+"/")))}.onFailure{showStatus("No external browser available.")}
    }
    private fun signOut(all:Boolean){
        val token=runCatching{store.load()}.getOrNull()
        invalidate(true)
        if(token==null){showStatus("Signed out locally.");return}
        runTask(auth=false,work={a,_->runCatching{a.request(if(all)"/native-auth/sign-out-all" else "/native-auth/sign-out","POST",obj(),token)}.getOrNull()},done={if(it?.optBoolean("signedOut")==true)showStatus("Signed out. Server revocation confirmed.")else showStatus("Signed out locally. Server revocation could not be confirmed; the owner grant is time-limited.")})
    }
    private fun loadProfile(){request("/profile"){renderProfile(it.optJSONObject("profile"))}}
    private fun renderProfile(p:JSONObject?){
        val panel=section("Tell us about yourself")
        val fields=linkedMapOf("displayName" to ("Display name" to 80),"about" to ("About" to 500),"prompt" to ("Prompt" to 300),"prompt2" to ("Prompt 2" to 300),"prompt3" to ("Prompt 3" to 300),"pronouns" to ("Pronouns" to 80),"relationshipIntent" to ("Relationship intentions" to 160),"lifestyle" to ("Lifestyle" to 300),"interests" to ("Interests" to 300))
        val inputs=fields.mapValues{(k,v)->edit(panel,v.first,p?.optString(k,"")?:"",v.second,v.second>=300)}
        val intent=select(panel,"Looking for",listOf("DATING","BUDDY","BOTH"),p?.optString("intent")?:"BOTH")
        button(panel,"Save profile"){
            val values=JSONObject();for((k,v)in inputs)values.put(k,v.text.toString())
            if(values.getString("displayName").isBlank()){showStatus("Display name is required.");return@button}
            values.put("intent",selected(intent))
            request("/profile","PUT",obj("profile" to values)){navigate("profile");showStatus("Profile saved.")}
        }
        val gallery=section("Your photos")
        if(p==null){label(gallery,"Save your profile before adding photos.");return}
        val id=p.getString("profileId");require(id==actor)
        val refs=p.array("mediaRefs").strings()
        label(gallery,if(refs.isEmpty())"No photos yet." else refs.size.toString()+" photo(s)")
        button(gallery,"Add photo"){
            val pick=Intent(Intent.ACTION_OPEN_DOCUMENT).apply{addCategory(Intent.CATEGORY_OPENABLE);type="image/*";putExtra(Intent.EXTRA_MIME_TYPES,arrayOf("image/jpeg","image/png","image/webp"))}
            startActivityForResult(pick,42)
        }
        for((i,ref)in refs.withIndex()){
            val row=LinearLayout(this).apply{orientation=LinearLayout.VERTICAL};gallery.addView(row)
            label(row,"Photo "+(i+1),14,true)
            button(row,"View photo "+(i+1)){loadPhoto(row,id,ref)}
            if(i>0)button(row,"Move photo "+(i+1)+" earlier"){
                val next=refs.toMutableList();java.util.Collections.swap(next,i,i-1)
                request("/profile/media","PUT",obj("mediaRefs" to JSONArray(next))){navigate("profile")}
            }
            if(i<refs.lastIndex)button(row,"Move photo "+(i+1)+" later"){
                val next=refs.toMutableList();java.util.Collections.swap(next,i,i+1)
                request("/profile/media","PUT",obj("mediaRefs" to JSONArray(next))){navigate("profile")}
            }
            button(row,"Remove photo "+(i+1)){confirm("Remove this photo?"){request("/profile/media","PUT",obj("mediaRefs" to JSONArray(refs.filterIndexed{j,_->j!=i}))){navigate("profile")}}}
        }
        val visibility=section("Profile visibility")
        val field=select(visibility,"Field",listOf("display_name","bio","prompt_1","prompt_2","prompt_3","pronouns","relationship_intent","lifestyle","interests","mode","media_refs"))
        val audience=select(visibility,"Audience",listOf("PRIVATE_SELF","DISCOVERABLE","MATCHED"))
        button(visibility,"Save field visibility"){request("/profile/visibility","PUT",obj("field" to selected(field),"visibility" to selected(audience))){navigate("profile")}}
        button(visibility,"Preview profile"){request("/profile/preview","POST",obj("audience" to selected(audience))){showPreview(it,null)}}
        if(p.optBoolean("complete")&&p.optString("state") in setOf("PROFILE_INCOMPLETE","DEACTIVATED"))button(visibility,"Activate profile"){request("/lifecycle","POST",obj("action" to "REACTIVATE")){wanted="discovery";resumeSession()}}
        else label(visibility,if(p.optString("state")=="ACTIVE")"Your profile is active." else "Complete required profile details and photos before activation.")
        button(visibility,"Verification indicators"){request("/verification"){value->label(visibility,value.array("indicators").strings().joinToString(" · ").ifEmpty{"No current indicators."})}}
    }
    override fun onActivityResult(requestCode:Int,resultCode:Int,data:Intent?){
        super.onActivityResult(requestCode,resultCode,data)
        if(requestCode==42&&resultCode==RESULT_OK){pendingPhoto=data?.data?.takeIf{it.scheme=="content"};wanted="profile";if(foreground&&pendingPhoto!=null)resumeSession()}
    }
    private fun uploadPhoto(uri:Uri){
        runTask(work={a,t->
            val mime=contentResolver.getType(uri)?:error("Media type unavailable")
            require(mime in setOf("image/jpeg","image/png","image/webp"))
            val out=ByteArrayOutputStream()
            contentResolver.openInputStream(uri)?.use{input->val buf=ByteArray(8192);while(true){val n=input.read(buf);if(n<0)break;require(out.size()+n<=10*1024*1024);out.write(buf,0,n)}}?:error("Photo unavailable")
            a.photo(out.toByteArray(),mime,t!!)
        },done={applyGeneration(it);navigate("profile");showStatus("Photo added.")})
    }
    private fun loadPhoto(parent:LinearLayout,id:String,ref:String){
        runTask(work={a,t->
            val out=a.request("/profile/media/read","POST",obj("profileId" to id,"mediaRef" to ref),t)
            require(out.getString("mime")=="image/jpeg")
            require(out.getLong("authorityGeneration")==generation)
            val raw=android.util.Base64.decode(out.getString("data"),android.util.Base64.DEFAULT)
            require(raw.size<=5*1024*1024)
            val bounds=BitmapFactory.Options().apply{inJustDecodeBounds=true}
            BitmapFactory.decodeByteArray(raw,0,raw.size,bounds);require(bounds.outWidth>0&&bounds.outHeight>0)
            var sample=1;while(maxOf(bounds.outWidth,bounds.outHeight)/sample>768)sample*=2
            val image=BitmapFactory.decodeByteArray(raw,0,raw.size,BitmapFactory.Options().apply{inSampleSize=sample})?:error("Invalid photo")
            Pair(out,image)
        },done={(out,image)->applyGeneration(out);parent.addView(ImageView(this).apply{setImageBitmap(image);adjustViewBounds=true;contentDescription="Authorized profile photograph"},LinearLayout.LayoutParams(-1,dp(220)))})
    }
    private fun discover(cursor:String?=null){
        val p=section("Find your people")
        button(p,"Discovery preferences"){discoveryPreferences()}
        button(p,"Refresh recommendations"){navigate("discovery")}
        request("/discovery/page","POST",if(cursor==null)obj()else obj("cursor" to cursor)){data->
            val cards=data.array("items").objects()
            if(cards.isEmpty())label(content,"No current compatible recommendations.")
            for(item in cards)card(item,false)
            data.optString("nextCursor","").takeIf{it.isNotBlank()&&it!="null"}?.let{next->button(content,"Next recommendations"){epoch++;busy=false;scaffold("discovery");discover(next)}}
        }
    }
    private fun discoveryPreferences(){
        request("/discovery/preferences"){data->
            epoch++;busy=false;scaffold("discovery")
            val p=section("Private discovery preferences");val prefs=data.getJSONObject("preferences")
            val areas=listOf("")+data.array("availableAreas").strings()
            val area=select(p,"General area (blank disables location discovery)",areas,prefs.optString("coarseArea"))
            val distance=select(p,"Distance",listOf("LOCAL","REGIONAL","WIDE"),prefs.optString("distanceBand"))
            val modes=listOf("DATING","BUDDY","BOTH").map{k->CheckBox(this).apply{text=k;isChecked=k in prefs.array("discoveryModes").strings();p.addView(this)}}
            button(p,"Save discovery preferences"){
                val chosen=modes.filter{it.isChecked}.map{it.text.toString()}
                if(chosen.isEmpty()){showStatus("Choose at least one discovery mode.");return@button}
                request("/discovery/preferences","PUT",obj("coarseArea" to selected(area),"distanceBand" to selected(distance),"discoveryModes" to JSONArray(chosen))){navigate("discovery")}
            }
        }
    }
    private fun matches(){request("/matches"){data->if(data.array("items").length()==0)label(section("Mutual connections"),"No matches yet.");for(item in data.array("items").objects())card(item,true)}}
    private fun card(item:JSONObject,matched:Boolean){
        val id=item.getString("profileId");require(id.matches(Regex("^pb-[0-9a-f]{48}$"))&&id!=actor)
        val consent=item.getLong("consentEpoch");require(consent>0)
        val name=item.optString("displayName","Member");val p=section(name)
        label(p,item.optString("summary",""))
        button(p,"View profile: "+name){request("/profile/preview","POST",obj("profileId" to id)){showPreview(it,item)}}
        if(matched){
            button(p,"Open conversation: "+name){request("/messenger/entry","POST",obj("profileId" to id,"consentEpoch" to consent)){value->
                require(value.getBoolean("allowed"));val context=value.optJSONObject("context")
                if(context==null){showStatus("Encrypted Messenger owner context unavailable.");return@request}
                conversation=context;route="messages";wanted="messages";epoch++;busy=false;scaffold(route);renderConversation(context)
            }}
            button(p,"Unmatch "+name){confirm("End this match? New mutual consent is required to reconnect."){safety(id,"UNMATCH",obj(),consent)}}
        }else for(action in listOf("LIKE","PASS"))button(p,if(action=="LIKE")"Like "+name else "Pass "+name){
            request("/relationships/action","POST",obj("profileId" to id,"action" to action,"consentEpoch" to consent)){v->
                if(v.optBoolean("matched")){navigate("matches");showStatus("It's a match!")}else navigate("discovery")
            }
        }
        button(p,"Block "+name){confirm("Block this person?"){safety(id,"BLOCK",obj())}}
        button(p,"Report "+name){report(id,name)}
    }
    private fun showPreview(data:JSONObject,item:JSONObject?){
        // Replace the screen instead of retaining private preview data behind
        // another Activity/dialog. Back/route navigation re-fetches current authority.
        epoch++;busy=false;scaffold(route)
        val p=section("Authorized profile preview");val fields=data.optJSONObject("fields")?:obj()
        for(key in listOf("display_name","bio","prompt_1","prompt_2","prompt_3","pronouns","relationship_intent","lifestyle","interests","mode"))
            fields.optString(key,"").takeIf{it.isNotBlank()}?.let{label(p,it)}
        label(p,data.array("indicators").strings().joinToString(" · "),14)
        val id=data.getString("profileId")
        for((i,ref)in fields.array("media_refs").strings().withIndex())button(p,"View authorized photo "+(i+1)){loadPhoto(p,id,ref)}
        if(item!=null){button(p,"Block"){confirm("Block this person?"){safety(id,"BLOCK",obj())}};button(p,"Report"){report(id,item.optString("displayName","Member"))}}
        button(p,"Back"){navigate(route)}
    }
    private fun report(id:String,name:String,messageId:String?=null,consent:Long?=null){
        epoch++;busy=false;proof=null;conversation=null;recipient=null;route="safety";wanted="safety";scaffold(route)
        val p=section("Report "+name)
        val categories=listOf("HARASSMENT_THREATS","STALKING_DOXXING_LOCATION","IMPERSONATION_CATFISHING","MINOR_ELIGIBILITY","SEXUAL_EXPLOITATION","FRAUD_EXTORTION","HATE_ABUSE","SPAM_BOTTING_MANIPULATION","BLOCK_BAN_EVASION","DANGEROUS_UNLAWFUL","CANNABIS_COERCION_UNSAFE_TRANSACTION","OTHER")
        val category=select(p,"Category",categories,"OTHER");val note=edit(p,"Private statement","",600,true)
        if(messageId!=null)label(p,"Only the message reference and your statement are sent; decrypted text stays private.",14)
        button(p,"Submit private report"){val details=obj("category" to selected(category),"note" to note.text.toString());if(messageId!=null){details.put("messageId",messageId);details.put("consentEpoch",consent)};safety(id,"REPORT",details)}
    }
    private fun safety(id:String,action:String,details:JSONObject,consent:Long?=null){
        val data=obj("profileId" to id,"action" to action,"details" to details);if(consent!=null)data.put("consentEpoch",consent)
        request("/safety/action","POST",data){navigate(if(action=="REPORT")"safety" else route.takeIf{it in setOf("discovery","matches")}?: "matches");showStatus(if(action=="REPORT")"Report submitted privately." else if(action=="BLOCK")"Person blocked." else "Match ended.")}
    }
    private fun notices(){
        val p=section("Activity")
        button(p,"Refresh notifications"){navigate("notifications")}
        button(p,"Notification preferences"){notificationPreferences()}
        request("/notifications"){data->
            label(p,data.optInt("unread",0).toString()+" unread")
            for(row in data.array("items").objects().take(50)){
                val id=row.optString("notificationId")
                if(!id.matches(Regex("^[0-9a-f]{64}$"))||row.optBoolean("authoritative",true)||row.optString("kind") !in setOf("MATCHED","MESSAGE_AVAILABLE","ACCOUNT_UPDATE","ELIGIBILITY_UPDATE","SAFETY_UPDATE"))continue
                button(p,(if(row.optBoolean("read"))"" else "Unread — ")+row.optString("label")){
                    request("/notifications/open","POST",obj("notificationId" to id)){v->require(!v.getBoolean("authoritative")&&v.getBoolean("read"));val dest=v.getString("route");require(dest in setOf("entry","matches","settings","safety"));navigate(dest)}
                }
            }
        }
    }
    private fun notificationPreferences(){request("/notifications/preferences"){data->
        epoch++;busy=false;scaffold(route);val p=section("Notification preferences")
        val prefs=data.getJSONObject("preferences")
        val fields=listOf("matches","messages","account","safety").associateWith{k->CheckBox(this).apply{text=k;isChecked=prefs.optBoolean(k);p.addView(this)}}
        button(p,"Save preferences"){val out=JSONObject();for((k,v)in fields)out.put(k,v.isChecked);request("/notifications/preferences","PUT",obj("preferences" to out)){navigate("notifications")}}
    }}
    private fun settings(){
        val p=section("Account and privacy")
        button(p,"Sign out"){signOut(false)}
        button(p,"Sign out all devices"){confirm("Revoke all PuffBuddies sessions?"){signOut(true)}}
        button(p,"Check current session"){resumeSession()}
        if(state in setOf("ACTIVE","PROFILE_INCOMPLETE","DEACTIVATED")){
            button(p,"Hide profile"){request("/profile/visibility","PUT",obj("visibility" to "HIDDEN")){showStatus("Visibility updated.")}}
            if(eligible)button(p,"Make discoverable"){request("/profile/visibility","PUT",obj("visibility" to "DISCOVERABLE")){showStatus("Visibility updated.")}}
            if(state=="ACTIVE")button(p,"Deactivate profile"){confirm("Pause discovery and participation?"){request("/lifecycle","POST",obj("action" to "DEACTIVATE")){resumeSession()}}}
            if(state=="DEACTIVATED"&&eligible)button(p,"Reactivate profile"){request("/lifecycle","POST",obj("action" to "REACTIVATE")){resumeSession()}}
            button(p,"Delete account"){confirm("Request permanent account deletion? Safety records may be retained as required."){request("/lifecycle","POST",obj("action" to "DELETE_REQUEST")){resumeSession()}}}
        }
        button(p,"Check deletion status"){request("/deletion/status"){label(p,it.getString("state"))}}
    }
    private fun premium(){request("/premium/entitlements"){data->
        val p=section("Optional membership")
        for(o in data.array("offers").objects()){
            val cents=o.optInt("usdCents",-1);if(cents<0)continue
            val native=o.optString("nativeUnits").takeIf{it.matches(Regex("^[0-9]{1,78}$"))}?.let{java.math.BigDecimal(java.math.BigInteger(it),18).stripTrailingZeros().toPlainString()+" $420"}?:"Unavailable"
            label(p,o.getString("tier")+" — USD "+java.math.BigDecimal(cents).movePointLeft(2).setScale(2)+" / "+native,18,true)
            label(p,o.array("features").strings().joinToString(" · ").ifEmpty{"Core free features"})
        }
        label(p,"Active features: "+data.array("features").strings().joinToString(" · ").ifEmpty{"None"})
        label(p,"Purchases require canonical 420Pay confirmation. Use the web membership flow for checkout; safety and consent are always free.")
        button(p,"Open web membership"){openWeb()}
    }}
    private fun messages(){
        val p=section("Encrypted Messenger")
        label(p,"Select a mutual match to open a private conversation.")
        button(p,"Choose a match"){navigate("matches")}
        button(p,"Manage encryption device"){request("/messenger/context","POST",obj()){ctx->conversation=ctx;epoch++;busy=false;scaffold(route);renderConversation(ctx)}}
    }
    private fun renderConversation(ctx:JSONObject){
        val scope=NativeMessenger.validate(ctx,actor)
        conversation=ctx;recipient=null;proof=null
        val p=section(if(scope.device)"Encryption device" else "Private conversation")
        label(p,"Wallet approval is required for canonical Messenger operations. No plaintext is transmitted to PuffBuddies.")
        if(scope.device){
            button(p,"Register / retry encryption device"){runTask(work={_,_->messenger.registerPayload(scope)},done={beginProof(ctx,"register",it)})}
            button(p,"Rotate / retry device key"){runTask(work={_,_->messenger.rotatePayload(scope)},done={beginProof(ctx,"rotate",it)})}
            button(p,"List encryption devices"){deviceOperation(ctx,"devices")}
            val revoke=edit(p,"Registered device ID to revoke","",128)
            button(p,"Revoke encryption device"){val id=revoke.text.toString().trim();if(id.matches(Regex("^[A-Za-z0-9._:-]{1,128}$")))confirm("Revoke the selected encryption device?"){beginProof(ctx,"revoke",obj("device" to id))}else showStatus("Select a valid registered device ID.")}
            button(p,"Discard pending encrypted send"){confirm("Discard the local encrypted retry record? A submitted transaction may still settle."){runTask(work={_,_->messenger.discard(scope)},done={showStatus("Local encrypted retry record discarded.")})}}
        }else{
            for(op in listOf("request","accept","close","keys","inbox","history"))button(p,when(op){"keys"->"Load recipient encryption keys";"inbox"->"Incoming messages";"history"->"Sent messages";else->op.replaceFirstChar{it.uppercase()}+" conversation"}){deviceOperation(ctx,op)}
            button(p,"Retry pending encrypted message"){runTask(work={_,_->messenger.pending(scope)?:error("No pending send")},done={beginProof(ctx,"send",it)})}
            button(p,"Discard pending encrypted message"){confirm("Discard the local encrypted retry record? A submitted transaction may still settle."){runTask(work={_,_->messenger.discard(scope)},done={showStatus("Local encrypted retry record discarded.")})}}
            button(p,"Block"){confirm("Block this person?"){safety(scope.peer,"BLOCK",obj())}}
            button(p,"Report"){report(scope.peer,"this member")}
        }
        button(p,"Open web Messenger"){openWeb()}
        button(p,"Back to matches"){navigate("matches")}
    }
    private fun deviceOperation(ctx:JSONObject,op:String){
        val scope=NativeMessenger.validate(ctx,actor)
        runTask(work={_,_->messenger.devicePayload(scope)},done={beginProof(ctx,op,it)})
    }
    private fun beginProof(ctx:JSONObject,operation:String,payload:JSONObject){
        val scope=NativeMessenger.validate(ctx,actor)
        val pending=messenger.prepare(ctx,scope,operation,payload);proof=pending;transactionPending=null
        route="messages";wanted=route;epoch++;busy=false;scaffold(route);proofScreen(pending)
    }
    private fun resumeProof(p:NativeProof){
        request("/messenger/context","POST",p.scope.apiScope()){ctx->
            require(messenger.sameContext(p.context,ctx));conversation=ctx;val current=if(p.expires<=now())messenger.prepare(ctx,p.scope,p.operation,p.payload)else p;proof=current;proofScreen(current)
        }
    }
    private fun proofScreen(p:NativeProof){
        val panel=section("Approve "+p.operation+" with Wallet")
        label(panel,"Sign the exact message below with the compatible Wallet. The request expires shortly.")
        label(panel,p.message,13)
        button(panel,"Copy Messenger proof message"){copy("Messenger proof",p.message)}
        val sig=edit(panel,"Wallet proof signature","",132,secret=true)
        button(panel,"Submit Messenger proof"){
            val signature=sig.text.toString().trim();sig.text.clear()
            if(!signature.matches(Regex("^0x[0-9a-fA-F]{130}$"))||p.expires<=now()){showStatus("Proof invalid or expired. Renew the request.");return@button}
            runTask(work={a,t->
                val ctx=a.request("/messenger/context","POST",p.scope.apiScope(),t)
                require(messenger.sameContext(p.context,ctx))
                val body=p.scope.apiScope().put("operation",p.operation).put("payload",p.payload).put("walletProof",messenger.walletProof(p,signature))
                a.request("/messenger/exchange","POST",body,t)
            },done={result->applyGeneration(result);proof=null;messengerResult(p,result)})
        }
        button(panel,"Renew proof request"){beginProof(p.context,p.operation,p.payload)}
        button(panel,"Cancel approval"){proof=null;epoch++;busy=false;scaffold(route);renderConversation(p.context)}
    }
    private fun messengerResult(p:NativeProof,result:JSONObject){
        val scope=p.scope
        if(result.optString("status")=="wallet_transaction"){transactionScreen(p,messenger.transaction(p,result));return}
        require(result.getString("status")=="accepted")
        runTask(work={_,_->messenger.accept(p,result)},done={messages->
            epoch++;busy=false;scaffold(route);renderConversation(p.context)
            val panel=section("Operation confirmed")
            label(panel,"Canonical operation confirmed.")
            if(p.operation=="keys"){
                val key=result.array("devices").objects().firstOrNull()
                if(key!=null){
                    recipient=key;val input=edit(panel,"Encrypted message","",16000,true)
                    button(panel,"Encrypt message and request approval"){
                        val text=input.text.toString();input.text.clear()
                        runTask(work={_,_->messenger.encrypt(scope,key,text)},done={beginProof(p.context,"send",it)})
                    }
                }else label(panel,"Recipient has no active encryption device.")
            }
            if(messages.isEmpty()&&p.operation in setOf("inbox","history"))label(panel,"No current messages for this device.")
            for(message in messages){
                label(panel,message.text)
                if(message.incoming&&message.messageId!=null){val mid=message.messageId
                    button(panel,"Report message"){report(scope.peer,"this member",mid,scope.consent)}
                    button(panel,"Acknowledge read"){runTask(work={_,_->messenger.devicePayload(scope).put("message_id",mid).put("read",true)},done={beginProof(p.context,"ack",it)})}
                }
            }
        })
    }
    private fun transactionScreen(p:NativeProof,tx:JSONObject){
        transactionPending=Pair(p,tx);proof=null;epoch++;busy=false;scaffold(route);val panel=section("Wallet transaction required")
        label(panel,"The owner requires a Wallet transaction. Nothing has been broadcast. Explicitly approve the validated request with a compatible Wallet, then reconcile after finalization. Automatic native Wallet transaction handoff is unavailable.")
        label(panel,tx.toString(),13)
        button(panel,"Copy validated transaction request"){copy("Wallet transaction",tx.toString())}
        button(panel,"Reconcile operation"){beginProof(p.context,p.operation,p.payload)}
        button(panel,"Back"){navigate("matches")}
    }
    private fun confirm(message:String,action:()->Unit){
        dialog=AlertDialog.Builder(this).setMessage(message).setNegativeButton("Cancel",null).setPositiveButton("Confirm"){_,_->action()}.create()
        dialog?.show()
    }
    override fun onResume(){super.onResume();foreground=true;resumeSession()}
    override fun onPause(){
        foreground=false;epoch++;busy=false;generation=0;recipient=null;conversation=null;dialog?.dismiss();dialog=null
        content.removeAllViews();root.removeAllViews();root.addView(TextView(this).apply{text="PuffBuddies — private view cleared"})
        super.onPause()
    }
    override fun onBackPressed(){if(route!="entry"&&foreground)navigate(if(signed&&state=="ACTIVE")"discovery" else "entry")else super.onBackPressed()}
    override fun onDestroy(){networkCallback?.let{runCatching{getSystemService(android.net.ConnectivityManager::class.java).unregisterNetworkCallback(it)}};worker.shutdownNow();super.onDestroy()}
}
