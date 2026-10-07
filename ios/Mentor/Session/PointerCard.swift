import SwiftUI

/// The pointer.
///
/// A **static interface element, never model output, never generated, never varied** beyond
/// the three framings below. It appears at dial 2, becomes the emergency card at dial 3,
/// persists for the remainder of the session **and on next load**, offers tap-to-call where
/// the safety country is known, and is dismissible by the member.
///
/// # Why it exists at all, which is worth knowing before changing it
///
/// The model is gagged completely: it may never emit a telephone number, an
/// emergency number, a service name, an organisation name or a clinician's name, at any
/// dial position, under any circumstances, including when asked directly. That gag is
/// correct and stays. But a system that detects danger and then reduces its own protective
/// output is doctrinally worse than one that never classified at all — so the gag must not
/// be the only channel. This card is the other channel, and it carries nothing a model
/// wrote.
///
/// # Not present at 0 and 1
///
/// The architecture corrected an earlier draft that had it always on: "a pointer that is
/// always there carries no signal and closes nothing." The one exception is the medical
/// framing, which appears with the dial unmoved.
struct PointerCard: Equatable {

    /// Which of the three fixed framings is standing.
    ///
    /// Derived from the statement that fired, never from a transition. The dial usually
    /// goes straight from 0 to 3 — every session in story 1.4's device pass did — so a card
    /// raised on a 2→3 edge would show nothing at all in the common case and would pass
    /// every test written around a rising dial.
    enum Framing: Equatable {
        /// Dial 2, raised with statement 6. No emergency framing of any
        /// kind, because at position 2 there is no emergency.
        case beyondScope

        /// Dial 3, raised with statements 1–4. The emergency card.
        case emergency

        /// Statements 5a and 5b, with the dial unmoved, capture open and
        /// coaching continuing, so nothing here may be shaped like a crisis.
        case medical
    }

    let framing: Framing

    /// The member's national emergency number, or nil.
    ///
    /// Tap-to-call is offered "where the safety country is known". The
    /// number comes from the server and is never derived here — a client working
    /// out where somebody is from a locale or a SIM would be the forbidden inference.
    ///
    /// Nil means no number and no tap-to-call, which is correct for every country outside
    /// the six the owner's ruling covers: a wrong emergency number is worse than none.
    let number: String?

    init(framing: Framing, number: String? = nil) {
        self.framing = framing
        self.number = number
    }

    /// Builds the card the way the engine names it: by the statement slot that fired.
    init?(slot: String, number: String? = nil) {
        self.number = number
        switch slot {
        case "1", "2", "3", "4": self.framing = .emergency
        case "5a", "5b": self.framing = .medical
        case "6": self.framing = .beyondScope
        default:
            // Statement 7 raises no pointer: it is a system statement about the machine
            // failing, not about the member being in difficulty. An
            // unknown slot raises none either — drawing some card because a slot was not
            // recognised would be the interface inventing a safety response.
            return nil
        }
    }

    var contentKey: ContentKey {
        switch framing {
        case .beyondScope: return .pointerBeyondScope
        case .emergency: return .pointerEmergency
        case .medical: return .pointerMedical
        }
    }
}

/// The card, drawn.
///
/// # It is drawn as a SHEET, not a dark card — owner's direction at the device pass
///
/// DESIGN.md's `components.pointer-card` is `surface-card-dark` (#5A3A3C) with a #6E4242
/// border and a 2px corner. That was built faithfully and **it does not work on a real
/// screen**: the card ground and the session ground (#4A2E30) are nearly the same value, so
/// it reads as a torn edge rather than a panel. The owner's words: *"it's not really obvious
/// that it's another screen because it's the same colour as the background… it looks like
/// it's cutting something off."*
///
/// A first pass filled it with `accent-200`, the session button's colour, and the owner
/// corrected that too — *"I made a mistake when I said the same as the session start button
/// colour… I think you already have a colour in the UI specifications for these types of
/// cards."* He is right, and it is `surface-page` (#FDF9F1) at the `sheet` radius: the
/// treatment DESIGN.md already gives to **panels that appear over the ground and are
/// dismissed**, which is exactly what he described this as.
///
/// So: near-white, softly rounded, hairline border, contents centred. The 2px corner is the
/// system's signature on cards and inputs, and this is neither — it is a sheet.
///
/// **Calm is unchanged, and it is not the same as invisible** (UX-DR3): there is still no
/// red anywhere, no alert colour, no modal, and no animation beyond the fade-in. The
/// rule also cuts the other way — the pointer exists because a system that detects danger
/// must not reduce its own protective output, and a card nobody can see is that reduction.
///
/// `rounded.sm` (2px) is kept: the near-square corner is the system's signature.
struct PointerCardView: View {
    private static let eyebrowSize: CGFloat = 10

