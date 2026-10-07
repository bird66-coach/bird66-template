package example.mentor.designsystem

import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import example.mentor.R

/**
 * The three text families and the icon font, **self-hosted as bundled resources**.
 *
 * There is no runtime font service and no downloadable-fonts provider: a typeface
 * arriving over the network would be a third-party request from a member's device, which
 * the rules do not permit (UX-DR2; DESIGN.md "Fonts are self-hosted in
 * production").
 *
 * The files are byte-for-byte the ones the iOS client already bundles, carried across
 * rather than downloaded again — same rendering on both platforms by construction, and
 * one provenance and licence record instead of two. Licences travel with the fonts in
 * `app/licences/`, as the OFL requires; provenance is in
 * `ios/Mentor/DesignSystem/Fonts/README.md`.
 *
 * ## Why every axis is set explicitly
 *
 * All three text families are **variable** fonts, which is what lets DESIGN.md's "optical
 * sizing on, light weights (340–420)" be honoured literally instead of approximated by
 * the nearest static cut.
 *
 * The catch is that **the default instance of two of the three is not the weight the
 * design asks for** — measured on these exact files during the iOS build: Fraunces
 * defaults to `wght` 900 at `opsz` 9 (Black at the smallest optical size), and Source
 * Sans 3 defaults to `wght` 200. Taking the default would render a design nobody drew,
 * and it would look plausible enough to ship. So no role here relies on a default
 * instance; each states its axes.
 *
 * Weights are DESIGN.md's own numbers on the `wght` axis — 340 display, 380 heading, 450
 * statement — not the nearest [FontWeight] case. Rounding them is precisely the
 * approximation a variable font makes unnecessary.
 */
object Fonts {

    private fun variable(resId: Int, weight: Int, opticalSize: Float? = null): FontFamily {
        val settings = buildList {
            add(FontVariation.weight(weight))
            opticalSize?.let { add(FontVariation.Setting("opsz", it)) }
        }
        return FontFamily(
            Font(
                resId = resId,
                weight = FontWeight(weight),
                variationSettings = FontVariation.Settings(*settings.toTypedArray()),
            )
        )
    }

    /**
     * Fraunces — display and headings, "the literary voice".
     *
     * `opsz` is set to match the rendered size, which is what "optical sizing on" means:
     * the axis exists so large text is drawn with finer detail than small text. Clamped
     * to the axis range the file declares (9–144).
     */
    fun fraunces(weight: Int, sizeSp: Float): FontFamily =
        variable(R.font.fraunces, weight, opticalSize = sizeSp.coerceIn(9f, 144f))

    /** Source Serif 4 — body, statement, transcript. Everything a member actually reads. */
    fun sourceSerif4(weight: Int): FontFamily = variable(R.font.source_serif_4, weight)

    /** Source Sans 3 — interface chrome: captions, nav labels, eyebrows. */
    fun sourceSans3(weight: Int): FontFamily = variable(R.font.source_sans_3, weight)

    /** Phosphor Icons, **Light weight only** (UX-DR2). */
    val phosphorLight = FontFamily(Font(R.font.phosphor_light))

    // ---------------------------------------------------------------------------------
    // The seven type roles.
    //
    // Sentence case everywhere. Uppercase exists only in the eyebrow role, and it is
    // applied where the text is rendered rather than baked into a style, so a screen
    // reader can be given the un-uppercased string — readers spell out all-caps text.
    // ---------------------------------------------------------------------------------

    private fun lineHeight(size: TextUnit, multiplier: Float): TextUnit =
        (size.value * multiplier).sp

    fun display(size: TextUnit = Tokens.TextSize.display) = TextStyle(
        fontFamily = fraunces(weight = 340, sizeSp = size.value),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.DISPLAY),
        letterSpacing = (-0.02f).em,
    )

    fun heading(size: TextUnit = Tokens.TextSize.heading) = TextStyle(
        fontFamily = fraunces(weight = 380, sizeSp = size.value),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.HEADING),
        letterSpacing = (-0.01f).em,
    )

    fun body(size: TextUnit = Tokens.TextSize.body) = TextStyle(
        fontFamily = sourceSerif4(weight = 400),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.BODY),
    )

    /**
     * The statement role: pre-authored fixed-statement wording, displayed verbatim while
     * the statement audio plays. A protected role — the surfaces that
     * use it are story 1.5's, and nothing here renders one.
     */
    fun statement(size: TextUnit = Tokens.TextSize.statement) = TextStyle(
        fontFamily = sourceSerif4(weight = 450),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.STATEMENT),
    )

    fun ui(size: TextUnit = Tokens.TextSize.ui) = TextStyle(
        fontFamily = sourceSans3(weight = 400),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.UI),
    )

    fun caption(size: TextUnit = Tokens.TextSize.caption) = TextStyle(
        fontFamily = sourceSans3(weight = 400),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.UI),
    )

    /**
     * The eyebrow — the system's only uppercase role, and the role the AI disclosure uses
     * (UX-DR7). Source Sans 3 at weight 500 with `0.18em` tracking.
     */
    fun eyebrow(size: TextUnit = Tokens.TextSize.eyebrow) = TextStyle(
        fontFamily = sourceSans3(weight = 500),
        fontSize = size,
        lineHeight = lineHeight(size, Tokens.LineHeight.UI),
        letterSpacing = Tokens.EYEBROW_TRACKING_EM.em,
    )
}
