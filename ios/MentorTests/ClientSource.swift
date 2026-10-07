import Foundation
import Testing

/// The client's own source, read back and asserted against.
///
/// Several of task F5's obligations are **absences**: no red anywhere, no banned element,
/// no member-facing string literal, nothing that reflects state back at the member. An
/// absence cannot be proved by running the app — the screen looks right precisely when
/// the forbidden thing has not been added yet. It can be proved by a rule that fails the
/// moment the forbidden thing appears in a file, and that rule outlives every reviewer
/// who would otherwise have to notice.
///
/// Comments are stripped before any scan. The client's comments name the banned things
/// on purpose — "not a waveform and not a level meter", "No bounce, no spring" — and a
/// scanner that could not tell a prohibition from a violation would have to be silenced,
/// which is how a scanner stops being read.
enum ClientSource {

    /// `ios/Mentor`, derived from this file's own location rather than a working
    /// directory, so the scans behave the same in Xcode, on the command line, and on CI.
    static var root: URL {
        URL(fileURLWithPath: #filePath)      // ios/MentorTests/ClientSource.swift
            .deletingLastPathComponent()     // ios/MentorTests
            .deletingLastPathComponent()     // ios
            .appendingPathComponent("Mentor")
    }

    struct File {
        let path: String
        /// The file with comments removed, for scanning.
        let code: String
        /// The file exactly as written, for assertions about the code as it reads.
        let raw: String
    }

    /// Every Swift file in the client target.
    static func files(under subdirectory: String? = nil) throws -> [File] {
        let base = subdirectory.map { root.appendingPathComponent($0) } ?? root
        guard let walker = FileManager.default.enumerator(atPath: base.path) else {
            Issue.record("cannot read the client source at \(base.path)")
            return []
        }

        var found: [File] = []
        for case let relative as String in walker where relative.hasSuffix(".swift") {
            let url = base.appendingPathComponent(relative)
            let raw = try String(contentsOf: url, encoding: .utf8)
            found.append(File(path: relative, code: stripComments(raw), raw: raw))
        }

        // A scan that silently found nothing would pass every rule below.
        #expect(!found.isEmpty, "no Swift files found under \(base.path) — the scans below would pass vacuously")
        return found
    }

    /// The one file, by name.
    static func file(_ name: String, under subdirectory: String) throws -> File {
        let all = try files(under: subdirectory)
        guard let match = all.first(where: { $0.path.hasSuffix(name) }) else {
            Issue.record("\(name) not found under \(subdirectory)")
            return File(path: name, code: "", raw: "")
        }
        return match
    }

    /// Removes `//` and `/* */` comments, leaving string literals intact.
    static func stripComments(_ source: String) -> String {
        var out = ""
        var inString = false
        var inLine = false
        var blockDepth = 0
        var escaped = false

        var index = source.startIndex
        while index < source.endIndex {
            let character = source[index]
            let next = source.index(after: index)
            let following = next < source.endIndex ? source[next] : nil

            if inLine {
                if character == "\n" { inLine = false; out.append(character) }
                index = next
                continue
            }
            if blockDepth > 0 {
                if character == "*", following == "/" { blockDepth -= 1; index = source.index(after: next); continue }
                if character == "/", following == "*" { blockDepth += 1; index = source.index(after: next); continue }
                if character == "\n" { out.append(character) }
                index = next
                continue
            }
            if inString {
                if escaped { escaped = false }
                else if character == "\\" { escaped = true }
                else if character == "\"" { inString = false }
                out.append(character)
                index = next
                continue
            }
            if character == "\"" { inString = true; out.append(character); index = next; continue }
            if character == "/", following == "/" { inLine = true; index = source.index(after: next); continue }
            if character == "/", following == "*" { blockDepth = 1; index = source.index(after: next); continue }

            out.append(character)
            index = next
        }
        return out
    }
}
