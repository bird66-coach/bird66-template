import Foundation
import SwiftUI
import Testing
@testable import Mentor

/// Surface 1e and the keep-open setting on the session surface (story 1.9).
///
/// The coach's words as text, one tap away; the per-member setting, read
/// from the server at session start and written by the toggle. The wire beneath is the
/// real `TurnTransport` against a stub server that speaks the real frame layout.
/// Serialized, like `PermissionSheetTests`: the stub server is static state, and two of
/// these running at once would answer each other's requests.
@Suite(.serialized)
@MainActor
struct TranscriptTests {

    /// A stub server for the whole transport: it answers the settings read with a canned
    /// value, the settings write with a status, and the turn and greeting with frames in
    /// the wire's own layout.
    ///
    /// The request log and the held answers are written on the loading system's thread and
    /// read by the test, so they sit behind `host`'s lock. The canned values are written only
    /// by the test, before the request they shape, and are left as they were.
    final class TranscriptStub: URLProtocol, @unchecked Sendable {
        /// A fresh host per test, so a surface left live by an earlier test can neither
        /// land in this test's log nor be answered with this test's values (see `StubHost`).
        static let host = StubHost("transcript")

        nonisolated(unsafe) private static var _requests: [(method: String, path: String, body: Data?)] = []
        static var requests: [(method: String, path: String, body: Data?)] { host.withLock { _requests } }
        nonisolated(unsafe) static var keepOpen = false
        nonisolated(unsafe) static var readStatus = 200
        nonisolated(unsafe) static var writeStatus = 204
        /// The frames every turn and greeting answers with: text beside audio.
        nonisolated(unsafe) static var frames: [(text: String, audio: [UInt8])] = []
        nonisolated(unsafe) static var hold = false
        nonisolated(unsafe) static var statement: String?

        /// With this set, settings writes are HELD unanswered and listed in `heldWrites`
        /// by the value they carry, so a test can answer them in an order of its choosing
        /// — two writes inside one round trip is the case the generation counter exists
        /// for, and the order the server answers them in is the whole question.
        nonisolated(unsafe) static var holdWrites = false
        nonisolated(unsafe) private static var _heldWrites: [(keepOpen: Bool, stub: TranscriptStub)] = []
        static var heldWrites: [(keepOpen: Bool, stub: TranscriptStub)] { host.withLock { _heldWrites } }

        /// With this set, the settings READ at session start is held unanswered until
        /// `releaseRead()`, so a test can put the member's toggle inside the read's round
        /// trip — the window CI's load opened on 13 September 2026.
        nonisolated(unsafe) static var holdRead = false
        nonisolated(unsafe) private static var _heldRead: TranscriptStub?
        static var heldRead: TranscriptStub? { host.withLock { _heldRead } }

        /// A fresh server for the test about to run. Anything an earlier test left held is
        /// FAILED rather than dropped: dropped, a held read sat unanswered until its own
        /// timeout and surfaced seconds later, in another suite's output, as a -1001.
        static func reset() {
            host.renew()
            let abandoned: [TranscriptStub] = host.withLock {
                defer {
                    _requests = []
                    _heldWrites = []
                    _heldRead = nil
                }
                return _heldWrites.map(\.stub) + (_heldRead.map { [$0] } ?? [])
            }
            for stub in abandoned { stub.refuseStale() }
            keepOpen = false
            readStatus = 200
            writeStatus = 204
            frames = []
            hold = false
            statement = nil
            holdWrites = false
            holdRead = false
        }

        /// Answers the held read with the stub's `keepOpen` and `readStatus` as they are now.
        static func releaseRead() {
            let held: TranscriptStub? = host.withLock {
                defer { _heldRead = nil }
                return _heldRead
            }
            guard let held else {
                Issue.record("no read is held")
                return
            }
            held.answerRead()
        }

