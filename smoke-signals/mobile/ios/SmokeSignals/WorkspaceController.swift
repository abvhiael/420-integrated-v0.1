import UIKit
import WebKit
import AuthenticationServices
import UserNotifications

private let charcoal=UIColor(red:25/255,green:26/255,blue:22/255,alpha:1)
private let cream=UIColor(red:234/255,green:220/255,blue:197/255,alpha:1)
private let sage=UIColor(red:182/255,green:199/255,blue:126/255,alpha:1)
final class WorkspaceController:UIViewController,WKNavigationDelegate,WKUIDelegate,WKScriptMessageHandlerWithReply,ASWebAuthenticationPresentationContextProviding{
 let vault=Vault()
 private(set) var web:WKWebView!
 private let status=UILabel()
 private var destination=URL(string:ssOrigin+"/index.html#/home")!
 private var auth:ASWebAuthenticationSession?
 private var subject:String?
 private var cookieValue:String?
 private var epoch=0
 private var foreground=false
 private var verifiedForDisplay=false
 private var lastPushRenew=Date.distantPast
 private var ready=false
 private var opening=false
 private var pushRequested=false
 private var pushToken:String?
 var pushEnabled:Bool{(try? vault.get("push")) != nil && (try? vault.get("session")) != nil}
 private let cover=UIView()
 override func viewDidLoad(){
  super.viewDidLoad();view.backgroundColor=charcoal;view.accessibilityIdentifier="workspace"
  let config=WKWebViewConfiguration();config.websiteDataStore = .nonPersistent();config.preferences.javaScriptCanOpenWindowsAutomatically=false
  config.defaultWebpagePreferences.allowsContentJavaScript=true
  config.userContentController.addScriptMessageHandler(self,contentWorld:.page,name:"smokeNative")
  web=WKWebView(frame:.zero,configuration:config);web.navigationDelegate=self;web.uiDelegate=self;web.isOpaque=false;web.backgroundColor=charcoal;web.scrollView.backgroundColor=charcoal;web.isHidden=true
  let logo=UIImageView(image:UIImage(named:"Brand"));logo.contentMode = .scaleAspectFit;logo.accessibilityLabel="SmokeSignals";logo.isAccessibilityElement=true
  logo.widthAnchor.constraint(equalToConstant:64).isActive=true;logo.heightAnchor.constraint(equalToConstant:64).isActive=true
  status.text="Connecting to SmokeSignals";status.textColor=cream;status.numberOfLines=0;status.font=UIFont.preferredFont(forTextStyle:.subheadline);status.adjustsFontForContentSizeCategory=true;status.accessibilityIdentifier="connection-status"
  let header=UIStackView(arrangedSubviews:[logo,status]);header.axis = .horizontal;header.alignment = .center;header.spacing=8
  let tabs=UIStackView();tabs.axis = .horizontal;tabs.distribution = .fillEqually
  for (label,path) in [("Home","/index.html#/home"),("Explore","/index.html#/explore"),("Compose","/signals.html#/new"),("Alerts","/index.html#/alerts"),("Account","/account.html#/me")]{
   tabs.addArrangedSubview(button(label){[weak self] in self?.navigate(URL(string:ssOrigin+path)!)})
  }
  let actions=UIStackView();actions.axis = .horizontal;actions.distribution = .fillEqually
  actions.addArrangedSubview(button("Sign in"){[weak self] in self?.signIn()})
  actions.addArrangedSubview(button("Share"){[weak self] in self?.share()})
  actions.addArrangedSubview(button("Wallet"){[weak self] in self?.external(URL(string:"https://auth.420integrated.org/wallet-setup")!)})
  actions.addArrangedSubview(button("More"){[weak self] in self?.more()})
  let stack=UIStackView(arrangedSubviews:[header,tabs,actions,web]);stack.axis = .vertical;stack.spacing=4;stack.translatesAutoresizingMaskIntoConstraints=false
  view.addSubview(stack)
  NSLayoutConstraint.activate([stack.topAnchor.constraint(equalTo:view.safeAreaLayoutGuide.topAnchor),stack.leadingAnchor.constraint(equalTo:view.safeAreaLayoutGuide.leadingAnchor,constant:6),stack.trailingAnchor.constraint(equalTo:view.safeAreaLayoutGuide.trailingAnchor,constant:-6),stack.bottomAnchor.constraint(equalTo:view.keyboardLayoutGuide.topAnchor)])
  cover.backgroundColor=charcoal;cover.isUserInteractionEnabled=true;cover.translatesAutoresizingMaskIntoConstraints=false;view.addSubview(cover);NSLayoutConstraint.activate([cover.topAnchor.constraint(equalTo:view.topAnchor),cover.bottomAnchor.constraint(equalTo:view.bottomAnchor),cover.leadingAnchor.constraint(equalTo:view.leadingAnchor),cover.trailingAnchor.constraint(equalTo:view.trailingAnchor)]);cover.isHidden=true
  Task { [weak self] in
   guard let self else{return}
   if let stored=try? self.vault.get("session"),validToken(stored){await self.installCookie(stored)}
   self.ready=true;self.revalidate()
  }
 }
 private func button(_ title:String,_ action:@escaping()->Void)->UIButton{
  var config=UIButton.Configuration.filled();config.title=title;config.baseForegroundColor=cream;config.baseBackgroundColor=UIColor(red:37/255,green:38/255,blue:31/255,alpha:1);config.contentInsets=NSDirectionalEdgeInsets(top:6,leading:2,bottom:6,trailing:2)
  let b=UIButton(configuration:config,primaryAction:UIAction{_ in action()});b.titleLabel?.adjustsFontForContentSizeCategory=true;b.titleLabel?.adjustsFontSizeToFitWidth=true;b.titleLabel?.minimumScaleFactor=0.75;b.heightAnchor.constraint(greaterThanOrEqualToConstant:48).isActive=true;b.accessibilityIdentifier=title.lowercased().replacingOccurrences(of:" ",with:"-");return b
 }
 func activate(){foreground=true;cover.isHidden=true;revalidate()}
 func suspend(){foreground=false;verifiedForDisplay=false;epoch+=1;subject=nil;cover.isHidden=false;web.isHidden=true}
 private func navigate(_ url:URL){guard appPage(url) else{return};destination=url;if foreground&&ready&&verifiedForDisplay && !opening{web.load(URLRequest(url:url,cachePolicy:.reloadIgnoringLocalCacheData))}}
 @discardableResult func receive(_ url:URL)->Bool{
  if appPage(url){navigate(url);return true}
  // ASWebAuthenticationSession owns the authorization callback. A separately
  // delivered custom-scheme URL must not be allowed to create a session.
  return false
 }
 private func external(_ url:URL){guard let c=URLComponents(url:url,resolvingAgainstBaseURL:false),c.scheme=="https",c.host != nil,c.user==nil,c.password==nil else{return};UIApplication.shared.open(url)}
 func presentationAnchor(for session:ASWebAuthenticationSession)->ASPresentationAnchor{view.window ?? ASPresentationAnchor()}
 private func signIn(){
  guard auth==nil,!opening,let flow=try? LoginFlow(),let url=flow.url else{return}
  guard let data=try? JSONEncoder().encode(flow),let raw=String(data:data,encoding:.utf8),(try? vault.put("flow",raw)) != nil else{status.text="Protected sign-in unavailable";return}
  let session=ASWebAuthenticationSession(url:url,callbackURLScheme:ssScheme){[weak self] result,error in
   DispatchQueue.main.async{
    guard let self else{return};self.auth=nil;try? self.vault.remove("flow")
    guard error==nil,let result,let code=flow.code(result) else{self.status.text="Sign-in cancelled or rejected";return}
    self.opening=true;self.web.isHidden=true;self.epoch+=1
    Task {
     do{
      let c=try await NativeHTTP.redeem(code,flow.verifier)
      try self.vault.remove("pending");try self.vault.remove("draft");try self.vault.remove("push");try self.vault.remove("installation");try self.vault.put("session",c)
      await self.installCookie(c);self.destination=URL(string:ssOrigin+"/account.html#/me")!;self.opening=false;self.revalidate()
     }catch{self.opening=false;self.status.text="Sign-in could not be completed";self.revalidate()}
    }
   }
  };session.presentationContextProvider=self;session.prefersEphemeralWebBrowserSession=true;auth=session
  if !session.start(){auth=nil;try? vault.remove("flow");status.text="System browser unavailable"}
 }
 private func installCookie(_ value:String)async{
  guard validToken(value),let url=URL(string:ssOrigin),let cookie=HTTPCookie.cookies(withResponseHeaderFields:["Set-Cookie":ssCookie+"="+value+"; Path=/; Secure; HttpOnly; SameSite=Lax"],for:url).first,cookie.isHTTPOnly,cookie.isSecure else{return}
  await web.configuration.websiteDataStore.httpCookieStore.setCookie(cookie)
 }
 private func cookie()async->String?{
  let cookies=await web.configuration.websiteDataStore.httpCookieStore.allCookies()
  let matches=cookies.filter{$0.name==ssCookie&&$0.domain==ssHost&&$0.path=="/"&&$0.isSecure&&$0.isHTTPOnly}
  guard matches.count==1,let c=matches.first,validToken(c.value) else{return nil};return c.value
 }
 private func revalidate(){
  guard foreground,ready,!opening,auth==nil else{return}
  epoch+=1;let ticket=epoch;verifiedForDisplay=false;subject=nil;web.isHidden=true;status.text="Checking 420ID"
  Task{
   let c=await cookie();guard foreground,ticket==epoch else{return}
   guard let c else{await eraseLocal();guard foreground,ticket==epoch else{return};status.text="Guest browsing · wallet optional";verifiedForDisplay=true;navigate(destination);return}
   do{
    let verified=try await NativeHTTP.subject(c);guard foreground,ticket==epoch else{return}
    guard let s=verified else{await eraseLocal();status.text="Session expired · sign in";verifiedForDisplay=true;navigate(URL(string:ssOrigin+"/account.html#/me")!);return}
    try vault.put("session",c);cookieValue=c;subject=s;status.text="Signed in · wallet optional";verifiedForDisplay=true;navigate(destination);renewPush(c)
   }catch{if foreground&&ticket==epoch{status.text="Offline · private data hidden. Retry when connected."}}
  }
 }
 private func eraseLocal()async{
  subject=nil;cookieValue=nil;pushToken=nil;pushRequested=false
  for k in ["session","flow","pending","draft","push"]{try? vault.remove(k)}
  for c in await web.configuration.websiteDataStore.httpCookieStore.allCookies() where c.name==ssCookie{await web.configuration.websiteDataStore.httpCookieStore.delete(c)}
  UIApplication.shared.unregisterForRemoteNotifications();UNUserNotificationCenter.current().removeAllDeliveredNotifications()
 }
 func webView(_ webView:WKWebView,decidePolicyFor action:WKNavigationAction,decisionHandler:@escaping(WKNavigationActionPolicy)->Void){
  guard let url=action.request.url else{decisionHandler(.cancel);return}
  if action.targetFrame?.isMainFrame==false{decisionHandler(.cancel);return}
  if url.absoluteString==ssOrigin+"/420id-api/auth/start"{decisionHandler(.cancel);if action.navigationType == .linkActivated{signIn()};return}
  if appPage(url),action.targetFrame != nil{destination=url;decisionHandler(.allow);return}
  decisionHandler(.cancel)
  if action.navigationType == .linkActivated{external(url)}
 }
 func webView(_ webView:WKWebView,didFinish navigation:WKNavigation!){if foreground,verifiedForDisplay,!opening,let url=webView.url,appPage(url){webView.isHidden=false;destination=url}}
 func webView(_ webView:WKWebView,didFailProvisionalNavigation navigation:WKNavigation!,withError error:Error){webView.isHidden=true;status.text="Service unavailable · reconnect to recover"}
 func webView(_ webView:WKWebView,didFail navigation:WKNavigation!,withError error:Error){webView.isHidden=true;status.text="Service unavailable · reconnect to recover"}
 func webViewWebContentProcessDidTerminate(_ webView:WKWebView){webView.isHidden=true;revalidate()}
 func webView(_ webView:WKWebView,runJavaScriptAlertPanelWithMessage message:String,initiatedByFrame frame:WKFrameInfo,completionHandler:@escaping()->Void){
  guard frame.isMainFrame,frame.securityOrigin.host==ssHost,frame.securityOrigin.protocol=="https" else{completionHandler();return}
  let a=UIAlertController(title:"SmokeSignals",message:String(message.prefix(512)),preferredStyle:.alert);a.addAction(UIAlertAction(title:"OK",style:.default){_ in completionHandler()});present(a,animated:true)
 }
 func webView(_ webView:WKWebView,runJavaScriptConfirmPanelWithMessage message:String,initiatedByFrame frame:WKFrameInfo,completionHandler:@escaping(Bool)->Void){
  guard frame.isMainFrame,frame.securityOrigin.host==ssHost,frame.securityOrigin.protocol=="https",foreground else{completionHandler(false);return}
  let a=UIAlertController(title:"SmokeSignals",message:String(message.prefix(512)),preferredStyle:.alert);a.addAction(UIAlertAction(title:"Cancel",style:.cancel){_ in completionHandler(false)});a.addAction(UIAlertAction(title:"Confirm",style:.default){_ in completionHandler(true)});present(a,animated:true)
 }
 func webView(_ webView:WKWebView,requestMediaCapturePermissionFor origin:WKSecurityOrigin,initiatedByFrame frame:WKFrameInfo,type:WKMediaCaptureType,decisionHandler:@escaping(WKPermissionDecision)->Void){decisionHandler(.deny)}
 func userContentController(_ userContentController:WKUserContentController,didReceive message:WKScriptMessage,replyHandler:@escaping(Any?,String?)->Void){
  let origin=message.frameInfo.securityOrigin
  guard foreground,!opening,message.frameInfo.isMainFrame,origin.protocol=="https",origin.host==ssHost,origin.port==0 || origin.port==443,let url=web.url,appPage(url),let current=subject,let j=message.body as? [String:Any],let id=j["id"] as? String,validID(id),let op=j["op"] as? String else{replyHandler(nil,"Denied");return}
  let key=op.hasPrefix("draft-") ? "draft":"pending"
  do{
   var out:[String:Any]=["id":id,"ok":true]
   switch op{
   case "pending-get","draft-get":
    if let raw=try vault.get(key),let saved=try JSONSerialization.jsonObject(with:Data(raw.utf8)) as? [String:Any],saved["subject"] as? String==current,let expires=saved["expires"] as? Double,expires>Date().timeIntervalSince1970,let value=saved["value"] as? String{out["value"]=value}else{try vault.remove(key)}
   case "pending-set","draft-set":
    guard let v=j["value"] as? String,v.utf8.count<=24000 else{throw NativeFailure.invalid}
    let raw=try JSONSerialization.data(withJSONObject:["subject":current,"expires":Date().timeIntervalSince1970+86400,"value":v]);try vault.put(key,String(decoding:raw,as:UTF8.self))
   case "pending-clear","draft-clear":try vault.remove(key)
   default:throw NativeFailure.invalid
   };replyHandler(out,nil)
  }catch{replyHandler(["id":id,"ok":false],nil)}
 }
 private func share(){
  guard let url=web.url else{return}
  if url.absoluteString==ssOrigin+"/"||url.absoluteString==ssOrigin+"/index.html#/home"{shareURL(URL(string:ssOrigin+"/")!);return}
  guard let id=shareID(url) else{status.text="Only public signal links can be shared";return}
  let ticket=epoch;Task{let allowed=(try? await NativeHTTP.publiclyShareable(id))==true;guard foreground,ticket==epoch else{return};if allowed{shareURL(URL(string:ssOrigin+"/signals.html#/signal/"+id)!)}else{status.text="Public sharing could not be verified"}}
 }
 private func shareURL(_ url:URL){
  let a=UIActivityViewController(activityItems:[url],applicationActivities:nil);a.popoverPresentationController?.sourceView=view;a.popoverPresentationController?.sourceRect=CGRect(x:view.bounds.midX,y:100,width:1,height:1);present(a,animated:true)
 }
 private func more(){
  let a=UIAlertController(title:"SmokeSignals",message:nil,preferredStyle:.actionSheet)
  for (label,fn) in [("Reconnect",{self.revalidate()}),("Enable push notifications",{self.enablePush()}),("Disable push notifications",{self.disablePush()}),("Sign out",{self.signOut()})]{a.addAction(UIAlertAction(title:label,style:.default){_ in fn()})}
  a.addAction(UIAlertAction(title:"Cancel",style:.cancel));a.popoverPresentationController?.sourceView=view;a.popoverPresentationController?.sourceRect=CGRect(x:view.bounds.midX,y:100,width:1,height:1);present(a,animated:true)
 }
 private func installation()throws->String{if let v=try vault.get("installation"),validID(v){return v};let v=UUID().uuidString.lowercased();try vault.put("installation",v);return v}
 private func register(_ cookie:String,_ op:String,_ token:String)async throws->Bool{
  let r=try await NativeHTTP.request("/api/v1/mobile/push",method:"POST",cookie:cookie,body:["operation":op,"platform":"ios","installation":try installation(),"token":token]);return r.status==200&&r.json["status"] as? String==(op=="register" ? "registered":"unregistered")
 }
 private func renewPush(_ c:String){
  if pushRequested,let t=pushToken{registeredToken(t);return}
  guard let t=try? vault.get("push"),Date().timeIntervalSince(lastPushRenew)>3600 else{return}
  lastPushRenew=Date()
  Task{let settings=await UNUserNotificationCenter.current().notificationSettings();guard cookieValue==c,foreground else{return};if settings.authorizationStatus != .authorized && settings.authorizationStatus != .provisional{disablePush();return};if (try? await register(c,"register",t)) != true {status.text="Push renewal unavailable"}}
 }
 private func enablePush(){
  guard subject != nil else{status.text="Sign in first";return}
  pushRequested=true
  Task{let allowed=(try? await UNUserNotificationCenter.current().requestAuthorization(options:[.alert,.sound,.badge]))==true;if allowed&&pushRequested{UIApplication.shared.registerForRemoteNotifications()}else{pushRequested=false;status.text="Notification permission denied"}}
 }
 func registeredToken(_ token:String){
  guard pushRequested else{return};pushToken=token;guard subject != nil,let c=cookieValue else{return};pushRequested=false
  let ticket=epoch;Task{let ok=(try? await register(c,"register",token))==true;guard ticket==epoch,foreground else{return};if ok{try? vault.put("push",token);pushToken=token};status.text=ok ? "Push registered":"Push registration unavailable"}
 }
 func pushFailed(){pushRequested=false;status.text="Push provider unavailable"}
 private func disablePush(){
  let token=(try? vault.get("push"));let c=cookieValue;pushRequested=false;try? vault.remove("push");UIApplication.shared.unregisterForRemoteNotifications();UNUserNotificationCenter.current().removeAllDeliveredNotifications()
  Task{var ok=false;if let c,let token{ok=(try? await register(c,"unregister",token))==true};status.text=ok ? "Push unregistered":"Push disabled locally; remote removal unconfirmed"}
 }
 private func signOut(){
  let c=cookieValue;let token=try? vault.get("push");epoch+=1;verifiedForDisplay=false;web.isHidden=true
  Task{if let c{if let token{_ = try? await register(c,"unregister",token)};_ = try? await NativeHTTP.request("/420id-api/auth/logout",method:"POST",cookie:c)};await eraseLocal();status.text="Signed out locally";verifiedForDisplay=true;navigate(URL(string:ssOrigin+"/account.html#/me")!)}
 }
}
