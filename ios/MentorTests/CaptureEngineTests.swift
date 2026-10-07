import Foundation
import Testing
@testable import Mentor

/// The two timers, exactly as the architecture specifies them.
///
/// The story's testing standards name four of these by hand — close-at-silence,
/// done-cancels-timer-1, speech-during-grace-cancels-send, single-point config — and they
/// are the four most likely things to be subtly wrong, because each is a rule about time
/// that looks right in code while behaving wrong in a room. The second no longer exists:
/// the "done" control was removed on the owner's ruling of 8 September 2026, and silence
/// is the only thing that closes capture for a turn.
@MainActor
struct CaptureEngineTests {

    /// A harness so each test reads as the conversation it describes.
    struct Harness {
        let engine: CaptureEngine
        let source: FakeSpeechSource
        let scheduler: ManualScheduler
        let clock: ManualClock
        let turns: Turns

        @MainActor
        final class Turns {
            private(set) var all: [CapturedTurn] = []
            var last: CapturedTurn? { all.last }
            var count: Int { all.count }
            var isEmpty: Bool { all.isEmpty }
            func record(_ turn: CapturedTurn) { all.append(turn) }
        }

        @MainActor
        init(timing: CaptureTiming = .standard) {
            let source = FakeSpeechSource()
            let scheduler = ManualScheduler()
            let clock = ManualClock()
            let turns = Turns()
            let engine = CaptureEngine(
                source: source,
                scheduler: scheduler,
                clock: clock,
                timing: timing
            )
            engine.onTurn = { turns.record($0) }
            self.engine = engine
            self.source = source
            self.scheduler = scheduler
            self.clock = clock
            self.turns = turns
        }

        var silence: Duration { CaptureTiming.standard.silenceClosesCapture }
        var grace: Duration { CaptureTiming.standard.graceBeforeSend }
    }

    // MARK: - Timer 1: silence closes capture

    @Test("silence for the configured interval closes capture")
    func silenceClosesCapture() async throws {
        let h = Harness()
        try await h.engine.start()
        #expect(h.engine.state == .listening)

        h.source.speaks("i keep meaning to stop")
        h.source.fallsSilent()

        // Still listening: the member has paused, not finished.
        #expect(h.engine.state == .listening)

        try h.scheduler.fire(after: h.silence)
        #expect(h.engine.state == .grace)
    }

    @Test("speaking again before the silence timer runs out keeps capture open")
    func speakingCancelsSilenceTimer() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("i keep meaning to stop")
        h.source.fallsSilent()
        h.source.speaks(" and then i do not")

