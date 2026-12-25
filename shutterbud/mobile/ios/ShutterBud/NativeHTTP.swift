import Foundation

final class NoRedirect:NSObject,URLSessionTaskDelegate {
 func urlSession(_ session:URLSession,task:URLSessionTask,willPerformHTTPRedirection response:HTTPURLResponse,newRequest request:URLRequest,completionHandler:@escaping(URLRequest?)->Void){completionHandler(nil)}
}
struct NativeResponse {
 let status:Int;let data:Data;let cookies:[HTTPCookie];let mime:String?
 func object()throws->[String:Any]{guard status==200,mime=="application/json",data.count<=1048576,let value=try JSONSerialization.jsonObject(with:data) as? [String:Any] else{throw NativeFailure.denied};return value}
 func array()throws->[[String:Any]]{guard status==200,mime=="application/json",data.count<=1048576,let value=try JSONSerialization.jsonObject(with:data) as? [[String:Any]] else{throw NativeFailure.denied};return value}
}
enum NativeHTTP{
 static func request(_ path:String,method:String="GET",cookie:String?=nil,data:Data?=nil,type:String="application/json",offset:Int?=nil,media:Bool=false)async throws->NativeResponse{
  guard path.hasPrefix("/"),!path.hasPrefix("//"),let url=URL(string:sbOrigin+path),canonical(url),cookie==nil||validToken(cookie!) else{throw NativeFailure.invalid}
  var r=URLRequest(url:url,cachePolicy:.reloadIgnoringLocalCacheData,timeoutInterval:95);r.httpMethod=method;r.httpShouldHandleCookies=false
  r.setValue(media ? "video/webm":"application/json",forHTTPHeaderField:"Accept");r.setValue("no-store",forHTTPHeaderField:"Cache-Control")
  if let cookie{r.setValue(sbCookie+"="+cookie,forHTTPHeaderField:"Cookie")}
  if method != "GET" && path != "/420id-api/native/redeem"{r.setValue(sbOrigin,forHTTPHeaderField:"Origin")}
  if let offset{r.setValue(String(offset),forHTTPHeaderField:"Upload-Offset")}
  if let data{guard data.count<=524288 else{throw NativeFailure.invalid};r.httpBody=data;r.setValue(type,forHTTPHeaderField:"Content-Type")}
  let config=URLSessionConfiguration.ephemeral;config.httpCookieStorage=nil;config.urlCache=nil;config.urlCredentialStorage=nil;config.httpShouldSetCookies=false
  let session=URLSession(configuration:config,delegate:NoRedirect(),delegateQueue:nil);defer{session.finishTasksAndInvalidate()}
  let (stream,response)=try await session.bytes(for:r)
  guard let h=response as? HTTPURLResponse else{throw NativeFailure.unavailable}
  if h.statusCode != 200{return NativeResponse(status:h.statusCode,data:Data(),cookies:[],mime:h.mimeType)}
  var raw=Data();let max=media ? 12582912:1048576
  for try await b in stream{guard raw.count<max else{throw NativeFailure.invalid};raw.append(b)}
  let headers=h.allHeaderFields.reduce(into:[String:String]()){if let key=$1.key as? String,let value=$1.value as? String{$0[key]=value}}
  return NativeResponse(status:h.statusCode,data:raw,cookies:HTTPCookie.cookies(withResponseHeaderFields:headers,for:url),mime:h.mimeType)
 }
 static func post(_ path:String,cookie:String?,body:[String:Any])async throws->NativeResponse{try await request(path,method:"POST",cookie:cookie,data:JSONSerialization.data(withJSONObject:body))}
 static func redeem(_ code:String,_ verifier:String)async throws->String{
  let r=try await post("/420id-api/native/redeem",cookie:nil,body:["code":code,"verifier":verifier]);let body=try r.object();let cs=r.cookies.filter{$0.name==sbCookie}
  guard body["authenticated"] as? Bool==true,cs.count==1,let c=cs.first,c.isSecure,c.isHTTPOnly,c.domain==sbHost,c.path=="/",validToken(c.value) else{throw NativeFailure.denied};return c.value
 }
 static func subject(_ cookie:String)async throws->String?{
  let r=try await request("/420id-api/auth/session",cookie:cookie);let v=try r.object()
  if v["authenticated"] as? Bool==false{return nil}
  guard v["authenticated"] as? Bool==true,v["app"] as? String=="shutterbud",v["financialAuthority"] as? Bool==false,let p=v["permissions"] as? [Any],p.isEmpty,let s=v["subject"] as? String,validID(s) else{throw NativeFailure.denied};return s
 }
}
