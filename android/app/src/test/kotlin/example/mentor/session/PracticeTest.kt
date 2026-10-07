package example.mentor.session

import android.Manifest
import android.app.Activity
import android.app.Application
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runTest
import example.mentor.capture.CaptureEngineTest
import example.mentor.capture.CaptureLog
import example.mentor.capture.CaptureTiming
import example.mentor.capture.CapturedTurn
import example.mentor.capture.SpeechSource
import example.mentor.capture.SpeechSourceEvent
import example.mentor.transport.TurnTransport
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowMediaPlayer

/**
 * Practice inside the conversation in the controller (story 1.10). The mirror of the iOS
 * `PracticeTests`.
 *
 * The transport is the real [TurnTransport] with its routes answered here and the two
 * practice headers carried in the engine signal; the engine is the real one on the test
 * scope's virtual clock, so the scripted silence is advanced by hand rather than waited
 * for. The greeting is the simplest real coach turn to drive.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class PracticeTest {

    private class FakeTransport(
        private val frames: List<TurnTransport.ReplySegment>,
        private val practice: TurnTransport.PracticeRef? = null,
    ) : TurnTransport(Configuration(baseUrl = "http://stub", memberId = "dev-member")) {
        override fun recordConsent(textVersion: Int) = Unit
        override fun dismissPointer() = Unit
        override fun readTranscriptSetting(): Boolean = false
        override fun writeTranscriptSetting(keepOpen: Boolean) = Unit
        private fun reply(onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> = flow {
            onEngine(EngineSignal(state = EngineState.OPEN, statement = null, practice = practice, capsSuspended = false, pointerNumber = null))
            frames.forEach { emit(it) }
        }
        override fun greet(sessionId: String, onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> = reply(onEngine)
        override fun send(turn: CapturedTurn, sessionId: String, onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> = reply(onEngine)
    }

    private fun controller(scope: TestScope, transport: TurnTransport, source: SpeechSource): SessionController {
        shadowOf(ApplicationProvider.getApplicationContext<Application>())
            .grantPermissions(Manifest.permission.RECORD_AUDIO)
        return SessionController(
            context = ApplicationProvider.getApplicationContext(),
            scope = scope,
            serviceNotificationText = "notification",
            permissionGranted = { true },
            rememberPermission = {},
            forgetPermission = {},
            transport = transport,
            source = source,
        )
    }

    private fun activity(): Activity = Robolectric.buildActivity(Activity::class.java).create().get()

    // ------------------------------------------------------------- audio that takes time

    /**
     * Every clip this test creates, so a test can ask whether anything is still sounding.
     *
     * [ReplyPlayer][example.mentor.transport.ReplyPlayer] exposes nothing — no
     * `isPlaying`, no state — and is constructed inside [SessionController] rather than
     * passed to it, so clause one of owner ruling 2, "the audio stops", cannot be asserted
     * through either of them. The shadow underneath is the only observer available, and it
     * is enough: it is the real player being watched, not a double standing in for it.
     */
    private val clips = mutableListOf<ShadowMediaPlayer>()

    private fun soundIsPlaying(): Boolean = clips.any { it.isReallyPlaying }

    /**
     * Makes clips from here on play for ten minutes of the shadow's clock, which nothing in
     * these tests advances — so a clip that starts keeps playing until something stops it.
     *
     * **This is the instrument the practice suite did not have.** Robolectric refuses a data
     * source it has not been told about, so `MediaPlayer.prepare` throws inside `play`, the
     * catch resumes the caller before `suspendCancellableCoroutine` returns, and the clip
     * occupies NO time at all. Every practice test here ran in that world: the frames carry
     * three undecodable bytes, so "the line is playing" was a state no test could ever be
     * in, and the branches that serve them went unexercised
     * through implementation, three review layers and a device pass.
     *
     * Called at the moment the window is wanted, never in setup.
     */
    private fun soundBecomesReal() {
        ShadowMediaPlayer.setCreateListener { _, shadow -> clips += shadow }
        ShadowMediaPlayer.setMediaInfoProvider { ShadowMediaPlayer.MediaInfo(10 * 60 * 1000, 0) }
    }

    /**
     * [CaptureEngineTest.FakeSource] with one addition: it records, at the instant the
     * microphone opens, whether any clip was still sounding.
     *
     * The audio-then-capture ORDERING is otherwise invisible to this suite — the engine's log
     * has no entry for the player, so there is nothing for the audio to be ordered against.
     * A recogniser opened under the coach's own audio transcribes the coach as the member
     * (`CaptureEngine.coachSpeaking`, 3 September 2026).
     */
    private class WatchingSource(private val soundIsPlaying: () -> Boolean) : SpeechSource {
        override var onEvent: ((SpeechSourceEvent) -> Unit)? = null
        var started = 0
        var stopped = 0
        val isRunning: Boolean get() = started > stopped

        /** Set if the microphone was ever opened while a clip was still sounding. */
        var openedOverSound = false

        override suspend fun start() {
            started++
            if (soundIsPlaying()) openedOverSound = true
        }

        override suspend fun finishTurn() = Unit
        override suspend fun stop() { stopped++ }
    }

    /**
     * The engine's own account, on the virtual clock. Uninstalled after every test: the sink
     * is a global with no `uninstall`, and a test that leaves its own list behind swallows
     * every later test's lines in the same JVM.
     */
    private fun log(scope: TestScope): List<String> {
        val lines = mutableListOf<String>()
        CaptureLog.install { line -> lines += "[t=${scope.testScheduler.currentTime}] $line" }
        return lines
    }

    private fun List<String>.stateSequence(): List<String> =
        map { it.substringAfter("] ") }.filter { it.startsWith("state") || it.startsWith("practice") }

    @After
    fun silenceTheLog() = CaptureLog.install { }

    private fun TestScope.waitUntil(upToMillis: Long = 3_000, condition: () -> Boolean): Boolean {
        val deadline = System.currentTimeMillis() + upToMillis
        while (System.currentTimeMillis() < deadline) {
            testScheduler.runCurrent()
            if (condition()) return true
            Thread.sleep(5)
        }
        testScheduler.runCurrent()
        return condition()
    }

    /** Starts a session and lets the opening greeting fire — as a practice turn. */
    private fun TestScope.startAndGreet(controller: SessionController) {
        controller.toggleSession(activity())
        assertTrue("the session did not go live", waitUntil { controller.state.value.isLive })
        waitUntil(200) { false }
        testScheduler.advanceTimeBy(CaptureTiming.standard.openingSilenceGreets.inWholeMilliseconds + 1)
        testScheduler.runCurrent()
    }

    private fun aPracticeTurn(holdMillis: Long = 8_000L) = FakeTransport(
        frames = listOf(TurnTransport.ReplySegment("A neutral test line.", byteArrayOf(1, 2, 3), statement = false, practice = true)),
        practice = TurnTransport.PracticeRef("dev-fixture", 0, holdMillis),
    )

    @Test
    fun `the practice line plays, then capture holds for the wire's duration with no UI change`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        // The engine's own account of its states, on the virtual clock, so the order of
        // events is asserted rather than inferred from flags.
        val log = mutableListOf<String>()
        example.mentor.capture.CaptureLog.install { line -> log += "[t=${scope.testScheduler.currentTime}] $line" }
        val controller = controller(scope, aPracticeTurn(8_000L), source)
        scope.startAndGreet(controller)

        assertTrue("practice never began", scope.waitUntil { controller.state.value.practiceHolding })
        scope.waitUntil(100) { false }
        assertFalse("the source must stay stopped through the silence", source.isRunning)
        assertTrue(controller.state.value.isLive)
        // No UI appears: the button reads as during any coach reply — live, not held.
        assertTrue("the button changed during practice", controller.state.value.listening)
        assertFalse("practice must never set the held flag", controller.state.value.captureHeld)
        assertTrue(controller.state.value.idleTimeoutApplies)

        // The hold is the wire's. The greeting fired at 6 000 ms and the line "played" at
        // once, so the hold ends at 14 000 ms: one millisecond short of it, still holding;
        // at it, reopened. (startAndGreet leaves the clock at 6 001.)
        scope.testScheduler.advanceTimeBy(7_998L)
        scope.testScheduler.runCurrent()
        assertTrue("capture reopened before the wire's duration", controller.state.value.practiceHolding)
        assertFalse(source.isRunning)
        scope.testScheduler.advanceTimeBy(2L)
        scope.testScheduler.runCurrent()
        assertTrue(scope.waitUntil { !controller.state.value.practiceHolding && source.isRunning })
        assertEquals(
            listOf("state IDLE -> LISTENING", "state LISTENING -> REPLYING", "practice: holding capture for 8s",
                "state REPLYING -> PRACTISING", "practice: hold ended", "state PRACTISING -> LISTENING"),
            log.map { it.substringAfter("] ") }.filter { it.startsWith("state") || it.startsWith("practice") },
        )
        assertTrue("the hold ended on the wire's clock, not another", log.any { it.startsWith("[t=14000] practice: hold ended") })
    }

    @Test
    fun `when the hold ends capture reopens`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        val controller = controller(scope, aPracticeTurn(8_000L), source)
        scope.startAndGreet(controller)
        assertTrue(scope.waitUntil { controller.state.value.practiceHolding })
        scope.waitUntil(100) { false }

        scope.testScheduler.advanceTimeBy(8_001L)
        scope.testScheduler.runCurrent()
        assertTrue("capture did not reopen after the hold", scope.waitUntil { source.isRunning && !controller.state.value.practiceHolding })
        assertTrue("the session must stay live after a practice", controller.state.value.isLive)
    }

    @Test
    fun `the practice line is a coach line in the transcript, from the frame's text`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val controller = controller(scope, aPracticeTurn(), CaptureEngineTest.FakeSource())
        scope.startAndGreet(controller)
        assertTrue(scope.waitUntil { controller.state.value.transcript.size == 1 })
        assertEquals(listOf(TranscriptLine(TranscriptLine.Role.COACH, "A neutral test line.")), controller.state.value.transcript)
        assertFalse("with the setting off nothing stands (owner ruling 4)", controller.state.value.transcriptStands)
        assertTrue("a practice line is never a statement", controller.state.value.statement == null)
    }

    /** Owner ruling 2: a tap during the hold interrupts; capture reopens and the session stays live. */
    @Test
    fun `a tap during the hold interrupts without ending the session`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        val controller = controller(scope, aPracticeTurn(20_000L), source)
        scope.startAndGreet(controller)
        assertTrue(scope.waitUntil { controller.state.value.practiceHolding })
        scope.waitUntil(100) { false }
        assertFalse(source.isRunning)

        controller.toggleSession(activity())
        assertTrue("the tap did not reopen capture", scope.waitUntil { source.isRunning })
        assertTrue("the tap ended the session; ruling 2 says it interrupts", controller.state.value.isLive)
        assertFalse(controller.state.value.practiceHolding)

        // The wire's hold, had it survived, would fire now and change nothing.
        scope.testScheduler.advanceTimeBy(20_001L)
        scope.testScheduler.runCurrent()
        assertTrue(controller.state.value.isLive)

        // A second tap, once capture is open, ends the session as always.
        controller.toggleSession(activity())
        assertTrue(scope.waitUntil { !controller.state.value.isLive })
    }

    /**
     * `[OWNER RULING 2]` The during-the-LINE half: "a tap during practice — **the line** or
     * the silence — INTERRUPTS ... capture reopens WITHOUT the tone, and the session STAYS
     * LIVE."
     *
     * This is why [SessionController.playSegment] marks practice BEFORE it plays the frame.
     * Nothing exercised the branch that serves it on either client: the practice frames
     * carry three undecodable bytes, so the line's playback occupied no time, the state
     * "practising, line still playing" never existed, and emptying that branch — so that a
     * tap never stopped the line — left this whole suite green. The coach would have kept
     * speaking over a member who had just asked it to stop.
     */
    @Test
    fun `a tap while the practice line is still playing interrupts it and capture reopens`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = WatchingSource { soundIsPlaying() }
        val log = log(scope)
        // Before the greeting, so it is the LINE itself that takes time.
        soundBecomesReal()
        val controller = controller(scope, aPracticeTurn(20_000L), source)
        scope.startAndGreet(controller)

        assertTrue("the practice frame never arrived", scope.waitUntil { controller.state.value.practiceHolding })
        scope.waitUntil(100) { false }
        assertTrue("the line is not playing, so the tap below would land in the silence", soundIsPlaying())
        assertFalse(
            "the hold has begun, so this is the silence and not the line",
            log.any { it.contains("practice: holding capture") },
        )

        controller.toggleSession(activity())

        assertTrue("the tap did not reopen capture", scope.waitUntil { source.isRunning })
        assertFalse("the line kept playing over a member who asked it to stop", soundIsPlaying())
        assertFalse("capture reopened with the line still audible", source.openedOverSound)
        assertTrue("the tap ended the session; ruling 2 says it interrupts", controller.state.value.isLive)
        assertFalse(controller.state.value.practiceHolding)
        assertFalse("practice must never set the held flag", controller.state.value.captureHeld)
        assertTrue("the button's look changed during practice", controller.state.value.listening)
        // Interrupted, so the wire's hold never arms.
        assertEquals(
            listOf("state IDLE -> LISTENING", "state LISTENING -> REPLYING", "state REPLYING -> LISTENING"),
            log.stateSequence(),
        )
    }

    /**
     * The session ending in the same instant the hold ends. The engine does
     * not call [SessionController]'s `practiceHoldEnded`: the callback it hands the host
     * LAUNCHES it, so an ending can land between the timer firing and the handler running,
     * and the handler's entry guard is then all that stands between the member leaving and
     * a microphone reopened behind them. Until Story 1.4 the tone tests reached that
     * guard's twin, after the tone; with the tone gone, this reaches the guard itself.
     *
     * The abandoned-session timer and the hold are made due at the same virtual instant.
     * The greeting's engine signal re-arms the idle clock at 6 000 and the hold is armed
     * after it, also at 6 000, so the idle timer runs first: it ends the session, then the
     * hold fires and launches the handler, which runs against the ended session.
     */
    @Test
    fun `the session ending as the hold ends never reopens the microphone`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        val log = log(scope)
        val idle = CaptureTiming.standard.sessionIdleEndsSession.inWholeMilliseconds
        val controller = controller(scope, aPracticeTurn(idle), source)
        scope.startAndGreet(controller)
        assertTrue(scope.waitUntil { controller.state.value.practiceHolding })
        scope.waitUntil(100) { false }
        assertEquals("capture opened once, with the session", 1, source.started)

        val due = 6_000L + idle
        scope.testScheduler.advanceTimeBy(due - scope.testScheduler.currentTime)
        assertTrue("the session ended before the instant under test", controller.state.value.isLive)
        assertTrue(controller.state.value.practiceHolding)
        scope.testScheduler.runCurrent()
        assertTrue("the abandoned-session timer did not end the session", scope.waitUntil { !controller.state.value.isLive })

        // The precondition, from the engine's own account: the hold DID end in that instant,
        // so its handler was launched after the ending and ran against it.
        assertTrue(
            "the hold did not end at t=$due, so this test proves nothing: ${log.stateSequence()}",
            log.any { it.startsWith("[t=$due] practice: hold ended") },
        )
        assertEquals("the microphone was opened again on a session the member had left", 1, source.started)
        assertFalse("nothing may be left listening", source.isRunning)
        assertEquals(
            listOf(
                "state IDLE -> LISTENING", "state LISTENING -> REPLYING",
                "practice: holding capture for ${CaptureTiming.standard.sessionIdleEndsSession}",
                "state REPLYING -> PRACTISING", "practice: hold ended", "state PRACTISING -> IDLE",
            ),
            log.stateSequence(),
        )
    }

    @Test
    fun `an ordinary turn holds nothing`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        val transport = FakeTransport(frames = listOf(TurnTransport.ReplySegment("Hello.", byteArrayOf(1), statement = false)))
        val controller = controller(scope, transport, source)
        scope.startAndGreet(controller)
        assertTrue(scope.waitUntil { controller.state.value.transcript.size == 1 })
        assertTrue("capture did not reopen after an ordinary greeting", scope.waitUntil { source.isRunning })
        assertFalse(controller.state.value.practiceHolding)
    }
}
