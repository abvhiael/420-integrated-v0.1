import Foundation
struct PBHTTPError:Error {let status:Int}
final class PBNoRedirect:NSObject,URLSessionTaskDelegate {
    func urlSession(_ session:URLSession,task:URLSessionTask,willPerformHTTPRedirection response:HTTPURLResponse,newRequest request:URLRequest,completionHandler:@escaping(URLRequest?)->Void){completionHandler(nil)}
}
final class PBAPI {
    let base:URL
    private let delegate=PBNoRedirect()
    private lazy var client:URLSession={
        let c=URLSessionConfiguration.ephemeral;c.httpShouldSetCookies=false;c.httpCookieStorage=nil;c.urlCache=nil;c.timeoutIntervalForRequest=15;c.timeoutIntervalForResource=35
        return URLSession(configuration:c,delegate:delegate,delegateQueue:nil)
    }()
    init(_ raw:String)throws {guard let u=URL(string:raw)else{throw PuffBuddiesAuthorityError.insecureEndpoint};try PuffBuddiesAuthorityPolicy.validateAPI(u);base=u}
    func request(_ path:String,_ method:String="GET",_ body:PBJSON?=nil,token:String?=nil) async throws->PBJSON{
        try await exchange(path,method,body.map{try JSONSerialization.data(withJSONObject:$0)},type:"application/json",token:token)
    }
    func photo(_ data:Data,mime:String,token:String)async throws->PBJSON{
        try pbRequire((1...10*1024*1024).contains(data.count)&&["image/jpeg","image/png","image/webp"].contains(mime))
        let b="pb"+UUID().uuidString.replacingOccurrences(of:"-",with:"")
        var body=Data(("--"+b+"\r\nContent-Disposition: form-data; name=\"media\"; filename=\"profile\"\r\nContent-Type: "+mime+"\r\n\r\n").utf8)
        body.append(data);body.append(Data(("\r\n--"+b+"--\r\n").utf8))
        return try await exchange("/profile/media","POST",body,type:"multipart/form-data; boundary="+b,token:token)
    }
    private func exchange(_ path:String,_ method:String,_ body:Data?,type:String,token:String?)async throws->PBJSON{
        try pbRequire(pbMatch(path,"^/[a-z-]+(?:/[a-z-]+)*$")&&["GET","POST","PUT","DELETE"].contains(method))
        if let token=token{try pbRequire(pbMatch(token,"^[0-9a-f]{64}$"))}
        guard let url=URL(string:base.absoluteString+path)else{throw PuffBuddiesAuthorityError.insecureEndpoint}
        var req=URLRequest(url:url,cachePolicy:.reloadIgnoringLocalCacheData);req.httpMethod=method
        req.setValue("application/json",forHTTPHeaderField:"Accept");req.setValue("no-store",forHTTPHeaderField:"Cache-Control");req.setValue("ios-v1",forHTTPHeaderField:"X-PuffBuddies-Client")
        if let token=token{req.setValue("Bearer "+token,forHTTPHeaderField:"Authorization")}
        if method != "GET"{req.setValue(UUID().uuidString,forHTTPHeaderField:"Idempotency-Key")}
        if let body=body{req.httpBody=body;req.setValue(type,forHTTPHeaderField:"Content-Type")}
        let (bytes,response)=try await client.bytes(for:req)
        guard let h=response as? HTTPURLResponse else{throw PuffBuddiesAuthorityError.insecureEndpoint}
        guard (200...299).contains(h.statusCode)else{throw PBHTTPError(status:h.statusCode)}
        if h.statusCode==204{return [:]}
        try pbRequire(h.mimeType=="application/json")
        let limit=path=="/profile/media/read" ? 7*1024*1024:1024*1024
        var data=Data();for try await byte in bytes{try pbRequire(data.count<limit);data.append(byte)}
        guard let result=try JSONSerialization.jsonObject(with:data) as? PBJSON else{throw PuffBuddiesAuthorityError.invalidData}
        return result
    }
}
struct PBWalletChallenge {
    let id:String;let message:String;let expires:Int
    static func parse(_ d:PBJSON,address:String,kind:String,chain:Int)throws->Self{
        let id=d.str("challengeId"),expires=d.num("expiresAt")
        try pbRequire(pbMatch(address,"^0x[0-9a-f]{40}$")&&address != "0x"+String(repeating:"0",count:40)&&["eoa","contract"].contains(kind)&&chain>0&&pbMatch(id,"^[0-9a-f]{64}$")&&expires>pbNow()&&expires<=pbNow()+121)
        let message="420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\nApplication: puffbuddies\nChain ID: \(chain)\nWallet: \(address)\nWallet Kind: \(kind)\nNonce: \(id)\nExpires (Unix): \(expires)\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority."
        try pbRequire(d.str("message")==message);return Self(id:id,message:message,expires:expires)
    }
}
