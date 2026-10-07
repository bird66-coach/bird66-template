import Foundation

/// What the engine needs from the microphone and the recogniser, and nothing more.
///
/// The engine is the state machine and the two timers; the source is the audio and the
/// speech recognition. Splitting them is what makes the timer semantics
/// testable without a microphone, and it is also the line story 1.3 will assert across
/// platforms: the Android capture module implements this same shape, so the mode never
/// becomes an architecture.
///
/// **No audio crosses this protocol.** The engine receives words and speech-presence
/// events, never samples, never a level, never a buffer. The waveform is
/// deleted immediately and never leaves the phone, and nothing may be inferred
/// from acoustics — the client reads what was said, never how it sounded. Making that
/// structural rather than a rule to remember is the point of the protocol's shape: there
/// is no type here that could carry a sample even if a later caller wanted one.
@MainActor
protocol SpeechSource: AnyObject {
    /// Where events are delivered. Set by the engine before `start()`.
    var onEvent: ((SpeechSourceEvent) -> Void)? { get set }

    /// Opens the microphone and begins recognition.
    func start() async throws

    /// Capture has closed for this turn — by silence — but the session continues.
    ///
    /// The recogniser is asked to finalise: audio it has taken in but not yet committed
    /// to text must be turned into words now, because the turn is about to be sent and
    /// those words are its ending. Without this the tail of every turn is lost, and a
    /// short turn is lost entirely — an empty turn, which the engine correctly declines
    /// to send, so nothing ever reaches the server and there is no error anywhere to say
    /// why.
    ///
    /// It does **not** stop the microphone: the design requires that speaking again
    /// during the grace window resumes the turn, and a torn-down source could not hear it.
    func finishTurn() async

    /// Stops the microphone and tears down recognition. After this returns, **nothing is
    /// listening** — which is the state the hold is about.
    func stop() async
}

enum SpeechSourceEvent: Equatable {
    /// Voice activity began. On-device VAD, threshold ours to set (task C2).
    case speechStarted

    /// Voice activity ended. The engine's silence timer starts from here.
    case speechEnded

    /// Recognised text, finalised. Volatile partial results are not forwarded: the turn
    /// is built from text the recogniser has committed to, so nothing that was heard
    /// wrongly and corrected a moment later can reach the turn log.
    case transcribed([TranscriptRun])
}

/// One run of recognised text and how sure the recogniser was of it.
///
/// NFR-13: per-segment recognition confidence is carried with the
/// turn. On this platform the granularity is the attributed-string run — Apple's
/// `SpeechTranscriber` attaches `AttributeScopes.SpeechAttributes.ConfidenceAttribute`
/// (a `Double`, 0–1) to each run of its result, which is what makes a run the segment
/// here.
///
/// `confidence` is **optional, and nil means the recogniser did not report one**. It is
/// not defaulted to 1.0 or to any other number. NFR-13 says do not silently drop the
/// field, and inventing a confident-looking value for a run that carried none would be
/// worse than dropping it: it would be a fabricated measurement flowing into the
/// admissibility gate that story 2.3 builds on top of it.
struct TranscriptRun: Equatable, Sendable, Codable {
    let text: String
    let confidence: Double?
}
