import SwiftUI

/// The bottom nav: three items, and nothing else ever (UX-DR9).
///
/// **Never badged, never dotted** (EXPERIENCE.md; UX-DR9). There is no badge view in this
/// file and no count anywhere in the app — a count is a banned element
/// (UX-DR4) and a dot on "session" would be the product asking to be opened, which this
/// product does not do.
///
/// It **fades out over 400ms when a session goes live and returns at session end**
/// (UX-DR9). The fade lives in `SessionView`, which owns the state that drives it.
struct BottomNav: View {
    enum Item: CaseIterable {
        case session
        case help
        case account

        var key: ContentKey {
            switch self {
            case .session: .navSession
            case .help: .navHelp
            case .account: .navAccount
            }
        }

        /// Phosphor Light, the only icon weight in the system (UX-DR2).
        ///
        /// The UX contract names the three destinations but no glyphs, so these are an
        /// engineering choice recorded in the Dev Agent Record rather than a contract
        /// value being followed.
        var icon: Tokens.Icon {
            switch self {
            case .session: .microphone
            case .help: .question
            case .account: .user
            }
        }
    }

    let selected: Item
    let onDark: Bool
    let select: (Item) -> Void

    var body: some View {
        HStack(spacing: 0) {
            ForEach(Item.allCases, id: \.self) { item in
                Button { select(item) } label: {
                    VStack(spacing: Tokens.Space.step1) {
                        PhosphorIcon(glyph: item.icon, size: Tokens.Icon.navSize)
                        Text(verbatim: ContentStore.shared(item.key))
                            // DESIGN.md components.bottom-nav sets the ui role at 11px.
                            // That is below DESIGN.md's own 13px floor for muted inks, and
                            // the two specs disagree. The component spec is followed and
                            // the conflict is recorded for the contract's owner rather
                            // than resolved here (owner flag 8). Dynamic type still
                            // scales it, so a member who needs larger text gets it.
                            .font(Tokens.Typography.ui(11))
                    }
                    .foregroundStyle(item == selected ? activeInk : inactiveInk)
                    // ≥ 44pt tap targets (NFR-14, UX-DR31). The label is small; the
                    // target it sits in is not.
                    .frame(maxWidth: .infinity, minHeight: Tokens.Layout.minimumTapTarget)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(Text(verbatim: ContentStore.shared(item.key)))
                .accessibilityAddTraits(item == selected ? [.isButton, .isSelected] : .isButton)
            }
        }
        .padding(.vertical, Tokens.Space.step2)
        .background(alignment: .top) {
            ZStack(alignment: .top) {
                bar
                Rectangle()
                    .fill(topBorder)
                    .frame(height: 1)
            }
        }
    }

    // DESIGN.md components.bottom-nav. Surface-bound like everything else: the dark
    // treatment belongs to the session, the light one to the administrative surfaces.
    // There is no user-selectable theme (UX-DR3).
    private var activeInk: Color { onDark ? Tokens.Colour.accent50 : Tokens.Colour.inkHeading }
    private var inactiveInk: Color { onDark ? Tokens.Colour.inkMutedDark : Tokens.Colour.inkMuted }

    private var bar: some View {
        (onDark ? Tokens.Colour.groundDeepest.opacity(0.5) : Tokens.Colour.surfaceAlt)
            .ignoresSafeArea(edges: .bottom)
    }

    private var topBorder: Color {
        onDark ? Tokens.Colour.accent200.opacity(0.22) : Tokens.Colour.borderHairline
    }
}