        // The silence timer was cancelled rather than left to fire behind the member's
        // back. If it had survived, this would have found two live timers.
        #expect(h.scheduler.pending.isEmpty)
        #expect(h.engine.state == .listening)
    }

    /// The recogniser is told when capture closes, so the turn's last words exist by the
    /// time it is sent.
    ///
    /// Without this the tail of every turn is lost and a short turn is lost entirely —
    /// producing an empty turn, which the engine correctly declines to send, so nothing
    /// reaches the server and nothing anywhere reports an error. It cost a device session
    /// to find, which is why it is asserted rather than assumed.
    @Test("closing capture asks the recogniser to finalise, every time it closes")
    func closingCaptureFinalises() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("a sentence")
        h.source.fallsSilent()
        #expect(h.source.finishedTurns == 0, "finalised before capture closed")

        try h.scheduler.fire(after: h.silence)
        await Task.yield()
        #expect(h.source.finishedTurns == 1, "silence closed capture without finalising")

        // And the microphone is still up, because speaking during grace must resume the
        // turn.
        #expect(h.source.isRunning)

        // Speaking during grace resumes the turn; when silence closes capture a second
        // time, the recogniser is asked to finalise again — the words since the first
        // close are the turn's ending now.
        h.source.speaks(" and another")
        #expect(h.engine.state == .listening)
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        await Task.yield()
        #expect(h.source.finishedTurns == 2, "the second close of the same turn did not finalise")
    }

    // MARK: - Timer 2: the grace window

    @Test("the turn is sent when the grace window runs out")
    func graceSendsTheTurn() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("i want to stop smoking")
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)

        #expect(h.turns.count == 1)
        #expect(h.turns.last?.text == "i want to stop smoking")
        // Capture closes while the coach answers, so nothing said over the reply is
        // captured (barge-in was deliberately given up).
        #expect(h.engine.state == .replying)
        await Task.yield()
        #expect(h.source.isRunning == false)

        // The open-mic loop reopens capture once the coach has finished.
        try await h.engine.replyFinished()
        #expect(h.engine.state == .listening)
        #expect(h.source.isRunning)
    }

    @Test("capture reopens even when the turn failed to reach the coach")
    func captureReopensAfterAFailedTurn() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("something")
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)
        #expect(h.engine.state == .replying)

        // The caller reports the reply finished whether it succeeded or not. A member
        // sitting in front of the phone must be able to speak again either way — a
        // dropped connection is not a reason to stop listening to them.
        try await h.engine.replyFinished()
        #expect(h.engine.state == .listening)
        #expect(h.source.isRunning)
    }

    @Test("ending the session while the coach is replying leaves nothing running")
    func endingDuringReplyStopsEverything() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("something")
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)
        #expect(h.engine.state == .replying)

        await h.engine.stop()
        #expect(h.engine.state == .idle)
        #expect(h.source.isRunning == false)
        // And a late reply-finished cannot resurrect capture behind the member's back.
        try await h.engine.replyFinished()
        #expect(h.engine.state == .idle)
        #expect(h.source.isRunning == false)
    }

    @Test("speaking during grace cancels the send and resumes the same turn")
    func speechDuringGraceCancelsSend() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("i want to stop")
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        #expect(h.engine.state == .grace)

        h.source.speaks(" — smoking, i mean")

        // Nothing was sent, and no send is still armed to happen behind them.
        #expect(h.turns.count == 0)
        #expect(!h.scheduler.pending.contains { $0.delay == h.grace })
        #expect(h.engine.state == .listening)

        // And when they do finish, it is ONE turn carrying both halves — resumed, not
        // stitched together from two.
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)
        #expect(h.turns.count == 1)
        #expect(h.turns.last?.text == "i want to stop — smoking, i mean")
    }

    @Test("a grace window with nothing said sends nothing")
    func emptyTurnIsNotSent() async throws {
        let h = Harness()
        try await h.engine.start()

        // The detector heard voice, the recogniser committed no words — a cough, a
        // breath — and silence closed capture on nothing.
        h.source.onEvent?(.speechStarted)
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        #expect(h.engine.state == .grace)
        try h.scheduler.fire(after: h.grace)

        #expect(h.turns.isEmpty)
        #expect(h.engine.state == .listening)
    }

    // MARK: - Single-point configuration

    @Test("both timer values come from one place and nowhere else")
    func timingIsSinglePointConfiguration() async throws {
        // Values that resemble nothing in the shipped defaults, so a hard-coded 3 or 7
        // anywhere in the engine would show up as a delay this test never asked for.
        // The abandoned-session timer is deliberately NOT exercised here. It is a
        // session-lifecycle timer owned by the session surface, not a capture timer owned
        // by the engine, and the engine must never ask the scheduler for it — which the
        // requestedDelays assertion below proves by omission.
        let timing = CaptureTiming(
            silenceClosesCapture: .milliseconds(1234),
            graceBeforeSend: .milliseconds(5678),
            sessionIdleEndsSession: .milliseconds(9999),
            // FR-9's greeting interval is a SESSION-surface timer like the idle one, not a
            // capture timer. The engine must never ask the scheduler for either, which the
            // requestedDelays assertion below proves by omission.
            openingSilenceGreets: .milliseconds(4321)
        )
        let h = Harness(timing: timing)
        try await h.engine.start()

        h.source.speaks("hello")
        h.source.fallsSilent()
        try h.scheduler.fire(after: timing.silenceClosesCapture)
        try h.scheduler.fire(after: timing.graceBeforeSend)

        #expect(h.turns.count == 1)
        // By omission: the engine asked for the two CAPTURE timers and nothing else.
        // Neither the abandoned-session timer nor FR-9's greeting interval appears here,
        // and neither should — both are the session surface's.
        #expect(Set(h.scheduler.requestedDelays) == Set([
            timing.silenceClosesCapture,
            timing.graceBeforeSend,
        ]))
    }

    /// The shipped values, asserted so that changing either is a decision rather than a
    /// drift. This test failing is the mechanism working.
    ///
    /// **The grace window is 2s by owner decision of 25 August 2026 and is deliberately
    /// outside the architecture's stated "~6 to 8s" band** — see `CaptureTiming.standard`
    /// for what settled it. The architecture and the build disagree until the owner closes that by their
    /// own hand; this test pins the build, not the older guess.
    @Test("the shipped timer values are the ones the owner settled")
    func shippedDefaults() {
        #expect(CaptureTiming.standard.silenceClosesCapture == .seconds(3))
        #expect(CaptureTiming.standard.graceBeforeSend == .seconds(2))

        // The grace window still has to outlast recogniser finalisation or turns are sent
        // truncated. Measured on device at ~100ms, so 2s clears it by twenty times.
        #expect(CaptureTiming.standard.graceBeforeSend >= .milliseconds(500))
    }

    // MARK: - Confidence (NFR-13)

    @Test("per-run confidence is carried onto the turn, and absence stays absent")
    func confidenceIsCarried() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("measured", confidence: 0.42)
        h.source.speaks(" unmeasured", confidence: nil)
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)

        let runs = try #require(h.turns.last?.runs)
        #expect(runs.map(\.confidence) == [0.42, nil])
        // nil is not quietly promoted to a confident-looking number: a fabricated 1.0
        // would reach story 2.3's admissibility gate as though it had been measured.
    }

    @Test("capture duration is measured from when the member started speaking")
    func captureDuration() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("a sentence")
        h.clock.advance(4.5)
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)

        #expect(h.turns.last?.captureDuration == 4.5)
    }

    /// The grace window is not capture, and must not be charged to the member.
    ///
    /// The turn is sent a grace window after capture closes, so a duration computed at
    /// send charged the turn for time when the microphone had already shut. On the device
    /// a two-second utterance reached the turn log as ~12,000ms. The test above could not
    /// see it, because firing a fake timer advances no clock; this one advances the clock
    /// across both windows, the way the device does.
    ///
    /// **Timer 1's silence IS capture** — the microphone is open throughout it and the
    /// member may still speak — so it counts, and 5s is the right answer for 2s of speech
    /// followed by a 3s silence window. Timer 2's grace is not: capture has closed.
    ///
    /// **A note for AR-2.** The per-session talk-time ratio needs how long the member
    /// *spoke*, and this field is how long capture was *open* — up to three seconds longer
    /// per turn, every turn. Whoever builds that ratio must not reach for this column
    /// without reading this first.
    @Test("the grace window is not charged to the member's capture duration")
    func captureDurationExcludesTheGraceWindow() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("a sentence")
        h.clock.advance(2.0)
        h.source.fallsSilent()

        h.clock.advance(3.0)
        try h.scheduler.fire(after: h.silence)   // capture closes here, at 5.0
        h.clock.advance(2.0)
        try h.scheduler.fire(after: h.grace)     // sent at 7.0, and those 2s are not capture

        #expect(h.turns.last?.captureDuration == 5.0)
    }

    /// A member who pauses past the silence timer and carries on is one turn, and capture
    /// was genuinely open across the pause — so it counts. What must not count is the
    /// grace window that follows the final close.
    @Test("a resumed turn spans the pause, but still not the closing grace window")
    func captureDurationAcrossAResumedTurn() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("first half")
        h.clock.advance(1.0)
        h.source.fallsSilent()
        h.clock.advance(3.0)
        try h.scheduler.fire(after: h.silence)

        // Speaking again during grace resumes the same turn.
        h.clock.advance(1.0)
        h.source.speaks("second half")
        h.clock.advance(1.0)
        h.source.fallsSilent()
        h.clock.advance(3.0)
        try h.scheduler.fire(after: h.silence)

        h.clock.advance(2.0)
        try h.scheduler.fire(after: h.grace)

        // First word to final close: 1 + 3 + 1 + 1 + 3 = 9s. The trailing grace is not in it.
        #expect(h.turns.last?.captureDuration == 9.0)
    }

    // MARK: - Ending, and holding

    @Test("ending the session stops the source and keeps nothing")
    func endingStopsEverything() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("half a thought")
        h.source.fallsSilent()

        await h.engine.stop()

        #expect(h.engine.state == .idle)
        #expect(h.source.isRunning == false)
        // No timer survives to fire into a session that has ended.
        #expect(h.scheduler.pending.isEmpty)
        // The half-finished turn is discarded rather than delivered: work must not
        // continue on behalf of a member who has left the room.
        #expect(h.turns.isEmpty)
    }

    @Test("hold stops the source, and no timer reopens it")
    func holdLeavesNothingListening() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("something the dial will react to")
        h.source.fallsSilent()

        await h.engine.hold()

        #expect(h.engine.state == .held)
        // "Nothing is left listening" — the source is stopped, both timers are gone, and
        // nothing in the engine can bring either back without a tap.
        #expect(h.source.isRunning == false)
        #expect(h.scheduler.pending.isEmpty)
        #expect(h.turns.isEmpty)
    }

    @Test("a held session reopens only on a tap")
    func heldReopensOnlyOnStart() async throws {
        let h = Harness()
        try await h.engine.start()
        await h.engine.hold()

        // Nothing the source could say matters — it is stopped — and the engine does not
        // walk itself out of the held state.
        #expect(h.engine.state == .held)

        try await h.engine.start()
        #expect(h.engine.state == .listening)
        #expect(h.source.isRunning)
    }
}

