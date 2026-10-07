package example.mentor.capture

/**
 * What the engine needs from the microphone and the recogniser, and nothing more.
 *
 * The engine is the state machine and the two timers; the source is the audio and the
 * speech recognition. Splitting them is what makes the timer semantics
 * testable without a microphone — and it is the line this story asserts across platforms:
 * the iOS client has the same shape, so the mode never becomes an architecture.
 *
 * **No audio crosses this interface.** The engine receives words and speech-presence
 * events, never samples, never a level, never a buffer. The waveform is
 * deleted immediately and never leaves the phone, and inferring
 * from acoustics is forbidden — the client reads what was said, never how it sounded. Making that
 * structural rather than a rule to remember is the point of the interface's shape: there
 * is no type here that could carry a sample even if a later caller wanted one.
 */
interface SpeechSource {
    /** Where events are delivered. Set by the engine before [start]. */
    var onEvent: ((SpeechSourceEvent) -> Unit)?

    /** Opens the microphone and begins recognition. */
    suspend fun start()

    /**
     * Capture has closed for this turn — by silence — but the session continues.
     *
     * The recogniser is asked to finalise: audio it has taken in but not yet committed to
     * text must become words now, because the turn is about to be sent and those words
     * are its ending. Without this the tail of every turn is lost, and a short turn is
     * lost entirely — an empty turn, which the engine correctly declines to send, so
     * nothing reaches the server and no error anywhere says why.
     *
     * It does **not** stop the microphone: the design requires that speaking again
     * during the grace window resumes the turn, and a torn-down source could not hear it.
     */
    suspend fun finishTurn()

    /**
     * Stops the microphone and tears down recognition. After this returns, **nothing is
     * listening**.
     */
    suspend fun stop()
}

sealed interface SpeechSourceEvent {
    /** Voice activity began. On-device detection, threshold ours to set (TK-C3). */
    data object SpeechStarted : SpeechSourceEvent

    /** Voice activity ended. The engine's silence timer starts from here. */
    data object SpeechEnded : SpeechSourceEvent

    /**
     * Recognised text, finalised. Volatile partial results are not forwarded: the turn is
     * built from text the recogniser has committed to, so nothing heard wrongly and
     * corrected a moment later can reach the turn log.
     */
    data class Transcribed(val runs: List<TranscriptRun>) : SpeechSourceEvent
}

/**
 * How a confidence value was obtained. **Provenance is stored, never inferred** (TK-C7).
 *
 * This exists because Android and iOS do not agree on what a confidence value *is*, and
 * the pre-flight measured a third case that neither document anticipated: an API 34
 * device that declares word-level confidence requestable and returns none at all.
 */
enum class ConfidenceSource(val id: String) {
    /**
     * `SpeechRecognizer.CONFIDENCE_SCORES` — a float array parallel to
     * `RESULTS_RECOGNITION`, 0.0–1.0, documented as optional ("might not be provided").
     * Utterance-level: one value for a whole candidate string, not per word.
     */
    ANDROID_UTTERANCE_SCORES("android.CONFIDENCE_SCORES"),

    /**
     * `RecognitionPart.getConfidenceLevel()` (API 34+), requested with
     * `EXTRA_REQUEST_WORD_CONFIDENCE`. A **discrete five-level scale**, per word.
     */
    ANDROID_WORD_LEVEL("android.RecognitionPart.confidenceLevel"),

    /** The engine returned nothing. The absence is the datum. */
    NONE("none"),
}

/** The granularity a confidence value describes. */
enum class ConfidenceGranularity(val id: String) {
    /** One value for the whole recognised utterance. */
    UTTERANCE("utterance"),

    /** One value per recognised word. */
    WORD("word"),

    /** No value, so nothing to describe. */
    NONE("none"),
}

/**
 * One run of recognised text and how sure the recogniser was of it.
 *
 * NFR-13: per-segment recognition confidence is carried with the
 * turn, and confidence gates admissibility rather than conversation.
 *
 * ## Why this carries more than iOS's `{text, confidence}`
 *
 * iOS returns a **continuous 0–1 float per attributed-string run**. Android returns, at
 * best, either a discrete five-level constant per word or an optional utterance-level
 * float — and, as the pre-flight measured on an API 34 emulator, frequently neither.
 *
 * TK-C7 is explicit: store what the engine actually returned, with its provenance, and
 * **do not invent a numeric mapping from discrete levels to 0–1**. No admissibility
 * threshold is defined anywhere yet — that gate is story 2.3's — and it must be designed
 * against honest representations rather than a lossy conversion invented here. A
 * fabricated 0.6 for `MEDIUM` would arrive at that gate looking measured.
 *
 * So: [confidence] holds a real float or nothing; [level] holds a discrete level **by its
 * own name**, never converted; and [source] and [granularity] say which of the two, if
 * either, the engine supplied.
 *
 * **Absence and zero are different data.** The pre-flight found `CONFIDENCE_SCORES`
 * present as `0.0` where the engine had nothing to report; stored as a measured zero that
 * would read to 2.3's gate as the lowest possible confidence. A `-1` or an absent key
 * becomes [ConfidenceSource.NONE] here, and nulls, and says so.
 */
data class TranscriptRun(
    val text: String,
    /** A real 0–1 float, or null. **Never defaulted, never fabricated.** */
    val confidence: Float? = null,
    /** A discrete level by its own constant name, or null. **Never converted to a float.** */
    val level: String? = null,
    val source: ConfidenceSource = ConfidenceSource.NONE,
    val granularity: ConfidenceGranularity = ConfidenceGranularity.NONE,
) {
    init {
        require(!(confidence != null && level != null)) {
            "a run carries a float or a level, never both — which it was is the provenance"
        }
        require((source == ConfidenceSource.NONE) == (confidence == null && level == null)) {
            "source and value must agree: NONE means nothing was returned"
        }
    }
}
