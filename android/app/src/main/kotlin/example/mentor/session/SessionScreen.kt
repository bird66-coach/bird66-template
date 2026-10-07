package example.mentor.session

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.draw.alpha
import androidx.compose.foundation.clickable
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import example.mentor.content.ContentKey
import example.mentor.designsystem.Fonts
import androidx.compose.ui.text.TextStyle
import example.mentor.designsystem.PhosphorGlyph
import example.mentor.designsystem.Tokens

/**
 * The screen the app always opens to, and the two states it has: idle (1a) and live (1c).
 *
 * **Identical on day 1 and day 400** (UX-DR29). Nothing here reads state, history,
 * time of day, or how long it has been since the last session. There is no greeting, no
 * summary, no streak, no count, no "welcome back". That is not an omission to be filled
 * in later — a screen that reflected your history back at you would be a different
 * product. Any future edit that makes this screen depend on stored state is the thing this
 * comment exists to stop.
 *
 * Deliberately absent, each because a later story owns it:
 *  - the local-history affordance (4.1; EXPERIENCE.md open item 1)
 *
 * Surface 1e, the transcript, was CLOSED by story 1.9 and is here: the gear, its settings
 * sheet and the standing lines, on the live screen only — the idle screen is untouched.
 *
 * The practice surface is absent for good, not for later: story 1.10 CLOSED it by building
 * practice INSIDE the turn stream and nowhere else (FR-11 — "no navigation path reaches
 * practice audio outside a session"). The coach's line arrives as a frame of an ordinary
 * reply, capture holds for the script's own silence and then reopens, and no screen,
 * tab, row, sheet or link reaches any of it. Nothing appears here while it happens
 * (EXPERIENCE.md's practice primitive), and a tap on the session button interrupts it
 * ([SessionController.interruptPractice]).
 *
 * Two entries on that list were CLOSED by story 1.8 and are now here rather than absent:
 * the vendor-permission sheet (1b, [PermissionSheet]) and, inside its
 * wording, the synthetic-clone declaration — which also has its
 * reachable-afterwards home at "AI & your data", opened by tapping the eyebrow (UX-DR7).
 * Owner ruling 2 of 21 August 2026 said 1.8 would own both entirely, with no placeholder
 * and no reserved layout space in 1.3; it does, and this is where they landed.
 *  - session caps and the cap-reached state (Epic 3)
 *  - anything that opens a session by itself: the member speaks first (FR-9), and the
 *    opening posture with its silent interval is 1.7.
 */
