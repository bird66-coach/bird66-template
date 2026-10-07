import Foundation

/// The client half of the vendor-permission two-sided guard (story 1.8).
///
/// The policy states the pattern this reuses, in the cohort's terms: *"The client
/// does not upload unless the cohort flag is set, and the server refuses… One check is not
/// enough."* Owner ruling 2 at story 1.8's read applies the same shape here.
///
/// # This is a note, not the record
///
/// The record is `consent_records` on the server, and the server is the authority on every
/// turn. What this holds is a local note that this member, on this device, has granted —
/// enough for the client to know whether to raise the sheet before the first tap, which
/// there is no endpoint to ask about and deliberately none added.
///
/// The consequences of it being only a note are the design, not a gap:
///
///   - A fresh install or a second device has no note, so the sheet rises again and a
///     second grant row is written. **Duplicate grant rows are evidence,
///     not error** — each proves a real affirmative act against a stated wording version.
///   - A member who deleted the app and reinstalled it is asked again. Being asked twice
///     is the failure worth having; the other one is a turn reaching a vendor.
///   - If this note ever disagrees with the server, the server wins and the turn is
///     refused. Nothing here can grant anything.
///
/// # Why it is stored per member and per version
///
/// Per member, because one device may be handed to somebody else and a note under a bare
/// key would answer for a person who never saw the sheet. Per version, because the wording
/// is a re-issuable versioned artefact (a vendor change is a
/// foreseeable event) and a note that did not say which version was granted could not tell
/// a current grant from a stale one.
///
/// **Re-consent on a wording change is NOT built** (owner item 6, open). This records the
/// version so that the machinery can be built without re-plumbing; it does not itself
/// treat a version bump as a withdrawal.
enum PermissionRecord {

    /// Whether this member has granted on this device, at the version currently displayed.
    ///
    /// **It fails CLOSED, and that needs saying because the obvious implementation does
    /// not.** `UserDefaults.integer(forKey:)` returns 0 for an absent key, so a bare
    /// equality would report "granted" whenever the displayed version was ALSO 0 — which
    /// is the state every build is in until the instance sends the permission wording. A
    /// version of zero is not a version; it is the absence of one, and it can never match.
    static func granted(memberID: String, textVersion: Int, defaults: UserDefaults = .standard) -> Bool {
        guard textVersion >= 1 else { return false }
        return defaults.integer(forKey: key(memberID)) == textVersion
    }

    /// Whether the CURRENT member has granted, or false when there is no member yet.
    ///
    /// This is what the session surface asks. It deliberately does not take the transport:
    /// whether a server is configured and whether the member has consented are unrelated
    /// questions, and coupling them made an unconfigured build answer "not granted" for a
    /// reason that had nothing to do with consent. CI caught that — the client tests run
    /// without a local configuration, and every session-start test failed for a reason
    /// that had nothing to do with what it was asserting.
    static func grantedByCurrentMember(textVersion: Int, defaults: UserDefaults = .standard) -> Bool {
        guard let memberID = ClientConfiguration.current?.memberID else { return false }
        return granted(memberID: memberID, textVersion: textVersion, defaults: defaults)
    }

    /// Notes the grant for the CURRENT member, after the server has accepted it.
    static func rememberCurrentMember(textVersion: Int, defaults: UserDefaults = .standard) {
        guard let memberID = ClientConfiguration.current?.memberID else { return }
        remember(memberID: memberID, textVersion: textVersion, defaults: defaults)
    }

    /// Notes the grant locally. Called only after the SERVER has accepted it.
    ///
    /// The ordering matters: a note written first, on a grant the server never received,
    /// would stop the sheet rising while every turn was refused — a screen that does
    /// nothing, with no way for the member to find out why.
    static func remember(memberID: String, textVersion: Int, defaults: UserDefaults = .standard) {
        defaults.set(textVersion, forKey: key(memberID))
    }

    /// Forgets the note for the CURRENT member. See `forget(memberID:)` for who calls it.
    static func forgetCurrentMember(defaults: UserDefaults = .standard) {
        guard let memberID = ClientConfiguration.current?.memberID else { return }
        forget(memberID: memberID, defaults: defaults)
    }

    /// Forgets the local note.
    ///
    /// **Called by the session surface when the server refuses a turn with 403** (owner
    /// ruling, 7 September 2026): the device believed it had granted and the server — the
    /// authority — says it has not, so the note is wrong and the sheet rises again on the
    /// next tap. That is the two-sided guard doing its job, not an error path:
    /// "one check is not enough", and this is what the second check costs the
    /// client when the first was mistaken. The tests reach it too.
    ///
    /// It is NOT a withdrawal control: withdrawal is a recorded act on the server and it is
    /// story 8.1's, a store-conformance dependency of 8.5 under Apple guideline 5.1.1(ii).
    /// Forgetting a note withdraws nothing and records nothing.
    static func forget(memberID: String, defaults: UserDefaults = .standard) {
        defaults.removeObject(forKey: key(memberID))
    }

    private static func key(_ memberID: String) -> String {
        "mentor.permission.vendor.\(memberID)"
    }
}
