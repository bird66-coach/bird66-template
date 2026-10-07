package example.mentor.transport

import android.media.AudioAttributes
import android.media.MediaDataSource
import android.media.MediaPlayer
import kotlinx.coroutines.CancellableContinuation
import kotlinx.coroutines.suspendCancellableCoroutine
import example.mentor.capture.CaptureLog
import kotlin.coroutines.resume

/**
 * Plays the coach's reply, one segment at a time, in the order they arrive.
 *
 * Each segment is a self-contained WAV clip carrying one sentence — the server synthesises
 * and streams sentence by sentence. Playing them in sequence is what makes the reply start
 * while the rest is still being made; with the synthesis latency the iOS work measured,
 * that is the difference between a conversation and a wait.
 *
 * **Nothing is written to disk.** The clip is played from memory through a
 * [MediaDataSource]. Writing it to a cache file would be easier and would put the coach's
 * synthesised voice on the filesystem for no reason; there is no requirement that puts it
 * there and one less place for audio to exist is the better default in this product.
 *
 * ## What "only what was actually spoken" needs from here
 *
 * The architecture records the coach turn as only what was actually spoken, and the server
 * counts a segment as delivered once written and flushed to a connected member. That is an
 * upper bound rather than a proof, and closing the gap would need the client to acknowledge
 * playback — a wire-shape change belonging to seam 5. **This file does not pretend to close
 * it.** What it does is stop at once when told to, so the gap cannot grow.
 */
class ReplyPlayer {

    private var player: MediaPlayer? = null

    /**
     * The [play] that is waiting for the current clip, held as a field so [stop] can end
     * the WAIT as well as the sound.
     *
     * Held here rather than in [play]'s own frame because a stop that silences the speaker
     * and leaves its caller suspended is not a stop — it is a hang with the volume down,
     * and the caller is the reply loop. Story 1.10's owner ruling 2 requires that a tap
     * during practice reopens capture; capture reopens from `finishReply`, which cannot run
     * until the awaited [play] returns. With the continuation confined to the block below,
     * `MediaPlayer.stop()` fired no completion (that is end-of-stream only) and no error,
     * `release()` then tore the callback path down, and the reply loop stayed suspended for
     * the rest of the session: the audio stopped, the screen still read live, and the
     * microphone never came back. The member spoke to a phone that was not listening — the
     * failure `SessionUiState.listening` records from the 1.4 device pass, reached through
     * a different door. iOS holds its continuation as a field for this reason and this
     * client now matches it.
     */
    private var finished: CancellableContinuation<Unit>? = null

    /**
     * Ends the wait, whatever ended the sound: completion, error, a refused decode, or
     * [stop].
     *
     * Nulled BEFORE the resume and checked for cancellation, so it is safe to call from any
     * of those and from more than one of them: the second caller finds nothing to resume.
     */
    private fun endTheWait() {
        val continuation = finished ?: return
        finished = null
        if (continuation.isActive) continuation.resume(Unit)
    }

    /**
     * Plays one segment and returns when it has finished — or when [stop] ends it.
     *
     * Returns quietly if the data will not decode, rather than throwing: a segment that
     * will not play is a broken sentence, and the right response is to carry on with the
     * next rather than end the session over it.
     */
    suspend fun play(segment: ByteArray) {
        stop()
        if (segment.isEmpty()) return
        suspendCancellableCoroutine { continuation ->
            finished = continuation
            val mp = MediaPlayer()
            player = mp
            // THIS clip's own callbacks end THIS clip's wait or none at all. A callback from
            // a clip that has already been stopped must never resume a later [play]'s
            // continuation, which is the one thing the old per-call `resumed` flag gave for
            // free and a shared field does not.
            fun finishThisClip() {
                if (finished === continuation) endTheWait()
            }
            try {
                mp.setAudioAttributes(
                    AudioAttributes.Builder()
                        .setUsage(AudioAttributes.USAGE_VOICE_COMMUNICATION)
                        .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
                        .build()
                )
                mp.setDataSource(ByteArrayMediaSource(segment))
                mp.setOnCompletionListener { finishThisClip() }
                mp.setOnErrorListener { _, what, extra ->
                    CaptureLog.event("player: error what=$what extra=$extra")
                    finishThisClip()
                    true
                }
                mp.prepare()
                mp.start()
            } catch (e: Exception) {
                CaptureLog.failure("player: could not play a segment", e)
                finishThisClip()
            }
            continuation.invokeOnCancellation { stop() }
        }
    }

    fun stop() {
        player?.let {
            runCatching { it.stop() }
            it.release()
        }
        player = null
        // The sound has gone; the caller must go with it. See [finished] for what a stop
        // that only did the first half cost story 1.10.
        endTheWait()
    }

    /** A [MediaDataSource] over a byte array, so a clip plays without touching the disk. */
    private class ByteArrayMediaSource(private val bytes: ByteArray) : MediaDataSource() {
        override fun readAt(position: Long, buffer: ByteArray, offset: Int, size: Int): Int {
            if (position >= bytes.size) return -1
            val available = (bytes.size - position).toInt().coerceAtMost(size)
            System.arraycopy(bytes, position.toInt(), buffer, offset, available)
            return available
        }

        override fun getSize(): Long = bytes.size.toLong()
        override fun close() {}
    }
}