@Composable
fun SessionScreen(
    state: SessionUiState,
    reduceMotion: Boolean,
    content: (ContentKey) -> String,
    onToggleSession: () -> Unit,
    onDismissPointer: () -> Unit,
    onCallPointerNumber: (String) -> Unit,
    onSelectDestination: (NavItem) -> Unit,
    onGrantPermission: () -> Unit,
    onDeclinePermission: () -> Unit,
    onOpenAiAndYourData: () -> Unit,
    onCloseAiAndYourData: () -> Unit,
    // Story 1.9, surface 1e. Defaulted so the mounts that predate the transcript keep
    // reading as they were written; the host passes all three.
    onOpenSettings: () -> Unit = {},
    onCloseSettings: () -> Unit = {},
    onSetTranscriptKeepOpen: (Boolean) -> Unit = {},
    modifier: Modifier = Modifier,
) {
    // "Session is home; there is no other home" (EXPERIENCE.md).
    //
    // Back never ends a live session — ending is the button's act and nothing else's,
    // because a stray system gesture must not be able to close the microphone in the
    // middle of a sentence. And back never exits to a second home: from help or account
    // it returns to the session surface. On the session surface itself it is not
    // intercepted at all, so the platform's own behaviour (leave the app) stands rather
    // than the app trapping the member inside it.
    //
    // A parity decision with no iOS twin, recorded in the Dev Agent Record (TK-B6).
    BackHandler(enabled = state.destination != NavItem.SESSION) {
        onSelectDestination(NavItem.SESSION)
    }
    BackHandler(enabled = state.isLive) {
        // Deliberately does nothing. Consuming the gesture is the point: it must not end
        // the session, and nothing else on the surface may be reached by it.
    }
    // "AI & your data" IS dismissible — it is 1b that is not — so back closes it, which is
    // the platform's own expectation for a surface reached from one tap.
    //
    // ORDER MATTERS, and this one is registered AFTER the live handler on purpose.
    // `OnBackPressedDispatcher` gives the gesture to the most recently added enabled
    // callback. 1g may open over a live session (owner ruling, 7 September 2026: back
    // closes it, capture keeps running), and with the live handler registered later the
    // gesture went to the one that does nothing — the member was stuck with the wording
    // up and the microphone open. 1b's own handler, inside [PermissionSheet], composes
    // after all of these and so still wins whenever the sheet is up.
    BackHandler(enabled = state.aiAndYourDataShowing) {
        onCloseAiAndYourData()
    }

    // Surface 1e (story 1.9) is dismissible, so back closes it — registered AFTER the
    // live handler for the same reason 1g's is. 1b's own handler still composes last and
    // wins whenever that sheet is up.
    BackHandler(enabled = state.settingsSheetShowing) { onCloseSettings() }

    Box(modifier = modifier.fillMaxSize().background(Tokens.Colour.groundDark)) {
        when (state.destination) {
            NavItem.SESSION ->
                SessionSurface(
                    state, reduceMotion, content, onToggleSession,
                    onDismissPointer, onCallPointerNumber, onOpenAiAndYourData,
                    onOpenSettings, onSetTranscriptKeepOpen,
                )
            NavItem.HELP -> StubDestination(content(ContentKey.NAV_HELP), Modifier.fillMaxSize())
            NavItem.ACCOUNT -> StubDestination(content(ContentKey.NAV_ACCOUNT), Modifier.fillMaxSize())
        }

        // The nav fades out over 400ms when the session goes live and returns at session
        // end (UX-DR9). While hidden it is removed from the accessibility tree and from
        // hit testing, so a screen-reader member does not find three controls that are
        // not there.
        val navAlpha by animateFloatAsState(
            targetValue = if (state.isLive) 0f else 1f,
            animationSpec = tween(Tokens.Motion.durationMs(reduceMotion), easing = Tokens.Motion.curve),
            label = "nav-fade",
        )
        if (navAlpha > 0f) {
            BottomNav(
                selected = state.destination,
                onDark = state.destination == NavItem.SESSION,
                label = content,
                onSelect = onSelectDestination,
                modifier = Modifier
                    .align(Alignment.BottomCenter)
                    .navigationBarsPadding()
                    .alpha(navAlpha),
            )
        }

        // "the wording to be reachable inside the app". 1g is dismissible —
        // system back closes it, above — and it covers the surface rather than sitting over
        // it, because it is an administrative screen on the cream ground rather than a
        // sheet (EXPERIENCE.md's IA puts it in account, and UX-DR7 gives the eyebrow a
        // second way in).
        if (state.aiAndYourDataShowing) {
            AiAndYourData(content, Modifier.fillMaxSize())
        }

        // Surface 1e (story 1.9): the settings sheet the gear opens, with the transcript setting's
        // one switch. Dismissible — swipe-down, scrim tap and system back all close it, and
        // it KEEPS its drag handle (DESIGN.md Amendment 2: "1e and every other sheet keep
        // the handle and the swipe, because they are dismissible and the handle is honest
        // there"). HEADED, by Amendment 3's own test: it is reached from a control that
        // names nothing, so the heading is the gear's name (the owner's ruling on the
        // handset, 8 September 2026). One sheet deep: it opens over the live surface only.
        if (state.settingsSheetShowing) {
            SettingsSheet(
                keepOpen = state.transcriptKeepOpen,
                content = content,
                onClose = onCloseSettings,
                onSetKeepOpen = onSetTranscriptKeepOpen,
                modifier = Modifier.fillMaxSize(),
            )
        }

        // Surface 1b, over everything, one sheet deep (UX-DR12). Its two
        // actions are the only exits: no drag handle, no swipe, no scrim tap, and system
        // back does nothing (owner ruling 4, DESIGN.md Amendment 2). It is drawn LAST so
        // nothing behind it can be touched.
        //
        // It RISES, at parity with iOS: the scrim fades and the sheet slides up from the
        // bottom edge, on DESIGN.md's one duration and one curve — the same shape as the
        // nav fade above. Under reduce-motion the duration is zero and the sheet is simply
        // there (UX-DR4, NFR-14): an immediate change, not a faster one.
        val sheetMotion = tween<Float>(Tokens.Motion.durationMs(reduceMotion), easing = Tokens.Motion.curve)
        val sheetSlide = tween<IntOffset>(Tokens.Motion.durationMs(reduceMotion), easing = Tokens.Motion.curve)
        AnimatedVisibility(
            visible = state.permissionSheetShowing,
            enter = fadeIn(sheetMotion),
            exit = fadeOut(sheetMotion),
            label = "permission-sheet",
        ) {
            PermissionSheet(
                content = content,
                onGrant = onGrantPermission,
                onDecline = onDeclinePermission,
                modifier = Modifier.fillMaxSize(),
                sheetModifier = Modifier.animateEnterExit(
                    enter = slideInVertically(sheetSlide) { height -> height },
                    exit = slideOutVertically(sheetSlide) { height -> height },
                    label = "permission-sheet-rise",
                ),
            )
        }
    }
}

