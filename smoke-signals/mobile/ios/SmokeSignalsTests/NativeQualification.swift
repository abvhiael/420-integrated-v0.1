import XCTest
@testable import SmokeSignals
final class NativeQualification:XCTestCase {
 func testLinksAndProof() throws {
  XCTAssertTrue(appPage(URL(string:ssOrigin+"/signals.html#/new")!));XCTAssertFalse(appPage(URL(string:"http://"+ssHost+"/")!));XCTAssertFalse(appPage(URL(string:"https://"+ssHost+".evil.example/")!));XCTAssertFalse(appPage(URL(string:ssOrigin+"/420id-api/auth/session")!))
  let f=try LoginFlow(),code=try randomToken();XCTAssertEqual(f.code(URL(string:ssScheme+"://auth/callback?code="+code+"&state="+f.state)!),code)
  XCTAssertNil(f.code(URL(string:ssScheme+"://auth/callback?code="+code+"&state="+f.state+"&state="+f.state)!))
  XCTAssertNil(f.code(URL(string:ssScheme+"://auth/callback?code="+code+"&state="+(try randomToken()))!))
  XCTAssertFalse(validPushHint(["event":"private_update","aps":["alert":["body":"private"]]]))
 }
 func testKeychainPersistence() throws {
  let v=Vault("ss16-qualification");try v.clear();defer{try? v.clear()}
  let secret=try randomToken();try v.put("pending",secret);XCTAssertEqual(try Vault("ss16-qualification").get("pending"),secret);try v.remove("pending");XCTAssertNil(try v.get("pending"))
 }
}
