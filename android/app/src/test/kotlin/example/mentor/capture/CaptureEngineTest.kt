package example.mentor.capture

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds

/**
 * The two timers, and the state machine around them.
 *
 * **Nothing here sleeps.** The engine takes its scheduler and clock as dependencies, so
 * these fire timers by hand. A test that slept three real seconds to prove a three-second
 * timer would prove the sleep, take three seconds, and go flaky on a loaded runner — and
 * the iOS suite learned a sharper lesson than that, recorded below in
 * [ManualScheduler.fire].
 */
class CaptureEngineTest {

    /**
     * Timers fired by hand.
     *
     * `fire` **throws** rather than asserting on an empty queue. On iOS the equivalent
     * used a `precondition`, which traps and kills the process — so 8 of 14 tests never
     * ran and the summary reported what had run as passing. A harness that is least
     * reliable exactly when the code is broken is worse than no harness.
     */
    class ManualScheduler : CaptureScheduler {
        private val pending = mutableListOf<Pair<Duration, () -> Unit>>()

        override fun schedule(delay: Duration, body: () -> Unit): CaptureTimerToken {
            val entry = delay to body
            pending += entry
            return object : CaptureTimerToken {
                override fun cancel() { pending -= entry }
            }
        }

        val pendingCount: Int get() = pending.size
        fun pendingDelays(): List<Duration> = pending.map { it.first }

        fun fire(delay: Duration) {
            val entry = pending.firstOrNull { it.first == delay }
                ?: throw AssertionError(
                    "no timer pending for $delay; pending: ${pendingDelays()}"
                )
            pending -= entry
            entry.second()
        }
    }

    class ManualClock(var millis: Long = 0) : CaptureClock {
        override fun nowMillis(): Long = millis
    }

    class FakeSource : SpeechSource {
        override var onEvent: ((SpeechSourceEvent) -> Unit)? = null
        var started = 0
        var stopped = 0
        var finished = 0
        val isRunning: Boolean get() = started > stopped

        /**
         * Whether the source is OPEN, in call order.
         *
         * NOT [isRunning], which is `started > stopped` — a count, and a count cannot see
         * order. In the defect this guards, `engine.stop()` closes the source and then the
         * suspended `start()` reopens it: one start, one stop, so the count says "not
         * running" about a live microphone. Order is the whole property the hold is
         * about, so [CaptureReopenTest] asserts on this and never on a count.
         */
        var isOpen = false
            private set

        /**
         * When true, [start] parks until [releaseStart] — so a test can run the member's
         * next action WHILE the recogniser is still coming up. Without it that window
         * cannot exist in a test at all: this [start] is `suspend` in its signature with no
         * suspension point in its body, so the engine's `source.start()` never yields and
         * nothing can interleave.
         *
         * Opt-in, and off by default: every existing test takes the unchanged path.
         */
        var holdsStart = false
        private var gate: CompletableDeferred<Unit>? = null
        private var arrival: CompletableDeferred<Unit>? = null

        override suspend fun start() {
            if (holdsStart) {
                val g = CompletableDeferred<Unit>()
                gate = g
                arrival?.complete(Unit)
                arrival = null
                g.await()
            }
            // AFTER the gate, so the counts every other test reads are unchanged.
            started++
            isOpen = true
        }
        override suspend fun finishTurn() { finished++ }
        override suspend fun stop() { stopped++; isOpen = false }

        /**
         * Returns once [start] is parked in the gate, so the interleaving is decided by the
         * test rather than by luck. A sleep would make the window's existence a race
         * against the machine — the flakiness [ManualScheduler] exists to abolish — and a
         * `yield()` loop would be "probably yields to the right place", a property that
         * rots silently. A forgotten [releaseStart] fails loudly as a hang, never quietly
         * as a pass.
         */
        suspend fun startIsSuspended() {
            if (gate != null) return
            val a = CompletableDeferred<Unit>()
            arrival = a
            a.await()
        }

        /** The recogniser finally comes up. */
        fun releaseStart() {
            gate?.complete(Unit)
            gate = null
        }

