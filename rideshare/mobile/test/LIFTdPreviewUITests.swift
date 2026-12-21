import XCTest

final class LIFTdPreviewUITests: XCTestCase {
    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    func testRiderDriverAndRecoveryFailClosed() throws {
        let app = XCUIApplication()
        app.launch()
        let rider = app.buttons["Open rider preview"]
        let driver = app.buttons["Open driver preview"]
        XCTAssertTrue(rider.waitForExistence(timeout: 25), "Welcome screen must expose rider preview")
        XCTAssertTrue(driver.exists, "Welcome screen must expose driver preview")
        let checks = app.buttons["Run native qualification checks"]
        XCTAssertTrue(checks.waitForExistence(timeout: 10))
        checks.tap()
        XCTAssertTrue(app.staticTexts["Native credential and recovery checks passed"].waitForExistence(timeout: 35))
        rider.tap()
        XCTAssertTrue(app.staticTexts["Your ride"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.staticTexts["No confirmed trip"].exists)
        XCTAssertFalse(app.buttons["Request fare quote"].isEnabled, "No backend means no authorized quote")
        XCTAssertFalse(app.buttons["Accept fare terms and request ride"].isEnabled, "No backend means no dispatch")
        XCTAssertFalse(app.buttons["Request payment intent with explicit consent"].isEnabled, "No trip and Wallet provider means no financial intent")
        XCTAssertFalse(app.buttons["Refresh authoritative payment status"].isEnabled, "No approved provider means no financial status")
        let back = app.buttons["Return to role selection"]
        for _ in 0..<8 where !back.isHittable { app.swipeUp() }
        XCTAssertTrue(back.waitForExistence(timeout: 10))
        back.tap()
        XCTAssertTrue(driver.waitForExistence(timeout: 10))
        driver.tap()
        XCTAssertTrue(app.staticTexts["Driver workspace"].waitForExistence(timeout: 10))
        XCTAssertFalse(app.buttons["Request online availability"].isEnabled)
        XCTAssertFalse(app.buttons["Request trip start"].isEnabled)
        XCUIDevice.shared.press(.home)
        app.activate()
        XCTAssertTrue(rider.waitForExistence(timeout: 15), "Backgrounding must discard preview role")
        driver.tap()
        app.terminate()
        app.launch()
        XCTAssertTrue(rider.waitForExistence(timeout: 25), "Relaunch must not restore rider or driver authority")
        XCTAssertTrue(driver.exists)
    }
}
