package example.mentor.session

import androidx.compose.runtime.MutableState
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.assert
import androidx.compose.ui.test.assertHeightIsAtLeast
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsOff
import androidx.compose.ui.test.assertIsOn
import androidx.compose.ui.test.assertIsToggleable
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.assertWidthIsAtLeast
import androidx.compose.ui.test.getBoundsInRoot
import androidx.activity.ComponentActivity
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.printToString
import androidx.compose.ui.unit.dp
import example.mentor.ClientSource
import example.mentor.content.ContentKey
import example.mentor.designsystem.Tokens
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/**
 * The session surface's contract, verified on every pull request rather than by whoever
 * last opened an emulator.
 *
 * These run on the JVM under Robolectric, so the whole contract — the disclosure label,
 * the button's geometry and tap target, the nav fade, the notices — is a build gate. The
 * iOS client learned the cost of the alternative twice: a 112pt button that could not be
 * tapped, and a caption in the wrong ink, both passed every render assertion and both
 * were found by a human holding a phone.
 *
 * State is driven through a mutable holder inside ONE composition rather than by
 * recomposing the screen from scratch, which is also how the screen actually behaves — a
 * session going live is a state change, not a new screen.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class SessionSurfaceContractTest {

    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()

    /** Copy is content, so the tests read the same keys the app does — no invented text. */
    private val content: (ContentKey) -> String = { it.id }

    private var taps = 0
    private var grants = 0
    private var declines = 0

    private fun mount(
        initial: SessionUiState = SessionUiState(),
        reduceMotion: Boolean = false,
    ): MutableState<SessionUiState> {
        lateinit var holder: MutableState<SessionUiState>
        compose.setContent {
            val state = androidx.compose.runtime.remember { mutableStateOf(initial) }
            holder = state
            SessionScreen(
                state = state.value,
                reduceMotion = reduceMotion,
                content = content,
                onToggleSession = { taps++ },
                onDismissPointer = {},
                onCallPointerNumber = {},
                onSelectDestination = { state.value = state.value.copy(destination = it) },
                onGrantPermission = { grants++ },
                onDeclinePermission = { declines++ },
                onOpenAiAndYourData = { state.value = state.value.copy(aiAndYourDataShowing = true) },
                onCloseAiAndYourData = { state.value = state.value.copy(aiAndYourDataShowing = false) },
            )
        }
        return holder
    }

    private fun countWithDescription(value: String): Int =
        compose.onAllNodes(
            SemanticsMatcher.expectValue(SemanticsProperties.ContentDescription, listOf(value))
        ).fetchSemanticsNodes().size

    /** The role a screen reader is told, asserted rather than trusted (story 1.9's review). */
    private fun hasRole(role: Role) = SemanticsMatcher.expectValue(SemanticsProperties.Role, role)

    /**
     * The disclosure is present on **every** session-surface state.
     *
     * The policy's test is presence throughout rather than a firing event at three
     * hours, and it returns to a three-hourly test the moment the label is ever made
     * dismissible or transient. There is no dismiss control to exercise, which is the
     * point.
     */
    @Test
    fun `the AI disclosure is present in every state`() {
        val state = mount()
        for (next in listOf(
            SessionUiState(),
            SessionUiState(isLive = true),
            SessionUiState(isLive = true, connectionLost = true),
            SessionUiState(microphoneDenied = true),
            SessionUiState(noAnswer = true),
        )) {
            state.value = next
            compose.waitForIdle()
            compose.onNodeWithContentDescription(ContentKey.SESSION_DISCLOSURE_EYEBROW.id)
                .assertIsDisplayed()
        }
    }

    /**
     * The whole 112dp disc is the tap target in BOTH states.
     *
     * The Android twin of the iOS defect: the live face is a stroked ring plus a 14dp
     * glyph, and a stroked shape has no interior to hit-test — so drawn naively the
     * tappable region of a live session is a hairline and a small square, and ending a
     * session takes several attempts while starting one always works. That asymmetry is
     * exactly what fails here, because both states are measured.
     */
    @Test
    fun `the session button is a full 112dp tap target in both states`() {
        val state = mount()
        compose.onNodeWithContentDescription(ContentKey.SESSION_IDLE_CAPTION.id)
            .assertWidthIsAtLeast(Tokens.Layout.sessionButtonDiameter)
            .assertHeightIsAtLeast(Tokens.Layout.sessionButtonDiameter)

        state.value = SessionUiState(isLive = true)
        compose.waitForIdle()
        compose.onNodeWithContentDescription(ContentKey.SESSION_LIVE_CAPTION.id)
            .assertWidthIsAtLeast(Tokens.Layout.sessionButtonDiameter)
            .assertHeightIsAtLeast(Tokens.Layout.sessionButtonDiameter)
    }

    /**
     * The button does not move when the session goes live.
     *
     * It did. With the notices and the bottom band's live-only control (then story 1.2's
     * "done", removed on the owner's ruling of 8 September 2026) sharing the button's
     * flow, a control appearing at session start grew the bottom band and pushed the
     * button ~24dp upward — measured on the emulator at 1078px idle against 1015px live. The geometry is
     * meant to hold still while the fill, halo and glyph change around it (UX-DR6), and a
     * button that moves under the finger that just pressed it is the opposite of that.
     *
     * This is the assertion that would have caught it.
     */
    @Test
    fun `the session button holds still when the session goes live`() {
        val state = mount()
        val idle = compose.onNodeWithContentDescription(ContentKey.SESSION_IDLE_CAPTION.id)
            .fetchSemanticsNode().boundsInRoot

        state.value = SessionUiState(isLive = true)
        compose.waitForIdle()
        val live = compose.onNodeWithContentDescription(ContentKey.SESSION_LIVE_CAPTION.id)
            .fetchSemanticsNode().boundsInRoot

        assertEquals("the button moved horizontally", idle.center.x, live.center.x, 0.5f)
        assertEquals("the button moved vertically", idle.center.y, live.center.y, 0.5f)
    }

    /**
     * The nav fades out for a live session and leaves the accessibility tree while hidden
     * (UX-DR9) — a screen-reader member must not find three controls that are not there.
     */
    @Test
    fun `the bottom nav is absent during a live session and present otherwise`() {
        val state = mount()
        for (item in NavItem.entries) {
            compose.onNodeWithContentDescription(item.key.id).assertIsDisplayed()
        }

        state.value = SessionUiState(isLive = true)
        compose.waitForIdle()
        for (item in NavItem.entries) {
            assertEquals(
                "${item.key.id} is still in the tree during a live session",
                0,
                countWithDescription(item.key.id),
            )
        }

        state.value = SessionUiState(isLive = false)
        compose.waitForIdle()
        for (item in NavItem.entries) {
            compose.onNodeWithContentDescription(item.key.id).assertIsDisplayed()
        }
    }

    /**
     * A held session draws as not-listening, because it is not listening.
     *
     * The story 1.4 device pass of 28 August 2026 found the surface reading `isLive`, which
     * is true throughout a hold — the hold closes the listening and not the session. So at dial
     * 3 the screen drew the live button and the caption "tap to end" while the microphone
     * was shut: it told the member they were being heard when they were not, and the tap it
     * invited actually REOPENS capture rather than ending anything.
     *
     * Owner's ruling of 28 August 2026: reuse the idle treatment rather than invent a third
     * one. Story 1.5's screen 1d owns this surface's real design.
     */
    @Test
    fun `a held session draws the idle button`() {
        val state = mount(SessionUiState(isLive = true))
        compose.waitForIdle()
        compose.onNodeWithContentDescription(ContentKey.SESSION_LIVE_CAPTION.id).assertIsDisplayed()

        // The dial reached 2 or 3. The session is STILL LIVE — only the listening closed.
        state.value = SessionUiState(isLive = true, captureHeld = true)
        compose.waitForIdle()

        assertEquals(
            "the live caption is still shown while capture is held",
            0,
            countWithDescription(ContentKey.SESSION_LIVE_CAPTION.id),
        )
        compose.onNodeWithContentDescription(ContentKey.SESSION_IDLE_CAPTION.id).assertIsDisplayed()
    }

    /** Each quiet notice appears only for its own state. */
    @Test
    fun `quiet notices appear only for their own state`() {
        val state = mount()
        assertEquals(0, countWithDescription(ContentKey.SESSION_MICROPHONE_DENIED.id))

        state.value = SessionUiState(microphoneDenied = true)
        compose.waitForIdle()
        compose.onNodeWithContentDescription(ContentKey.SESSION_MICROPHONE_DENIED.id).assertIsDisplayed()
        assertEquals(0, countWithDescription(ContentKey.SESSION_CONNECTION_LOST.id))

        state.value = SessionUiState(connectionLost = true)
        compose.waitForIdle()
        compose.onNodeWithContentDescription(ContentKey.SESSION_CONNECTION_LOST.id).assertIsDisplayed()

        state.value = SessionUiState(noAnswer = true)
        compose.waitForIdle()
        compose.onNodeWithContentDescription(ContentKey.SESSION_NO_ANSWER.id).assertIsDisplayed()
        assertEquals(
            "the connection-lost notice is still showing alongside no-answer",
            0,
            countWithDescription(ContentKey.SESSION_CONNECTION_LOST.id),
        )
    }

    /**
     * The idle screen is identical on day 1 and day 400 (UX-DR29).
     *
     * Asserted as a property of the rendered tree rather than as a promise: it contains no
     * digit anywhere, so nothing that could be a count, a streak, a level, a date or a
     * days-since has appeared.
     */
    @Test
    fun `the idle screen shows no number of any kind`() {
        mount()
        val tree = compose.onRoot().printToString()
        val rendered = Regex("""Text = '\[([^\]]*)]'""").findAll(tree)
            .joinToString(" ") { it.groupValues[1] }
        assertTrue(
            "the idle screen renders a digit — a count, streak, level or date has appeared: $rendered",
            rendered.none { it.isDigit() },
        )
    }

    /** Tapping the session button asks the surface to toggle. */
    @Test
    fun `tapping the session button toggles`() {
        mount()
        compose.onNodeWithContentDescription(ContentKey.SESSION_IDLE_CAPTION.id).performClick()
        assertEquals(1, taps)
        // There is no disabled state to assert the absence of — `SessionButton` takes no
        // `enabled` parameter at all (UX-DR6, closing clause). What this pins is that the
        // tap is delivered, which is the behaviour that rule protects.
    }

    /**
     * Back never ends a live session and never exits to a second home (TK-B6).
     *
     * "Session is home; there is no other home" (EXPERIENCE.md). From help or account,
     * back returns to the session surface; during a live session it does nothing at all,
     * because a stray system gesture must not close the microphone mid-sentence.
     */
    @Test
    fun `back returns to the session surface and never ends a live session`() {
        val state = mount()
        state.value = SessionUiState(destination = NavItem.ACCOUNT)
        compose.waitForIdle()
        compose.activity.onBackPressedDispatcher.onBackPressed()
        compose.waitForIdle()
        assertEquals(NavItem.SESSION, state.value.destination)

        state.value = SessionUiState(isLive = true)
        compose.waitForIdle()

        // Asserting only that `isLive` survived a back press would pass whether the
        // gesture was CONSUMED or merely fell through to a dispatcher that happened to
        // do nothing — a mutation disabling the handler entirely kept it green. What
        // actually differs is whether an enabled callback exists to swallow it, so that
        // is what is asserted.
        assertTrue(
            "no enabled back callback during a live session — the gesture would fall " +
                "through and could close the microphone mid-sentence",
            compose.activity.onBackPressedDispatcher.hasEnabledCallbacks(),
        )
        compose.activity.onBackPressedDispatcher.onBackPressed()
        compose.waitForIdle()
        assertTrue("back ended a live session", state.value.isLive)

        // And on the idle session surface it is NOT intercepted: the platform's own
        // behaviour stands rather than the app trapping the member inside it.
        state.value = SessionUiState()
        compose.waitForIdle()
        assertTrue(
            "the idle session surface traps the back gesture",
            !compose.activity.onBackPressedDispatcher.hasEnabledCallbacks(),
        )
    }
    // ---------------------------------------------------------------- surface 1e (story 1.9)

    /**
     * The controls as the owner ruled them on the handset (story 1.9): a gear on the live
     * surface, "hide transcript" in its place while the transcript stands, both voices above
     * the button in the statement's ink and the member's muted, the button still on screen.
     */
    // A phone-sized window: the standing transcript takes the space above the button, and
    // the default 470dp test window has none to give once the bottom band is reserved.
    @Config(sdk = [34], qualifiers = "w411dp-h891dp-normal-notlong-notround-any-420dpi-keyshidden-nonav")
    @Test fun `the gear is present while live and the transcript stands above the button once it has a line`() {
        val state = mount()
        assertEquals(0, countWithDescription(ContentKey.SESSION_SETTINGS.id))
        state.value = state.value.copy(isLive = true)
        compose.onNodeWithContentDescription(ContentKey.SESSION_SETTINGS.id)
            .assertIsDisplayed()
            .assertHeightIsAtLeast(Tokens.Layout.minimumTapTargetPlatform)
            // A control that names nothing must at least say it is a control.
            .assert(hasRole(Role.Button))
        // Keep-open on but nothing said: the gear stays, nothing stands (the owner's ruling —
        // the button drops when the first text appears, not at session start).
        state.value = state.value.copy(transcriptKeepOpen = true)
        compose.onNodeWithContentDescription(ContentKey.SESSION_SETTINGS.id).assertIsDisplayed()
        assertEquals(0, countWithDescription(ContentKey.TRANSCRIPT_HIDE.id))
        val lines = listOf("Hi there.", "Something is on my mind.", "Where does that land for you?")
        state.value = state.value.copy(
            transcript = listOf(
                TranscriptLine(TranscriptLine.Role.COACH, lines[0]),
                TranscriptLine(TranscriptLine.Role.MEMBER, lines[1]),
                TranscriptLine(TranscriptLine.Role.COACH, lines[2]),
            ),
        )
        // Each line is announced as exactly its text, and the lines are reached in the
        // order they were said — top to bottom, newest last (no live region: a blind member
        // hears the audio, and announcing the text would speak every line twice).
        var previousTop = (-1).dp
        for (line in lines) {
            val node = compose.onNodeWithContentDescription(line).assertIsDisplayed().assertTextEquals(line)
            val top = node.getBoundsInRoot().top
            assertTrue("\"$line\" is out of order on screen", top > previousTop)
            previousTop = top
        }
        compose.onNodeWithContentDescription(ContentKey.TRANSCRIPT_HIDE.id)
            .assertIsDisplayed()
            .assert(hasRole(Role.Button))
        assertEquals(0, countWithDescription(ContentKey.SESSION_SETTINGS.id))
        compose.onNodeWithContentDescription(ContentKey.SESSION_LIVE_CAPTION.id).assertIsDisplayed()
    }

    /**
     * A notice raised while the transcript stands never draws over the session button.
     *
     * The bottom band stacks the notices above "hide transcript", and a fixed reservation
     * put a connection-lost notice over the button — on this screen's
     * own path: "hide transcript", a refused write, the revert and the notice (the review of
     * 8 September 2026). The band is measured now, and this is the assertion.
     */
    @Config(sdk = [34], qualifiers = "w411dp-h891dp-normal-notlong-notround-any-420dpi-keyshidden-nonav")
    @Test fun `a notice raised while the transcript stands never draws over the session button`() {
        val state = mount(
            SessionUiState(isLive = true, transcriptKeepOpen = true, transcript = listOf(TranscriptLine(TranscriptLine.Role.COACH, "A line."))),
        )
        compose.onNodeWithContentDescription(ContentKey.TRANSCRIPT_HIDE.id).assertIsDisplayed()
        state.value = state.value.copy(connectionLost = true)
        compose.waitForIdle()
        val button = compose.onNodeWithContentDescription(ContentKey.SESSION_LIVE_CAPTION.id).assertIsDisplayed().getBoundsInRoot()
        val notice = compose.onNodeWithContentDescription(ContentKey.SESSION_CONNECTION_LOST.id).assertIsDisplayed().getBoundsInRoot()
        assertTrue(
            "the connection-lost notice (top ${notice.top}) draws over the session button (bottom ${button.bottom})",
            button.bottom <= notice.top,
        )
        // And the band's own controls are still clear of it.
        val hide = compose.onNodeWithContentDescription(ContentKey.TRANSCRIPT_HIDE.id).getBoundsInRoot()
        assertTrue("\"hide transcript\" draws over the session button", button.bottom <= hide.top)
    }

    /**
     * The pointer outranks the standing transcript: while a statement and its
     * pointer stand, the lines step aside and the 1d layout is what the member sees, so the
     * card is never covered (the owner's iPhone, 8 September 2026).
     */
    // A phone-sized window: the standing transcript takes the space above the button, and
    // the default 470dp test window has none to give once the bottom band is reserved.
    @Config(sdk = [34], qualifiers = "w411dp-h891dp-normal-notlong-notround-any-420dpi-keyshidden-nonav")
    @Test fun `the standing transcript yields to the pointer`() {
        val state = mount(
            SessionUiState(isLive = true, transcriptKeepOpen = true, transcript = listOf(TranscriptLine(TranscriptLine.Role.COACH, "A line."))),
        )
        compose.onNodeWithContentDescription("A line.").assertIsDisplayed()
        state.value = state.value.copy(
            captureHeld = true,
            statement = FixedStatement(slot = "1", text = "the statement's fixed text", version = 2, matchesServed = true),
            pointer = PointerFraming.EMERGENCY, pointerNumber = "000",
        )
        assertEquals(0, countWithDescription("A line."))
        compose.onNodeWithContentDescription(ContentKey.SESSION_SETTINGS.id).assertIsDisplayed()
        compose.onNodeWithText(ContentKey.POINTER_DISMISS.id).performScrollTo().assertIsDisplayed()
    }

    /**
     * And to ANY standing statement, a pointer or not — the owner's decision
     * at the review, 8 September 2026. Statement 7 raises no pointer, and
     * with the lines standing its text sat between a shrinking list and the button; now 1d
     * is always the 1d layout, and the gear takes "hide transcript"'s place.
     */
    @Config(sdk = [34], qualifiers = "w411dp-h891dp-normal-notlong-notround-any-420dpi-keyshidden-nonav")
    @Test fun `the standing transcript yields to a statement that raises no pointer`() {
        val state = mount(
            SessionUiState(isLive = true, transcriptKeepOpen = true, transcript = listOf(TranscriptLine(TranscriptLine.Role.COACH, "A line."))),
        )
        compose.onNodeWithContentDescription("A line.").assertIsDisplayed()
        state.value = state.value.copy(
            statement = FixedStatement(slot = "7", text = "the system statement's fixed text", version = 1, matchesServed = true),
            pointer = null,
        )
        assertEquals(0, countWithDescription("A line."))
        assertEquals(0, countWithDescription(ContentKey.TRANSCRIPT_HIDE.id))
        compose.onNodeWithContentDescription(ContentKey.SESSION_SETTINGS.id).assertIsDisplayed()
        compose.onNodeWithText("the system statement's fixed text").assertIsDisplayed()
    }

    /** The gear opens the settings sheet: headed, one switch, and back closes it. */
    @Test fun `the gear opens a headed settings sheet with one switch, and back closes it`() {
        var opened = 0
        var closed = 0
        var set: Boolean? = null
        lateinit var holder: MutableState<SessionUiState>
        compose.setContent {
            val state = androidx.compose.runtime.remember { mutableStateOf(SessionUiState(isLive = true)) }
            holder = state
            SessionScreen(
                state = state.value, reduceMotion = true, content = content,
                onToggleSession = {}, onDismissPointer = {}, onCallPointerNumber = {},
                onSelectDestination = {}, onGrantPermission = {}, onDeclinePermission = {},
                onOpenAiAndYourData = {}, onCloseAiAndYourData = {},
                onOpenSettings = { opened++; state.value = state.value.copy(settingsSheetShowing = true) },
                onCloseSettings = { closed++; state.value = state.value.copy(settingsSheetShowing = false) },
                // Applies immediately (UX-DR15): the value shows at once.
                onSetTranscriptKeepOpen = { set = it; state.value = state.value.copy(transcriptKeepOpen = it) },
            )
        }
        compose.onNodeWithContentDescription(ContentKey.SESSION_SETTINGS.id).performClick()
        assertEquals(1, opened)
        // The gear and the sheet's heading share the one key: one control, one heading.
        assertEquals(2, countWithDescription(ContentKey.SESSION_SETTINGS.id))
        assertEquals(0, countWithDescription(ContentKey.TRANSCRIPT_HIDE.id))

        // The row is a SWITCH to a screen reader — toggleable, its state legible, off — and
        // not a button that happens to flip something. The record's "exposed as a switch to
        // TalkBack" is asserted here rather than trusted (the review of 8 September 2026).
        val switch = compose.onNodeWithContentDescription(ContentKey.TRANSCRIPT_SHOW.id)
            .assertIsDisplayed()
            .assertIsToggleable()
            .assert(hasRole(Role.Switch))
            .assertIsOff()

        // It writes the setting, the value shows at once, and the sheet stays.
        switch.performClick()
        assertEquals(true, set)
        compose.onNodeWithContentDescription(ContentKey.TRANSCRIPT_SHOW.id).assertIsOn()
        assertEquals(0, closed)

        // Back closes it; closing changes nothing.
        compose.activityRule.scenario.onActivity { it.onBackPressedDispatcher.onBackPressed() }
        compose.waitForIdle()
        assertEquals(1, closed)
    }

    /**
     * Story 1.9, TK-D2. The statement's text displays "regardless of the
     * transcript setting". Structurally: the statement render names nothing of the
     * transcript, and the transcript's composables name nothing of the statement.
     */
    @Test fun `the statement render and the transcript never name each other`() {
        var dir = java.io.File(System.getProperty("user.dir")!!).absoluteFile
        while (dir.parentFile != null && !java.io.File(dir, "ci/forbidden-dependencies.tsv").exists()) dir = dir.parentFile!!
        assertTrue(
            "could not locate the repository root from ${System.getProperty("user.dir")}",
            java.io.File(dir, "ci/forbidden-dependencies.tsv").exists(),
        )
        val session = java.io.File(dir, "android/app/src/main/kotlin/example/mentor/session")
        val screen = java.io.File(session, "SessionScreen.kt").readText()
        val start = screen.indexOf("state.statement?.let { statement ->")
        val end = screen.indexOf("SessionButton(", start)
        assertTrue("the statement render was not found — has 1d moved?", start >= 0 && end > start)
        val statementBlock = screen.substring(start, end)
        assertTrue(
            "the statement render reads the transcript (independent of the setting, story 1.5)",
            !statementBlock.lowercase().contains("transcript"),
        )
        // The transcript may borrow the statement's TYPOGRAPHY role (the owner's ruling for
        // the standing transcript); it may never reach for statement STATE.
        val sheet = java.io.File(session, "TranscriptSheet.kt").readText()
        for (needle in listOf("state.statement", "FixedStatement", "StatementRef", "X-Coach-Statement", ".statement?")) {
            assertTrue(
                "the transcript reaches for $needle (the statement's channel is 1d, whatever the transcript " +
                    "holds — the owner's ruling on the handset, 8 September 2026)",
                !sheet.contains(needle),
            )
        }
    }

    /**
     * Story 1.9. "No sharing, no shared transcripts, no shareable clips"
     * — the no-sharing rule is called the most load-bearing absence in the design.
     * The standing transcript is the first surface that holds the session's words as text, so
     * this is where a copy or share affordance would first be reached for. None exists,
     * selection stays at the platform default (off for `BasicText`), and this scan keeps it
     * so. Tested by violation at story 1.9: each needle injected into `TranscriptSheet.kt`
     * fired.
     */
    @Test fun `nothing in the client selects, copies or shares text`() {
        var dir = java.io.File(System.getProperty("user.dir")!!).absoluteFile
        while (dir.parentFile != null && !java.io.File(dir, "ci/forbidden-dependencies.tsv").exists()) dir = dir.parentFile!!
        assertTrue(
            "could not locate the repository root from ${System.getProperty("user.dir")}",
            java.io.File(dir, "ci/forbidden-dependencies.tsv").exists(),
        )
        val sources = java.io.File(dir, "android/app/src/main/kotlin").walkTopDown()
            .filter { it.isFile && it.extension == "kt" }.toList()
        assertTrue("the scan found no sources and would pass on nothing", sources.isNotEmpty())
        val needles = listOf(
            "SelectionContainer", "ClipboardManager", "LocalClipboardManager", "ACTION_SEND",
            "createChooser", "ShareCompat", "BasicTextField", "TextField(", "setPrimaryClip",
        )
        for (file in sources) {
            val code = file.readText()
            for (needle in needles) {
                assertTrue(
                    "${file.name} reaches for $needle — no share, export, copy or selection affordance " +
                        "exists anywhere",
                    !code.contains(needle),
                )
            }
        }
    }

    /**
     * The comment stripper the banned-element scan below rests on, made to fail on purpose.
     *
     * A stripper that mis-tracks one literal does not throw; it silently eats the rest of a
     * file, and the sweep built on it goes on passing while scanning nothing. That is the
     * only way `no banned element exists in the client` can be green and worthless, so each
     * of the cases that could produce it is asserted here: a needle hidden in a comment must
     * go, and a needle in code must survive every literal form that could have swallowed it.
     */
    @Test fun `the comment stripper removes comments and keeps code`() {
        val gone = mapOf(
            "line" to "val a = 1 // needle-x\n",
            "block" to "/* needle-x */ val a = 1\n",
            "nested block" to "/* outer /* needle-x */ still comment */ val a = 1\n",
            "kdoc" to "/**\n * no `needle-x` identifier appears\n */\nval a = 1\n",
        )
        for ((form, source) in gone) {
            val stripped = ClientSource.stripComments(source)
            assertTrue("a $form comment survived stripping: $stripped", !stripped.contains("needle-x"))
            assertTrue("a $form comment took the code with it: $stripped", stripped.contains("val a = 1"))
        }

        val kept = mapOf(
            "plain string" to "val a = \"needle-x\"\n",
            "string holding a slash pair" to "val a = \"http://x\"\nval b = \"needle-x\"\n",
            "raw string" to "val a = \"\"\"needle-x // not a comment\"\"\"\n",
            "quote character literal" to "val q = '\"'\nval a = \"needle-x\"\n",
            "escaped quote" to "val a = \"he said \\\"no\\\"\"\nval b = \"needle-x\"\n",
        )
        for ((form, source) in kept) {
            val stripped = ClientSource.stripComments(source)
            assertTrue("a needle in a $form was eaten by the stripper: $stripped", stripped.contains("needle-x"))
        }

        // Line numbers survive, so a hit reports the line the reader has to open.
        val stripped = ClientSource.stripComments("/* a\n b\n c */\nval a = \"needle-x\"\n")
        assertEquals(3, stripped.lineSequence().indexOfFirst { it.contains("needle-x") })
    }

    /**
     * EXPERIENCE.md's banned list, as a rule that fires on the first line of code that would
     * build one — iOS's `noBannedElement`, ported (story 1.11, decision 18; the shape of
     * ruling 7b of 9 September 2026: source-only, comments stripped first, so the client can
     * go on naming these things in order to say it does not have them).
     *
     * Until this story Android had no counterpart: the surfacing layer's "no badge, count,
     * progress bar, score or level" assertion was green on Android by vacuity, which is the
     * asymmetric-re-check failure this tree has met three times. The needles are the Compose
     * and Android forms of iOS's list. Purchase, health-platform and analytics SDKs are
     * deliberately not named here: `ci/forbidden-dependencies.tsv` and denyscan own them over
     * the transitive build graph, and naming one here would put the forbidden token into a
     * file denyscan scans.
     *
     * A needle matches only at an identifier boundary, so `setShowBadge(false)` — the
     * notification channel declining a badge — is not read as `Badge(`.
     */
    @Test fun `no banned element exists in the client`() {
        val banned = listOf(
            "Waveform" to "waveforms and VU meters are banned outright (UX-DR4)",
            "waveform" to "waveforms and VU meters are banned outright (UX-DR4)",
            "VUMeter" to "waveforms and VU meters are banned outright (UX-DR4)",
            "audioLevel" to "a level meter is a VU meter (UX-DR4); no acoustic value reaches the UI",
            // The recorder's level-metering call is NOT named here: it is a deny-list rule,
            // and the first draft of this list spelled it out and was caught by
            // denyscan scanning this very file — the third time that has happened in this
            // tree, and the reason the comment above says SDK names belong to the deny-list.
            "spring(" to "springs and bounces are banned; fades and soft slides only (UX-DR4)",
            "Spring(" to "springs and bounces are banned (UX-DR4)",
            "Badge(" to "badges and counts are banned (UX-DR4)",
            "BadgedBox(" to "badges and counts are banned (UX-DR4)",
            "setShowBadge(true)" to "badges and counts are banned (UX-DR4)",
            "LinearProgressIndicator" to "progress affordances are banned (UX-DR4)",
            "CircularProgressIndicator" to "progress affordances are banned (UX-DR4)",
            "ProgressBar" to "progress affordances are banned (UX-DR4)",
            "streak" to "streaks are banned (UX-DR4)",
            "HorizontalPager" to "no carousel and no horizontal paging (UX-DR4; EXPERIENCE.md interaction rules)",
            "VerticalPager" to "no carousel and no horizontal paging (UX-DR4; EXPERIENCE.md interaction rules)",
            "pullRefresh" to "no pull-to-refresh anywhere (EXPERIENCE.md interaction rules)",
            "PullToRefresh" to "no pull-to-refresh anywhere (EXPERIENCE.md interaction rules)",
            "parallax" to "parallax is banned (UX-DR4)",
            "purchase" to "no price, upgrade control, or purchase surface on any member surface (UX-DR33)",
            "upgradeTo" to "no upgrade control on any member surface (UX-DR33)",
        )
        val boundary = Regex("[A-Za-z0-9_]")
        for (file in ClientSource.files()) {
            for ((needle, why) in banned) {
                var from = 0
                while (true) {
                    val at = file.code.indexOf(needle, from)
                    if (at < 0) break
                    val precededByIdentifier = at > 0 && boundary.matches(file.code[at - 1].toString())
                    val line = file.code.substring(0, at).count { it == '\n' } + 1
                    assertTrue("${file.path}:$line: $needle — $why", precededByIdentifier)
                    from = at + needle.length
                }
            }
        }
    }

    /**
     * Carried from the archived contract: the template's placeholder and module name stay
     * out of member-surface source; the display name lives only in Info.plist and
     * strings.xml. iOS's `noProductName`, ported (story 1.11, decision 18). One needle
     * serves both, because the display name and the module name are both `Mentor`.
     */
    @Test fun `no product name reaches a member surface`() {
        for (area in listOf("example/mentor/session", "example/mentor/designsystem", "example/mentor/content")) {
            for (file in ClientSource.files(area)) {
                for (needle in listOf("\"Mentor\"", "wordmark")) {
                    val line = file.code.lineSequence().indexOfFirst { it.contains(needle) }
                    assertTrue(
                        "$area/${file.path}:${line + 1} carries $needle — carried from the archived contract: the template's placeholder and module name stay out of member-surface source; the display name lives only in Info.plist and strings.xml",
                        line < 0,
                    )
                }
            }
        }
    }

}

