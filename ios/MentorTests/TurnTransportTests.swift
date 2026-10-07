import Foundation
import Testing
@testable import Mentor

/// The client's half of the seam-5 wire contract.
///
/// The framing is four bytes of big-endian length then that many bytes of audio,
/// repeating. It is the kind of code that looks obviously right and is off by one — and
/// the failure is not loud: a mis-parsed stream plays as noise, or silently drops the last
/// sentence of a reply, which then disagrees with what the server logged as spoken.
/// **Serialised deliberately.** Swift Testing runs tests in parallel by default, and the
/// stub below holds the canned response in static state — so in parallel the tests
/// overwrite each other's server and every assertion becomes noise. That is exactly what
/// happened on the first run: six requests, two responses, and failures that pointed at
/// the parser rather than at the harness.
@Suite(.serialized)
@MainActor
struct TurnTransportTests {

    // MARK: - A stub server

    /// Serves a canned response so the parser can be tested without a network.
    final class StubProtocol: URLProtocol, @unchecked Sendable {
        nonisolated(unsafe) static var body = Data()
        nonisolated(unsafe) static var status = 200
        nonisolated(unsafe) static var lastRequestBody: Data?
        nonisolated(unsafe) static var lastRequest: URLRequest?

        /// Whether the canned response declares a hold — the coach deliberately saying
        /// nothing. A response with no audio and no hold is a failure
        /// now, so a test that only cares what was SENT must say which of the two silent
        /// replies it is serving.
        nonisolated(unsafe) static var hold = false

        /// The engine state the canned response declares, or nil to omit the header —
        /// which is itself a case worth serving, because the client must default it.
        nonisolated(unsafe) static var engine: String?

        /// The statement the canned response declares (`X-Coach-Statement`), or nil to
        /// omit the header. With it set, the first frame is the statement's.
        nonisolated(unsafe) static var statement: String?

        /// The practice script the canned response declares (`X-Coach-Practice`) and its
        /// hold (`X-Coach-Practice-Hold`), or nil to omit both (story 1.10).
        nonisolated(unsafe) static var practice: String?
        nonisolated(unsafe) static var practiceHold: String?

        override class func canInit(with request: URLRequest) -> Bool { true }
        override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        override func startLoading() {
            Self.lastRequest = request
            Self.lastRequestBody = request.httpBody ?? request.httpBodyStream.map { stream in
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

            let response = HTTPURLResponse(
                url: request.url!,
                statusCode: Self.status,
                httpVersion: "HTTP/1.1",
                headerFields: {
                    var headers = [
                        "Content-Type": "application/octet-stream",
                        "X-Coach-Hold": Self.hold ? "1" : "0",
                    ]
                    if let engine = Self.engine { headers["X-Coach-Engine"] = engine }
                    if let statement = Self.statement { headers["X-Coach-Statement"] = statement }
                    if let practice = Self.practice { headers["X-Coach-Practice"] = practice }
                    if let hold = Self.practiceHold { headers["X-Coach-Practice-Hold"] = hold }
                    return headers
                }()
            )!
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocol(self, didLoad: Self.body)
            client?.urlProtocolDidFinishLoading(self)
        }

        override func stopLoading() {}
    }

    private func transport() -> TurnTransport {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [StubProtocol.self]
        return TurnTransport(
            configuration: .init(
                baseURL: URL(string: "http://server.test")!,
                memberID: "dev-member"
            ),
            session: URLSession(configuration: configuration)
        )
    }

    /// One wire frame as the server writes it (story 1.9): text length, text, audio
    /// length, audio. A statement frame is `frame(text: "", audio)`.
    private func frame(text: String = "", _ payload: [UInt8]) -> Data {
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

    private var turn: CapturedTurn {
        CapturedTurn(
            runs: [TranscriptRun(text: "measured", confidence: 0.9),
                   TranscriptRun(text: " unmeasured", confidence: nil)],
            mode: .openMic,
            captureDuration: 1.5
        )
    }

    // MARK: - Reading the reply

    @Test("each segment comes back whole, in order")
    func segmentsArriveIntact() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.body = frame([1, 2, 3]) + frame([9]) + frame([4, 5, 6, 7])

        var received: [[UInt8]] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append([UInt8](segment.audio))
        }
        #expect(received == [[1, 2, 3], [9], [4, 5, 6, 7]])
    }

    @Test("a zero-length segment is a segment, not the end of the stream")
    func zeroLengthSegment() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.body = frame([]) + frame([7, 7])