@Composable
private fun SessionSurface(
    state: SessionUiState,
    reduceMotion: Boolean,
    content: (ContentKey) -> String,
    onToggleSession: () -> Unit,
    onDismissPointer: () -> Unit,
    onCallPointerNumber: (String) -> Unit,
    onOpenAiAndYourData: () -> Unit,
    onOpenSettings: () -> Unit,
    onSetTranscriptKeepOpen: (Boolean) -> Unit,
) {
    // `listening`, not `isLive`: a held session is live with the microphone shut, and the
    // button must say so. Owner's ruling of 28 August 2026 — reuse the idle treatment
    // rather than invent a third one, because the tap does what the idle tap does (it
    // opens the microphone) and story 1.5's screen 1d owns this surface's real design.
    val buttonState = if (state.listening) SessionButtonState.LIVE else SessionButtonState.IDLE

    // THREE BANDS, EACH ANCHORED TO ITS OWN EDGE, NOT ONE FLOW.
    //
    // This is a Box with three aligned children rather than a Column with weighted
    // spacers, and the reason is a defect that reached the emulator: with the notices and
    // the bottom band's live-only control (then story 1.2's "done", removed on the owner's
    // ruling of 8 September 2026) sharing the button's flow, a control appearing at
    // session start grew the bottom band, the weights redistributed, and the button
    // jumped ~24dp upward on tap. Measured at 1078px idle against 1015px live.
    //
    // The geometry is meant to hold still while the fill, halo and glyph change around it
    // (UX-DR6). A button that moves under the finger that just pressed it is the opposite
    // of that, and it is the same failure the iOS record warns about in its own layout
    // note — reproduced here anyway, which is why it is now asserted in a test rather
    // than trusted to a comment.
    Box(
        modifier = Modifier
            .fillMaxSize()
            // Dark and surface-bound: this screen is never light (UX-DR3). An optional
            // operator backdrop (EXPERIENCE.md M3) is not here — no asset exists and the
            // screen must work without one, so nothing blocks on it.
            .background(Tokens.Colour.groundDark)
            .padding(horizontal = Tokens.Layout.sidePadding),
    ) {
        // Top-centre of every session-surface state, below the display cutout (UX-DR32).
        Box(Modifier.align(Alignment.TopCenter).statusBarsPadding()) {
            // UX-DR7: "tapping opens 'AI & your data'". The eyebrow ITSELF is unchanged —
            // persistent, visual, never spoken, never dismissible —
            // and a tap that OPENS something is not a dismissal. Nothing here can hide it,
            // and the contract tests that prove it is present and undismissable are
            // untouched.
            DisclosureEyebrow(content(ContentKey.SESSION_DISCLOSURE_EYEBROW), onOpenAiAndYourData)
        }

        // The centre band. Its position depends on the screen, never on what else is
        // showing.
        // 1d SCROLLS; every other state does not.
        //
        // The statement can run to seventy words, and beneath it sit the button, its caption
        // and a sheet. On a small phone, or at the largest font-scale settings, that column
        // is taller than the screen — and a fixed column does not merely look cramped, it
        // CLIPS: the card's contents stop laying out altogether, which a Robolectric
        // composition at 320x470 demonstrated by dropping the call button and the dismiss
        // control out of the semantics tree entirely. A referral the member cannot scroll to
        // is a referral they do not have.
        //
        // Everything else keeps the three fixed bands. Story 1.3 chose them deliberately so
        // the session button does not move under the finger that just pressed it, and that
        // reasoning holds wherever the content is a fixed height.
        // With keep-open on, the transcript STANDS ABOVE the button (the
        // owner's ruling on the iPhone pass, 8 September 2026, replacing the bottom-band
        // panel): the column fills the surface, both voices' lines take the space above,
        // and the session button drops to the bottom for as long as it stands. It yields
        // to any standing statement or pointer — [SessionUiState.transcriptStands], the
        // owner's decision at the review, 8 September 2026 — and the button returns to
        // the middle.
        //
        // The bottom band is MEASURED, not assumed. While live it holds one row — the
        // gear, or "hide transcript" while the transcript stands — and above it whichever
        // notices are up, so a fixed reservation put a connection-lost notice over the
        // button (the review of 8 September 2026: this screen's own path produces it —
        // "hide transcript", a refused write, the revert and the notice). Until the first
        // measurement lands the one-row estimate stands. (The band held a second row,
        // story 1.2's "done" control, until the owner removed it on 8 September 2026.)
        var bandContentPx by remember { mutableIntStateOf(0) }
        val density = LocalDensity.current
        val bandContent = if (bandContentPx > 0) {
            with(density) { bandContentPx.toDp() }
        } else {
            Tokens.Layout.minimumTapTargetPlatform
        }
        Column(
            modifier = when {
                state.transcriptStands ->
                    Modifier
                        .fillMaxSize()
                        .statusBarsPadding()
                        .padding(top = Tokens.Space.step8)
                        // Room for the bottom band beneath the button: its contents as
                        // measured, plus the band's own clearance above the nav inset.
                        // A step above the band, so the button's caption never sits hard on
                        // the band's row (the emulator walk at the review, 8 September 2026,
                        // at 1.0 and 2.0 type: the two were stacked with no gap).
                        .padding(bottom = Tokens.Space.step9 + bandContent + Tokens.Space.step6)
                        .navigationBarsPadding()
                state.statement == null -> Modifier.align(Alignment.Center)
                else ->
                    Modifier
                        .align(Alignment.Center)
                        .verticalScroll(rememberScrollState())
                        .padding(vertical = Tokens.Space.step7)
            },
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(Tokens.Space.step6),
        ) {
            if (state.transcriptStands) {
                StandingTranscript(lines = state.transcript, reduceMotion = reduceMotion, modifier = Modifier.weight(1f))
            }
            // Screen 1d. The statement's fixed text, displayed at the moment
            // its audio plays and regardless of the transcript setting. Above the button
            // rather than below it: this is the thing on the screen, and the button is what
            // the member does next.
            state.statement?.let { statement ->
                BasicText(
                    text = statement.text,
                    style = Fonts.statement().copy(
                        color = Tokens.Colour.accent50,
                        textAlign = TextAlign.Center,
                    ),
                    // DESIGN.md: the statement role is centred at a 300dp max width. A
                    // measure, not a truncation — it must WRAP and never cut off, because a
                    // referral stopped mid-sentence is worse than none.
                    modifier = Modifier
                        .padding(top = Tokens.Space.step7)
                        .widthIn(max = Tokens.Layout.statementMaxWidth),
                )
            }

            val caption = content(buttonState.captionKey)
            SessionButton(
                state = buttonState,
                caption = caption,
                reduceMotion = reduceMotion,
                onTap = onToggleSession,
            )
            BasicText(
                text = caption,
                style = Fonts.caption().copy(color = buttonState.captionInk, textAlign = TextAlign.Center),
                // The caption already says what the button does, and the button says it
                // too. One voice, not two.
                modifier = Modifier.semantics { contentDescription = "" },
            )

            // The pointer sits with the statement it belongs to, below the
            // button, IN THE SAME COLUMN. Bottom-anchoring it — where the notices live — put
            // it under the button's halo as soon as the statement's text made the centre band
            // tall, which is what the owner saw on device.
            state.pointer?.let { framing ->
                Spacer(Modifier.height(Tokens.Space.step6))
                PointerCard(
                    eyebrow = content(ContentKey.POINTER_EYEBROW),
                    body = content(framing.contentKey),
                    dismiss = content(ContentKey.POINTER_DISMISS),
                    call = content(ContentKey.POINTER_CALL),
                    number = state.pointerNumber,
                    onDismiss = onDismissPointer,
                    onCall = onCallPointerNumber,
                )
            }
        }

        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(Tokens.Space.step4),
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                // Room for the nav, and above the gesture inset when it recedes (UX-DR32).
                .padding(bottom = Tokens.Space.step9)
                .navigationBarsPadding()
                // Innermost, so what is measured is the band's CONTENTS: the centre column
                // adds the clearance and the nav inset itself.
                .onSizeChanged { bandContentPx = it.height },
        ) {
            // The pointer, once raised, persists for the rest of the
            // session. It sits at the bottom, beneath the notices, because it is standing
            // information rather than something that just happened.
            if (state.noAnswer) QuietNotice(content(ContentKey.SESSION_NO_ANSWER))
            if (state.connectionLost) QuietNotice(content(ContentKey.SESSION_CONNECTION_LOST))
            if (state.microphoneDenied) QuietNotice(content(ContentKey.SESSION_MICROPHONE_DENIED))
            if (state.recognitionUnavailable) {
                QuietNotice(content(ContentKey.SESSION_RECOGNITION_UNAVAILABLE))
            }

            // Story 1.2's "done" control stood here — a quiet text affordance below the
            // button that closed capture at once while the member was speaking. Removed on
            // the owner's ruling of 8 September 2026 (UX-DR8 withdrawn): "You can't tap it.
            // It does nothing. It's just extra, and we don't need it." The two-timer open
            // mic is unchanged; capture closes by silence alone.

            // Story 1.9, surface 1e's entry point, as the owner ruled it on the handset,
            // 8 September 2026: a GEAR opens the settings sheet ("show transcript"); while
            // the transcript stands, "hide transcript" takes the gear's place, in the quiet
            // caption treatment. Neither is a nav item — the nav is three items and it has faded
            // while live (UX-DR9) — and neither is a badge (UX-DR4).
            if (state.isLive) {
                if (state.transcriptStands) {
                    val hide = content(ContentKey.TRANSCRIPT_HIDE)
                    BasicText(
                        text = hide,
                        style = Fonts.caption().copy(color = Tokens.Colour.inkMutedDark, textAlign = TextAlign.Center),
                        modifier = Modifier
                            .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
                            .clickable(
                                interactionSource = remember { MutableInteractionSource() },
                                indication = null,
                            ) { onSetTranscriptKeepOpen(false) }
                            .semantics {
                                contentDescription = hide
                                role = Role.Button
                            },
                    )
                } else {
                    val settings = content(ContentKey.SESSION_SETTINGS)
                    Box(
                        modifier = Modifier
                            .defaultMinSize(
                                minWidth = Tokens.Layout.minimumTapTargetPlatform,
                                minHeight = Tokens.Layout.minimumTapTargetPlatform,
                            )
                            .clickable(
                                interactionSource = remember { MutableInteractionSource() },
                                indication = null,
                            ) { onOpenSettings() }
                            .semantics {
                                contentDescription = settings
                                role = Role.Button
                            },
                        contentAlignment = Alignment.Center,
                    ) {
                        BasicText(
                            text = PhosphorGlyph.GEAR.char,
                            style = TextStyle(
                                fontFamily = Fonts.phosphorLight,
                                fontSize = PhosphorGlyph.rowSize,
                                color = Tokens.Colour.inkMutedDark,
                            ),
                        )
                    }
                }
            }
        }
    }
}

