import Foundation
import SwiftUI
import Testing
@testable import Mentor

/// Surface 1b and its guarantees (story 1.8, AC #1 and AC #3).
///
/// The behaviours under test are the ones a member actually meets: a tap that raises the
/// sheet instead of starting, a decline that records nothing and asks again, a grant that
/// records once and then reaches the OS prompts, and a sheet with exactly two exits.
///
/// **Serialised**, for `TurnTransportTests`' reason: the stub server holds its canned
/// response in static state, and in parallel these tests would overwrite each other's
/// server and every assertion would become noise.
@Suite(.serialized)
@MainActor
struct PermissionSheetTests {

    /// A stub that records what reached it and answers with a status the test chooses.
    ///
    /// **One test's server, not the suite's.** Every surface built in this suite outlives
    /// its test: a live one keeps its greeting timer and its transcript read, and a grant
    /// still in flight completes whenever the URL loading system gets to it. On the push
    /// run of 1 October 2026 (36872330170) that system delivered nothing for more than
    /// eight seconds at the start of the suite, and the grant test gave up. Replayed
    /// locally with the stall planted, its grant then landed in the NEXT test: "a refused
    /// grant" recorded two grants where it had sent one, and answered the stray with its
    /// own 409. Each `reset()` now opens a fresh host, and a request addressed to an
    /// earlier one is failed unrecorded (`StubHost`).
    ///
    /// Its state is touched from two threads — the test on the main actor and the loading
    /// system's own thread, which calls `startLoading` — so it sits behind the host's lock.
    final class ConsentStub: URLProtocol, @unchecked Sendable {
        static let host = StubHost("consent")
        nonisolated(unsafe) private static var _status = 204
        nonisolated(unsafe) private static var _requests: [(path: String, body: Data?)] = []
        nonisolated(unsafe) private static var _holdsTheAnswer = false
        nonisolated(unsafe) private static var _held: [ConsentStub] = []

        static var status: Int {
            get { host.withLock { _status } }
            set { host.withLock { _status = newValue } }
        }

        static var requests: [(path: String, body: Data?)] { host.withLock { _requests } }

        /// When set, the stub records the request and then WAITS: nothing is answered
        /// until `release()` is called. This is how a test holds a grant in flight long
        /// enough to tap the session button under it.
        static var holdsTheAnswer: Bool {
            get { host.withLock { _holdsTheAnswer } }
            set { host.withLock { _holdsTheAnswer = newValue } }
        }

        static var held: [ConsentStub] { host.withLock { _held } }

        /// A fresh server for the test about to run.
        ///
        /// Anything an earlier test left held is FAILED rather than dropped. Dropped, it
        /// sat unanswered until its own timeout and surfaced seconds later, in some other
        /// suite's output, as a -1001 on `/v1/settings/transcript`.
        static func reset() {
            host.renew()
            let abandoned: [ConsentStub] = host.withLock {
                _status = 204
                _requests = []
                _holdsTheAnswer = false
                defer { _held = [] }
                return _held
            }
            for stub in abandoned { stub.refuseStale() }
        }

        /// Answers every request the stub has been holding, with the current status.
        static func release() {
            let (waiting, status): ([ConsentStub], Int) = host.withLock {
                defer { _held = [] }
                return (_held, _status)
            }
            for stub in waiting { stub.answer(status) }
        }

        override class func canInit(with request: URLRequest) -> Bool { true }
        override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        private enum Outcome { case answer(Int), hold }

        override func startLoading() {
            // `URLSession` moves an uploaded body onto `httpBodyStream`, so reading
            // `httpBody` alone would record `nil` for every request and the assertions
            // about what was SENT would pass while measuring nothing.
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
            let outcome: Outcome? = Self.host.admit(request) {
                Self._requests.append((request.url?.path ?? "", body))
                if Self._holdsTheAnswer {
                    Self._held.append(self)
                    return .hold
                }
                return .answer(Self._status)
            }
            switch outcome {
            case .answer(let status)?: answer(status)
            case .hold?: break
            case nil: refuseStale()
            }
        }

        private func answer(_ status: Int) {
            let response = HTTPURLResponse(
                url: request.url!, statusCode: status,
                httpVersion: "HTTP/1.1",
                headerFields: ["Content-Type": "application/octet-stream", "X-Coach-Hold": "1"]
            )!
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            client?.urlProtocolDidFinishLoading(self)
        }