        fun speechStarted() = onEvent?.invoke(SpeechSourceEvent.SpeechStarted)
        fun speechEnded() = onEvent?.invoke(SpeechSourceEvent.SpeechEnded)
        fun transcribe(vararg runs: TranscriptRun) =
            onEvent?.invoke(SpeechSourceEvent.Transcribed(runs.toList()))
    }

    private lateinit var source: FakeSource
    private lateinit var scheduler: ManualScheduler
    private lateinit var clock: ManualClock
    private lateinit var engine: CaptureEngine
    private val turns = mutableListOf<CapturedTurn>()

    private val silence get() = CaptureTiming.standard.silenceClosesCapture
    private val grace get() = CaptureTiming.standard.graceBeforeSend

    @Before fun setUp() {
        source = FakeSource()
        scheduler = ManualScheduler()
        clock = ManualClock()
        turns.clear()
        engine = CaptureEngine(source, scheduler, clock).apply {
            onTurn = { turns += it }
            onFinishTurn = { runBlocking { source.finishTurn() } }
            onStopSource = { runBlocking { source.stop() } }
        }
    }

    private fun beginSpeaking() = runBlocking {
        engine.start()
        source.speechStarted()
    }

    /** Drives the engine into REPLYING the way a real turn does. */
    private fun replying() {
        beginSpeaking()
        source.transcribe(TranscriptRun("there is something in my chest"))
        source.speechEnded()
        scheduler.fire(silence)
        scheduler.fire(grace)
        assertEquals(CaptureEngine.State.REPLYING, engine.state)
    }

    // -- Practice (story 1.10): the sixth state, and the only one a timer reopens --------

    @Test fun `the practice hold is entered from replying, keeps the source stopped, and arms one timer of the wire's duration`() {
        replying()
        assertFalse("the source is stopped while the coach speaks", source.isRunning)

        engine.holdForPractice(20.seconds)
        assertEquals(CaptureEngine.State.PRACTISING, engine.state)
        assertFalse("the source must stay stopped through the scripted silence", source.isRunning)
        assertEquals("exactly one timer holds the silence", listOf(20.seconds), scheduler.pendingDelays())
    }

    @Test fun `a different wire duration is a different hold, nothing in the engine fixes it`() {
        replying()
        engine.holdForPractice(8.seconds)
        assertEquals(listOf(8.seconds), scheduler.pendingDelays())
    }

    @Test fun `when the timer fires the engine says so and stays practising until the host starts capture`() {
        replying()
        var ended = 0
        engine.onPracticeHoldEnded = { ended++ }
        engine.holdForPractice(8.seconds)

        scheduler.fire(8.seconds)
        assertEquals("the host was not told the hold ended", 1, ended)
        // The host reopens capture; the engine does not open it itself.
        assertEquals(CaptureEngine.State.PRACTISING, engine.state)
        assertFalse(source.isRunning)

        runBlocking { engine.start() }
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
        assertTrue("capture did not reopen after the hold", source.isRunning)
    }

    @Test fun `a tap cancels the hold and returns to replying, from which the ordinary reopen runs`() {
        replying()
        var ended = 0
        engine.onPracticeHoldEnded = { ended++ }
        engine.holdForPractice(20.seconds)

        engine.cancelPractice()
        assertEquals(CaptureEngine.State.REPLYING, engine.state)
        assertEquals("the practice timer survived the cancel", 0, scheduler.pendingCount)
        runBlocking { engine.replyFinished() }
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
        assertTrue(source.isRunning)
        assertEquals("a cancelled hold must not later report ending", 0, ended)
    }

    @Test fun `the hold is refused from any state but replying, a timer never closes an open microphone`() {
        beginSpeaking()
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
        engine.holdForPractice(20.seconds)
        assertEquals("a practice hold closed an open microphone (UX-DR29)", CaptureEngine.State.LISTENING, engine.state)
        assertTrue(source.isRunning)
        assertEquals(0, scheduler.pendingCount)
        engine.cancelPractice()
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
    }

    @Test fun `the hold wins over a practice in progress, and no timer reopens it`() {
        replying()
        engine.holdForPractice(20.seconds)
        runBlocking { engine.hold() }
        assertEquals(CaptureEngine.State.HELD, engine.state)
        assertEquals("the practice timer must not survive into the held state", 0, scheduler.pendingCount)
        assertFalse(source.isRunning)
    }

