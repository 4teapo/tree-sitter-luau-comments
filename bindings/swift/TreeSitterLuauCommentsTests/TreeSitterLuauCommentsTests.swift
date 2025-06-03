import XCTest
import SwiftTreeSitter
import TreeSitterLuauComments

final class TreeSitterLuauCommentsTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_luau_comments())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading LuauComments grammar")
    }
}
