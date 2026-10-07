package example.mentor.session

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import example.mentor.content.ContentKey
import example.mentor.designsystem.Fonts
import example.mentor.designsystem.PhosphorGlyph
import example.mentor.designsystem.Tokens

/**
 * The bottom nav: three items, and nothing else ever (UX-DR9).
 *
 * **Never badged, never dotted.** There is no badge composable in this file and no count
 * anywhere in the app — a count is a banned element
 * (UX-DR4), and a dot on "session" would be the product asking to be opened, which this
 * product does not do.
 *
 * It **fades out over 400ms when a session goes live and returns at session end**
 * (UX-DR9). The fade lives in the screen, which owns the state that drives it.
 */
enum class NavItem(val key: ContentKey, val glyph: PhosphorGlyph) {
    SESSION(ContentKey.NAV_SESSION, PhosphorGlyph.MICROPHONE),
    HELP(ContentKey.NAV_HELP, PhosphorGlyph.QUESTION),
    ACCOUNT(ContentKey.NAV_ACCOUNT, PhosphorGlyph.USER),
    ;
    // The UX contract names the three destinations but no glyphs, so these are an
    // engineering choice recorded in the Dev Agent Record rather than a contract value
    // being followed. They match the iOS client's.
}

@Composable
fun BottomNav(
    selected: NavItem,
    onDark: Boolean,
    label: (ContentKey) -> String,
    onSelect: (NavItem) -> Unit,
    modifier: Modifier = Modifier,
) {
    // DESIGN.md `components.bottom-nav`. Surface-bound like everything else: the dark
    // treatment belongs to the session, the light one to administrative surfaces. There
    // is no user-selectable theme and no `values-night` variant (UX-DR3).
    val activeInk = if (onDark) Tokens.Colour.accent50 else Tokens.Colour.inkHeading
    val inactiveInk = if (onDark) Tokens.Colour.inkMutedDark else Tokens.Colour.inkMuted
    val bar = if (onDark) Tokens.Colour.groundDeepest.copy(alpha = 0.5f) else Tokens.Colour.surfaceAlt
    val topBorder =
        if (onDark) Tokens.Colour.accent200.copy(alpha = 0.22f) else Tokens.Colour.borderHairline

    Column(modifier = modifier.fillMaxWidth().background(bar)) {
        Box(Modifier.fillMaxWidth().height(1.dp).background(topBorder))
        Row(
            Modifier.fillMaxWidth().padding(vertical = Tokens.Space.step2),
            horizontalArrangement = Arrangement.SpaceEvenly,
        ) {
            for (item in NavItem.entries) {
                val text = label(item.key)
                val ink = if (item == selected) activeInk else inactiveInk
                Column(
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.Center,
                    modifier = Modifier
                        .weight(1f)
                        // The label is small; the target it sits in is not. The floor is
                        // the larger of the contract's 44 and Android's own 48 (NFR-14,
                        // UX-DR31).
                        .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
                        .clickable(
                            interactionSource = remember { MutableInteractionSource() },
                            // No ripple: the system's motion vocabulary is fades and soft
                            // slides only, and a spreading ink ripple is neither (UX-DR4).
                            indication = null,
                        ) { onSelect(item) }
                        .semantics {
                            contentDescription = text
                            role = Role.Tab
                            this.selected = item == selected
                        },
                ) {
                    // The glyph is decoration over a label everywhere it is used, so it
                    // carries no separate description — the text beside it says the same
                    // thing, and announcing both would make eyes-shut use worse.
                    androidx.compose.foundation.text.BasicText(
                        text = item.glyph.char,
                        style = Fonts.ui(PhosphorGlyph.navSize).copy(
                            fontFamily = Fonts.phosphorLight,
                            color = ink,
                        ),
                    )
                    androidx.compose.foundation.text.BasicText(
                        text = text,
                        style = Fonts.ui(Tokens.TextSize.navLabel).copy(
                            color = ink,
                            textAlign = TextAlign.Center,
                        ),
                    )
                }
            }
        }
    }
}

/** The two nav destinations this story does not build (Epic 4 owns their content). */
@Composable
fun StubDestination(title: String, modifier: Modifier = Modifier) {
    // Deliberately unadorned, exactly as the iOS stubs are. No invented content, no
    // placeholder copy, no "coming soon" — help is story 4.2 and account is 4.3, and a
    // plausible-looking stub is how invented product speech survives to a review.
    Box(
        modifier = modifier.fillMaxWidth().background(Tokens.Colour.surfacePage),
        contentAlignment = Alignment.Center,
    ) {
        androidx.compose.foundation.text.BasicText(
            text = title,
            style = Fonts.heading().copy(color = Tokens.Colour.inkHeading),
        )
    }
}