    @Test fun `ending the session during the hold stops everything`() {
        replying()
        engine.holdForPractice(20.seconds)
        runBlocking { engine.stop() }
        assertEquals(CaptureEngine.State.IDLE, engine.state)
        assertEquals(0, scheduler.pendingCount)
    }

    /** The practice hold and the safety hold are two states with two exits; reopen logic is never shared. */
    @Test fun `the two holds never share reopen logic`() {
        replying()
        engine.holdForPractice(20.seconds)
        runBlocking { engine.replyFinished() }
        assertEquals("replyFinished reopened a practice hold", CaptureEngine.State.PRACTISING, engine.state)

        setUp()
        runBlocking { engine.start(); engine.hold() }
        assertEquals("no timer may exist on a held session", 0, scheduler.pendingCount)
        runBlocking { engine.replyFinished() }
        assertEquals("replyFinished reopened a safety hold", CaptureEngine.State.HELD, engine.state)
    }

    // -- The two timers ---------------------------------------------------------------

    /** Timer 1: ~3s of silence closes capture. */
    @Test fun `silence closes capture after timer 1`() {
        beginSpeaking()
        source.transcribe(TranscriptRun("hello"))
        source.speechEnded()
        assertEquals(CaptureEngine.State.LISTENING, engine.state)

        scheduler.fire(silence)
        assertEquals(CaptureEngine.State.GRACE, engine.state)
        assertEquals("the recogniser was not asked to finalise", 1, source.finished)
    }

    /** Timer 2: the turn is sent after the grace window. */
    @Test fun `the turn is sent after the grace window`() {
        beginSpeaking()
        source.transcribe(TranscriptRun("hello"))
        source.speechEnded()
        scheduler.fire(silence)
        scheduler.fire(grace)

        assertEquals(1, turns.size)
        assertEquals("hello", turns.single().text)
        assertEquals(CaptureEngine.State.REPLYING, engine.state)
    }

    /**
     * **Speaking again during grace cancels the send and resumes the turn**,
     * and the runs accumulate — one turn continued, not two stitched together.
     */
    @Test fun `speech during grace cancels the send and resumes the same turn`() {
        beginSpeaking()
        source.transcribe(TranscriptRun("the first half"))
        source.speechEnded()
        scheduler.fire(silence)
        assertEquals(CaptureEngine.State.GRACE, engine.state)

        source.speechStarted()
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
        assertEquals("the grace timer was not cancelled", 0, scheduler.pendingDelays().count { it == grace })

        source.transcribe(TranscriptRun(" and the second"))
        source.speechEnded()
        scheduler.fire(silence)
        scheduler.fire(grace)

        assertEquals(1, turns.size)
        assertEquals("the first half and the second", turns.single().text)
    }

    /** Both values are single-point configuration — the engine reads them, nothing else. */
    @Test fun `both timer values come from one place`() {
        // The abandoned-session timer and FR-9's greeting interval are deliberately not
        // exercised here. Both are session-lifecycle timers owned by the session
        // controller, not capture timers owned by the engine, and the engine must never
        // ask the scheduler for either — which the pendingDelays assertion below proves by
        // omission.
        val custom = CaptureTiming(
            silenceClosesCapture = 9.seconds,
            graceBeforeSend = 11.seconds,
            sessionIdleEndsSession = 99.seconds,
            openingSilenceGreets = 77.seconds,
        )
        val e = CaptureEngine(source, scheduler, clock, custom).apply {
            onFinishTurn = {}
            onStopSource = {}
        }
        runBlocking { e.start() }
        source.speechStarted()
        source.speechEnded()
        assertEquals(listOf(9.seconds), scheduler.pendingDelays())
        scheduler.fire(9.seconds)
        assertEquals(listOf(11.seconds), scheduler.pendingDelays())
    }

