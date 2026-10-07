package example.mentor.content

import android.content.Context

/**
 * Copy as content, not constants (UX-DR34, NFR-18).
 *
 * Every member-facing string in this app is a key resolved here. There is no
 * member-facing string literal anywhere in the UI code, because copy is product speech
 * pending the owner's sign-off, which a code constant quietly
 * forecloses.
 *
 * ## Where the copy comes from
 *
 * The client bundles no content snapshot. It holds only the interface labels the scaffold's
 * UX contract states ([CONTRACT_LABELS] below), each DRAFT, as EXPERIENCE.md principle 4
 * ships them: interface wording the operator may edit. The table is code, but each row
 * still carries its version and its DRAFT state. Everything else — the AI disclosure, the
 * permission sheet, the notices, the transcript controls, the service notification, and the
 * fixed statements — is the instance's to send, and nothing fetches it yet ([refresh]
 * below). AD-6 keeps crisis statements, resources, lexicon, disclosure text and the
 * classifier out of every client (Stories 5.10 and 6.8 for the disclosure, 6.3 for the
 * statements, and Epic 10 for the shells). Until it arrives, a key with no row resolves to
 * the empty string and a statement slot to nothing.
 *
 * The iOS client holds the same table in `ContentStore.swift`, and `ContractLabelsTest`
 * holds both to the contract and to each other.
 *
 * ## The server refresh interposes here
 *
 * [refresh] is where the client would fetch current content, so a versioned row edited on
 * the instance reaches members without an app release. It is **not built yet** and is named
 * rather than stubbed.
 */
class ContentStore private constructor(
    private val entries: Map<String, Entry>,
    private val statements: Map<String, Entry> = emptyMap(),
) {

    data class Entry(val text: String, val version: Int, val state: String) {
        /**
         * UX-DR34: DRAFT copy has not been signed off by the owner. Nothing in this story
         * has been, and nothing from this story reaches a member (the gate is story
         * 1.11), so every row is DRAFT and that is correct rather than a gap.
         */
        val isDraft: Boolean get() = state == "DRAFT"
    }

    /**
     * Resolves a key.
     *
     * An unknown key returns the empty string rather than the key itself or invented
     * wording. Showing a member a raw key would show them something nobody wrote, and
     * inventing a fallback sentence would be an agent authoring product speech. Empty is
     * visible in review and says nothing false.
     */
    operator fun get(key: ContentKey): String = entries[key.id]?.text ?: ""

    fun entry(key: ContentKey): Entry? = entries[key.id]

    /**
     * One of the eight fixed statements, by slot.
     *
     * The engine names which statement fired; this is where its words come
     * from, so a deaf member sees the referral even when the audio never arrives. The words
     * are never bundled (AD-6): they arrive from the instance as its signed statement set
     * (Story 6.3), and until they do no slot resolves.
     *
     * ONLY THE OWNER WRITES THESE. Nothing in this app may author,
     * alter or extend one.
     *
     * Returns null for a slot this store does not hold, and null means show nothing — there
     * is no fallback and no nearest match.
     */
    fun statement(slot: String): Entry? = statements[slot]

    companion object {
        /**
         * The interface labels the scaffold's UX contract states, for keys this client reads
         * (EXPERIENCE.md, `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/`).
         * Each is DRAFT at version 1, as the contract marks its own copy (principle 4, `:19`).
         *
         * The crisis card's eyebrow is not here, although the contract states it: it heads
         * the resource entries AD-6 keeps out of the client.
         */
        val CONTRACT_LABELS: Map<String, Entry> = mapOf(
            "nav.session" to Entry("session", 1, "DRAFT"), // EXPERIENCE.md:26
            "nav.help" to Entry("help", 1, "DRAFT"), // EXPERIENCE.md:26
            "nav.account" to Entry("account", 1, "DRAFT"), // EXPERIENCE.md:26
            "session.idle.caption" to Entry("tap when you're ready", 1, "DRAFT"), // EXPERIENCE.md:61
            "session.live.caption" to Entry("tap to end", 1, "DRAFT"), // EXPERIENCE.md:73
            "session.connection.lost" to Entry("the connection was lost", 1, "DRAFT"), // EXPERIENCE.md:77
            "aidata.title" to Entry("AI and your data", 1, "DRAFT"), // EXPERIENCE.md:57
        )

        private val contractStore = ContentStore(CONTRACT_LABELS)

        /**
         * The store the app runs: the contract's labels and no statement. [context] is
         * unused now that nothing is read from assets; the signature stays because
         * `SessionActivity`, [SessionController] and `TurnTransportDeviceTest` pass one.
         */
        @Suppress("UNUSED_PARAMETER")
        fun from(context: Context): ContentStore = contractStore

        /** For tests: a store over explicit rows, with no asset and no context. */
        fun of(entries: Map<String, Entry>, statements: Map<String, Entry> = emptyMap()) =
            ContentStore(entries, statements)
    }
}

