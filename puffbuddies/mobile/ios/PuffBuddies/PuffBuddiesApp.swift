import SwiftUI
import PhotosUI
import UniformTypeIdentifiers
import UIKit

@main
@MainActor
struct PuffBuddiesApp: App {
    @StateObject private var model=PuffBuddiesNativeBridge()
    @Environment(\.scenePhase) private var phase
    var body:some Scene {
        WindowGroup {
            PBHome(model:model)
                .onChange(of:phase,initial:true){_,p in
                    if p == .active{Task{await model.resume()}}else{model.suspend()}
                }
                .onOpenURL{url in Task{await model.link(url)}}
        }
    }
}
@MainActor
struct PBHome:View {
    @ObservedObject var model:PuffBuddiesNativeBridge
    private let labels=[("entry","Home","house"),("profile","Profile","person.crop.circle"),("discovery","Discover","sparkles"),("matches","Matches","heart"),("messages","Messages","bubble.left.and.bubble.right"),("notifications","Activity","bell"),("safety","Safety","shield"),("settings","Settings","gearshape"),("premium","Membership","star")]
    var body:some View {
        VStack(spacing:0){
            HStack{Image("PuffBuddiesLogo").resizable().scaledToFit().frame(width:44,height:44).accessibilityHidden(true);Text("PuffBuddies").font(.title2.bold());Spacer()}
                .padding().background(Color(red:0.16,green:0.36,blue:0.26)).foregroundStyle(.white)
            if model.foreground{
                ScrollView(.horizontal,showsIndicators:false){
                    HStack{
                        ForEach(labels.filter{model.allowed($0.0)},id:\.0){entry in
                            Button{Task{await model.navigate(entry.0)}}label:{
                                Label(entry.1,systemImage:entry.2).padding(10).background(model.route==entry.0 ? Color.green.opacity(0.2):Color.clear).clipShape(RoundedRectangle(cornerRadius:12))
                            }.accessibilityIdentifier("nav-"+entry.0)
                        }
                    }.padding(.horizontal)
                }
                if !model.status.isEmpty{Text(model.status).font(.subheadline).padding(8).accessibilityIdentifier("status").accessibilityAddTraits(.updatesFrequently)}
                screen.id(model.route+"-"+String(model.revision))
                    .disabled(model.busy)
            }else{Spacer();Text("Private view cleared.").accessibilityIdentifier("private-cleared");Spacer()}
        }.tint(Color(red:0.16,green:0.36,blue:0.26))
    }
    @ViewBuilder private var screen:some View{
        switch model.route{
        case "profile":PBProfile(model:model)
        case "discovery","matches":PBCards(model:model,matched:model.route=="matches")
        case "messages":PBMessages(model:model)
        case "notifications":PBNotificationInbox(model:model)
        case "settings":PBSettings(model:model)
        case "premium":PBMembership(model:model)
        case "safety":Form{Section("Your boundaries"){Text("Choose a person from discovery or matches to block or report. Unmatch is available for mutual connections.");Button("Matches"){Task{await model.navigate("matches")}}.disabled(!model.active)}}
        default:PBEntry(model:model)
        }
    }
}
@MainActor
struct PBEntry:View {
    @ObservedObject var model:PuffBuddiesNativeBridge
    @State private var address=""
    @State private var kind="eoa"
    @State private var signature=""
    @Environment(\.openURL) private var openURL
    var body:some View{
        Form{
            Section("Good company starts here"){
                Text("Dating and friendship for independently verified adults 18+. Core matching, messaging and safety are free.")
                if !model.configured{Text("This build has no approved API endpoint.").accessibilityIdentifier("unconfigured")}
                else if model.signedIn{
                    Text(model.eligible ? "Adult eligibility verified.":"Adult eligibility is not established. Complete verification with the approved Identity authority.")
                    Button("Check eligibility and session"){Task{await model.resume()}}
                    Button("Sign out"){Task{await model.signOut()}}
                }else if let p=model.challenge{
                    Text("Approve this exact Wallet message. No transaction or spending approval is requested.")
                    Text(p.message).font(.caption).textSelection(.enabled)
                    ShareLink(item:p.message){Label("Export Wallet challenge",systemImage:"square.and.arrow.up")}
                    SecureField("Wallet message signature",text:$signature).textInputAutocapitalization(.never).autocorrectionDisabled().accessibilityIdentifier("wallet-signature")
                    Button("Complete Wallet sign-in"){let s=signature;signature="";Task{await model.complete(s)}}
                    Button("Request new challenge"){Task{await model.requestChallenge(address:address,kind:kind)}}
                }else{
                    TextField("Wallet signing address",text:$address).textInputAutocapitalization(.never).autocorrectionDisabled().accessibilityIdentifier("wallet-address")
                    Picker("Wallet type",selection:$kind){Text("EOA").tag("eoa");Text("Contract").tag("contract")}
                    Text("Use a compatible external Wallet signer. Automatic native approval and return are not yet available.").font(.footnote)
                    Button("Request Wallet challenge"){Task{await model.requestChallenge(address:address,kind:kind)}}
                }
                if let url=model.webURL(){Button("Open PuffBuddies web"){openURL(url)}}
            }
        }
    }
}
@MainActor
struct PBProfile:View {
    @ObservedObject var model:PuffBuddiesNativeBridge
    @State private var fields:[String:String]=[:]
    @State private var intent="BOTH"
    @State private var field="display_name"
    @State private var audience="PRIVATE_SELF"
    @State private var picked:PhotosPickerItem?
    @State private var remove:String?
    private let names=[("displayName","Display name"),("about","About"),("prompt","Prompt"),("prompt2","Prompt 2"),("prompt3","Prompt 3"),("pronouns","Pronouns"),("relationshipIntent","Relationship intentions"),("lifestyle","Lifestyle"),("interests","Interests")]
    var body:some View{
        Form{
            Section("Tell us about yourself"){
                ForEach(names,id:\.0){k in TextField(k.1,text:Binding(get:{fields[k.0] ?? ""},set:{fields[k.0]=$0}),axis:k.0=="about" ? .vertical:.horizontal).accessibilityIdentifier("profile-"+k.0)}
                Picker("Looking for",selection:$intent){ForEach(["DATING","BUDDY","BOTH"],id:\.self){Text($0)}}
                Button("Save profile"){var p:PBJSON=fields.mapValues{$0 as Any};p["intent"]=intent;Task{await model.saveProfile(p)}}
            }
            if !model.profile.isEmpty{
                Section("Your photos"){
                    PhotosPicker(selection:$picked,matching:.images){Label("Add photo",systemImage:"photo.badge.plus")}
                    ForEach(Array(model.profile.strings("mediaRefs").enumerated()),id:\.element){index,ref in
                        if let img=model.photos[ref]{Image(uiImage:img).resizable().scaledToFit().frame(maxHeight:220).accessibilityLabel("Authorized profile photograph")}
                        Button("View photo \(index+1)"){Task{await model.photo(model.actor,ref)}}
                        if index>0{Button("Move earlier"){var refs=model.profile.strings("mediaRefs");refs.swapAt(index,index-1);Task{await model.order(refs)}}}
                        if index+1<model.profile.strings("mediaRefs").count{Button("Move later"){var refs=model.profile.strings("mediaRefs");refs.swapAt(index,index+1);Task{await model.order(refs)}}}
                        Button("Remove photo \(index+1)",role:.destructive){remove=ref}
                    }
                }
                Section("Profile visibility"){
                    Picker("Field",selection:$field){ForEach(["display_name","bio","prompt_1","prompt_2","prompt_3","pronouns","relationship_intent","lifestyle","interests","mode","media_refs"],id:\.self){Text($0)}}
                    Picker("Audience",selection:$audience){ForEach(["PRIVATE_SELF","DISCOVERABLE","MATCHED"],id:\.self){Text($0)}}
                    Button("Save field visibility"){Task{await model.fieldVisibility(field,audience)}}
                    Button("Preview profile"){Task{await model.showPreview(audience:audience)}}
                    Button("Verification indicators"){Task{await model.verifyIndicators()}}
                    if model.profile.flag("complete") && model.lifecycle != "ACTIVE"{Button("Activate profile"){Task{await model.lifecycleAction("REACTIVATE")}}}
                    else{Text(model.lifecycle=="ACTIVE" ? "Your profile is active.":"Complete required details and photos before activation.")}
                }
                if !model.preview.isEmpty{PBPreview(model:model)}
            }
        }
        .onAppear{for (k,_) in names{fields[k]=model.profile.str(k)};intent=model.profile.str("intent").isEmpty ? "BOTH":model.profile.str("intent")}
        .onChange(of:model.profile.str("profileId")){_,_ in for(k,_) in names{fields[k]=model.profile.str(k)};if !model.profile.str("intent").isEmpty{intent=model.profile.str("intent")}}
        .onChange(of:picked){_,item in
            guard let item=item else{return}
            Task{
                defer{picked=nil}
                do{
                    guard let data=try await item.loadTransferable(type:Data.self),data.count<=10*1024*1024,let img=UIImage(data:data),let jpg=img.jpegData(compressionQuality:0.85),jpg.count<=10*1024*1024 else{model.status="Invalid or oversized photo.";return}
                    await model.upload(jpg,mime:"image/jpeg")
                }catch{model.status="Photo unavailable."}
            }
        }
        .alert("Remove this photo?",isPresented:Binding(get:{remove != nil},set:{if !$0{remove=nil}})){
            Button("Cancel",role:.cancel){remove=nil}
            Button("Remove",role:.destructive){let refs=model.profile.strings("mediaRefs").filter{$0 != remove};remove=nil;Task{await model.order(refs)}}
        }
    }
}
@MainActor
struct PBPreview:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    var body:some View{
        Section("Authorized profile preview"){
            let fields=model.preview.dict("fields")
            ForEach(["display_name","bio","prompt_1","prompt_2","prompt_3","pronouns","relationship_intent","lifestyle","interests","mode"],id:\.self){k in
                if !fields.str(k).isEmpty{Text(fields.str(k))}
            }
            Text(model.preview.strings("indicators").joined(separator:" · ")).font(.caption)
            ForEach(fields.strings("media_refs"),id:\.self){ref in
                if let img=model.photos[ref]{Image(uiImage:img).resizable().scaledToFit().frame(maxHeight:220).accessibilityLabel("Authorized profile photograph")}
                Button("View authorized photo"){Task{await model.photo(model.preview.str("profileId"),ref)}}
            }
            Button("Close preview"){model.clearPreview()}
        }
    }
}
@MainActor
struct PBCards:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    let matched:Bool
    @State private var target:PBJSON=[:]
    @State private var action=""
    @State private var report:PBJSON=[:]
    @State private var area=""
    @State private var distance="LOCAL"
    @State private var modes:Set<String> = ["BOTH"]
    var body:some View{
        Form{
            Section(matched ? "Mutual connections":"Find your people"){
                Button("Refresh"){Task{await model.navigate(matched ? "matches":"discovery")}}
                if model.cards.isEmpty{Text(matched ? "No matches yet.":"No current compatible recommendations.")}
                ForEach(model.cards.indices,id:\.self){i in
                    let item=model.cards[i],name=item.str("displayName")
                    VStack(alignment:.leading,spacing:10){
                        Text(name).font(.headline);Text(item.str("summary"))
                        Button("View profile: "+name){Task{await model.showPreview(item.str("profileId"))}}
                        if matched{
                            Button("Open conversation: "+name){Task{await model.openConversation(item)}}
                            Button("Unmatch "+name,role:.destructive){target=item;action="UNMATCH"}
                        }else{
                            HStack{
                                Button("Pass "+name){Task{await model.relationship(item,"PASS")}}
                                Button("Like "+name){Task{await model.relationship(item,"LIKE")}}
                            }
                        }
                        Button("Block "+name,role:.destructive){target=item;action="BLOCK"}
                        Button("Report "+name){report=item}
                    }.buttonStyle(.borderless)
                }
                if model.cursor != nil{Button("Next recommendations"){Task{await model.nextPage()}}}
            }
            if !model.preview.isEmpty{PBPreview(model:model)}
            if !matched{
                Section("Private discovery preferences"){
                    Picker("General area",selection:$area){ForEach([""]+model.preferences.strings("availableAreas"),id:\.self){Text($0.isEmpty ? "No geographic discovery":$0).tag($0)}}
                    Picker("Distance",selection:$distance){ForEach(["LOCAL","REGIONAL","WIDE"],id:\.self){Text($0)}}
                    ForEach(["DATING","BUDDY","BOTH"],id:\.self){v in Toggle(v,isOn:Binding(get:{modes.contains(v)},set:{if $0{modes.insert(v)}else{modes.remove(v)}}))}
                    Button("Save discovery preferences"){Task{await model.discoveryPreferences(["coarseArea":area,"distanceBand":distance,"discoveryModes":modes.sorted()])}}.disabled(modes.isEmpty)
                }
            }
        }
        .onAppear{let p=model.preferences.dict("preferences");area=p.str("coarseArea");if !p.str("distanceBand").isEmpty{distance=p.str("distanceBand")};if !p.strings("discoveryModes").isEmpty{modes=Set(p.strings("discoveryModes"))}}
        .alert(action=="BLOCK" ? "Block this person?":"End this match?",isPresented:Binding(get:{!action.isEmpty},set:{if !$0{action=""}})){
            Button("Cancel",role:.cancel){action=""}
            Button("Confirm",role:.destructive){let a=action,t=target;action="";Task{await model.safety(t,a)}}
        }
        .sheet(isPresented:Binding(get:{!report.isEmpty},set:{if !$0{report=[:]}})){PBReport(model:model,item:report){report=[:]}}
    }
}
@MainActor
struct PBReport:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    let item:PBJSON;var message:PBMessage?=nil;let close:()->Void
    @State private var category="OTHER"
    @State private var note=""
    init(model:PuffBuddiesNativeBridge,item:PBJSON,message:PBMessage?=nil,close:@escaping ()->Void){self.model=model;self.item=item;self.message=message;self.close=close}
    var body:some View{
        NavigationStack{
            Form{
                Section("Private report"){
                    Picker("Category",selection:$category){ForEach(["HARASSMENT_THREATS","STALKING_DOXXING_LOCATION","IMPERSONATION_CATFISHING","MINOR_ELIGIBILITY","SEXUAL_EXPLOITATION","FRAUD_EXTORTION","HATE_ABUSE","SPAM_BOTTING_MANIPULATION","BLOCK_BAN_EVASION","DANGEROUS_UNLAWFUL","CANNABIS_COERCION_UNSAFE_TRANSACTION","OTHER"],id:\.self){Text($0)}}
                    TextField("Private statement",text:$note,axis:.vertical)
                    Button("Submit private report"){var d:PBJSON=["category":category,"note":note];if let m=message{d["messageId"]=m.id;d["consentEpoch"]=item.num("consentEpoch")};close();Task{await model.safety(item,"REPORT",details:d)}}
                }
            }.navigationTitle("Report").toolbar{Button("Cancel"){close()}}
        }
    }
}
@MainActor
struct PBSettings:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    @State private var action=""
    var body:some View{
        Form{
            Section("Account and privacy"){
                Button("Sign out"){Task{await model.signOut()}}
                Button("Sign out all devices"){action="SIGN_OUT_ALL"}
                Button("Check current session"){Task{await model.resume()}}
                if ["ACTIVE","PROFILE_INCOMPLETE","DEACTIVATED"].contains(model.lifecycle){
                    Button("Hide profile"){Task{await model.visibility("HIDDEN")}}
                    if model.eligible{Button("Make discoverable"){Task{await model.visibility("DISCOVERABLE")}}}
                    if model.lifecycle=="ACTIVE"{Button("Deactivate profile"){action="DEACTIVATE"}}
                    if model.lifecycle=="DEACTIVATED"&&model.eligible{Button("Reactivate profile"){Task{await model.lifecycleAction("REACTIVATE")}}}
                    Button("Delete account",role:.destructive){action="DELETE_REQUEST"}
                }
                Button("Check deletion status"){Task{await model.deletionStatus()}}
            }
        }.alert(action=="DELETE_REQUEST" ? "Request permanent account deletion?":action=="SIGN_OUT_ALL" ? "Revoke all sessions?":"Pause profile participation?",isPresented:Binding(get:{!action.isEmpty},set:{if !$0{action=""}})){
            Button("Cancel",role:.cancel){action=""}
            Button("Confirm",role:.destructive){let a=action;action="";Task{if a=="SIGN_OUT_ALL"{await model.signOut(all:true)}else{await model.lifecycleAction(a)}}}
        }
    }
}
@MainActor
struct PBMembership:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    @Environment(\.openURL) private var openURL
    var body:some View{
        Form{
            Section("Optional monthly membership"){
                ForEach(model.membership.rows("offers").indices,id:\.self){i in
                    let o=model.membership.rows("offers")[i]
                    VStack(alignment:.leading){Text(o.str("tier")).font(.headline);Text(price(o));Text(o.strings("features").joined(separator:" · "))}
                }
                Text("Core matching, messaging and safety remain free. Purchases require canonical 420Pay confirmation.")
                if let url=model.webURL(){Button("Open web membership"){openURL(url)}}
            }
        }
    }
    private func price(_ o:PBJSON)->String{
        let cents=o.num("usdCents"),units=o.str("nativeUnits")
        let native=pbMatch(units,"^[0-9]{1,78}$") ? Self.decimalUnits(units)+" $420":"Unavailable"
        return cents>=0 ? String(format:"USD %d.%02d / ",cents/100,cents%100)+native:"Unavailable"
    }
    private static func decimalUnits(_ units:String)->String{
        let p=String(repeating:"0",count:max(0,19-units.count))+units
        let a=String(p.dropLast(18)),b=String(p.suffix(18).reversed().drop(while:{$0=="0"}).reversed())
        return a+(b.isEmpty ? "":"."+b)
    }
}
@MainActor
struct PBMessages:View{
    @ObservedObject var model:PuffBuddiesNativeBridge
    @State private var sig=""
    @State private var text=""
    @State private var deviceID=""
    @State private var report=false
    @State private var block=false
    @State private var discard=false
    @State private var message:PBMessage?
    @Environment(\.openURL) private var openURL
    var body:some View{
        Form{
            if let p=model.proof{
                Section("Approve "+p.operation+" with Wallet"){
                    Text("Sign the exact message with your compatible Wallet. The request expires shortly.")
                    Text(p.message).font(.caption).textSelection(.enabled)
                    ShareLink(item:p.message){Label("Export Messenger proof",systemImage:"square.and.arrow.up")}
                    SecureField("Wallet proof signature",text:$sig).textInputAutocapitalization(.never).autocorrectionDisabled()
                    Button("Submit Messenger proof"){let s=sig;sig="";Task{await model.submitProof(s)}}
                    Button("Renew proof request"){model.renewProof()}
                    Button("Cancel approval"){model.cancelProof()}
                }
            }else if !model.transaction.isEmpty{
                Section("Wallet transaction required"){
                    Text("Nothing has been broadcast. Approve the validated request externally and reconcile after finalization.")
                    if let s=try? PBMessenger.canonical(model.transaction){Text(s).font(.caption).textSelection(.enabled);ShareLink(item:s){Label("Export validated transaction",systemImage:"square.and.arrow.up")}}
                    Button("Reconcile operation"){model.renewProof()}
                    Button("Cancel"){model.cancelProof()}
                }
            }else if let scope=try? PBMessenger.validate(model.context,actor:model.actor){
                Section(scope.device ? "Encryption device":"Private conversation"){
                    if scope.device{
                        Button("Register / retry encryption device"){model.prepare("register")}
                        Button("Rotate / retry device key"){model.prepare("rotate")}
                        Button("List encryption devices"){model.prepare("devices")}
                        TextField("Registered device ID to revoke",text:$deviceID)
                        Button("Revoke encryption device",role:.destructive){model.prepare("revoke",extra:["device":deviceID])}
                    }else{
                        ForEach([("request","Request conversation"),("accept","Accept conversation"),("close","Close conversation"),("keys","Load recipient encryption keys"),("inbox","Incoming messages"),("history","Sent messages")],id:\.0){op in Button(op.1){model.prepare(op.0)}}
                        Button("Retry pending encrypted message"){model.prepare("send")}
                        Button("Block",role:.destructive){block=true}
                        Button("Report"){report=true}
                    }
                    Button("Discard encrypted retry",role:.destructive){discard=true}
                    if !model.recipient.isEmpty{
                        TextField("Encrypted message",text:$text,axis:.vertical)
                        Button("Encrypt message and request approval"){let s=text;text="";model.prepare("send",text:s)}
                    }
                    ForEach(model.messages){m in
                        Text(m.text)
                        if m.incoming{Button("Report message"){message=m;report=true};Button("Acknowledge read"){model.prepare("ack",extra:["message_id":m.id,"read":true])}}
                    }
                }
            }else{
                Section("Encrypted Messenger"){
                    Text("Choose a mutual match to open a private conversation.")
                    Button("Manage encryption device"){Task{await model.openConversation()}}
                    Button("Choose a match"){Task{await model.navigate("matches")}}
                }
            }
            if let url=model.webURL(){Button("Open web Messenger"){openURL(url)}}
            Button("Back to matches"){Task{await model.navigate("matches")}}
        }
        .alert("Block this person?",isPresented:$block){Button("Cancel",role:.cancel){};Button("Confirm",role:.destructive){if let s=try? PBMessenger.validate(model.context,actor:model.actor){Task{await model.safety(["profileId":s.peer],"BLOCK")}}}}
        .confirmationDialog("Discard local encrypted retry?",isPresented:$discard,titleVisibility:.visible){Button("Discard",role:.destructive){model.discard()}}
        .sheet(isPresented:$report){if let s=try? PBMessenger.validate(model.context,actor:model.actor){PBReport(model:model,item:["profileId":s.peer,"consentEpoch":s.consent ?? 0],message:message){report=false;message=nil}}}
    }
}
