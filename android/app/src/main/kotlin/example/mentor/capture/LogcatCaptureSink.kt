package example.mentor.capture

import android.os.SystemClock
import android.util.Log

/**
 * The device-side instrument: every capture line to logcat, readable from a terminal with
 * `adb logcat -s MentorCapture`.
 *
 * ## Why the lines carry their own elapsed time
 *
 * logcat stamps every line with a wall clock, and wall clocks are not what these lines are
 * read for. The questions they answer are all **durations** — how long the recogniser took
 * to finalise after capture closed, how much of a turn is the grace window, where the
 * seconds between speaking and hearing actually go. On iOS every one of those needed a
 * stopwatch and a guess until the lines carried elapsed time.
 *
 * The first matters most: the grace window has to outlast finalisation, which sets the
 * floor under how short timer 2 can ever be made. That floor is measurable from these
 * lines and from nothing else.
 *
 * The no-speech rule carries through unchanged — this sink formats and writes whatever the
 * module hands it, and the module hands it shape, never speech.
 */
class LogcatCaptureSink : CaptureLog.Sink {
    private val startMillis = SystemClock.elapsedRealtime()

    override fun write(line: String) {
        val elapsed = (SystemClock.elapsedRealtime() - startMillis) / 1000.0
        Log.i(TAG, "[${String.format("%.3f", elapsed)}] $line")
    }

    companion object {
        const val TAG = "MentorCapture"
    }
}
