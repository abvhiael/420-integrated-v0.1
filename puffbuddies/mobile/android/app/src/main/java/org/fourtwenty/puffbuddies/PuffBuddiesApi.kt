package org.fourtwenty.puffbuddies

import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.net.URI
import java.net.URL
import java.util.UUID
import javax.net.ssl.HttpsURLConnection

internal class PbApiException(val status: Int): Exception("Request unavailable ("+status+")")

internal class PuffBuddiesApi(private val base:String) {
    init { PuffBuddiesAuthorityPolicy.validateApi(base) }
    fun request(path:String, method:String="GET", body:JSONObject?=null, token:String?=null):JSONObject {
        return exchange(path,method,body?.toString()?.toByteArray(Charsets.UTF_8),if(body!=null)"application/json" else null,token)
    }
    fun photo(bytes:ByteArray,mime:String,token:String):JSONObject {
        require(bytes.size in 1..10*1024*1024 && mime in setOf("image/jpeg","image/png","image/webp"))
        val boundary="pb"+UUID.randomUUID().toString().replace("-","")
        val out=ByteArrayOutputStream()
        out.write(("--"+boundary+"\r\nContent-Disposition: form-data; name=\"media\"; filename=\"profile\"\r\nContent-Type: "+mime+"\r\n\r\n").toByteArray())
        out.write(bytes);out.write(("\r\n--"+boundary+"--\r\n").toByteArray())
        return exchange("/profile/media","POST",out.toByteArray(),"multipart/form-data; boundary="+boundary,token)
    }
    private fun exchange(path:String,method:String,body:ByteArray?,contentType:String?,token:String?):JSONObject {
        require(path.matches(Regex("^/[a-z-]+(?:/[a-z-]+)*$")) && method in setOf("GET","POST","PUT","DELETE"))
        require(token==null || token.matches(Regex("^[0-9a-f]{64}$")))
        val c=URL(base+path).openConnection() as HttpsURLConnection
        try {
            c.instanceFollowRedirects=false;c.useCaches=false;c.connectTimeout=8000;c.readTimeout=30000;c.requestMethod=method
            c.setRequestProperty("Accept","application/json");c.setRequestProperty("Cache-Control","no-store")
            c.setRequestProperty("X-PuffBuddies-Client","android-v1")
            if(token!=null)c.setRequestProperty("Authorization","Bearer "+token)
            if(method!="GET")c.setRequestProperty("Idempotency-Key",UUID.randomUUID().toString())
            if(body!=null){c.doOutput=true;c.setRequestProperty("Content-Type",contentType);c.setFixedLengthStreamingMode(body.size);c.outputStream.use{it.write(body)}}
            val status=c.responseCode
            if(status !in 200..299)throw PbApiException(status)
            if(status==204)return JSONObject()
            require(c.contentType?.substringBefore(";")?.trim()=="application/json")
            val limit=if(path=="/profile/media/read") 7*1024*1024 else 1024*1024
            val out=ByteArrayOutputStream()
            c.inputStream.use{input->val buffer=ByteArray(8192);while(true){val n=input.read(buffer);if(n<0)break;require(out.size()+n<=limit);out.write(buffer,0,n)}}
            return JSONObject(out.toString("UTF-8"))
        }finally{c.disconnect()}
    }
}

internal data class WalletChallenge(val id:String,val message:String,val expires:Long) {
    companion object {
        fun parse(value:JSONObject,address:String,kind:String,chain:Long,now:Long=System.currentTimeMillis()/1000):WalletChallenge {
            require(address.matches(Regex("^0x[0-9a-f]{40}$")) && address!="0x"+"0".repeat(40))
            require(kind in setOf("eoa","contract") && chain>0)
            val id=value.getString("challengeId");val expires=value.getLong("expiresAt")
            require(id.matches(Regex("^[0-9a-f]{64}$")) && expires>now && expires<=now+121)
            val expected="420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\nApplication: puffbuddies\nChain ID: "+chain+"\nWallet: "+address+"\nWallet Kind: "+kind+"\nNonce: "+id+"\nExpires (Unix): "+expires+"\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority."
            require(value.getString("message")==expected)
            return WalletChallenge(id,expected,expires)
        }
    }
}
