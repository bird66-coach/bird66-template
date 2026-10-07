import SwiftUI
import Testing
@testable import Mentor

/// Task F5's UI contract on both session-surface states, asserted rather than inspected.
///
/// Where the rule is about behaviour the model owns, it is tested by running the model.
/// Where the rule is an absence — no banned element, no state reflection, nothing that
/// could make the disclosure go away — it is tested against the source, because an
/// absence has no runtime symptom until the day it is no longer absent.
@MainActor
struct SessionSurfaceContractTests {

    // MARK: - The AI-disclosure eyebrow (UX-DR7)

    // The disclosure's text is not the client's to hold (AD-6): the instance sends it
    // (Stories 5.10 and 6.8), so no test here asserts that it has text.

    /// Undismissable by construction: `DisclosureEyebrow` takes no arguments, so there is
    /// no `isVisible`, no `dismiss`, and nothing a caller could pass to turn it off.
    /// This test is the compile-time proof written down; if a parameter is ever added,
    /// this line stops compiling.
    @Test("the eyebrow has no visibility or dismissal input at all")
    func eyebrowTakesNoInput() {
        _ = DisclosureEyebrow()
    }

    /// The eyebrow is not rendered behind a condition, and carries no modifier that could
    /// hide it. The three-hourly re-affirmation is discharged by permanence;
    /// the moment the element becomes conditional, that discharge is gone and the
    /// three-hour test returns.
    @Test("nothing conditions the eyebrow away")
    func eyebrowIsUnconditional() throws {
        let view = try ClientSource.file("SessionView.swift", under: "Session")
        guard
            let surface = view.code.range(of: "var sessionSurface"),
            let eyebrow = view.code.range(of: "DisclosureEyebrow()", range: surface.upperBound..<view.code.endIndex)
        else {
            Issue.record("the session surface does not render a DisclosureEyebrow")
            return
        }
        let before = view.code[surface.upperBound..<eyebrow.lowerBound]
        for branch in ["if ", "switch ", "guard "] {
            #expect(!before.contains(branch),
                    "the disclosure eyebrow now sits behind a `\(branch.trimmingCharacters(in: .whitespaces))` — it is present on every session-surface state without exception (UX-DR7)")
        }
        // Nothing applied to it hides it either.
        let applied = view.code[eyebrow.upperBound...].prefix(200)
        for hider in [".opacity(", ".hidden(", ".accessibilityHidden(", ".isHidden"] {
            #expect(!applied.contains(hider),
                    "the disclosure eyebrow carries \(hider) — it is never dismissible and never transient")
        }
    }

    // MARK: - The session button contract (UX-DR6)

    /// One component, two states, one caption contract — and **no disabled appearance
    /// anywhere in the file** (UX-DR6, closing clause). A member reaching for the one
    /// control in the room must never find it greyed out; a refusal raises a notice
    /// instead, which `SessionSurfaceTests` covers.
    @Test("the session button has no disabled appearance")
    func neverDisabledLooking() throws {
        let button = try ClientSource.file("SessionButton.swift", under: "Session")
        for needle in [".disabled(", "isEnabled", "isDisabled", "disabledInk", ".grayscale("] {
            let offends = button.code.contains(needle)
            #expect(!offends,
                    "SessionButton reaches for \(needle) — the session button is never disabled-looking (UX-DR6)")
        }
    }

    /// Both states carry their own caption key and their own ink, and both come from the
    /// state rather than from a call site, so the two halves cannot drift.
    /// A held session draws as not-listening, because it is not listening.
    ///
    /// The story 1.4 device pass of 28 August 2026 found the surface deriving its button
    /// from `isLive`, which stays true throughout a hold — a hold closes the listening and
    /// not the session. So at dial 3 the screen drew the live button and the caption "tap
    /// to end" while the microphone was shut: it told the member they were being heard
    /// when they were not, and the tap it invited REOPENS capture rather than ending
    /// anything.
    ///
    /// Asserted over the source, in the ColourContractTests pattern, because what must be
    /// pinned is which property the surface reads. A test of `listening` alone would go on
    /// passing if the view went back to reading `isLive` tomorrow, which is exactly the
    /// regression this exists to catch.
    @Test("the session button is drawn from listening, never isLive")
    func heldSessionDrawsIdle() throws {
        let view = try ClientSource.file("SessionView.swift", under: "Session")

        #expect(view.code.contains("model.listening ? .live : .idle"),
                "the session button must be drawn from `listening`: a held session is live with the microphone shut")
        #expect(!view.code.contains("model.isLive ? .live : .idle"),
                "the session button is drawn from `isLive`, so a held session renders as listening")
    }

    @Test("both button states carry the caption contract DESIGN.md specifies")
    func captionContract() {
        #expect(SessionButton.State.idle.captionKey == .sessionIdleCaption)
        #expect(SessionButton.State.live.captionKey == .sessionLiveCaption)

        let idle = SessionButton.State.idle.captionInk.resolve(in: EnvironmentValues())
        let live = SessionButton.State.live.captionInk.resolve(in: EnvironmentValues())
        let accent100 = Tokens.Colour.accent100.resolve(in: EnvironmentValues())
        let mutedDark = Tokens.Colour.inkMutedDark.resolve(in: EnvironmentValues())

        // DESIGN.md "Components", session button: idle caption `{colors.accent-100}`,
        // live caption `{colors.ink-muted-dark}`.
        #expect(idle.red == accent100.red && idle.green == accent100.green && idle.blue == accent100.blue)
        #expect(live.red == mutedDark.red && live.green == mutedDark.green && live.blue == mutedDark.blue)

        // And every state carries the contract, not just the two named above — a third
        // state added without a caption would be a button that says nothing to a member
        // with their eyes shut.
        for state in SessionButton.State.allCases {
            #expect(!ContentStore.shared(state.captionKey).isEmpty,
                    "the \(state) session button has no caption, so it announces nothing (UX-DR6; EXPERIENCE.md \"usable with eyes shut\")")
        }
    }

    /// The geometry holds still: one diameter for both states, at DESIGN.md's 112px.
    /// It rendered at roughly 170pt once, because the halo rings were laid out as
    /// siblings instead of as a background — and it looked entirely plausible.
    @Test("the button is 112pt, and the same 112pt in both states")
    func geometryHoldsStill() throws {
        #expect(Tokens.Layout.sessionButtonDiameter == 112)
        let button = try ClientSource.file("SessionButton.swift", under: "Session")
        let haloIsBackground = button.code.contains(".background { halo }")
        #expect(haloIsBackground,
                "the halo must be a background — as a sibling in a stack it sets the layout size and the button renders far larger than 112pt")
        #expect(button.code.contains(".frame(width: diameter, height: diameter)"))
    }

    /// The 112pt disc must be tappable, not merely drawn.
    ///
    /// The live face is `Circle().strokeBorder` plus a 14pt glyph, and a stroked shape has
    /// no interior for hit-testing — so without an explicit content shape the tappable
    /// region of a live session was a 1.5pt ring and a 14pt square. Starting a session
    /// always worked; ending one took several attempts. It was reported from the device,
    /// not by any test, because the button measured a correct 112pt in every render
    /// assertion: nothing about the drawing was wrong, only what could be touched.
    ///
    /// This also guards task B6's ≥44pt tap target, which the geometry alone does not.
    @Test("the whole button face is tappable, in both states")
    func theFaceIsTappable() throws {
        let button = try ClientSource.file("SessionButton.swift", under: "Session")
        #expect(button.code.contains(".contentShape(Circle())"),
                "a stroked circle has no interior hit area — the live state becomes almost untappable without an explicit content shape")
    }

    // MARK: - The nav fade (UX-DR9)

    /// The nav fades out for the live session and returns at session end — including for
    /// a member using VoiceOver, who must not find three controls that are not on screen.
    @Test("the nav is bound to the live state, in opacity, in hit testing, and in the accessibility tree")
    func navFade() throws {
        let view = try ClientSource.file("SessionView.swift", under: "Session")
        for binding in [
            ".opacity(model.isLive ? 0 : 1)",
            ".allowsHitTesting(!model.isLive)",
            ".accessibilityHidden(model.isLive)",
        ] {
            let present = view.code.contains(binding)
            #expect(present,
                    "the bottom nav no longer carries `\(binding)` — it fades out for the live session and returns at session end (UX-DR9)")
        }
        let animated = view.code.contains("value: model.isLive")
        #expect(animated, "the nav's change is not animated (UX-DR9)")
    }

    /// 400ms, and never a spring (UX-DR4). The fade's duration is the system default, so
    /// asserting the token asserts the fade.
    @Test("the standard motion is a 400ms curve that collapses to nothing under reduced motion")
    func motionContract() {
        #expect(Tokens.Motion.standard == 0.4)
        #expect(Tokens.Motion.minimum == 0.2)
        #expect(Tokens.Motion.standardAnimation(reduceMotion: true) == nil,
                "reduced motion must remove the animation, not slow it down (NFR-14, UX-DR31)")
        #expect(Tokens.Motion.standardAnimation(reduceMotion: false) != nil)
    }

    /// The accessibility contract that `VoiceOverTests` walks, held as source facts so
    /// that it is still guarded on a runner where no accessibility tree exists.
    @Test("the accessibility contract is wired the way the VoiceOver pass expects")
    func accessibilityWiring() throws {
        let view = try ClientSource.file("SessionView.swift", under: "Session")
        let button = try ClientSource.file("SessionButton.swift", under: "Session")

        // The caption below the button says what the button says. One voice, not two.
        let captionHidden = view.code.contains(".accessibilityHidden(true)")
        #expect(captionHidden, "the button's caption is no longer hidden from VoiceOver — a member with their eyes shut would hear the same sentence twice")

        // The eyebrow is announced from the content row, un-uppercased.
        let eyebrowLabel = view.code.contains(".accessibilityLabel(Text(verbatim: ContentStore.shared(.sessionDisclosureEyebrow)))")
        #expect(eyebrowLabel, "the disclosure's VoiceOver label is no longer the un-uppercased content row — screen readers spell out all-caps text")

        // The button's label is its caption, read from content, never written here.
        let buttonLabel = button.code.contains("ContentStore.shared(state.captionKey)")
        #expect(buttonLabel, "the session button's VoiceOver label is no longer read from content (UX-DR34) — and the state change is what announces itself")
    }

    /// Story 1.9's controls, wired the way the VoiceOver walk in `TranscriptTests` expects.
    ///
    /// The walk itself needs the accessibility runtime and does not run on CI, so the facts
    /// it reads back are pinned here as source: the gear and "hide transcript" are labelled
    /// from content; the "show transcript" switch is labelled from content and carries the
    /// toggle trait in source, not only by the grace of the `Toggle` its token style wraps
    /// (the review of 8 September 2026); and every standing line is static text. Tested by
    /// violation: the trait's line removed, and this fired — the walk did not, because
    /// SwiftUI's `Toggle` supplies the trait itself, which is exactly why it is pinned here.
    @Test("the transcript controls' accessibility contract is wired the way the VoiceOver pass expects")
    func transcriptAccessibilityWiring() throws {
        let view = try ClientSource.file("SessionView.swift", under: "Session")
        let sheet = try ClientSource.file("TranscriptSheet.swift", under: "Session")

        #expect(view.code.contains(".accessibilityLabel(Text(verbatim: ContentStore.shared(.sessionSettings)))"),
                "the gear is no longer labelled from content — VoiceOver would announce a glyph, or nothing (UX-DR34)")
        #expect(view.code.contains(".accessibilityLabel(Text(verbatim: ContentStore.shared(.transcriptHide)))"),
                "\"hide transcript\" is no longer labelled from content (UX-DR34)")

        // The switch: labelled, and a toggle rather than the button its style draws.
        guard let toggle = sheet.code.range(of: "struct ShowTranscriptToggle"),
              let style = sheet.code.range(of: "struct TokenToggleStyle", range: toggle.upperBound..<sheet.code.endIndex) else {
            Issue.record("the \"show transcript\" switch was not found — has it moved?")
            return
        }
        let switchCode = String(sheet.code[toggle.lowerBound..<style.lowerBound])
        #expect(switchCode.contains(".accessibilityLabel(Text(verbatim: ContentStore.shared(.transcriptShow)))"),
                "the switch is no longer labelled from content (UX-DR34)")
        #expect(switchCode.contains(".accessibilityAddTraits(.isToggle)"),
                "the switch no longer carries the toggle trait — VoiceOver announces its custom style's button, with no state to read (NFR-14, UX-DR31)")

        // Every standing line is static text, in order, announced on navigation and never
        // on arrival (engineering decision 7).
        guard let standing = sheet.code.range(of: "struct StandingTranscript") else {
            Issue.record("the standing transcript was not found — has it moved?")
            return
        }
        let standingCode = String(sheet.code[standing.lowerBound...])
        #expect(standingCode.contains(".accessibilityAddTraits(.isStaticText)"),
                "the standing transcript's lines are no longer static text to VoiceOver")
    }

    // MARK: - Idle is identical on day 1 and day 400 (UX-DR29)

    /// Two launches, and nothing distinguishes them.
    ///
    /// `SessionSurface` is the only thing behind the idle screen, so if the screen could
    /// reflect anything back at the member it would have to come from here.
    @Test("a freshly launched surface is identical every time")
    func idleIsIdenticalAcrossLaunches() {
        for _ in 0..<2 {
            let surface = SessionSurface(
                engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
                requestMicrophone: { .granted },
                requestSpeechRecognition: { .granted },
                activateAudio: {},
                permissionIsGranted: { _ in true }
            )
            #expect(surface.destination == .session)
            #expect(surface.isLive == false)
            #expect(surface.connectionLost == false)
            #expect(surface.microphoneDenied == false)
        }
    }

    /// Nothing the idle screen renders could carry state across a launch, because nothing
    /// in the client can store any. No greeting, no summary, no count, no streak, no
    /// "welcome back" — and no mechanism by which one could arrive.
    @Test("the client has no persistence and no clock on any member surface")
    func nothingReflectsState() throws {
        let persistence = ["UserDefaults", "@AppStorage", "@SceneStorage", "SwiftData",
                           "NSPersistentContainer", "NSUbiquitousKeyValueStore", "Keychain",
                           "FileManager.default.createFile", "Data.write", ".write(to:"]

        // ONE FILE MAY STORE ONE THING, and the exception is narrow on purpose.
        //
        // Story 1.8's owner ruling 2 requires the client to keep a local record of having
        // granted the vendor permission — the client half of the
        // two-sided guard, "the client does not upload unless the flag is set,
        // and the server refuses… One check is not enough". There is no endpoint by which
        // a client can ask, and none was added: a member-state route was rejected at the
        // read as seam-5 work for a problem this pattern already solves.
        //
        // So this assertion is scoped rather than deleted, and the scope is one file.
        // What it still guarantees is the thing it was written for:
        //
        //   - No audio and no member content is written to the device. The
        //     note is an integer, and the assertion below proves nothing else stores
        //     anything at all.
        //   - UX-DR29: the idle screen is identical on day 1 and day 400.
        //     The note answers a question about an ACTION — whether a tap raises the sheet
        //     or starts a session — and never about what to draw. `nothingOnTheIdleScreen
        //     ReadsThePermissionRecord` below is what holds that, and it is the half of
        //     this rule the exception could actually have weakened.
        let permittedToStore = "Session/PermissionRecord.swift"
        for file in try ClientSource.files() where !file.path.hasSuffix(permittedToStore) {
            for needle in persistence {
                let offends = file.code.contains(needle)
                #expect(!offends,
                        "\(file.path) reaches for \(needle) — the idle screen is identical on day 1 and day 400 (UX-DR29), and no audio or member data is written to the device")
            }
        }

        // And the one permitted file stores ONE integer under one key, nothing else.
        let record = try ClientSource.file("PermissionRecord.swift", under: "Session")
        for forbidden in ["Data.write", ".write(to:", "SwiftData", "Keychain",
                          "NSUbiquitousKeyValueStore", "FileManager"] {
            #expect(!record.code.contains(forbidden),
                    "PermissionRecord reaches for \(forbidden) — it holds a version number and nothing else")
        }

        // The clock is a capture and transport concern. On a MEMBER SURFACE it could only
        // be a time-of-day greeting or something that reflects state, and neither belongs
        // there.
        //
        // Story 1.7 landed FR-9's greeting and this assertion HELD: the time-of-day band
        // lives in `Transport/TimeOfDay.swift`, because it is a value that travels on the
        // wire and never a thing the surface draws. The greeting is audio only ON THE
        // SESSION SURFACE — EXPERIENCE.md's 1c row, "never rendered as UI text outside the
        // transcript"; story 1.9 closed that carve-out and its line now appears in the
        // transcript sheet, which still needs no clock — so nothing on the session surface
        // needs to know the hour, and this scan stays as strict as it was written. The idle screen is identical on day 1
        // and day 400, and a clock on the surface is the first thing that would change it.
        for area in ["Session", "DesignSystem", "Content"] {
            for file in try ClientSource.files(under: area) {
                for needle in ["Date()", "Calendar.current", "DateFormatter", "timeIntervalSince1970"] {
                    let offends = file.code.contains(needle)
                #expect(!offends,
                            "\(area)/\(file.path) reads the clock — nothing on the session surface reflects state or time of day (UX-DR29; FR-9's opening posture is story 1.7)")
                }
            }
        }
    }

    /// Story 1.9, TK-D2. The statement's text displays "regardless of the
    /// transcript setting". Structurally: the surface's statement render names nothing of the
    /// transcript, and the transcript's own views name nothing of the statement. Two
    /// directions, both scanned, so 1d and 1e cannot quietly couple.
    @Test("the statement render and the transcript never name each other")
    func statementAndTranscriptAreIndependent() throws {
        let view = try #require(try ClientSource.files(under: "Session")
            .first { $0.path.hasSuffix("SessionView.swift") })
        // The 1d block: from the statement's `if let` to the button that follows it.
        guard let start = view.code.range(of: "if let statement = model.statement"),
              let end = view.code.range(of: "SessionButton(state: buttonState)", range: start.upperBound..<view.code.endIndex) else {
            Issue.record("the statement render was not found — has 1d moved?")
            return
        }
        let statementBlock = String(view.code[start.lowerBound..<end.lowerBound])
        #expect(!statementBlock.lowercased().contains("transcript"),
                "the statement render reads the transcript (independent of the setting, story 1.5)")

        // The transcript may borrow the statement's TYPOGRAPHY role (the owner's ruling for
        // the standing transcript); it may never reach for statement STATE.
        let sheet = try #require(try ClientSource.files(under: "Session")
            .first { $0.path.hasSuffix("TranscriptSheet.swift") })
        for needle in ["model.statement", "FixedStatement", "StatementRef", "X-Coach-Statement", ".statement(", "statementHeader"] {
            #expect(!sheet.code.contains(needle),
                    "the transcript sheet reaches for \(needle) (the statement's channel is 1d; the transcript holds the two voices and never the statement — the owner's ruling on the handset, 8 September 2026)")
        }
    }

    /// Story 1.9. "No sharing, no shared transcripts, no shareable
    /// clips" — the governing document calls the no-sharing rule the most load-bearing absence in
    /// the design. The transcript is the first surface that holds the coach's words as
    /// text, so this is where a copy or share affordance would first be reached for. None
    /// exists, selection stays at the platform default (off for `Text`), and this scan keeps
    /// it so. Tested by violation at story 1.9: each needle injected into the sheet fired.
    @Test("nothing in the client selects, copies or shares text")
    func nothingSelectsCopiesOrShares() throws {
        let needles = ["textSelection(", "ShareLink", "UIActivityViewController", "UIPasteboard",
                       "copyable(", "UITextView", "UITextField", "TextEditor(", "TextField("]
        var scanned = 0
        for file in try ClientSource.files() {
            scanned += 1
            for needle in needles {
                #expect(!file.code.contains(needle),
                        "\(file.path) reaches for \(needle) — no share, export, copy or selection affordance exists anywhere")
            }
        }
        #expect(scanned > 0, "the scan found no files and would pass on nothing")
    }

    /// No member-facing string is written in a view.
    ///
    /// `Text(verbatim:)` reading a content row is the only way text reaches this screen.
    /// A literal in a view is copy that has escaped the store, which means it carries no
    /// version and no DRAFT state and cannot be changed without an app release.
    @Test("no member-facing string literal exists anywhere in the client")
    func noStringLiterals() throws {
        let constructors = ["Text(\"", "Label(\"", "Button(\"", "Toggle(\"",
                            ".navigationTitle(\"", ".accessibilityLabel(\"",
                            ".accessibilityHint(\"", ".accessibilityValue(\""]
        for file in try ClientSource.files() {
            for needle in constructors {
                let offends = file.code.contains(needle)
                #expect(!offends,
                        "\(file.path) writes a member-facing literal with \(needle)…\" — every string is a content key read through the content store (UX-DR34, NFR-18)")
            }
        }
    }

    // MARK: - Banned elements (UX-DR4)

    /// EXPERIENCE.md's banned list, as a rule that fires on the first line of code that
    /// would build one. Comments are stripped first, so the client can go on naming these
    /// things in order to say it does not have them.
    @Test("no banned element exists in the client")
    func noBannedElement() throws {
        let banned: [(String, String)] = [
            ("waveform", "waveforms and VU meters are banned outright (UX-DR4)"),
            ("Waveform", "waveforms and VU meters are banned outright (UX-DR4)"),
            ("VUMeter", "waveforms and VU meters are banned outright (UX-DR4)"),
            ("audioLevel", "a level meter is a VU meter (UX-DR4); no acoustic value reaches the UI"),
            (".spring(", "springs and bounces are banned; fades and soft slides only (UX-DR4)"),
            ("interpolatingSpring", "springs and bounces are banned (UX-DR4)"),
            (".bouncy", "springs and bounces are banned (UX-DR4)"),
            (".snappy", "the motion system has one curve, cubic-bezier(0.2,0,0.2,1) (UX-DR4)"),
            (".badge(", "badges and counts are banned (UX-DR4)"),
            ("ProgressView", "progress affordances are banned (UX-DR4)"),
            ("Gauge(", "progress affordances are banned (UX-DR4)"),
            ("streak", "streaks are banned (UX-DR4)"),
            ("ShareLink", "share and export controls are banned"),
            ("UIActivityViewController", "share and export controls are banned"),
            ("TabView", "no carousel and no horizontal paging (UX-DR4; EXPERIENCE.md interaction rules)"),
            (".refreshable", "no pull-to-refresh anywhere (EXPERIENCE.md interaction rules)"),
            ("parallax", "parallax is banned (UX-DR4)"),
            (".buy(", "no purchase surface on any member surface (UX-DR33)"),
            ("purchase", "no price, upgrade control, or purchase surface on any member surface (UX-DR33)"),
            ("upgradeTo", "no upgrade control on any member surface (UX-DR33)"),
            // Purchase, health-platform and analytics **SDKs** are deliberately not
            // named here. `ci/forbidden-dependencies.tsv` and `denyscan` own them, over
            // the transitive build graph rather than one tree of source files, and they
            // do it better. Naming one here also puts the forbidden token into a file
            // denyscan scans — which happened twice, and denyscan caught it both times.
            // What is left above is the shape of a purchase *surface*, which is a UI
            // rule and belongs to this list.
        ]
        for file in try ClientSource.files() {
            for (needle, why) in banned {
                let offends = file.code.contains(needle)
                #expect(!offends, "\(file.path): \(needle) — \(why)")
            }
        }
    }

    /// Carried from the archived contract: the template's placeholder and module name stay
    /// out of member-surface source; the display name lives only in Info.plist and
    /// strings.xml. One needle serves both, because the display name and the module name
    /// are both `Mentor`.
    @Test("no product name reaches a member surface")
    func noProductName() throws {
        for area in ["Session", "DesignSystem", "Content"] {
            for file in try ClientSource.files(under: area) {
                for needle in ["\"Mentor\"", "wordmark"] {
                    let offends = file.code.contains(needle)
                #expect(!offends,
                            "\(area)/\(file.path) carries \(needle) — carried from the archived contract: the template's placeholder and module name stay out of member-surface source; the display name lives only in Info.plist and strings.xml")
                }
            }
        }
    }
}

