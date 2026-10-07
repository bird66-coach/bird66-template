package example.mentor.transport

import android.media.MediaPlayer
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowMediaPlayer

/**
 * [ReplyPlayer]'s own contract — "it stops at once when told to" — held to BOTH halves of
 * itself: the sound stops and the caller waiting on it comes back.
 *
 * ## Why this suite had to be written before the shape could be trusted
 *
 * Robolectric's `MediaPlayer` refuses every data source it has not been told about, so
 * until [clipsPlayFor] is called a clip's playback occupies **no time at all**: `prepare`
 * throws inside [ReplyPlayer.play], the catch resumes the caller before
 * `suspendCancellableCoroutine` has even returned, and `play` never suspends. Every
 * practice test in this project ran in that world — the practice frames carry three
 * undecodable bytes — which is exactly why a `stop` that silenced the speaker and left its
 * caller suspended for the rest of the session sat in this file, on a green suite, until
 * the review of 9 September 2026. Registering a duration is what creates the window the
 * defect lives in.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class ReplyPlayerTest {

    /**
     * Makes any clip play for [millis] of the shadow's clock, which nothing in these tests
     * advances — so a clip that starts keeps playing until something stops it.
     */
    private fun clipsPlayFor(millis: Int = 10 * 60 * 1000) {
        ShadowMediaPlayer.setMediaInfoProvider { ShadowMediaPlayer.MediaInfo(millis, 0) }
    }

    /**
     * `[STORY 1.10, OWNER RULING 2]` The regression this file exists for.
     *
     * Ruling 2 requires that an interrupted practice "reopens capture", and capture reopens
     * from the end of the reply loop — which cannot end while it is suspended here. Before
     * the fix, `stop()` released the player without resuming: `MediaPlayer.stop()` fires no
     * completion (that is end-of-stream only) and no error, and `release()` tore the
     * callback path down behind it. This assertion is the one that failed.
     */
    @Test
    fun `stop ends the wait as well as the sound`() = runTest {
        clipsPlayFor()
        val player = ReplyPlayer()
        var returned = false
        val playing = launch { player.play(byteArrayOf(1, 2, 3)); returned = true }
        testScheduler.runCurrent()
        assertFalse("the clip never played, so this test would prove nothing", returned)

        player.stop()
        testScheduler.runCurrent()

        assertTrue("stop silenced the clip and left its caller suspended for ever", returned)
        assertTrue(playing.isCompleted)
    }

    /**
     * The no-op [ReplyPlayer.stop] is relied on for: story 1.10's `interruptPractice` stops
     * the player before every branch, including the scripted silence, where nothing is
     * sounding at all.
     */
    @Test
    fun `stopping when nothing is playing is a no-op`() = runTest {
        val player = ReplyPlayer()
        player.stop()
        player.stop()

        clipsPlayFor()
        var returned = false
        launch { player.play(byteArrayOf(1, 2, 3)); returned = true }
        testScheduler.runCurrent()
        player.stop()
        testScheduler.runCurrent()
        assertTrue(returned)
        // The stop that finds a stopped player, and the stop that finds no player at all.
        player.stop()
        player.stop()
    }

    /**
     * A stopped clip's own callbacks must not end a LATER clip's wait.
     *
     * The continuation is a field now, so a stale completion listener is reaching for
     * something it does not own; the per-clip identity check is what stops it. Without that
     * check the reply loop would advance past a segment that had only just started — the
     * coach cut off mid-sentence with no way to tell why.
     */
    @Test
    fun `a stopped clip's completion cannot end the next clip's wait`() = runTest {
        clipsPlayFor()
        val clips = mutableListOf<Pair<MediaPlayer, ShadowMediaPlayer>>()
        ShadowMediaPlayer.setCreateListener { mp, shadow -> clips += mp to shadow }
        val player = ReplyPlayer()

        launch { player.play(byteArrayOf(1, 2, 3)) }
        testScheduler.runCurrent()
        val (firstPlayer, firstShadow) = clips.single()
        player.stop()
        testScheduler.runCurrent()

        var secondReturned = false
        launch { player.play(byteArrayOf(4, 5, 6)); secondReturned = true }
        testScheduler.runCurrent()
        assertFalse("the second clip is not playing", secondReturned)

        firstShadow.onCompletionListener?.onCompletion(firstPlayer)
        testScheduler.runCurrent()

        assertFalse("a dead clip's completion cut the next segment short", secondReturned)
        player.stop()
        testScheduler.runCurrent()
        assertTrue(secondReturned)
    }
}