    /**
     * The grace window must outlast recogniser finalisation or turns are sent truncated —
     * measured at ~100ms on iOS. Pinning a floor stops a future tuning pass from taking it
     * below what the device can physically do.
     */
    @Test fun `the shipped grace window is above the finalisation floor`() {
        assertTrue(
            "the grace window is below the recogniser's finalisation time",
            CaptureTiming.standard.graceBeforeSend.inWholeMilliseconds >= 500,
        )
        assertEquals(3.seconds, CaptureTiming.standard.silenceClosesCapture)
        assertEquals(2.seconds, CaptureTiming.standard.graceBeforeSend)

        // The abandoned-session timeout. THREE minutes, owner's ruling of 31 August 2026:
        // an abandoned session keeps transcribing and keeps sending, so the exposure is a
        // member's unrelated conversation leaving the phone as special-category data — not
        // the compute the first estimate weighed. Asserted so changing it is a decision
        // rather than a drift, and so it stays identical to the iOS client's.
        assertEquals(180.seconds, CaptureTiming.standard.sessionIdleEndsSession)

        // FR-9's opening greeting. **This value is a PLACEHOLDER, not a decision** — the
        // interval is open ([M7]) and the owner has not ruled it. The test pins it anyway,
        // for the same reason as the others: so that moving it is a deliberate act rather
        // than a drift, and so that whoever moves it reads this.
        //
        // The two inequalities below are sanity floors, not a guarantee. They compare the
        // interval against the timers as measured from the tap; a member who begins late
        // is covered by the engine refusing the greeting once it has heard them, not by
        // this arithmetic. Far below the idle timeout is the other floor, or a member who
        // taps and freezes concludes the app is broken.
        assertEquals(6.seconds, CaptureTiming.standard.openingSilenceGreets)
        assertTrue(
            CaptureTiming.standard.openingSilenceGreets >
                CaptureTiming.standard.silenceClosesCapture + CaptureTiming.standard.graceBeforeSend
        )
        assertTrue(
            CaptureTiming.standard.openingSilenceGreets < CaptureTiming.standard.sessionIdleEndsSession
        )
    }

    // -- Capture duration -------------------------------------------------------------

    /**
     * Capture duration is stamped at **capture close**, not at send.
     *
     * Timer 1's silence counts — the microphone is open throughout it and the member may
     * still speak. Timer 2's grace does not, because capture has closed. On iOS this ran
     * to send and a two-second utterance reached the turn log as ~12,000ms, of which ten
     * seconds was the system waiting.
     */
    @Test fun `capture duration is measured to capture close, not to send`() {
        runBlocking { engine.start() }
        clock.millis = 1_000
        source.speechStarted()
        source.transcribe(TranscriptRun("hello"))
        clock.millis = 3_000
        source.speechEnded()

        clock.millis = 6_000            // timer 1 elapses
        scheduler.fire(silence)
        clock.millis = 8_000            // grace elapses
        scheduler.fire(grace)

        assertEquals(
            "the turn was charged for the grace window",
            5_000L,
            turns.single().captureDurationMillis,
        )
    }

    // -- States -----------------------------------------------------------------------

    /** An empty turn is not sent; capture simply reopens. */
    @Test fun `an empty turn is not sent`() {
        beginSpeaking()
        source.speechEnded()
        scheduler.fire(silence)
        scheduler.fire(grace)
        assertEquals(0, turns.size)
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
    }

    /**
     * Hold closes capture and **nothing listens until the member taps**.
     * The pending turn is discarded: the reason capture was held is that the system
     * decided this conversation should stop.
     */
    @Test fun `hold stops the source, discards the turn, and arms no timer`() {
        beginSpeaking()
        source.transcribe(TranscriptRun("something"))
        source.speechEnded()

        runBlocking { engine.hold() }

        assertEquals(CaptureEngine.State.HELD, engine.state)
        assertTrue("the source is still listening after a hold", !source.isRunning)
        assertEquals("a timer survived the hold", 0, scheduler.pendingCount)
        assertEquals("a held turn was sent", 0, turns.size)
    }

    /**
     * Ending a session discards the in-flight turn rather than flushing it. The obvious
     * alternative produces a coach reply nobody is there to hear — work continuing for a
     * member who has left the room, which is the shape the hold forbids.
     */
    @Test fun `ending a session discards the in-flight turn`() {
        beginSpeaking()
        source.transcribe(TranscriptRun("half a sentence"))
        runBlocking { engine.stop() }

        assertEquals(CaptureEngine.State.IDLE, engine.state)
        assertEquals(0, turns.size)
        assertTrue(!source.isRunning)
        assertEquals(0, scheduler.pendingCount)
    }

