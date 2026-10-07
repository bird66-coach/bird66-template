import Foundation
import Testing
@testable import Mentor

/// The session surface's own behaviour: what a tap does, and what happens when the
/// microphone is refused.
@MainActor
struct SessionSurfaceTests {

    private func surface(
        permission: MicrophoneAccess.Decision,
        speechPermission: MicrophoneAccess.Decision? = nil,
        audioFails: Bool = false,
        permissionRecorded: Bool = true
    ) -> (SessionSurface, FakeSpeechSource) {
        let source = FakeSpeechSource()
        let surface = SessionSurface(
            engine: CaptureEngine(source: source, scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { permission },
            requestSpeechRecognition: { speechPermission ?? permission },
            activateAudio: {
                if audioFails { throw CancellationError() }
            },
            // Story 1.8: these tests assert the OS-prompt path, which is now reached only
            // after the permission grant. The surface behaves as a device that has
            // already recorded one, so each test keeps asserting what it was written to
            // assert. The sheet's own behaviour is PermissionSheetTests'.
            permissionIsGranted: { _ in permissionRecorded }
        )
        return (surface, source)
    }

    @Test("granting the microphone starts the session")
    func grantedStartsSession() async {
        let (surface, source) = surface(permission: .granted)
        surface.toggleSession()
        await Task.yield()
        await Task.yield()

        #expect(surface.isLive)
        #expect(surface.microphoneDenied == false)
        #expect(source.isRunning)
    }

    /// UX-DR6's closing clause: the session button is never disabled-looking. A refusal
    /// raises the relevant notice — it does not grey the button out, and it does not put
    /// a modal in the member's way (EXPERIENCE.md state pattern).
    @Test("refusing the microphone raises a quiet notice and starts nothing")
    func refusedRaisesNotice() async {
        let (surface, source) = surface(permission: .denied)
        surface.toggleSession()
        await Task.yield()
        await Task.yield()

        #expect(surface.microphoneDenied)
        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
    }

    /// The failure that cost a device session: `SpeechTranscriber` does not complain when
    /// speech recognition is unauthorised. It returns no text, for ever, while the
    /// microphone stays open — so the screen looks live and nothing is ever heard.
    ///
    /// Asserted here because there is no symptom to notice by hand. The permission was
    /// simply never requested, and every manual test looked like "it went live but said
    /// nothing".
    @Test("refusing speech recognition raises its own notice and starts nothing")
    func speechRefusedRaisesItsOwnNotice() async {
        let (surface, source) = surface(permission: .granted, speechPermission: .denied)
        surface.toggleSession()
        await Task.yield()
        await Task.yield()

        #expect(surface.speechRecognitionDenied)
        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
        // Not the microphone's notice: the microphone was granted, and sending a member
        // to the wrong switch is worse than saying nothing.
        #expect(surface.microphoneDenied == false)
    }

    @Test("a session that cannot bring up audio claims nothing and leaves nothing running")
    func audioFailureLeavesNothingLive() async {
        let (surface, source) = surface(permission: .granted, audioFails: true)
        surface.toggleSession()
        await Task.yield()
        await Task.yield()

        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
    }

    /// Nothing keeps listening behind a screen the member is no longer on.
    @Test("navigating away from the session surface ends the session")
    func leavingEndsTheSession() async {
        let (surface, source) = surface(permission: .granted)
        surface.toggleSession()
        await Task.yield()
        await Task.yield()
        #expect(surface.isLive)

        surface.go(.help)
        await Task.yield()
        await Task.yield()

        #expect(surface.isLive == false)
        #expect(source.isRunning == false)
        #expect(surface.destination == .help)
    }
}
