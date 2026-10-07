import Foundation
import Testing
@testable import Mentor

/// Practice inside the conversation on the session surface (story 1.10).
///
/// The wire beneath is the real `TurnTransport` against a stub server that speaks the real
/// frame layout and the two practice headers; the engine is the real `CaptureEngine` on a
/// hand-fired scheduler, so the scripted silence is a timer fired by the test rather than
/// twenty real seconds. The greeting is the simplest real coach turn to drive, exactly as
/// `TranscriptTests` drives it. The player is a `FakeAudioOutput`, not a `ReplyPlayer`:
/// the line ends when the test says, never when a runner's audio stack gets round to it
/// (the double records the CI hang that made this so).
///
/// Serialized, like the other surface suites: the stub server is static state.
@Suite(.serialized)
@MainActor
struct PracticeTests {

    final class PracticeStub: URLProtocol, @unchecked Sendable {
        nonisolated(unsafe) static var frames: [(text: String, audio: [UInt8])] = []
        nonisolated(unsafe) static var practice: String?
        nonisolated(unsafe) static var practiceHold: String?
        nonisolated(unsafe) static var statement: String?
        nonisolated(unsafe) static var engine = "open"

        /// A fresh host per test, so a surface left live by an earlier test cannot be
        /// answered with this one's script (see `StubHost`).
        static let host = StubHost("practice")

        static func reset() {
            host.renew()
            frames = []
            practice = nil
            practiceHold = nil
            statement = nil
            engine = "open"
        }

        override class func canInit(with request: URLRequest) -> Bool { true }
        override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        override func startLoading() {
            guard Self.host.admits(request) else {
                refuseStale()
                return
            }
            let path = request.url?.path ?? ""
            if path.hasSuffix("/v1/settings/transcript"), request.httpMethod == "GET" {
                answer(status: 200, headers: ["Content-Type": "application/json"],
                       body: Data("{\"transcript_keep_open\":false}".utf8))
                return
            }
            if path.hasSuffix("/v1/turn") {
                var headers = ["Content-Type": "application/octet-stream",
                               "X-Coach-Hold": "0",
                               "X-Coach-Engine": Self.engine]
                if let statement = Self.statement { headers["X-Coach-Statement"] = statement }
                if let practice = Self.practice { headers["X-Coach-Practice"] = practice }
                if let hold = Self.practiceHold { headers["X-Coach-Practice-Hold"] = hold }
                var data = Data()
                for frame in Self.frames { data += Self.frame(text: frame.text, frame.audio) }
                answer(status: 200, headers: headers, body: data)
                return
            }
            answer(status: 204, headers: [:], body: Data())
        }

        private func answer(status: Int, headers: [String: String], body: Data) {
            let response = HTTPURLResponse(url: request.url!, statusCode: status,
                                           httpVersion: "HTTP/1.1", headerFields: headers)!
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocol(self, didLoad: body)
            client?.urlProtocolDidFinishLoading(self)
        }

        override func stopLoading() {}

        static func frame(text: String, _ payload: [UInt8]) -> Data {
            var data = Data()
            let words = Array(text.utf8)
            var textLength = UInt32(words.count).bigEndian
            withUnsafeBytes(of: &textLength) { data.append(contentsOf: $0) }
            data.append(contentsOf: words)
            var length = UInt32(payload.count).bigEndian
            withUnsafeBytes(of: &length) { data.append(contentsOf: $0) }
            data.append(contentsOf: payload)
            return data
        }
    }

    private func transport() -> TurnTransport {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [PracticeStub.self]
        return TurnTransport(
            configuration: .init(baseURL: PracticeStub.host.baseURL, memberID: "dev-member"),
            session: URLSession(configuration: configuration)
        )
    }