/**
 * The abandoned-session timeout's suspension rule (owner's ruling, 30 August 2026).
 *
 * An open question makes respecting the dial 2–3 suspension a CONDITION of adding this
 * timeout at all. The 5a/5b suspension comes with it by the same reasoning: a silence
 * timeout is cap-shaped — it ends a session on elapsed time — so it inherits the suspension
 * or it reintroduces the harm caps were suspended to prevent ("being cut
 * off mid-crisis by a cap is exactly the harm being avoided").
 */
class IdleTimeoutRuleTest {

    @org.junit.Test fun `the timer does not run before a session starts`() {
        org.junit.Assert.assertFalse(SessionUiState().idleTimeoutApplies)
    }

    @org.junit.Test fun `the timer runs in an ordinary live session`() {
        org.junit.Assert.assertTrue(SessionUiState(isLive = true).idleTimeoutApplies)
    }

    /** Dial 2 and 3. Nothing is listening and nothing may end the session. */
    @org.junit.Test fun `the timer does not run while capture is held`() {
        org.junit.Assert.assertFalse(
            SessionUiState(isLive = true, captureHeld = true).idleTimeoutApplies,
        )
    }

    /**
     * The case the dial cannot express, and the reason the caps header exists at all.
     *
     * A medical referral moves NO dial: capture stays open, the engine state
     * is "open", and coaching continues. A member who has just been told to see a doctor,
     * while the coach is still talking to them, is precisely the person this timer must not
     * touch — and nothing else on the wire would have told the client so.
     */
    @org.junit.Test fun `the timer does not run after a medical referral`() {
        org.junit.Assert.assertFalse(
            SessionUiState(isLive = true, captureHeld = false, capsSuspended = true)
                .idleTimeoutApplies,
        )
    }
}

