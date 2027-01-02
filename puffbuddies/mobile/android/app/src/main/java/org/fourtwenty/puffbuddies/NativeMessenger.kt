package org.fourtwenty.puffbuddies

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.math.BigInteger
import java.security.AlgorithmParameters
import java.security.KeyFactory
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.MessageDigest
import java.security.SecureRandom
import java.security.interfaces.ECPublicKey
import java.security.spec.ECGenParameterSpec
import java.security.spec.ECParameterSpec
import java.security.spec.ECPoint
import java.security.spec.ECPublicKeySpec
import java.util.UUID
import javax.crypto.Cipher
import javax.crypto.KeyAgreement
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec

internal data class MessengerScope(val actor:String,val peer:String,val id:String,val consent:Long?,val chain:Long){
    val device get()=id=="device"
    fun apiScope()=if(device)obj()else obj("profileId" to peer,"consentEpoch" to consent)
    fun pairScope()=NativeMessenger.canonical(JSONArray(listOf(id)+listOf(actor,peer).sorted()))
}
internal data class NativeProof(val context:JSONObject,val scope:MessengerScope,val operation:String,val payload:JSONObject,val expires:Long,val salt:String,val message:String){
    val actor get()=scope.actor
}
internal data class NativeMessage(val text:String,val messageId:String?=null,val incoming:Boolean=false)

/** Canonical Messenger client cryptography. ECDH keys never leave AndroidKeyStore.
 *  Proofs and transaction requests are explicitly approved by an external Wallet.
 */
