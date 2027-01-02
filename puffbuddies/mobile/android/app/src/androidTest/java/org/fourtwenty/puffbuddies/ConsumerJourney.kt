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
    private fun waitText(value:String):UiObject2 {
        repeat(3){
            device.findObject(By.text(value))?.let{return it}
            runCatching{UiScrollable(UiSelector().description("PuffBuddies content")).setAsVerticalList().scrollIntoView(UiSelector().text(value))}
            device.wait(Until.findObject(By.text(value)),3000)?.let{return it}
        }
        val dump=java.io.ByteArrayOutputStream();device.dumpWindowHierarchy(dump);android.util.Log.e("PB_R15_TEST","Missing UI text: "+value+"; visible text: "+Regex("text=\"([^\"]*)\"").findAll(dump.toString("UTF-8")).map{it.groupValues[1]}.filter{it.isNotBlank()}.joinToString(" | ").take(3000));error("Missing UI text: "+value)
    }
    private fun click(value:String){waitText(value).click();device.waitForIdle()}
    private fun field(name:String,value:String){
        var item=device.findObject(By.desc(name).clazz("android.widget.EditText"))
        if(item==null){runCatching{UiScrollable(UiSelector().description("PuffBuddies content")).setAsVerticalList().scrollIntoView(UiSelector().description(name).className("android.widget.EditText"))};item=device.wait(Until.findObject(By.desc(name).clazz("android.widget.EditText")),8000)}
        val input=requireNotNull(item);input.click();input.text=value
        device.waitForIdle()
        val ime=device.executeShellCommand("dumpsys input_method")
        if(ime.contains("mInputShown=true")||ime.contains("isInputViewShown=true"))device.pressBack()
        device.waitForIdle()
    }
    private fun nav(label:String){
        val desc="Navigate "+label
        var item=device.findObject(By.desc(desc))
        if(item==null){UiScrollable(UiSelector().description("PuffBuddies navigation")).setAsHorizontalList().scrollIntoView(UiSelector().description(desc));item=device.wait(Until.findObject(By.desc(desc)),5000)}
        requireNotNull(item).click();device.waitForIdle()
    }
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
        ActivityScenario.launch(MainActivity::class.java).use{scenario->
            waitText("Request Wallet challenge");assertNull(device.findObject(By.desc("Navigate Discover")))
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
            click("View photo 1");assertNotNull(device.wait(Until.findObject(By.desc("Authorized profile photograph")),10000))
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
            nav("Matches");click("Block Cedar");click("Confirm");waitText("Person blocked.")
            scenario.moveToState(Lifecycle.State.CREATED);scenario.moveToState(Lifecycle.State.RESUMED);waitText("No matches yet.")
            nav("Settings");click("Hide profile");waitText("Visibility updated.")
            click("Sign out");waitText("Signed out. Server revocation confirmed.");assertNull(store.load())
            assertNull(device.findObject(By.desc("Navigate Matches")))
            fixture("assert")
        }
        println("PB_R15_ANDROID_JOURNEY_PASS actual Android UI, HTTPS, Keystore, media multipart, Messenger ECDH/AES-GCM and lifecycle")
    }
}
