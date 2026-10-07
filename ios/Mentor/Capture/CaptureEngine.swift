import Foundation

/// Capture: one isolated module, so that the mode never becomes an architecture.
/// Story 1.3 asserts this shape per platform.
///
/// This file imports Foundation and nothing else. No AVFoundation, no Speech, no SwiftUI.
/// The audio and the recogniser sit behind `SpeechSource`; the two timers sit behind
/// `CaptureScheduler`. That is what lets the timer semantics be tested
/// exactly rather than approximately, and it is why the engine can be reasoned about
/// without a microphone in the room.
///
/// # What this builds, and what it is shaped for
///
/// **Open-mic only** (task C1). Two later attachments must arrive without restructuring,
/// and the seams for both are here now:
///
///   - **push-to-talk**, a later account setting (Epic 4). `CaptureMode` is the value it
///     arrives as. Neither its UI nor its behaviour is built.
///   - **close-and-hold** — story 1.4's dial positions 2 and 3 close capture, and nothing
///     listens until the member taps. That is
///     `hold()`, and it is on the surface now because C1 asks for it. The dial that will
///     call it is not built.
@MainActor
final class CaptureEngine {

    /// Where capture is. The names are the member's reality, not implementation states.
    enum State: Equatable {
        /// No session. Nothing is listening.
        case idle

        /// Capture is open and the member may speak.
        case listening

        /// Capture has closed — by silence — and the grace window is running. **The
        /// microphone is still live during grace**, because the design requires that
        /// speaking again cancels the send and resumes the turn, and a source that had
        /// been torn down could not hear them do it. What closed is the turn's capture,
        /// not the audio path.
        case grace

        /// The turn has gone and the coach is answering. Capture is closed and the source
        /// is stopped.
        ///
        /// Capture reopens for the next turn after playback, so it is
        /// closed during it. Nothing the member says over the coach is captured, which is
        /// the behaviour that follows from barge-in having been deliberately given up with
        /// the orchestration framework. Task F1 watches whether real
        /// sessions demand it; nothing here anticipates it.
        ///
        /// The source is stopped rather than merely ignored, so the recogniser is never
        /// fed the coach's own voice. Ignoring events would mean transcribing speech and
        /// then discarding it, and a discard is one bug away from a coach turn appearing
        /// in the log as something the member said.
        case replying

        /// Capture is closed and **nothing is listening until the member taps**. This is
        /// the close-and-hold state: the source is stopped, both timers are cancelled,
        /// and no timer will reopen it. Story 1.4's dial positions 2 and 3 land here.
        case held

        /// Capture is closed and the source is stopped for a SCRIPTED silence, and ONE
        /// timer reopens it (story 1.10: "the coach speaks the line,
        /// capture closes for the scripted duration, then reopens with a soft tone"). The
        /// tone left at Story 1.4: capture now reopens without one.
        ///
        /// The only state in this engine a timer reopens, and deliberately its own state:
        /// not `.held` — the held state is defined by NO timer ever reopening it,
        /// and the two must never share reopen logic — and not `.replying`, which the turn
        /// loop reopens the moment the last frame has played. The duration is the script's
        /// own, from the wire, per script; `CaptureTiming` carries no value for it.
        ///
        /// Entered from `.replying` only, once the practice line has finished playing. Left
        /// by the timer (`onPracticeHoldEnded`, then the host's `start()`), by
        /// `cancelPractice()` on the member's tap, by `hold()` if a close-and-hold ever
        /// arrives mid-practice (it wins), or by `stop()`.
        case practising
    }

    /// The capture mode of a turn. Open-mic is the only one that exists (task C1); the
    /// value travels with the turn to the server, which records it on the turn log.
    enum Mode: String, Equatable, Sendable {
        case openMic = "open-mic"
        // Push-to-talk attaches here as a second case when Epic 4 builds the setting.
        // It is not declared now: a case nothing can produce is a capability that
        // exists, and the principle is that a disabled capability is a capability.
    }

    private(set) var state: State = .idle

    /// Called with a completed turn, once the grace window has run out without the member
    /// speaking again. The send itself is not this module's business — the client
    /// transport is task E4 — so the engine hands the turn over and forgets it.
    var onTurn: ((CapturedTurn) -> Void)?

    /// Called whenever `state` changes, for the surface that draws it.
    var onStateChange: ((State) -> Void)?