    /** The open-mic loop reopens capture after the coach has answered — or failed to. */
    @Test fun `capture reopens after the reply`() {
        beginSpeaking()
        source.transcribe(TranscriptRun("hello"))
        source.speechEnded()
        scheduler.fire(silence)
        scheduler.fire(grace)
        assertEquals(CaptureEngine.State.REPLYING, engine.state)
        assertTrue("the source keeps listening while the coach speaks", !source.isRunning)

        runBlocking { engine.replyFinished() }
        assertEquals(CaptureEngine.State.LISTENING, engine.state)
        assertTrue(source.isRunning)
    }

    // -- Confidence -------------------------------------------------------------------

    /** A run the engine reported nothing for stays empty, and says so. */
    @Test fun `absent confidence is stored as absence, never as zero`() {
        val run = TranscriptRun("hello")
        assertNull(run.confidence)
        assertNull(run.level)
        assertEquals(ConfidenceSource.NONE, run.source)
        assertEquals(ConfidenceGranularity.NONE, run.granularity)
    }

    /** A discrete level is carried by name and never converted to a float. */
    @Test fun `a discrete level is carried by name`() {
        val run = TranscriptRun(
            text = "hello",
            level = "MEDIUM_HIGH",
            source = ConfidenceSource.ANDROID_WORD_LEVEL,
            granularity = ConfidenceGranularity.WORD,
        )
        assertNull("a discrete level was converted into a float", run.confidence)
        assertEquals("MEDIUM_HIGH", run.level)
    }

    /** A float and a level are mutually exclusive: which it was IS the provenance. */
    @Test fun `a run cannot carry both a float and a level`() {
        val threw = runCatching {
            TranscriptRun(
                text = "hello",
                confidence = 0.9f,
                level = "HIGH",
                source = ConfidenceSource.ANDROID_WORD_LEVEL,
                granularity = ConfidenceGranularity.WORD,
            )
        }.isFailure
        assertTrue("a run accepted both a float and a level", threw)
    }

    /** Claiming a source while carrying no value is a lie the type refuses to tell. */
    @Test fun `a source cannot be claimed without a value`() {
        val threw = runCatching {
            TranscriptRun(
                text = "hello",
                source = ConfidenceSource.ANDROID_UTTERANCE_SCORES,
                granularity = ConfidenceGranularity.UTTERANCE,
            )
        }.isFailure
        assertTrue("a run claimed a confidence source while carrying no value", threw)
        assertNotNull(ConfidenceSource.NONE.id)
    }

    /** The wire word is the database's, not the enum case's. See the 1.2 defect. */
    @Test fun `the capture mode puts the database's word on the wire`() {
        assertEquals("open_mic", CaptureEngine.Mode.OPEN_MIC.wire)
    }
}

/**
 * The microphone must never hear the coach (story 1.7).
 *
 * FR-9's greeting is fired by a timer rather than by a member turn, so it never passes
 * through the turn path and never reaches REPLYING on its own. On the owner's iPhone, on
 * 3 September 2026, that meant the recogniser transcribed the coach's own greeting through
 * the speaker and filed it as the member's words.
 *
 * It is a named failure: **"the coach's own language becoming the member's evidence."**
 *
 * Android's own device pass could not have caught this — it runs with no microphone,
 * because the emulator's 16 kHz capture path is defective — so this JVM test is the only
 * guard this platform has for it.
 */
class CoachSpeakingTest {

    @Test
    fun `coachSpeaking closes capture and replyFinished reopens it`() = runBlocking {
        val source = CaptureEngineTest.FakeSource()
        val scheduler = CaptureEngineTest.ManualScheduler()
        val clock = CaptureEngineTest.ManualClock()
        var stopped = 0
        var started = 0
        val engine = CaptureEngine(source, scheduler, clock, CaptureTiming.standard).apply {
            onFinishTurn = {}
            onStopSource = { stopped++ }
        }
        engine.start()
        started++

        engine.coachSpeaking()
        assertFalse("the microphone stayed open while the coach spoke", source.isRunning)
        assertEquals("the source was stopped through the controller's hook, which is " +
            "asynchronous; the engine must stop it directly and await it", 0, stopped)

        engine.replyFinished()
        assertTrue("capture did not reopen after the coach finished", source.isRunning)
    }

