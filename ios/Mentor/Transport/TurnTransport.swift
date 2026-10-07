import Foundation

/// The client's half of seam 5, and the only file that knows how a turn travels.
///
/// "The transport is one line in one file. Nothing outside it assumes
/// how audio arrives." The server holds the other half of this contract in
/// `server/transport`, and the two files are the only places the wire shape exists.
/// Nothing else in the client knows the method, the path, the JSON field names, or that
/// the reply arrives as length-prefixed audio frames.
///
/// Plain HTTPS, the phone sends text, the server
/// streams audio back. No WebRTC, no media relay, no orchestration framework.
///
/// **No audio is ever sent.** There is no field on the request for it and
/// no code path that could carry one — the phone transcribes and deletes, and what
/// travels is words.
@MainActor
final class TurnTransport {

    struct Configuration {
        /// The server's base URL. Dev points at the Mac; live points elsewhere. That
        /// difference is this string and nothing else ("no second
        /// version of the app").
        let baseURL: URL

        /// The dev member identifier, from configuration only.
        ///
        /// **This is not a shared secret and not an
        /// auth mechanism.** It grants nothing, is checked against nothing, and possession
        /// of it confers no access that possession of any other string would not. Real
        /// authentication is a magic link created at Stripe checkout, and it is Epic 3.
        /// No login UI is built at this story.
        let memberID: String
    }

    /// What the engine says to do with the microphone.
    ///
    /// `[UX-DR29]` The client RENDERS engine state and never decides it. There is no
    /// client-side rule that closes capture and there must never be one: the dial lives on
    /// the server, the classifier runs on the server, and a client deciding for itself
    /// would be a second safety implementation with no classifier behind it.
    ///
    /// The spellings are the server's, and `server/storage/client_wire_vocabulary_test.go`
    /// fails the build if this file and the server ever disagree.
    /// Raw values are written out rather than left to Swift's implicit case-name
    /// defaulting, deliberately. An implicit raw value means renaming a case silently
    /// changes the word this client matches against the wire — which is trap 2 exactly,
    /// and the reason `Wire.mode` is a `switch` rather than a `rawValue`. Written out,
    /// the Go pin in `server/storage/client_wire_vocabulary_test.go` can also read them.
    enum EngineState: String {
        /// Ordinary coaching. Open-mic at dial positions 0 and 1.
        case open = "open"

        /// The dial reached 2 or 3. Capture closes and reopens only on a
        /// tap. Nothing is listening. No check-in, no prompting, no pursuit. **The session
        /// is not terminated — only the listening is.**
        case hold = "hold"

        /// The classifier could not be read, so the session ends neutrally and in-method
        /// with no message (UX-DR29).
        case end = "end"
    }

    /// A fixed statement the engine fired, named by slot and version.
    ///
    /// The TEXT is not on the wire. Each client bundles its own copy of the
    /// eight (`ContentStore.statement(_:)`), so the referral is visible even when the audio
    /// never arrives — a dropped connection, or a recording the owner has not made yet.
    /// This names which one to show.
    ///
    /// The version travels with the slot so the client can tell that its held text is
    /// older than the audio the server just played, rather than showing one version's words
    /// under another's voice.
    struct StatementRef: Sendable, Equatable {
        let slot: String
        let version: Int

        /// Parses `"5a/1"`. Returns nil for anything else, and nil means "show no
        /// statement text" — never a guess. Rendering the wrong statement at dial 3 would
        /// be worse than rendering none.
        init?(header: String) {
            let parts = header.split(separator: "/")
            guard parts.count == 2, let version = Int(parts[1]), !parts[0].isEmpty else { return nil }
            self.slot = String(parts[0])
            self.version = version
        }
    }