/**
 * The keys this client uses.
 *
 * A key exists here only when a built surface needs it. Closed, so reaching for a string
 * the content store has never heard of does not compile — the cheapest available guard
 * against a literal creeping back into a screen.
 *
 * Android reads two keys iOS does not (the foreground-service notification and the
 * no-on-device-recognition notice). Neither has a row in the client.
 */
enum class ContentKey(val id: String) {
    /** The AI disclosure. */
    SESSION_DISCLOSURE_EYEBROW("session.disclosure.eyebrow"),

    SESSION_IDLE_CAPTION("session.idle.caption"),
    SESSION_LIVE_CAPTION("session.live.caption"),
    // `session.live.done` has no key: the "done" control was removed on the owner's ruling
    // of 8 September 2026.

    NAV_SESSION("nav.session"),
    NAV_HELP("nav.help"),
    NAV_ACCOUNT("nav.account"),

    SESSION_CONNECTION_LOST("session.connection.lost"),
    SESSION_MICROPHONE_DENIED("session.microphone.denied"),
    SESSION_NO_ANSWER("session.no.answer"),

    /**
     * The two Android-only strings.
     *
     * Neither situation exists on iOS, so neither is a duplicate of a 1.2 key: the
     * platform mandates a persistent notification for a microphone foreground service,
     * and a device without on-device recognition cannot run a session at all because
     * the networked path is forbidden.
     */
    SESSION_SERVICE_NOTIFICATION("session.service.notification"),
    SESSION_RECOGNITION_UNAVAILABLE("session.recognition.unavailable"),

    // Screen 1d, the pointer card (story 1.5). The eight fixed statements
    // are NOT here: they are change-controlled content in their own store and are
    // resolved by slot through [ContentStore.statement].
    POINTER_EYEBROW("pointer.eyebrow"),
    POINTER_DISMISS("pointer.dismiss"),
    POINTER_BEYOND_SCOPE("pointer.beyond.scope"),
    POINTER_EMERGENCY("pointer.emergency"),
    POINTER_MEDICAL("pointer.medical"),
    POINTER_CALL("pointer.call"),

    // Surface 1b, the vendor permission sheet, and 1g's "AI & your data"
    // (story 1.8).
    //
    // `permission.vendor.body` is the one member-facing string in this product that NAMES THE
    // VENDOR, and it carries the three required facts plus
    // the synthetic-clone sentence. It is ONE key on purpose: one
    // consent, one affirmative control.
    //
    // The wording of the body and of the voice-clone declaration is
    // the owner's and no agent may author it as final. None of it is bundled.
    PERMISSION_VENDOR_BODY("permission.vendor.body"),
    PERMISSION_VENDOR_GRANT("permission.vendor.grant"),
    PERMISSION_VENDOR_DECLINE("permission.vendor.decline"),
    AIDATA_VOICECLONE("aidata.voiceclone"),
    AIDATA_TITLE("aidata.title"),

    // Story 1.9, surface 1e. The words as text, one tap away — the controls
    // as the owner ruled them on the handset, 8 September 2026. Three DRAFT keys: the
    // settings sheet's heading, which is also the gear's name; its one row, the "show
    // transcript" switch; and "hide transcript", which stands in for the gear while the
    // lines stand. The superseded shape's `transcript.tab`, `transcript.keepopen` and
    // `transcript.empty` are named by nothing here, so nothing can render them.
    TRANSCRIPT_SHOW("transcript.show"),
    TRANSCRIPT_HIDE("transcript.hide"),
    SESSION_SETTINGS("session.settings"),
}
