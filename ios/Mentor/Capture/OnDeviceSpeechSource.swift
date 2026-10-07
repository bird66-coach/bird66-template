import AVFoundation
import Foundation
import Speech

/// The microphone and the recogniser, both entirely on device.
///
/// **The waveform is deleted immediately and never
/// leaves the phone.** That is structural here rather than a rule someone remembers:
///
///   - Buffers go from the tap straight into the analyser's input stream and are released
///     when that stream releases them. Nothing is retained, accumulated, or copied aside.
///   - **Nothing is written to durable storage.** There is no file handle, no `Data`
///     being appended to, no cache directory in this file.
///   - **There is no upload path anywhere in the client.** Not disabled, not behind a
///     flag — absent. Epic 6 births the cohort upload under its two-sided guard, and
///     until that story exists this capability must not, because the principle is that
///     a disabled capability is a capability.
///   - **No acoustic feature is extracted.** Emotion and prosody inference are
///     forbidden, and so is speaker identification; the client reads what was
///     said, never how it sounded. `SpeechDetector` reports a boolean — speech is present
///     or it is not — and that is the only acoustic fact that crosses into the engine.
///
/// Apple SpeechAnalyzer is the decided stack and
/// is not reopened here. It is iOS 26+, which is what sets the app's
/// minimum deployment target.
/// # Why the work is not on the main actor
///
/// This type is main-actor isolated because `SpeechSource` is — the engine that drives it
/// is a state machine the UI reads, and one isolation domain there is simpler than a lock.
/// **The audio and recognition themselves are not**, and that is not a preference:
///
///   - Frameworks in this path assert which queue they are on and trap when it is the
///     wrong one. Running them on the main thread killed the app on device with
///     `BUG IN CLIENT OF LIBDISPATCH: Assertion failed` — intermittently, because it
///     depended on which call got there first.
///   - Two `for await` loops consume recogniser output for as long as a session lasts.
///     On the main actor they compete with the interface, and the interface loses: the
///     session button stopped responding to taps entirely while capture was open.
///
/// So `Recogniser` below is an actor with its own isolation, and events hop to the main
/// actor once, at the boundary, where the engine expects them.
@MainActor
final class OnDeviceSpeechSource: SpeechSource {

    var onEvent: ((SpeechSourceEvent) -> Void)?

    private let recogniser = Recogniser()

    func start() async throws {
        try await recogniser.start { [weak self] event in
            Task { @MainActor in self?.onEvent?(event) }
        }
    }

    func finishTurn() async {
        await recogniser.finishTurn()
    }

    func stop() async {
        await recogniser.stop()
    }
}