    @Test
    fun `coachSpeaking does nothing unless capture is open`() = runBlocking {
        val source = CaptureEngineTest.FakeSource()
        var stopped = 0
        val engine = CaptureEngine(source, CaptureEngineTest.ManualScheduler(), CaptureEngineTest.ManualClock(), CaptureTiming.standard).apply {
            onFinishTurn = {}
            onStopSource = { stopped++ }
        }
        // Never started: the engine is idle, and a late greeting must not close a
        // microphone that some other part of the flow is relying on.
        engine.coachSpeaking()
        assertEquals(0, source.stopped)
        assertEquals(0, stopped)
    }
}

/**
 * FR-9 is the OPENING posture: "the member speaks first".
 *
 * The greeting fires on a timer measured from the tap, but a member's TURN is not sent
 * until 3s of silence plus a 2s grace window after they stop talking. Cancelling the
 * greeting when the turn is sent is five seconds too late — and on the owner's iPhone, on
 * 3 September 2026, the coach greeted him AFTER he had spoken, answering nothing he said.
 *
 * Android could not have found it: its device pass runs with no microphone.
 */
class GreetingOpeningTest {

    private fun engineWith(source: CaptureEngineTest.FakeSource, stopped: () -> Unit) =
        CaptureEngine(
            source,
            CaptureEngineTest.ManualScheduler(),
            CaptureEngineTest.ManualClock(),
            CaptureTiming.standard,
        ).apply {
            onFinishTurn = {}
            onStopSource = { stopped() }
        }

    @Test
    fun `the coach never greets a member who has already spoken`() = runBlocking {
        val source = CaptureEngineTest.FakeSource()
        var stopped = 0
        val engine = engineWith(source) { stopped++ }
        engine.start()

        source.speechStarted()

        assertFalse("the coach was allowed to greet a member who had spoken", engine.coachSpeaking())
        assertEquals("capture was closed for a greeting that must not happen", 0, source.stopped)
        assertEquals(0, stopped)
    }

    @Test
    fun `a silent member still gets an opening`() = runBlocking {
        val source = CaptureEngineTest.FakeSource()
        var stopped = 0
        val engine = engineWith(source) { stopped++ }
        engine.start()

        assertTrue("the coach was refused an opening it should have had", engine.coachSpeaking())
        // The SOURCE is stopped, directly and synchronously — not the controller's hook,
        // which launches the stop elsewhere and returns before it has happened.
        assertFalse("the microphone stayed open for the opening", source.isRunning)
        assertEquals(0, stopped)
    }

    /**
     * A NEW SESSION restores the opening; resuming the same one does not.
     *
     * The distinction is the whole point. Ending a session returns the engine to IDLE, and
     * the next `start()` is a genuinely new conversation with a new opening. Reopening
     * capture mid-session — after a hold, say — is the same conversation, and a member who
     * has already spoken must not be greeted as though they had not.
     */
    @Test
    fun `a new session restores the opening but resuming one does not`() = runBlocking {
        val source = CaptureEngineTest.FakeSource()
        val engine = engineWith(source) {}
        engine.start()
        source.speechStarted()
        assertFalse(engine.coachSpeaking())

        // Same session, capture reopening: still no opening to fill.
        engine.replyFinished()
        assertFalse(
            "resuming a session offered a greeting to a member who had already spoken",
            engine.coachSpeaking(),
        )

        // A new session: the engine goes idle and starts again.
        engine.stop()
        engine.start()
        assertTrue("a new session did not restore the opening", engine.coachSpeaking())
    }
}

/**
 * **"nothing is listening"** must be literal, not a state flag.
 *
 * Opening the source is the one thing this engine does that SUSPENDS, and on this platform
 * it suspends on every call: `OnDeviceSpeechSource.start()` is `withContext(Dispatchers.Main)`
 * and the controller drives the engine from `lifecycleScope`, whose dispatcher is
 * `Dispatchers.Main.immediate` — a different interceptor, so `withContext` posts to the
 * looper. Everything a member can do while that window is open is here.
 *
 * These are the only tests in this suite that can see the window at all. The rest run with
 * [CaptureEngineTest.FakeSource.holdsStart] off, where `start()` has no suspension point
 * and nothing can interleave — so a green suite without this class proves nothing about the
 * guard, and a future agent could delete the guard and never know.
 *
 * `runTest`, not `runBlocking`: `launch` and the gate then interleave on one deterministic
 * scheduler, and a forgotten release fails as a hang rather than as a pass.
 */
