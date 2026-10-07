import Foundation
import Testing
@testable import Mentor

/// No client bundles a content snapshot (AD-6).
///
/// Until Story 1.4 the app carried `content-draft.json`, whose `statements` block held the
/// crisis statements' text. The client now holds only the contract's labels, in code, and
/// the statements arrive from the instance. The tests are app-hosted (`TEST_HOST`), so
/// `Bundle.main` is the app, and `ios/Mentor` is a file-system-synchronised group: a file
/// dropped anywhere under it ships. The Android counterpart is `ContentBundleTest.kt`.
struct ContentBundleTests {

    /// Two limbs: the old snapshot by name, and any JSON at all, at any depth in the app
    /// bundle, carrying a `statements` block, so a renamed or nested copy is caught too.
    ///
    /// It first proves it is reading the app. Without `TEST_HOST`, `Bundle.main` is the
    /// test runner, which bundles no JSON either, and both limbs would pass on nothing.
    /// `PlugIns/` is skipped: in a test run it holds this test bundle, which the app does
    /// not ship.
    @Test("the app bundles no content snapshot")
    func noContentSnapshot() throws {
        let bundle = Bundle.main
        #expect(bundle.bundleURL.pathExtension == "app",
                "Bundle.main is \(bundle.bundleURL.lastPathComponent), not the app — this test would pass on nothing")
        #expect(bundle.url(forResource: "Fraunces", withExtension: "ttf") != nil,
                "the app's own font is not in Bundle.main — this test is not reading the app")

        #expect(bundle.url(forResource: "content-draft", withExtension: "json") == nil,
                "content-draft.json is back in the app bundle — crisis text is never bundled (AD-6)")

        let root = try #require(bundle.resourceURL)
        let files = FileManager.default.enumerator(at: root, includingPropertiesForKeys: nil)
        while let url = files?.nextObject() as? URL {
            if url.lastPathComponent == "PlugIns" {
                files?.skipDescendants()
                continue
            }
            guard url.pathExtension == "json" else { continue }
            let object = try JSONSerialization.jsonObject(with: Data(contentsOf: url), options: .fragmentsAllowed)
            let top = object as? [String: Any] ?? [:]
            let path = url.path.replacingOccurrences(of: root.path + "/", with: "")
            #expect(top["statements"] == nil,
                    "\(path) carries a top-level `statements` block — crisis text is never bundled (AD-6)")
        }
    }

    /// The store the app runs holds the contract's labels and nothing else: every other key
    /// resolves to "" and no statement slot resolves. It is the runtime half of
    /// `ContractLabelsTest`, which reads the table's source; the Android counterpart is in
    /// `ContentBundleTest.kt`.
    @MainActor
    @Test("the running store holds only the contract labels")
    func theRunningStoreHoldsOnlyTheContractLabels() throws {
        let store = ContentStore.shared
        for key in ContentKey.allCases {
            #expect(store(key) == (ContentStore.contractLabels[key.rawValue]?.text ?? ""),
                    "\(key.rawValue): the running store is not the contract table")
        }
        for slot in FixtureContent.slots {
            let ref = try #require(TurnTransport.StatementRef(header: "\(slot)/1"))
            #expect(store.statement(ref) == nil, "slot \(slot) resolves in the running store")
        }
    }
}