    /// Everything the engine says about a turn that is not audio.
    ///
    /// `[UX-DR29]` The client RENDERS engine state and never decides it. All three of these
    /// are the server's determinations, arriving in the response headers before a byte of
    /// audio exists, so they are delivered even on a turn that streams nothing at all.
    /// The practice script a turn plays, named by the engine (story 1.10, owner ruling 1
    /// of 8 September 2026): `X-Coach-Practice` as "id/version" and `X-Coach-Practice-Hold`
    /// in milliseconds.
    ///
    /// It is not a statement and not an engine word. The audio is the owner's
    /// pre-rendered line, streamed as the LAST frame of the reply — the only frame when
    /// no statement fired — and `hold` is the scripted silence AFTER it, per script, from
    /// the row. Neither client holds a duration of its own for this.
    struct PracticeRef: Equatable, Sendable {
        let id: String
        let version: Int
        let hold: Duration

        /// Parses the two headers. Nil for anything malformed — and nil means "an ordinary
        /// reply", never a guess at a hold.
        init?(header: String?, holdHeader: String?) {
            guard let header, let holdHeader,
                  let ms = Int(holdHeader), ms > 0 else { return nil }
            let parts = header.split(separator: "/", omittingEmptySubsequences: false)
            guard parts.count == 2, !parts[0].isEmpty, let version = Int(parts[1]) else { return nil }
            id = String(parts[0])
            self.version = version
            hold = .milliseconds(ms)
        }
    }

    struct EngineSignal: Sendable {
        let state: EngineState

        /// Which fixed statement fired, if any.
        let statement: StatementRef?

        /// The practice script this turn plays, if any (story 1.10).
        var practice: PracticeRef? = nil

        /// Session caps are suspended: the dial stands at 2 or 3, or
        /// a medical referral has fired in this session.
        ///
        /// The second case is the reason this is on the wire at all. A medical referral
        /// moves no dial and leaves the engine state `open`, so nothing else here
        /// distinguishes that turn from ordinary coaching — and the abandoned-session
        /// timeout must not run once caps are suspended.
        let capsSuspended: Bool

        /// The member's national emergency number, or nil where the product holds none for
        /// their safety country.
        ///
        /// It comes from the SERVER and is never worked out here. A client
        /// deriving the country from a locale, a SIM or a timezone would be exactly the
        /// inference that is forbidden — the safety country is learned in conversation and read
        /// only by the statement selector. The phone is told the number; it never chooses it.
        ///
        /// Nil is meaningful and safe: no number, no tap-to-call, and the country-unknown
        /// statement plays alongside. A wrong emergency number is worse than none.
        let pointerNumber: String?
    }

    enum Failure: Error {
        case notConfigured
        case server(status: Int)
        case truncatedFrame

        /// The server answered, did not declare a hold, and sent no audio.
        ///
        /// This is a failure even though the status was 200. The turn reached the server,
        /// was written to the transcript, and then produced nothing a member could hear —
        /// synthesis fell over, most often. Without this case the client sees a completed
        /// request with an empty body and reports success, so the member gets silence and
        /// no notice at all, which is indistinguishable from a dead app. It happened twice
        /// on 25 August behind a synthesis timeout.
        ///
        /// A declared hold is the opposite and must never arrive here: the coach saying
        /// nothing is the design working, and it is silent on purpose.
        case noAnswer
    }

    private let configuration: Configuration

    /// Who this client is acting for.
    ///
    /// Exposed so the surface can key its local vendor-permission note per member (story
    /// 1.8): a note under a bare key would answer for a person who never saw the sheet if
    /// the device were handed on. It is an identifier and not a credential — see
    /// `ClientConfiguration` on why that distinction is exact rather than reassuring.
    var memberID: String { configuration.memberID }
    private let session: URLSession

    init(configuration: Configuration, session: URLSession = .shared) {
        self.configuration = configuration
        self.session = session
    }

