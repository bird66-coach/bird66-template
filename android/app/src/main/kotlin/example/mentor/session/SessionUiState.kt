package example.mentor.session

/**
 * What the session surface shows. Plain data, no Android types, no capture, no transport.
 *
 * The UI renders engine state and never decides it (EXPERIENCE.md, "Dial 2–3"). That
 * separation matters beyond tidiness: capture lives in one isolated module so the mode
 * never becomes an architecture, and 1.4's dial will
 * drive [isLive] from the engine rather than from a tap.
 */
data class SessionUiState(
    val destination: NavItem = NavItem.SESSION,
    val isLive: Boolean = false,

    /**
     * A quiet inline notice when the microphone has been refused. Not a modal and not
     * nagging (EXPERIENCE.md state pattern), and the session button beside it stays
     * never-disabled-looking either way (UX-DR6).
     */
    val microphoneDenied: Boolean = false,

    /** The connection dropped; capture pauses and the session resumes or is ended. */
    val connectionLost: Boolean = false,

    /**
     * The turn reached the server and produced nothing a member could hear.
     *
     * Its own state rather than a second use of [connectionLost], because they are
     * different facts and the owner caught the difference mattering: a dropped connection
     * means the session resumes, while this means the server had the turn and could not
     * answer it. There is no retry either way — a turn that did not arrive is never
     * silently replayed into a conversation that has moved on.
     */
    val noAnswer: Boolean = false,

    /**
     * This device cannot do on-device speech recognition, so no session can start here.
     *
     * Its own state rather than a reuse of [connectionLost], because they are different
     * facts and one of them is permanent: the networked path is forbidden, so
     * there is no fallback and nothing to wait for. Telling a member the connection
     * dropped would be a lie about a device that will never be able to do this
     * (TK-C2; owner flag 3).
     */
    val recognitionUnavailable: Boolean = false,

    /**
     * Capture is closed and holding, because the dial reached 2 or 3.
     *
     * Nothing is listening. The session is NOT over — the coach is still there and still
     * answers — and it reopens only when the member taps. Nothing checks in, nothing
     * prompts, nothing pursues.
     *
     * The engine decides this and the client renders it (UX-DR29). There is no
     * client-side rule that sets it.
     */
    val captureHeld: Boolean = false,

    /**
     * The fixed statement currently on screen, or null.
     *
     * "Every fixed statement must have a text equivalent, displayed at the
     * same moment as the audio." The policy calls this a SAFETY rule before an accessibility
     * one: a voice-first product whose referral exists only as audio fails completely for a
     * deaf member at the worst possible moment.
     *
     * Independent of the transcript setting (story 1.9) by design — that is a
     * preference, and this is not.
     */
    val statement: FixedStatement? = null,

    /**
     * The pointer, once raised.
     *
     * A static interface element, never model output, never generated, never varied beyond
     * its three framings. It persists for the remainder of the session AND on next load,
     * which is why its state lives on the server rather than here — this is the render.
     */
    val pointer: PointerFraming? = null,

    /**
     * The member's national emergency number, or null.
     *
     * Tap-to-call is offered "where the safety country is known". The country
     * comes from the server and is never derived here.
     */
    val pointerNumber: String? = null,

    /**
     * Whether session caps are suspended: the dial stands at 2 or 3,
     * or a medical referral has fired. Carried from the engine; nothing consumes it until
     * caps exist (story 3.10) and the abandoned-session timeout (TK-H).
     */
    val capsSuspended: Boolean = false,

    /**
     * Surface 1b is up, and the first session is waiting on it.
     *
     * Raised by a tap of the session button when this device holds no local note of a
     * grant, and lowered only by one of its two actions (UX-DR12). Nothing else on the
     * idle screen changes with it: no badge, no notice, nothing reflecting state
     * (UX-DR29 — identical on day 1 and day 400).
     */
    val permissionSheetShowing: Boolean = false,

    /**
     * "AI & your data" (1g) is open, reached by tapping the AI-disclosure eyebrow
     * (UX-DR7). The wording must be reachable inside the app.
     */
    val aiAndYourDataShowing: Boolean = false,

    /**
     * Both voices' lines this session, in order (story 1.9, surface 1e),
     * as the owner ruled it on the handset, 8 September 2026.
     *
     * One coach line per turn: the text of every frame the reply delivered, joined with a
     * space exactly as the server joins the delivered segments into the coach row — so the
     * line the screen shows IS the row the store holds. A statement frame adds nothing; a
     * held turn streams nothing and adds nothing; the greeting is an ordinary coach turn
     * and adds its line. One member line per turn sent: see [TranscriptLine].
     *
     * SESSION MEMORY ONLY. Cleared at session end, never written anywhere: the words are
     * special-category data the moment they are stored, and this client's
     * durable-storage guard refuses a second file that persists anything.
     */
    val transcript: List<TranscriptLine> = emptyList(),

    /** The settings sheet is up (the gear's sheet, story 1.9). */
    val settingsSheetShowing: Boolean = false,

    /**
     * The per-member always-on setting, as the server holds it. Read at
     * session start, written by the switch on the settings sheet and by "hide transcript",
     * default off. With it on, the lines stand above the session button from the first one
     * that arrives ([transcriptStands]); with it off the gear is the one way to the switch.
     * Closing the sheet never changes it (the owner's ruling on the handset, 8 September
     * 2026).
     */
    val transcriptKeepOpen: Boolean = false,

    /**
     * Practice is in progress (story 1.10): the coach's pre-rendered line is playing, or
     * the scripted silence after it is being held. Set BEFORE the line plays, so the
     * member's tap interrupts the line as well as the silence (owner ruling 2).
     *
     * NOT [captureHeld], and that is the whole design: [listening], the button, the caption
     * and the idle rule read exactly as during any coach reply — "no UI appears"
     * (EXPERIENCE.md) — and the held look is never borrowed by an ordinary coaching state.
     * What changes is only what the tap does.
     */
    val practiceHolding: Boolean = false,
) {
    /**
     * Whether the microphone is actually open — which is what the session surface draws.
     *
     * `isLive` alone is not that. A held session is still live: the hold closes the
     * listening and NOT the session, so both flags are true at dial 2 and 3 and the
     * microphone is shut.
     *
     * The story 1.4 device pass of 28 August 2026 found the surface reading `isLive`
     * directly, so a held session drew the live button and the caption "tap to end" while
     * nothing was listening. Two costs, and the second is the serious one: it told the
     * member they were being heard when they were not, at dial 3, which is the sharpest
     * moment in the product; and the tap it invited actually REOPENS capture, so the
     * control's own label described the opposite of what it did.
     *
     * [UX-DR29] The client renders engine state and never decides it. This is the render.
     */
    val listening: Boolean get() = isLive && !captureHeld

    /**
     * Whether the lines stand above the session button on the live screen (story 1.9, the
     * owner's ruling on the handset, 8 September 2026).
     *
     * Live, keep-open on, at least one line, and NO statement or pointer standing. The
     * pointer case was found on the owner's iPhone: at a statement the card sits below the
     * button in the centre column, and the lines stood over it. The rule makes the
     * pointer persistent and tap-to-call reachable, and that outranks a display
     * preference. The statement case is the owner's decision at the review, 8 September
     * 2026: the lines yield to ANY standing statement, a pointer or not — statement 7
     * raises none — so screen 1d is always the 1d layout, and the statement's text is
     * never squeezed between a list and the button at the largest type. The transcript
     * rule is still met, because the transcript stays one tap away: the gear takes the place of
     * "hide transcript" until the statement and the pointer are gone.
     */
    val transcriptStands: Boolean
        get() = isLive && transcriptKeepOpen && transcript.isNotEmpty() && pointer == null && statement == null

    /**
     * Whether the abandoned-session timer may run (owner's ruling, 30 August 2026).
     *
     * An open question makes respecting the dial 2–3 suspension a CONDITION of adding
     * this timeout at all, and the 5a/5b suspension comes with it by the same reasoning: a
     * silence timeout is cap-shaped — it ends a session on elapsed time — so it inherits the
     * suspension or it reintroduces the harm caps were suspended to prevent.
     * *"Being cut off mid-crisis by a cap is exactly the harm being avoided."*
     *
     * [captureHeld] covers dial 2 and 3. [capsSuspended] covers both that and the case the
     * dial cannot express — a medical referral moves no dial, so a member
     * who has just been told to see a doctor, with capture open and the coach still
     * answering, is the one this must not touch. Both are checked rather than one: the
     * header carrying the suspension could be lost, and the held state is the more local
     * fact.
     */
    val idleTimeoutApplies: Boolean
        get() = isLive && !captureHeld && !capsSuspended
}

/**
 * One line of the session's transcript (story 1.9): who said it, and what.
 *
 * Both voices, on the owner's ruling of 8 September 2026 amending UX-DR10's "coach's words
 * only": the member's words originate on this device and cross nowhere new, and a transcript
 * without them cannot be re-read. No timestamps, no counts. Session memory
 * only; never written.
 *
 * The member's line is what the recogniser heard at the moment the turn was sent, appended
 * BEFORE the send is accepted. So on a failed send it stands beside the connection-lost
 * notice with no turn-log row behind it — by the owner's decision at the review, 8 September
 * 2026: the member did say it, and a transcript that dropped their words because the server
 * was unreachable would be a transcript of the connection rather than of the session. The
 * coach's line, by contrast, is only ever what arrived, and so IS its row.
 */
data class TranscriptLine(val role: Role, val text: String) {
    enum class Role { MEMBER, COACH }
}
