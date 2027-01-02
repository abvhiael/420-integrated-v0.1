import Foundation
enum PuffBuddiesAuthorityError: Error { case staleGeneration, forbiddenClientAuthority, insecureEndpoint, invalidData }
typealias PBJSON = [String:Any]
func pbMatch(_ value:String,_ regex:String)->Bool { value.range(of:regex,options:.regularExpression) != nil }
func pbRequire(_ value:Bool) throws { if !value { throw PuffBuddiesAuthorityError.invalidData } }
func pbNow()->Int { Int(Date().timeIntervalSince1970) }
extension Dictionary where Key==String,Value==Any {
    func str(_ key:String)->String { self[key] as? String ?? "" }
    func num(_ key:String)->Int { self[key] as? Int ?? -1 }
    func flag(_ key:String)->Bool { self[key] as? Bool ?? false }
    func dict(_ key:String)->PBJSON { self[key] as? PBJSON ?? [:] }
    func rows(_ key:String)->[PBJSON] { self[key] as? [PBJSON] ?? [] }
    func strings(_ key:String)->[String] { self[key] as? [String] ?? [] }
}
struct PuffBuddiesAuthorityPolicy {
    static let baselineActions:Set<String> = ["BLOCK","REPORT","UNMATCH","DEACTIVATE","DELETE_REQUEST"]
    static let forbiddenClientActions:Set<String> = ["FORCE_MATCH","FORCE_UNBLOCK","ADMIN_MATCH","BLOCK_OVERRIDE","UNSUSPEND","UNBAN"]
    static func validateGeneration(current:Int,next:Int)throws->Bool {
        guard next>=current else { throw PuffBuddiesAuthorityError.staleGeneration };return next>current
    }
    static func validateAction(_ action:String)throws {
        if forbiddenClientActions.contains(action){throw PuffBuddiesAuthorityError.forbiddenClientAuthority}
    }
    static func validateAPI(_ url:URL)throws {
        guard url.scheme=="https",url.host != nil,url.user==nil,url.password==nil,url.query==nil,url.fragment==nil,url.path=="/api/puffbuddies/v1" else {throw PuffBuddiesAuthorityError.insecureEndpoint}
    }
    static func route(_ url:URL,host:String)->String? {
        guard url.scheme=="https",url.host==host,url.port==nil,url.user==nil,url.password==nil,url.query==nil,url.fragment==nil,
              let c=URLComponents(url:url,resolvingAgainstBaseURL:false),["/matches","/messages","/notifications","/profile","/settings"].contains(c.percentEncodedPath) else{return nil}
        return String(url.path.dropFirst())
    }
}
