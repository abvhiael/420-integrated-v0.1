import XCTest
final class WorkspaceQualification:XCTestCase{
 func testNativeLaunch(){let app=XCUIApplication();app.launch();XCTAssertTrue(app.staticTexts["ShutterBud"].waitForExistence(timeout:10));XCTAssertTrue(app.buttons["Sign in"].exists);XCTAssertTrue(app.staticTexts["status"].exists);XCTAssertFalse(app.buttons["Camera"].exists)}
}
