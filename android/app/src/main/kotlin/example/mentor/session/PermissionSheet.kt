package example.mentor.session

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import example.mentor.content.ContentKey
import example.mentor.designsystem.Fonts
import example.mentor.designsystem.Tokens

/**
 * Surface 1b: the vendor-permission sheet (story 1.8), at parity with iOS.
 *
 * It rises on the first tap of the session button when nothing is recorded, and it blocks
 * the first session until it is answered. **Its two actions are the only exits** (UX-DR12):
 * there is no drag handle, no swipe-down, no scrim tap — and **system back does nothing**,
 * which is the Android-specific limb of owner ruling 4.
 *
 * `DESIGN.md` Amendment 2 (4 September 2026) records why the handle is omitted here and
 * kept everywhere else: the `sheets` component gives every bottom sheet a handle, and a
 * handle that does not drag is an affordance that lies — it invites the gesture the
 * contract forbids, and a member fumbles at it before finding the two real exits.
 *
 * ## Why this is not a ModalBottomSheet
 *
 * Material's `ModalBottomSheet` brings a drag handle and a swipe-to-dismiss with it, and
 * disabling both afterwards is how a sheet ends up *nearly* undismissible rather than
 * properly so. This is drawn as an ordinary overlay in the same Box the surface lives in,
 * which is also what keeps it one sheet deep (UX-DR12).
 *
 * ## What this sheet is not
 *
 * It is **not** the Article 9 processing consent. That is a signup act on the web (surface
 * 2e, story 3.3), separately versioned and separately recorded, and both are
 * required. One tap can never affirm two, which is why there is
 * exactly ONE affirmative control here.
 *
 * It is **not** an intake step. That is closed: no initial grading or
 * assessment of any member, no questionnaire, no first-run script. Nothing may be added
 * here that asks the member anything about themselves.
 *
 * It does not replace the AI disclosure label either. A one-time sheet cannot: that label is
 * persistent and visual and lives on the session surface. Both exist; neither substitutes.
 */
/**
 * @param sheetModifier applied to the SHEET rather than the overlay, so the caller can
 *   give the panel its own motion — it slides while the scrim fades — without this
 *   composable knowing the transition it is inside.
 */