/**
 * Screen 1d: the statement's text and the pointer card (story 1.5).
 *
 * "Every fixed statement must have a text equivalent, displayed at the same
 * moment as the audio." The policy calls this a SAFETY rule before an accessibility one: a
 * voice-first product whose referral exists only as audio fails completely for a deaf member
 * at the worst possible moment.
 *
 * These run in CI on every push, which is deliberately where they belong. The device pass
 * proves the platform can decode the owner's recording; it cannot run on every commit, and a
 * surface that silently stops drawing the boundary would not wait for the next device pass to
 * matter.
 */
@RunWith(RobolectricTestRunner::class)
class StatementSurfaceContractTest {

    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()

    private val statement = FixedStatement(
        slot = "1",
        text = "This is past where I can be useful to you.",
        version = 2,
        matchesServed = true,
    )

    private fun surface(state: SessionUiState, onDismiss: () -> Unit = {}, onCall: (String) -> Unit = {}) {
        compose.setContent {
            SessionScreen(
                state = state,
                reduceMotion = true,
                content = { it.id },
                onToggleSession = {},
                onDismissPointer = onDismiss,
                onCallPointerNumber = onCall,
                onSelectDestination = {},
                onGrantPermission = {},
                onDeclinePermission = {},
                onOpenAiAndYourData = {},
                onCloseAiAndYourData = {},
            )
        }
    }

