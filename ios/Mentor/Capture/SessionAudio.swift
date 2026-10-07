import AVFoundation
import Foundation
import Speech

/// The audio session, and the microphone permission that precedes it.
@MainActor
enum SessionAudio {

    /// Configures the audio session for a live session.
    ///
    /// **The audio session survives screen lock and app backgrounding
    /// while a session is live.** `.playAndRecord` with the `audio` background mode
    /// (Info.plist `UIBackgroundModes`) is what delivers that; without both, iOS
    /// suspends the app on lock and the session dies mid-sentence in the member's pocket.
    ///
    /// `.spokenAudio` and `.voiceChat` are the mode and options for a conversation rather
    /// than for playback: echo cancellation on, so the coach's own voice coming out of
    /// the speaker is not heard by the recogniser as the member speaking. Without it the
    /// open-mic loop talks to itself.
    static func activate() throws {
        let session = AVAudioSession.sharedInstance()
        try session.setCategory(
            .playAndRecord,
            mode: .voiceChat,
            options: [.duckOthers, .defaultToSpeaker, .allowBluetoothHFP]
        )
        try session.setActive(true, options: [])
    }

    /// Releases the audio session at session end.
    static func deactivate() {
        try? AVAudioSession.sharedInstance().setActive(
            false,
            options: [.notifyOthersOnDeactivation]
        )
    }
}

/// Microphone permission, requested at the moment of first need (task C5).
///
/// # Not isolated, deliberately
///
/// Both permission requests below hand a closure to a framework, and the framework calls
/// it back on a queue of its own choosing. Written inside an isolated type, Swift compiles
/// an executor check into the top of that closure; the check runs on the framework's queue,
/// finds the wrong executor, and traps — the same failure that killed the app on the
/// microphone tap. Neither of these touches UI state, so neither needs isolation, and
/// **neither may be given any**.
enum MicrophoneAccess {

    enum Decision {
        case granted
        case denied
    }

    /// Asks for microphone access, prompting the member if they have not been asked.
    ///
    /// # The ordering story 1.2 marked as temporary is CLOSED (story 1.8)
    ///
    /// At story 1.2 this prompt was the first thing a member saw when they tapped to
    /// begin, and that was recorded here as not the contract's final ordering. It is no
    /// longer the ordering. The vendor-permission sheet now comes first, and
    /// this call is reached only from `SessionSurface.beginSession`, which in turn is
    /// reached only after a grant has been recorded with the server or is already noted on
    /// this device (epics 1.8 AC #3; EXPERIENCE.md's "Mic permission (OS)" state pattern:
    /// "OS prompt at the moment of first need", after the vendor-permission sheet).
    ///
    /// The server-side counterpart is separate and independent: no turn reaches the vendor
    /// without the recorded permission, whatever any client believes (as
    /// seamcheck held the placement (then assertion 18, retired at story 1.3 with the
    /// composition root)).
    static func request() async -> Decision {
        await withCheckedContinuation { continuation in
            AVAudioApplication.requestRecordPermission { granted in
                continuation.resume(returning: granted ? .granted : .denied)
            }
        }
    }

    /// What the system currently thinks, without prompting.
    static var current: Decision {
        switch AVAudioApplication.shared.recordPermission {
        case .granted: .granted
        default: .denied
        }
    }
}

/// Speech recognition permission, requested at the moment of first need alongside the
/// microphone (task C5).
///
/// # Why this is separate from the microphone, and why its absence was invisible
///
/// iOS treats hearing and understanding as two permissions. The microphone one is
/// obvious: deny it and there is no audio. This one is not, and that is the trap —
/// without it `SpeechTranscriber` does not fail, throw, or complain. It simply returns
/// no text, for ever, while the microphone light stays on. The session looks live, the
/// member talks, and nothing is ever heard.
///
/// It cost a device session to find, which is recorded here so the next platform does
/// not spend the same afternoon: story 1.3's Android capture module has the same pair of
/// permissions and the same silent failure mode.
///
/// This grants recognition **on this device**. `requiresOnDeviceRecognition`
/// is not consulted anywhere because SpeechAnalyzer is on-device by construction — the
/// waveform never leaves the phone, and there is no code path here that could send it.
///
/// Story 1.8's vendor-permission sheet now comes before this call, exactly as it does before
/// the microphone request. iOS has TWO OS prompts and BOTH moved behind the sheet: hearing
/// and understanding are two permissions, and a member who granted the vendor permission meets both only
/// afterwards, at the moment of first need.
///
/// Not isolated, for the reason recorded on `MicrophoneAccess`.
enum SpeechRecognitionAccess {

    static func request() async -> MicrophoneAccess.Decision {
        await withCheckedContinuation { continuation in
            SFSpeechRecognizer.requestAuthorization { status in
                continuation.resume(returning: status == .authorized ? .granted : .denied)
            }
        }
    }
}
