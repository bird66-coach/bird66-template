import SwiftUI

/// The screen the app always opens to, and the two states it has: idle (1a) and live
/// (1c).
///
/// **Identical on day 1 and day 400** (UX-DR29). Nothing on this view reads state,
/// history, time of day, or how long it has been since the last session. There is no
/// greeting, no summary, no streak, no count, no "welcome back". That is not an omission
/// to be filled in later — a screen that reflected your history back at you would be a
/// different product. Any future edit that makes this view depend on stored state is the
/// thing this comment exists to stop.
///
/// What is deliberately absent, each because a later story owns it:
///   - the local-history affordance (story 4.1; EXPERIENCE.md open item 1)
///
/// The practice surface is absent for good, not for later: story 1.10 CLOSED it by
/// building practice INSIDE the turn stream and nowhere else (FR-11 — "no navigation
/// path reaches practice audio outside a session"). The coach's line arrives as a frame of
/// an ordinary reply, capture holds for the script's own silence and then reopens, and
/// no screen, tab, row, sheet or link reaches any of it. Nothing appears here while it
/// happens (EXPERIENCE.md's practice primitive), and a tap on the session button
/// interrupts it (`interruptPractice`).
///
/// The transcript (1e) was CLOSED by story 1.9: the gear in the live bottom band opens
/// the settings sheet, and with the setting on both voices stand above the session
/// button (the owner's ruling on the handset, 8 September 2026).
///
/// Two entries on that list were CLOSED by story 1.8 and are now here rather than absent:
/// the vendor-permission sheet (1b, `PermissionSheet`) and, inside its
/// wording, the synthetic-clone declaration — which also has its
/// reachable-afterwards home at "AI & your data", opened by tapping the eyebrow (UX-DR7).
/// Owner ruling 2 of 21 August 2026 said 1.8 would own both entirely, with no placeholder
/// and no reserved layout space in 1.2; it does, and this is where they landed.
///   - session caps and the cap-reached state (Epic 3)
///   - anything that opens a session automatically: the member speaks first (FR-9), and
///     the opening posture with its silent interval is story 1.7.
struct SessionView: View {
    @State private var model: SessionSurface
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    /// The bottom band's measured height, so the column above it reserves exactly what the
    /// band takes. Zero until the first layout lands; `reservedBandHeight` covers that.
    @State private var bottomBandHeight: CGFloat = 0

    /// The surface is injectable for one reason: the **live** state cannot be reached on
    /// the simulator, because Apple's on-device speech assets do not install there, so
    /// capture never starts and the screen never goes live. Task F5 has to verify the
    /// live state as well as the idle one, and "verify on the owner's phone later" would
    /// make the whole contract — eyebrow present, button geometry, nav faded — a thing
    /// nobody checks between now and then. `SessionSurfaceRenderTests` drives a surface
    /// with a fake speech source and measures what SwiftUI actually draws.
    ///
    /// It is an initialiser parameter with a default, not a build flag and not a
    /// capability: the app itself constructs its own surface and there is nothing here a
    /// member's build does differently.
    init(model: SessionSurface = SessionSurface()) {
        _model = State(initialValue: model)
    }

    var body: some View {
        ZStack(alignment: .bottom) {
            // The app's surfaces and their nav, as one layer. Everything in here is
            // unreachable while the vendor-permission sheet is up — UX-DR12: its two actions are the
            // only exits — and the blocking is applied to the WHOLE layer rather than
            // woven into the nav's own bindings, so UX-DR9's three fade bindings stay
            // exactly as story 1.2 wrote them and their contract test keeps reading them.
            ZStack(alignment: .bottom) {
                switch model.destination {
                case .session:
                    sessionSurface
                case .help:
                    StubDestination(title: .navHelp)
                case .account:
                    StubDestination(title: .navAccount)
                }

                // The nav fades out over 400ms when the session goes live and returns at
                // session end (UX-DR9). It is removed from the accessibility tree while
                // hidden, so a screen-reader member does not find three controls that are
                // not there.
                BottomNav(
                    selected: model.destination,
                    onDark: model.destination == .session,
                    select: model.go
                )
                .opacity(model.isLive ? 0 : 1)
                .allowsHitTesting(!model.isLive)
                .accessibilityHidden(model.isLive)
                .animation(Tokens.Motion.standardAnimation(reduceMotion: reduceMotion), value: model.isLive)
            }
            // Nothing behind the vendor-permission sheet can be touched or reached by a screen reader
            // while it is up. UX-DR12: its two actions are the only exits, and a member
            // who could swipe past it into the nav would have found a third.
            .allowsHitTesting(!model.permissionSheetShowing)
            .accessibilityHidden(model.permissionSheetShowing)

            // Surface 1b. It rises over the session surface, one sheet
            // deep (UX-DR12), and its two actions are the only exits: no drag handle, no
            // swipe, no scrim tap. It is drawn here rather than presented with `.sheet`
            // because a system sheet brings a handle and an interactive dismiss with it,
            // and disabling those afterwards is how a sheet ends up nearly undismissible
            // instead of properly so (DESIGN.md Amendment 2, owner ruling 4).
            if model.permissionSheetShowing {
                PermissionScrim()
                PermissionSheet(
                    grant: { model.grantPermission() },
                    decline: { model.declinePermission() }
                )
                .transition(.move(edge: .bottom))
                .zIndex(1)
            }
        }
        .animation(Tokens.Motion.standardAnimation(reduceMotion: reduceMotion),
                   value: model.permissionSheetShowing)
        // "the wording to be reachable inside the app". 1g is dismissible,
        // so it is an ordinary sheet with the platform's handle and swipe — the honest
        // affordance here, and precisely what DESIGN.md Amendment 2 keeps for every sheet
        // except 1b. It never stacks on the permission sheet: the eyebrow is behind 1b and
        // unreachable while 1b is up.
        .sheet(isPresented: $model.aiAndYourDataShowing) {
            AIAndYourData()
        }
        // Surface 1e (story 1.9): the gear's settings sheet. Dismissible, so the platform
        // sheet with its handle and swipe (DESIGN.md Amendment 2 keeps both for every
        // sheet except 1b); HEADED, because it is reached from a control that names
        // nothing — Amendment 3's own test, the owner's ruling on the handset, 8 September
        // 2026. One sheet deep: it opens over the live surface only, and 1b and 1g are
        // never up at the same time as it.
        .sheet(isPresented: $model.settingsSheetShowing) {
            SettingsSheet(model: model)
        }
        // No horizontal swipes and no pull-to-refresh anywhere (EXPERIENCE.md interaction
        // rules). Both are absent by construction: there is no TabView paging and no
        // refreshable modifier in this app.
    }

    // MARK: - The session surface itself

    private var sessionSurface: some View {
        ZStack {
            // Dark and surface-bound: this screen is never light, and there is no
            // user-selectable theme (UX-DR3). An optional operator backdrop
            // (EXPERIENCE.md M3) is not here — no asset exists and the screen must work
            // without one, so nothing blocks on it.
            Tokens.Colour.groundDark
                .ignoresSafeArea()

            sessionBands
        }
        // The fade to idle at session end is gentle and carries **no message of any
        // kind** (UX-DR29) — no "session ended", no summary, no thank you. The screen
        // simply becomes the screen it always is.
        .animation(Tokens.Motion.standardAnimation(reduceMotion: reduceMotion), value: model.isLive)
    }

