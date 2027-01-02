import XCTest
import UIKit
@testable import PuffBuddies

@MainActor
final class ConsumerJourney:XCTestCase{
    private let base="https://127.0.0.1:18766/api/puffbuddies/v1"
    private let signature="0x"+String(repeating:"ab",count:65)
    private func fixture(_ path:String)async throws{
        let (_,res)=try await URLSession.shared.data(from:URL(string:"https://127.0.0.1:18766/__fixture/"+path)!)
        XCTAssertEqual((res as? HTTPURLResponse)?.statusCode,200,path)
    }
    private func prove(_ m:PuffBuddiesNativeBridge,_ op:String,extra:PBJSON=[:],text:String="")async throws{
        m.prepare(op,extra:extra,text:text)
        XCTAssertNotNil(m.proof,op+": "+m.status)
        guard m.proof != nil else{throw PuffBuddiesAuthorityError.invalidData}
        await m.submitProof(signature)
        XCTAssertEqual(m.status,"Canonical operation confirmed.",op)
        XCTAssertNil(m.proof)
        print("PB_R16_STAGE proof "+op)
    }
    func testCanonicalJourney()async throws{
        let m=PuffBuddiesNativeBridge(base:base,host:"fixture.example",monitorNetwork:false)
        try m.store.clear();defer{try? m.store.clear()}
        try m.store.save(String(repeating:"a",count:64));XCTAssertEqual(m.store.load(),String(repeating:"a",count:64));try m.store.clear()
        await m.resume();XCTAssertFalse(m.allowed("matches"))
        await m.requestChallenge(address:"0x"+String(repeating:"1",count:40),kind:"eoa")
        XCTAssertNotNil(m.challenge,m.status)
        await m.complete(signature)
        XCTAssertTrue(m.signedIn,m.status);XCTAssertFalse(m.eligible);XCTAssertFalse(m.allowed("discovery"))
        try await fixture("eligible");await m.resume()
        XCTAssertEqual(m.route,"profile",m.status)
        await m.saveProfile(["displayName":"Test member","about":"Private native profile","intent":"BOTH"])
        XCTAssertEqual(m.profile.str("displayName"),"Test member",m.status)
        let pic=UIGraphicsImageRenderer(size:CGSize(width:40,height:40)).image{ctx in UIColor.green.setFill();ctx.fill(CGRect(x:0,y:0,width:40,height:40))}
        let png=try XCTUnwrap(pic.pngData())
        await m.upload(png,mime:"image/png");XCTAssertEqual(m.profile.strings("mediaRefs").count,1,m.status)
        await m.upload(png,mime:"image/png");XCTAssertEqual(m.profile.strings("mediaRefs").count,2,m.status)
        let refs=m.profile.strings("mediaRefs");guard refs.count==2 else{throw PuffBuddiesAuthorityError.invalidData}
        await m.order(Array(refs.reversed()));XCTAssertEqual(m.profile.strings("mediaRefs"),Array(refs.reversed()))
        await m.order([refs[0]]);XCTAssertEqual(m.profile.strings("mediaRefs"),[refs[0]])
        await m.photo(m.actor,refs[0]);XCTAssertNotNil(m.photos[refs[0]],m.status)
        await m.fieldVisibility("display_name","DISCOVERABLE")
        await m.showPreview(audience:"DISCOVERABLE");XCTAssertFalse(m.preview.isEmpty,m.status)
        await m.lifecycleAction("REACTIVATE");XCTAssertEqual(m.route,"discovery",m.status)
        let cedar=try XCTUnwrap(m.cards.first{$0.str("displayName")=="Cedar"})
        let juniper=try XCTUnwrap(m.cards.first{$0.str("displayName")=="Juniper"})
        await m.showPreview(cedar.str("profileId"));XCTAssertEqual(m.preview.dict("fields").str("bio"),"Authorized bio")
        m.clearPreview();await m.relationship(juniper,"PASS");XCTAssertEqual(m.cards.count,1,m.status)
        await m.relationship(cedar,"LIKE");XCTAssertEqual(m.route,"matches",m.status);XCTAssertEqual(m.cards.count,1)
        await m.navigate("messages");await m.openConversation();try await prove(m,"register")
        await m.navigate("matches");let match=try XCTUnwrap(m.cards.first)
        await m.openConversation(match);try await prove(m,"request");try await prove(m,"keys")
        XCTAssertFalse(m.recipient.isEmpty)
        try await prove(m,"send",text:"Hello Cedar");try await prove(m,"history")
        XCTAssertEqual(m.messages.first?.text,"Sent: Hello Cedar")
        await m.navigate("notifications");XCTAssertEqual(m.notices.count,1)
        let notice=try XCTUnwrap(m.notices.first);await m.openNotice(notice.str("notificationId"));XCTAssertEqual(m.route,"matches")
        await m.safety(match,"REPORT",details:["category":"OTHER","note":"Fixture report"]);XCTAssertEqual(m.status,"Report submitted privately.")
        await m.navigate("premium");XCTAssertEqual(m.membership.rows("offers").first{$0.str("tier")=="PLUS"}?.num("usdCents"),399)
        try await fixture("deny");await m.navigate("discovery");XCTAssertEqual(m.status,"This action is not currently available to your account.");XCTAssertTrue(m.cards.isEmpty)
        await m.navigate("discovery");XCTAssertTrue(m.cards.isEmpty)
        await m.navigate("matches");try await fixture("before-block")
        await m.safety(match,"BLOCK");XCTAssertTrue(m.cards.isEmpty);try await fixture("blocked")
        m.suspend();XCTAssertFalse(m.signedIn);XCTAssertTrue(m.cards.isEmpty);XCTAssertTrue(m.profile.isEmpty)
        await m.resume();XCTAssertTrue(m.signedIn);XCTAssertEqual(m.route,"matches");XCTAssertTrue(m.cards.isEmpty);try await fixture("resumed")
        await m.link(URL(string:"https://fixture.example/settings")!);XCTAssertEqual(m.route,"settings")
        await m.visibility("HIDDEN");XCTAssertEqual(m.status,"Visibility updated.");try await fixture("hidden")
        let token=try XCTUnwrap(m.store.load());await m.signOut();XCTAssertNil(m.store.load());XCTAssertEqual(m.status,"Signed out. Server revocation confirmed.")
        do{_ = try await PBAPI(base).request("/session",token:token);XCTFail("Revoked bearer accepted")}catch let e as PBHTTPError{XCTAssertEqual(e.status,401)}
        try await fixture("assert")
        print("PB_R16_SIMULATOR_JOURNEY_PASS")
    }
    func testAuthorityAndCanonicalEncoding()throws{
        XCTAssertEqual(PuffBuddiesAuthorityPolicy.route(URL(string:"https://fixture.example/matches")!,host:"fixture.example"),"matches")
        for url in ["http://fixture.example/matches","https://other.example/matches","https://fixture.example/admin","https://fixture.example/matches?x=1","https://fixture.example:444/matches","https://fixture.example/matches#x","https://fixture.example/%6datches"]{
            XCTAssertNil(PuffBuddiesAuthorityPolicy.route(URL(string:url)!,host:"fixture.example"),url)
        }
        XCTAssertThrowsError(try PBAPI("http://fixture.example/api/puffbuddies/v1"))
        XCTAssertThrowsError(try PuffBuddiesAuthorityPolicy.validateGeneration(current:5,next:4))
        XCTAssertEqual(try PBMessenger.canonical(["z":"é😀","a":true] as PBJSON),"{\"a\":true,\"z\":\"\\u00e9\\ud83d\\ude00\"}")
    }
}