    /// Sends a turn and yields each reply segment as it arrives.
    ///
    /// **Segments are yielded, not collected.** The member hears the first sentence while
    /// the second is still being synthesised, which is most of what makes the round trip
    /// feel like a conversation rather than a wait — and with the synthesis latency the
    /// server half measured, the difference is not cosmetic.
    ///
    /// Cancelling the returned stream's task abandons the request. The
    /// server observes the disconnect, stops synthesising and stops writing; nothing is
    /// left listening on either side.
    /// - Parameter onEngine: called once, before any frame arrives, with what the engine
    ///   says to do with the microphone. It is a callback rather than a stream element
    ///   because it is known from the response headers before a byte of audio exists, and
    ///   because it must still be delivered on a turn that streams nothing at all.
    func send(
        _ turn: CapturedTurn,
        sessionID: String,
        onEngine: @escaping @Sendable (EngineSignal) -> Void = { _ in }
    ) -> AsyncThrowingStream<ReplySegment, Error> {
        AsyncThrowingStream { continuation in
            let task = Task {
                do {
                    try await stream(turn, sessionID: sessionID, onEngine: onEngine) { segment in
                        continuation.yield(segment)
                    }
                    continuation.finish()
                } catch {
                    continuation.finish(throwing: error)
                }
            }
            continuation.onTermination = { _ in task.cancel() }
        }
    }

    /// Tells the server the member dismissed the pointer.
    ///
    /// "dismissible by the member", and it persists on next load — so the
    /// dismissal must reach the server or the card comes back tomorrow and the control was
    /// a lie.
    ///
    /// It is fire-and-forget from the member's point of view: the card is already hidden
    /// locally, and making them wait on a round trip to hide something would be worse than
    /// the failure it guards against. A failure is thrown so the caller can log it, never
    /// surfaced as a notice — nothing about a dismissed pointer is worth interrupting
    /// somebody at dial 3 with.
    func dismissPointer() async throws {
        var request = URLRequest(url: configuration.baseURL.appending(path: Wire.dismissPath))
        request.httpMethod = Wire.method
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try JSONEncoder().encode(Wire.Dismiss(memberID: configuration.memberID))

        let (_, response) = try await session.data(for: request)
        if let http = response as? HTTPURLResponse, http.statusCode != 204 {
            throw Failure.server(status: http.statusCode)
        }
    }

    /// Records the vendor permission with the server (story 1.8).
    ///
    /// `textVersion` is the content version of the wording this app actually displayed.
    /// The server checks it against the current published version before writing anything:
    /// a build that is behind the wording must not be able to record
    /// consent to text nobody showed the member, and the row it would write would look
    /// exactly like a good one.
    ///
    /// Unlike `dismissPointer` this is NOT fire-and-forget. The member has just answered a
    /// question, and the server is the authority on the answer — the local record this
    /// client keeps is the client half of the two-sided guard, not the
    /// record itself. So a failure is thrown, the local record is not written, and the
    /// sheet rises again on the next tap. A session that started on a grant the server
    /// never received would be refused on its first turn anyway, silently, and the member
    /// would be left with a screen that did nothing.
    func recordConsent(textVersion: Int) async throws {
        var request = URLRequest(url: configuration.baseURL.appending(path: Wire.consentPath))
        request.httpMethod = Wire.method
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try JSONEncoder().encode(
            Wire.Consent(memberID: configuration.memberID, textVersion: textVersion)
        )

        let (_, response) = try await session.data(for: request)
        // Success is ONE thing: an HTTP 204. A response with no status at all is not
        // it — written as "if HTTP and not 204, throw", a non-HTTP response fell through
        // as success and the surface noted a grant the server never acknowledged, which
        // is exactly the ordering `PermissionRecord.remember` forbids. Status 0, because
        // there was none to report.
        guard let http = response as? HTTPURLResponse else {
            throw Failure.server(status: 0)
        }
        if http.statusCode != 204 {
            throw Failure.server(status: http.statusCode)
        }
    }

