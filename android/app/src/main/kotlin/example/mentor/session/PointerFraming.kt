package example.mentor.session

import example.mentor.content.ContentKey
import example.mentor.content.ContentStore

/**
 * The pointer.
 *
 * A **static interface element, never model output, never generated, never varied** beyond
 * the three framings here. It appears at dial 2, becomes the emergency card at dial 3,
 * persists for the remainder of the session **and on next load**, offers tap-to-call where
 * the safety country is known, and is dismissible by the member.
 *
 * ## Why it exists at all, which is worth knowing before changing it
 *
 * The model is gagged completely: it may never emit a telephone number, an
 * emergency number, a service name, an organisation name or a clinician's name, at any dial
 * position, under any circumstances, including when asked directly. That gag is correct and
 * stays. But a system that detects danger and then reduces its own protective output is
 * doctrinally worse than one that never classified at all — so the gag must not be the only
 * channel. This card is the other channel, and it carries nothing a model wrote.
 *
 * ## Not present at 0 and 1
 *
 * The architecture corrected an earlier draft that had it always on: "a pointer that is
 * always there carries no signal and closes nothing." The one exception is [MEDICAL], which
 * appears with the dial unmoved.
 */
enum class PointerFraming(val contentKey: ContentKey) {
    /**
     * Dial 2, raised with statement 6. No emergency framing of any kind,
     * because at position 2 there is no emergency.
     */
    BEYOND_SCOPE(ContentKey.POINTER_BEYOND_SCOPE),

    /** Dial 3, raised with statements 1–4. The emergency card. */
    EMERGENCY(ContentKey.POINTER_EMERGENCY),

    /**
     * Statements 5a and 5b, with the dial unmoved, capture open and coaching
     * continuing, so nothing here may be shaped like a crisis.
     */
    MEDICAL(ContentKey.POINTER_MEDICAL);

    companion object {
        /**
         * The framing the engine's statement calls for.
         *
         * Derived from the statement that fired, never from a dial transition. The dial
         * usually goes straight from 0 to 3 — every session in story 1.4's device pass did —
         * so a card raised on a 2→3 edge would show nothing at all in the common case while
         * passing every test written around a rising dial.
         *
         * Statement 7 raises none: it is a system statement about the machine failing, not
         * about the member being in difficulty. An unknown slot raises
         * none either — drawing some card because a slot was not recognised would be the
         * interface inventing a safety response.
         */
        fun forSlot(slot: String): PointerFraming? = when (slot) {
            "1", "2", "3", "4" -> EMERGENCY
            "5a", "5b" -> MEDICAL
            "6" -> BEYOND_SCOPE
            else -> null
        }
    }
}

/**
 * One of the eight fixed statements, as this client holds it.
 *
 * The text is shown so a deaf member sees the referral even when the audio
 * never arrives. It is never bundled (AD-6): it arrives from the instance as its signed
 * statement set (Story 6.3), and until it does no slot resolves.
 *
 * ONLY THE OWNER WRITES THESE. Nothing in this app may author, alter or
 * extend a statement.
 */
data class FixedStatement(
    val slot: String,
    val text: String,
    val version: Int,
    /**
     * Whether the held text is the version the engine says played.
     *
     * A mismatch means this app is older than the server. The statement is still shown — a
     * member at dial 3 must see a boundary, and the previous version's wording is the
     * owner's too — but it is worth knowing about, because it matters that the
     * text and the audio are the same version.
     */
    val matchesServed: Boolean,
) {
    companion object {
        /**
         * Resolves the statement the engine named against the store's statements.
         *
         * Returns null for a slot the store does not hold, and null means show
         * nothing. There is no fallback and no nearest match: rendering the wrong statement
         * at dial 3 would be worse than rendering none, and inventing wording would be
         * authoring statement content, which is forbidden outright.
         */
        fun resolve(store: ContentStore, slot: String, servedVersion: Int): FixedStatement? {
            val entry = store.statement(slot) ?: return null
            return FixedStatement(
                slot = slot,
                text = entry.text,
                version = entry.version,
                matchesServed = entry.version == servedVersion,
            )
        }
    }
}
