package org.integrated420.smokesignals
import org.json.JSONObject
import java.net.URL
import javax.net.ssl.HttpsURLConnection
internal data class Response(val status:Int,val body:JSONObject?,val cookies:List<String>)
internal object NativeHTTP{
 fun request(path:String,method:String="GET",cookie:String?=null,body:JSONObject?=null):Response{
  require(path.startsWith("/")&&!path.startsWith("//")&&canonical(ORIGIN+path));require(cookie==null||token.matches(cookie))
  val c=URL(ORIGIN+path).openConnection() as HttpsURLConnection
  try{
   c.instanceFollowRedirects=false;c.useCaches=false;c.connectTimeout=8000;c.readTimeout=8000;c.requestMethod=method
   c.setRequestProperty("Accept","application/json");c.setRequestProperty("Cache-Control","no-store")
   if(cookie!=null)c.setRequestProperty("Cookie","$COOKIE=$cookie")
   if(method!="GET"&&path!="/420id-api/native/redeem")c.setRequestProperty("Origin",ORIGIN)
   if(body!=null){val raw=body.toString().toByteArray(Charsets.UTF_8);require(raw.size<=8192);c.doOutput=true;c.setRequestProperty("Content-Type","application/json");c.setFixedLengthStreamingMode(raw.size);c.outputStream.use{it.write(raw)}}
   val status=c.responseCode
   if(status!=200)return Response(status,null,emptyList())
   require(c.contentType?.substringBefore(';')=="application/json")
   val bytes=c.inputStream.use{input->val out=java.io.ByteArrayOutputStream();val buf=ByteArray(4096);while(true){val n=input.read(buf);if(n<0)break;out.write(buf,0,n);require(out.size()<=65536)};out.toByteArray()}
   return Response(status,JSONObject(String(bytes,Charsets.UTF_8)),c.headerFields.entries.filter{it.key?.equals("Set-Cookie",true)==true}.flatMap{it.value})
  }finally{c.disconnect()}
 }
 fun redeem(code:String,verifier:String):String{
  val r=request("/420id-api/native/redeem","POST",body=JSONObject().put("code",code).put("verifier",verifier));require(r.status==200&&r.body?.optBoolean("authenticated")==true)
  val matches=r.cookies.filter{it.startsWith("$COOKIE=")}
  require(matches.size==1);val parts=matches.single().split(";").map{it.trim()};require(parts.any{it.equals("Secure",true)}&&parts.any{it.equals("HttpOnly",true)}&&parts.any{it.equals("Path=/",true)}&&parts.none{it.startsWith("Domain=",true)})
  return parts[0].substringAfter("=").also{require(token.matches(it))}
 }
 fun subject(cookie:String):String?{
  val r=request("/420id-api/auth/session",cookie=cookie);require(r.status==200);val v=r.body?:error("session unavailable")
  if(!v.optBoolean("authenticated"))return null
  require(v.optString("app")=="smoke-signals"&&v.opt("financialAuthority")==false&&v.optJSONArray("permissions")?.length()==0)
  return v.getString("subject").also{require(uuid.matches(it))}
 }
 fun publiclyShareable(id:String):Boolean{require(uuid.matches(id));val r=request("/api/v1/signals/$id");val b=r.body?:return false;return r.status==200&&b.optString("id")==id&&b.optString("state")=="published"&&b.optString("audience")=="public"}
}
