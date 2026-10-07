package example.mentor.capture

import android.content.Context
import android.os.Build
import android.os.Bundle
import android.speech.RecognitionListener
import android.speech.RecognitionPart
import android.speech.RecognizerIntent
import android.speech.SpeechRecognizer
import android.content.Intent
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * On-device speech recognition, and the place audio is actually kept on the device.
 *
 * ## The on-device path is the only path
 *
 * `SpeechRecognizer.createOnDeviceSpeechRecognizer(Context)` (API 31+), never
 * `createSpeechRecognizer(Context)` — whose default service implementation the platform
 * documents as "likely to stream audio to remote servers". The ASR is on-device by
 * rule, and audio never leaving the device is what defuses the biometric
 * and surveillance perimeter at a stroke.
 *
 * **A networked fallback is forbidden** (TK-C2). On a device where on-device recognition
 * is unavailable, capture cannot start: [start] throws, the surface raises a quiet notice,
 * and the session button stays never-disabled-looking (UX-DR6). Falling back to the
 * networked path would not be a degraded experience, it would be a breach.
 *
 * ## What the pre-flight measured, and why this code is shaped around it
 *
 * On a fresh install the language model is **supported but not installed**, and recognition
 * simply fails until it is fetched. So [prepare] runs `checkRecognitionSupport` and, if
 * nothing is installed, `triggerModelDownload` — verified end to end on the emulator, where
 * en-US went from `installedOnDevice=[]` to `[en-US]` and the recogniser then returned a
 * full sentence verbatim.
 *
 * ## No audio crosses out of this file
 *
 * [SpeechSource] carries words and speech-presence edges and nothing else. There is no
 * `AudioRecord` here, no buffer retained, no file written, and **no upload path anywhere,
 * even disabled** — the cohort capability is born in Epic 6 under a two-sided guard
 * and does not exist yet (until that guard exists this protection is architectural:
 * "the upload capability did not exist and so could not fail").
 */
