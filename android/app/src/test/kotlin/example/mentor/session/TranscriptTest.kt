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
import example.mentor.capture.CaptureTiming
import example.mentor.capture.CapturedTurn
import example.mentor.capture.TranscriptRun
import example.mentor.content.FixtureContent
import example.mentor.transport.TurnTransport
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

/**
 * Surface 1e and the keep-open setting in the controller (story 1.9). The mirror of the iOS
 * `TranscriptTests`.
 *
 * The coach's words as text, one tap away; the per-member setting, read from
 * the server at session start and written by the toggle. The greeting is the simplest real
 * coach turn to drive, and it is the turn story 1.9 had to bring into the transcript on
 * purpose.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class TranscriptTest {

    /** The real [TurnTransport] with its routes answered here; the wire is unreachable. */
    private class FakeTransport(
        private val held: Boolean = false,
        private val readFails: Boolean = false,
        private val writeFails: Boolean = false,
        /**
         * The write of this value is refused — and its refusal lands only AFTER the other
         * write has succeeded, the order the review of 8 September 2026 named. Keyed on the
         * value rather than on arrival, because two IO hops reach the fake in either order.
         */
        private val lateRefusedWrite: Boolean? = null,
        /** A read that does not answer until this is released: the black-holed network. */
        private val readBlocksOn: CountDownLatch? = null,
        private val frames: List<TurnTransport.ReplySegment> = emptyList(),
        private val statement: String? = null,
        private val hold: Boolean = false,
    ) : TurnTransport(Configuration(baseUrl = "http://stub", memberId = "dev-member")) {
        val reads = CopyOnWriteArrayList<Unit>()
        val writes = CopyOnWriteArrayList<Boolean>()
        val turns = CopyOnWriteArrayList<String>()
        private val laterWriteLanded = CountDownLatch(1)

        override fun recordConsent(textVersion: Int) = Unit
        override fun dismissPointer() = Unit
        override fun readTranscriptSetting(): Boolean {
            reads.add(Unit)
            readBlocksOn?.await()
            if (readFails) throw Failure.Server(500)
            return held
        }
        override fun writeTranscriptSetting(keepOpen: Boolean) {
            writes.add(keepOpen)
            if (writeFails) throw Failure.Server(500)
            if (lateRefusedWrite != null) {
                if (keepOpen == lateRefusedWrite) {
                    laterWriteLanded.await()
                    throw Failure.Server(500)
                }
                laterWriteLanded.countDown()
            }
        }
        private fun reply(onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> = flow {
            onEngine(
                EngineSignal(
                    state = EngineState.OPEN,
                    statement = statement?.let { StatementRef.from(it) },
                    capsSuspended = false,
                    pointerNumber = null,
                ),
            )
            if (!hold) frames.forEach { emit(it) }
        }
        override fun greet(sessionId: String, onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> {
            turns.add("greeting")
            return reply(onEngine)
        }
        override fun send(turn: CapturedTurn, sessionId: String, onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> {
            turns.add("turn")
            return reply(onEngine)
        }
    }

    private fun controller(
        scope: TestScope,
        transport: TurnTransport?,
        source: CaptureEngineTest.FakeSource = CaptureEngineTest.FakeSource(),
    ): SessionController {
        // A device that has already answered the OS prompt: the transcript is what these
        // test, and the permission path is PermissionGateTest's.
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
        content = FixtureContent.store(),
        )
    }

    /** An ordinary coach frame: words beside audio, not a statement. */
    private fun frame(text: String, vararg audio: Byte) =
        TurnTransport.ReplySegment(text, audio, statement = false)

    /** The statement's frame, as the transport marks it from `X-Coach-Statement`. */
    private fun statementFrame(text: String = "", vararg audio: Byte) =
        TurnTransport.ReplySegment(text, audio, statement = true)

    private fun activity(): Activity = Robolectric.buildActivity(Activity::class.java).create().get()

    /** A real deadline, not a count of yields (the 7 September 2026 lesson). */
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

    /** Starts a session and lets the opening greeting fire. */
    private fun TestScope.startAndGreet(controller: SessionController, transport: FakeTransport) {
        controller.toggleSession(activity())
        assertTrue("the session did not go live", waitUntil { controller.state.value.isLive })
        // The setting read hops to IO and back; the greeting timer starts after it.
        assertTrue("the setting was never read", waitUntil { transport.reads.isNotEmpty() })
        waitUntil(200) { false }
        testScheduler.advanceTimeBy(CaptureTiming.standard.openingSilenceGreets.inWholeMilliseconds + 1)
        testScheduler.runCurrent()
    }

    /** A coach turn's line is the text of its frames, joined with a space. */
    @Test
    fun `a coach turn becomes one line, its frames' text joined with a space`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(
            frames = listOf(
                frame("Where does that land for you?", 1),
                frame("Take your time.", 2),
            ),
        )
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        assertTrue("no line arrived", scope.waitUntil { controller.state.value.transcript.size == 1 })
        assertEquals(
            listOf(TranscriptLine(TranscriptLine.Role.COACH, "Where does that land for you? Take your time.")),
            controller.state.value.transcript,
        )
        assertFalse("the transcript stood with the setting off", controller.state.value.transcriptStands)
    }

    /**
     * A statement frame adds no line: the wording renders on 1d from the
     * bundle, never among the lines — the statement's channel is 1d, whatever the transcript holds
     * (the owner's ruling on the handset, 8 September 2026, put both voices in the
     * transcript and left the statement where it was).
     */
    @Test
    fun `a statement frame adds no line`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(
            statement = "2/2",
            frames = listOf(statementFrame("", 9, 9)),
        )
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        assertTrue("the statement did not render on 1d", scope.waitUntil { controller.state.value.statement != null })
        scope.waitUntil(100) { false }
        assertTrue("a statement became a line: ${controller.state.value.transcript}", controller.state.value.transcript.isEmpty())
    }

    /**
     * TK-A2: the statement frame is known by the HEADER the transport read, never by its
     * text being empty. Words on that frame — none travel today — would still add no line.
     */
    @Test
    fun `a statement frame that carried text on the wire still adds no line`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(
            statement = "2/2",
            frames = listOf(statementFrame("words on the statement frame", 9, 9)),
        )
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        assertTrue("the statement did not render on 1d", scope.waitUntil { controller.state.value.statement != null })
        scope.waitUntil(100) { false }
        assertTrue(
            "a statement frame with text became a line: ${controller.state.value.transcript}",
            controller.state.value.transcript.isEmpty(),
        )
    }

    /**
     * The line IS the row. The server's `join` puts a space between every delivered
     * non-statement segment, empty ones included, so the client joins the same way: the
     * statement's frame is dropped, the first frame after it opens the line with its text
     * — empty here — and each later one appends a space and its text, even empty.
     */
    @Test
    fun `frames join exactly as the server joins them, empty text included`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(
            statement = "2/2",
            frames = listOf(statementFrame("", 9), frame("", 1), frame("hello.", 2), frame("", 3)),
        )
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        assertTrue("no line arrived", scope.waitUntil { controller.state.value.transcript.size == 1 })
        scope.waitUntil(100) { false }
        assertEquals(
            listOf(TranscriptLine(TranscriptLine.Role.COACH, " hello. ")),
            controller.state.value.transcript,
        )
    }

    /**
     * The member's own words are a line, before the coach's reply (the owner's ruling on the
     * handset, 8 September 2026): what the recogniser heard at the moment the turn was
     * sent, trimmed, in the member's role.
     */
    @Test
    fun `the member's words are a line, before the coach's reply`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        val transport = FakeTransport(frames = listOf(frame("Where does that land for you?", 1)))
        val controller = controller(scope, transport, source)
        scope.startAndGreet(controller, transport)
        assertTrue("the greeting never became a line", scope.waitUntil { controller.state.value.transcript.size == 1 })
        // The greeting's stream ends and capture reopens before the member can speak.
        scope.waitUntil(100) { false }

        // The member speaks, stops, and the two timers run out: one turn, sent.
        source.speechStarted()
        source.transcribe(TranscriptRun("  something is on my mind  "))
        source.speechEnded()
        val timing = CaptureTiming.standard
        scope.testScheduler.advanceTimeBy((timing.silenceClosesCapture + timing.graceBeforeSend).inWholeMilliseconds + 1)
        scope.testScheduler.runCurrent()

        assertTrue(
            "the member's words and the reply never both landed: ${controller.state.value.transcript}",
            scope.waitUntil { controller.state.value.transcript.size == 3 },
        )
        assertEquals(listOf("greeting", "turn"), transport.turns)
        assertEquals(
            listOf(
                TranscriptLine(TranscriptLine.Role.COACH, "Where does that land for you?"),
                TranscriptLine(TranscriptLine.Role.MEMBER, "something is on my mind"),
                TranscriptLine(TranscriptLine.Role.COACH, "Where does that land for you?"),
            ),
            controller.state.value.transcript,
        )
    }

    @Test
    fun `a hold adds no line`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(hold = true)
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)
        assertTrue(scope.waitUntil { transport.turns.isNotEmpty() })
        scope.waitUntil(100) { false }
        assertTrue(controller.state.value.transcript.isEmpty())
    }

    /** Session memory only: the lines go with the session, and nothing persists them. */
    @Test
    fun `ending the session clears the lines and closes the sheet`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(frames = listOf(frame("A line.", 1)))
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)
        assertTrue(scope.waitUntil { controller.state.value.transcript.size == 1 })

        controller.openSettings()
        assertTrue(controller.state.value.settingsSheetShowing)
        controller.toggleSession(activity())
        scope.testScheduler.runCurrent()

        assertFalse(controller.state.value.isLive)
        assertTrue("the lines survived the session", controller.state.value.transcript.isEmpty())
        assertFalse(controller.state.value.settingsSheetShowing)
    }

    /** The transcript stands only once there is a line (the owner's ruling on the handset). */
    @Test
    fun `the transcript stands only once there is a line`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(held = true, frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        controller.toggleSession(activity())
        assertTrue(scope.waitUntil { controller.state.value.isLive })
        assertTrue(scope.waitUntil { controller.state.value.transcriptKeepOpen })
        assertFalse("the transcript stood before anything was said", controller.state.value.transcriptStands)
        scope.waitUntil(200) { false }
        scope.testScheduler.advanceTimeBy(CaptureTiming.standard.openingSilenceGreets.inWholeMilliseconds + 1)
        scope.testScheduler.runCurrent()
        assertTrue(scope.waitUntil { controller.state.value.transcript.size == 1 })
        assertTrue(controller.state.value.transcriptStands)
    }

    /**
     * Read from the server at session start, BEFORE the greeting, so the
     * toggle never shows a state the server does not hold.
     */
    @Test
    fun `the setting is read from the server before the first coach turn`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(held = true, frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        assertFalse("on before anything was read; the default is off", controller.state.value.transcriptKeepOpen)

        scope.startAndGreet(controller, transport)
        assertTrue(
            "the server holds the setting on and the controller did not read it",
            scope.waitUntil { controller.state.value.transcriptKeepOpen },
        )
        assertTrue("the setting was never read", transport.reads.size == 1)
        assertTrue(scope.waitUntil { transport.turns.isNotEmpty() })
        // The read landed before the greeting was asked for; the order is the whole point.
        assertTrue(transport.reads.isNotEmpty() && transport.turns.first() == "greeting")
    }

    /**
     * The abandoned-session clock is armed BEFORE the setting read, so a read that never
     * answers cannot hold a live, listening session open (the review of 8 September 2026;
     * the owner's ruling of 30 August 2026 on the timer). The greeting still waits for the
     * read: nothing is asked of the server while it hangs.
     */
    @Test
    fun `a setting read that never answers neither holds the idle clock nor is greeted past`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val never = CountDownLatch(1)
        val transport = FakeTransport(readBlocksOn = never, frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        try {
            controller.toggleSession(activity())
            assertTrue("the session did not go live", scope.waitUntil { controller.state.value.isLive })
            assertTrue("the read was never begun", scope.waitUntil { transport.reads.isNotEmpty() })
            scope.waitUntil(200) { false }

            scope.testScheduler.advanceTimeBy(CaptureTiming.standard.sessionIdleEndsSession.inWholeMilliseconds + 1)
            scope.testScheduler.runCurrent()

            assertFalse(
                "the session outlived the abandoned-session timeout while the setting read hung",
                controller.state.value.isLive,
            )
            assertTrue("a greeting was asked for while the setting read hung: ${transport.turns}", transport.turns.isEmpty())
        } finally {
            // The blocked IO hop must not outlive the test.
            never.countDown()
        }
    }

    /** A failed read leaves the default and says nothing. */
    @Test
    fun `a failed read leaves the default off`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(readFails = true)
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)
        assertFalse(controller.state.value.transcriptKeepOpen)
        assertFalse("a failed setting read raised a notice", controller.state.value.connectionLost)
    }

    /** Applies immediately, no save step (UX-DR15); the server is told; only the toggle changes it. */
    @Test
    fun `the toggle applies at once, writes to the server, and nothing else changes it`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        controller.setTranscriptKeepOpen(true)
        assertTrue("the toggle did not apply immediately", controller.state.value.transcriptKeepOpen)
        assertTrue("the write never reached the server", scope.waitUntil { transport.writes == listOf(true) })

        controller.openSettings()
        controller.closeSettings()
        assertTrue("closing the settings sheet flipped the setting", controller.state.value.transcriptKeepOpen)
        controller.toggleSession(activity())
        scope.testScheduler.runCurrent()
        assertTrue("ending the session flipped the setting (it stays on until changed)", controller.state.value.transcriptKeepOpen)
    }

    /**
     * The session is live while the setting is read, so the member can flip
     * the toggle inside the read's round trip. The read landing afterwards must not put the
     * switch back to the server's OLD value — the write has already carried the new one, and
     * the client would be showing a state the server does not hold. Found on iOS under CI
     * load on 13 September 2026 and ported the same day; this test holds the read open on
     * purpose rather than waiting for a slow runner.
     */
    @Test
    fun `a read that lands after the toggle does not undo it`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val readHeld = CountDownLatch(1)
        // held = false: what the server held before the member's flip.
        val transport = FakeTransport(held = false, readBlocksOn = readHeld, frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        try {
            controller.toggleSession(activity())
            assertTrue("the session did not go live", scope.waitUntil { controller.state.value.isLive })
            assertTrue("the read was never begun", scope.waitUntil { transport.reads.isNotEmpty() })

            controller.setTranscriptKeepOpen(true)
            assertTrue("the toggle did not apply immediately", controller.state.value.transcriptKeepOpen)
            assertTrue("the write never reached the server", scope.waitUntil { transport.writes == listOf(true) })

            readHeld.countDown()
            scope.waitUntil(300) { false }
            assertTrue(
                "a read that landed after the toggle put the switch back to the server's old value (the client showed a state the server does not hold)",
                controller.state.value.transcriptKeepOpen,
            )
            assertFalse("a late read raised the notice", controller.state.value.connectionLost)
        } finally {
            readHeld.countDown()
        }
    }

    /** A refused write puts the toggle back where the server has it and tells the member. */
    @Test
    fun `a refused write reverts the toggle and raises the connection-lost notice`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(writeFails = true, frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        controller.setTranscriptKeepOpen(true)
        assertTrue(scope.waitUntil { controller.state.value.connectionLost })
        assertFalse("the toggle stayed on after the server refused", controller.state.value.transcriptKeepOpen)
    }

    /**
     * Two writes in flight, answered out of order: the first is refused AFTER the second
     * has succeeded. Only the latest write may revert the value or touch the notice, so the
     * screen ends where the member left it, with no notice standing for a value they had
     * already moved past (the review of 8 September 2026).
     */
    @Test
    fun `an earlier write's late refusal cannot revert a later write or raise the notice`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val transport = FakeTransport(lateRefusedWrite = true, frames = listOf(frame("Hello.", 1)))
        val controller = controller(scope, transport)
        scope.startAndGreet(controller, transport)

        controller.setTranscriptKeepOpen(true)
        controller.setTranscriptKeepOpen(false)
        assertTrue("both writes did not reach the server", scope.waitUntil { transport.writes.size == 2 })
        scope.waitUntil(200) { false }

        assertEquals(setOf(true, false), transport.writes.toSet())
        assertFalse("the second write's value did not stand", controller.state.value.transcriptKeepOpen)
        assertFalse(
            "an earlier write's late refusal raised the connection-lost notice over a later success",
            controller.state.value.connectionLost,
        )
    }

    /** A build with no server: the default, and nothing claimed. */
    @Test
    fun `with no server the setting is off and the toggle says so honestly`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val controller = controller(scope, transport = null)
        controller.toggleSession(activity())
        assertTrue(scope.waitUntil { controller.state.value.isLive })
        assertFalse(controller.state.value.transcriptKeepOpen)
        controller.setTranscriptKeepOpen(true)
        assertFalse("a toggle with nowhere to write claimed to have applied", controller.state.value.transcriptKeepOpen)
        assertTrue(controller.state.value.connectionLost)
    }
}
