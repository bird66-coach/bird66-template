package example.mentor.session

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import example.mentor.content.ContentKey
import example.mentor.designsystem.Fonts
import example.mentor.designsystem.Tokens

/**
 * Surface 1g's "AI & your data", as a destination (story 1.8, AC #3), at parity with iOS.
 *
 * The permission wording must be **reachable inside the app**, not
 * only shown once at the moment it is given. UX-DR7 makes the AI-disclosure eyebrow the way
 * in: tapping it opens this.
 *
 * It carries three things, all of them versioned content:
 *
 *  - the vendor permission wording, which must name the provider — and
 *    this is the only member-facing string in the product that does;
 *  - the declaration that the voice is a synthetic clone of a real
 *    person, in the interface and never spoken;
 *  - and nothing else.
 *
 * ## Display only
 *
 * The wording may say the permission is withdrawable (FR-32). **There is no withdrawal
 * control here.** That is story 8.1's, and 8.1 is a store-conformance dependency of 8.5
 * under Apple guideline 5.1.1(ii) — "an easily accessible and understandable way to
 * withdraw consent" — rather than FR-32 hygiene, so it must not slip.
 *
 * Deliberately absent, each with the story that owns it: the withdrawal control and the
 * consent view (8.1); the account settings row that also reaches this (4.3); erasure and
 * subject access (8.2); the terms-side copies of all of it (Epic 3).
 */
@Composable
fun AiAndYourData(
    content: (ContentKey) -> String,
    modifier: Modifier = Modifier,
) {
    val title = content(ContentKey.AIDATA_TITLE)
    val body = content(ContentKey.PERMISSION_VENDOR_BODY)
    val voiceClone = content(ContentKey.AIDATA_VOICECLONE)

    Column(
        modifier = modifier
            .fillMaxSize()
            // Cream, because this is administrative rather than the session. Grounds are
            // bound to surfaces, not to a setting (UX-DR3).
            .background(Tokens.Colour.surfacePage)
            .verticalScroll(rememberScrollState())
            .statusBarsPadding()
            .padding(horizontal = Tokens.Layout.sidePadding, vertical = Tokens.Space.step6),
        verticalArrangement = Arrangement.spacedBy(Tokens.Space.step5),
    ) {
        BasicText(
            text = title,
            style = Fonts.heading().copy(color = Tokens.Colour.inkHeading),
            modifier = Modifier.semantics {
                contentDescription = title
                heading()
            },
        )

        // The wording the member gave their permission against. It names the provider
        // and carries the three required facts.
        BasicText(
            text = body,
            style = Fonts.body().copy(color = Tokens.Colour.inkPrimary),
            modifier = Modifier.fillMaxWidth().semantics { contentDescription = body },
        )

        // The synthetic-clone declaration. It also appears in the
        // wording above, on the sheet, so that it is disclosed at first exposure to the
        // voice; this is its reachable-afterwards home.
        BasicText(
            text = voiceClone,
            style = Fonts.body().copy(color = Tokens.Colour.inkPrimary),
            modifier = Modifier.fillMaxWidth().semantics { contentDescription = voiceClone },
        )
    }
}