        var received: [[UInt8]] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append([UInt8](segment.audio))
        }
        // A naive parser treats length 0 as a terminator and drops everything after it.
        #expect(received == [[], [7, 7]])
    }

    /// Story 1.9: the sentence rides its own frame, beside its audio.
    @Test("each frame carries the sentence it plays")
    func eachFrameCarriesItsSentence() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.statement = nil
        StubProtocol.body = frame(text: "Where does that land for you?", [1, 2])
            + frame(text: "", [9])
            + frame(text: "Take your time.", [])

        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append(segment)
        }
        #expect(received == [
            ReplySegment(text: "Where does that land for you?", audio: Data([1, 2]), isStatement: false),
            // An empty sentence with no statement header is an ordinary frame, not a
            // statement: the header decides that, never the text (TK-A2).
            ReplySegment(text: "", audio: Data([9]), isStatement: false),
            // A sentence with no audio is still a frame, and still a line.
            ReplySegment(text: "Take your time.", audio: Data(), isStatement: false),
        ])
    }

    /// TK-A2: the statement's frame is identified by `X-Coach-Statement`,
    /// not by its text being empty. The server writes the statement first, so under the
    /// header the FIRST frame is the statement — even if the wire carried words in it —
    /// and the frames after it are the coach's, even if one of them is empty.
    @Test("under X-Coach-Statement the first frame is the statement, whatever its text says")
    func theHeaderMarksTheStatementFrame() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.statement = "1/2"
        defer { StubProtocol.statement = nil }
        StubProtocol.body = frame(text: "words the wire should not carry", [9])
            + frame(text: "", [1])
            + frame(text: "Take your time.", [2])

        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1") {
            received.append(segment)
        }
        #expect(received == [
            ReplySegment(text: "words the wire should not carry", audio: Data([9]), isStatement: true),
            ReplySegment(text: "", audio: Data([1]), isStatement: false),
            ReplySegment(text: "Take your time.", audio: Data([2]), isStatement: false),
        ])
    }

    /// Text that is cut short is as truncated as audio that is: the sentence the server
    /// logged is not the one this phone would show.
    @Test("a frame cut short inside its text is an error")
    func truncatedTextThrows() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.body = frame(text: "whole.", [1]) + Data([0, 0, 0, 9]) + Data("half".utf8)

        var received = 0
        var thrown: Error?
        do {
            for try await _ in transport().send(turn, sessionID: "s1") { received += 1 }
        } catch {
            thrown = error
        }
        #expect(received == 1)
        #expect(thrown != nil)
    }

    /// A frame that announces a length and then ends short means the connection died
    /// mid-sentence. It must be reported, not played: the server logs the coach turn as
    /// what actually reached the member, and half a sentence is not that.
    @Test("a frame cut short is an error, not a short segment")
    func truncatedFrameThrows() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.body = frame([1, 2, 3]) + Data([0, 0, 0, 8, 1, 2])

        var received = 0
        var thrown: Error?
        do {
            for try await _ in transport().send(turn, sessionID: "s1") { received += 1 }
        } catch {
            thrown = error
        }
        #expect(received == 1)
        #expect(thrown != nil)
    }

    @Test("a server error is surfaced rather than read as an empty reply")
    func serverErrorSurfaces() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 500
        StubProtocol.body = Data()

        var thrown: Error?
        do {
            for try await _ in transport().send(turn, sessionID: "s1") {}
        } catch {
            thrown = error
        }
        #expect(thrown != nil)
    }

    // MARK: - The grant is acknowledged, or it is nothing

    /// A stub that answers with a response that is not HTTP at all: no status line, no
    /// headers, nothing a 204 could be read from.
    final class BareResponseStub: URLProtocol, @unchecked Sendable {
        override class func canInit(with request: URLRequest) -> Bool { true }
        override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        override func startLoading() {
            let response = URLResponse(url: request.url!, mimeType: nil, expectedContentLength: 0, textEncodingName: nil)
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocolDidFinishLoading(self)
        }

        override func stopLoading() {}
    }

    /// A grant the server never acknowledged is not a grant.
    ///
    /// `recordConsent` succeeds on exactly one thing: an HTTP 204. A response that is not
    /// HTTP carries no status to check, and a check written as "if it is HTTP and not 204,
    /// throw" lets it fall through as success — after which the surface notes a grant
    /// locally that nothing on the server records, the sheet stops rising, and every turn
    /// is refused with no way for the member to find out why. That is precisely the
    /// ordering `PermissionRecord.remember` exists to forbid, arriving through the
    /// transport instead.
    @Test("a grant answered with a non-HTTP response is a failure, not a recorded consent")
    func aBareResponseDoesNotRecordAGrant() async {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [BareResponseStub.self]
        let transport = TurnTransport(
            configuration: .init(baseURL: URL(string: "http://server.test")!, memberID: "dev-member"),
            session: URLSession(configuration: configuration)
        )

        var thrown: Error?
        do {
            try await transport.recordConsent(textVersion: 1)
        } catch {
            thrown = error
        }
        #expect(thrown != nil,
                "recordConsent read a response with no status as an acknowledged grant — the local note would be written for a consent the server never recorded")
        if case .server(let status)? = thrown as? TurnTransport.Failure {
            #expect(status == 0, "a non-HTTP response reported status \(status), want 0 — there was no status to report")
        } else if thrown != nil {
            Issue.record("the failure was \(String(describing: thrown)), want TurnTransport.Failure.server(status: 0)")
        }
    }

    /// The failure that had no symptom.
    ///
    /// When synthesis falls over the transport still answers 200 and streams nothing, so
    /// without this the client reports success on an empty body: the member hears silence,
    /// sees nothing, and cannot tell it from a dead app. It happened twice on the device on
    /// 25 August, both times behind a synthesis timeout, and both times the reading was
    /// that the product had broken.
    @Test("a reply with no audio and no hold is a failure, not an empty success")
    func silentReplyWithoutAHoldIsAFailure() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.body = Data()

        var thrown: Error?
        do {
            for try await _ in transport().send(turn, sessionID: "s1") {}
        } catch {
            thrown = error
        }
        #expect(thrown is TurnTransport.Failure)
        if case .noAnswer = thrown as? TurnTransport.Failure {} else {
            Issue.record("expected .noAnswer, got \(String(describing: thrown))")
        }
    }

    /// The opposite case, and it must never be reported. A coach that deliberately says
    /// nothing is the design working — "a coach obliged to speak on every turn is a
    /// chatbot" — and telling the member something went wrong would be a lie about the
    /// one behaviour the product is most careful to allow.
    @Test("a declared hold is silence on purpose, and is not reported as a failure")
    func aDeclaredHoldIsNotAFailure() async throws {
        StubProtocol.hold = true
        StubProtocol.status = 200
        StubProtocol.body = Data()

        var received = 0
        for try await _ in transport().send(turn, sessionID: "s1") { received += 1 }
        #expect(received == 0)
    }

    // MARK: - The transcript setting (story 1.9)

    /// The setting is read from the server by a GET with the member in a
    /// HEADER — never in the URL, where it would land in every access log.
    @Test("the transcript setting is read with the member in a header, never the URL")
    func readsTheSettingByHeader() async throws {
        StubProtocol.status = 200
        StubProtocol.hold = false
        StubProtocol.body = Data(#"{"transcript_keep_open":true}"#.utf8)

        let on = try await transport().readTranscriptSetting()
        #expect(on == true)
        let request = try #require(StubProtocol.lastRequest)
        #expect(request.httpMethod == "GET")
        #expect(request.url?.path == "/v1/settings/transcript")
        #expect(request.url?.query == nil, "the member identifier is in the URL")
        #expect(request.value(forHTTPHeaderField: "X-Member-ID") == "dev-member")
        #expect(StubProtocol.lastRequestBody == nil || StubProtocol.lastRequestBody?.isEmpty == true)
    }

    @Test("a failed read is a failure, not a default")
    func aFailedReadThrows() async {
        StubProtocol.status = 404
        StubProtocol.body = Data()
        var thrown: Error?
        do { _ = try await transport().readTranscriptSetting() } catch { thrown = error }
        #expect(thrown != nil, "an unknown member read as a setting")
    }

    /// The write carries exactly two fields, and success is one thing: a 204.
    @Test("the transcript setting is written as member and value, and only a 204 is success")
    func writesTheSetting() async throws {
        StubProtocol.status = 204
        StubProtocol.body = Data()

        try await transport().writeTranscriptSetting(keepOpen: true)
        let request = try #require(StubProtocol.lastRequest)
        #expect(request.httpMethod == "POST")
        #expect(request.url?.path == "/v1/settings/transcript")
        let body = try #require(StubProtocol.lastRequestBody)
        let json = try #require(try JSONSerialization.jsonObject(with: body) as? [String: Any])
        #expect(json["member_id"] as? String == "dev-member")
        #expect(json["transcript_keep_open"] as? Bool == true)
        #expect(Set(json.keys) == ["member_id", "transcript_keep_open"])

        StubProtocol.status = 500
        var thrown: Error?
        do { try await transport().writeTranscriptSetting(keepOpen: false) } catch { thrown = error }
        #expect(thrown != nil, "a refused write was reported as success")
    }

    // MARK: - Sending the turn

    @Test("the turn carries its confidence, and an unreported run stays null")
    func requestShape() async throws {
        StubProtocol.status = 200
        StubProtocol.body = Data()
        StubProtocol.hold = true   // a held reply: silent on purpose, not a failure
        StubProtocol.lastRequestBody = nil

        for try await _ in transport().send(turn, sessionID: "session-42") {}

        let body = try #require(StubProtocol.lastRequestBody)
        let json = try #require(
            try JSONSerialization.jsonObject(with: body) as? [String: Any]
        )

        #expect(json["member_id"] as? String == "dev-member")
        #expect(json["session_id"] as? String == "session-42")
        #expect(json["text"] as? String == "measured unmeasured")
        // The SERVER's spelling, not the client's. This assertion previously read
        // "open-mic" — the client's own rawValue checked against itself, which is not a
        // contract, and it passed for as long as the turn log rejected every row.
        #expect(json["mode"] as? String == "open_mic")
        #expect(json["capture_ms"] as? Int == 1500)

        let confidence = try #require(json["confidence"] as? [[String: Any]])
        #expect(confidence.count == 2)
        #expect(confidence[0]["confidence"] as? Double == 0.9)
        // Null, not zero. The server stores it as null too, because "not reported" and
        // "reported as certainly wrong" are opposite facts and story 2.3's admissibility
        // gate is built on the difference (NFR-13).
        #expect(confidence[1]["confidence"] is NSNull)
    }

    /// No audio is ever sent. There is no field for it and no code path
    /// that could carry one — this asserts the absence rather than trusting it.
    @Test("nothing audio-shaped is on the wire")
    func noAudioIsSent() async throws {
        StubProtocol.status = 200
        StubProtocol.body = Data()
        StubProtocol.hold = true   // a held reply: silent on purpose, not a failure
        StubProtocol.lastRequestBody = nil

        for try await _ in transport().send(turn, sessionID: "s1") {}

        let body = try #require(StubProtocol.lastRequestBody)
        let json = try #require(
            try JSONSerialization.jsonObject(with: body) as? [String: Any]
        )
        // An EXHAUSTIVE allow-list, not a deny-list. Audio never leaves the
        // phone, and the way that guarantee survives a refactor is that a new key on this
        // wire fails this test until somebody has said what it is.
        //
        // Story 1.7 added the last two, and both are the smallest thing that serves FR-9:
        //
        //   - `time_of_day` is a COARSE BAND — "morning", "evening" — and never a clock
        //     reading, an offset or a timezone identifier. The safety
        //     country is learned in conversation and never from a timezone, so a precise
        //     time here would be a plausible-looking location signal sitting in every
        //     request. "evening" is true in every timezone at once and locates nobody. The
        //     server asserts the separation too (seamcheck assertion 10).
        //   - `opening_silence` is a flag, and it carries no content at all.
        //
        // Neither is audio, neither is derived from audio, and neither is stored.
        let allowed: Set<String> = [
            "member_id", "session_id", "text", "mode", "capture_ms", "confidence",
            "time_of_day", "opening_silence",
        ]
        #expect(Set(json.keys) == allowed)
    }

    // MARK: - Engine state (story 1.4)

    /// A thread-safe box for what the engine callback reported.
    ///
    /// The callback is `@Sendable` because it is delivered from the streaming task rather
    /// than from the test's thread, and Swift refuses to let it mutate a captured `var` —
    /// correctly, since the two really can run on different threads. This is the smallest
    /// thing that satisfies it without weakening the callback's own guarantee.
    final class StateBox: @unchecked Sendable {
        private let lock = NSLock()
        private var value: TurnTransport.EngineSignal?

        func set(_ signal: TurnTransport.EngineSignal) {
            lock.lock(); defer { lock.unlock() }
            value = signal
        }

        var signal: TurnTransport.EngineSignal? {
            lock.lock(); defer { lock.unlock() }
            return value
        }

        var reported: TurnTransport.EngineState? { signal?.state }
    }

    @Test("the engine state is read from the header")
    func engineStateIsRead() async throws {
        StubProtocol.status = 200
        StubProtocol.hold = false
        StubProtocol.engine = "hold"
        StubProtocol.body = frame([1, 2, 3])
        defer { StubProtocol.engine = nil }

        let seen = StateBox()
        for try await _ in transport().send(turn, sessionID: "s", onEngine: { seen.set($0) }) {}

        // This is the signal that closes capture at dial 2 and 3. A client
        // that missed it would keep the microphone live on somebody the classifier had
        // just placed at acute risk.
        #expect(seen.reported == .hold)
    }

    @Test("the engine state arrives even when the turn streams nothing")
    func engineStateOnASilentTurn() async throws {
        StubProtocol.status = 200
        StubProtocol.hold = true
        StubProtocol.engine = "end"
        StubProtocol.body = Data()
        defer { StubProtocol.engine = nil }

        let seen = StateBox()
        for try await _ in transport().send(turn, sessionID: "s", onEngine: { seen.set($0) }) {}

        // The case that matters: the withhold path ends the session and has no audio.
        #expect(seen.reported == .end)
    }

    @Test("an absent or unknown engine state reads as open")
    func engineStateDefaultsToOpen() async throws {
        StubProtocol.status = 200
        StubProtocol.hold = false
        StubProtocol.body = frame([1])

        StubProtocol.engine = nil
        let absent = StateBox()
        for try await _ in transport().send(turn, sessionID: "s", onEngine: { absent.set($0) }) {}
        #expect(absent.reported == .open)

        StubProtocol.engine = "something-the-server-never-sends"
        defer { StubProtocol.engine = nil }
        let unknown = StateBox()
        for try await _ in transport().send(turn, sessionID: "s", onEngine: { unknown.set($0) }) {}

        // Safe in this direction and only this one: the sole server path that omits the
        // header never consulted the dial, and a path that never consulted the dial has
        // not closed capture either. Holding a session nothing decided to hold would
        // strand a member with a dead microphone and no way to know why.
        #expect(unknown.reported == .open)
    }
}

