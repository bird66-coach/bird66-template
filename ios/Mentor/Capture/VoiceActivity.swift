import Foundation

/// Voice activity, measured from the audio itself.
///
/// # Why this exists rather than `SpeechDetector`
///
/// Task C2 says on-device voice activity detection opens and closes capture, "threshold
/// ours to set". The first implementation read edges from Apple's `SpeechDetector`, whose
/// type and properties are exactly the right shape — `speechDetected`, a results sequence,
/// a sensitivity level — and which compiles and runs without complaint.
///
/// It never produces a result. Apple's own answer, on the developer forums: `SpeechDetector`
/// "only provides a result if there is an error (and if you also specify `reportResults:
/// true`)". It is not an event stream; it reports failures. Measured on device across a
/// full session: `vad: stream ended after 0 result(s), 0 with speech`.
///
/// The engine arms timer 1 only on a speech-ended edge, so with no edges the microphone
/// stayed open for ever and no turn was ever sent by silence. The type signature could not
/// have revealed that; only running it could.
///
/// # What this measures, and what it does not
///
/// Loudness, and nothing else. It has no idea whether a sound is speech, and does not
/// pretend to: it reports that the microphone is hearing something above a threshold. That
/// is what the two timers actually need — timer 1 asks "has the member stopped making
/// sound", and the recogniser separately decides what the sound was.
///
/// It holds no audio. A buffer is reduced to one number before this type
/// sees it, and that number is a level, never a sample. There is nowhere here to put a
/// waveform and nothing that could reconstruct one.
///
/// # Why it takes durations rather than a clock
///
/// Each buffer carries its own length in seconds, so the silence hold is measured in
/// audio time rather than wall-clock time. That makes the behaviour identical whether the
/// audio arrives in realtime from a microphone or all at once from a test, and it means
/// this type needs no clock, no scheduler and no test double to be exercised exactly.
struct VoiceActivity {

    /// The threshold, which task C2 makes ours.
    ///
    /// Two levels rather than one, deliberately: a single threshold flaps at the boundary,
    /// emitting an edge on every buffer while the room hovers around it. Sound must rise
    /// above `speechAbove` to count as started and fall below the lower `silenceBelow` to
    /// count as stopped, so the two states overlap and neither chatters.
    ///
    /// **These are the starting values and task F1 tunes them against a real voice**, in
    /// exactly the sense the two timer values are tuned. The failure modes are not
    /// symmetrical and it is worth knowing which way to move: too sensitive and room noise
    /// holds capture open so the member is never answered; too dull and a quiet speaker is
    /// cut off mid-thought.
    struct Configuration: Equatable, Sendable {
        /// Above this, in dBFS, the microphone is hearing something.
        var speechAbove: Float

        /// Below this, in dBFS, it is not. Lower than `speechAbove` — that gap is the
        /// hysteresis.
        var silenceBelow: Float

        /// How long it must stay below `silenceBelow` before a speech-ended edge is
        /// reported. Short on purpose: this debounces the gaps between words, and it is
        /// the engine's timer 1 that decides how much silence ends a turn. Making this
        /// longer would quietly add itself to the three seconds task C4 specifies.
        var silenceHold: TimeInterval

        static let standard = Configuration(
            speechAbove: -40,
            silenceBelow: -45,
            silenceHold: 0.2
        )
    }

    /// A change, reported only when the state actually changes.
    enum Edge: Equatable, Sendable {
        case speechStarted
        case speechEnded
    }

    private let configuration: Configuration
    private(set) var isSpeaking = false
    private var quiet: TimeInterval = 0

    init(configuration: Configuration = .standard) {
        self.configuration = configuration
    }

    /// Feeds one buffer's measurement in, and returns an edge if this is where the state
    /// turned over.
    ///
    /// Speech starts immediately on the first loud buffer, with no hold. That asymmetry is
    /// deliberate: a member speaking again during the grace window cancels the send,
    /// and making them prove it for a fifth of a second first would cut
    /// off the beginning of the thought they came back to say.
    mutating func observe(decibels: Float, seconds: TimeInterval) -> Edge? {
        if isSpeaking {
            guard decibels < configuration.silenceBelow else {
                quiet = 0
                return nil
            }
            quiet += seconds
            guard quiet >= configuration.silenceHold else { return nil }
            isSpeaking = false
            quiet = 0
            return .speechEnded
        } else {
            guard decibels > configuration.speechAbove else { return nil }
            isSpeaking = true
            quiet = 0
            return .speechStarted
        }
    }
}