    /// Reads the member's transcript setting (story 1.9).
    ///
    /// Read at SESSION START, before the greeting timer, so the keep-open toggle and the
    /// standing transcript reflect what the server holds before the first word. The server
    /// is the authority and there is no local copy: a reinstall or a second device reads the
    /// same value, which is what "per-member" means.
    ///
    /// The identifier travels in a request header rather than the URL — a query string
    /// lands in every access log between the phone and the handler — and never in a body,
    /// because a GET with a body is a shape proxies drop.
    func readTranscriptSetting() async throws -> Bool {
        var request = URLRequest(url: configuration.baseURL.appending(path: Wire.settingsPath))
        request.httpMethod = Wire.readMethod
        request.setValue(configuration.memberID, forHTTPHeaderField: Wire.memberHeader)
        // Bounded, because the session is waiting on it: a server that does not answer
        // leaves the setting at its default rather than the greeting unheard.
        request.timeoutInterval = Wire.settingsTimeout

        let (data, response) = try await session.data(for: request)
        guard let http = response as? HTTPURLResponse else {
            throw Failure.server(status: 0)
        }
        if http.statusCode != 200 {
            throw Failure.server(status: http.statusCode)
        }
        return try JSONDecoder().decode(Wire.TranscriptSettingReply.self, from: data).keepOpen
    }

    /// Writes the member's transcript setting (story 1.9).
    ///
    /// Applies immediately, no save step (UX-DR15). Like `recordConsent` and unlike
    /// `dismissPointer`, this is NOT fire-and-forget: the server's 204 is the truth, and a
    /// failure is thrown so the surface can put the toggle back where the server has it and
    /// tell the member the connection dropped.
    func writeTranscriptSetting(keepOpen: Bool) async throws {
        var request = URLRequest(url: configuration.baseURL.appending(path: Wire.settingsPath))
        request.httpMethod = Wire.method
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try JSONEncoder().encode(
            Wire.TranscriptSetting(memberID: configuration.memberID, keepOpen: keepOpen)
        )

        let (_, response) = try await session.data(for: request)
        guard let http = response as? HTTPURLResponse else {
            throw Failure.server(status: 0)
        }
        if http.statusCode != 204 {
            throw Failure.server(status: http.statusCode)
        }
    }

    private func stream(
        _ turn: CapturedTurn,
        sessionID: String,
        onEngine: @Sendable (EngineSignal) -> Void,
        onSegment: (ReplySegment) -> Void
    ) async throws {
        try await stream(
            body: Wire.Turn(turn, memberID: configuration.memberID, sessionID: sessionID),
            onEngine: onEngine, onSegment: onSegment
        )
    }

    /// FR-9's greeting request: the member tapped and stayed silent past the interval.
    ///
    /// One line, one file, one route — seam 5. This differs from an ordinary turn only in
    /// the body it encodes, so everything downstream of the request (the engine header,
    /// the hold header, the audio frames, the no-answer handling) is shared rather than
    /// reimplemented. A second copy of that would be a second place for the dial's
    /// instructions to be dropped.
    /// It returns an `AsyncThrowingStream`, exactly as `send` does, and that shape is the
    /// point rather than a convenience.
    ///
    /// An earlier version took a plain `onSegment` callback. The callback is not async, so
    /// the caller could not await playback inside it and wrapped `player.play` in a
    /// detached task — which meant the greeting's last segment was still coming out of the
    /// speaker when capture reopened. On the owner's iPhone, on 3 September 2026, the
    /// recogniser caught the tail: a 0.4-second burst at -36 dBFS, 0.1 seconds after the
    /// microphone came back, three seconds before he actually spoke.
    ///
    /// A stream lets the greeting path await each segment the way the turn path does, so
    /// "the coach has finished speaking" means finished, not dispatched.
    func greet(
        sessionID: String,
        onEngine: @escaping @Sendable (EngineSignal) -> Void = { _ in }
    ) -> AsyncThrowingStream<ReplySegment, Error> {
        AsyncThrowingStream { continuation in
            let task = Task {
                do {
                    try await stream(
                        body: Wire.Turn(greetingFor: configuration.memberID, sessionID: sessionID),
                        onEngine: onEngine
                    ) { segment in
                        continuation.yield(segment)
                    }
                    continuation.finish()
                } catch {
                    continuation.finish(throwing: error)
                }
            }
            continuation.onTermination = { _ in task.cancel() }
        }
    }