        /// Answers the held write that carried `keepOpen` with `status`.
        static func release(keepOpen: Bool, status: Int) {
            let held: TranscriptStub? = host.withLock {
                guard let index = _heldWrites.firstIndex(where: { $0.keepOpen == keepOpen }) else { return nil }
                return _heldWrites.remove(at: index).stub
            }
            guard let held else {
                Issue.record("no held write carries \(keepOpen); held: \(heldWrites.map(\.keepOpen))")
                return
            }
            held.answer(status: status, headers: [:], body: Data())
        }

        override class func canInit(with request: URLRequest) -> Bool { true }
        override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        override func startLoading() {
            let body = request.httpBody ?? request.httpBodyStream.map { stream in
                stream.open()
                defer { stream.close() }
                var data = Data()
                var buffer = [UInt8](repeating: 0, count: 4096)
                while stream.hasBytesAvailable {
                    let read = stream.read(&buffer, maxLength: buffer.count)
                    if read <= 0 { break }
                    data.append(buffer, count: read)
                }
                return data
            }
            let path = request.url?.path ?? ""
            let method = request.httpMethod ?? ""
            let settings = path.hasSuffix("/v1/settings/transcript")
            let written = (try? JSONSerialization.jsonObject(with: body ?? Data())) as? [String: Any]
            let writtenKeepOpen = written?["transcript_keep_open"] as? Bool ?? false
            // Recorded, and held if the test asked for it, in one step under the lock.
            let held = Self.host.admit(request) { () -> Bool in
                Self._requests.append((method, path, body))
                guard settings else { return false }
                if method == "GET", Self.holdRead {
                    Self._heldRead = self
                    return true
                }
                if method != "GET", Self.holdWrites {
                    Self._heldWrites.append((writtenKeepOpen, self))
                    return true
                }
                return false
            }
            guard let held else {
                refuseStale()
                return
            }
            if held { return }

            if settings {
                if method == "GET" {
                    answerRead()
                } else {
                    answer(status: Self.writeStatus, headers: [:], body: Data())
                }
                return
            }
            if path.hasSuffix("/v1/turn") {
                var headers = ["Content-Type": "application/octet-stream",
                               "X-Coach-Hold": Self.hold ? "1" : "0",
                               "X-Coach-Engine": "open"]
                if let statement = Self.statement { headers["X-Coach-Statement"] = statement }
                var data = Data()
                for frame in Self.frames { data += Self.frame(text: frame.text, frame.audio) }
                answer(status: 200, headers: headers, body: data)
                return
            }
            answer(status: 204, headers: [:], body: Data())
        }

        /// Answers the settings read with the stub's `keepOpen` and `readStatus` as they are
        /// at the moment of answering, which for a held read is the moment it is released.
        private func answerRead() {
            answer(status: Self.readStatus,
                   headers: ["Content-Type": "application/json"],
                   body: Data("{\"transcript_keep_open\":\(Self.keepOpen)}".utf8))
        }

        private func answer(status: Int, headers: [String: String], body: Data) {
            let response = HTTPURLResponse(url: request.url!, statusCode: status,
                                           httpVersion: "HTTP/1.1", headerFields: headers)!
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocol(self, didLoad: body)
            client?.urlProtocolDidFinishLoading(self)
        }

        override func stopLoading() {}

        /// One wire frame as the server writes it: text length, text, audio length, audio.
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
        configuration.protocolClasses = [TranscriptStub.self]
        return TurnTransport(
            configuration: .init(baseURL: TranscriptStub.host.baseURL, memberID: "dev-member"),
            session: URLSession(configuration: configuration)
        )
    }

