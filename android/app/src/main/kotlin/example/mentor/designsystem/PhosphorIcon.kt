package example.mentor.designsystem

import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.sp

/**
 * The Phosphor Light glyphs this app uses, by codepoint.
 *
 * **Light weight only** (UX-DR2) — there is one icon font in the bundle and no way to
 * reach another weight. The codepoints are the same ones the iOS client uses, read from
 * the same font file.
 */
enum class PhosphorGlyph(val char: String) {
    MICROPHONE("\ue326"),
    QUESTION("\ue3e8"),
    USER("\ue4c2"),
    /** The settings gear on the live screen (story 1.9). */
    GEAR("\ue270"),
    ;

    companion object {
        /** DESIGN.md `components.bottom-nav`: "Phosphor Light 23px". */
        val navSize: TextUnit = 23.sp

        /** DESIGN.md "Row lists": "Phosphor Light 20px". */
        val rowSize: TextUnit = 20.sp
    }
}