    /// Called when the practice hold's timer runs out (story 1.10). The engine stays in
    /// `.practising` — the source is still stopped — and the host then calls `start()`.
    var onPracticeHoldEnded: (() -> Void)?

    /// Whether the member has said anything at all since capture opened.
    ///
    /// FR-9's greeting is the OPENING posture: "the member speaks first… if the member
    /// remains silent for a short interval after tapping". Once they have spoken there is
    /// no opening left to fill, whatever a timer elsewhere believes.
    private var heardMemberSpeech = false

    private let source: SpeechSource
    private let scheduler: CaptureScheduler
    private let clock: CaptureClock
    private let timing: CaptureTiming
    private let mode: Mode

    private var silenceTimer: CaptureTimerToken?
    private var graceTimer: CaptureTimerToken?

    /// The practice hold (story 1.10). The third timer this engine owns, and the only one
    /// that reopens capture.
    private var practiceTimer: CaptureTimerToken?

    /// The turn being built. Runs accumulate across a grace window that the member
    /// interrupted, which is what "resumes the turn" means here: one turn,
    /// continued, not two turns stitched together afterwards.
    private var runs: [TranscriptRun] = []
    private var captureBegan: Date?

    /// How long capture had been open when it last closed.
    ///
    /// Measured at capture close, not at send, and the difference is the whole point. The
    /// turn is sent a grace window later, so computing it there charged the turn for both
    /// timers: a two-second utterance was reaching the turn log as ~12,000ms, of which ten
    /// seconds was the system waiting. It is an acceptance-criterion field (AC #3) and
    /// AR-2's per-session talk-time ratio is built on it later, so a number that is mostly
    /// timers would poison that quietly and long after anyone remembered why.
    ///
    /// If the member speaks again during grace the turn resumes, capture closes again, and
    /// this is overwritten — so it spans the member's first word to the last time they
    /// stopped, including any pause they took in between. That is the honest reading of
    /// "capture duration": how long capture was open for this turn.
    private var capturedFor: TimeInterval?

    /// How many times capture has been closed **for good** — `stop()` and `hold()`, and
    /// nothing else.
    ///
    /// "Capture closes at positions 2 and 3 and reopens only on a tap…
    /// Nothing is listening." The rule: "nothing is left listening". Opening the
    /// source is the one thing this engine does that SUSPENDS — `source.start()` is the
    /// on-device recogniser coming up — so a session can end, or be held, in the middle of
    /// it. When the continuation resumes, the engine has to ask "did anyone close capture
    /// while I was away?", and it cannot ask that of `state` alone:
    ///
    ///   - `resumeAfterHold()` opens from `.held`, and `stop()` leaves `.idle`. A state
    ///     re-check sees that.
    ///   - `beginSession()` opens from `.idle`, and `stop()` ALSO leaves `.idle`. The state
    ///     before and after are the same value, so a state re-check sees nothing — while
    ///     the recogniser that just came up is a live microphone on a session the member
    ///     has left, with nothing drawn and no timer running.
    ///
    /// A close is an event, not a state, so the closing paths count themselves. It only
    /// ever increases: a boolean that `start()` reset would be cleared by a SECOND start
    /// arriving after the close — a member double-tapping to reopen — and the first would
    /// then resume believing nothing had happened.
    ///
    /// Plain `Int`, deliberately. It has exactly the confinement `state` has (this type is
    /// `@MainActor`); an atomic would advertise a thread-safety the rest of the engine does
    /// not have and would not make the check and the transition one operation anyway.
    private var captureEpoch = 0

    init(
        source: SpeechSource,
        scheduler: CaptureScheduler = TaskCaptureScheduler(),
        clock: CaptureClock = SystemCaptureClock(),
        timing: CaptureTiming = .standard,
        mode: Mode = .openMic
    ) {
        self.source = source
        self.scheduler = scheduler
        self.clock = clock
        self.timing = timing
        self.mode = mode
        self.source.onEvent = { [weak self] event in
            self?.handle(event)
        }
    }

    // MARK: - The member's actions