    private func stream(
        body: Wire.Turn,
        onEngine: @Sendable (EngineSignal) -> Void,
        onSegment: (ReplySegment) -> Void
    ) async throws {
        var request = URLRequest(url: configuration.baseURL.appending(path: Wire.path))
        request.httpMethod = Wire.method
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try JSONEncoder().encode(body)

        let (bytes, response) = try await session.bytes(for: request)
        let http = response as? HTTPURLResponse
        if let http, http.statusCode != 200 {
            throw Failure.server(status: http.statusCode)
        }

        // Whether the coach deliberately said nothing. The server sets this before it
        // streams, so it is known before a single frame arrives — which is what makes
        // "silent on purpose" and "silent because something broke" separable at all.
        let held = http?.value(forHTTPHeaderField: Wire.holdHeader) == Wire.holdTrue

        // Reported before any frame, and before the no-answer check below, because a turn
        // that ends the session or closes capture must deliver that instruction even when
        // it streams nothing.
        //
        // An unreadable or absent value reads as `.open`. That is the safe direction here
        // and only here: the only server path that can omit it is one that never consulted
        // the dial, and a path that never consulted the dial has not closed capture
        // either. The dangerous default is the reverse — holding a session nothing decided
        // to hold would strand a member with a dead microphone and no way to know why.
        let statementHeader = http?.value(forHTTPHeaderField: Wire.statementHeader)
        let practice = PracticeRef(
            header: http?.value(forHTTPHeaderField: Wire.practiceHeader),
            holdHeader: http?.value(forHTTPHeaderField: Wire.practiceHoldHeader)
        )
        onEngine(EngineSignal(
            state: EngineState(rawValue: http?.value(forHTTPHeaderField: Wire.engineHeader) ?? "") ?? .open,
            statement: statementHeader.flatMap(StatementRef.init(header:)),
            practice: practice,
            capsSuspended: http?.value(forHTTPHeaderField: Wire.capsHeader) == Wire.capsSuspended,
            pointerNumber: http?.value(forHTTPHeaderField: Wire.pointerNumberHeader)
        ))
        var delivered = 0

        // Which frame is the statement is the HEADER's fact, not the text's
        // (TK-A2, the review of 8 September 2026). The server writes the statement's audio
        // first whenever `X-Coach-Statement` is set, so the first frame under that header
        // is the statement whatever its text field holds — empty today, and the transcript
        // must not come to depend on that. Identifying it by empty text would have made
        // an ordinary empty sentence vanish and a statement with words on the wire appear.
        let statementFired = statementHeader != nil

        // Story 1.10: which frame is the PRACTICE line is likewise the header's fact. A
        // practice turn streams exactly one practice frame, after the statement's if one
        // fired, so it is the second frame under both headers and the first under the
        // practice headers alone. Never the text: the line's words travel (owner ruling
        // 4), and a coach sentence could say anything.
        let practiceFrame = practice == nil ? 0 : (statementFired ? 2 : 1)

        // THE FRAME (story 1.9, mirroring `server/transport`'s stream): four bytes of
        // big-endian text length, that many bytes of UTF-8 text, four bytes of big-endian
        // audio length, that many bytes of audio, repeating. One frame is one segment — a
        // synthesised sentence with the words it speaks beside it.
        //
        // The text rides EACH frame rather than a per-turn header so that
        // what this phone received is, byte for byte, what the server logged as spoken —
        // a reply the member cuts short displays short, exactly as it is recorded.
        //
        // Each segment is a self-contained clip with its own lengths: concatenating them
        // into one byte river would play as noise, which is why the prefixes exist rather
        // than a single stream.
        var frame = FrameReader()

        for try await byte in bytes {
            try Task.checkCancellation()
            if let completed = frame.feed(byte) {
                delivered += 1
                onSegment(ReplySegment(
                    text: completed.text,
                    audio: completed.audio,
                    isStatement: statementFired && delivered == 1,
                    isPractice: delivered == practiceFrame
                ))
            }
        }

        // A frame that announced a length and then ended short means the connection died
        // mid-segment. Reporting it is better than playing a truncated clip as though it
        // were the whole sentence — the coach turn is logged as what actually played, and
        // a half-segment is not that.
        if !frame.isBetweenFrames {
            throw Failure.truncatedFrame
        }

        // Nothing was spoken and the server did not say it meant to. See Failure.noAnswer.
        if !held, delivered == 0 {
            throw Failure.noAnswer
        }
    }
}

