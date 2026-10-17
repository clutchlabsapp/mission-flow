import XCTest
@testable import App

/// URL field values are rendered as links, so only harmless schemes may be stored.
final class LinkSafetyTests: XCTestCase {
    func testWebAndMailLinksAreAllowed() {
        XCTAssertTrue(LinkSafety.isSafe("https://example.org/a?b=c"))
        XCTAssertTrue(LinkSafety.isSafe("HTTP://example.org"))
        XCTAssertTrue(LinkSafety.isSafe("mailto:someone@example.org"))
    }

    func testValuesWithoutASchemeAreAllowed() {
        XCTAssertTrue(LinkSafety.isSafe("example.org"))
        XCTAssertTrue(LinkSafety.isSafe("example.org/a:b"))
        XCTAssertTrue(LinkSafety.isSafe("/docs/page"))
    }

    func testScriptSchemesAreRefused() {
        XCTAssertFalse(LinkSafety.isSafe("javascript:alert(1)"))
        XCTAssertFalse(LinkSafety.isSafe("JavaScript:alert(1)"))
        XCTAssertFalse(LinkSafety.isSafe("java\tscript:alert(1)"))
        XCTAssertFalse(LinkSafety.isSafe("\u{1}javascript:alert(1)"))
        XCTAssertFalse(LinkSafety.isSafe("data:text/html,<script>alert(1)</script>"))
        XCTAssertFalse(LinkSafety.isSafe("vbscript:msgbox(1)"))
    }
}
