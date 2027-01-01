package org.fourtwenty.puffbuddies

import android.app.Activity
import android.os.Bundle
import android.content.pm.PackageManager
import android.widget.Button
import android.widget.CheckBox
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import org.json.JSONObject
import java.net.URI
import java.net.URL
import java.util.UUID
import java.util.concurrent.Executors
import javax.net.ssl.HttpsURLConnection

class MainActivity: Activity() {
    private lateinit var root: LinearLayout
    private lateinit var inbox: LinearLayout
    private lateinit var store: PuffBuddiesSecureSessionStore
    private val worker = Executors.newSingleThreadExecutor()
    private var epoch = 0
    private var generation = 0
    private var foreground = false
    private var inboxOpen = false
    private val routes = linkedMapOf("entry" to "Eligibility", "profile" to "Profile & photos", "discovery" to "Discovery", "matches" to "Matches & messaging", "notifications" to "Notifications", "safety" to "Safety: Block • Report • Unmatch", "settings" to "Settings: Visibility • Deactivate • Delete", "premium" to "Premium: feature availability only")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        store=PuffBuddiesSecureSessionStore(this)
        root=LinearLayout(this).apply { orientation=LinearLayout.VERTICAL }
        inbox=LinearLayout(this).apply { orientation=LinearLayout.VERTICAL }
        setContentView(ScrollView(this).apply { addView(root) })
        showRoute("notifications", false)
    }
    private fun button(parent:LinearLayout,label:String,action:()->Unit){
        parent.addView(Button(this).apply { text=label;setOnClickListener { action() } })
    }
    private fun showRoute(route:String,load:Boolean=true){
        epoch++;generation=0;root.removeAllViews();inbox.removeAllViews()
        inboxOpen=route=="notifications"
        for ((key,label) in routes) button(root,label){showRoute(key)}
        if(inboxOpen){
            root.addView(inbox)
            if(load&&foreground)refresh()
        }else root.addView(TextView(this).apply{text=routes[route]?:routes["entry"]})
    }
    private fun request(path:String,method:String,body:JSONObject?,token:String):JSONObject{
        val app=packageManager.getApplicationInfo(packageName,PackageManager.GET_META_DATA)
        val raw=app.metaData?.getString("puffbuddies.apiBase")?:error("API unavailable")
        val u=URI(raw)
        require(u.scheme=="https"&&!u.host.isNullOrBlank()&&u.userInfo==null&&u.query==null&&u.fragment==null&&u.path=="/api/puffbuddies/v1")
        val connection=URL(raw+path).openConnection() as HttpsURLConnection
        try{
            connection.instanceFollowRedirects=false;connection.useCaches=false
            connection.connectTimeout=8000;connection.readTimeout=8000;connection.requestMethod=method
            connection.setRequestProperty("Authorization","Bearer "+token);connection.setRequestProperty("Accept","application/json")
            if(body!=null){
                connection.doOutput=true;connection.setRequestProperty("Content-Type","application/json")
                connection.setRequestProperty("Idempotency-Key",UUID.randomUUID().toString())
                connection.outputStream.use{it.write(body.toString().toByteArray(Charsets.UTF_8))}
            }
            require(connection.responseCode==200)
            val out=java.io.ByteArrayOutputStream()
            connection.inputStream.use{input->
                val b=ByteArray(4096);while(true){val n=input.read(b);if(n<0)break;require(out.size()+n<=65536);out.write(b,0,n)}
            }
            return JSONObject(out.toString("UTF-8"))
        }finally{connection.disconnect()}
    }
    private fun execute(path:String,method:String="GET",body:JSONObject?=null,display:(JSONObject)->Unit){
        val current=epoch
        worker.submit{
            try{
                val token=store.load()?:error("Session unavailable")
                val value=request(path,method,body,token)
                runOnUiThread{
                    if(!foreground||!inboxOpen||epoch!=current)return@runOnUiThread
                    try{
                        require(store.load()==token)
                        val next=value.getInt("authorityGeneration");require(next>=generation);generation=next
                        display(value)
                    }catch(_:Exception){unavailable()}
                }
            }catch(_:Exception){runOnUiThread{if(foreground&&inboxOpen&&epoch==current)unavailable()}}
        }
    }
    private fun unavailable(){
        epoch++;inbox.removeAllViews();button(inbox,"Refresh notifications"){refresh()}
        inbox.addView(TextView(this).apply{text="Current notifications unavailable."})
    }
    private fun refresh(){
        epoch++;inbox.removeAllViews();button(inbox,"Refresh notifications"){refresh()}
        execute("/notifications"){data->
            inbox.removeAllViews();button(inbox,"Refresh notifications"){refresh()}
            val items=data.getJSONArray("items")
            inbox.addView(TextView(this).apply{text=data.getInt("unread").toString()+" unread"})
            for(i in 0 until minOf(items.length(),50)){
                val row=items.getJSONObject(i);val id=row.getString("notificationId")
                if(row.getBoolean("authoritative")||!id.matches(Regex("^[0-9a-f]{64}$")))continue
                val kind=row.getString("kind");if(kind !in setOf("MATCHED","MESSAGE_AVAILABLE","ACCOUNT_UPDATE","ELIGIBILITY_UPDATE","SAFETY_UPDATE"))continue
                button(inbox,(if(row.getBoolean("read")) "" else "Unread — ")+row.getString("label")){
                    execute("/notifications/open","POST",JSONObject().put("notificationId",id)){result->
                        val route=result.getString("route");require(!result.getBoolean("authoritative")&&result.getBoolean("read")&&route in setOf("matches","settings","entry","safety"))
                        showRoute(route)
                    }
                }
            }
            button(inbox,"Load current preferences"){preferences()}
        }
    }
    private fun preferences(){
        execute("/notifications/preferences"){value->
            inbox.removeAllViews();val prefs=value.getJSONObject("preferences")
            val fields=linkedMapOf<String,CheckBox>()
            for(key in listOf("matches","messages","account","safety")){
                val box=CheckBox(this).apply{text=key;isChecked=prefs.getBoolean(key)}
                fields[key]=box;inbox.addView(box)
            }
            button(inbox,"Save preferences"){
                val changed=JSONObject();for((key,box) in fields)changed.put(key,box.isChecked)
                execute("/notifications/preferences","PUT",JSONObject().put("preferences",changed)){refresh()}
            }
            button(inbox,"Back to notifications"){refresh()}
        }
    }
    override fun onResume(){super.onResume();foreground=true;if(inboxOpen)refresh()}
    override fun onPause(){foreground=false;epoch++;generation=0;inbox.removeAllViews();super.onPause()}
    override fun onDestroy(){worker.shutdownNow();super.onDestroy()}
}