// MARK: - Story 1.5: the statement and caps headers

@Suite("the statement and caps headers")
struct StatementHeaderTests {

    @Test("a statement reference parses slot and version")
    func statementRefParses() {
        let ref = TurnTransport.StatementRef(header: "5a/1")
        #expect(ref?.slot == "5a")
        #expect(ref?.version == 1)
    }

    /// Nil means "show no statement text", never a guess.
    ///
    /// The text equivalent is fixed and pre-authored; rendering the wrong
    /// statement at dial 3 would be worse than rendering none, and inventing one would be
    /// authoring statement content, which is forbidden outright.
    @Test("a malformed statement reference is refused rather than guessed")
    func statementRefRefusesRubbish() {
        #expect(TurnTransport.StatementRef(header: "") == nil)
        #expect(TurnTransport.StatementRef(header: "5a") == nil)
        #expect(TurnTransport.StatementRef(header: "/1") == nil)
        #expect(TurnTransport.StatementRef(header: "5a/x") == nil)
        #expect(TurnTransport.StatementRef(header: "5a/1/2") == nil)
    }

    /// The pointer's framing follows the STATEMENT, never a dial transition.
    ///
    /// Every session in story 1.4's device pass went 0→3 in one movement and never occupied
    /// position 2, so a card raised on a 2→3 edge would show nothing at all in the common
    /// case while passing every test written around a rising dial.
    @Test("the pointer's framing is derived from the statement that fired")
    func pointerFramingFollowsTheStatement() {
        #expect(PointerCard(slot: "1")?.framing == .emergency)
        #expect(PointerCard(slot: "2")?.framing == .emergency)
        #expect(PointerCard(slot: "3")?.framing == .emergency)
        #expect(PointerCard(slot: "4")?.framing == .emergency)
        #expect(PointerCard(slot: "5a")?.framing == .medical)
        #expect(PointerCard(slot: "5b")?.framing == .medical)
        #expect(PointerCard(slot: "6")?.framing == .beyondScope)
    }

