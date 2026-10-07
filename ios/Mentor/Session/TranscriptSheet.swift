import SwiftUI

/// One line of the session's transcript (story 1.9): who said it, and what.
///
/// Both voices, on the owner's ruling of 8 September 2026 amending UX-DR10's "coach's
/// words only": the member's words originate on this device and cross nowhere new, and a
/// transcript without them cannot be re-read. No timestamps, no counts.
/// Session memory only; never written.
///
/// A coach line is the text of the reply's frames, joined as the server joins them into
/// the coach row, so it IS the row the store holds. A member line is what the recogniser
/// heard at the moment the turn was sent, appended BEFORE the send is accepted — so on a
/// failed send it stands beside the connection-lost notice with no turn-log row behind
/// it. That is by the owner's decision at the review, 8 September 2026: the member did
/// say it, and a transcript that dropped their words because the network did is not the
/// transcript they spoke.
struct TranscriptLine: Equatable, Sendable {
    enum Role: Equatable, Sendable { case member, coach }
    let role: Role
    var text: String
}

/// The settings sheet (story 1.9), reached from the gear on the live screen.
///
/// One row: "show transcript" with a switch that shows the per-member transcript setting
/// as the server holds it (the owner's ruling on the handset: a toggle here, so its state
/// is legible; "hide transcript" on the live screen turns the same setting off, and the
/// switch reads off next time). Only as tall as its contents. A dismissible sheet, so the
/// platform's own handle and swipe (DESIGN.md Amendment 2); HEADED, because it is reached
/// from a control that names nothing — Amendment 3's own test — and the heading is the
/// gear's name.
struct SettingsSheet: View {
    @Bindable var model: SessionSurface

    /// The sheet's content height, measured once laid out. SEEDED with an estimate from the
    /// tokens — one heading line, the row's minimum tap target, the spacing between and the
    /// padding around — rather than zero, so the first frame presents near its final detent
    /// instead of at the floor and then jumping (the review of 8 September 2026). The
    /// measured value takes over as soon as it lands.
    @State private var contentHeight: CGFloat = Self.estimatedContentHeight

    private static let estimatedContentHeight: CGFloat =
        Tokens.Typography.headingSize * Tokens.Typography.LineHeight.heading
        + Tokens.Space.step5
        + Tokens.Layout.minimumTapTarget
        + Tokens.Space.step5 * 2

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Space.step5) {
            Text(verbatim: ContentStore.shared(.sessionSettings))
                .font(Tokens.Typography.heading())
                .foregroundStyle(Tokens.Colour.inkHeading)
                .accessibilityAddTraits(.isHeader)

            ShowTranscriptToggle(isOn: Binding(
                get: { model.transcriptKeepOpen },
                set: { model.setTranscriptKeepOpen($0) }
            ))
        }
        .padding(Tokens.Space.step5)
        .frame(maxWidth: .infinity, alignment: .topLeading)
        // Measured, so the sheet is as tall as its one heading and one row and no taller
        // (the owner's finding on the handset: a half-screen sheet was mostly empty).
        .background(GeometryReader { proxy in
            Color.clear.preference(key: SettingsSheetHeight.self, value: proxy.size.height)
        })
        .onPreferenceChange(SettingsSheetHeight.self) { contentHeight = $0 }
        .presentationDragIndicator(.visible)
        .presentationDetents([.height(max(contentHeight + Tokens.Space.step6, Tokens.Layout.minimumTapTarget * 2))])
        .presentationBackground(Tokens.Colour.surfacePage)
        .presentationCornerRadius(Tokens.Radius.sheet)
        .accessibilityElement(children: .contain)
    }
}

private struct SettingsSheetHeight: PreferenceKey {
    static let defaultValue: CGFloat = 0
    static func reduce(value: inout CGFloat, nextValue: () -> CGFloat) { value = max(value, nextValue()) }
}

