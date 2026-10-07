import SwiftUI

/// Surface 1b: the vendor-permission sheet (story 1.8).
///
/// It rises on the first tap of the session button when nothing is recorded, and it blocks
/// the first session until it is answered. **Its two actions are the only exits**
/// (UX-DR12): there is no drag handle, swipe-down does nothing, a tap on the scrim does
/// nothing, and on Android system back does nothing either.
///
/// `DESIGN.md` Amendment 2 (4 September 2026, owner ruling 4) records why the handle is
/// omitted here and kept everywhere else: the `sheets` component gives every bottom sheet a
/// handle, and a handle that does not drag is an affordance that lies — it invites the
/// gesture the contract forbids, and a member fumbles at it before finding the two real
/// exits. The transcript sheet (1e) keeps its handle, because it is dismissible and the
/// handle is honest there.
///
/// # What this sheet is not
///
/// It is **not** the Article 9 processing consent. That is a signup act on the web (surface
/// 2e, story 3.3), separately versioned and separately recorded, and both are
/// required. One tap can never affirm two, which is why there is
/// exactly ONE affirmative control here and why the decline is not a second consent.
///
/// It is **not** an intake step. That question is closed: there is no initial grading
/// or assessment of any member, no questionnaire and no first-run script. Nothing may be
/// added to this sheet that asks the member anything about themselves.
///
/// It does not discharge the AI-disclosure label either. A one-time sheet cannot: that label is
/// persistent and visual and lives on the session surface. Both exist; neither substitutes.
struct PermissionSheet: View {
    let grant: () -> Void
    let decline: () -> Void

    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Space.step5) {
            // The heading, added at the owner's finding on the iPhone pass of 6 September
            // 2026: the surface the eyebrow opens is headed and this one was not, so the
            // same message arrived named in one place and unnamed in the other.
            //
            // It is the SAME content key as that surface's heading, not a second string
            // saying the same thing. One key cannot drift from itself, and the two
            // surfaces carry the same wording because they are the same subject met twice
            // — once before the first word, once whenever the member looks again.
            Text(verbatim: ContentStore.shared(.aidataTitle))
                .font(Tokens.Typography.heading())
                .foregroundStyle(Tokens.Colour.inkHeading)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityAddTraits(.isHeader)

            // The wording names the provider, says its safety systems
            // scan for content indicating risk, and says flagged content may be read by a
            // small approved team there; it adds that the voice is a
            // synthetic clone of a real person. All of it is ONE content key, so one tap
            // affirms one thing.
            //
            // Content, never a code constant (UX-DR34, NFR-18) — and the client's contract
            // tests refuse a member-facing string literal in this layer.
            Text(verbatim: ContentStore.shared(.permissionVendorBody))
                .font(Tokens.Typography.body)
                .foregroundStyle(Tokens.Colour.inkPrimary)
                // No line spacing set here: DESIGN.md has no token for it, and no other
                // body text on the surface carries one. An earlier value was a line-height
                // ratio times four — an invented number — and it was removed at the
                // 7 September 2026 review.
                // It must WRAP and never truncate, at every dynamic type size. A
                // disclosure cut off mid-sentence is not a disclosure (NFR-14, UX-DR31).
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityAddTraits(.isStaticText)

            VStack(spacing: Tokens.Space.step4) {
                // The affirmative control: a full-width pill primary (DESIGN.md
                // "Buttons" — full-width primaries on mobile sheets and forms).
                Button(action: grant) {
                    Text(verbatim: ContentStore.shared(.permissionVendorGrant))
                        .font(Tokens.Typography.ui)
                        // `surface-page`, the cream, on `accent-500` — the same ink the
                        // Android sheet uses on its pill. There is no pure white in the
                        // system (`Tokens.Colour` names `lightestPaper` for exactly this
                        // reach), and the colour-contract test now refuses `.white`.
                        .foregroundStyle(Tokens.Colour.surfacePage)
                        .frame(maxWidth: .infinity)
                        .frame(minHeight: Tokens.Layout.minimumTapTarget)
                }
                .background(Tokens.Colour.accent500)
                .clipShape(Capsule())
                .accessibilityLabel(Text(verbatim: ContentStore.shared(.permissionVendorGrant)))
                .accessibilityAddTraits(.isButton)

                // The other exit: a quiet text action. No
                // confirm-shaming, so declining is plain and costs nothing — no "are you
                // sure", no explanation of what they are missing, no second ask.
                Button(action: decline) {
                    Text(verbatim: ContentStore.shared(.permissionVendorDecline))
                        .font(Tokens.Typography.body)
                        .foregroundStyle(Tokens.Colour.inkMuted)
                        .frame(maxWidth: .infinity)
                        .frame(minHeight: Tokens.Layout.minimumTapTarget)
                }
                .accessibilityLabel(Text(verbatim: ContentStore.shared(.permissionVendorDecline)))
                .accessibilityAddTraits(.isButton)
            }
        }
        .padding(Tokens.Space.step5)
        .frame(maxWidth: .infinity, alignment: .leading)
        // DESIGN.md `components.sheet`: cream page surface, 12px TOP corners only.
        // No drag handle — Amendment 2, and it is the whole point of this surface.
        .background(
            UnevenRoundedRectangle(
                topLeadingRadius: Tokens.Radius.sheet,
                bottomLeadingRadius: 0,
                bottomTrailingRadius: 0,
                topTrailingRadius: Tokens.Radius.sheet
            )
            .fill(Tokens.Colour.surfacePage)
        )
        // The whole sheet is one accessibility container, read on appearance (NFR-14,
        // UX-DR31): a member using VoiceOver meets the disclosure before the controls.
        .accessibilityElement(children: .contain)
        .transaction { transaction in
            // Reduced motion collapses the rise to an immediate state change rather than a
            // faster one (UX-DR4, NFR-14).
            if reduceMotion { transaction.animation = nil }
        }
    }
}

/// The scrim the sheet sits over.
///
/// DESIGN.md "Elevation & Depth": sheets over the dark ground use a scrim
/// (`rgba(46,28,30,.55)`) rather than shadow. It is drawn here rather than by SwiftUI's own
/// `.sheet`, because a system sheet brings a drag handle and an interactive dismiss with
/// it, and UX-DR12 forbids both on this surface. Presenting one and then trying to disable
/// its gestures is how a sheet ends up nearly undismissible instead of properly so.
///
/// **It is deliberately not tappable.** A scrim tap is a dismissal, and this sheet has two
/// exits and no third.
struct PermissionScrim: View {
    var body: some View {
        Tokens.Colour.groundDeepest
            .opacity(0.55)
            .ignoresSafeArea()
            // Swallows every touch that is not on the sheet, so nothing behind it can be
            // reached — and does nothing with them.
            .contentShape(Rectangle())
            .accessibilityHidden(true)
    }
}