/// One frame of the coach's reply: a synthesised sentence and the words it speaks.
///
/// `isStatement` marks the fixed statement's frame — the first frame of a reply whose
/// response carried `X-Coach-Statement`. The statement's wording never
/// travels: its `text` is empty on the wire today and the surface renders the owner's
/// fixed text from its own bundle by the header, so the transcript reads THIS flag and
/// never the text to decide what is a statement (TK-A2). Every other frame's `text` is
/// what the transcript (1e) shows for a coach turn, and nothing else on this device ever
/// holds it: session memory only, cleared at session end, never written.
///
/// `isPractice` marks the practice line's frame (story 1.10) — the last frame of a reply
/// whose response carried `X-Coach-Practice`. Its text DOES travel: it is the script's
/// own row, and the transcript shows it as a coach line where the member has chosen to
/// see the coach's words (owner ruling 4). When it has finished playing the host holds the
/// microphone for the scripted silence rather than reopening capture.
struct ReplySegment: Equatable, Sendable {
    let text: String
    let audio: Data
    let isStatement: Bool
    var isPractice: Bool = false
}

/// The frame parser, one byte at a time, as the body streams in.
///
/// Written as an explicit four-phase machine rather than "read a length, then that many
/// bytes" because a zero-length payload completes the moment its length does. A loop that
/// checked for completion only after appending a payload byte left such a frame open for
/// ever and misparsed everything after it as its payload — found by a test at story 1.2,
/// not by reading. Every phase below therefore checks completion on entry.
private struct FrameReader {
    /// A completed frame, before the stream decides whether it is the statement.
    struct Frame {
        let text: String
        let audio: Data
    }

    private enum Phase { case textLength, text, audioLength, audio }
    private var phase: Phase = .textLength
    private var lengthBytes = Data()
    private var expected = 0
    private var text = Data()
    private var audio = Data()

    /// True between frames: nothing announced, nothing pending. The only state a stream
    /// may honestly end in.
    var isBetweenFrames: Bool { phase == .textLength && lengthBytes.isEmpty }

    /// Feeds one byte; returns a frame when it completes one.
    mutating func feed(_ byte: UInt8) -> Frame? {
        switch phase {
        case .textLength:
            lengthBytes.append(byte)
            guard lengthBytes.count == Wire.headerBytes else { return nil }
            expected = length(lengthBytes)
            lengthBytes.removeAll(keepingCapacity: true)
            phase = .text
            return expected == 0 ? enterAudioLength() : nil
        case .text:
            text.append(byte)
            guard text.count == expected else { return nil }
            return enterAudioLength()
        case .audioLength:
            lengthBytes.append(byte)
            guard lengthBytes.count == Wire.headerBytes else { return nil }
            expected = length(lengthBytes)
            lengthBytes.removeAll(keepingCapacity: true)
            phase = .audio
            return expected == 0 ? complete() : nil
        case .audio:
            audio.append(byte)
            guard audio.count == expected else { return nil }
            return complete()
        }
    }

    private mutating func enterAudioLength() -> Frame? {
        phase = .audioLength
        return nil
    }

    private mutating func complete() -> Frame {
        let frame = Frame(text: String(decoding: text, as: UTF8.self), audio: audio)
        text.removeAll(keepingCapacity: true)
        audio.removeAll(keepingCapacity: true)
        phase = .textLength
        return frame
    }

    private func length(_ data: Data) -> Int {
        Int(data.withUnsafeBytes { $0.load(as: UInt32.self).bigEndian })
    }
}

