import Foundation
import Testing
@testable import Mentor

/// The statement's frame when the statement fired with no recording, and what that costs
/// the member who reads rather than hears.
///
/// The server sets `X-Coach-Statement` whenever a statement FIRED, and until the owner's
/// ruling of 9 September 2026 it streamed the statement's FRAME only when that statement
/// carried audio. Statements are seeded by migration and their recordings arrive
/// separately, so a version seeded ahead of its recording fires with empty audio — a state
/// the server designs for (`statementOnlyReply`: a firing with no recording "is still
/// evidence rather than silence"), not a hypothetical.
///
/// This client works out which frame is the statement's by COUNTING from the header
/// (`statementFired && delivered == 1`), so on such a turn the FIRST COACH SENTENCE was
/// marked as the statement — and `SessionSurface.heard`'s `guard !segment.isStatement`
/// then dropped it. The audio still played, which is why nobody noticed: the whole cost
/// fell on the transcript, and the rule makes the transcript the deaf and
/// hard-of-hearing access path to the coach's words. For a member who reads, the reply
/// simply began one sentence late.
///
/// The ruling is that the server always streams the frame, so **the header implies a
/// frame, always**, and the counting is guaranteed rather than probable. Nothing in this
/// client changes: `delivered == 1` was already the right rule and was already right about
/// which frame it wanted. What these tests hold is the client's half of that contract —
/// that a frame with zero-length text AND zero-length audio parses, is marked, plays
/// nothing, stalls nothing, and does not swallow the sentence after it.
///
/// **Serialised deliberately**, as `TurnTransportTests` is: the stub below holds its canned
/// response in static state, and run in parallel these tests answer each other's requests.
@Suite(.serialized)
@MainActor
struct StatementFrameTests {

    // MARK: - A stub server

    /// Answers the settings read, the settings write, and the turn — the three routes a
    /// live session touches — so the same canned reply can be driven through the transport
    /// alone or through the whole surface.
    final class Stub: URLProtocol, @unchecked Sendable {
        nonisolated(unsafe) static var frames: [(text: String, audio: [UInt8])] = []
        nonisolated(unsafe) static var statement: String?
        nonisolated(unsafe) static var hold = false
        nonisolated(unsafe) static var keepOpen = false

        /// A fresh host per test, so a surface left live by an earlier test cannot be
        /// answered with this one's frames (see `StubHost`).
        static let host = StubHost("statement")

        static func reset() {
            host.renew()
            frames = []
            statement = nil
            hold = false
            keepOpen = false
        }