    private var sessionBands: some View {
        Group {
            // Three bands, each anchored to its own edge rather than sharing one flow,
            // so that **the session button does not move when the session goes live**.
            // Laid out as a stack, the gear appearing below would push the
            // button up — the geometry is supposed to hold still while the fill, halo and
            // glyph change around it (UX-DR6), and a button that jumps on tap is the
            // opposite of that.
            VStack(spacing: 0) {
                // Top-centre of every session-surface state, below the notch
                // (UX-DR32) — the safe area does that, because this VStack is inside
                // the safe area while the ground above ignores it.
                // UX-DR7: "tapping opens 'AI & your data'". The eyebrow ITSELF is
                // unchanged — persistent, visual, never spoken, never dismissible
                // — and a tap that OPENS something is not a
                // dismissal. Nothing here can hide it, and the contract tests that prove
                // it is present and undismissable are untouched.
                DisclosureEyebrow()
                    .padding(.top, Tokens.Space.step3)
                    .contentShape(Rectangle())
                    .frame(minHeight: Tokens.Layout.minimumTapTarget)
                    .onTapGesture { model.aiAndYourDataShowing = true }
                    .accessibilityAddTraits(.isButton)

                // With keep-open on, the transcript STANDS ABOVE the button
                // (the owner's ruling on the iPhone pass, 8 September 2026, replacing the
                // bottom-band panel): both voices, the coach's lines in the statement's own
                // role and ink, scrolling, newest at the bottom, and the session button
                // drops to the bottom of the screen for as long as it stands. It YIELDS
                // while a statement or a pointer stands — see `transcriptStands` — and the
                // button returns to the middle.
                if model.transcriptStands {
                    StandingTranscript(lines: model.transcript)
                        .frame(maxHeight: .infinity)
                } else {
                    Spacer()
                }

                // `listening`, not `isLive`: a held session is live with the microphone
                // shut, and the button must say so. Owner's ruling of 28 August 2026 —
                // reuse the idle treatment rather than invent a third one, because the tap
                // does what the idle tap does (it opens the microphone), and story 1.5's
                // screen 1d owns this surface's real design.
                let buttonState: SessionButton.State = model.listening ? .live : .idle

                // Screen 1d. The statement's fixed text, displayed at the
                // moment its audio plays and regardless of the transcript setting. Above
                // the button rather than below it: this is the thing on the screen, and
                // the button is what the member does next.
                if let statement = model.statement {
                    Text(verbatim: statement.text)
                        .font(Tokens.Typography.statement)
                        .foregroundStyle(Tokens.Colour.accent50)
                        .multilineTextAlignment(.center)
                        // DESIGN.md: the statement role is centred at a 300px max width.
                        .frame(maxWidth: Tokens.Layout.statementMaxWidth)
                        // It must WRAP and never truncate, at every dynamic type size —
                        // a referral cut off mid-sentence is worse than none.
                        .fixedSize(horizontal: false, vertical: true)
                        .padding(.top, Tokens.Space.step7)
                        .padding(.bottom, Tokens.Space.step6)
                        .accessibilityAddTraits(.isStaticText)
                }

                VStack(spacing: Tokens.Space.step6) {
                    SessionButton(state: buttonState) {
                        model.toggleSession()
                    }

                    // Key and ink both come from the button's own state, so the two
                    // halves of UX-DR6's one contract cannot drift apart.
                    Text(verbatim: ContentStore.shared(buttonState.captionKey))
                        .font(Tokens.Typography.caption)
                        .foregroundStyle(buttonState.captionInk)
                        // The caption already says what the button does, and the button
                        // says it too. One voice, not two.
                        .accessibilityHidden(true)
                }

                // The pointer sits with the statement it belongs to, below the
                // button, IN THE SAME COLUMN. Bottom-anchoring it — where the notices live —
                // put it under the button's halo as soon as the statement's text made the
                // centre band tall, which is what the owner saw on device.
                if let pointer = model.pointer {
                    PointerCardView(card: pointer) {
                        model.dismissPointer()
                    }
                    .padding(.top, Tokens.Space.step7)
                }

                if model.transcriptStands {
                    // Room for the bottom band beneath the button — MEASURED, not assumed.
                    // The band stacks any standing notice above "hide transcript", so a
                    // fixed reservation put a notice over the
                    // button the moment one was raised (the review of 8 September 2026:
                    // this diff's own path raises one, when "hide transcript" is refused).
                    Spacer().frame(height: reservedBandHeight)
                } else {
                    Spacer()
                }
            }
            .overlay(alignment: .bottom) {
                VStack(spacing: Tokens.Space.step4) {
                    // Connection lost: a quiet inline notice, capture pauses, and it
                    // resumes on reconnect or when the member ends the session (UX-DR29
                    // state pattern). Readiness finding 13 records that no governing rule
                    // was found for these mechanics; implementing them simply is a
                    // deliberate engineering decision recorded for the owner's read
                    // (owner flag 6), not settled doctrine.
                    if model.noAnswer {
                        noAnswerNotice
                    }
                    if model.connectionLost {
                        connectionLostNotice
                    }

                    // The microphone was refused (task C5). Quiet inline text pointing at
                    // settings — no modal, no nagging, and the session button beside it
                    // is unchanged and still tappable (UX-DR6).
                    if model.microphoneDenied {
                        quietNotice(.sessionMicrophoneDenied)
                    }

                    if model.speechRecognitionDenied {
                        quietNotice(.sessionSpeechDenied)
                    }

                    // Story 1.9, surface 1e's entry point, as the owner ruled it on the
                    // handset (8 September 2026): a GEAR opens the settings sheet ("show
                    // transcript"); while the transcript stands, "hide transcript" takes
                    // the gear's place, as caption text in muted ink. Neither is a nav
                    // item — the nav is three items and it has faded while live (UX-DR9)
                    // — and neither is a badge (UX-DR4).
                    //
                    // Story 1.2's "done" control — a quiet text affordance here that closed
                    // capture at once while the member was speaking — was removed on the
                    // owner's ruling of 8 September 2026: "You can't tap it. It does
                    // nothing. It's just extra." The open mic closes capture by silence
                    // alone; the two timers are unchanged.
                    if model.isLive {
                        if model.transcriptStands {
                            hideTranscriptControl
                        } else {
                            settingsControl
                        }
                    }

                    // The pointer, once raised, persists for the rest of the
                    // session. It sits at the bottom, beneath the notices, because it is
                    // standing information rather than something that just happened.
                    // The pointer is NOT drawn here. At 1d it belongs in the scrolling
                    // column with the statement (see `sessionSurface`), because a
                    // bottom-anchored card rides up under the session button's halo the
                    // moment the statement's text makes the centre band tall — which is
                    // exactly what the owner saw on device: "it looks like it's cutting
                    // something off".
                }
                // The band's own height, read back so the column reserves it exactly.
                .background(GeometryReader { proxy in
                    Color.clear.preference(key: BottomBandHeight.self, value: proxy.size.height)
                })
            }
            .onPreferenceChange(BottomBandHeight.self) { bottomBandHeight = $0 }
            .padding(.horizontal, Tokens.Layout.sidePadding)
            // Room for the nav, and above the home indicator when it recedes (UX-DR32).
            .padding(.bottom, Tokens.Space.step9)
        }
    }

    /// What the column reserves for the bottom band while the transcript stands: the
    /// measured band, or — until the first layout has measured it — the one row the band
    /// always holds while live (the gear, or "hide transcript" while the transcript stands).
    private var reservedBandHeight: CGFloat {
        // Plus a step above the band, so the button's caption never sits hard on the
        // band's row (the emulator walk at the review, 8 September 2026, at 1.0 and 2.0
        // type: the two were stacked with no gap; the same column shape stands here).
        (bottomBandHeight > 0
            ? bottomBandHeight
            : Tokens.Layout.minimumTapTarget) + Tokens.Space.step6
    }

    private var settingsControl: some View {
        Button {
            model.openSettings()
        } label: {
            PhosphorIcon(glyph: .gear, size: Tokens.Icon.rowSize)
                .foregroundStyle(Tokens.Colour.inkMutedDark)
                .frame(minWidth: Tokens.Layout.minimumTapTarget, minHeight: Tokens.Layout.minimumTapTarget)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text(verbatim: ContentStore.shared(.sessionSettings)))
    }

    private var hideTranscriptControl: some View {
        Button {
            model.setTranscriptKeepOpen(false)
        } label: {
            Text(verbatim: ContentStore.shared(.transcriptHide))
                .font(Tokens.Typography.caption)
                .foregroundStyle(Tokens.Colour.inkMutedDark)
                .frame(minHeight: Tokens.Layout.minimumTapTarget)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text(verbatim: ContentStore.shared(.transcriptHide)))
    }

    private var connectionLostNotice: some View {
        quietNotice(.sessionConnectionLost)
    }

    private var noAnswerNotice: some View {
        quietNotice(.sessionNoAnswer)
    }

    /// The one shape every inline notice on this surface takes.
    ///
    /// Muted ink on dark, never an alert colour — there is **no red anywhere** in this
    /// system and no colour-coded status (UX-DR3). Neither a dropped connection nor a
    /// refused microphone is an emergency, and neither is dressed as one.
    ///
    /// Announced to screen readers, because a member with their eyes shut needs to know
    /// the room went quiet for a reason.
    private func quietNotice(_ key: ContentKey) -> some View {
        Text(verbatim: ContentStore.shared(key))
            .font(Tokens.Typography.caption)
            .foregroundStyle(Tokens.Colour.inkMutedDark)
            .multilineTextAlignment(.center)
            .accessibilityAddTraits(.isStaticText)
    }
}

