package example.mentor.session

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectVerticalDragGestures
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import example.mentor.content.ContentKey
import example.mentor.designsystem.Fonts
import example.mentor.designsystem.Tokens
import kotlin.math.roundToInt

/**
 * The settings sheet (story 1.9), reached from the gear on the live screen.
 *
 * One row: "show transcript" with a switch that shows the per-member transcript setting
 * as the server holds it (the owner's ruling on the handset: a toggle here, so its state is
 * legible; "hide transcript" on the live screen turns the same setting off, and the switch
 * reads off next time). Only as tall as its contents. A dismissible sheet — drag handle,
 * swipe, scrim tap and system back all close it (DESIGN.md Amendment 2) — and HEADED,
 * because it is reached from a control that names nothing (Amendment 3's own test); the
 * heading is the gear's name.
 *
 * Hand-built rather than a `ModalBottomSheet`: Material3 is not in this client (story 1.3).
 */
@Composable
fun SettingsSheet(
    keepOpen: Boolean,
    content: (ContentKey) -> String,
    onClose: () -> Unit,
    onSetKeepOpen: (Boolean) -> Unit,
    modifier: Modifier = Modifier,
) {
    val density = LocalDensity.current
    val dismissAt = with(density) { DISMISS_DRAG.toPx() }
    var dragged by remember { mutableFloatStateOf(0f) }

    Box(modifier = modifier.fillMaxSize()) {
        Box(
            Modifier
                .fillMaxSize()
                .background(Tokens.Colour.groundDeepest.copy(alpha = SCRIM_ALPHA))
                .clickable(
                    interactionSource = remember { MutableInteractionSource() },
                    indication = null,
                    onClick = onClose,
                ),
        )

        Column(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .wrapContentHeight()
                .offset { IntOffset(0, dragged.roundToInt()) }
                .background(
                    color = Tokens.Colour.surfacePage,
                    shape = RoundedCornerShape(topStart = Tokens.Radius.sheet, topEnd = Tokens.Radius.sheet),
                )
                .pointerInput(Unit) {}
                .pointerInput(Unit) {
                    detectVerticalDragGestures(
                        onDragEnd = { if (dragged >= dismissAt) onClose() else dragged = 0f },
                        onDragCancel = { dragged = 0f },
                    ) { _, amount ->
                        dragged = (dragged + amount).coerceAtLeast(0f)
                    }
                }
                .navigationBarsPadding()
                .padding(horizontal = Tokens.Space.step5)
                .padding(bottom = Tokens.Space.step5),
            verticalArrangement = Arrangement.spacedBy(Tokens.Space.step5),
        ) {
            DragHandle()
            val title = content(ContentKey.SESSION_SETTINGS)
            BasicText(
                text = title,
                style = Fonts.heading().copy(color = Tokens.Colour.inkHeading),
                modifier = Modifier.semantics {
                    contentDescription = title
                    heading()
                },
            )
            ShowTranscriptToggle(
                label = content(ContentKey.TRANSCRIPT_SHOW),
                on = keepOpen,
                onChange = onSetKeepOpen,
            )
        }
    }
}

/**
 * The standing transcript on the live screen (story 1.9, as the owner ruled it on the
 * handset).
 *
 * Both voices above the session button, scrolling, newest at the bottom: the coach's lines
 * in the statement's own role and ink — Source Serif 4 at the statement size, `accent-50` —
 * and the member's in the body role and `ink-muted-dark`, so the two read apart without
 * labels. It stands only once there is a line, and it yields to any standing statement or
 * pointer ([SessionUiState.transcriptStands]); while it stands the session button sits at
 * the bottom of the screen. No share, copy or selection affordance of any kind
 * is offered.
 */
