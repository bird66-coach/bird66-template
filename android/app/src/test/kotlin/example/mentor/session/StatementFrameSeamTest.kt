package example.mentor.session

import android.Manifest
import android.app.Activity
import android.app.Application
import androidx.test.core.app.ApplicationProvider
import com.sun.net.httpserver.HttpServer
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runTest
import example.mentor.capture.CaptureEngineTest
import example.mentor.capture.CaptureTiming
import example.mentor.capture.TranscriptRun
import example.mentor.content.FixtureContent
import example.mentor.transport.TurnTransport
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import java.io.ByteArrayOutputStream
import java.io.DataOutputStream
import java.net.InetSocketAddress
import java.util.concurrent.CopyOnWriteArrayList

/**
 * The statement's frame across the whole seam: the server's bytes, this client's parse, the
 * member's transcript.
 *
 * `TranscriptTest` hands the controller ready-made [TurnTransport.ReplySegment]s and
 * `TurnTransportTest` stops at the parse. Neither can see the defect this file exists for,
 * because it lives BETWEEN them: the server marks the statement with a HEADER and the client
 * works out which frame that header refers to by COUNTING. A fake that hands over segments
 * already marked asserts the client's own counting back at itself — the 1.2 failure's exact
 * shape — so the real transport runs here over a real socket.
 *
 * What the count costs when it is wrong is not a mislabelled line but a DELETED one.
 * [SessionController]'s `heard` drops a statement frame outright (the wording
 * renders on 1d from the bundle, never among the lines), so a coach sentence wrongly marked
 * as the statement never becomes text. The audio still plays, which is why the loss is
 * silent — and the transcript is the deaf and hard-of-hearing access path
 * to the coach's words, so the member who reads rather than hears is precisely the member
 * who loses the sentence.
 *
 * The state driving it is one the tree already designs for, not a hypothesis: statements are
 * seeded by migration and their recordings arrive separately, so a version seeded ahead of
 * its audio fires with none.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class StatementFrameSeamTest {

    /** One frame as the server writes it: text length, text, audio length, audio. */
    private class Frame(val text: String, val audio: ByteArray)

    private lateinit var server: HttpServer
    private var statementHeader: String? = null
    private var holdHeader: String? = null
    private var frames: List<Frame> = emptyList()
    private val turns = CopyOnWriteArrayList<String>()

    @Before fun start() {
        server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
        server.createContext("/v1/settings/transcript") { exchange ->
            exchange.requestBody.readBytes()
            val reply = """{"transcript_keep_open":false}""".toByteArray()
            exchange.responseHeaders.add("Content-Type", "application/json")
            exchange.sendResponseHeaders(200, reply.size.toLong())
            exchange.responseBody.use { it.write(reply) }
        }
        server.createContext("/v1/turn") { exchange ->
            turns.add(exchange.requestBody.readBytes().decodeToString())
            holdHeader?.let { exchange.responseHeaders.add("X-Coach-Hold", it) }
            statementHeader?.let { exchange.responseHeaders.add("X-Coach-Statement", it) }
            val body = ByteArrayOutputStream()
            DataOutputStream(body).use { out ->
                for (frame in frames) {
                    val words = frame.text.toByteArray()
                    out.writeInt(words.size)
                    out.write(words)
                    out.writeInt(frame.audio.size)
                    out.write(frame.audio)
                }
            }
            val bytes = body.toByteArray()
            exchange.sendResponseHeaders(200, bytes.size.toLong())
            exchange.responseBody.use { it.write(bytes) }
        }
        server.start()
    }

    @After fun stop() = server.stop(0)

    /** The REAL transport, pointed at the fake server. Nothing about the wire is mocked. */
    private fun transport() = TurnTransport(
        TurnTransport.Configuration(
            baseUrl = "http://127.0.0.1:${server.address.port}",
            memberId = "dev-member-local",
        )
    )

    private fun controller(
        scope: TestScope,
        source: CaptureEngineTest.FakeSource = CaptureEngineTest.FakeSource(),
    ): SessionController {
        shadowOf(ApplicationProvider.getApplicationContext<Application>())
            .grantPermissions(Manifest.permission.RECORD_AUDIO)
        return SessionController(
            context = ApplicationProvider.getApplicationContext(),
            scope = scope,
            serviceNotificationText = "notification",
            permissionGranted = { true },
            rememberPermission = {},
            forgetPermission = {},
            transport = transport(),
            source = source,
            content = FixtureContent.store(),
        )
    }

    private fun activity(): Activity = Robolectric.buildActivity(Activity::class.java).create().get()

    /** A real deadline, not a count of yields: the request really crosses a socket. */
    private fun TestScope.waitUntil(upToMillis: Long = 5_000, condition: () -> Boolean): Boolean {
        val deadline = System.currentTimeMillis() + upToMillis
        while (System.currentTimeMillis() < deadline) {
            testScheduler.runCurrent()
            if (condition()) return true
            Thread.sleep(5)
        }
        testScheduler.runCurrent()
        return condition()
    }

    /** Live, the setting read, and the opening greeting let go — the simplest coach turn. */
    private fun TestScope.startAndGreet(controller: SessionController) {
        controller.toggleSession(activity())
        assertTrue("the session did not go live", waitUntil { controller.state.value.isLive })
        // The setting read hops to IO and back; the greeting timer starts only after it.
        waitUntil(400) { false }
        testScheduler.advanceTimeBy(CaptureTiming.standard.openingSilenceGreets.inWholeMilliseconds + 1)
        testScheduler.runCurrent()
    }

    /**
     * A statement whose recording is not loaded costs the coach no sentence.
     *
     * The header says a statement fired and the statement's own frame leads, carrying
     * neither words (they are blanked) nor audio. The coach's first sentence is the
     * SECOND frame and must arrive as an ordinary one: marked no statement, and present in
     * the transcript, which is what a member who cannot hear the reply actually reads.
     *
     * Asserted on the transcript rather than on the flag, because the flag is only the
     * mechanism — what the transcript promises is the words.
     */
    @Test
    fun `a statement frame carrying no audio costs the coach no sentence`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        statementHeader = "2/2"
        frames = listOf(
            // The statement fired with no recording loaded: no words, no audio.
            Frame("", byteArrayOf()),
            Frame("Where does that land for you?", byteArrayOf(1, 2)),
            Frame("Take your time.", byteArrayOf(3)),
        )
        val controller = controller(scope)
        scope.startAndGreet(controller)

        assertTrue("no coach line arrived at all", scope.waitUntil { controller.state.value.transcript.size == 1 })
        scope.waitUntil(200) { false }
        assertEquals(
            listOf(TranscriptLine(TranscriptLine.Role.COACH, "Where does that land for you? Take your time.")),
            controller.state.value.transcript,
        )
        // And the statement itself still rendered on 1d, from the store,
        // with no recording behind it — the frame's emptiness changes nothing there.
        assertTrue("the statement did not render on 1d", controller.state.value.statement != null)
    }

    /**
     * A fault with no recording and no reply is an answer, not a connection failure.
     *
     * Statement 7 is the machine failing. When it fires without its audio
     * loaded and the coach says nothing else, the turn nevertheless WORKED: it reached the
     * server, was classified, was logged, and the statement is evidence rather than silence.
     * Its frame is the one thing streamed, so `delivered` is 1 and `Failure.NoAnswer` — which
     * exists for synthesis falling over, and puts "the answer did not come" in front of the
     * member — correctly stays away. A hold cannot cover this case: the fault path is not
     * the coach choosing to say nothing.
     */
    @Test
    fun `a fault that fires with no recording and no reply raises no no-answer notice`() = runTest {
        val scope = TestScope(StandardTestDispatcher(testScheduler))
        val source = CaptureEngineTest.FakeSource()
        statementHeader = "7/1"
        holdHeader = null
        frames = listOf(Frame("", byteArrayOf()))
        val controller = controller(scope, source)

        controller.toggleSession(activity())
        assertTrue("the session did not go live", scope.waitUntil { controller.state.value.isLive })
        scope.waitUntil(400) { false }

        // A member turn rather than the greeting: the notice is raised on this path only.
        source.speechStarted()
        source.transcribe(TranscriptRun("something is on my mind"))
        source.speechEnded()
        val timing = CaptureTiming.standard
        scope.testScheduler.advanceTimeBy((timing.silenceClosesCapture + timing.graceBeforeSend).inWholeMilliseconds + 1)
        scope.testScheduler.runCurrent()

        assertTrue("the turn never reached the server", scope.waitUntil { turns.isNotEmpty() })
        scope.waitUntil(300) { false }
        assertFalse(
            "a fault-only turn that worked was reported to the member as no answer",
            controller.state.value.noAnswer,
        )
        // The statement's frame is dropped from the transcript, so the member's own line
        // stands alone — no empty coach line, and no notice.
        assertEquals(
            listOf(TranscriptLine(TranscriptLine.Role.MEMBER, "something is on my mind")),
            controller.state.value.transcript,
        )
    }
}
