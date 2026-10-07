import Foundation
@testable import Mentor

/// A scheduler that never sleeps.
///
/// Timers are recorded rather than run, and the test fires them by hand. This is the
/// whole reason `CaptureScheduler` exists: a test that slept for three real seconds to
/// prove a three-second timer would prove the sleep instead, take three seconds, and go
/// flaky the moment the machine was busy.
@MainActor
final class ManualScheduler: CaptureScheduler {
    struct Scheduled {
        let delay: Duration
        let body: () -> Void
        let token: Token
    }

    private(set) var scheduled: [Scheduled] = []

    /// Every delay ever asked for, including cancelled ones — the evidence for which
    /// value the engine used.
    private(set) var requestedDelays: [Duration] = []

    var pending: [Scheduled] { scheduled.filter { !$0.token.cancelled } }

    func schedule(after delay: Duration, _ body: @escaping () -> Void) -> CaptureTimerToken {
        let token = Token()
        requestedDelays.append(delay)
        scheduled.append(Scheduled(delay: delay, body: body, token: token))
        return token
    }

    enum SchedulerFailure: Error, CustomStringConvertible {
        case notExactlyOneTimer(expected: Duration, found: Int, live: [Duration])

        var description: String {
            switch self {
            case let .notExactlyOneTimer(expected, found, live):
                "expected exactly one live timer at \(expected), found \(found): \(live)"
            }
        }
    }

    /// Fires the one live timer scheduled for `delay`.
    ///
    /// It **throws** rather than trapping when there is not exactly one. A trap here
    /// takes the whole process down, which means the remaining tests never run and the
    /// summary reports what did run as passing — and the case where it fires is precisely
    /// a regression in the engine, so the harness would be least reliable exactly when it
    /// mattered most. Found by mutating the engine and noticing 8 of 14 tests had
    /// silently not run.
    ///
    /// Insisting on exactly one also catches the opposite bug: both timers armed at once,
    /// which "fire whichever matches" would hide.
    func fire(after delay: Duration) throws {
        let live = pending.filter { $0.delay == delay }
        guard live.count == 1 else {
            throw SchedulerFailure.notExactlyOneTimer(
                expected: delay,
                found: live.count,
                live: pending.map(\.delay)
            )
        }
        live[0].token.cancelled = true
        live[0].body()
    }

    final class Token: CaptureTimerToken {
        var cancelled = false
        func cancel() { cancelled = true }
    }
}

/// A clock the test moves by hand.
@MainActor
final class ManualClock: CaptureClock {
    var instant = Date(timeIntervalSince1970: 0)
    func now() -> Date { instant }
    func advance(_ seconds: TimeInterval) { instant += seconds }
}

/// A speech source with no microphone in it. The test plays the member.
@MainActor
final class FakeSpeechSource: SpeechSource {
    var onEvent: ((SpeechSourceEvent) -> Void)?
    private(set) var started = 0
    private(set) var stopped = 0
    var isRunning: Bool { started > stopped }

    /// Whether the source is OPEN, in call order.
    ///
    /// NOT `isRunning`, which is `started > stopped` — a count, and a count cannot see
    /// order. In the defect this guards, `engine.stop()` closes the source and then the
    /// suspended `start()` reopens it: one start, one stop, so the count says "not
    /// running" about a live microphone. Order is the whole property the hold is
    /// about, so the reopen tests assert on this.
    private(set) var isOpen = false

    /// When true, `start()` parks until `releaseStart()` — so a test can run the member's
    /// next action WHILE the recogniser is still coming up. Without it that window cannot
    /// exist in a test at all: this `start()` is `async` with no suspension point, so the
    /// engine's `await source.start()` never yields.
    ///
    /// Opt-in, and false by default: every existing test takes exactly the path it took
    /// before.
    var holdsStart = false
    private var gate: CheckedContinuation<Void, Never>?
    private var arrival: CheckedContinuation<Void, Never>?

    /// The record shared with the other doubles, when a test needs order ACROSS them —
    /// see `CallOrder`. Noted where `isOpen` changes, not where `start()` is called: the
    /// property is when the recogniser is up, and a gated `start()` is called long before
    /// that.
    var order: CallOrder?

    func start() async throws {
        if holdsStart {
            await withCheckedContinuation { (c: CheckedContinuation<Void, Never>) in
                gate = c
                arrival?.resume()
                arrival = nil
            }
        }
        started += 1
        isOpen = true
        order?.note(.sourceOpened)
    }

