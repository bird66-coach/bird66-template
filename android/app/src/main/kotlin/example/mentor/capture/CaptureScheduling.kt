package example.mentor.capture

import kotlin.time.Duration

/**
 * The engine's clock and its timers, behind interfaces.
 *
 * Not abstraction for its own sake. The two timer values are the part of this story most
 * likely to be subtly wrong — each is a rule about time that looks right in code while
 * behaving wrong in a room — and the only honest way to test them is to control time
 * rather than wait for it. A test that sleeps three real seconds to prove a three-second
 * timer proves the sleep, takes three seconds, and goes flaky on a loaded runner.
 */
interface CaptureScheduler {
    /** Schedules [body] to run after [delay], returning a handle that can cancel it. */
    fun schedule(delay: Duration, body: () -> Unit): CaptureTimerToken
}

interface CaptureTimerToken {
    fun cancel()
}

interface CaptureClock {
    /** Milliseconds from an arbitrary origin. Monotonic, so it is immune to the wall clock. */
    fun nowMillis(): Long
}
