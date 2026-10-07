package example.mentor.capture

/**
 * What capture is doing, so a session that goes quiet can be diagnosed.
 *
 * **Every failure in this path arrives as silence.** The iOS client had no instrument at
 * all for three device sessions, so a pass could observe "it went live and said nothing"
 * and get no further, and a one-line finding cost four sessions. This exists before it is
 * needed rather than after (trap 4), and on Android it is readable from a terminal with
 * `adb logcat -s MentorCapture`.
 *
 * ## What it may never record
 *
 * **No member speech, ever.** Not a word, not a fragment, not "the first
 * few characters". The transcript store is GDPR Article 9 special-category health data
 * from its first row, and logcat is readable by anything holding the phone. What it
 * records is **shape**: that a run arrived, how many, how long capture lasted, which state
 * followed which. Counts diagnose a silent recogniser exactly as well as text would, and
 * cost nothing if the log leaks.
 *
 * No member identifier either, for the same reason it is absent from the
 * server's access log.
 *
 * ## Why this file holds no Android import
 *
 * `CaptureEngine` says it imports nothing — not Android, not Compose, not the recogniser —
 * and that claim is what makes the timer semantics testable without a device
 * and checkable by TK-E2's import rule. It was not true: the engine logs, and the logger
 * reached for `android.util.Log`, so the whole engine dragged the platform into a plain
 * JVM test and every timer test died in a static initialiser.
 *
 * So the sink is an interface with a **no-op default**, and the Android app installs the
 * logcat one at startup. A test gets silence, the device gets the instrument, and the
 * engine's independence is structural rather than aspirational.
 */
object CaptureLog {

    fun interface Sink {
        fun write(line: String)
    }

    /** No-op until something installs a real sink. */
    @Volatile private var sink: Sink = Sink { }

    fun install(sink: Sink) {
        this.sink = sink
    }

    fun event(message: String) {
        sink.write(message)
    }

    fun failure(message: String, error: Throwable?) {
        // The message and the throwable's TYPE, never a member's words. A recogniser error
        // carries a code and a class name; neither is speech, and nothing here renders
        // anything that could become speech.
        sink.write("$message: ${error?.javaClass?.name ?: "no cause"}")
    }
}