class OnDeviceSpeechSource(
    private val context: Context,
    private val languageTag: String = "en-US",
) : SpeechSource {

    override var onEvent: ((SpeechSourceEvent) -> Unit)? = null

    private var recognizer: SpeechRecognizer? = null
    private var listening = false

    /** Whether WORDS are in progress, so edges are not doubled. See [onPartialResults]. */
    private var speaking = false

    /**
     * The most recent partial text of the utterance in flight.
     *
     * **This engine's final result carries no text.** Measured against a real voice on the
     * emulator: `onPartialResults` built the sentence up word by word and then
     * `onResults` arrived with `texts=null`. The same happened in the standalone probe.
     * So the last partial IS the finalised text here, and keeping it is the only way words
     * reach a turn at all.
     */
    private var latestPartial: String? = null

    class Unavailable(message: String) : Exception(message)

    override suspend fun start(): Unit = withContext(Dispatchers.Main) {
        if (listening) return@withContext
        if (!SpeechRecognizer.isOnDeviceRecognitionAvailable(context)) {
            // TK-C2: no networked fallback. This is a breach boundary, not a degradation.
            throw Unavailable("on-device recognition is unavailable on this device")
        }
        val r = recognizer ?: SpeechRecognizer.createOnDeviceSpeechRecognizer(context).also {
            recognizer = it
            it.setRecognitionListener(listener)
        }
        listening = true
        speaking = false
        CaptureLog.event("source: startListening")
        r.startListening(recognitionIntent())
    }

    override suspend fun finishTurn(): Unit = withContext(Dispatchers.Main) {
        // Ask the recogniser to commit what it has heard WITHOUT tearing down the
        // microphone: the design requires that speaking again during grace resumes
        // the turn, and a stopped source could not hear it. `stopListening` is exactly
        // that — end of input, finalise, keep the object alive.
        CaptureLog.event("source: finishTurn (stopListening)")
        recognizer?.stopListening()
    }

    override suspend fun stop(): Unit = withContext(Dispatchers.Main) {
        // After this, NOTHING IS LISTENING.
        CaptureLog.event("source: stop")
        listening = false
        recognizer?.cancel()
        recognizer?.destroy()
        recognizer = null
    }

    /**
     * Confirms the language model is present, downloading it if it is not.
     *
     * Returns the installed languages so a caller can log the shape. Called before the
     * first session rather than at every start: the download is a one-off and
     * `checkRecognitionSupport` is a bound service call.
     */
    suspend fun prepare(): List<String> = withContext(Dispatchers.Main) {
        if (!SpeechRecognizer.isOnDeviceRecognitionAvailable(context)) {
            throw Unavailable("on-device recognition is unavailable on this device")
        }
        val r = recognizer ?: SpeechRecognizer.createOnDeviceSpeechRecognizer(context).also {
            recognizer = it
            it.setRecognitionListener(listener)
        }
        val support = CompletableDeferred<List<String>>()
        r.checkRecognitionSupport(
            recognitionIntent(),
            context.mainExecutor,
            object : android.speech.RecognitionSupportCallback {
                override fun onSupportResult(recognitionSupport: android.speech.RecognitionSupport) {
                    val installed = recognitionSupport.installedOnDeviceLanguages
                    CaptureLog.event(
                        "support: installed=${installed.size} pending=" +
                            "${recognitionSupport.pendingOnDeviceLanguages.size} " +
                            "supported=${recognitionSupport.supportedOnDeviceLanguages.size}"
                    )
                    if (installed.isEmpty()) {
                        // Supported but not installed is the ordinary state of a fresh
                        // device, not an error. Measured on the emulator.
                        CaptureLog.event("support: no installed language, triggering download")
                        r.triggerModelDownload(
                            recognitionIntent(),
                            context.mainExecutor,
                            object : android.speech.ModelDownloadListener {
                                override fun onProgress(completedPercent: Int) {}
                                override fun onSuccess() {
                                    CaptureLog.event("support: model download SUCCESS")
                                    if (!support.isCompleted) support.complete(listOf(languageTag))
                                }
                                override fun onScheduled() {
                                    CaptureLog.event("support: model download scheduled (deferred)")
                                    if (!support.isCompleted) support.complete(emptyList())
                                }
                                override fun onError(error: Int) {
                                    CaptureLog.event("support: model download error $error")
                                    if (!support.isCompleted) support.complete(emptyList())
                                }
                            },
                        )
                    } else {
                        support.complete(installed)
                    }
                }

                override fun onError(error: Int) {
                    CaptureLog.event("support: checkRecognitionSupport error $error")
                    if (!support.isCompleted) support.complete(emptyList())
                }
            },
        )
        support.await()
    }

    private fun recognitionIntent(): Intent =
        Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
            putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            putExtra(RecognizerIntent.EXTRA_LANGUAGE, languageTag)
            // Belt and braces alongside the on-device factory: this intent must never be
            // satisfied by a networked service.
            putExtra(RecognizerIntent.EXTRA_PREFER_OFFLINE, true)
            putExtra(RecognizerIntent.EXTRA_REQUEST_WORD_CONFIDENCE, true)
            putExtra(RecognizerIntent.EXTRA_REQUEST_WORD_TIMING, true)
            putExtra(
                RecognizerIntent.EXTRA_ENABLE_FORMATTING,
                RecognizerIntent.FORMATTING_OPTIMIZE_QUALITY,
            )
            putExtra(
                RecognizerIntent.EXTRA_SPEECH_INPUT_COMPLETE_SILENCE_LENGTH_MILLIS,
                ENGINE_ENDPOINT_SILENCE_MS,
            )
            putExtra(
                RecognizerIntent.EXTRA_SPEECH_INPUT_POSSIBLY_COMPLETE_SILENCE_LENGTH_MILLIS,
                ENGINE_ENDPOINT_SILENCE_MS,
            )
        }

    private val listener = object : RecognitionListener {
        override fun onReadyForSpeech(params: Bundle?) {
            CaptureLog.event("source: onReadyForSpeech")
        }

        /**
         * The engine heard **sound**. Deliberately NOT treated as speech.
         *
         * With a sensitive microphone this fires on room noise, and it fired on every
         * re-arm of the open-mic loop — each one cancelling timer 1, so capture could
         * never close and no turn could ever be sent. Words are the signal that a member
         * is speaking; loudness is not. See [onPartialResults].
         */
        override fun onBeginningOfSpeech() {
            CaptureLog.event("source: sound detected (not treated as speech)")
        }

        /**
         * Deliberately empty.
         *
         * `onRmsChanged` was the level gate here, with two thresholds and a hold, chosen
         * so that timer 1's threshold would be **ours** rather than the engine's — which
         * is what TK-C3 asks for.
         *
         * **It does not work on this engine.** Measured on a real microphone through the
         * emulator: roughly **0.7 callbacks per second**, four samples across
         * fifty-seven seconds. The values were right — the full documented −2 to 10 range
         * appeared — but a gate cannot be built on a signal that arrives less than once a
         * second. `speaking` went true on the first sample above the threshold and never
         * came back down, so **`SpeechEnded` never fired, timer 1 never armed, capture
         * never closed, and no turn was ever sent.** The member spoke and heard nothing
         * back, because nothing had been sent.
         *
         * That is `SpeechDetector` again in a new costume: an API whose type and values
         * are exactly right and whose runtime behaviour cannot do the job, discovered only
         * by running it against a real voice. It is the third time in this project.
         */
        override fun onRmsChanged(rmsdB: Float) = Unit

        override fun onBufferReceived(buffer: ByteArray?) {
            // Deliberately empty, and deliberately present so that its
            // emptiness is visible. This callback is the one place raw audio is handed to
            // the app, and nothing is done with it: not stored, not measured, not copied,
            // not passed on. There is no code path from here to a file or to the network.
        }

        /**
         * The recogniser has stopped hearing speech. This is the **edge**, not the
         * threshold.
         *
         * TK-C3 warns that the recogniser's internal silence detection must not *silently*
         * become timer 1. It does not, and the distinction is real rather than a form of
         * words:
         *
         *  - The engine is asked to endpoint after [ENGINE_ENDPOINT_SILENCE_MS], a short
         *    value set explicitly below. That is **detection latency** — how quickly it
         *    tells us the member stopped making sound.
         *  - **Timer 1 is still ours and still the decision.** `silenceClosesCapture`
         *    (3s, `CaptureTiming`) runs from this edge, and the member speaking again
         *    during it cancels it and resumes the same turn.
         *
         * The honest consequence, recorded rather than hidden: the effective
         * speech-to-capture-close is the engine's latency **plus** timer 1, so about
         * 3.5s rather than 3s. TK-F1's tuning must account for that, and it is a number
         * someone chose rather than one that arrived by accident.
         */
        override fun onEndOfSpeech() {
            CaptureLog.event("source: engine reports end of utterance")
            commitUtterance()
        }

        override fun onError(error: Int) {
            CaptureLog.event("source: onError $error")
            // NO_MATCH after words were heard is this engine's ordinary way of ending an
            // utterance whose final result is empty. The words are not lost.
            commitUtterance()
            // ERROR_NO_MATCH and ERROR_SPEECH_TIMEOUT are ordinary in an open-mic loop:
            // they mean this utterance carried nothing, not that the session is over. The
            // recogniser stops after either, so the loop re-arms — which is what keeps
            // open-mic open, and it is kept INSIDE the capture module (TK-C3).
            if (listening) rearm()
        }

        override fun onResults(results: Bundle?) {
            emit(results, "onResults")
            commitUtterance()
            // One utterance per `startListening`, so the open-mic loop re-arms here too.
            if (listening) rearm()
        }

        /**
         * Words, arriving as the engine revises them — and on this engine, **the only
         * place words arrive at all**.
         *
         * The original design forwarded nothing from here, so that a turn was built only
         * from text the recogniser had committed to and nothing heard wrongly could reach
         * the turn log. That is the right instinct and it is what iOS does, where
         * `SpeechTranscriber` delivers finalised runs.
         *
         * It does not survive this engine: `onResults` returns `texts=null` and every word
         * comes through here. Ignoring partials meant the app never saw a single word, the
         * member spoke and heard nothing back, and nothing in any log said why — the turn
         * simply never existed.
         *
         * So the LATEST partial is kept and committed once, when the utterance ends. The
         * original guarantee is preserved where it matters: **nothing is emitted to the
         * engine mid-utterance**, so a word heard wrongly and corrected a moment later is
         * overwritten rather than logged. What is committed is the engine's last word on
         * the utterance, which is the closest thing to a finalised result it offers.
         *
         * The first partial carrying text is also what raises `SpeechStarted`. Words are
         * the evidence that a member is speaking; loudness is not.
         */
        override fun onPartialResults(partialResults: Bundle?) {
            val text = partialResults
                ?.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)
                ?.firstOrNull()
                ?.takeIf { it.isNotBlank() }
                ?: return

            latestPartial = text
            if (!speaking) {
                speaking = true
                CaptureLog.event("source: words started")
                onEvent?.invoke(SpeechSourceEvent.SpeechStarted)
            }
        }

        override fun onSegmentResults(segmentResults: Bundle) {
            emit(segmentResults, "onSegmentResults")
        }

        override fun onEndOfSegmentedSession() {}

        override fun onEvent(eventType: Int, params: Bundle?) {}
    }

    /**
     * Ends the utterance in flight: commits the last partial if the engine gave no final
     * text, and raises `SpeechEnded` so **timer 1 — which is ours — starts running**.
     *
     * Safe to call more than once; this engine reports the end of an utterance through
     * several callbacks and sometimes through the same one twice.
     */
    private fun commitUtterance() {
        val pending = latestPartial
        latestPartial = null
        if (pending != null) {
            CaptureLog.event("source: committing ${pending.length} char(s) from the last partial")
            // No confidence: this engine attaches none to a partial, and NOTHING is
            // invented for it (TK-C7). The absence is the datum.
            onEvent?.invoke(SpeechSourceEvent.Transcribed(listOf(TranscriptRun(text = pending))))
        }
        if (!speaking) return
        speaking = false
        CaptureLog.event("source: words ended -> timer 1 is ours from here")
        onEvent?.invoke(SpeechSourceEvent.SpeechEnded)
    }

    private fun rearm() {
        val r = recognizer ?: return
        CaptureLog.event("source: re-arming for the open-mic loop")
        r.startListening(recognitionIntent())
    }

    /**
     * Reads what the engine actually returned and hands it on with its provenance.
     *
     * **Nothing is fabricated and nothing is converted** (TK-C7). Where the engine reports
     * no confidence — an absent key, a `-1`, or `CONFIDENCE_LEVEL_UNKNOWN` — the run
     * carries [ConfidenceSource.NONE] and both value fields stay null. The pre-flight
     * found `CONFIDENCE_SCORES` present as `0.0` where the engine had nothing to say;
     * stored as a measured zero that would read to story 2.3's admissibility gate as the
     * lowest possible confidence, which is the opposite of the truth.
     */
    private fun emit(bundle: Bundle?, from: String) {
        if (bundle == null) return
        val texts = bundle.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)
        if (texts.isNullOrEmpty()) {
            CaptureLog.event("source: $from with no text")
            return
        }

        val parts: List<RecognitionPart>? =
            if (Build.VERSION.SDK_INT >= 34) {
                @Suppress("DEPRECATION")
                bundle.getParcelableArrayList(SpeechRecognizer.RECOGNITION_PARTS, RecognitionPart::class.java)
            } else {
                null
            }

        val runs: List<TranscriptRun> = if (!parts.isNullOrEmpty()) {
            parts.map { part ->
                val level = part.confidenceLevel
                if (level == RecognitionPart.CONFIDENCE_LEVEL_UNKNOWN) {
                    TranscriptRun(text = part.rawText)
                } else {
                    TranscriptRun(
                        text = part.rawText,
                        // The discrete constant BY NAME. Converting five levels into a
                        // float would invent a measurement, and TK-C7 forbids it.
                        level = levelName(level),
                        source = ConfidenceSource.ANDROID_WORD_LEVEL,
                        granularity = ConfidenceGranularity.WORD,
                    )
                }
            }
        } else {
            val scores = bundle.getFloatArray(SpeechRecognizer.CONFIDENCE_SCORES)
            val best = texts.first()
            val score = scores?.firstOrNull()
            if (score == null || score < 0f) {
                // Absent, or the documented -1 for "unavailable". The absence IS the datum.
                listOf(TranscriptRun(text = best))
            } else {
                listOf(
                    TranscriptRun(
                        text = best,
                        confidence = score,
                        source = ConfidenceSource.ANDROID_UTTERANCE_SCORES,
                        granularity = ConfidenceGranularity.UTTERANCE,
                    )
                )
            }
        }

        // Counts and provenance, never words.
        val withValue = runs.count { it.source != ConfidenceSource.NONE }
        CaptureLog.event(
            "source: $from -> ${runs.size} run(s), $withValue with confidence " +
                "(${runs.firstOrNull()?.source?.id ?: "none"})"
        )
        onEvent?.invoke(SpeechSourceEvent.Transcribed(runs))
    }

    private fun levelName(level: Int): String = when (level) {
        RecognitionPart.CONFIDENCE_LEVEL_LOW -> "LOW"
        RecognitionPart.CONFIDENCE_LEVEL_MEDIUM_LOW -> "MEDIUM_LOW"
        RecognitionPart.CONFIDENCE_LEVEL_MEDIUM -> "MEDIUM"
        RecognitionPart.CONFIDENCE_LEVEL_MEDIUM_HIGH -> "MEDIUM_HIGH"
        RecognitionPart.CONFIDENCE_LEVEL_HIGH -> "HIGH"
        else -> "UNKNOWN"
    }

    private companion object {
        /**
         * How long the ENGINE waits before reporting that speech ended. Detection
         * latency, not the threshold — timer 1 is the threshold and lives in
         * [CaptureTiming], where TK-C4 requires it to be single-point configuration.
         *
         * Kept short so it adds little to the effective close, and set explicitly so the
         * engine's own default cannot become a number nobody chose.
         */
        /**
         * How long the ENGINE waits before reporting that speech ended. Detection
         * latency, not the threshold — timer 1 is the threshold and lives in
         * [CaptureTiming], where TK-C4 requires it to be single-point configuration.
         *
         * **It is an `Int`, and that is not a detail.** `RecognizerIntent`'s millisecond
         * extras are read with `getIntExtra`. A Kotlin `Long` — which `4000L` silently is
         * — makes the recognition service throw a `ClassCastException` internally and
         * **fall back to 0**, so the engine endpoints instantly and returns NO_MATCH on
         * every utterance. Nothing appears in the app's own log; the only evidence is a
         * `W Bundle` line in the SERVICE's log saying "expected Integer but value was a
         * java.lang.Long. The default value 0 was returned."
         *
         * It cost an hour and several rounds of tuning values that were being discarded
         * before they arrived.
         */
        const val ENGINE_ENDPOINT_SILENCE_MS: Int = 1500
    }
}