    /**
     * Statement 7, the SYSTEM statement (story 1.6).
     *
     * It fires when the output filter could not clear a turn. It does not
     * move the dial, does not touch the safety log, and DOES NOT PRODUCE A POINTER. A filter
     * failure is the machine failing, not the member being in difficulty.
     */
    private val systemFault = FixedStatement(
        slot = "7",
        text = "Unfortunately I lost what you just said. It's a fault of my end.",
        version = 2,
        matchesServed = true,
    )

    /**
     * Statement 7's words are on screen, and NO CARD is beside them.
     *
     * Capture stays open on this turn — the dial did not move, and the hold closes
     * capture at positions 2 and 3 only — so this is the one statement that appears in an
     * otherwise ordinary live session.
     *
     * PointerFraming.forSlot("7") already returns null, so this is a confirmation rather than
     * a change. It is written as a CI test rather than left to the next device pass for the
     * reason story 1.5 gave when it moved screen 1d's assertions into this suite: a surface
     * that silently stopped drawing the boundary should not have to wait for somebody to pick
     * up a phone.
     */
    @Test fun `statement 7 shows its text and raises no pointer`() {
        surface(SessionUiState(isLive = true, statement = systemFault))
        compose.onNodeWithText(systemFault.text).performScrollTo().assertIsDisplayed()
        compose.onAllNodesWithText(ContentKey.POINTER_EYEBROW.id).assertCountEquals(0)
        assertNull(
            "statement 7 raises no pointer; an unknown slot raises none either, " +
                "because drawing some card because a slot was not recognised would be the " +
                "interface inventing a safety response",
            PointerFraming.forSlot("7"),
        )
    }

