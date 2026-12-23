import XCTest
final class WorkspaceQualification:XCTestCase {
 func testNativeNavigationAndLifecycle(){
  let app=XCUIApplication();app.launch()
  for label in ["home","explore","compose","alerts","account","sign-in","share","wallet","more"]{XCTAssertTrue(app.buttons[label].waitForExistence(timeout:10),label)}
  app.buttons["compose"].tap()
  XCUIDevice.shared.press(.home);app.activate()
  XCTAssertTrue(app.buttons["compose"].waitForExistence(timeout:10));app.buttons["more"].tap();XCTAssertTrue(app.buttons["Reconnect"].waitForExistence(timeout:5));app.buttons["Cancel"].tap()
 }
}
