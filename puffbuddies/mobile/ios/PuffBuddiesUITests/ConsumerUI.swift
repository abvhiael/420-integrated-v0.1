import XCTest
final class ConsumerUI:XCTestCase{
    func testWelcomeAndNavigationGates(){
        let app=XCUIApplication();app.launch()
        XCTAssertTrue(app.staticTexts["PuffBuddies"].waitForExistence(timeout:15))
        XCTAssertTrue(app.buttons["Request Wallet challenge"].waitForExistence(timeout:15))
        XCTAssertTrue(app.textFields["wallet-address"].exists)
        XCTAssertFalse(app.buttons["nav-discovery"].exists)
        XCTAssertFalse(app.buttons["nav-matches"].exists)
        XCTAssertFalse(app.buttons["nav-premium"].exists)
        app.buttons["nav-entry"].tap()
        XCTAssertTrue(app.buttons["Request Wallet challenge"].exists)
    }
}
