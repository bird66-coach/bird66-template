import Testing
@testable import Mentor

/// Synthetic content for tests that exercise a mechanism needing *some* text.
///
/// The app bundles no content snapshot (AD-6): `ContentStore.shared` holds only the
/// contract's labels, and every other key resolves to "" until the instance sends content.
/// A test of how a label is painted, announced or laid out still needs a label, so this
/// fixture gives every key and every statement slot a row. Its text says what it is, is
/// never the archived wording, and **never contains a key id** — `VoiceOverTests` flags a
/// raw key in the accessibility tree, so a fixture reads `"fixture sessionIdleCaption"`,
/// not the key's dotted id.
enum FixtureContent {
    static let slots = ["1", "2", "3", "4", "5a", "5b", "6", "7"]

    @MainActor
    static func store() -> ContentStore {
        var entries: [String: ContentStore.Entry] = [:]
        for key in ContentKey.allCases {
            entries[key.rawValue] = ContentStore.Entry(text: "fixture \(key)", version: 1, state: "DRAFT")
        }
        var statements: [String: ContentStore.Entry] = [:]
        for slot in slots {
            statements[slot] = ContentStore.Entry(text: "fixture statement, slot \(slot)", version: 1, state: "DRAFT")
        }
        return ContentStore(entries: entries, statements: statements)
    }
}

/// `.fixtureContent`: sets `ContentStore.shared` to `FixtureContent.store()` for one test,
/// or for every test in a suite, and restores the previous store afterwards.
///
/// **It swaps a global, so it is safe only because the suites run serially.** The story's
/// command and CI both pass `-parallel-testing-enabled NO` (`ci.yml`), and the iOS suites
/// run one at a time. Running them from Xcode's default parallel runner would leak the
/// fixture into tests that expect the contract's labels.
struct FixtureContentTrait: TestTrait, SuiteTrait, TestScoping {
    func provideScope(
        for test: Test,
        testCase: Test.Case?,
        performing function: @Sendable () async throws -> Void
    ) async throws {
        let saved = await MainActor.run {
            let saved = ContentStore.shared
            ContentStore.shared = FixtureContent.store()
            return saved
        }
        do {
            try await function()
        } catch {
            await MainActor.run { ContentStore.shared = saved }
            throw error
        }
        await MainActor.run { ContentStore.shared = saved }
    }
}

extension Trait where Self == FixtureContentTrait {
    static var fixtureContent: Self { Self() }
}