    /// The member tapped to begin. Capture opens.
    ///
    /// Microphone permission is requested by the caller at this moment — the moment of
    /// first need (task C5) — because the engine deals in speech, not in system dialogs.
    func start() async throws {
        // Only a NEW session restores FR-9's opening. Reopening capture mid-session —
        // after a hold, say — is the same conversation, and a member who has already
        // spoken must not be greeted as though they had not.
        if state == .idle { heardMemberSpeech = false }
        guard state != .listening else { return }
        runs = []
        captureBegan = nil
        capturedFor = nil
        guard try await openSource() else { return }
        transition(to: .listening)
    }

    /// The member tapped to end, or navigated away. Everything stops.
    ///
    /// **The in-flight turn is discarded rather than sent.** A member who ends a session
    /// has left the room, and delivering their half-finished sentence to the coach would
    /// produce a reply nobody is there to hear — work continuing on the member's behalf
    /// after they have gone, which is the shape the hold exists to forbid. Recorded
    /// as a deliberate decision because the alternative (flush on end) is the obvious one
    /// and is wrong here.
    func stop() async {
        // Bumped FIRST, before the await below. A `start()` suspended inside
        // `source.start()` must see this the instant the decision is made: bumped after
        // `await source.stop()`, there is a gap in which that start resumes, finds the
        // epoch unchanged and transitions to `.listening` holding a source this call has
        // already torn down — the same microphone nobody owns, arriving from the other
        // side.
        captureEpoch += 1
        cancelTimers()
        runs = []
        captureBegan = nil
        capturedFor = nil
        await source.stop()
        transition(to: .idle)
    }

    /// Close capture and **hold**: nothing listens again until the member taps.
    ///
    /// This is the state story 1.4's dial positions 2 and 3 put capture
    /// into. The pending turn is not sent — the reason capture was held is that the
    /// system decided this conversation should stop, and delivering the last sentence
    /// anyway would defeat it.
    func hold() async {
        // Bumped FIRST, for the reason given in `stop()`. This one is the rule's own case:
        // a `start()` in flight when the dial reaches position 2 or 3 must not resume into
        // `.listening` after the safety statement has played.
        captureEpoch += 1
        cancelTimers()
        runs = []
        captureBegan = nil
        capturedFor = nil
        await source.stop()
        transition(to: .held)
    }

    // MARK: - Practice (story 1.10)

    /// The practice line has finished playing: hold the microphone for the script's own
    /// silence, then say so.
    ///
    /// Legal only from `.replying` — the line played inside a reply, and the source is
    /// already stopped — so a hold asked for at any other moment is refused rather than
    /// obeyed: a timer that closed an open microphone would be a client-side rule about
    /// capture, which UX-DR29 forbids. Nothing is cancelled here that is not already
    /// cancelled, and no turn is in flight to discard.
    ///
    /// `hold` is the script's duration from the wire (`X-Coach-Practice-Hold`), never a
    /// value of this engine's. When it runs out the engine stays `.practising` and calls
    /// `onPracticeHoldEnded`; the host then `start()`s capture.
    func holdForPractice(_ hold: Duration) async {
        guard state == .replying, hold > .zero else { return }
        practiceTimer?.cancel()
        CaptureLog.event("practice: holding capture for \(hold)")
        transition(to: .practising)
        practiceTimer = scheduler.schedule(after: hold) { [weak self] in
            self?.practiceHoldEnded()
        }
    }

    /// The member tapped during the hold (owner ruling 2, 8 September 2026): the hold is
    /// cancelled and the engine returns to `.replying`, from which the host's ordinary
    /// `replyFinished()` reopens capture, because the tap is the member's own act. Legal
    /// only from `.practising`.
    func cancelPractice() async {
        guard state == .practising else { return }
        practiceTimer?.cancel()
        practiceTimer = nil
        CaptureLog.event("practice: hold interrupted by the member")
        transition(to: .replying)
    }

    private func practiceHoldEnded() {
        practiceTimer = nil
        guard state == .practising else { return }
        CaptureLog.event("practice: hold ended")
        onPracticeHoldEnded?()
    }

    // MARK: - Events from the source

    private func handle(_ event: SpeechSourceEvent) {
        switch event {
        case .speechStarted:
            speechStarted()
        case .speechEnded:
            speechEnded()
        case .transcribed(let newRuns):
            // Counts, never words.
            CaptureLog.event("transcribed: +\(newRuns.count) run(s), \(runs.count + newRuns.count) total")
            runs.append(contentsOf: newRuns)
        }
    }

