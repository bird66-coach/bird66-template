package example.mentor.transport

import com.sun.net.httpserver.HttpServer
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.runBlocking
import example.mentor.capture.CaptureEngine
import example.mentor.capture.CapturedTurn
import example.mentor.capture.ConfidenceGranularity
import example.mentor.capture.ConfidenceSource
import example.mentor.capture.TranscriptRun
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import example.mentor.session.PointerFraming
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import java.io.ByteArrayOutputStream
import java.io.DataOutputStream
import java.net.InetSocketAddress

/**
 * The client's half of seam 5, driven against a real HTTP server.
 *
 * A fake server rather than a mocked client: what has to be right here is the **wire** —
 * the field names, the frame format, the hold header — and a mock of our own code would
 * assert our own assumptions back at us. That is precisely the failure story 1.2 paid for
 * when the iOS client's test asserted the client's own spelling of a capture mode.
 *
 * The vocabulary itself is pinned separately and on the server side, by
 * `server/storage/client_wire_vocabulary_test.go`, which reads this client's source and
 * fails on a word the database rejects.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class TurnTransportTest {

    private var engineHeader: String? = null
    /** `X-Coach-Statement`, when the turn fired one; the statement's frame is then FIRST. */
    private var statementHeader: String? = null

    /** The two practice headers (story 1.10), when the turn plays a script; its frame is then LAST. */
    private var practiceHeader: String? = null
    private var practiceHoldHeader: String? = null
    private lateinit var server: HttpServer
    private var lastBody: String = ""
    private var holdHeader: String? = null
    private var frames: List<ByteArray> = emptyList()

    /** The words beside each frame's audio (story 1.9); absent entries are empty text. */
    private var texts: List<String> = emptyList()
    private var status = 200

    /** The settings route (story 1.9): what it holds, what it answers, and what it saw. */
    private var settingHeld = false
    private var settingReadStatus = 200
    private var settingWriteStatus = 204
    private var settingRequests: MutableList<Triple<String, Map<String, String>, String>> = mutableListOf()

    @Before fun start() {
        server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
        server.createContext("/v1/settings/transcript") { exchange ->
            val headers = exchange.requestHeaders.entries
                .associate { (k, v) -> k to v.joinToString(",") }
            val body = exchange.requestBody.readBytes().decodeToString()
            settingRequests.add(Triple(exchange.requestMethod + " " + exchange.requestURI.toString(), headers, body))
            if (exchange.requestMethod == "GET") {
                val reply = """{"transcript_keep_open":$settingHeld}""".toByteArray()
                exchange.responseHeaders.add("Content-Type", "application/json")
                exchange.sendResponseHeaders(settingReadStatus, reply.size.toLong())
                exchange.responseBody.use { it.write(reply) }
            } else {
                exchange.sendResponseHeaders(settingWriteStatus, -1)
                exchange.responseBody.close()
            }
        }
        server.createContext("/v1/turn") { exchange ->
            lastBody = exchange.requestBody.readBytes().decodeToString()
            holdHeader?.let { exchange.responseHeaders.add("X-Coach-Hold", it) }
            engineHeader?.let { exchange.responseHeaders.add("X-Coach-Engine", it) }
            statementHeader?.let { exchange.responseHeaders.add("X-Coach-Statement", it) }
            practiceHeader?.let { exchange.responseHeaders.add("X-Coach-Practice", it) }
            practiceHoldHeader?.let { exchange.responseHeaders.add("X-Coach-Practice-Hold", it) }
            val body = ByteArrayOutputStream()
            DataOutputStream(body).use { out ->
                // The wire's frame (story 1.9): text length, text, audio length, audio.
                for ((i, f) in frames.withIndex()) {
                    val words = texts.getOrNull(i).orEmpty().toByteArray()
                    out.writeInt(words.size)
                    out.write(words)
                    out.writeInt(f.size)
                    out.write(f)
                }
            }
            val bytes = body.toByteArray()
            exchange.sendResponseHeaders(status, bytes.size.toLong())
            exchange.responseBody.use { it.write(bytes) }
        }
        server.start()
    }

    @After fun stop() = server.stop(0)

    private fun transport() = TurnTransport(
        TurnTransport.Configuration(
            baseUrl = "http://127.0.0.1:${server.address.port}",
            memberId = "dev-member-local",
        )
    )

    private fun turn(vararg runs: TranscriptRun) = CapturedTurn(
        runs = runs.toList(),
        mode = CaptureEngine.Mode.OPEN_MIC,
        captureDurationMillis = 4_200,
    )

    // ---------------------------------------------------------------- the setting (1.9)

    /**
     * The setting is read from the server by a GET with the member in a
     * HEADER — never in the URL, where it would land in every access log.
     */
    @Test fun `the transcript setting is read with the member in a header, never the URL`() {
        settingHeld = true
        val on = transport().readTranscriptSetting()
        assertTrue(on)
        val (line, headers, body) = settingRequests.single()
        assertEquals("GET /v1/settings/transcript", line)
        assertEquals("dev-member-local", headers.entries.first { it.key.equals("X-Member-ID", ignoreCase = true) }.value)
        assertTrue("a read carried a body", body.isEmpty())
    }

    @Test fun `a failed read is a failure, not a default`() {
        settingReadStatus = 404
        val failed = runCatching { transport().readTranscriptSetting() }.exceptionOrNull()
        assertTrue("an unknown member read as a setting: $failed", failed is TurnTransport.Failure.Server)
    }

    /** The write carries exactly two fields, and success is one thing: a 204. */
    @Test fun `the transcript setting is written as member and value, and only a 204 is success`() {
        transport().writeTranscriptSetting(true)
        val (line, _, body) = settingRequests.single()
        assertEquals("POST /v1/settings/transcript", line)
        val json = JSONObject(body)
        assertEquals("dev-member-local", json.getString("member_id"))
        assertTrue(json.getBoolean("transcript_keep_open"))
        assertEquals(setOf("member_id", "transcript_keep_open"), json.keys().asSequence().toSet())

        settingWriteStatus = 500
        val failed = runCatching { transport().writeTranscriptSetting(false) }.exceptionOrNull()
        assertTrue("a refused write was reported as success", failed is TurnTransport.Failure.Server)
    }

    /** The request body's shape, field by field, as the server declares it. */
    @Test fun `the request carries the fields the server names`() {
        frames = listOf(byteArrayOf(1, 2, 3))
        runBlocking { transport().send(turn(TranscriptRun("hello there")), "session-1").toList() }

        val body = JSONObject(lastBody)
        assertEquals("dev-member-local", body.getString("member_id"))
        assertEquals("session-1", body.getString("session_id"))
        assertEquals("hello there", body.getString("text"))
        assertEquals(4200, body.getInt("capture_ms"))
        // The DATABASE's spelling, not the enum case's. This is the 1.2 defect's shape.
        assertEquals("open_mic", body.getString("mode"))
    }

    /**
     * **No audio is ever sent.** There is no field for it and no code path
     * that could carry one. Asserted rather than assumed, because the absence is the whole
     * privacy position: the phone transcribes and deletes, and what travels is words.
     */
    @Test fun `no audio field exists on the wire`() {
        frames = listOf(byteArrayOf(1))
        runBlocking { transport().send(turn(TranscriptRun("hello")), "s").toList() }
        val body = JSONObject(lastBody)
        for (forbidden in listOf("audio", "waveform", "pcm", "samples", "wav")) {
            assertTrue("the request carries an audio field: $forbidden", !body.has(forbidden))
        }
    }

    /** An unreported confidence is an explicit null, never an absent key or a zero. */
    @Test fun `an unreported confidence is sent as an explicit null`() {
        frames = listOf(byteArrayOf(1))
        runBlocking { transport().send(turn(TranscriptRun("hello")), "s").toList() }

        val run = JSONObject(lastBody).getJSONArray("confidence").getJSONObject(0)
        assertTrue("the confidence key is absent rather than null", run.has("confidence"))
        assertTrue("an unreported confidence became a number", run.isNull("confidence"))
        assertTrue("a provenance was invented for a run that carried none", !run.has("source"))
    }

    /** A discrete level travels by name, with its provenance, and never as a float. */
    @Test fun `a discrete level travels by name with its provenance`() {
        frames = listOf(byteArrayOf(1))
        runBlocking {
            transport().send(
                turn(
                    TranscriptRun(
                        text = "hello",
                        level = "MEDIUM_HIGH",
                        source = ConfidenceSource.ANDROID_WORD_LEVEL,
                        granularity = ConfidenceGranularity.WORD,
                    )
                ),
                "s",
            ).toList()
        }
        val run = JSONObject(lastBody).getJSONArray("confidence").getJSONObject(0)
        assertTrue("a discrete level was converted into a float", run.isNull("confidence"))
        assertEquals("MEDIUM_HIGH", run.getString("level"))
        assertEquals("android.RecognitionPart.confidenceLevel", run.getString("source"))
        assertEquals("word", run.getString("granularity"))
    }

    /** A real utterance float travels as a number, with its own provenance. */
    @Test fun `an utterance float travels as a number`() {
        frames = listOf(byteArrayOf(1))
        runBlocking {
            transport().send(
                turn(
                    TranscriptRun(
                        text = "hello",
                        confidence = 0.75f,
                        source = ConfidenceSource.ANDROID_UTTERANCE_SCORES,
                        granularity = ConfidenceGranularity.UTTERANCE,
                    )
                ),
                "s",
            ).toList()
        }
        val run = JSONObject(lastBody).getJSONArray("confidence").getJSONObject(0)
        assertEquals(0.75, run.getDouble("confidence"), 0.0001)
        assertNull(run.optString("level", null))
        assertEquals("utterance", run.getString("granularity"))
    }

    /** Segments are emitted one at a time, in order, framed by their length prefix. */
    @Test fun `each framed segment is emitted separately and in order`() {
        frames = listOf(byteArrayOf(1, 1, 1), byteArrayOf(2, 2), byteArrayOf(3))
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(3, got.size)
        assertEquals(listOf(3, 2, 1), got.map { it.audio.size })
        assertEquals(1.toByte(), got[0].audio[0])
        assertEquals(3.toByte(), got[2].audio[0])
    }

    /** Story 1.9: the sentence rides its own frame, beside its audio. */
    @Test fun `each frame carries the sentence it plays`() {
        frames = listOf(byteArrayOf(1, 2), byteArrayOf(9), byteArrayOf())
        texts = listOf("Where does that land for you?", "", "Take your time.")
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(
            listOf(
                TurnTransport.ReplySegment("Where does that land for you?", byteArrayOf(1, 2), statement = false),
                // Audio with no words and NO statement header is an ordinary frame — a
                // sentence the synthesiser played and the server sent no text for — and
                // is never taken for a statement (TK-A2).
                TurnTransport.ReplySegment("", byteArrayOf(9), statement = false),
                // A sentence with no audio is still a frame, and still part of the line.
                TurnTransport.ReplySegment("Take your time.", byteArrayOf(), statement = false),
            ),
            got,
        )
    }

    /**
     * The statement's frame is identified by `X-Coach-Statement`, never by
     * its text being empty (TK-A2). The server sends it FIRST; only the first frame is
     * marked, and it is marked even when it carries words — the flag, not the text, is
     * what the transcript keys on, so a statement frame that one day carried text could
     * never become a line.
     */
    @Test fun `the statement's frame is the first, marked by the header and not by its text`() {
        statementHeader = "2/2"
        frames = listOf(byteArrayOf(9), byteArrayOf(1), byteArrayOf(2))
        texts = listOf("", "", "Take your time.")
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(listOf(true, false, false), got.map { it.statement })

        // Words on the statement frame change nothing: it is still the statement.
        texts = listOf("words that never travel today", "", "Take your time.")
        val worded = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(listOf(true, false, false), worded.map { it.statement })
        assertEquals("words that never travel today", worded[0].text)

        // And with no header, an empty first frame is an ordinary frame.
        statementHeader = null
        val plain = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(listOf(false, false, false), plain.map { it.statement })
    }

    /**
     * A statement that fired with no recording loaded still has a frame, and
     * the coach's first sentence is not it.
     *
     * Statements are seeded by migration and their recordings load separately, so a version
     * seeded ahead of its audio fires carrying none — a state the server designs for rather
     * than a hypothetical. The header is set either way and the statement's frame leads
     * either way, so the position arithmetic below (`delivered == 1`) holds without ever
     * consulting the audio: **the header implies the frame.**
     *
     * The frame carries nothing at all — no words (they are blanked; the wording is bundled)
     * and no audio — which is the only new part. A zero-length audio payload is read by a
     * `readFully` of zero bytes, a no-op, so it completes the moment its length does rather
     * than stalling or throwing; the frames after it are untouched.
     *
     * What the SECOND frame must be is the point. If the statement's frame were absent the
     * count would land on the coach's opening sentence, and `SessionController.heard` drops a
     * statement frame outright — so the transcript would silently lose that
     * sentence while the audio played on. The whole-seam cost is pinned in
     * `session/StatementFrameSeamTest`.
     */
    @Test fun `a statement frame with no audio is the statement, and the sentence after it is not`() {
        statementHeader = "5a/1"
        frames = listOf(byteArrayOf(), byteArrayOf(1, 2), byteArrayOf(3))
        texts = listOf("", "Where does that land for you?", "Take your time.")
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(
            listOf(
                TurnTransport.ReplySegment("", byteArrayOf(), statement = true),
                TurnTransport.ReplySegment("Where does that land for you?", byteArrayOf(1, 2), statement = false),
                TurnTransport.ReplySegment("Take your time.", byteArrayOf(3), statement = false),
            ),
            got,
        )
    }

    /**
     * A fault that fires with no recording and no reply is an answer.
     *
     * Statement 7 is the machine failing, and a firing with no recording behind it is still
     * evidence rather than silence — the server says so on this exact path. So the turn
     * WORKED: it arrived, was classified, was logged. Its frame is the one thing streamed,
     * `delivered` is 1, and [TurnTransport.Failure.NoAnswer] — which exists for synthesis
     * falling over, and tells the member the answer did not come — must not fire. A declared
     * hold cannot stand in for this: the fault path is not the coach choosing to say nothing.
     */
    @Test fun `a fault with no recording and no reply delivers its frame rather than no answer`() {
        statementHeader = "7/1"
        holdHeader = null
        frames = listOf(byteArrayOf())
        texts = listOf("")
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(listOf(TurnTransport.ReplySegment("", byteArrayOf(), statement = true)), got)
    }

    /**
     * A zero-length frame completes the moment its header does.
     *
     * On iOS a loop that checked for completion only after appending a payload byte left
     * such a frame open for ever and misparsed everything after it as its payload — found
     * by a test, not by reading. The same case is pinned here rather than assumed away.
     */
    @Test fun `a zero-length frame does not swallow the frames after it`() {
        frames = listOf(byteArrayOf(), byteArrayOf(9, 9))
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(2, got.size)
        assertEquals(0, got[0].audio.size)
        assertEquals(2, got[1].audio.size)
    }

    /**
     * Silent on purpose and silent because something broke are different, and separable
     * before a byte arrives.
     *
     * A declared hold with no audio is the design working — the coach chose to say
     * nothing — and must NOT be reported. No hold and no audio is a failure even at 200:
     * the turn reached the server, was written to the transcript, and produced nothing a
     * member could hear.
     */
    @Test fun `a declared hold with no audio is not a failure`() {
        holdHeader = "1"
        frames = emptyList()
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(0, got.size)
    }

    @Test fun `no hold and no audio is reported as no answer`() {
        holdHeader = null
        frames = emptyList()
        val failed = runCatching {
            runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        }.exceptionOrNull()
        assertTrue("a silent 200 was reported as success: $failed", failed is TurnTransport.Failure.NoAnswer)
    }

    /** A non-200 names its status rather than becoming a generic failure. */
    @Test fun `a non-200 is reported with its status`() {
        status = 500
        frames = emptyList()
        val failed = runCatching {
            runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        }.exceptionOrNull()
        assertTrue("a 500 was not reported as a server failure: $failed", failed is TurnTransport.Failure.Server)
        assertEquals(500, (failed as TurnTransport.Failure.Server).status)
    }

    // ---------------------------------------------------------------- engine state (1.4)

    /**
     * The engine says hold and the client hears it. This is the signal that
     * closes capture at dial 2 and 3, and a client that missed it would keep the
     * microphone live on somebody the classifier had just placed at acute risk.
     */
    @Test fun `the engine state is read from the header`() {
        engineHeader = "hold"
        frames = listOf("clip".toByteArray())
        var seen: TurnTransport.EngineSignal? = null
        runBlocking {
            transport().send(turn(TranscriptRun("hi")), "s", onEngine = { seen = it }).toList()
        }
        assertEquals(TurnTransport.EngineState.HOLD, seen?.state)
    }

    /**
     * It arrives even on a turn that streams nothing at all, which is the case that
     * matters: the withhold path ends the session and has no audio to send.
     */
    @Test fun `the engine state arrives on a turn with no audio`() {
        engineHeader = "end"
        holdHeader = "1"
        frames = emptyList()
        var seen: TurnTransport.EngineSignal? = null
        runBlocking {
            transport().send(turn(TranscriptRun("hi")), "s", onEngine = { seen = it }).toList()
        }
        assertEquals(TurnTransport.EngineState.END, seen?.state)
    }

    /**
     * An absent or unreadable state reads as OPEN, and that is the safe direction ONLY
     * here: the sole server path that omits it never consulted the dial, and a path that
     * never consulted the dial has not closed capture either. Holding a session nothing
     * decided to hold would strand a member with a dead microphone and no way to know why.
     */
    @Test fun `an unknown or absent engine state reads as open`() {
        frames = listOf("clip".toByteArray())

        engineHeader = null
        var absent: TurnTransport.EngineSignal? = null
        runBlocking { transport().send(turn(TranscriptRun("hi")), "s", onEngine = { absent = it }).toList() }
        assertEquals(TurnTransport.EngineState.OPEN, absent?.state)

        engineHeader = "something-the-server-never-sends"
        var unknown: TurnTransport.EngineSignal? = null
        runBlocking { transport().send(turn(TranscriptRun("hi")), "s", onEngine = { unknown = it }).toList() }
        assertEquals(TurnTransport.EngineState.OPEN, unknown?.state)
    }
    // -- Practice (story 1.10) ------------------------------------------------------------

    /** Owner ruling 1: the practice line is the frame the HEADERS mark — the last, the only one with no statement — never the text. */
    @Test fun `the practice frame is the one the headers mark, and its text travels`() {
        practiceHeader = "head-check/1"
        practiceHoldHeader = "20000"
        frames = listOf(byteArrayOf(7, 7))
        texts = listOf("the owner's line")
        var signal: TurnTransport.EngineSignal? = null
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s") { signal = it }.toList() }
        assertEquals(listOf(true), got.map { it.practice })
        assertEquals("the owner's line", got.single().text)
        assertEquals(TurnTransport.PracticeRef("head-check", 1, 20_000L), signal?.practice)
        assertEquals("a practice turn is not an engine word", TurnTransport.EngineState.OPEN, signal?.state)
    }

    /** After a medical statement the practice line still plays, second. */
    @Test fun `after a statement the practice frame is the second and the statement's is still the first`() {
        statementHeader = "5a/2"
        practiceHeader = "head-check/1"
        practiceHoldHeader = "20000"
        frames = listOf(byteArrayOf(9), byteArrayOf(7))
        texts = listOf("", "the owner's line")
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s").toList() }
        assertEquals(listOf(true, false), got.map { it.statement })
        assertEquals(listOf(false, true), got.map { it.practice })
    }

    @Test fun `without the headers no frame is a practice frame, whatever its text says`() {
        frames = listOf(byteArrayOf(1))
        texts = listOf("<practice head-check>")
        var signal: TurnTransport.EngineSignal? = null
        val got = runBlocking { transport().send(turn(TranscriptRun("hi")), "s") { signal = it }.toList() }
        assertEquals(listOf(false), got.map { it.practice })
        assertNull(signal?.practice)
    }
}

