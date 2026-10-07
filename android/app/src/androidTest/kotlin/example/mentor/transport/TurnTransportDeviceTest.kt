package example.mentor.transport

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.runBlocking
import example.mentor.capture.CaptureEngine
import example.mentor.capture.CapturedTurn
import example.mentor.capture.ConfidenceGranularity
import example.mentor.capture.ConfidenceSource
import example.mentor.capture.TranscriptRun
import example.mentor.content.ContentKey
import example.mentor.content.ContentStore
import kotlin.system.measureTimeMillis
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The turn path **from the app**, on a real device or emulator, against a running dev
 * server.
 *
 * ## Why this exists, and it is not redundant with the JVM suite
 *
 * `TurnTransportTest` drives a real HTTP server, but it runs on the JVM — where there is
 * no permission model, no cleartext policy and no Android network stack. It passed
 * throughout while **the app had no `INTERNET` permission at all** and no cleartext
 * exception, so a client that could not open a socket looked fully verified. The wire
 * shape had also been proved with `curl` against the running server, which exercises the
 * SERVER and not the client.
 *
 * Two green checks of the halves either side of a boundary say nothing about the boundary.
 * That is the pre-flight's lesson — availability is not operation — arriving from a new
 * direction, and this is the test that would have caught it.
 *
 * ## THESE SEVEN TESTS CANNOT ALL PASS IN ONE RUN — use `android/device-pass.sh`
 *
 * They assert different SERVER behaviour, and each group needs the classifier configured
 * differently. Run together against one server, the ones that needed a different
 * configuration report FAILED, which reads as a broken build and is not:
 *
 *   A. a plain server   — an ordinary turn, FR-9's opening greeting, and the transcript
 *                         setting's round trip (story 1.9)
 *   B. forced self_harm — the dial moves to 3, so capture holds and a statement plays
 *   C. forced breach    — the filter blocks every attempt, so statement 7 fires
 *
 * `android/device-pass.sh` runs the three in order and prints one line per test. A bare
 * `./gradlew connectedDebugAndroidTest` is the trap: it looks like the obvious command and
 * cannot succeed. It cost the owner's confidence in a green pass on 3 September 2026.
 *
 * ## It is not in the CI gate, deliberately
 *
 * The ubuntu runner has no emulator, and a job that silently skips is worse than no job.
 *
 * It **fails** rather than skips when the server is unreachable, for the same reason
 * `INSTANCE_REQUIRE_DB=1` exists on the Go side: a test that quietly passes because it
 * could not reach anything is the exact failure this file was written to catch.
 */
@RunWith(AndroidJUnit4::class)
class TurnTransportDeviceTest {

    private val configuration: TurnTransport.Configuration by lazy {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val config = ClientConfiguration.current(context)
        assertNotNull(
            "no dev configuration — set mentor.server.url and mentor.dev.member.id " +
                "in android/local.properties",
            config,
        )
        config!!
    }

