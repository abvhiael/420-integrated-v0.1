import SwiftUI
import Security
import CryptoKit
import CoreLocation
import UserNotifications
import UIKit

private let nativePath="/private/v1/mobile/native"
private func opaque(_ value:String)->Bool {
 guard let u=UUID(uuidString:value) else{return false}
 let s=u.uuidString.lowercased()
 return s==value && s[s.index(s.startIndex,offsetBy:14)]=="4" && ["8","9","a","b"].contains(String(s[s.index(s.startIndex,offsetBy:19)]))
}
private func uid()->String {UUID().uuidString.lowercased()}
private func sha(_ data:Data)->String {SHA256.hash(data:data).map{String(format:"%02x",$0)}.joined()}
private func bytes(_ s:String)->Data {Data(s.utf8)}
private func exact(_ d:[String:Any],_ keys:[String])->Bool {Set(d.keys)==Set(keys)}
private func iso(_ date:Date)->String {ISO8601DateFormatter().string(from:date)}
private func date(_ s:String)->Date? {
 let f=ISO8601DateFormatter();f.formatOptions=[.withInternetDateTime,.withFractionalSeconds]
 return f.date(from:s) ?? ISO8601DateFormatter().date(from:s)
}
private enum NativeError:Error {case denied,unavailable,invalid}
private struct Credentials:Codable,Equatable {
 let token:String
 let csrf:String
 init(_ token:String,_ csrf:String)throws {
  guard (1...4096).contains(token.utf8.count),(16...4096).contains(csrf.utf8.count),
   (token+csrf).utf8.allSatisfy({$0>=33 && $0<=126}) else{throw NativeError.invalid}
  self.token=token;self.csrf=csrf
 }
}
private struct Vault {
 let service:String
 init(_ service:String="org.integrated420.doobr.session.v1"){self.service=service}
 var query:[String:Any] { [kSecClass as String:kSecClassGenericPassword,kSecAttrService as String:service,kSecAttrAccount as String:"session",kSecAttrSynchronizable as String:false] }
 func save(_ c:Credentials)throws {
  let raw=try JSONEncoder().encode(c)
  var item=query;item[kSecValueData as String]=raw;item[kSecAttrAccessible as String]=kSecAttrAccessibleWhenUnlockedThisDeviceOnly
  let status=SecItemAdd(item as CFDictionary,nil)
  if status==errSecDuplicateItem {
   guard SecItemUpdate(query as CFDictionary,[kSecValueData as String:raw,kSecAttrAccessible as String:kSecAttrAccessibleWhenUnlockedThisDeviceOnly] as CFDictionary)==errSecSuccess else{throw NativeError.unavailable}
  }else if status != errSecSuccess {throw NativeError.unavailable}
 }
 func load()throws->Credentials? {
  var q=query;q[kSecReturnData as String]=true;q[kSecMatchLimit as String]=kSecMatchLimitOne
  var out:CFTypeRef?
  let status=SecItemCopyMatching(q as CFDictionary,&out)
  if status==errSecItemNotFound{return nil}
  guard status==errSecSuccess,let raw=out as? Data,raw.count<=16384 else{throw NativeError.unavailable}
  let decoded=try JSONDecoder().decode(Credentials.self,from:raw)
  return try Credentials(decoded.token,decoded.csrf)
 }
 func clear()throws {
  let status=SecItemDelete(query as CFDictionary)
  guard status==errSecSuccess || status==errSecItemNotFound else{throw NativeError.unavailable}
 }
}
private enum DeviceKey {
 static let tag=bytes("org.integrated420.doobr.device.v1")
 static var query:[String:Any] {[kSecClass as String:kSecClassKey,kSecAttrApplicationTag as String:tag,kSecAttrKeyType as String:kSecAttrKeyTypeECSECPrimeRandom,kSecReturnRef as String:true]}
 static func key()throws->SecKey {
  var item:CFTypeRef?
  let status=SecItemCopyMatching(query as CFDictionary,&item)
  if status==errSecSuccess,let item {return (item as! SecKey)}
  guard status==errSecItemNotFound,
   let access=SecAccessControlCreateWithFlags(nil,kSecAttrAccessibleWhenUnlockedThisDeviceOnly,[.privateKeyUsage,.userPresence],nil) else{throw NativeError.unavailable}
  let attrs:[String:Any]=[kSecAttrKeyType as String:kSecAttrKeyTypeECSECPrimeRandom,kSecAttrKeySizeInBits as String:256,kSecAttrTokenID as String:kSecAttrTokenIDSecureEnclave,kSecPrivateKeyAttrs as String:[kSecAttrIsPermanent as String:true,kSecAttrApplicationTag as String:tag,kSecAttrAccessControl as String:access]]
  guard let k=SecKeyCreateRandomKey(attrs as CFDictionary,nil) else{throw NativeError.unavailable}
  return k
 }
 static func publicKey()throws->Data {
  guard let publicKey=SecKeyCopyPublicKey(try key()),let raw=SecKeyCopyExternalRepresentation(publicKey,nil) as Data?,raw.count==65,raw.first==4 else{throw NativeError.unavailable}
  // P-256 SubjectPublicKeyInfo DER prefix; canonical digest matches Android.
  let prefix:[UInt8]=[0x30,0x59,0x30,0x13,0x06,0x07,0x2a,0x86,0x48,0xce,0x3d,0x02,0x01,0x06,0x08,0x2a,0x86,0x48,0xce,0x3d,0x03,0x01,0x07,0x03,0x42,0x00]
  return Data(prefix)+raw
 }
 static func sign(_ data:Data)throws->Data {
  guard let signature=SecKeyCreateSignature(try key(),.ecdsaSignatureMessageX962SHA256,data as CFData,nil) as Data? else{throw NativeError.unavailable}
  return signature
 }
 static func rotate()throws {var q=query;q.removeValue(forKey:kSecReturnRef as String);let s=SecItemDelete(q as CFDictionary);guard s==errSecSuccess || s==errSecItemNotFound else{throw NativeError.unavailable};_ = try key()}
}
private final class NoRedirect:NSObject,URLSessionTaskDelegate {
 func urlSession(_ session:URLSession,task:URLSessionTask,willPerformHTTPRedirection response:HTTPURLResponse,newRequest request:URLRequest,completionHandler:@escaping(URLRequest?)->Void){completionHandler(nil)}
}
private protocol Transport {func request(_ c:Credentials,_ body:[String:Any])async throws->[String:Any]}
private struct NativeTransport:Transport {
 let origin:String
 func request(_ c:Credentials,_ body:[String:Any])async throws->[String:Any] {
  guard let u=URLComponents(string:origin),u.scheme=="https",u.host != nil,u.user==nil,u.password==nil,u.query==nil,u.fragment==nil,["","/"].contains(u.path) else{throw NativeError.unavailable}
  let base=origin.hasSuffix("/") ? String(origin.dropLast()):origin
  guard let url=URL(string:base+nativePath) else{throw NativeError.unavailable}
  let raw=try JSONSerialization.data(withJSONObject:body,options:[.sortedKeys]);guard raw.count<=8192 else{throw NativeError.invalid}
  let stamp=String(Int(Date().timeIntervalSince1970)),nonce=uid()
  let proof=["doobr-native/v1","POST",nativePath,sha(bytes(c.token)),sha(bytes(c.csrf)),sha(raw),stamp,nonce].joined(separator:"\n")
  let signature=try DeviceKey.sign(bytes(proof))
  var req=URLRequest(url:url,cachePolicy:.reloadIgnoringLocalCacheData,timeoutInterval:10)
  req.httpMethod="POST";req.httpBody=raw
  for (k,v) in ["Content-Type":"application/json","Accept":"application/json","Cache-Control":"no-store","Authorization":"Bearer "+c.token,"Origin":base,"X-CSRF-Token":c.csrf,"X-DOOBR-Time":stamp,"X-DOOBR-Nonce":nonce,"X-DOOBR-Key":try DeviceKey.publicKey().base64EncodedString(),"X-DOOBR-Signature":signature.base64EncodedString()] {req.setValue(v,forHTTPHeaderField:k)}
  let config=URLSessionConfiguration.ephemeral;config.httpCookieStorage=nil;config.urlCache=nil;config.urlCredentialStorage=nil
  let session=URLSession(configuration:config,delegate:NoRedirect(),delegateQueue:nil)
  defer{session.finishTasksAndInvalidate()}
  let (data,response)=try await session.data(for:req)
  guard let http=response as? HTTPURLResponse else{throw NativeError.unavailable}
  if (400...499).contains(http.statusCode){throw NativeError.denied}
  guard http.statusCode==200,data.count<=16384,http.mimeType=="application/json",let result=try JSONSerialization.jsonObject(with:data) as? [String:Any] else{throw NativeError.unavailable}
  return result
 }
}
private struct Pending {
 let id:String
 let kind:String
 let ref:String
 let created:Date
 var json:[String:Any] {["command_id":id,"kind":kind,"opaque_ref":ref,"created_at":iso(created)]}
}
@MainActor private final class MobileSession:ObservableObject {
 private let vault:Vault
 private let transport:Transport
 private let clock:()->Date
 private var credentials:Credentials?
 private var queue:[Pending]=[]
 private var generation=0
 private var foreground=false
 private var verified=false
 private var until=Date.distantPast
 @Published private(set) var status="Disconnected"
 @Published private(set) var pendingCount=0
 init(vault:Vault=Vault(),transport:Transport=NativeTransport(origin:Bundle.main.object(forInfoDictionaryKey:"DOOBrOrigin") as? String ?? ""),clock:@escaping()->Date={Date()}){self.vault=vault;self.transport=transport;self.clock=clock}
 var active:Bool {foreground && verified && until>clock()}
 func setForeground(_ value:Bool){foreground=value;generation+=1;verified=false;until = .distantPast;status=value ? "Revalidation required":"Suspended"}
 func install(_ c:Credentials)throws{try revoke();try vault.save(c);credentials=c;status="Revalidation required"}
 func restore(){do{credentials=try vault.load();if credentials==nil{queue=[];pendingCount=0;status="Disconnected"}}catch{credentials=nil;queue=[];pendingCount=0;status="Protected session unavailable"};verified=false}
 func revoke()throws {generation+=1;credentials=nil;queue=[];pendingCount=0;verified=false;until = .distantPast;status="Disconnected";try vault.clear()}
 func permissionLost(){generation+=1;queue=[];pendingCount=0;verified=false;until = .distantPast;status="Permission changed; revalidate"}
 func enqueue(_ kind:String,_ ref:String)throws->String{
  guard active,["REFRESH_STATUS","ACK_OPAQUE_NOTIFICATION"].contains(kind),opaque(ref) else{throw NativeError.denied}
  let now=clock();queue.removeAll{$0.created>now || now.timeIntervalSince($0.created)>300}
  guard queue.count<32 else{throw NativeError.denied}
  let id=uid();queue.append(Pending(id:id,kind:kind,ref:ref,created:now));pendingCount=queue.count;return id
 }
 func reconnect()async->Bool {
  guard foreground,let c=credentials else{return false}
  let epoch=generation,now=clock();verified=false;queue.removeAll{$0.created>now || now.timeIntervalSince($0.created)>300};pendingCount=queue.count
  let pending=queue
  do{
   let r=try await transport.request(c,["operation":"REPLAY","commands":pending.map{$0.json}])
   guard exact(r,["status","processed","expires_at","regulated_operations_enabled"]),r["status"] as? String=="OK",r["regulated_operations_enabled"] as? Bool==false,
    let timestamp=r["expires_at"] as? String,let expiry=date(timestamp),expiry>clock(),expiry.timeIntervalSince(clock())<=3600,
    let processed=r["processed"] as? [[String:Any]] else{throw NativeError.invalid}
   var ids=Set<String>()
   for item in processed{
    guard exact(item,["command_id","status"]),let id=item["command_id"] as? String,let state=item["status"] as? String,
     ["ACCEPTED","DUPLICATE"].contains(state),pending.contains(where:{$0.id==id}),ids.insert(id).inserted else{throw NativeError.invalid}
   }
   guard generation==epoch,foreground else{return false}
   queue.removeAll{p in pending.contains(where:{$0.id==p.id})};pendingCount=queue.count;until=expiry;verified=true;status="Authenticated; regulated operations disabled";return true
  }catch NativeError.denied {if generation==epoch{try? revoke()};return false}
   catch {if generation==epoch{queue=[];pendingCount=0;verified=false;until = .distantPast;status="Unavailable; revalidation required"};return false}
 }
 func notification(_ register:Bool,_ providerToken:String)async->Bool {
  guard active,let c=credentials else{return false}
  let epoch=generation
  do{
   let r=try await transport.request(c,["operation":register ? "REGISTER_NOTIFICATION":"UNREGISTER_NOTIFICATION","platform":"ios","provider_token":providerToken,"request_id":uid()])
   guard exact(r,["status","regulated_operations_enabled"]),r["status"] as? String==(register ? "REGISTERED":"UNREGISTERED"),r["regulated_operations_enabled"] as? Bool==false else{throw NativeError.invalid}
   return generation==epoch && active
  }catch NativeError.denied{if generation==epoch{try? revoke()};return false}
   catch{if generation==epoch{permissionLost()};return false}
 }
 func hint(_ values:[String:String])->Bool{
  guard Set(values.keys)==Set(["event","opaque_ref"]),let event=values["event"],let ref=values["opaque_ref"],opaque(ref) else{return false}
  if event=="SESSION_REVOKED"{try? revoke();return true}
  guard ["ASSIGNMENT_UPDATED","REVIEW_REQUIRED"].contains(event),active else{return false}
  return (try? enqueue("ACK_OPAQUE_NOTIFICATION",ref)) != nil
 }
 func expire(){if verified && until<=clock(){try? revoke()}}
}
@MainActor private final class MobilePermissions:NSObject,ObservableObject,CLLocationManagerDelegate {
 @Published private(set) var locationAllowed=false
 @Published private(set) var notificationsAllowed=false
 private let location=CLLocationManager()
 var lost:(()->Void)?
 override init(){super.init();location.delegate=self;location.desiredAccuracy=kCLLocationAccuracyHundredMeters}
 func requestLocation(){location.requestWhenInUseAuthorization()}
 func locationManagerDidChangeAuthorization(_ manager:CLLocationManager){
  let prior=locationAllowed
  locationAllowed=manager.authorizationStatus == .authorizedWhenInUse || manager.authorizationStatus == .authorizedAlways
  if !locationAllowed{stopTracking();if prior || manager.authorizationStatus == .denied || manager.authorizationStatus == .restricted{lost?()}}
 }
 func stopTracking(){location.stopUpdatingLocation()}
 func requestNotifications()async {
  _ = try? await UNUserNotificationCenter.current().requestAuthorization(options:[.alert,.badge,.sound]);await refresh()
 }
 func refresh()async {
  let previous=notificationsAllowed
  let settings=await UNUserNotificationCenter.current().notificationSettings()
  notificationsAllowed=settings.authorizationStatus == .authorized || settings.authorizationStatus == .provisional
  if previous && !notificationsAllowed{lost?()}
 }
}
private extension Notification.Name {
 static let providerToken=Notification.Name("doobr-provider-token")
 static let opaqueHint=Notification.Name("doobr-opaque-hint")
 static let providerFailure=Notification.Name("doobr-provider-failure")
}
@MainActor final class AppDelegate:NSObject,UIApplicationDelegate,UNUserNotificationCenterDelegate {
 func application(_ application:UIApplication,didFinishLaunchingWithOptions launchOptions:[UIApplication.LaunchOptionsKey:Any]?=nil)->Bool{UNUserNotificationCenter.current().delegate=self;return true}
 func application(_ application:UIApplication,didRegisterForRemoteNotificationsWithDeviceToken deviceToken:Data){NotificationCenter.default.post(name:.providerToken,object:deviceToken.map{String(format:"%02x",$0)}.joined())}
 func application(_ application:UIApplication,didFailToRegisterForRemoteNotificationsWithError error:Error){NotificationCenter.default.post(name:.providerFailure,object:nil)}
 private func accept(_ userInfo:[AnyHashable:Any]){
  // APNs data-only message; aps is transport metadata, not authorization.
  guard let aps=userInfo["aps"] as? [String:Any],Set(aps.keys).isSubset(of:["content-available"]),Set(userInfo.keys)==Set<AnyHashable>(["aps","event","opaque_ref"]),let event=userInfo["event"] as? String,let ref=userInfo["opaque_ref"] as? String,opaque(ref),["ASSIGNMENT_UPDATED","REVIEW_REQUIRED","SESSION_REVOKED"].contains(event) else{return}
  if event=="SESSION_REVOKED"{try? Vault().clear()}
  NotificationCenter.default.post(name:.opaqueHint,object:["event":event,"opaque_ref":ref])
 }
 func application(_ application:UIApplication,didReceiveRemoteNotification userInfo:[AnyHashable:Any],fetchCompletionHandler completionHandler:@escaping(UIBackgroundFetchResult)->Void){accept(userInfo);completionHandler(.noData)}
 func userNotificationCenter(_ center:UNUserNotificationCenter,willPresent notification:UNNotification)async->UNNotificationPresentationOptions{accept(notification.request.content.userInfo);return []}
}
@MainActor private struct Workspace:View {
 @Environment(\.scenePhase) private var phase
 @StateObject private var session=MobileSession()
 @StateObject private var permissions=MobilePermissions()
 @State private var token=""
 @State private var csrf=""
 @State private var reference=""
 @State private var notice=""
 @State private var providerToken:String?
 @State private var registrationRequested=false
 @State private var busy=false
 @State private var nextRefresh=Date.distantPast
 private func reconnect(){guard !busy else{return};busy=true;nextRefresh=Date().addingTimeInterval(30);Task{_ = await session.reconnect();busy=false}}
 private func disconnect(){try? session.revoke();permissions.stopTracking();providerToken=nil;registrationRequested=false;UIApplication.shared.unregisterForRemoteNotifications();token="";csrf="";reference=""}
 var body:some View {
  ScrollView {
   VStack(alignment:.leading,spacing:16){
    Text("DOOBr native workspace").font(.title)
    Text("Regulated operations disabled").font(.headline)
    Text(session.status).accessibilityIdentifier("session-status")
    Text("Queued: \(session.pendingCount)")
    Text(permissions.locationAllowed ? "Location stopped; foreground permission granted":"Location stopped; foreground permission denied")
    Text(notice)
    Button("Prepare device key"){do{notice="Device key digest: "+sha(try DeviceKey.publicKey())}catch{notice="Secure Enclave key unavailable"}}
    SecureField("Canonical Identity credential",text:$token).textContentType(.password).autocorrectionDisabled().textInputAutocapitalization(.never)
    SecureField("Private ingress CSRF context",text:$csrf).autocorrectionDisabled().textInputAutocapitalization(.never)
    Button("Connect session"){do{let c=try Credentials(token,csrf);token="";csrf="";try session.install(c);reconnect()}catch{token="";csrf="";notice="Session handoff denied"}}
    Button("Reconnect"){session.restore();reconnect()}
    TextField("Server-issued opaque reference",text:$reference).autocorrectionDisabled().textInputAutocapitalization(.never)
    Button("Queue status refresh"){do{_ = try session.enqueue("REFRESH_STATUS",reference)}catch{notice="Queue denied; authenticated session required"};reference=""}
    Button("Request foreground location"){permissions.requestLocation()}
    Button("Stop location"){permissions.stopTracking()}
    Button("Request notifications"){Task{await permissions.requestNotifications()}}
    Button("Register notifications"){guard session.active,permissions.notificationsAllowed else{notice="Notification registration unavailable";return};registrationRequested=true;UIApplication.shared.registerForRemoteNotifications()}
    Button("Unregister notifications"){guard let pt=providerToken else{return};Task{if await session.notification(false,pt){UIApplication.shared.unregisterForRemoteNotifications();providerToken=nil;notice="Notifications unregistered"}else{notice="Registration removal unverified"}}}
    Button("Disconnect session"){disconnect()}
    Button("Rotate device key"){disconnect();do{try DeviceKey.rotate();notice="Device key rotated; independent enrollment required"}catch{notice="Device key rotation unavailable"}}
   }.padding().accessibilityElement(children:.contain)
  }
  .onAppear{permissions.lost={session.permissionLost();registrationRequested=false;providerToken=nil};session.setForeground(phase == .active);session.restore();if phase == .active{reconnect()}}
  .onChange(of:phase){value in
   if value == .active {session.setForeground(true);session.restore();Task{await permissions.refresh()};reconnect()}
   else {session.setForeground(false);permissions.stopTracking();registrationRequested=false;token="";csrf="";reference=""}
  }
  .onReceive(NotificationCenter.default.publisher(for:.providerToken)){n in
   guard registrationRequested,session.active,permissions.notificationsAllowed,let pt=n.object as? String else{return}
   registrationRequested=false;providerToken=pt
   Task{notice=await session.notification(true,pt) ? "Notifications registered":"Notification registration denied"}
  }
  .onReceive(NotificationCenter.default.publisher(for:.providerFailure)){_ in registrationRequested=false;notice="Notification provider unavailable"}
  .onReceive(NotificationCenter.default.publisher(for:.opaqueHint)){n in if let v=n.object as? [String:String],session.hint(v){permissions.stopTracking();if session.active{reconnect()}}}
  .task{while !Task.isCancelled{try? await Task.sleep(nanoseconds:1_000_000_000);session.expire();if phase == .active && session.active && Date()>=nextRefresh{reconnect()}}}
 }
}
#if DEBUG
// Debug-only simulator qualification, not part of Release. Uses actual device-only
// Keychain and application process restart; external authority is a controlled fixture.
@MainActor private final class FixtureTransport:Transport {
 var mode="OK"
 var now=Date()
 var last:[[String:Any]]=[]
 func request(_ c:Credentials,_ body:[String:Any])async throws->[String:Any] {
  if mode=="DENIED"{throw NativeError.denied};if mode=="DOWN"{throw NativeError.unavailable}
  if body["operation"] as? String=="REGISTER_NOTIFICATION"{return ["status":"REGISTERED","regulated_operations_enabled":false]}
  last=body["commands"] as? [[String:Any]] ?? []
  return ["status":"OK","processed":last.map{["command_id":$0["command_id"]!,"status":"DUPLICATE"]},"expires_at":iso(now.addingTimeInterval(600)),"regulated_operations_enabled":false]
 }
}
@MainActor private struct SimulatorQualification:View {
 let phase:String
 @State private var result="Running native qualification"
 func check(_ condition:Bool)throws {if !condition{throw NativeError.invalid}}
 func run()async throws {
  let v=Vault("org.integrated420.doobr.rm13.simulator")
  let c=try Credentials("synthetic-token",String(repeating:"c",count:32))
  if phase=="recovery"{try check(try v.load()==c);try v.clear();try check(try v.load()==nil);return}
  try v.clear();try v.save(c);try check(try Vault("org.integrated420.doobr.rm13.simulator").load()==c)
  let f=FixtureTransport()
  let s=MobileSession(vault:v,transport:f,clock:{f.now});s.setForeground(true);try s.install(c);try check(await s.reconnect())
  let id=try s.enqueue("REFRESH_STATUS",uid());s.setForeground(false);try check(!s.active);s.setForeground(true);try check(await s.reconnect());try check(f.last.first?["command_id"] as? String==id);try check(s.pendingCount==0)
  for _ in 0..<32{_ = try s.enqueue("REFRESH_STATUS",uid())}
  do{_ = try s.enqueue("REFRESH_STATUS",uid());throw NativeError.invalid}catch NativeError.denied{}
  f.now=f.now.addingTimeInterval(301);try check(await s.reconnect());try check(f.last.isEmpty)
  try check(!s.hint(["event":"REVIEW_REQUIRED","opaque_ref":"person@example.invalid"]))
  try check(s.hint(["event":"REVIEW_REQUIRED","opaque_ref":uid()]));s.permissionLost();try check(!s.active && s.pendingCount==0)
  try check(await s.reconnect());try check(await s.notification(true,String(repeating:"a",count:64)))
  f.mode="DOWN";try check(!(await s.reconnect()));try check(!s.active)
  f.mode="OK";try check(await s.reconnect());f.mode="DENIED";try check(!(await s.reconnect()));try check(try v.load()==nil)
  // A real second process must recover this keychain item; no volatile queue restored.
  try v.save(c)
 }
 var body:some View{Text(result).task{
  var ok=false
  do{try await run();ok=true}catch{}
  result=ok ? "PASS":"FAIL"
  let payload=["phase":phase,"result":result,"platform":"ios-simulator","hardware_attestation":"NOT_CLAIMED"]
  if let data=try? JSONSerialization.data(withJSONObject:payload,options:[.sortedKeys]),let folder=FileManager.default.urls(for:.documentDirectory,in:.userDomainMask).first{try? data.write(to:folder.appendingPathComponent("rm13-result.json"),options:.atomic)}
 }}
}
#endif
@main struct DOOBrApp:App {
 @UIApplicationDelegateAdaptor(AppDelegate.self) private var delegate
 var body:some Scene {
  WindowGroup{
   #if DEBUG
   if let index=CommandLine.arguments.firstIndex(of:"--rm13-simulator-qualification"),CommandLine.arguments.count>index+1{SimulatorQualification(phase:CommandLine.arguments[index+1])}
   else{Workspace()}
   #else
   Workspace()
   #endif
  }
 }
}
