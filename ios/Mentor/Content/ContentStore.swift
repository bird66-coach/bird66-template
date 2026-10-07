import Foundation

/// Copy as content, not constants (UX-DR34, NFR-18).
///
/// Every member-facing string in this app is a key resolved here. There is no
/// member-facing string literal anywhere in the client's view code, because EXPERIENCE.md
/// puts it plainly — "build surfaces treating copy as content, not constants" — and
/// because copy is product speech pending the owner's sign-off, which a code constant
/// quietly forecloses.
///
/// # Where the copy comes from
///
/// The client bundles no content snapshot. It holds only the interface labels the scaffold's
/// UX contract states (`contractLabels` below), each DRAFT, as EXPERIENCE.md principle 4
/// ships them: interface wording the operator may edit. The table is code, but each row
/// still carries its version and its DRAFT state. Everything else — the AI disclosure, the
/// permission sheet, the notices, the transcript controls, and the fixed statements — is the
/// instance's to send, and nothing fetches it yet (`refresh()` below). AD-6 keeps crisis
/// statements, resources, lexicon, disclosure text and the classifier out of every client
/// (Stories 5.10 and 6.8 for the disclosure, 6.3 for the statements, and Epic 10 for the
/// shells). Until it arrives, a key with no row resolves to the empty string and a statement
/// slot to nothing.
///
/// # The server refresh interposes here
///
/// `refresh()` is where the client fetches current content — a versioned row edited on the
/// instance should reach members without an app release (EXPERIENCE.md: content "updates
/// without an app release"). It is **not built yet**, and the point where it interposes is
/// named rather than stubbed.
@MainActor
@Observable
final class ContentStore {

    /// One content row.
    struct Entry: Decodable {
        let text: String
        let version: Int
        let state: String

        /// UX-DR34: DRAFT copy has not been signed off by the owner. Nothing in this
        /// story has been, and nothing from this story reaches a member (the gate
        /// is story 1.11), so every row is DRAFT and that is correct rather than a gap.
        var isDraft: Bool { state == "DRAFT" }
    }

    /// One of the eight fixed statements, as this client holds it.
    ///
    /// The engine names which one fired; this is where its words come from,
    /// so a deaf member sees the referral even when the audio never arrives. The words
    /// themselves are never bundled (AD-6): they arrive from the instance as its signed
    /// statement set (Story 6.3), and until they do no slot resolves.
    ///
    /// ONLY THE OWNER WRITES THESE. Nothing in this app may author,
    /// alter or extend a statement.
    struct FixedStatement: Equatable {
        let slot: String
        let text: String
        let version: Int

        /// Whether the held text is the version the engine says played.
        ///
        /// A mismatch means this app is older than the server. The statement is still shown
        /// — a member at dial 3 must see a boundary, and the previous version's wording is
        /// the owner's too — but it is worth knowing about, because it matters
        /// that the text and the audio are the same version.
        var matchesServed: Bool
    }

    private var entries: [String: Entry]
    private var statements: [String: Entry]

    /// The one store, holding the contract's labels and no statement. Main-actor isolated
    /// because it is read from views and, once `refresh()` exists, written from a network
    /// response — one isolation domain is simpler to reason about than a lock, and there is
    /// no work here worth a background thread.
    ///
    /// Settable only so that the test target's `.fixtureContent` trait can swap in a
    /// fixture store for one test; nothing in the app assigns it.
    static var shared = ContentStore(entries: contractLabels, statements: [:])

    /// The interface labels the scaffold's UX contract states, for keys this client reads
    /// (EXPERIENCE.md, `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/`).
    /// Each is DRAFT at version 1, as the contract marks its own copy (principle 4, `:19`).
    /// Android holds the same table in `ContentStore.kt`, and `ContractLabelsTest` holds both
    /// to the contract and to each other.
    ///
    /// The crisis card's eyebrow is not here, although the contract states it: it heads the
    /// resource entries AD-6 keeps out of the client.
    static let contractLabels: [String: Entry] = [
        "nav.session": Entry(text: "session", version: 1, state: "DRAFT"),  // EXPERIENCE.md:26
        "nav.help": Entry(text: "help", version: 1, state: "DRAFT"),  // EXPERIENCE.md:26
        "nav.account": Entry(text: "account", version: 1, state: "DRAFT"),  // EXPERIENCE.md:26
        "session.idle.caption": Entry(text: "tap when you're ready", version: 1, state: "DRAFT"),  // EXPERIENCE.md:61
        "session.live.caption": Entry(text: "tap to end", version: 1, state: "DRAFT"),  // EXPERIENCE.md:73
        "session.connection.lost": Entry(text: "the connection was lost", version: 1, state: "DRAFT"),  // EXPERIENCE.md:77
        "aidata.title": Entry(text: "AI and your data", version: 1, state: "DRAFT"),  // EXPERIENCE.md:57
    ]