// MARK: - Story 1.5: the abandoned-session timeout

/// The abandoned-session timeout's suspension rule (owner's ruling, 30 August 2026).
///
/// An open question in the product requirements makes respecting the dial 2–3 suspension a CONDITION of adding
/// this timeout at all. The 5a/5b suspension comes with it by the same reasoning: a silence
/// timeout is cap-shaped — it ends a session on elapsed time — so it inherits the suspension
/// or it reintroduces the harm caps were suspended to prevent (the architecture: "being cut
/// off mid-crisis by a cap is exactly the harm being avoided").
@MainActor
@Suite("the abandoned-session timeout")
struct IdleTimeoutRuleTests {

    @Test("the timer does not run before a session starts")
    func notBeforeStart() {
        #expect(SessionSurface().idleTimeoutApplies == false)
    }

    /// Dial 2 and 3. Nothing is listening, and nothing may end the session.
    @Test("the timer does not run while capture is held")
    func notWhileHeld() {
        let model = SessionSurface()
        model.applyForTesting(isLive: true, captureHeld: true, capsSuspended: false)
        #expect(model.idleTimeoutApplies == false)
    }

    /// The case the dial cannot express, and the reason the caps header exists at all.
    ///
    /// A medical referral moves NO dial: capture stays open, the engine
    /// state is "open", and coaching continues. A member who has just been told to see a
    /// doctor, while the coach is still talking to them, is precisely the person this timer
    /// must not touch — and nothing else on the wire would have told the client so.
    @Test("the timer does not run after a medical referral")
    func notAfterAMedicalReferral() {
        let model = SessionSurface()
        model.applyForTesting(isLive: true, captureHeld: false, capsSuspended: true)
        #expect(model.idleTimeoutApplies == false)
    }

