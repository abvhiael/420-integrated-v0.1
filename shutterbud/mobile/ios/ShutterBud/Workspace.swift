import SwiftUI
import UIKit
import WebKit
import PhotosUI
import UniformTypeIdentifiers
import UserNotifications
import AVKit
import BackgroundTasks

@MainActor final class WorkspaceModel:ObservableObject{
 @Published var status="Sign in with 420ID — wallet optional"
 @Published var subject:String?
 @Published var web:WKWebView?
 @Published var selection:URL?
 @Published var visualID:String?
 @Published var reels:[[String:Any]]=[]
 @Published var showReels=false
 @Published var player:AVPlayer?
 @Published var videoData:Data?
 @Published var shareURL:URL?
 private let vault=Vault()
 private var cookie:String?
 private var epoch=0
 private var busy=false
 private var pending:String?
 private var foreground=true
 func hide(){foreground=false;epoch+=1;subject=nil;cookie=nil;web?.stopLoading();web=nil;visualID=nil;player?.pause();player=nil;videoData=nil;shareURL=nil;reels=[];showReels=false}
 func signIn(){guard !busy else{return};do{let flow=try LoginFlow();try vault.put("flow",String(decoding:try JSONEncoder().encode(flow),as:UTF8.self));guard let url=flow.url else{throw NativeFailure.invalid};UIApplication.shared.open(url)}catch{status="Sign-in unavailable"}}
 func receive(_ url:URL){
  if appPage(url){pending=shareID(url);validate();return}
  guard let raw=try? vault.get("flow"),let flow=try? JSONDecoder().decode(LoginFlow.self,from:Data(raw.utf8)),let code=flow.code(url) else{return}
  try? vault.remove("flow");busy=true;hide()
  Task{do{let value=try await NativeHTTP.redeem(code,flow.verifier);if try vault.get("session") != value{try? TransferStore().clear();try vault.remove("push");try vault.remove("installation")};try vault.put("session",value)}catch{status="Sign-in failed; start again"};busy=false;validate()}
 }
 func validate(){
  foreground=true;guard !busy else{return}
  epoch+=1;let e=epoch;subject=nil;cookie=nil;web=nil
  guard let c=try? vault.get("session"),validToken(c) else{status="Sign in with 420ID — wallet optional";return}
  status="Checking 420ID session"
  Task{do{
   let s=try await NativeHTTP.subject(c);guard e==epoch,foreground else{return}
   guard let s else{clear();status="Session expired — sign in";return}
   cookie=c;subject=s;status="Signed in — wallet optional"
   let config=WKWebViewConfiguration();config.websiteDataStore = .nonPersistent();config.preferences.javaScriptCanOpenWindowsAutomatically=false
   let view=WKWebView(frame:.zero,configuration:config)
   guard let hc=HTTPCookie.cookies(withResponseHeaderFields:["Set-Cookie":sbCookie+"="+c+"; Path=/; Secure; HttpOnly; SameSite=Lax"],for:URL(string:sbOrigin)!).first,hc.isSecure,hc.isHTTPOnly else{throw NativeFailure.invalid}
   await config.websiteDataStore.httpCookieStore.setCookie(hc)
   guard e==epoch,foreground else{return};web=view;view.load(URLRequest(url:URL(string:sbOrigin+"/account")!))
   if (try? TransferStore().read()) != nil{resume()}
   if let id=pending{pending=nil;openVisual(id)}
   if let t=try? vault.get("push"){registerPush(t)}
  }catch{if e==epoch{status="Offline — private content hidden"}}}
 }
 func clear(){hide();try? TransferStore().clear();try? vault.clear();UIApplication.shared.unregisterForRemoteNotifications();BGTaskScheduler.shared.cancel(taskRequestWithIdentifier:transferTaskID)}
 func signOut(){let c=try? vault.get("session"),t=try? vault.get("push"),i=try? vault.get("installation");clear();status="Signed out locally";if let c{Task{if let t,let i{_ = try? await NativeHTTP.post("/api/v1/mobile/push",cookie:c,body:["operation":"unregister","platform":"ios","token":t,"installation":i])};_ = try? await NativeHTTP.request("/420id-api/auth/logout",method:"POST",cookie:c)}}}
 func wallet(){UIApplication.shared.open(URL(string:"https://wallet.420integrated.org/")!)}
 func queue(_ url:URL,alt:String,captions:String){
  guard let s=subject else{status="Sign in first";return}
  do{
   let values=try url.resourceValues(forKeys:[.fileSizeKey,.contentTypeKey]);let mime:String
   switch url.pathExtension.lowercased(){case "png":mime="image/png";case "jpg","jpeg":mime="image/jpeg";case "webm":mime="video/webm";default:throw NativeFailure.invalid}
   let max=mime=="video/webm" ? 12582912:2097152
   guard let size=values.fileSize,size>0,size<=max else{throw NativeFailure.invalid}
   let data=try Data(contentsOf:url);let t=try Transfer(subject:s,mime:mime,alt:alt,captions:mime=="video/webm" ? captions:"",raw:data)
   try TransferStore().save(t,data);try? FileManager.default.removeItem(at:url);selection=nil;status="Private draft queued";scheduleTransfer();resume()
  }catch{status="Cannot queue: check file size, format, alt text and captions"}
 }
 func resume(){scheduleTransfer();Task{do{try await TransferEngine.shared.resume();if foreground{status="Transfer complete — view your private drafts";web?.reload()}}catch{scheduleTransfer();if foreground{status="Transfer paused — reconnect to resume"}}}}
 func discard(){try? TransferStore().clear();BGTaskScheduler.shared.cancel(taskRequestWithIdentifier:transferTaskID);status="Local media removed; server drafts can be removed in Account"}
 func showVideos(){guard let c=cookie,let s=subject else{return};let e=epoch;Task{do{guard try await NativeHTTP.subject(c)==s else{throw NativeFailure.denied};let list=try await NativeHTTP.request(visualRoot+"reels",cookie:c).array();guard e==epoch,foreground else{return};reels=list;showReels=true}catch{if e==epoch{status="Reels unavailable"}}}}
 func openVisual(_ id:String){
  guard validID(id),let c=cookie,let s=subject else{return};let e=epoch
  Task{do{
   guard try await NativeHTTP.subject(c)==s else{throw NativeFailure.denied}
   let item=try await NativeHTTP.request(visualRoot+"items/"+id,cookie:c).object()
   guard let frames=item["frames"] as? [[String:Any]],let frame=frames.first,let slot=frame["slot"] as? Int else{throw NativeFailure.invalid}
   guard e==epoch,foreground else{return};visualID=id
   if frame["mime"] as? String=="video/webm"{
    let r=try await NativeHTTP.request(visualRoot+"items/"+id+"/media/"+String(slot),cookie:c,media:true)
    guard r.status==200,r.mime=="video/webm",e==epoch,foreground else{throw NativeFailure.denied}
    videoData=r.data
   }else{status=(item["caption"] as? String ?? "Photo exposure")+" — open Account to view"}
  }catch{if e==epoch{status="Visual unavailable"}}}
 }
 func share(){
  guard let c=cookie,let s=subject,let id=visualID else{status="Open a public visual before sharing";return};let e=epoch
  Task{do{guard try await NativeHTTP.subject(c)==s else{throw NativeFailure.denied};let v=try await NativeHTTP.request(visualRoot+"items/"+id,cookie:c).object();guard e==epoch,foreground,v["id"] as? String==id,v["audience"] as? String=="public",v["state"] as? String=="published" else{throw NativeFailure.denied};shareURL=URL(string:sbOrigin+"/account#visual/"+id)}catch{if e==epoch{status="Only verified public visuals can be shared"}}}
 }
 func enablePush(){guard subject != nil else{return};Task{do{guard try await UNUserNotificationCenter.current().requestAuthorization(options:[.alert,.badge,.sound]) else{status="Notification permission denied";return};UIApplication.shared.registerForRemoteNotifications()}catch{status="Push permission unavailable"}}}
 func registerPush(_ t:String){
  guard let c=cookie,let s=subject,t.range(of:"^[0-9a-f]{32,256}$",options:.regularExpression) != nil else{return}
  let e=epoch
  Task{do{guard try await NativeHTTP.subject(c)==s else{throw NativeFailure.denied};let i=(try vault.get("installation")) ?? UUID().uuidString.lowercased();try vault.put("installation",i)
   let r=try await NativeHTTP.post("/api/v1/mobile/push",cookie:c,body:["operation":"register","platform":"ios","installation":i,"token":t]).object();guard r["status"] as? String=="registered",e==epoch,foreground,try vault.get("session")==c else{throw NativeFailure.denied};try vault.put("push",t);status="Push enabled"
  }catch{if e==epoch{status="Push unavailable or account consent required"}}}
 }
 func disablePush(){let t=try? vault.get("push"),i=try? vault.get("installation"),c=cookie;try? vault.remove("push");UIApplication.shared.unregisterForRemoteNotifications();status="Push disabled locally";if let c,let t,let i{Task{_ = try? await NativeHTTP.post("/api/v1/mobile/push",cookie:c,body:["operation":"unregister","platform":"ios","installation":i,"token":t])}}}
}
struct AccountWeb:UIViewRepresentable{
 let web:WKWebView;let signIn:()->Void
 func makeCoordinator()->Coordinator{Coordinator(signIn)}
 func makeUIView(context:Context)->WKWebView{web.navigationDelegate=context.coordinator;return web}
 func updateUIView(_ uiView:WKWebView,context:Context){}
 final class Coordinator:NSObject,WKNavigationDelegate{
  let signIn:()->Void;init(_ f:@escaping()->Void){signIn=f}
  func webView(_ webView:WKWebView,decidePolicyFor a:WKNavigationAction,decisionHandler:@escaping(WKNavigationActionPolicy)->Void){
   guard let url=a.request.url,a.targetFrame?.isMainFrame==true else{decisionHandler(.cancel);return}
   if url.absoluteString==sbOrigin+"/420id-api/auth/start",a.navigationType == .linkActivated{signIn();decisionHandler(.cancel);return}
   if appPage(url){decisionHandler(.allow);return}
   if a.navigationType == .linkActivated,url.absoluteString=="https://auth.420integrated.org/wallet-setup"{UIApplication.shared.open(url)}
   decisionHandler(.cancel)
  }
 }
}
// WebM is the canonical server rendition. WebKit uses the OS media engine;
// AVPlayer does not support the required WebM container on all supported iOS versions.
struct WebMPlayback:UIViewRepresentable{
 let data:Data
 func makeUIView(context:Context)->WKWebView{
  let config=WKWebViewConfiguration();config.websiteDataStore = .nonPersistent();config.allowsInlineMediaPlayback=true
  let view=WKWebView(frame:.zero,configuration:config)
  view.load(data,mimeType:"video/webm",characterEncodingName:"",baseURL:URL(string:"about:blank")!)
  return view
 }
 func updateUIView(_ view:WKWebView,context:Context){}
}
struct ShareSheet:UIViewControllerRepresentable{
 let url:URL
 func makeUIViewController(context:Context)->UIActivityViewController{UIActivityViewController(activityItems:[url],applicationActivities:nil)}
 func updateUIViewController(_ c:UIActivityViewController,context:Context){}
}
struct CameraPicker:UIViewControllerRepresentable{
 let completion:(UIImage?)->Void
 func makeCoordinator()->Coordinator{Coordinator(completion)}
 func makeUIViewController(context:Context)->UIImagePickerController{let c=UIImagePickerController();c.sourceType = .camera;c.delegate=context.coordinator;return c}
 func updateUIViewController(_ c:UIImagePickerController,context:Context){}
 final class Coordinator:NSObject,UIImagePickerControllerDelegate,UINavigationControllerDelegate{
  let completion:(UIImage?)->Void;init(_ f:@escaping(UIImage?)->Void){completion=f}
  func imagePickerControllerDidCancel(_ picker:UIImagePickerController){completion(nil)}
  func imagePickerController(_ picker:UIImagePickerController,didFinishPickingMediaWithInfo info:[UIImagePickerController.InfoKey:Any]){completion(info[.originalImage] as? UIImage)}
 }
}
struct Workspace:View{
 @ObservedObject var model:WorkspaceModel
 @State private var pick:PhotosPickerItem?
 @State private var camera=false
 @State private var importFile=false
 @State private var alt=""
 @State private var captions=""
 @State private var showShare=false
 @State private var mediaURL:URL?
 @State private var showMedia=false
 var body:some View{
  VStack(alignment:.leading,spacing:8){
   Text("ShutterBud").font(.largeTitle.bold()).accessibilityAddTraits(.isHeader)
   Text(model.status).accessibilityIdentifier("status")
   ScrollView(.horizontal){HStack{Button("Sign in",action:model.signIn);Button("Reconnect",action:model.validate);Button("Sign out",action:model.signOut);Button("Wallet",action:model.wallet)}.buttonStyle(.bordered)}
   if model.subject != nil{
    ScrollView(.horizontal){HStack{
     PhotosPicker("Photo library",selection:$pick,matching:.images)
     Button("Camera"){if UIImagePickerController.isSourceTypeAvailable(.camera){camera=true}else{model.status="Camera unavailable"}}
     Button("Import WebM / image"){importFile=true}
     Button("Resume transfer",action:model.resume)
     Button("Discard local",action:model.discard)
     Button("Reels",action:model.showVideos)
     Button("Share",action:model.share)
     Button("Enable push",action:model.enablePush)
     Button("Disable push",action:model.disablePush)
    }.buttonStyle(.bordered)}
    if mediaURL != nil{
     TextField("Alternative text (required)",text:$alt).textFieldStyle(.roundedBorder)
     if mediaURL?.pathExtension=="webm"{TextField("WebVTT captions",text:$captions,axis:.vertical).textFieldStyle(.roundedBorder)}
     Button("Upload private draft"){if let u=mediaURL{model.queue(u,alt:alt,captions:captions);if !FileManager.default.fileExists(atPath:u.path){mediaURL=nil;alt="";captions=""}}}.buttonStyle(.borderedProminent)
     Button("Cancel selection"){if let u=mediaURL{try? FileManager.default.removeItem(at:u)};mediaURL=nil}
    }
    if let w=model.web{AccountWeb(web:w,signIn:model.signIn).id(ObjectIdentifier(w))}
   }else{Spacer();Text("Private content is shown only after current 420ID verification.").font(.body);Spacer()}
  }.padding().onChange(of:pick){item in
   guard let item else{return};Task{do{guard let raw=try await item.loadTransferable(type:Data.self),raw.count<=2097152,let kind=item.supportedContentTypes.first(where:{$0.conforms(to:.jpeg)||$0.conforms(to:.png)}) else{throw NativeFailure.invalid};try select(raw,ext:kind.conforms(to:.png) ? "png":"jpg")}catch{model.status="Select PNG or JPEG, up to 2 MiB"}}
  }.sheet(isPresented:$camera){CameraPicker{image in camera=false;guard let image else{return};do{let maxDimension=max(image.size.width,image.size.height);let scale=min(1,1600/maxDimension);let size=CGSize(width:image.size.width*scale,height:image.size.height*scale);let rendered=UIGraphicsImageRenderer(size:size,format:UIGraphicsImageRendererFormat.default()).image{_ in image.draw(in:CGRect(origin:.zero,size:size))};guard let d=rendered.jpegData(compressionQuality:0.75),d.count<=2097152 else{throw NativeFailure.invalid};try select(d,ext:"jpg")}catch{model.status="Camera image too large"}}}
  .fileImporter(isPresented:$importFile,allowedContentTypes:[.jpeg,.png,UTType(filenameExtension:"webm") ?? .movie]){result in do{let u=try result.get();let access=u.startAccessingSecurityScopedResource();defer{if access{u.stopAccessingSecurityScopedResource()}};let ext=u.pathExtension.lowercased();let size=try u.resourceValues(forKeys:[.fileSizeKey]).fileSize ?? 0;guard ["jpg","jpeg","png","webm"].contains(ext),size>0,size<=(ext=="webm" ? 12582912:2097152) else{throw NativeFailure.invalid};try select(Data(contentsOf:u),ext:ext)}catch{model.status="Unsupported or oversized media"}}
  .sheet(isPresented:$model.showReels){NavigationStack{List(model.reels.indices,id:\.self){i in Button(model.reels[i]["caption"] as? String ?? "Reel"){if let id=model.reels[i]["id"] as? String{model.showReels=false;model.openVisual(id)}}}.navigationTitle("Reels")}}
  .onChange(of:model.videoData){v in showMedia=v != nil}.sheet(isPresented:$showMedia,onDismiss:{model.videoData=nil}){if let d=model.videoData{VStack{Text("Reel").font(.headline);WebMPlayback(data:d).accessibilityLabel("Reel video");Button("Close"){showMedia=false}}}}
  .onChange(of:model.shareURL){v in showShare=v != nil}.sheet(isPresented:$showShare,onDismiss:{model.shareURL=nil}){if let u=model.shareURL{ShareSheet(url:u)}}
  .onChange(of:model.subject){s in if s==nil{if let u=mediaURL{try? FileManager.default.removeItem(at:u)};mediaURL=nil;alt="";captions=""}}
 }
 private func select(_ data:Data,ext:String)throws{
  guard model.subject != nil,["jpg","jpeg","png","webm"].contains(ext),data.count>0,data.count<=(ext=="webm" ? 12582912:2097152) else{throw NativeFailure.invalid}
  if let old=mediaURL{try? FileManager.default.removeItem(at:old)}
  let u=FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString).appendingPathExtension(ext)
  try data.write(to:u,options:[.atomic,.completeFileProtection]);mediaURL=u
 }
}