    /// A surface with a recorded grant, a granted microphone, and the greeting on a short
    /// clock — the greeting is the simplest real coach turn to drive, and it is the turn
    /// story 1.9 had to bring into the transcript on purpose.
    private func surface(configured: Bool = true, scheduler: ManualScheduler = ManualScheduler()) -> (SessionSurface, FakeSpeechSource) {
        var timing = CaptureTiming.standard
        timing.openingSilenceGreets = .milliseconds(30)
        let source = FakeSpeechSource()
        let surface = SessionSurface(
            engine: CaptureEngine(source: source, scheduler: scheduler, clock: ManualClock()),
            transport: configured ? transport() : nil,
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

    /// Thirty seconds, not three: a CI runner took four to deliver the first greeting frame
    /// through the stub (8 September 2026), and on 1 October one delivered nothing at all
    /// for more than eight (run 36872330170, `PermissionSheetTests`). A deadline that
    /// encodes this machine's speed is the 7 September lesson again. Every wait here is for
    /// something that does happen, so the bound costs a passing run nothing.
    private func wait(upTo seconds: Double = 30, until condition: @MainActor () -> Bool) async {
        let deadline = Date().addingTimeInterval(seconds)
        while !condition(), Date() < deadline {
            try? await Task.sleep(for: .milliseconds(10))
        }
    }

    // MARK: - The lines

    /// A coach turn's line is the text of its frames, joined the way the
    /// server joins the delivered segments into the coach row.
    @Test("a coach turn becomes one line: its frames' text, joined with a space")
    func aTurnBecomesOneLine() async {
        TranscriptStub.reset()
        TranscriptStub.frames = [("Where does that land for you?", [1]), ("Take your time.", [2])]
        let (surface, _) = surface()

        surface.toggleSession()
        // Both frames, not the first: the line grows as the sentences arrive.
        await wait { surface.transcript == [TranscriptLine(role: .coach, text: "Where does that land for you? Take your time.")] }
        #expect(surface.transcript == [TranscriptLine(role: .coach, text: "Where does that land for you? Take your time.")])
        #expect(surface.transcriptStands == false, "the transcript stood with the setting off (not on by default)")
    }

    /// A statement frame adds no line. The statement's wording renders on
    /// 1d from the bundle, never in the transcript — the transcript holds the two voices
    /// and never the statement (the owner's ruling on the handset, 8 September 2026).
    @Test("a statement frame adds no line, and a statement-only turn adds nothing", .fixtureContent)
    func statementsAreNotLines() async {
        TranscriptStub.reset()
        TranscriptStub.statement = "2/2"
        TranscriptStub.frames = [("", [9, 9, 9])]
        let (surface, _) = surface()

        surface.toggleSession()
        await wait { surface.statement != nil }
        #expect(surface.statement != nil, "the statement did not render on 1d")
        try? await Task.sleep(for: .milliseconds(100))
        #expect(surface.transcript.isEmpty, "a statement became a transcript line: \(surface.transcript)")
    }

    /// TK-A2 (the review of 8 September 2026): the statement frame is the one the HEADER
    /// marks, not the one whose text is empty. Words on the wire in the statement's frame
    /// still add nothing, because what a statement says is 1d's to render from the bundle
    /// alone, and a client that trusted the text field would show them.
    @Test("a statement frame that carries words on the wire still adds no line")
    func aStatementFrameWithWordsAddsNoLine() async {
        TranscriptStub.reset()
        TranscriptStub.statement = "2/2"
        TranscriptStub.frames = [("words the wire should not carry", [9]), ("Hello.", [1])]
        let (surface, _) = surface()

        surface.toggleSession()
        await wait { surface.transcript == [TranscriptLine(role: .coach, text: "Hello.")] }
        #expect(surface.transcript == [TranscriptLine(role: .coach, text: "Hello.")],
                "the statement's words reached the transcript: \(surface.transcript)")
    }

    /// The line is joined EXACTLY as the server's `join` builds the coach row: the first
    /// frame opens it with its text, empty or not, and each later frame appends a space and
    /// its text, empty or not. A client that skipped empty frames would show a line the
    /// store does not hold (TK-A2, the review of 8 September 2026).
    @Test("empty frames join as the server joins them, so the line is the row")
    func emptyFramesJoinLikeTheServer() async {
        TranscriptStub.reset()
        TranscriptStub.frames = [("", [1]), ("Hello.", [2]), ("", [3])]
        let (surface, _) = surface()

        surface.toggleSession()
        await wait { surface.transcript == [TranscriptLine(role: .coach, text: " Hello. ")] }
        #expect(surface.transcript == [TranscriptLine(role: .coach, text: " Hello. ")],
                "the line is not the server's join of the delivered frames: \(surface.transcript)")
    }