internal class NativeMessenger(private val context:Context,private val store:PuffBuddiesSecureSessionStore){
    companion object {
        private val profile=Regex("^pb-[0-9a-f]{48}$")
        private val address=Regex("^0x[0-9a-f]{40}$")
        private val deviceId=Regex("^[A-Za-z0-9._:-]{1,128}$")
        private val targets=setOf("endpoints","conversations","envelopes","receipts")
        private val deviceOps=setOf("register","rotate","revoke","devices")
        private val pairOps=setOf("request","accept","close","keys","send","inbox","history","ack")
        private val selectors=mapOf("register" to Triple("endpoints","a5988566",4),"rotate" to Triple("endpoints","a5988566",4),"revoke" to Triple("endpoints","a5988566",4),"request" to Triple("conversations","a29b1b3d",3),"accept" to Triple("conversations","33146b7d",2),"close" to Triple("conversations","8a345eee",2),"send" to Triple("envelopes","fa6b357d",5),"ack" to Triple("receipts","2f2b120a",3))
        private fun quote(s:String)=buildString{
            append('"')
            for(c in s)when(c){
                '"'->append("\\\"")
                '\\'->append("\\\\")
                '\b'->append("\\b")
                '\u000c'->append("\\f")
                '\n'->append("\\n")
                '\r'->append("\\r")
                '\t'->append("\\t")
                else->if(c.code<32||c.code>126)append("\\u"+c.code.toString(16).padStart(4,'0'))else append(c)
            }
            append('"')
        }
        internal fun canonical(value:Any?):String=when(value){
            null,JSONObject.NULL->"null"
            is String->quote(value)
            is Boolean,is Int,is Long->value.toString()
            is JSONArray->(0 until value.length()).joinToString(",", "[", "]"){canonical(value.get(it))}
            is JSONObject->value.keys().asSequence().toList().sorted().joinToString(",", "{","}"){quote(it)+":"+canonical(value.get(it))}
            else->error("Noncanonical proof data")
        }
        internal fun validate(ctx:JSONObject,actor:String):MessengerScope{
            val s=ctx.getJSONObject("scope");val a=s.getString("actor");val peer=s.getString("peer");val id=s.getString("context_id")
            require(profile.matches(a)&&a==actor&&profile.matches(peer))
            val chain=ctx.getLong("chain_id");require(chain>0)
            require(ctx.getString("manifest_sha256").matches(Regex("^[0-9a-f]{64}$")))
            val pub=decode(ctx.getString("device_proof_key"),65);parsePoint(pub)
            val t=ctx.getJSONObject("targets");require(t.keys().asSequence().toSet()==targets&&targets.all{address.matches(t.getString(it))&&t.getString(it)!="0x"+"0".repeat(40)})
            val consent=if(ctx.isNull("consentEpoch"))null else ctx.getLong("consentEpoch")
            require(if(id=="device")a==peer&&consent==null else a!=peer&&id.matches(Regex("^[0-9a-f]{64}$"))&&consent!=null&&consent>0)
            return MessengerScope(a,peer,id,consent,chain)
        }
        private fun b64(v:ByteArray)=Base64.encodeToString(v,Base64.NO_WRAP)
        private fun decode(v:String,size:Int?=null):ByteArray{
            require(v.length<=100000 && v.matches(Regex("^[A-Za-z0-9+/]+={0,2}$")))
            val raw=Base64.decode(v,Base64.NO_WRAP)
            require(b64(raw)==v&&(size==null||raw.size==size))
            return raw
        }
        private fun parsePoint(raw:ByteArray):ECPublicKey{
            require(raw.size==65&&raw[0]==4.toByte())
            val params=AlgorithmParameters.getInstance("EC").apply{init(ECGenParameterSpec("secp256r1"))}.getParameterSpec(ECParameterSpec::class.java)
            val x=BigInteger(1,raw.copyOfRange(1,33));val y=BigInteger(1,raw.copyOfRange(33,65))
            val prime=(params.curve.field as java.security.spec.ECFieldFp).p
            require(x<prime&&y<prime&&y.multiply(y).mod(prime)==x.multiply(x).multiply(x).add(params.curve.a.multiply(x)).add(params.curve.b).mod(prime))
            return KeyFactory.getInstance("EC").generatePublic(ECPublicKeySpec(ECPoint(x,y),params)) as ECPublicKey
        }
        private fun bytes(v:BigInteger):ByteArray{
            val r=v.toByteArray();require(r.size<=33);return r.takeLast(32).toByteArray().let{ByteArray(32-it.size)+it}
        }
        private fun point(key:ECPublicKey)=byteArrayOf(4)+bytes(key.w.affineX)+bytes(key.w.affineY)
        private fun hmac(key:ByteArray,value:ByteArray):ByteArray=Mac.getInstance("HmacSHA256").run{init(SecretKeySpec(key,"HmacSHA256"));doFinal(value)}
        private fun hkdf(secret:ByteArray,salt:String,info:ByteArray)=hmac(hmac(salt.toByteArray(Charsets.UTF_8),secret),info+byteArrayOf(1))
        private fun hash(s:String)=MessageDigest.getInstance("SHA-256").digest(s.toByteArray(Charsets.UTF_8)).joinToString(""){(it.toInt() and 255).toString(16).padStart(2,'0')}
        private fun word(n:Int)=n.toString(16).padStart(64,'0')
    }
    private fun recordName(s:MessengerScope)="messenger-"+hash(canonical(JSONArray(listOf(s.actor,s.chain))))
    private fun alias(s:MessengerScope,id:String,revision:Long)="pb-messenger-"+hash(recordName(s)+":"+id+":"+revision)
    private fun ks()=KeyStore.getInstance("AndroidKeyStore").apply{load(null)}
    private fun load(s:MessengerScope):JSONObject?=store.loadDeviceRecord(recordName(s))?.let{JSONObject(it)}
    private fun save(s:MessengerScope,d:JSONObject?)=store.saveDeviceRecord(recordName(s),d?.toString())
    private fun ensureKey(s:MessengerScope,id:String,revision:Long):String{
        require(deviceId.matches(id)&&revision>0)
        val alias=alias(s,id,revision)
        if(!ks().containsAlias(alias)){
            val gen=KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC,"AndroidKeyStore")
            gen.initialize(KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_AGREE_KEY)
                .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1")).setUnlockedDeviceRequired(true).build())
            gen.generateKeyPair()
        }
        return b64(point(ks().getCertificate(alias).publicKey as ECPublicKey))
    }
    private fun secret(s:MessengerScope,id:String,revision:Long,peer:String):ByteArray{
        val key=ks().getKey(alias(s,id,revision),null)?:error("Device encryption key unavailable")
        return KeyAgreement.getInstance("ECDH","AndroidKeyStore").run{init(key);doPhase(parsePoint(decode(peer,65)),true);generateSecret()}
    }
    private fun device(s:MessengerScope):JSONObject=load(s)?.also{require(it.getBoolean("registered")&&!it.has("rotation"));require(ks().containsAlias(alias(s,it.getString("id"),it.getLong("revision"))))}?:error("Register the encryption device first")
    @Synchronized fun registerPayload(s:MessengerScope):JSONObject{
        require(s.device)
        val d=load(s)?:obj("id" to UUID.randomUUID().toString(),"revision" to 1L,"registered" to false).also{save(s,it)}
        require(!d.has("rotation"))
        val id=d.getString("id");val rev=d.getLong("revision")
        if(d.getBoolean("registered"))require(ks().containsAlias(alias(s,id,rev)))
        return obj("device" to id,"public_key" to ensureKey(s,id,rev),"revision" to rev)
    }
    @Synchronized fun rotatePayload(s:MessengerScope):JSONObject{
        require(s.device)
        val d=load(s)?:error("Register device first")
        require(d.getBoolean("registered")&&!d.has("pending"))
        val id=d.getString("id");val old=d.getLong("revision");require(ks().containsAlias(alias(s,id,old)))
        val revision=d.optLong("rotation",old+1)
        d.put("rotation",revision);save(s,d)
        return obj("device" to id,"public_key" to ensureKey(s,id,revision),"revision" to revision)
    }
    @Synchronized fun devicePayload(s:MessengerScope):JSONObject=obj("device" to device(s).getString("id"))
    @Synchronized fun pending(s:MessengerScope):JSONObject?{
        val p=device(s).optJSONObject("pending")?:return null
        require(p.getString("context")==s.id);return p.getJSONObject("envelope")
    }
    fun prepare(ctx:JSONObject,s:MessengerScope,operation:String,payload:JSONObject):NativeProof{
        require(if(s.device)operation in deviceOps else operation in pairOps)
        val expiry=System.currentTimeMillis()/1000+110
        val salt=UUID.randomUUID().toString().replace("-","")
        val ordered=JSONArray()
        for(k in payload.keys().asSequence().toList().sorted())ordered.put(JSONArray().put(k).put(payload.get(k)))
        val message=canonical(JSONArray().put("PuffBuddies Messenger v1").put(s.chain).put(ctx.getString("manifest_sha256")).put(s.id).put(s.actor).put(s.peer).put(operation).put(ordered).put(expiry).put(salt))
        return NativeProof(JSONObject(ctx.toString()),s,operation,JSONObject(payload.toString()),expiry,salt,message)
    }
    fun sameContext(a:JSONObject,b:JSONObject):Boolean=try{
        val actor=a.getJSONObject("scope").getString("actor")
        validate(a,actor)==validate(b,actor)&&a.getString("manifest_sha256")==b.getString("manifest_sha256")&&a.getString("device_proof_key")==b.getString("device_proof_key")&&canonical(a.getJSONObject("targets"))==canonical(b.getJSONObject("targets"))
    }catch(_:Exception){false}
    @Synchronized fun walletProof(p:NativeProof,signature:String):String{
        require(p.expires>System.currentTimeMillis()/1000&&signature.matches(Regex("^0x[0-9a-fA-F]{130}$")))
        val proofs=JSONArray()
        if(p.operation!="revoke"){
            val d=load(p.scope)?:error("Encryption device unavailable")
            val id=d.getString("id");require(p.payload.getString("device")==id)
            val revisions=if(p.operation=="rotate")listOf(d.getLong("revision"),d.getLong("rotation"))else listOf(d.getLong("revision"))
            for(rev in revisions){
                val key=hkdf(secret(p.scope,id,rev,p.context.getString("device_proof_key")),"420Messenger/BnB/device/v1","proof".toByteArray())
                proofs.put(b64(hmac(key,p.message.toByteArray(Charsets.UTF_8))))
            }
        }
        return b64(canonical(JSONArray().put(p.expires).put(p.salt).put(signature).put(proofs)).toByteArray(Charsets.UTF_8))
    }
    private fun aad(s:MessengerScope,e:JSONObject)=canonical(JSONArray().put("pb-messenger-v1").put(s.pairScope()).put(e.getString("device")).put(e.getString("recipient_device")).put(e.getString("message_id")).put(e.getLong("sender_revision")).put(e.getLong("recipient_revision"))).toByteArray(Charsets.UTF_8)
    @Synchronized fun encrypt(s:MessengerScope,recipient:JSONObject,text:String):JSONObject{
        require(!s.device)
        val plain=text.toByteArray(Charsets.UTF_8);require(text.isNotBlank()&&plain.size in 1..36848)
        val d=device(s);require(!d.has("pending"))
        val id=d.getString("id");val rev=d.getLong("revision");val to=recipient.getString("device");val toRev=recipient.getLong("revision")
        require(deviceId.matches(to)&&toRev>0)
        val e=obj("device" to id,"recipient_device" to to,"message_id" to UUID.randomUUID().toString(),"sender_revision" to rev,"recipient_revision" to toRev)
        val info=aad(s,e)
        val key=hkdf(secret(s,id,rev,recipient.getString("public_key")),"420Messenger/PuffBuddies/v1",info)
        val iv=ByteArray(12).also{SecureRandom().nextBytes(it)}
        val cipher=Cipher.getInstance("AES/GCM/NoPadding");cipher.init(Cipher.ENCRYPT_MODE,SecretKeySpec(key,"AES"),GCMParameterSpec(128,iv));cipher.updateAAD(info)
        e.put("iv",b64(iv)).put("ciphertext",b64(cipher.doFinal(plain)))
        d.put("pending",obj("context" to s.id,"envelope" to e));save(s,d)
        return e
    }
    private fun decrypt(s:MessengerScope,d:JSONObject,e:JSONObject,incoming:Boolean):String{
        val id=d.getString("id");require(e.getString(if(incoming)"recipient_device" else "device")==id)
        val revision=e.getLong(if(incoming)"recipient_revision" else "sender_revision")
        require(revision==d.getLong("revision")||d.array("previous").let{p->(0 until p.length()).any{p.getLong(it)==revision}})
        val info=aad(s,e);val peer=e.getString(if(incoming)"sender_public_key" else "recipient_public_key")
        val key=hkdf(secret(s,id,revision,peer),"420Messenger/PuffBuddies/v1",info)
        val c=Cipher.getInstance("AES/GCM/NoPadding");c.init(Cipher.DECRYPT_MODE,SecretKeySpec(key,"AES"),GCMParameterSpec(128,decode(e.getString("iv"),12)));c.updateAAD(info)
        val text=String(c.doFinal(decode(e.getString("ciphertext"))),Charsets.UTF_8)
        if(text.startsWith("puffbuddies:attachment:v1:")){
            val item=JSONObject(text.removePrefix("puffbuddies:attachment:v1:"))
            val name=item.getString("name");require(name.length in 1..255&&!name.any{it=='/'||it=='\\'||it.code<32})
            val raw=decode(item.getString("data"));require(raw.size in 1..24576)
            return "Encrypted attachment: "+name+" ("+raw.size+" bytes). Open in the supported web Messenger to save."
        }
        return text
    }
    @Synchronized fun accept(p:NativeProof,result:JSONObject):List<NativeMessage>{
        require(result.getString("status")=="accepted")
        val s=p.scope;val d=load(s)
        when(p.operation){
            "register"->{require(d!=null&&d.getString("id")==p.payload.getString("device"));d.put("registered",true);save(s,d)}
            "rotate"->{
                require(d!=null&&d.getLong("rotation")==p.payload.getLong("revision"))
                val old=d.getLong("revision");val history=d.array("previous").let{a->(0 until a.length()).map{a.getLong(it)}}+old
                d.put("revision",d.getLong("rotation"));d.remove("rotation")
                d.put("previous",JSONArray(history.takeLast(5)));save(s,d)
                for(rev in history.dropLast(5))ks().deleteEntry(alias(s,d.getString("id"),rev))
            }
            "revoke"->{if(d!=null&&d.getString("id")==p.payload.getString("device")){for(rev in d.array("previous").let{a->(0 until a.length()).map{a.getLong(it)}}+d.getLong("revision")+(if(d.has("rotation"))listOf(d.getLong("rotation"))else emptyList()))ks().deleteEntry(alias(s,d.getString("id"),rev));save(s,null)}}
            "send"->{require(d!=null);val pending=d.optJSONObject("pending");if(pending?.getJSONObject("envelope")?.getString("message_id")==p.payload.getString("message_id")){d.remove("pending");save(s,d)}}
            "devices"->return result.array("devices").objects().map{NativeMessage(it.getString("device")+" — "+if(it.optBoolean("revoked"))"Revoked" else "Active")}
            "inbox","history"->{
                require(d!=null);val incoming=p.operation=="inbox"
                return result.array("messages").objects().reversed().mapNotNull{m->
                    runCatching{NativeMessage((if(incoming)"Received: " else "Sent: ")+decrypt(s,d,m,incoming),m.getString("message_id"),incoming)}.getOrNull()
                }
            }
        }
        return emptyList()
    }
    @Synchronized fun discard(s:MessengerScope){val d=device(s);val pending=d.optJSONObject("pending");if(pending!=null&&(s.device||pending.getString("context")==s.id)){d.remove("pending");save(s,d)}}
    fun transaction(p:NativeProof,result:JSONObject):JSONObject{
        val (target,selector,count)=selectors[p.operation]?:error("Unexpected Wallet transaction")
        val tx=result.getJSONObject("transaction");val to=tx.getString("to");val executor=result.getString("executor");val data=tx.getString("data")
        require(to==p.context.getJSONObject("targets").getString(target)&&address.matches(to)&&address.matches(executor)&&executor!="0x"+"0".repeat(40))
        require(data.matches(Regex("^0x"+selector+"[0-9a-f]{"+(64*count)+"}$")))
        val raw=data.removePrefix("0x")
        val encoded="0xb61d27f6"+to.removePrefix("0x").padStart(64,'0')+word(0)+word(96)+word(raw.length/2)+raw.padEnd(((raw.length+63)/64)*64,'0')
        return obj("to" to executor,"value" to "0x0","data" to encoded,"chainId" to "0x"+p.scope.chain.toString(16))
    }
}