    @Test("the timer runs in an ordinary live session")
    func runsWhenLive() {
        let model = SessionSurface()
        model.applyForTesting(isLive: true, captureHeld: false, capsSuspended: false)
        #expect(model.idleTimeoutApplies)
    }

    /// The shipped value, asserted so that changing it is a decision rather than a drift,
    /// and so it stays identical to the Android client's.
    ///
    /// Three minutes, owner's ruling of 31 August 2026. An abandoned session keeps
    /// transcribing and keeps sending, so the exposure is a member's unrelated conversation
    /// leaving the phone as special-category data — not the compute the first estimate
    /// weighed.
    @Test("the shipped abandoned-session timeout is three minutes")
    func shippedInterval() {
        #expect(CaptureTiming.standard.sessionIdleEndsSession == .seconds(180))

        // FR-9's opening greeting. **This value is a PLACEHOLDER, not a decision** — the
        // interval is open ([M7]) and the owner has not ruled it. The test pins it anyway,
        // for the same reason as the others: so that moving it is a deliberate act rather
        // than a drift, and so that whoever moves it reads this.
        //
        // The two inequalities below are sanity floors, not a guarantee. They compare the
        // interval against the timers as measured from the tap; a member who begins late
        // is covered by the engine refusing the greeting once it has heard them, not by
        // this arithmetic. Far below the idle timeout is the other floor, or a member who
        // taps and freezes concludes the app is broken.
        #expect(CaptureTiming.standard.openingSilenceGreets == .seconds(6))
        #expect(CaptureTiming.standard.openingSilenceGreets
                > CaptureTiming.standard.silenceClosesCapture + CaptureTiming.standard.graceBeforeSend)
        #expect(CaptureTiming.standard.openingSilenceGreets < CaptureTiming.standard.sessionIdleEndsSession)
    }
}

// MARK: - The coach must never be heard by the microphone (story 1.7)

