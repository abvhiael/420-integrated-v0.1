package org.integrated420.doobr
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.core.app.ActivityScenario
import androidx.test.core.app.ApplicationProvider
import androidx.test.platform.app.InstrumentationRegistry
import androidx.lifecycle.Lifecycle
import org.junit.Test
import org.junit.Assert.*
import org.junit.runner.RunWith
import org.json.JSONObject
import org.json.JSONArray
import java.time.Instant
import android.content.Context
@RunWith(AndroidJUnit4::class)
class NativeIntegrationTest {
 @Test fun sealedCredentialRecoveryAndTamper(){
  val ctx=ApplicationProvider.getApplicationContext<Context>();val name="rm13-test-vault";val v=Vault(ctx,name);v.clear()
  val c=Credentials("test-token","a".repeat(32));v.save(c)
  assertEquals(c,Vault(ctx,name).load())
  val p=ctx.getSharedPreferences(name,Context.MODE_PRIVATE);assertFalse(p.getString("sealed","")!!.contains(c.token))
  p.edit().putString("sealed","AAAA").commit();assertNull(v.load());assertNull(Vault(ctx,name).load());v.clear()
 }
 @Test fun reconnectQueueRevocationAndPermission(){
  val v=Vault(ApplicationProvider.getApplicationContext(),"rm13-test-queue");v.clear()
  var mode="OK";var now=Instant.now();val requests=mutableListOf<JSONObject>()
  val transport=object:Transport{override fun request(c:Credentials,body:JSONObject):JSONObject{
   requests.add(body);if(mode=="DENIED")throw NativeDenied();if(mode=="DOWN")throw NativeUnavailable()
   val a=body.optJSONArray("commands")?:JSONArray()
   if(body.getString("operation")!="REPLAY")return JSONObject().put("status","REGISTERED").put("regulated_operations_enabled",false)
   val out=JSONArray();for(i in 0 until a.length())out.put(JSONObject().put("command_id",a.getJSONObject(i).getString("command_id")).put("status","DUPLICATE"))
   return JSONObject().put("status","OK").put("processed",out).put("expires_at",now.plusSeconds(600).toString()).put("regulated_operations_enabled",false)
  }}
  val s=MobileSession(v,transport){now};s.foreground(true);s.install(Credentials("test-token","c".repeat(32)));assertTrue(s.reconnect())
  val id=s.enqueue("REFRESH_STATUS",randomId());assertEquals(1,s.pendingCount());s.foreground(false);assertFalse(s.active())
  s.foreground(true);assertTrue(s.reconnect());assertEquals(id,requests.last().getJSONArray("commands").getJSONObject(0).getString("command_id"))
  assertEquals(0,s.pendingCount());repeat(32){s.enqueue("REFRESH_STATUS",randomId())};assertTrue(runCatching{s.enqueue("REFRESH_STATUS",randomId())}.isFailure)
  now=now.plusSeconds(301);assertTrue(s.reconnect());assertEquals(0,requests.last().getJSONArray("commands").length())
  assertFalse(s.hint(mapOf("event" to "REVIEW_REQUIRED","opaque_ref" to "person@example.invalid")))
  assertTrue(s.hint(mapOf("event" to "REVIEW_REQUIRED","opaque_ref" to randomId())));assertEquals(1,s.pendingCount())
  s.permissionLost();assertEquals(0,s.pendingCount());assertFalse(s.active());assertTrue(s.reconnect());assertTrue(s.notification(true,"fixture-provider-token"))
  mode="DOWN";assertFalse(s.reconnect());assertFalse(s.active());mode="OK";assertTrue(s.reconnect())
  mode="DENIED";assertFalse(s.reconnect());assertNull(v.load());assertEquals(0,s.pendingCount())
 }
 @Test fun nativeActivityPauseRelaunch(){
  ActivityScenario.launch(MainActivity::class.java).use{s->
   s.moveToState(Lifecycle.State.CREATED);s.moveToState(Lifecycle.State.RESUMED)
   s.onActivity{a->assertTrue(a.window.attributes.flags and android.view.WindowManager.LayoutParams.FLAG_SECURE!=0);assertNotNull(a.findViewById<android.view.View>(android.R.id.content))}
   s.recreate();s.moveToState(Lifecycle.State.RESUMED)
  }
  assertNull(Vault(ApplicationProvider.getApplicationContext()).load())
 }
}