    /// A held turn streams nothing and adds nothing.
    @Test("a hold adds no line")
    func aHoldAddsNoLine() async {
        TranscriptStub.reset()
        TranscriptStub.hold = true
        let (surface, _) = surface()

        surface.toggleSession()
        await wait { TranscriptStub.requests.contains { $0.path.hasSuffix("/v1/turn") } }
        try? await Task.sleep(for: .milliseconds(100))
        #expect(surface.transcript.isEmpty)
    }

    /// Session memory only: the lines go with the session, and nothing persists them.
    @Test("ending the session clears the lines and closes the settings sheet")
    func endingClears() async {
        TranscriptStub.reset()
        TranscriptStub.frames = [("A line.", [1])]
        let (surface, _) = surface()

        surface.toggleSession()
        await wait { surface.transcript.count == 1 }
        surface.openSettings()
        #expect(surface.settingsSheetShowing)

        surface.toggleSession()
        #expect(surface.isLive == false)
        #expect(surface.transcript.isEmpty, "the lines survived the session")
        #expect(surface.settingsSheetShowing == false)
    }

    /// The owner's ruling of 8 September 2026: both voices. The member's words are added
    /// at the moment they are sent, from the recogniser's own text, and the coach's line
    /// that follows is a separate line.
    @Test("the member's words are a line of their own, before the coach's reply")
    func memberWordsAreALine() async throws {
        TranscriptStub.reset()
        TranscriptStub.frames = [("Hello.", [1])]
        let scheduler = ManualScheduler()
        let (surface, source) = surface(scheduler: scheduler)
        surface.toggleSession()
        await wait { surface.transcript.count == 1 }   // the greeting
        // The line lands on the greeting's first frame, while capture is still shut for the
        // coach's voice; the member is heard only once `replyFinished` has reopened the
        // source (its second start). Found flaking at the review of 8 September 2026.
        await wait { source.started >= 2 && source.isRunning }
        #expect(source.isRunning, "capture did not reopen after the greeting, so the member could not be heard")

        source.speaks("something is on my mind")
        source.fallsSilent()
        try scheduler.fire(after: CaptureTiming.standard.silenceClosesCapture)
        try scheduler.fire(after: CaptureTiming.standard.graceBeforeSend)
        await wait { surface.transcript.count >= 3 }   // greeting, the member, the reply
        #expect(surface.transcript.count >= 2, "the member's words never became a line")
        if surface.transcript.count >= 2 {
            #expect(surface.transcript[1] == TranscriptLine(role: .member, text: "something is on my mind"))
        }
        if surface.transcript.count >= 3 {
            #expect(surface.transcript[2].role == .coach, "the reply did not follow the member's line")
        }
    }

