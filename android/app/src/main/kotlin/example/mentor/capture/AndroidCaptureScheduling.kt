package example.mentor.capture

import android.os.SystemClock
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlin.time.Duration

/**
 * The shipped clock and scheduler.
 *
 * Separate from [CaptureEngine] so the engine can be driven by a test that fires timers by
 * hand. Nothing in this file is reachable from the engine's own logic.
 */
class CoroutineCaptureScheduler(private val scope: CoroutineScope) : CaptureScheduler {
    override fun schedule(delay: Duration, body: () -> Unit): CaptureTimerToken {
        val job: Job = scope.launch {
            // Cancellation is the ordinary case, not an error: it is what happens every
            // time a member speaks again before the timer runs out.
            delay(delay)
            body()
        }
        return object : CaptureTimerToken {
            override fun cancel() = job.cancel()
        }
    }
}

/**
 * Monotonic, so the timers are immune to the wall clock moving — a clock adjustment
 * mid-session must not change how long a member is given to finish a sentence.
 */
class SystemCaptureClock : CaptureClock {
    override fun nowMillis(): Long = SystemClock.elapsedRealtime()
}
