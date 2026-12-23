import Foundation
import CryptoKit
import Security

let ssOrigin="https://smokesignals.420integrated.org"
let ssHost="smokesignals.420integrated.org"
let ssScheme="org.integrated420.smokesignals"
let ssCookie="__Host-app420_session"
enum NativeFailure:Error {case invalid,unavailable,denied}
func validToken(_ v:String)->Bool {v.range(of:"^[A-Za-z0-9_-]{43}$",options:.regularExpression) != nil && v.utf8.count==43}
func validID(_ v:String)->Bool {v.range(of:"^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$",options:.regularExpression) != nil && v.utf8.count==36}
func base64URLToken(_ d:Data)->String {d.base64EncodedString().replacingOccurrences(of:"+",with:"-").replacingOccurrences(of:"/",with:"_").replacingOccurrences(of:"=",with:"")}
func randomToken()throws->String {
 var data=Data(count:32);let status=data.withUnsafeMutableBytes{SecRandomCopyBytes(kSecRandomDefault,32,$0.baseAddress!)}
 guard status==errSecSuccess else{throw NativeFailure.unavailable};return base64URLToken(data)
}
func canonical(_ url:URL)->Bool {
 guard let c=URLComponents(url:url,resolvingAgainstBaseURL:false) else{return false}
 return c.scheme=="https" && c.host==ssHost && c.port==nil && c.user==nil && c.password==nil && c.percentEncodedPath==c.path
}
func appPage(_ url:URL)->Bool {
 guard canonical(url),let c=URLComponents(url:url,resolvingAgainstBaseURL:false),c.query==nil,["/","/index.html","/signals.html","/account.html","/social.html",""].contains(c.path) else{return false}
 guard let f=c.percentEncodedFragment else{return true}
 return f.utf8.count<=180 && f.range(of:"^/[A-Za-z0-9_/?=&%.-]*$",options:.regularExpression) != nil
}
func shareID(_ url:URL)->String? {
 guard appPage(url),url.path=="/signals.html",let fragment=url.fragment,fragment.hasPrefix("/signal/") else{return nil}
 let id=String(fragment.dropFirst(8));return validID(id) ? id:nil
}
struct LoginFlow:Codable{
 let verifier:String
 let state:String
 let issued:Date
 init()throws{verifier=try randomToken();state=try randomToken();issued=Date()}
 var valid:Bool {validToken(verifier)&&validToken(state)&&Date()>=issued&&Date().timeIntervalSince(issued)<300}
 var url:URL?{
  guard valid else{return nil};let challenge=base64URLToken(Data(SHA256.hash(data:Data(verifier.utf8))))
  var c=URLComponents(string:ssOrigin+"/420id-api/native/start")!;c.queryItems=[URLQueryItem(name:"challenge",value:challenge),URLQueryItem(name:"state",value:state)];return c.url
 }
 func code(_ url:URL)->String?{
  guard valid,let c=URLComponents(url:url,resolvingAgainstBaseURL:false),c.scheme==ssScheme,c.host=="auth",c.port==nil,c.user==nil,c.password==nil,c.path=="/callback",c.fragment==nil,let q=c.queryItems,q.count==2,Set(q.map{$0.name})==Set(["code","state"]),q.first(where:{$0.name=="state"})?.value==state,let code=q.first(where:{$0.name=="code"})?.value,validToken(code) else{return nil};return code
 }
}
func validPushHint(_ value:[AnyHashable:Any])->Bool {
 guard Set(value.keys.compactMap{$0 as? String})==Set(["aps","event"]),value["event"] as? String=="private_update",let aps=value["aps"] as? [String:Any],Set(aps.keys).isSubset(of:Set(["alert","sound","badge","content-available"])) else{return false}
 // Never display a remotely supplied sender, message, balance or deep link.
 if let alert=aps["alert"]{guard let a=alert as? [String:String],a==["title":"SmokeSignals","body":"Open to check for updates"] else{return false}}
 return true
}
