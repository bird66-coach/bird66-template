import AVFoundation
import Foundation

/// What the session surface needs from the speaker, and nothing more.
///
/// `play(_:)` returns when the clip has ended — or the moment `stop()` cuts it short —
/// and that return IS the surface's choreography: the reply loop takes its next frame
/// from it, and after the last one `finishReply` reopens capture (or holds it for a
/// practice line), which is how the recogniser is kept from hearing the coach
/// (`CaptureEngine.coachSpeaking()`, 3 September 2026).
///
/// A protocol for the reason `SpeechSource` is one. Until 11 September 2026 the surface
/// held the concrete `ReplyPlayer`, so every surface test drove a real `AVAudioPlayer`
/// — and a headless GitHub runner does not reliably deliver
/// `audioPlayerDidFinishPlaying`: at 209e40b "the tone plays and capture reopens" hung
/// for 27 s with the engine still `.practising` (the log shows `practice: hold ended`
/// and then nothing), then passed on a re-run of the identical commit in 0.79 s. The
/// property those tests exist for is ORDER — the audio, THEN capture — and a real clip on
/// a real runner cannot be made to end on cue. A double can, and can be held open so a
/// test acts INSIDE the clip rather than racing it.
///
/// Named for what crosses it: audio, outward. `SpeechSource` is named for what crosses
/// it — speech, and never audio — and the two names state that
/// asymmetry rather than leave it to be remembered. In the tree's register the protocol
/// carries the plain role and the shipped type the mechanism (`SpeechSource` /
/// `OnDeviceSpeechSource`, `CaptureClock` / `SystemCaptureClock`); `ReplyPlayer` keeps
/// its name because it is referenced by the suites, and the seam
/// is worth more than the rename.
///
/// UX-DR29: a seam, not a rule. Nothing about capture is decided here, and no
/// behaviour in `Mentor/` changed when this was extracted.
@MainActor
protocol AudioOutput: AnyObject {
    /// Whether a clip is sounding right now. `ReplyPlayer.isPlaying` says why nothing in
    /// the app may read this: it exists so a test can STATE the audio-then-capture order.
    var isPlaying: Bool { get }

    /// Plays one clip and returns when it has finished — or at once if it will not
    /// decode, or early if `stop()` cuts it short.
    func play(_ segment: Data) async

    /// Stops immediately, mid-sentence if need be, and RESUMES the `play(_:)` it cut
    /// short. The resume is the contract, not a courtesy: `interruptPractice()` reopens
    /// capture only because the reply loop's await returns when the player is stopped.
    /// Android's `stop()` silenced the clip and left its caller suspended until 714ca62,
    /// and the cost was a live-looking screen over a dead microphone — every conformer,
    /// the test double included, resumes.
    func stop()
}

/// Plays the coach's reply, one segment at a time, in the order they arrive.
///
/// Each segment is a self-contained clip carrying one sentence (the server synthesises and
/// streams sentence by sentence). Playing them in sequence is what makes the reply start
/// while the rest of it is still being made — with the synthesis latency the server half
/// measured, that is the difference between a conversation and a wait.
///
/// # What "only what was actually spoken" needs from this file
///
/// The architecture says the coach turn records only what was actually spoken, and the
/// server counts a segment as delivered once it has been written and flushed to a
/// connected member. That is an upper bound rather than a proof — the server half records
/// this honestly — and closing the gap would need the client to acknowledge playback,
/// which is a wire-shape change belonging to seam 5. **This file does not pretend to close
/// it.** What it does do is stop at once when told to, so the gap cannot grow.
@MainActor
final class ReplyPlayer: AudioOutput {

    private var player: AVAudioPlayer?
    private var finished: CheckedContinuation<Void, Never>?

    /// Whether a clip is sounding right now.
    ///
    /// Nothing in the app reads this and nothing should: what to play is decided upstream,
    /// and a decision taken on "is audio out right now" would be a client-side rule about
    /// capture, which UX-DR29 forbids. It exists so the audio-then-capture ordering can be
    /// STATED rather than inferred. Story 1.10's owner ruling 2 has three clauses; the
    /// first, "the audio stops", was unassertable on either platform because this class
    /// published nothing, so the suites could only verify the other two and time the
    /// reopen. `SessionView` takes its player as an injected dependency, so a test holds
    /// this instance and can assert the thing that actually matters: at the moment capture
    /// reopens, the coach is not still talking into it.
    var isPlaying: Bool { player?.isPlaying ?? false }

    /// Plays one segment and returns when it has finished.
    ///
    /// Returns immediately if the data is not playable rather than throwing: a segment
    /// that will not decode is a broken sentence, and the right response is to carry on
    /// with the next one rather than to end the session over it.
    ///
    /// `stop()` first, so a new segment ends the previous one — that is deliberate, and it
    /// is also the only reason the delegate's actor hop is safe. `playbackEnded` is
    /// enqueued from the audio callback and runs a hop later; a `stop()` + `play(_:)` pair
    /// slipping into that gap would leave the stale callback to nil the NEW clip's player
    /// and resume the new call's continuation, truncating a segment in silence. Unreachable
    /// today: the only callers of `stop()` mid-reply are `endSession()`, which cancels
    /// `replyTask` first so the loop throws instead of playing again, and
    /// `interruptPractice()`, which only ever runs on the practice frame — the reply's last
    /// (`TurnTransport`'s frame layout). It becomes reachable the moment a frame follows
    /// the practice frame, or a new caller stops the player without cancelling the reply.
    func play(_ segment: Data) async {
        stop()
        guard let player = try? AVAudioPlayer(data: segment) else { return }
        self.player = player

        let delegate = Delegate { [weak self] in
            // AVAudioPlayer calls its delegate on the run loop that started playback,
            // which is this one — but the callback is not statically known to be
            // main-actor isolated, so it hops rather than asserting.
            Task { @MainActor in self?.playbackEnded() }
        }
        player.delegate = delegate
        self.delegate = delegate

        guard player.play() else { return }

        await withCheckedContinuation { continuation in
            self.finished = continuation
        }
    }

    /// Stops immediately, mid-sentence if need be.
    ///
    /// Called when the member ends the session. Nothing continues speaking into a room
    /// they have left.
    func stop() {
        player?.stop()
        player = nil
        delegate = nil
        finished?.resume()
        finished = nil
    }

    private var delegate: Delegate?

    private func playbackEnded() {
        player = nil
        delegate = nil
        finished?.resume()
        finished = nil
    }

    /// A delegate that does nothing but say "that one is done".
    ///
    /// `@unchecked Sendable` because it holds one immutable `@Sendable` closure and no
    /// other state, so there is nothing here for two threads to disagree about.
    private final class Delegate: NSObject, AVAudioPlayerDelegate, @unchecked Sendable {
        private let ended: @Sendable () -> Void
        init(ended: @escaping @Sendable () -> Void) { self.ended = ended }

        func audioPlayerDidFinishPlaying(_ player: AVAudioPlayer, successfully flag: Bool) {
            ended()
        }

        func audioPlayerDecodeErrorDidOccur(_ player: AVAudioPlayer, error: (any Error)?) {
            ended()
        }
    }
}