@Composable
fun StandingTranscript(
    lines: List<TranscriptLine>,
    reduceMotion: Boolean,
    modifier: Modifier = Modifier,
) {
    val listState = rememberLazyListState()
    // Newest at the bottom, kept in view as it arrives. Keyed on the LAST LINE'S TEXT as
    // well as the count: a coach turn's line grows in place frame by frame and the count
    // does not move, so a long reply keyed on the count alone arrived below the fold
    // (the review of 8 September 2026). Under reduced motion the scroll is an immediate
    // change, not a faster one — [Tokens.Motion]'s doctrine (UX-DR4, NFR-14), the same
    // rule `Tokens.Motion.durationMs` applies to every fade on this screen.
    LaunchedEffect(lines.size, lines.lastOrNull()?.text) {
        if (lines.isEmpty()) return@LaunchedEffect
        if (reduceMotion) listState.scrollToItem(lines.lastIndex) else listState.animateScrollToItem(lines.lastIndex)
    }
    LazyColumn(
        state = listState,
        modifier = modifier.fillMaxWidth(),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(Tokens.Space.step5),
        contentPadding = PaddingValues(vertical = Tokens.Space.step6),
    ) {
        items(lines) { line ->
            val coach = line.role == TranscriptLine.Role.COACH
            BasicText(
                text = line.text,
                style = (if (coach) Fonts.statement() else Fonts.body()).copy(
                    color = if (coach) Tokens.Colour.accent50 else Tokens.Colour.inkMutedDark,
                    textAlign = TextAlign.Center,
                ),
                modifier = Modifier
                    .widthIn(max = Tokens.Layout.statementMaxWidth)
                    .semantics { contentDescription = line.text },
            )
        }
    }
}

/**
 * The "show transcript" row: the per-member setting, as a switch.
 *
 * State change applies immediately, no save step (UX-DR15; EXPERIENCE.md Toggles row).
 * Drawn from [Tokens.Toggle] — DESIGN.md `{components.toggle}` — rather than a platform
 * switch, because the platform's off-track colour is not in the ramp. Exposed as a switch to
 * TalkBack, with the label as its name.
 */
@Composable
fun ShowTranscriptToggle(
    label: String,
    on: Boolean,
    onChange: (Boolean) -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
            .toggleable(
                value = on,
                role = Role.Switch,
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                onValueChange = onChange,
            )
            .semantics { contentDescription = label },
        verticalAlignment = Alignment.CenterVertically,
    ) {
        BasicText(
            text = label,
            style = Fonts.body().copy(color = Tokens.Colour.inkPrimary),
            modifier = Modifier.weight(1f),
        )
        Spacer(Modifier.width(Tokens.Space.step4))
        Box(
            modifier = Modifier
                .size(width = Tokens.Toggle.width, height = Tokens.Toggle.height)
                .background(
                    color = if (on) Tokens.Toggle.trackOn else Tokens.Toggle.trackOff,
                    shape = RoundedCornerShape(Tokens.Radius.full),
                )
                .padding(Tokens.Toggle.knobInset),
            contentAlignment = if (on) Alignment.CenterEnd else Alignment.CenterStart,
        ) {
            Box(
                Modifier
                    .size(Tokens.Toggle.height - Tokens.Toggle.knobInset * 2)
                    .background(Tokens.Colour.surfacePage, RoundedCornerShape(Tokens.Radius.full)),
            )
        }
    }
}

/**
 * The drag handle DESIGN.md's sheet component gives every dismissible sheet. Its own
 * dimensions are absent from DESIGN.md; these are recorded in the story's Dev Agent Record
 * and proposed as its Amendment 4.
 */
@Composable
private fun DragHandle() {
    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
        Box(
            Modifier
                .padding(top = Tokens.Space.step3)
                .size(width = HANDLE_WIDTH, height = HANDLE_HEIGHT)
                .background(Tokens.Colour.borderHairline, RoundedCornerShape(Tokens.Radius.full)),
        )
    }
}

/** DESIGN.md: `rgba(46,28,30,.55)` over the dark ground. */
private const val SCRIM_ALPHA = 0.55f

/** How far the sheet must be dragged down before a release dismisses it. Recorded. */
private val DISMISS_DRAG = 96.dp

private val HANDLE_WIDTH = 36.dp
private val HANDLE_HEIGHT = 4.dp
