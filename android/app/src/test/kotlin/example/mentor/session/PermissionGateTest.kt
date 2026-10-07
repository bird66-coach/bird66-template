package example.mentor.session

import android.Manifest
import android.app.Activity
import android.app.Application
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emptyFlow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runTest
import example.mentor.capture.CaptureEngineTest
import example.mentor.capture.CaptureTiming
import example.mentor.capture.CapturedTurn
import example.mentor.capture.SpeechSource
import example.mentor.capture.TranscriptRun
import example.mentor.transport.TurnTransport
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/**
 * The client half of the vendor-permission gate, in the controller (story 1.8).
 *
 * The enforcing half is the SERVER, and it is tested there. This is the other
 * side of the two-sided guard: the client does not start a session without a
 * recorded grant. "One check is not enough."
 *
 * The parity claim with iOS is what these hold. `PermissionSheetTest` proves the sheet
 * behaves; this proves the tap reaches it.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class PermissionGateTest {

    private fun controller(
        scope: TestScope,
        granted: Boolean,
        remembered: MutableList<Pair<String, Int>> = mutableListOf(),
        forgotten: MutableList<Unit> = mutableListOf(),
        transport: TurnTransport? = null,
        source: SpeechSource = CaptureEngineTest.FakeSource(),
    ) = SessionController(
        context = ApplicationProvider.getApplicationContext(),
        scope = scope,
        serviceNotificationText = "notification",
        permissionGranted = { granted },
        rememberPermission = { version -> remembered.add("dev-member" to version) },
        forgetPermission = { forgotten.add(Unit) },
        transport = transport,
        source = source,
    )

    private fun activity(): Activity =
        Robolectric.buildActivity(Activity::class.java).create().get()

    /**
     * The server's answer, without a server. It is the real [TurnTransport] with its four
     * routes answered here; the wire beneath is untouched and unreachable.
     */
    private class FakeTransport(
        private val onConsent: (Int) -> Unit = {},
        private val onTurn: () -> Unit = {},
        private val onGreet: () -> Unit = {},
    ) : TurnTransport(Configuration(baseUrl = "http://stub", memberId = "dev-member")) {
        override fun recordConsent(textVersion: Int) = onConsent(textVersion)
        override fun dismissPointer() = Unit

        /** Story 1.9 added the setting read to session start; answered here, off. */
        @Volatile var settingRead = false
        override fun readTranscriptSetting(): Boolean { settingRead = true; return false }
        override fun writeTranscriptSetting(keepOpen: Boolean) = Unit
        override fun greet(sessionId: String, onEngine: (EngineSignal) -> Unit): Flow<ReplySegment> = flow { onGreet() }
        override fun send(
            turn: CapturedTurn,
            sessionId: String,
            onEngine: (EngineSignal) -> Unit,
        ): Flow<ReplySegment> = flow { onTurn() }
    }

    /**
     * Waits on a REAL deadline, not a count of yields (the iOS suite's lesson of
     * 7 September 2026: a fixed number of scheduling turns encodes the speed of the machine
     * that wrote the test). The test scheduler is run on each pass so a continuation coming
     * back from an I/O thread is actually executed rather than merely queued.
     */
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

    /**
     * A tap with no recorded permission raises the sheet INSTEAD of starting.
     *
     * The button is never disabled-looking (UX-DR6, closing clause): the tap does
     * something, and what it does is ask.
     */
    @Test
    fun `a tap with no recorded permission raises the sheet and starts nothing`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val controller = controller(scope, granted = false)

        controller.toggleSession(activity())
        testScheduler.advanceUntilIdle()

        assertTrue(
            "the sheet did not rise on a tap with no recorded permission",
            controller.state.value.permissionSheetShowing,
        )
        assertFalse("a session started before the permission was given", controller.state.value.isLive)
    }

    /**
     * "not now": the sheet closes, **nothing is recorded**, and the next tap asks again.
     *
     * Confirm-shaming is forbidden, so a decline costs nothing and argues
     * nothing. No count, no timestamp, no note (AC #1, UX-DR29).
     */
    @Test
    fun `declining records nothing and the sheet rises again`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val remembered = mutableListOf<Pair<String, Int>>()
        val controller = controller(scope, granted = false, remembered = remembered)
        val activity = activity()

        controller.toggleSession(activity)
        testScheduler.advanceUntilIdle()
        controller.declinePermission()

        assertFalse(controller.state.value.permissionSheetShowing)
        assertFalse(controller.state.value.isLive)
        assertEquals("a decline wrote a local note", 0, remembered.size)

        controller.toggleSession(activity)
        testScheduler.advanceUntilIdle()
        assertTrue("the sheet did not rise again after a decline", controller.state.value.permissionSheetShowing)
    }

    /**
     * A grant that never reached the server TELLS the member, by reusing the notice the
     * session surface already gives a turn that did not arrive (owner's ruling,
     * 6 September 2026).
     *
     * There is no configured server under Robolectric, so `transport` is null and the
     * grant cannot even be attempted — which is the same fact from the member's side, and
     * the same thing must be said about it. A control that appears to do nothing is the
     * failure EXPERIENCE.md's state patterns exist to prevent.
     */
    @Test
    fun `a grant that cannot reach the server tells the member and records nothing`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val remembered = mutableListOf<Pair<String, Int>>()
        val controller = controller(scope, granted = false, remembered = remembered)

        controller.toggleSession(activity())
        testScheduler.advanceUntilIdle()
        controller.grantPermission(activity())
        testScheduler.advanceUntilIdle()

        assertEquals("a failed grant was noted locally", 0, remembered.size)
        assertFalse("a session started on a grant that never reached the server", controller.state.value.isLive)
        assertFalse("the sheet stayed up", controller.state.value.permissionSheetShowing)
        // TOLD, not merely not started. The sheet has gone down, the member has answered,
        // and a screen that then says nothing is the control-that-appears-to-do-nothing.
        // The turn path already says this for a nil transport; the grant path must too.
        assertTrue(
            "a grant with no server to reach lowered the sheet and said nothing",
            controller.state.value.connectionLost,
        )
    }

    /**
     * A device that already holds a note meets no sheet — the tap goes straight on to the
     * OS microphone prompt, which is exactly the ordering AC #3 asks for.
     *
     * The session does not go live here: no configured server and no real recogniser under
     * Robolectric. What is asserted is the gate, which is this test's whole subject; the
     * live path is the device pass's (TK-F5).
     */
    @Test
    fun `a device that has already granted meets no sheet`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val controller = controller(scope, granted = true)

        controller.toggleSession(activity())
        testScheduler.advanceUntilIdle()

        assertFalse(
            "the sheet rose for a member whose device already held a note",
            controller.state.value.permissionSheetShowing,
        )
    }

    /**
     * A grant in flight is a grant. A second tap of the session button while the server
     * is still recording it must not re-raise the sheet — the only thing the sheet knows
     * is the LOCAL note, and the note is written only after the server answers, so for
     * the length of one round trip the member has said yes and the phone has not heard.
     * Left alone, the second tap raises the sheet again and the completing grant then
     * starts a session UNDERNEATH it: a microphone open behind a question the member has
     * already answered.
     */
    @Test
    fun `a second tap while the grant is in flight does not raise the sheet again`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val release = CountDownLatch(1)
        val arrived = CountDownLatch(1)
        val consents = mutableListOf<Int>()
        val transport = FakeTransport(onConsent = { version ->
            arrived.countDown()
            release.await(3, TimeUnit.SECONDS)
            consents += version
        })
        val controller = controller(scope, granted = false, transport = transport)
        var begun = 0
        // Under Robolectric the microphone is not granted, so the OS prompt is where a
        // session begins — one prompt, one session.
        controller.requestMicrophone = { begun++ }
        val activity = activity()

        controller.toggleSession(activity)
        testScheduler.runCurrent()
        assertTrue(controller.state.value.permissionSheetShowing)
        controller.grantPermission(activity)
        testScheduler.runCurrent()
        assertTrue("the grant never reached the transport", arrived.await(3, TimeUnit.SECONDS))

        // The POST is still open. The member taps the button again.
        controller.toggleSession(activity)
        testScheduler.runCurrent()
        assertFalse(
            "the sheet rose again while the grant was in flight",
            controller.state.value.permissionSheetShowing,
        )

        release.countDown()
        assertTrue(
            "the grant did not complete",
            waitUntil { consents.size == 1 && begun == 1 },
        )
        // Settle, then the negatives: exactly one consent, exactly one session.
        waitUntil(upToMillis = 100) { false }
        assertEquals("consent was recorded more than once", listOf(consents.first()), consents)
        assertEquals("more than one session began from one grant", 1, begun)
        assertFalse(controller.state.value.permissionSheetShowing)

        // And the gate is back once the grant is done: with no note on this device the
        // next tap asks again, which proves the in-flight flag did not stick.
        controller.toggleSession(activity)
        testScheduler.runCurrent()
        assertTrue("the in-flight flag outlived the grant", controller.state.value.permissionSheetShowing)
    }

    /**
     * Owner ruling, 7 September 2026: a 403 on a turn raises the sheet.
     *
     * The server is the authority on every turn (owner ruling 2). A 403
     * says it holds no grant for this member — the note on this phone is wrong, however it
     * got that way. The honest response is the one a fresh install gets: the session
     * ends, the note is dropped, and the sheet rises so the member can answer. Calling it a
     * dropped connection would be a lie about a connection that worked.
     *
     * The session goes LIVE here, with a fake source and a fake transport, so the refusal
     * arrives through the ordinary turn path rather than being invoked directly.
     */
    @Test
    fun `a 403 on a turn ends the session, forgets the note and raises the sheet`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val forgotten = mutableListOf<Unit>()
        val source = CaptureEngineTest.FakeSource()
        val transport = FakeTransport(onTurn = { throw TurnTransport.Failure.Server(403) })
        val controller = controller(
            scope, granted = true, forgotten = forgotten, transport = transport, source = source,
        )
        shadowOf(ApplicationProvider.getApplicationContext<Application>())
            .grantPermissions(Manifest.permission.RECORD_AUDIO)

        controller.toggleSession(activity())
        testScheduler.runCurrent()
        assertTrue("the session did not go live", controller.state.value.isLive)

        // The member speaks, stops, and the two timers run out: one turn, sent.
        source.speechStarted()
        source.transcribe(TranscriptRun("hello"))
        source.speechEnded()
        val timing = CaptureTiming.standard
        // One past the sum, because `advanceTimeBy` runs what falls strictly before it.
        testScheduler.advanceTimeBy((timing.silenceClosesCapture + timing.graceBeforeSend).inWholeMilliseconds + 1)
        testScheduler.runCurrent()

        assertFalse("the session stayed live after the server refused the turn", controller.state.value.isLive)
        assertEquals("the local note was not forgotten on a 403", 1, forgotten.size)
        assertTrue("the sheet did not rise on a 403", controller.state.value.permissionSheetShowing)
        assertFalse(
            "a 403 was reported as a dropped connection — the connection was fine",
            controller.state.value.connectionLost,
        )
    }

    /**
     * FR-9's opening greeting is its own transport path, and the story was regenerated
     * because the server-side gate had to sit above it. The client has the same shape: a
     * withdrawn member who says nothing meets the 403 on the GREETING, not on a turn, and
     * the emulator walk of 7 September 2026 showed it being swallowed as "the greeting did
     * not arrive" — session live, microphone open, sheet never rising. The same refusal
     * must end the same way on both paths.
     */
    @Test
    fun `a 403 on the opening greeting ends the session, forgets the note and raises the sheet`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val forgotten = mutableListOf<Unit>()
        val remembered = mutableListOf<Pair<String, Int>>()
        val source = CaptureEngineTest.FakeSource()
        val transport = FakeTransport(onGreet = { throw TurnTransport.Failure.Server(403) })
        val controller = controller(
            scope, granted = true, remembered = remembered, forgotten = forgotten,
            transport = transport, source = source,
        )
        shadowOf(ApplicationProvider.getApplicationContext<Application>())
            .grantPermissions(Manifest.permission.RECORD_AUDIO)

        controller.toggleSession(activity())
        testScheduler.runCurrent()
        assertTrue("the session did not go live", controller.state.value.isLive)

        // Story 1.9: the greeting timer starts only after the transcript setting has been
        // read, and that read hops to IO and back. Let it land before the clock moves.
        assertTrue("the setting was never read", waitUntil { transport.settingRead })
        waitUntil(200) { false }

        // The member says nothing. The opening silence runs out and the greeting is asked
        // for — and the server refuses it for want of a grant.
        testScheduler.advanceTimeBy(CaptureTiming.standard.openingSilenceGreets.inWholeMilliseconds + 1)
        testScheduler.runCurrent()

        assertFalse("the session stayed live after the server refused the greeting", controller.state.value.isLive)
        assertEquals("the local note was not forgotten on a greeting 403", 1, forgotten.size)
        assertTrue("the sheet did not rise on a greeting 403", controller.state.value.permissionSheetShowing)
        assertFalse(
            "a greeting 403 was reported as a dropped connection — the connection was fine",
            controller.state.value.connectionLost,
        )
        assertTrue("a refused greeting wrote a local note", remembered.isEmpty())
    }
}