/// The bottom band's height, read off its own layout (story 1.9's review, 8 September 2026).
private struct BottomBandHeight: PreferenceKey {
    static let defaultValue: CGFloat = 0
    static func reduce(value: inout CGFloat, nextValue: () -> CGFloat) { value = max(value, nextValue()) }
}

/// The state behind the session surface, and the one place it meets the capture module.
///
/// It owns the surface's own state — which destination is showing, whether a session is
/// live, which quiet notice is up — and it **drives** capture rather than implementing
/// any of it. Capture lives in one isolated module so that the mode never becomes an
/// architecture; nothing about voice activity
/// detection, speech recognition or the two timers is in this file, and nothing here
/// knows either timer's value.
///
/// The turn path is task group E: `onTurn` below is where a completed turn will be handed
/// to the client transport, and it is marked rather than stubbed.
@Observable
@MainActor
final class SessionSurface {
    private(set) var destination: BottomNav.Item = .session
    private(set) var isLive = false
    private(set) var connectionLost = false

    /// A quiet inline notice when the microphone has been refused (task C5). Not a modal,
    /// and not nagging: EXPERIENCE.md's state pattern, and the session button stays
    /// never-disabled-looking either way (UX-DR6).
    private(set) var microphoneDenied = false

    /// Speech recognition refused (task C5). Its own notice rather than the microphone's,
    /// because telling a member the microphone is off when it is not would send them to
    /// the wrong switch.
    private(set) var speechRecognitionDenied = false

    /// The turn reached the server and produced nothing a member could hear.
    ///
    /// Its own state rather than a second use of `connectionLost`, because they are
    /// different facts and the owner caught the difference mattering: the connection
    /// dropping means the session resumes, while this means the server had the turn and
    /// could not answer it. There is no retry either way — a turn that did not arrive is
    /// never silently replayed into a conversation that has moved on.
    private(set) var noAnswer = false

    /// Capture is closed and holding, because the dial reached 2 or 3.
    ///
    /// Nothing is listening. The session is NOT over — the coach is still there and still
    /// answers — and it reopens only when the member taps. Nothing checks in, nothing
    /// prompts, nothing pursues.
    ///
    /// The engine decides this and the client renders it (UX-DR29). There is no
    /// client-side rule that sets it.
    private(set) var captureHeld = false

    /// Practice is in progress (story 1.10): the coach's pre-rendered line is playing, or
    /// the scripted silence after it is being held. Set BEFORE the line plays, so the
    /// member's tap interrupts the line as well as the silence (owner ruling 2).
    ///
    /// NOT `captureHeld`, and that is the whole design: `listening`, the button, the
    /// caption and the idle rule read exactly as during any coach reply — "no UI appears"
    /// (EXPERIENCE.md) — and the held look is never borrowed by an ordinary coaching state.
    /// What changes is only what the tap does.
    private(set) var practiceHolding = false

    /// The hold the engine named for this turn (`X-Coach-Practice-Hold`), per script, from
    /// the wire. Nil on an ordinary turn.
    private var practiceHold: Duration?

    /// Whether this reply delivered the practice frame — the line was heard — so the
    /// reply's end holds capture rather than reopening it.
    private var practiceDelivered = false

    /// Surface 1b is up, and the first session is waiting on it.
    ///
    /// It is raised by a tap of the session button when this device holds no local record
    /// of a grant, and it is lowered only by one of its two actions (UX-DR12).
    private(set) var permissionSheetShowing = false

    /// A grant is in flight: the sheet is down, the server has not yet answered, and no
    /// local note exists. See `grantPermission` for why the tap waits on it.
    private var grantPending = false

    /// "AI & your data" (1g) is open, reached by tapping the AI-disclosure eyebrow
    /// (UX-DR7). The wording must be reachable inside the app.
    ///
    /// Unlike 1b this surface IS dismissible, so it is presented as an ordinary sheet with
    /// the platform's own handle and swipe — DESIGN.md Amendment 2 omits the handle on 1b
    /// only, "because they are dismissible and the handle is honest there".
    var aiAndYourDataShowing = false

    /// The fixed statement currently on screen, or nil.
    ///
    /// "Every fixed statement must have a text equivalent, displayed at the
    /// same moment as the audio." The policy calls this a SAFETY rule before an accessibility
    /// one: a voice-first product whose referral exists only as audio fails completely for
    /// a deaf member at the worst possible moment.
    ///
    /// It is independent of the transcript setting (story 1.9) by design — that is a
    /// preference, and this is not.
    private(set) var statement: ContentStore.FixedStatement?

    /// The pointer, once raised.
    ///
    /// A static interface element, never model output, never generated, never varied beyond
    /// its three framings. It persists for the remainder of the session AND on next load,
    /// which is why its state lives on the server rather than here — this is the render.
    private(set) var pointer: PointerCard?

    /// Whether session caps are suspended: the dial stands at 2 or 3,
    /// or a medical referral has fired. Carried from the engine; nothing consumes it until
    /// caps exist (story 3.10) and the abandoned-session timeout (TK-H).
    private(set) var capsSuspended = false

    /// Both voices this session, in order (story 1.9, surface 1e). As the
    /// owner ruled it on the handset, 8 September 2026: the member's lines as well as the
    /// coach's.
    ///
    /// One coach line per turn: the text of every frame the reply delivered, joined with a
    /// space exactly as the server joins the delivered segments into the coach row — so
    /// the line shown IS the row the store holds. The statement's frame is marked by the
    /// header (`ReplySegment.isStatement`) and adds nothing; a held turn streams nothing
    /// and adds nothing; the greeting is an ordinary coach turn and adds its line
    /// (EXPERIENCE.md's 1c row: "never rendered as UI text outside the transcript" — this
    /// is the transcript). A member line is what the recogniser heard, appended as the
    /// turn is sent (`said`).
    ///
    /// SESSION MEMORY ONLY. Cleared in `endSession`, never written anywhere: the coach's
    /// words are special-category data the moment they are stored, and this
    /// client's durable-storage guards refuse a second file that persists anything. What
    /// the connection delivered is what displays; there is no catch-up fetch and no
    /// transcript endpoint (FR-15, engineering decision 5).
    private(set) var transcript: [TranscriptLine] = []

    /// A turn's line is open while its frames are still arriving, so each sentence extends
    /// the same line rather than starting a new one.
    private var transcriptLineOpen = false

    /// The setting as the server last acknowledged it: the value read at session start, or
    /// the last write it answered 204 to. A refused write goes back to THIS, not to the
    /// value the switch showed a moment before, because that may itself be a write the
    /// server never took.
    private var transcriptKeepOpenAcknowledged = false

    /// Counts the writes of the setting, so only the LATEST may revert the switch or move
    /// the connection-lost notice (the review of 8 September 2026): two flips inside one
    /// round trip, serviced out of order or failing out of order, otherwise leave the phone
    /// showing a value the server does not hold and a notice about the wrong request.
    private var transcriptWriteGeneration = 0

    /// The settings sheet is up (the gear's sheet, story 1.9). Bound with `$` for `.sheet`,
    /// hence not `private(set)`.
    var settingsSheetShowing = false

    /// The per-member always-on setting, as the server holds it.
    ///
    /// Read at session start (`readTranscriptSetting`) and written by the "show transcript"
    /// switch on the gear's sheet and by "hide transcript" (`setTranscriptKeepOpen`).
    /// Default off. With it on, the transcript stands above the session button from the
    /// first line, without a tap (the owner's ruling on the handset, 8 September 2026);
    /// with it off, nothing transcript-shaped is on the live screen but the gear. Closing
    /// the sheet never changes it.
    private(set) var transcriptKeepOpen = false

    /// Whether the standing transcript is on the live screen.
    ///
    /// Keep-open on, at least one line, and NO statement or pointer standing. The pointer
    /// half was found on the owner's iPhone, 8 September 2026: at a statement the pointer
    /// card sits below the button in the centre column, and the transcript stood over it.
    /// The rule makes the pointer persistent and tap-to-call reachable, and that
    /// outranks a display preference. The statement half is the owner's decision at the
    /// review, 8 September 2026: the transcript yields to ANY standing statement, a
    /// pointer-less one included (statement 7), so 1d is always the 1d
    /// layout — at the largest type the statement's text, the button and the transcript
    /// do not fit one column together, and the statement's text is the thing that must
    /// read in full. The transcript rule is still met: the transcript stays one tap away, and
    /// the gear takes "hide transcript"'s place while it yields.
    var transcriptStands: Bool {
        isLive && transcriptKeepOpen && !transcript.isEmpty && pointer == nil && statement == nil
    }

