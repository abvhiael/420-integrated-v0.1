package org.integrated420.smokesignals
import android.net.Uri
import android.util.Base64
import org.json.JSONObject
import java.net.URI
import java.security.MessageDigest
import java.security.SecureRandom

internal const val ORIGIN="https://smokesignals.420integrated.org"
internal const val HOST="smokesignals.420integrated.org"
internal const val SCHEME="org.integrated420.smokesignals"
internal const val COOKIE="__Host-app420_session"
internal val token=Regex("^[A-Za-z0-9_-]{43}$")
internal val uuid=Regex("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
internal fun encode(v:ByteArray)=Base64.encodeToString(v,Base64.URL_SAFE or Base64.NO_PADDING or Base64.NO_WRAP)
internal fun random()=encode(ByteArray(32).also{SecureRandom().nextBytes(it)})
internal fun canonical(raw:String):Boolean=runCatching{
 val u=URI(raw);u.scheme=="https"&&u.host==HOST&&u.port==-1&&u.rawUserInfo==null&&u.rawPath==u.path
}.getOrDefault(false)
internal fun appPage(raw:String):Boolean=runCatching{
 val u=URI(raw);canonical(raw)&&u.rawQuery==null&&u.path in setOf("/","/index.html","/signals.html","/account.html","/social.html")&&
 (u.rawFragment==null||u.rawFragment.length<=180&&u.rawFragment.matches(Regex("/[A-Za-z0-9_/?=&%.-]*")))
}.getOrDefault(false)
internal fun shareID(raw:String):String?=runCatching{
 val u=URI(raw);if(!appPage(raw)||u.path!="/signals.html")null else u.fragment?.removePrefix("/signal/")?.takeIf{uuid.matches(it)}
}.getOrNull()
internal data class LoginFlow(val verifier:String,val state:String,val issued:Long){
 fun valid(now:Long=System.currentTimeMillis())=token.matches(verifier)&&token.matches(state)&&now>=issued&&now-issued<300000L
 fun url():String {require(valid());val challenge=encode(MessageDigest.getInstance("SHA-256").digest(verifier.toByteArray(Charsets.US_ASCII)));return "$ORIGIN/420id-api/native/start?challenge=$challenge&state=$state"}
 fun code(raw:String):String?=runCatching{
  val u=URI(raw);val a=Uri.parse(raw);if(!valid()||u.scheme!=SCHEME||u.host!="auth"||u.port!=-1||u.rawUserInfo!=null||u.path!="/callback"||u.rawFragment!=null||a.queryParameterNames!=setOf("code","state")||a.getQueryParameters("state").size!=1||a.getQueryParameter("state")!=state||a.getQueryParameters("code").size!=1)null else a.getQueryParameter("code")?.takeIf{token.matches(it)}
 }.getOrNull()
 fun json()=JSONObject().put("verifier",verifier).put("state",state).put("issued",issued).toString()
 companion object{
  fun create()=LoginFlow(random(),random(),System.currentTimeMillis())
  fun decode(raw:String?):LoginFlow? {if(raw==null)return null;return runCatching{val j=JSONObject(raw);LoginFlow(j.getString("verifier"),j.getString("state"),j.getLong("issued")).takeIf{it.valid()}}.getOrNull()}
 }
}
internal fun validHint(data:Map<String,String>)=data.keys==setOf("event")&&data["event"]=="private_update"