    private func speechStarted() {
        CaptureLog.event("vad: speech started")
        // FR-9's greeting is for a member who has said NOTHING. Once they have spoken,
        // even briefly, the opening is over — see `coachSpeaking()`.
        heardMemberSpeech = true
        // Whatever else is true, the member is talking, so nothing should be counting
        // down their silence.
        silenceTimer?.cancel()
        silenceTimer = nil

        if captureBegan == nil { captureBegan = clock.now() }

        // Speaking during the grace window cancels the send and resumes the turn.
        // The accumulated runs are deliberately kept: this is the same
        // turn continuing.
        if state == .grace {
            graceTimer?.cancel()
            graceTimer = nil
            transition(to: .listening)
        }
    }

    private func speechEnded() {
        CaptureLog.event("vad: speech ended (state \(state))")
        guard state == .listening else { return }
        silenceTimer?.cancel()
        silenceTimer = scheduler.schedule(after: timing.silenceClosesCapture) { [weak self] in
            self?.closeCapture()
        }
    }

    // MARK: - The two timers

    /// Timer 1 has run out. Capture closes; grace begins.
    ///
    /// Silence is the only way capture closes for a turn. Story 1.2's "done" control,
    /// which called this directly, was removed on the owner's ruling of 8 September 2026.
    private func closeCapture() {
        silenceTimer?.cancel()
        silenceTimer = nil
        // Stamped here, before the grace window runs. See `capturedFor`.
        if let began = captureBegan {
            capturedFor = clock.now().timeIntervalSince(began)
        }
        transition(to: .grace)
        // Ask the recogniser to commit what it has heard. The grace window is long
        // enough for those words to arrive before the turn is sent.
        Task { await source.finishTurn() }
        graceTimer = scheduler.schedule(after: timing.graceBeforeSend) { [weak self] in
            self?.sendTurn()
        }
    }

    /// Timer 2 has run out without the member speaking again. The turn is complete.
    private func sendTurn() {
        graceTimer?.cancel()
        graceTimer = nil

        let captured = runs
        let duration = capturedFor ?? 0
        runs = []
        captureBegan = nil
        capturedFor = nil

        // An empty turn is not sent. Silence is not a thing to answer, and a turn with no
        // words would reach the turn log as a row that says nothing happened. Capture
        // simply reopens — the source was never stopped, so this is a state change.
        guard !captured.isEmpty else {
            CaptureLog.event("grace ended with an EMPTY turn — nothing to send")
            transition(to: .listening)
            return
        }
        CaptureLog.event("sending turn: \(captured.count) run(s)")

        // The coach is about to answer, so capture closes until it has finished.
        // Whoever takes the turn is responsible for calling
        // `replyFinished()`, on success or failure — otherwise capture never reopens and
        // the member is left talking to a room that stopped listening.
        transition(to: .replying)
        Task { await source.stop() }

        onTurn?(
            CapturedTurn(
                runs: captured,
                mode: mode,
                captureDuration: duration
            )
        )
    }

    /// The coach is about to speak WITHOUT a member turn having produced it.
    ///
    /// Capture closes for exactly the reason it closes on an ordinary turn: **the
    /// microphone must not hear the coach.** The only caller today is FR-9's opening
    /// greeting, which is fired by a timer rather than by anything the member said, so it
    /// never passes through `finishTurn` and never reaches `.replying` on its own.
    ///
    /// # This is not a nicety, and the device pass proved it
    ///
    /// On the owner's iPhone, 3 September 2026, the greeting played with the microphone
    /// still open. The recogniser transcribed the coach's own voice through the speaker and
    /// prepended it to what the member said next, so the member's turn read:
    ///
    ///     "Hi there. What's going on for you right now? I've been putting something off
    ///      all week."
    ///
    /// The first sentence is the coach's. This is the exact failure named elsewhere —
    /// **"the coach's own language becoming the member's evidence"** — as the one that
    /// "would produce a flattering result rather than a real one". At Epic 2 the judge
    /// requires a marker to appear *in the member's own words*, and this would have handed
    /// it the coach's.
    ///
    /// The caller is responsible for `replyFinished()` afterwards, on success or failure,
    /// exactly as for a member turn — otherwise capture never reopens.
    /// Returns `false` when the coach must NOT speak, and the caller must then not ask
    /// the server for anything.
    ///
    /// # The race this closes
    ///
    /// The greeting fires on a timer measured from the tap. A member's TURN is not sent
    /// until 3 seconds of silence plus a 2-second grace window have passed after they stop
    /// talking — so a member who taps, pauses a moment and says one short sentence has
    /// their turn sent around 8 seconds in, while a 6-second greeting timer has already
    /// fired. Cancelling the greeting when the turn is SENT is five seconds too late.
    ///
    /// On the owner's iPhone, 3 September 2026, he said *"I had a difficult week"* and the
    /// coach answered *"Hey. What's going on for you right now?"* — greeting him after he
    /// had spoken, and answering nothing he said. He called it "a bit weird". It is worse
    /// than weird: it is the coach talking over a member.
    ///
    /// The guard lives here rather than in the caller because THIS is where the knowledge
    /// is. The engine hears the speech; a view holding a timer does not.
    func coachSpeaking() async -> Bool {
        guard state == .listening, !heardMemberSpeech else { return false }
        transition(to: .replying)
        await source.stop()
        return true
    }