/// `coachSpeaking()` closes capture, and `replyFinished()` reopens it.
///
/// This exists because it did not, and the owner's iPhone proved it on 3 September 2026.
/// FR-9's greeting is fired by a timer rather than by a member turn, so it never passed
/// through `finishTurn` and never reached `.replying` — the microphone stayed open, the
/// recogniser transcribed the coach's own greeting through the speaker, and it arrived at
/// the server prepended to what the member actually said.
///
/// The governing document names that failure: **"the coach's own language becoming the member's
/// evidence… the failure that would produce a flattering result rather than a real one."**
@Suite("the microphone never hears the coach")
@MainActor
struct CoachSpeakingTests {

    typealias Harness = CaptureEngineTests.Harness

    @Test("coachSpeaking closes capture, replyFinished reopens it")
    func holdsAndReopens() async throws {
        let h = Harness()
        try await h.engine.start()
        #expect(h.source.isRunning, "capture should be open after start")

        #expect(await h.engine.coachSpeaking(), "the coach was refused an opening it should have had")
        // If this fails: the microphone stayed open while the coach spoke, so the
        // recogniser transcribes the coach's own voice and files it as the member's
        // words — the named failure mode above.
        #expect(!h.source.isRunning)

        try await h.engine.replyFinished()
        #expect(h.source.isRunning, "capture did not reopen after the coach finished")
    }

    /// It is a no-op from any state that is not listening, so a greeting that fires late —
    /// after the member has already started a turn — cannot close a microphone that some
    /// other part of the flow is relying on.
    @Test("coachSpeaking does nothing unless capture is open")
    func onlyFromListening() async throws {
        let h = Harness()
        // Never started: the engine is idle.
        #expect(await h.engine.coachSpeaking() == false)
        #expect(!h.source.isRunning)
    }

    /// FR-9 is the OPENING posture: "the member speaks first".
    ///
    /// The greeting fires on a timer measured from the tap, but a member's TURN is not
    /// sent until 3s of silence plus a 2s grace window after they stop talking. Cancelling
    /// the greeting when the turn is sent is five seconds too late — and on the owner's
    /// iPhone, on 3 September 2026, the coach greeted him AFTER he had spoken, answering
    /// nothing he had said.
    @Test("the coach never greets a member who has already spoken")
    func refusedOnceTheMemberHasSpoken() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("I had a difficult week")

        #expect(await h.engine.coachSpeaking() == false)
        #expect(h.source.isRunning, "capture was closed for a greeting that must not happen")
    }

    /// A NEW SESSION restores the opening; resuming the same one does not.
    ///
    /// The distinction is the whole point. Ending a session returns the engine to idle,
    /// and the next `start()` is a genuinely new conversation. Reopening capture
    /// mid-session — after a hold — is the same conversation, and a member who has already
    /// spoken must not be greeted as though they had not.
    @Test("a new session restores the opening but resuming one does not")
    func newSessionRestoresItButResumeDoesNot() async throws {
        let h = Harness()
        try await h.engine.start()
        h.source.speaks("something")
        #expect(await h.engine.coachSpeaking() == false)

        // Same session, capture reopening: still no opening to fill.
        try await h.engine.replyFinished()
        #expect(await h.engine.coachSpeaking() == false)

        // A new session: idle, then start again.
        await h.engine.stop()
        try await h.engine.start()
        #expect(await h.engine.coachSpeaking())
    }
}

/// Practice inside the conversation (story 1.10): the sixth engine state, and the only
/// one a timer reopens.
///
/// The practice hold is NOT `.held` — the hold's state is defined by no timer ever
/// reopening it — and NOT `.replying`, which the turn loop reopens the moment the last
/// frame has played. The duration is the script's own, from the wire; `CaptureTiming`
/// carries no value for it, and a test that fed a different duration would see a different
/// hold.
@Suite("the practice hold")
@MainActor
struct PracticeHoldTests {

    typealias Harness = CaptureEngineTests.Harness

