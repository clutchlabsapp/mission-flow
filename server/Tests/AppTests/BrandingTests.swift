import Fluent
import XCTest
@testable import App

/// Colours reach a stylesheet and logos reach an `<img>`, so both are checked
/// before they are stored.
final class BrandingTests: DualDriverTestCase {
    func testOnlyHexColoursAreAccepted() throws {
        XCTAssertEqual(try AdminBrandingController.hex("#1B7F6B", "accent"), "#1b7f6b")
        XCTAssertEqual(try AdminBrandingController.hex(" 1b7f6b ", "accent"), "#1b7f6b", "the hash is optional")
        XCTAssertEqual(try AdminBrandingController.hex("#abc", "accent"), "#abc", "shorthand is a real hex colour")

        for bad in ["red", "#12345", "rgb(0,0,0)", "#1b7f6b; background: url(x)", "var(--x)", ""] {
            XCTAssertThrowsError(try AdminBrandingController.hex(bad, "accent"), "accepted \(bad)")
        }
    }

    func testTheFileContentDecidesTheImageType() {
        XCTAssertEqual(AdminBrandingController.imageType(of: Data([0x89, 0x50, 0x4E, 0x47, 0x0D])), "image/png")
        XCTAssertEqual(AdminBrandingController.imageType(of: Data([0xFF, 0xD8, 0xFF, 0xE0])), "image/jpeg")
        XCTAssertEqual(AdminBrandingController.imageType(of: Data("<svg xmlns='...'></svg>".utf8)), "image/svg+xml")
        XCTAssertEqual(AdminBrandingController.imageType(of: Data("<?xml version='1.0'?><SVG>".utf8)), "image/svg+xml")

        // A name is not evidence: HTML renamed to logo.png is still HTML.
        XCTAssertNil(AdminBrandingController.imageType(of: Data("<html><script>alert(1)</script>".utf8)))
        XCTAssertNil(AdminBrandingController.imageType(of: Data([0x00, 0x01, 0x02])))
    }

    func testTheRowIsCreatedOnceAndKeepsItsLogo() async throws {
        try await forEachDatabase { harness in
            let first = try await Branding.current(on: harness.db)
            XCTAssertEqual(first.appName, "Mission Flow")
            XCTAssertEqual(first.light, .light)

            first.appName = "Riverside"
            first.logo = Data([0x89, 0x50, 0x4E, 0x47])
            first.logoType = "image/png"
            try await first.save(on: harness.db)

            let second = try await Branding.current(on: harness.db)
            XCTAssertEqual(second.id, Branding.singletonID, "always the same row")
            XCTAssertEqual(second.appName, "Riverside")
            XCTAssertEqual(second.logo, Data([0x89, 0x50, 0x4E, 0x47]), "bytes survive the round trip on both engines")
            let rows = try await Branding.query(on: harness.db).count()
            XCTAssertEqual(rows, 1)

            let published = second.asPublic()
            XCTAssertTrue(published.hasLogo)
            XCTAssertNotNil(published.logoVersion, "so the cached image can be busted when it changes")
        }
    }
}