    /// The transcript stands only once there is a line (the owner's ruling: the button
    /// drops when the first text appears, not at session start).
    @Test("the transcript stands only once there is a line")
    func standsOnlyWithLines() async {
        TranscriptStub.reset()
        TranscriptStub.keepOpen = true
        TranscriptStub.frames = [("Hello.", [1])]
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.transcriptKeepOpen && surface.isLive }
        #expect(surface.transcriptStands == false, "the transcript stood before anything was said")
        await wait { surface.transcript.count == 1 }
        #expect(surface.transcriptStands)
    }

    /// The pointer outranks the standing transcript: while a pointer stands
    /// the transcript yields, and it stays one tap away (the owner's iPhone, 8 September
    /// 2026: the transcript stood over the pointer card).
    @Test("the standing transcript yields while a pointer stands")
    func transcriptYieldsToThePointer() async {
        TranscriptStub.reset()
        TranscriptStub.keepOpen = true
        TranscriptStub.statement = "1/2"
        TranscriptStub.frames = [("", [9])]
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.pointer != nil }
        #expect(surface.pointer != nil, "the statement raised no pointer")
        #expect(surface.transcriptStands == false, "the transcript stood over the pointer card")
        #expect(surface.transcript.isEmpty)
    }

    /// The owner's decision at the review, 8 September 2026: the transcript yields to ANY
    /// standing statement, not only to a pointer. Statement 7 (the system
    /// failing) raises no pointer, and with the transcript standing beside it the statement's
    /// text, the button and the lines did not fit one column at the largest type — so 1d is
    /// always the 1d layout, and the statement's text is what reads in full.
    @Test("the standing transcript yields to a statement that raises no pointer", .fixtureContent)
    func transcriptYieldsToAStatementWithoutAPointer() async throws {
        TranscriptStub.reset()
        TranscriptStub.keepOpen = true
        TranscriptStub.frames = [("Hello.", [1])]
        let scheduler = ManualScheduler()
        let (surface, source) = surface(scheduler: scheduler)
        surface.toggleSession()
        await wait { surface.transcriptStands }
        #expect(surface.transcriptStands, "the transcript never stood, so this test would measure nothing")
        // The transcript stands on the greeting's FIRST frame, while the coach may still be
        // speaking and capture is shut; the member can only be heard once `replyFinished`
        // has reopened the source (its second start). Waited for, not slept for.
        await wait { source.started >= 2 && source.isRunning }
        #expect(source.isRunning, "capture did not reopen after the greeting, so nothing below could be heard")

        // The next turn fires statement 7: no pointer, a statement standing.
        TranscriptStub.statement = "7/1"
        TranscriptStub.frames = [("", [9])]
        source.speaks("something is on my mind")
        source.fallsSilent()
        try scheduler.fire(after: CaptureTiming.standard.silenceClosesCapture)
        try scheduler.fire(after: CaptureTiming.standard.graceBeforeSend)
        await wait { surface.statement != nil }
        #expect(surface.statement != nil, "statement 7 did not render on 1d")
        #expect(surface.pointer == nil, "statement 7 raised a pointer — this test would be the pointer case again")
        #expect(!surface.transcript.isEmpty, "the lines went; the transcript should yield, not empty")
        #expect(surface.transcriptStands == false,
                "the transcript stood beside a statement (the owner's decision at the review, 8 September 2026: it yields to any standing statement)")
    }

    // MARK: - The setting

    /// Read from the server at session start, BEFORE the greeting, so the
    /// toggle never shows a state the server does not hold.
    @Test("the setting is read from the server before the first coach turn")
    func settingIsReadAtSessionStart() async {
        TranscriptStub.reset()
        TranscriptStub.keepOpen = true
        TranscriptStub.frames = [("Hello.", [1])]
        let (surface, _) = surface()
        #expect(surface.transcriptKeepOpen == false, "on before anything was read; the default is off")

        surface.toggleSession()
        await wait { surface.transcriptKeepOpen }
        #expect(surface.transcriptKeepOpen, "the server holds the setting on and the surface did not read it")

        let order = TranscriptStub.requests.map(\.path)
        let read = order.firstIndex { $0.hasSuffix("/v1/settings/transcript") }
        let turn = order.firstIndex { $0.hasSuffix("/v1/turn") }
        #expect(read != nil, "the setting was never read")
        if let read, let turn {
            #expect(read < turn, "the greeting reached the server before the setting was read")
        }
    }

    /// Applies immediately, no save step (UX-DR15); the server is told; only the toggle
    /// changes it — closing the sheet and ending the session do not.
    @Test("the toggle applies at once, writes to the server, and nothing else changes it")
    func toggleWrites() async {
        TranscriptStub.reset()
        TranscriptStub.frames = [("Hello.", [1])]
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.isLive }

        surface.setTranscriptKeepOpen(true)
        #expect(surface.transcriptKeepOpen, "the toggle did not apply immediately")
        await wait { TranscriptStub.requests.contains { $0.method == "POST" && $0.path.hasSuffix("/v1/settings/transcript") } }
        let write = TranscriptStub.requests.last { $0.method == "POST" && $0.path.hasSuffix("/v1/settings/transcript") }
        let body = (try? JSONSerialization.jsonObject(with: write?.body ?? Data())) as? [String: Any] ?? [:]
        #expect(body["transcript_keep_open"] as? Bool == true)
        #expect(body["member_id"] as? String == "dev-member")

        surface.openSettings()
        surface.settingsSheetShowing = false
        #expect(surface.transcriptKeepOpen, "closing the settings sheet flipped the setting")
        surface.toggleSession()
        #expect(surface.transcriptKeepOpen, "ending the session flipped the setting; it stays on until changed")
    }

    /// The session is live while the setting is read, so the member can flip
    /// the toggle inside the read's round trip. The read landing afterwards must not put
    /// the switch back to the server's OLD value — the write has already carried the new
    /// one, and the client would be showing a state the server does not hold. CI's load
    /// opened exactly this window on 13 September 2026 (story 2.1's review commit); this
    /// test holds the read open on purpose instead of waiting for a slow runner.
    @Test("a read that lands after the toggle does not undo it")
    func aLateReadDoesNotUndoTheToggle() async {
        TranscriptStub.reset()
        TranscriptStub.keepOpen = false // what the server held before the member's flip
        TranscriptStub.holdRead = true
        TranscriptStub.frames = [("Hello.", [1])]
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { TranscriptStub.heldRead != nil }
        #expect(TranscriptStub.heldRead != nil, "the read never reached the server")
        #expect(surface.isLive, "the session is live while the setting reads")

        surface.setTranscriptKeepOpen(true)
        #expect(surface.transcriptKeepOpen, "the toggle did not apply immediately")
        await wait { TranscriptStub.requests.contains { $0.method == "POST" && $0.path.hasSuffix("/v1/settings/transcript") } }

        TranscriptStub.releaseRead()
        try? await Task.sleep(for: .milliseconds(300))
        #expect(surface.transcriptKeepOpen, "a read that landed after the toggle put the switch back to the server's old value (the client showed a state the server does not hold)")
        #expect(surface.connectionLost == false, "a late read raised the notice")

        // The read that is stale for the switch is stale for the acknowledged value too:
        // a later refused write reverts to what the WRITE acknowledged (on), not to the
        // read's old value (off).
        TranscriptStub.writeStatus = 500
        surface.setTranscriptKeepOpen(false)
        await wait { surface.connectionLost }
        #expect(surface.transcriptKeepOpen, "a refused write reverted to the stale read's value, not to the acknowledged one")
    }

    /// A refused write puts the toggle back where the server has it and tells the member
    /// with the notice that already exists — never a new string.
    @Test("a refused write reverts the toggle and raises the connection-lost notice")
    func refusedWriteReverts() async {
        TranscriptStub.reset()
        TranscriptStub.writeStatus = 500
        TranscriptStub.frames = [("Hello.", [1])]
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.isLive }

        surface.setTranscriptKeepOpen(true)
        await wait { surface.connectionLost }
        #expect(surface.transcriptKeepOpen == false, "the toggle stayed on after the server refused")
        #expect(surface.connectionLost, "the member was not told")
    }

    /// Two writes inside one round trip (the review of 8 September 2026). Only the LATEST
    /// write may revert the switch or move the notice; an earlier write's late answer is
    /// ignored, whichever way it went — except that a late SUCCESS is still what the server
    /// took, so it is what a failing later write reverts to.
    @Test("an earlier write's late failure neither reverts the switch nor raises the notice")
    func anEarlierWritesLateFailureIsIgnored() async {
        TranscriptStub.reset()
        TranscriptStub.frames = [("Hello.", [1])]
        TranscriptStub.holdWrites = true
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.isLive }

        surface.setTranscriptKeepOpen(true)
        surface.setTranscriptKeepOpen(false)
        #expect(surface.transcriptKeepOpen == false, "the second flip did not apply immediately")
        await wait { TranscriptStub.heldWrites.count == 2 }
        #expect(TranscriptStub.heldWrites.count == 2, "both writes did not reach the server")

        // The first write (on) fails AFTER the second (off) was issued.
        TranscriptStub.release(keepOpen: true, status: 500)
        try? await Task.sleep(for: .milliseconds(200))
        #expect(surface.transcriptKeepOpen == false, "an earlier write's late failure reverted the switch to a value the member had already changed")
        #expect(surface.connectionLost == false, "an earlier write's late failure raised the notice about a request the member has moved past")

        // The latest write succeeds: the switch shows what was last written, and no notice.
        TranscriptStub.release(keepOpen: false, status: 204)
        try? await Task.sleep(for: .milliseconds(200))
        #expect(surface.transcriptKeepOpen == false)
        #expect(surface.connectionLost == false)
    }

    @Test("the latest write's failure reverts to what the server acknowledged, not to the flip before it")
    func theLatestWritesFailureRevertsToTheAcknowledgedValue() async {
        TranscriptStub.reset()
        TranscriptStub.frames = [("Hello.", [1])]
        TranscriptStub.holdWrites = true
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.isLive }

        surface.setTranscriptKeepOpen(true)
        surface.setTranscriptKeepOpen(false)
        await wait { TranscriptStub.heldWrites.count == 2 }
        #expect(TranscriptStub.heldWrites.count == 2, "both writes did not reach the server")

        // The latest write (off) fails first: the server never took it, and it never took
        // the earlier one either yet — so the switch goes back to the value read at session
        // start, off, and the notice rises for the request the member is waiting on.
        TranscriptStub.release(keepOpen: false, status: 500)
        await wait { surface.connectionLost }
        #expect(surface.connectionLost, "the latest write failed and the member was not told")
        #expect(surface.transcriptKeepOpen == false, "the switch reverted to the earlier flip, which the server never acknowledged")

        // The earlier write (on) then succeeds, late: it is not the latest, so it may not
        // clear the notice — but the server now holds ON, and that is what shows.
        TranscriptStub.release(keepOpen: true, status: 204)
        try? await Task.sleep(for: .milliseconds(200))
        #expect(surface.connectionLost, "an earlier write's late success cleared the notice for the latest write's failure")
    }

    /// A build with no server: the default, and nothing claimed.
    @Test("with no server the setting is off and the toggle says so honestly")
    func noServer() async {
        TranscriptStub.reset()
        let (surface, _) = surface(configured: false)
        surface.toggleSession()
        await wait { surface.isLive }
        #expect(surface.transcriptKeepOpen == false)
        surface.setTranscriptKeepOpen(true)
        #expect(surface.transcriptKeepOpen == false, "a toggle with nowhere to write claimed to have applied")
        #expect(surface.connectionLost)
    }

    // MARK: - The VoiceOver pass on 1e

    /// Walked as VoiceOver walks it, in `PermissionSheetVoiceOverTests`' shape, and for the
    /// reason that suite gives: conditional on the accessibility runtime, skipped visibly
    /// when it is absent. What CI keeps guarding meanwhile is the source contract in
    /// `SessionSurfaceContractTests.transcriptAccessibilityWiring`.
    private static let runtimeNote: Comment = "the accessibility runtime is not active on this simulator, so SwiftUI builds no accessibility tree to walk. Enable it with: xcrun simctl spawn <udid> defaults write com.apple.Accessibility ApplicationAccessibilityEnabled -int 1 && xcrun simctl shutdown <udid> && xcrun simctl boot <udid>"

    /// The gear is announced from content, as a button, on the live screen; while the
    /// transcript stands, "hide transcript" takes its place and every line is static text.
    @Test("VoiceOver reads the gear, then 'hide transcript' and the lines once the transcript stands",
          .enabled(if: AccessibilityRuntime.isActive, TranscriptTests.runtimeNote), .fixtureContent)
    func voiceOverReadsTheControlsAndTheLines() async {
        TranscriptStub.reset()
        TranscriptStub.keepOpen = true
        TranscriptStub.frames = [("Hello.", [1])]
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.isLive && surface.transcriptKeepOpen }

        let gear = ContentStore.shared(.sessionSettings)
        let hide = ContentStore.shared(.transcriptHide)

        let before = VoiceOverWalk.walk(SessionView(model: surface))
        #expect(!before.isEmpty, "the walk found nothing: the runtime is reported active, and the surface exposes no elements")
        #expect(before.contains { $0.label == gear && $0.isButton },
                "the gear is not announced as a button saying \"\(gear)\". Found: \(before.map(\.label))")
        #expect(!before.map(\.label).contains(hide), "\"\(hide)\" is announced before the transcript stands")

        await wait { surface.transcriptStands }
        #expect(surface.transcriptStands, "the transcript never stood, so the second walk would repeat the first")

        let standing = VoiceOverWalk.walk(SessionView(model: surface))
        let labels = standing.map(\.label)
        #expect(standing.contains { $0.label == hide && $0.isButton },
                "\"\(hide)\" is not announced as a button while the transcript stands. Found: \(labels)")
        #expect(!labels.contains(gear), "the gear is still announced while \"\(hide)\" has taken its place")
        guard let line = standing.first(where: { $0.label == "Hello." }) else {
            Issue.record("VoiceOver does not reach the standing line. Found: \(labels)")
            return
        }
        #expect(line.isStaticText, "the standing line is not announced as static text")
        #expect(!line.isButton, "the standing line is announced as a button")
    }

    /// The switch: labelled from content, a TOGGLE to VoiceOver with a value for its state
    /// — and, element for element, what the platform's own default-style `Toggle` exposes,
    /// so the token style changed how it looks and nothing about how it is heard. Read from
    /// the tree at the review of 8 September 2026: SwiftUI's `Toggle` supplies the toggle
    /// trait and the "0"/"1" value whatever style draws it, and the platform switch carries
    /// the button trait too, so removing it would have been the divergence (it fired this).
    @Test("VoiceOver reads 'show transcript' as the platform's own switch: a toggle, with a value",
          .enabled(if: AccessibilityRuntime.isActive, TranscriptTests.runtimeNote), .fixtureContent)
    func voiceOverReadsTheSwitchAsAToggle() async {
        TranscriptStub.reset()
        let (surface, _) = surface()
        surface.toggleSession()
        await wait { surface.isLive }

        let label = ContentStore.shared(.transcriptShow)
        let heading = ContentStore.shared(.sessionSettings)
        let elements = VoiceOverWalk.walk(SettingsSheet(model: surface))
        let labels = elements.map(\.label)
        guard let headingAt = labels.firstIndex(of: heading),
              let switchAt = labels.firstIndex(of: label) else {
            Issue.record("VoiceOver does not reach every part of the settings sheet. Found: \(labels)")
            return
        }
        #expect(elements[headingAt].isHeader, "the sheet's heading is not announced as a heading")
        #expect(headingAt < switchAt, "the switch is read before the heading that names the sheet")
        #expect(elements[switchAt].isToggle,
                "\"\(label)\" is not announced as a toggle — a member with their eyes shut hears a button with no state (NFR-14, UX-DR31)")
        #expect(elements[switchAt].value != nil,
                "\"\(label)\" announces no value, so its state cannot be heard")

        // The platform's own switch, same label, same state: the token style must leave
        // the announcement exactly as it would have been.
        let platform = VoiceOverWalk.walk(Toggle(isOn: .constant(surface.transcriptKeepOpen)) { Text(verbatim: label) })
        guard let own = platform.first(where: { $0.label == label }) else {
            Issue.record("the platform's own Toggle exposed nothing to compare against. Found: \(platform.map(\.label))")
            return
        }
        #expect(elements[switchAt].traits == own.traits,
                "\"\(label)\" is heard differently from the platform's own switch: traits \(elements[switchAt].traits.rawValue) against \(own.traits.rawValue)")
        #expect(elements[switchAt].value == own.value,
                "\"\(label)\" announces \(elements[switchAt].value ?? "no value") where the platform's own switch announces \(own.value ?? "no value")")
    }

}