@Composable
fun PermissionSheet(
    content: (ContentKey) -> String,
    onGrant: () -> Unit,
    onDecline: () -> Unit,
    modifier: Modifier = Modifier,
    sheetModifier: Modifier = Modifier,
) {
    // UX-DR12, the Android limb: **system back must not dismiss this sheet.** The gesture
    // is consumed and nothing happens. A back press that closed it would be a third exit,
    // and the member would be back on the idle screen having answered nothing.
    BackHandler(enabled = true) {
        // Deliberately empty. Consuming the gesture is the whole behaviour.
    }

    Box(modifier = modifier.fillMaxSize()) {
        // The scrim. DESIGN.md "Elevation & Depth": sheets over the dark ground use a
        // scrim (`rgba(46,28,30,.55)`) rather than shadow.
        //
        // It has NO click handler — a scrim tap is a dismissal, and this sheet has two
        // exits and no third — but it MUST carry a pointer-input node, and the empty
        // `pointerInput` below is that node. In Compose a layout with only a background
        // is transparent to hit-testing: a touch falls straight through it to whatever is
        // underneath, so a scrim that "simply covers" the surface is one the member can
        // tap the eyebrow and the session button through. An empty pointer-input node is
        // hit, consumes nothing, and stops the touch there. Covering is not enough;
        // stopping is the behaviour.
        Box(
            Modifier
                .fillMaxSize()
                .background(Tokens.Colour.groundDeepest.copy(alpha = SCRIM_ALPHA))
                .pointerInput(Unit) {},
        )

        Column(
            modifier = sheetModifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .wrapContentHeight()
                // `{rounded.sheet}` 12dp TOP corners only, over `{colors.surface-page}`.
                // No drag handle — Amendment 2, and it is the point of this surface.
                .background(
                    color = Tokens.Colour.surfacePage,
                    shape = RoundedCornerShape(
                        topStart = Tokens.Radius.sheet,
                        topEnd = Tokens.Radius.sheet,
                    ),
                )
                // The sheet stops touches too, for the same reason as the scrim: its body
                // text is not a control, and a tap on it must not reach the button that
                // may sit behind it on a short screen.
                .pointerInput(Unit) {}
                .navigationBarsPadding()
                .padding(Tokens.Space.step5),
            verticalArrangement = Arrangement.spacedBy(Tokens.Space.step5),
        ) {
            // The heading, added at the owner's finding on the iPhone pass of 6 September
            // 2026: the surface the eyebrow opens is headed and this one was not, so the
            // same message arrived named in one place and unnamed in the other.
            //
            // It is the SAME content key as that surface's heading, not a second string
            // saying the same thing. One key cannot drift from itself, and the two
            // surfaces carry the same wording because they are the same subject met twice
            // — once before the first word, once whenever the member looks again.
            val title = content(ContentKey.AIDATA_TITLE)
            BasicText(
                text = title,
                style = Fonts.heading().copy(color = Tokens.Colour.inkHeading),
                modifier = Modifier.semantics {
                    contentDescription = title
                    heading()
                },
            )

            // The wording names the provider, says its safety systems
            // scan for content indicating risk, and says flagged content may be read by a
            // small approved team there, and adds that the voice is a
            // synthetic clone of a real person. All of it is ONE content key, so one tap
            // affirms one thing.
            //
            // Content, never a code constant (UX-DR34, NFR-18).
            val body = content(ContentKey.PERMISSION_VENDOR_BODY)
            BasicText(
                text = body,
                style = Fonts.body().copy(color = Tokens.Colour.inkPrimary),
                modifier = Modifier
                    .fillMaxWidth()
                    // It wraps and never truncates, at every text size. A disclosure cut
                    // off mid-sentence is not a disclosure (NFR-14, UX-DR31).
                    .semantics { contentDescription = body },
            )

            Column(verticalArrangement = Arrangement.spacedBy(Tokens.Space.step4)) {
                // The affirmative control: a full-width pill primary (DESIGN.md
                // "Buttons" — full-width primaries on mobile sheets and forms).
                //
                // A Box rather than a padded BasicText, and the reason is measured rather
                // than stylistic: with the padding INSIDE the semantics node the target
                // reported 35dp, below the 48dp platform floor, and the test caught it.
                // The min size and the semantics sit outside, the text is centred within.
                val grant = content(ContentKey.PERMISSION_VENDOR_GRANT)
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .background(Tokens.Colour.accent500, RoundedCornerShape(Tokens.Radius.full))
                        .clickable(onClickLabel = grant, onClick = onGrant)
                        .semantics {
                            contentDescription = grant
                            role = Role.Button
                        }
                        // NFR-14, UX-DR31: never below the platform's own floor.
                        .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
                        .padding(vertical = Tokens.Space.step4),
                    contentAlignment = Alignment.Center,
                ) {
                    BasicText(
                        text = grant,
                        style = Fonts.ui().copy(
                            color = Tokens.Colour.surfacePage,
                            textAlign = TextAlign.Center,
                        ),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }

                // The other exit: a quiet text action. There is no
                // confirm-shaming, so declining is plain and costs nothing — no "are you
                // sure", no explanation of what they are missing, no second ask.
                val decline = content(ContentKey.PERMISSION_VENDOR_DECLINE)
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable(onClickLabel = decline, onClick = onDecline)
                        .semantics {
                            contentDescription = decline
                            role = Role.Button
                        }
                        .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
                        .padding(vertical = Tokens.Space.step3),
                    contentAlignment = Alignment.Center,
                ) {
                    BasicText(
                        text = decline,
                        style = Fonts.body().copy(
                            color = Tokens.Colour.inkMuted,
                            textAlign = TextAlign.Center,
                        ),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }
        }
    }
}

/** DESIGN.md: `rgba(46,28,30,.55)` over the dark ground. */
private const val SCRIM_ALPHA = 0.55f