// MARK: - The greeting must finish speaking before the microphone reopens (story 1.7)

/// The greeting's audio is awaited, never dispatched.
///
/// `SessionView.startGreetingTimer` closes capture with `engine.coachSpeaking()` and
/// reopens it in a `defer`. That is only correct if playback has actually FINISHED by the
/// time the defer runs — and an earlier version handed each segment to a detached
/// `Task { await player.play(...) }`, so it had not. Since the review of 8 September 2026
/// the loop itself lives in `speakGreeting(from:)`, the reply loop's own shape, and the
/// timer awaits THAT; both halves are read here, so the ordering cannot be lost in either.
///
/// On the owner's iPhone, 3 September 2026, the recogniser caught the tail: a 0.4-second
/// burst at -36 dBFS, 0.1 seconds after the microphone reopened, three seconds before he
/// actually spoke. The first version of this bug put the coach's whole greeting into the
/// member's turn; this was its residue.
///
/// Source-scanned rather than behavioural because the failure is an ORDERING one that a
/// fake player cannot observe: both versions call `play` for every segment, and only the
/// awaiting one has finished when capture reopens.
@Suite("the greeting finishes before the microphone reopens")
struct GreetingPlaybackOrderingTests {

    @Test("the greeting awaits playback rather than dispatching it")
    func awaitsPlayback() throws {
        let view = try ClientSource.files(under: "Session")
            .first { $0.path.hasSuffix("SessionView.swift") }
        let code = try #require(view?.code)

        // The body of startGreetingTimer, up to the catch: it AWAITS the greeting loop.
        guard let start = code.range(of: "private func startGreetingTimer()"),
              let end = code.range(of: "} catch {", range: start.upperBound..<code.endIndex) else {
            Issue.record("startGreetingTimer not found — has the greeting moved?")
            return
        }
        let timer = String(code[start.lowerBound..<end.lowerBound])
        #expect(timer.contains("try await self.speakGreeting(from: transport)"),
                "the greeting timer does not await the greeting loop — capture would reopen before the coach has finished")
        #expect(!timer.contains("Task { try? await self.speakGreeting") && !timer.contains("Task { try await self.speakGreeting"),
                "the greeting loop is dispatched rather than awaited")

        // The loop itself, in speakGreeting: segments awaited, playback awaited.
        guard let loopStart = code.range(of: "private func speakGreeting(from transport: TurnTransport) async throws"),
              let loopEnd = code.range(of: "func dismissPointer()", range: loopStart.upperBound..<code.endIndex) else {
            Issue.record("speakGreeting not found — has the greeting loop moved?")
            return
        }
        let body = String(code[loopStart.lowerBound..<loopEnd.lowerBound])

        #expect(body.contains("for try await segment in transport.greet"),
                "the greeting does not consume its segments as an awaited stream")
        #expect(body.contains("await player.play(segment.audio)"),
                "the greeting does not await playback")
        // If this fails: the greeting dispatches playback instead of awaiting it, so
        // capture reopens while the coach is still speaking and the recogniser hears the
        // tail of its own voice.
        #expect(!body.contains("Task { await player.play") && !body.contains("Task { await self.player.play"))
        // And it mirrors the reply loop (the review of 8 September 2026): cancellation
        // checked before a frame is heard, and the line closed synchronously on exit.
        #expect(body.contains("try Task.checkCancellation()"),
                "the greeting loop no longer checks cancellation before hearing a frame — a session ended mid-greeting would add its line to the next")
        #expect(body.contains("defer { transcriptLineEnded() }"),
                "the greeting's line is no longer closed synchronously on exit — a deferred task could land in the next session's reply and split its line")
    }
}
