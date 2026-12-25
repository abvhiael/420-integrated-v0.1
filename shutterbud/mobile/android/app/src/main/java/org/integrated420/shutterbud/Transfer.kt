package org.integrated420.shutterbud
import android.content.Context
import androidx.work.*
import org.json.JSONObject
import java.io.File
import java.security.MessageDigest
import java.util.UUID
import java.util.concurrent.TimeUnit

internal const val VISUAL="/api/v1/visual/"
internal fun sha(raw:ByteArray)=MessageDigest.getInstance("SHA-256").digest(raw).joinToString(""){"%02x".format(it)}
internal data class Transfer(val subject:String,val visual:String,val upload:String,val mime:String,val alt:String,val captions:String,val total:Int,val digest:String){
 fun json()=JSONObject().put("subject",subject).put("visual",visual).put("upload",upload).put("mime",mime).put("alt",alt).put("captions",captions).put("total",total).put("digest",digest)
 fun valid()=listOf(subject,visual,upload).all{uuid.matches(it)}&&alt.isNotBlank()&&alt.length<=300&&captions.length<=6000&&digest.matches(Regex("[0-9a-f]{64}"))&&when(mime){"video/webm"->total in 1..12582912&&captions.isNotBlank();"image/png","image/jpeg"->total in 1..2097152&&captions.isEmpty();else->false}
 companion object{
  fun create(subject:String,mime:String,alt:String,captions:String,raw:ByteArray)=Transfer(subject,UUID.randomUUID().toString(),UUID.randomUUID().toString(),mime,alt,captions,raw.size,sha(raw)).also{require(it.valid())}
  fun decode(raw:String)=JSONObject(raw).let{Transfer(it.getString("subject"),it.getString("visual"),it.getString("upload"),it.getString("mime"),it.getString("alt"),it.getString("captions"),it.getInt("total"),it.getString("digest")).also{v->require(v.valid())}}
 }
}
internal object TransferStore{
 fun file(c:Context)=File(c.noBackupFilesDir,"sb-transfer.enc")
 fun enqueue(c:Context,t:Transfer,raw:ByteArray){val v=Vault(c);check(v.get("transfer")==null);v.writeMedia(file(c),raw);v.put("transfer",t.json().toString());resume(c)}
 fun resume(c:Context){val w=OneTimeWorkRequestBuilder<TransferWorker>().setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()).setBackoffCriteria(BackoffPolicy.EXPONENTIAL,30,TimeUnit.SECONDS).build();WorkManager.getInstance(c).enqueueUniqueWork("sb-transfer",ExistingWorkPolicy.KEEP,w)}
 fun clear(c:Context){WorkManager.getInstance(c).cancelUniqueWork("sb-transfer");Vault(c).remove("transfer");file(c).delete()}
}
class TransferWorker(c:Context,p:WorkerParameters):Worker(c,p){
 override fun doWork():Result{
  val v=Vault(applicationContext);val serialized=v.get("transfer")?:return Result.success()
  return try{
   val t=Transfer.decode(serialized);val cookie=v.get("session")?:return Result.failure()
   fun current(){check(!isStopped&&v.get("transfer")==serialized&&v.get("session")==cookie);check(NativeHTTP.subject(cookie)==t.subject)}
   current();val raw=v.readMedia(TransferStore.file(applicationContext));require(raw.size==t.total&&sha(raw)==t.digest)
   fun post(j:JSONObject)=NativeHTTP.post(VISUAL+"commands",cookie,j).requireOK()
   var u=NativeHTTP.request(VISUAL+"uploads/"+t.upload,cookie=cookie)
   if(u.status==404){
    post(JSONObject().put("action","create").put("id",t.visual).put("kind",if(t.mime=="video/webm")"reel" else "exposure").put("audience","private"))
    post(JSONObject().put("action","upload").put("id",t.upload).put("visual",t.visual).put("slot",1).put("mime",t.mime).put("total",t.total).put("sha256",t.digest).put("alt",t.alt).put("captions",t.captions))
    u=NativeHTTP.request(VISUAL+"uploads/"+t.upload,cookie=cookie)
   }
   while(true){
    current();val j=u.requireOK().json();require(j.getString("visual")==t.visual&&j.getString("sha256")==t.digest&&j.getInt("slot")==1&&j.getInt("total")==t.total&&j.getString("mime")==t.mime&&j.getString("alt")==t.alt&&j.getString("captions")==t.captions)
    val offset=j.getInt("received");require(offset in 0..raw.size)
    if(j.getString("state")=="complete"){require(offset==raw.size);break}
    require(j.getString("state")=="pending")
    if(offset==raw.size){NativeHTTP.request(VISUAL+"uploads/"+t.upload+"/finish","POST",cookie).requireOK();u=NativeHTTP.request(VISUAL+"uploads/"+t.upload,cookie=cookie);continue}
    u=NativeHTTP.request(VISUAL+"uploads/"+t.upload,"PUT",cookie,raw.copyOfRange(offset,minOf(raw.size,offset+524288)),"application/octet-stream",offset)
    require(u.requireOK().json().getInt("received")>offset)
   }
   current();v.remove("transfer");TransferStore.file(applicationContext).delete();Result.success()
  }catch(e:Exception){if(runAttemptCount>=6||isStopped)Result.failure() else Result.retry()}
 }
}
