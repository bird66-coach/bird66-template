import Foundation

/// The three timers, and the only place any of these values exists.
///
/// The architecture and EXPERIENCE.md's Interaction Primitives: **both values are
/// single-point configuration, engine-owned, not UI constants.** They are here, in the
/// capture module, and no view knows either number. Task F2 asserts that each changes in
/// exactly one place, which is only true because this type is that place.
///
/// They are values on an instance rather than global constants so that a test can run the
/// same engine on a different clock without touching the shipped defaults, and so that
/// tuning them against a real voice (task F1) is a change to one
/// initialiser rather than a hunt.
struct CaptureTiming: Equatable, Sendable {

    /// Timer 1 — how long silence must last before capture closes.
    ///
    /// Nothing cancels this but the member speaking again. Story 1.2's "done" control,
    /// which once cancelled it and closed capture at once, was removed on the owner's
    /// ruling of 8 September 2026.
    var silenceClosesCapture: Duration

    /// Timer 2 — the grace window after capture closes, before the turn is sent.
    ///
    /// The member speaking again during this window cancels the send and resumes the
    /// turn. That is the whole purpose of the window: a member who paused to think has
    /// not finished their sentence, and a product that answered them mid-thought would be
    /// a worse listener than a person.
    var graceBeforeSend: Duration

    /// **Owner decision, 25 August 2026: the grace window is 2 seconds.**
    ///
    /// The architecture says "~6 to 8s" and this is deliberately outside that band. The
    /// architecture also says of both numbers: *"Both numbers are guesses, both are
    /// one-line changes, and their ratio is the whole feel of the product. Only talking to
    /// it settles them."* The owner talked to it, and settled them.
    ///
    /// **The stated band and this value now disagree, and only the owner can close that
    /// by their own hand**. Until they do, this file is the build and the band
    /// is the older guess.
    ///
    /// What settled it: at 7 seconds the owner's own reading of a live session was not
    /// "it answered too quickly" but *"it sounds like nothing's happening, like there's a
    /// real problem"* — and they left the microphone open and began talking to the room,
    /// believing the app had failed. A window long enough to be read as a fault is not
    /// buying patience, it is spending trust.
    ///
    /// For scale, from voice-agent practice: endpointing thresholds sit at **300–800ms**,
    /// and the mean gap between speakers in ordinary human conversation is **~200ms**
    /// across languages. The pre-existing 3s + 7s put this product between twelve and
    /// thirty times outside that. Two seconds is still generous by that measure; it was
    /// chosen as a first step because it can be raised again cheaply, and because the
    /// evidence for lowering it was one member's clear reaction rather than a study.
    ///
    /// `silenceClosesCapture` is untouched at 3s and is now the larger of the two. It is
    /// the next thing to question, and the same practice suggests it is also long — but it
    /// carries the real risk of cutting a member off mid-sentence, so it is left for its
    /// own decision rather than moved in the same breath.
    ///
    /// The durable answer is neither number. Deciding a member has finished by measuring
    /// silence is the crude form; semantic endpointing predicts turn completion from what
    /// was actually said, which is how a listener knows. Recorded as the direction, not
    /// built here.

    /// Timer 3 — how long a LIVE SESSION may sit with nobody speaking before it ends.
    ///
    /// **Owner's ruling, 30 August 2026**, taken against the dev agent's recommendation of
    /// building nothing. Nothing did this before: the two timers above are turn-level, and a
    /// live session with nobody speaking stayed live indefinitely — which after a 5a/5b
    /// firing means an open microphone with nobody there.
    ///
    /// **This is a new decision, not a recovered one.** No governing document specifies it.
    /// The open question states it exactly: *"Whether an abandoned session (member
    /// walks away, mic open, no turns) should time out — no such rule exists in the
    /// architecture; a new decision, not a recovered one. If added, it must respect the dial
    /// 2–3 suspension."* That last sentence is binding and is why this timer does not run
    /// while capture is held or while caps are suspended.
    ///
    /// The architecture's only inactivity rule is about push notifications, which is a
    /// different thing and is untouched.
    ///
    /// **Three minutes, and the reasoning is the owner's rather than a compromise.**
    ///
    /// Ten was proposed on the grounds that an idle session costs nothing — no turns means
    /// no vendor calls and no synthesis — so generosity was cheap and the risk was cutting
    /// off a member sitting deliberately in silence, which this method treats as work.
    ///
    /// **That reasoning missed the larger cost, which is not compute.** An abandoned session
    /// does not merely idle: the recogniser keeps transcribing, and whatever it hears becomes
    /// a member turn that leaves the phone. A member who walks away mid-session, or pockets
    /// the phone and starts a conversation with somebody else, has that conversation
    /// transcribed and sent — as special-category data, under a consent
    /// they gave for coaching. The audio never leaves the device, and the
    /// text does. Battery is the smaller half of the same argument.
    ///
    /// Against that, a member who is genuinely sitting in silence and finds the session ended
    /// taps once to resume. **Owner's ruling, 31 August 2026: three minutes.**
    ///
    /// It ends the session SILENTLY — no warning, no countdown, no "are you
    /// still there". A session that asks whether the member is present in order to decide
    /// whether to close is doing the exact thing the hold forbids.
    var sessionIdleEndsSession: Duration

    /// Timer 4 — how long the member may sit silent AFTER TAPPING before the coach offers
    /// its opening greeting.
    ///
    /// FR-9: "The member speaks first. If the member remains silent for a short interval
    /// after tapping, the coach offers a warm, time-of-day-aware greeting and an open
    /// invitation." The greeting is nameless — the member's name never enters the
    /// assembled prompt.
    ///
    /// **The value is a PLACEHOLDER and is not decided.** FR-9 says "a short interval
    /// (value open — owner decision)", the readiness check carries it as finding [M7], and
    /// the owner has not ruled it. Six seconds is a trial value with a stated shape, not
    /// an answer. Eight was the first guess; on the 3 September 2026 device pass the owner
    /// found the coach slow to arrive at eight and read six as about right:
    ///
    ///   - It must clear timer 1 plus timer 2 — 3s + 2s — or the greeting fires while
    ///     somebody is still mid-first-sentence, which is worse than no greeting at all.
    ///   - It must sit far below `sessionIdleEndsSession` at 180s, or a member who taps
    ///     and freezes gets three minutes of nothing and concludes the app is broken. The
    ///     owner's own reading of a 7-second grace window on 25 August was *"it sounds
    ///     like nothing's happening, like there's a real problem"*, and that reaction is
    ///     the evidence this number should be settled against.
    ///
    ///
    /// **Trialled at 6 seconds from 3 September 2026, on the owner's instruction.** He sat
    /// through 8 seconds on his own iPhone and called it "a bit slow after I tapped" while
    /// judging 8 itself "about right" — so 6 is the shorter end being tested before the
    /// number is fixed. **[M7] stays OPEN.**
    ///
    /// **The margin is now one second.** Timer 1 plus timer 2 is 5 seconds, and a member
    /// who draws breath before their first sentence has that long before the coach steps
    /// in. If greetings start landing on top of people, this is why, and 8 is the value to
    /// go back to.
    ///
    /// **Do not read this as decided.** It moves when the owner moves it.
    var openingSilenceGreets: Duration

    static let standard = CaptureTiming(
        silenceClosesCapture: .seconds(3),
        graceBeforeSend: .seconds(2),
        sessionIdleEndsSession: .seconds(180),
        openingSilenceGreets: .seconds(6)
    )
}
