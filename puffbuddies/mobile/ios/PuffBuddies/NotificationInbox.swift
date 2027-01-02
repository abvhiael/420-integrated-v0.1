import SwiftUI
@MainActor
struct PBNotificationInbox:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    @State private var prefs:[String:Bool]=[:]
    var body:some View{
        Form{
            Section("\(model.notices.filter{!$0.flag("read")}.count) unread"){
                Button("Refresh"){Task{await model.navigate("notifications")}}
                ForEach(model.notices.indices,id:\.self){i in
                    let n=model.notices[i]
                    Button((n.flag("read") ? "":"Unread — ")+n.str("label")){Task{await model.openNotice(n.str("notificationId"))}}
                }
            }
            Section("Private notification preferences"){
                ForEach(["matches","messages","account","safety"],id:\.self){k in Toggle(k.capitalized,isOn:Binding(get:{prefs[k] ?? model.noticePreferences.flag(k)},set:{prefs[k]=$0}))}
                Button("Save preferences"){let values=Dictionary(uniqueKeysWithValues:["matches","messages","account","safety"].map{($0,prefs[$0] ?? model.noticePreferences.flag($0))});Task{await model.saveNotices(values)}}
            }
        }
    }
}
