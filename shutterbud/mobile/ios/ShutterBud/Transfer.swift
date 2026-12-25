import Foundation
import CryptoKit
import BackgroundTasks

let visualRoot="/api/v1/visual/"
func sha256Hex(_ data:Data)->String{SHA256.hash(data:data).map{String(format:"%02x",$0)}.joined()}
struct Transfer:Codable,Equatable{
 let subject:String;let visual:String;let upload:String;let mime:String;let alt:String;let captions:String;let total:Int;let digest:String
 init(subject:String,mime:String,alt:String,captions:String,raw:Data)throws{
  self.subject=subject;visual=UUID().uuidString.lowercased();upload=UUID().uuidString.lowercased();self.mime=mime;self.alt=alt;self.captions=captions;total=raw.count;digest=sha256Hex(raw)
  guard valid else{throw NativeFailure.invalid}
 }
 var valid:Bool{
  guard [subject,visual,upload].allSatisfy(validID),!alt.trimmingCharacters(in:.whitespacesAndNewlines).isEmpty,alt.utf8.count<=300,captions.utf8.count<=6000,digest.range(of:"^[a-f0-9]{64}$",options:.regularExpression) != nil else{return false}
  if mime=="video/webm"{return total>0&&total<=12582912 && !captions.isEmpty}
  return ["image/png","image/jpeg"].contains(mime)&&total>0&&total<=2097152&&captions.isEmpty
 }
}
struct TransferStore{
 let vault:Vault
 let directory:URL
 init(vault:Vault=Vault(),directory:URL?=nil)throws{
  self.vault=vault
  self.directory=try directory ?? FileManager.default.url(for:.applicationSupportDirectory,in:.userDomainMask,appropriateFor:nil,create:true).appendingPathComponent("PrivateTransfer",isDirectory:true)
  try FileManager.default.createDirectory(at:self.directory,withIntermediateDirectories:true,attributes:[.protectionKey:FileProtectionType.complete])
  var d=self.directory;var values=URLResourceValues();values.isExcludedFromBackup=true;try d.setResourceValues(values)
 }
 var file:URL{directory.appendingPathComponent("source.enc")}
 func read()throws->Transfer?{guard let s=try vault.get("transfer") else{return nil};let t=try JSONDecoder().decode(Transfer.self,from:Data(s.utf8));guard t.valid else{throw NativeFailure.invalid};return t}
 func save(_ t:Transfer,_ raw:Data)throws{
  guard try read()==nil,t.valid,raw.count==t.total,sha256Hex(raw)==t.digest else{throw NativeFailure.invalid}
  let key=SymmetricKey(size:.bits256);let keyData=key.withUnsafeBytes{Data($0)}
  guard let encrypted=try AES.GCM.seal(raw,using:key,authenticating:Data(t.upload.utf8)).combined else{throw NativeFailure.unavailable}
  try encrypted.write(to:file,options:[.atomic,.completeFileProtection])
  do{try vault.put("mediaKey",keyData.base64EncodedString());try vault.put("transfer",String(decoding:try JSONEncoder().encode(t),as:UTF8.self))}catch{try? clear();throw error}
 }
 func data(_ t:Transfer)throws->Data{
  guard try read()==t,let k=try vault.get("mediaKey"),let raw=Data(base64Encoded:k),raw.count==32 else{throw NativeFailure.denied}
  let encrypted=try Data(contentsOf:file);guard encrypted.count<=12582940 else{throw NativeFailure.invalid}
  let data=try AES.GCM.open(AES.GCM.SealedBox(combined:encrypted),using:SymmetricKey(data:raw),authenticating:Data(t.upload.utf8))
  guard data.count==t.total,sha256Hex(data)==t.digest else{throw NativeFailure.denied};return data
 }
 func clear()throws{try vault.remove("transfer");try vault.remove("mediaKey");if FileManager.default.fileExists(atPath:file.path){try FileManager.default.removeItem(at:file)}}
}
actor TransferEngine{
 static let shared=TransferEngine()
 private var running=false
 func resume()async throws{
  guard !running else{return};running=true;defer{running=false}
  let store=try TransferStore();guard let t=try store.read() else{return};let v=Vault()
  guard let cookie=try v.get("session") else{throw NativeFailure.denied}
  func current()async throws{
   try Task.checkCancellation()
   guard try store.read()==t,try v.get("session")==cookie,try await NativeHTTP.subject(cookie)==t.subject else{throw NativeFailure.denied}
  }
  try await current();let raw=try store.data(t);let path=visualRoot+"uploads/"+t.upload
  var u=try await NativeHTTP.request(path,cookie:cookie)
  if u.status==404{
   _=try await NativeHTTP.post(visualRoot+"commands",cookie:cookie,body:["action":"create","id":t.visual,"kind":t.mime=="video/webm" ? "reel":"exposure","audience":"private"]).object()
   _=try await NativeHTTP.post(visualRoot+"commands",cookie:cookie,body:["action":"upload","id":t.upload,"visual":t.visual,"slot":1,"mime":t.mime,"total":t.total,"sha256":t.digest,"alt":t.alt,"captions":t.captions]).object()
   u=try await NativeHTTP.request(path,cookie:cookie)
  }
  while true{
   try await current();let j=try u.object()
   guard j["visual"] as? String==t.visual,j["sha256"] as? String==t.digest,j["slot"] as? Int==1,j["total"] as? Int==t.total,j["mime"] as? String==t.mime,j["alt"] as? String==t.alt,j["captions"] as? String==t.captions,let offset=j["received"] as? Int,offset>=0,offset<=raw.count else{throw NativeFailure.denied}
   if j["state"] as? String=="complete"{guard offset==raw.count else{throw NativeFailure.invalid};break}
   guard j["state"] as? String=="pending" else{throw NativeFailure.denied}
   if offset==raw.count{
    let result=try await NativeHTTP.request(path+"/finish",method:"POST",cookie:cookie);guard result.status==200 else{throw NativeFailure.unavailable};u=try await NativeHTTP.request(path,cookie:cookie);continue
   }
   u=try await NativeHTTP.request(path,method:"PUT",cookie:cookie,data:raw.subdata(in:offset..<min(offset+524288,raw.count)),type:"application/octet-stream",offset:offset)
   guard let next=try u.object()["received"] as? Int,next>offset else{throw NativeFailure.invalid}
  }
  try await current();try store.clear()
 }
}
let transferTaskID="org.integrated420.shutterbud.transfer"
func scheduleTransfer(){
 guard (try? TransferStore().read()) != nil else{return}
 let request=BGProcessingTaskRequest(identifier:transferTaskID);request.requiresNetworkConnectivity=true
 try? BGTaskScheduler.shared.submit(request)
}