        override func stopLoading() {}
    }

    private func transport() -> TurnTransport {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [ConsentStub.self]
        return TurnTransport(
            configuration: .init(baseURL: ConsentStub.host.baseURL, memberID: "dev-member"),
            session: URLSession(configuration: configuration)
        )
    }

    /// A surface whose local permission note the test controls, and which records grants
    /// into a box rather than into `UserDefaults`.
    ///
    /// `configured: false` is a build with no server at all — `ClientConfiguration.current`
    /// nil — which is a legitimate state the surface must still answer honestly in.
    private func surface(
        recorded: Bool,
        remembered: Box,
        configured: Bool = true,
        scheduler: ManualScheduler = ManualScheduler(),
        timing: CaptureTiming = .standard
    ) -> (SessionSurface, FakeSpeechSource) {
        let source = FakeSpeechSource()
        let surface = SessionSurface(
            engine: CaptureEngine(source: source, scheduler: scheduler, clock: ManualClock()),
            transport: configured ? transport() : nil,
            // Without this the surface reads the test process's own environment and finds
            // the scheme's server, so "not configured" would quietly mean "the real one".
            configuration: nil,
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in recorded },
            rememberPermission: { version in remembered.record("dev-member", version) },
            forgetPermission: { remembered.forget() },
            timing: timing
        )
        return (surface, source)
    }

    @MainActor
    final class Box {
        private(set) var writes: [(String, Int)] = []
        private(set) var forgotten = 0
        func record(_ member: String, _ version: Int) { writes.append((member, version)) }
        func forget() { forgotten += 1 }
    }

    /// Waits for a condition with a real deadline rather than a fixed number of yields.
    ///
    /// `Task.yield()` hands the cooperative thread on and returns; it does not wait for I/O.
    /// A loop of forty yields is therefore a bet that the stub server answers within forty
    /// scheduling turns, which is true on this machine and was NOT true on CI — the
    /// connection-lost test failed there and only there, for no reason connected to what it
    /// asserts. A deadline is the honest wait: it is bounded, it fails loudly, and it does
    /// not encode the speed of the machine that happened to write it.
    ///
    /// Thirty seconds, not three. This is the first suite in the run to touch the URL
    /// loading system, so it meets that system cold, and on the push run of 1 October 2026
    /// (36872330170) nothing reached the stub for more than eight seconds: the grant test
    /// gave up at three with no request recorded, and the next test waited out its three
    /// too.
    /// The same tests take fifteen milliseconds on a quiet runner. A positive wait returns
    /// the moment its condition holds, so the bound costs a passing run nothing; it only
    /// decides how long a genuine failure takes to say so.
    @discardableResult
    private func wait(upTo seconds: Double = 30, for condition: @MainActor () -> Bool) async -> Bool {
        let deadline = Date().addingTimeInterval(seconds)
        while Date() < deadline {
            if condition() { return true }
            try? await Task.sleep(for: .milliseconds(5))
        }
        return condition()
    }

    // MARK: - AC #1, the tap

    /// The first tap raises the sheet INSTEAD of starting a session.
    ///
    /// The button is never disabled-looking (UX-DR6, closing clause): the tap does
    /// something, and what it does is ask.
    @Test("a tap with no recorded permission raises the sheet and starts nothing")
    func tapWithoutPermissionRaisesTheSheet() async {
        ConsentStub.reset()
        let (surface, source) = surface(recorded: false, remembered: Box())

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }

        #expect(surface.permissionSheetShowing, "the sheet did not rise on the first tap")
        #expect(surface.isLive == false, "a session started before the permission was given")
        #expect(source.isRunning == false, "capture started before the permission was given")
        #expect(ConsentStub.requests.isEmpty, "something reached the server before the member answered")
    }

    /// "not now": a gentle return to idle, and **nothing recorded** (AC #1, UX-DR29).
    ///
    /// No message, no second ask, no count of how many times they have declined.
    /// Confirm-shaming is forbidden, and a decline that argues back is exactly
    /// that. The sheet simply rises again on the next tap.
    @Test("declining records nothing, says nothing, and the sheet rises again")
    func decliningRecordsNothing() async {
        ConsentStub.reset()
        let remembered = Box()
        let (surface, source) = surface(recorded: false, remembered: remembered)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.declinePermission()

        #expect(surface.permissionSheetShowing == false)
        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
        #expect(ConsentStub.requests.isEmpty, "a decline reached the server — nothing is recorded (AC #1)")
        #expect(remembered.writes.isEmpty, "a decline wrote a local record")
        // And no notice of any kind was raised. The idle screen is unchanged.
        #expect(surface.connectionLost == false)
        #expect(surface.noAnswer == false)
        #expect(surface.microphoneDenied == false)

        // Asked again on the next tap, with nothing carried over.
        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        #expect(surface.permissionSheetShowing, "the sheet did not rise again after a decline")
    }

    /// "I give my permission": recorded ONCE with the server, noted locally, and only then
    /// the OS prompts and the session.
    @Test("granting records once, then the OS prompts, then live", .fixtureContent)
    func grantingRecordsOnceThenStarts() async {
        ConsentStub.reset()
        let remembered = Box()
        let (surface, source) = surface(recorded: false, remembered: remembered)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.grantPermission()
        await wait { surface.isLive }

        #expect(surface.permissionSheetShowing == false)

        let grants = ConsentStub.requests.filter { $0.path.hasSuffix("/v1/consent/vendor") }
        #expect(grants.count == 1, "the grant reached the server \(grants.count) times, want exactly once")

        let raw = grants.first?.body ?? Data()
        let body = (try? JSONSerialization.jsonObject(with: raw)) as? [String: Any] ?? [:]
        #expect(body["member_id"] as? String == "dev-member")
        // The version the sheet actually displayed, and no timestamp: the
        // record's time is the server's, so there is no field here a phone clock could fill.
        #expect(body["text_version"] as? Int != nil, "the grant did not carry the wording version")
        #expect(Set(body.keys) == ["member_id", "text_version"],
                "the grant carries a field it should not")

        #expect(remembered.writes.count == 1, "the local note was written \(remembered.writes.count) times")
        // The note records the VERSION that was shown, not merely that something happened:
        // a note that did not say which wording was granted could not tell a current grant
        // from a stale one.
        #expect(remembered.writes.first?.1 == ContentStore.shared.entry(.permissionVendorBody)?.version,
                "the local note does not carry the wording version the sheet displayed")

        // Then the OS prompts ran and the session went live (AC #3's ordering).
        #expect(surface.isLive, "the session did not start after the permission was recorded")
        #expect(source.isRunning, "capture did not start after the permission was recorded")
    }

    /// A server that refuses the grant records nothing locally and starts nothing.
    ///
    /// The bad ordering would be to note it first: the sheet would stop rising while every
    /// turn was refused, and the member would have a screen that did nothing with no way to
    /// find out why. There is deliberately no notice — no copy exists for this state, and
    /// no agent may author member-facing copy.
    @Test("a refused grant notes nothing locally and starts nothing, whichever way it failed")
    func aRefusedGrantChangesNothing() async {
        ConsentStub.reset()
        ConsentStub.status = 409   // the client is behind the wording
        let remembered = Box()
        let (surface, source) = surface(recorded: false, remembered: remembered)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.grantPermission()
        // A negative assertion cannot wait for its own subject, so it waits for the thing
        // that DOES happen — the grant reaching the stub — and then lets a settle pass run.
        // Waiting on a deadline for something that never arrives is slow and proves less.
        await wait { ConsentStub.requests.contains { $0.path.hasSuffix("/v1/consent/vendor") } }
        await wait(upTo: 0.2) { false }

        #expect(remembered.writes.isEmpty, "a refused grant was noted locally — the sheet would stop rising while every turn was refused")
        #expect(surface.isLive == false, "a session started on a grant the server refused")
        #expect(source.isRunning == false)
    }

    /// A grant that never reached the server TELLS the member, by reusing the notice the
    /// session surface already gives a turn that did not arrive (owner's ruling,
    /// 6 September 2026).
    ///
    /// A control that appears to do nothing is the failure EXPERIENCE.md's state patterns
    /// exist to prevent, and no new copy is authored to say so.
    @Test("a grant that could not reach the server raises the connection-lost notice")
    func anUnreachableGrantTellsTheMember() async {
        ConsentStub.reset()
        ConsentStub.status = 500   // the server is there and broken; the phone learns nothing
        let remembered = Box()
        let (surface, source) = surface(recorded: false, remembered: remembered)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.grantPermission()
        await wait { surface.connectionLost }

        #expect(surface.connectionLost, "a failed grant said nothing at all — the member taps a control that appears to do nothing")
        #expect(remembered.writes.isEmpty, "a failed grant was noted locally")
        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
    }

    /// The ONE failure that stays silent: the build is behind the wording.
    ///
    /// The server refused to record consent to text nobody showed the
    /// member. No message would help — the client cannot fetch the current wording, since
    /// `ContentStore.refresh()` is named and unbuilt — so this needs an app update rather
    /// than a notice, and it cannot occur until the wording is first revised.
    @Test("a stale-wording refusal says nothing, deliberately")
    func aStaleWordingRefusalIsSilent() async {
        ConsentStub.reset()
        ConsentStub.status = 409
        let remembered = Box()
        let (surface, _) = surface(recorded: false, remembered: remembered)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.grantPermission()
        // A negative assertion cannot wait for its own subject, so it waits for the thing
        // that DOES happen — the grant reaching the stub — and then lets a settle pass run.
        // Waiting on a deadline for something that never arrives is slow and proves less.
        await wait { ConsentStub.requests.contains { $0.path.hasSuffix("/v1/consent/vendor") } }
        await wait(upTo: 0.2) { false }

        #expect(surface.connectionLost == false,
                "a stale-wording refusal raised the connection-lost notice, which would be a lie — the connection was fine")
        #expect(remembered.writes.isEmpty)
        #expect(surface.isLive == false)
    }

    /// With permission already on this device, the sheet never appears.
    @Test("a device that has already granted meets no sheet")
    func alreadyGrantedMeetsNoSheet() async {
        ConsentStub.reset()
        let (surface, source) = surface(recorded: true, remembered: Box())

        surface.toggleSession()
        await wait { surface.isLive }

        #expect(surface.permissionSheetShowing == false, "the sheet rose for a member who had already granted")
        #expect(surface.isLive)
        #expect(source.isRunning)
        #expect(ConsentStub.requests.filter { $0.path.hasSuffix("/v1/consent/vendor") }.isEmpty,
                "a second grant was sent for a device that already held a note")
    }

    // MARK: - The server is the authority (owner ruling, 7 September 2026)

    /// A turn refused with 403 means the server holds no grant for this member, whatever
    /// the phone believes. The session ends, the local note is forgotten, and the sheet
    /// rises — NOT the connection-lost notice, because the connection was fine and the
    /// notice would send the member looking for a network problem they do not have.
    ///
    /// This is the second half of the two-sided guard, met from the client's
    /// side: "one check is not enough", and when the first was wrong the member is asked
    /// again rather than left with a screen that does nothing.
    @Test("a turn refused with 403 ends the session, forgets the note and raises the sheet")
    func aRefusedTurnRaisesTheSheet() async throws {
        ConsentStub.reset()
        let remembered = Box()
        let scheduler = ManualScheduler()
        let (surface, source) = surface(recorded: true, remembered: remembered, scheduler: scheduler)

        surface.toggleSession()
        await wait { surface.isLive }
        #expect(surface.isLive, "the session did not start; nothing below would be measuring a refused TURN")

        // The server now refuses everything. The member speaks, falls silent, and the
        // engine's two timers send the turn.
        ConsentStub.status = 403
        source.speaks("i keep meaning to stop")
        source.fallsSilent()
        try scheduler.fire(after: CaptureTiming.standard.silenceClosesCapture)
        try scheduler.fire(after: CaptureTiming.standard.graceBeforeSend)
        await wait { ConsentStub.requests.contains { $0.path.hasSuffix("/v1/turn") } }
        await wait { surface.permissionSheetShowing }

        #expect(surface.permissionSheetShowing, "the server refused the turn and the sheet did not rise")
        #expect(surface.isLive == false, "the session stayed live on a turn the server refused for want of a grant")
        #expect(remembered.forgotten == 1, "the local note was forgotten \(remembered.forgotten) times, want once — it is wrong, and the sheet must rise on the next tap too")
        #expect(surface.connectionLost == false, "the connection-lost notice rose — the connection was fine, and the notice would be a lie")
        #expect(remembered.writes.isEmpty, "a refused turn wrote a local note")
    }

    /// The greeting is a SEPARATE transport path from the turn — it is why this story was
    /// regenerated — and a 403 on it means exactly what a 403 on a turn means: the server
    /// holds no grant for this member. Found on a device walk, 7 September 2026: the
    /// greeting's "a greeting that does not arrive costs the member nothing" catch swallowed
    /// the refusal, and the member was left with a live session, an open microphone, and a
    /// server that would refuse every word they said into it.
    ///
    /// The greeting waits on the real clock rather than the engine's scheduler, so the
    /// fixture is given a short opening interval instead of a fired timer.
    @Test("a greeting refused with 403 ends the session, forgets the note and raises the sheet")
    func aRefusedGreetingRaisesTheSheet() async throws {
        ConsentStub.reset()
        let remembered = Box()
        var timing = CaptureTiming.standard
        timing.openingSilenceGreets = .milliseconds(50)
        let (surface, source) = surface(recorded: true, remembered: remembered, timing: timing)

        // The server refuses everything from before the session starts: the greeting is
        // the FIRST thing that reaches it, and the member has said nothing.
        ConsentStub.status = 403
        surface.toggleSession()
        await wait { surface.isLive }
        #expect(surface.isLive, "the session did not start; nothing below would be measuring a refused GREETING")

        await wait { ConsentStub.requests.contains { $0.path.hasSuffix("/v1/turn") } }
        let greetings = ConsentStub.requests.filter { $0.path.hasSuffix("/v1/turn") }
        #expect(greetings.count == 1, "\(greetings.count) turns reached the server, want exactly the greeting")
        let raw = greetings.first?.body ?? Data()
        let body = (try? JSONSerialization.jsonObject(with: raw)) as? [String: Any] ?? [:]
        #expect(body["opening_silence"] as? Bool == true, "the request that reached the server was not the greeting")
        await wait { surface.permissionSheetShowing }

        #expect(surface.permissionSheetShowing, "the server refused the greeting and the sheet did not rise")
        #expect(surface.isLive == false, "the session stayed live on a greeting the server refused for want of a grant")
        #expect(source.isRunning == false, "the microphone stayed open on a session the server had refused")
        #expect(remembered.forgotten == 1, "the local note was forgotten \(remembered.forgotten) times, want once")
        #expect(surface.connectionLost == false, "the connection-lost notice rose — the connection was fine, and the notice would be a lie")
        #expect(remembered.writes.isEmpty, "a refused greeting wrote a local note")
    }

    // MARK: - A build with no server says so

    /// With no server configured, a grant has nowhere to go. The member is TOLD — the same
    /// quiet notice a turn gets on this path — rather than watching the sheet go down and
    /// nothing follow it. A control that appears to do nothing is the failure EXPERIENCE.md's
    /// state patterns exist to prevent, and it is no less a failure for the cause being
    /// configuration.
    @Test("a grant with no server configured raises the connection-lost notice")
    func aGrantWithNoServerTellsTheMember() async {
        ConsentStub.reset()
        let remembered = Box()
        let (surface, source) = surface(recorded: false, remembered: remembered, configured: false)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.grantPermission()
        await wait(upTo: 0.2) { surface.connectionLost }

        #expect(surface.permissionSheetShowing == false)
        #expect(surface.connectionLost, "a grant with no server went silent — the sheet came down and nothing said why")
        #expect(remembered.writes.isEmpty, "a grant that reached no server was noted locally")
        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
    }

    // MARK: - One grant, one session

    /// A second tap while the grant is still in flight does nothing.
    ///
    /// The local note is written only after the server accepts, so during the POST the
    /// surface still reads "not granted" — and a tap in that window would raise the sheet a
    /// second time over a grant the member has already given, then start a session under it
    /// when the grant completed. One affirmative act, one record, one session.
    @Test("a tap while the grant is in flight neither re-raises the sheet nor starts a second session")
    func aTapDuringTheGrantIsAbsorbed() async {
        ConsentStub.reset()
        ConsentStub.holdsTheAnswer = true
        let remembered = Box()
        let (surface, source) = surface(recorded: false, remembered: remembered)

        surface.toggleSession()
        await wait { surface.permissionSheetShowing }
        surface.grantPermission()
        await wait { ConsentStub.held.count == 1 }
        #expect(ConsentStub.held.count == 1, "the grant never reached the stub, so nothing below is in flight")

        // The member taps the session button under the lowered sheet.
        surface.toggleSession()
        await wait(upTo: 0.2) { false }
        #expect(surface.permissionSheetShowing == false,
                "the sheet rose again over a grant the member had already given")
        #expect(surface.isLive == false, "a session started before the server had accepted the grant")

        // Stop holding before releasing: the session that starts reads the transcript
        // setting, and a stub still holding would keep that read for ever.
        ConsentStub.holdsTheAnswer = false
        ConsentStub.release()
        await wait { surface.isLive }

        let grants = ConsentStub.requests.filter { $0.path.hasSuffix("/v1/consent/vendor") }
        #expect(grants.count == 1, "the grant reached the server \(grants.count) times, want exactly once")
        #expect(remembered.writes.count == 1, "the local note was written \(remembered.writes.count) times")
        #expect(source.started == 1, "capture was started \(source.started) times, want once — one grant, one session")
        #expect(surface.isLive)
        #expect(surface.permissionSheetShowing == false)
    }

    // MARK: - UX-DR12: two exits and no third

    /// The sheet has no drag handle, no swipe dismissal, no scrim tap and no system back.
    ///
    /// It is a source scan because the alternative is asserting a gesture's absence, and a
    /// gesture that is not there cannot be driven. DESIGN.md Amendment 2 records why: the
    /// `sheets` component gives every bottom sheet a handle, and a handle that does not
    /// drag is an affordance that lies.
    @Test("1b has no handle, no swipe, no scrim tap and no interactive dismissal")
    func theSheetHasTwoExitsAndNoThird() throws {
        let sheet = try ClientSource.file("PermissionSheet.swift", under: "Session")
        #expect(!sheet.code.isEmpty, "PermissionSheet.swift was not found — this scan would pass vacuously")

        for forbidden in [
            ".presentationDragIndicator",
            ".interactiveDismissDisabled",   // needed only by a sheet that COULD be dismissed
            ".gesture(",
            "DragGesture",
            ".swipeActions",
        ] {
            #expect(!sheet.code.contains(forbidden),
                    "PermissionSheet reaches for \(forbidden) — 1b's two actions are its only exits (UX-DR12, DESIGN.md Amendment 2)")
        }
        // The scrim swallows touches and does nothing with them. A tap gesture on it would
        // be a third exit.
        #expect(!sheet.code.contains("onTapGesture"),
                "the scrim is tappable — a scrim tap is a dismissal, and this sheet has two exits (UX-DR12)")

        // And the view is not presented through the system sheet machinery, which would
        // bring a handle and an interactive dismiss with it.
        let view = try ClientSource.file("SessionView.swift", under: "Session")
        #expect(!view.code.contains(".sheet(isPresented: $model.permissionSheetShowing)"),
                "1b is presented as a system sheet, which carries a drag handle and an interactive dismissal")
        #expect(view.code.contains("PermissionSheet("),
                "the session surface no longer draws the permission sheet")
    }

    // MARK: - The idle screen still reflects nothing

    /// The permission note answers a question about an ACTION, never about what to draw.
    ///
    /// This is the half of `nothingReflectsState` that story 1.8's exception could actually
    /// have weakened, so it is asserted directly: nothing the idle screen renders may read
    /// the record. No badge, no notice, nothing (UX-DR29, TK-B1).
    @Test("nothing the idle screen draws reads the permission record")
    func theIdleScreenReadsNothing() throws {
        let view = try ClientSource.file("SessionView.swift", under: "Session")
        #expect(!view.code.isEmpty, "SessionView.swift was not found — this scan would pass vacuously")

        // The record is reachable from exactly one place: the tap.
        let reads = view.code.components(separatedBy: "permissionIsRecordedOnThisDevice").count - 1
        #expect(reads == 2,
                "`permissionIsRecordedOnThisDevice` appears \(reads) times, want 2 — its declaration and the tap. A second reader is how the idle screen starts reflecting state (UX-DR29)")

        // Nothing draws from the record. It is named in exactly two places: the file that
        // owns it, and `SessionSurface`'s two injected defaults — which is the seam that
        // keeps every other line in the client from touching storage at all.
        for area in ["Session", "DesignSystem", "Content"] {
            for file in try ClientSource.files(under: area)
            where !file.path.hasSuffix("PermissionRecord.swift") && !file.path.hasSuffix("SessionView.swift") {
                #expect(!file.code.contains("PermissionRecord."),
                        "\(file.path) reads the permission record directly — it is injected, so the surface never touches storage")
            }
        }
        let namings = view.code.components(separatedBy: "PermissionRecord.").count - 1
        #expect(namings == 3,
                "SessionView names PermissionRecord \(namings) times, want 3 — the `granted`, `remember` and `forget` injection defaults, and nothing else")
    }

    /// The sheet is HEADED, and by the same key as the surface the eyebrow opens.
    ///
    /// The owner's finding at the iPhone pass, 6 September 2026: the same message arrived
    /// named in one place and unnamed in the other. Asserting the shared key rather than
    /// the words is what stops the two surfaces drifting into two different names for one
    /// subject — and it holds whatever the owner's final wording turns out to be.
    @Test("1b carries the same heading as \"AI & your data\"")
    func theSheetIsHeaded() throws {
        let sheet = try ClientSource.file("PermissionSheet.swift", under: "Session")
        #expect(!sheet.code.isEmpty, "PermissionSheet.swift was not found — this scan would pass vacuously")
        #expect(sheet.code.contains("ContentStore.shared(.aidataTitle)"),
                "1b has no heading. The surface the eyebrow opens is headed, and the same message must not arrive named in one place and unnamed in the other")

        let screen = try ClientSource.file("AIAndYourData.swift", under: "Session")
        #expect(screen.code.contains("ContentStore.shared(.aidataTitle)"),
                "\"AI & your data\" no longer draws that heading, so the two surfaces no longer share one")
    }

    // MARK: - It is actually painted

    /// 1b is DRAWN, not merely present in the view tree.
    ///
    /// The permission rule is about what a member is actually shown before their words
    /// cross to a provider, and a sheet that is in the hierarchy but painted at zero
    /// opacity, clipped away, or drawn in the ground colour would satisfy every structural
    /// check above and satisfy nothing that matters.
    ///
    /// **DESIGN.md Amendment 1's warning applies here and is the reason this is worth
    /// having at all:** `ImageRenderer` draws `ScrollView` and `ViewThatFits` as blank, and
    /// at story 1.5 that silently zeroed four working bitmap guards. This sheet contains
    /// neither, deliberately, and the assertion below would go to zero the moment one
    /// arrived — which is the failure being guarded against rather than a limitation.
    @Test("the permission sheet is actually painted over the session ground")
    func theSheetIsPainted() async {
        ConsentStub.reset()
        let (idle, _) = surface(recorded: true, remembered: Box())
        let (asking, _) = surface(recorded: false, remembered: Box())

        asking.toggleSession()
        await wait { asking.permissionSheetShowing }
        #expect(asking.permissionSheetShowing, "the sheet did not rise; this measurement would compare two idle screens")

        let withSheet = render(asking)
        let withoutSheet = render(idle)

        // The sheet's own ground is `surface-page` cream over the dark session ground, and
        // the bottom band is where it sits.
        let band = CGRect(x: 0, y: 480, width: Self.size.width, height: 364)
        let cream = withSheet.pixels(in: band).filter { $0.isNear(Tokens.Colour.surfacePage, tolerance: 24) }
        let creamWithout = withoutSheet.pixels(in: band).filter { $0.isNear(Tokens.Colour.surfacePage, tolerance: 24) }

        #expect(cream.count > 5_000,
                "the permission sheet is not painted — \(cream.count) surface-page pixels in the lower band")
        #expect(cream.count > creamWithout.count + 5_000,
                "the sheet adds no visible surface over the idle screen (\(cream.count) against \(creamWithout.count))")
    }

    private static let size = CGSize(width: Tokens.Layout.referenceWidth, height: 844)

    private func render(_ surface: SessionSurface) -> Bitmap {
        let renderer = ImageRenderer(
            content: SessionView(model: surface)
                .frame(width: Self.size.width, height: Self.size.height)
        )
        renderer.scale = 1
        guard let image = renderer.cgImage else {
            Issue.record("the session surface did not render")
            return Bitmap.empty
        }
        return Bitmap(image)
    }

    // MARK: - The copy is content

    /// Every string on 1b and on "AI & your data" comes through the content store.
    ///
    /// The wording is the owner's. A code constant would
    /// quietly foreclose the sign-off that has not happened. The wording itself is not the
    /// client's to hold: apart from the contract's "AI and your data", it arrives from the
    /// instance (Story 4.8).
    @Test("1b and 1g resolve every string through the content store")
    func theCopyIsContent() throws {
        for name in ["PermissionSheet.swift", "AIAndYourData.swift"] {
            let file = try ClientSource.file(name, under: "Session")
            #expect(!file.code.isEmpty, "\(name) was not found — this scan would pass vacuously")
            #expect(file.code.contains("ContentStore.shared("),
                    "\(name) draws no content — every member-facing string is a key (UX-DR34, NFR-18)")
        }
    }
}