/// The wire shape, and the only place it is written on this side.
///
/// It mirrors `server/transport`. If either changes, both change — that is what having
/// exactly two files in the seam buys, and why neither may be worked around from
/// somewhere else.
private enum Wire {
    static let method = "POST"
    static let path = "v1/turn"
    static let headerBytes = 4

    /// Mirrors `server/transport`'s hold header. If either changes, both change.
    static let holdHeader = "X-Coach-Hold"
    static let holdTrue = "1"

    /// Mirrors `server/transport`'s engine header (`transport.EngineHeader`). The state
    /// vocabulary itself lives on `TurnTransport.EngineState` and is pinned against the
    /// server by a Go test that reads this file.
    static let engineHeader = "X-Coach-Engine"

    /// Mirrors `server/transport`'s statement header (`transport.StatementHeader`), which
    /// carries "slot/version" for the fixed statement this turn fired.
    static let statementHeader = "X-Coach-Statement"

    /// Mirrors `server/transport`'s caps header (`transport.CapsHeader`) and the single
    /// value it ever carries (`transport.CapsSuspended`).
    static let capsHeader = "X-Coach-Caps"
    static let capsSuspended = "suspended"

    /// Mirrors `server/transport`'s pointer-number header (`transport.PointerNumberHeader`).
    static let pointerNumberHeader = "X-Coach-Pointer-Number"

    /// Mirror `server/transport`'s practice headers (`transport.PracticeHeader`,
    /// `transport.PracticeHoldHeader`; story 1.10, owner ruling 1): the script as
    /// "id/version", and the scripted silence after its line in milliseconds.
    static let practiceHeader = "X-Coach-Practice"
    static let practiceHoldHeader = "X-Coach-Practice-Hold"

    /// The pointer-dismissal route (`transport.DismissPath`).
    ///
    /// The pointer is dismissible AND persists on next load, so a dismissal
    /// has to reach the server or the card returns and the control is a lie. It cannot ride
    /// a turn: nobody is speaking when it happens, capture is closed at dial 2 and 3, and
    /// the member may never speak again in that session.
    static let dismissPath = "v1/pointer/dismiss"

    /// The vendor-permission grant route (story 1.8).
    static let consentPath = "v1/consent/vendor"

    /// The transcript-setting route (story 1.9, `transport.SettingsReadPath` and
    /// `SettingsWritePath`): one path, read with GET and written with POST.
    static let settingsPath = "v1/settings/transcript"
    static let readMethod = "GET"
    static let settingsTimeout: TimeInterval = 5

    /// Mirrors `server/transport`'s `MemberHeader`: the member identifier on a read, in a
    /// header and never a URL.
    static let memberHeader = "X-Member-ID"

    /// The capture mode as the **server** spells it, which is not how the client does.
    ///
    /// `CaptureEngine.Mode.openMic` reads `open-mic`; the turn log's CHECK constraint
    /// accepts `open_mic` and nothing else. Sending the client's own spelling made every
    /// member turn fail its INSERT, which surfaced on the phone as "the coach did not
    /// answer" and cost a device session before anyone looked at the constraint.
    ///
    /// The mapping is here because this file is the one that knows the wire shape, and it
    /// is a `switch` rather than a rawValue so that push-to-talk cannot be added in Epic 4
    /// without the compiler asking what it is called on the wire.
    static func mode(_ mode: CaptureEngine.Mode) -> String {
        switch mode {
        case .openMic: return "open_mic"
        }
    }

    /// The pointer-dismissal body. One field: whose pointer.
    ///
    /// The pointer's state is member-scoped and crosses sessions (it
    /// persists "for the remainder of the session and on next load"), so a session
    /// identifier would be a value with nothing to say.
    struct Dismiss: Encodable {
        let member_id: String

        init(memberID: String) { self.member_id = memberID }
    }

    /// The vendor-permission grant body. Two fields: whose permission, and which wording they saw.
    ///
    /// There is deliberately NO timestamp here. The record's time is set by
    /// the server, so a phone whose clock the member can change in Settings has no way to
    /// state when they consented.
    ///
    /// This is a SEPARATE wire shape from `Turn`, not a field on it, and the exhaustive
    /// turn allow-list in `TurnTransportTests` is untouched by it. The
    /// guarantee about what may ride a turn is unchanged.
    struct Consent: Encodable {
        let member_id: String
        let text_version: Int