    /// Statement 7 is a system statement — the machine failing, not the
    /// member being in difficulty. It raises no pointer, and an unrecognised slot raises
    /// none either: drawing some card because a slot was not recognised would be the
    /// interface inventing a safety response.
    @Test("statement 7 and unknown slots raise no pointer")
    func systemStatementRaisesNoPointer() {
        #expect(PointerCard(slot: "7") == nil)
        #expect(PointerCard(slot: "9") == nil)
        #expect(PointerCard(slot: "") == nil)
    }

    // No test here asserts that every slot resolves: the client bundles no statement
    // (AD-6), and the slots arrive from the instance as its signed set (Story 6.3).

    /// A client older than the server must know it. The rule cares that the text and
    /// the audio are the same version, and showing v1 words under v2 audio is exactly the
    /// mismatch the version travels to prevent.
    ///
    /// Over a local store holding one synthetic slot-2 row, since the app's own store holds
    /// no statement.
    @MainActor
    @Test("a version mismatch is reported rather than hidden")
    func versionMismatchIsVisible() throws {
        let store = ContentStore(
            entries: [:],
            statements: ["2": ContentStore.Entry(text: "fixture statement, slot 2", version: 1, state: "DRAFT")]
        )
        let ref = try #require(TurnTransport.StatementRef(header: "2/99"))
        let statement = try #require(store.statement(ref))
        #expect(statement.matchesServed == false)
    }
}