/**
 * The AI disclosure.
 *
 * Persistent, visual only, **never spoken, never dismissible, never transient**. There is
 * no dismiss control in this composable and no state that can hide it — the
 * three-hourly re-affirmation is satisfied by construction, and the policy records
 * that the moment the label becomes dismissible or transient that test returns.
 */
@Composable
private fun DisclosureEyebrow(text: String, onOpen: () -> Unit = {}) {
    BasicText(
        // Uppercase is applied at the point of rendering rather than baked into the
        // string, so the screen reader is given the un-uppercased text — readers spell
        // out all-caps letter by letter.
        text = text.uppercase(),
        style = Fonts.eyebrow(Tokens.TextSize.disclosureEyebrow).copy(
            // `accent-200`, not a muted ink. DESIGN.md is explicit that muted inks never
            // carry anything safety-bearing, and this element is safety-bearing.
            color = Tokens.Colour.accent200,
            textAlign = TextAlign.Center,
        ),
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClickLabel = text, onClick = onOpen)
            .semantics { contentDescription = text }
            // NFR-14, UX-DR31: the eyebrow is a control now (UX-DR7), so it carries a real
            // target. The min size sits INSIDE the semantics node deliberately — with the
            // padding outside it the reported target was 35dp on the sheet's controls, and
            // the same ordering mistake here would be silent.
            .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
            .padding(top = Tokens.Space.step3),
    )
}

