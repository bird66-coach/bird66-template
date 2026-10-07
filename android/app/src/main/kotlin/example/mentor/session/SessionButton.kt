package example.mentor.session

import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.scale
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import example.mentor.content.ContentKey
import example.mentor.designsystem.Tokens

/**
 * The session button — the loudest element on any screen, and the only one.
 *
 * One composable with two states rather than two components, because DESIGN.md gives both
 * the same 112dp geometry and UX-DR6 describes one contract: the geometry holds still and
 * the fill, halo and glyph change around it. Two components would drift.
 *
 * **Never disabled-looking** (UX-DR6, closing clause). There is no disabled appearance in
 * this file at all, and no `enabled` parameter to pass one. If a session cannot start,
 * tapping raises the relevant notice — the button does not go grey and refuse, because a
 * member reaching for the one control in the room and finding it dead is the opposite of
 * what this surface is for.
 */
enum class SessionButtonState {
    IDLE,
    LIVE,
    ;

    /**
     * The caption below the button, which is also the button's own screen-reader label.
     *
     * It lives on the state rather than at the call site because UX-DR6 is one contract
     * over two states: geometry, fill, halo, glyph and caption change together. Split
     * across two files they drift.
     */
    val captionKey: ContentKey
        get() = when (this) {
            IDLE -> ContentKey.SESSION_IDLE_CAPTION
            LIVE -> ContentKey.SESSION_LIVE_CAPTION
        }

    /**
     * DESIGN.md "Components", session button: the idle caption is `{colors.accent-100}`
     * and the live caption is `{colors.ink-muted-dark}`.
     *
     * Both were `accent-50` on iOS until a verification pass measured them against the
     * spec. Neither was a contrast failure — which is exactly why reading the screen could
     * not catch it, and why the pair is asserted in a test rather than eyeballed.
     */
    val captionInk
        get() = when (this) {
            IDLE -> Tokens.Colour.accent100
            LIVE -> Tokens.Colour.inkMutedDark
        }
}

@Composable
fun SessionButton(
    state: SessionButtonState,
    caption: String,
    reduceMotion: Boolean,
    onTap: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var pressed by remember { mutableStateOf(false) }

    // The live ring breathes: a 600ms opacity cycle (UX-DR4). Under reduced motion it
    // HOLDS STATIC rather than slowing down — a member who asked the system for less
    // movement asked for none of this, and a gentler pulse is still a pulse (NFR-14,
    // UX-DR31).
    val breathing = if (state == SessionButtonState.LIVE && !reduceMotion) {
        rememberInfiniteTransition(label = "live-halo").animateFloat(
            initialValue = 1f,
            targetValue = 0.45f,
            animationSpec = infiniteRepeatable(
                animation = tween(Tokens.Motion.BREATHE_MS, easing = Tokens.Motion.curve),
                repeatMode = RepeatMode.Reverse,
            ),
            label = "live-halo-opacity",
        ).value
    } else {
        1f
    }

    val pressScale = if (pressed) Tokens.Motion.PRESS_SCALE else 1f
    val diameter = Tokens.Layout.sessionButtonDiameter
    val density = LocalDensity.current

    Box(
        modifier = modifier
            .size(diameter)
            .scale(pressScale)
            // THE WHOLE 112dp DISC IS THE TAP TARGET, IN BOTH STATES.
            //
            // This is the Android twin of a defect that reached a real device on iOS. The
            // idle face is a filled circle, which hit-tests across its whole area; the
            // live face is a 1.5dp stroked ring plus a 14dp glyph, and a stroked shape
            // has no interior. Drawn with `Canvas` + `clickable` the tappable region of a
            // live session would be the ring and the glyph — so starting a session always
            // works and ending one takes several attempts.
            //
            // Here the gesture is attached to the 112dp Box, not to anything drawn, so
            // what is touchable is the box rather than the ink. `drawBehind` paints into
            // that same box and cannot shrink it. Nothing about "the button is 112dp"
            // says it can be pressed, so this is asserted in a test as well.
            .pointerInput(state) {
                detectTapGestures(
                    onPress = {
                        pressed = true
                        tryAwaitRelease()
                        pressed = false
                    },
                    onTap = { onTap() },
                )
            }
            .semantics {
                // The caption is the label, which is what a sighted member reads below the
                // button — so the state change announces itself the moment the caption
                // changes, with no second string invented for the screen reader. The
                // session must be usable with eyes shut (EXPERIENCE.md).
                contentDescription = caption
                role = Role.Button
            }
            .drawBehind {
                val strokePx = with(density) { 1.5.dp.toPx() }
                val glyphPx = with(density) { 14.dp.toPx() }
                val radiusSm = with(density) { Tokens.Radius.sm.toPx() }

                // Two soft halo rings, drawn as strokes lying OUTSIDE the face rather
                // than as shadows, so nothing here is the one card shadow the system
                // allows (UX-DR3). DESIGN.md gives them as box-shadow spreads —
                // `0 0 0 14px rgba(...)` is a 14dp band outside the edge — so each is a
                // stroke of that width on a circle grown by half it.
                val rings = when (state) {
                    SessionButtonState.IDLE -> listOf(14.dp to 0.12f, 30.dp to 0.05f)
                    SessionButtonState.LIVE -> listOf(22.dp to 0.09f, 48.dp to 0.04f)
                }
                for ((widthDp, alpha) in rings) {
                    val w = with(density) { widthDp.toPx() }
                    drawCircle(
                        color = Tokens.Colour.accent200,
                        alpha = alpha * breathing,
                        radius = size.minDimension / 2 + w / 2,
                        style = Stroke(width = w),
                    )
                }

                when (state) {
                    // Filled accent-200 circle. No label on the button itself; the
                    // caption sits below it (DESIGN.md).
                    SessionButtonState.IDLE ->
                        drawCircle(color = Tokens.Colour.accent200)

                    SessionButtonState.LIVE -> {
                        drawCircle(
                            color = Tokens.Colour.accent200,
                            radius = size.minDimension / 2 - strokePx / 2,
                            style = Stroke(width = strokePx),
                        )
                        // A 14dp square stop glyph with the small 2dp radius. A square —
                        // not a waveform and not a level meter, both banned outright
                        // (UX-DR4), because a listening visual invites performance.
                        drawRoundRect(
                            color = Tokens.Colour.accent200,
                            topLeft = androidx.compose.ui.geometry.Offset(
                                (size.width - glyphPx) / 2,
                                (size.height - glyphPx) / 2,
                            ),
                            size = Size(glyphPx, glyphPx),
                            cornerRadius = androidx.compose.ui.geometry.CornerRadius(radiusSm),
                        )
                    }
                }
            },
        contentAlignment = Alignment.Center,
    ) {
        // Deliberately empty. There is no label on the button (DESIGN.md), and there is
        // no progress, count, level or timer anywhere on it.
    }
}
