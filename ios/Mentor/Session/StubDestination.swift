import SwiftUI

/// Help (2l) and account (1g), until Epic 4 builds them.
///
/// **A deliberate stub, and deliberately empty**: an unadorned cream surface with the
/// header standing alone. No illustration, no call to action, no invented content (story
/// 1.2 Dev Notes, "Scope boundaries that will tempt scope creep").
///
/// This is *not* EXPERIENCE.md's help pattern. That pattern makes "About this coaching"
/// (2m) always present and not owner-removable once 4.2 builds it (UX-DR27); putting a
/// version of it here would be inventing the surface a later story owns.
///
/// Nothing on this screen is a price, an upgrade control, or a link out to a purchase
/// (UX-DR33) — the account surface is where that temptation lives, and it is
/// absent here by construction rather than by remembering.
struct StubDestination: View {
    let title: ContentKey

    var body: some View {
        ZStack {
            // Cream, because this is administrative rather than the session. Grounds are
            // bound to surfaces, not to a setting (UX-DR3).
            Tokens.Colour.surfacePage
                .ignoresSafeArea()

            VStack(alignment: .leading, spacing: 0) {
                Text(verbatim: ContentStore.shared(title))
                    .font(Tokens.Typography.heading())
                    .foregroundStyle(Tokens.Colour.inkHeading)
                    .accessibilityAddTraits(.isHeader)
                Spacer()
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, Tokens.Layout.sidePadding)
            .padding(.top, Tokens.Space.step6)
        }
    }
}