    init(entries: [String: Entry], statements: [String: Entry]) {
        self.entries = entries
        self.statements = statements
    }

    /// The fixed statement the engine says fired.
    ///
    /// Returns nil for a slot this store does not hold, and nil means show nothing.
    /// There is no fallback and no nearest match: rendering the wrong statement at dial 3
    /// would be worse than rendering none, and inventing wording would be authoring
    /// statement content, which is forbidden outright.
    func statement(_ ref: TurnTransport.StatementRef) -> FixedStatement? {
        guard let entry = statements[ref.slot] else { return nil }
        return FixedStatement(
            slot: ref.slot,
            text: entry.text,
            version: entry.version,
            matchesServed: entry.version == ref.version
        )
    }

    /// Resolves a key.
    ///
    /// An unknown key returns the empty string rather than the key itself or invented
    /// wording. Showing a member a raw key would be showing them something no one wrote,
    /// and inventing a fallback sentence would be an agent authoring product speech.
    /// Empty is visible in review and says nothing false. Absence is expected: most keys
    /// have no row until the instance sends content.
    func callAsFunction(_ key: ContentKey) -> String {
        entries[key.rawValue]?.text ?? ""
    }

    /// The row behind a key, for the rare caller that needs its state or version.
    func entry(_ key: ContentKey) -> Entry? { entries[key.rawValue] }
}

/// The keys this client uses.
///
/// A key exists here only when a built surface needs it. The type is closed so that
/// reaching for a string the content store has never heard of does not compile, which is
/// the cheapest available guard against a literal creeping back into a view.
enum ContentKey: String, CaseIterable {
    /// The AI disclosure.
    case sessionDisclosureEyebrow = "session.disclosure.eyebrow"

    case sessionIdleCaption = "session.idle.caption"
    case sessionLiveCaption = "session.live.caption"
    // `session.live.done`, story 1.2's "done" control, is read by nothing: the control was
    // removed on the owner's ruling of 8 September 2026, and it left this enum.

    case navSession = "nav.session"
    case navHelp = "nav.help"
    case navAccount = "nav.account"

    case sessionConnectionLost = "session.connection.lost"
    case sessionMicrophoneDenied = "session.microphone.denied"
    case sessionSpeechDenied = "session.speech.denied"
    case sessionNoAnswer = "session.no.answer"

    // Screen 1d, the pointer card (story 1.5). The eight fixed statements
    // are NOT here: they are change-controlled content in their own store and are
    // resolved through `ContentStore.statement(_:)`.
    case pointerEyebrow = "pointer.eyebrow"
    case pointerDismiss = "pointer.dismiss"
    case pointerBeyondScope = "pointer.beyond.scope"
    case pointerEmergency = "pointer.emergency"
    case pointerMedical = "pointer.medical"
    case pointerCall = "pointer.call"

    // Surface 1b, the vendor-permission sheet, and 1g's "AI & your data"
    // (story 1.8).
    //
    // `permission.vendor.body` is the one member-facing string in this product that NAMES THE
    // VENDOR, and it carries the three facts about the provider plus
    // the synthetic-clone sentence. It is ONE key on purpose: one
    // consent, one affirmative control.
    //
    // The wording of the body and of the voice-clone declaration is
    // the owner's and no agent may author it as final. None of it is bundled.
    case permissionVendorBody = "permission.vendor.body"
    case permissionVendorGrant = "permission.vendor.grant"
    case permissionVendorDecline = "permission.vendor.decline"
    case aidataVoiceclone = "aidata.voiceclone"
    case aidataTitle = "aidata.title"

    // Story 1.9, surface 1e. The coach's words as text, one tap away. Three
    // DRAFT keys, as the owner ruled the controls on the handset (8 September 2026): the
    // "show transcript" switch on the gear's settings sheet, "hide transcript" in the gear's
    // place while the transcript stands, and the sheet's heading, which is the gear's name.
    // The first shape's keys — `transcript.tab`, `transcript.keepopen`, `transcript.empty` —
    // are read by nothing and left this enum (the review of 8 September 2026). All of it
    // rides the owner's [M6] copy review.
    case transcriptShow = "transcript.show"
    case transcriptHide = "transcript.hide"
    case sessionSettings = "session.settings"
}
