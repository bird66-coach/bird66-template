package example.mentor.session

import android.content.Context
import example.mentor.transport.ClientConfiguration

/**
 * The client half of the vendor-permission two-sided guard (story 1.8), at parity with iOS.
 *
 * The policy states the pattern this reuses, in the cohort's terms: *"The client does
 * not upload unless the cohort flag is set, and the server refuses… One check is not
 * enough."* Owner ruling 2 at story 1.8's read applies the same shape here.
 *
 * ## This is a note, not the record
 *
 * The record is `consent_records` on the server, and the server is the authority on every
 * turn. What this holds is a local note that this member, on this device, has granted —
 * enough for the client to know whether to raise the sheet before the first tap, which
 * there is no endpoint to ask about and deliberately none added.
 *
 * The consequences of it being only a note are the design, not a gap:
 *
 *  - A fresh install or a second device has no note, so the sheet rises again and a second
 *    grant row is written. **Duplicate grant rows are evidence, not error** —
 *    each proves a real affirmative act against a stated wording version.
 *  - If this note ever disagrees with the server, the server wins and the turn is refused.
 *    Nothing here can grant anything.
 *
 * ## Per member, per version
 *
 * Per member, because one device may be handed to somebody else and a note under a bare key
 * would answer for a person who never saw the sheet. Per version, because the wording is a
 * re-issuable versioned artefact (a vendor change is a foreseeable
 * event) and a note that did not say which version was granted could not tell a current
 * grant from a stale one.
 *
 * **Re-consent on a wording change is NOT built** (owner item 6, open). This records the
 * version so the machinery can be built without re-plumbing; it does not itself treat a
 * version bump as a withdrawal.
 *
 * It stores one integer. No audio, no transcript, no member content of any
 * kind reaches the device's storage, here or anywhere else in this client.
 */
object PermissionRecord {

    private const val FILE = "mentor.permission"

    /**
     * Whether this member has granted on this device, at the version currently displayed.
     *
     * **It fails CLOSED, and that needs saying because the obvious implementation does
     * not.** `getInt` returns its default for an absent key, so a bare equality would
     * report "granted" whenever the displayed version was ALSO 0 — which is the state
     * every build is in until the instance sends the permission wording. A version of zero
     * is not a version; it is the absence of one, and it can never match.
     */
    fun granted(context: Context, memberId: String, textVersion: Int): Boolean =
        textVersion >= 1 && preferences(context).getInt(key(memberId), 0) == textVersion

    /**
     * Whether the CURRENT member has granted, or false when there is no member yet.
     *
     * This is what the session surface asks. It deliberately does not take the transport:
     * whether a server is configured and whether the member has consented are unrelated
     * questions, and coupling them made an unconfigured build answer "not granted" for a
     * reason that had nothing to do with consent.
     */
    fun grantedByCurrentMember(context: Context, textVersion: Int): Boolean {
        val memberId = ClientConfiguration.current(context)?.memberId ?: return false
        return granted(context, memberId, textVersion)
    }

    /** Notes the grant for the CURRENT member, after the server has accepted it. */
    fun rememberCurrentMember(context: Context, textVersion: Int) {
        val memberId = ClientConfiguration.current(context)?.memberId ?: return
        remember(context, memberId, textVersion)
    }

    /**
     * Notes the grant locally. Called only after the SERVER has accepted it.
     *
     * The ordering matters: a note written first, on a grant the server never received,
     * would stop the sheet rising while every turn was refused — a screen that does
     * nothing, with no way for the member to find out why.
     */
    fun remember(context: Context, memberId: String, textVersion: Int) {
        preferences(context).edit().putInt(key(memberId), textVersion).apply()
    }

    /** Forgets the CURRENT member's note, or does nothing when there is no member yet. */
    fun forgetCurrentMember(context: Context) {
        val memberId = ClientConfiguration.current(context)?.memberId ?: return
        forget(context, memberId)
    }

    /**
     * Forgets the local note.
     *
     * Called by the session controller when the server refuses a turn with 403 (owner
     * ruling, 7 September 2026): the server is the authority, and a 403 says it holds no
     * grant for this member whatever the phone remembers. The note is dropped so the
     * sheet rises again on the next tap, which is the two-sided guard doing its job — a
     * note that outlived the server's record would stop the sheet rising while every turn
     * was refused, the exact screen-that-does-nothing [remember] exists to prevent.
     *
     * It is NOT a withdrawal control: withdrawal is a recorded act on the server and it is
     * story 8.1's, a store-conformance dependency of 8.5 under Apple guideline 5.1.1(ii)
     * and its Play equivalent. Forgetting a note withdraws nothing and records nothing.
     */
    fun forget(context: Context, memberId: String) {
        preferences(context).edit().remove(key(memberId)).apply()
    }

    private fun preferences(context: Context) =
        context.getSharedPreferences(FILE, Context.MODE_PRIVATE)

    private fun key(memberId: String) = "vendor.$memberId"
}
