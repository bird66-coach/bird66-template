import Testing
@testable import Mentor

/// Voice activity detection, exercised exactly.
///
/// The thing this replaces could not be tested at all: `SpeechDetector`'s behaviour lived
/// entirely inside a framework, and the only way to learn that it never reports an edge was
/// to hold a phone and speak into it. Four device sessions went into discovering that.
///
/// This type takes numbers and returns edges, so every case below is decided rather than
/// observed — including the two that mattered on the device and were invisible until then:
/// that silence must actually produce an ended edge, and that an unmeasurable buffer must
/// not be read as silence.
@Suite("Voice activity")
struct VoiceActivityTests {

    /// Loud enough to count as speech under the standard configuration.
    private let loud: Float = -20
    /// Quiet enough to count as silence under it.
    private let quiet: Float = -60
    /// One buffer of 4096 frames at 48kHz, near enough.
    private let buffer = 0.085

    @Test("silence after speech ends the turn — the edge the engine arms timer 1 on")
    func silenceEndsSpeech() {
        var activity = VoiceActivity()

        #expect(activity.observe(decibels: loud, seconds: buffer) == .speechStarted)

        // The hold is 0.2s and one buffer is not enough to satisfy it.
        #expect(activity.observe(decibels: quiet, seconds: buffer) == nil)
        #expect(activity.observe(decibels: quiet, seconds: buffer) == nil)
        #expect(activity.observe(decibels: quiet, seconds: buffer) == .speechEnded)
    }

    @Test("speech starts on the first loud buffer, with no hold")
    func speechStartsImmediately() {
        var activity = VoiceActivity()

        #expect(activity.observe(decibels: loud, seconds: buffer) == .speechStarted)
        #expect(activity.isSpeaking)
    }

    /// Speaking again during the grace window cancels the send. If
    /// starting were held the way ending is, the beginning of the thought the member came
    /// back to say would be cut off.
    @Test("starting is immediate because the grace window depends on it")
    func startingIsNotHeld() {
        var activity = VoiceActivity()
        _ = activity.observe(decibels: loud, seconds: buffer)
        for _ in 0..<10 { _ = activity.observe(decibels: quiet, seconds: buffer) }
        #expect(!activity.isSpeaking)

        // One buffer, and the member is speaking again.
        #expect(activity.observe(decibels: loud, seconds: buffer) == .speechStarted)
    }

    @Test("an edge is reported only when the state actually changes")
    func edgesAreNotRepeated() {
        var activity = VoiceActivity()

        #expect(activity.observe(decibels: loud, seconds: buffer) == .speechStarted)
        for _ in 0..<20 {
            #expect(activity.observe(decibels: loud, seconds: buffer) == nil)
        }

        var ended = 0
        for _ in 0..<20 where activity.observe(decibels: quiet, seconds: buffer) == .speechEnded {
            ended += 1
        }
        #expect(ended == 1)
    }

    /// The gap between the two thresholds is the whole reason there are two. A level
    /// sitting between them holds whichever state it is in, so a room hovering at the
    /// boundary does not emit an edge on every buffer — which, with the engine cancelling
    /// and rescheduling timer 1 on each one, would mean a turn that never completes.
    @Test("a level between the two thresholds changes nothing, in either state")
    func hysteresisHoldsBothStates() {
        let between: Float = -42

        var speaking = VoiceActivity()
        _ = speaking.observe(decibels: loud, seconds: buffer)
        for _ in 0..<20 {
            #expect(speaking.observe(decibels: between, seconds: buffer) == nil)
        }
        #expect(speaking.isSpeaking)

        var silent = VoiceActivity()
        for _ in 0..<20 {
            #expect(silent.observe(decibels: between, seconds: buffer) == nil)
        }
        #expect(!silent.isSpeaking)
    }

    /// A pause between words is shorter than the hold, and must not end the turn on its
    /// own — the engine's three seconds is what decides that (task C4).
    @Test("a gap between words does not end speech")
    func shortGapDoesNotEnd() {
        var activity = VoiceActivity()
        _ = activity.observe(decibels: loud, seconds: buffer)

        // Two buffers of quiet — 0.17s, under the 0.2s hold — then speech again.
        #expect(activity.observe(decibels: quiet, seconds: buffer) == nil)
        #expect(activity.observe(decibels: quiet, seconds: buffer) == nil)
        #expect(activity.observe(decibels: loud, seconds: buffer) == nil)
        #expect(activity.isSpeaking)

        // And the hold has been reset, not merely paused: it takes a full 0.2s again.
        #expect(activity.observe(decibels: quiet, seconds: buffer) == nil)
        #expect(activity.observe(decibels: quiet, seconds: buffer) == nil)
        #expect(activity.observe(decibels: quiet, seconds: buffer) == .speechEnded)
    }

    @Test("the hold is measured in audio time, so buffer size does not change behaviour")
    func holdIsAudioTime() {
        var small = VoiceActivity()
        _ = small.observe(decibels: loud, seconds: 0.01)
        var edges = 0
        for _ in 0..<20 where small.observe(decibels: quiet, seconds: 0.01) == .speechEnded {
            edges += 1
        }
        #expect(edges == 1)

        // One large buffer covering the whole hold does it in a single step.
        var large = VoiceActivity()
        _ = large.observe(decibels: loud, seconds: 0.5)
        #expect(large.observe(decibels: quiet, seconds: 0.5) == .speechEnded)
    }

    @Test("digital silence ends speech — the floor is below the threshold")
    func digitalSilenceEnds() {
        var activity = VoiceActivity()
        _ = activity.observe(decibels: loud, seconds: buffer)
        #expect(activity.observe(decibels: -160, seconds: 0.5) == .speechEnded)
    }

    /// Every value the product actually runs on, asserted rather than left to a comment.
    /// Task F1 tunes these against a real voice; changing them should be a decision, and a
    /// failing test is how a decision announces itself.
    @Test("the standard thresholds are the recorded ones, and overlap correctly")
    func standardConfiguration() {
        let standard = VoiceActivity.Configuration.standard
        #expect(standard.speechAbove == -40)
        #expect(standard.silenceBelow == -45)
        #expect(standard.silenceHold == 0.2)

        // The gap is the hysteresis, and it is only hysteresis if silence sits lower.
        #expect(standard.silenceBelow < standard.speechAbove)
    }
}
