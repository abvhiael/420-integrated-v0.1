import SwiftUI
import UIKit
import WebKit
import UserNotifications
import BackgroundTasks

final class AppDelegate:NSObject,UIApplicationDelegate,UNUserNotificationCenterDelegate{
 func application(_ application:UIApplication,didFinishLaunchingWithOptions launchOptions:[UIApplication.LaunchOptionsKey:Any]?=nil)->Bool{
  UNUserNotificationCenter.current().delegate=self
  BGTaskScheduler.shared.register(forTaskWithIdentifier:transferTaskID,using:nil){task in
   guard let work=task as? BGProcessingTask else{task.setTaskCompleted(success:false);return}
   let run=Task{do{try await TransferEngine.shared.resume();work.setTaskCompleted(success:true)}catch{scheduleTransfer();work.setTaskCompleted(success:false)}}
   work.expirationHandler={run.cancel()}
  }
  return true
 }
 func application(_ application:UIApplication,didRegisterForRemoteNotificationsWithDeviceToken data:Data){
  NotificationCenter.default.post(name:.init("SBPushToken"),object:data.map{String(format:"%02x",$0)}.joined())
 }
 func application(_ application:UIApplication,didFailToRegisterForRemoteNotificationsWithError error:Error){NotificationCenter.default.post(name:.init("SBPushError"),object:nil)}
 func userNotificationCenter(_ center:UNUserNotificationCenter,willPresent notification:UNNotification,withCompletionHandler completionHandler:@escaping(UNNotificationPresentationOptions)->Void){
  completionHandler(validPushHint(notification.request.content.userInfo) && (try? Vault().get("push")) != nil ? [.banner]:[])
 }
 func userNotificationCenter(_ center:UNUserNotificationCenter,didReceive response:UNNotificationResponse,withCompletionHandler completionHandler:@escaping()->Void){if validPushHint(response.notification.request.content.userInfo){NotificationCenter.default.post(name:.init("SBRefresh"),object:nil)};completionHandler()}
}
@main struct ShutterBudApp:App{
 @UIApplicationDelegateAdaptor(AppDelegate.self) var delegate
 @StateObject private var model=WorkspaceModel()
 @Environment(\.scenePhase) var phase
 var body:some Scene{WindowGroup{Workspace(model:model).onOpenURL{model.receive($0)}.onChange(of:phase){p in if p == .active{model.validate()}else{model.hide();scheduleTransfer()}}.onAppear{model.validate()}.onReceive(NotificationCenter.default.publisher(for:.init("SBPushToken"))){if let t=$0.object as? String{model.registerPush(t)}}.onReceive(NotificationCenter.default.publisher(for:.init("SBPushError"))){_ in model.status="Push provider unavailable"}.onReceive(NotificationCenter.default.publisher(for:.init("SBRefresh"))){_ in model.validate()}}}
}