    func stop() async {
        stopped += 1
        isOpen = false
        order?.note(.sourceClosed)
    }

    /// Returns once `start()` is parked in the gate, so the interleaving a test wants is
    /// decided by the test and not by luck.
    func startIsSuspended() async {
        if gate != nil { return }
        await withCheckedContinuation { (c: CheckedContinuation<Void, Never>) in arrival = c }
    }

    /// The recogniser finally comes up.
    func releaseStart() {
        let g = gate
        gate = nil
        g?.resume()
    }

    private(set) var finishedTurns = 0
    func finishTurn() async { finishedTurns += 1 }

    // The member's side of the conversation.
    func speaks(_ text: String, confidence: Double? = 0.9) {
        onEvent?(.speechStarted)
        onEvent?(.transcribed([TranscriptRun(text: text, confidence: confidence)]))
    }

    func fallsSilent() { onEvent?(.speechEnded) }
}

/// One ordered record shared by the doubles, so order can be read ACROSS them.
///
/// Each fake records its own calls, and its own record answers any question about that
/// one fake. "The audio stops, THEN capture opens" is a question about two of them: the
/// player's record has the stop and the source's has the opening, and neither can say
/// which came first — a count cannot see order, and two separate records cannot see it
/// across each other either. Until 11 September 2026 the suite INFERRED such an order from
/// a wait on the reopen and took the audio on trust, and with a real clip on a headless
/// runner the wait hung for 27 s (209e40b, on the practice tone Story 1.4 removed). Written down in one place, the order is a
/// thing a test can STATE — a stronger assertion than the wait it replaces, and one that
/// cannot hang.
@MainActor
final class CallOrder {
    enum Call: Equatable {
        case sourceOpened, sourceClosed
        case played(bytes: Int), playerStopped
    }
    private(set) var calls: [Call] = []
    func note(_ call: Call) { calls.append(call) }
}

/// A player with no speaker in it. The test decides when the clip ends.
///
/// # Why this exists
///
/// `SessionSurface` awaits `player.play(_:)` and reopens capture from the return, so a
/// test of that choreography has to land INSIDE a clip. Until 11 September 2026 the
/// surface held the concrete `ReplyPlayer`, so the suite did it with real audio — a
/// silent WAV of registered length for the line, and the bundled tone — through a real
/// `AVAudioPlayer`, whose end is a delegate callback a headless GitHub runner does not
/// reliably deliver (`IOSurfaceClientSetSurfaceNotify failed`, `fopen failed for data
/// file` in the log just before it). At 209e40b "the tone plays and capture reopens"
/// hung for 27 s with the engine still `.practising` — `practice: hold ended` in the
/// engine log and then nothing — and passed on a re-run of the identical commit in
/// 0.79 s. No iOS production code had changed. The instrument had failed, not the code,
/// and it failed inside the one property the story cares most about.
///
/// # Why a sequence, and why `isPlaying` is set in call order
///
/// The property under test is ORDER — the line, then capture; the audio stops, then the
/// microphone opens — and a count cannot see order (`FakeSpeechSource`'s
/// `isOpen` says the same of its own `started > stopped`). `calls` is every play and
/// every stop as the surface made them; `isPlaying` flips at the call, not at some later
/// hop, so "is the coach audible at the moment capture reopens" has one answer.
///
/// # The gate
///
/// `FakeSpeechSource.holdsStart` applied to playback. This `play` is `async` with no
/// suspension point, so without the gate the surface's `await player.play(_:)` never
/// yields and no test can act while a clip is sounding — the window the interrupt tests
/// exist for cannot exist. Held, the clip ends when the test says so, or when the
/// surface stops it, and the interleaving is the test's decision rather than the
/// runner's.
@MainActor
final class FakeAudioOutput: AudioOutput {
    enum Call: Equatable {
        case play(bytes: Int)
        case stop
    }

    /// Every play (by size, which is how a test tells one clip from another) and every
    /// stop, in the order the surface made them.
    private(set) var calls: [Call] = []

    /// Whether a clip is sounding, in call order: true on play; false on stop, or on the
    /// clip ending — `releasePlayback()`, or at once when nothing holds it.
    private(set) var isPlaying = false

    /// The record shared with the other doubles, when a test needs order ACROSS them —
    /// see `CallOrder`.
    var order: CallOrder?

