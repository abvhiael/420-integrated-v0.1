package org.integrated420.smokesignals
import android.content.Context
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import androidx.test.core.app.ActivityScenario
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.lifecycle.Lifecycle
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
@RunWith(AndroidJUnit4::class)
class NativeQualification{
 @Test fun linksAndProof(){
  assertTrue(appPage("$ORIGIN/signals.html#/new"));assertFalse(appPage("http://$HOST/"));assertFalse(appPage("https://$HOST.evil.example/index.html"));assertFalse(appPage("$ORIGIN/420id-api/auth/session"));assertFalse(appPage("$ORIGIN/account.html?token=x"))
  val flow=LoginFlow.create();val code=random()
  assertEquals(code,flow.code("$SCHEME://auth/callback?code=$code&state=${flow.state}"))
  assertNull(flow.code("$SCHEME://auth/callback?code=$code&state=${random()}"))
  assertNull(flow.code("$SCHEME://auth/callback?code=$code&state=${flow.state}&state=${flow.state}"))
  assertTrue(validHint(mapOf("event" to "private_update")));assertFalse(validHint(mapOf("event" to "private_update","body" to "private")))
 }
 @Test fun keystorePersistence(){
  val context=ApplicationProvider.getApplicationContext<Context>();val name="ss16-qualification";val first=Vault(context,name);first.clear()
  val secret=random();first.put("pending",secret);assertEquals(secret,Vault(context,name).get("pending"))
  assertFalse(context.getSharedPreferences(name,Context.MODE_PRIVATE).getString("pending","")!!.contains(secret))
  first.clear();assertNull(Vault(context,name).get("pending"))
 }
 @Test fun nativeNavigationAndLifecycle(){
  fun buttons(v:View):List<Button>{if(v is Button)return listOf(v);if(v is ViewGroup)return (0 until v.childCount).flatMap{buttons(v.getChildAt(it))};return emptyList()}
  ActivityScenario.launch(MainActivity::class.java).use{scenario->
   scenario.onActivity{a->val b=buttons(a.findViewById(android.R.id.content));assertTrue(b.map{it.text.toString()}.containsAll(listOf("Home","Explore","Compose","Alerts","Account","Sign in","Share","Wallet","More")));b.first{it.text=="Compose"}.performClick();assertFalse(a.web.settings.allowFileAccess)}
   scenario.moveToState(Lifecycle.State.CREATED);scenario.onActivity{assertEquals(View.INVISIBLE,it.web.visibility)}
   scenario.moveToState(Lifecycle.State.RESUMED);scenario.onActivity{assertEquals(android.webkit.WebSettings.MIXED_CONTENT_NEVER_ALLOW,it.web.settings.mixedContentMode)}
  }
 }
}