    /// A surface with a recorded grant, a granted microphone, the greeting on a short
    /// clock, and the engine on a hand-fired scheduler.
    ///
    /// The player is a `FakeAudioOutput` by default, so no test in this suite drives a real
    /// `AVAudioPlayer`: the ordinary three-byte fixture never decoded and so never played,
    /// and the practice tone (which left at Story 1.4) did — through a runner's audio
    /// stack, which is where the CI hang of 11 September 2026 lived (see the double). It is
    /// a parameter so a test that needs to act INSIDE a clip can hold the one the surface
    /// uses. `StatementFrameTests` still drives
    /// the real player, where the real player is the thing under test.
    private func surface(
        player: AudioOutput = FakeAudioOutput()
    ) -> (SessionSurface, CaptureEngine, FakeSpeechSource, ManualScheduler) {
        var timing = CaptureTiming.standard
        timing.openingSilenceGreets = .milliseconds(30)
        let source = FakeSpeechSource()
        let scheduler = ManualScheduler()
        let engine = CaptureEngine(source: source, scheduler: scheduler, clock: ManualClock())
        let surface = SessionSurface(
            engine: engine,
            transport: transport(),
            configuration: nil,
            player: player,
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true },
            rememberPermission: { _ in },
            forgetPermission: {},
            timing: timing
        )
        return (surface, engine, source, scheduler)
    }

    /// Thirty seconds, for the reason `TranscriptTests` gives.
    private func wait(upTo seconds: Double = 30, until condition: @MainActor () -> Bool) async {
        let deadline = Date().addingTimeInterval(seconds)
        while !condition(), Date() < deadline {
            try? await Task.sleep(for: .milliseconds(10))
        }
    }

    /// Serves one practice turn as the server does: the two headers and one frame.
    private func aPracticeTurn(holdMS: Int = 8000) {
        PracticeStub.reset()
        PracticeStub.practice = "dev-fixture/0"
        PracticeStub.practiceHold = "\(holdMS)"
        PracticeStub.frames = [("A neutral test line.", [1, 2, 3])]
    }

    // MARK: - The choreography

    @Test("the practice line plays, then capture holds for the wire's duration with no UI change")
    func theLineThenTheHold() async throws {
        aPracticeTurn(holdMS: 8000)
        let (surface, engine, source, scheduler) = surface()

        surface.toggleSession()
        await wait { engine.state == .practising }
        #expect(engine.state == .practising, "capture did not hold after the practice line")
        #expect(!source.isRunning, "the source must stay stopped through the silence")
        #expect(surface.practiceHolding)
        #expect(surface.isLive)

        // No UI appears: the button reads as it does during any coach reply — live, not
        // held, not idle — and the held look is not borrowed.
        #expect(surface.listening, "the button changed during practice")
        #expect(!surface.captureHeld, "practice must never set the held flag")
        #expect(surface.idleTimeoutApplies)

        // The hold is the header's, per script, and no value of CaptureTiming's.
        #expect(scheduler.pending.map(\.delay) == [.milliseconds(8000)],
                "the hold timer is not the wire's duration: \(scheduler.pending)")
    }

    /// The test that hung on CI for 27 s at 209e40b, engine still `.practising`, and
    /// passed on a re-run of the identical commit in 0.79 s. It played a bundled clip
    /// through a real `AVAudioPlayer` and WAITED for the reopen — and a headless runner
    /// did not deliver the clip's end. Now the player is a double, and the order is read
    /// from one record across both doubles, so the property is STATED rather than timed.
    @Test("when the hold ends capture reopens; the idle clock restarts")
    func theHoldThenCapture() async throws {
        aPracticeTurn(holdMS: 8000)
        let order = CallOrder()
        let player = FakeAudioOutput()
        player.order = order
        let (surface, engine, source, scheduler) = surface(player: player)
        source.order = order
        surface.toggleSession()
        await wait { engine.state == .practising }

        try scheduler.fire(after: .milliseconds(8000))
        await wait { engine.state == .listening }
        #expect(engine.state == .listening, "capture did not reopen after the hold")
        #expect(source.isRunning)
        #expect(!surface.practiceHolding)
        #expect(surface.isLive, "the session must stay live after a practice")

        // The whole choreography of a practice turn, in the order it happened: the tap
        // opens capture; the coach speaks, so capture closes (`coachSpeaking()`); the line,
        // with the microphone closed; and only when the hold ends, capture. Read from the
        // shared record, because the player's own sequence and the source's own count each
        // see half of this and neither can see which came first.
        #expect(order.calls == [
            .sourceOpened,
            .sourceClosed,
            .played(bytes: 3),
            .sourceOpened,
        ], "the line and the reopen, in the order they happened: \(order.calls)")
    }

    @Test("the practice line is a coach line in the transcript, from the frame's text")
    func theLineIsACoachLine() async throws {
        aPracticeTurn()
        let (surface, engine, _, _) = surface()
        surface.toggleSession()
        await wait { engine.state == .practising }
        #expect(surface.transcript == [TranscriptLine(role: .coach, text: "A neutral test line.")])
        // With the setting off nothing stands; the line is there for the member who turns
        // it on, and nowhere else (owner ruling 4).
        #expect(!surface.transcriptStands)
        #expect(surface.statement == nil, "a practice line is never a statement")
    }

    // MARK: - Owner ruling 2: the tap interrupts

    @Test("a tap during the hold interrupts: capture reopens without ending the session")
    func aTapDuringTheHoldInterrupts() async throws {
        aPracticeTurn(holdMS: 20_000)
        let (surface, engine, source, scheduler) = surface()
        surface.toggleSession()
        await wait { engine.state == .practising }

        surface.toggleSession()
        await wait { engine.state == .listening }
        #expect(engine.state == .listening, "the tap did not reopen capture")
        #expect(source.isRunning)
        #expect(surface.isLive, "the tap ended the session; ruling 2 says it interrupts")
        #expect(!surface.practiceHolding)
        #expect(scheduler.pending.isEmpty, "the hold timer survived the interrupt")

        // A second tap, once capture is open, ends the session as always.
        surface.toggleSession()
        await wait { !surface.isLive }
        #expect(!surface.isLive)
    }

    /// Owner ruling 2's first clause, on the half of the window the suite could not reach
    /// until a clip occupied time: a tap while the LINE is still playing. It used to be a
    /// two-second silent WAV through the real player; now the line is held by the double.
    ///
    /// This is the test that makes `stop()` RESUMING the awaited `play(_:)` load-bearing.
    /// The reply loop is parked in `play(line)`; the tap's `stop()` is the only thing that
    /// can end that park, because a held clip never runs out on its own. A `stop()` that
    /// silenced without resuming — Android's `ReplyPlayer` until 714ca62 — leaves the loop
    /// parked, `finishReply` never runs, capture never reopens, and the wait below times
    /// out. The old test inferred the same thing from a stopwatch ("reopened under 1000 ms,
    /// so it was not the 2 s clip running out"); the gate makes the inference unnecessary.
    @Test("a tap during the line stops the line and interrupts without ending the session")
    func aTapDuringTheLineInterrupts() async throws {
        aPracticeTurn(holdMS: 20_000)
        let player = FakeAudioOutput()
        // Hold the LINE: it is the first clip the surface plays, so the gate is set before
        // the session begins.
        player.holdsPlayback = true
        let (surface, engine, source, scheduler) = surface(player: player)
        surface.toggleSession()

        // `practiceHolding` is set BEFORE the line plays, precisely so the tap reaches the
        // line as well as the silence. This is that window.
        await player.playbackIsSuspended()
        // The park itself, not a proxy for it. `isPlaying`, `practiceHolding` and
        // `.replying` are all true whether the surface is parked inside `play(line)` or
        // `play(line)` has returned and the greeting loop is waiting on the next frame —
        // so a fake whose gate stopped gating passed here while exercising no suspension,
        // and the stop()-resumes contract this test exists to carry was never in play.
        #expect(player.isParked, "the line never sounded, so this test proves nothing")
        #expect(player.isPlaying, "the line never sounded, so this test proves nothing")
        #expect(surface.practiceHolding, "the tap could not have reached the line: practiceHolding was not yet set")
        #expect(engine.state == .replying, "the hold is armed only after the line ends")

        surface.toggleSession()
        await wait { engine.state == .listening }

        #expect(!player.isPlaying, "the coach kept speaking over a member who asked it to stop")
        // The line and the tap's stop, and nothing after it: the tap is the member's own act.
        #expect(player.calls == [.play(bytes: 3), .stop],
                "the tap did not stop the line, or something sounded after the tap: \(player.calls)")
        #expect(engine.state == .listening, "the tap did not reopen capture")
        #expect(source.isRunning)
        #expect(surface.isLive, "ruling 2: the tap interrupts, it does not end the session")
        #expect(!surface.practiceHolding)
        #expect(scheduler.pending.isEmpty, "a practice hold was armed after an interrupt")
        // A no-op when the tap resumed the clip; otherwise this is what unparks the loop
        // after the failure above has been recorded.
        player.releasePlayback()
    }

    @Test("ending the session during the hold stops everything")
    func endDuringHold() async throws {
        aPracticeTurn(holdMS: 20_000)
        let (surface, engine, _, scheduler) = surface()
        surface.toggleSession()
        await wait { engine.state == .practising }

        // The tap interrupts (ruling 2); a session ends by the next tap or by leaving.
        surface.go(.help)
        await wait { engine.state == .idle }
        #expect(engine.state == .idle)
        #expect(!surface.isLive)
        #expect(!surface.practiceHolding)
        #expect(scheduler.pending.isEmpty)
    }

    /// The session ending after the hold has fired but before its handler
    /// has run. The engine does not call `practiceHoldEnded`: its callback QUEUES it
    /// (`Task { @MainActor in … }`), so an ending can land between the two, and the
    /// handler's entry guard is then all that stands between the member leaving and a
    /// microphone reopened behind them. Until Story 1.4 the tone tests reached that guard's
    /// twin, after the tone; with the tone gone, this reaches the guard itself.
    @Test("a session ended after the hold fires, before its handler runs, reopens nothing")
    func endAfterTheHoldFires() async throws {
        aPracticeTurn(holdMS: 8000)
        let (surface, engine, source, scheduler) = surface()
        surface.toggleSession()
        await wait { engine.state == .practising }
        let opened = source.started

        // The timer fires and the engine tells the host, which queues the handler. Nothing
        // suspends before the next line, so the handler has not run when the session ends.
        try scheduler.fire(after: .milliseconds(8000))
        #expect(engine.state == .practising, "the hold did not end, so this test proves nothing")
        surface.go(.help)
        await wait { engine.state == .idle }
        // Let the queued handler run against the ended session.
        for _ in 0..<20 { await Task.yield() }

        #expect(!surface.isLive)
        #expect(source.started == opened, "the microphone was opened again on a session the member had left")
        #expect(!source.isRunning, "nothing may be left listening")
        #expect(engine.state == .idle)
    }

    // MARK: - Nothing else moves

    @Test("an ordinary turn holds nothing and arms no practice timer")
    func anOrdinaryTurnIsUnchanged() async throws {
        PracticeStub.reset()
        PracticeStub.frames = [("Hello.", [1])]
        let (surface, engine, _, scheduler) = surface()
        surface.toggleSession()
        await wait { engine.state == .listening && surface.transcript.count == 1 }
        #expect(engine.state == .listening)
        #expect(!surface.practiceHolding)
        #expect(scheduler.pending.isEmpty)
    }
}