class CaptureReopenTest {

    private val silence get() = CaptureTiming.standard.silenceClosesCapture
    private val grace get() = CaptureTiming.standard.graceBeforeSend

    private class Harness {
        val source = CaptureEngineTest.FakeSource()
        val scheduler = CaptureEngineTest.ManualScheduler()
        val clock = CaptureEngineTest.ManualClock()
        val turns = mutableListOf<CapturedTurn>()
        val engine = CaptureEngine(source, scheduler, clock).apply {
            onTurn = { turns += it }
            onFinishTurn = { runBlocking { source.finishTurn() } }
            onStopSource = { runBlocking { source.stop() } }
        }
    }

    /** The path every session takes. The gate is off, and nothing about it changes. */
    @Test
    fun `a normal start opens capture and reaches listening`() = runTest {
        val h = Harness()
        h.engine.start()

        assertEquals(CaptureEngine.State.LISTENING, h.engine.state)
        assertTrue("capture did not open on an ordinary start", h.source.isOpen)
        assertEquals(1, h.source.started)
    }

    /**
     * **Hold-A** — the `startCapture` case, and the one a state re-check cannot see.
     *
     * `start()` is called from IDLE, and [CaptureEngine.stop] leaves IDLE: the state before
     * and after are the same value, so any predicate over state is blind here by
     * construction. What differs is that a close HAPPENED, which is an event, not a state.
     */
    @Test
    fun `a session that ends while the recogniser is coming up leaves nothing listening`() = runTest {
        val h = Harness()
        h.source.holdsStart = true

        val opening = launch { h.engine.start() }
        h.source.startIsSuspended()
        // PRECONDITION, asserted after the join below rather than here: a throw before
        // [releaseStart] leaves the child parked and the failure arrives sixty seconds
        // later as a hang instead of as this message. Captured now, checked then.
        //
        // Without it these four pass SILENTLY when the gate stops gating. Proved, not
        // supposed: remove `g.await()` from [FakeSource.start] and all four stay green —
        // then delete both engine re-checks on top of that and they are STILL green, the
        // suite reporting success on an engine with the whole fix removed. These four are
        // the only tests in this suite that can see this bug class at all, so a silent
        // failure here is the shape this repository keeps meeting: a check that reports
        // success because it never ran.
        val windowExisted = !h.source.isOpen

        // The member closes the app while the recogniser is still coming up.
        h.engine.stop()

        h.source.releaseStart()
        opening.join()
        assertTrue(
            "PRECONDITION: the recogniser was already up — the window under test never existed",
            windowExisted,
        )

        assertFalse(
            "a live recogniser on a session the member has left",
            h.source.isOpen,
        )
        assertEquals(CaptureEngine.State.IDLE, h.engine.state)
        assertEquals("a timer survived the ended session", 0, h.scheduler.pendingCount)
    }

    /**
     * **Hold-B** — the dial 2/3 path: the member taps to reopen capture after
     * a safety statement, then closes the app before the recogniser has come up.
     */
    @Test
    fun `a session closed on the tap that reopened it leaves nothing listening`() = runTest {
        val h = Harness()
        h.engine.start()
        h.engine.hold()
        assertEquals(CaptureEngine.State.HELD, h.engine.state)

        h.source.holdsStart = true
        val reopening = launch { h.engine.start() }   // the member's tap
        h.source.startIsSuspended()
        // PRECONDITION, asserted after the join below rather than here: a throw before
        // [releaseStart] leaves the child parked and the failure arrives sixty seconds
        // later as a hang instead of as this message. Captured now, checked then.
        //
        // Without it these four pass SILENTLY when the gate stops gating. Proved, not
        // supposed: remove `g.await()` from [FakeSource.start] and all four stay green —
        // then delete both engine re-checks on top of that and they are STILL green, the
        // suite reporting success on an engine with the whole fix removed. These four are
        // the only tests in this suite that can see this bug class at all, so a silent
        // failure here is the shape this repository keeps meeting: a check that reports
        // success because it never ran.
        val windowExisted = !h.source.isOpen

        h.engine.stop()

        h.source.releaseStart()
        reopening.join()
        assertTrue(
            "PRECONDITION: the recogniser was already up — the window under test never existed",
            windowExisted,
        )

        assertFalse(
            "a live recogniser on a session the member has left",
            h.source.isOpen,
        )
        assertEquals(CaptureEngine.State.IDLE, h.engine.state)
    }

