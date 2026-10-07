package example.mentor.session

import androidx.activity.ComponentActivity
import androidx.compose.runtime.MutableState
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.test.assertHeightIsAtLeast
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.onAllNodesWithContentDescription
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.test.click
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import example.mentor.content.ContentKey
import example.mentor.designsystem.Tokens
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/**
 * Surface 1b on Android (story 1.8, AC #1), at parity with the iOS suite.
 *
 * The sheet blocks the first session until it is answered, and **its two
 * actions are the only exits** (UX-DR12, owner ruling 4, DESIGN.md Amendment 2). The
 * Android-specific limb is system back: it must not dismiss the sheet, and this is the one
 * platform where that could quietly be true and untested.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class PermissionSheetTest {

    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()

    /** Copy is content, so the tests read the same keys the app does — no invented text. */
    private val content: (ContentKey) -> String = { it.id }

    private var grants = 0
    private var declines = 0
    private var taps = 0

    private fun mount(initial: SessionUiState, reduceMotion: Boolean = true): MutableState<SessionUiState> {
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
                onGrantPermission = { grants++; state.value = state.value.copy(permissionSheetShowing = false) },
                onDeclinePermission = { declines++; state.value = state.value.copy(permissionSheetShowing = false) },
                onOpenAiAndYourData = { state.value = state.value.copy(aiAndYourDataShowing = true) },
                onCloseAiAndYourData = { state.value = state.value.copy(aiAndYourDataShowing = false) },
            )
        }
        return holder
    }

    /** The sheet draws the wording and exactly two controls, and both are reachable. */
    @Test
    fun `the sheet shows the wording and its two actions`() {
        mount(SessionUiState(permissionSheetShowing = true))

        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_BODY.id).assertIsDisplayed()
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id)
            .assertIsDisplayed()
            // NFR-14, UX-DR31: targets at or above the platform minimum.
            .assertHeightIsAtLeast(Tokens.Layout.minimumTapTargetPlatform)
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_DECLINE.id)
            .assertIsDisplayed()
            .assertHeightIsAtLeast(Tokens.Layout.minimumTapTargetPlatform)
    }

    /**
     * The sheet is HEADED, and by the same key as the surface the eyebrow opens.
     *
     * The owner's finding at the iPhone pass, 6 September 2026: the same message arrived
     * named in one place and unnamed in the other.
     */
    @Test
    fun `the sheet carries the same heading as ai and your data`() {
        mount(SessionUiState(permissionSheetShowing = true))
        compose.onNodeWithContentDescription(ContentKey.AIDATA_TITLE.id).assertIsDisplayed()
    }

    /**
     * ONE consent, ONE affirmative control. A second would let one tap
     * affirm two acts, which is forbidden outright.
     */
    @Test
    fun `there is exactly one affirmative control`() {
        mount(SessionUiState(permissionSheetShowing = true))
        // Counted, not merely looked up. A bare `onNodeWithContentDescription` is a lazy
        // finder — it asserts nothing until something is done with it, so a second grant
        // control would have passed straight through the earlier form of this test.
        compose.onAllNodesWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id).assertCountEquals(1)
        compose.onAllNodesWithContentDescription(ContentKey.PERMISSION_VENDOR_DECLINE.id).assertCountEquals(1)

        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id).performClick()
        assertEquals("the grant control did not fire exactly once", 1, grants)
        assertEquals("the grant control also ran the decline", 0, declines)
    }

    /** "not now": the sheet closes and nothing else happens. */
    @Test
    fun `declining closes the sheet and starts nothing`() {
        val state = mount(SessionUiState(permissionSheetShowing = true))
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_DECLINE.id).performClick()

        assertEquals(1, declines)
        assertEquals(0, grants)
        assertFalse("the sheet stayed up after its own exit", state.value.permissionSheetShowing)
        assertFalse("a session started on a decline", state.value.isLive)
        assertEquals("the session button was reachable behind the sheet", 0, taps)
    }

    /**
     * UX-DR12, the Android limb of owner ruling 4: **system back does not dismiss 1b.**
     *
     * A back press that closed the sheet would be a third exit, and the member would be
     * back on the idle screen having answered nothing. Consuming the gesture is the whole
     * behaviour, and it is the kind of thing that is quietly true on one platform only.
     */
    @Test
    fun `system back does not dismiss the sheet`() {
        val state = mount(SessionUiState(permissionSheetShowing = true))

        compose.activity.onBackPressedDispatcher.onBackPressed()
        compose.waitForIdle()

        assertTrue("system back dismissed the permission sheet (UX-DR12)", state.value.permissionSheetShowing)
        assertEquals(0, grants)
        assertEquals(0, declines)
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_BODY.id).assertIsDisplayed()
    }

    /**
     * A tap on the scrim does nothing. It is the third exit UX-DR12 forbids, and it is the
     * easiest one to add by accident — a `clickable` on the scrim is one line and reads
     * like good manners.
     *
     * This is a behavioural test rather than a source scan because Android has a scrim of
     * its own drawing rather than a platform one, so there is a real node to press.
     */
    @Test
    fun `a tap on the scrim does not dismiss the sheet`() {
        val state = mount(SessionUiState(permissionSheetShowing = true))

        // Near the top of the screen: above the sheet, squarely on the scrim.
        compose.onRoot().performTouchInput { click(Offset(centerX, 24f)) }
        compose.waitForIdle()

        assertTrue("a scrim tap dismissed the permission sheet (UX-DR12)", state.value.permissionSheetShowing)
        assertEquals(0, grants)
        assertEquals("a scrim tap ran the decline action", 0, declines)

        // And it did not fall THROUGH the scrim either. The eyebrow sits under that spot,
        // and in Compose a node with no pointer-input modifier is transparent to
        // hit-testing — a scrim that is "not clickable" by having no click handler at all
        // is a scrim the member can tap the surface through. That is a worse third exit
        // than a dismissal: it opens 1g underneath a sheet that is still up.
        val eyebrow = compose.onNodeWithContentDescription(ContentKey.SESSION_DISCLOSURE_EYEBROW.id)
            .fetchSemanticsNode().boundsInRoot.center
        compose.onRoot().performTouchInput { click(eyebrow) }
        compose.waitForIdle()
        assertFalse(
            "a tap on the scrim reached the eyebrow behind it and opened AI & your data",
            state.value.aiAndYourDataShowing,
        )
        assertTrue(state.value.permissionSheetShowing)
    }

    /**
     * Nothing behind the sheet is reachable — including the session button, whose whole
     * job is to be the loudest thing on the screen.
     */
    @Test
    fun `the sheet covers the surface and the idle screen is otherwise unchanged`() {
        val state = mount(SessionUiState(permissionSheetShowing = true))

        // The disclosure eyebrow is STILL present. It is persistent and
        // never dismissible, and a sheet is not an exception to that.
        compose.onNodeWithContentDescription(ContentKey.SESSION_DISCLOSURE_EYEBROW.id).assertExists()

        // Present, but NOT reachable — and neither is the session button. A touch at the
        // button's own centre, wherever the sheet or the scrim happens to fall on this
        // screen, must stop at the overlay. Both are asserted by pressing the actual
        // position rather than by reading the tree, because the tree says the button is
        // there (it is) and says nothing about whether a finger can get to it.
        val button = compose.onNodeWithContentDescription(ContentKey.SESSION_IDLE_CAPTION.id)
            .fetchSemanticsNode().boundsInRoot.center
        compose.onRoot().performTouchInput { click(button) }
        val eyebrow = compose.onNodeWithContentDescription(ContentKey.SESSION_DISCLOSURE_EYEBROW.id)
            .fetchSemanticsNode().boundsInRoot.center
        compose.onRoot().performTouchInput { click(eyebrow) }
        compose.waitForIdle()
        assertEquals("the session button was reachable through the sheet", 0, taps)
        assertFalse("the eyebrow was reachable through the sheet", state.value.aiAndYourDataShowing)
        assertTrue(state.value.permissionSheetShowing)

        // And the idle screen carries no badge, no notice and nothing reflecting state
        // (UX-DR29). These are the three notices that could have appeared; the sheet
        // rising is not one of them and must not bring one with it.
        for (notice in listOf(
            ContentKey.SESSION_MICROPHONE_DENIED,
            ContentKey.SESSION_CONNECTION_LOST,
            ContentKey.SESSION_NO_ANSWER,
        )) {
            compose.onNodeWithContentDescription(notice.id).assertDoesNotExist()
        }
    }

    /**
     * The sheet RISES — scrim fades, panel slides up — on DESIGN.md's motion values, at
     * parity with iOS. Every other test here runs with reduce-motion on, where the
     * duration is zero and the sheet is simply there; this one runs the real transition
     * and proves the two controls are reachable once it settles, so the rise can never
     * become a sheet that is visible but not yet pressable.
     */
    @Test
    fun `the sheet rises with motion on and its controls are reachable once it has`() {
        val state = mount(SessionUiState(), reduceMotion = false)
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id).assertDoesNotExist()

        state.value = state.value.copy(permissionSheetShowing = true)
        compose.waitForIdle()

        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id)
            .assertIsDisplayed()
            .performClick()
        assertEquals("the grant control did not fire after the rise", 1, grants)
        assertFalse(state.value.permissionSheetShowing)
        compose.waitForIdle()
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id).assertDoesNotExist()
    }

    /** With no sheet showing, the surface is exactly what story 1.3 left. */
    @Test
    fun `no sheet means no sheet`() {
        mount(SessionUiState(permissionSheetShowing = false))
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_BODY.id).assertDoesNotExist()
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_GRANT.id).assertDoesNotExist()
    }

    /**
     * UX-DR7: tapping the AI-disclosure eyebrow opens "AI & your data", where the
     * wording must remain reachable.
     */
    @Test
    fun `tapping the eyebrow opens ai and your data`() {
        val state = mount(SessionUiState())

        // The eyebrow is a control now (UX-DR7), so it carries a real target (NFR-14).
        compose.onNodeWithContentDescription(ContentKey.SESSION_DISCLOSURE_EYEBROW.id)
            .assertHeightIsAtLeast(Tokens.Layout.minimumTapTargetPlatform)
            .performClick()
        compose.waitForIdle()

        assertTrue("the eyebrow did not open AI & your data (UX-DR7)", state.value.aiAndYourDataShowing)
        compose.onNodeWithContentDescription(ContentKey.AIDATA_TITLE.id).assertIsDisplayed()
        compose.onNodeWithContentDescription(ContentKey.AIDATA_VOICECLONE.id).assertIsDisplayed()
        // The wording that names the provider is reachable here too.
        compose.onNodeWithContentDescription(ContentKey.PERMISSION_VENDOR_BODY.id).assertIsDisplayed()

        // 1g IS dismissible — it is 1b that is not — so system back closes it.
        compose.activity.onBackPressedDispatcher.onBackPressed()
        compose.waitForIdle()
        assertFalse("system back did not close AI & your data", state.value.aiAndYourDataShowing)
    }

    /**
     * Owner ruling, 7 September 2026: 1g MAY open over a live session; back closes it;
     * capture keeps running.
     *
     * The live session has its own back handler, and it deliberately does nothing — a
     * stray gesture must not close the microphone mid-sentence. `OnBackPressedDispatcher`
     * gives the gesture to the most recently registered ENABLED callback, so if the live
     * handler is registered after 1g's, back over an open 1g is swallowed by the one that
     * does nothing and the member is stuck with the wording up and the microphone open.
     * Registration order is behaviour here, and this is the test that pins it.
     */
    @Test
    fun `back closes ai and your data over a live session and the session survives`() {
        val state = mount(SessionUiState(isLive = true))

        compose.onNodeWithContentDescription(ContentKey.SESSION_DISCLOSURE_EYEBROW.id).performClick()
        compose.waitForIdle()
        assertTrue("the eyebrow did not open AI & your data over a live session", state.value.aiAndYourDataShowing)

        compose.activity.onBackPressedDispatcher.onBackPressed()
        compose.waitForIdle()

        assertFalse(
            "system back did not close AI & your data over a live session — the live " +
                "handler swallowed it and the member is stuck with the microphone open",
            state.value.aiAndYourDataShowing,
        )
        assertTrue("back ended the live session", state.value.isLive)
    }
}