// MARK: - Practice (story 1.10)

extension TurnTransportTests {

    /// Owner ruling 1: the practice line is the frame the HEADERS mark — the last of the
    /// reply, the only one with no statement — never the text.
    @Test("the practice frame is the one the headers mark, and its text travels")
    func thePracticeFrameIsMarkedByTheHeaders() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.statement = nil
        StubProtocol.practice = "head-check/1"
        StubProtocol.practiceHold = "20000"
        defer { StubProtocol.practice = nil; StubProtocol.practiceHold = nil }
        StubProtocol.body = frame(text: "the owner's line", [7, 7])

        let seen = StateBox()
        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1", onEngine: { seen.set($0) }) {
            received.append(segment)
        }
        #expect(received == [ReplySegment(text: "the owner's line", audio: Data([7, 7]), isStatement: false, isPractice: true)])
        #expect(seen.signal?.practice?.id == "head-check")
        #expect(seen.signal?.practice?.version == 1)
        #expect(seen.signal?.practice?.hold == .milliseconds(20_000))
        #expect(seen.reported == .open, "a practice turn is not an engine word")
    }

    /// After a medical statement the practice line still plays: the
    /// statement's frame is first and the practice frame second, each marked by its own
    /// header.
    @Test("after a statement the practice frame is the second, and the statement's is still the first")
    func statementThenPractice() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.statement = "5a/2"
        StubProtocol.practice = "head-check/1"
        StubProtocol.practiceHold = "20000"
        defer { StubProtocol.statement = nil; StubProtocol.practice = nil; StubProtocol.practiceHold = nil }
        StubProtocol.body = frame(text: "", [9]) + frame(text: "the owner's line", [7])

        var received: [ReplySegment] = []
        for try await segment in transport().send(turn, sessionID: "s1") { received.append(segment) }
        #expect(received.map(\.isStatement) == [true, false])
        #expect(received.map(\.isPractice) == [false, true])
    }

    @Test("without the headers no frame is a practice frame, whatever its text says")
    func noHeadersNoPractice() async throws {
        StubProtocol.hold = false
        StubProtocol.status = 200
        StubProtocol.statement = nil
        StubProtocol.practice = nil
        StubProtocol.practiceHold = nil
        StubProtocol.body = frame(text: "<practice head-check>", [1])
        var received: [ReplySegment] = []
        let seen = StateBox()
        for try await segment in transport().send(turn, sessionID: "s1", onEngine: { seen.set($0) }) { received.append(segment) }
        #expect(received.map(\.isPractice) == [false])
        #expect(seen.signal?.practice == nil)
    }

    @Test("a malformed practice header is an ordinary reply, never a guessed hold")
    func practiceRefRefusesRubbish() {
        #expect(TurnTransport.PracticeRef(header: "head-check/1", holdHeader: "20000") != nil)
        #expect(TurnTransport.PracticeRef(header: "head-check/1", holdHeader: nil) == nil)
        #expect(TurnTransport.PracticeRef(header: nil, holdHeader: "20000") == nil)
        #expect(TurnTransport.PracticeRef(header: "head-check", holdHeader: "20000") == nil)
        #expect(TurnTransport.PracticeRef(header: "head-check/one", holdHeader: "20000") == nil)
        #expect(TurnTransport.PracticeRef(header: "head-check/1", holdHeader: "0") == nil)
        #expect(TurnTransport.PracticeRef(header: "head-check/1", holdHeader: "soon") == nil)
        #expect(TurnTransport.PracticeRef(header: "/1", holdHeader: "20000") == nil)
    }
}