    /**
     * **Hold-C** — a hold that lands while capture is reopening still holds.
     *
     * The state is the same before and after here too, and it is not IDLE: proof the epoch
     * is not merely an idle-to-idle patch. This is the rule's own case and the worst of
     * them — the safety statement has just played, and capture must not come back up.
     */
    @Test
    fun `a hold that lands while capture is reopening still holds`() = runTest {
        val h = Harness()
        h.engine.start()
        h.engine.hold()

        h.source.holdsStart = true
        val reopening = launch { h.engine.start() }
        h.source.startIsSuspended()
        // PRECONDITION, asserted after the join below rather than here: a throw before
        // [releaseStart] leaves the child parked and the failure arrives sixty seconds
        // later as a hang instead of as this message. Captured now, checked then.
        //
        // Without it these four pass SILENTLY when the gate stops gating. Proved, not
        // supposed: remove `g.await()` from [FakeSource.start] and all four stay green —
        // then delete both engine re-checks on top of that and they are STILL green, the
        // suite reporting success on an engine with the whole fix removed. These four are
        // the only tests in this suite that can see this bug class at all, so a silent
        // failure here is the shape this repository keeps meeting: a check that reports
        // success because it never ran.
        val windowExisted = !h.source.isOpen

        // The dial reaches position 2 or 3 again while the recogniser is coming up.
        h.engine.hold()

        h.source.releaseStart()
        reopening.join()
        assertTrue(
            "PRECONDITION: the recogniser was already up — the window under test never existed",
            windowExisted,
        )

        assertFalse(
            "capture reopened after a hold",
            h.source.isOpen,
        )
        assertEquals(CaptureEngine.State.HELD, h.engine.state)
    }

    /**
     * **Hold-D** — the guard iOS has had since it was written and this client never had.
     *
     * The member ends the session as the coach finishes speaking, and `replyFinished()` is
     * already suspended inside `source.start()` when they do.
     */
    @Test
    fun `a reply that finishes into an ended session leaves nothing listening`() = runTest {
        val h = Harness()
        h.engine.start()
        h.source.speechStarted()
        h.source.transcribe(TranscriptRun("hello"))
        h.source.speechEnded()
        h.scheduler.fire(silence)
        h.scheduler.fire(grace)
        assertEquals(CaptureEngine.State.REPLYING, h.engine.state)

        h.source.holdsStart = true
        val reopening = launch { h.engine.replyFinished() }
        h.source.startIsSuspended()
        // PRECONDITION, asserted after the join below rather than here: a throw before
        // [releaseStart] leaves the child parked and the failure arrives sixty seconds
        // later as a hang instead of as this message. Captured now, checked then.
        //
        // Without it these four pass SILENTLY when the gate stops gating. Proved, not
        // supposed: remove `g.await()` from [FakeSource.start] and all four stay green —
        // then delete both engine re-checks on top of that and they are STILL green, the
        // suite reporting success on an engine with the whole fix removed. These four are
        // the only tests in this suite that can see this bug class at all, so a silent
        // failure here is the shape this repository keeps meeting: a check that reports
        // success because it never ran.
        val windowExisted = !h.source.isOpen

        h.engine.stop()

        h.source.releaseStart()
        reopening.join()
        assertTrue(
            "PRECONDITION: the recogniser was already up — the window under test never existed",
            windowExisted,
        )

        assertFalse(
            "a live recogniser on a session the member has left",
            h.source.isOpen,
        )
        assertEquals(CaptureEngine.State.IDLE, h.engine.state)
    }
}
