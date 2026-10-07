import SwiftUI

/// Surface 1g's "AI & your data" row, as a destination (story 1.8, AC #3).
///
/// The permission wording must be **reachable inside the app**, not
/// only shown once at the moment it is given. UX-DR7 makes the AI-disclosure eyebrow the
/// way in: tapping it opens this.
///
/// It carries three things, all of them versioned content:
///
///   - the permission wording, which must name the provider —
///     and this is the only member-facing string in the product that does;
///   - the declaration that the voice is a synthetic clone of a real
///     person, in the interface and never spoken;
///   - and nothing else.
///
/// # Display only
///
/// The wording may say the permission is withdrawable (FR-32). **There is no withdrawal
/// control here.** That is story 8.1's, and 8.1 is a store-conformance dependency of 8.5
/// under Apple guideline 5.1.1(ii) — "an easily accessible and understandable way to
/// withdraw consent" — rather than FR-32 hygiene, so it must not slip.
///
/// Deliberately absent, each with the story that owns it:
///   - the withdrawal control and the consent view (8.1)
///   - the account settings row that also reaches this (4.3)
///   - erasure and subject access (8.2)
///   - the terms-side copies of all of it (Epic 3)
///
/// This is the stub navigation 1.2 and 1.3 built, FILLED. It is not a rebuild: the account
/// and help destinations are still `StubDestination` until Epic 4.
struct AIAndYourData: View {
    var body: some View {
        ZStack {
            // Cream, because this is administrative rather than the session. Grounds are
            // bound to surfaces, not to a setting (UX-DR3).
            Tokens.Colour.surfacePage
                .ignoresSafeArea()

            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Space.step5) {
                    Text(verbatim: ContentStore.shared(.aidataTitle))
                        .font(Tokens.Typography.heading())
                        .foregroundStyle(Tokens.Colour.inkHeading)
                        .accessibilityAddTraits(.isHeader)

                    // The wording the member gave their permission against. It names the
                    // provider and carries the three facts.
                    Text(verbatim: ContentStore.shared(.permissionVendorBody))
                        .font(Tokens.Typography.body)
                        .foregroundStyle(Tokens.Colour.inkPrimary)
                        .fixedSize(horizontal: false, vertical: true)

                    // The synthetic-clone declaration. It also appears
                    // in the sentence above, on the sheet, so that it is disclosed at first
                    // exposure to the voice; this is its reachable-afterwards home.
                    Text(verbatim: ContentStore.shared(.aidataVoiceclone))
                        .font(Tokens.Typography.body)
                        .foregroundStyle(Tokens.Colour.inkPrimary)
                        .fixedSize(horizontal: false, vertical: true)

                    Spacer(minLength: 0)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Tokens.Layout.sidePadding)
                .padding(.top, Tokens.Space.step6)
                .padding(.bottom, Tokens.Space.step8)
            }
        }
    }
}