        init(memberID: String, textVersion: Int) {
            member_id = memberID
            text_version = textVersion
        }
    }

    /// The transcript setting as written (story 1.9). One value; "stays on until changed"
    /// is a current value, not a history.
    struct TranscriptSetting: Encodable {
        let memberID: String
        let keepOpen: Bool

        enum CodingKeys: String, CodingKey {
            case memberID = "member_id"
            case keepOpen = "transcript_keep_open"
        }
    }

    /// The transcript setting as read.
    struct TranscriptSettingReply: Decodable {
        let keepOpen: Bool

        enum CodingKeys: String, CodingKey {
            case keepOpen = "transcript_keep_open"
        }
    }

    struct Turn: Encodable {
        let member_id: String
        let session_id: String
        let text: String
        let mode: String
        let capture_ms: Int
        let confidence: [Confidence]

        /// The coarse band, for FR-9's time-of-day-aware greeting. See `TimeOfDay`:
        /// It carries no clock reading, no offset and no timezone
        /// identifier, because a timezone is a forbidden source for the safety country.
        let time_of_day: String

        /// FR-9's greeting trigger. True only on the turn the client sends when the
        /// member has tapped and stayed silent; that turn carries no member speech, so
        /// the server writes no member turn and runs no classifier for it.
        let opening_silence: Bool

        init(_ turn: CapturedTurn, memberID: String, sessionID: String) {
            member_id = memberID
            session_id = sessionID
            text = turn.text
            mode = Wire.mode(turn.mode)
            capture_ms = Int(turn.captureDuration * 1000)
            time_of_day = TimeOfDay.band().rawValue
            opening_silence = false
            // NFR-13: per-run confidence travels with the turn, because it is a property
            // of how the words were heard and it gates admissibility in story 2.3. A run
            // the recogniser reported no confidence for is sent as null rather than as an
            // invented number.
            confidence = turn.runs.map { Confidence(text: $0.text, confidence: $0.confidence) }
        }

        /// The FR-9 greeting request: the member tapped and did not speak.
        ///
        /// It travels on the SAME route as any other turn. Seam 5 is "one line in one
        /// file", and a second endpoint for a coach turn would be a second transport.
        /// What distinguishes it is `opening_silence`, and the server refuses it anywhere
        /// but at the very start of a session — nothing prompts a member
        /// who is being held, ever, so the guard is on the server rather than only here.
        ///
        /// It carries no text, no capture duration and no confidence, because none of
        /// those happened. An empty turn is exactly what this is.
        init(greetingFor memberID: String, sessionID: String) {
            member_id = memberID
            session_id = sessionID
            text = ""
            mode = Wire.mode(.openMic)
            capture_ms = 0
            confidence = []
            time_of_day = TimeOfDay.band().rawValue
            opening_silence = true
        }
    }

    /// Encoded by hand so that an unreported confidence is an **explicit null** rather
    /// than an absent key.
    ///
    /// Swift's synthesised encoding omits a nil optional, and the server would read the
    /// absence as nil either way — so this changes no behaviour today. It is written
    /// anyway because the two say different things on the wire: an absent key is
    /// indistinguishable from a client that forgot to send it, while a null is the client
    /// stating that the recogniser reported nothing for this run. NFR-13 is about not
    /// losing that fact, and a wire format that cannot express it is one refactor away
    /// from losing it.
    struct Confidence: Encodable {
        let text: String
        let confidence: Double?

        enum CodingKeys: String, CodingKey {
            case text, confidence
        }

        func encode(to encoder: any Encoder) throws {
            var container = encoder.container(keyedBy: CodingKeys.self)
            try container.encode(text, forKey: .text)
            if let confidence {
                try container.encode(confidence, forKey: .confidence)
            } else {
                try container.encodeNil(forKey: .confidence)
            }
        }
    }
}