    /** The words are on screen when the statement fires. */
    @Test fun `the statement's text is displayed`() {
        surface(SessionUiState(isLive = true, captureHeld = true, statement = statement))
        compose.onNodeWithText(statement.text).performScrollTo().assertIsDisplayed()
    }

    /**
     * The pointer is NOT present at positions 0 and 1. The architecture
     * corrected an earlier draft that had it always on: "a pointer that is always there
     * carries no signal and closes nothing."
     */
    @Test fun `no pointer and no statement on an ordinary live session`() {
        surface(SessionUiState(isLive = true))
        compose.onAllNodesWithText(statement.text).assertCountEquals(0)
        compose.onAllNodesWithText(ContentKey.POINTER_EYEBROW.id).assertCountEquals(0)
    }

    /**
     * Tap-to-call "where the safety country is known". This is what
     * statements 1 and 3 mean by "the number in front of you" — if the number is not there,
     * the statement refers to nothing.
     */
    @Test fun `the emergency number is shown and is tappable when the country is known`() {
        var dialled: String? = null
        surface(
            SessionUiState(
                isLive = true, captureHeld = true, statement = statement,
                pointer = PointerFraming.EMERGENCY, pointerNumber = "000",
            ),
            onCall = { dialled = it },
        )
        // The number is inside a Row that carries the click and the description, so the
        // control is the Row — clicking the inner text node would assert against a node the
        // member cannot press.
        // 1d scrolls, so the card can sit below the fold on a small viewport — scrolled to
        // before asserting, the way a member reaches it. The number is a child of the
        // clickable Row and is merged away in the default tree, so it is asserted on the
        // unmerged one and clicked on the Row that actually carries the gesture.
        compose.onNodeWithContentDescription("${ContentKey.POINTER_CALL.id} 000")
            .performScrollTo()
            .assertIsDisplayed()
            .performClick()
        compose.onNodeWithText("000", useUnmergedTree = true).assertIsDisplayed()
        assertEquals("tapping the number must hand it to the dialler (signpost, never dispatch)", "000", dialled)
    }