/// The "show transcript" row: the per-member setting, as a switch.
///
/// State change applies immediately, no save step (UX-DR15; EXPERIENCE.md Toggles row).
/// Drawn from `Tokens.Toggle` — DESIGN.md `{components.toggle}` — rather than the platform
/// switch, because the platform's off-track colour is not in the ramp.
///
/// VoiceOver (the review of 8 September 2026, settled by reading the hosted accessibility
/// tree rather than the source): SwiftUI's `Toggle` supplies the toggle trait and the
/// value for `isOn` — "0" or "1", the platform's own, spoken as off and on — whatever style
/// draws it, and the `Button` the style draws adds the button trait, which the platform's
/// default-style `Toggle` carries too. So what VoiceOver meets here is the label from
/// content, "show transcript", the value "0"/"1", and the toggle and button traits:
/// element for element what a default-style `Toggle` exposes, and `TranscriptTests`'
/// walk asserts that identity against one. The toggle trait is added explicitly all the
/// same, so it is pinned in source (`SessionSurfaceContractTests`, which runs on CI where
/// the walk cannot) rather than left to the style. No string is written here for the
/// value: none exists in content, and none may be authored (UX-DR34).
struct ShowTranscriptToggle: View {
    @Binding var isOn: Bool

    var body: some View {
        Toggle(isOn: $isOn) {
            Text(verbatim: ContentStore.shared(.transcriptShow))
                .font(Tokens.Typography.body)
                .foregroundStyle(Tokens.Colour.inkPrimary)
        }
        .toggleStyle(TokenToggleStyle())
        .accessibilityLabel(Text(verbatim: ContentStore.shared(.transcriptShow)))
        .accessibilityAddTraits(.isToggle)
    }
}

/// DESIGN.md `{components.toggle}`: a pill track in the ramp, a cream knob.
struct TokenToggleStyle: ToggleStyle {
    func makeBody(configuration: Configuration) -> some View {
        Button {
            configuration.isOn.toggle()
        } label: {
            HStack {
                configuration.label
                Spacer(minLength: Tokens.Space.step4)
                Capsule()
                    .fill(configuration.isOn ? Tokens.Toggle.trackOn : Tokens.Toggle.trackOff)
                    .frame(width: Tokens.Toggle.width, height: Tokens.Toggle.height)
                    .overlay(alignment: configuration.isOn ? .trailing : .leading) {
                        Circle()
                            .fill(Tokens.Colour.surfacePage)
                            .padding(Tokens.Toggle.knobInset)
                    }
            }
            .frame(minHeight: Tokens.Layout.minimumTapTarget)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }
}

/// The standing transcript on the live screen (story 1.9, as the owner ruled it on the
/// handset).
///
/// Both voices above the session button, scrolling, newest at the bottom: the coach's lines
/// in the statement's own role and ink — Source Serif 4 at the statement size, `accent-50`
/// — and the member's in the body role and `ink-muted-dark`, so the two read apart without
/// labels. It stands only once there is a line, and it yields to a standing statement or
/// pointer (`SessionSurface.transcriptStands`); while it stands the session button sits at
/// the bottom of the screen. Each line is static text to VoiceOver, in order; no line is
/// announced on arrival (engineering decision 7: the audio already says it).
///
/// A `ScrollView`, deliberately — a transcript grows — so this surface has no bitmap guard
/// (`ImageRenderer` draws `ScrollView` as blank, DESIGN.md Amendment 1); it is tested
/// structurally and by its accessibility tree. No share, copy or selection affordance of
/// any kind.
struct StandingTranscript: View {
    let lines: [TranscriptLine]

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(spacing: Tokens.Space.step5) {
                    ForEach(lines.indices, id: \.self) { index in
                        Text(verbatim: lines[index].text)
                            .font(lines[index].role == .coach ? Tokens.Typography.statement : Tokens.Typography.body)
                            .foregroundStyle(lines[index].role == .coach ? Tokens.Colour.accent50 : Tokens.Colour.inkMutedDark)
                            .multilineTextAlignment(.center)
                            .frame(maxWidth: Tokens.Layout.statementMaxWidth)
                            .fixedSize(horizontal: false, vertical: true)
                            .accessibilityAddTraits(.isStaticText)
                            .id(index)
                    }
                }
                .frame(maxWidth: .infinity)
                .padding(.vertical, Tokens.Space.step6)
            }
            .onAppear { proxy.scrollTo(lines.indices.last, anchor: .bottom) }
            // Keyed on the LINES, not their count: a reply grows its last line in place,
            // frame by frame, and the count does not move while a long reply arrives below
            // the fold (the review of 8 September 2026). `TranscriptLine` is `Equatable`,
            // so any change of text or role re-scrolls.
            .onChange(of: lines) { _, _ in
                proxy.scrollTo(lines.indices.last, anchor: .bottom)
            }
        }
        .accessibilityElement(children: .contain)
    }
}
