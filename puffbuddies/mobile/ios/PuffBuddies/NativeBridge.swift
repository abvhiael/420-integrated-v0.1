import Foundation
import SwiftUI
import Network
import UIKit
import ImageIO

@MainActor
final class PuffBuddiesNativeBridge: ObservableObject {
    @Published private(set) var signedIn=false
    @Published private(set) var eligible=false
    @Published private(set) var lifecycle=""
    @Published private(set) var route="entry"
    @Published private(set) var actor=""
    @Published private(set) var generation=0
    @Published private(set) var revision=0
    @Published private(set) var busy=false
    @Published private(set) var foreground=false
    @Published private(set) var online=true
    @Published var status=""
    @Published private(set) var challenge:PBWalletChallenge?
    @Published private(set) var profile:PBJSON=[:]
    @Published private(set) var cards:[PBJSON]=[]
    @Published private(set) var cursor:String?
    @Published private(set) var preferences:PBJSON=[:]
    @Published private(set) var preview:PBJSON=[:]
    @Published private(set) var photos:[String:UIImage]=[:]
    @Published private(set) var notices:[PBJSON]=[]
    @Published private(set) var noticePreferences:PBJSON=[:]
    @Published private(set) var membership:PBJSON=[:]
    @Published private(set) var context:PBJSON=[:]
    @Published private(set) var proof:PBProof?
    @Published private(set) var transaction:PBJSON=[:]
    @Published private(set) var messages:[PBMessage]=[]
    @Published private(set) var recipient:PBJSON=[:]
    let store:PuffBuddiesSecureSessionStore
    let messenger:PBMessenger
    let api:PBAPI?
    let host:String
    private var epoch=0
    private var wanted="entry"
    private var monitor:NWPathMonitor?
    private var txProof:PBProof?
    init(base:String?=nil,host:String?=nil,monitorNetwork:Bool=true){
        let s=PuffBuddiesSecureSessionStore();store=s;messenger=PBMessenger(s)
        api=try? PBAPI(base ?? (Bundle.main.object(forInfoDictionaryKey:"PuffBuddiesAPIBase") as? String ?? ""))
        self.host=host ?? (Bundle.main.object(forInfoDictionaryKey:"PuffBuddiesLinkHost") as? String ?? "")
        if monitorNetwork{
            let n=NWPathMonitor();monitor=n
            n.pathUpdateHandler={[weak self] path in
                Task{@MainActor in
                    guard let self=self else{return}
                    let was=self.online;self.online=path.status == .satisfied
                    if was && !self.online{self.invalidate();self.status="Offline. Private views cleared."}
                    if !was && self.online && self.foreground{await self.resume()}
                }
            }
            n.start(queue:DispatchQueue(label:"PuffBuddies.network"))
        }
    }
    deinit{monitor?.cancel()}
    var configured:Bool{api != nil}
    var active:Bool{signedIn&&eligible&&lifecycle=="ACTIVE"}
    func allowed(_ r:String)->Bool{
        if r=="entry"{return true}
        guard signedIn else{return false}
        if ["settings","notifications","safety"].contains(r){return true}
        if r=="profile"{return eligible&&["PROFILE_INCOMPLETE","ACTIVE","DEACTIVATED"].contains(lifecycle)}
        return active&&["discovery","matches","messages","premium"].contains(r)
    }
    private func clearViews(){
        profile=[:];cards=[];cursor=nil;preferences=[:];preview=[:];photos=[:];notices=[];noticePreferences=[:];membership=[:];context=[:];messages=[];recipient=[:]
    }
    private func invalidate(keepProof:Bool=false){
        epoch+=1;busy=false;signedIn=false;eligible=false;lifecycle="";actor="";generation=0;clearViews()
        if !keepProof{challenge=nil;proof=nil;txProof=nil;transaction=[:]}
        route="entry";revision+=1
    }
    func suspend(){guard foreground else{return};foreground=false;wanted=route;invalidate(keepProof:true);status="Private view cleared."}
    func resume()async{
        foreground=true;let oldProof=proof,oldTx=txProof,tx=transaction
        invalidate(keepProof:true)
        guard online,let token=store.load(),api != nil else{proof=nil;txProof=nil;transaction=[:];return}
        await perform(auth:false){api,_,ticket in
            var s=try await api.request("/session",token:token)
            var e:PBJSON=[:]
            if !["DELETE_REQUESTED","DELETION_IN_PROGRESS","DELETION_COMPLETE","RETAINED_EVIDENCE_ONLY"].contains(s.str("state")){
                e=try await api.request("/eligibility",token:token);s=try await api.request("/session",token:token)
            }
            try self.current(ticket);try pbRequire(self.store.load()==token&&pbMatch(s.str("profileId"),"^pb-[0-9a-f]{48}$"))
            self.signedIn=true;self.actor=s.str("profileId");self.lifecycle=s.str("state")
            if !e.isEmpty{try self.apply(e)};try self.apply(s);self.eligible=e.str("state")=="ELIGIBLE"
            self.challenge=nil
            if self.active,let p=oldProof ?? oldTx,p.scope.actor==self.actor{
                let ctx=try await api.request("/messenger/context","POST",p.scope.api,token:token)
                try self.current(ticket);try self.apply(ctx)
                try pbRequire(try self.messenger.same(p.context,ctx,actor:self.actor))
                self.route="messages";self.context=ctx
                if oldTx != nil{self.txProof=p;self.transaction=tx;self.proof=nil}
                else{self.proof=try self.messenger.prepare(ctx,self.actor,p.operation,p.payload)}
            }else{
                self.proof=nil;self.txProof=nil;self.transaction=[:]
                let next=self.wanted != "entry" && self.allowed(self.wanted) ? self.wanted : self.active ? "discovery":self.allowed("profile") ? "profile":"entry"
                self.route=next
                try await self.loadRoute(api,token,ticket)
            }
        }
    }
    func navigate(_ r:String)async{
        guard foreground,allowed(r),online else{return}
        epoch+=1;busy=false;clearViews();proof=nil;txProof=nil;transaction=[:];route=r;wanted=r;revision+=1
        if r != "entry"{await perform{api,t,ticket in try await self.loadRoute(api,t!,ticket)}}
    }
    func link(_ u:URL)async{guard let r=PuffBuddiesAuthorityPolicy.route(u,host:host)else{return};wanted=r;await resume()}
    private func current(_ ticket:Int)throws{try pbRequire(foreground&&online&&ticket==epoch)}
    private func apply(_ d:PBJSON)throws{
        if d["authorityGeneration"] != nil {
            let next=d.num("authorityGeneration")
            if try PuffBuddiesAuthorityPolicy.validateGeneration(current:generation,next:next){generation=next;preview=[:];photos=[:];recipient=[:];messages=[]}
        }
    }
    private func errorText(_ e:Error)->String{
        switch (e as? PBHTTPError)?.status {
        case 401:return "Session expired. Sign in again."
        case 403:return "This action is not currently available to your account."
        case 409:return "Authorization changed. Refresh before retrying."
        case 410:return "This content is no longer available."
        case 429:return "Too many requests. Try again shortly."
        case 503:return "A required service is unavailable. Try again later."
        default:return "Connection or request unavailable. Reconnect and try again."
        }
    }
    private func perform(auth:Bool=true,_ action:(PBAPI,String?,Int)async throws->Void)async{
        guard !busy,foreground,online,let api=api else{return}
        let ticket=epoch;busy=true;status="Working…"
        defer{if ticket==epoch{busy=false;if status=="Working…"{status=""}}}
        do{
            let token=auth ? store.load():nil
            if auth && token==nil{throw PBHTTPError(status:401)}
            try await action(api,token,ticket)
        }catch{
            guard ticket==epoch else{return}
            if (error as? PBHTTPError)?.status==401{try? store.clear();invalidate()}
            else{clearViews();proof=nil;txProof=nil;transaction=[:];revision+=1}
            status=errorText(error)
        }
    }
    private func call(_ api:PBAPI,_ token:String,_ ticket:Int,_ path:String,_ method:String="GET",_ body:PBJSON?=nil)async throws->PBJSON{
        let result=try await api.request(path,method,body,token:token)
        try current(ticket);try pbRequire(store.load()==token)
        let before=generation;try apply(result)
        if generation>before && before>0 && ["/profile/media/read","/profile/preview","/messenger/context","/messenger/entry"].contains(path){throw PuffBuddiesAuthorityError.staleGeneration}
        return result
    }
    private func loadRoute(_ a:PBAPI,_ t:String,_ ticket:Int)async throws{
        switch route{
        case "profile":profile=try await call(a,t,ticket,"/profile").dict("profile")
        case "discovery":
            preferences=try await call(a,t,ticket,"/discovery/preferences")
            let d=try await call(a,t,ticket,"/discovery/page","POST",[:]);cards=d.rows("items");cursor=d["nextCursor"] as? String
        case "matches":cards=try await call(a,t,ticket,"/matches").rows("items")
        case "notifications":
            let d=try await call(a,t,ticket,"/notifications")
            notices=d.rows("items").filter{!$0.flag("authoritative")&&$0["authoritative"] != nil&&pbMatch($0.str("notificationId"),"^[0-9a-f]{64}$")&&["MATCHED","MESSAGE_AVAILABLE","ACCOUNT_UPDATE","ELIGIBILITY_UPDATE","SAFETY_UPDATE"].contains($0.str("kind"))}
            noticePreferences=try await call(a,t,ticket,"/notifications/preferences").dict("preferences")
        case "premium":membership=try await call(a,t,ticket,"/premium/entitlements")
        default:break
        }
    }
    func requestChallenge(address:String,kind:String)async{
        let addr=address.trimmingCharacters(in:.whitespacesAndNewlines).lowercased()
        guard pbMatch(addr,"^0x[0-9a-f]{40}$"),["eoa","contract"].contains(kind)else{status="Enter a valid Wallet address.";return}
        await perform(auth:false){a,_,ticket in
            let cfg=try await a.request("/native-auth/config");try self.current(ticket);try pbRequire(cfg.flag("walletProofRequired")&&cfg.num("adultFloor")==18)
            let chain=cfg.num("chainId"),d=try await a.request("/native-auth/challenge","POST",["address":addr,"kind":kind,"chainId":chain])
            try self.current(ticket);self.challenge=try PBWalletChallenge.parse(d,address:addr,kind:kind,chain:chain)
        }
    }
    func complete(_ signature:String)async{
        guard let p=challenge,p.expires>pbNow(),pbMatch(signature,"^0x(?:[0-9a-fA-F]{2}){1,2048}$")else{status="Invalid or expired Wallet signature.";return}
        challenge=nil
        await perform(auth:false){a,_,ticket in
            let d=try await a.request("/native-auth/complete","POST",["challengeId":p.id,"signature":signature])
            let token=d.str("token")
            do{try self.current(ticket);try pbRequire(d.num("expiresAt")>pbNow());try self.store.save(token)}
            catch{_ = try? await a.request("/native-auth/sign-out","POST",[:],token:token);throw error}
        }
        if store.load() != nil && foreground{wanted="entry";await resume()}
    }
    func signOut(all:Bool=false)async{
        let token=store.load();invalidate();wanted="entry"
        do{try store.clear()}catch{status="Secure local session removal failed.";return}
        guard let token=token,let a=api else{status="Signed out locally.";return}
        await perform(auth:false){_,_,ticket in
            do{let d=try await a.request(all ? "/native-auth/sign-out-all":"/native-auth/sign-out","POST",[:],token:token);try self.current(ticket);try pbRequire(d.flag("signedOut"));self.status="Signed out. Server revocation confirmed."}
            catch{try self.current(ticket);self.status="Signed out locally. Server revocation could not be confirmed."}
        }
    }
    func saveProfile(_ values:PBJSON)async{
        await perform{a,t,k in
            let d=try await self.call(a,t!,k,"/profile","PUT",["profile":values]);self.profile=d.dict("profile");self.status="Profile saved."
        }
    }
    func upload(_ data:Data,mime:String)async{
        guard route=="profile",allowed("profile"),!profile.isEmpty else{return}
        await perform{a,t,k in let d=try await a.photo(data,mime:mime,token:t!);try self.current(k);try pbRequire(self.store.load()==t);try self.apply(d);self.profile=try await self.call(a,t!,k,"/profile").dict("profile");self.status="Photo added."}
    }
    func order(_ refs:[String])async{
        await perform{a,t,k in self.profile=try await self.call(a,t!,k,"/profile/media","PUT",["mediaRefs":refs]).dict("profile")}
    }
    func photo(_ id:String,_ ref:String)async{
        await perform{a,t,k in
            let d=try await self.call(a,t!,k,"/profile/media/read","POST",["profileId":id,"mediaRef":ref]);try pbRequire(d.str("mime")=="image/jpeg")
            guard let data=Data(base64Encoded:d.str("data")),data.count<=5*1024*1024,let source=CGImageSourceCreateWithData(data as CFData,nil),let cg=CGImageSourceCreateThumbnailAtIndex(source,0,[kCGImageSourceCreateThumbnailFromImageAlways:true,kCGImageSourceThumbnailMaxPixelSize:768,kCGImageSourceCreateThumbnailWithTransform:true] as CFDictionary)else{throw PuffBuddiesAuthorityError.invalidData}
            self.photos[ref]=UIImage(cgImage:cg)
        }
    }
    func showPreview(_ id:String?=nil,audience:String="PRIVATE_SELF")async{
        await perform{a,t,k in self.preview=try await self.call(a,t!,k,"/profile/preview","POST",id.map{["profileId":$0]} ?? ["audience":audience]);self.photos=[:]}
    }
    func clearPreview(){preview=[:];photos=[:]}
    func fieldVisibility(_ field:String,_ value:String)async{
        await perform{a,t,k in self.profile=try await self.call(a,t!,k,"/profile/visibility","PUT",["field":field,"visibility":value]).dict("profile");self.status="Field visibility updated."}
    }
    func visibility(_ value:String)async{
        await perform{a,t,k in _=try await self.call(a,t!,k,"/profile/visibility","PUT",["visibility":value]);self.status="Visibility updated."}
    }
    func lifecycleAction(_ value:String)async{
        await perform{a,t,k in _=try await self.call(a,t!,k,"/lifecycle","POST",["action":value])}
        wanted=value=="REACTIVATE" ? "discovery":"settings";await resume()
    }
    func deletionStatus()async{
        await perform{a,t,k in self.status=try await self.call(a,t!,k,"/deletion/status").str("state")}
    }
    func verifyIndicators()async{
        await perform{a,t,k in self.status=try await self.call(a,t!,k,"/verification").strings("indicators").joined(separator:" · ")}
    }
    func discoveryPreferences(_ d:PBJSON)async{
        await perform{a,t,k in self.preferences=try await self.call(a,t!,k,"/discovery/preferences","PUT",d);let p=try await self.call(a,t!,k,"/discovery/page","POST",[:]);self.cards=p.rows("items");self.cursor=p["nextCursor"] as? String}
    }
    func nextPage()async{
        guard let cursor=cursor else{return}
        await perform{a,t,k in let d=try await self.call(a,t!,k,"/discovery/page","POST",["cursor":cursor]);self.cards=d.rows("items");self.cursor=d["nextCursor"] as? String;self.preview=[:];self.photos=[:]}
    }
    func relationship(_ item:PBJSON,_ action:String)async{
        await perform{a,t,k in
            try pbRequire(["LIKE","PASS"].contains(action)&&item.num("consentEpoch")>0)
            let d=try await self.call(a,t!,k,"/relationships/action","POST",["profileId":item.str("profileId"),"action":action,"consentEpoch":item.num("consentEpoch")])
            self.preview=[:];self.photos=[:]
            if d.flag("matched"){self.route="matches";self.wanted="matches";self.cards=try await self.call(a,t!,k,"/matches").rows("items");self.status="It's a match!"}
            else{let p=try await self.call(a,t!,k,"/discovery/page","POST",[:]);self.cards=p.rows("items");self.cursor=p["nextCursor"] as? String}
        }
    }
    func safety(_ item:PBJSON,_ action:String,details:PBJSON=[:])async{
        await perform{a,t,k in
            try pbRequire(["BLOCK","REPORT","UNMATCH"].contains(action))
            var body:PBJSON=["profileId":item.str("profileId"),"action":action,"details":details]
            if action=="UNMATCH"{body["consentEpoch"]=item.num("consentEpoch")}
            _=try await self.call(a,t!,k,"/safety/action","POST",body);self.clearViews();self.proof=nil;self.txProof=nil;self.transaction=[:]
            self.route=action=="REPORT" ? "safety":"matches";self.wanted=self.route;self.revision+=1
            try await self.loadRoute(a,t!,k);self.status=action=="REPORT" ? "Report submitted privately.":action=="BLOCK" ? "Person blocked.":"Match ended."
        }
    }
    func openNotice(_ id:String)async{
        var next:String?
        await perform{a,t,k in let d=try await self.call(a,t!,k,"/notifications/open","POST",["notificationId":id]);try pbRequire(d.flag("read")&&d["authoritative"] as? Bool==false&&["matches","settings","entry","safety"].contains(d.str("route")));next=d.str("route")}
        if let n=next{await navigate(n)}
    }
    func saveNotices(_ p:[String:Bool])async{
        await perform{a,t,k in self.noticePreferences=try await self.call(a,t!,k,"/notifications/preferences","PUT",["preferences":p]).dict("preferences");self.status="Preferences saved."}
    }
    func openConversation(_ item:PBJSON?=nil)async{
        await perform{a,t,k in
            let c:PBJSON
            if let item=item{let d=try await self.call(a,t!,k,"/messenger/entry","POST",["profileId":item.str("profileId"),"consentEpoch":item.num("consentEpoch")]);try pbRequire(d.flag("allowed"));c=d.dict("context")}
            else{c=try await self.call(a,t!,k,"/messenger/context","POST",[:])}
            _=try PBMessenger.validate(c,actor:self.actor);self.clearViews();self.context=c;self.route="messages";self.wanted="messages"
        }
    }
    func prepare(_ operation:String,extra:PBJSON=[:],text:String=""){
        guard !busy,foreground,online,active else{return}
        do{
            let s=try PBMessenger.validate(context,actor:actor)
            let p:PBJSON
            switch operation{
            case "register":p=try messenger.registration(s)
            case "rotate":p=try messenger.rotation(s)
            case "revoke":try pbRequire(pbMatch(extra.str("device"),"^[A-Za-z0-9._:-]{1,128}$"));p=extra
            case "send":p=text.isEmpty ? try messenger.pending(s):try messenger.encrypt(s,recipient,text)
            default:p=try messenger.payload(s).merging(extra){_,new in new}
            }
            proof=try messenger.prepare(context,actor,operation,p);transaction=[:];txProof=nil;messages=[];recipient=[:]
        }catch{status="Current encryption device or operation unavailable."}
    }
    func discard(){do{try messenger.discard(PBMessenger.validate(context,actor:actor));status="Local encrypted retry discarded."}catch{status="No available retry record."}}
    func renewProof(){if let p=proof ?? txProof{do{proof=try messenger.prepare(p.context,actor,p.operation,p.payload);txProof=nil;transaction=[:]}catch{status="Proof unavailable."}}}
    func cancelProof(){proof=nil;txProof=nil;transaction=[:]}
    func submitProof(_ signature:String)async{
        guard let p=proof else{return}
        await perform{a,t,k in
            let c=try await self.call(a,t!,k,"/messenger/context","POST",p.scope.api)
            try pbRequire(try self.messenger.same(p.context,c,actor:self.actor))
            var body=p.scope.api;body["operation"]=p.operation;body["payload"]=p.payload;body["walletProof"]=try self.messenger.walletProof(p,signature)
            let d=try await self.call(a,t!,k,"/messenger/exchange","POST",body)
            self.context=c;self.proof=nil
            if d.str("status")=="wallet_transaction"{self.transaction=try self.messenger.transaction(p,d);self.txProof=p;return}
            self.messages=try self.messenger.accept(p,d);self.status="Canonical operation confirmed."
            if p.operation=="keys"{self.recipient=d.rows("devices").first ?? [:]}
        }
    }
    func webURL()->URL?{guard pbMatch(host,"^[a-z0-9.-]+$"),host != "invalid.example" else{return nil};return URL(string:"https://"+host+"/")}
}