    /// Whether the microphone is actually open — which is what the session surface draws.
    ///
    /// `isLive` alone is not that. A held session is still live: the hold closes the
    /// listening and NOT the session, so both are true at dial 2 and 3 while the microphone
    /// is shut.
    ///
    /// The story 1.4 device pass of 28 August 2026 found the surface reading `isLive`
    /// directly, so a held session drew the live button and the caption "tap to end" while
    /// nothing was listening. Two costs, and the second is the serious one: it told the
    /// member they were being heard when they were not, at dial 3, which is the sharpest
    /// moment in the product; and the tap it invited actually REOPENS capture, so the
    /// control's own label described the opposite of what it did.
    ///
    /// `[UX-DR29]` The client renders engine state and never decides it. This is the render.
    var listening: Bool { isLive && !captureHeld }

    /// Whether the abandoned-session timer may run (owner's ruling, 30 August 2026).
    ///
    /// The open question makes respecting the dial 2–3 suspension a CONDITION of
    /// adding this timeout at all, and the 5a/5b suspension comes with it by the same
    /// reasoning: a silence timeout is cap-shaped — it ends a session on elapsed time — so
    /// it inherits the suspension or it reintroduces the harm caps were suspended to
    /// prevent. As the architecture puts it: *"being cut off mid-crisis by a cap is exactly the harm
    /// being avoided."*
    ///
    /// `captureHeld` covers dial 2 and 3. `capsSuspended` covers both that and the case the
    /// dial cannot express — a medical referral moves no dial, so a member
    /// who has just been told to see a doctor, with capture open and the coach still
    /// answering, is the one this must not touch. Both are checked rather than one: the
    /// header carrying the suspension could be lost, and the held state is the more local
    /// fact.
    var idleTimeoutApplies: Bool { isLive && !captureHeld && !capsSuspended }

    /// Sets the three flags the idle rule reads, for tests.
    ///
    /// The rule is a property of these three and nothing else, so exercising it does not
    /// need a running engine, a transport or a real ten-minute wait. Marked clearly as a
    /// test seam rather than left as internal mutability that production code could reach
    /// for by accident.
    /// Puts a statement and its pointer on screen, for render tests.
    ///
    /// An empty slot clears both, which is how a test measures the same surface with and
    /// without a statement on it. This is a test seam and is marked as one; nothing in
    /// production sets these except `apply(_:)`, from the engine's own headers.
    /// Raises the pointer with NO statement, so a test can hold everything else constant
    /// and vary only the statement's text.
    func showPointerForTesting(slot: String, number: String? = nil) {
        statement = nil
        pointer = PointerCard(slot: slot, number: number)
    }

    func showStatementForTesting(slot: String, number: String? = nil) {
        guard !slot.isEmpty, let ref = TurnTransport.StatementRef(header: "\(slot)/1") else {
            statement = nil
            pointer = nil
            return
        }
        statement = ContentStore.shared.statement(ref)
        pointer = PointerCard(slot: slot, number: number)
    }

    func applyForTesting(isLive: Bool, captureHeld: Bool, capsSuspended: Bool) {
        self.isLive = isLive
        self.captureHeld = captureHeld
        self.capsSuspended = capsSuspended
    }

    private let engine: CaptureEngine
    private let transport: TurnTransport?
    private let player: AudioOutput

    /// The timers. Injected so a test can run the abandoned-session timer on a short clock
    /// without waiting ten minutes or touching the shipped default.
    private let timing: CaptureTiming

    /// One session, one identifier, generated here.
    ///
    /// It groups the turns of a conversation so the turn log can order them and story
    /// 1.4's safety log can name "turn 7" without ambiguity. It is not an identity and
    /// not a secret: it says which conversation, never who.
    private var sessionID = UUID().uuidString

    /// The turn in flight, so ending a session can abandon it.
    private var replyTask: Task<Void, Never>?

    /// The abandoned-session timer (owner's ruling, 30 August 2026).
    ///
    /// One timer, one place. It is restarted on every member turn, cancelled the moment the
    /// session stops qualifying, and it ends the session silently when it fires.
    private var idleTask: Task<Void, Never>?

    /// FR-9's opening-greeting timer.
    ///
    /// Started when the session goes live and cancelled by the first thing the member
    /// says. It fires at most ONCE per session and never restarts: FR-9 is the opening
    /// posture, and mid-session silence belongs to the member. The policy forbids
    /// anything that reads as checking in, and a greeting timer that restarted would be
    /// exactly that wearing a friendlier hat.
    private var greetingTask: Task<Void, Never>?

    /// Asking for the microphone, as a dependency rather than a direct call.
    ///
    /// Injected so the refusal path can be tested. It is the path a member hits when they
    /// tap the one control on the screen and are told no, and UX-DR6 has a rule about
    /// exactly that moment — so leaving it verifiable only by hand was a gap, and one
    /// that cost real time when a stale build made it look broken.
    private let requestMicrophone: @MainActor () async -> MicrophoneAccess.Decision
    private let requestSpeechRecognition: @MainActor () async -> MicrophoneAccess.Decision

    /// Bringing up the audio session. Injected for the same reason.
    private let activateAudio: @MainActor () throws -> Void

    /// The client half of the vendor permission's two-sided guard, as a dependency.
    ///
    /// Injected for the reason `requestMicrophone` is: the sheet is the first thing a
    /// member meets and the path through it has to be verifiable without a device. It also
    /// keeps every mention of local storage inside `PermissionRecord`, which is the one
    /// file in the client permitted to have any — see the contract test that holds that
    /// line (`nothingReflectsState`).
    ///
    /// It answers a question about an ACTION, never about what to draw. The idle screen is
    /// identical whether or not a permission is recorded: no badge, no notice, nothing
    /// (UX-DR29, TK-B1).
    private let permissionIsGranted: @MainActor (Int) -> Bool
    private let rememberPermission: @MainActor (Int) -> Void

    /// Forgetting the local note when the server says it is wrong — the third injected
    /// seam over `PermissionRecord`, for the same reason as the other two.
    private let forgetPermission: @MainActor () -> Void

    /// `configuration` is where the transport comes from when none is injected. It is a
    /// parameter so a test can hand the surface NO server at all — `ClientConfiguration`
    /// reads the test process's own environment, and a scheme that names a server made
    /// `transport: nil` mean "the real one", so the unconfigured path was never reached.
    init(
        engine: CaptureEngine? = nil,
        transport: TurnTransport? = nil,
        configuration: TurnTransport.Configuration? = ClientConfiguration.current,
        player: AudioOutput = ReplyPlayer(),
        requestMicrophone: @escaping @MainActor () async -> MicrophoneAccess.Decision = {
            await MicrophoneAccess.request()
        },
        requestSpeechRecognition: @escaping @MainActor () async -> MicrophoneAccess.Decision = {
            await SpeechRecognitionAccess.request()
        },
        activateAudio: @escaping @MainActor () throws -> Void = SessionAudio.activate,
        permissionIsGranted: @escaping @MainActor (Int) -> Bool = { version in
            PermissionRecord.grantedByCurrentMember(textVersion: version)
        },
        rememberPermission: @escaping @MainActor (Int) -> Void = { version in
            PermissionRecord.rememberCurrentMember(textVersion: version)
        },
        forgetPermission: @escaping @MainActor () -> Void = {
            PermissionRecord.forgetCurrentMember()
        },
        timing: CaptureTiming = .standard
    ) {
        self.timing = timing
        self.permissionIsGranted = permissionIsGranted
        self.rememberPermission = rememberPermission
        self.forgetPermission = forgetPermission
        self.requestMicrophone = requestMicrophone
        self.requestSpeechRecognition = requestSpeechRecognition
        self.activateAudio = activateAudio
        self.engine = engine ?? CaptureEngine(source: OnDeviceSpeechSource())
        self.transport = transport ?? configuration.map { TurnTransport(configuration: $0) }
        self.player = player
        self.engine.onTurn = { [weak self] turn in
            self?.deliver(turn)
        }
        self.engine.onPracticeHoldEnded = { [weak self] in
            Task { @MainActor in await self?.practiceHoldEnded() }
        }
    }