    /// Drives the engine into `.replying` the way a real turn does: the member speaks,
    /// both timers run, the turn is sent.
    private func replying(_ h: Harness) async throws {
        try await h.engine.start()
        h.source.speaks("there is something in my chest")
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)
        #expect(h.engine.state == .replying)
        // `sendTurn` stops the source on a task of its own; let it land before any test
        // reads whether the source is running.
        await Task.yield()
        await Task.yield()
    }

    @Test("the hold is entered from replying, keeps the source stopped, and arms one timer of the wire's duration")
    func holdIsEnteredFromReplying() async throws {
        let h = Harness()
        try await replying(h)
        await Task.yield()
        #expect(!h.source.isRunning, "the source is stopped while the coach speaks")

        await h.engine.holdForPractice(.milliseconds(20_000))
        #expect(h.engine.state == .practising)
        #expect(!h.source.isRunning, "the source must stay stopped through the scripted silence")
        #expect(h.scheduler.pending.count == 1, "exactly one timer holds the silence")
        #expect(h.scheduler.requestedDelays.contains(.milliseconds(20_000)),
                "the hold must be the wire's duration, not one of CaptureTiming's")
        #expect(!h.scheduler.requestedDelays.contains(h.silence) || h.scheduler.pending.allSatisfy { $0.delay == .milliseconds(20_000) })
    }

    @Test("a different wire duration is a different hold: nothing in the engine fixes it")
    func theDurationIsTheScripts() async throws {
        let h = Harness()
        try await replying(h)
        await h.engine.holdForPractice(.milliseconds(8_000))
        #expect(h.scheduler.pending.map(\.delay) == [.milliseconds(8_000)])
    }

    @Test("when the timer fires the engine says so and stays practising until the host starts capture")
    func theTimerEndsTheHoldButDoesNotReopen() async throws {
        let h = Harness()
        try await replying(h)
        var ended = 0
        h.engine.onPracticeHoldEnded = { ended += 1 }
        await h.engine.holdForPractice(.milliseconds(8_000))

        try h.scheduler.fire(after: .milliseconds(8_000))
        #expect(ended == 1, "the host was not told the hold ended")
        // The host reopens capture; the engine does not open it itself.
        #expect(h.engine.state == .practising)
        #expect(!h.source.isRunning)

        try await h.engine.start()
        #expect(h.engine.state == .listening)
        #expect(h.source.isRunning, "capture did not reopen after the hold")
    }

    @Test("a tap cancels the hold and returns to replying, from which the ordinary reopen runs")
    func aTapCancelsTheHold() async throws {
        let h = Harness()
        try await replying(h)
        var ended = 0
        h.engine.onPracticeHoldEnded = { ended += 1 }
        await h.engine.holdForPractice(.milliseconds(20_000))

        await h.engine.cancelPractice()
        #expect(h.engine.state == .replying)
        #expect(h.scheduler.pending.isEmpty, "the practice timer survived the cancel")
        try await h.engine.replyFinished()
        #expect(h.engine.state == .listening)
        #expect(h.source.isRunning)
        #expect(ended == 0, "a cancelled hold must not later report ending")
    }

    @Test("the hold is refused from any state but replying: a timer never closes an open microphone")
    func holdIsRefusedUnlessReplying() async throws {
        let h = Harness()
        try await h.engine.start()
        #expect(h.engine.state == .listening)
        await h.engine.holdForPractice(.milliseconds(20_000))
        #expect(h.engine.state == .listening, "a practice hold closed an open microphone (UX-DR29)")
        #expect(h.source.isRunning)
        #expect(h.scheduler.pending.isEmpty)

        // And cancelPractice is a no-op outside the hold.
        await h.engine.cancelPractice()
        #expect(h.engine.state == .listening)
    }

    @Test("the hold wins over a practice in progress, and no timer reopens it")
    func holdWinsOverPractice() async throws {
        let h = Harness()
        try await replying(h)
        await h.engine.holdForPractice(.milliseconds(20_000))

        await h.engine.hold()
        #expect(h.engine.state == .held)
        #expect(h.scheduler.pending.isEmpty, "the practice timer must not survive into the held state")
        #expect(!h.source.isRunning)
    }

    @Test("ending the session during the hold stops everything")
    func stopCancelsTheHold() async throws {
        let h = Harness()
        try await replying(h)
        await h.engine.holdForPractice(.milliseconds(20_000))
        await h.engine.stop()
        #expect(h.engine.state == .idle)
        #expect(h.scheduler.pending.isEmpty)
    }

    /// The practice hold and the `.held` hold are two states with two exits. Reopen logic is
    /// never shared: `replyFinished` reopens neither, `start` reopens both only on the
    /// host's say-so, and only the practice one ever has a timer.
    @Test("the two holds never share reopen logic")
    func theTwoHoldsAreDistinct() async throws {
        let h = Harness()
        try await replying(h)
        await h.engine.holdForPractice(.milliseconds(20_000))
        try await h.engine.replyFinished()
        #expect(h.engine.state == .practising, "replyFinished reopened a practice hold")

        let held = Harness()
        try await held.engine.start()
        await held.engine.hold()
        #expect(held.scheduler.pending.isEmpty, "no timer may exist on a held session")
        try await held.engine.replyFinished()
        #expect(held.engine.state == .held, "replyFinished reopened a safety hold")
    }
}