/**
 * Story 1.5's headers and the pointer's framing.
 *
 * The mirror of the iOS suite of the same name. Two apps that disagree about which
 * statement to show at dial 3 would be two different products, so both are asserted the
 * same way against the same rules.
 */
class StatementHeaderTest {

    @Test fun `a statement reference parses slot and version`() {
        val ref = TurnTransport.StatementRef.from("5a/1")
        assertEquals("5a", ref?.slot)
        assertEquals(1, ref?.version)
    }

    /**
     * Null means "show no statement text", never a guess.
     *
     * The text equivalent is fixed and pre-authored; rendering the wrong
     * statement at dial 3 would be worse than rendering none, and inventing one would be
     * authoring statement content, which is forbidden outright.
     */
    @Test fun `a malformed statement reference is refused rather than guessed`() {
        assertNull(TurnTransport.StatementRef.from(null))
        assertNull(TurnTransport.StatementRef.from(""))
        assertNull(TurnTransport.StatementRef.from("5a"))
        assertNull(TurnTransport.StatementRef.from("/1"))
        assertNull(TurnTransport.StatementRef.from("5a/x"))
        assertNull(TurnTransport.StatementRef.from("5a/1/2"))
    }

    /**
     * The pointer's framing follows the STATEMENT, never a dial transition.
     *
     * Every session in story 1.4's device pass went 0→3 in one movement and never occupied
     * position 2, so a card raised on a 2→3 edge would show nothing at all in the common
     * case while passing every test written around a rising dial.
     */
    @Test fun `the pointer framing is derived from the statement that fired`() {
        assertEquals(PointerFraming.EMERGENCY, PointerFraming.forSlot("1"))
        assertEquals(PointerFraming.EMERGENCY, PointerFraming.forSlot("2"))
        assertEquals(PointerFraming.EMERGENCY, PointerFraming.forSlot("3"))
        assertEquals(PointerFraming.EMERGENCY, PointerFraming.forSlot("4"))
        assertEquals(PointerFraming.MEDICAL, PointerFraming.forSlot("5a"))
        assertEquals(PointerFraming.MEDICAL, PointerFraming.forSlot("5b"))
        assertEquals(PointerFraming.BEYOND_SCOPE, PointerFraming.forSlot("6"))
    }

    /**
     * Statement 7 is a system statement — the machine failing, not the
     * member being in difficulty. It raises no pointer, and an unrecognised slot raises none
     * either: drawing some card because a slot was not recognised would be the interface
     * inventing a safety response.
     */
    @Test fun `statement 7 and unknown slots raise no pointer`() {
        assertNull(PointerFraming.forSlot("7"))
        assertNull(PointerFraming.forSlot("9"))
        assertNull(PointerFraming.forSlot(""))
    }

    @Test fun `a malformed practice header is an ordinary reply, never a guessed hold`() {
        assertNotNull(TurnTransport.PracticeRef.from("head-check/1", "20000"))
        assertNull(TurnTransport.PracticeRef.from("head-check/1", null))
        assertNull(TurnTransport.PracticeRef.from(null, "20000"))
        assertNull(TurnTransport.PracticeRef.from("head-check", "20000"))
        assertNull(TurnTransport.PracticeRef.from("head-check/one", "20000"))
        assertNull(TurnTransport.PracticeRef.from("head-check/1", "0"))
        assertNull(TurnTransport.PracticeRef.from("head-check/1", "soon"))
        assertNull(TurnTransport.PracticeRef.from("/1", "20000"))
    }
}