    /// Tapping the session button.
    ///
    /// The button is **never disabled-looking** (UX-DR6, closing clause), so this always
    /// does something. A session that cannot start raises the relevant notice from here;
    /// the button never goes grey and refuses.
    func toggleSession() {
        if captureHeld {
            // "reopens only on a tap". The session was never terminated,
            // so this resumes the same conversation with the same coach rather than
            // starting anything.
            //
            // DEV-PHASE CHOICE, provisional until story 1.5's screen 1d: the existing
            // session button is the tap target, rather than a new affordance invented
            // here. 1d owns the statement and pointer surface and its geometry, and
            // guessing at it now would be work 1.5 has to undo. Recorded in the Dev Agent
            // Record and flagged.
            //
            // Ending the session is deliberately NOT on this control while held. The policy says
            // in terms that the member leaves by closing the app, and offering an "end"
            // here would turn "we stopped listening" into "we showed you the door".
            Task { await resumeAfterHold() }
            return
        }
        if practiceHolding {
            // OWNER RULING 2 (8 September 2026): a tap during practice — the line or the
            // silence — INTERRUPTS. The audio stops, the hold is cancelled, capture reopens,
            // and the session stays live. It does not end the session:
            // "interrupt" would otherwise mean "leave", and a member who wants to speak
            // mid-body-check would have to end the whole session to do it. A second tap,
            // once capture is open, ends it as always. The button's look and caption do
            // not change while practice runs, so for the length of a hold this is the one
            // silent change to the live tap's meaning, and it is recorded as such.
            Task { await interruptPractice() }
            return
        }
        if isLive {
            endSession()
        } else {
            // THE PERMISSION COMES BEFORE THE SESSION, AND BEFORE THE OS
            // PROMPTS. This is the client half of the two-sided guard: the
            // client does not start a session without a recorded grant, and the server
            // refuses every turn independently. One check is not enough, and the server is
            // the authority — a phone that got this wrong is refused, quietly, on its
            // first turn.
            //
            // The button is still never disabled-looking (UX-DR6, closing clause): the tap
            // does something, and what it does is raise the sheet instead of starting.
            // Nothing on the idle screen says anything about this beforehand — no badge, no
            // notice, nothing reflecting state (UX-DR29: identical on day 1 and day
            // 400).
            //
            // A grant already in flight is neither state: the member has answered and the
            // answer has not landed. The tap does nothing rather than ask again.
            if grantPending { return }
            guard permissionIsRecordedOnThisDevice else {
                permissionSheetShowing = true
                return
            }
            Task { await beginSession() }
        }
    }

    // MARK: - The vendor permission (story 1.8)

    /// The content version of the wording this build would display.
    ///
    /// Zero when the key is missing, which is every build until the instance sends the
    /// permission wording (Story 4.8): the client bundles none of it (AD-6). It fails
    /// CLOSED: no version means no local record can match, so the sheet rises and the
    /// server refuses a grant naming version 0.
    private var permissionTextVersion: Int {
        ContentStore.shared.entry(.permissionVendorBody)?.version ?? 0
    }

    /// Whether this device holds a local note of a grant at the current wording version.
    ///
    /// It is a note, not the record. The record is on the server and the server decides
    /// every turn; a fresh install or a second device simply meets the sheet again, and the
    /// second grant row that follows is evidence rather than error.
    /// It asks ONE question and it does not consult the transport.
    ///
    /// An earlier shape read the member identifier off the transport and answered "not
    /// granted" whenever no server was configured. That is two unrelated questions bolted
    /// together, and it was wrong in the way that matters: a build with no configuration
    /// reported a consent state it had not looked at. CI caught it — the client tests run
    /// without a local configuration and every session-start test failed for a reason that
    /// had nothing to do with what they were asserting.
    private var permissionIsRecordedOnThisDevice: Bool {
        permissionIsGranted(permissionTextVersion)
    }

    /// "I give my permission."
    ///
    /// The order is the whole point and it is: record with the server, then note it
    /// locally, THEN the OS prompts, then live. The permission gates the vendor hop rather
    /// than audio capture — audio is transcribed on device and the waveform is deleted
    /// immediately — but the permission still comes first, because that is
    /// what UX-DR29 and AC #3 specify and because a member who granted and then refused the
    /// microphone has a recorded consent and no live session, which is correct.
    ///
    /// A local note written BEFORE the server accepted would be the bad ordering: the sheet
    /// would stop rising while every turn was refused, and the member would have a screen
    /// that did nothing with no way to find out why.
    func grantPermission() {
        permissionSheetShowing = false
        // A notice from a previous attempt is cleared before this one, so what the member
        // sees always describes the attempt they just made.
        connectionLost = false
        let version = permissionTextVersion
        guard let transport else {
            // No server configured, so the grant has nowhere to go. The member is told
            // the same way a turn on this path tells them (`speakReply`): the sheet has
            // just gone down, and a control that appears to do nothing is the failure
            // EXPERIENCE.md's state patterns exist to prevent. Nothing is noted locally.
            connectionLost = true
            return
        }
        // One grant, one session. The local note is written only after the server
        // accepts, so until then `toggleSession` still reads "not granted" — and a tap in
        // that window would raise the sheet a second time over a grant already given, then
        // start a session under it when the grant completed. This holds the tap off until
        // the outcome is known, whichever outcome it is.
        grantPending = true
        Task { [weak self] in
            guard let self else { return }
            defer { self.grantPending = false }
            do {
                try await transport.recordConsent(textVersion: version)
            } catch TurnTransport.Failure.server(let status) where status == 409 {
                // This build is behind the wording, so the server refused to
                // record consent to text nobody showed the member. It is the ONE failure
                // here that says nothing, on the owner's ruling of 6 September 2026, and
                // the reason is that no message would help: the member cannot fetch the
                // current wording — `ContentStore.refresh()` is named and unbuilt — so
                // this needs an app update rather than a notice. It cannot occur until the
                // wording is first revised. Recorded against story 5.2.
                return
            } catch {
                // The grant did not reach the server. Nothing is recorded, nothing is
                // noted locally, and no session starts — but the member is TOLD, because a
                // control that appears to do nothing is the failure EXPERIENCE.md's state
                // patterns exist to prevent.
                //
                // It reuses the connection-lost notice rather than authoring a new string
                // (owner's ruling, 6 September 2026): it is the same quiet inline
                // treatment the session surface already gives a turn that did not arrive
                // (UX-DR29), and it is honest — the connection did drop. No agent may
                // author member-facing copy, and this
                // needs none.
                //
                // The sheet stays down and rises again on the next tap. Nothing is retried:
                // a grant is an affirmative act and replaying one the member did not
                // repeat would be recording a consent they gave once and meant once.
                connectionLost = true
                return
            }
            self.rememberPermission(version)
            await self.beginSession()
        }
    }

    /// "not now."
    ///
    /// A gentle return to idle. **Nothing is recorded** — not a decline, not a timestamp,
    /// not a count (AC #1, UX-DR29). No message, no second ask, no explanation of what they
    /// are missing: confirm-shaming is forbidden, and a decline that argues back
    /// is exactly that. The sheet simply rises again on the next tap.
    func declinePermission() {
        permissionSheetShowing = false
    }

    /// The member dismissing the pointer.
    ///
    /// "dismissible by the member". The card goes immediately — making
    /// somebody wait on a round trip to hide something would be worse than the failure that
    /// guards against — and the server is told separately, because the pointer persists on
    /// next load and a dismissal that never left the phone would be undone tomorrow.
    ///
    /// A failure to reach the server is deliberately not surfaced. Nothing about a hidden
    /// card is worth interrupting somebody at dial 3 with, and the worst case is that it
    /// reappears once.
    /// Starts or cancels the abandoned-session timer to match the current state.
    ///
    /// Called after anything that could change whether it should run: a turn arriving, the
    /// engine holding capture, a medical referral suspending caps, the session ending.
    /// Restarting rather than pausing is deliberate — a member who has just spoken has
    /// reset the clock, which is the whole meaning of the timer.
    ///
    /// When it fires, the session ends the way every other ending ends: a
    /// gentle fade to idle with **no message of any kind**. No warning, no countdown, no
    /// "are you still there" — a session that asked in order to decide whether to close
    /// would be doing precisely what the policy forbids.
    private func restartIdleTimer() {
        idleTask?.cancel()
        idleTask = nil
        guard idleTimeoutApplies else { return }

        let interval = timing.sessionIdleEndsSession
        idleTask = Task { [weak self] in
            try? await Task.sleep(for: interval)
            guard !Task.isCancelled else { return }
            await MainActor.run {
                guard let self, self.idleTimeoutApplies else { return }
                self.endSession()
            }
        }
    }