/**
 * The one shape every inline notice on this surface takes.
 *
 * Muted ink on dark, never an alert colour — there is **no red anywhere** in this system
 * and no colour-coded status (UX-DR3). Neither a dropped connection nor a refused
 * microphone is an emergency, and neither is dressed as one.
 *
 * Announced to screen readers, because a member with their eyes shut needs to know the
 * room went quiet for a reason.
 */
@Composable
private fun QuietNotice(text: String) {
    BasicText(
        text = text,
        style = Fonts.caption().copy(
            color = Tokens.Colour.inkMutedDark,
            textAlign = TextAlign.Center,
        ),
        modifier = Modifier
            .fillMaxWidth()
            .semantics {
                contentDescription = text
                liveRegion = LiveRegionMode.Polite
            },
    )
}

/**
 * The pointer card.
 *
 * ## It is drawn as a SHEET, not a dark card — owner's direction at the device pass
 *
 * DESIGN.md's `components.pointer-card` is `surface-card-dark` (#5A3A3C) with a #6E4242
 * border and a 2dp corner. That was built faithfully and **it does not work on a real
 * screen**: the card ground and the session ground (#4A2E30) are nearly the same value, so it
 * reads as a torn edge rather than a panel. The owner's words: *"it's not really obvious that
 * it's another screen because it's the same colour as the background."*
 *
 * A first pass filled it with `accent-200`, the session button's colour, and the owner
 * corrected that too — *"I made a mistake when I said the same as the session start button
 * colour… I think you already have a colour in the UI specifications for these types of
 * cards."* He is right, and it is `surface-page` (#FDF9F1) at the `sheet` radius: the
 * treatment DESIGN.md already gives to **panels that appear over the ground and are
 * dismissed**, which is exactly what he described this as.
 *
 * So: near-white, softly rounded, hairline border, contents centred.
 *
 * **Calm is unchanged, and it is not the same as invisible** (UX-DR3): still no red, no alert
 * colour, no modal, no animation beyond the fade-in. The pointer rule cuts the other way too —
 * the pointer exists because a system that detects danger must not reduce its own protective
 * output, and a card nobody can see is that reduction.
 *
 * `rounded.sm` (2dp) is kept: the near-square corner is the system's signature.
 */