    /// The coach has finished speaking — or failed to. **The open-mic loop reopens
    /// capture for the next turn**.
    ///
    /// Called on failure as well as success, deliberately: a member whose turn did not
    /// reach the server must still be able to speak. A dropped connection is not a reason
    /// to stop listening to someone sitting in front of the phone.
    func replyFinished() async throws {
        guard state == .replying else { return }
        guard try await openSource() else { return }
        transition(to: .listening)
    }

    /// Opens the source, and says whether capture may now be declared open.
    ///
    /// Both openers come through here — `start()`, which the member's tap reaches, and
    /// `replyFinished()`, which the coach's turn ending reaches. One rule, written once:
    /// the two are the same rule and not two accidents, and this file has drifted before
    /// by answering the same question twice in two shapes six lines apart.
    ///
    /// `false` means the world moved while `source.start()` was suspended — the session
    /// ended, or capture was held — and the source has been closed again. `stop()` can run
    /// while `start()` is suspended: the member ends the session as the coach finishes
    /// speaking, or closes the app on the tap that was meant to reopen capture. The engine
    /// is then idle or held, and the source we just started would be a live microphone with
    /// nothing owning it — the exact thing the hold forbids, arriving through a
    /// resumed continuation rather than through a decision. Re-check, and close it again if
    /// the world moved.
    ///
    /// Both the epoch and the state are checked. The epoch alone catches every case
    /// reachable today, including the one the state cannot see (`start()` from `.idle`,
    /// where `stop()` leaves the state exactly as it found it — see `captureEpoch`). The
    /// state clause is the guarantee this function inherited from `replyFinished()`, kept so
    /// that a closing path added later by someone who forgets to bump the epoch is still
    /// caught wherever it moves the state.
    ///
    /// A caller that gets `false` must transition NOWHERE. `stop()` and `hold()` own the
    /// state they moved to — they may still be suspended inside their own `source.stop()`
    /// when this returns — and a caller that tidied up by transitioning to `.idle` would
    /// either duplicate their state change or, from `.held`, undo the hold: a breach of the hold
    /// committed by the guard that exists to prevent one.
    ///
    /// UX-DR29: this is the engine refusing to open a microphone nobody owns. No client
    /// decides anything about capture here; there is no client change in this fix at all.
    private func openSource() async throws -> Bool {
        let epoch = captureEpoch
        let opening = state
        try await source.start()
        guard captureEpoch == epoch, state == opening else {
            CaptureLog.event("capture: opened into a closed session — stopping the source")
            await source.stop()
            return false
        }
        return true
    }

    private func cancelTimers() {
        silenceTimer?.cancel()
        silenceTimer = nil
        graceTimer?.cancel()
        graceTimer = nil
        practiceTimer?.cancel()
        practiceTimer = nil
    }

    private func transition(to next: State) {
        guard state != next else { return }
        CaptureLog.event("state \(state) -> \(next)")
        state = next
        onStateChange?(next)
    }
}

/// A finished turn, ready for the transport that task E4 builds.
struct CapturedTurn: Equatable, Sendable {
    let runs: [TranscriptRun]
    let mode: CaptureEngine.Mode

    /// How long the member was speaking, in seconds — the turn log's capture-duration
    /// field.
    let captureDuration: TimeInterval

    var text: String {
        runs.map(\.text).joined()
    }
}
