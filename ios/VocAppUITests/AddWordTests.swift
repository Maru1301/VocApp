import XCTest

class AddWordTests: XCTestCase {

    override func setUpWithError() throws {
        // In UI tests it is usually best to stop immediately when a failure occurs.
        continueAfterFailure = false

        // UI tests must launch the application that they test.
        // Doing this in setup will make sure it happens for each test method.
        XCUIApplication().launch()
    }

    func testAddWord() throws {
        let app = XCUIApplication()
        app.tabBars.buttons["Add"].tap() // Tap on the "Add" tab

        let japaneseWordTextField = app.textFields["Japanese Word"]
        XCTAssertTrue(japaneseWordTextField.exists)
        japaneseWordTextField.tap()
        japaneseWordTextField.typeText("新しい")

        let meaningTextField = app.textFields["Meaning"]
        XCTAssertTrue(meaningTextField.exists)
        meaningTextField.tap()
        meaningTextField.typeText("new")

        // In a real app, there would be a "Save" or "Add" button
        // For now, we'll just assert the fields exist and can be typed into.
        // We'll add the button interaction in later tasks.
    }
}