// MARK: - Capture must not open into a session that has closed

/// "Capture closes at positions 2 and 3 and reopens only on a tap…
/// Nothing is listening." And again: "nothing is left listening".
///
/// Opening the source is the one thing the engine does that SUSPENDS — `source.start()` is
/// the on-device recogniser coming up — so the session can end, or be held, in the middle
/// of it. Both openers (`start()`, which the member's tap reaches through `beginSession()`
/// and `resumeAfterHold()`, and `replyFinished()`) go through `openSource()`, which
/// re-checks and closes the source again if the world moved. These tests are the reason
/// that helper is believed.
///
/// # Why the fake has to be gated, and why every assertion is on `isOpen`
///
/// `FakeSpeechSource.start()` is `async` with no suspension point, and both it and the
/// engine are `@MainActor`, so `await source.start()` never yields and nothing can
/// interleave: without `holdsStart` this entire bug class is invisible to the suite by
/// construction, and a future reader could delete the guard with the suite green.
///
/// And `isRunning` is `started > stopped` — a COUNT, and a count cannot see order. On the
/// broken path there is one start and one stop, so `isRunning` reports "nothing is
/// listening" about a microphone that is, at that instant, open. `isOpen` is set by the
/// calls in order, which is the property the rule is actually about.
@Suite("capture never opens into a closed session")
@MainActor
struct CaptureReopenTests {

    typealias Harness = CaptureEngineTests.Harness

    /// Case A. The `beginSession()` case, and the one a state re-check cannot see:
    /// `start()` opens from `.idle` and `stop()` leaves `.idle`, so the state before and
    /// after are the same value. What differs is that a close HAPPENED — an event, not a
    /// state — which is what `captureEpoch` counts.
    @Test("a session that ends while the recogniser is coming up leaves nothing listening")
    func sessionEndingWhileTheSourceOpens() async throws {
        let h = Harness()
        h.source.holdsStart = true

        let opening = Task { try await h.engine.start() }
        await h.source.startIsSuspended()
        // PRECONDITION, captured here and asserted after the await below rather than at
        // this line: a failure before `releaseStart()` leaves the child task parked and
        // the real message never arrives. The Android mirror of these four passed SILENTLY
        // when its gate stopped gating — the whole fix could be deleted underneath them and
        // the suite still reported success — and these four are the only tests here that
        // can see this bug class at all, so the window they claim to open is asserted
        // rather than assumed.
        let windowExisted = !h.source.isOpen

        // The member closes the app while the recogniser is still coming up.
        await h.engine.stop()

        h.source.releaseStart()
        try await opening.value
        #expect(windowExisted,
                "PRECONDITION: the recogniser was already up — the window under test never existed")