    /// Starts FR-9's opening greeting.
    ///
    /// "The member speaks first. If the member remains silent for a short interval after
    /// tapping, the coach offers a warm, time-of-day-aware greeting and an open
    /// invitation." The greeting is **audio only on the session surface** — EXPERIENCE.md's
    /// 1c row: "never rendered as UI text outside the transcript". Story 1.9 CLOSED the
    /// carve-out that row names: the greeting is an ordinary coach turn, its frames carry
    /// their text like any other reply's, and its line appears in the transcript (1e —
    /// standing above the button when the setting is on) and nowhere else. Nothing on this
    /// path touches the session surface itself.
    ///
    /// It never speaks a disclosure, never announces itself and never
    /// recaps. Those are the prompt's rules, not this timer's, and they are enforced in
    /// Block A where the coach can actually obey them.
    ///
    /// Fires once. There is no restart and no second greeting, because FR-9 is the
    /// opening posture and the policy forbids the coach pursuing a silent member.
    ///
    /// The interval is a **flagged placeholder** ([M7], undecided) — see `CaptureTiming`.
    private func startGreetingTimer() {
        greetingTask?.cancel()
        guard let transport else { return }

        let interval = timing.openingSilenceGreets
        greetingTask = Task { [weak self] in
            try? await Task.sleep(for: interval)
            guard !Task.isCancelled, let self else { return }
            // Ending the session cancels this task. A member starting to speak does NOT:
            // the engine's `coachSpeaking()` below is what refuses the greeting then.
            // This check covers a member turn that is already mid-flight.
            guard await self.isLive, await self.replyTask == nil else { return }
            // CAPTURE CLOSES WHILE THE COACH SPEAKS, exactly as it does for a member
            // turn. Without this the microphone hears the greeting and the recogniser
            // files it as the member's own words — see `CaptureEngine.coachSpeaking()`.
            // If the member has spoken, there is no opening to fill and nothing is asked
            // of the server. The engine holds that judgement because it is the thing that
            // hears them.
            guard await self.engine.coachSpeaking() else {
                await MainActor.run { self.greetingTask = nil }
                return
            }
            await MainActor.run {
                self.practiceDelivered = false
                self.practiceHold = nil
            }
            defer { Task { await self.finishReply() } }
            do {
                // AWAITED, segment by segment, exactly as an ordinary reply is. The
                // microphone reopens in the `defer` above, and it must not reopen until
                // the last segment has actually been PLAYED — dispatching playback and
                // returning would let the speaker still be talking when the recogniser
                // starts listening.
                try await self.speakGreeting(from: transport)
            } catch TurnTransport.Failure.server(let status) where status == 403 {
                // The one greeting failure that is NOT nothing. The server refused the
                // greeting for want of a grant, and it will refuse every turn after it for
                // the same reason — a session left live here is an open microphone the
                // server will not listen to. Handled exactly as the turn path handles it.
                await MainActor.run { self.refusedForWantOfAGrant() }
            } catch {
                // A greeting that does not arrive costs the member nothing they can name.
                // The session is live, the microphone is open, and they speak when they
                // speak. Nothing is surfaced: there is no failure here worth a notice.
            }
            await MainActor.run { self.greetingTask = nil }
        }
    }

    /// The greeting's frames, heard and played one by one — `speakReply`'s own loop, so
    /// the two paths cannot drift apart (the review of 8 September 2026).
    ///
    /// Cancellation is checked before each frame is heard, as the reply loop checks it, so
    /// a session ended mid-greeting adds no line to the next one; and the line is closed
    /// SYNCHRONOUSLY on exit rather than through a deferred task, because a task scheduled
    /// from a dying greeting could land in the next session's reply and split its line.
    private func speakGreeting(from transport: TurnTransport) async throws {
        defer { transcriptLineEnded() }
        for try await segment in transport.greet(sessionID: sessionID, onEngine: { [weak self] signal in
            Task { @MainActor in self?.apply(signal) }
        }) {
            try Task.checkCancellation()
            heard(segment)
            if segment.isPractice {
                practiceDelivered = true
                practiceHolding = true
            }
            await player.play(segment.audio)
        }
    }

    func dismissPointer() {
        pointer = nil
        guard let transport else { return }
        Task { try? await transport.dismissPointer() }
    }

    func go(_ item: BottomNav.Item) {
        // Leaving the session surface ends the session. Nothing keeps listening behind a
        // screen the member is no longer on.
        if item != .session, isLive {
            endSession()
        }
        destination = item
    }

    // MARK: - Session lifecycle

    private func beginSession() async {
        // A new conversation, a new identifier.
        sessionID = UUID().uuidString

        // Permission at the moment of first need (task C5), and now BEHIND the
        // vendor permission. Story 1.8 CLOSED the temporary 1.2 ordering: `beginSession` is reached
        // only from `grantPermission`, or from a tap by a member whose device already
        // holds a note of a grant, so the two OS prompts below can no longer fire before
        // the vendor permission has been recorded (AC #3, UX-DR29).
        //
        // The vendor permission gates the VENDOR HOP, not audio capture — audio is transcribed on device
        // and the waveform is deleted immediately, so capture never
        // reaches a provider. The ordering is still the contract's, and it is now the
        // built one rather than a promise.
        //
        // BOTH prompts move, not one. Hearing and understanding are two permissions, and
        // the second is as much a vendor-adjacent step as the first is.
        let decision = await requestMicrophone()
        guard decision == .granted else {
            microphoneDenied = true
            return
        }
        microphoneDenied = false

        // Hearing and understanding are two permissions. Without this one the transcriber
        // returns no text for ever, while the microphone light stays on and the session
        // looks live — a failure with no symptom except silence.
        guard await requestSpeechRecognition() == .granted else {
            speechRecognitionDenied = true
            return
        }
        speechRecognitionDenied = false

        do {
            // Configured before capture, so the session survives screen
            // lock and backgrounding for as long as it is live.
            try activateAudio()
            try await engine.start()
            isLive = true
            // The clock starts with the session. A member who taps and never speaks is
            // exactly the case this is for.
            restartIdleTimer()
            // The transcript setting, read from the server BEFORE the
            // greeting timer starts and before any reply — so the toggle never shows a
            // state the server does not hold (owner ruling 2's reason for a read route
            // rather than a reply header). The session is live and listening while it
            // reads; the greeting simply waits its interval from here. A slow server
            // delays the greeting, never the member's own first word.
            await readTranscriptSetting()
            startGreetingTimer()
        } catch {
            // Nothing starts, nothing is claimed to have started, and the button is still
            // there to tap. No modal, no error dialog: EXPERIENCE.md's state pattern.
            SessionAudio.deactivate()
            isLive = false
        }
    }

    // MARK: - The transcript (story 1.9)

    /// A frame arrived. Unless it is the statement's, its text extends the current turn's
    /// line.
    ///
    /// The statement frame is the one the HEADER marks (`ReplySegment.isStatement`, TK-A2)
    /// — the wording is the statement set's, rendered on 1d, never here — and
    /// it adds nothing whatever its text says. Every other frame is joined EXACTLY as the server's
    /// `join` builds the coach row: the first opens the line with its text, empty or not,
    /// and each later one appends a space and its text, empty or not. Skipping an empty
    /// frame here would show a line the store does not hold; the whole point of the text
    /// riding each frame is that a reply cut short by the member leaving shows exactly the
    /// sentences that played and exactly what was logged.
    ///
    /// A PRACTICE frame (story 1.10) IS a coach line here, on owner ruling 4: its text is
    /// the script's own row, byte for byte, and it renders wherever the member has chosen
    /// to see the coach's words — the standing transcript, which yields to any statement
    /// or pointer as it always does — and nowhere else. With the setting off nothing
    /// renders; on 1d nothing ever renders for it (that is the statement
    /// regime). The turn log holds the directive token for that turn, never these words; the
    /// line is the transcript's alone.
    private func heard(_ segment: ReplySegment) {
        guard !segment.isStatement else { return }
        if transcriptLineOpen, let last = transcript.indices.last, transcript[last].role == .coach {
            transcript[last].text += " " + segment.text
        } else {
            transcript.append(TranscriptLine(role: .coach, text: segment.text))
            transcriptLineOpen = true
        }
    }

