package org.integrated420.shutterbud
import org.json.JSONObject
import org.json.JSONArray
import java.net.URL
import javax.net.ssl.HttpsURLConnection

internal data class Response(val status:Int,val raw:String,val cookies:List<String>){
 fun json()=JSONObject(raw)
 fun array()=JSONArray(raw)
 fun requireOK():Response{check(status==200){"HTTP $status"};return this}
}
internal object NativeHTTP{
 fun request(path:String,method:String="GET",cookie:String?=null,body:ByteArray?=null,type:String="application/json",offset:Int?=null):Response{
  require(path.startsWith("/")&&!path.startsWith("//")&&canonical(ORIGIN+path));require(cookie==null||token.matches(cookie))
  val c=URL(ORIGIN+path).openConnection() as HttpsURLConnection
  try{
   c.instanceFollowRedirects=false;c.useCaches=false;c.connectTimeout=10000;c.readTimeout=95000;c.requestMethod=method
   c.setRequestProperty("Accept","application/json");c.setRequestProperty("Cache-Control","no-store")
   if(cookie!=null)c.setRequestProperty("Cookie","$COOKIE=$cookie")
   if(method!="GET"&&path!="/420id-api/native/redeem")c.setRequestProperty("Origin",ORIGIN)
   if(offset!=null)c.setRequestProperty("Upload-Offset",offset.toString())
   if(body!=null){require(body.size<=524288);c.doOutput=true;c.setRequestProperty("Content-Type",type);c.setFixedLengthStreamingMode(body.size);c.outputStream.use{it.write(body)}}
   val status=c.responseCode
   if(status!=200)return Response(status,"",emptyList())
   require(c.contentType?.substringBefore(';')=="application/json")
   val bytes=c.inputStream.use{input->val out=java.io.ByteArrayOutputStream();val buf=ByteArray(4096);while(true){val n=input.read(buf);if(n<0)break;out.write(buf,0,n);require(out.size()<=1048576)};out.toByteArray()}
   return Response(status,String(bytes,Charsets.UTF_8),c.headerFields.entries.filter{it.key?.equals("Set-Cookie",true)==true}.flatMap{it.value})
  }finally{c.disconnect()}
 }
 fun post(path:String,cookie:String?,json:JSONObject)=request(path,"POST",cookie,json.toString().toByteArray())
 fun redeem(code:String,verifier:String):String{
  val r=post("/420id-api/native/redeem",null,JSONObject().put("code",code).put("verifier",verifier)).requireOK();require(r.json().optBoolean("authenticated"))
  val matches=r.cookies.filter{it.startsWith("$COOKIE=")};require(matches.size==1)
  val parts=matches.single().split(";").map{it.trim()};require(parts.any{it.equals("Secure",true)}&&parts.any{it.equals("HttpOnly",true)}&&parts.any{it.equals("Path=/",true)}&&parts.none{it.startsWith("Domain=",true)})
  return parts[0].substringAfter("=").also{require(token.matches(it))}
 }
 fun subject(cookie:String):String?{
  val v=request("/420id-api/auth/session",cookie=cookie).requireOK().json()
  if(!v.optBoolean("authenticated"))return null
  require(v.optString("app")=="shutterbud"&&v.opt("financialAuthority")==false&&v.optJSONArray("permissions")?.length()==0)
  return v.getString("subject").also{require(uuid.matches(it))}
 }
 fun publicVisual(id:String,cookie:String):Boolean{
  require(uuid.matches(id));val r=request("/api/v1/visual/items/$id",cookie=cookie)
  return r.status==200&&r.json().let{it.optString("id")==id&&it.optString("state")=="published"&&it.optString("audience")=="public"}
 }
}