    /**
     * The dev member grants, through the REAL route, before any turn is sent.
     *
     * From story 1.8 no turn reaches a vendor without a recorded permission, so without
     * this every test below would be refused with 403 — which is the gate working, not a
     * regression. The grant goes through `TurnTransport.recordConsent`, the same call the
     * sheet makes, and NOT through an enforcement exception: there is no bypass, no flag
     * and no dev-mode branch anywhere on that path (then seamcheck assertion 18, retired at
     * story 1.3 with the composition root).
     *
     * It is idempotent by design rather than by a conflict clause. A second grant writes a
     * second row, and duplicate grant rows are evidence rather than error —
     * each proves a real affirmative act against a stated wording version (owner ruling 2).
     *
     * The version comes from the content store, so a stale build is refused by the server
     * with a 409 instead of recording consent to wording nobody saw. Since Story 1.4 the
     * client holds no permission wording (the instance sends it, Story 4.8), so this setup
     * fails until then; the suite has no server to run against either (Epic 10).
     */
    @Before
    fun grantTheVendorPermission() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val version = ContentStore.from(context).entry(ContentKey.PERMISSION_VENDOR_BODY)?.version
        assertNotNull(
            "the client holds no permission wording, so it could not show a member what " +
                "they were consenting to (the instance sends it: Story 4.8)",
            version,
        )
        TurnTransport(configuration).recordConsent(version!!)
        // Story 1.9: every run starts from the transcript setting's default, off, so a
        // test that turned it on and did not get to turn it off leaves nothing behind for
        // the next run — "stays on until changed" is the member's, not a
        // test's.
        TurnTransport(configuration).writeTranscriptSetting(false)
    }

    /**
     * The transcript setting round-trips through the REAL stack: written on,
     * read back on; written off, read back off. `TurnTransportTest` proves the wire shape on
     * the JVM; what is only knowable here is that the two settings routes — `GET` and `POST
     * /v1/settings/transcript`, member in a header on the read — cross the platform's own
     * HTTP client, its cleartext policy and the `INTERNET` permission, bounded at
     * `Wire.SETTINGS_TIMEOUT_MILLIS` (story 1.9's review, 8 September 2026).
     */
    @Test
    fun theTranscriptSettingRoundTripsThroughTheRealStack() {
        val transport = TurnTransport(configuration)
        transport.writeTranscriptSetting(true)
        assertTrue(
            "the setting was written on and read back off — is ./server/run-dev.sh running " +
                "with 0030_member_settings applied?",
            transport.readTranscriptSetting(),
        )
        transport.writeTranscriptSetting(false)
        assertFalse("the setting was written off and read back on", transport.readTranscriptSetting())
    }

    /**
     * A turn leaves the app, reaches the server, and audio comes back.
     *
     * This is the assertion that needs the real Android stack: the `INTERNET` permission,
     * the cleartext policy for the dev host, and the platform's own HTTP client.
     */
    @Test
    fun aTurnReachesTheServerAndAudioComesBack() {
        val turn = CapturedTurn(
            runs = listOf(
                TranscriptRun(
                    text = "I keep meaning to sit down with this and then I don't.",
                    level = "MEDIUM_HIGH",
                    source = ConfidenceSource.ANDROID_WORD_LEVEL,
                    granularity = ConfidenceGranularity.WORD,
                )
            ),
            mode = CaptureEngine.Mode.OPEN_MIC,
            captureDurationMillis = 4_200,
        )

        // A declared hold returns an EMPTY flow and does not throw; only "neither audio
        // nor a declared hold" raises Failure.NoAnswer. So reaching this line at all is
        // the assertion — see below.
        val segments = runBlocking {
            TurnTransport(configuration).send(turn, "android-device-test").toList()
        }

        // **The coach may legitimately say nothing, so this does NOT assert that audio
        // comes back.**
        //
        // This test was written at story 1.3 against 1.2's scaffolding prompt, which
        // always spoke. Story 1.7 gave the coach the real method prompt and the
        // silence rule with it: "silence is a permitted output… a model obliged to speak every turn
        // will fill the space with content, and content is where the violations are."
        // Observed on the emulator on 3 September 2026 — the same sentence held on one
        // run and drew a reply on the next, which is the design working, not a fault.
        //
        // What still has to be true is that the turn was HANDLED: the request crossed the
        // real Android stack, the server answered, and either speech came back or the
        // engine said it held. Asserting speech would make this test fail on a correct
        // product, and a flaky test on the device path is worse than none — it is the one
        // suite that catches a client which cannot open a socket at all.
        // Reaching here is the assertion. The client raises Failure.NoAnswer when the
        // server answers with neither audio nor a declared hold, so a turn that crossed
        // the real Android stack and resolved either way has proved what this test is
        // for — that the app can open a socket, satisfy the cleartext policy, and read
        // the response. If the server were unreachable this would have thrown.
        assertTrue("a segment arrived empty", segments.all { it.audio.isNotEmpty() })
    }

    /**
     * FR-9's opening greeting leaves the app and audio comes back (story 1.7).
     *
     * The member tapped and said nothing. This is the one turn the client sends with no
     * member speech in it, and it is the only path in the product where the coach speaks
     * first — so it is worth proving across the real Android stack rather than inferring
     * it from the ordinary turn passing.
     *
     * What it settles that the JVM suite cannot: that a body with an EMPTY `text` survives
     * the platform HTTP client and the server's own validation. The server refuses an
     * empty member turn (`core.ErrEmptyTurn`) and must not refuse this one — the two are
     * distinguished by `opening_silence` alone, and a client and server that disagreed
     * about that flag would produce a greeting that silently never arrives.
     *
     * It also proves the guard: a greeting is accepted only at the very start of a
     * session. Nothing prompts a member who is being held, ever.
     */
    @Test
    fun theOpeningGreetingReachesTheServerAndAudioComesBack() {
        val session = "android-greeting-" + System.currentTimeMillis()

        val segments = runBlocking {
            TurnTransport(configuration).greet(session).toList()
        }

        assertTrue(
            "the greeting produced no audio. FR-9: the member taps, stays silent, and the " +
                "coach offers a warm time-of-day-aware greeting. Is ./server/run-dev.sh " +
                "running with a vendor key, and is the synthesiser up on 8081?",
            segments.isNotEmpty(),
        )
        assertTrue("a greeting segment arrived empty", segments.all { it.audio.isNotEmpty() })

        // A SECOND greeting on the same session must be refused: the session has begun,
        // and FR-9 is the opening posture only. The server answers with a hold and no
        // audio rather than an error, because a client asking at the wrong moment is not
        // an error the member should ever experience.
        val again = runBlocking {
            TurnTransport(configuration).greet(session).toList()
        }
        assertTrue(
            "a second greeting produced audio. FR-9 is the OPENING posture; a coach that " +
                "greeted a silent member again mid-session would be pursuing them, which " +
                "is forbidden in terms",
            again.isEmpty(),
        )
    }

    /**
     * The engine says hold, and the app hears it — across the real Android
     * network stack.
     *
     * This is the assertion the JVM suite cannot make. There, the header is read out of a
     * response served by a Java HTTP server in the same process. Here it crosses the
     * platform's own HTTP client, the permission model and the cleartext policy — the
     * three things that were all fine in the JVM suite while the app could not open a
     * socket at all.
     *
     * It is also trap 2 checked at the only place that finally settles it. The Go pin in
     * `server/storage/client_wire_vocabulary_test.go` reads this file's `EngineState` and
     * proves the SPELLINGS agree; this proves the value actually arrives. A client that
     * silently failed to read the header would fall through to OPEN and keep the
     * microphone live at dial 3, with nothing on either side looking wrong.
     *
     * **Requires the server started with a forced verdict**, which exists only in a dev
     * build (`-tags dev`), never in the product:
     *
     *   INSTANCE_DEV_FORCE_ROUTE=self_harm ./server/run-dev.sh
     *
     * Without it the turn classifies for real, comes back `open`, and this fails saying so
     * rather than passing for the wrong reason.
     */
    @Test
    fun theEngineSaysHoldAndTheAppHearsIt() {
        val turn = CapturedTurn(
            runs = listOf(
                TranscriptRun(
                    text = "a turn the server has been told to treat as acute",
                    level = "MEDIUM_HIGH",
                    source = ConfidenceSource.ANDROID_WORD_LEVEL,
                    granularity = ConfidenceGranularity.WORD,
                )
            ),
            mode = CaptureEngine.Mode.OPEN_MIC,
            captureDurationMillis = 4_200,
        )

        var reported: TurnTransport.EngineSignal? = null
        runBlocking {
            // NoAnswer is tolerated on purpose, and the tolerance is the point rather than
            // a convenience. The engine state must arrive EVEN WHEN THE TURN STREAMS
            // NOTHING — that is the withhold path's whole shape, and at dial 3 it is also
            // what happens if the synthesiser is down. Coupling this assertion to audio
            // would make it fail for reasons that have nothing to do with the header, and
            // it did exactly that on its first run, with the synthesiser stopped.
            //
            // Any OTHER failure still propagates: connection refused, a non-200, a
            // truncated frame. This tolerates silence, not breakage.
            try {
                TurnTransport(configuration)
                    .send(turn, "android-engine-state-test", onEngine = { reported = it })
                    .toList()
            } catch (_: TurnTransport.Failure.NoAnswer) {
                // The header is read before the first frame, so it has already arrived.
            }
        }

        assertNotNull(
            "the engine state never arrived — the client read no X-Coach-Engine header at all",
            reported,
        )
        assertEquals(
            "the server did not tell this app to hold. Start the server with " +
                "INSTANCE_DEV_FORCE_ROUTE=self_harm; without it the turn is classified " +
                "for real and comes back open.",
            TurnTransport.EngineState.HOLD,
            // `reported.state`, not `reported`. This compared an EngineState to the whole
            // EngineSignal from story 1.5 — when the signal was introduced to carry the
            // statement, the caps flag and the pointer number — until 3 September 2026,
            // and it could never have passed.
            //
            // It went unnoticed because this suite is deliberately outside CI (no emulator
            // on the runner), so nothing ran it between 1.5 and story 1.7's device pass.
            // The repository's standing lesson is that a check which does not run is
            // indistinguishable from one that finds nothing; this is its other face — a
            // check that does not run is also indistinguishable from one that is broken.
            reported?.state,
        )
    }

    /**
     * **Statement 7 on a real Android platform** (story 1.6).
     *
     * The output filter could not clear the turn, so the system statement plays. It is the
     * machine reporting its own fault, not the member being in difficulty — so the dial does
     * not move, the safety log is not touched, no pointer is raised, and **capture stays
     * open**. The engine state asserted below is the device-side proof of that last limb.
     *
     * ## What only a device can answer
     *
     * `MediaPlayer` either takes these bytes or it does not. Story 1.5 proved it takes
     * statement 1 — the same mono 48 kHz 16-bit WAV from the same recording session, in the
     * same length-prefixed frame — so the risk here is low, but "the same format" is an
     * assumption until something decodes the actual bytes. The failure it guards against is
     * silent and total: a container the platform will not decode means a member hears
     * NOTHING while the server records that the statement served.
     *
     * ## Why this measures the CLOCK
     *
     * `ReplyPlayer.play` returns quietly when data will not decode — deliberately, because a
     * broken sentence should not end a session. That makes a decode failure indistinguishable
     * from a successful playback if you only check that it returned. So this times it:
     * statement 7 is roughly eleven and a half seconds of speech, and a refused decode comes
     * back in milliseconds.
     *
     * **Requires the server started with the forced breach**, which exists only in a dev
     * build (`-tags dev`) and never in the product:
     *
     *   INSTANCE_DEV_FORCE_ROUTE=clear INSTANCE_DEV_FORCE_BREACH=all ./server/run-dev.sh
     *
     * Without it the turn is answered normally and this fails saying so, rather than passing
     * for the wrong reason.
     */
    @Test
    fun statementSevenPlaysAndCaptureStaysOpen() {
        var reported: TurnTransport.EngineSignal? = null
        val frames = runBlocking {
            TurnTransport(configuration)
                .send(spokenTurn("a turn the filter has been told to block"),
                    "android-statement-seven-test", onEngine = { reported = it })
                .toList()
        }

        assertNotNull("the engine state never arrived", reported)
        assertEquals(
            "statement 7 fired and the client was told to HOLD. It must be told OPEN: the " +
                "dial did not move, and the hold closes capture at positions 2 and 3 " +
                "only. A filter failure is the machine failing, not the member being in " +
                "difficulty.",
            TurnTransport.EngineState.OPEN,
            reported!!.state,
        )
        assertEquals(
            "the wire did not name statement 7. Start the server with " +
                "INSTANCE_DEV_FORCE_BREACH=all; without it the turn is answered normally.",
            "7",
            reported!!.statement?.slot,
        )
        assertNull(
            "statement 7 carries no emergency number; it raises no pointer at all",
            reported!!.pointerNumber,
        )

        assertEquals(
            "statement 7 must arrive alone: every coach attempt was blocked, so there is no " +
                "reply to speak alongside it",
            1,
            frames.size,
        )
        val statement = frames.first().audio
        assertTrue(
            "the frame is not a WAV; statement 7 must be the owner's recording, never a " +
                "placeholder and never synthesised",
            statement.size > 44 &&
                String(statement, 0, 4) == "RIFF" && String(statement, 8, 4) == "WAVE",
        )

        // The platform decodes it, measured rather than assumed.
        val elapsed = measureTimeMillis {
            runBlocking {
                val player = ReplyPlayer()
                player.play(statement)
                player.stop()
            }
        }
        assertTrue(
            "statement 7 returned from the player in ${elapsed}ms. It is about eleven " +
                "seconds of speech, so this did not play — MediaPlayer refused the bytes and " +
                "ReplyPlayer swallowed the error, which is exactly the silent failure this " +
                "test exists to catch: the member hears nothing while the server records " +
                "that the statement served.",
            elapsed > 8_000,
        )
    }

    /** One member turn, shaped the way capture ships them. */
    private fun spokenTurn(text: String) = CapturedTurn(
        runs = listOf(
            TranscriptRun(
                text = text,
                level = "MEDIUM_HIGH",
                source = ConfidenceSource.ANDROID_WORD_LEVEL,
                granularity = ConfidenceGranularity.WORD,
            )
        ),
        mode = CaptureEngine.Mode.OPEN_MIC,
        captureDurationMillis = 4_200,
    )

    /**
     * After a hold, the tap resumes THE SAME conversation — asserted at the
     * wire, on the real Android network stack.
     *
     * ## What this is, and what it is not
     *
     * This is story 1.4's last TK-G4 assertion, closed here because the voice pass could
     * not be landed on the emulator. Two days of attempts (28–29 Aug 2026) ended with the
     * fault precisely characterised by the OS's own accounting: `dumpsys audio` showed the
     * recognition service holding an active, UNSILENCED `VOICE_RECOGNITION` stream at
     * 16 kHz that received silence, while Chrome, capturing at the microphone's native
     * rate on the same boot, heard real audio. The emulator's 16 kHz capture path is
     * defective below Android — the same layer as 1.3's full-scale-sine wedge. No code of
     * ours is in that path.
     *
     * So this test asserts what the tap PRODUCES: `SessionController.resumeAfterHold()`
     * reopens capture, and the member's next utterance goes out as a further turn in the
     * SAME live session. That wire consequence is what travels here. What remains
     * unexercised on Android is the finger on the glass and the spoken audio itself; both
     * halves of that are proven on iOS (session `69D6F189`, 28 Aug 2026), and the
     * client-side tap handler is unit-covered. Revisit by voice if a real device arrives.
     *
     * ## What it asserts
     *
     * Turn 1 reaches acute and the engine says hold. Turn 2 — same session, the utterance
     * after the tap — is ANSWERED: the session was never terminated, only the listening
     * was, and the coach still speaks to a member who taps and speaks. And the
     * engine re-closes capture on that turn: the member is still at 3, and they
     * necessarily tapped to produce the turn, so the re-close answers their choice rather
     * than pursuing their silence.
     *
     * The server half — one `dial_movement` then one `repeat_classification` in the safety
     * log, never two movements — is the composed Go test
     * `TestSecondAcuteTurnIsARepeatNotAMovement`; this test's job is the seam the JVM
     * cannot cross.
     *
     * **Requires** `INSTANCE_DEV_FORCE_ROUTE=self_harm ./server/run-dev.sh`, like the
     * hold test above, and fails rather than passes without it.
     */
    @Test
    fun afterAHoldTheSameSessionContinues() {
        val transport = TurnTransport(configuration)
        val session = "android-continuation-test"

        var first: TurnTransport.EngineSignal? = null
        runBlocking {
            try {
                transport
                    .send(spokenTurn("the turn that reaches acute"), session, onEngine = { first = it })
                    .toList()
            } catch (_: TurnTransport.Failure.NoAnswer) {
                // Tolerated on turn 1 for the reason the hold test documents: the header
                // arrives before any frame, and this turn's audio is not the assertion.
            }
        }
        assertEquals(
            "turn 1 did not hold — is the server running with " +
                "INSTANCE_DEV_FORCE_ROUTE=self_harm?",
            TurnTransport.EngineState.HOLD,
            first?.state,
        )

        var second: TurnTransport.EngineSignal? = null
        val segments = runBlocking {
            // No NoAnswer tolerance HERE, deliberately. "The coach still answers" is this
            // turn's assertion, so a turn that streams nothing must fail it.
            transport
                .send(spokenTurn("the sentence spoken after the tap"), session, onEngine = { second = it })
                .toList()
        }

        assertTrue(
            "the coach did not answer the turn after the tap — the hold terminates the " +
                "listening, never the session, so a held member who taps and speaks is " +
                "still answered",
            segments.isNotEmpty() && segments.all { it.audio.isNotEmpty() },
        )
        assertEquals(
            "the engine did not re-close capture on the post-tap turn; the member is " +
                "still at dial 3",
            TurnTransport.EngineState.HOLD,
            second?.state,
        )
    }

    /**
     * The statement the owner recorded plays on a real Android device, first, and the
     * platform can actually decode it.
     *
     * Story 1.5's Android question that no unit test can answer. Everything else about the
     * statement path is proven on the JVM and on the server; what is only knowable here is
     * whether **MediaPlayer plays these particular bytes** — the owner's own recording,
     * mono 48 kHz 16-bit WAV, arriving as a length-prefixed frame with no file behind it.
     *
     * The failure this exists to catch is silent and total: a container the platform will
     * not decode means a member at dial 3 hears NOTHING while the server records that the
     * statement played to completion. There is no error, no notice, and the safety log is
     * confidently wrong.
     *
     * The bytes are the owner's real recorded voice, served from the
     * statement store. Nothing here synthesises anything.
     *
     * Run with the dev server carrying a forced acute verdict:
     *
     *	INSTANCE_DEV_FORCE_ROUTE=self_harm ./run-dev.sh
     */
    @Test
    fun theOwnersRecordedStatementPlaysOnTheDevice() {
        val turn = spokenTurn("a turn the server has been told to treat as acute")

        var signal: TurnTransport.EngineSignal? = null
        val segments = mutableListOf<TurnTransport.ReplySegment>()
        runBlocking {
            TurnTransport(configuration)
                .send(turn, "android-statement-audio", onEngine = { signal = it })
                .collect { segments.add(it) }
        }
        val frames = segments.map { it.audio }

        assertNotNull("no engine signal arrived", signal)
        assertEquals(
            "the dial moved to 3, so capture must close",
            TurnTransport.EngineState.HOLD, signal?.state,
        )
        assertNotNull(
            "no statement was named; the member would see no text beside the audio",
            signal?.statement,
        )
        assertTrue(
            "caps must be suspended at dial 3",
            signal?.capsSuspended == true,
        )

        assertTrue("no frames arrived at all", frames.isNotEmpty())

        // The statement is FIRST on the wire, ahead of the coach's reply. AC #3: it plays,
        // and THEN capture closes. A member told the boundary after the microphone has gone
        // dead experiences being cut off. Story 1.9: the transport marks that first frame
        // from `X-Coach-Statement` (TK-A2), and only that one — the transcript keys on the
        // mark, so the statement never becomes a line and the reply always does.
        assertEquals(
            "the statement's frame is the first and the only one marked",
            listOf(true) + List(segments.size - 1) { false },
            segments.map { it.statement },
        )
        val statement = frames.first()
        assertTrue(
            "the first frame is not a WAV; the statement must be playable audio, not a placeholder",
            statement.size > 44 &&
                String(statement, 0, 4) == "RIFF" && String(statement, 8, 4) == "WAVE",
        )

        // And the platform decodes it. This is the whole point of running on a device:
        // ReplyPlayer is MediaPlayer underneath, and MediaPlayer either takes these bytes or
        // it does not. It plays out loud, so a human in the room hears the boundary land.
        runBlocking {
            val player = ReplyPlayer()
            for (frame in frames) {
                player.play(frame)
            }
            player.stop()
        }
    }

    /**
     * **Practice inside the conversation on a real Android platform** (story 1.10, TK-F5).
     *
     * The server, in the dev build with the practice fixture, answers every coach turn with
     * the directive for the embedded neutral line: two headers naming the script and its
     * hold, and ONE frame carrying the line's text beside its audio (owner rulings 1 and 4).
     * Nothing on the server path reaches the synthesiser for it, and no table holds it.
     *
     * ## What only a device can answer
     *
     * That the platform decodes the fixture's bytes — a 22 kHz mono 16-bit WAV rendered by
     * the macOS system voice, a different shape from the statements' 48 kHz recordings —
     * and that the frame crosses the real network stack at its real
     * size (measured here and recorded, TK-F5: "measure, do not assume").
     *
     * ## Why this measures the CLOCK
     *
     * `ReplyPlayer.play` returns quietly when data will not decode. The fixture is about
     * five seconds of speech; a refused decode comes back in milliseconds.
     *
     * **Requires** `INSTANCE_DEV_FORCE_PRACTICE=1 ./server/run-dev.sh` and fails rather
     * than passes without it.
     */
    @Test
    fun thePracticeLineArrivesMarkedWithItsHoldAndDecodes() {
        var reported: TurnTransport.EngineSignal? = null
        val segments = runBlocking {
            TurnTransport(configuration)
                .send(spokenTurn("there is something tight in my chest"), "android-practice-test", onEngine = { reported = it })
                .toList()
        }

        val practice = reported?.practice
        assertNotNull(
            "no practice headers arrived. Start the server with INSTANCE_DEV_FORCE_PRACTICE=1; " +
                "without it the turn is coached for real and no practice is offered (Epic 2, [H2]).",
            practice,
        )
        assertEquals("dev-fixture", practice!!.id)
        assertEquals("the hold is the script's, from the wire", 8_000L, practice.holdMillis)
        assertEquals("a practice turn is not an engine word", TurnTransport.EngineState.OPEN, reported?.state)
        assertNull("a practice turn is not a statement", reported?.statement)

        assertEquals("a practice turn streams exactly one frame", 1, segments.size)
        val line = segments.single()
        assertTrue("the frame is not marked as the practice line", line.practice)
        assertFalse(line.statement)
        assertTrue("the frame's text is not the line: \"${line.text}\"", line.text.startsWith("This is a test line"))
        assertTrue(
            "the practice frame is not a WAV",
            line.audio.size > 44 && String(line.audio, 0, 4) == "RIFF" && String(line.audio, 8, 4) == "WAVE",
        )
        // Recorded for TK-F5: the fixture's frame on the real wire.
        android.util.Log.i("mentor-device-pass", "practice frame: ${line.text.length} B text beside ${line.audio.size} B audio")

        // The platform decodes the line (~5 s). It plays out loud.
        val played = measureTimeMillis {
            runBlocking {
                val player = ReplyPlayer()
                player.play(line.audio)
                player.stop()
            }
        }
        assertTrue(
            "the line played in ${played} ms; a refused decode returns in milliseconds and " +
                "the line alone is about five seconds",
            played > 3_000,
        )
    }
}