        #expect(h.engine.state == .idle)
        #expect(
            h.source.isOpen == false,
            "a live recogniser on a session the member has left"
        )
        // Nothing drawn, no timer, nothing listening.
        #expect(h.scheduler.pending.isEmpty)
    }

    /// Case B. The dial 2/3 path: `resumeAfterHold()` opens from `.held` and the member
    /// closes the app on the very tap that was meant to reopen capture.
    @Test("a session closed on the tap that reopened it leaves nothing listening")
    func sessionEndingOnTheReopeningTap() async throws {
        let h = Harness()
        try await h.engine.start()
        await h.engine.hold()
        #expect(h.engine.state == .held)

        h.source.holdsStart = true
        let reopening = Task { try await h.engine.start() }
        await h.source.startIsSuspended()
        // PRECONDITION, captured here and asserted after the await below rather than at
        // this line: a failure before `releaseStart()` leaves the child task parked and
        // the real message never arrives. The Android mirror of these four passed SILENTLY
        // when its gate stopped gating — the whole fix could be deleted underneath them and
        // the suite still reported success — and these four are the only tests here that
        // can see this bug class at all, so the window they claim to open is asserted
        // rather than assumed.
        let windowExisted = !h.source.isOpen

        await h.engine.stop()

        h.source.releaseStart()
        try await reopening.value
        #expect(windowExisted,
                "PRECONDITION: the recogniser was already up — the window under test never existed")

        #expect(h.engine.state == .idle)
        #expect(
            h.source.isOpen == false,
            "capture reopened on a session the member had already left"
        )
    }

    /// Case C. A hold landing while capture is reopening. The state is the same before and
    /// after here too, and it is not `.idle` — so this is the proof the epoch is not
    /// merely an idle-to-idle patch. It is also the worse case of the two: the safety
    /// statement has just played.
    @Test("a hold that lands while capture is reopening still holds")
    func holdDuringReopenStillHolds() async throws {
        let h = Harness()
        try await h.engine.start()
        await h.engine.hold()

        h.source.holdsStart = true
        let reopening = Task { try await h.engine.start() }
        await h.source.startIsSuspended()
        // PRECONDITION, captured here and asserted after the await below rather than at
        // this line: a failure before `releaseStart()` leaves the child task parked and
        // the real message never arrives. The Android mirror of these four passed SILENTLY
        // when its gate stopped gating — the whole fix could be deleted underneath them and
        // the suite still reported success — and these four are the only tests here that
        // can see this bug class at all, so the window they claim to open is asserted
        // rather than assumed.
        let windowExisted = !h.source.isOpen

        // The dial reaches position 2 or 3 while the recogniser is coming up.
        await h.engine.hold()

        h.source.releaseStart()
        try await reopening.value
        #expect(windowExisted,
                "PRECONDITION: the recogniser was already up — the window under test never existed")

        #expect(h.engine.state == .held, "the guard undid a hold instead of respecting it")
        #expect(
            h.source.isOpen == false,
            "capture stayed open through a hold — nothing may be listening"
        )
    }

    /// Case D. The `replyFinished()` case, gated. `endingDuringReplyStopsEverything`
    /// exercises the same intent but cannot reach the window, because an ungated
    /// `source.start()` never suspends.
    @Test("a reply that finishes into an ended session leaves nothing listening")
    func replyFinishingIntoAnEndedSession() async throws {
        let h = Harness()
        try await h.engine.start()

        h.source.speaks("something")
        h.source.fallsSilent()
        try h.scheduler.fire(after: h.silence)
        try h.scheduler.fire(after: h.grace)
        #expect(h.engine.state == .replying)
        // `sendTurn()` closes the source from a detached Task; let it land first.
        await Task.yield()

        h.source.holdsStart = true
        let reopening = Task { try await h.engine.replyFinished() }
        await h.source.startIsSuspended()
        // PRECONDITION, captured here and asserted after the await below rather than at
        // this line: a failure before `releaseStart()` leaves the child task parked and
        // the real message never arrives. The Android mirror of these four passed SILENTLY
        // when its gate stopped gating — the whole fix could be deleted underneath them and
        // the suite still reported success — and these four are the only tests here that
        // can see this bug class at all, so the window they claim to open is asserted
        // rather than assumed.
        let windowExisted = !h.source.isOpen

        // The member ends the session as the coach finishes speaking.
        await h.engine.stop()

        h.source.releaseStart()
        try await reopening.value
        #expect(windowExisted,
                "PRECONDITION: the recogniser was already up — the window under test never existed")

        #expect(h.engine.state == .idle)
        #expect(
            h.source.isOpen == false,
            "a live recogniser on a session the member has left"
        )
    }

    /// The ordinary path, with the gate armed and nothing interrupting: capture opens and
    /// the engine reaches `.listening`. Without this, a guard that refused every open
    /// would pass all four tests above.
    @Test("an uninterrupted start still opens capture")
    func uninterruptedStartStillOpens() async throws {
        let h = Harness()
        h.source.holdsStart = true

        let opening = Task { try await h.engine.start() }
        await h.source.startIsSuspended()
        // PRECONDITION, captured here and asserted after the await below rather than at
        // this line: a failure before `releaseStart()` leaves the child task parked and
        // the real message never arrives. The Android mirror of these four passed SILENTLY
        // when its gate stopped gating — the whole fix could be deleted underneath them and
        // the suite still reported success — and these four are the only tests here that
        // can see this bug class at all, so the window they claim to open is asserted
        // rather than assumed.
        let windowExisted = !h.source.isOpen
        h.source.releaseStart()
        try await opening.value
        #expect(windowExisted,
                "PRECONDITION: the recogniser was already up — the window under test never existed")

        #expect(h.engine.state == .listening)
        #expect(h.source.isOpen, "the guard closed a source nothing had asked it to close")
    }
}
