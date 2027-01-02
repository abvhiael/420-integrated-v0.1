import Foundation
import CryptoKit
import Security
import CoreFoundation

struct PBMessengerScope:Equatable {
    let actor:String;let peer:String;let id:String;let consent:Int?;let chain:Int
    var device:Bool{id=="device"}
    var api:PBJSON {device ? [:] : ["profileId":peer,"consentEpoch":consent!]}
    var pair:String { (try? PBMessenger.canonical([id]+[actor,peer].sorted())) ?? "" }
}
struct PBProof {
    let context:PBJSON;let scope:PBMessengerScope;let operation:String;let payload:PBJSON;let expiry:Int;let salt:String;let message:String
}
struct PBMessage:Identifiable {
    let id:String;let text:String;let incoming:Bool
}
final class PBMessenger {
    let store:PuffBuddiesSecureSessionStore
    init(_ store:PuffBuddiesSecureSessionStore){self.store=store}
    static func canonical(_ value:Any)throws->String {
        if value is NSNull{return "null"}
        if let s=value as? String{
            var out="\""
            for c in s.utf16 {
                switch c {
                case 34:out+="\\\""
                case 92:out+="\\\\"
                case 8:out+="\\b"
                case 12:out+="\\f"
                case 10:out+="\\n"
                case 13:out+="\\r"
                case 9:out+="\\t"
                default:if c<32 || c>126{out+=String(format:"\\u%04x",Int(c))}else{out+=String(UnicodeScalar(c)!)}
                }
            }
            return out+"\""
        }
        if let n=value as? NSNumber{
            if CFGetTypeID(n)==CFBooleanGetTypeID(){return n.boolValue ? "true":"false"}
            try pbRequire(n.doubleValue==Double(n.int64Value));return String(n.int64Value)
        }
        if let a=value as? [Any]{return "["+(try a.map{try canonical($0)}.joined(separator:","))+"]"}
        if let d=value as? PBJSON{return "{"+(try d.keys.sorted().map{try canonical($0)+":"+canonical(d[$0]!)}.joined(separator:","))+"}"}
        throw PuffBuddiesAuthorityError.invalidData
    }
    static func decode(_ s:String,_ size:Int?=nil)throws->Data{
        guard s.count<=100000,let data=Data(base64Encoded:s),data.base64EncodedString()==s,size==nil||data.count==size else{throw PuffBuddiesAuthorityError.invalidData};return data
    }
    static func validate(_ c:PBJSON,actor:String)throws->PBMessengerScope{
        let s=c.dict("scope"),a=s.str("actor"),peer=s.str("peer"),id=s.str("context_id"),chain=c.num("chain_id"),consent=c["consentEpoch"] as? Int
        try pbRequire(a==actor&&pbMatch(a,"^pb-[0-9a-f]{48}$")&&pbMatch(peer,"^pb-[0-9a-f]{48}$")&&chain>0&&pbMatch(c.str("manifest_sha256"),"^[0-9a-f]{64}$"))
        _=try P256.KeyAgreement.PublicKey(x963Representation:decode(c.str("device_proof_key"),65))
        let targets=c.dict("targets");try pbRequire(Set(targets.keys)==Set(["endpoints","conversations","envelopes","receipts"])&&targets.values.allSatisfy{($0 as? String).map{pbMatch($0,"^0x[0-9a-f]{40}$") && $0 != "0x"+String(repeating:"0",count:40)} ?? false})
        try pbRequire(id=="device" ? a==peer&&consent==nil : a != peer&&pbMatch(id,"^[0-9a-f]{64}$")&&(consent ?? 0)>0)
        return PBMessengerScope(actor:a,peer:peer,id:id,consent:consent,chain:chain)
    }
    func same(_ a:PBJSON,_ b:PBJSON,actor:String)throws->Bool {
        let x=try Self.validate(a,actor:actor),y=try Self.validate(b,actor:actor)
        let ta=try Self.canonical(a.dict("targets")),tb=try Self.canonical(b.dict("targets"))
        return x==y && a.str("manifest_sha256")==b.str("manifest_sha256") && a.str("device_proof_key")==b.str("device_proof_key") && ta==tb
    }
    private func hash(_ s:String)->String{SHA256.hash(data:Data(s.utf8)).map{String(format:"%02x",$0)}.joined()}
    private func record(_ s:PBMessengerScope)->String{"messenger-"+hash(s.actor+":"+String(s.chain))}
    private func keyName(_ s:PBMessengerScope,_ id:String,_ rev:Int)->String{"messenger-key-"+hash(record(s)+":"+id+":"+String(rev))}
    private func load(_ s:PBMessengerScope)throws->PBJSON?{
        guard let data=store.read(record(s))else{return nil}
        guard let d=try JSONSerialization.jsonObject(with:data) as? PBJSON else{throw PuffBuddiesAuthorityError.invalidData};return d
    }
    private func save(_ s:PBMessengerScope,_ d:PBJSON)throws{try store.write(record(s),JSONSerialization.data(withJSONObject:d))}
    private func publicKey(_ s:PBMessengerScope,_ id:String,_ rev:Int,create:Bool)throws->String{
        try pbRequire(pbMatch(id,"^[A-Za-z0-9._:-]{1,128}$")&&rev>0)
        let name=keyName(s,id,rev)
        #if targetEnvironment(simulator)
        // Simulator-only software key stored in device-only Keychain. Physical
        // builds use a nonexportable Secure Enclave key with no fallback.
        let key:P256.KeyAgreement.PrivateKey
        if let data=store.read(name){key=try P256.KeyAgreement.PrivateKey(rawRepresentation:data)}
        else{try pbRequire(create);key=P256.KeyAgreement.PrivateKey();try store.write(name,key.rawRepresentation)}
        #else
        let key:SecureEnclave.P256.KeyAgreement.PrivateKey
        if let data=store.read(name){key=try SecureEnclave.P256.KeyAgreement.PrivateKey(dataRepresentation:data)}
        else{
            try pbRequire(create&&SecureEnclave.isAvailable)
            guard let access=SecAccessControlCreateWithFlags(nil,kSecAttrAccessibleWhenUnlockedThisDeviceOnly,.privateKeyUsage,nil)else{throw PuffBuddiesAuthorityError.invalidData}
            key=try SecureEnclave.P256.KeyAgreement.PrivateKey(accessControl:access)
            try store.write(name,key.dataRepresentation)
        }
        #endif
        return key.publicKey.x963Representation.base64EncodedString()
    }
    private func derive(_ s:PBMessengerScope,_ id:String,_ rev:Int,_ peer:String,salt:String,info:Data)throws->SymmetricKey{
        guard let data=store.read(keyName(s,id,rev))else{throw PuffBuddiesAuthorityError.invalidData}
        let pub=try P256.KeyAgreement.PublicKey(x963Representation:Self.decode(peer,65))
        #if targetEnvironment(simulator)
        let key=try P256.KeyAgreement.PrivateKey(rawRepresentation:data)
        #else
        let key=try SecureEnclave.P256.KeyAgreement.PrivateKey(dataRepresentation:data)
        #endif
        let secret=try key.sharedSecretFromKeyAgreement(with:pub)
        return secret.hkdfDerivedSymmetricKey(using:SHA256.self,salt:Data(salt.utf8),sharedInfo:info,outputByteCount:32)
    }
    private func device(_ s:PBMessengerScope)throws->PBJSON{
        guard let d=try load(s),d.flag("registered"),d["rotation"]==nil else{throw PuffBuddiesAuthorityError.invalidData}
        _=try publicKey(s,d.str("id"),d.num("revision"),create:false);return d
    }
    func registration(_ s:PBMessengerScope)throws->PBJSON{
        try pbRequire(s.device)
        let d=try load(s) ?? ["id":UUID().uuidString.lowercased(),"revision":1,"registered":false]
        try pbRequire(d["rotation"]==nil);try save(s,d)
        return ["device":d.str("id"),"revision":d.num("revision"),"public_key":try publicKey(s,d.str("id"),d.num("revision"),create:!d.flag("registered"))]
    }
    func rotation(_ s:PBMessengerScope)throws->PBJSON{
        try pbRequire(s.device)
        guard var d=try load(s),d.flag("registered"),d["pending"]==nil else{throw PuffBuddiesAuthorityError.invalidData}
        let rev=d["rotation"] as? Int ?? d.num("revision")+1
        _=try publicKey(s,d.str("id"),d.num("revision"),create:false);d["rotation"]=rev;try save(s,d)
        return ["device":d.str("id"),"revision":rev,"public_key":try publicKey(s,d.str("id"),rev,create:true)]
    }
    func payload(_ s:PBMessengerScope)throws->PBJSON{["device":try device(s).str("id")]}
    func pending(_ s:PBMessengerScope)throws->PBJSON{
        let p=try device(s).dict("pending");try pbRequire(p.str("context")==s.id);return p.dict("envelope")
    }
    func discard(_ s:PBMessengerScope)throws{
        var d=try device(s)
        if s.device||d.dict("pending").str("context")==s.id {d.removeValue(forKey:"pending");try save(s,d)}
    }
    func prepare(_ context:PBJSON,_ actor:String,_ operation:String,_ payload:PBJSON)throws->PBProof{
        let s=try Self.validate(context,actor:actor)
        try pbRequire((s.device ? ["register","rotate","revoke","devices"]:["request","accept","close","keys","send","inbox","history","ack"]).contains(operation))
        let expiry=pbNow()+110,salt=UUID().uuidString.lowercased().replacingOccurrences(of:"-",with:"")
        let pairs:[[Any]]=payload.keys.sorted().map{[$0,payload[$0]!]}
        let message=try Self.canonical(["PuffBuddies Messenger v1",s.chain,context.str("manifest_sha256"),s.id,s.actor,s.peer,operation,pairs,expiry,salt] as [Any])
        return PBProof(context:context,scope:s,operation:operation,payload:payload,expiry:expiry,salt:salt,message:message)
    }
    func walletProof(_ p:PBProof,_ sig:String)throws->String{
        try pbRequire(p.expiry>pbNow()&&pbMatch(sig,"^0x[0-9a-fA-F]{130}$"))
        var proofs:[String]=[]
        if p.operation != "revoke"{
            guard let d=try load(p.scope),d.str("id")==p.payload.str("device")else{throw PuffBuddiesAuthorityError.invalidData}
            let revs=p.operation=="rotate" ? [d.num("revision"),d.num("rotation")]:[d.num("revision")]
            for rev in revs{
                let key=try derive(p.scope,d.str("id"),rev,p.context.str("device_proof_key"),salt:"420Messenger/BnB/device/v1",info:Data("proof".utf8))
                proofs.append(Data(HMAC<SHA256>.authenticationCode(for:Data(p.message.utf8),using:key)).base64EncodedString())
            }
        }
        return Data(try Self.canonical([p.expiry,p.salt,sig,proofs] as [Any]).utf8).base64EncodedString()
    }
    private func aad(_ s:PBMessengerScope,_ e:PBJSON)throws->Data {
        Data(try Self.canonical(["pb-messenger-v1",s.pair,e.str("device"),e.str("recipient_device"),e.str("message_id"),e.num("sender_revision"),e.num("recipient_revision")] as [Any]).utf8)
    }
    func encrypt(_ s:PBMessengerScope,_ recipient:PBJSON,_ text:String)throws->PBJSON{
        let data=Data(text.utf8);try pbRequire(!s.device && !text.trimmingCharacters(in:.whitespacesAndNewlines).isEmpty && (1...36848).contains(data.count))
        var d=try device(s);try pbRequire(d["pending"]==nil)
        let id=d.str("id"),rev=d.num("revision"),to=recipient.str("device"),toRev=recipient.num("revision")
        try pbRequire(pbMatch(to,"^[A-Za-z0-9._:-]{1,128}$")&&toRev>0)
        var e:PBJSON=["device":id,"recipient_device":to,"message_id":UUID().uuidString.lowercased(),"sender_revision":rev,"recipient_revision":toRev]
        let info=try aad(s,e),key=try derive(s,id,rev,recipient.str("public_key"),salt:"420Messenger/PuffBuddies/v1",info:info)
        let box=try AES.GCM.seal(data,using:key,authenticating:info)
        e["iv"]=Data(box.nonce).base64EncodedString();e["ciphertext"]=(box.ciphertext+box.tag).base64EncodedString()
        d["pending"]=["context":s.id,"envelope":e];try save(s,d);return e
    }
    private func decrypt(_ s:PBMessengerScope,_ d:PBJSON,_ e:PBJSON,_ incoming:Bool)throws->String{
        let id=d.str("id"),rev=e.num(incoming ? "recipient_revision":"sender_revision")
        try pbRequire(e.str(incoming ? "recipient_device":"device")==id && (rev==d.num("revision")||(d["previous"] as? [Int] ?? []).contains(rev)))
        let info=try aad(s,e),key=try derive(s,id,rev,e.str(incoming ? "sender_public_key":"recipient_public_key"),salt:"420Messenger/PuffBuddies/v1",info:info)
        let ct=try Self.decode(e.str("ciphertext"));try pbRequire(ct.count>=16)
        let box=try AES.GCM.SealedBox(nonce:AES.GCM.Nonce(data:Self.decode(e.str("iv"),12)),ciphertext:ct.dropLast(16),tag:ct.suffix(16))
        guard let text=String(data:try AES.GCM.open(box,using:key,authenticating:info),encoding:.utf8)else{throw PuffBuddiesAuthorityError.invalidData}
        if text.hasPrefix("puffbuddies:attachment:v1:"){return "Encrypted attachment — open the supported web Messenger to save."}
        return text
    }
    func accept(_ p:PBProof,_ result:PBJSON)throws->[PBMessage]{
        try pbRequire(result.str("status")=="accepted")
        let s=p.scope
        if p.operation=="register" || p.operation=="rotate" || p.operation=="revoke" || p.operation=="send"{
            guard var d=try load(s)else{if p.operation=="revoke"{return []};throw PuffBuddiesAuthorityError.invalidData}
            if p.operation=="register"{try pbRequire(d.str("id")==p.payload.str("device"));d["registered"]=true}
            if p.operation=="rotate"{
                let rev=d.num("rotation");try pbRequire(rev==p.payload.num("revision"))
                let history=(d["previous"] as? [Int] ?? [])+[d.num("revision")]
                d["revision"]=rev;d.removeValue(forKey:"rotation");d["previous"]=Array(history.suffix(5))
                for old in history.dropLast(5){try store.remove(keyName(s,d.str("id"),old))}
            }
            if p.operation=="revoke"{
                if d.str("id")==p.payload.str("device"){
                    for rev in (d["previous"] as? [Int] ?? [])+[d.num("revision"),d.num("rotation")]{if rev>0{try store.remove(keyName(s,d.str("id"),rev))}}
                    try store.remove(record(s))
                };return []
            }
            if p.operation=="send",d.dict("pending").dict("envelope").str("message_id")==p.payload.str("message_id"){d.removeValue(forKey:"pending")}
            try save(s,d)
        }
        if p.operation=="devices"{return result.rows("devices").map{PBMessage(id:$0.str("device"),text:$0.str("device")+($0.flag("revoked") ? " — Revoked":" — Active"),incoming:false)}}
        if ["inbox","history"].contains(p.operation){
            let d=try device(s),incoming=p.operation=="inbox"
            return result.rows("messages").reversed().compactMap{e in
                guard let text=try? decrypt(s,d,e,incoming)else{return nil}
                return PBMessage(id:e.str("message_id"),text:(incoming ? "Received: ":"Sent: ")+text,incoming:incoming)
            }
        }
        return []
    }
    func transaction(_ p:PBProof,_ result:PBJSON)throws->PBJSON{
        let selectors:[String:(String,String,Int)]=["register":("endpoints","a5988566",4),"rotate":("endpoints","a5988566",4),"revoke":("endpoints","a5988566",4),"request":("conversations","a29b1b3d",3),"accept":("conversations","33146b7d",2),"close":("conversations","8a345eee",2),"send":("envelopes","fa6b357d",5),"ack":("receipts","2f2b120a",3)]
        guard let (target,selector,count)=selectors[p.operation]else{throw PuffBuddiesAuthorityError.invalidData}
        let tx=result.dict("transaction"),to=tx.str("to"),executor=result.str("executor"),data=tx.str("data")
        try pbRequire(to==p.context.dict("targets").str(target)&&pbMatch(to,"^0x[0-9a-f]{40}$")&&pbMatch(executor,"^0x[0-9a-f]{40}$")&&executor != "0x"+String(repeating:"0",count:40)&&pbMatch(data,"^0x"+selector+"[0-9a-f]{"+String(64*count)+"}$"))
        func pad(_ s:String,_ n:Int)->String{String(repeating:"0",count:max(0,n-s.count))+s}
        func word(_ n:Int)->String{pad(String(n,radix:16),64)}
        let raw=String(data.dropFirst(2)),padded=raw+String(repeating:"0",count:(64-raw.count%64)%64)
        return ["to":executor,"value":"0x0","data":"0xb61d27f6"+pad(String(to.dropFirst(2)),64)+word(0)+word(96)+word(raw.count/2)+padded,"chainId":"0x"+String(p.scope.chain,radix:16)]
    }
}