        override class func canInit(with request: URLRequest) -> Bool { true }
        override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        override func startLoading() {
            guard Self.host.admits(request) else {
                refuseStale()
                return
            }
            let path = request.url?.path ?? ""
            if path.hasSuffix("/v1/settings/transcript") {
                if request.httpMethod == "GET" {
                    answer(status: 200,
                           headers: ["Content-Type": "application/json"],
                           body: Data("{\"transcript_keep_open\":\(Self.keepOpen)}".utf8))
                } else {
                    answer(status: 204, headers: [:], body: Data())
                }
                return
            }
            if path.hasSuffix("/v1/turn") {
                var headers = ["Content-Type": "application/octet-stream",
                               "X-Coach-Hold": Self.hold ? "1" : "0",
                               "X-Coach-Engine": "open"]
                if let statement = Self.statement { headers["X-Coach-Statement"] = statement }
                var body = Data()
                for frame in Self.frames { body += Self.frame(text: frame.text, frame.audio) }
                answer(status: 200, headers: headers, body: body)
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

        /// One wire frame as `server/transport` writes it: four bytes of big-endian text
        /// length, the text, four bytes of big-endian audio length, the audio. A statement
        /// that fired with no recording is `frame(text: "", [])` — both lengths zero.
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
        configuration.protocolClasses = [Stub.self]
        return TurnTransport(
            configuration: .init(baseURL: Stub.host.baseURL, memberID: "dev-member"),
            session: URLSession(configuration: configuration)
        )
    }

    private var turn: CapturedTurn {
        CapturedTurn(
            runs: [TranscriptRun(text: "something is on my mind", confidence: 0.9)],
            mode: .openMic,
            captureDuration: 1.5
        )
    }

    // MARK: - The wire: a statement frame with nothing in it

    /// The frame the ruling of 9 September 2026 makes unconditional.
    ///
    /// The statement's text is blanked in `writeFrame` already, so zero-length
    /// TEXT is the ordinary case and has been since story 1.9; the zero-length AUDIO is
    /// the new part. Both lengths zero must still be a frame — it is what tells this client
    /// that frame 1 was spoken for by the statement and frame 2 is the coach's own first
    /// sentence.
    @Test("a statement frame with no text and no audio is a frame, and only it is the statement")
    func anEmptyStatementFrameIsStillTheStatementFrame() async throws {
        Stub.reset()
        Stub.statement = "2/2"
        Stub.frames = [("", []), ("I want to say something first.", [1]), ("Take your time.", [2])]

        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append(segment)
        }
        #expect(received == [
            ReplySegment(text: "", audio: Data(), isStatement: true),
            // The frames AFTER it are the coach's own, and this is the whole point: with
            // no statement frame on the wire this first sentence took the mark, and
            // `heard`'s guard then dropped it from the transcript.
            ReplySegment(text: "I want to say something first.", audio: Data([1]), isStatement: false),
            ReplySegment(text: "Take your time.", audio: Data([2]), isStatement: false),
        ], "an empty statement frame did not parse as one frame, or the mark landed on the wrong one: \(received)")
    }

    /// The reply loop must not stop at a frame with nothing in it. A parser that treated a
    /// zero length as "the payload has not started yet" would leave the statement's frame
    /// open for ever and read the coach's first sentence as its body — story 1.2's bug,
    /// arriving through the audio phase this time rather than the text phase.
    @Test("an empty statement frame does not stall the stream: the next frame still arrives")
    func anEmptyStatementFrameDoesNotStallTheStream() async throws {
        Stub.reset()
        Stub.statement = "7/1"
        Stub.frames = [("", []), ("Still here.", [4, 5, 6])]

        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append(segment)
        }
        // PRECONDITION, and it is the whole test. Asserting only the count and the LAST
        // segment left this passing when no empty frame reached the wire at all — it was
        // testing "two frames arrive", not "an empty frame does not stall". The first
        // segment must actually BE the empty statement frame, or there is nothing here for
        // the stream to have stalled on.
        #expect(received.first == ReplySegment(text: "", audio: Data(), isStatement: true),
                "PRECONDITION: no empty statement frame on the wire — this test would prove nothing")
        #expect(received.count == 2, "the stream ended at the empty frame; got \(received)")
        #expect(received.last == ReplySegment(text: "Still here.", audio: Data([4, 5, 6]), isStatement: false))
    }

    /// Both phases of the frame reader, in one body.
    ///
    /// The reader is a four-phase machine precisely because a zero-length payload completes
    /// the moment its LENGTH does, and every phase checks completion on entry. This walks
    /// all four combinations past it in a row, so a regression at either phase shows up as
    /// a mis-split stream rather than as a plausible-looking short reply.
    @Test("the frame parser takes a zero-length payload at the text phase and at the audio phase")
    func zeroLengthPayloadsAtBothPhases() async throws {
        Stub.reset()
        Stub.statement = nil
        Stub.frames = [
            ("", []),               // both zero — the statement's frame with no recording
            ("", [7, 7]),           // zero at the text phase, audio after it
            ("Take your time.", []),// zero at the audio phase, text before it
            ("Both.", [3]),         // neither zero, to prove the reader came back in step
        ]

        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append(segment)
        }
        #expect(received == [
            ReplySegment(text: "", audio: Data(), isStatement: false),
            ReplySegment(text: "", audio: Data([7, 7]), isStatement: false),
            ReplySegment(text: "Take your time.", audio: Data(), isStatement: false),
            ReplySegment(text: "Both.", audio: Data([3]), isStatement: false),
        ], "a zero-length payload was misread at one of the two phases: \(received)")
    }

    /// The second thing the ruling changes, and it is an improvement.
    ///
    /// A turn where the fault statement fires with no recording and the coach says nothing
    /// takes the streaming path — the early return needs `filtered.Fault == nil` — so it
    /// used to stream zero frames, and `Failure.noAnswer` reported a connection failure for
    /// a turn that had in fact worked. `noAnswer` exists for a turn that "produced nothing
    /// a member could hear"; this one produced a statement, and its
    /// bundled text goes on screen from the header alone. Reporting a failure over it would put
    /// a broken-app notice beside a safety statement, which at statement 7
    /// is the machine apologising for itself twice and contradicting itself once.
    ///
    /// With the frame always streamed, `delivered` is 1 and the case simply stops arising.
    @Test("a statement that fired with no recording is an answer, not a no-answer")
    func anEmptyStatementFrameIsAnAnswer() async throws {
        Stub.reset()
        Stub.statement = "7/1"
        Stub.hold = false
        Stub.frames = [("", [])]

        var received: [ReplySegment] = []
        var thrown: Error?
        do {
            for try await segment in transport().send(turn, sessionID: "s1") { received.append(segment) }
        } catch {
            thrown = error
        }
        #expect(thrown == nil,
                "a statement-only turn was reported as a failure: \(String(describing: thrown))")
        #expect(received == [ReplySegment(text: "", audio: Data(), isStatement: true)])
    }

    // MARK: - The player: nothing to play is not a stall

    /// `SessionSurface` awaits `player.play` before it takes the next frame, so a player
    /// that never returned on an empty segment would hang the reply after the statement —
    /// the member would hear the statement's silence and then nothing at all, for ever.
    ///
    /// Raced against a deadline rather than simply awaited: a stall here would otherwise
    /// hang the whole suite, and a hang is the one failure a CI runner reports worst.
    @Test("an empty segment plays nothing and returns, rather than hanging the reply")
    func anEmptySegmentDoesNotStallThePlayer() async {
        let player = ReplyPlayer()
        let returned = Returned()
        let playing = Task { await player.play(Data()); returned.yes = true }

        let deadline = Date().addingTimeInterval(5)
        while !returned.yes, Date() < deadline {
            try? await Task.sleep(for: .milliseconds(10))
        }
        playing.cancel()

        #expect(returned.yes, "ReplyPlayer.play never returned for an empty segment: the reply loop stalls on the statement's frame and no sentence after it is ever heard")
    }

    /// A box the playback task ticks when `play` returns, so the test waits on a deadline
    /// rather than on the call itself.
    final class Returned { var yes = false }

    // MARK: - The transcript: the member-visible cost

    /// A surface with a recorded grant, a granted microphone, and the greeting on a short
    /// clock — the same shape `TranscriptTests` uses, because the greeting is the simplest
    /// real coach turn to drive.
    private func surface(scheduler: ManualScheduler = ManualScheduler()) -> (SessionSurface, FakeSpeechSource) {
        var timing = CaptureTiming.standard
        timing.openingSilenceGreets = .milliseconds(30)
        let source = FakeSpeechSource()
        let surface = SessionSurface(
            engine: CaptureEngine(source: source, scheduler: scheduler, clock: ManualClock()),
            transport: transport(),
            configuration: nil,
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true },
            rememberPermission: { _ in },
            forgetPermission: {},
            timing: timing
        )
        return (surface, source)
    }

    /// Thirty seconds, for the reason `TranscriptTests` gives: a CI runner took four to
    /// deliver the first frame through the stub, another delivered nothing for eight, and a
    /// deadline that encodes this machine's speed is a flake waiting for a busy runner.
    private func wait(upTo seconds: Double = 30, until condition: @MainActor () -> Bool) async {
        let deadline = Date().addingTimeInterval(seconds)
        while !condition(), Date() < deadline {
            try? await Task.sleep(for: .milliseconds(10))
        }
    }

    /// **The defect, stated as the member meets it.**
    ///
    /// The transcript is the coach's words as text, and EXPERIENCE.md makes
    /// it the deaf and hard-of-hearing access path to them. When the statement fired with
    /// no recording and streamed no frame, the coach's first sentence took the statement's
    /// mark and `heard` dropped it, so a member who reads got the reply from its second
    /// sentence onward and nothing said so. With the frame always streamed the mark lands
    /// where it belongs and every sentence the coach spoke is in the line.
    ///
    /// The assertion is on the transcript's CONTENTS rather than its length, because a
    /// count would pass on the broken behaviour: one line either way.
    @Test("the coach's first sentence after a silent statement reaches the transcript", .fixtureContent)
    func theFirstCoachSentenceSurvivesASilentStatement() async {
        Stub.reset()
        Stub.statement = "2/2"
        Stub.frames = [("", []), ("I want to say something first.", [1]), ("Take your time.", [2])]
        let (surface, _) = surface()

        surface.toggleSession()
        let line = TranscriptLine(role: .coach, text: "I want to say something first. Take your time.")
        await wait { surface.transcript == [line] }

        #expect(surface.transcript == [line],
                "the coach's first sentence was lost from the transcript — the statement's mark landed on it: \(surface.transcript)")
        // And the statement itself is on screen from the header and the
        // bundle, adding no line of its own: the transcript holds the two voices, never
        // the statement (the owner's ruling on the handset, 8 September 2026).
        #expect(surface.statement != nil, "the statement did not render on 1d")
    }

    /// The same turn seen from the failure side: a statement that fired with no recording
    /// and no coach sentence behind it must not raise the no-answer notice.
    ///
    /// Driven through the TURN path rather than the greeting, because that is the only path
    /// that reports `noAnswer` at all — the greeting swallows its failures on purpose, so a
    /// greeting-shaped version of this test would pass without measuring anything.
    @Test("a silent statement raises no failure notice on the surface", .fixtureContent)
    func aSilentStatementRaisesNoNotice() async throws {
        Stub.reset()
        Stub.frames = [("Hello.", [1])]
        let scheduler = ManualScheduler()
        let (surface, source) = surface(scheduler: scheduler)

        surface.toggleSession()
        await wait { surface.transcript.count == 1 }          // the greeting
        // The greeting's line lands on its first frame, while capture is still shut for the
        // coach's voice; the member is heard only once the reply has reopened the source.
        await wait { source.started >= 2 && source.isRunning }
        #expect(source.isRunning, "capture did not reopen after the greeting, so nothing below could be heard")

        // The next turn fires statement 7 (the machine failing) with no
        // recording and nothing else to say: one empty frame, and that is the whole reply.
        Stub.statement = "7/1"
        Stub.frames = [("", [])]
        source.speaks("something is on my mind")
        source.fallsSilent()
        try scheduler.fire(after: CaptureTiming.standard.silenceClosesCapture)
        try scheduler.fire(after: CaptureTiming.standard.graceBeforeSend)
        await wait { surface.statement != nil }

        #expect(surface.statement != nil, "statement 7 did not render on 1d")
        #expect(surface.noAnswer == false,
                "a statement-only turn raised the no-answer notice — a connection-failure message beside a safety statement, for a turn that worked")
        #expect(surface.connectionLost == false, "a statement-only turn raised the connection-lost notice")
        // The statement's frame adds no line, so the transcript still holds exactly the
        // greeting and the member's words.
        #expect(surface.transcript == [
            TranscriptLine(role: .coach, text: "Hello."),
            TranscriptLine(role: .member, text: "something is on my mind"),
        ], "the statement's own frame became a line: \(surface.transcript)")
    }
}