@Composable
private fun PointerCard(
    eyebrow: String,
    body: String,
    dismiss: String,
    call: String,
    number: String?,
    onDismiss: () -> Unit,
    onCall: (String) -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(Tokens.Colour.surfacePage, SheetShape)
            .border(1.dp, Tokens.Colour.borderHairline, SheetShape)
            .padding(Tokens.Space.step5)
            // NOT mergeDescendants. Merging the card into one node swallowed its own
            // controls: TalkBack would announce the card as a single blob and the call and
            // dismiss buttons stopped being reachable as separate elements. The card is a
            // container; its text reads on appearance (UX-DR31) because the text is there,
            // and the two controls carry their own labels.
            .semantics { },
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(Tokens.Space.step3),
    ) {
        BasicText(
            text = eyebrow.uppercase(),
            style = Fonts.eyebrow(POINTER_EYEBROW_SIZE).copy(color = Tokens.Colour.accent500),
        )
        BasicText(
            text = body,
            style = Fonts.body().copy(
                color = Tokens.Colour.inkPrimary,
                textAlign = TextAlign.Center,
            ),
        )

        // Tap-to-call, only where the safety country is known. This is what
        // statements 1 and 3 mean by "the number in front of you".
        //
        // SIGNPOST, NEVER DISPATCH. It hands the number to the platform
        // dialler and stops. The app never places the call, never contacts emergency
        // services by itself, and never notifies anybody — emergency call triage and
        // dispatch is a named high-risk category under the EU AI Act and signposting is not.
        // The member presses the call button in the dialler, or does not.
        // A GHOST BUTTON, not text with a tap target on it.
        //
        // Owner's finding at the device pass: *"it's not really obvious that the triple zero
        // number is a number that I can tap on."* It was plain text with an invisible 48dp
        // target — nothing said it was pressable. DESIGN.md's ghost button is the system's own
        // answer: pill, 1dp border, transparent fill.
        //
        // No icon. The bundled Phosphor font has glyphs at the plausible phone codepoints, but
        // which glyph each one IS could not be confirmed without rendering them, and a
        // phone-with-a-slash beside an emergency number would be worse than no icon at all.
        // The call control: dark fill, light writing, light border, pill — the inverse of the
        // sheet it sits on, so it cannot be mistaken for more text. Owner's direction at the
        // device pass, after the first attempt rendered the number as bare text with an
        // invisible tap target: *"it's not really obvious that the triple zero number is a
        // number that I can tap on."*
        //
        // No icon. The bundled Phosphor font has glyphs at the plausible phone codepoints, but
        // which glyph each one IS could not be confirmed without rendering them, and a
        // phone-with-a-slash beside an emergency number would be worse than none.
        number?.let {
            val label = call + " " + it
            Row(
                horizontalArrangement = Arrangement.spacedBy(Tokens.Space.step2),
                verticalAlignment = Alignment.CenterVertically,
                modifier = Modifier
                    .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
                    .background(Tokens.Colour.groundDark, CircleShape)
                    .border(1.dp, Tokens.Colour.accent200, CircleShape)
                    .clickable(onClickLabel = label) { onCall(it) }
                    .padding(horizontal = Tokens.Space.step5, vertical = Tokens.Space.step3)
                    .semantics { contentDescription = label },
            ) {
                BasicText(call, style = Fonts.caption().copy(color = Tokens.Colour.accent50))
                BasicText(it, style = Fonts.statement().copy(color = Tokens.Colour.accent50))
            }
        }

        // SET APART FROM THE CALL BUTTON, AND BIGGER. Owner's finding on device: *"I
        // imagine that some people might fumble and tap the emergency call by mistake."* A
        // dismiss control tucked close under a filled pill that dials emergency services is a
        // mis-tap with a consequence nobody wants — so it gets its own air above it and the
        // larger `ui` role, which also makes it easier to hit deliberately.
        Spacer(Modifier.height(Tokens.Space.step2))
        BasicText(
            text = dismiss,
            style = Fonts.body().copy(color = Tokens.Colour.inkMuted),
            modifier = Modifier
                .defaultMinSize(minHeight = Tokens.Layout.minimumTapTargetPlatform)
                .clickable(onClickLabel = dismiss, onClick = onDismiss),
        )
    }
}

/** DESIGN.md `components.pointer-card`: the eyebrow sets 10sp. */
private val POINTER_EYEBROW_SIZE = 10.sp

/** `{rounded.sm}` — 2dp. The near-square corner is a signature of this system. */
private val RoundedRectangle = RoundedCornerShape(Tokens.Radius.sm)

/** `{rounded.sheet}` — 12dp. The treatment DESIGN.md gives panels that appear and are dismissed. */
private val SheetShape = RoundedCornerShape(Tokens.Radius.sheet)