// MARK: - The VoiceOver pass on 1b (TK-F4)

/// Surface 1b walked as VoiceOver walks it: hosted in a real window, element by element.
///
/// The permission rule is about what a member is shown before their words cross to a
/// provider, and a member with their eyes shut is shown it through this tree or not at all
/// (NFR-14, UX-DR31; EXPERIENCE.md "usable with eyes shut"). What is asserted is the order
/// — the disclosure before either control — and that nothing behind the sheet can be
/// reached, because a nav item VoiceOver could swipe to would be UX-DR12's third exit.
///
/// Conditional on the accessibility runtime for the reason `VoiceOverTests` gives, and
/// skipped visibly rather than softened when it is absent.
@MainActor
@Suite(.serialized, .enabled(if: AccessibilityRuntime.isActive, "the accessibility runtime is not active on this simulator, so SwiftUI builds no accessibility tree to walk. Enable it with: xcrun simctl spawn <udid> defaults write com.apple.Accessibility ApplicationAccessibilityEnabled -int 1 && xcrun simctl shutdown <udid> && xcrun simctl boot <udid>"))
struct PermissionSheetVoiceOverTests {

    /// A surface with the sheet up: no note on the device, and one tap.
    private func askingSurface() -> SessionSurface {
        let surface = SessionSurface(
            engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in false }
        )
        surface.toggleSession()
        #expect(surface.permissionSheetShowing, "the sheet did not rise, so this walk would measure the idle screen")
        return surface
    }

    @Test("VoiceOver reads the heading, the wording, then the grant, then the decline — all from content", .fixtureContent)
    func theSheetIsReadInOrder() {
        let elements = VoiceOverWalk.walk(SessionView(model: askingSurface()))
        let labels = elements.map(\.label)

        let heading = ContentStore.shared(.aidataTitle)
        let body = ContentStore.shared(.permissionVendorBody)
        let grant = ContentStore.shared(.permissionVendorGrant)
        let decline = ContentStore.shared(.permissionVendorDecline)

        // Each is announced, from the content row rather than from anything written here.
        guard
            let headingAt = labels.firstIndex(of: heading),
            let bodyAt = labels.firstIndex(of: body),
            let grantAt = labels.firstIndex(of: grant),
            let declineAt = labels.firstIndex(of: decline)
        else {
            Issue.record("VoiceOver does not reach every part of the sheet. Found: \(labels)")
            return
        }

        #expect(elements[headingAt].isHeader, "the sheet's heading is not announced as a heading")
        #expect(elements[grantAt].isButton, "\"\(grant)\" is not announced as a button")
        #expect(elements[declineAt].isButton, "\"\(decline)\" is not announced as a button")

        // The disclosure before either control: a member meets what they are agreeing to
        // before they meet the thing that agrees (NFR-14, UX-DR31).
        #expect(headingAt < bodyAt && bodyAt < grantAt && grantAt < declineAt,
                "the reading order is not heading, wording, grant, decline. Found: \(labels)")
    }

    /// Nothing behind the sheet is in the tree while it is up.
    ///
    /// UX-DR12: the two actions are the only exits, and a member who could swipe past the
    /// sheet into the nav or the session button would have found a third.
    @Test("the layer beneath the sheet is hidden from VoiceOver while it is up", .fixtureContent)
    func theLayerBeneathIsHidden() {
        let labels = VoiceOverWalk.walk(SessionView(model: askingSurface())).map(\.label)
        #expect(!labels.isEmpty, "the sheet exposes no accessibility elements at all")

        for (name, key) in [
            ("the disclosure eyebrow", ContentKey.sessionDisclosureEyebrow),
            ("the session button", .sessionIdleCaption),
            ("the session nav item", .navSession),
            ("the help nav item", .navHelp),
            ("the account nav item", .navAccount),
        ] {
            #expect(!labels.contains(ContentStore.shared(key)),
                    "\(name) is reachable by VoiceOver behind the permission sheet — a third exit (UX-DR12)")
        }
    }
}