    /// When true, `play(_:)` parks until `releasePlayback()` or `stop()` — so a test can
    /// run the member's next action WHILE the line is sounding and decide the
    /// interleaving itself. No sleeps, no yields-and-hope: the surface is suspended in the
    /// clip until the test says otherwise.
    ///
    /// Read at each call, so a test can let one clip play through and hold the next.
    /// Opt-in, and false by default: every existing test takes exactly the path it
    /// took before.
    var holdsPlayback = false
    private var gate: CheckedContinuation<Void, Never>?
    private var arrival: CheckedContinuation<Void, Never>?

    /// Whether a `play(_:)` is parked in the gate right now — the fact, where `isPlaying`
    /// is a flag this double sets for itself.
    ///
    /// The tests that act "while the line is sounding" assert on this rather than on
    /// `isPlaying`, because a gate that has stopped gating still answers the arrival
    /// handshake and still leaves `isPlaying` true: every proxy reads as if the surface
    /// were parked when nothing is suspended at all. Under that mutation the line test
    /// passed while exercising no suspension, and the `stop()`-resumes contract it is
    /// documented as carrying was never in play. This is the only read that cannot lie
    /// about it.
    var isParked: Bool { gate != nil }

    func play(_ segment: Data) async {
        // A new clip ends the previous one, as `ReplyPlayer.play` does by calling its
        // own `stop()` first. Not recorded: the surface made one call, `play`. Not
        // reachable through the surface today, which awaits every play; here so that a
        // parked continuation can never be overwritten and leaked.
        resumeGate()
        calls.append(.play(bytes: segment.count))
        order?.note(.played(bytes: segment.count))
        isPlaying = true
        guard holdsPlayback else {
            // Nothing holds it: the clip ran out at once.
            isPlaying = false
            return
        }
        await withCheckedContinuation { (c: CheckedContinuation<Void, Never>) in
            gate = c
            arrival?.resume()
            arrival = nil
        }
        // `isPlaying` is NOT cleared here. Whoever resumed this — `stop()` or
        // `releasePlayback()` — cleared it at the call, and `resume()` schedules this
        // tail rather than running it, so by the time it runs a later clip may be
        // sounding and clearing here would report silence over it. The same hazard
        // `ReplyPlayer.play` documents for its stale delegate callback.
    }

    /// Stops, and RESUMES the parked `play(_:)`.
    ///
    /// `ReplyPlayer.stop()` does exactly this (`finished?.resume()`), and it is the half
    /// of the contract the interrupt tests depend on: `interruptPractice()` reopens
    /// capture only because the reply loop's `await player.play(line)` returns when the
    /// player is stopped. A double whose `stop()` silenced without resuming would leave
    /// the surface parked and those tests testing nothing — Android's `ReplyPlayer` did
    /// precisely that until 714ca62, and its suite stayed green.
    func stop() {
        calls.append(.stop)
        order?.note(.playerStopped)
        isPlaying = false
        resumeGate()
    }

    /// Returns once `play(_:)` is parked in the gate, so the interleaving a test wants is
    /// decided by the test and not by luck.
    ///
    /// BOUNDED, where `FakeSpeechSource.startIsSuspended()` is not, and the difference is
    /// deliberate. There the test itself launches the `start()` one line earlier, so the
    /// park is the test's own doing. Here the park sits at the end of a chain the SURFACE
    /// owns — the transport's frames, the reply loop, the practice line's routing — and a
    /// regression anywhere along it means the clip never starts. Unbounded,
    /// that is a test that never returns, on a CI job with no per-test time limit;
    /// bounded, it is the precondition after it failing with its own message ("the line
    /// never sounded, so this test proves nothing") in ten seconds. The hang is the failure
    /// this double exists to remove, and the double must not be able to reintroduce it.
    func playbackIsSuspended(within limit: Duration = .seconds(10)) async {
        if gate != nil { return }
        let watchdog = Task { @MainActor [weak self] in
            try? await Task.sleep(for: limit)
            guard let self, let late = self.arrival else { return }
            self.arrival = nil
            late.resume()
        }
        await withCheckedContinuation { (c: CheckedContinuation<Void, Never>) in arrival = c }
        watchdog.cancel()
    }

    /// The clip runs out.
    func releasePlayback() {
        isPlaying = false
        resumeGate()
    }

    private func resumeGate() {
        let g = gate
        gate = nil
        g?.resume()
    }
}