/// The microphone and the recogniser, off the main thread.
actor Recogniser {

    private var tap: AudioTap?
    private var analyzer: SpeechAnalyzer?
    private var transcriber: SpeechTranscriber?
    private var detector: SpeechDetector?
    private var inputContinuation: AsyncStream<AnalyzerInput>.Continuation?
    private var levelContinuation: AsyncStream<AudioTap.Level>.Continuation?
    private var resultTasks: [Task<Void, Never>] = []

    /// `SpeechDetector`'s sensitivity, which governs how it gates the transcriber inside
    /// the analyser. It is **not** what opens and closes capture — that is `VoiceActivity`,
    /// measured from the audio, for the reasons recorded there.
    private static let sensitivity: SpeechDetector.SensitivityLevel = .medium

    enum Failure: Error {
        case localeNotSupported(Locale)
        case noCompatibleAudioFormat
    }

    // MARK: - Lifecycle

    private var emit: (@Sendable (SpeechSourceEvent) -> Void)?

    func start(onEvent: @escaping @Sendable (SpeechSourceEvent) -> Void) async throws {
        guard analyzer == nil else { return }
        emit = onEvent

        let locale = try await Self.supportedLocale()

        // `.transcriptionConfidence` is what NFR-13 rests on: each run of the result's
        // AttributedString then carries a 0–1 confidence for its text.
        // Verified against the iOS 26 SDK, not assumed.
        let transcriber = SpeechTranscriber(
            locale: locale,
            transcriptionOptions: [],
            reportingOptions: [],
            attributeOptions: [.transcriptionConfidence]
        )
        // On-device voice activity detection, which is what opens and closes capture.
        let detector = SpeechDetector(
            detectionOptions: .init(sensitivityLevel: Self.sensitivity),
            reportResults: true
        )

        let modules: [any SpeechModule] = [transcriber, detector]
        CaptureLog.event("locale \(locale.identifier); installing speech assets if needed")
        try await Self.installAssetsIfNeeded(for: modules)
        CaptureLog.event("speech assets ready")

        let (stream, continuation) = AsyncStream<AnalyzerInput>.makeStream()
        let analyzer = SpeechAnalyzer(modules: modules)

        guard let analysisFormat = await SpeechAnalyzer.bestAvailableAudioFormat(
            compatibleWith: modules
        ) else {
            throw Failure.noCompatibleAudioFormat
        }

        self.transcriber = transcriber
        self.detector = detector
        self.analyzer = analyzer
        self.inputContinuation = continuation

        observe(transcriber: transcriber)
        observe(detector: detector)

        try await analyzer.start(inputSequence: stream)
        try startAudio(convertingTo: analysisFormat)
        CaptureLog.event("analyzer started; microphone open at \(analysisFormat.sampleRate)Hz")
    }

    /// Finalise what has been heard so far, without stopping the microphone.
    func finishTurn() async {
        // `finalize(through: nil)` commits everything taken in up to now. The audio path
        // stays up, so the grace window can still hear the member change their mind.
        CaptureLog.event("finalising")
        do { try await analyzer?.finalize(through: nil) } catch {
            CaptureLog.failure("finalise failed", error)
        }
    }

    func stop() async {
        // Order matters: the microphone goes first. Everything after this line is
        // teardown of things that can no longer receive anything, which is what makes
        // "nothing is left listening" true at every instant rather than eventually.
        tap?.stop()
        tap = nil

        inputContinuation?.finish()
        inputContinuation = nil

        levelContinuation?.finish()
        levelContinuation = nil

        for task in resultTasks { task.cancel() }
        resultTasks = []

        if let analyzer {
            // Not `finalizeAndFinish`: the member has gone or been held, so there is
            // nothing to be gained by grinding out a last transcription of audio nobody
            // will hear an answer to.
            await analyzer.cancelAndFinishNow()
        }
        analyzer = nil
        transcriber = nil
        detector = nil
        // Cleared last. Nothing may be delivered after stop() returns — that is what
        // "nothing is left listening" means at this boundary.
        emit = nil
    }

    private func deliver(_ event: SpeechSourceEvent) {
        emit?(event)
    }

    // MARK: - Audio

    /// Starts the microphone.
    ///
    /// The tap itself lives in `AudioTap`, which is **not isolated to anything**, and
    /// that is the whole point rather than a style choice — see the note on that type.
    private func startAudio(convertingTo analysisFormat: AVAudioFormat) throws {
        guard let continuation = inputContinuation else { return }

        let (levels, levelContinuation) = AsyncStream<AudioTap.Level>.makeStream()
        self.levelContinuation = levelContinuation
        observe(levels: levels)

        let tap = AudioTap()
        self.tap = tap
        try tap.start(
            analysisFormat: analysisFormat,
            yield: { input in continuation.yield(input) },
            level: { measured in levelContinuation.yield(measured) }
        )
    }

    /// Turns the stream of buffer loudness into the speech edges the engine arms its
    /// timers on.
    ///
    /// This is the capture module's voice activity detection, and it is ours (task C2).
    /// The reasoning, and the measured reason it is not `SpeechDetector`, is in
    /// `VoiceActivity`.
    private func observe(levels: AsyncStream<AudioTap.Level>) {
        let task = Task { [weak self] in
            var activity = VoiceActivity()
            var measured = 0
            for await level in levels {
                guard let self else { return }
                measured += 1
                if measured == 1 {
                    // The first measurement, so a microphone delivering buffers that
                    // cannot be measured is visible immediately rather than as a session
                    // that mysteriously never closes capture.
                    CaptureLog.event("vad: measuring (first buffer \(Int(level.decibels)) dBFS)")
                }
                guard let edge = activity.observe(
                    decibels: level.decibels,
                    seconds: level.seconds
                ) else { continue }
                await self.deliver(edge == .speechStarted ? .speechStarted : .speechEnded)
            }
            CaptureLog.event("vad: measured \(measured) buffer(s)")
        }
        resultTasks.append(task)
    }

    /// The microphone, and the one piece of this file that belongs to no actor.
    ///
    /// # Why this is not isolated, and must never become isolated
    ///
    /// AVFAudio calls a tap block on its own realtime queue
    /// (`RealtimeMessenger.mServiceQueue`). If the block is written inside an isolated
    /// context — a `@MainActor` type, or an actor — Swift compiles an executor check into
    /// the top of it. That check runs on the audio queue, finds it is not the expected
    /// executor, and traps:
    ///
    ///     _swift_task_checkIsolatedSwift
    ///     swift_task_isCurrentExecutorWithFlags
    ///     closure #1 in ...startAudio(convertingTo:)
    ///     AVAudioNodeTap::TapMessage::RealtimeMessenger_Perform()
    ///
    /// That killed the app on device, intermittently, on the first tap. Moving the work
    /// from the main actor to a private actor did **not** fix it and could not: it
    /// changed which executor the block demanded, not the fact that it demanded one.
    ///
    /// So this type is a plain `Sendable` class with no isolation. The block captures
    /// only this object and a `@Sendable` closure, touches no isolated state, and
    /// therefore needs no check. **Do not give this type an actor, and do not move its
    /// tap block into one** — the failure is a crash on real hardware that no simulator
    /// and no unit test will reproduce.
    ///
    /// It also holds no audio between calls. There is no buffer property
    /// here and nowhere to put one.
    final class AudioTap: @unchecked Sendable {
        private let engine = AVAudioEngine()
        private var converter: AVAudioConverter?
        private var analysisFormat: AVAudioFormat?

        enum Failure: Error {
            /// The microphone was not ready. Carries the format that was refused, because
            /// "audio failed" without the numbers is not a diagnosis.
            case inputUnavailable(sampleRate: Double, channels: AVAudioChannelCount)
        }

        /// One buffer's loudness in dBFS, and how much audio time it covered.
        ///
        /// `nil` when the buffer cannot be measured, which is never silently read as
        /// silence — silence would close capture on every turn, and a measurement that is
        /// absent is not a measurement that came back quiet.
        struct Level: Sendable {
            let decibels: Float
            let seconds: TimeInterval
        }

        func start(
            analysisFormat: AVAudioFormat,
            yield: @escaping @Sendable (AnalyzerInput) -> Void,
            level: @escaping @Sendable (Level) -> Void
        ) throws {
            let input = engine.inputNode
            let inputFormat = input.outputFormat(forBus: 0)

            // `installTap` does not return an error for an invalid format — it raises,
            // and the app dies. The input node reports a zero sample rate whenever the
            // audio route is not ready yet, which is a real state on a device: the
            // session has been activated but the hardware has not finished arriving.
            guard inputFormat.sampleRate > 0, inputFormat.channelCount > 0 else {
                throw Failure.inputUnavailable(
                    sampleRate: inputFormat.sampleRate,
                    channels: inputFormat.channelCount
                )
            }

            self.analysisFormat = analysisFormat
            converter = AVAudioConverter(from: inputFormat, to: analysisFormat)

            input.installTap(onBus: 0, bufferSize: 4096, format: inputFormat) { [self] buffer, _ in
                // Runs on the audio thread. It converts, forwards, and reduces the buffer
                // to a single loudness number — nothing is retained and nothing is
                // written. The buffer's life ends with the analyser's use of it;
                // a level is a scalar and no waveform survives it.
                //
                // The measurement is here rather than downstream because this is the last
                // point at which the audio exists at all. It is a sum of squares over one
                // buffer, which is what level metering has always cost on this thread.
                if let measured = Self.level(of: buffer) {
                    level(measured)
                }
                guard let converted = convert(buffer) else { return }
                yield(AnalyzerInput(buffer: converted))
            }

            engine.prepare()
            try engine.start()
        }

        func stop() {
            if engine.isRunning {
                engine.inputNode.removeTap(onBus: 0)
                engine.stop()
            }
            converter = nil
            analysisFormat = nil
        }

        /// Root-mean-square loudness of one buffer, in dBFS.
        ///
        /// Averaged across channels, because which channel a member happens to be louder
        /// in is not information about whether they are speaking.
        ///
        /// `nil` when the buffer carries no float samples — the input node is float32 on
        /// every device this runs on, but "I could not measure this" and "this was silent"
        /// must not be the same answer, or an unmeasurable format would close capture
        /// three seconds into every turn and look exactly like working code.
        ///
        /// Reads samples, keeps none. What leaves this function is one
        /// number describing a buffer that is about to cease to exist.
        static func level(of buffer: AVAudioPCMBuffer) -> Level? {
            guard let channels = buffer.floatChannelData, buffer.frameLength > 0 else {
                return nil
            }

            let frames = Int(buffer.frameLength)
            let channelCount = Int(buffer.format.channelCount)

            var sumOfSquares: Double = 0
            for channel in 0..<channelCount {
                let samples = channels[channel]
                for frame in 0..<frames {
                    let sample = Double(samples[frame])
                    sumOfSquares += sample * sample
                }
            }

            let rms = (sumOfSquares / Double(frames * max(channelCount, 1))).squareRoot()
            let seconds = Double(frames) / buffer.format.sampleRate

            // A digitally silent buffer has an RMS of exactly zero, and log10(0) is not a
            // number. Floored rather than special-cased so the value stays comparable.
            let decibels = rms > 0 ? 20 * log10(rms) : -160

            return Level(decibels: Float(decibels), seconds: seconds)
        }

        private func convert(_ buffer: AVAudioPCMBuffer) -> AVAudioPCMBuffer? {
            guard let converter, let analysisFormat else { return nil }
            if converter.inputFormat == analysisFormat { return buffer }

            let ratio = analysisFormat.sampleRate / converter.inputFormat.sampleRate
            let capacity = AVAudioFrameCount(Double(buffer.frameLength) * ratio) + 1024
            guard let output = AVAudioPCMBuffer(
                pcmFormat: analysisFormat,
                frameCapacity: capacity
            ) else {
                return nil
            }

            // The input block hands the buffer over exactly once. `supplied` was a
            // captured `var`, which the compiler warned was read and mutated from
            // concurrently-executing code — and if that flag misbehaves the converter
            // returns nothing, the analyser receives silence, and the recogniser reports
            // no words while the microphone light stays on. A box the block owns removes
            // the question.
            // `@unchecked Sendable` because the converter calls its input block
            // synchronously, on one thread, for the duration of one conversion. Nothing
            // else can see this box.
            final class Once: @unchecked Sendable { var done = false }
            let once = Once()

            var error: NSError?
            let status = converter.convert(to: output, error: &error) { _, outStatus in
                if once.done {
                    outStatus.pointee = .noDataNow
                    return nil
                }
                once.done = true
                outStatus.pointee = .haveData
                return buffer
            }

            guard error == nil, status != .error else { return nil }
            return output.frameLength > 0 ? output : nil
        }
    }

    // MARK: - Results

    private func observe(transcriber: SpeechTranscriber) {
        let task = Task { [weak self] in
            do {
                for try await result in transcriber.results {
                    guard let self else { return }
                    let runs = Self.runs(from: result.text)
                    if !runs.isEmpty {
                        await self.deliver(.transcribed(runs))
                    }
                }
            } catch {
                CaptureLog.failure("transcriber stopped", error)
                // A recognition failure ends this session's transcription. It is not
                // reported as text, because inventing a turn out of an error would put
                // words in the member's mouth and those words would reach the turn log.
            }
        }
        resultTasks.append(task)
    }

    /// Watches the detector for the one thing it reports: failure.
    ///
    /// **This is not where speech edges come from**, and a future reader should not restore
    /// it to that job. `SpeechDetector` looks exactly like an event stream — `speechDetected`,
    /// a results sequence, a sensitivity level — and it compiles, runs, and stays silent.
    /// Apple's answer on the developer forums is that it "only provides a result if there
    /// is an error (and if you also specify `reportResults: true`)". Measured on device:
    /// zero results across a full session, no error, no completion.
    ///
    /// It stays in the analyser's modules because it still gates the transcriber there.
    /// What it can honestly do for us is say when it has broken, so that is all this reads
    /// it for. Speech edges are `VoiceActivity`'s, measured from the audio.
    private func observe(detector: SpeechDetector) {
        let task = Task {
            do {
                for try await _ in detector.results {
                    // A result at all means the detector has something to report, and by
                    // Apple's description that something is a problem.
                    CaptureLog.event("detector: reported a result")
                }
            } catch {
                CaptureLog.failure("detector failed", error)
            }
        }
        resultTasks.append(task)
    }

    /// Splits a result into runs, carrying each run's confidence.
    ///
    /// `nil` where the recogniser attached no confidence to a run. NFR-13 says do not
    /// silently drop the field; it does not license inventing one, and a fabricated 1.0
    /// would flow into story 2.3's admissibility gate as if it had been measured.
    static func runs(from text: AttributedString) -> [TranscriptRun] {
        text.runs.compactMap { run in
            let fragment = String(text[run.range].characters)
            guard !fragment.isEmpty else { return nil }
            return TranscriptRun(
                text: fragment,
                confidence: run[AttributeScopes.SpeechAttributes.ConfidenceAttribute.self]
            )
        }
    }

    // MARK: - Language assets

    private static func supportedLocale() async throws -> Locale {
        let current = Locale.current
        if let match = await SpeechTranscriber.supportedLocale(equivalentTo: current) {
            return match
        }
        throw Failure.localeNotSupported(current)
    }

    /// The system manages the language assets; this asks for them if they are not present.
    ///
    /// The download is Apple's, of Apple's own on-device models. No transcript, no audio
    /// and no member data goes anywhere as part of it.
    private static func installAssetsIfNeeded(for modules: [any SpeechModule]) async throws {
        if let request = try await AssetInventory.assetInstallationRequest(supporting: modules) {
            try await request.downloadAndInstall()
        }
    }
}
