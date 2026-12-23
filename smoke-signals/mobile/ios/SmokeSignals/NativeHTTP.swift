import Foundation
final class NoRedirect:NSObject,URLSessionTaskDelegate {
 func urlSession(_ session:URLSession,task:URLSessionTask,willPerformHTTPRedirection response:HTTPURLResponse,newRequest request:URLRequest,completionHandler:@escaping(URLRequest?)->Void){completionHandler(nil)}
}
struct NativeResponse {let status:Int;let json:[String:Any];let cookies:[HTTPCookie]}
enum NativeHTTP {
 static func request(_ path:String,method:String="GET",cookie:String?=nil,body:[String:Any]?=nil)async throws->NativeResponse{
  guard path.hasPrefix("/"),!path.hasPrefix("//"),let url=URL(string:ssOrigin+path),canonical(url),cookie==nil||validToken(cookie!) else{throw NativeFailure.invalid}
  var req=URLRequest(url:url,cachePolicy:.reloadIgnoringLocalCacheData,timeoutInterval:8);req.httpMethod=method;req.httpShouldHandleCookies=false
  req.setValue("application/json",forHTTPHeaderField:"Accept");req.setValue("no-store",forHTTPHeaderField:"Cache-Control")
  if let cookie{req.setValue(ssCookie+"="+cookie,forHTTPHeaderField:"Cookie")}
  if method != "GET" && path != "/420id-api/native/redeem"{req.setValue(ssOrigin,forHTTPHeaderField:"Origin")}
  if let body{let raw=try JSONSerialization.data(withJSONObject:body);guard raw.count<=8192 else{throw NativeFailure.invalid};req.httpBody=raw;req.setValue("application/json",forHTTPHeaderField:"Content-Type")}
  let config=URLSessionConfiguration.ephemeral;config.httpCookieStorage=nil;config.urlCache=nil;config.urlCredentialStorage=nil;config.httpShouldSetCookies=false
  let session=URLSession(configuration:config,delegate:NoRedirect(),delegateQueue:nil);defer{session.finishTasksAndInvalidate()}
  let (data,response)=try await session.data(for:req)
  guard let http=response as? HTTPURLResponse else{throw NativeFailure.unavailable}
  if http.statusCode != 200{return NativeResponse(status:http.statusCode,json:[:],cookies:[])}
  guard data.count<=65536,http.mimeType=="application/json",let v=try JSONSerialization.jsonObject(with:data) as? [String:Any] else{throw NativeFailure.invalid}
  let headers=http.allHeaderFields.reduce(into:[String:String]()){if let k=$1.key as? String,let value=$1.value as? String{$0[k]=value}}
  return NativeResponse(status:http.statusCode,json:v,cookies:HTTPCookie.cookies(withResponseHeaderFields:headers,for:url))
 }
 static func redeem(_ code:String,_ verifier:String)async throws->String{
  let r=try await request("/420id-api/native/redeem",method:"POST",body:["code":code,"verifier":verifier])
  let cs=r.cookies.filter{$0.name==ssCookie}
  guard r.status==200,r.json["authenticated"] as? Bool==true,cs.count==1,let c=cs.first,c.isSecure,c.isHTTPOnly,c.domain==ssHost,c.path=="/",validToken(c.value) else{throw NativeFailure.denied}
  return c.value
 }
 static func subject(_ cookie:String)async throws->String?{
  let r=try await request("/420id-api/auth/session",cookie:cookie);guard r.status==200 else{throw NativeFailure.unavailable}
  if r.json["authenticated"] as? Bool==false{return nil}
  guard r.json["authenticated"] as? Bool==true,r.json["app"] as? String=="smoke-signals",r.json["financialAuthority"] as? Bool==false,let p=r.json["permissions"] as? [Any],p.isEmpty,let s=r.json["subject"] as? String,validID(s) else{throw NativeFailure.denied};return s
 }
 static func publiclyShareable(_ id:String)async throws->Bool{guard validID(id) else{return false};let r=try await request("/api/v1/signals/"+id);return r.status==200&&r.json["id"] as? String==id&&r.json["state"] as? String=="published"&&r.json["audience"] as? String=="public"}
}
