import XCTest
@testable import App

final class DatabaseURLTests: XCTestCase {
    func testPostgresURLsAreNotSqlite() {
        XCTAssertNil(sqlitePath(from: "postgres://user:pw@localhost:5432/db"))
        XCTAssertNil(sqlitePath(from: "postgresql://user:pw@localhost:5432/db"))
    }

    func testRelativeAndAbsoluteSqlitePaths() {
        XCTAssertEqual(sqlitePath(from: "sqlite://mission-flow.sqlite"), "mission-flow.sqlite")
        XCTAssertEqual(sqlitePath(from: "sqlite://data/mission-flow.sqlite"), "data/mission-flow.sqlite")
        XCTAssertEqual(sqlitePath(from: "sqlite:///var/lib/mission-flow/db.sqlite"), "/var/lib/mission-flow/db.sqlite")
        XCTAssertEqual(sqlitePath(from: "sqlite:db.sqlite"), "db.sqlite")
    }

    func testAPathIsRequired() {
        XCTAssertNil(sqlitePath(from: "sqlite://"))
        XCTAssertNil(sqlitePath(from: "sqlite:"))
    }
}