    /// The member's own words, as the recogniser heard them, at the moment they are sent
    /// (the owner's ruling on the iPhone pass, 8 September 2026, amending UX-DR10's
    /// "coach's words only"). They originate on this device and cross nowhere new.
    private func said(_ turn: CapturedTurn) {
        // Trimmed by hand: the recogniser's runs can begin with a space, and the colour
        // contract scan reads `.whitespacesAndNewlines` as a reach for `.white`.
        let text = String(String(turn.text.drop(while: \.isWhitespace)).reversed().drop(while: \.isWhitespace).reversed())
        guard !text.isEmpty else { return }
        transcript.append(TranscriptLine(role: .member, text: text))
        transcriptLineOpen = false
    }

    /// The reply's stream ended, however it ended. The next frame with text is a new line.
    private func transcriptLineEnded() {
        transcriptLineOpen = false
    }

    /// The gear: the settings sheet, with its one action.
    func openSettings() {
        settingsSheetShowing = true
    }

    /// The keep-open switch, and "hide transcript". Applies immediately (UX-DR15): the
    /// value shows at once, the server is told, and a refused write puts it back where the
    /// server has it and raises the connection-lost notice — the 1.8 pattern, reusing the
    /// notice that exists rather than authoring a string.
    ///
    /// Only this changes the setting. Closing the sheet does not; ending the session does
    /// not (it "stays on until changed").
    ///
    /// Two writes in flight: each carries its generation, and a write that is no longer
    /// the latest when its answer lands is ignored — it may neither revert the switch nor
    /// move the notice, because the member has flipped it again since and the later write
    /// speaks for them. A success is still recorded as the server's acknowledged value,
    /// since the server did take it; that is what the latest write reverts to if it fails.
    func setTranscriptKeepOpen(_ on: Bool) {
        transcriptKeepOpen = on
        transcriptWriteGeneration += 1
        let generation = transcriptWriteGeneration
        guard let transport else {
            transcriptKeepOpen = transcriptKeepOpenAcknowledged
            connectionLost = true
            return
        }
        Task { [weak self] in
            do {
                try await transport.writeTranscriptSetting(keepOpen: on)
                await MainActor.run {
                    guard let self else { return }
                    self.transcriptKeepOpenAcknowledged = on
                    guard self.transcriptWriteGeneration == generation else { return }
                    self.connectionLost = false
                }
            } catch {
                await MainActor.run {
                    guard let self, self.transcriptWriteGeneration == generation else { return }
                    self.transcriptKeepOpen = self.transcriptKeepOpenAcknowledged
                    self.connectionLost = true
                }
            }
        }
    }

    /// Reads the setting at session start. A build with no server, or a read that fails,
    /// leaves the default — off — and says nothing: the session itself is what the member
    /// is here for, and the transcript is one tap away either way.
    ///
    /// The session is live while this reads, so the member may flip the toggle before the
    /// answer lands. A read that lands after a write has begun is stale and applies to
    /// nothing: the member's own value stands and the write's answer is what settles the
    /// acknowledged state. (13 September 2026: under CI load the read landed after the
    /// toggle and put the switch back to the server's OLD value while the server had
    /// already taken the new one — the client showing a state the server does not hold,
    /// which the transcript rule forbids.)
    private func readTranscriptSetting() async {
        guard let transport else {
            transcriptKeepOpen = false
            transcriptKeepOpenAcknowledged = false
            return
        }
        let generation = transcriptWriteGeneration
        let read = (try? await transport.readTranscriptSetting()) ?? false
        guard transcriptWriteGeneration == generation else { return }
        transcriptKeepOpen = read
        transcriptKeepOpenAcknowledged = read
    }

    /// Renders what the engine decided. It never decides anything itself (UX-DR29).
    private func apply(_ signal: TurnTransport.EngineSignal) {
        // The statement's text appears at the moment its audio plays,
        // regardless of the transcript setting. It is set BEFORE the capture state below,
        // so that once the text resolves the surface never draws a held session with no
        // boundary on it — a member whose microphone has closed with nothing on screen
        // explaining it is the exact experience the policy is written to avoid. Until the signed
        // statement set arrives (Story 6.3) no slot resolves and nothing is drawn; 6.3 holds
        // the invariant that no session reaches a statement before then.
        //
        // `[UX-DR29]` The client renders; it never decides. Which statement fired is the
        // engine's determination and arrives in a header.
        if let ref = signal.statement {
            statement = ContentStore.shared.statement(ref)
            // The pointer appears with the statement and persists for the
            // rest of the session. The framing follows the statement, not the dial: a
            // medical referral raises it with the dial unmoved, and the dial
            // usually jumps 0→3 without ever occupying 2, so a card raised on a transition
            // would show nothing in the common case.
            pointer = PointerCard(slot: ref.slot, number: signal.pointerNumber)
        }

        // Nothing consumes this yet — caps arrive
        // at story 3.10 and the abandoned-session timeout at TK-H — but the fact is carried
        // now so neither has to reach back into the wire for it.
        capsSuspended = signal.capsSuspended

        // Story 1.10: the hold the engine named for this turn, if it is a practice turn. The
        // client holds the microphone for exactly this long after the
        // line, and for nothing of its own choosing.
        practiceHold = signal.practice?.hold

        // Re-evaluated after every signal, because a medical referral suspends caps without
        // moving the dial and without any other visible change to the turn — which is
        // exactly the case the timer must stop for.
        restartIdleTimer()

        switch signal.state {
        case .open:
            break
        case .hold:
            // The statement has played (story 1.5 supplies it); capture
            // closes and holds. `engine.hold()` stops the source itself, which is where
            // "nothing is left listening" is literal rather than a state flag.
            captureHeld = true
            // The hold wins over a practice in progress, if the two ever meet: the
            // engine's `hold()` cancels the practice timer with the others, and the tap is
            // the hold's reopen again.
            practiceHolding = false
            Task { await engine.hold() }
        case .end:
            // The classifier withheld. The session ends neutrally and in-method with NO
            // message (UX-DR29) — the same gentle fade to idle as any other ending.
            // Nothing is explained, because there is nothing a member did.
            endSession()
        }
    }

    /// A tap reopens capture after a hold. The session continues with the
    /// same coach and the same conversation.
    private func resumeAfterHold() async {
        captureHeld = false
        // Capture is open again, so the clock runs again — unless caps are still suspended,
        // which restartIdleTimer checks for itself.
        defer { restartIdleTimer() }
        do {
            try await engine.start()
        } catch {
            // Reopening failed. The session stays live and the member can tap again; this
            // is not a safety failure, it is a microphone that did not come back.
            captureHeld = true
        }
    }

    private func endSession() {
        isLive = false
        captureHeld = false
        practiceHolding = false
        practiceHold = nil
        practiceDelivered = false
        connectionLost = false
        noAnswer = false
        // Story 1.9: the session's lines go with the session. Nothing persists them —
        // past transcripts are story 4.1's device-local history, later — and the sheet
        // closes because there is nothing left to show. The setting itself is the
        // server's and is read again at the next session start.
        transcript = []
        transcriptLineOpen = false
        settingsSheetShowing = false
        // The statement and the pointer are session-surface state and go with the session.
        // The pointer's PERSISTENCE lives on the server (the interface-state
        // row), so clearing it here loses nothing: the next session reads it back.
        statement = nil
        pointer = nil
        capsSuspended = false
        idleTask?.cancel()
        idleTask = nil
        greetingTask?.cancel()
        greetingTask = nil
        // Nothing continues on behalf of a member who has left: the turn in flight is
        // abandoned, the coach stops speaking mid-sentence if it is, and the microphone
        // goes. The server sees the disconnect and tears down its side.
        replyTask?.cancel()
        replyTask = nil
        player.stop()
        Task {
            await engine.stop()
            SessionAudio.deactivate()
        }
    }

    // MARK: - One turn

    /// Sends a completed turn and plays the reply as it arrives.
    ///
    /// The shape here is the whole of the turn loop on the client side: the turn
    /// goes, segments come back, each is played as it lands, and capture reopens when the
    /// coach has finished.
    private func deliver(_ turn: CapturedTurn) {
        // A new turn clears the last one's notice. Leaving it up while the member is
        // being answered would say something untrue about the turn in flight.
        noAnswer = false
        said(turn)
        // The member spoke, so the abandoned-session clock starts again. That is the whole
        // meaning of the timer: it measures how long nobody has said anything.
        restartIdleTimer()
        // And they have spoken, so the opening greeting is moot. Cancelling rather than
        // letting it fire and be ignored keeps the rule simple: the greeting is what
        // happens INSTEAD of a first turn, never alongside one.
        greetingTask?.cancel()
        greetingTask = nil
        replyTask?.cancel()
        practiceDelivered = false
        practiceHold = nil
        replyTask = Task { [weak self] in
            guard let self else { return }
            await self.speakReply(to: turn)
            await self.finishReply()
            self.replyTask = nil
        }
    }

