import UIKit
import UserNotifications

@main
final class AppDelegate:UIResponder,UIApplicationDelegate,UNUserNotificationCenterDelegate{
 var window:UIWindow?
 private var workspace:WorkspaceController?
 func application(_ application:UIApplication,didFinishLaunchingWithOptions launchOptions:[UIApplication.LaunchOptionsKey:Any]?=nil)->Bool{
  let controller=WorkspaceController();workspace=controller
  let w=UIWindow(frame:UIScreen.main.bounds);w.rootViewController=controller;window=w;w.makeKeyAndVisible()
  UNUserNotificationCenter.current().delegate=self
  return true
 }
 func applicationDidBecomeActive(_ application:UIApplication){workspace?.activate()}
 func applicationWillResignActive(_ application:UIApplication){workspace?.suspend()}
 func application(_ app:UIApplication,open url:URL,options:[UIApplication.OpenURLOptionsKey:Any]=[:])->Bool{workspace?.receive(url) ?? false}
 func application(_ application:UIApplication,continue userActivity:NSUserActivity,restorationHandler:@escaping([UIUserActivityRestoring]?)->Void)->Bool{
  guard userActivity.activityType==NSUserActivityTypeBrowsingWeb,let url=userActivity.webpageURL else{return false};return workspace?.receive(url) ?? false
 }
 func application(_ application:UIApplication,didRegisterForRemoteNotificationsWithDeviceToken token:Data){workspace?.registeredToken(token.map{String(format:"%02x",$0)}.joined())}
 func application(_ application:UIApplication,didFailToRegisterForRemoteNotificationsWithError error:Error){workspace?.pushFailed()}
 func userNotificationCenter(_ center:UNUserNotificationCenter,willPresent notification:UNNotification,withCompletionHandler completionHandler:@escaping(UNNotificationPresentationOptions)->Void){
  completionHandler(validPushHint(notification.request.content.userInfo)&&workspace?.pushEnabled==true ? [.banner] : [])
 }
 func userNotificationCenter(_ center:UNUserNotificationCenter,didReceive response:UNNotificationResponse,withCompletionHandler completionHandler:@escaping()->Void){
  if validPushHint(response.notification.request.content.userInfo)&&workspace?.pushEnabled==true{_ = workspace?.receive(URL(string:ssOrigin+"/index.html#/alerts")!)};completionHandler()
 }
}
