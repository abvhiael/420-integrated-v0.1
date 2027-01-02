package org.fourtwenty.puffbuddies

import android.app.Activity
import android.app.Instrumentation
import android.content.ContentValues
import android.content.Intent
import android.content.IntentFilter
import android.graphics.Bitmap
import android.provider.MediaStore
import androidx.lifecycle.Lifecycle
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.*
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.net.URL
import javax.net.ssl.HttpsURLConnection

@RunWith(AndroidJUnit4::class)
class ConsumerJourney {
    private val inst=InstrumentationRegistry.getInstrumentation()
    private val device=UiDevice.getInstance(inst)
    private val signature="0x"+"ab".repeat(65)
    private lateinit var scenario: ActivityScenario<MainActivity>
    private fun views(v:android.view.View):Sequence<android.view.View> = sequence {
        yield(v)
        if(v is android.view.ViewGroup)for(i in 0 until v.childCount)yieldAll(views(v.getChildAt(i)))
    }
    private fun hasDesc(desc:String):Boolean {
        var found=false
        scenario.onActivity{a->found=views(a.window.decorView).any{it.isShown&&it.contentDescription?.toString()==desc}}
        return found
    }
    private fun useView(name:String,predicate:(android.view.View)->Boolean,action:((android.view.View)->Unit)?=null){
        val end=android.os.SystemClock.elapsedRealtime()+20000
        var visible=""
        do{
            var found=false
            scenario.onActivity{a->
                val current=views(a.window.decorView).filter{it.isShown}.toList()
                val working=current.any{it is android.widget.TextView&&it.text.toString()=="Working…"}
                visible=current.filterIsInstance<android.widget.TextView>().map{it.text.toString()}.filter{it.isNotBlank()}.joinToString(" | ").take(2000)
                val target=current.firstOrNull(predicate)
                if(target!=null&&(action==null||!working)){action?.invoke(target);found=true}
            }
            if(found){inst.waitForIdleSync();println("PB_R15_STAGE "+name);return}
            android.os.SystemClock.sleep(150)
        }while(android.os.SystemClock.elapsedRealtime()<end)
        android.util.Log.e("PB_R15_TEST","Missing current view: "+name+"; visible text: "+visible)
        error("Missing current view: "+name)
    }
    private fun waitText(value:String)=useView(value,{it is android.widget.TextView&&it.text.toString()==value})
    private fun click(value:String){
        useView(value,{it is android.widget.Button&&it.text.toString()==value&&it.isEnabled}){assertTrue("Click did not invoke listener: "+value,it.performClick())}
    }
    // A platform AlertDialog owns a separate Window; the Activity decor alone
    // cannot find its buttons. Inspect current attached process windows on the
    // main thread, and activate the actual displayed Android dialog button.
    private fun dialogAction(message:String,positive:Boolean){
        val deadline=android.os.SystemClock.elapsedRealtime()+15000
        val id=if(positive)android.R.id.button1 else android.R.id.button2
        val expected=if(positive)"Confirm" else "Cancel"
        var snapshot=""
        do{
            var clicked=false
            scenario.onActivity{
                val roots=android.view.inspector.WindowInspector.getGlobalWindowViews()
                val visible=roots.filter{it.isAttachedToWindow&&it.isShown}.map{root->views(root).filter{it.isShown}.toList()}
                snapshot=visible.flatten().filterIsInstance<android.widget.TextView>().map{it.text.toString()}.filter{it.isNotBlank()}.joinToString(" | ").take(2500)
                val window=visible.firstOrNull{nodes->nodes.any{it is android.widget.TextView&&it.text.toString()==message}}
                val target=window?.firstOrNull{it is android.widget.Button&&it.id==id&&it.isEnabled&&it.text.toString().equals(expected,true)}
                if(target!=null){assertTrue(target.performClick());clicked=true}
            }
            if(clicked){inst.waitForIdleSync();println("PB_R15_STAGE dialog "+expected);return}
            android.os.SystemClock.sleep(150)
        }while(android.os.SystemClock.elapsedRealtime()<deadline)
        android.util.Log.e("PB_R15_TEST","Confirmation window missing: "+snapshot)
        error("Missing dialog "+expected)
    }
    private fun field(name:String,value:String)=useView(name,{it is android.widget.EditText&&it.contentDescription?.toString()==name}){(it as android.widget.EditText).setText(value)}
    private fun nav(label:String)=useView("Navigate "+label,{it is android.widget.Button&&it.contentDescription?.toString()=="Navigate "+label&&it.isEnabled}){assertTrue(it.performClick())}
    private fun fixture(path:String){
        val c=URL("https://10.0.2.2:18765/__fixture/"+path).openConnection() as HttpsURLConnection
        try{c.connectTimeout=8000;c.readTimeout=8000;assertEquals(200,c.responseCode);c.inputStream.use{it.readBytes()}}finally{c.disconnect()}
    }
    private fun proof(){waitText("Submit Messenger proof");field("Wallet proof signature",signature);click("Submit Messenger proof");waitText("Canonical operation confirmed.")}
    @Test fun canonicalJourney(){
        val context=inst.targetContext
        val store=PuffBuddiesSecureSessionStore(context);store.clear()
        assertNull(store.load())
        val trial="a".repeat(64);store.save(trial);assertEquals(trial,store.load());store.clear();assertNull(store.load())
        assertEquals("matches",PuffBuddiesAuthorityPolicy.routeLink("https://fixture.example/matches","fixture.example"))
        for(url in listOf("http://fixture.example/matches","https://other.example/matches","https://fixture.example/admin","https://fixture.example/matches?token=a","https://fixture.example:444/matches","https://fixture.example/matches#x"))assertNull(PuffBuddiesAuthorityPolicy.routeLink(url,"fixture.example"))
        ActivityScenario.launch(MainActivity::class.java).use{launched->
            scenario=launched
            waitText("Request Wallet challenge");assertFalse(hasDesc("Navigate Discover"))
            field("Wallet signing address","0x"+"1".repeat(40));click("Request Wallet challenge")
            waitText("Complete Wallet sign-in");field("Wallet message signature",signature);click("Complete Wallet sign-in")
            waitText("Adult eligibility is not established. Complete verification with the approved Identity authority.")
            fixture("eligible");click("Check eligibility and session");waitText("Save profile")
            field("Display name","Test member");field("About","Private native profile");click("Save profile");waitText("Add photo")
            val uri=context.contentResolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI,ContentValues().apply{put(MediaStore.MediaColumns.DISPLAY_NAME,"pb-fixture-photo.png");put(MediaStore.MediaColumns.MIME_TYPE,"image/png")})!!
            context.contentResolver.openOutputStream(uri)!!.use{out->Bitmap.createBitmap(40,40,Bitmap.Config.ARGB_8888).compress(Bitmap.CompressFormat.PNG,100,out)}
            val filter=IntentFilter(Intent.ACTION_OPEN_DOCUMENT).apply{addCategory(Intent.CATEGORY_OPENABLE);addDataType("image/*")}
            val monitor=inst.addMonitor(filter,Instrumentation.ActivityResult(Activity.RESULT_OK,Intent().setData(uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)),true)
            try{click("Add photo");assertTrue("Photo-picker result interceptor was not hit",inst.checkMonitorHit(monitor,1));waitText("View photo 1")}finally{inst.removeMonitor(monitor);context.contentResolver.delete(uri,null,null)}
            click("View photo 1");useView("Authorized profile photograph",{it.contentDescription?.toString()=="Authorized profile photograph"})
            click("Activate profile");waitText("View profile: Cedar")
            click("View profile: Cedar");waitText("Authorized bio");click("Back")
            click("Pass Juniper");click("Like Cedar");waitText("Open conversation: Cedar")
            nav("Messages");click("Manage encryption device");click("Register / retry encryption device");proof()
            nav("Matches");click("Open conversation: Cedar");click("Request conversation");proof()
            click("Load recipient encryption keys");proof();field("Encrypted message","Hello Cedar");click("Encrypt message and request approval");proof()
            click("Sent messages");proof();waitText("Sent: Hello Cedar")
            nav("Activity");click("Unread — You have a new match");waitText("Open conversation: Cedar")
            click("Report Cedar");field("Private statement","Fixture report");click("Submit private report");waitText("Report submitted privately.")
            nav("Membership");waitText("PLUS — USD 3.99 / 3.99 $420")
            nav("Discover");waitText("No current compatible recommendations.");fixture("deny");click("Refresh recommendations");waitText("This action is not currently available to your account.");click("Refresh current screen");waitText("Refresh recommendations")
            nav("Matches");click("Block Cedar");dialogAction("Block this person?",false)
            waitText("Open conversation: Cedar");fixture("before-block")
            click("Block Cedar");dialogAction("Block this person?",true)
            waitText("No matches yet.");fixture("blocked")
            scenario.moveToState(Lifecycle.State.CREATED)
            scenario.moveToState(Lifecycle.State.RESUMED);waitText("No matches yet.");fixture("resumed")
            assertFalse(hasDesc("Open conversation: Cedar"))
            nav("Settings");click("Hide profile");waitText("Visibility updated.");fixture("hidden")
            val revoked=store.load()?:error("Missing session before sign-out")
            click("Sign out");waitText("Signed out. Server revocation confirmed.");assertNull(store.load())
            assertFalse(hasDesc("Navigate Matches"))
            try{
                PuffBuddiesApi("https://10.0.2.2:18765/api/puffbuddies/v1").request("/session",token=revoked)
                fail("Revoked bearer was accepted")
            }catch(e:PbApiException){assertEquals(401,e.status)}
            fixture("assert")
        }
        println("PB_R15_ANDROID_JOURNEY_PASS actual Android UI, HTTPS, Keystore, media multipart, Messenger ECDH/AES-GCM and lifecycle")
    }
}