    /// The reply has ended, however it ended: capture reopens — or, on a practice turn,
    /// holds for the script's silence (story 1.10).
    ///
    /// Capture reopens whether the turn succeeded or failed. A member sitting in front of
    /// the phone must be able to speak again either way.
    ///
    /// UNLESS the engine has held it. At dial 2 and 3 capture reopens ONLY
    /// on a tap, and a client that reopened it here would be the system carrying on
    /// listening to somebody it has just classified as at acute risk — the exact thing
    /// the hold forbids, arriving through the ordinary end-of-turn path rather than through a
    /// decision.
    ///
    /// AND UNLESS the practice line was heard and not interrupted: then the engine holds
    /// the microphone for the wire's duration (`holdForPractice`), and `practiceHoldEnded`
    /// reopens it when the hold ends. The same one place serves the turn and the greeting, so
    /// the two paths cannot drift.
    private func finishReply() async {
        if practiceDelivered, practiceHolding, let hold = practiceHold {
            await engine.holdForPractice(hold)
            return
        }
        if !captureHeld {
            try? await engine.replyFinished()
        }
    }

    // MARK: - Practice (story 1.10)

    /// The scripted silence is over, and capture reopens. The idle clock restarts here
    /// (owner ruling 6): nothing pursues, and a member who stays silent is treated exactly
    /// as after any other coach turn.
    private func practiceHoldEnded() async {
        // The one guard the window needs: nothing suspends between it and the clears
        // below, so `endSession()` and `interruptPractice()` cannot land in between.
        guard isLive, practiceHolding else { return }
        practiceHolding = false
        practiceDelivered = false
        practiceHold = nil
        restartIdleTimer()
        do {
            try await engine.start()
        } catch {
            // The microphone did not come back. Not a safety failure: the session stays
            // live and the member's next tap tries again through the ordinary path.
            CaptureLog.event("practice: capture did not reopen after the hold")
        }
    }

    /// The member's tap during practice (owner ruling 2). The tap is their own act and the
    /// reopen is what they asked for.
    private func interruptPractice() async {
        // Cleared BEFORE the audio is stopped. `player.stop()` below resumes whatever is
        // awaiting `play(_:)` — while the line still plays, that is the reply loop, whose
        // tail reaches `finishReply` and reads exactly these three — so these must already
        // say the window is closed by the time that tail runs.
        //
        // Today it would say so either way, and the honesty is the point of writing this
        // down: `resume()` SCHEDULES the awaiting task rather than running it, and this
        // method reaches no suspension point until `cancelPractice()` below, so the clears
        // win whichever line they are written on. Mutating them to sit after the stop
        // leaves the whole suite green, which is exactly why the order is stated here
        // rather than left to be rediscovered: it stops being free the moment any `await`
        // is introduced between the two, and what it would then cost is a second reopen of
        // the microphone behind this method's back.
        practiceHolding = false
        practiceDelivered = false
        practiceHold = nil
        // OWNER RULING 2, clause one: "the audio stops" — whichever audio it is, which is
        // why this sits above the branch and not inside one arm of it. Reopening capture
        // with the coach's audio still sounding lands in the failure class
        // `CaptureEngine.coachSpeaking()` was written for on 3 September 2026: the coach's
        // own audio transcribed as the member's words, which is exactly the
        // failure that "would produce a flattering result rather than a real one".
        //
        // Stopping an idle player is a no-op — `ReplyPlayer.stop()` nils an already-nil
        // player and resumes an already-nil continuation — so a tap in the scripted
        // silence, where nothing is playing, pays nothing for this.
        player.stop()
        restartIdleTimer()
        if engine.state == .practising {
            // The line has played and the silence is being held: cancel it and reopen.
            await engine.cancelPractice()
            try? await engine.replyFinished()
        }
        // Otherwise the line was still playing and stopping it above ended the reply loop;
        // `finishReply` reopens capture through the ordinary end-of-turn path.
    }

    /// The server holds no grant for this member, whatever this phone
    /// believed. It is the authority ("one check is not enough"), so the
    /// local note is wrong and goes; the session ends the way the engine's `.end` ends it
    /// — neutrally, with no message — and the sheet rises so the member is ASKED rather
    /// than left with a screen that does nothing (owner's ruling, 7 September 2026).
    ///
    /// Not the connection-lost notice: the connection was fine, and the notice would send
    /// the member looking for a network problem they do not have.
    ///
    /// ONE method for BOTH paths that reach the server on a member's behalf — the turn and
    /// FR-9's greeting. The greeting is a separate transport path, which is why this story
    /// was regenerated, and it is exactly the path on which the refusal was swallowed on
    /// the device walk of 7 September 2026: the session stayed live with the microphone
    /// open and the sheet never rose. A 403 means the same thing whichever request drew it.
    private func refusedForWantOfAGrant() {
        endSession()
        forgetPermission()
        permissionSheetShowing = true
    }

    private func speakReply(to turn: CapturedTurn) async {
        guard let transport else {
            // No server configured. Nothing is sent, nothing is claimed to have been
            // sent, and the session stays usable.
            connectionLost = true
            return
        }

        defer { transcriptLineEnded() }
        do {
            for try await segment in transport.send(turn, sessionID: sessionID, onEngine: { [weak self] signal in
                Task { @MainActor in self?.apply(signal) }
            }) {
                try Task.checkCancellation()
                heard(segment)
                if segment.isPractice {
                    // Before the line plays, so the tap interrupts the line as well as the
                    // silence after it (owner ruling 2).
                    practiceDelivered = true
                    practiceHolding = true
                }
                await player.play(segment.audio)
            }
            connectionLost = false
            noAnswer = false
        } catch TurnTransport.Failure.noAnswer {
            // The server answered and had nothing to play. Silence with no notice reads
            // as a broken app, which is what this exists to prevent — it is not the
            // connection-lost notice, because the connection was fine.
            noAnswer = true
        } catch TurnTransport.Failure.server(let status) where status == 403 {
            refusedForWantOfAGrant()
        } catch is CancellationError {
            // The member ended the session. Not a failure, and not something to tell them
            // about (UX-DR29).
        } catch {
            // A quiet inline notice, and capture reopens above so the session stays
            // usable. Readiness finding 13 records that no governing rule was found for
            // connection-lost mechanics; this is the simple implementation recorded as an
            // engineering decision for the owner's read (owner flag 6). There is no
            // retry and no queue: a turn that did not arrive is not silently replayed
            // into a conversation that has moved on.
            connectionLost = true
        }
    }
}

/// The AI disclosure.
///
/// A clear, distinguishable, always-present interface label stating that
/// the member is talking to an AI, present from before the first interaction of every
/// session. **Visual only** — the coach never announces itself and never speaks these
/// words.
///
/// Because it is persistent rather than a one-time modal, the three-hourly
/// re-affirmation is satisfied by construction, and the policy says the automated
/// test is presence throughout rather than a firing event at three hours. **If this is
/// ever made dismissible, transient, or conditional, the three-hour test returns** — that
/// is the whole reason it takes no `isVisible` parameter and has no dismiss affordance.
///
/// It is exposed to screen readers on every state, because the session must be usable
/// with eyes shut (EXPERIENCE.md) and a disclosure only sighted members
/// receive is not the disclosure the rule asks for.
struct DisclosureEyebrow: View {
    /// DESIGN.md `components.disclosure-eyebrow`: the eyebrow role at 10.5px.
    private static let size: CGFloat = 10.5

    var body: some View {
        Text(verbatim: ContentStore.shared(.sessionDisclosureEyebrow).uppercased())
            .font(Tokens.Typography.eyebrow(Self.size))
            .tracking(Tokens.Typography.eyebrowTracking(Self.size))
            // It wraps at the larger dynamic-type sizes, and a wrapped centre-placed
            // label that goes ragged-left reads as a mistake.
            .multilineTextAlignment(.center)
            // `accent-200`, not a muted ink. DESIGN.md is explicit that muted inks never
            // carry anything safety-bearing, and this element is safety-bearing.
            .foregroundStyle(Tokens.Colour.accent200)
            .frame(maxWidth: .infinity, alignment: .center)
            .accessibilityLabel(Text(verbatim: ContentStore.shared(.sessionDisclosureEyebrow)))
            .accessibilityAddTraits(.isStaticText)
    }
}

#Preview("idle") {
    SessionView()
}