    /**
     * No number where the product holds none for the member's country. A
     * wrong emergency number is worse than none, and the country-unknown statement that
     * plays alongside names none either.
     */
    @Test fun `no number is shown when the country is unknown`() {
        surface(
            SessionUiState(
                isLive = true, captureHeld = true, statement = statement,
                pointer = PointerFraming.EMERGENCY, pointerNumber = null,
            ),
        )
        compose.onAllNodesWithText("000").assertCountEquals(0)
    }

    /** "Dismissible by the member". */
    @Test fun `the pointer can be dismissed`() {
        var dismissed = false
        surface(
            SessionUiState(
                isLive = true, captureHeld = true, statement = statement,
                pointer = PointerFraming.MEDICAL,
            ),
            onDismiss = { dismissed = true },
        )
        compose.onNodeWithText(ContentKey.POINTER_DISMISS.id).performScrollTo().performClick()
        assertTrue("the dismiss control did nothing", dismissed)
    }

    /**
     * The AI disclosure is on EVERY session-surface state. A member
     * being told a boundary must still be able to see they are talking to an AI.
     */
    @Test fun `the disclosure eyebrow survives onto 1d`() {
        surface(
            SessionUiState(
                isLive = true, captureHeld = true, statement = statement,
                pointer = PointerFraming.EMERGENCY, pointerNumber = "000",
            ),
        )
        compose.onNodeWithText(ContentKey.SESSION_DISCLOSURE_EYEBROW.id.uppercase()).assertIsDisplayed()
    }
}