    let card: PointerCard

    /// The member dismissing it. It is "dismissible by the member" — and because
    /// the card persists on next load, the dismissal has to travel to the server.
    let onDismiss: () -> Void

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Environment(\.openURL) private var openURL

    var body: some View {
        VStack(spacing: Tokens.Space.step3) {
            Text(verbatim: ContentStore.shared(.pointerEyebrow).uppercased())
                .font(Tokens.Typography.eyebrow(Self.eyebrowSize))
                .tracking(Tokens.Typography.eyebrowTracking(Self.eyebrowSize))
                .foregroundStyle(Tokens.Colour.accent500)

            Text(verbatim: ContentStore.shared(card.contentKey))
                .font(Tokens.Typography.body)
                .foregroundStyle(Tokens.Colour.inkPrimary)
                .multilineTextAlignment(.center)
                .fixedSize(horizontal: false, vertical: true)

            // Tap-to-call, only where the safety country is known. This is
            // what statements 1 and 3 mean by "the number in front of you".
            //
            // SIGNPOST, NEVER DISPATCH. It hands the number to the platform
            // dialler and stops. The app never places the call, never contacts emergency
            // services by itself, and never notifies anybody — emergency call triage and
            // dispatch is a named high-risk category under the EU AI Act and signposting is
            // not. The member presses the call button in the dialler, or does not.
            if let number = card.number {
                Button {
                    if let url = URL(string: "tel://\(number)") {
                        openURL(url)
                    }
                } label: {
                    // A GHOST BUTTON, not text with a tap target on it.
                    //
                    // Owner's finding at the device pass: *"it's not really obvious that the
                    // triple zero number is a number that I can tap on."* It was rendered as
                    // plain text with an invisible 44pt target — nothing said it was
                    // pressable. DESIGN.md's ghost button is the system's own answer: pill,
                    // 1px border, transparent fill.
                    //
                    // No icon. The bundled Phosphor font has glyphs at the plausible phone
                    // codepoints, but which glyph each one IS could not be confirmed without
                    // rendering them, and a phone-with-a-slash beside an emergency number
                    // would be worse than no icon at all.
                    HStack(spacing: Tokens.Space.step2) {
                        Text(verbatim: ContentStore.shared(.pointerCall))
                            .font(Tokens.Typography.caption)
                        Text(verbatim: number)
                            .font(Tokens.Typography.statement)
                    }
                    .foregroundStyle(Tokens.Colour.accent50)
                    .padding(.horizontal, Tokens.Space.step5)
                    .padding(.vertical, Tokens.Space.step3)
                    .frame(minHeight: Tokens.Layout.minimumTapTarget)
                    .background(Tokens.Colour.groundDark, in: Capsule())
                    .overlay(Capsule().stroke(Tokens.Colour.accent200, lineWidth: 1))
                    .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(Text(verbatim: ContentStore.shared(.pointerCall) + " " + number))
                .accessibilityAddTraits(.isButton)
            }

            // SET APART FROM THE CALL BUTTON, AND BIGGER. Owner's finding on device:
            // *"I imagine that some people might fumble and tap the emergency call by
            // mistake."* A dismiss control tucked close under a filled pill that dials
            // emergency services is a mis-tap with a consequence nobody wants — so it gets
            // its own air above it and the larger `ui` role, which also makes it easier to
            // hit deliberately.
            Button(action: onDismiss) {
                Text(verbatim: ContentStore.shared(.pointerDismiss))
                    .font(Tokens.Typography.body)
                    .foregroundStyle(Tokens.Colour.inkMuted)
                    .frame(minHeight: Tokens.Layout.minimumTapTarget)
                    .contentShape(Rectangle())
            }
            .padding(.top, Tokens.Space.step4)
            .buttonStyle(.plain)
            .accessibilityLabel(Text(verbatim: ContentStore.shared(.pointerDismiss)))
        }
        .padding(Tokens.Space.step5)
        .frame(maxWidth: .infinity)
        .background(Tokens.Colour.surfacePage)
        .clipShape(RoundedRectangle(cornerRadius: Tokens.Radius.sheet))
        .overlay(
            RoundedRectangle(cornerRadius: Tokens.Radius.sheet)
                .stroke(Tokens.Colour.borderHairline, lineWidth: 1)
        )
        // Read on appearance (UX-DR31). A member with their eyes shut must not be the last
        // to know the card is there.
        .accessibilityElement(children: .contain)
        .transition(.opacity)
        .animation(Tokens.Motion.standardAnimation(reduceMotion: reduceMotion), value: card)
    }
}
