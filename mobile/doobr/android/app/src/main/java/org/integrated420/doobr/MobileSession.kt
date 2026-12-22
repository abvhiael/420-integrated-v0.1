package org.integrated420.doobr

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import org.json.JSONObject
import org.json.JSONArray
import java.net.URL
import java.net.URI
import javax.net.ssl.HttpsURLConnection
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.MessageDigest
import java.security.Signature
import java.security.spec.ECGenParameterSpec
import java.time.Instant
import java.util.UUID
import android.os.Build

internal const val NATIVE_PATH="/private/v1/mobile/native"
internal fun randomId()=UUID.randomUUID().toString()
internal fun opaque(v:String)=runCatching { val u=UUID.fromString(v); u.toString()==v && u.version()==4 }.getOrDefault(false)
internal fun sha(b:ByteArray)=MessageDigest.getInstance("SHA-256").digest(b).joinToString(""){"%02x".format(it.toInt() and 255)}
internal fun b64(b:ByteArray)=Base64.encodeToString(b,Base64.NO_WRAP)
internal fun exact(j:JSONObject,vararg fields:String)=j.keys().asSequence().toSet()==fields.toSet()
internal data class Credentials(val token:String,val csrf:String) {
 init { require(token.matches(Regex("[!-~]{1,4096}")) && csrf.matches(Regex("[!-~]{16,4096}"))) }
 fun json()=JSONObject().put("token",token).put("csrf",csrf)
}
internal interface Signer { fun publicKey():ByteArray; fun sign(bytes:ByteArray):ByteArray }
internal object DeviceKey:Signer {
 private const val ALIAS="doobr-device-v1"
 private fun ks()=KeyStore.getInstance("AndroidKeyStore").apply{load(null)}
 fun ensure() {
  if(ks().containsAlias(ALIAS))return
  val spec=KeyGenParameterSpec.Builder(ALIAS,KeyProperties.PURPOSE_SIGN or KeyProperties.PURPOSE_VERIFY)
   .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1")).setDigests(KeyProperties.DIGEST_SHA256)
   .setUserAuthenticationRequired(true)
  if(Build.VERSION.SDK_INT>=30)spec.setUserAuthenticationParameters(60,KeyProperties.AUTH_DEVICE_CREDENTIAL or KeyProperties.AUTH_BIOMETRIC_STRONG)
  else @Suppress("DEPRECATION") spec.setUserAuthenticationValidityDurationSeconds(60)
  KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC,"AndroidKeyStore").apply{initialize(spec.build())}.generateKeyPair()
 }
 override fun publicKey():ByteArray { ensure();return ks().getCertificate(ALIAS).publicKey.encoded }
 override fun sign(bytes:ByteArray):ByteArray {
  ensure();return Signature.getInstance("SHA256withECDSA").apply{initSign(ks().getKey(ALIAS,null) as java.security.PrivateKey);update(bytes)}.sign()
 }
 fun rotate(){ks().deleteEntry(ALIAS);ensure()}
}
internal class Vault(context:Context,private val name:String="doobr-session-v1") {
 private val prefs=context.getSharedPreferences(name,Context.MODE_PRIVATE)
 private val alias="$name-aes"
 private fun key():SecretKey {
  val ks=KeyStore.getInstance("AndroidKeyStore").apply{load(null)}
  (ks.getKey(alias,null) as? SecretKey)?.let{return it}
  return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES,"AndroidKeyStore").apply{
   init(KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
    .setKeySize(256).setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
  }.generateKey()
 }
 @Synchronized fun save(c:Credentials) {
  val cipher=Cipher.getInstance("AES/GCM/NoPadding")
  cipher.init(Cipher.ENCRYPT_MODE,key());cipher.updateAAD(name.toByteArray())
  val encrypted=cipher.doFinal(c.json().toString().toByteArray())
  check(prefs.edit().putString("sealed",b64(cipher.iv+encrypted)).commit())
 }
 @Synchronized fun load():Credentials? {
  val value=prefs.getString("sealed",null)?:return null
  return try {
   val raw=Base64.decode(value,Base64.NO_WRAP);require(raw.size in 29..17000)
   val cipher=Cipher.getInstance("AES/GCM/NoPadding")
   cipher.init(Cipher.DECRYPT_MODE,key(),GCMParameterSpec(128,raw.copyOfRange(0,12)));cipher.updateAAD(name.toByteArray())
   val j=JSONObject(String(cipher.doFinal(raw.copyOfRange(12,raw.size)),Charsets.UTF_8))
   require(exact(j,"token","csrf"));Credentials(j.getString("token"),j.getString("csrf"))
  } catch(_:Exception){clear();null}
 }
 @Synchronized fun clear(){check(prefs.edit().clear().commit());KeyStore.getInstance("AndroidKeyStore").apply{load(null);deleteEntry(alias)}}
}
internal class NativeDenied:Exception()
internal class NativeUnavailable:Exception()
internal interface Transport { fun request(c:Credentials,body:JSONObject):JSONObject }
internal class NativeTransport(private val origin:String,private val signer:Signer):Transport {
 override fun request(c:Credentials,body:JSONObject):JSONObject {
  try {
   val uri=URI(origin);require(uri.scheme=="https" && uri.host!=null && uri.userInfo==null && uri.rawQuery==null && uri.fragment==null && uri.path in listOf("","/"))
   val raw=body.toString().toByteArray(Charsets.UTF_8);require(raw.size<=8192)
   val stamp=Instant.now().epochSecond.toString();val nonce=randomId()
   val proof=listOf("doobr-native/v1","POST",NATIVE_PATH,sha(c.token.toByteArray()),sha(c.csrf.toByteArray()),sha(raw),stamp,nonce).joinToString("\n")
   val signature=signer.sign(proof.toByteArray(Charsets.US_ASCII))
   val conn=URL(origin.trimEnd('/')+NATIVE_PATH).openConnection() as HttpsURLConnection
   try {
    conn.instanceFollowRedirects=false;conn.useCaches=false;conn.connectTimeout=10000;conn.readTimeout=10000
    conn.requestMethod="POST";conn.doOutput=true;conn.setFixedLengthStreamingMode(raw.size)
    for((k,v) in mapOf("Content-Type" to "application/json","Accept" to "application/json","Cache-Control" to "no-store","Authorization" to "Bearer "+c.token,
     "Origin" to origin.trimEnd('/'),"X-CSRF-Token" to c.csrf,"X-DOOBR-Time" to stamp,"X-DOOBR-Nonce" to nonce,"X-DOOBR-Key" to b64(signer.publicKey()),"X-DOOBR-Signature" to b64(signature)))conn.setRequestProperty(k,v)
    conn.outputStream.use{it.write(raw)}
    val status=conn.responseCode
    if(status in 400..499)throw NativeDenied()
    if(status!=200)throw NativeUnavailable()
    require(conn.contentType?.substringBefore(';')=="application/json")
    val bytes=conn.inputStream.use{input->val out=java.io.ByteArrayOutputStream();val buf=ByteArray(4096);while(true){val n=input.read(buf);if(n<0)break;out.write(buf,0,n);require(out.size()<=16384)};out.toByteArray()}
    return JSONObject(String(bytes,Charsets.UTF_8))
   } finally {conn.disconnect()}
  } catch(e:NativeDenied){throw e} catch(e:Exception){throw NativeUnavailable()}
 }
}
internal data class Pending(val id:String,val kind:String,val ref:String,val created:Instant) {
 fun json()=JSONObject().put("command_id",id).put("kind",kind).put("opaque_ref",ref).put("created_at",created.toString())
}
internal class MobileSession(private val vault:Vault,private val transport:Transport,private val clock:()->Instant={Instant.now()}) {
 private var credentials:Credentials?=null
 private val queue=mutableListOf<Pending>()
 private var epoch=0L
 private var until=Instant.EPOCH
 private var foreground=false
 private var verified=false
 var status="Disconnected"; private set
 @Synchronized fun active()=foreground && verified && clock()<until
 @Synchronized fun pendingCount()=queue.size
 @Synchronized fun foreground(value:Boolean) {foreground=value;epoch++;verified=false;until=Instant.EPOCH;status=if(value)"Revalidation required" else "Suspended"}
 @Synchronized fun install(c:Credentials) { revoke();credentials=c;vault.save(c);status="Revalidation required" }
 @Synchronized fun restore(){credentials=vault.load();verified=false;if(credentials==null){queue.clear();status="Disconnected"}}
 @Synchronized fun expire(){if(verified&&clock()>=until)revoke()}
 @Synchronized fun revoke(){epoch++;credentials=null;queue.clear();verified=false;until=Instant.EPOCH;vault.clear();status="Disconnected"}
 @Synchronized fun permissionLost(){queue.clear();epoch++;verified=false;until=Instant.EPOCH;status="Permission changed; revalidate"}
 @Synchronized fun enqueue(kind:String,ref:String):String {
  require(active() && kind in setOf("REFRESH_STATUS","ACK_OPAQUE_NOTIFICATION") && opaque(ref))
  val now=clock();queue.removeAll{it.created>now||it.created.plusSeconds(300)<now}
  require(queue.size<32);val id=randomId();queue.add(Pending(id,kind,ref,now));return id
 }
 fun reconnect():Boolean {
  val snapshot=synchronized(this){
   if(!foreground)return false
   val c=credentials?:return false
   verified=false;val now=clock();queue.removeAll{it.created>now||it.created.plusSeconds(300)<now}
   Triple(epoch,c,queue.toList())
  }
  try {
   val result=transport.request(snapshot.second,JSONObject().put("operation","REPLAY").put("commands",JSONArray(snapshot.third.map{it.json()})))
   require(exact(result,"status","processed","expires_at","regulated_operations_enabled") && result.getString("status")=="OK" && result.get("regulated_operations_enabled")==false)
   val expiry=Instant.parse(result.getString("expires_at"));require(expiry>clock() && expiry<=clock().plusSeconds(3600))
   val processed=result.getJSONArray("processed");val ids=mutableSetOf<String>()
   for(i in 0 until processed.length()){
    val item=processed.getJSONObject(i);val id=item.getString("command_id")
    require(exact(item,"command_id","status") && item.getString("status") in setOf("ACCEPTED","DUPLICATE") && snapshot.third.any{it.id==id} && ids.add(id))
   }
   synchronized(this){
    if(epoch!=snapshot.first||!foreground)return false
    // Server filters expired entries; discard the submitted snapshot, never replay automatically.
    queue.removeAll{p->snapshot.third.any{it.id==p.id}}
    until=expiry;verified=true;status="Authenticated; regulated operations disabled";return true
   }
  } catch(_:NativeDenied){synchronized(this){if(epoch==snapshot.first)revoke()};return false}
    catch(_:Exception){synchronized(this){if(epoch==snapshot.first){queue.clear();verified=false;until=Instant.EPOCH;status="Unavailable; revalidation required"}};return false}
 }
 fun notification(register:Boolean,providerToken:String):Boolean {
  val snapshot=synchronized(this){if(!active())return false;Pair(epoch,credentials?:return false)}
  try{
   val expected=if(register)"REGISTERED" else "UNREGISTERED"
   val result=transport.request(snapshot.second,JSONObject().put("operation",if(register)"REGISTER_NOTIFICATION" else "UNREGISTER_NOTIFICATION").put("platform","android").put("provider_token",providerToken).put("request_id",randomId()))
   require(exact(result,"status","regulated_operations_enabled")&&result.getString("status")==expected&&result.get("regulated_operations_enabled")==false)
   return synchronized(this){epoch==snapshot.first&&active()}
  }catch(_:NativeDenied){synchronized(this){if(epoch==snapshot.first)revoke()};return false}
   catch(_:Exception){synchronized(this){if(epoch==snapshot.first)permissionLost()};return false}
 }
 @Synchronized fun hint(data:Map<String,String>):Boolean{
  if(data.keys!=setOf("event","opaque_ref")||!opaque(data["opaque_ref"]?:""))return false
  if(data["event"]=="SESSION_REVOKED"){revoke();return true}
  if(data["event"] !in setOf("ASSIGNMENT_UPDATED","REVIEW_REQUIRED")||!active())return false
  return runCatching{enqueue("ACK_OPAQUE_NOTIFICATION",data.getValue("opaque_ref"));true}.getOrDefault(false)
 }
}
