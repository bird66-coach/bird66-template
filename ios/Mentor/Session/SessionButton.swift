import SwiftUI

/// The session button — the loudest element on any screen, and the only one.
///
/// One component with two states rather than two components, because DESIGN.md gives
/// both the same 112px geometry and UX-DR6 describes one contract: the geometry holds
/// still and the fill, halo and glyph change around it. Two components would drift.
///
/// **Never disabled-looking** (UX-DR6, closing clause). There is no disabled appearance
/// in this file at all. If a session cannot start, tapping raises the relevant sheet or
/// notice — the button does not go grey and refuse, because a member reaching for the one
/// control in the room and finding it dead is the opposite of what this surface is for.
struct SessionButton: View {
    enum State: CaseIterable {
        case idle
        case live

        /// The caption below the button, and the button's own VoiceOver label.
        ///
        /// It lives on the state rather than at the call site because UX-DR6 is one
        /// contract over two states: the geometry holds still and the fill, halo, glyph
        /// and caption change together. Split across two files they drift.
        var captionKey: ContentKey {
            switch self {
            case .idle: .sessionIdleCaption
            case .live: .sessionLiveCaption
            }
        }

        /// DESIGN.md "Components", session button: the idle caption is
        /// `{colors.accent-100}` and the live caption is `{colors.ink-muted-dark}`.
        ///
        /// Both were `accent-50` until the task F5 pass measured them against the spec.
        /// Neither was a contrast failure — that is precisely why reading the screen
        /// could not catch it, and why the pair is asserted in a test now.
        var captionInk: Color {
            switch self {
            case .idle: Tokens.Colour.accent100
            case .live: Tokens.Colour.inkMutedDark
            }
        }
    }

    let state: State
    let action: () -> Void

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @SwiftUI.State private var pressed = false
    @SwiftUI.State private var breathing = false

    private var diameter: CGFloat { Tokens.Layout.sessionButtonDiameter }

    var body: some View {
        Button(action: action) {
            face
                // The face is exactly 112pt and the halo is drawn behind it as a
                // background, which takes no part in layout. As siblings in a stack the
                // rings would have set the size instead, and the button would quietly
                // render half again as large as the spec — which is what happened first.
                .frame(width: diameter, height: diameter)
                // The whole 112pt disc is the tap target, in BOTH states.
                //
                // Without this the live state was almost untappable, and the reason is
                // invisible: `.idle` draws `Circle().fill`, which hit-tests across its
                // whole area, while `.live` draws `Circle().strokeBorder` plus a 14pt
                // glyph — and a stroked shape has no interior for hit-testing. The
                // tappable region in a live session was a 1.5pt ring at the circumference
                // and a 14pt square in the middle, so starting a session always worked and
                // ending one took several attempts. Reported from the device as "seemed
                // hard to tap mic closed, tapped several times".
                //
                // It also broke task B6's ≥44pt tap target while the button still measured
                // 112pt on screen and in every render test. Nothing about the drawing was
                // wrong; only what could be touched.
                .contentShape(Circle())
                .background { halo }
                .scaleEffect(pressed ? Tokens.Motion.pressScale : 1)
                .animation(.easeOut(duration: Tokens.Motion.pressDuration), value: pressed)
        }
        .buttonStyle(.plain)
        // The press feedback is scale only — 0.98 over 80ms (UX-DR4). No bounce, no
        // spring, no haptic flourish.
        .simultaneousGesture(
            DragGesture(minimumDistance: 0)
                .onChanged { _ in pressed = true }
                .onEnded { _ in pressed = false }
        )
        .accessibilityLabel(Text(verbatim: accessibilityLabel))
        .accessibilityAddTraits(.isButton)
        .onAppear { startBreathingIfLive() }
        .onChange(of: state) { _, _ in startBreathingIfLive() }
    }

    // MARK: - Geometry

    /// Two soft halo rings, drawn as strokes outside the face rather than as shadows, so
    /// nothing here is the one card shadow the system allows (UX-DR3).
    @ViewBuilder private var halo: some View {
        // DESIGN.md gives these as box-shadow spreads — `0 0 0 14px rgba(...)` is a 14pt
        // band lying outside the circle's edge — so each is a stroke of that width on a
        // circle grown by twice it.
        let rings: [(width: CGFloat, opacity: Double)] = state == .idle
            ? [(14, 0.12), (30, 0.05)]   // DESIGN.md components.session-button-idle
            : [(22, 0.09), (48, 0.04)]   // DESIGN.md components.session-button-live

        ZStack {
            ForEach(Array(rings.enumerated()), id: \.offset) { _, ring in
                Circle()
                    .strokeBorder(Tokens.Colour.accent200.opacity(ring.opacity), lineWidth: ring.width)
                    .frame(
                        width: diameter + ring.width * 2,
                        height: diameter + ring.width * 2
                    )
            }
        }
        .opacity(breathingOpacity)
    }

    @ViewBuilder private var face: some View {
        switch state {
        case .idle:
            // Filled accent-200 circle. No label on the button itself; the caption sits
            // below it (DESIGN.md).
            Circle().fill(Tokens.Colour.accent200)
        case .live:
            ZStack {
                Circle().strokeBorder(Tokens.Colour.accent200, lineWidth: 1.5)
                // A 14px square stop glyph with the small 2px radius. A square, not a
                // waveform and not a level meter — both are banned outright (UX-DR4).
                RoundedRectangle(cornerRadius: Tokens.Radius.sm)
                    .fill(Tokens.Colour.accent200)
                    .frame(width: 14, height: 14)
            }
        }
    }

    // MARK: - Breathing

    /// The live ring breathes: a 600ms opacity cycle (UX-DR4).
    ///
    /// **It holds static under reduced motion** rather than slowing down. A member who
    /// has asked the system for less movement has asked for none of this, and a gentler
    /// pulse is still a pulse (NFR-14, UX-DR31).
    private var breathingOpacity: Double {
        guard state == .live, !reduceMotion else { return 1 }
        return breathing ? 0.45 : 1
    }

    private func startBreathingIfLive() {
        guard state == .live, !reduceMotion else {
            breathing = false
            return
        }
        withAnimation(.easeInOut(duration: Tokens.Motion.breathe).repeatForever(autoreverses: true)) {
            breathing = true
        }
    }

    // MARK: - Accessibility

    /// The button's own caption is its label, which is also what a sighted member reads
    /// below it — so the state change announces itself the moment the caption changes,
    /// with no second string invented for the screen reader to say. The session surface
    /// must be usable with eyes shut (EXPERIENCE.md), so this is the
    /// governing constraint rather than a nicety: a member who cannot see the ring must
    /// still know the room went live.
    ///
    /// Read from content, never written here (UX-DR34) — VoiceOver text is member-facing
    /// copy and awaits the same sign-off as anything on screen.
    private var accessibilityLabel: String {
        ContentStore.shared(state.captionKey)
    }
}
